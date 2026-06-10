package db

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/alaric-ai/alaric/internal/types"
	"github.com/alaric-ai/alaric/internal/vault"
)

// SaveTriggerEvent stores a redacted external trigger intake record.
func (db *DB) SaveTriggerEvent(event *types.TriggerEvent) error {
	if db == nil || db.conn == nil {
		return fmt.Errorf("database is not connected")
	}
	if event == nil {
		return fmt.Errorf("trigger event is nil")
	}
	if event.Source == "" {
		return fmt.Errorf("trigger event requires source")
	}
	if event.EventType == "" {
		return fmt.Errorf("trigger event requires event_type")
	}
	if event.ID == "" {
		event.ID = NewUUID()
	}
	if event.Status == "" {
		event.Status = types.TriggerEventReceived
	}
	now := time.Now().Unix()
	if event.ReceivedAt.IsZero() {
		event.ReceivedAt = time.Unix(now, 0)
	}
	if event.CreatedAt.IsZero() {
		event.CreatedAt = time.Unix(now, 0)
	}
	event.UpdatedAt = time.Unix(now, 0)

	summary := scrubTriggerPayloadSummary(event.PayloadSummary)
	event.PayloadSummary = summary
	payloadJSON, err := json.Marshal(summary)
	if err != nil {
		return fmt.Errorf("serialize trigger payload summary failed: %w", err)
	}

	if event.DedupeKey == "" {
		_, err = db.conn.Exec(
			`INSERT INTO trigger_events (
				id, source, event_type, dedupe_key, payload_summary, status, status_reason, received_at, created_at, updated_at
			 ) VALUES (?, ?, ?, NULL, ?, ?, ?, ?, ?, ?)`,
			event.ID, event.Source, event.EventType, string(payloadJSON), string(event.Status),
			nullableString(event.StatusReason), event.ReceivedAt.Unix(), event.CreatedAt.Unix(), event.UpdatedAt.Unix(),
		)
		if err != nil {
			return fmt.Errorf("save trigger event failed: %w", err)
		}
		return nil
	}

	row := db.conn.QueryRow(
		`SELECT id, created_at FROM trigger_events WHERE source = ? AND dedupe_key = ?`,
		event.Source, event.DedupeKey,
	)
	var existingID string
	var createdAt int64
	err = row.Scan(&existingID, &createdAt)
	switch err {
	case nil:
		event.ID = existingID
		event.CreatedAt = time.Unix(createdAt, 0)
	case sql.ErrNoRows:
	default:
		return fmt.Errorf("read trigger dedupe state failed: %w", err)
	}

	_, err = db.conn.Exec(
		`INSERT INTO trigger_events (
			id, source, event_type, dedupe_key, payload_summary, status, status_reason, received_at, created_at, updated_at
		 ) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		 ON CONFLICT(source, dedupe_key) WHERE dedupe_key IS NOT NULL DO UPDATE SET
		   event_type=excluded.event_type,
		   payload_summary=excluded.payload_summary,
		   status=excluded.status,
		   status_reason=excluded.status_reason,
		   received_at=excluded.received_at,
		   updated_at=excluded.updated_at`,
		event.ID, event.Source, event.EventType, event.DedupeKey, string(payloadJSON), string(event.Status),
		nullableString(event.StatusReason), event.ReceivedAt.Unix(), event.CreatedAt.Unix(), event.UpdatedAt.Unix(),
	)
	if err != nil {
		return fmt.Errorf("save trigger event failed: %w", err)
	}
	return nil
}

// GetTriggerEvent reads one trigger event by id.
func (db *DB) GetTriggerEvent(id string) (*types.TriggerEvent, error) {
	row := db.conn.QueryRow(
		`SELECT id, source, event_type, COALESCE(dedupe_key, ''), payload_summary, status, COALESCE(status_reason, ''), received_at, created_at, updated_at
		 FROM trigger_events WHERE id = ?`,
		id,
	)
	return scanTriggerEvent(row)
}

// ListTriggerEvents reads recent trigger events in reverse receive order.
func (db *DB) ListTriggerEvents(limit int) ([]types.TriggerEvent, error) {
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	rows, err := db.conn.Query(
		`SELECT id, source, event_type, COALESCE(dedupe_key, ''), payload_summary, status, COALESCE(status_reason, ''), received_at, created_at, updated_at
		 FROM trigger_events ORDER BY received_at DESC, updated_at DESC LIMIT ?`,
		limit,
	)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	var events []types.TriggerEvent
	for rows.Next() {
		event, err := scanTriggerEvent(rows)
		if err != nil {
			return nil, err
		}
		events = append(events, *event)
	}
	return events, rows.Err()
}

// CountTriggerEventsByStatus returns trigger event counts grouped by status.
func (db *DB) CountTriggerEventsByStatus() (map[types.TriggerEventStatus]int, error) {
	if db == nil || db.conn == nil {
		return nil, fmt.Errorf("database is not connected")
	}
	rows, err := db.conn.Query(`SELECT status, COUNT(*) FROM trigger_events GROUP BY status`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	counts := map[types.TriggerEventStatus]int{}
	for rows.Next() {
		var status string
		var count int
		if err := rows.Scan(&status, &count); err != nil {
			return nil, err
		}
		counts[types.TriggerEventStatus(status)] = count
	}
	return counts, rows.Err()
}

// UpdateTriggerEventStatus updates the lifecycle status for an existing trigger event.
func (db *DB) UpdateTriggerEventStatus(id string, status types.TriggerEventStatus) error {
	return db.UpdateTriggerEventStatusReason(id, status, "")
}

// UpdateTriggerEventStatusReason updates the lifecycle status and optional reason for an existing trigger event.
func (db *DB) UpdateTriggerEventStatusReason(id string, status types.TriggerEventStatus, reason string) error {
	if db == nil || db.conn == nil {
		return fmt.Errorf("database is not connected")
	}
	if id == "" {
		return fmt.Errorf("trigger event id required")
	}
	if status == "" {
		return fmt.Errorf("trigger event status required")
	}
	result, err := db.executeWrite(
		`UPDATE trigger_events SET status = ?, status_reason = ?, updated_at = ? WHERE id = ?`,
		string(status), nullableString(reason), time.Now().Unix(), id,
	)
	if err != nil {
		return fmt.Errorf("update trigger event status failed: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("read trigger event status update result failed: %w", err)
	}
	if affected == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func scrubTriggerPayloadSummary(summary map[string]any) map[string]any {
	if summary == nil {
		return map[string]any{}
	}
	scrubbed, ok := scrubTriggerPayloadValue(summary).(map[string]any)
	if !ok || scrubbed == nil {
		return map[string]any{}
	}
	return scrubbed
}

func scrubTriggerPayloadValue(value any) any {
	switch v := value.(type) {
	case map[string]any:
		out := make(map[string]any, len(v))
		for key, item := range v {
			if isSensitiveTriggerPayloadKey(key) {
				out[key] = "<redacted>"
				continue
			}
			out[key] = scrubTriggerPayloadValue(item)
		}
		return out
	case []any:
		out := make([]any, len(v))
		for i, item := range v {
			out[i] = scrubTriggerPayloadValue(item)
		}
		return out
	case []string:
		out := make([]string, len(v))
		for i, item := range v {
			out[i] = vault.ScrubSecrets(item)
		}
		return out
	case string:
		return vault.ScrubSecrets(v)
	default:
		return v
	}
}

// isSensitiveTriggerPayloadKey 检测 JSON 键名是否为敏感字段。
// 字符串值脱敏已委托给 vault.ScrubSecrets，此处仅做键名级别的字段遮蔽。
func isSensitiveTriggerPayloadKey(key string) bool {
	key = strings.ToLower(key)
	return strings.Contains(key, "key") ||
		strings.Contains(key, "secret") ||
		strings.Contains(key, "token") ||
		strings.Contains(key, "password") ||
		strings.Contains(key, "auth")
}

func scanTriggerEvent(scanner goalScanner) (*types.TriggerEvent, error) {
	var event types.TriggerEvent
	var status string
	var statusReason string
	var payloadJSON string
	var receivedAt, createdAt, updatedAt int64
	if err := scanner.Scan(
		&event.ID,
		&event.Source,
		&event.EventType,
		&event.DedupeKey,
		&payloadJSON,
		&status,
		&statusReason,
		&receivedAt,
		&createdAt,
		&updatedAt,
	); err != nil {
		return nil, err
	}
	event.Status = types.TriggerEventStatus(status)
	event.StatusReason = statusReason
	event.ReceivedAt = time.Unix(receivedAt, 0)
	event.CreatedAt = time.Unix(createdAt, 0)
	event.UpdatedAt = time.Unix(updatedAt, 0)
	if payloadJSON != "" {
		if err := json.Unmarshal([]byte(payloadJSON), &event.PayloadSummary); err != nil {
			return nil, fmt.Errorf("parse trigger payload summary failed: %w", err)
		}
	}
	if event.PayloadSummary == nil {
		event.PayloadSummary = map[string]any{}
	}
	return &event, nil
}
