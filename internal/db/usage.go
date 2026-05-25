package db

import (
	"time"

	_ "modernc.org/sqlite"
)

// RecordUsage inserts a usage log entry.
func (db *DB) RecordUsage(sessionID, model string, input, output, cacheRead, cacheCreate int64, cost float64) error {
	if db == nil || db.conn == nil {
		return nil
	}
	_, err := db.conn.Exec(
		`INSERT INTO usage_logs (session_id, model, input_tokens, output_tokens, cache_read, cache_create, cost, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		sessionID, model, input, output, cacheRead, cacheCreate, cost, time.Now().Unix(),
	)
	return err
}

// GetSessionCost returns total cost for a session.
func (db *DB) GetSessionCost(sessionID string) float64 {
	if db == nil || db.conn == nil {
		return 0
	}
	var cost float64
	db.conn.QueryRow(`SELECT COALESCE(SUM(cost), 0) FROM usage_logs WHERE session_id = ?`, sessionID).Scan(&cost)
	return cost
}

// GetCostSummary returns cost for today and this month.
func (db *DB) GetCostSummary() (today, month float64) {
	if db == nil || db.conn == nil {
		return 0, 0
	}
	now := time.Now()
	todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location()).Unix()
	monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location()).Unix()

	db.conn.QueryRow(`SELECT COALESCE(SUM(cost), 0) FROM usage_logs WHERE created_at >= ?`, todayStart).Scan(&today)
	db.conn.QueryRow(`SELECT COALESCE(SUM(cost), 0) FROM usage_logs WHERE created_at >= ?`, monthStart).Scan(&month)
	return
}
