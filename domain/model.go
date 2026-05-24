// Package domain 领域层 - 纯业务模型和规则，零外部依赖
package domain

import "time"

// StockQuote 股票实时行情
type StockQuote struct {
	Code      string    `json:"code"`
	Name      string    `json:"name"`
	Price     float64   `json:"price"`
	Open      float64   `json:"open"`
	High      float64   `json:"high"`
	Low       float64   `json:"low"`
	Close     float64   `json:"close"`     // 昨收
	Change    float64   `json:"change"`    // 涨跌额
	ChangePct float64   `json:"change_pct"` // 涨跌幅(%)
	Volume    int64     `json:"volume"`    // 成交量(手)
	Amount    float64   `json:"amount"`    // 成交额(元)
	Turnover  float64   `json:"turnover"`  // 换手率(%)
	PE        float64   `json:"pe"`        // 市盈率
	TotalMV   float64   `json:"total_mv"`  // 总市值(元)
	CircMV    float64   `json:"circ_mv"`   // 流通市值(元)
	Time      time.Time `json:"time"`
}

// Kline K线数据
type Kline struct {
	Date   string  `json:"date"`
	Open   float64 `json:"open"`
	High   float64 `json:"high"`
	Low    float64 `json:"low"`
	Close  float64 `json:"close"`
	Volume int64   `json:"volume"`
	Amount float64 `json:"amount"`
	Change float64 `json:"change"`
}

// MoneyFlow 资金流向
type MoneyFlow struct {
	Code         string    `json:"code"`
	Date         string    `json:"date"`
	MainInflow   float64   `json:"main_inflow"`   // 主力净流入
	MainPct      float64   `json:"main_pct"`       // 主力净流入占比
	RetailInflow float64   `json:"retail_inflow"`  // 散户净流入
	RetailPct    float64   `json:"retail_pct"`     // 散户净流入占比
	Time         time.Time `json:"time"`
}

// Alert 预警事件
type Alert struct {
	ID        int64     `json:"id"`
	Code      string    `json:"code"`
	Name      string    `json:"name"`
	Rule      string    `json:"rule"`
	Message   string    `json:"message"`
	Level     string    `json:"level"` // info/warning/critical
	Triggered time.Time `json:"triggered"`
}

// WatchItem 自选股
type WatchItem struct {
	ID        int64    `json:"id"`
	Code      string   `json:"code"`
	Name      string   `json:"name"`
	Group     string   `json:"group"`
	Alerts    []string `json:"alerts"`
	CreatedAt string   `json:"created_at"`
}

// AlertRuleConfig 预警规则配置
type AlertRuleConfig struct {
	Name      string                 `yaml:"name"`
	Type      string                 `yaml:"type"`
	Enabled   bool                   `yaml:"enabled"`
	Threshold float64                `yaml:"threshold,omitempty"`
	Params    map[string]interface{} `yaml:"params,omitempty"`
}
