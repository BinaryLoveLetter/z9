package db

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/alaric-ai/alaric/internal/goal"

	_ "modernc.org/sqlite"
)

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
