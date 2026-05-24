// Package service 盯盘主服务
package service

import (
	"sync"
	"time"

	"stock-monitor/config"
	"stock-monitor/domain"
	"stock-monitor/internal/logger"
)

// Monitor 盯盘核心服务
type Monitor struct {
	provider domain.QuoteProvider
	engine   *AlertEngine
	store    domain.AlertStore
	cfg      *config.Config
	watchCfg *config.WatchConfig

	mu       sync.RWMutex
	running  bool
	quit     chan struct{}
	latest   map[string]domain.StockQuote // 最新行情缓存
	listeners []func([]domain.StockQuote) // 行情变更监听器
}

// NewMonitor 创建盯盘服务
func NewMonitor(
	provider domain.QuoteProvider,
	engine *AlertEngine,
	store domain.AlertStore,
	cfg *config.Config,
	watchCfg *config.WatchConfig,
) *Monitor {
	return &Monitor{
		provider: provider,
		engine:   engine,
		store:    store,
		cfg:      cfg,
		watchCfg: watchCfg,
		latest:   make(map[string]domain.StockQuote),
		quit:     make(chan struct{}),
	}
}

// Start 启动盯盘
func (m *Monitor) Start() {
	m.mu.Lock()
	if m.running {
		m.mu.Unlock()
		return
	}
	m.running = true
	m.mu.Unlock()

	logger.Get().Info().Int("stocks", len(m.watchCfg.Items)).Msg("盯盘服务启动")

	// 构建监控列表
	watch := make(map[string][]string)
	var codes []string
	for _, item := range m.watchCfg.Items {
		codes = append(codes, item.Code)
		alerts := item.Alerts
		if len(alerts) == 0 {
			alerts = []string{"price_change"}
		}
		watch[item.Code] = alerts
	}
	m.engine.SetWatchList(watch)

	// 立即拉一次行情
	m.fetchAndBroadcast()

	// 启动预警引擎去重记录清理
	m.engine.StartCleanupLoop(m.quit)

	// 启动SQLite数据清理（每天凌晨执行一次）
	go m.cleanupLoop()

	// 启动定时轮询
	go m.loop()
}

// Stop 停止盯盘
func (m *Monitor) Stop() {
	m.mu.Lock()
	defer m.mu.Unlock()
	if !m.running {
		return
	}
	m.running = false
	close(m.quit)
	logger.Get().Info().Msg("盯盘服务停止")
}

// loop 定时轮询
func (m *Monitor) loop() {
	interval := time.Duration(m.cfg.Data.Interval) * time.Second
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-m.quit:
			return
		case <-ticker.C:
			m.fetchAndBroadcast()
		}
	}
}

// fetchAndBroadcast 获取行情并广播
func (m *Monitor) fetchAndBroadcast() {
	var codes []string
	for _, item := range m.watchCfg.Items {
		codes = append(codes, item.Code)
	}

	quotes, err := m.provider.GetRealtime(codes)
	if err != nil {
		logger.Get().Error().Err(err).Msg("获取行情失败")
		return
	}

	// 更新缓存
	m.mu.Lock()
	for _, q := range quotes {
		m.latest[q.Code] = q
		// 保存行情快照
		if err := m.store.SaveQuote(q); err != nil {
			logger.Get().Error().Err(err).Str("code", q.Code).Msg("保存行情快照失败")
		}
	}
	listeners := make([]func([]domain.StockQuote), len(m.listeners))
	copy(listeners, m.listeners)
	m.mu.Unlock()

	// 广播给监听器
	for _, listener := range listeners {
		go listener(quotes)
	}

	// 检查预警（复用已拉取的行情数据，避免重复请求）
	alerts := m.engine.CheckAll(quotes)
	if len(alerts) > 0 {
		logger.Get().Info().Int("count", len(alerts)).Msg("触发预警")
		for _, a := range alerts {
			logger.Get().Warn().
				Str("code", a.Code).
				Str("message", a.Message).
				Msg("预警")
		}
	}
}

// GetLatest 获取所有最新行情
func (m *Monitor) GetLatest() []domain.StockQuote {
	m.mu.RLock()
	defer m.mu.RUnlock()

	quotes := make([]domain.StockQuote, 0, len(m.latest))
	for _, q := range m.latest {
		quotes = append(quotes, q)
	}
	return quotes
}

// GetStockLatest 获取单只股票最新行情
func (m *Monitor) GetStockLatest(code string) (domain.StockQuote, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	q, ok := m.latest[code]
	return q, ok
}

// OnQuoteUpdate 注册行情变更监听器
func (m *Monitor) OnQuoteUpdate(fn func([]domain.StockQuote)) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.listeners = append(m.listeners, fn)
}

// GetAlertHistory 获取预警历史
func (m *Monitor) GetAlertHistory(code string, limit int) ([]domain.Alert, error) {
	return m.engine.store.GetAlerts(code, limit)
}

// cleanupLoop 每天凌晨清理过期数据
func (m *Monitor) cleanupLoop() {
	cleanupDays := m.cfg.Data.CleanupDays
	if cleanupDays <= 0 {
		return // 配置为0表示不清理
	}

	// 计算到下一个凌晨的等待时间
	now := time.Now()
	nextMidnight := time.Date(now.Year(), now.Month(), now.Day()+1, 0, 0, 0, 0, now.Location())
	timer := time.NewTimer(time.Until(nextMidnight))
	defer timer.Stop()

	for {
		select {
		case <-m.quit:
			return
		case <-timer.C:
			if err := m.store.CleanupOldData(cleanupDays); err != nil {
				logger.Get().Error().Err(err).Msg("数据清理失败")
			}
			// 24小时后再执行
			timer.Reset(24 * time.Hour)
		}
	}
}

// IsRunning 是否运行中
func (m *Monitor) IsRunning() bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.running
}
