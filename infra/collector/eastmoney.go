// Package collector 东方财富行情数据采集
package collector

import (
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"strconv"
	"strings"
	"time"

	"stock-monitor/domain"
	"stock-monitor/internal/logger"
)

// Collector 东方财富数据源
type Collector struct {
	client  *http.Client
	headers map[string]string
}

// New 创建东方财富采集器
func New() *Collector {
	return &Collector{
		client: &http.Client{Timeout: 10 * time.Second},
		headers: map[string]string{
			"Referer": "http://quote.eastmoney.com",
			"User-Agent": "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) " +
				"AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36",
		},
	}
}

// secid 将股票代码转换为东方财富的secid格式
// 沪市: 1.600519  深市: 0.000858
func secid(code string) string {
	code = strings.TrimSpace(code)
	if strings.HasPrefix(code, "6") || strings.HasPrefix(code, "9") {
		return "1." + code
	}
	return "0." + code
}

// GetRealtime 获取实时行情
func (c *Collector) GetRealtime(codes []string) ([]domain.StockQuote, error) {
	if len(codes) == 0 {
		return nil, nil
	}

	// 批量查询，最多50只
	var allQuotes []domain.StockQuote
	batchSize := 50
	for i := 0; i < len(codes); i += batchSize {
		end := i + batchSize
		if end > len(codes) {
			end = len(codes)
		}
		batch := codes[i:end]

		quotes, err := c.fetchBatchRealtime(batch)
		if err != nil {
			logger.Get().Error().Err(err).Strs("codes", batch).Msg("获取实时行情失败")
			continue
		}
		allQuotes = append(allQuotes, quotes...)

		// 随机延迟，避免被封
		if i+batchSize < len(codes) {
			time.Sleep(time.Duration(200+rand.Intn(300)) * time.Millisecond)
		}
	}

	return allQuotes, nil
}

// fetchBatchRealtime 批量获取实时行情
func (c *Collector) fetchBatchRealtime(codes []string) ([]domain.StockQuote, error) {
	secids := make([]string, len(codes))
	for i, code := range codes {
		secids[i] = secid(code)
	}

	url := fmt.Sprintf(
		"http://push2.eastmoney.com/api/qt/ulist.np/get?fltt=2&fields=f2,f3,f4,f5,f6,f7,f8,f9,f10,f12,f14,f15,f16,f17,f18,f20,f21,f23&secids=%s",
		strings.Join(secids, ","),
	)

	body, err := c.doGet(url)
	if err != nil {
		return nil, err
	}

	var resp struct {
		Data struct {
			Diff []struct {
				F2  float64 `json:"f2"`  // 最新价
				F3  float64 `json:"f3"`  // 涨跌幅
				F4  float64 `json:"f4"`  // 涨跌额
				F5  int64   `json:"f5"`  // 成交量(手)
				F6  float64 `json:"f6"`  // 成交额
				F7  float64 `json:"f7"`  // 振幅
				F8  float64 `json:"f8"`  // 换手率
				F9  float64 `json:"f9"`  // 市盈率
				F10 float64 `json:"f10"` // 量比
				F12 string  `json:"f12"` // 代码
				F14 string  `json:"f14"` // 名称
				F15 float64 `json:"f15"` // 最高
				F16 float64 `json:"f16"` // 最低
				F17 float64 `json:"f17"` // 开盘
				F18 float64 `json:"f18"` // 昨收
				F20 float64 `json:"f20"` // 总市值
				F21 float64 `json:"f21"` // 流通市值
				F23 float64 `json:"f23"` // 市净率
			} `json:"diff"`
		} `json:"data"`
	}

	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("解析行情数据失败: %w", err)
	}

	quotes := make([]domain.StockQuote, 0, len(resp.Data.Diff))
	for _, item := range resp.Data.Diff {
		quote := domain.StockQuote{
			Code:      item.F12,
			Name:      item.F14,
			Price:     item.F2,
			Open:      item.F17,
			High:      item.F15,
			Low:       item.F16,
			Close:     item.F18,
			Change:    item.F4,
			ChangePct: item.F3,
			Volume:    item.F5,
			Amount:    item.F6,
			Turnover:  item.F8,
			PE:        item.F9,
			TotalMV:   item.F20,
			CircMV:    item.F21,
			Time:      time.Now(),
		}
		quotes = append(quotes, quote)
	}

	return quotes, nil
}

// GetKline 获取K线数据
func (c *Collector) GetKline(code string, period string, limit int) ([]domain.Kline, error) {
	klt := "101" // 日K
	switch period {
	case "week":
		klt = "102"
	case "month":
		klt = "103"
	case "5min":
		klt = "5"
	case "15min":
		klt = "15"
	case "30min":
		klt = "30"
	case "60min":
		klt = "60"
	}

	url := fmt.Sprintf(
		"http://push2his.eastmoney.com/api/qt/stock/kline/get?secid=%s&fields1=f1,f2,f3,f4,f5,f6&fields2=f51,f52,f53,f54,f55,f56,f57,f58,f59,f60,f61&klt=%s&fqt=1&lmt=%d",
		secid(code), klt, limit,
	)

	body, err := c.doGet(url)
	if err != nil {
		return nil, err
	}

	var resp struct {
		Data struct {
			Klines []string `json:"klines"`
		} `json:"data"`
	}

	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("解析K线数据失败: %w", err)
	}

	klines := make([]domain.Kline, 0, len(resp.Data.Klines))
	for _, line := range resp.Data.Klines {
		fields := strings.Split(line, ",")
		if len(fields) < 7 {
			continue
		}

		kline := domain.Kline{
			Date:   fields[0],
			Open:   parseFloat(fields[1]),
			Close:  parseFloat(fields[2]),
			High:   parseFloat(fields[3]),
			Low:    parseFloat(fields[4]),
			Volume: parseInt(fields[5]),
			Amount: parseFloat(fields[6]),
		}
		klines = append(klines, kline)
	}

	return klines, nil
}

// GetMoneyFlow 获取资金流向
func (c *Collector) GetMoneyFlow(code string) (*domain.MoneyFlow, error) {
	url := fmt.Sprintf(
		"http://push2.eastmoney.com/api/qt/stock/fflow/daykline/get?secid=%s&fields1=f1,f2,f3,f7&fields2=f51,f52,f53,f54,f55,f56,f57,f58,f59,f60,f61,f62,f63,f64,f65",
		secid(code),
	)

	body, err := c.doGet(url)
	if err != nil {
		return nil, err
	}

	var resp struct {
		Data struct {
			Klines []string `json:"klines"`
		} `json:"data"`
	}

	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("解析资金流向数据失败: %w", err)
	}

	if len(resp.Data.Klines) == 0 {
		return nil, nil
	}

	// 取最新一条
	line := resp.Data.Klines[len(resp.Data.Klines)-1]
	fields := strings.Split(line, ",")
	if len(fields) < 4 {
		return nil, nil
	}

	flow := &domain.MoneyFlow{
		Code:       code,
		Date:       fields[0],
		MainInflow: parseFloat(fields[1]),
		Time:       time.Now(),
	}

	return flow, nil
}

// doGet 发送GET请求
func (c *Collector) doGet(url string) ([]byte, error) {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}

	for k, v := range c.headers {
		req.Header.Set(k, v)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("请求失败: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP状态码: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应失败: %w", err)
	}

	return body, nil
}

func parseFloat(s string) float64 {
	v, _ := strconv.ParseFloat(s, 64)
	return v
}

func parseInt(s string) int64 {
	v, _ := strconv.ParseInt(s, 10, 64)
	return v
}
