package app

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/z9-ai/z9/internal/commands"
	"github.com/z9-ai/z9/internal/config"
	"github.com/z9-ai/z9/internal/goal"
	"github.com/z9-ai/z9/internal/types"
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

func TestPlanInteractivePrompt_SessionRestoreStaysLocal(t *testing.T) {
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
	if plan.runHarness {
		t.Fatal("CLI session restore command should not invoke harness yet")
	}
	if !strings.Contains(plan.output, "暂不支持恢复历史会话") {
		t.Fatalf("expected CLI restore limitation output, got %q", plan.output)
	}
}

func TestPlanInteractivePrompt_GoalCommandRunsHarness(t *testing.T) {
	application := testCommandApp(t)
	application.GoalManager = goal.NewManager()
	application.CommandServices.GoalCreate = func(description string, tokenBudget uint32) (string, error) {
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

func TestFinishGoalFromMetadataMarksGoalStatus(t *testing.T) {
	manager := goal.NewManager()
	g := manager.Create("finish", 100000, 0)
	application := testCommandApp(t)
	application.GoalManager = manager
	application.CommandServices.GoalComplete = func(id string) error {
		got, ok := manager.Get(id)
		if !ok {
			t.Fatalf("goal not found: %s", id)
		}
		got.Complete()
		return nil
	}

	application.finishGoalFromMetadata(map[string]any{"goal_id": g.ID}, nil)
	if g.Status != goal.StatusComplete {
		t.Fatalf("goal should be complete, got %s", g.Status)
	}

	failed := manager.Create("fail", 100000, 0)
	application.CommandServices.GoalFail = func(id string, reason string) error {
		got, ok := manager.Get(id)
		if !ok {
			t.Fatalf("goal not found: %s", id)
		}
		got.Fail(reason)
		return nil
	}
	application.finishGoalFromMetadata(map[string]any{"goal_id": failed.ID}, context.Canceled)
	if failed.Status != goal.StatusFailed {
		t.Fatalf("goal should be failed, got %s", failed.Status)
	}
}

func testCommandApp(t *testing.T) *App {
	t.Helper()
	svc := &commands.ServiceContext{WorkingDir: t.TempDir()}
	reg := commands.NewRegistry()
	reg.RegisterAll(commands.BuiltinCommands(svc))
	return &App{
		Config:          &config.Config{WorkingDir: svc.WorkingDir},
		CommandRegistry: reg,
		CommandServices: svc,
	}
}
