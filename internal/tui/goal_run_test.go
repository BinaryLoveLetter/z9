package tui

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/alaric-ai/alaric/internal/commands"
	"github.com/alaric-ai/alaric/internal/goal"
	"github.com/alaric-ai/alaric/internal/harness"
	"github.com/alaric-ai/alaric/internal/types"
)

type tuiGoalRunCoordinatorStub struct {
	begin    func(map[string]any) error
	finish   func(map[string]any, harness.RunStats, error) (goal.RunResolution, error)
	enqueued []string
}

func (s *tuiGoalRunCoordinatorStub) BeginGoalRun(metadata map[string]any) error {
	if s.begin == nil {
		return nil
	}
	return s.begin(metadata)
}

func (s *tuiGoalRunCoordinatorStub) FinishGoalRun(metadata map[string]any, stats harness.RunStats, runErr error) (goal.RunResolution, error) {
	if s.finish == nil {
		return goal.RunResolution{}, nil
	}
	return s.finish(metadata, stats, runErr)
}

func (s *tuiGoalRunCoordinatorStub) EnqueueGoalRun(goalID string) {
	s.enqueued = append(s.enqueued, goalID)
}

func TestGoalCommandBeginFailureStopsBeforeHarnessRun(t *testing.T) {
	h := harness.New(tuiTestProvider{}, "system", nil, nil, "session", 3, 4, types.ModeAcceptEdits, nil)
	model := NewModel()
	model.SetHarness(h, &types.Session{ID: "session"})
	beginErr := errors.New("goal is already running")
	coordinator := &tuiGoalRunCoordinatorStub{begin: func(metadata map[string]any) error {
		metadata["run_id"] = "run-blocked"
		return beginErr
	}}
	model.SetGoalRunCoordinator(coordinator)
	model.activeGoalID = "goal-1"
	model.activeGoalMetadata = map[string]any{"goal_id": "goal-1", "description": "blocked goal"}

	updated, _ := model.submitPromptFromCommand("continue blocked goal")
	got := updated.(*Model)
	if got.running || got.streaming {
		t.Fatal("begin failure must leave the TUI idle")
	}
	if got.activeGoalID != "" || got.activeGoalMetadata != nil {
		t.Fatalf("begin failure did not clear active goal state: id=%q metadata=%#v", got.activeGoalID, got.activeGoalMetadata)
	}
	if stats := h.RunStats(); stats.TurnCount != 0 {
		t.Fatalf("harness ran despite lease failure: %#v", stats)
	}
	if len(got.messages) == 0 || !got.messages[len(got.messages)-1].IsError || !strings.Contains(got.messages[len(got.messages)-1].Content, beginErr.Error()) {
		t.Fatalf("begin failure was not shown to the user: %#v", got.messages)
	}
}

func TestFinishActiveGoalUsesAuthoritativeStatsAndEnqueuesContinuation(t *testing.T) {
	var completed, failed bool
	var capturedMetadata map[string]any
	var capturedStats harness.RunStats
	var capturedErr error
	coordinator := &tuiGoalRunCoordinatorStub{finish: func(metadata map[string]any, stats harness.RunStats, runErr error) (goal.RunResolution, error) {
		capturedMetadata = metadata
		capturedStats = stats
		capturedErr = runErr
		return goal.RunResolution{Decision: goal.RunDecisionContinue, Status: goal.StatusActive, ShouldContinue: true}, nil
	}}
	model := NewModel()
	model.SetCommands(nil, &commands.ServiceContext{
		GoalComplete: func(string) error { completed = true; return nil },
		GoalFail:     func(string, string) error { failed = true; return nil },
	})
	model.SetGoalRunCoordinator(coordinator)
	model.activeGoalID = "goal-2"
	model.activeGoalMetadata = map[string]any{"goal_id": "goal-2", "run_id": "run-tui-2", "description": "continue goal"}
	stats := harness.RunStats{
		Transition: harness.TransitionComplete, TurnCount: 2, ToolCallCount: 3,
		InputTokens: 5, OutputTokens: 7, Elapsed: 2 * time.Second,
	}

	if err := model.finishActiveGoal(stats, nil); err != nil {
		t.Fatalf("finishActiveGoal: %v", err)
	}
	if capturedMetadata["run_id"] != "run-tui-2" || capturedStats != stats || capturedErr != nil {
		t.Fatalf("coordinator lost run facts: metadata=%#v stats=%#v err=%v", capturedMetadata, capturedStats, capturedErr)
	}
	if completed || failed {
		t.Fatalf("TUI called legacy completion callbacks: complete=%v failed=%v", completed, failed)
	}
	if len(coordinator.enqueued) != 1 || coordinator.enqueued[0] != "goal-2" {
		t.Fatalf("continuation was not enqueued exactly once: %#v", coordinator.enqueued)
	}
	if model.activeGoalID != "" || model.activeGoalMetadata != nil {
		t.Fatalf("finished run metadata was not cleared: id=%q metadata=%#v", model.activeGoalID, model.activeGoalMetadata)
	}
}

func TestRealRespondEmitsTerminalEventOnlyAfterGoalResolution(t *testing.T) {
	h := harness.New(tuiTestProvider{}, "system", nil, nil, "session", 3, 4, types.ModeAcceptEdits, nil)
	entered := make(chan harness.RunStats, 1)
	releaseFinish := make(chan struct{})
	coordinator := &tuiGoalRunCoordinatorStub{finish: func(_ map[string]any, stats harness.RunStats, _ error) (goal.RunResolution, error) {
		entered <- stats
		<-releaseFinish
		return goal.RunResolution{Decision: goal.RunDecisionComplete, Status: goal.StatusComplete}, nil
	}}
	model := NewModel()
	model.SetHarness(h, &types.Session{ID: "session"})
	model.SetGoalRunCoordinator(coordinator)
	model.activeGoalID = "goal-3"
	model.activeGoalMetadata = map[string]any{"goal_id": "goal-3", "run_id": "run-tui-3"}

	model.realRespond("finish goal")
	select {
	case event := <-model.eventCh:
		if event != EventStreamStart {
			t.Fatalf("first event = %v, want stream start", event)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("stream start was not emitted")
	}
	var stats harness.RunStats
	select {
	case stats = <-entered:
	case <-time.After(2 * time.Second):
		t.Fatal("goal resolution was not reached")
	}
	if stats != h.RunStats() || stats.TurnCount != 1 {
		t.Fatalf("finish received non-authoritative stats: got=%#v harness=%#v", stats, h.RunStats())
	}

	quietUntil := time.After(80 * time.Millisecond)
	for {
		select {
		case event := <-model.eventCh:
			if event == EventStreamDone || event == EventError {
				t.Fatalf("terminal event %v arrived before goal resolution", event)
			}
		case <-quietUntil:
			close(releaseFinish)
			goto waitTerminal
		}
	}

waitTerminal:
	select {
	case event := <-model.eventCh:
		if event != EventStreamDone {
			t.Fatalf("terminal event = %v, want stream done", event)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("terminal event was not emitted after goal resolution")
	}
	h.CloseEvents()
}

func TestFinishActiveGoalForwardsCancellationToCoordinator(t *testing.T) {
	var captured error
	coordinator := &tuiGoalRunCoordinatorStub{finish: func(_ map[string]any, _ harness.RunStats, runErr error) (goal.RunResolution, error) {
		captured = runErr
		return goal.RunResolution{Decision: goal.RunDecisionPaused, Status: goal.StatusPaused}, nil
	}}
	model := NewModel()
	model.SetGoalRunCoordinator(coordinator)
	model.activeGoalID = "goal-4"
	model.activeGoalMetadata = map[string]any{"goal_id": "goal-4", "run_id": "run-tui-4"}

	if err := model.finishActiveGoal(harness.RunStats{Transition: harness.TransitionAborted}, context.Canceled); err != nil {
		t.Fatalf("finishActiveGoal: %v", err)
	}
	if !errors.Is(captured, context.Canceled) {
		t.Fatalf("cancellation was not forwarded unchanged: %v", captured)
	}
}
