// Package service 指标计算层
package service

import (
	"math"

	"stock-monitor/domain"
)

// CalcMA 计算简单移动平均线
func CalcMA(closes []float64, period int) []float64 {
	if len(closes) < period {
		return nil
	}
	result := make([]float64, len(closes)-period+1)
	for i := period - 1; i < len(closes); i++ {
		sum := 0.0
		for j := i - period + 1; j <= i; j++ {
			sum += closes[j]
		}
		result[i-period+1] = sum / float64(period)
	}
	return result
}

// CalcEMA 计算指数移动平均线
func CalcEMA(closes []float64, period int) []float64 {
	if len(closes) < period {
		return nil
	}
	result := make([]float64, len(closes))

	// 第一个EMA用SMA初始化
	sum := 0.0
	for i := 0; i < period; i++ {
		sum += closes[i]
	}
	result[period-1] = sum / float64(period)

	// 后续用EMA公式
	multiplier := 2.0 / float64(period+1)
	for i := period; i < len(closes); i++ {
		result[i] = (closes[i]-result[i-1])*multiplier + result[i-1]
	}

	return result
}

// MACDResult MACD计算结果
type MACDResult struct {
	DIF   []float64
	DEA   []float64
	MACD  []float64
}

// CalcMACD 计算MACD指标
func CalcMACD(closes []float64, fast, slow, signal int) *MACDResult {
	if len(closes) < slow {
		return nil
	}

	emaFast := CalcEMA(closes, fast)
	emaSlow := CalcEMA(closes, slow)

	// DIF = EMA(fast) - EMA(slow)
	dif := make([]float64, len(closes))
	for i := slow - 1; i < len(closes); i++ {
		dif[i] = emaFast[i] - emaSlow[i]
	}

	// DEA = EMA(DIF, signal)
	dea := CalcEMA(dif[slow-1:], signal)
	// 扩展DEA到与原数组等长
	deaFull := make([]float64, len(closes))
	for i := 0; i < slow-1; i++ {
		deaFull[i] = 0
	}
	for i := 0; i < len(dea); i++ {
		deaFull[slow-1+i] = dea[i]
	}

	// MACD柱 = (DIF - DEA) * 2
	macd := make([]float64, len(closes))
	for i := slow - 1; i < len(closes); i++ {
		macd[i] = (dif[i] - deaFull[i]) * 2
	}

	return &MACDResult{DIF: dif, DEA: deaFull, MACD: macd}
}

// KDJResult KDJ计算结果
type KDJResult struct {
	K []float64
	D []float64
	J []float64
}

// CalcKDJ 计算KDJ指标
func CalcKDJ(klines []domain.Kline, period int) *KDJResult {
	if len(klines) < period {
		return nil
	}

	n := len(klines)
	k := make([]float64, n)
	d := make([]float64, n)
	j := make([]float64, n)

	// 第一个周期用SMA
	rsv := 0.0
	highMax := klines[0].High
	lowMin := klines[0].Low
	for i := 0; i < period; i++ {
		if klines[i].High > highMax {
			highMax = klines[i].High
		}
		if klines[i].Low < lowMin {
			lowMin = klines[i].Low
		}
	}

	if highMax != lowMin {
		rsv = (klines[period-1].Close - lowMin) / (highMax - lowMin) * 100
	}
	k[period-1] = rsv
	d[period-1] = rsv
	j[period-1] = 3*k[period-1] - 2*d[period-1]

	// 后续周期
	for i := period; i < n; i++ {
		highMax = klines[i-period].High
		lowMin = klines[i-period].Low
		for j2 := i - period + 1; j2 <= i; j2++ {
			if klines[j2].High > highMax {
				highMax = klines[j2].High
			}
			if klines[j2].Low < lowMin {
				lowMin = klines[j2].Low
			}
		}

		if highMax != lowMin {
			rsv = (klines[i].Close - lowMin) / (highMax - lowMin) * 100
		} else {
			rsv = 50
		}

		k[i] = 2.0/3.0*k[i-1] + 1.0/3.0*rsv
		d[i] = 2.0/3.0*d[i-1] + 1.0/3.0*k[i]
		j[i] = 3*k[i] - 2*d[i]
	}

	return &KDJResult{K: k, D: d, J: j}
}

// RSIResult RSI计算结果
type RSIResult struct {
	RSI []float64
}

// CalcRSI 计算RSI指标
func CalcRSI(closes []float64, period int) *RSIResult {
	if len(closes) < period+1 {
		return nil
	}

	n := len(closes)
	rsi := make([]float64, n)

	// 计算涨跌
	gains := make([]float64, n)
	losses := make([]float64, n)
	for i := 1; i < n; i++ {
		diff := closes[i] - closes[i-1]
		if diff > 0 {
			gains[i] = diff
		} else {
			losses[i] = -diff
		}
	}

	// 第一个周期用简单平均
	avgGain := 0.0
	avgLoss := 0.0
	for i := 1; i <= period; i++ {
		avgGain += gains[i]
		avgLoss += losses[i]
	}
	avgGain /= float64(period)
	avgLoss /= float64(period)

	if avgLoss == 0 {
		rsi[period] = 100
	} else {
		rsi[period] = 100 - 100/(1+avgGain/avgLoss)
	}

	// 后续周期用Wilder平滑
	for i := period + 1; i < n; i++ {
		avgGain = (avgGain*float64(period-1) + gains[i]) / float64(period)
		avgLoss = (avgLoss*float64(period-1) + losses[i]) / float64(period)

		if avgLoss == 0 {
			rsi[i] = 100
		} else {
			rsi[i] = 100 - 100/(1+avgGain/avgLoss)
		}
	}

	return &RSIResult{RSI: rsi}
}

// BOLLResult 布林带计算结果
type BOLLResult struct {
	Upper  []float64
	Middle []float64
	Lower  []float64
}

// CalcBOLL 计算布林带
func CalcBOLL(closes []float64, period, stdDev int) *BOLLResult {
	if len(closes) < period {
		return nil
	}

	n := len(closes)
	upper := make([]float64, n)
	middle := make([]float64, n)
	lower := make([]float64, n)

	for i := period - 1; i < n; i++ {
		// 计算中轨（SMA）
		sum := 0.0
		for j := i - period + 1; j <= i; j++ {
			sum += closes[j]
		}
		ma := sum / float64(period)
		middle[i] = ma

		// 计算标准差
		variance := 0.0
		for j := i - period + 1; j <= i; j++ {
			variance += math.Pow(closes[j]-ma, 2)
		}
		std := math.Sqrt(variance / float64(period))

		upper[i] = ma + float64(stdDev)*std
		lower[i] = ma - float64(stdDev)*std
	}

	return &BOLLResult{Upper: upper, Middle: middle, Lower: lower}
}

// CalcVolumeRatio 计算量比
func CalcVolumeRatio(currentVolume int64, avgVolume float64) float64 {
	if avgVolume == 0 {
		return 0
	}
	return float64(currentVolume) / avgVolume
}
