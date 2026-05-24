package service

import (
	"fmt"

	"stock-monitor/domain"
)

// PriceChangeRule 涨跌幅预警规则
type PriceChangeRule struct {
	Threshold float64
}

func (r *PriceChangeRule) Name() string { return "price_change" }

func (r *PriceChangeRule) Evaluate(quote domain.StockQuote, _ []domain.StockQuote) (bool, string) {
	abs := quote.ChangePct
	if abs < 0 {
		abs = -abs
	}
	if abs >= r.Threshold {
		direction := "涨"
		if quote.ChangePct < 0 {
			direction = "跌"
		}
		return true, fmt.Sprintf("%s %s 当前价 %.2f，%s幅 %.2f%% 超过阈值 %.2f%%",
			quote.Code, quote.Name, quote.Price, direction, abs, r.Threshold)
	}
	return false, ""
}

// VolumeSurgeRule 量比预警规则
type VolumeSurgeRule struct {
	Ratio float64
}

func (r *VolumeSurgeRule) Name() string { return "volume_surge" }

func (r *VolumeSurgeRule) Evaluate(quote domain.StockQuote, history []domain.StockQuote) (bool, string) {
	if len(history) < 2 {
		return false, ""
	}

	// 计算近5日平均成交量
	count := 5
	if len(history) < count {
		count = len(history)
	}
	var avgVolume float64
	for i := 0; i < count; i++ {
		avgVolume += float64(history[i].Volume)
	}
	avgVolume /= float64(count)

	if avgVolume == 0 {
		return false, ""
	}

	volumeRatio := float64(quote.Volume) / avgVolume
	if volumeRatio >= r.Ratio {
		return true, fmt.Sprintf("%s %s 量比 %.2f 超过阈值 %.2f",
			quote.Code, quote.Name, volumeRatio, r.Ratio)
	}
	return false, ""
}

// MACrossRule 均线交叉预警规则
type MACrossRule struct {
	Fast int
	Slow int
}

func (r *MACrossRule) Name() string { return "ma_cross" }

func (r *MACrossRule) Evaluate(_ domain.StockQuote, history []domain.StockQuote) (bool, string) {
	if len(history) < r.Slow+1 {
		return false, ""
	}

	// 取收盘价序列（从旧到新）
	closes := make([]float64, len(history))
	for i, h := range history {
		closes[i] = h.Close
	}

	maFast := CalcMA(closes, r.Fast)
	maSlow := CalcMA(closes, r.Slow)

	if len(maFast) < 2 || len(maSlow) < 2 {
		return false, ""
	}

	// 对齐索引
	offset := r.Slow - r.Fast
	fastIdx := len(maFast) - 1
	slowIdx := len(maSlow) - 1

	// 检测金叉：快线从下穿上
	if maFast[fastIdx-1+offset] <= maSlow[slowIdx-1] && maFast[fastIdx+offset] > maSlow[slowIdx] {
		code := history[len(history)-1].Code
		name := history[len(history)-1].Name
		return true, fmt.Sprintf("%s %s %d日均线上穿%d日均线（金叉）", code, name, r.Fast, r.Slow)
	}

	// 检测死叉：快线从上穿下
	if maFast[fastIdx-1+offset] >= maSlow[slowIdx-1] && maFast[fastIdx+offset] < maSlow[slowIdx] {
		code := history[len(history)-1].Code
		name := history[len(history)-1].Name
		return true, fmt.Sprintf("%s %s %d日均线下穿%d日均线（死叉）", code, name, r.Fast, r.Slow)
	}

	return false, ""
}

// MACDCrossRule MACD金叉死叉预警规则
type MACDCrossRule struct {
	Fast   int
	Slow   int
	Signal int
}

func (r *MACDCrossRule) Name() string { return "macd" }

func (r *MACDCrossRule) Evaluate(_ domain.StockQuote, history []domain.StockQuote) (bool, string) {
	if len(history) < r.Slow+10 {
		return false, ""
	}

	closes := make([]float64, len(history))
	for i, h := range history {
		closes[i] = h.Close
	}

	macd := CalcMACD(closes, r.Fast, r.Slow, r.Signal)
	if macd == nil {
		return false, ""
	}

	n := len(macd.DIF)
	if n < 3 {
		return false, ""
	}

	// 金叉：DIF从下穿上DEA
	if macd.DIF[n-2] <= macd.DEA[n-2] && macd.DIF[n-1] > macd.DEA[n-1] {
		code := history[len(history)-1].Code
		name := history[len(history)-1].Name
		return true, fmt.Sprintf("%s %s MACD金叉（DIF上穿DEA）", code, name)
	}

	// 死叉：DIF从上穿下DEA
	if macd.DIF[n-2] >= macd.DEA[n-2] && macd.DIF[n-1] < macd.DEA[n-1] {
		code := history[len(history)-1].Code
		name := history[len(history)-1].Name
		return true, fmt.Sprintf("%s %s MACD死叉（DIF下穿DEA）", code, name)
	}

	return false, ""
}

// KDJCrossRule KDJ金叉死叉预警规则
type KDJCrossRule struct {
	Period int
}

func (r *KDJCrossRule) Name() string { return "kdj_cross" }

func (r *KDJCrossRule) Evaluate(_ domain.StockQuote, history []domain.StockQuote) (bool, string) {
	if len(history) < r.Period+2 {
		return false, ""
	}

	klines := make([]domain.Kline, len(history))
	for i, h := range history {
		klines[i] = domain.Kline{
			Date:   "",
			Open:   h.Open,
			High:   h.High,
			Low:    h.Low,
			Close:  h.Close,
			Volume: h.Volume,
		}
	}

	kdj := CalcKDJ(klines, r.Period)
	if kdj == nil {
		return false, ""
	}

	n := len(kdj.K)
	if n < 3 {
		return false, ""
	}

	// 金叉：K从下穿上D
	if kdj.K[n-2] <= kdj.D[n-2] && kdj.K[n-1] > kdj.D[n-1] {
		code := history[len(history)-1].Code
		name := history[len(history)-1].Name
		return true, fmt.Sprintf("%s %s KDJ金叉（K上穿D，K=%.1f D=%.1f）", code, name, kdj.K[n-1], kdj.D[n-1])
	}

	// 死叉：K从上穿下D
	if kdj.K[n-2] >= kdj.D[n-2] && kdj.K[n-1] < kdj.D[n-1] {
		code := history[len(history)-1].Code
		name := history[len(history)-1].Name
		return true, fmt.Sprintf("%s %s KDJ死叉（K下穿D，K=%.1f D=%.1f）", code, name, kdj.K[n-1], kdj.D[n-1])
	}

	return false, ""
}

// RSIThresholdRule RSI超买超卖预警规则
type RSIThresholdRule struct {
	Period   int
	Overbuy  float64
	Oversell float64
}

func (r *RSIThresholdRule) Name() string { return "rsi" }

func (r *RSIThresholdRule) Evaluate(_ domain.StockQuote, history []domain.StockQuote) (bool, string) {
	if len(history) < r.Period+2 {
		return false, ""
	}

	closes := make([]float64, len(history))
	for i, h := range history {
		closes[i] = h.Close
	}

	rsi := CalcRSI(closes, r.Period)
	if rsi == nil {
		return false, ""
	}

	n := len(rsi.RSI)
	current := rsi.RSI[n-1]
	code := history[len(history)-1].Code
	name := history[len(history)-1].Name

	if current >= r.Overbuy {
		return true, fmt.Sprintf("%s %s RSI=%.1f 超过超买线%.0f", code, name, current, r.Overbuy)
	}
	if current <= r.Oversell {
		return true, fmt.Sprintf("%s %s RSI=%.1f 低于超卖线%.0f", code, name, current, r.Oversell)
	}

	return false, ""
}

// BOLLBreakRule 布林带突破预警规则
type BOLLBreakRule struct {
	Period int
	StdDev int
}

func (r *BOLLBreakRule) Name() string { return "boll_break" }

func (r *BOLLBreakRule) Evaluate(_ domain.StockQuote, history []domain.StockQuote) (bool, string) {
	if len(history) < r.Period+1 {
		return false, ""
	}

	closes := make([]float64, len(history))
	for i, h := range history {
		closes[i] = h.Close
	}

	boll := CalcBOLL(closes, r.Period, r.StdDev)
	if boll == nil {
		return false, ""
	}

	n := len(boll.Upper)
	currentPrice := closes[n-1]
	code := history[len(history)-1].Code
	name := history[len(history)-1].Name

	if currentPrice > boll.Upper[n-1] {
		return true, fmt.Sprintf("%s %s 价格 %.2f 突破布林带上轨 %.2f", code, name, currentPrice, boll.Upper[n-1])
	}
	if currentPrice < boll.Lower[n-1] {
		return true, fmt.Sprintf("%s %s 价格 %.2f 跌破布林带下轨 %.2f", code, name, currentPrice, boll.Lower[n-1])
	}

	return false, ""
}
