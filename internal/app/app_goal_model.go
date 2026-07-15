package app

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"github.com/alaric-ai/alaric/internal/db"
	"github.com/alaric-ai/alaric/internal/goal"
)

func goalToModel(g *goal.Goal, sessionID string) (*db.GoalModel, error) {
	if g == nil {
		return nil, nil
	}
	snap := g.Snapshot()

	startedAt := snap.Accounting.StartedAt
	if startedAt.IsZero() {
		startedAt = time.Now()
	}
	lastActiveAt := snap.Accounting.LastActiveAt
	if lastActiveAt.IsZero() {
		lastActiveAt = startedAt
	}

	stepsJSON, err := marshalGoalStepsJSON(snap.Steps)
	if err != nil {
		return nil, err
	}
	rubricJSON, err := marshalGoalRubricJSON(snap.Rubric)
	if err != nil {
		return nil, err
	}
	evalJSON, err := marshalGoalEvaluationJSON(snap.EvaluationResult)
	if err != nil {
		return nil, err
	}

	return &db.GoalModel{
		ID:                 snap.ID,
		SessionID:          sessionID,
		Description:        snap.Description,
		Status:             string(snap.Status),
		TurnCount:          snap.Accounting.TurnCount,
		ToolCallCount:      snap.Accounting.ToolCallCount,
		TokenCount:         snap.Accounting.TokenCount,
		TokenBudget:        snap.Accounting.TokenBudget,
		WallClockMS:        snap.Accounting.WallClock.Milliseconds(),
		TimeBudgetMS:       snap.Accounting.TimeBudget.Milliseconds(),
		StartedAtUnix:      startedAt.Unix(),
		LastActiveAtUnix:   lastActiveAt.Unix(),
		ParentID:           snap.ParentID,
		CheckpointData:     snap.CheckpointData,
		CheckpointToken:    snap.CheckpointToken,
		LastRunID:          snap.LastRunID,
		StepsJSON:          stepsJSON,
		OutcomeDescription: snap.OutcomeDescription,
		RubricJSON:         rubricJSON,
		MaxIterations:      snap.MaxIterations,
		IterationCount:     snap.IterationCount,
		EvaluationJSON:     evalJSON,
	}, nil
}

func goalFromModel(m *db.GoalModel) (*goal.Goal, string, time.Time, time.Time) {
	if m == nil {
		return nil, "", time.Time{}, time.Time{}
	}

	var steps []goal.GoalStep
	if m.StepsJSON != "" {
		if err := json.Unmarshal([]byte(m.StepsJSON), &steps); err != nil {
			slog.Warn("goal: unmarshal steps failed, using empty", "goal_id", m.ID, "error", err)
		}
	}

	var rubric []goal.RubricItem
	if m.RubricJSON != "" {
		if err := json.Unmarshal([]byte(m.RubricJSON), &rubric); err != nil {
			slog.Warn("goal: unmarshal rubric failed, using empty", "goal_id", m.ID, "error", err)
		}
	}

	var evalResult *goal.EvaluationResult
	if m.EvaluationJSON != "" {
		var eval goal.EvaluationResult
		if err := json.Unmarshal([]byte(m.EvaluationJSON), &eval); err != nil {
			slog.Warn("goal: unmarshal evaluation failed, using nil", "goal_id", m.ID, "error", err)
		} else {
			evalResult = &eval
		}
	}

	g := goal.FromSnapshot(goal.Snapshot{
		ID:          m.ID,
		Description: m.Description,
		Status:      goal.Status(m.Status),
		Accounting: goal.Accounting{
			TurnCount:     m.TurnCount,
			ToolCallCount: m.ToolCallCount,
			TokenCount:    m.TokenCount,
			TokenBudget:   m.TokenBudget,
			WallClock:     time.Duration(m.WallClockMS) * time.Millisecond,
			TimeBudget:    time.Duration(m.TimeBudgetMS) * time.Millisecond,
			StartedAt:     time.Unix(m.StartedAtUnix, 0),
			LastActiveAt:  time.Unix(m.LastActiveAtUnix, 0),
		},
		ParentID:           m.ParentID,
		CheckpointData:     m.CheckpointData,
		CheckpointToken:    m.CheckpointToken,
		LastRunID:          m.LastRunID,
		OutcomeDescription: m.OutcomeDescription,
		Rubric:             rubric,
		MaxIterations:      m.MaxIterations,
		IterationCount:     m.IterationCount,
		EvaluationResult:   evalResult,
		Steps:              steps,
	})

	return g, m.SessionID, time.Unix(m.CreatedAtUnix, 0), time.Unix(m.UpdatedAtUnix, 0)
}

func marshalGoalStepsJSON(steps []goal.GoalStep) (string, error) {
	if len(steps) == 0 {
		return "", nil
	}
	data, err := json.Marshal(steps)
	if err != nil {
		return "", fmt.Errorf("serialize goal steps failed: %w", err)
	}
	return string(data), nil
}

func marshalGoalRubricJSON(rubric []goal.RubricItem) (string, error) {
	if len(rubric) == 0 {
		return "", nil
	}
	data, err := json.Marshal(rubric)
	if err != nil {
		return "", fmt.Errorf("marshal rubric failed: %w", err)
	}
	return string(data), nil
}

func marshalGoalEvaluationJSON(result *goal.EvaluationResult) (string, error) {
	if result == nil {
		return "", nil
	}
	data, err := json.Marshal(result)
	if err != nil {
		return "", fmt.Errorf("marshal evaluation failed: %w", err)
	}
	return string(data), nil
}
