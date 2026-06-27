package tools

import (
	"context"
	"strings"
	"testing"

	"github.com/alaric-ai/alaric/internal/types"
)

func TestMCPCallTool_CheckPermissionsRequiresConfirmation(t *testing.T) {
	tool := NewMCPCallToolTool()
	input := map[string]any{
		"server_name": "filesystem",
		"tool_name":   "write_file",
		"arguments": map[string]any{
			"token": "demo-value",
		},
	}

	for _, tc := range []struct {
		name string
		ctx  types.ToolContext
		want string
	}{
		{name: "default", want: "ask"},
		{
			name: "accept_edits",
			ctx:  types.ToolContext{Permissions: &types.PermissionContext{Mode: types.ModeAcceptEdits}},
			want: "ask",
		},
		{
			name: "dont_ask",
			ctx:  types.ToolContext{Permissions: &types.PermissionContext{Mode: types.ModeDontAsk}},
			want: "deny",
		},
		{
			name: "plan",
			ctx:  types.ToolContext{Permissions: &types.PermissionContext{Mode: types.ModePlan}},
			want: "deny",
		},
		{
			name: "bypass",
			ctx:  types.ToolContext{Permissions: &types.PermissionContext{Mode: types.ModeBypass}},
			want: "allow",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			decision := tool.CheckPermissions(input, tc.ctx)
			if decision.Behavior != tc.want {
				t.Fatalf("behavior = %q, want %q: %#v", decision.Behavior, tc.want, decision)
			}
			if decision.Rule != "filesystem/write_file" {
				t.Fatalf("rule should include only server/tool, got %#v", decision)
			}
			if strings.Contains(decision.Rule, "demo-value") {
				t.Fatalf("rule leaked argument value: %#v", decision)
			}
		})
	}
}

func TestMCPCallTool_ExecuteRedactsArguments(t *testing.T) {
	tool := NewMCPCallToolTool()

	result, err := tool.Execute(context.Background(), map[string]any{
		"server_name": "filesystem",
		"tool_name":   "write_file",
		"arguments": map[string]any{
			"token": "demo-value",
		},
	}, types.ToolContext{})
	if err != nil {
		t.Fatalf("Execute returned unexpected error: %v", err)
	}
	if result.IsError {
		t.Fatalf("expected placeholder MCP call to succeed, got %#v", result)
	}
	if strings.Contains(result.Content, "demo-value") || strings.Contains(result.Content, "token") {
		t.Fatalf("MCP call output leaked raw argument data: %q", result.Content)
	}
	if !strings.Contains(result.Content, "<redacted") || !strings.Contains(result.Content, "keys=1") {
		t.Fatalf("MCP call output should keep only redacted argument summary, got %q", result.Content)
	}
}

func TestMCPCallTool_RedactsSensitiveServerAndToolNames(t *testing.T) {
	tool := NewMCPCallToolTool()
	input := map[string]any{
		"server_name": "server-token=demo-value",
		"tool_name":   "write_api_key=demo-value",
		"arguments": map[string]any{
			"token": "demo-value",
		},
	}

	decision := tool.CheckPermissions(input, types.ToolContext{})
	if strings.Contains(decision.Rule, "demo-value") {
		t.Fatalf("MCP call rule leaked sensitive server/tool value: %#v", decision)
	}
	if !strings.Contains(decision.Rule, "redacted") {
		t.Fatalf("MCP call rule should keep redacted marker, got %#v", decision)
	}

	result, err := tool.Execute(context.Background(), input, types.ToolContext{})
	if err != nil {
		t.Fatalf("Execute returned unexpected error: %v", err)
	}
	if strings.Contains(result.Content, "demo-value") {
		t.Fatalf("MCP call output leaked sensitive server/tool value: %q", result.Content)
	}
	if !strings.Contains(result.Content, "redacted") || !strings.Contains(result.Content, "keys=1") {
		t.Fatalf("MCP call output should keep redacted markers and argument count, got %q", result.Content)
	}
}

func TestMCPReadResourceTool_RedactsResourceURI(t *testing.T) {
	tool := NewMCPReadResourceTool()

	result, err := tool.Execute(context.Background(), map[string]any{
		"server_name":  "filesystem",
		"resource_uri": "file:///private/path?access_token" + "=demo-value",
	}, types.ToolContext{})
	if err != nil {
		t.Fatalf("Execute returned unexpected error: %v", err)
	}
	if result.IsError {
		t.Fatalf("expected placeholder MCP read resource to succeed, got %#v", result)
	}
	if !strings.Contains(result.Content, "filesystem") || !strings.Contains(result.Content, "<redacted") {
		t.Fatalf("MCP read resource output should keep server and redacted URI summary, got %q", result.Content)
	}
	if strings.Contains(result.Content, "private/path") || strings.Contains(result.Content, "demo-value") || strings.Contains(result.Content, "access_token") {
		t.Fatalf("MCP read resource output leaked raw URI data: %q", result.Content)
	}
}

func TestMCPReadResourceTool_RedactsSensitiveServerName(t *testing.T) {
	tool := NewMCPReadResourceTool()
	input := map[string]any{
		"server_name":  "server-token=demo-value",
		"resource_uri": "file:///private/path?access_token" + "=demo-value",
	}

	decision := tool.CheckPermissions(input, types.ToolContext{})
	if strings.Contains(decision.Rule, "demo-value") {
		t.Fatalf("MCP read resource rule leaked sensitive server value: %#v", decision)
	}
	if !strings.Contains(decision.Rule, "redacted") {
		t.Fatalf("MCP read resource rule should keep redacted marker, got %#v", decision)
	}

	result, err := tool.Execute(context.Background(), input, types.ToolContext{})
	if err != nil {
		t.Fatalf("Execute returned unexpected error: %v", err)
	}
	if strings.Contains(result.Content, "demo-value") || strings.Contains(result.Content, "private/path") || strings.Contains(result.Content, "access_token") {
		t.Fatalf("MCP read resource output leaked sensitive data: %q", result.Content)
	}
	if !strings.Contains(result.Content, "redacted") {
		t.Fatalf("MCP read resource output should keep redacted marker, got %q", result.Content)
	}
}

func TestMCPReadResourceTool_CheckPermissionsRequiresConfirmation(t *testing.T) {
	tool := NewMCPReadResourceTool()
	input := map[string]any{
		"server_name":  "filesystem",
		"resource_uri": "file:///private/path?access_token" + "=demo-value",
	}

	for _, tc := range []struct {
		name string
		ctx  types.ToolContext
		want string
	}{
		{name: "default", want: "ask"},
		{
			name: "accept_edits",
			ctx:  types.ToolContext{Permissions: &types.PermissionContext{Mode: types.ModeAcceptEdits}},
			want: "ask",
		},
		{
			name: "dont_ask",
			ctx:  types.ToolContext{Permissions: &types.PermissionContext{Mode: types.ModeDontAsk}},
			want: "deny",
		},
		{
			name: "plan",
			ctx:  types.ToolContext{Permissions: &types.PermissionContext{Mode: types.ModePlan}},
			want: "deny",
		},
		{
			name: "bypass",
			ctx:  types.ToolContext{Permissions: &types.PermissionContext{Mode: types.ModeBypass}},
			want: "allow",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			decision := tool.CheckPermissions(input, tc.ctx)
			if decision.Behavior != tc.want {
				t.Fatalf("behavior = %q, want %q: %#v", decision.Behavior, tc.want, decision)
			}
			if decision.Rule != "filesystem" {
				t.Fatalf("rule should include only server name, got %#v", decision)
			}
			if strings.Contains(decision.Rule, "private/path") || strings.Contains(decision.Rule, "demo-value") || strings.Contains(decision.Rule, "access_token") {
				t.Fatalf("rule leaked resource URI data: %#v", decision)
			}
		})
	}
}

func TestMCPReadResourceTool_UsesPermissionCheckerWithoutResourceURI(t *testing.T) {
	checker := &recordingPermissionChecker{
		decision: types.PermissionDecision{Behavior: "ask", Reason: "checked"},
	}
	tool := NewMCPReadResourceTool()

	decision := tool.CheckPermissions(map[string]any{
		"server_name":  "server-a",
		"resource_uri": "file:///private/path?access_token" + "=demo-value",
	}, types.ToolContext{PermChecker: checker})

	if decision.Behavior != "ask" || decision.Reason != "checked" {
		t.Fatalf("unexpected decision: %#v", decision)
	}
	if checker.toolName != "mcp_read_resource" || checker.input != "server-a" {
		t.Fatalf("permission checker saw wrong target: %#v", checker)
	}
	if strings.Contains(checker.input, "private/path") || strings.Contains(checker.input, "demo-value") || strings.Contains(checker.input, "access_token") {
		t.Fatalf("permission checker input leaked resource URI data: %#v", checker)
	}
}

func TestMCPCallTool_UsesPermissionChecker(t *testing.T) {
	checker := &recordingPermissionChecker{
		decision: types.PermissionDecision{Behavior: "ask", Reason: "checked"},
	}
	tool := NewMCPCallToolTool()

	decision := tool.CheckPermissions(map[string]any{
		"server_name": "server-a",
		"tool_name":   "tool-b",
	}, types.ToolContext{PermChecker: checker})

	if decision.Behavior != "ask" || decision.Reason != "checked" {
		t.Fatalf("unexpected decision: %#v", decision)
	}
	if checker.toolName != "mcp_call_tool" || checker.input != "server-a/tool-b" {
		t.Fatalf("permission checker saw wrong target: %#v", checker)
	}
}

func TestMCPCallTool_UsesPermissionCheckerWithRedactedTarget(t *testing.T) {
	checker := &recordingPermissionChecker{
		decision: types.PermissionDecision{Behavior: "ask", Reason: "checked"},
	}
	tool := NewMCPCallToolTool()

	decision := tool.CheckPermissions(map[string]any{
		"server_name": "server-token=demo-value",
		"tool_name":   "write_api_key=demo-value",
	}, types.ToolContext{PermChecker: checker})

	if decision.Behavior != "ask" || decision.Reason != "checked" {
		t.Fatalf("unexpected decision: %#v", decision)
	}
	if checker.toolName != "mcp_call_tool" {
		t.Fatalf("permission checker saw wrong tool name: %#v", checker)
	}
	if strings.Contains(checker.input, "demo-value") {
		t.Fatalf("permission checker input leaked sensitive target: %#v", checker)
	}
	if !strings.Contains(checker.input, "redacted") {
		t.Fatalf("permission checker input should keep redacted marker, got %#v", checker)
	}
}

type recordingPermissionChecker struct {
	toolName string
	input    string
	decision types.PermissionDecision
}

func (c *recordingPermissionChecker) Check(toolName string, input string, ctx types.ToolContext) types.PermissionDecision {
	c.toolName = toolName
	c.input = input
	return c.decision
}
