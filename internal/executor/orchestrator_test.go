package executor

import (
	"context"
	"testing"

	"github.com/alaric-ai/alaric/internal/tools"
	"github.com/alaric-ai/alaric/internal/types"
)

// MockTool 模拟工具
type MockTool struct {
	name        string
	isReadOnly  bool
	isConcurrent bool
}

func (m *MockTool) Info() tools.ToolDef {
	return tools.ToolDef{
		Name:              m.name,
		IsReadOnly:        m.isReadOnly,
		IsConcurrencySafe: m.isConcurrent,
	}
}

func (m *MockTool) ValidateInput(input map[string]any) error {
	return nil
}

func (m *MockTool) CheckPermissions(input map[string]any, ctx types.ToolContext) types.PermissionDecision {
	return types.PermissionDecision{Behavior: "allow"}
}

func (m *MockTool) Execute(ctx context.Context, input map[string]any, toolCtx types.ToolContext) (types.ToolResult, error) {
	return types.ToolResult{Content: "ok"}, nil
}

func TestToolOrchestrator_ClassifyToolCalls(t *testing.T) {
	orch := NewToolOrchestrator()

	readOnlyTool := &MockTool{name: "read_file", isReadOnly: true, isConcurrent: true}
	writeTool := &MockTool{name: "write_file", isReadOnly: false, isConcurrent: false}

	toolMap := map[string]tools.Tool{
		"read_file":  readOnlyTool,
		"write_file": writeTool,
	}

	calls := []types.ToolCall{
		{ID: "1", Name: "read_file"},
		{ID: "2", Name: "write_file"},
		{ID: "3", Name: "read_file"},
	}

	readOnly, write := orch.classifyToolCalls(calls, toolMap)

	if len(readOnly) != 2 {
		t.Errorf("expected 2 read-only calls, got %d", len(readOnly))
	}
	if len(write) != 1 {
		t.Errorf("expected 1 write call, got %d", len(write))
	}
}

func TestToolOrchestrator_ClassifyToolCalls_UnknownTool(t *testing.T) {
	orch := NewToolOrchestrator()

	toolMap := map[string]tools.Tool{}

	calls := []types.ToolCall{
		{ID: "1", Name: "unknown_tool"},
	}

	readOnly, write := orch.classifyToolCalls(calls, toolMap)

	if len(readOnly) != 0 {
		t.Errorf("expected 0 read-only calls, got %d", len(readOnly))
	}
	if len(write) != 1 {
		t.Errorf("expected 1 write call, got %d", len(write))
	}
}

func TestToolOrchestrator_ExecuteToolCalls(t *testing.T) {
	orch := NewToolOrchestrator()

	readOnlyTool := &MockTool{name: "read_file", isReadOnly: true, isConcurrent: true}
	writeTool := &MockTool{name: "write_file", isReadOnly: false, isConcurrent: false}

	toolMap := map[string]tools.Tool{
		"read_file":  readOnlyTool,
		"write_file": writeTool,
	}

	calls := []types.ToolCall{
		{ID: "1", Name: "read_file", Input: []byte(`{"path": "a.go"}`)},
		{ID: "2", Name: "write_file", Input: []byte(`{"path": "b.go", "content": "test"}`)},
		{ID: "3", Name: "read_file", Input: []byte(`{"path": "c.go"}`)},
	}

	results := orch.ExecuteToolCalls(context.Background(), calls, toolMap, types.ToolContext{})

	if len(results) != 3 {
		t.Errorf("expected 3 results, got %d", len(results))
	}

	for _, r := range results {
		if r.Error != nil {
			t.Errorf("unexpected error: %v", r.Error)
		}
		if r.Result.Content != "ok" {
			t.Errorf("expected 'ok', got %s", r.Result.Content)
		}
	}
}

func TestToolOrchestrator_ExecuteToolCalls_Empty(t *testing.T) {
	orch := NewToolOrchestrator()

	results := orch.ExecuteToolCalls(context.Background(), nil, nil, types.ToolContext{})

	if results != nil {
		t.Errorf("expected nil results, got %v", results)
	}
}
