package db

import (
	"database/sql"
	"fmt"
	"math"
	"time"

	_ "modernc.org/sqlite"
)

// ============================================================================
// Goal CRUD
// ============================================================================

// GoalModel 是 Goal 的持久化模型，字段与 SQL 列一一对应。
// db 层只操作 GoalModel，不依赖 goal 业务包。
type GoalModel struct {
	ID                 string
	SessionID          string
	Description        string
	Status             string
	TurnCount          uint32
	ToolCallCount      uint32
	TokenCount         uint32
	TokenBudget        uint32
	WallClockMS        int64
	TimeBudgetMS       int64
	StartedAtUnix      int64
	LastActiveAtUnix   int64
	ParentID           string
	CheckpointData     string
	CheckpointToken    uint32
	LastRunID          string
	StepsJSON          string
	OutcomeDescription string
	RubricJSON         string
	MaxIterations      int
	IterationCount     int
	EvaluationJSON     string
	CreatedAtUnix      int64
	UpdatedAtUnix      int64
}

// SaveGoal upserts a goal model.
func (db *DB) SaveGoal(m *GoalModel) error {
	if db == nil || db.conn == nil {
		return fmt.Errorf("database is not connected")
	}
	if m == nil || m.ID == "" {
		return fmt.Errorf("goal is required")
	}
	now := time.Now().Unix()
	_, err := db.conn.Exec(
		`INSERT INTO goals (
			id, session_id, description, status, turn_count, tool_call_count, token_count,
			token_budget, wall_clock_ms, time_budget_ms, started_at,
			last_active_at, parent_id, checkpoint_data, checkpoint_token,
			last_run_id, steps_json, outcome_description, rubric_json, max_iterations,
			iteration_count, evaluation_json, created_at, updated_at
		 ) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		 ON CONFLICT(id) DO UPDATE SET
		   session_id=COALESCE(excluded.session_id, goals.session_id),
		   description=excluded.description,
		   status=excluded.status,
		   turn_count=excluded.turn_count,
		   tool_call_count=excluded.tool_call_count,
		   token_count=excluded.token_count,
		   token_budget=excluded.token_budget,
		   wall_clock_ms=excluded.wall_clock_ms,
		   time_budget_ms=excluded.time_budget_ms,
		   started_at=excluded.started_at,
		   last_active_at=excluded.last_active_at,
		   parent_id=excluded.parent_id,
		   checkpoint_data=excluded.checkpoint_data,
		   checkpoint_token=excluded.checkpoint_token,
		   last_run_id=excluded.last_run_id,
		   steps_json=excluded.steps_json,
		   outcome_description=excluded.outcome_description,
		   rubric_json=excluded.rubric_json,
		   max_iterations=excluded.max_iterations,
		   iteration_count=excluded.iteration_count,
		   evaluation_json=excluded.evaluation_json,
		   updated_at=excluded.updated_at`,
		m.ID,
		nullableString(m.SessionID),
		m.Description,
		m.Status,
		int64(m.TurnCount),
		int64(m.ToolCallCount),
		int64(m.TokenCount),
		int64(m.TokenBudget),
		m.WallClockMS,
		m.TimeBudgetMS,
		m.StartedAtUnix,
		m.LastActiveAtUnix,
		nullableString(m.ParentID),
		nullableString(m.CheckpointData),
		int64(m.CheckpointToken),
		nullableString(m.LastRunID),
		nullableString(m.StepsJSON),
		nullableString(m.OutcomeDescription),
		nullableString(m.RubricJSON),
		int64(m.MaxIterations),
		int64(m.IterationCount),
		nullableString(m.EvaluationJSON),
		now,
		now,
	)
	if err != nil {
		return fmt.Errorf("保存 Goal 失败: %w", err)
	}
	return nil
}

// GetGoal loads one persisted goal model by id.
func (db *DB) GetGoal(id string) (*GoalModel, error) {
	if db == nil || db.conn == nil {
		return nil, fmt.Errorf("database is not connected")
	}
	row := db.conn.QueryRow(
		`SELECT id, session_id, description, status, turn_count, tool_call_count, token_count,
		        token_budget, wall_clock_ms, time_budget_ms, started_at,
		        last_active_at, parent_id, checkpoint_data, checkpoint_token,
		        last_run_id, steps_json, outcome_description, rubric_json, max_iterations,
		        iteration_count, evaluation_json, created_at, updated_at
		 FROM goals WHERE id = ?`,
		id,
	)
	return scanGoalModel(row)
}

// ListGoals returns persisted goal models ordered by most recently updated first.
func (db *DB) ListGoals() ([]GoalModel, error) {
	if db == nil || db.conn == nil {
		return nil, fmt.Errorf("database is not connected")
	}
	rows, err := db.conn.Query(
		`SELECT id, session_id, description, status, turn_count, tool_call_count, token_count,
		        token_budget, wall_clock_ms, time_budget_ms, started_at,
		        last_active_at, parent_id, checkpoint_data, checkpoint_token,
		        last_run_id, steps_json, outcome_description, rubric_json, max_iterations,
		        iteration_count, evaluation_json, created_at, updated_at
		 FROM goals ORDER BY updated_at DESC LIMIT 200`,
	)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	var goals []GoalModel
	for rows.Next() {
		m, err := scanGoalModel(rows)
		if err != nil {
			return nil, err
		}
		goals = append(goals, *m)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return goals, nil
}

func scanGoalModel(scanner goalScanner) (*GoalModel, error) {
	var (
		id                 string
		sessionID          sql.NullString
		description        string
		status             string
		turnCount          int64
		toolCallCount      sql.NullInt64
		tokenCount         int64
		tokenBudget        int64
		wallClockMS        int64
		timeBudgetMS       int64
		startedAt          int64
		lastActiveAt       int64
		parentID           sql.NullString
		checkpointData     sql.NullString
		checkpointToken    int64
		lastRunID          sql.NullString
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
		&id,
		&sessionID,
		&description,
		&status,
		&turnCount,
		&toolCallCount,
		&tokenCount,
		&tokenBudget,
		&wallClockMS,
		&timeBudgetMS,
		&startedAt,
		&lastActiveAt,
		&parentID,
		&checkpointData,
		&checkpointToken,
		&lastRunID,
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
	m := &GoalModel{
		ID:               id,
		Description:      description,
		Status:           status,
		TurnCount:        uint32Saturating(turnCount),
		TokenCount:       uint32Saturating(tokenCount),
		TokenBudget:      uint32Saturating(tokenBudget),
		WallClockMS:      wallClockMS,
		TimeBudgetMS:     timeBudgetMS,
		StartedAtUnix:    startedAt,
		LastActiveAtUnix: lastActiveAt,
		CheckpointToken:  uint32Saturating(checkpointToken),
		CreatedAtUnix:    createdAt,
		UpdatedAtUnix:    updatedAt,
	}
	if toolCallCount.Valid {
		m.ToolCallCount = uint32Saturating(toolCallCount.Int64)
	}
	if sessionID.Valid {
		m.SessionID = sessionID.String
	}
	if parentID.Valid {
		m.ParentID = parentID.String
	}
	if checkpointData.Valid {
		m.CheckpointData = checkpointData.String
	}
	if lastRunID.Valid {
		m.LastRunID = lastRunID.String
	}
	if outcomeDescription.Valid {
		m.OutcomeDescription = outcomeDescription.String
	}
	if rubricJSON.Valid {
		m.RubricJSON = rubricJSON.String
	}
	if maxIterations.Valid {
		m.MaxIterations = int(maxIterations.Int64)
	}
	if iterationCount.Valid {
		m.IterationCount = int(iterationCount.Int64)
	}
	if evaluationJSON.Valid {
		m.EvaluationJSON = evaluationJSON.String
	}
	if stepsJSON.Valid {
		m.StepsJSON = stepsJSON.String
	}
	return m, nil
}

func uint32Saturating(n int64) uint32 {
	if n <= 0 {
		return 0
	}
	if n > math.MaxUint32 {
		return math.MaxUint32
	}
	return uint32(n)
}
