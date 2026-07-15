package app

import (
	"fmt"
	"math"
	"strings"

	"github.com/alaric-ai/alaric/internal/goal"
	"github.com/alaric-ai/alaric/internal/harness"
	"github.com/alaric-ai/alaric/internal/vault"
	"github.com/google/uuid"
)

func (a *App) beginGoalRun(metadata map[string]any) error {
	if a == nil || metadata == nil {
		return nil
	}
	goalID := strings.TrimSpace(fmt.Sprint(metadata["goal_id"]))
	if goalID == "" {
		return nil
	}
	runID := strings.TrimSpace(fmt.Sprint(metadata["run_id"]))
	if runID == "" {
		runID = "goal-run-" + uuid.NewString()
		metadata["run_id"] = runID
	}
	if a.GoalManager != nil || a.DB != nil {
		g, err := a.findGoal(goalID)
		if err != nil {
			return err
		}
		if status := g.Snapshot().Status; status.IsTerminal() {
			return fmt.Errorf("goal status is %s and cannot run", status)
		}
	}

	a.goalRunsMu.Lock()
	defer a.goalRunsMu.Unlock()
	if a.activeGoalRuns == nil {
		a.activeGoalRuns = make(map[string]string)
	}
	if activeRunID := a.activeGoalRuns[goalID]; activeRunID != "" {
		if activeRunID == runID {
			return nil
		}
		return fmt.Errorf("goal %s is already running", goalID)
	}
	a.activeGoalRuns[goalID] = runID
	return nil
}

// BeginGoalRun exposes the shared lifecycle coordinator to UI adapters.
func (a *App) BeginGoalRun(metadata map[string]any) error {
	return a.beginGoalRun(metadata)
}

func (a *App) finishGoalRun(metadata map[string]any, stats harness.RunStats, runErr error) (goal.RunResolution, error) {
	if a == nil || metadata == nil {
		return goal.RunResolution{}, nil
	}
	goalID := strings.TrimSpace(fmt.Sprint(metadata["goal_id"]))
	if goalID == "" {
		return goal.RunResolution{}, nil
	}
	runID := strings.TrimSpace(fmt.Sprint(metadata["run_id"]))
	if runID == "" {
		runID = "goal-run-" + uuid.NewString()
		metadata["run_id"] = runID
	}
	defer a.releaseGoalRun(goalID, runID)

	g, err := a.findGoal(goalID)
	if err != nil {
		if a.GoalManager == nil && a.DB == nil {
			return a.finishLegacyGoalCallback(goalID, runErr)
		}
		return goal.RunResolution{}, err
	}
	observation := goalRunObservation(runID, stats, runErr, metadata)
	resolution := g.ResolveRun(observation, goal.NewEvaluator())
	if err := a.saveGoal(g, ""); err != nil {
		return resolution, err
	}
	metadata["goal_run_metrics"] = map[string]any{
		"run_id":          runID,
		"transition":      string(stats.Transition),
		"turn_count":      int64(stats.TurnCount),
		"tool_call_count": int64(stats.ToolCallCount),
		"input_tokens":    stats.InputTokens,
		"output_tokens":   stats.OutputTokens,
		"elapsed_ms":      stats.Elapsed.Milliseconds(),
	}
	metadata["goal_resolution"] = map[string]any{
		"decision":          string(resolution.Decision),
		"status":            string(resolution.Status),
		"contract_enforced": resolution.ContractEnforced,
		"should_continue":   resolution.ShouldContinue,
		"duplicate":         resolution.Duplicate,
		"reason":            vault.ScrubSecrets(resolution.Reason),
		"evaluation":        goalEvaluationRunMetadata(resolution.Evaluation),
	}
	return resolution, nil
}

// FinishGoalRun exposes the authoritative accounting and completion decision.
func (a *App) FinishGoalRun(metadata map[string]any, stats harness.RunStats, runErr error) (goal.RunResolution, error) {
	return a.finishGoalRun(metadata, stats, runErr)
}

// EnqueueGoalRun schedules another iteration when a completion contract is unmet.
func (a *App) EnqueueGoalRun(goalID string) {
	if a == nil || a.GoalScheduler == nil {
		return
	}
	a.GoalScheduler.Enqueue(strings.TrimSpace(goalID))
}

func goalEvaluationRunMetadata(evaluation *goal.EvaluationResult) map[string]any {
	if evaluation == nil {
		return nil
	}
	gaps := make([]map[string]any, 0, len(evaluation.Gaps))
	for _, gap := range evaluation.Gaps {
		gaps = append(gaps, map[string]any{
			"criterion": vault.ScrubSecrets(gap.Criterion),
			"score":     gap.Score,
			"required":  gap.Required,
			"message":   vault.ScrubSecrets(gap.Message),
		})
	}
	actions := make([]string, 0, len(evaluation.SuggestedActions))
	for _, action := range evaluation.SuggestedActions {
		actions = append(actions, vault.ScrubSecrets(action))
	}
	return map[string]any{
		"score":             evaluation.Score,
		"passed":            evaluation.Passed,
		"gaps":              gaps,
		"suggested_actions": actions,
		"evaluated_at":      evaluation.EvaluatedAt,
	}
}

func (a *App) finishLegacyGoalCallback(goalID string, runErr error) (goal.RunResolution, error) {
	if isGoalAbortError(runErr) {
		return goal.RunResolution{Decision: goal.RunDecisionPaused, Status: goal.StatusPaused}, nil
	}
	if runErr != nil {
		if a.CommandServices != nil && a.CommandServices.GoalFail != nil {
			if err := a.CommandServices.GoalFail(goalID, vault.ScrubSecrets(runErr.Error())); err != nil {
				return goal.RunResolution{}, err
			}
		}
		return goal.RunResolution{Decision: goal.RunDecisionFailed, Status: goal.StatusFailed}, nil
	}
	if a.CommandServices != nil && a.CommandServices.GoalComplete != nil {
		if err := a.CommandServices.GoalComplete(goalID); err != nil {
			return goal.RunResolution{}, err
		}
	}
	return goal.RunResolution{Decision: goal.RunDecisionComplete, Status: goal.StatusComplete}, nil
}

func (a *App) releaseGoalRun(goalID, runID string) {
	if a == nil || goalID == "" {
		return
	}
	a.goalRunsMu.Lock()
	defer a.goalRunsMu.Unlock()
	if a.activeGoalRuns[goalID] == runID || runID == "" {
		delete(a.activeGoalRuns, goalID)
	}
}

func goalRunObservation(runID string, stats harness.RunStats, runErr error, metadata map[string]any) goal.RunObservation {
	stopReason := goal.RunStopComplete
	switch {
	case isGoalAbortError(runErr) || stats.Transition == harness.TransitionAborted:
		stopReason = goal.RunStopAborted
	case runErr != nil || stats.Transition == harness.TransitionError:
		stopReason = goal.RunStopError
	case boolMetadata(metadata, "goal_validation_failed"):
		stopReason = goal.RunStopValidationFailed
	case stats.Transition == harness.TransitionMaxTurns || stats.Transition == harness.TransitionTokenBudgetExceeded || stats.Transition == harness.TransitionContinue:
		stopReason = goal.RunStopMaxTurns
	}
	failureReason := ""
	if runErr != nil {
		failureReason = vault.ScrubSecrets(runErr.Error())
	}
	return goal.RunObservation{
		RunID:         runID,
		StopReason:    stopReason,
		Turns:         stats.TurnCount,
		ToolCalls:     stats.ToolCallCount,
		InputTokens:   saturatingRunTokens(stats.InputTokens),
		OutputTokens:  saturatingRunTokens(stats.OutputTokens),
		Elapsed:       stats.Elapsed,
		FailureReason: failureReason,
	}
}

func boolMetadata(metadata map[string]any, key string) bool {
	if metadata == nil {
		return false
	}
	value, _ := metadata[key].(bool)
	return value
}

func saturatingRunTokens(value int64) uint32 {
	if value <= 0 {
		return 0
	}
	if value >= math.MaxUint32 {
		return math.MaxUint32
	}
	return uint32(value)
}
