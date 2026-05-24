package domain

// QuoteProvider 行情数据源接口（端口）
type QuoteProvider interface {
	// GetRealtime 获取实时行情
	GetRealtime(codes []string) ([]StockQuote, error)
	// GetKline 获取K线数据 period: day/week/month
	GetKline(code string, period string, limit int) ([]Kline, error)
	// GetMoneyFlow 获取资金流向
	GetMoneyFlow(code string) (*MoneyFlow, error)
}

// AlertRule 预警规则接口（端口）
type AlertRule interface {
	// Evaluate 评估是否触发预警
	Evaluate(quote StockQuote, history []StockQuote) (bool, string)
	// Name 规则名称
	Name() string
}

// AlertStore 预警存储接口（端口）
type AlertStore interface {
	// SaveAlert 保存预警记录
	SaveAlert(alert Alert) error
	// GetAlerts 获取预警历史
	GetAlerts(code string, limit int) ([]Alert, error)
	// SaveQuote 保存行情快照
	SaveQuote(quote StockQuote) error
	// GetQuoteHistory 获取行情历史
	GetQuoteHistory(code string, limit int) ([]StockQuote, error)
	// CleanupOldData 清理过期数据，保留最近 keepDays 天
	CleanupOldData(keepDays int) error
}

// Notifier 通知接口（端口，预留）
type Notifier interface {
	Send(alert Alert) error
}
