package tools

import (
	"context"

	"github.com/alaric-ai/alaric/internal/schema"
	"github.com/alaric-ai/alaric/internal/types"
)

// ThinkTool allows the model to think/reason before taking action
// Reference: Claude Code's think tool
type ThinkTool struct {
	BaseTool
}

func NewThinkTool() *ThinkTool {
	return &ThinkTool{
		BaseTool: NewBaseTool("think", GetToolDescription("think"), true, true, []schema.Field{
			{Name: "thought", Type: schema.TypeString, Description: "Your thinking/reasoning about the task", Required: true},
		}),
	}
}

func (t *ThinkTool) Execute(ctx context.Context, input map[string]any, toolCtx types.ToolContext) (types.ToolResult, error) {
	thought := getString(input, "thought")
	if thought == "" {
		return types.ToolResult{Error: "thought is required", IsError: true}, nil
	}

	// Think tool just records the thought, returns it as content
	return types.ToolResult{
		Content:    "Thought recorded: " + redactedRuntimeValueSummary(thought),
		ToolCallID: toolCtx.CallID,
	}, nil
}
