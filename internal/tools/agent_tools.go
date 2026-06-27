package tools

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/alaric-ai/alaric/internal/schema"
	"github.com/alaric-ai/alaric/internal/types"
)

// ============================================================================
// Agent 编排工具
// ============================================================================

// AgentSpawnTool 创建 Agent
type AgentSpawnTool struct {
	BaseTool
}

func NewAgentSpawnTool() *AgentSpawnTool {
	return &AgentSpawnTool{
		BaseTool: NewBaseTool("agent_spawn", GetToolDescription("agent_spawn"), false, false, []schema.Field{
			{Name: "prompt", Type: schema.TypeString, Description: "Agent 任务描述", Required: true},
			{Name: "label", Type: schema.TypeString, Description: "Agent 标签（可选）"},
			{Name: "model", Type: schema.TypeString, Description: "使用的模型（可选）"},
			{Name: "max_turns", Type: schema.TypeNumber, Description: "最大轮次（可选）"},
		}),
	}
}

func (t *AgentSpawnTool) Execute(ctx context.Context, input map[string]any, toolCtx types.ToolContext) (types.ToolResult, error) {
	prompt := getString(input, "prompt")
	if prompt == "" {
		return types.ToolResult{Error: "prompt is required", IsError: true}, nil
	}

	label := getString(input, "label")
	model := getString(input, "model")
	maxTurns := getInt(input, "max_turns")

	agentConfig := map[string]any{
		"prompt":    redactedRuntimeValueSummary(prompt),
		"label":     label,
		"model":     model,
		"max_turns": maxTurns,
	}

	configJSON, _ := json.Marshal(agentConfig)
	return types.ToolResult{
		Content: fmt.Sprintf("Agent 已创建: %s\n配置: %s", label, string(configJSON)),
	}, nil
}

// AgentSendMessageTool 向 Agent 发送消息
type AgentSendMessageTool struct {
	BaseTool
}

func NewAgentSendMessageTool() *AgentSendMessageTool {
	return &AgentSendMessageTool{
		BaseTool: NewBaseTool("agent_send_message", GetToolDescription("agent_send_message"), false, false, []schema.Field{
			{Name: "agent_id", Type: schema.TypeString, Description: "Agent ID", Required: true},
			{Name: "message", Type: schema.TypeString, Description: "消息内容", Required: true},
		}),
	}
}

func (t *AgentSendMessageTool) Execute(ctx context.Context, input map[string]any, toolCtx types.ToolContext) (types.ToolResult, error) {
	agentID := getString(input, "agent_id")
	message := getString(input, "message")

	if agentID == "" || message == "" {
		return types.ToolResult{Error: "agent_id and message are required", IsError: true}, nil
	}

	return types.ToolResult{
		Content: fmt.Sprintf("消息已发送到 Agent %s: %s", agentID, redactedRuntimeValueSummary(message)),
	}, nil
}

// AgentListTool 列出所有 Agent
type AgentListTool struct {
	BaseTool
}

func NewAgentListTool() *AgentListTool {
	return &AgentListTool{
		BaseTool: NewBaseTool("agent_list", GetToolDescription("agent_list"), true, true, []schema.Field{}),
	}
}

func (t *AgentListTool) Execute(ctx context.Context, input map[string]any, toolCtx types.ToolContext) (types.ToolResult, error) {
	agents := []map[string]any{
		{"id": "main", "label": "主 Agent", "status": "active"},
	}

	agentsJSON, _ := json.Marshal(agents)
	return types.ToolResult{
		Content: string(agentsJSON),
	}, nil
}

// AgentStatusTool 获取 Agent 状态
type AgentStatusTool struct {
	BaseTool
}

func NewAgentStatusTool() *AgentStatusTool {
	return &AgentStatusTool{
		BaseTool: NewBaseTool("agent_status", GetToolDescription("agent_status"), true, true, []schema.Field{
			{Name: "agent_id", Type: schema.TypeString, Description: "Agent ID", Required: true},
		}),
	}
}

func (t *AgentStatusTool) Execute(ctx context.Context, input map[string]any, toolCtx types.ToolContext) (types.ToolResult, error) {
	agentID := getString(input, "agent_id")
	if agentID == "" {
		return types.ToolResult{Error: "agent_id is required", IsError: true}, nil
	}

	status := map[string]any{
		"id":         agentID,
		"status":     "active",
		"turn_count": 0,
		"tool_calls": 0,
	}

	statusJSON, _ := json.Marshal(status)
	return types.ToolResult{
		Content: string(statusJSON),
	}, nil
}

// AgentAbortTool 中止 Agent
type AgentAbortTool struct {
	BaseTool
}

func NewAgentAbortTool() *AgentAbortTool {
	return &AgentAbortTool{
		BaseTool: NewBaseTool("agent_abort", GetToolDescription("agent_abort"), false, false, []schema.Field{
			{Name: "agent_id", Type: schema.TypeString, Description: "Agent ID", Required: true},
		}),
	}
}

func (t *AgentAbortTool) Execute(ctx context.Context, input map[string]any, toolCtx types.ToolContext) (types.ToolResult, error) {
	agentID := getString(input, "agent_id")
	if agentID == "" {
		return types.ToolResult{Error: "agent_id is required", IsError: true}, nil
	}

	return types.ToolResult{
		Content: fmt.Sprintf("Agent %s 已中止", agentID),
	}, nil
}
