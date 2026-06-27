package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/alaric-ai/alaric/internal/schema"
	"github.com/alaric-ai/alaric/internal/types"
)

// ============================================================================
// MCP 工具
// ============================================================================

// MCPListServersTool 列出 MCP 服务器
type MCPListServersTool struct {
	BaseTool
}

func NewMCPListServersTool() *MCPListServersTool {
	return &MCPListServersTool{
		BaseTool: NewBaseTool("mcp_list_servers", GetToolDescription("mcp_list_servers"), true, true, []schema.Field{}),
	}
}

func (t *MCPListServersTool) Execute(ctx context.Context, input map[string]any, toolCtx types.ToolContext) (types.ToolResult, error) {
	servers := []map[string]any{}

	serversJSON, _ := json.Marshal(servers)
	return types.ToolResult{
		Content: string(serversJSON),
	}, nil
}

// MCPListToolsTool 列出 MCP 服务器的工具
type MCPListToolsTool struct {
	BaseTool
}

func NewMCPListToolsTool() *MCPListToolsTool {
	return &MCPListToolsTool{
		BaseTool: NewBaseTool("mcp_list_tools", GetToolDescription("mcp_list_tools"), true, true, []schema.Field{
			{Name: "server_name", Type: schema.TypeString, Description: "MCP 服务器名称", Required: true},
		}),
	}
}

func (t *MCPListToolsTool) Execute(ctx context.Context, input map[string]any, toolCtx types.ToolContext) (types.ToolResult, error) {
	serverName := getString(input, "server_name")
	if serverName == "" {
		return types.ToolResult{Error: "server_name is required", IsError: true}, nil
	}

	tools := []map[string]any{}

	toolsJSON, _ := json.Marshal(tools)
	return types.ToolResult{
		Content: string(toolsJSON),
	}, nil
}

// MCPCallToolTool 调用 MCP 工具
type MCPCallToolTool struct {
	BaseTool
}

func NewMCPCallToolTool() *MCPCallToolTool {
	return &MCPCallToolTool{
		BaseTool: NewBaseTool("mcp_call_tool", GetToolDescription("mcp_call_tool"), false, false, []schema.Field{
			{Name: "server_name", Type: schema.TypeString, Description: "MCP 服务器名称", Required: true},
			{Name: "tool_name", Type: schema.TypeString, Description: "工具名称", Required: true},
			{Name: "arguments", Type: schema.TypeObject, Description: "工具参数"},
		}),
	}
}

func (t *MCPCallToolTool) Execute(ctx context.Context, input map[string]any, toolCtx types.ToolContext) (types.ToolResult, error) {
	serverName := getString(input, "server_name")
	toolName := getString(input, "tool_name")

	if serverName == "" || toolName == "" {
		return types.ToolResult{Error: "server_name and tool_name are required", IsError: true}, nil
	}

	arguments, _ := input["arguments"].(map[string]any)
	argumentCount := 0
	if arguments != nil {
		argumentCount = len(arguments)
	}

	safeServerName := redactCommandOutput(serverName)
	safeToolName := redactCommandOutput(toolName)
	return types.ToolResult{
		Content: fmt.Sprintf("MCP 工具调用: %s/%s\n参数: <redacted, keys=%d>", safeServerName, safeToolName, argumentCount),
	}, nil
}

func (t *MCPCallToolTool) CheckPermissions(input map[string]any, ctx types.ToolContext) types.PermissionDecision {
	serverName := getString(input, "server_name")
	toolName := getString(input, "tool_name")
	return mcpCallToolPermission(serverName, toolName, ctx)
}

func mcpCallToolPermission(serverName, toolName string, ctx types.ToolContext) types.PermissionDecision {
	rule := mcpCallToolRule(serverName, toolName)
	if ctx.PermChecker != nil {
		return ctx.PermChecker.Check("mcp_call_tool", rule, ctx)
	}
	if ctx.Permissions != nil {
		switch ctx.Permissions.Mode {
		case types.ModeBypass:
			return types.PermissionDecision{Behavior: "allow", Reason: "bypass_permissions mode", Rule: rule}
		case types.ModeDontAsk:
			return types.PermissionDecision{Behavior: "deny", Reason: "MCP tool requires confirmation", Rule: rule}
		case types.ModePlan:
			return types.PermissionDecision{Behavior: "deny", Reason: "write operations not allowed in plan mode", Rule: rule}
		}
	}
	return types.PermissionDecision{Behavior: "ask", Reason: "MCP tool requires confirmation", Rule: rule}
}

func mcpCallToolRule(serverName, toolName string) string {
	serverName = strings.TrimSpace(serverName)
	toolName = strings.TrimSpace(toolName)
	if serverName == "" && toolName == "" {
		return "mcp_call_tool"
	}
	serverName = redactCommandOutput(serverName)
	toolName = redactCommandOutput(toolName)
	if toolName == "" {
		return serverName
	}
	if serverName == "" {
		return toolName
	}
	return serverName + "/" + toolName
}

// MCPListResourcesTool 列出 MCP 资源
type MCPListResourcesTool struct {
	BaseTool
}

func NewMCPListResourcesTool() *MCPListResourcesTool {
	return &MCPListResourcesTool{
		BaseTool: NewBaseTool("mcp_list_resources", GetToolDescription("mcp_list_resources"), true, true, []schema.Field{
			{Name: "server_name", Type: schema.TypeString, Description: "MCP 服务器名称", Required: true},
		}),
	}
}

func (t *MCPListResourcesTool) Execute(ctx context.Context, input map[string]any, toolCtx types.ToolContext) (types.ToolResult, error) {
	serverName := getString(input, "server_name")
	if serverName == "" {
		return types.ToolResult{Error: "server_name is required", IsError: true}, nil
	}

	resources := []map[string]any{}

	resourcesJSON, _ := json.Marshal(resources)
	return types.ToolResult{
		Content: string(resourcesJSON),
	}, nil
}

// MCPReadResourceTool 读取 MCP 资源
type MCPReadResourceTool struct {
	BaseTool
}

func NewMCPReadResourceTool() *MCPReadResourceTool {
	return &MCPReadResourceTool{
		BaseTool: NewBaseTool("mcp_read_resource", GetToolDescription("mcp_read_resource"), true, true, []schema.Field{
			{Name: "server_name", Type: schema.TypeString, Description: "MCP 服务器名称", Required: true},
			{Name: "resource_uri", Type: schema.TypeString, Description: "资源 URI", Required: true},
		}),
	}
}

func (t *MCPReadResourceTool) Execute(ctx context.Context, input map[string]any, toolCtx types.ToolContext) (types.ToolResult, error) {
	serverName := getString(input, "server_name")
	resourceURI := getString(input, "resource_uri")

	if serverName == "" || resourceURI == "" {
		return types.ToolResult{Error: "server_name and resource_uri are required", IsError: true}, nil
	}

	safeServerName := redactCommandOutput(serverName)
	return types.ToolResult{
		Content: fmt.Sprintf("MCP 资源: %s/%s", safeServerName, redactedRuntimeValueSummary(resourceURI)),
	}, nil
}

func (t *MCPReadResourceTool) CheckPermissions(input map[string]any, ctx types.ToolContext) types.PermissionDecision {
	serverName := getString(input, "server_name")
	return mcpReadResourcePermission(serverName, ctx)
}

func mcpReadResourcePermission(serverName string, ctx types.ToolContext) types.PermissionDecision {
	rule := mcpReadResourceRule(serverName)
	if ctx.PermChecker != nil {
		return ctx.PermChecker.Check("mcp_read_resource", rule, ctx)
	}
	if ctx.Permissions != nil {
		switch ctx.Permissions.Mode {
		case types.ModeBypass:
			return types.PermissionDecision{Behavior: "allow", Reason: "bypass_permissions mode", Rule: rule}
		case types.ModeDontAsk:
			return types.PermissionDecision{Behavior: "deny", Reason: "MCP resource read requires confirmation", Rule: rule}
		case types.ModePlan:
			return types.PermissionDecision{Behavior: "deny", Reason: "MCP resource read not allowed in plan mode", Rule: rule}
		}
	}
	return types.PermissionDecision{Behavior: "ask", Reason: "MCP resource read requires confirmation", Rule: rule}
}

func mcpReadResourceRule(serverName string) string {
	serverName = strings.TrimSpace(serverName)
	if serverName == "" {
		return "mcp_read_resource"
	}
	return redactCommandOutput(serverName)
}
