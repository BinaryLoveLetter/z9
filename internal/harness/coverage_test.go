package harness

import (
	"context"
	"encoding/json"
	"os/exec"
	"strings"
	"testing"

	"github.com/alaric-ai/alaric/internal/tools"
	"github.com/alaric-ai/alaric/internal/types"
)

func TestIsContextOverflow(t *testing.T) {
	positives := []string{
		"prompt too long for model",
		"context length exceeded",
		"maximum context length is 128k",
		"token limit exceeded",
		"too many tokens in request",
	}
	for _, msg := range positives {
		if !isContextOverflow(msg) {
			t.Errorf("isContextOverflow(%q) = false, want true", msg)
		}
	}
	if isContextOverflow("normal error message") {
		t.Error("isContextOverflow(normal) = true, want false")
	}
}

func TestIsOutputTokenLimit(t *testing.T) {
	positives := []string{
		"max_tokens reached",
		"maximum output length exceeded",
		"output length exceeded limit",
	}
	for _, msg := range positives {
		if !isOutputTokenLimit(msg) {
			t.Errorf("isOutputTokenLimit(%q) = false, want true", msg)
		}
	}
	if isOutputTokenLimit("normal error") {
		t.Error("isOutputTokenLimit(normal) = true, want false")
	}
}

func TestIsCancellation(t *testing.T) {
	positives := []string{
		"aborted by user",
		"request cancelled",
		"request canceled",
		"context canceled",
	}
	for _, msg := range positives {
		if !isCancellation(msg) {
			t.Errorf("isCancellation(%q) = false, want true", msg)
		}
	}
	if isCancellation("normal error") {
		t.Error("isCancellation(normal) = true, want false")
	}
}

func TestWithThreadID(t *testing.T) {
	provider := &mockProvider{responses: []string{"ok"}}
	h := New(provider, "system", nil, nil, "", 10, 8, types.ModeAcceptEdits, nil, WithThreadID("custom-thread"))
	if h.state.ThreadID != "custom-thread" {
		t.Fatalf("threadID = %q, want custom-thread", h.state.ThreadID)
	}
}

func TestWithWorkingDir(t *testing.T) {
	provider := &mockProvider{responses: []string{"ok"}}
	h := New(provider, "system", nil, nil, "", 10, 8, types.ModeAcceptEdits, nil, WithWorkingDir("/tmp/test"))
	if h.state.WorkingDir != "/tmp/test" {
		t.Fatalf("workingDir = %q, want /tmp/test", h.state.WorkingDir)
	}
}

func TestWithMaxTurns(t *testing.T) {
	provider := &mockProvider{responses: []string{"ok"}}
	h := New(provider, "system", nil, nil, "", 10, 8, types.ModeAcceptEdits, nil, WithMaxTurns(5))
	if h.state.MaxTurns != 5 {
		t.Fatalf("maxTurns = %d, want 5", h.state.MaxTurns)
	}
}

func TestAccessors(t *testing.T) {
	provider := &mockProvider{responses: []string{"ok"}}
	h := New(provider, "test system prompt", nil, nil, "", 10, 8, types.ModeAcceptEdits, nil)

	if h.Model().ID != "mock-model" {
		t.Fatalf("Model().ID = %q, want mock-model", h.Model().ID)
	}

	if h.SystemPrompt() != "test system prompt" {
		t.Fatalf("SystemPrompt() = %q, want test system prompt", h.SystemPrompt())
	}

	if h.State().Transition != TransitionContinue {
		t.Fatalf("State().Transition = %q, want continue", h.State().Transition)
	}

	events := h.Events()
	if events == nil {
		t.Fatal("Events() returned nil")
	}
	h.CloseEvents()
}

func TestAbort(t *testing.T) {
	provider := &mockProvider{responses: []string{"ok"}}
	h := New(provider, "system", nil, nil, "", 10, 8, types.ModeAcceptEdits, nil)
	h.Abort()
	h.mu.Lock()
	aborted := h.aborted
	h.mu.Unlock()
	if !aborted {
		t.Fatal("after Abort(), aborted should be true")
	}
	// Second Abort should be a no-op
	h.Abort()
}

func TestToolTarget(t *testing.T) {
	tests := []struct {
		name string
		call types.ToolCall
		want string
	}{
		{
			name: "read file",
			call: types.ToolCall{ID: "c1", Name: "read", Input: json.RawMessage(`{"file_path":"/tmp/test.go"}`)},
			want: "file:/tmp/test.go",
		},
		{
			name: "bash build",
			call: types.ToolCall{ID: "c2", Name: "bash", Input: json.RawMessage(`{"command":"go build ./..."}`)},
			want: "cmd:build",
		},
		{
			name: "bash test",
			call: types.ToolCall{ID: "c3", Name: "bash", Input: json.RawMessage(`{"command":"go test ./..."}`)},
			want: "cmd:test",
		},
		{
			name: "bash lint",
			call: types.ToolCall{ID: "c4", Name: "bash", Input: json.RawMessage(`{"command":"go vet ./..."}`)},
			want: "cmd:lint",
		},
		{
			name: "bash other",
			call: types.ToolCall{ID: "c5", Name: "bash", Input: json.RawMessage(`{"command":"ls -la"}`)},
			want: "cmd:other",
		},
		{
			name: "grep",
			call: types.ToolCall{ID: "c6", Name: "grep", Input: json.RawMessage(`{"pattern":"TODO"}`)},
			want: "cmd:search",
		},
		{
			name: "unknown tool",
			call: types.ToolCall{ID: "c7", Name: "unknown", Input: json.RawMessage(`{}`)},
			want: "other:c7",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := toolTarget(tt.call)
			if got != tt.want {
				t.Errorf("toolTarget(%s) = %q, want %q", tt.name, got, tt.want)
			}
		})
	}
}

func TestExtractJSONField(t *testing.T) {
	got := extractJSONField(`{"command":"go test","timeout":30}`, "command")
	if got != "go test" {
		t.Errorf("extractJSONField = %q, want 'go test'", got)
	}

	got = extractJSONField(`not json`, "key")
	if got != "" {
		t.Errorf("extractJSONField(invalid) = %q, want empty", got)
	}
}

func TestParseSimpleJSON(t *testing.T) {
	got, err := parseSimpleJSON(`{"key":"value","num":42}`)
	if err != nil {
		t.Fatalf("parseSimpleJSON error: %v", err)
	}
	if got["key"] != "value" {
		t.Errorf("parseSimpleJSON[key] = %v, want value", got["key"])
	}

	got, err = parseSimpleJSON(`not json`)
	if err == nil {
		t.Error("parseSimpleJSON(invalid) should return error")
	}
	if len(got) != 0 {
		t.Errorf("parseSimpleJSON(invalid) = %v, want empty", got)
	}
}

func TestTaskTrackerParseAndSummary(t *testing.T) {
	tt := &TaskTracker{}
	tt.parseTaskLines("- [x] completed task\n- [ ] pending task\n- [x] another done\nnot a task line")
	summary := tt.Summary()
	if !strings.Contains(summary, "completed task") {
		t.Errorf("Summary should contain completed task: %q", summary)
	}
	if !strings.Contains(summary, "pending task") {
		t.Errorf("Summary should contain pending task: %q", summary)
	}
}

func TestIsToolResultMsg(t *testing.T) {
	toolMsg := types.Message{
		Role:  types.RoleTool,
		Parts: []types.ContentPart{types.ToolResult{Content: "ok"}},
	}
	if !isToolResultMsg(toolMsg) {
		t.Error("tool result message should be detected")
	}

	userMsg := types.Message{
		Role:  types.RoleUser,
		Parts: []types.ContentPart{types.TextContent{Text: "hello"}},
	}
	if isToolResultMsg(userMsg) {
		t.Error("user message should not be detected as tool result")
	}
}

func TestSanitizeSkillName(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"valid-name", "valid-name"},
		{"../../../etc/passwd", "etc-passwd"},
		{"path/to/skill", "path-to-skill"},
	}
	for _, tt := range tests {
		got := sanitizeSkillName(tt.input)
		if got != tt.want {
			t.Errorf("sanitizeSkillName(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}

func TestGroupToolCallsByDependency(t *testing.T) {
	// Single call should return single group
	calls := []types.ToolCall{{ID: "c1", Name: "read", Input: json.RawMessage(`{"file_path":"a.go"}`)}}
	groups := groupToolCallsByDependency(calls, nil)
	if len(groups) != 1 {
		t.Fatalf("single call: got %d groups, want 1", len(groups))
	}

	// Two calls to different files should be in one parallel group
	calls = []types.ToolCall{
		{ID: "c1", Name: "read", Input: json.RawMessage(`{"file_path":"a.go"}`)},
		{ID: "c2", Name: "read", Input: json.RawMessage(`{"file_path":"b.go"}`)},
	}
	groups = groupToolCallsByDependency(calls, nil)
	if len(groups) != 1 {
		t.Fatalf("two different files: got %d groups, want 1 (parallel)", len(groups))
	}

	// Empty calls returns a single group (containing empty slice)
	groups = groupToolCallsByDependency(nil, nil)
	if len(groups) != 1 {
		t.Fatalf("empty calls: got %d groups, want 1", len(groups))
	}
}

func TestAccessorTools(t *testing.T) {
	provider := &mockProvider{responses: []string{"ok"}}
	toolList := []tools.Tool{
		stubHarnessTool{
			BaseTool: tools.NewBaseTool("test.tool", "test tool", false, false, nil),
			result:   types.ToolResult{Content: "ok"},
		},
	}
	h := New(provider, "system", toolList, nil, "", 10, 8, types.ModeAcceptEdits, nil)
	got := h.Tools()
	if len(got) != 1 {
		t.Fatalf("Tools() returned %d tools, want 1", len(got))
	}
}

func TestAccessorSetRuntime(t *testing.T) {
	provider := &mockProvider{responses: []string{"ok"}}
	h := New(provider, "system", nil, nil, "", 10, 8, types.ModeAcceptEdits, nil)
	if h.state.ToolContext.Runtime != nil {
		t.Fatal("expected nil runtime initially")
	}
	h.SetRuntime(nil)
	// SetRuntime with nil should not panic
}

func TestAccessorSetPermissionRequester(t *testing.T) {
	provider := &mockProvider{responses: []string{"ok"}}
	h := New(provider, "system", nil, nil, "", 10, 8, types.ModeAcceptEdits, nil)
	// nil requester should be no-op
	h.SetPermissionRequester(nil)
}

func TestAccessorCompact(t *testing.T) {
	provider := &mockProvider{responses: []string{""}}
	h := New(provider, "system", nil, nil, "", 10, 8, types.ModeAcceptEdits, nil)
	// Too few messages to compact
	h.state.Messages = []types.Message{
		{Role: types.RoleUser, Parts: []types.ContentPart{types.TextContent{Text: "Q1"}}},
		{Role: types.RoleAssistant, Parts: []types.ContentPart{types.TextContent{Text: "A1"}}},
	}
	err := h.Compact(context.Background())
	if err != nil {
		t.Fatalf("Compact with few messages: %v", err)
	}
	if len(h.state.Messages) != 2 {
		t.Fatalf("should not compact with < 6 messages: got %d", len(h.state.Messages))
	}
}

func TestPermissionRuntimeDelegation(t *testing.T) {
	pr := &permissionRuntime{}

	// PrepareCommand with nil base returns cmd as-is
	cmd := &exec.Cmd{}
	got, err := pr.PrepareCommand(context.Background(), cmd)
	if err != nil {
		t.Fatalf("PrepareCommand: %v", err)
	}
	if got != cmd {
		t.Fatal("PrepareCommand should return same cmd when base is nil")
	}

	// CleanupCommand with nil base should not panic
	pr.CleanupCommand(cmd)

	// PreToolUse with nil base returns allow
	decision := pr.PreToolUse(context.Background(), types.ToolHookData{})
	if decision.Outcome != "allow" {
		t.Fatalf("PreToolUse outcome = %q, want allow", decision.Outcome)
	}

	// PostToolUse with nil base should not panic
	pr.PostToolUse(context.Background(), types.ToolHookData{}, types.ToolResult{})

	// RequestPermission with nil base and requester returns deny
	pd := pr.RequestPermission(context.Background(), types.PermissionRequestData{})
	if pd.Behavior != "deny" {
		t.Fatalf("RequestPermission behavior = %q, want deny", pd.Behavior)
	}
}

func TestSummarizeToolCall(t *testing.T) {
	tests := []struct {
		name string
		call types.ToolCall
		want string
	}{
		{
			name: "read file",
			call: types.ToolCall{ID: "c1", Name: "read", Input: json.RawMessage(`{"file_path":"/tmp/test.go"}`)},
			want: "read /tmp/test.go",
		},
		{
			name: "bash command",
			call: types.ToolCall{ID: "c2", Name: "bash", Input: json.RawMessage(`{"command":"go test ./..."}`)},
			want: "bash go test ./...",
		},
		{
			name: "bash long command truncated",
			call: types.ToolCall{ID: "c3", Name: "bash", Input: json.RawMessage(`{"command":"` + strings.Repeat("x", 100) + `"}`)},
			want: "bash " + strings.Repeat("x", 80) + "...",
		},
		{
			name: "grep pattern",
			call: types.ToolCall{ID: "c4", Name: "grep", Input: json.RawMessage(`{"pattern":"TODO"}`)},
			want: "grep TODO",
		},
		{
			name: "edit file",
			call: types.ToolCall{ID: "c5", Name: "edit", Input: json.RawMessage(`{"file_path":"a.go"}`)},
			want: "edit a.go",
		},
		{
			name: "write file",
			call: types.ToolCall{ID: "c6", Name: "write", Input: json.RawMessage(`{"file_path":"b.go"}`)},
			want: "write b.go",
		},
		{
			name: "unknown tool",
			call: types.ToolCall{ID: "c7", Name: "custom_tool", Input: json.RawMessage(`{}`)},
			want: "custom_tool",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := summarizeToolCall(tt.call)
			if got != tt.want {
				t.Errorf("summarizeToolCall(%s) = %q, want %q", tt.name, got, tt.want)
			}
		})
	}
}

func TestSummarizeToolResult(t *testing.T) {
	// Error result
	errResult := summarizeToolResult(types.ToolResult{Content: "", Error: "connection refused", IsError: true})
	if !strings.Contains(errResult, "connection refused") {
		t.Errorf("error result should contain error text: %q", errResult)
	}

	// Result with error line
	errLine := summarizeToolResult(types.ToolResult{Content: "main.go:10: syntax error\nok"})
	if !strings.Contains(errLine, "syntax error") {
		t.Errorf("should extract error line: %q", errLine)
	}

	// Result with pass/fail markers
	passResult := summarizeToolResult(types.ToolResult{Content: "--- PASS: TestFoo\nok  package 0.01s"})
	if !strings.Contains(passResult, "PASS") {
		t.Errorf("should extract pass marker: %q", passResult)
	}

	// Empty result
	emptyResult := summarizeToolResult(types.ToolResult{Content: ""})
	if emptyResult != "" {
		t.Errorf("empty result should return empty: %q", emptyResult)
	}

	// Normal result with no special keywords
	normalResult := summarizeToolResult(types.ToolResult{Content: "file created successfully"})
	if !strings.Contains(normalResult, "file created") {
		t.Errorf("normal result should contain content: %q", normalResult)
	}
}

func TestParseGoTestOutput(t *testing.T) {
	// Empty output returns empty
	if got := parseGoTestOutput(""); got != "" {
		t.Errorf("empty output should return empty: %q", got)
	}

	// Passing output returns empty
	if got := parseGoTestOutput("ok  package 0.01s\n--- PASS: TestFoo"); got != "" {
		t.Errorf("passing output should return empty: %q", got)
	}

	// Failed test
	output := "--- FAIL: TestBar (0.01s)\nFAIL\tgithub.com/test/pkg\n"
	got := parseGoTestOutput(output)
	if !strings.Contains(got, "--- FAIL: TestBar") {
		t.Errorf("should contain failed test: %q", got)
	}
	if !strings.Contains(got, "1 tests failed") {
		t.Errorf("should contain failure count: %q", got)
	}

	// Failed package only
	output = "FAIL\tgithub.com/test/pkg\n"
	got = parseGoTestOutput(output)
	if !strings.Contains(got, "FAIL") {
		t.Errorf("should contain package failure: %q", got)
	}
}

func TestMemoryContextProviders(t *testing.T) {
	provider := &mockProvider{responses: []string{""}}
	h := New(provider, "system", nil, nil, "", 1, 8, types.ModeAcceptEdits, nil)

	// Default agent context provider should return empty (no DB)
	if got := h.defaultAgentContextProvider(); got != "" {
		t.Errorf("defaultAgentContextProvider() = %q, want empty", got)
	}

	// SetGoalContextProvider should not panic
	h.SetGoalContextProvider(func() string { return "goal context" })

	// SetAgentContextProvider should not panic
	h.SetAgentContextProvider(func() string { return "agent context" })
}
