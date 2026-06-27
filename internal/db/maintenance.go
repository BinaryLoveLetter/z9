package db

import (
	"fmt"
	"log/slog"
	"os"
	"strings"
	"time"

	"github.com/alaric-ai/alaric/internal/types"
)

const defaultMaintenanceRetentionDays = 30

// MaintenanceOptions controls local database maintenance.
type MaintenanceOptions struct {
	RetentionDays int
	Vacuum        bool
}

// MaintenanceSummary describes the impact of local database maintenance.
type MaintenanceSummary struct {
	RetentionDays          int      `json:"retention_days"`
	CutoffUnix             int64    `json:"cutoff_unix"`
	LowValueEventTypes     []string `json:"low_value_event_types"`
	OldLowValueEvents      int64    `json:"old_low_value_events"`
	OldLowImportanceMemory int64    `json:"old_low_importance_memory"`
	OldUsageLogs           int64    `json:"old_usage_logs"`
	DeletedEvents          int64    `json:"deleted_events"`
	DeletedMemory          int64    `json:"deleted_memory"`
	DeletedUsageLogs       int64    `json:"deleted_usage_logs"`
	VacuumRequested        bool     `json:"vacuum_requested"`
	Vacuumed               bool     `json:"vacuumed"`
	DatabasePath           string   `json:"-"`
	SizeBeforeBytes        int64    `json:"size_before_bytes,omitempty"`
	SizeAfterBytes         int64    `json:"size_after_bytes,omitempty"`
}

// MaintenancePreview reports what would be affected without mutating data.
func (db *DB) MaintenancePreview(opts MaintenanceOptions) (MaintenanceSummary, error) {
	return db.maintenanceSummary(opts)
}

// RunMaintenance deletes old low-value rows and optionally compacts SQLite.
func (db *DB) RunMaintenance(opts MaintenanceOptions) (MaintenanceSummary, error) {
	summary, err := db.maintenanceSummary(opts)
	if err != nil {
		return summary, err
	}
	if db == nil || db.conn == nil {
		return summary, fmt.Errorf("database not connected")
	}

	eventTypes := lowValueSessionEventTypes()
	eventArgs := []any{summary.CutoffUnix}
	for _, eventType := range eventTypes {
		eventArgs = append(eventArgs, eventType)
	}
	result, err := db.executeWrite(
		`DELETE FROM session_events WHERE created_at < ? AND type IN (`+placeholders(len(eventTypes))+`)`,
		eventArgs...,
	)
	if err != nil {
		return summary, err
	}
	summary.DeletedEvents, _ = result.RowsAffected()

	result, err = db.executeWrite(
		`DELETE FROM chronicle
		 WHERE created_at < ? AND importance <= 1 AND verified = 0`,
		summary.CutoffUnix,
	)
	if err != nil {
		return summary, err
	}
	summary.DeletedMemory, _ = result.RowsAffected()

	result, err = db.executeWrite(
		`DELETE FROM usage_logs WHERE created_at < ?`,
		summary.CutoffUnix,
	)
	if err != nil {
		return summary, err
	}
	summary.DeletedUsageLogs, _ = result.RowsAffected()

	if summary.VacuumRequested {
		if _, err := db.conn.Exec("PRAGMA wal_checkpoint(TRUNCATE)"); err != nil {
			slog.Warn("db: WAL checkpoint failed", "error", err)
		}
		if _, err := db.conn.Exec("VACUUM"); err != nil {
			return summary, err
		}
		if _, err := db.conn.Exec("PRAGMA optimize"); err != nil {
			slog.Warn("db: PRAGMA optimize failed", "error", err)
		}
		summary.Vacuumed = true
		if size, err := fileSize(summary.DatabasePath); err == nil {
			summary.SizeAfterBytes = size
		}
	}
	if err := db.WriteChronicle(
		fmt.Sprintf(
			"retention_days=%d deleted_events=%d deleted_memory=%d deleted_usage_logs=%d vacuumed=%t size_before_bytes=%d size_after_bytes=%d",
			summary.RetentionDays,
			summary.DeletedEvents,
			summary.DeletedMemory,
			summary.DeletedUsageLogs,
			summary.Vacuumed,
			summary.SizeBeforeBytes,
			summary.SizeAfterBytes,
		),
		"maintenance",
		"system",
		2,
	); err != nil {
		slog.Warn("db: write maintenance chronicle failed", "error", err)
	}
	return summary, nil
}

func (db *DB) maintenanceSummary(opts MaintenanceOptions) (MaintenanceSummary, error) {
	if db == nil || db.conn == nil {
		return MaintenanceSummary{}, fmt.Errorf("database not connected")
	}
	retentionDays := opts.RetentionDays
	if retentionDays <= 0 {
		retentionDays = defaultMaintenanceRetentionDays
	}
	if retentionDays > 36500 {
		retentionDays = 36500
	}
	cutoff := time.Now().Add(-time.Duration(retentionDays) * 24 * time.Hour).Unix()
	eventTypes := lowValueSessionEventTypes()
	summary := MaintenanceSummary{
		RetentionDays:      retentionDays,
		CutoffUnix:         cutoff,
		LowValueEventTypes: eventTypes,
		VacuumRequested:    opts.Vacuum,
	}
	if path := db.databaseFilePath(); path != "" {
		summary.DatabasePath = path
		if size, err := fileSize(path); err == nil {
			summary.SizeBeforeBytes = size
		}
	}

	eventArgs := []any{cutoff}
	for _, eventType := range eventTypes {
		eventArgs = append(eventArgs, eventType)
	}
	if err := db.conn.QueryRow(
		`SELECT COUNT(*) FROM session_events WHERE created_at < ? AND type IN (`+placeholders(len(eventTypes))+`)`,
		eventArgs...,
	).Scan(&summary.OldLowValueEvents); err != nil {
		return summary, err
	}
	if err := db.conn.QueryRow(
		`SELECT COUNT(*) FROM chronicle
		 WHERE created_at < ? AND importance <= 1 AND verified = 0`,
		cutoff,
	).Scan(&summary.OldLowImportanceMemory); err != nil {
		return summary, err
	}
	if err := db.conn.QueryRow(
		`SELECT COUNT(*) FROM usage_logs WHERE created_at < ?`,
		cutoff,
	).Scan(&summary.OldUsageLogs); err != nil {
		return summary, err
	}
	return summary, nil
}

func lowValueSessionEventTypes() []string {
	return []string{
		string(types.SessionEventAgentToolResult),
		string(types.SessionEventUsage),
		string(types.SessionEventContextTransform),
		// 不清理 agent.tool_batch：它是长期任务回放和失败归因的压缩索引。
	}
}

func placeholders(n int) string {
	if n <= 0 {
		return ""
	}
	parts := make([]string, n)
	for i := range parts {
		parts[i] = "?"
	}
	return strings.Join(parts, ",")
}

func (db *DB) databaseFilePath() string {
	if db == nil || db.conn == nil {
		return ""
	}
	rows, err := db.conn.Query("PRAGMA database_list")
	if err != nil {
		return ""
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var seq int
		var name, file string
		if err := rows.Scan(&seq, &name, &file); err != nil {
			return ""
		}
		if name == "main" {
			return file
		}
	}
	return ""
}

func fileSize(path string) (int64, error) {
	if strings.TrimSpace(path) == "" {
		return 0, fmt.Errorf("database path unavailable")
	}
	info, err := os.Stat(path)
	if err != nil {
		return 0, err
	}
	return info.Size(), nil
}
