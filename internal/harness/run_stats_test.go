package harness

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/alaric-ai/alaric/internal/tools"
	"github.com/alaric-ai/alaric/internal/types"
)

func TestRunStatsAreAuthoritativeAndResetPerRun(t *testing.T) {
	provider := &mockProvider{
		responses: []string{"first", "second"},
		toolCalls: []types.ToolCall{{
			ID: "call-1", Name: "read-only", Input: json.RawMessage(`{}`),
		}},
		usage: &types.TokenUsage{InputTokens: 12, OutputTokens: 4},
	}
	tool := stubHarnessTool{
		BaseTool: tools.NewBaseTool("read-only", "read-only test tool", true, true, nil),
		result:   types.ToolResult{Content: "ok"},
	}
	h := New(provider, "system", []tools.Tool{tool}, nil, "", 2, 8, types.ModeAcceptEdits, nil)

	if _, err := h.Run(context.Background(), []types.Message{{
		Role: types.RoleUser, Parts: []types.ContentPart{types.TextContent{Text: "run"}},
	}}); err != nil {
		t.Fatalf("Run failed: %v", err)
	}
	stats := h.RunStats()
	if stats.Transition != TransitionMaxTurns || stats.TurnCount != 2 || stats.ToolCallCount != 2 {
		t.Fatalf("unexpected run stats: %#v", stats)
	}
	if stats.InputTokens != 24 || stats.OutputTokens != 8 {
		t.Fatalf("usage stats = %#v, want input=24 output=8", stats)
	}
	if stats.Elapsed <= 0 {
		t.Fatalf("elapsed should be recorded: %#v", stats)
	}

	if _, err := h.Run(context.Background(), []types.Message{{
		Role: types.RoleUser, Parts: []types.ContentPart{types.TextContent{Text: "second invocation"}},
	}}); err != nil {
		t.Fatalf("second Run failed: %v", err)
	}
	reset := h.RunStats()
	if reset.TurnCount != 0 || reset.ToolCallCount != 0 || reset.InputTokens != 0 || reset.OutputTokens != 0 {
		t.Fatalf("RunStats leaked previous invocation: %#v", reset)
	}
}
