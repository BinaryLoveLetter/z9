package db

import (
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/alaric-ai/alaric/internal/goal"
	"github.com/alaric-ai/alaric/internal/types"
	"github.com/alaric-ai/alaric/internal/vault"

	_ "modernc.org/sqlite"
)

// ============================================================================
// SQLite 数据库层 — 会话 + 消息持久化
// 参考: OpenCode internal/db/ (connect.go + sql/)
// ============================================================================

// DB 数据库封装
type DB struct {
	conn    *sql.DB
	eventMu sync.Mutex
}

// Connect 连接数据库并初始化表
func Connect(dataDir string) (*DB, error) {
	if err := os.MkdirAll(dataDir, 0700); err != nil {
		return nil, fmt.Errorf("创建数据目录失败: %w", err)
	}

	dbPath := filepath.Join(dataDir, "alaric.db")
	conn, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("打开数据库失败: %w", err)
	}

	// 性能设置
	conn.Exec("PRAGMA journal_mode = WAL")
	conn.Exec("PRAGMA foreign_keys = ON")
	conn.Exec("PRAGMA synchronous = NORMAL")

	db := &DB{conn: conn}
	if err := db.migrate(); err != nil {
		return nil, fmt.Errorf("数据库迁移失败: %w", err)
	}

	return db, nil
}

// Close 关闭数据库连接
func (db *DB) Close() error {
	return db.conn.Close()
}

// Conn 返回原始连接（供高级操作使用）
func (db *DB) Conn() *sql.DB {
	return db.conn
}

// ============================================================================
// migrate — 自动建表
// ============================================================================

func (db *DB) migrate() error {
	migrations := []string{
		`CREATE TABLE IF NOT EXISTS sessions (
			id                 TEXT PRIMARY KEY,
			parent_session_id  TEXT,
			title              TEXT,
			message_count      INTEGER DEFAULT 0,
			prompt_tokens      INTEGER DEFAULT 0,
			completion_tokens  INTEGER DEFAULT 0,
			cost               REAL DEFAULT 0.0,
			summary_message_id TEXT,
			created_at         INTEGER NOT NULL,
			updated_at         INTEGER NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS messages (
			id          TEXT PRIMARY KEY,
			session_id  TEXT NOT NULL,
			role        TEXT NOT NULL,
			parts       TEXT NOT NULL,
			model       TEXT,
			created_at  INTEGER NOT NULL,
			updated_at  INTEGER NOT NULL,
			FOREIGN KEY (session_id) REFERENCES sessions(id) ON DELETE CASCADE
		)`,
		`CREATE INDEX IF NOT EXISTS idx_messages_session ON messages(session_id)`,
		`CREATE INDEX IF NOT EXISTS idx_sessions_created ON sessions(created_at DESC)`,
		`CREATE TABLE IF NOT EXISTS session_events (
			id          TEXT PRIMARY KEY,
			session_id  TEXT NOT NULL,
			thread_id   TEXT,
			type        TEXT NOT NULL,
			position    INTEGER NOT NULL,
			data        TEXT NOT NULL,
			created_at  INTEGER NOT NULL,
			FOREIGN KEY (session_id) REFERENCES sessions(id) ON DELETE CASCADE,
			UNIQUE(session_id, position)
		)`,
		`CREATE INDEX IF NOT EXISTS idx_session_events_session_pos ON session_events(session_id, position)`,
		`CREATE INDEX IF NOT EXISTS idx_session_events_thread ON session_events(session_id, thread_id, position)`,
		`CREATE INDEX IF NOT EXISTS idx_session_events_type ON session_events(session_id, type, position)`,
		`CREATE TABLE IF NOT EXISTS session_permissions (
			session_id      TEXT NOT NULL,
			permission_hash TEXT NOT NULL,
			created_at      INTEGER NOT NULL,
			PRIMARY KEY (session_id, permission_hash),
			FOREIGN KEY (session_id) REFERENCES sessions(id) ON DELETE CASCADE
		)`,
		`CREATE INDEX IF NOT EXISTS idx_session_permissions_session ON session_permissions(session_id)`,
		`CREATE TABLE IF NOT EXISTS agent_threads (
			id              TEXT PRIMARY KEY,
			session_id      TEXT NOT NULL,
			thread_id       TEXT NOT NULL,
			agent_name      TEXT NOT NULL,
			agent_role      TEXT NOT NULL,
			parent_thread_id TEXT,
			status          TEXT NOT NULL DEFAULT 'pending',
			result_summary  TEXT,
			error_message   TEXT,
			created_at      INTEGER NOT NULL,
			updated_at      INTEGER NOT NULL,
			FOREIGN KEY (session_id) REFERENCES sessions(id) ON DELETE CASCADE
		)`,
		`CREATE INDEX IF NOT EXISTS idx_agent_threads_session ON agent_threads(session_id)`,
		`CREATE INDEX IF NOT EXISTS idx_agent_threads_parent ON agent_threads(session_id, parent_thread_id)`,
		`CREATE TABLE IF NOT EXISTS goals (
			id               TEXT PRIMARY KEY,
			session_id       TEXT,
			description      TEXT NOT NULL,
			status           TEXT NOT NULL,
			turn_count       INTEGER DEFAULT 0,
			token_count      INTEGER DEFAULT 0,
			token_budget     INTEGER DEFAULT 0,
			wall_clock_ms    INTEGER DEFAULT 0,
			time_budget_ms   INTEGER DEFAULT 0,
			started_at       INTEGER NOT NULL,
			last_active_at   INTEGER NOT NULL,
			parent_id        TEXT,
			checkpoint_data  TEXT,
			checkpoint_token INTEGER DEFAULT 0,
			steps_json       TEXT,
			created_at       INTEGER NOT NULL,
			updated_at       INTEGER NOT NULL,
			FOREIGN KEY (session_id) REFERENCES sessions(id) ON DELETE SET NULL
		)`,
		`CREATE INDEX IF NOT EXISTS idx_goals_session ON goals(session_id)`,
		`CREATE INDEX IF NOT EXISTS idx_goals_updated ON goals(updated_at DESC)`,
		`CREATE TABLE IF NOT EXISTS environment_profiles (
			id               TEXT PRIMARY KEY,
			name             TEXT NOT NULL,
			description      TEXT,
			working_dir      TEXT NOT NULL,
			sandbox_level    TEXT NOT NULL DEFAULT 'platform',
			network_allowed  INTEGER NOT NULL DEFAULT 1,
			readable_paths   TEXT,
			writable_paths   TEXT,
			denied_paths     TEXT,
			allowed_commands TEXT,
			denied_commands  TEXT,
			max_file_size    INTEGER DEFAULT 0,
			timeout          INTEGER DEFAULT 30000,
			package_managers TEXT,
			is_active        INTEGER NOT NULL DEFAULT 0,
			created_at       INTEGER NOT NULL,
			updated_at       INTEGER NOT NULL
		)`,
		`CREATE INDEX IF NOT EXISTS idx_env_profiles_active ON environment_profiles(is_active)`,
		`CREATE TABLE IF NOT EXISTS vault_entries (
			id            TEXT PRIMARY KEY,
			provider      TEXT NOT NULL,
			env_var_name  TEXT,
			scope         TEXT NOT NULL DEFAULT 'provider',
			source        TEXT NOT NULL DEFAULT 'unknown',
			status        TEXT NOT NULL DEFAULT 'missing',
			description   TEXT,
			created_at    INTEGER NOT NULL,
			updated_at    INTEGER NOT NULL
		)`,
		`CREATE INDEX IF NOT EXISTS idx_vault_entries_provider ON vault_entries(provider)`,
		`CREATE INDEX IF NOT EXISTS idx_vault_entries_scope ON vault_entries(scope)`,
		`CREATE TABLE IF NOT EXISTS usage_logs (
			id              INTEGER PRIMARY KEY AUTOINCREMENT,
			session_id      TEXT NOT NULL,
			model           TEXT NOT NULL DEFAULT '',
			input_tokens    INTEGER DEFAULT 0,
			output_tokens   INTEGER DEFAULT 0,
			cache_read      INTEGER DEFAULT 0,
			cache_create    INTEGER DEFAULT 0,
			cost            REAL DEFAULT 0.0,
			created_at      INTEGER NOT NULL,
			FOREIGN KEY (session_id) REFERENCES sessions(id) ON DELETE CASCADE
		)`,
		`CREATE INDEX IF NOT EXISTS idx_usage_logs_session ON usage_logs(session_id)`,
		`CREATE INDEX IF NOT EXISTS idx_usage_logs_date ON usage_logs(created_at)`,
		`CREATE TABLE IF NOT EXISTS chronicle (
			id             INTEGER PRIMARY KEY AUTOINCREMENT,
			content        TEXT NOT NULL,
			category       TEXT NOT NULL DEFAULT '',
			source_session TEXT NOT NULL DEFAULT '',
			importance     INTEGER NOT NULL DEFAULT 0,
			verified       INTEGER NOT NULL DEFAULT 0,
			created_at     INTEGER NOT NULL
		)`,
		`CREATE INDEX IF NOT EXISTS idx_chronicle_category ON chronicle(category, importance DESC, created_at DESC)`,
		// FTS5 full-text search for messages
		`CREATE VIRTUAL TABLE IF NOT EXISTS messages_fts USING fts5(
		content, session_id UNINDEXED, role UNINDEXED, message_id UNINDEXED,
		tokenize='unicode61', prefix='2,3'
	)`,
		// FTS5 trigram for CJK
		`CREATE VIRTUAL TABLE IF NOT EXISTS messages_fts_trigram USING fts5(
		content, session_id UNINDEXED, role UNINDEXED, message_id UNINDEXED,
		tokenize='trigram'
	)`,
	}

	for _, m := range migrations {
		if _, err := db.conn.Exec(m); err != nil {
			return fmt.Errorf("迁移失败: %w\nSQL: %s", err, m)
		}
	}
	if err := db.ensureColumn("goals", "steps_json", "TEXT"); err != nil {
		return err
	}
	if err := db.ensureColumn("goals", "outcome_description", "TEXT"); err != nil {
		return err
	}
	if err := db.ensureColumn("goals", "rubric_json", "TEXT"); err != nil {
		return err
	}
	if err := db.ensureColumn("goals", "max_iterations", "INTEGER"); err != nil {
		return err
	}
	if err := db.ensureColumn("goals", "iteration_count", "INTEGER"); err != nil {
		return err
	}
	if err := db.ensureColumn("goals", "evaluation_json", "TEXT"); err != nil {
		return err
	}
	if err := db.ensureColumn("session_events", "processed_at", "INTEGER"); err != nil {
		return err
	}
	if err := db.ensureTrigramFTSMessageColumns(); err != nil {
		return err
	}
	return nil
}

func (db *DB) ensureColumn(table, column, definition string) error {
	if !safeSQLIdent(table) || !safeSQLIdent(column) || !safeSQLColumnDefinition(definition) {
		return fmt.Errorf("unsafe schema migration identifier")
	}
	rows, err := db.conn.Query(fmt.Sprintf("PRAGMA table_info(%s)", table))
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var (
			cid        int
			name       string
			columnType string
			notNull    int
			defaultVal sql.NullString
			pk         int
		)
		if err := rows.Scan(&cid, &name, &columnType, &notNull, &defaultVal, &pk); err != nil {
			return err
		}
		if name == column {
			return nil
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	_, err = db.conn.Exec(fmt.Sprintf("ALTER TABLE %s ADD COLUMN %s %s", table, column, definition))
	if err != nil {
		return fmt.Errorf("add column %s.%s failed: %w", table, column, err)
	}
	return nil
}

func safeSQLIdent(value string) bool {
	if value == "" {
		return false
	}
	for i, r := range value {
		if r == '_' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || i > 0 && r >= '0' && r <= '9' {
			continue
		}
		return false
	}
	return true
}

func safeSQLColumnDefinition(definition string) bool {
	if strings.TrimSpace(definition) == "" || strings.ContainsAny(definition, ";'\"`") || strings.Contains(definition, "--") || strings.Contains(definition, "/*") {
		return false
	}
	for _, part := range strings.Fields(definition) {
		if !safeSQLIdent(part) && part != "(" && part != ")" {
			return false
		}
	}
	return true
}

func (db *DB) ensureTrigramFTSMessageColumns() error {
	rows, err := db.conn.Query("PRAGMA table_info(messages_fts_trigram)")
	if err != nil {
		return err
	}
	defer rows.Close()
	columns := map[string]bool{}
	for rows.Next() {
		var (
			cid        int
			name       string
			columnType string
			notNull    int
			defaultVal sql.NullString
			pk         int
		)
		if err := rows.Scan(&cid, &name, &columnType, &notNull, &defaultVal, &pk); err != nil {
			return err
		}
		columns[name] = true
	}
	if err := rows.Err(); err != nil {
		return err
	}
	if columns["session_id"] && columns["message_id"] {
		return nil
	}
	if _, err := db.conn.Exec(`DROP TABLE IF EXISTS messages_fts_trigram`); err != nil {
		return fmt.Errorf("drop legacy messages_fts_trigram failed: %w", err)
	}
	if _, err := db.conn.Exec(`CREATE VIRTUAL TABLE IF NOT EXISTS messages_fts_trigram USING fts5(
		content, session_id UNINDEXED, role UNINDEXED, message_id UNINDEXED,
		tokenize='trigram'
	)`); err != nil {
		return fmt.Errorf("recreate messages_fts_trigram failed: %w", err)
	}
	rows, err = db.conn.Query(`SELECT id, session_id, role, parts FROM messages`)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var id, sessionID, role, partsJSON string
		if err := rows.Scan(&id, &sessionID, &role, &partsJSON); err != nil {
			return err
		}
		parts, err := unmarshalParts(partsJSON)
		if err != nil {
			continue
		}
		msg := &types.Message{ID: id, SessionID: sessionID, Role: types.MessageRole(role), Parts: parts}
		db.SyncToFTS(id, sessionID, role, extractMessageText(msg))
	}
	return rows.Err()
}

// ============================================================================
// Session CRUD
// ============================================================================

// CreateSession 创建会话
func (db *DB) CreateSession(parentID *string, title string) (*types.Session, error) {
	now := time.Now().Unix()
	id := newUUID()

	_, err := db.conn.Exec(
		`INSERT INTO sessions (id, parent_session_id, title, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?)`,
		id, parentID, title, now, now,
	)
	if err != nil {
		return nil, fmt.Errorf("创建会话失败: %w", err)
	}

	return &types.Session{
		ID:              id,
		ParentSessionID: parentID,
		Title:           title,
		CreatedAt:       time.Unix(now, 0),
		UpdatedAt:       time.Unix(now, 0),
	}, nil
}

// GetSession 获取会话
func (db *DB) GetSession(id string) (*types.Session, error) {
	row := db.conn.QueryRow(
		`SELECT id, parent_session_id, title, message_count,
		        prompt_tokens, completion_tokens, cost, summary_message_id,
		        created_at, updated_at
		 FROM sessions WHERE id = ?`, id,
	)

	var s types.Session
	var createdAt, updatedAt int64
	err := row.Scan(&s.ID, &s.ParentSessionID, &s.Title, &s.MessageCount,
		&s.PromptTokens, &s.CompletionTokens, &s.Cost, &s.SummaryMessageID,
		&createdAt, &updatedAt)
	if err != nil {
		return nil, err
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

// ListSessions 列出所有顶级会话
func (db *DB) ListSessions() ([]types.Session, error) {
	rows, err := db.conn.Query(
		`SELECT id, parent_session_id, title, message_count,
		        prompt_tokens, completion_tokens, cost, summary_message_id,
		        created_at, updated_at
		 FROM sessions WHERE parent_session_id IS NULL
		 ORDER BY created_at DESC LIMIT 100`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var sessions []types.Session
	for rows.Next() {
		var s types.Session
		var createdAt, updatedAt int64
		if err := rows.Scan(&s.ID, &s.ParentSessionID, &s.Title, &s.MessageCount,
			&s.PromptTokens, &s.CompletionTokens, &s.Cost, &s.SummaryMessageID,
			&createdAt, &updatedAt); err != nil {
			return nil, err
		}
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
func (db *DB) ClearMessages(sessionID string) error {
	now := time.Now().Unix()
	if _, err := db.conn.Exec("DELETE FROM messages WHERE session_id = ?", sessionID); err != nil {
		return err
	}
	_, err := db.conn.Exec(
		`UPDATE sessions SET message_count=0, prompt_tokens=0, completion_tokens=0, updated_at=? WHERE id=?`,
		now, sessionID,
	)
	return err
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

// ============================================================================
// Goal CRUD
// ============================================================================

// GoalRecord carries a persisted goal plus the session it belongs to.
type GoalRecord struct {
	Goal      *goal.Goal
	SessionID string
	CreatedAt time.Time
	UpdatedAt time.Time
}

// SaveGoal upserts a goal snapshot and associates it with the creating session.
func (db *DB) SaveGoal(g *goal.Goal, sessionID string) error {
	if db == nil || db.conn == nil {
		return fmt.Errorf("database is not connected")
	}
	if g == nil || g.ID == "" {
		return fmt.Errorf("goal is required")
	}
	snap := g.Snapshot()
	now := time.Now().Unix()
	startedAt := snap.Accounting.StartedAt
	if startedAt.IsZero() {
		startedAt = time.Unix(now, 0)
	}
	lastActiveAt := snap.Accounting.LastActiveAt
	if lastActiveAt.IsZero() {
		lastActiveAt = startedAt
	}
	stepsJSON, err := marshalGoalSteps(snap.Steps)
	if err != nil {
		return err
	}
	rubricJSON, err := marshalRubric(snap.Rubric)
	if err != nil {
		return err
	}
	evalJSON, err := marshalEvaluation(snap.EvaluationResult)
	if err != nil {
		return err
	}

	_, err = db.conn.Exec(
		`INSERT INTO goals (
			id, session_id, description, status, turn_count, token_count,
			token_budget, wall_clock_ms, time_budget_ms, started_at,
			last_active_at, parent_id, checkpoint_data, checkpoint_token,
			steps_json, outcome_description, rubric_json, max_iterations,
			iteration_count, evaluation_json, created_at, updated_at
		 ) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		 ON CONFLICT(id) DO UPDATE SET
		   session_id=COALESCE(excluded.session_id, goals.session_id),
		   description=excluded.description,
		   status=excluded.status,
		   turn_count=excluded.turn_count,
		   token_count=excluded.token_count,
		   token_budget=excluded.token_budget,
		   wall_clock_ms=excluded.wall_clock_ms,
		   time_budget_ms=excluded.time_budget_ms,
		   started_at=excluded.started_at,
		   last_active_at=excluded.last_active_at,
		   parent_id=excluded.parent_id,
		   checkpoint_data=excluded.checkpoint_data,
		   checkpoint_token=excluded.checkpoint_token,
		   steps_json=excluded.steps_json,
		   outcome_description=excluded.outcome_description,
		   rubric_json=excluded.rubric_json,
		   max_iterations=excluded.max_iterations,
		   iteration_count=excluded.iteration_count,
		   evaluation_json=excluded.evaluation_json,
		   updated_at=excluded.updated_at`,
		snap.ID,
		nullableString(sessionID),
		snap.Description,
		string(snap.Status),
		int64(snap.Accounting.TurnCount),
		int64(snap.Accounting.TokenCount),
		int64(snap.Accounting.TokenBudget),
		snap.Accounting.WallClock.Milliseconds(),
		snap.Accounting.TimeBudget.Milliseconds(),
		startedAt.Unix(),
		lastActiveAt.Unix(),
		nullableString(snap.ParentID),
		nullableString(snap.CheckpointData),
		int64(snap.CheckpointToken),
		nullableString(stepsJSON),
		nullableString(snap.OutcomeDescription),
		nullableString(rubricJSON),
		int64(snap.MaxIterations),
		int64(snap.IterationCount),
		nullableString(evalJSON),
		now,
		now,
	)
	if err != nil {
		return fmt.Errorf("保存 Goal 失败: %w", err)
	}
	return nil
}

// GetGoal loads one persisted goal by id.
func (db *DB) GetGoal(id string) (*GoalRecord, error) {
	if db == nil || db.conn == nil {
		return nil, fmt.Errorf("database is not connected")
	}
	row := db.conn.QueryRow(
		`SELECT id, session_id, description, status, turn_count, token_count,
		        token_budget, wall_clock_ms, time_budget_ms, started_at,
		        last_active_at, parent_id, checkpoint_data, checkpoint_token,
		        steps_json, outcome_description, rubric_json, max_iterations,
		        iteration_count, evaluation_json, created_at, updated_at
		 FROM goals WHERE id = ?`,
		id,
	)
	return scanGoalRecord(row)
}

// ListGoals returns persisted goals ordered by most recently updated first.
func (db *DB) ListGoals() ([]GoalRecord, error) {
	if db == nil || db.conn == nil {
		return nil, fmt.Errorf("database is not connected")
	}
	rows, err := db.conn.Query(
		`SELECT id, session_id, description, status, turn_count, token_count,
		        token_budget, wall_clock_ms, time_budget_ms, started_at,
		        last_active_at, parent_id, checkpoint_data, checkpoint_token,
		        steps_json, outcome_description, rubric_json, max_iterations,
		        iteration_count, evaluation_json, created_at, updated_at
		 FROM goals ORDER BY updated_at DESC LIMIT 200`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var goals []GoalRecord
	for rows.Next() {
		rec, err := scanGoalRecord(rows)
		if err != nil {
			return nil, err
		}
		goals = append(goals, *rec)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return goals, nil
}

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
		event.ID = newUUID()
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

	tx, err := db.conn.Begin()
	if err != nil {
		return 0, err
	}

	var pos int64
	row := tx.QueryRow(`SELECT COALESCE(MAX(position), 0) + 1 FROM session_events WHERE session_id = ?`, event.SessionID)
	if err := row.Scan(&pos); err != nil {
		tx.Rollback()
		return 0, err
	}
	_, err = tx.Exec(
		`INSERT INTO session_events (id, session_id, thread_id, type, position, data, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		event.ID, event.SessionID, nullableString(event.ThreadID), string(event.Type), pos, string(data), now,
	)
	if err != nil {
		tx.Rollback()
		return 0, fmt.Errorf("append session event failed: %w", err)
	}
	if _, err := tx.Exec(`UPDATE sessions SET updated_at = ? WHERE id = ?`, now, event.SessionID); err != nil {
		tx.Rollback()
		return 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	event.Position = pos
	event.CreatedAt = time.Unix(now, 0)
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
	defer rows.Close()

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
	defer rows.Close()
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

// ============================================================================
// Agent Thread CRUD
// ============================================================================

// CreateAgentThread 创建 Agent 线程记录
func (db *DB) CreateAgentThread(thread *types.AgentThread) error {
	if thread.ID == "" {
		thread.ID = newUUID()
	}
	now := time.Now().Unix()
	thread.CreatedAt = time.Unix(now, 0)
	thread.UpdatedAt = time.Unix(now, 0)
	if thread.Status == "" {
		thread.Status = types.AgentThreadPending
	}
	_, err := db.conn.Exec(
		`INSERT INTO agent_threads (id, session_id, thread_id, agent_name, agent_role, parent_thread_id, status, result_summary, error_message, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		thread.ID, thread.SessionID, thread.ThreadID, thread.AgentName, thread.AgentRole,
		nullableString(thread.ParentThreadID), string(thread.Status),
		nullableString(thread.ResultSummary), nullableString(thread.ErrorMessage),
		now, now,
	)
	if err != nil {
		return fmt.Errorf("create agent thread failed: %w", err)
	}
	return nil
}

// UpdateAgentThreadStatus 更新 Agent 线程状态
func (db *DB) UpdateAgentThreadStatus(threadID string, status types.AgentThreadStatus, resultSummary, errorMessage string) error {
	now := time.Now().Unix()
	_, err := db.conn.Exec(
		`UPDATE agent_threads SET status = ?, result_summary = ?, error_message = ?, updated_at = ? WHERE id = ?`,
		string(status), nullableString(resultSummary), nullableString(errorMessage), now, threadID,
	)
	if err != nil {
		return fmt.Errorf("update agent thread status failed: %w", err)
	}
	return nil
}

// GetAgentThread 查询单个 Agent 线程记录
func (db *DB) GetAgentThread(id string) (*types.AgentThread, error) {
	row := db.conn.QueryRow(
		`SELECT id, session_id, thread_id, agent_name, agent_role, COALESCE(parent_thread_id, ''), status,
		        COALESCE(result_summary, ''), COALESCE(error_message, ''), created_at, updated_at
		 FROM agent_threads WHERE id = ?`, id,
	)
	t, err := scanAgentThread(row)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

// ListAgentThreads 查询会话下所有 Agent 线程
func (db *DB) ListAgentThreads(sessionID string) ([]types.AgentThread, error) {
	rows, err := db.conn.Query(
		`SELECT id, session_id, thread_id, agent_name, agent_role, COALESCE(parent_thread_id, ''), status,
		        COALESCE(result_summary, ''), COALESCE(error_message, ''), created_at, updated_at
		 FROM agent_threads WHERE session_id = ? ORDER BY created_at ASC`, sessionID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var threads []types.AgentThread
	for rows.Next() {
		t, err := scanAgentThread(rows)
		if err != nil {
			return nil, err
		}
		threads = append(threads, t)
	}
	return threads, rows.Err()
}

// ============================================================================
// Environment Profile CRUD
// ============================================================================

// SaveEnvironmentProfile 创建或更新环境配置
func (db *DB) SaveEnvironmentProfile(p *types.EnvironmentProfile) error {
	if db == nil || db.conn == nil {
		return fmt.Errorf("database is not connected")
	}
	if p.ID == "" {
		p.ID = newUUID()
	}
	now := time.Now().Unix()
	p.UpdatedAt = time.Unix(now, 0)
	if p.CreatedAt.IsZero() {
		p.CreatedAt = time.Unix(now, 0)
	}

	readableJSON, _ := json.Marshal(p.ReadablePaths)
	writableJSON, _ := json.Marshal(p.WritablePaths)
	deniedJSON, _ := json.Marshal(p.DeniedPaths)
	allowedCmdJSON, _ := json.Marshal(p.AllowedCommands)
	deniedCmdJSON, _ := json.Marshal(p.DeniedCommands)
	pkgMgrJSON, _ := json.Marshal(p.PackageManagers)

	activeInt := int64(0)
	if p.IsActive {
		activeInt = 1
	}

	_, err := db.conn.Exec(
		`INSERT INTO environment_profiles (
			id, name, description, working_dir, sandbox_level, network_allowed,
			readable_paths, writable_paths, denied_paths, allowed_commands,
			denied_commands, max_file_size, timeout, package_managers,
			is_active, created_at, updated_at
		 ) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		 ON CONFLICT(id) DO UPDATE SET
		   name=excluded.name, description=excluded.description,
		   working_dir=excluded.working_dir, sandbox_level=excluded.sandbox_level,
		   network_allowed=excluded.network_allowed,
		   readable_paths=excluded.readable_paths, writable_paths=excluded.writable_paths,
		   denied_paths=excluded.denied_paths, allowed_commands=excluded.allowed_commands,
		   denied_commands=excluded.denied_commands, max_file_size=excluded.max_file_size,
		   timeout=excluded.timeout, package_managers=excluded.package_managers,
		   is_active=excluded.is_active, updated_at=excluded.updated_at`,
		p.ID, p.Name, nullableString(p.Description), p.WorkingDir,
		string(p.SandboxLevel), boolToInt(p.NetworkAllowed),
		string(readableJSON), string(writableJSON), string(deniedJSON),
		string(allowedCmdJSON), string(deniedCmdJSON),
		p.MaxFileSize, p.Timeout, string(pkgMgrJSON),
		activeInt, now, now,
	)
	if err != nil {
		return fmt.Errorf("save environment profile failed: %w", err)
	}
	return nil
}

// GetEnvironmentProfile 按 ID 获取环境配置
func (db *DB) GetEnvironmentProfile(id string) (*types.EnvironmentProfile, error) {
	row := db.conn.QueryRow(
		`SELECT id, name, description, working_dir, sandbox_level, network_allowed,
		        readable_paths, writable_paths, denied_paths, allowed_commands,
		        denied_commands, max_file_size, timeout, package_managers,
		        is_active, created_at, updated_at
		 FROM environment_profiles WHERE id = ?`, id)
	return scanEnvironmentProfile(row)
}

// ListEnvironmentProfiles 列出所有环境配置
func (db *DB) ListEnvironmentProfiles() ([]types.EnvironmentProfile, error) {
	rows, err := db.conn.Query(
		`SELECT id, name, description, working_dir, sandbox_level, network_allowed,
		        readable_paths, writable_paths, denied_paths, allowed_commands,
		        denied_commands, max_file_size, timeout, package_managers,
		        is_active, created_at, updated_at
		 FROM environment_profiles ORDER BY created_at ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var profiles []types.EnvironmentProfile
	for rows.Next() {
		p, err := scanEnvironmentProfile(rows)
		if err != nil {
			return nil, err
		}
		profiles = append(profiles, *p)
	}
	return profiles, rows.Err()
}

// GetActiveEnvironmentProfile 获取当前激活的环境配置
func (db *DB) GetActiveEnvironmentProfile() (*types.EnvironmentProfile, error) {
	row := db.conn.QueryRow(
		`SELECT id, name, description, working_dir, sandbox_level, network_allowed,
		        readable_paths, writable_paths, denied_paths, allowed_commands,
		        denied_commands, max_file_size, timeout, package_managers,
		        is_active, created_at, updated_at
		 FROM environment_profiles WHERE is_active = 1 LIMIT 1`)
	return scanEnvironmentProfile(row)
}

// ActivateEnvironmentProfile 激活指定 profile（取消其他激活）
func (db *DB) ActivateEnvironmentProfile(id string) error {
	tx, err := db.conn.Begin()
	if err != nil {
		return err
	}
	now := time.Now().Unix()
	tx.Exec(`UPDATE environment_profiles SET is_active = 0, updated_at = ?`, now)
	tx.Exec(`UPDATE environment_profiles SET is_active = 1, updated_at = ? WHERE id = ?`, now, id)
	return tx.Commit()
}

// DeleteEnvironmentProfile 删除环境配置
func (db *DB) DeleteEnvironmentProfile(id string) error {
	_, err := db.conn.Exec(`DELETE FROM environment_profiles WHERE id = ?`, id)
	return err
}

func scanEnvironmentProfile(scanner goalScanner) (*types.EnvironmentProfile, error) {
	var p types.EnvironmentProfile
	var sandboxLevel string
	var networkAllowed int64
	var description sql.NullString
	var readableJSON, writableJSON, deniedJSON string
	var allowedCmdJSON, deniedCmdJSON string
	var pkgMgrJSON string
	var isActive int64
	var createdAt, updatedAt int64

	if err := scanner.Scan(
		&p.ID, &p.Name, &description, &p.WorkingDir,
		&sandboxLevel, &networkAllowed,
		&readableJSON, &writableJSON, &deniedJSON,
		&allowedCmdJSON, &deniedCmdJSON,
		&p.MaxFileSize, &p.Timeout, &pkgMgrJSON,
		&isActive, &createdAt, &updatedAt,
	); err != nil {
		return nil, err
	}

	if description.Valid {
		p.Description = description.String
	}
	p.SandboxLevel = types.SandboxLevel(sandboxLevel)
	p.NetworkAllowed = networkAllowed == 1
	p.IsActive = isActive == 1
	p.CreatedAt = time.Unix(createdAt, 0)
	p.UpdatedAt = time.Unix(updatedAt, 0)

	json.Unmarshal([]byte(readableJSON), &p.ReadablePaths)
	json.Unmarshal([]byte(writableJSON), &p.WritablePaths)
	json.Unmarshal([]byte(deniedJSON), &p.DeniedPaths)
	json.Unmarshal([]byte(allowedCmdJSON), &p.AllowedCommands)
	json.Unmarshal([]byte(deniedCmdJSON), &p.DeniedCommands)
	json.Unmarshal([]byte(pkgMgrJSON), &p.PackageManagers)

	return &p, nil
}

func boolToInt(b bool) int64 {
	if b {
		return 1
	}
	return 0
}

// ============================================================================
// 辅助函数
// ============================================================================

func newUUID() string {
	b := make([]byte, 16)
	rand.Read(b)
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x",
		b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

func sessionPermissionHash(key string) string {
	sum := sha256.Sum256([]byte(key))
	return hex.EncodeToString(sum[:])
}

type goalScanner interface {
	Scan(dest ...any) error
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

func scanAgentThread(scanner goalScanner) (types.AgentThread, error) {
	var t types.AgentThread
	var status string
	var createdAt int64
	var updatedAt int64
	if err := scanner.Scan(&t.ID, &t.SessionID, &t.ThreadID, &t.AgentName, &t.AgentRole,
		&t.ParentThreadID, &status, &t.ResultSummary, &t.ErrorMessage,
		&createdAt, &updatedAt); err != nil {
		return t, err
	}
	t.Status = types.AgentThreadStatus(status)
	t.CreatedAt = time.Unix(createdAt, 0)
	t.UpdatedAt = time.Unix(updatedAt, 0)
	return t, nil
}

func scanGoalRecord(scanner goalScanner) (*GoalRecord, error) {
	var (
		g                  goal.Goal
		sessionID          sql.NullString
		status             string
		turnCount          int64
		tokenCount         int64
		tokenBudget        int64
		wallClockMS        int64
		timeBudgetMS       int64
		startedAt          int64
		lastActiveAt       int64
		parentID           sql.NullString
		checkpointData     sql.NullString
		checkpointToken    int64
		stepsJSON          sql.NullString
		outcomeDescription sql.NullString
		rubricJSON         sql.NullString
		maxIterations      sql.NullInt64
		iterationCount     sql.NullInt64
		evaluationJSON     sql.NullString
		createdAt          int64
		updatedAt          int64
	)
	err := scanner.Scan(
		&g.ID,
		&sessionID,
		&g.Description,
		&status,
		&turnCount,
		&tokenCount,
		&tokenBudget,
		&wallClockMS,
		&timeBudgetMS,
		&startedAt,
		&lastActiveAt,
		&parentID,
		&checkpointData,
		&checkpointToken,
		&stepsJSON,
		&outcomeDescription,
		&rubricJSON,
		&maxIterations,
		&iterationCount,
		&evaluationJSON,
		&createdAt,
		&updatedAt,
	)
	if err != nil {
		return nil, err
	}
	g.Status = goal.Status(status)
	g.Accounting = goal.Accounting{
		TurnCount:    uint32(turnCount),
		TokenCount:   uint32(tokenCount),
		TokenBudget:  uint32(tokenBudget),
		WallClock:    time.Duration(wallClockMS) * time.Millisecond,
		TimeBudget:   time.Duration(timeBudgetMS) * time.Millisecond,
		StartedAt:    time.Unix(startedAt, 0),
		LastActiveAt: time.Unix(lastActiveAt, 0),
	}
	if parentID.Valid {
		g.ParentID = parentID.String
	}
	if checkpointData.Valid {
		g.CheckpointData = checkpointData.String
	}
	g.CheckpointToken = uint32(checkpointToken)
	if outcomeDescription.Valid {
		g.OutcomeDescription = outcomeDescription.String
	}
	if rubricJSON.Valid && rubricJSON.String != "" {
		g.Rubric = unmarshalRubric(rubricJSON.String)
	}
	if maxIterations.Valid {
		g.MaxIterations = int(maxIterations.Int64)
	}
	if iterationCount.Valid {
		g.IterationCount = int(iterationCount.Int64)
	}
	if evaluationJSON.Valid && evaluationJSON.String != "" {
		g.EvaluationResult = unmarshalEvaluation(evaluationJSON.String)
	}
	var steps []goal.GoalStep
	if stepsJSON.Valid && stepsJSON.String != "" {
		var err error
		steps, err = unmarshalGoalSteps(stepsJSON.String)
		if err != nil {
			return nil, err
		}
	}
	g = *goal.FromSnapshot(goal.Snapshot{
		ID:              g.ID,
		Description:     g.Description,
		Status:          g.Status,
		Accounting:      g.Accounting,
		ParentID:        g.ParentID,
		CheckpointData:  g.CheckpointData,
		CheckpointToken: g.CheckpointToken,
		Steps:           steps,
	})

	rec := &GoalRecord{
		Goal:      &g,
		CreatedAt: time.Unix(createdAt, 0),
		UpdatedAt: time.Unix(updatedAt, 0),
	}
	if sessionID.Valid {
		rec.SessionID = sessionID.String
	}
	return rec, nil
}

func nullableString(s string) any {
	if s == "" {
		return nil
	}
	return s
}

func marshalGoalSteps(steps []goal.GoalStep) (string, error) {
	if len(steps) == 0 {
		return "", nil
	}
	data, err := json.Marshal(steps)
	if err != nil {
		return "", fmt.Errorf("serialize goal steps failed: %w", err)
	}
	return string(data), nil
}

func unmarshalGoalSteps(jsonStr string) ([]goal.GoalStep, error) {
	var steps []goal.GoalStep
	if err := json.Unmarshal([]byte(jsonStr), &steps); err != nil {
		return nil, fmt.Errorf("parse goal steps failed: %w", err)
	}
	return steps, nil
}

func marshalRubric(rubric []goal.RubricItem) (string, error) {
	if len(rubric) == 0 {
		return "", nil
	}
	b, err := json.Marshal(rubric)
	if err != nil {
		return "", fmt.Errorf("marshal rubric failed: %w", err)
	}
	return string(b), nil
}

func unmarshalRubric(jsonStr string) []goal.RubricItem {
	var rubric []goal.RubricItem
	if err := json.Unmarshal([]byte(jsonStr), &rubric); err != nil {
		return nil
	}
	return rubric
}

func marshalEvaluation(result *goal.EvaluationResult) (string, error) {
	if result == nil {
		return "", nil
	}
	b, err := json.Marshal(result)
	if err != nil {
		return "", fmt.Errorf("marshal evaluation failed: %w", err)
	}
	return string(b), nil
}

func unmarshalEvaluation(jsonStr string) *goal.EvaluationResult {
	var result goal.EvaluationResult
	if err := json.Unmarshal([]byte(jsonStr), &result); err != nil {
		return nil
	}
	return &result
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

// ============================================================================
// Vault Entry CRUD
// ============================================================================

func (db *DB) SaveVaultEntry(e *vault.CredentialEntry) error {
	if db == nil || db.conn == nil {
		return fmt.Errorf("database is not connected")
	}
	if e.ID == "" {
		e.ID = newUUID()
	}
	now := time.Now().Unix()
	e.UpdatedAt = time.Unix(now, 0)
	if e.CreatedAt.IsZero() {
		e.CreatedAt = time.Unix(now, 0)
	}

	_, err := db.conn.Exec(
		`INSERT INTO vault_entries (
			id, provider, env_var_name, scope, source, status,
			description, created_at, updated_at
		 ) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
		 ON CONFLICT(id) DO UPDATE SET
		   provider=excluded.provider, env_var_name=excluded.env_var_name,
		   scope=excluded.scope, source=excluded.source, status=excluded.status,
		   description=excluded.description, updated_at=excluded.updated_at`,
		e.ID, e.Provider, nullableString(e.EnvVarName),
		string(e.Scope), string(e.Source), string(e.Status),
		nullableString(e.Description), now, now,
	)
	if err != nil {
		return fmt.Errorf("save vault entry failed: %w", err)
	}
	return nil
}

func (db *DB) GetVaultEntry(id string) (*vault.CredentialEntry, error) {
	if db == nil || db.conn == nil {
		return nil, fmt.Errorf("database is not connected")
	}
	row := db.conn.QueryRow(
		`SELECT id, provider, env_var_name, scope, source, status,
		        description, created_at, updated_at
		 FROM vault_entries WHERE id = ?`, id)
	return scanVaultEntry(row)
}

func (db *DB) ListVaultEntries() ([]vault.CredentialEntry, error) {
	if db == nil || db.conn == nil {
		return nil, fmt.Errorf("database is not connected")
	}
	rows, err := db.conn.Query(
		`SELECT id, provider, env_var_name, scope, source, status,
		        description, created_at, updated_at
		 FROM vault_entries ORDER BY provider ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var entries []vault.CredentialEntry
	for rows.Next() {
		e, err := scanVaultEntry(rows)
		if err != nil {
			return nil, err
		}
		entries = append(entries, *e)
	}
	return entries, rows.Err()
}

func (db *DB) ListVaultEntriesByScope(scope vault.CredentialScope) ([]vault.CredentialEntry, error) {
	if db == nil || db.conn == nil {
		return nil, fmt.Errorf("database is not connected")
	}
	rows, err := db.conn.Query(
		`SELECT id, provider, env_var_name, scope, source, status,
		        description, created_at, updated_at
		 FROM vault_entries WHERE scope = ? ORDER BY provider ASC`, string(scope))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var entries []vault.CredentialEntry
	for rows.Next() {
		e, err := scanVaultEntry(rows)
		if err != nil {
			return nil, err
		}
		entries = append(entries, *e)
	}
	return entries, rows.Err()
}

func (db *DB) DeleteVaultEntry(id string) error {
	if db == nil || db.conn == nil {
		return fmt.Errorf("database is not connected")
	}
	_, err := db.conn.Exec(`DELETE FROM vault_entries WHERE id = ?`, id)
	return err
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

// SearchResult holds a full-text search result.
type SearchResult struct {
	SessionID string `json:"session_id"`
	MessageID string `json:"message_id"`
	Role      string `json:"role"`
	Content   string `json:"content"`
	Snippet   string `json:"snippet"`
	Source    string `json:"source"`
	Reason    string `json:"reason"`
}

// SearchMessages performs FTS5 full-text search across all messages.
func (db *DB) SearchMessages(query string, limit int) ([]SearchResult, error) {
	if db == nil || db.conn == nil {
		return nil, nil
	}
	if limit <= 0 {
		limit = 10
	}
	// Sanitize query: remove FTS5 special characters
	sanitized := strings.Map(func(r rune) rune {
		if r == '*' || r == '"' || r == '-' || r == '(' || r == ')' || r == ':' {
			return ' '
		}
		return r
	}, query)
	sanitized = strings.TrimSpace(sanitized)
	if sanitized == "" {
		return nil, nil
	}

	rows, err := db.conn.Query(
		`SELECT session_id, message_id, role, content, snippet, source FROM (
			SELECT session_id, message_id, role, content,
				snippet(messages_fts, 1, '<mark>', '</mark>', '...', 40) as snippet,
				'unicode' as source,
				rank
			 FROM messages_fts WHERE messages_fts MATCH ?1
			 UNION ALL
			 SELECT session_id, message_id, role, content,
				snippet(messages_fts_trigram, 1, '<mark>', '</mark>', '...', 40) as snippet,
				'trigram' as source,
				rank
			 FROM messages_fts_trigram WHERE messages_fts_trigram MATCH ?1
		) ORDER BY rank LIMIT ?2`,
		sanitized, limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []SearchResult
	for rows.Next() {
		var r SearchResult
		if err := rows.Scan(&r.SessionID, &r.MessageID, &r.Role, &r.Content, &r.Snippet, &r.Source); err != nil {
			continue
		}
		r.Reason = searchResultReason(r.Source)
		results = append(results, r)
	}
	return results, nil
}

func searchResultReason(source string) string {
	switch source {
	case "trigram":
		return "CJK trigram content match"
	case "unicode":
		return "unicode full-text content match"
	default:
		return "full-text content match"
	}
}

func extractMessageText(msg *types.Message) string {
	var sb strings.Builder
	for _, p := range msg.Parts {
		if tc, ok := p.(types.TextContent); ok {
			sb.WriteString(tc.Text)
			sb.WriteByte(' ')
		}
		if tc, ok := p.(types.ReasoningContent); ok {
			sb.WriteString(tc.Content)
			sb.WriteByte(' ')
		}
	}
	return sb.String()
}

// executeWrite wraps a write query with retry + jitter + WAL checkpoint.
var writeCount int

func (db *DB) executeWrite(query string, args ...any) (sql.Result, error) {
	if db == nil || db.conn == nil {
		return nil, fmt.Errorf("database not connected")
	}
	var lastErr error
	for attempt := 0; attempt < 3; attempt++ {
		if attempt > 0 {
			time.Sleep(time.Duration(20+attempt*30) * time.Millisecond)
		}
		result, err := db.conn.Exec(query, args...)
		if err == nil {
			writeCount++
			if writeCount%50 == 0 {
				db.conn.Exec("PRAGMA wal_checkpoint(PASSIVE)")
			}
			return result, nil
		}
		lastErr = err
	}
	return nil, lastErr
}

// encodeField serializes complex fields for SQLite storage.
func encodeField(v any) string {
	switch val := v.(type) {
	case string:
		return val
	case []byte:
		return string(val)
	default:
		data, _ := json.Marshal(v)
		return "\x00json:" + string(data)
	}
}

// decodeField deserializes a field from SQLite storage.
func decodeField(s string) any {
	if strings.HasPrefix(s, "\x00json:") {
		var v any
		if err := json.Unmarshal([]byte(s[6:]), &v); err == nil {
			return v
		}
	}
	return s
}

// WriteChronicle stores a structured memory entry.
func (db *DB) WriteChronicle(content, category, sourceSession string, importance int) error {
	if db == nil || db.conn == nil {
		return nil
	}
	_, err := db.conn.Exec(
		`INSERT INTO chronicle (content, category, source_session, importance, created_at) VALUES (?,?,?,?,?)`,
		content, category, sourceSession, importance, time.Now().Unix(),
	)
	return err
}

// GetChronicle returns chronicle entries.
func (db *DB) GetChronicle(category string, limit int) ([]map[string]any, error) {
	if db == nil || db.conn == nil {
		return nil, nil
	}
	if limit <= 0 {
		limit = 20
	}
	rows, err := db.conn.Query(
		`SELECT id, content, category, source_session, importance, verified, created_at
		 FROM chronicle WHERE (? = '' OR category = ?) ORDER BY importance DESC, created_at DESC LIMIT ?`,
		category, category, limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var results []map[string]any
	for rows.Next() {
		var id int64
		var c, cat, ss string
		var imp int
		var v bool
		var ca int64
		rows.Scan(&id, &c, &cat, &ss, &imp, &v, &ca)
		results = append(results, map[string]any{"id": id, "content": c, "category": cat, "source_session": ss, "importance": imp, "verified": v, "created_at": ca})
	}
	return results, nil
}

// SyncToFTS inserts a message into the FTS5 index.
func (db *DB) SyncToFTS(messageID, sessionID, role, content string) {
	if db == nil || db.conn == nil {
		return
	}
	db.conn.Exec(
		`INSERT OR REPLACE INTO messages_fts_trigram(rowid, content, session_id, role, message_id)
		 VALUES((SELECT rowid FROM messages_fts_trigram WHERE message_id = ?), ?, ?, ?, ?)`,
		messageID, content, sessionID, role, messageID,
	)
	db.conn.Exec(
		`INSERT OR REPLACE INTO messages_fts(rowid, content, session_id, role, message_id)
		 VALUES((SELECT rowid FROM messages_fts WHERE message_id = ?), ?, ?, ?, ?)`,
		messageID, content, sessionID, role, messageID,
	)
}

func scanVaultEntry(scanner goalScanner) (*vault.CredentialEntry, error) {
	var e vault.CredentialEntry
	var scope, source, status string
	var envVarName, description sql.NullString
	var createdAt, updatedAt int64

	if err := scanner.Scan(
		&e.ID, &e.Provider, &envVarName,
		&scope, &source, &status,
		&description, &createdAt, &updatedAt,
	); err != nil {
		return nil, err
	}

	if envVarName.Valid {
		e.EnvVarName = envVarName.String
	}
	if description.Valid {
		e.Description = description.String
	}
	e.Scope = vault.CredentialScope(scope)
	e.Source = vault.CredentialSource(source)
	e.Status = vault.CredentialStatus(status)
	e.CreatedAt = time.Unix(createdAt, 0)
	e.UpdatedAt = time.Unix(updatedAt, 0)

	return &e, nil
}
