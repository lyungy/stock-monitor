// Package store SQLite持久化实现
package store

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"time"

	_ "github.com/mattn/go-sqlite3"

	"stock-monitor/domain"
	"stock-monitor/internal/logger"
)

// SQLiteStore SQLite存储实现
type SQLiteStore struct {
	db *sql.DB
}

// New 创建SQLite存储
func New(dbPath string) (*SQLiteStore, error) {
	// 确保目录存在
	dir := filepath.Dir(dbPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("创建数据目录失败: %w", err)
	}

	db, err := sql.Open("sqlite3", dbPath+"?_journal_mode=WAL&_busy_timeout=5000")
	if err != nil {
		return nil, fmt.Errorf("打开数据库失败: %w", err)
	}

	store := &SQLiteStore{db: db}
	if err := store.migrate(); err != nil {
		return nil, fmt.Errorf("数据库迁移失败: %w", err)
	}

	logger.Get().Info().Str("path", dbPath).Msg("SQLite数据库初始化完成")
	return store, nil
}

// migrate 数据库迁移
func (s *SQLiteStore) migrate() error {
	queries := []string{
		`CREATE TABLE IF NOT EXISTS alert_history (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			stock_code TEXT NOT NULL,
			stock_name TEXT DEFAULT '',
			rule TEXT NOT NULL,
			message TEXT NOT NULL,
			level TEXT DEFAULT 'info',
			triggered_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			acknowledged INTEGER DEFAULT 0
		)`,
		`CREATE TABLE IF NOT EXISTS quotes_snapshot (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			stock_code TEXT NOT NULL,
			stock_name TEXT DEFAULT '',
			price REAL,
			open REAL,
			high REAL,
			low REAL,
			close REAL,
			change_val REAL,
			change_pct REAL,
			volume INTEGER,
			amount REAL,
			recorded_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE INDEX IF NOT EXISTS idx_quotes_code_time ON quotes_snapshot(stock_code, recorded_at)`,
		`CREATE INDEX IF NOT EXISTS idx_alerts_time ON alert_history(triggered_at)`,
	}

	for _, q := range queries {
		if _, err := s.db.Exec(q); err != nil {
			return fmt.Errorf("执行迁移SQL失败: %w", err)
		}
	}
	return nil
}

// SaveAlert 保存预警记录
func (s *SQLiteStore) SaveAlert(alert domain.Alert) error {
	_, err := s.db.Exec(
		`INSERT INTO alert_history (stock_code, stock_name, rule, message, level, triggered_at) VALUES (?, ?, ?, ?, ?, ?)`,
		alert.Code, alert.Name, alert.Rule, alert.Message, alert.Level, alert.Triggered,
	)
	if err != nil {
		return fmt.Errorf("保存预警记录失败: %w", err)
	}
	return nil
}

// GetAlerts 获取预警历史
func (s *SQLiteStore) GetAlerts(code string, limit int) ([]domain.Alert, error) {
	if limit <= 0 {
		limit = 50
	}

	var rows *sql.Rows
	var err error

	if code != "" {
		rows, err = s.db.Query(
			`SELECT id, stock_code, stock_name, rule, message, level, triggered_at FROM alert_history WHERE stock_code = ? ORDER BY triggered_at DESC LIMIT ?`,
			code, limit,
		)
	} else {
		rows, err = s.db.Query(
			`SELECT id, stock_code, stock_name, rule, message, level, triggered_at FROM alert_history ORDER BY triggered_at DESC LIMIT ?`,
			limit,
		)
	}
	if err != nil {
		return nil, fmt.Errorf("查询预警历史失败: %w", err)
	}
	defer rows.Close()

	var alerts []domain.Alert
	for rows.Next() {
		var alert domain.Alert
		var triggeredAt string
		if err := rows.Scan(&alert.ID, &alert.Code, &alert.Name, &alert.Rule, &alert.Message, &alert.Level, &triggeredAt); err != nil {
			return nil, fmt.Errorf("扫描预警记录失败: %w", err)
		}
		alert.Triggered, _ = time.Parse("2006-01-02 15:04:05", triggeredAt)
		alerts = append(alerts, alert)
	}

	return alerts, nil
}

// SaveQuote 保存行情快照
func (s *SQLiteStore) SaveQuote(quote domain.StockQuote) error {
	_, err := s.db.Exec(
		`INSERT INTO quotes_snapshot (stock_code, stock_name, price, open, high, low, close, change_val, change_pct, volume, amount, recorded_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		quote.Code, quote.Name, quote.Price, quote.Open, quote.High, quote.Low,
		quote.Close, quote.Change, quote.ChangePct, quote.Volume, quote.Amount,
		quote.Time.Format("2006-01-02 15:04:05"),
	)
	if err != nil {
		return fmt.Errorf("保存行情快照失败: %w", err)
	}
	return nil
}

// GetQuoteHistory 获取行情历史
func (s *SQLiteStore) GetQuoteHistory(code string, limit int) ([]domain.StockQuote, error) {
	if limit <= 0 {
		limit = 100
	}

	rows, err := s.db.Query(
		`SELECT stock_code, stock_name, price, open, high, low, close, change_val, change_pct, volume, amount, recorded_at FROM quotes_snapshot WHERE stock_code = ? ORDER BY recorded_at DESC LIMIT ?`,
		code, limit,
	)
	if err != nil {
		return nil, fmt.Errorf("查询行情历史失败: %w", err)
	}
	defer rows.Close()

	var quotes []domain.StockQuote
	for rows.Next() {
		var q domain.StockQuote
		var recordedAt string
		if err := rows.Scan(&q.Code, &q.Name, &q.Price, &q.Open, &q.High, &q.Low,
			&q.Close, &q.Change, &q.ChangePct, &q.Volume, &q.Amount, &recordedAt); err != nil {
			return nil, fmt.Errorf("扫描行情记录失败: %w", err)
		}
		q.Time, _ = time.Parse("2006-01-02 15:04:05", recordedAt)
		quotes = append(quotes, q)
	}

	return quotes, nil
}

// CleanupOldData 清理过期数据，保留最近 keepDays 天的记录
func (s *SQLiteStore) CleanupOldData(keepDays int) error {
	if keepDays <= 0 {
		keepDays = 7
	}

	cutoff := time.Now().AddDate(0, 0, -keepDays).Format("2006-01-02 15:04:05")

	result, err := s.db.Exec(`DELETE FROM quotes_snapshot WHERE recorded_at < ?`, cutoff)
	if err != nil {
		return fmt.Errorf("清理行情快照失败: %w", err)
	}
	rowsAffected, _ := result.RowsAffected()
	if rowsAffected > 0 {
		logger.Get().Info().Int64("rows", rowsAffected).Int("keep_days", keepDays).Msg("清理行情快照完成")
	}

	result, err = s.db.Exec(`DELETE FROM alert_history WHERE triggered_at < ?`, cutoff)
	if err != nil {
		return fmt.Errorf("清理预警历史失败: %w", err)
	}
	rowsAffected, _ = result.RowsAffected()
	if rowsAffected > 0 {
		logger.Get().Info().Int64("rows", rowsAffected).Int("keep_days", keepDays).Msg("清理预警历史完成")
	}

	return nil
}

// Close 关闭数据库连接
func (s *SQLiteStore) Close() error {
	return s.db.Close()
}
