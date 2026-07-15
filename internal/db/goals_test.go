package db

import (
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
		"legacy-null-goal", "legacy goal", "active",
		0, 0, 0, 0, 0, now, now, 0, now, now,
	)
	if err != nil {
		t.Fatalf("insert legacy goal failed: %v", err)
	}

	m, err := database.GetGoal("legacy-null-goal")
	if err != nil {
		t.Fatalf("GetGoal failed for legacy NULL counters: %v", err)
	}
	if m.MaxIterations != 0 || m.IterationCount != 0 {
		t.Fatalf("legacy NULL counters should default to zero, got max=%d iteration=%d", m.MaxIterations, m.IterationCount)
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

	now := time.Now().Unix()
	model := &GoalModel{
		ID:               "test-goal-1",
		SessionID:        session.ID,
		Description:      "persist goal",
		Status:           "paused",
		TurnCount:        1,
		ToolCallCount:    7,
		TokenCount:       42,
		TokenBudget:      1234,
		WallClockMS:      3000,
		TimeBudgetMS:     120000,
		StartedAtUnix:    now,
		LastActiveAtUnix: now,
		CheckpointData:   "checkpoint",
		CheckpointToken:  21,
		LastRunID:        "run-persisted",
		StepsJSON:        `[{"id":"s1","title":"persist step","status":"running","attempt":1,"created_at":"2025-01-01T00:00:00Z","updated_at":"2025-01-01T00:00:00Z"}]`,
	}

	if err := database.SaveGoal(model); err != nil {
		t.Fatalf("SaveGoal failed: %v", err)
	}

	got, err := database.GetGoal("test-goal-1")
	if err != nil {
		t.Fatalf("GetGoal failed: %v", err)
	}
	if got.SessionID != session.ID {
		t.Fatalf("sessionID = %q, want %q", got.SessionID, session.ID)
	}
	if got.Description != "persist goal" || got.Status != "paused" {
		t.Fatalf("unexpected goal model: %#v", got)
	}
	if got.TokenCount != 42 || got.TokenBudget != 1234 || got.ToolCallCount != 7 {
		t.Fatalf("unexpected accounting: token_count=%d token_budget=%d tool_call_count=%d", got.TokenCount, got.TokenBudget, got.ToolCallCount)
	}
	if got.LastRunID != "run-persisted" {
		t.Fatalf("last_run_id = %q", got.LastRunID)
	}
	if got.StepsJSON == "" {
		t.Fatal("steps_json should not be empty")
	}

	// Update
	got.Status = "complete"
	got.StepsJSON = `[{"id":"s1","title":"persist step","status":"complete","attempt":1,"created_at":"2025-01-01T00:00:00Z","updated_at":"2025-01-01T00:00:00Z","completed_at":"2025-01-01T00:01:00Z"}]`
	if err := database.SaveGoal(got); err != nil {
		t.Fatalf("SaveGoal update failed: %v", err)
	}

	updated, err := database.GetGoal("test-goal-1")
	if err != nil {
		t.Fatalf("GetGoal after update failed: %v", err)
	}
	if updated.SessionID != session.ID {
		t.Fatalf("session association should persist, got %q", updated.SessionID)
	}
	if updated.Status != "complete" {
		t.Fatalf("goal status should be complete, got %s", updated.Status)
	}

	goals, err := database.ListGoals()
	if err != nil {
		t.Fatalf("ListGoals failed: %v", err)
	}
	if len(goals) != 1 || goals[0].ID != "test-goal-1" {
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

	model := &GoalModel{
		ID:               "cascade-goal",
		SessionID:        session.ID,
		Description:      "cascade goal",
		Status:           "active",
		TurnCount:        0,
		TokenCount:       0,
		TokenBudget:      100,
		WallClockMS:      0,
		TimeBudgetMS:     60000,
		StartedAtUnix:    time.Now().Unix(),
		LastActiveAtUnix: time.Now().Unix(),
	}
	if err := database.SaveGoal(model); err != nil {
		t.Fatalf("SaveGoal failed: %v", err)
	}
	if err := database.DeleteSession(session.ID); err != nil {
		t.Fatalf("DeleteSession failed: %v", err)
	}

	m, err := database.GetGoal("cascade-goal")
	if err != nil {
		t.Fatalf("GetGoal after delete failed: %v", err)
	}
	if m.SessionID != "" {
		t.Fatalf("session should be cleared after delete, got %q", m.SessionID)
	}
}
