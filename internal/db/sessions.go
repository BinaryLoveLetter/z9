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

type SessionListOptions struct {
	WorkingDir      string
	Query           string
	IncludeArchived bool
	ArchivedOnly    bool
	Limit           int
	Offset          int
}

type SessionUpdatePatch struct {
	WorkingDir   *string
	Pinned       *bool
	Archived     *bool
	LastOpenedAt *time.Time
}

// CreateSession 创建会话
func (db *DB) CreateSession(parentID *string, title string, modelID string) (*types.Session, error) {
	return db.CreateSessionInWorkingDir(parentID, title, modelID, "")
}

func (db *DB) CreateSessionInWorkingDir(parentID *string, title string, modelID string, workingDir string) (*types.Session, error) {
	now := time.Now().Unix()
	id := NewUUID()
	workingDir = strings.TrimSpace(workingDir)

	_, err := db.conn.Exec(
		`INSERT INTO sessions (id, parent_session_id, title, model_id, working_dir, last_opened_at, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		id, parentID, title, modelID, workingDir, now, now, now,
	)
	if err != nil {
		return nil, fmt.Errorf("创建会话失败: %w", err)
	}

	return &types.Session{
		ID:              id,
		ParentSessionID: parentID,
		Title:           title,
		ModelID:         modelID,
		WorkingDir:      workingDir,
		LastOpenedAt:    time.Unix(now, 0),
		CreatedAt:       time.Unix(now, 0),
		UpdatedAt:       time.Unix(now, 0),
	}, nil
}

// GetSession 获取会话
func (db *DB) GetSession(id string) (*types.Session, error) {
	row := db.conn.QueryRow(
		`SELECT id, parent_session_id, title, model_id, COALESCE(working_dir, ''),
		        COALESCE(pinned, 0), COALESCE(archived, 0), message_count,
		        prompt_tokens, completion_tokens, cost, summary_message_id,
		        COALESCE(last_opened_at, 0), created_at, updated_at
		 FROM sessions WHERE id = ?`, id,
	)

	var s types.Session
	var modelID sql.NullString
	var pinned, archived int
	var lastOpenedAt, createdAt, updatedAt int64
	err := row.Scan(&s.ID, &s.ParentSessionID, &s.Title, &modelID, &s.WorkingDir, &pinned, &archived, &s.MessageCount,
		&s.PromptTokens, &s.CompletionTokens, &s.Cost, &s.SummaryMessageID,
		&lastOpenedAt, &createdAt, &updatedAt)
	if err != nil {
		return nil, err
	}
	s.ModelID = modelID.String
	s.Pinned = pinned != 0
	s.Archived = archived != 0
	if lastOpenedAt > 0 {
		s.LastOpenedAt = time.Unix(lastOpenedAt, 0)
	}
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
	sessions, _, err := db.ListSessionsPage(SessionListOptions{IncludeArchived: true, Limit: 100})
	return sessions, err
}

func (db *DB) ListSessionsPage(opts SessionListOptions) ([]types.Session, bool, error) {
	if db == nil || db.conn == nil {
		return nil, false, fmt.Errorf("database is not connected")
	}
	limit := opts.Limit
	if limit <= 0 {
		limit = 100
	}
	if limit > 200 {
		limit = 200
	}
	offset := opts.Offset
	if offset < 0 {
		offset = 0
	}
	where := []string{"parent_session_id IS NULL"}
	args := make([]any, 0, 8)
	if workingDir := strings.TrimSpace(opts.WorkingDir); workingDir != "" {
		where = append(where, "(working_dir = ? OR working_dir IS NULL OR working_dir = '')")
		args = append(args, workingDir)
	}
	if opts.ArchivedOnly {
		where = append(where, "COALESCE(archived, 0) = 1")
	} else if !opts.IncludeArchived {
		where = append(where, "COALESCE(archived, 0) = 0")
	}
	if query := strings.TrimSpace(opts.Query); query != "" {
		like := "%" + query + "%"
		where = append(where, `(title LIKE ? OR COALESCE(model_id, '') LIKE ? OR EXISTS (
			SELECT 1 FROM messages m WHERE m.session_id = sessions.id AND m.parts LIKE ? LIMIT 1
		))`)
		args = append(args, like, like, like)
	}
	args = append(args, limit+1, offset)
	// #nosec G202 -- where only contains fixed SQL fragments selected above; all user values stay parameterized.
	rows, err := db.conn.Query(
		`SELECT id, parent_session_id, title, model_id, COALESCE(working_dir, ''),
		        COALESCE(pinned, 0), COALESCE(archived, 0), message_count,
		        prompt_tokens, completion_tokens, cost, summary_message_id,
		        COALESCE(last_opened_at, 0), created_at, updated_at
		 FROM sessions WHERE `+strings.Join(where, " AND ")+`
		 ORDER BY COALESCE(pinned, 0) DESC,
		          CASE WHEN COALESCE(last_opened_at, 0) > 0 THEN last_opened_at ELSE updated_at END DESC,
		          updated_at DESC,
		          created_at DESC
		 LIMIT ? OFFSET ?`,
		args...,
	)
	if err != nil {
		return nil, false, err
	}
	defer func() { _ = rows.Close() }()

	var sessions []types.Session
	for rows.Next() {
		var s types.Session
		var modelID sql.NullString
		var pinned, archived int
		var lastOpenedAt, createdAt, updatedAt int64
		if err := rows.Scan(&s.ID, &s.ParentSessionID, &s.Title, &modelID, &s.WorkingDir, &pinned, &archived, &s.MessageCount,
			&s.PromptTokens, &s.CompletionTokens, &s.Cost, &s.SummaryMessageID,
			&lastOpenedAt, &createdAt, &updatedAt); err != nil {
			return nil, false, err
		}
		s.ModelID = modelID.String
		s.Pinned = pinned != 0
		s.Archived = archived != 0
		if lastOpenedAt > 0 {
			s.LastOpenedAt = time.Unix(lastOpenedAt, 0)
		}
		s.CreatedAt = time.Unix(createdAt, 0)
		s.UpdatedAt = time.Unix(updatedAt, 0)
		sessions = append(sessions, s)
	}
	if err := rows.Err(); err != nil {
		return nil, false, err
	}
	hasMore := len(sessions) > limit
	if hasMore {
		sessions = sessions[:limit]
	}
	return sessions, hasMore, nil
}

func (db *DB) LatestOpenedSession(opts SessionListOptions) (*types.Session, error) {
	if db == nil || db.conn == nil {
		return nil, fmt.Errorf("database is not connected")
	}
	where := []string{"parent_session_id IS NULL", "COALESCE(archived, 0) = 0"}
	args := make([]any, 0, 4)
	orderPrefix := ""
	if workingDir := strings.TrimSpace(opts.WorkingDir); workingDir != "" {
		where = append(where, "(working_dir = ? OR working_dir IS NULL OR working_dir = '')")
		args = append(args, workingDir)
		orderPrefix = "CASE WHEN working_dir = ? THEN 0 ELSE 1 END, "
		args = append(args, workingDir)
	}
	// #nosec G202 -- where and orderPrefix only contain fixed SQL fragments; workingDir remains parameterized.
	row := db.conn.QueryRow(
		`SELECT id, parent_session_id, title, model_id, COALESCE(working_dir, ''),
		        COALESCE(pinned, 0), COALESCE(archived, 0), message_count,
		        prompt_tokens, completion_tokens, cost, summary_message_id,
		        COALESCE(last_opened_at, 0), created_at, updated_at
		 FROM sessions WHERE `+strings.Join(where, " AND ")+`
		 ORDER BY `+orderPrefix+`
		          CASE WHEN COALESCE(last_opened_at, 0) > 0 THEN last_opened_at ELSE updated_at END DESC,
		          updated_at DESC,
		          created_at DESC
		 LIMIT 1`,
		args...,
	)
	var s types.Session
	var modelID sql.NullString
	var pinned, archived int
	var lastOpenedAt, createdAt, updatedAt int64
	err := row.Scan(&s.ID, &s.ParentSessionID, &s.Title, &modelID, &s.WorkingDir, &pinned, &archived, &s.MessageCount,
		&s.PromptTokens, &s.CompletionTokens, &s.Cost, &s.SummaryMessageID,
		&lastOpenedAt, &createdAt, &updatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	s.ModelID = modelID.String
	s.Pinned = pinned != 0
	s.Archived = archived != 0
	if lastOpenedAt > 0 {
		s.LastOpenedAt = time.Unix(lastOpenedAt, 0)
	}
	s.CreatedAt = time.Unix(createdAt, 0)
	s.UpdatedAt = time.Unix(updatedAt, 0)
	return &s, nil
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

func (db *DB) UpdateSessionMeta(sessionID string, patch SessionUpdatePatch) error {
	if db == nil || db.conn == nil {
		return fmt.Errorf("database is not connected")
	}
	sessionID = strings.TrimSpace(sessionID)
	if sessionID == "" {
		return fmt.Errorf("sessionID is required")
	}
	sets := make([]string, 0, 5)
	args := make([]any, 0, 6)
	if patch.WorkingDir != nil {
		sets = append(sets, "working_dir = ?")
		args = append(args, strings.TrimSpace(*patch.WorkingDir))
	}
	if patch.Pinned != nil {
		sets = append(sets, "pinned = ?")
		if *patch.Pinned {
			args = append(args, 1)
		} else {
			args = append(args, 0)
		}
	}
	if patch.Archived != nil {
		sets = append(sets, "archived = ?")
		if *patch.Archived {
			args = append(args, 1)
		} else {
			args = append(args, 0)
		}
	}
	if patch.LastOpenedAt != nil {
		sets = append(sets, "last_opened_at = ?")
		args = append(args, patch.LastOpenedAt.Unix())
	}
	if len(sets) == 0 {
		return nil
	}
	sets = append(sets, "updated_at = ?")
	args = append(args, time.Now().Unix(), sessionID)
	_, err := db.executeWrite(
		`UPDATE sessions SET `+strings.Join(sets, ", ")+` WHERE id = ?`,
		args...,
	)
	if err != nil {
		return fmt.Errorf("更新会话元数据失败: %w", err)
	}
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
