package tools

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/alaric-ai/alaric/internal/schema"
	"github.com/alaric-ai/alaric/internal/types"
)

// TodoTool manages task lists for complex workflows
// Reference: Claude Code's TaskCreate/TaskUpdate tools
type TodoTool struct {
	BaseTool
}

func NewTodoTool() *TodoTool {
	return &TodoTool{
		BaseTool: NewBaseTool("todo", GetToolDescription("todo"), false, false, []schema.Field{
			{Name: "action", Type: schema.TypeString, Description: "Action: create, update, list", Required: true},
			{Name: "id", Type: schema.TypeString, Description: "Task ID (for update)"},
			{Name: "title", Type: schema.TypeString, Description: "Task title (for create)"},
			{Name: "status", Type: schema.TypeString, Description: "Task status: pending, in_progress, completed (for update)"},
		}),
	}
}

func (t *TodoTool) Execute(ctx context.Context, input map[string]any, toolCtx types.ToolContext) (types.ToolResult, error) {
	action := getString(input, "action")
	switch action {
	case "create":
		return t.createTask(input)
	case "update":
		return t.updateTask(input)
	case "list":
		return t.listTasks()
	default:
		return types.ToolResult{Error: fmt.Sprintf("unknown action: %s", action), IsError: true}, nil
	}
}

func (t *TodoTool) createTask(input map[string]any) (types.ToolResult, error) {
	title := getString(input, "title")
	if title == "" {
		return types.ToolResult{Error: "title is required", IsError: true}, nil
	}

	// For now, just acknowledge the task creation
	// In a real implementation, this would store the task
	return types.ToolResult{
		Content: fmt.Sprintf("Task created: %s", redactedRuntimeValueSummary(title)),
	}, nil
}

func (t *TodoTool) updateTask(input map[string]any) (types.ToolResult, error) {
	id := getString(input, "id")
	status := getString(input, "status")
	if id == "" || status == "" {
		return types.ToolResult{Error: "id and status are required", IsError: true}, nil
	}

	return types.ToolResult{
		Content: fmt.Sprintf("Task %s updated to %s", id, status),
	}, nil
}

func (t *TodoTool) listTasks() (types.ToolResult, error) {
	// For now, return empty list
	// In a real implementation, this would return stored tasks
	tasks := []map[string]any{}
	jsonBytes, _ := json.Marshal(tasks)
	return types.ToolResult{
		Content: string(jsonBytes),
	}, nil
}
