package db

import (
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/alaric-ai/alaric/internal/types"

	_ "modernc.org/sqlite"
)

// ============================================================================
// Session CRUD
// ============================================================================

// CreateSession 创建会话
func (db *DB) CreateSession(parentID *string, title string, modelID string) (*types.Session, error) {
	now := time.Now().Unix()
	id := NewUUID()

	_, err := db.conn.Exec(
		`INSERT INTO sessions (id, parent_session_id, title, model_id, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?)`,
		id, parentID, title, modelID, now, now,
	)
	if err != nil {
		return nil, fmt.Errorf("创建会话失败: %w", err)
	}

	return &types.Session{
		ID:              id,
		ParentSessionID: parentID,
		Title:           title,
		ModelID:         modelID,
		CreatedAt:       time.Unix(now, 0),
		UpdatedAt:       time.Unix(now, 0),
	}, nil
}

// GetSession 获取会话
func (db *DB) GetSession(id string) (*types.Session, error) {
	row := db.conn.QueryRow(
		`SELECT id, parent_session_id, title, model_id, message_count,
		        prompt_tokens, completion_tokens, cost, summary_message_id,
		        created_at, updated_at
		 FROM sessions WHERE id = ?`, id,
	)

	var s types.Session
	var modelID sql.NullString
	var createdAt, updatedAt int64
	err := row.Scan(&s.ID, &s.ParentSessionID, &s.Title, &modelID, &s.MessageCount,
		&s.PromptTokens, &s.CompletionTokens, &s.Cost, &s.SummaryMessageID,
		&createdAt, &updatedAt)
	if err != nil {
		return nil, err
	}
	s.ModelID = modelID.String
	s.CreatedAt = time.Unix(createdAt, 0)
	s.UpdatedAt = time.Unix(updatedAt, 0)
	return &s, nil
}

// SetSessionTitle updates the session title.
func (db *DB) SetSessionTitle(sessionID, title string) error {
	if db == nil || db.conn == nil {
		return nil
	}
	title = strings.TrimSpace(title)
	if len(title) > 100 {
		title = title[:100]
	}
	_, err := db.executeWrite(
		`UPDATE sessions SET title = ?, updated_at = ? WHERE id = ?`,
		title, time.Now().Unix(), sessionID,
	)
	return err
}

// SetSessionModel updates the session model.
func (db *DB) SetSessionModel(sessionID, modelID string) error {
	if db == nil || db.conn == nil {
		return nil
	}
	_, err := db.executeWrite(
		`UPDATE sessions SET model_id = ?, updated_at = ? WHERE id = ?`,
		modelID, time.Now().Unix(), sessionID,
	)
	return err
}

// ListSessions 列出所有顶级会话
func (db *DB) ListSessions() ([]types.Session, error) {
	rows, err := db.conn.Query(
		`SELECT id, parent_session_id, title, model_id, message_count,
		        prompt_tokens, completion_tokens, cost, summary_message_id,
		        created_at, updated_at
		 FROM sessions WHERE parent_session_id IS NULL
		 ORDER BY created_at DESC LIMIT 100`,
	)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	var sessions []types.Session
	for rows.Next() {
		var s types.Session
		var modelID sql.NullString
		var createdAt, updatedAt int64
		if err := rows.Scan(&s.ID, &s.ParentSessionID, &s.Title, &modelID, &s.MessageCount,
			&s.PromptTokens, &s.CompletionTokens, &s.Cost, &s.SummaryMessageID,
			&createdAt, &updatedAt); err != nil {
			return nil, err
		}
		s.ModelID = modelID.String
		s.CreatedAt = time.Unix(createdAt, 0)
		s.UpdatedAt = time.Unix(updatedAt, 0)
		sessions = append(sessions, s)
	}
	return sessions, nil
}

// UpdateSession 更新会话
func (db *DB) UpdateSession(session *types.Session) error {
	now := time.Now().Unix()
	_, err := db.conn.Exec(
		`UPDATE sessions SET title=?, prompt_tokens=?, completion_tokens=?,
		 cost=?, summary_message_id=?, message_count=?, updated_at=?
		 WHERE id=?`,
		session.Title, session.PromptTokens, session.CompletionTokens,
		session.Cost, session.SummaryMessageID, session.MessageCount,
		now, session.ID,
	)
	if err != nil {
		return fmt.Errorf("更新会话失败: %w", err)
	}
	session.UpdatedAt = time.Unix(now, 0)
	return nil
}

// DeleteSession 删除会话（级联删除消息）
func (db *DB) DeleteSession(id string) error {
	_, err := db.conn.Exec("DELETE FROM sessions WHERE id = ?", id)
	return err
}

// ClearMessages 删除会话内的所有消息并重置计数
// Uses transaction to ensure atomicity (reference: Codex transaction pattern)
func (db *DB) ClearMessages(sessionID string) error {
	if db == nil || db.conn == nil {
		return fmt.Errorf("database is not connected")
	}

	now := time.Now().Unix()

	// Use transaction to ensure atomicity
	tx, err := db.conn.Begin()
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	defer func() { _ = tx.Rollback() }() // Rollback if commit fails

	// Delete messages
	if _, err := tx.Exec("DELETE FROM messages WHERE session_id = ?", sessionID); err != nil {
		return fmt.Errorf("delete messages: %w", err)
	}

	// Update session counters
	if _, err := tx.Exec(
		`UPDATE sessions SET message_count=0, prompt_tokens=0, completion_tokens=0, updated_at=? WHERE id=?`,
		now, sessionID,
	); err != nil {
		return fmt.Errorf("update session: %w", err)
	}

	// Commit transaction
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit transaction: %w", err)
	}

	return nil
}

// SaveSessionPermission saves an exact per-session permission approval.
func (db *DB) SaveSessionPermission(sessionID, key string) error {
	if db == nil || db.conn == nil {
		return fmt.Errorf("database is not connected")
	}
	if sessionID == "" || key == "" {
		return fmt.Errorf("sessionID and key are required")
	}
	now := time.Now().Unix()
	_, err := db.conn.Exec(
		`INSERT OR IGNORE INTO session_permissions (session_id, permission_hash, created_at)
		 VALUES (?, ?, ?)`,
		sessionID, sessionPermissionHash(key), now,
	)
	if err != nil {
		return fmt.Errorf("保存会话权限失败: %w", err)
	}
	return nil
}

// HasSessionPermission checks whether a per-session approval exists.
func (db *DB) HasSessionPermission(sessionID, key string) (bool, error) {
	if db == nil || db.conn == nil {
		return false, fmt.Errorf("database is not connected")
	}
	if sessionID == "" || key == "" {
		return false, nil
	}
	var found int
	err := db.conn.QueryRow(
		`SELECT 1 FROM session_permissions
		 WHERE session_id = ? AND permission_hash = ?
		 LIMIT 1`,
		sessionID, sessionPermissionHash(key),
	).Scan(&found)
	if err == sql.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return found == 1, nil
}
