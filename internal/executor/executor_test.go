package executor

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/alaric-ai/alaric/internal/tools"
	"github.com/alaric-ai/alaric/internal/types"

	"encoding/json"
)

type mockTool struct{ name string }

func (m mockTool) Info() tools.ToolDef {
	return tools.ToolDef{Name: m.name, IsConcurrencySafe: true}
}
func (m mockTool) ValidateInput(input map[string]any) error { return nil }
func (m mockTool) CheckPermissions(input map[string]any, ctx types.ToolContext) types.PermissionDecision {
	return types.PermissionDecision{Behavior: "allow"}
}
func (m mockTool) Execute(ctx context.Context, input map[string]any, tc types.ToolContext) (types.ToolResult, error) {
	return types.ToolResult{Content: "ok"}, nil
}

type blockingTool struct {
	name string
	done chan struct{}
}

func (m blockingTool) Info() tools.ToolDef {
	return tools.ToolDef{Name: m.name, IsConcurrencySafe: true}
}
func (m blockingTool) ValidateInput(input map[string]any) error { return nil }
func (m blockingTool) CheckPermissions(input map[string]any, ctx types.ToolContext) types.PermissionDecision {
	return types.PermissionDecision{Behavior: "allow"}
}
func (m blockingTool) Execute(ctx context.Context, input map[string]any, tc types.ToolContext) (types.ToolResult, error) {
	<-ctx.Done()
	close(m.done)
	return types.ToolResult{Content: "late result"}, errors.New("late return after interrupt")
}

type errorTool struct{ name string }

func (m errorTool) Info() tools.ToolDef {
	return tools.ToolDef{Name: m.name, IsConcurrencySafe: true}
}
func (m errorTool) ValidateInput(input map[string]any) error { return nil }
func (m errorTool) CheckPermissions(input map[string]any, ctx types.ToolContext) types.PermissionDecision {
	return types.PermissionDecision{Behavior: "allow"}
}
func (m errorTool) Execute(ctx context.Context, input map[string]any, tc types.ToolContext) (types.ToolResult, error) {
	return types.ToolResult{}, errors.New("tool exploded")
}

type panicTool struct{ name string }

func (m panicTool) Info() tools.ToolDef {
	return tools.ToolDef{Name: m.name, IsConcurrencySafe: true}
}
func (m panicTool) ValidateInput(input map[string]any) error { return nil }
func (m panicTool) CheckPermissions(input map[string]any, ctx types.ToolContext) types.PermissionDecision {
	return types.PermissionDecision{Behavior: "allow"}
}
func (m panicTool) Execute(ctx context.Context, input map[string]any, tc types.ToolContext) (types.ToolResult, error) {
	panic("boom")
}

func TestNewStreamingExecutor(t *testing.T) {
	e := NewStreamingExecutor()
	if e == nil || e.HasPending() || e.HasCompleted() {
		t.Fatal("new executor should have no pending or completed tasks")
	}
}

func TestQueueTaskAndWaitAll(t *testing.T) {
	e := NewStreamingExecutor()
	ctx := context.Background()
	tool := mockTool{name: "mock"}

	e.QueueTask(ctx, ToolTask{
		Call:    types.ToolCall{ID: "call1", Input: json.RawMessage("{}")},
		Tool:    tool,
		Input:   map[string]any{},
		Context: types.ToolContext{},
	})

	results := e.WaitAll(ctx)
	if len(results) != 1 {
		t.Fatalf("expected 1 result, got %d", len(results))
	}
	if r, ok := results["call1"]; !ok || r.CallID != "call1" {
		t.Fatal("unexpected result")
	}
	if e.HasPending() {
		t.Fatal("should have no pending tasks")
	}
}

func TestQueueTaskSync(t *testing.T) {
	e := NewStreamingExecutor()
	ctx := context.Background()
	tool := mockTool{name: "mock"}

	result := e.QueueTaskSync(ctx, ToolTask{
		Call:    types.ToolCall{ID: "call_sync", Input: json.RawMessage("{}")},
		Tool:    tool,
		Input:   map[string]any{},
		Context: types.ToolContext{},
	})
	if result == nil || result.CallID != "call_sync" {
		t.Fatal("unexpected sync result")
	}
	if e.HasPending() {
		t.Fatal("sync task should not be pending")
	}
}

func TestInterrupt(t *testing.T) {
	e := NewStreamingExecutor()
	ctx := context.Background()

	e.QueueTask(ctx, ToolTask{
		Call:    types.ToolCall{ID: "block1", Input: json.RawMessage("{}")},
		Tool:    mockTool{name: "blocker"},
		Input:   map[string]any{},
		Context: types.ToolContext{},
	})
	time.Sleep(10 * time.Millisecond)
	e.Interrupt()

	if e.HasPending() {
		t.Fatal("interrupt should clear pending tasks")
	}
	if !e.HasCompleted() {
		t.Fatal("interrupted tasks should appear in completed")
	}
}

func TestInterruptKeepsInterruptedResultAndDoesNotPoisonNextTask(t *testing.T) {
	e := NewStreamingExecutor()
	done := make(chan struct{})

	e.QueueTask(context.Background(), ToolTask{
		Call:    types.ToolCall{ID: "block1", Input: json.RawMessage("{}")},
		Tool:    blockingTool{name: "blocker", done: done},
		Input:   map[string]any{},
		Context: types.ToolContext{},
	})

	for i := 0; i < 50 && !e.HasPending(); i++ {
		time.Sleep(time.Millisecond)
	}
	e.Interrupt()
	<-done

	results := e.WaitAll(context.Background())
	if got := results["block1"].Result.Error; got != "interrupted" {
		t.Fatalf("interrupted result was overwritten: %q", got)
	}
	if e.HasPending() {
		t.Fatal("interrupted task should not leave pending state")
	}

	e.QueueTask(context.Background(), ToolTask{
		Call:    types.ToolCall{ID: "next", Input: json.RawMessage("{}")},
		Tool:    mockTool{name: "mock"},
		Input:   map[string]any{},
		Context: types.ToolContext{},
	})
	nextResults := e.WaitAll(context.Background())
	if got := nextResults["next"].Result.Content; got != "ok" {
		t.Fatalf("next task result = %q, want ok", got)
	}
}

func TestQueueTaskNormalizesExecuteError(t *testing.T) {
	e := NewStreamingExecutor()
	e.QueueTask(context.Background(), ToolTask{
		Call:    types.ToolCall{ID: "err1", Input: json.RawMessage("{}")},
		Tool:    errorTool{name: "error"},
		Input:   map[string]any{},
		Context: types.ToolContext{},
	})

	results := e.WaitAll(context.Background())
	result := results["err1"]
	if result == nil {
		t.Fatal("missing error tool result")
	}
	if !result.Result.IsError {
		t.Fatal("execute error should be normalized into an error tool result")
	}
	if result.Result.Error != "tool exploded" || result.Result.Content != "tool exploded" {
		t.Fatalf("unexpected normalized error result: %#v", result.Result)
	}
}

func TestQueueTaskNormalizesPanicRecovery(t *testing.T) {
	e := NewStreamingExecutor()
	e.QueueTask(context.Background(), ToolTask{
		Call:    types.ToolCall{ID: "panic1", Input: json.RawMessage("{}")},
		Tool:    panicTool{name: "panic"},
		Input:   map[string]any{},
		Context: types.ToolContext{},
	})

	results := e.WaitAll(context.Background())
	result := results["panic1"]
	if result == nil {
		t.Fatal("missing panic tool result")
	}
	if !result.Result.IsError || !strings.Contains(result.Result.Error, "panic") {
		t.Fatalf("panic should be normalized into an error tool result: %#v", result.Result)
	}
}

func TestBuildToolResultMessages(t *testing.T) {
	results := map[string]*ToolTaskResult{
		"call1": {CallID: "call1", Result: types.ToolResult{Content: "hello"}},
		"call2": {CallID: "call2", Result: types.ToolResult{IsError: true, Error: "something went wrong"}},
		"call3": {CallID: "call3", Result: types.ToolResult{
			Content: "vision",
			Images:  []types.ImageArtifact{{ID: "img_1", MimeType: "image/png"}},
			Vision:  &types.VisionObservation{Mode: "local_fallback", Summary: "captured"},
		}},
	}
	msgs := BuildToolResultMessages(results)
	if len(msgs) != 3 {
		t.Fatalf("expected 3 messages, got %d", len(msgs))
	}
	foundVision := false
	for _, msg := range msgs {
		if msg.Role != types.RoleTool {
			t.Fatalf("expected tool role, got %s", msg.Role)
		}
		for _, part := range msg.Parts {
			if tr, ok := part.(types.ToolResult); ok && tr.ToolCallID == "call3" {
				foundVision = len(tr.Images) == 1 && tr.Vision != nil
			}
		}
	}
	if !foundVision {
		t.Fatal("expected image artifact and vision observation to be preserved")
	}
}

func TestBuildToolResultMessagesForCallsPreservesCallOrder(t *testing.T) {
	calls := []types.ToolCall{
		{ID: "call_b"},
		{ID: "call_a"},
		{ID: "call_c"},
	}
	results := map[string]*ToolTaskResult{
		"call_c": {CallID: "call_c", Result: types.ToolResult{Content: "third"}},
		"call_a": {CallID: "call_a", Result: types.ToolResult{Content: "second"}},
		"call_b": {CallID: "call_b", Result: types.ToolResult{Content: "first"}},
	}

	msgs := BuildToolResultMessagesForCalls(calls, results)
	assertToolResultOrder(t, msgs, []string{"call_b", "call_a", "call_c"})
}

func TestOrderedToolTaskResultsForCallsAppendsOrphansDeterministically(t *testing.T) {
	calls := []types.ToolCall{{ID: "call_b"}}
	results := map[string]*ToolTaskResult{
		"orphan_z": {CallID: "orphan_z", Result: types.ToolResult{Content: "z"}},
		"call_b":   {CallID: "call_b", Result: types.ToolResult{Content: "b"}},
		"orphan_a": {CallID: "orphan_a", Result: types.ToolResult{Content: "a"}},
	}

	ordered := OrderedToolTaskResultsForCalls(calls, results)
	if len(ordered) != 3 {
		t.Fatalf("expected 3 ordered results, got %d", len(ordered))
	}
	for i, want := range []string{"call_b", "orphan_a", "orphan_z"} {
		if ordered[i].CallID != want {
			t.Fatalf("ordered[%d] = %s, want %s", i, ordered[i].CallID, want)
		}
	}
}

func assertToolResultOrder(t *testing.T, msgs []types.Message, want []string) {
	t.Helper()
	if len(msgs) != len(want) {
		t.Fatalf("expected %d messages, got %d", len(want), len(msgs))
	}
	for i, msg := range msgs {
		if len(msg.Parts) != 1 {
			t.Fatalf("message %d expected 1 part, got %d", i, len(msg.Parts))
		}
		tr, ok := msg.Parts[0].(types.ToolResult)
		if !ok {
			t.Fatalf("message %d part has type %T, want ToolResult", i, msg.Parts[0])
		}
		if tr.ToolCallID != want[i] {
			t.Fatalf("message %d call ID = %s, want %s", i, tr.ToolCallID, want[i])
		}
	}
}

func TestParseToolInput(t *testing.T) {
	input, err := ParseToolInput(types.ToolCall{ID: "1", Input: json.RawMessage("{}")})
	if err != nil || len(input) != 0 {
		t.Fatal("empty input should return empty map")
	}
	input, err = ParseToolInput(types.ToolCall{ID: "2", Input: json.RawMessage(`{"key":"value"}`)})
	if err != nil || input["key"] != "value" {
		t.Fatal("failed to parse valid JSON input")
	}
	_, err = ParseToolInput(types.ToolCall{ID: "3", Input: json.RawMessage("not json")})
	if err == nil {
		t.Fatal("expected error for invalid JSON")
	}
}
