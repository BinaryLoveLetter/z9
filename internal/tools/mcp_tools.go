package tools

import (
	"context"
	"encoding/json"
	"fmt"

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
	argsJSON, _ := json.Marshal(arguments)

	return types.ToolResult{
		Content: fmt.Sprintf("MCP 工具调用: %s/%s\n参数: %s", serverName, toolName, string(argsJSON)),
	}, nil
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

	return types.ToolResult{
		Content: fmt.Sprintf("MCP 资源: %s/%s", serverName, resourceURI),
	}, nil
}
