// Package config 配置管理
package config

import (
	"os"

	"gopkg.in/yaml.v3"
)

// Config 主配置
type Config struct {
	Server ServerConfig `yaml:"server"`
	Data   DataConfig   `yaml:"data"`
	Alert  AlertConfig  `yaml:"alert"`
}

// ServerConfig 服务配置
type ServerConfig struct {
	Port int    `yaml:"port"`
	Mode string `yaml:"mode"` // debug/release
}

// DataConfig 数据源配置
type DataConfig struct {
	Provider    string `yaml:"provider"`     // eastmoney/sina
	Interval    int    `yaml:"interval"`     // 轮询间隔（秒）
	BatchSize   int    `yaml:"batch_size"`   // 批量查询大小
	CleanupDays int    `yaml:"cleanup_days"` // 数据保留天数，0=不清理
}

// AlertConfig 预警配置
type AlertConfig struct {
	PriceChange  PriceChangeConfig  `yaml:"price_change"`
	VolumeSurge  VolumeSurgeConfig  `yaml:"volume_surge"`
	MACross      MACrossConfig      `yaml:"ma_cross"`
	MACDMACD     MACDConfig         `yaml:"macd"`
	KDJCross     KDJCrossConfig     `yaml:"kdj_cross"`
	RSIThreshold RSIThresholdConfig `yaml:"rsi"`
	BOLLBreak    BOLLBreakConfig    `yaml:"boll_break"`
}

// PriceChangeConfig 涨跌幅预警配置
type PriceChangeConfig struct {
	Enabled   bool    `yaml:"enabled"`
	Threshold float64 `yaml:"threshold"` // 涨跌幅阈值(%)
}

// VolumeSurgeConfig 量比预警配置
type VolumeSurgeConfig struct {
	Enabled bool    `yaml:"enabled"`
	Ratio   float64 `yaml:"ratio"` // 量比阈值
}

// MACrossConfig 均线交叉配置
type MACrossConfig struct {
	Enabled bool `yaml:"enabled"`
	Fast    int  `yaml:"fast"`
	Slow    int  `yaml:"slow"`
}

// MACDConfig MACD配置
type MACDConfig struct {
	Enabled bool `yaml:"enabled"`
	Fast    int  `yaml:"fast"`
	Slow    int  `yaml:"slow"`
	Signal  int  `yaml:"signal"`
}

// KDJCrossConfig KDJ交叉配置
type KDJCrossConfig struct {
	Enabled bool `yaml:"enabled"`
	Period  int  `yaml:"period"`
}

// RSIThresholdConfig RSI配置
type RSIThresholdConfig struct {
	Enabled  bool    `yaml:"enabled"`
	Period   int     `yaml:"period"`
	Overbuy  float64 `yaml:"overbuy"`  // 超买阈值
	Oversell float64 `yaml:"oversell"` // 超卖阈值
}

// BOLLBreakConfig 布林带突破配置
type BOLLBreakConfig struct {
	Enabled  bool `yaml:"enabled"`
	Period   int  `yaml:"period"`
	StdDev   int  `yaml:"std_dev"`
}

// WatchItem 自选股配置
type WatchItem struct {
	Code   string   `yaml:"code"`
	Name   string   `yaml:"name"`
	Alerts []string `yaml:"alerts"`
}

// WatchConfig 自选股配置
type WatchConfig struct {
	Items []WatchItem `yaml:"items"`
}

// LoadConfig 加载配置文件
func LoadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}

	// 设置默认值
	setDefaults(&cfg)
	return &cfg, nil
}

// LoadWatchlist 加载自选股配置
func LoadWatchlist(path string) (*WatchConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var watch WatchConfig
	if err := yaml.Unmarshal(data, &watch); err != nil {
		return nil, err
	}
	return &watch, nil
}

func setDefaults(cfg *Config) {
	if cfg.Server.Port == 0 {
		cfg.Server.Port = 8080
	}
	if cfg.Server.Mode == "" {
		cfg.Server.Mode = "debug"
	}
	if cfg.Data.Provider == "" {
		cfg.Data.Provider = "eastmoney"
	}
	if cfg.Data.Interval == 0 {
		cfg.Data.Interval = 3
	}
	if cfg.Data.BatchSize == 0 {
		cfg.Data.BatchSize = 50
	}
	if cfg.Data.CleanupDays == 0 {
		cfg.Data.CleanupDays = 7
	}
	if cfg.Alert.PriceChange.Threshold == 0 {
		cfg.Alert.PriceChange.Threshold = 5.0
	}
	if cfg.Alert.VolumeSurge.Ratio == 0 {
		cfg.Alert.VolumeSurge.Ratio = 2.0
	}
	if cfg.Alert.MACross.Fast == 0 {
		cfg.Alert.MACross.Fast = 5
	}
	if cfg.Alert.MACross.Slow == 0 {
		cfg.Alert.MACross.Slow = 20
	}
	if cfg.Alert.MACDMACD.Fast == 0 {
		cfg.Alert.MACDMACD.Fast = 12
	}
	if cfg.Alert.MACDMACD.Slow == 0 {
		cfg.Alert.MACDMACD.Slow = 26
	}
	if cfg.Alert.MACDMACD.Signal == 0 {
		cfg.Alert.MACDMACD.Signal = 9
	}
	if cfg.Alert.KDJCross.Period == 0 {
		cfg.Alert.KDJCross.Period = 9
	}
	if cfg.Alert.RSIThreshold.Period == 0 {
		cfg.Alert.RSIThreshold.Period = 14
	}
	if cfg.Alert.RSIThreshold.Overbuy == 0 {
		cfg.Alert.RSIThreshold.Overbuy = 70
	}
	if cfg.Alert.RSIThreshold.Oversell == 0 {
		cfg.Alert.RSIThreshold.Oversell = 30
	}
	if cfg.Alert.BOLLBreak.Period == 0 {
		cfg.Alert.BOLLBreak.Period = 20
	}
	if cfg.Alert.BOLLBreak.StdDev == 0 {
		cfg.Alert.BOLLBreak.StdDev = 2
	}
}
