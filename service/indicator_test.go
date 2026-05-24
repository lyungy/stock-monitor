package service

import (
	"testing"

	"stock-monitor/domain"
)

func TestCalcMA(t *testing.T) {
	closes := []float64{10, 11, 12, 13, 14, 15}
	ma := CalcMA(closes, 3)

	if len(ma) != 4 {
		t.Errorf("Expected 4 values, got %d", len(ma))
	}

	// 第一个MA(3) = (10+11+12)/3 = 11
	if ma[0] != 11.0 {
		t.Errorf("Expected 11.0, got %f", ma[0])
	}

	// 最后一个MA(3) = (13+14+15)/3 = 14
	if ma[3] != 14.0 {
		t.Errorf("Expected 14.0, got %f", ma[3])
	}
}

func TestCalcEMA(t *testing.T) {
	closes := []float64{10, 11, 12, 13, 14, 15}
	ema := CalcEMA(closes, 3)

	if len(ema) != 6 {
		t.Errorf("Expected 6 values, got %d", len(ema))
	}

	// EMA(3) 前两个为0
	if ema[0] != 0 || ema[1] != 0 {
		t.Errorf("First two EMA values should be 0")
	}

	// 第3个EMA(3) = SMA = (10+11+12)/3 = 11
	if ema[2] != 11.0 {
		t.Errorf("Expected 11.0, got %f", ema[2])
	}
}

func TestCalcMACD(t *testing.T) {
	// 生成足够的数据
	closes := make([]float64, 50)
	for i := 0; i < 50; i++ {
		closes[i] = float64(100 + i + (i%5-2))
	}

	macd := CalcMACD(closes, 12, 26, 9)
	if macd == nil {
		t.Fatal("MACD should not be nil")
	}

	if len(macd.DIF) != 50 {
		t.Errorf("DIF length should be 50, got %d", len(macd.DIF))
	}

	if len(macd.DEA) != 50 {
		t.Errorf("DEA length should be 50, got %d", len(macd.DEA))
	}
}

func TestCalcKDJ(t *testing.T) {
	klines := make([]domain.Kline, 20)
	for i := 0; i < 20; i++ {
		klines[i] = domain.Kline{
			High:  float64(100 + i*2),
			Low:   float64(90 + i*2),
			Close: float64(95 + i*2),
		}
	}

	kdj := CalcKDJ(klines, 9)
	if kdj == nil {
		t.Fatal("KDJ should not be nil")
	}

	if len(kdj.K) != 20 {
		t.Errorf("K length should be 20, got %d", len(kdj.K))
	}
}

func TestCalcRSI(t *testing.T) {
	closes := make([]float64, 30)
	for i := 0; i < 30; i++ {
		closes[i] = float64(100 + i%10 - 5)
	}

	rsi := CalcRSI(closes, 14)
	if rsi == nil {
		t.Fatal("RSI should not be nil")
	}

	if len(rsi.RSI) != 30 {
		t.Errorf("RSI length should be 30, got %d", len(rsi.RSI))
	}

	// RSI值应该在0-100之间
	for i := 15; i < 30; i++ {
		if rsi.RSI[i] < 0 || rsi.RSI[i] > 100 {
			t.Errorf("RSI[%d] = %f, should be between 0 and 100", i, rsi.RSI[i])
		}
	}
}

func TestCalcBOLL(t *testing.T) {
	closes := make([]float64, 30)
	for i := 0; i < 30; i++ {
		closes[i] = float64(100 + i%10 - 5)
	}

	boll := CalcBOLL(closes, 20, 2)
	if boll == nil {
		t.Fatal("BOLL should not be nil")
	}

	if len(boll.Upper) != 30 {
		t.Errorf("Upper length should be 30, got %d", len(boll.Upper))
	}

	// 上轨应该大于下轨
	for i := 20; i < 30; i++ {
		if boll.Upper[i] <= boll.Lower[i] {
			t.Errorf("Upper[%d] (%f) should be greater than Lower[%d] (%f)", i, boll.Upper[i], i, boll.Lower[i])
		}
	}
}

func TestPriceChangeRule(t *testing.T) {
	rule := &PriceChangeRule{Threshold: 5.0}

	// 触发预警
	quote := domain.StockQuote{Code: "600519", Name: "茅台", Price: 1900, ChangePct: 6.0}
	triggered, msg := rule.Evaluate(quote, nil)
	if !triggered {
		t.Error("Should trigger when change >= threshold")
	}
	if msg == "" {
		t.Error("Message should not be empty")
	}

	// 不触发
	quote2 := domain.StockQuote{Code: "600519", Name: "茅台", Price: 1850, ChangePct: 3.0}
	triggered2, _ := rule.Evaluate(quote2, nil)
	if triggered2 {
		t.Error("Should not trigger when change < threshold")
	}
}

func TestVolumeSurgeRule(t *testing.T) {
	rule := &VolumeSurgeRule{Ratio: 2.0}

	// 历史数据
	history := []domain.StockQuote{
		{Code: "600519", Volume: 10000},
		{Code: "600519", Volume: 12000},
		{Code: "600519", Volume: 11000},
		{Code: "600519", Volume: 10500},
		{Code: "600519", Volume: 11500},
	}

	// 当前成交量是历史平均的2.5倍
	quote := domain.StockQuote{Code: "600519", Name: "茅台", Volume: 28000}
	triggered, msg := rule.Evaluate(quote, history)
	if !triggered {
		t.Error("Should trigger when volume ratio >= threshold")
	}
	if msg == "" {
		t.Error("Message should not be empty")
	}
}
