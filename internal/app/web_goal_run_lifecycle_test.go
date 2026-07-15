package app

import (
	"context"
	"testing"
	"time"

	"github.com/alaric-ai/alaric/internal/db"
	"github.com/alaric-ai/alaric/internal/goal"
	"github.com/alaric-ai/alaric/internal/harness"
	"github.com/alaric-ai/alaric/internal/release"
	"github.com/alaric-ai/alaric/internal/types"
)

func TestWebGoalRunPersistsStatsAndContinuesWhenOutcomeIsUnmet(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()
	session, err := database.CreateSession(nil, "goal lifecycle", "")
	if err != nil {
		t.Fatalf("create session: %v", err)
	}

	application := testCommandAppWithDB(t, database)
	application.GoalScheduler = goal.NewScheduler(application.GoalManager, time.Hour)
	g := application.GoalManager.Create("collect account evidence", 1000, 0)
	if _, err := g.AddStep("collect one work sample"); err != nil {
		t.Fatalf("add step: %v", err)
	}
	if err := g.SetOutcome("evidence collected", []goal.RubricItem{{
		Criterion: "steps_complete", Weight: 1, PassThreshold: 1,
	}}, 2); err != nil {
		t.Fatalf("set outcome: %v", err)
	}
	if err := application.saveGoal(g, session.ID); err != nil {
		t.Fatalf("save goal: %v", err)
	}

	settings := defaultSettings()
	settings.LocalRunnerEnabled = false
	settings.AutoRunHeavyValidation = true
	srv := &webServer{
		app:      application,
		settings: settings,
		newHarness: func(sessionID *string, _ int, _ string) (webHarnessRunner, *types.Session, error) {
			fake := newFakeWebHarness()
			fake.database = database
			fake.sessionID = *sessionID
			return fake, session, nil
		},
		runValidation: func(string, time.Duration) webValidationRunner {
			return fakeValidationRunner{status: release.StatusPassed}
		},
	}

	started, err := srv.startWebRun(context.Background(), webStartRequest{
		SessionID: session.ID,
		Message:   "帮我修复登录页并测试",
		startMetadata: map[string]any{
			"goal_id":     g.ID,
			"description": g.Description,
		},
	})
	if err != nil {
		t.Fatalf("startWebRun: %v", err)
	}
	events, done := pollRunEventsForTest(t, srv, started.RequestID, 5*time.Second)
	if !done {
		t.Fatalf("goal run did not finish: %#v", eventNames(events))
	}

	record, err := database.GetGoal(g.ID)
	if err != nil {
		t.Fatalf("get goal: %v", err)
	}
	if record.Status != string(goal.StatusActive) || record.IterationCount != 1 {
		t.Fatalf("unmet outcome must remain active after one iteration: %#v", record)
	}
	if record.TurnCount != 1 || record.ToolCallCount != 1 || record.TokenCount != 16 {
		t.Fatalf("web run facts were not persisted accurately: %#v", record)
	}
	if record.LastRunID != started.RunID {
		t.Fatalf("persisted last run id = %q, want %q", record.LastRunID, started.RunID)
	}
	if queued := application.GoalScheduler.Snapshot().Queued; queued != 1 {
		t.Fatalf("continuable goal should be queued once, got %d", queued)
	}
	statuses := taskRunStatuses(events)
	if indexOf(statuses, "continuing") < 0 || indexOf(statuses, "done") >= 0 {
		t.Fatalf("unfinished goal must not be presented as done: %#v", statuses)
	}
	report := finalReportData(events)
	if report["status"] != "incomplete" {
		t.Fatalf("final report status = %#v, want incomplete: %#v", report["status"], report)
	}
	resolution, _ := report["goal_resolution"].(map[string]any)
	if resolution["status"] != string(goal.StatusActive) || resolution["should_continue"] != true {
		t.Fatalf("final report lost goal resolution facts: %#v", report)
	}
	metrics, _ := report["goal_run_metrics"].(map[string]any)
	if turns, ok := webFinalReportInt64(metrics["turn_count"]); !ok || turns != 1 {
		t.Fatalf("final report lost turn_count: %#v", metrics)
	}
	if calls, ok := webFinalReportInt64(metrics["tool_call_count"]); !ok || calls != 1 {
		t.Fatalf("final report lost tool_call_count: %#v", metrics)
	}
	if tokens, ok := webFinalReportInt64(metrics["input_tokens"]); !ok || tokens != 12 {
		t.Fatalf("final report lost input_tokens: %#v", metrics)
	}
}

func TestWebGoalRunResolvesAfterValidationAndNeverCompletesFailedEvidence(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()
	session, err := database.CreateSession(nil, "goal validation", "")
	if err != nil {
		t.Fatalf("create session: %v", err)
	}

	application := testCommandAppWithDB(t, database)
	application.GoalScheduler = goal.NewScheduler(application.GoalManager, time.Hour)
	g := application.GoalManager.Create("validated delivery", 1000, 0)
	step, err := g.AddStep("deliver change")
	if err != nil {
		t.Fatalf("add step: %v", err)
	}
	if err := g.CompleteStep(step.ID); err != nil {
		t.Fatalf("complete step: %v", err)
	}
	if err := g.SetOutcome("change is delivered and validated", []goal.RubricItem{{
		Criterion: "steps_complete", Weight: 1, PassThreshold: 1,
	}}, 2); err != nil {
		t.Fatalf("set outcome: %v", err)
	}
	if err := application.saveGoal(g, session.ID); err != nil {
		t.Fatalf("save goal: %v", err)
	}

	validation := &sequentialValidationRunner{
		ids:      make(chan []string, 2),
		statuses: []release.Status{release.StatusFailed, release.StatusFailed},
	}
	settings := defaultSettings()
	settings.LocalRunnerEnabled = false
	settings.AutoRunHeavyValidation = true
	srv := &webServer{
		app:      application,
		settings: settings,
		newHarness: func(_ *string, _ int, _ string) (webHarnessRunner, *types.Session, error) {
			return newFakeWebHarness(), session, nil
		},
		runValidation: func(string, time.Duration) webValidationRunner { return validation },
	}

	started, err := srv.startWebRun(context.Background(), webStartRequest{
		SessionID: session.ID,
		Message:   "帮我修复登录页并测试",
		startMetadata: map[string]any{
			"goal_id":     g.ID,
			"description": g.Description,
		},
	})
	if err != nil {
		t.Fatalf("startWebRun: %v", err)
	}
	events, done := pollRunEventsForTest(t, srv, started.RequestID, 5*time.Second)
	if !done {
		t.Fatalf("goal validation run did not finish: %#v", eventNames(events))
	}
	record, err := database.GetGoal(g.ID)
	if err != nil {
		t.Fatalf("get goal: %v", err)
	}
	if record.Status == string(goal.StatusComplete) {
		t.Fatalf("failed validation must not persist a complete goal: %#v", record)
	}
	if record.TurnCount != 2 || record.ToolCallCount != 2 || record.TokenCount != 32 {
		t.Fatalf("retry stats should be combined into the run facts: %#v", record)
	}
	if queued := application.GoalScheduler.Snapshot().Queued; queued != 1 {
		t.Fatalf("validation gap should enqueue another goal iteration, got %d", queued)
	}
	report := finalReportData(events)
	resolution, _ := report["goal_resolution"].(map[string]any)
	if resolution["status"] == string(goal.StatusComplete) {
		t.Fatalf("final report must preserve failed validation resolution: %#v", report)
	}
	if report["status"] != "failed" {
		t.Fatalf("failed validation report status = %#v, want failed", report["status"])
	}
}

func TestCombineWebHarnessRunStats(t *testing.T) {
	combined := combineWebHarnessRunStats(
		harness.RunStats{Transition: harness.TransitionComplete, TurnCount: 1, ToolCallCount: 2, InputTokens: 3, OutputTokens: 4, Elapsed: time.Second},
		harness.RunStats{Transition: harness.TransitionMaxTurns, TurnCount: 5, ToolCallCount: 6, InputTokens: 7, OutputTokens: 8, Elapsed: 2 * time.Second},
	)
	if combined.Transition != harness.TransitionMaxTurns || combined.TurnCount != 6 || combined.ToolCallCount != 8 || combined.InputTokens != 10 || combined.OutputTokens != 12 || combined.Elapsed != 3*time.Second {
		t.Fatalf("combined stats = %#v", combined)
	}
}
