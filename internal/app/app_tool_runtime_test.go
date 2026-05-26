package app

import (
	"context"
	"github.com/alaric-ai/alaric/internal/hooks"
	"github.com/alaric-ai/alaric/internal/types"
	"testing"
	"time"
)

type appTestDiagnosticRefresher struct {
	calls  int
	last   types.ToolHookData
	result types.ToolResult
}

func (r *appTestDiagnosticRefresher) RefreshFromTool(ctx context.Context, data types.ToolHookData, result types.ToolResult) error {
	r.calls++
	r.last = data
	r.result = result
	return nil
}

func TestToolRuntimeRefreshesDiagnosticsAfterPostHook(t *testing.T) {
	hookEngine := hooks.NewEngine()
	hookEngine.Register(hooks.Handler{
		EventName: string(hooks.EventPostToolUse),
		Command:   `echo {"outcome":"allow"}`,
		Timeout:   time.Second,
	})
	refresher := &appTestDiagnosticRefresher{}
	runtime := &ToolRuntime{
		HookEngine:  hookEngine,
		Diagnostics: refresher,
	}

	runtime.PostToolUse(context.Background(), types.ToolHookData{
		ToolName:  "write",
		Input:     map[string]any{"file_path": "main.go"},
		SessionID: "session-1",
	}, types.ToolResult{Content: "ok"})

	if refresher.calls != 1 {
		t.Fatalf("diagnostics refresh calls = %d, want 1", refresher.calls)
	}
	if refresher.last.ToolName != "write" || refresher.last.Input["file_path"] != "main.go" {
		t.Fatalf("unexpected refresh data: %#v", refresher.last)
	}
	if refresher.result.Content != "ok" {
		t.Fatalf("unexpected result: %#v", refresher.result)
	}
}
