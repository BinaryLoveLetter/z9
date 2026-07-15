package runner

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/alaric-ai/alaric/internal/harness"
	"github.com/alaric-ai/alaric/internal/types"
)

func TestLocalRunnerAdaptsHarnessRun(t *testing.T) {
	fake := newFakeLocalHarness()
	r := NewLocalRunner(func(context.Context, Spec) (LocalHarness, error) {
		return fake, nil
	})
	r.now = fixedRunnerClock()
	ctx := context.Background()
	spec := Spec{ID: "run-1", Kind: KindLocal, Prompt: "fix tests", WorkingDir: t.TempDir(), Metadata: map[string]any{"source": "test"}}

	prepared, err := r.Prepare(ctx, spec)
	if err != nil {
		t.Fatalf("Prepare failed: %v", err)
	}
	if prepared.RunID != "run-1" || prepared.Kind != KindLocal || prepared.Metadata["source"] != "test" {
		t.Fatalf("unexpected prepared result: %#v", prepared)
	}
	result, err := r.Run(ctx, prepared, spec)
	if err != nil {
		t.Fatalf("Run failed: %v", err)
	}
	if result.Status != StatusCompleted || result.Artifact.Status != StatusCompleted {
		t.Fatalf("unexpected result: %#v", result)
	}
	if result.RunStats.TurnCount != 2 || result.RunStats.ToolCallCount != 1 || result.RunStats.InputTokens != 12 || result.RunStats.OutputTokens != 4 {
		t.Fatalf("runner lost harness stats: %#v", result.RunStats)
	}
	if result.Artifact.Summary != "done" {
		t.Fatalf("artifact summary = %q", result.Artifact.Summary)
	}
	if len(fake.received) != 1 || firstUserText(fake.received) != "fix tests" {
		t.Fatalf("harness did not receive prompt as message: %#v", fake.received)
	}
	artifact, err := r.CollectArtifacts(ctx, prepared)
	if err != nil {
		t.Fatalf("CollectArtifacts failed: %v", err)
	}
	if artifact.RunID != "run-1" || artifact.Status != StatusCompleted {
		t.Fatalf("unexpected artifact: %#v", artifact)
	}

	events := drainRunnerEvents(r.Events())
	if !hasRunnerEvent(events, EventPrepared) || !hasRunnerEvent(events, EventStarted) || !hasRunnerEvent(events, EventToolCall) || !hasRunnerEvent(events, EventToolResult) || !hasRunnerEvent(events, EventCompleted) {
		t.Fatalf("missing adapted runner events: %#v", events)
	}
}

func TestLocalRunnerUsesProvidedMessages(t *testing.T) {
	fake := newFakeLocalHarness()
	r := NewLocalRunner(func(context.Context, Spec) (LocalHarness, error) {
		return fake, nil
	})
	spec := Spec{
		ID:   "run-2",
		Kind: KindLocal,
		Messages: []types.Message{{
			Role:  types.RoleUser,
			Parts: []types.ContentPart{types.TextContent{Text: "existing"}},
		}},
	}
	prepared, err := r.Prepare(context.Background(), spec)
	if err != nil {
		t.Fatalf("Prepare failed: %v", err)
	}
	if _, err := r.Run(context.Background(), prepared, spec); err != nil {
		t.Fatalf("Run failed: %v", err)
	}
	if firstUserText(fake.received) != "existing" {
		t.Fatalf("expected provided message, got %#v", fake.received)
	}
}

func TestLocalRunnerFactoryUnavailable(t *testing.T) {
	r := NewLocalRunner(nil)
	spec := Spec{ID: "run-3", Kind: KindLocal, Prompt: "work"}
	prepared, err := r.Prepare(context.Background(), spec)
	if err != nil {
		t.Fatalf("Prepare failed: %v", err)
	}
	_, err = r.Run(context.Background(), prepared, spec)
	var unavailable UnavailableError
	if !errors.As(err, &unavailable) {
		t.Fatalf("expected UnavailableError, got %v", err)
	}
	if unavailable.Reason != UnavailableNotConfigured {
		t.Fatalf("reason = %s", unavailable.Reason)
	}
}

func TestLocalRunnerRejectsWrongKind(t *testing.T) {
	r := NewLocalRunner(func(context.Context, Spec) (LocalHarness, error) {
		return newFakeLocalHarness(), nil
	})
	if _, err := r.Prepare(context.Background(), Spec{Kind: KindCloud, Prompt: "work"}); err == nil {
		t.Fatal("expected local runner to reject cloud spec")
	}
}

func TestLocalRunnerCleanupEmitsEvent(t *testing.T) {
	r := NewLocalRunner(func(context.Context, Spec) (LocalHarness, error) {
		return newFakeLocalHarness(), nil
	})
	if err := r.Cleanup(context.Background(), Prepared{RunID: "run-clean"}); err != nil {
		t.Fatalf("Cleanup failed: %v", err)
	}
	events := drainRunnerEvents(r.Events())
	if !hasRunnerEvent(events, EventCleanup) {
		t.Fatalf("cleanup event missing: %#v", events)
	}
}

type fakeLocalHarness struct {
	events   chan harness.Event
	received []types.Message
	stats    harness.RunStats
}

func newFakeLocalHarness() *fakeLocalHarness {
	return &fakeLocalHarness{
		events: make(chan harness.Event, 4),
		stats: harness.RunStats{
			Transition: harness.TransitionComplete, TurnCount: 2, ToolCallCount: 1, InputTokens: 12, OutputTokens: 4,
		},
	}
}

func (f *fakeLocalHarness) Run(ctx context.Context, messages []types.Message) ([]types.Message, error) {
	f.received = append([]types.Message(nil), messages...)
	f.events <- harness.Event{Type: harness.EventToolCall, Data: harness.ToolCallData{ID: "call-1", Name: "bash"}}
	f.events <- harness.Event{Type: harness.EventToolResult, Data: harness.ToolResultData{CallID: "call-1", Name: "bash", Content: "ok"}}
	f.events <- harness.Event{Type: harness.EventTurnComplete}
	return append(messages, types.Message{Role: types.RoleAssistant, Parts: []types.ContentPart{types.TextContent{Text: "done"}}}), nil
}

func (f *fakeLocalHarness) Events() <-chan harness.Event { return f.events }

func (f *fakeLocalHarness) CloseEvents() { close(f.events) }

func (f *fakeLocalHarness) RunStats() harness.RunStats { return f.stats }

func fixedRunnerClock() func() time.Time {
	now := time.Unix(1000, 0)
	return func() time.Time {
		now = now.Add(time.Second)
		return now
	}
}

func drainRunnerEvents(ch <-chan Event) []Event {
	var events []Event
	for {
		select {
		case event := <-ch:
			events = append(events, event)
		default:
			return events
		}
	}
}

func hasRunnerEvent(events []Event, eventType EventType) bool {
	for _, event := range events {
		if event.Type == eventType {
			return true
		}
	}
	return false
}

func firstUserText(messages []types.Message) string {
	for _, message := range messages {
		if message.Role != types.RoleUser {
			continue
		}
		for _, part := range message.Parts {
			if text, ok := part.(types.TextContent); ok {
				return text.Text
			}
		}
	}
	return ""
}
