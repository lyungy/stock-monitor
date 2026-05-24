package service

import (
	"sync"
	"time"

	"stock-monitor/domain"
	"stock-monitor/internal/logger"
)

// AlertEngine 预警引擎
type AlertEngine struct {
	rules map[string]domain.AlertRule
	store domain.AlertStore
	watch map[string][]string // code -> rule names

	mu          sync.RWMutex
	latestAlert map[string]time.Time // 去重：code+rule -> 上次触发时间
}

// NewAlertEngine 创建预警引擎
func NewAlertEngine(store domain.AlertStore) *AlertEngine {
	return &AlertEngine{
		rules:       make(map[string]domain.AlertRule),
		store:       store,
		watch:       make(map[string][]string),
		latestAlert: make(map[string]time.Time),
	}
}

// RegisterRule 注册预警规则
func (e *AlertEngine) RegisterRule(rule domain.AlertRule) {
	e.rules[rule.Name()] = rule
	logger.Get().Debug().Str("rule", rule.Name()).Msg("注册预警规则")
}

// SetWatchList 设置监控列表 code -> rule names
func (e *AlertEngine) SetWatchList(watch map[string][]string) {
	e.watch = watch
}

// CheckAll 检查所有监控标的，复用调用方已拉取的行情数据
func (e *AlertEngine) CheckAll(quotes []domain.StockQuote) []domain.Alert {
	if len(quotes) == 0 {
		return nil
	}

	var alerts []domain.Alert
	for _, quote := range quotes {
		// 获取历史数据（用于技术指标计算）
		history, _ := e.store.GetQuoteHistory(quote.Code, 100)
		// 将当前行情加入历史
		history = append([]domain.StockQuote{quote}, history...)

		// 遍历该股票配置的规则
		e.mu.RLock()
		ruleNames := e.watch[quote.Code]
		e.mu.RUnlock()

		for _, ruleName := range ruleNames {
			rule, ok := e.rules[ruleName]
			if !ok {
				continue
			}

			triggered, message := rule.Evaluate(quote, history)
			if triggered {
				// 去重：同一只股票同一规则5分钟内不重复触发
				key := quote.Code + ":" + ruleName
				e.mu.Lock()
				if lastTime, exists := e.latestAlert[key]; exists {
					if time.Since(lastTime) < 5*time.Minute {
						e.mu.Unlock()
						continue
					}
				}

				alert := domain.Alert{
					Code:      quote.Code,
					Name:      quote.Name,
					Rule:      ruleName,
					Message:   message,
					Level:     "warning",
					Triggered: time.Now(),
				}

				e.latestAlert[key] = time.Now()
				e.mu.Unlock()

				alerts = append(alerts, alert)

				// 持久化
				if err := e.store.SaveAlert(alert); err != nil {
					logger.Get().Error().Err(err).Msg("保存预警失败")
				}

				logger.Get().Info().
					Str("code", quote.Code).
					Str("rule", ruleName).
					Str("message", message).
					Msg("预警触发")
			}
		}
	}

	return alerts
}

// GetRules 获取所有已注册的规则
func (e *AlertEngine) GetRules() []string {
	e.mu.RLock()
	defer e.mu.RUnlock()
	names := make([]string, 0, len(e.rules))
	for name := range e.rules {
		names = append(names, name)
	}
	return names
}

// cleanupThreshold 去重记录保留时长
const cleanupThreshold = 1 * time.Hour

// cleanupOldAlerts 清理过期的去重记录，防止内存泄漏
func (e *AlertEngine) cleanupOldAlerts() {
	e.mu.Lock()
	defer e.mu.Unlock()
	for key, t := range e.latestAlert {
		if time.Since(t) > cleanupThreshold {
			delete(e.latestAlert, key)
		}
	}
}

// StartCleanupLoop 启动后台清理协程，每10分钟清理一次过期去重记录
func (e *AlertEngine) StartCleanupLoop(quit <-chan struct{}) {
	go func() {
		ticker := time.NewTicker(10 * time.Minute)
		defer ticker.Stop()
		for {
			select {
			case <-quit:
				return
			case <-ticker.C:
				e.cleanupOldAlerts()
			}
		}
	}()
}
