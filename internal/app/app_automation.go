package app

import (
	"context"
	"fmt"
	"strings"

	"github.com/alaric-ai/alaric/internal/automation"
	"github.com/alaric-ai/alaric/internal/commands"
	"github.com/alaric-ai/alaric/internal/goal"
	"github.com/alaric-ai/alaric/internal/harness"
	"github.com/alaric-ai/alaric/internal/safego"
	"github.com/alaric-ai/alaric/internal/types"
	"github.com/google/uuid"
)

// enqueueAutomationGoal creates a Goal from an automation and enqueues it.
func (a *App) enqueueAutomationGoal(am automation.Automation) error {
	budget := am.GoalBudget
	if budget == 0 {
		budget = 100000
	}
	g := a.GoalManager.Create(am.Name+": "+am.GoalPrompt, uint32(budget), 0)
	if g == nil {
		return fmt.Errorf("goal manager create failed")
	}
	g.ParentID = am.ID

	// Bind a session so runScheduledGoal can execute
	session, err := a.DB.CreateSession(nil, am.Name, "")
	if err != nil {
		return fmt.Errorf("create automation session: %w", err)
	}
	if err := a.saveGoal(g, session.ID); err != nil {
		return fmt.Errorf("save automation goal: %w", err)
	}
	a.GoalScheduler.Enqueue(g.ID)
	return nil
}

func (a *App) runScheduledGoal(ctx context.Context, item goal.ScheduledGoal) (resultErr error) {
	if a == nil {
		return fmt.Errorf("app unavailable")
	}
	goalID := strings.TrimSpace(item.GoalID)
	if goalID == "" {
		return fmt.Errorf("scheduled goal id is empty")
	}
	if a.CommandServices == nil || a.CommandServices.GoalResume == nil {
		return fmt.Errorf("goal resume service unavailable")
	}
	info, err := a.CommandServices.GoalResume(goalID)
	if err != nil {
		return err
	}
	if strings.TrimSpace(info.SessionID) == "" {
		return fmt.Errorf("scheduled goal %s has no session", goalID)
	}
	if a.AutomationStore != nil && info.ParentID != "" {
		defer func() { a.AutomationStore.RecordRun(info.ParentID, resultErr) }()
	}
	_, _, resultErr = a.runGoalUntilResolved(ctx, info, 1, goal.RunResolution{})
	return resultErr
}

func (a *App) runGoalUntilResolved(ctx context.Context, info commands.GoalInfo, startIteration int, previousResolution goal.RunResolution) (goal.RunResolution, []types.Message, error) {
	if startIteration <= 0 {
		startIteration = 1
	}
	sessionID := strings.TrimSpace(info.SessionID)
	if sessionID == "" {
		return goal.RunResolution{}, nil, fmt.Errorf("goal %s has no session", info.ID)
	}
	for iteration := startIteration; ; iteration++ {
		if err := ctx.Err(); err != nil {
			return goal.RunResolution{}, nil, err
		}
		metadata := map[string]any{
			"goal_id": info.ID,
			"run_id":  "scheduled-" + uuid.NewString(),
		}
		if err := a.beginGoalRun(metadata); err != nil {
			return goal.RunResolution{}, nil, err
		}
		h, _, err := a.NewHarness(&sessionID, a.Config.MaxTurns)
		if err != nil {
			_, _ = a.finishGoalRun(metadata, harness.RunStats{}, err)
			return goal.RunResolution{}, nil, err
		}
		safego.Go("app.drain_harness_events", func() { drainHarnessEvents(h.Events()) })
		prompt := scheduledGoalIterationPrompt(info, iteration, previousResolution)
		userMsg := types.Message{
			Role:  types.RoleUser,
			Parts: []types.ContentPart{types.TextContent{Text: prompt}},
		}
		messages, runErr := h.Run(ctx, []types.Message{userMsg})
		stats := h.RunStats()
		h.CloseEvents()
		resolution, finishErr := a.finishGoalRun(metadata, stats, runErr)
		if runErr != nil {
			return resolution, messages, runErr
		}
		if finishErr != nil {
			return resolution, messages, finishErr
		}
		if resolution.ShouldContinue {
			previousResolution = resolution
			continue
		}
		if resolution.Status == goal.StatusComplete {
			return resolution, messages, nil
		}
		return resolution, messages, goalRunResolutionError(info.ID, resolution)
	}
}

func goalRunResolutionError(goalID string, resolution goal.RunResolution) error {
	reason := strings.TrimSpace(resolution.Reason)
	if reason == "" {
		reason = "验收未完成"
	}
	return fmt.Errorf("goal %s ended with status %s: %s", goalID, resolution.Status, reason)
}

func scheduledGoalIterationPrompt(info commands.GoalInfo, iteration int, previous goal.RunResolution) string {
	prompt := fmt.Sprintf("继续执行后台 Goal。\n\nGoal ID: %s\n目标: %s\n当前迭代: %d\n\n请基于已恢复的历史上下文继续推进，并用可验证证据满足目标后再总结。", info.ID, info.Description, iteration)
	if previous.Evaluation == nil {
		return prompt
	}
	actions := previous.Evaluation.SuggestedActions
	if len(actions) == 0 {
		return prompt
	}
	return prompt + "\n\n上一轮仍需改进：\n- " + strings.Join(actions, "\n- ")
}
