package database

import (
	"database/sql"
	"fmt"
	_ "modernc.org/sqlite"
	"time"
)

type DB struct {
	*sql.DB
}

func NewDB(dbPath string) (*DB, error) {
	dsn := fmt.Sprintf("%s?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)", dbPath)
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open db: %w", err)
	}
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("ping db: %w", err)
	}
	database := &DB{db}
	if err := database.migrate(); err != nil {
		return nil, fmt.Errorf("migrate: %w", err)
	}
	if err := database.seed(); err != nil {
		return nil, fmt.Errorf("seed: %w", err)
	}
	return database, nil
}

func (db *DB) migrate() error {
	schemas := []string{
		`CREATE TABLE IF NOT EXISTS devices (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL,
			device_type TEXT NOT NULL,
			location TEXT NOT NULL DEFAULT '',
			description TEXT NOT NULL DEFAULT '',
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS inspection_plans (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			device_id INTEGER NOT NULL REFERENCES devices(id) ON DELETE CASCADE,
			metric_name TEXT NOT NULL,
			metric_unit TEXT NOT NULL DEFAULT '',
			interval_sec INTEGER NOT NULL DEFAULT 3600,
			threshold_min REAL,
			threshold_max REAL,
			enabled INTEGER NOT NULL DEFAULT 1,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			last_check_at DATETIME
		)`,
		`CREATE TABLE IF NOT EXISTS inspection_records (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			plan_id INTEGER NOT NULL REFERENCES inspection_plans(id) ON DELETE CASCADE,
			device_id INTEGER NOT NULL REFERENCES devices(id) ON DELETE CASCADE,
			metric_name TEXT NOT NULL,
			metric_unit TEXT NOT NULL DEFAULT '',
			raw_value REAL NOT NULL,
			decision TEXT NOT NULL,
			note TEXT NOT NULL DEFAULT '',
			operator TEXT NOT NULL DEFAULT '',
			reported_at DATETIME NOT NULL,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS alert_rules (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			device_type TEXT NOT NULL,
			severity TEXT NOT NULL,
			trigger_type TEXT NOT NULL,
			message TEXT NOT NULL,
			enabled INTEGER NOT NULL DEFAULT 1,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			UNIQUE(device_type, trigger_type)
		)`,
		`CREATE TABLE IF NOT EXISTS alerts (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			device_id INTEGER NOT NULL REFERENCES devices(id) ON DELETE CASCADE,
			device_type TEXT NOT NULL,
			plan_id INTEGER REFERENCES inspection_plans(id) ON DELETE SET NULL,
			record_id INTEGER REFERENCES inspection_records(id) ON DELETE SET NULL,
			severity TEXT NOT NULL,
			alert_type TEXT NOT NULL,
			message TEXT NOT NULL,
			status TEXT NOT NULL DEFAULT 'pending',
			raw_value REAL,
			confirmed_by TEXT,
			confirmed_at DATETIME,
			closed_by TEXT,
			closed_at DATETIME,
			close_note TEXT NOT NULL DEFAULT '',
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE INDEX IF NOT EXISTS idx_alerts_status ON alerts(status)`,
		`CREATE INDEX IF NOT EXISTS idx_alerts_device ON alerts(device_id)`,
		`CREATE INDEX IF NOT EXISTS idx_records_device ON inspection_records(device_id)`,
		`CREATE INDEX IF NOT EXISTS idx_records_reported ON inspection_records(reported_at)`,
	}
	for _, s := range schemas {
		if _, err := db.Exec(s); err != nil {
			return fmt.Errorf("exec schema: %w: %s", err, s)
		}
	}
	return nil
}

func (db *DB) seed() error {
	rows, err := db.Query("SELECT COUNT(*) FROM alert_rules")
	if err != nil {
		return err
	}
	var count int
	if rows.Next() {
		rows.Scan(&count)
	}
	rows.Close()
	if count > 0 {
		return nil
	}
	now := time.Now()
	rules := []struct {
		deviceType  string
		severity    string
		triggerType string
		message     string
	}{
		{"sensor", "high", "threshold", "传感器检测值超出阈值"},
		{"sensor", "medium", "timeout", "传感器超时未巡检"},
		{"motor", "critical", "threshold", "电机运行参数异常"},
		{"motor", "high", "timeout", "电机超时未巡检"},
		{"switch", "medium", "threshold", "开关状态异常"},
		{"switch", "low", "timeout", "开关超时未巡检"},
		{"terminal", "medium", "threshold", "终端设备数据异常"},
		{"terminal", "low", "timeout", "终端超时未巡检"},
	}
	for _, r := range rules {
		_, err := db.Exec(
			`INSERT INTO alert_rules(device_type, severity, trigger_type, message, enabled, created_at) VALUES(?,?,?,?,1,?)`,
			r.deviceType, r.severity, r.triggerType, r.message, now,
		)
		if err != nil {
			return fmt.Errorf("insert alert rule: %w", err)
		}
	}
	return nil
}

func toNullString(s string) sql.NullString {
	if s == "" {
		return sql.NullString{}
	}
	return sql.NullString{String: s, Valid: true}
}

func toNullTime(t *time.Time) sql.NullTime {
	if t == nil {
		return sql.NullTime{}
	}
	return sql.NullTime{Time: *t, Valid: true}
}

func toNullFloat64(f *float64) sql.NullFloat64 {
	if f == nil {
		return sql.NullFloat64{}
	}
	return sql.NullFloat64{Float64: *f, Valid: true}
}

func toNullInt64(i *int64) sql.NullInt64 {
	if i == nil {
		return sql.NullInt64{}
	}
	return sql.NullInt64{Int64: *i, Valid: true}
}
