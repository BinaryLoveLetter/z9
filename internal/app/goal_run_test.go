package app

import (
	"testing"
	"time"

	"github.com/alaric-ai/alaric/internal/db"
	"github.com/alaric-ai/alaric/internal/goal"
	"github.com/alaric-ai/alaric/internal/harness"
)

func TestFinishGoalRunPersistsResolutionAccountingAndIdempotency(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("Connect failed: %v", err)
	}
	defer database.Close()

	application := testCommandAppWithDB(t, database)
	goalID, err := application.CommandServices.GoalCreate("evidence goal", 1000, "")
	if err != nil {
		t.Fatalf("GoalCreate failed: %v", err)
	}
	if _, err := application.CommandServices.GoalStepAdd(goalID, "collect evidence"); err != nil {
		t.Fatalf("GoalStepAdd failed: %v", err)
	}
	if err := application.CommandServices.GoalSetOutcome(goalID, "evidence collected", []goal.RubricItem{{
		Criterion: "steps_complete", Weight: 1, PassThreshold: 1,
	}}, 2); err != nil {
		t.Fatalf("GoalSetOutcome failed: %v", err)
	}

	metadata := map[string]any{"goal_id": goalID, "run_id": "run-app-1"}
	if err := application.beginGoalRun(metadata); err != nil {
		t.Fatalf("beginGoalRun failed: %v", err)
	}
	stats := harness.RunStats{
		Transition: harness.TransitionComplete, TurnCount: 2, ToolCallCount: 3,
		InputTokens: 10, OutputTokens: 5, Elapsed: 2 * time.Second,
	}
	resolution, err := application.finishGoalRun(metadata, stats, nil)
	if err != nil {
		t.Fatalf("finishGoalRun failed: %v", err)
	}
	if resolution.Decision != goal.RunDecisionContinue || resolution.Status != goal.StatusActive {
		t.Fatalf("unexpected resolution: %#v", resolution)
	}

	record, err := database.GetGoal(goalID)
	if err != nil {
		t.Fatalf("GetGoal failed: %v", err)
	}
	if record.TurnCount != 2 || record.ToolCallCount != 3 || record.TokenCount != 15 || record.IterationCount != 1 || record.LastRunID != "run-app-1" {
		t.Fatalf("persisted run facts are inaccurate: %#v", record)
	}
	if payload, _ := metadata["goal_resolution"].(map[string]any); payload["status"] != string(goal.StatusActive) || payload["decision"] != string(goal.RunDecisionContinue) {
		t.Fatalf("goal resolution metadata missing: %#v", metadata)
	}

	duplicate, err := application.finishGoalRun(metadata, stats, nil)
	if err != nil {
		t.Fatalf("duplicate finishGoalRun failed: %v", err)
	}
	if !duplicate.Duplicate {
		t.Fatalf("same run should be recognized as duplicate: %#v", duplicate)
	}
	record, err = database.GetGoal(goalID)
	if err != nil {
		t.Fatalf("GetGoal after duplicate failed: %v", err)
	}
	if record.TurnCount != 2 || record.ToolCallCount != 3 || record.TokenCount != 15 || record.IterationCount != 1 {
		t.Fatalf("duplicate finish changed persisted facts: %#v", record)
	}
}

func TestGoalRunLeaseSerializesSameGoal(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("Connect failed: %v", err)
	}
	defer database.Close()
	application := testCommandAppWithDB(t, database)
	goalID, err := application.CommandServices.GoalCreate("serial goal", 1000, "")
	if err != nil {
		t.Fatalf("GoalCreate failed: %v", err)
	}
	if _, err := application.CommandServices.GoalStepAdd(goalID, "one"); err != nil {
		t.Fatalf("GoalStepAdd failed: %v", err)
	}

	first := map[string]any{"goal_id": goalID, "run_id": "run-first"}
	second := map[string]any{"goal_id": goalID, "run_id": "run-second"}
	if err := application.beginGoalRun(first); err != nil {
		t.Fatalf("first begin failed: %v", err)
	}
	if err := application.beginGoalRun(second); err == nil {
		t.Fatal("concurrent run for the same Goal should be rejected")
	}
	resolution, err := application.finishGoalRun(first, harness.RunStats{Transition: harness.TransitionComplete}, nil)
	if err != nil || !resolution.ShouldContinue {
		t.Fatalf("first finish should leave goal continuable: resolution=%#v err=%v", resolution, err)
	}
	if err := application.beginGoalRun(second); err != nil {
		t.Fatalf("lease should be released after finish: %v", err)
	}
}

func TestFinishWebGoalRunStateUsesCoreResolution(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("Connect failed: %v", err)
	}
	defer database.Close()
	application := testCommandAppWithDB(t, database)
	goalID, err := application.CommandServices.GoalCreate("web evidence goal", 1000, "")
	if err != nil {
		t.Fatalf("GoalCreate failed: %v", err)
	}
	if _, err := application.CommandServices.GoalStepAdd(goalID, "collect"); err != nil {
		t.Fatalf("GoalStepAdd failed: %v", err)
	}

	srv := &webServer{app: application}
	pr := &pollRequest{}
	metadata := map[string]any{"goal_id": goalID, "description": "web evidence goal", "run_id": "run-web-1"}
	resolution := srv.finishWebGoalRunStateWithStats(pr, metadata, harness.RunStats{
		Transition: harness.TransitionComplete, TurnCount: 1,
	}, nil)
	if resolution.Status != goal.StatusActive || !resolution.ShouldContinue {
		t.Fatalf("web adapter ignored core resolution: %#v", resolution)
	}
	if len(pr.events) != 1 {
		t.Fatalf("expected one goal event, got %#v", pr.events)
	}
	data, _ := pr.events[0]["data"].(map[string]any)
	if data["status"] != string(goal.StatusActive) {
		t.Fatalf("web event status = %#v, want active", data["status"])
	}
}
