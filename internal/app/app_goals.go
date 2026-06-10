package app

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"github.com/alaric-ai/alaric/internal/commands"
	"github.com/alaric-ai/alaric/internal/goal"
)

func (a *App) loadPersistedGoals() error {
	if a == nil || a.DB == nil || a.GoalManager == nil {
		return nil
	}
	models, err := a.DB.ListGoals()
	if err != nil {
		return err
	}
	for _, m := range models {
		g, _, _, _ := goalFromModel(&m)
		// Reset stuck "active" goals to "paused" so scheduler can re-enqueue
		if g != nil && g.Status == goal.StatusActive {
			g.Pause()
		}
		a.GoalManager.Upsert(g)
	}
	// Re-enqueue resumable goals on restart
	if a.GoalScheduler != nil {
		a.GoalScheduler.Tick()
	}
	return nil
}

func (a *App) findGoal(id string) (*goal.Goal, error) {
	if id == "" {
		return nil, fmt.Errorf("goal id is required")
	}
	if a != nil && a.GoalManager != nil {
		if g, ok := a.GoalManager.Get(id); ok {
			return g, nil
		}
	}
	if a != nil && a.DB != nil {
		m, err := a.DB.GetGoal(id)
		if err == nil {
			g, _, _, _ := goalFromModel(m)
			if a.GoalManager != nil {
				a.GoalManager.Upsert(g)
			}
			return g, nil
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return nil, err
		}
	}
	return nil, fmt.Errorf("goal not found: %s", id)
}

func (a *App) saveGoal(g *goal.Goal, sessionID string) error {
	if a == nil || a.DB == nil || g == nil {
		return nil
	}
	m, err := goalToModel(g, sessionID)
	if err != nil {
		return err
	}
	return a.DB.SaveGoal(m)
}

func (a *App) bindGoalFromMetadata(metadata map[string]any, sessionID string) error {
	if a == nil || sessionID == "" || metadata == nil {
		return nil
	}
	goalID, _ := metadata["goal_id"].(string)
	if goalID == "" {
		return nil
	}
	g, err := a.findGoal(goalID)
	if err != nil {
		return err
	}
	return a.saveGoal(g, sessionID)
}

func goalInfoFromSnapshot(snap goal.Snapshot, sessionID string) commands.GoalInfo {
	return commands.GoalInfo{
		ID:            snap.ID,
		ParentID:      snap.ParentID,
		SessionID:     sessionID,
		Description:   snap.Description,
		Status:        string(snap.Status),
		TokenProgress: snap.Accounting.ProgressPercent(),
		TokenCount:    snap.Accounting.TokenCount,
		TokenBudget:   snap.Accounting.TokenBudget,
		Checkpoint:    snap.CheckpointToken,
		HasCheckpoint: snap.CheckpointData != "",
		LastActiveAt:  snap.Accounting.LastActiveAt,
		Steps:         goalStepInfosFromSnapshot(snap.Steps),
	}
}

func goalStepInfosFromSnapshot(steps []goal.GoalStep) []commands.GoalStepInfo {
	if len(steps) == 0 {
		return nil
	}
	out := make([]commands.GoalStepInfo, len(steps))
	for i, step := range steps {
		out[i] = goalStepInfoFromStep(step)
	}
	return out
}

func goalStepInfoFromStep(step goal.GoalStep) commands.GoalStepInfo {
	return commands.GoalStepInfo{
		ID:          step.ID,
		Title:       step.Title,
		Status:      string(step.Status),
		Detail:      step.Detail,
		Attempt:     step.Attempt,
		CreatedAt:   step.CreatedAt,
		UpdatedAt:   step.UpdatedAt,
		CompletedAt: step.CompletedAt,
		LastError:   step.LastError,
	}
}

func (a *App) finishGoalFromMetadata(metadata map[string]any, runErr error) {
	if a == nil || a.CommandServices == nil || metadata == nil {
		return
	}
	goalID, _ := metadata["goal_id"].(string)
	if goalID == "" {
		return
	}
	if isGoalAbortError(runErr) {
		_ = a.pauseGoalFromMetadata(metadata)
		return
	}
	if runErr != nil {
		if a.CommandServices.GoalFail != nil {
			if err := a.CommandServices.GoalFail(goalID, runErr.Error()); err != nil {
				slog.Warn("goal: fail notification failed", "goalID", goalID, "error", err)
			}
		}
		return
	}
	if a.CommandServices.GoalComplete != nil {
		if err := a.CommandServices.GoalComplete(goalID); err != nil {
			slog.Warn("goal: complete notification failed", "goalID", goalID, "error", err)
		}
	}
}

func isGoalAbortError(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, context.Canceled) {
		return true
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "aborted") || strings.Contains(msg, "context canceled") || strings.Contains(msg, "context cancelled")
}

func (a *App) pauseGoalFromMetadata(metadata map[string]any) error {
	if a == nil || metadata == nil {
		return nil
	}
	goalID, _ := metadata["goal_id"].(string)
	if strings.TrimSpace(goalID) == "" {
		return nil
	}
	g, err := a.findGoal(goalID)
	if err != nil {
		return err
	}
	g.Pause()
	return a.saveGoal(g, "")
}
