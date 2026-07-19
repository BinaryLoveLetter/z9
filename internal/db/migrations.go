package db

import (
	"database/sql"
	"fmt"
	"strings"

	"github.com/alaric-ai/alaric/internal/types"

	_ "modernc.org/sqlite"
)

// ============================================================================
// migrate — 自动建表
// ============================================================================

func (db *DB) migrate() error {
	migrations := []string{
		`CREATE TABLE IF NOT EXISTS sessions (
			id                 TEXT PRIMARY KEY,
			parent_session_id  TEXT,
			title              TEXT,
			model_id           TEXT,
			working_dir        TEXT,
			pinned             INTEGER DEFAULT 0,
			archived           INTEGER DEFAULT 0,
			message_count      INTEGER DEFAULT 0,
			prompt_tokens      INTEGER DEFAULT 0,
			completion_tokens  INTEGER DEFAULT 0,
			cost               REAL DEFAULT 0.0,
			summary_message_id TEXT,
			last_opened_at     INTEGER DEFAULT 0,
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
		`CREATE INDEX IF NOT EXISTS idx_agent_threads_parent_thread ON agent_threads(parent_thread_id)`,
		`CREATE INDEX IF NOT EXISTS idx_agent_threads_thread_id ON agent_threads(thread_id)`,
		`CREATE TABLE IF NOT EXISTS goals (
			id               TEXT PRIMARY KEY,
			session_id       TEXT,
			description      TEXT NOT NULL,
			status           TEXT NOT NULL,
			turn_count       INTEGER DEFAULT 0,
			tool_call_count  INTEGER DEFAULT 0,
			token_count      INTEGER DEFAULT 0,
			token_budget     INTEGER DEFAULT 0,
			wall_clock_ms    INTEGER DEFAULT 0,
			time_budget_ms   INTEGER DEFAULT 0,
			started_at       INTEGER NOT NULL,
			last_active_at   INTEGER NOT NULL,
			parent_id        TEXT,
			checkpoint_data  TEXT,
			checkpoint_token INTEGER DEFAULT 0,
			last_run_id      TEXT,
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
			commands         TEXT,
			is_active        INTEGER NOT NULL DEFAULT 0,
			created_at       INTEGER NOT NULL,
			updated_at       INTEGER NOT NULL
		)`,
		`CREATE INDEX IF NOT EXISTS idx_env_profiles_active ON environment_profiles(is_active)`,
		`CREATE TABLE IF NOT EXISTS trigger_events (
			id              TEXT PRIMARY KEY,
			source          TEXT NOT NULL,
			event_type      TEXT NOT NULL,
			dedupe_key      TEXT,
			payload_summary TEXT NOT NULL DEFAULT '{}',
			status          TEXT NOT NULL DEFAULT 'received',
			status_reason   TEXT,
			received_at     INTEGER NOT NULL,
			created_at      INTEGER NOT NULL,
			updated_at      INTEGER NOT NULL
		)`,
		`CREATE UNIQUE INDEX IF NOT EXISTS idx_trigger_events_dedupe ON trigger_events(source, dedupe_key) WHERE dedupe_key IS NOT NULL`,
		`CREATE INDEX IF NOT EXISTS idx_trigger_events_received ON trigger_events(received_at DESC)`,
		`CREATE INDEX IF NOT EXISTS idx_trigger_events_status ON trigger_events(status, received_at DESC)`,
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
	if err := db.ensureColumn("goals", "tool_call_count", "INTEGER"); err != nil {
		return err
	}
	if err := db.ensureColumn("goals", "last_run_id", "TEXT"); err != nil {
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
	if err := db.ensureColumn("environment_profiles", "commands", "TEXT"); err != nil {
		return err
	}
	if err := db.ensureColumn("trigger_events", "status_reason", "TEXT"); err != nil {
		return err
	}
	if err := db.ensureColumn("sessions", "model_id", "TEXT"); err != nil {
		return err
	}
	if err := db.ensureColumn("sessions", "working_dir", "TEXT"); err != nil {
		return err
	}
	if err := db.ensureColumn("sessions", "pinned", "INTEGER"); err != nil {
		return err
	}
	if err := db.ensureColumn("sessions", "archived", "INTEGER"); err != nil {
		return err
	}
	if err := db.ensureColumn("sessions", "last_opened_at", "INTEGER"); err != nil {
		return err
	}
	for _, stmt := range []string{
		`CREATE INDEX IF NOT EXISTS idx_sessions_workspace ON sessions(working_dir, archived, pinned, last_opened_at DESC, updated_at DESC)`,
		`CREATE INDEX IF NOT EXISTS idx_sessions_opened ON sessions(last_opened_at DESC)`,
	} {
		if _, err := db.conn.Exec(stmt); err != nil {
			return fmt.Errorf("迁移失败: %w\nSQL: %s", err, stmt)
		}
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
	defer func() { _ = rows.Close() }()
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
	defer func() { _ = rows.Close() }()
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
	defer func() { _ = rows.Close() }()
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
