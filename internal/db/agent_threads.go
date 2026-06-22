package db

import (
	"fmt"
	"strings"
	"time"

	"github.com/alaric-ai/alaric/internal/types"

	_ "modernc.org/sqlite"
)

// ============================================================================
// Agent Thread CRUD
// ============================================================================

// CreateAgentThread 创建 Agent 线程记录
func (db *DB) CreateAgentThread(thread *types.AgentThread) error {
	if thread.ID == "" {
		thread.ID = NewUUID()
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
	defer func() { _ = rows.Close() }()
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

// ListAgentThreadsByRunID 查询指定并行 run 关联的 Agent 线程。
func (db *DB) ListAgentThreadsByRunID(runID string) ([]types.AgentThread, error) {
	runID = strings.TrimSpace(runID)
	if runID == "" {
		return []types.AgentThread{}, nil
	}
	rows, err := db.conn.Query(
		`SELECT id, session_id, thread_id, agent_name, agent_role, COALESCE(parent_thread_id, ''), status,
		        COALESCE(result_summary, ''), COALESCE(error_message, ''), created_at, updated_at
		 FROM agent_threads
		 WHERE parent_thread_id = ? OR thread_id = ? OR thread_id LIKE ? ESCAPE '\'
		 ORDER BY created_at ASC`,
		runID, runID, escapeSQLiteLike(runID)+"-%",
	)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	threads := make([]types.AgentThread, 0)
	for rows.Next() {
		t, err := scanAgentThread(rows)
		if err != nil {
			return nil, err
		}
		threads = append(threads, t)
	}
	return threads, rows.Err()
}

func escapeSQLiteLike(value string) string {
	replacer := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)
	return replacer.Replace(value)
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
