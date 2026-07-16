package harness

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/alaric-ai/alaric/internal/executor"
	"github.com/alaric-ai/alaric/internal/tools"
	"github.com/alaric-ai/alaric/internal/types"
)

func TestClassifyToolErrorCauseBrowserRecoveryCases(t *testing.T) {
	tests := []struct {
		name      string
		errorText string
		want      string
	}{
		{
			name:      "stale snapshot ref",
			errorText: "Ref e31 not found in the current page snapshot. Try capturing new snapshot.",
			want:      "browser_stale_ref",
		},
		{
			name:      "page context or browser closed",
			errorText: "Target page, context or browser has been closed",
			want:      "browser_context_closed",
		},
		{
			name:      "slider challenge",
			errorText: "slider verification required",
			want:      "browser_access_challenge",
		},
		{
			name:      "captcha challenge",
			errorText: "captcha challenge detected",
			want:      "browser_access_challenge",
		},
		{
			name:      "verification challenge",
			errorText: "verification required before continuing",
			want:      "browser_access_challenge",
		},
		{
			name:      "login challenge",
			errorText: "login required to access this page",
			want:      "browser_access_challenge",
		},
		{
			name:      "MCP session not found",
			errorText: "MCP session not found (HTTP 404)",
			want:      "mcp_session_expired",
		},
		{
			name:      "MCP session expired",
			errorText: "MCP session expired (HTTP 404)",
			want:      "mcp_session_expired",
		},
		{
			name:      "HTTP session not found",
			errorText: "HTTP 404: session not found",
			want:      "mcp_session_expired",
		},
		{
			name:      "generic access denied remains generic",
			errorText: "upstream API access denied",
			want:      "tool_result_error",
		},
		{
			name:      "permission denied remains stable",
			errorText: "permission denied: no",
			want:      "permission_denied",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := &executor.ToolTaskResult{
				Result: types.ToolResult{Error: tt.errorText, IsError: true},
			}

			if got := classifyToolErrorCause(result); got != tt.want {
				t.Fatalf("classifyToolErrorCause() = %q, want %q", got, tt.want)
			}
		})
	}
}

// ============================================================================
// truncateToolResult Tests
// ============================================================================

func TestTruncateToolResult_ShortContent(t *testing.T) {
	content := "short result"
	result := truncateToolResult(content)
	if result != content {
		t.Errorf("short content should be returned as-is, got %q", result)
	}
}

func TestTruncateToolResult_LongContent(t *testing.T) {
	// Generate content > 2000 chars
	lines := make([]string, 100)
	for i := range lines {
		lines[i] = strings.Repeat("x", 50)
	}
	content := strings.Join(lines, "\n")

	result := truncateToolResult(content)
	if len(result) > len(content) {
		t.Error("truncated result should not be longer than original")
	}
	// Should contain key line extraction indicator
	if !strings.Contains(result, "截") && !strings.Contains(result, "提取") {
		t.Error("expected truncation indicator")
	}
}

func TestTruncateToolResult_WithErrorLines(t *testing.T) {
	// Content with error lines that should be preserved
	var lines []string
	for i := 0; i < 100; i++ {
		lines = append(lines, strings.Repeat("normal line content ", 3))
	}
	lines = append(lines, "ERROR: something went wrong at main.go:42")
	lines = append(lines, "FAIL: TestSomething failed")
	content := strings.Join(lines, "\n")

	result := truncateToolResult(content)
	if !strings.Contains(result, "ERROR") {
		t.Error("error lines should be preserved in truncation")
	}
	if !strings.Contains(result, "FAIL") {
		t.Error("fail lines should be preserved in truncation")
	}
}

func TestTruncateToolResult_WithGoTestLines(t *testing.T) {
	var lines []string
	for i := 0; i < 100; i++ {
		lines = append(lines, strings.Repeat("filler ", 10))
	}
	lines = append(lines, "--- PASS: TestFoo (0.01s)")
	lines = append(lines, "--- FAIL: TestBar (0.02s)")
	lines = append(lines, "ok  github.com/test/pkg  1.234s")
	content := strings.Join(lines, "\n")

	result := truncateToolResult(content)
	if !strings.Contains(result, "PASS") || !strings.Contains(result, "FAIL") {
		t.Error("test result lines should be preserved")
	}
}

// ============================================================================
// extractJSONField Tests
// ============================================================================

func TestExtractJSONField_Exists(t *testing.T) {
	j := `{"name": "test", "value": 42}`
	result := extractJSONField(j, "name")
	if result != "test" {
		t.Errorf("expected 'test', got %q", result)
	}
}

func TestExtractJSONField_Missing(t *testing.T) {
	j := `{"name": "test"}`
	result := extractJSONField(j, "missing")
	if result != "" {
		t.Errorf("expected empty for missing field, got %q", result)
	}
}

func TestExtractJSONField_Number(t *testing.T) {
	j := `{"count": 42}`
	result := extractJSONField(j, "count")
	if result != "42" {
		t.Errorf("expected '42', got %q", result)
	}
}

func TestExtractJSONField_StringWithQuotes(t *testing.T) {
	j := `{"msg": "hello world"}`
	result := extractJSONField(j, "msg")
	if result != "hello world" {
		t.Errorf("expected 'hello world', got %q", result)
	}
}

// ============================================================================
// parseSimpleJSON Tests
// ============================================================================

func TestParseSimpleJSON_Valid(t *testing.T) {
	input := `{"key1": "val1", "key2": "val2"}`
	result, err := parseSimpleJSON(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result["key1"] != "val1" || result["key2"] != "val2" {
		t.Errorf("unexpected result: %v", result)
	}
}

func TestParseSimpleJSON_Invalid(t *testing.T) {
	result, _ := parseSimpleJSON("not json")
	if len(result) != 0 {
		t.Errorf("expected empty map for invalid input, got %v", result)
	}
}

// ============================================================================
// summarizeToolCall Tests
// ============================================================================

func TestSummarizeToolCall_Bash(t *testing.T) {
	input, _ := json.Marshal(map[string]any{"command": "go test ./..."})
	tc := types.ToolCall{
		ID:    "tc1",
		Name:  "bash",
		Input: input,
	}
	result := summarizeToolCall(tc)
	if result == "" {
		t.Error("expected non-empty summary for bash tool call")
	}
	if !strings.Contains(result, "go test") {
		t.Error("expected command in summary")
	}
}

func TestSummarizeToolCall_ReadFile(t *testing.T) {
	input, _ := json.Marshal(map[string]any{"path": "/path/to/file.go"})
	tc := types.ToolCall{
		ID:    "tc2",
		Name:  "read_file",
		Input: input,
	}
	result := summarizeToolCall(tc)
	if !strings.Contains(result, "file.go") {
		t.Error("expected filename in summary")
	}
}

func TestSummarizeToolCall_UnknownTool(t *testing.T) {
	tc := types.ToolCall{
		ID:    "tc3",
		Name:  "unknown_tool",
		Input: json.RawMessage(`{}`),
	}
	result := summarizeToolCall(tc)
	if result == "" {
		t.Error("expected non-empty summary for unknown tool")
	}
}

// ============================================================================
// summarizeToolResult Tests
// ============================================================================

func TestSummarizeToolResult_Success(t *testing.T) {
	tr := types.ToolResult{
		ToolCallID: "tc1",
		Content:    "operation completed successfully",
	}
	result := summarizeToolResult(tr)
	if result == "" {
		t.Error("expected non-empty summary")
	}
}

func TestSummarizeToolResult_Error(t *testing.T) {
	tr := types.ToolResult{
		ToolCallID: "tc1",
		Content:    "Error: file not found",
		IsError:    true,
	}
	result := summarizeToolResult(tr)
	if !strings.Contains(strings.ToLower(result), "error") {
		t.Error("expected error indicator in summary")
	}
}

func TestSummarizeToolResult_LongContent(t *testing.T) {
	tr := types.ToolResult{
		ToolCallID: "tc1",
		Content:    strings.Repeat("output line\n", 500),
	}
	result := summarizeToolResult(tr)
	// Should be shorter than original
	if len(result) >= len(tr.Content) {
		t.Error("expected summarized result to be shorter")
	}
}

// ============================================================================
// groupToolCallsByDependency Tests
// ============================================================================

func TestGroupToolCallsByDependency_Empty(t *testing.T) {
	result := groupToolCallsByDependency(nil, nil)
	// nil/empty input returns one group containing the empty slice
	if len(result) != 1 {
		t.Errorf("expected 1 group for nil input, got %d", len(result))
	}
}

func TestGroupToolCallsByDependency_ReadOnly(t *testing.T) {
	tcs := []types.ToolCall{
		{ID: "tc1", Name: "read_file"},
		{ID: "tc2", Name: "bash"},
		{ID: "tc3", Name: "grep"},
	}
	result := groupToolCallsByDependency(tcs, nil)
	if len(result) == 0 {
		t.Error("expected at least one group")
	}
}

// ============================================================================
// buildToolDefs Tests
// ============================================================================

func TestBuildToolDefs_Empty(t *testing.T) {
	h := &Harness{state: &State{Tools: []tools.Tool{}}}
	result := h.buildToolDefs()
	if result == nil {
		t.Error("expected non-nil empty slice")
	}
}

func TestBuildToolDefs_KeepsUnusedMCPToolsDiscoverableAfterThirdTurn(t *testing.T) {
	toolNames := []string{
		"bash",
		"edit",
		"grep",
		"mcp_playwright_browser_navigate",
		"mcp_playwright_browser_snapshot",
		"read",
		"write",
	}
	registeredTools := make([]tools.Tool, 0, len(toolNames))
	for _, name := range toolNames {
		registeredTools = append(registeredTools, stubHarnessTool{
			BaseTool: tools.NewBaseTool(name, name, true, true, nil),
		})
	}

	h := &Harness{state: &State{
		Tools:     registeredTools,
		TurnCount: 4,
	}}

	defs := h.buildToolDefs()
	gotNames := make([]string, 0, len(defs))
	for _, def := range defs {
		gotNames = append(gotNames, def.Name)
	}

	for _, want := range []string{
		"mcp_playwright_browser_navigate",
		"mcp_playwright_browser_snapshot",
	} {
		if !slices.Contains(gotNames, want) {
			t.Fatalf("MCP tool %q disappeared after the third turn: got %v", want, gotNames)
		}
	}
	if slices.Contains(gotNames, "grep") {
		t.Fatalf("unused non-core tool should still be pruned after the third turn: got %v", gotNames)
	}
}

func TestBuildToolDefs_KeepsResearchReportSubmitDiscoverableAfterThirdTurn(t *testing.T) {
	toolNames := []string{
		"bash",
		"edit",
		"grep",
		"mcp_playwright_browser_snapshot",
		"read",
		"research_report_submit",
		"write",
	}
	registeredTools := make([]tools.Tool, 0, len(toolNames))
	for _, name := range toolNames {
		registeredTools = append(registeredTools, stubHarnessTool{
			BaseTool: tools.NewBaseTool(name, name, true, true, nil),
		})
	}

	h := &Harness{state: &State{
		Tools:     registeredTools,
		TurnCount: 12,
	}}

	defs := h.buildToolDefs()
	gotNames := make([]string, 0, len(defs))
	for _, def := range defs {
		gotNames = append(gotNames, def.Name)
	}
	if !slices.Contains(gotNames, "research_report_submit") {
		t.Fatalf("research completion tool disappeared during a long task: got %v", gotNames)
	}
}
