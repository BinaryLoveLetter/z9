package app

import (
	"context"
	"fmt"
	"strings"

	"github.com/alaric-ai/alaric/internal/automation"
	"github.com/alaric-ai/alaric/internal/goal"
	"github.com/alaric-ai/alaric/internal/safego"
	"github.com/alaric-ai/alaric/internal/types"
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

func (a *App) runScheduledGoal(ctx context.Context, item goal.ScheduledGoal) error {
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
	sessionID := info.SessionID
	h, _, err := a.NewHarness(&sessionID, a.Config.MaxTurns)
	if err != nil {
		return err
	}
	defer h.CloseEvents()
	safego.Go("app.drain_harness_events", func() { drainHarnessEvents(h.Events()) })
	prompt := fmt.Sprintf("继续执行后台 Goal。\n\nGoal ID: %s\n目标: %s\n\n请基于已恢复的历史上下文继续推进，完成后总结结果。", info.ID, info.Description)
	userMsg := types.Message{
		Role: types.RoleUser,
		Parts: []types.ContentPart{
			types.TextContent{Text: prompt},
		},
	}
	_, runErr := h.Run(ctx, []types.Message{userMsg})
	a.finishGoalFromMetadata(map[string]any{"goal_id": info.ID}, runErr)

	// Record completion in automation store if this goal came from an automation
	if a.AutomationStore != nil && info.ParentID != "" {
		a.AutomationStore.RecordRun(info.ParentID, runErr)
	}
	if runErr != nil {
		return runErr
	}
	return nil
}
