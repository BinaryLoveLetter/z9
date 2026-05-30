package db

import (
	"github.com/alaric-ai/alaric/internal/goal"
	"testing"
	"time"
)

func TestGoalScanAllowsLegacyNullOutcomeCounters(t *testing.T) {
	database, err := Connect(t.TempDir())
	if err != nil {
		t.Fatalf("Connect failed: %v", err)
	}
	defer database.Close()

	now := time.Now().Unix()
	_, err = database.Conn().Exec(
		`INSERT INTO goals (
			id, description, status, turn_count, token_count, token_budget,
			wall_clock_ms, time_budget_ms, started_at, last_active_at,
			checkpoint_token, max_iterations, iteration_count, created_at, updated_at
		 ) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, NULL, NULL, ?, ?)`,
		"legacy-null-goal", "legacy goal", string(goal.StatusActive),
		0, 0, 0, 0, 0, now, now, 0, now, now,
	)
	if err != nil {
		t.Fatalf("insert legacy goal failed: %v", err)
	}

	rec, err := database.GetGoal("legacy-null-goal")
	if err != nil {
		t.Fatalf("GetGoal failed for legacy NULL counters: %v", err)
	}
	snap := rec.Goal.Snapshot()
	if snap.MaxIterations != 0 || snap.IterationCount != 0 {
		t.Fatalf("legacy NULL counters should default to zero, got max=%d iteration=%d", snap.MaxIterations, snap.IterationCount)
	}
}

func TestSaveAndGetGoal(t *testing.T) {
	database, err := Connect(t.TempDir())
	if err != nil {
		t.Fatalf("Connect failed: %v", err)
	}
	defer database.Close()

	session, err := database.CreateSession(nil, "goal session", "")
	if err != nil {
		t.Fatalf("CreateSession failed: %v", err)
	}

	g := goal.NewGoal("persist goal", 1234, 2*time.Minute)
	g.Account(42, 3*time.Second)
	g.SaveCheckpoint("checkpoint", 21)
	step, err := g.AddStep("persist step")
	if err != nil {
		t.Fatalf("AddStep failed: %v", err)
	}
	if err := g.StartStep(step.ID); err != nil {
		t.Fatalf("StartStep failed: %v", err)
	}
	g.Pause()

	if err := database.SaveGoal(g, session.ID); err != nil {
		t.Fatalf("SaveGoal failed: %v", err)
	}

	rec, err := database.GetGoal(g.ID)
	if err != nil {
		t.Fatalf("GetGoal failed: %v", err)
	}
	if rec.SessionID != session.ID {
		t.Fatalf("sessionID = %q, want %q", rec.SessionID, session.ID)
	}
	if rec.Goal == nil {
		t.Fatal("goal record missing goal")
	}
	if rec.Goal.Description != "persist goal" || rec.Goal.Status != goal.StatusPaused {
		t.Fatalf("unexpected goal snapshot: %#v", rec.Goal)
	}
	if rec.Goal.Accounting.TokenCount != 42 || rec.Goal.Accounting.TokenBudget != 1234 {
		t.Fatalf("unexpected accounting: %#v", rec.Goal.Accounting)
	}
	steps := rec.Goal.Steps()
	if len(steps) != 1 || steps[0].Title != "persist step" || steps[0].Status != goal.GoalStepRunning {
		t.Fatalf("unexpected persisted steps: %#v", steps)
	}

	g.Complete()
	if err := g.CompleteStep(step.ID); err != nil {
		t.Fatalf("CompleteStep failed: %v", err)
	}
	if err := database.SaveGoal(g, ""); err != nil {
		t.Fatalf("SaveGoal update failed: %v", err)
	}

	updated, err := database.GetGoal(g.ID)
	if err != nil {
		t.Fatalf("GetGoal after update failed: %v", err)
	}
	if updated.SessionID != session.ID {
		t.Fatalf("session association should persist, got %q", updated.SessionID)
	}
	if updated.Goal.Status != goal.StatusComplete {
		t.Fatalf("goal status should be complete, got %s", updated.Goal.Status)
	}
	if steps := updated.Goal.Steps(); len(steps) != 1 || steps[0].Status != goal.GoalStepComplete {
		t.Fatalf("goal steps should be complete, got %#v", steps)
	}

	goals, err := database.ListGoals()
	if err != nil {
		t.Fatalf("ListGoals failed: %v", err)
	}
	if len(goals) != 1 || goals[0].Goal == nil || goals[0].Goal.ID != g.ID {
		t.Fatalf("unexpected goal list: %#v", goals)
	}
}

func TestGoalSessionCascadeOnDelete(t *testing.T) {
	database, err := Connect(t.TempDir())
	if err != nil {
		t.Fatalf("Connect failed: %v", err)
	}
	defer database.Close()

	session, err := database.CreateSession(nil, "goal cascade", "")
	if err != nil {
		t.Fatalf("CreateSession failed: %v", err)
	}

	g := goal.NewGoal("cascade goal", 100, time.Minute)
	if err := database.SaveGoal(g, session.ID); err != nil {
		t.Fatalf("SaveGoal failed: %v", err)
	}
	if err := database.DeleteSession(session.ID); err != nil {
		t.Fatalf("DeleteSession failed: %v", err)
	}

	rec, err := database.GetGoal(g.ID)
	if err != nil {
		t.Fatalf("GetGoal after delete failed: %v", err)
	}
	if rec.SessionID != "" {
		t.Fatalf("session should be cleared after delete, got %q", rec.SessionID)
	}
}
