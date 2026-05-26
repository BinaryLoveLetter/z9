package app

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/alaric-ai/alaric/internal/commands"
	"github.com/alaric-ai/alaric/internal/goal"
	"github.com/alaric-ai/alaric/internal/types"
)

func TestPlanInteractivePrompt_LocalCommandDoesNotRunHarness(t *testing.T) {
	application := testCommandApp(t)

	plan, err := application.planInteractivePrompt(context.Background(), "/help")
	if err != nil {
		t.Fatalf("planInteractivePrompt failed: %v", err)
	}
	if plan.runHarness {
		t.Fatal("/help should not invoke the harness")
	}
	if !strings.Contains(plan.output, "/review") {
		t.Fatalf("/help output missing command list: %q", plan.output)
	}
}

func TestPlanInteractivePrompt_PromptCommandRunsHarness(t *testing.T) {
	application := testCommandApp(t)

	plan, err := application.planInteractivePrompt(context.Background(), "/review")
	if err != nil {
		t.Fatalf("planInteractivePrompt failed: %v", err)
	}
	if !plan.runHarness {
		t.Fatal("/review should invoke the harness with generated prompt")
	}
	if !strings.Contains(plan.prompt, "代码审查") {
		t.Fatalf("generated review prompt is unexpected: %q", plan.prompt)
	}
}

func TestPlanInteractivePrompt_UnknownSlashCommandFails(t *testing.T) {
	application := testCommandApp(t)

	_, err := application.planInteractivePrompt(context.Background(), "/missing")
	if err == nil || !strings.Contains(err.Error(), "unknown command") {
		t.Fatalf("expected unknown command error, got %v", err)
	}
}

func TestPlanInteractivePrompt_SessionRestoreRunsHarness(t *testing.T) {
	application := testCommandApp(t)
	session := types.Session{
		ID:        "abcdef123456",
		Title:     "old session",
		UpdatedAt: time.Now(),
	}
	application.CommandServices.SessionList = func() ([]types.Session, error) {
		return []types.Session{session}, nil
	}

	plan, err := application.planInteractivePrompt(context.Background(), "/sessions 1")
	if err != nil {
		t.Fatalf("planInteractivePrompt failed: %v", err)
	}
	if !plan.runHarness {
		t.Fatal("CLI session restore command should invoke harness")
	}
	if got, _ := plan.metadata["restore_session_id"].(string); got != session.ID {
		t.Fatalf("restore_session_id = %q, want %q", got, session.ID)
	}
	if !strings.Contains(plan.prompt, "恢复会话") || !strings.Contains(plan.prompt, "已恢复的历史会话") {
		t.Fatalf("restore prompt unexpected: %q", plan.prompt)
	}
}

func TestPlanInteractivePrompt_SessionRestoreWithPrompt(t *testing.T) {
	application := testCommandApp(t)
	session := types.Session{
		ID:        "abcdef123456",
		Title:     "old session",
		UpdatedAt: time.Now(),
	}
	application.CommandServices.SessionList = func() ([]types.Session, error) {
		return []types.Session{session}, nil
	}

	plan, err := application.planInteractivePrompt(context.Background(), "/sessions 1 继续修复测试")
	if err != nil {
		t.Fatalf("planInteractivePrompt failed: %v", err)
	}
	if !plan.runHarness {
		t.Fatal("CLI session restore command should invoke harness")
	}
	if got, _ := plan.metadata["restore_session_id"].(string); got != session.ID {
		t.Fatalf("restore_session_id = %q, want %q", got, session.ID)
	}
	if got, _ := plan.metadata["restore_prompt"].(string); got != "继续修复测试" {
		t.Fatalf("restore_prompt = %q", got)
	}
	if plan.prompt != "继续修复测试" {
		t.Fatalf("prompt = %q", plan.prompt)
	}
}

func TestPlanInteractivePrompt_GoalCommandRunsHarness(t *testing.T) {
	application := testCommandApp(t)
	application.GoalManager = goal.NewManager()
	application.CommandServices.GoalCreate = func(description string, tokenBudget uint32, sessionID string) (string, error) {
		g := application.GoalManager.Create(description, tokenBudget, 0)
		return g.ID, nil
	}

	plan, err := application.planInteractivePrompt(context.Background(), "/goal fix tests")
	if err != nil {
		t.Fatalf("planInteractivePrompt failed: %v", err)
	}
	if !plan.runHarness {
		t.Fatal("/goal should invoke harness with generated goal prompt")
	}
	goalID, _ := plan.metadata["goal_id"].(string)
	if goalID == "" {
		t.Fatalf("goal metadata missing: %#v", plan.metadata)
	}
	if !strings.Contains(plan.prompt, "fix tests") || !strings.Contains(plan.prompt, goalID) {
		t.Fatalf("goal prompt missing description or id: %q", plan.prompt)
	}
}

func TestPlanInteractivePrompt_GoalListStaysLocal(t *testing.T) {
	application := testCommandApp(t)
	application.CommandServices.GoalList = func() []commands.GoalInfo {
		return []commands.GoalInfo{{
			ID:          "goal-1",
			Description: "listed goal",
			Status:      "paused",
		}}
	}

	plan, err := application.planInteractivePrompt(context.Background(), "/goal list")
	if err != nil {
		t.Fatalf("planInteractivePrompt failed: %v", err)
	}
	if plan.runHarness {
		t.Fatal("/goal list should not invoke harness")
	}
	if !strings.Contains(plan.output, "listed goal") {
		t.Fatalf("goal list output missing goal: %q", plan.output)
	}
}

func TestPlanInteractivePrompt_GoalResumeUsesRestoreSession(t *testing.T) {
	application := testCommandApp(t)
	application.CommandServices.GoalList = func() []commands.GoalInfo {
		return []commands.GoalInfo{{
			ID:          "goal-resume",
			SessionID:   "session-resume",
			Description: "resume goal",
			Status:      "paused",
		}}
	}
	application.CommandServices.GoalResume = func(id string) (commands.GoalInfo, error) {
		if id != "goal-resume" {
			t.Fatalf("id = %q", id)
		}
		return commands.GoalInfo{
			ID:          id,
			SessionID:   "session-resume",
			Description: "resume goal",
			Status:      "active",
		}, nil
	}

	plan, err := application.planInteractivePrompt(context.Background(), "/goal resume 1")
	if err != nil {
		t.Fatalf("planInteractivePrompt failed: %v", err)
	}
	if !plan.runHarness {
		t.Fatal("/goal resume should invoke harness")
	}
	if got, _ := plan.metadata["restore_session_id"].(string); got != "session-resume" {
		t.Fatalf("restore_session_id = %q", got)
	}
	if !strings.Contains(plan.prompt, "resume goal") {
		t.Fatalf("resume prompt missing description: %q", plan.prompt)
	}
}
