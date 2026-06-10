package db

import (
	"database/sql"
	"time"

	_ "modernc.org/sqlite"
)

// UsageSummary aggregates model token, cache, and cost usage.
type UsageSummary struct {
	Calls               int64              `json:"calls"`
	InputTokens         int64              `json:"input_tokens"`
	OutputTokens        int64              `json:"output_tokens"`
	CacheReadTokens     int64              `json:"cache_read_tokens"`
	CacheCreationTokens int64              `json:"cache_creation_tokens"`
	Cost                float64            `json:"cost"`
	CacheHitRate        float64            `json:"cache_hit_rate"`
	CacheReusableRate   float64            `json:"cache_reusable_rate"`
	ByModel             map[string]float64 `json:"by_model,omitempty"`
}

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
	if err := db.conn.QueryRow(`SELECT COALESCE(SUM(cost), 0) FROM usage_logs WHERE session_id = ?`, sessionID).Scan(&cost); err != nil {
		return 0
	}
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

	if err := db.conn.QueryRow(`SELECT COALESCE(SUM(cost), 0) FROM usage_logs WHERE created_at >= ?`, todayStart).Scan(&today); err != nil {
		today = 0
	}
	if err := db.conn.QueryRow(`SELECT COALESCE(SUM(cost), 0) FROM usage_logs WHERE created_at >= ?`, monthStart).Scan(&month); err != nil {
		month = 0
	}
	return
}

// GetUsageSummary returns usage totals for a session, today, and this month.
func (db *DB) GetUsageSummary(sessionID string) (session, today, month UsageSummary) {
	if db == nil || db.conn == nil {
		return
	}
	now := time.Now()
	todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location()).Unix()
	monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location()).Unix()

	session = db.queryUsageSummary(`WHERE session_id = ?`, sessionID)
	today = db.queryUsageSummary(`WHERE created_at >= ?`, todayStart)
	month = db.queryUsageSummary(`WHERE created_at >= ?`, monthStart)
	month.ByModel = db.queryUsageCostByModel(monthStart)
	return
}

func (db *DB) queryUsageSummary(where string, args ...any) UsageSummary {
	var summary UsageSummary
	if db == nil || db.conn == nil {
		return summary
	}
	query := `SELECT COUNT(*),
		COALESCE(SUM(input_tokens), 0),
		COALESCE(SUM(output_tokens), 0),
		COALESCE(SUM(cache_read), 0),
		COALESCE(SUM(cache_create), 0),
		COALESCE(SUM(cost), 0)
		FROM usage_logs ` + where
	if err := db.conn.QueryRow(query, args...).Scan(
		&summary.Calls,
		&summary.InputTokens,
		&summary.OutputTokens,
		&summary.CacheReadTokens,
		&summary.CacheCreationTokens,
		&summary.Cost,
	); err != nil && err != sql.ErrNoRows {
		return UsageSummary{}
	}
	summary.CacheHitRate = usageRate(summary.CacheReadTokens, summary.InputTokens)
	summary.CacheReusableRate = usageRate(summary.CacheReadTokens+summary.CacheCreationTokens, summary.InputTokens)
	return summary
}

func (db *DB) queryUsageCostByModel(monthStart int64) map[string]float64 {
	rows, err := db.conn.Query(`SELECT model, COALESCE(SUM(cost), 0)
		FROM usage_logs
		WHERE created_at >= ?
		GROUP BY model
		ORDER BY SUM(cost) DESC`, monthStart)
	if err != nil {
		return nil
	}
	defer func() { _ = rows.Close() }()

	out := make(map[string]float64)
	for rows.Next() {
		var model string
		var cost float64
		if err := rows.Scan(&model, &cost); err != nil {
			return nil
		}
		out[model] = cost
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func usageRate(numerator, denominator int64) float64 {
	if denominator <= 0 || numerator <= 0 {
		return 0
	}
	return float64(numerator) / float64(denominator)
}
