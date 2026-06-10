package db

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/alaric-ai/alaric/internal/types"

	_ "modernc.org/sqlite"
)

// AppendSessionEvent appends one durable event to a session event log.
func (db *DB) AppendSessionEvent(event *types.SessionEvent) (int64, error) {
	if event == nil {
		return 0, fmt.Errorf("session event is nil")
	}
	if event.SessionID == "" {
		return 0, fmt.Errorf("session event requires session_id")
	}
	if event.Type == "" {
		return 0, fmt.Errorf("session event requires type")
	}
	if event.ID == "" {
		event.ID = NewUUID()
	}
	now := time.Now().Unix()
	if !event.CreatedAt.IsZero() {
		now = event.CreatedAt.Unix()
	}
	data, err := json.Marshal(event.Data)
	if err != nil {
		return 0, fmt.Errorf("serialize session event data failed: %w", err)
	}

	db.eventMu.Lock()
	defer db.eventMu.Unlock()

	var pos int64
	var lastErr error
	for attempt := 0; attempt < 3; attempt++ {
		if attempt > 0 {
			time.Sleep(time.Duration(20+attempt*30) * time.Millisecond)
		}
		pos, err = db.appendSessionEventLocked(event, data, now)
		if err == nil {
			event.Position = pos
			event.CreatedAt = time.Unix(now, 0)
			return pos, nil
		}
		lastErr = err
	}
	return 0, lastErr
}

func (db *DB) appendSessionEventLocked(event *types.SessionEvent, data []byte, now int64) (int64, error) {
	tx, err := db.conn.Begin()
	if err != nil {
		return 0, err
	}

	var pos int64
	row := tx.QueryRow(`SELECT COALESCE(MAX(position), 0) + 1 FROM session_events WHERE session_id = ?`, event.SessionID)
	if err := row.Scan(&pos); err != nil {
		_ = tx.Rollback()
		return 0, err
	}
	_, err = tx.Exec(
		`INSERT INTO session_events (id, session_id, thread_id, type, position, data, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		event.ID, event.SessionID, nullableString(event.ThreadID), string(event.Type), pos, string(data), now,
	)
	if err != nil {
		_ = tx.Rollback()
		return 0, fmt.Errorf("append session event failed: %w", err)
	}
	if _, err := tx.Exec(`UPDATE sessions SET updated_at = ? WHERE id = ?`, now, event.SessionID); err != nil {
		_ = tx.Rollback()
		return 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return pos, nil
}

// ListSessionEvents reads session events in append order.
func (db *DB) ListSessionEvents(sessionID string, filter types.SessionEventFilter) ([]types.SessionEvent, error) {
	if sessionID == "" {
		return nil, fmt.Errorf("session_id required")
	}
	limit := filter.Limit
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	from := filter.From
	if from < 0 {
		from = 0
	}
	query := `SELECT id, session_id, COALESCE(thread_id, ''), type, position, data, COALESCE(processed_at, 0), created_at
		FROM session_events WHERE session_id = ? AND position >= ?`
	args := []any{sessionID, from}
	if filter.ThreadID != "" {
		query += ` AND thread_id = ?`
		args = append(args, filter.ThreadID)
	}
	if filter.Type != "" {
		query += ` AND type = ?`
		args = append(args, string(filter.Type))
	}
	query += ` ORDER BY position ASC LIMIT ?`
	args = append(args, limit)

	rows, err := db.conn.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	var events []types.SessionEvent
	for rows.Next() {
		event, err := scanSessionEvent(rows)
		if err != nil {
			return nil, err
		}
		events = append(events, event)
	}
	return events, rows.Err()
}

// LatestSessionEvent returns the newest event for a session.
func (db *DB) LatestSessionEvent(sessionID string) (*types.SessionEvent, error) {
	row := db.conn.QueryRow(
		`SELECT id, session_id, COALESCE(thread_id, ''), type, position, data, COALESCE(processed_at, 0), created_at
		 FROM session_events WHERE session_id = ? ORDER BY position DESC LIMIT 1`,
		sessionID,
	)
	event, err := scanSessionEvent(row)
	if err != nil {
		return nil, err
	}
	return &event, nil
}

// ReadEventsFrom returns events with position > afterPosition, ascending.
// Used for incremental client-side polling.
func (db *DB) ReadEventsFrom(sessionID string, afterPosition int64, limit int) ([]types.SessionEvent, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	query := `SELECT id, session_id, COALESCE(thread_id, ''), type, position, data, COALESCE(processed_at, 0), created_at
		FROM session_events WHERE session_id = ? AND position > ? ORDER BY position ASC LIMIT ?`
	rows, err := db.conn.Query(query, sessionID, afterPosition, limit)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var events []types.SessionEvent
	for rows.Next() {
		event, err := scanSessionEvent(rows)
		if err != nil {
			return nil, err
		}
		events = append(events, event)
	}
	return events, rows.Err()
}

type sessionEventScanner interface {
	Scan(dest ...any) error
}

func scanSessionEvent(scanner sessionEventScanner) (types.SessionEvent, error) {
	var event types.SessionEvent
	var eventType string
	var dataJSON string
	var createdAt int64
	var processedAt int64
	if err := scanner.Scan(&event.ID, &event.SessionID, &event.ThreadID, &eventType, &event.Position, &dataJSON, &processedAt, &createdAt); err != nil {
		return event, err
	}
	event.Type = types.SessionEventType(eventType)
	event.CreatedAt = time.Unix(createdAt, 0)
	if processedAt > 0 {
		t := time.Unix(processedAt, 0)
		event.ProcessedAt = &t
	}
	var data any
	if dataJSON != "" {
		if err := json.Unmarshal([]byte(dataJSON), &data); err != nil {
			return event, fmt.Errorf("parse session event data failed: %w", err)
		}
	}
	event.Data = data
	return event, nil
}
