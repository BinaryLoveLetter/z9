package db

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"github.com/alaric-ai/alaric/internal/types"

	_ "modernc.org/sqlite"
)

// ============================================================================
// Message CRUD
// ============================================================================

// SaveMessage 保存消息
// Uses transaction to ensure atomicity of message save and session counter update
// FTS sync is done outside transaction (can fail without affecting message save)
func (db *DB) SaveMessage(msg *types.Message) error {
	if db == nil || db.conn == nil {
		return fmt.Errorf("database is not connected")
	}

	now := time.Now().Unix()
	partsJSON, err := marshalParts(msg.Parts)
	if err != nil {
		return fmt.Errorf("序列化消息内容失败: %w", err)
	}

	if msg.ID == "" {
		msg.ID = NewUUID()
	}
	previousSessionID, existed, err := db.messageSession(msg.ID)
	if err != nil {
		return fmt.Errorf("查询消息状态失败: %w", err)
	}

	createdAt := now
	if !msg.CreatedAt.IsZero() {
		createdAt = msg.CreatedAt.Unix()
	}

	// Use transaction for message save and session counter update
	tx, err := db.conn.Begin()
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	defer tx.Rollback()

	// Insert/update message
	_, err = tx.Exec(
		`INSERT INTO messages (id, session_id, role, parts, model, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?)
		 ON CONFLICT(id) DO UPDATE SET
		   session_id=excluded.session_id,
		   role=excluded.role,
		   parts=excluded.parts,
		   model=excluded.model,
		   updated_at=excluded.updated_at`,
		msg.ID, msg.SessionID, string(msg.Role), partsJSON, msg.Model, createdAt, now,
	)
	if err != nil {
		return fmt.Errorf("保存消息失败: %w", err)
	}

	// Update session counters
	if existed {
		// Message already exists (upsert)
		if previousSessionID != msg.SessionID {
			// Move message between sessions
			// Decrement old session count
			_, err = tx.Exec(
				`UPDATE sessions SET message_count = CASE WHEN message_count > 0 THEN message_count - 1 ELSE 0 END, updated_at = ? WHERE id = ?`,
				now, previousSessionID,
			)
			if err != nil {
				return fmt.Errorf("update old session: %w", err)
			}
			// Increment new session count
			_, err = tx.Exec(
				`UPDATE sessions SET message_count = message_count + 1, updated_at = ? WHERE id = ?`,
				now, msg.SessionID,
			)
			if err != nil {
				return fmt.Errorf("update new session: %w", err)
			}
		}
		// If same session, no counter change needed
	} else {
		// New message, increment session count
		_, err = tx.Exec(
			`UPDATE sessions SET message_count = message_count + 1, updated_at = ? WHERE id = ?`,
			now, msg.SessionID,
		)
		if err != nil {
			return fmt.Errorf("update session: %w", err)
		}
	}

	// Commit transaction
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit transaction: %w", err)
	}

	msg.CreatedAt = time.Unix(createdAt, 0)
	msg.UpdatedAt = time.Unix(now, 0)

	// Sync to FTS5 index (outside transaction, can fail without affecting message)
	content := extractMessageText(msg)
	db.SyncToFTS(msg.ID, msg.SessionID, string(msg.Role), content)

	return nil
}

func (db *DB) messageSession(messageID string) (string, bool, error) {
	if messageID == "" {
		return "", false, nil
	}
	var sessionID string
	err := db.conn.QueryRow(`SELECT session_id FROM messages WHERE id = ? LIMIT 1`, messageID).Scan(&sessionID)
	if err == nil {
		return sessionID, true, nil
	}
	if err == sql.ErrNoRows {
		return "", false, nil
	}
	return "", false, err
}

func (db *DB) updateMessageCountAfterSave(previousSessionID, nextSessionID string, existed bool, now int64) error {
	if !existed {
		_, err := db.executeWrite(
			`UPDATE sessions SET message_count = message_count + 1, updated_at = ? WHERE id = ?`,
			now, nextSessionID,
		)
		return err
	}
	if previousSessionID == nextSessionID {
		_, err := db.executeWrite(`UPDATE sessions SET updated_at = ? WHERE id = ?`, now, nextSessionID)
		return err
	}
	if _, err := db.executeWrite(
		`UPDATE sessions SET message_count = CASE WHEN message_count > 0 THEN message_count - 1 ELSE 0 END, updated_at = ? WHERE id = ?`,
		now, previousSessionID,
	); err != nil {
		return err
	}
	_, err := db.executeWrite(
		`UPDATE sessions SET message_count = message_count + 1, updated_at = ? WHERE id = ?`,
		now, nextSessionID,
	)
	return err
}

// GetMessages 获取会话的所有消息
func (db *DB) GetMessages(sessionID string) ([]types.Message, error) {
	rows, err := db.conn.Query(
		`SELECT id, session_id, role, parts, model, created_at, updated_at
		 FROM messages WHERE session_id = ?
		 ORDER BY created_at ASC`,
		sessionID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var messages []types.Message
	for rows.Next() {
		var msg types.Message
		var partsJSON string
		var createdAt, updatedAt int64
		if err := rows.Scan(&msg.ID, &msg.SessionID, &msg.Role,
			&partsJSON, &msg.Model, &createdAt, &updatedAt); err != nil {
			return nil, err
		}
		msg.Parts, _ = unmarshalParts(partsJSON)
		if msg.Parts == nil {
			slog.Warn("db: message parts unmarshal returned nil", "messageID", msg.ID)
		}
		msg.CreatedAt = time.Unix(createdAt, 0)
		msg.UpdatedAt = time.Unix(updatedAt, 0)
		messages = append(messages, msg)
	}
	return messages, nil
}

func marshalParts(parts []types.ContentPart) (string, error) {
	type partWrapper struct {
		Type string `json:"type"`
		Data any    `json:"data"`
	}
	wrappers := make([]partWrapper, len(parts))
	for i, p := range parts {
		wrappers[i] = partWrapper{Type: string(p.Type()), Data: p}
	}
	data, err := json.Marshal(wrappers)
	return string(data), err
}

func unmarshalParts(jsonStr string) ([]types.ContentPart, error) {
	type partWrapper struct {
		Type string          `json:"type"`
		Data json.RawMessage `json:"data"`
	}
	var wrappers []partWrapper
	if err := json.Unmarshal([]byte(jsonStr), &wrappers); err != nil {
		return nil, err
	}
	parts := make([]types.ContentPart, len(wrappers))
	for i, w := range wrappers {
		switch types.ContentType(w.Type) {
		case types.ContentText:
			var t types.TextContent
			json.Unmarshal(w.Data, &t)
			parts[i] = t
		case types.ContentThinking:
			var t types.ReasoningContent
			json.Unmarshal(w.Data, &t)
			parts[i] = t
		case types.ContentImage:
			var t types.ImageURLContent
			json.Unmarshal(w.Data, &t)
			parts[i] = t
		case types.ContentToolCall:
			var t types.ToolCall
			json.Unmarshal(w.Data, &t)
			parts[i] = t
		case types.ContentToolResult:
			var t types.ToolResult
			json.Unmarshal(w.Data, &t)
			parts[i] = t
		case types.ContentFinish:
			var t types.Finish
			json.Unmarshal(w.Data, &t)
			parts[i] = t
		}
	}
	return parts, nil
}
