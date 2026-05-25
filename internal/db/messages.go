package db

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/alaric-ai/alaric/internal/types"

	_ "modernc.org/sqlite"
)

// ============================================================================
// Message CRUD
// ============================================================================

// SaveMessage 保存消息
func (db *DB) SaveMessage(msg *types.Message) error {
	now := time.Now().Unix()
	partsJSON, err := marshalParts(msg.Parts)
	if err != nil {
		return fmt.Errorf("序列化消息内容失败: %w", err)
	}

	if msg.ID == "" {
		msg.ID = newUUID()
	}

	createdAt := now
	if !msg.CreatedAt.IsZero() {
		createdAt = msg.CreatedAt.Unix()
	}

	_, err = db.executeWrite(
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

	msg.CreatedAt = time.Unix(createdAt, 0)
	msg.UpdatedAt = time.Unix(now, 0)

	// Sync to FTS5 index
	content := extractMessageText(msg)
	db.SyncToFTS(msg.ID, msg.SessionID, string(msg.Role), content)

	// 更新会话的真实消息计数
	db.conn.Exec(
		`UPDATE sessions SET message_count = (
		    SELECT COUNT(*) FROM messages WHERE session_id = ?
		 ), updated_at = ?
		 WHERE id = ?`,
		msg.SessionID, now, msg.SessionID,
	)

	return nil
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
