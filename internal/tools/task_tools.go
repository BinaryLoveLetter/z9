package tools

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/alaric-ai/alaric/internal/schema"
	"github.com/alaric-ai/alaric/internal/types"
)

// ============================================================================
// 任务管理工具
// ============================================================================

// TaskCreateTool 创建任务
type TaskCreateTool struct {
	BaseTool
}

func NewTaskCreateTool() *TaskCreateTool {
	return &TaskCreateTool{
		BaseTool: NewBaseTool("task_create", GetToolDescription("task_create"), false, false, []schema.Field{
			{Name: "subject", Type: schema.TypeString, Description: "任务标题", Required: true},
			{Name: "description", Type: schema.TypeString, Description: "任务描述"},
			{Name: "active_form", Type: schema.TypeString, Description: "进行中状态显示文本"},
		}),
	}
}

func (t *TaskCreateTool) Execute(ctx context.Context, input map[string]any, toolCtx types.ToolContext) (types.ToolResult, error) {
	subject := getString(input, "subject")
	if subject == "" {
		return types.ToolResult{Error: "subject is required", IsError: true}, nil
	}

	description := getString(input, "description")
	activeForm := getString(input, "active_form")

	task := map[string]any{
		"id":          fmt.Sprintf("task-%d", len(subject)),
		"subject":     redactedRuntimeValueSummary(subject),
		"description": redactedRuntimeValueSummary(description),
		"active_form": redactedRuntimeValueSummary(activeForm),
		"status":      "pending",
	}

	taskJSON, _ := json.Marshal(task)
	return types.ToolResult{
		Content: string(taskJSON),
	}, nil
}

// TaskGetTool 获取任务详情
type TaskGetTool struct {
	BaseTool
}

func NewTaskGetTool() *TaskGetTool {
	return &TaskGetTool{
		BaseTool: NewBaseTool("task_get", GetToolDescription("task_get"), true, true, []schema.Field{
			{Name: "task_id", Type: schema.TypeString, Description: "任务 ID", Required: true},
		}),
	}
}

func (t *TaskGetTool) Execute(ctx context.Context, input map[string]any, toolCtx types.ToolContext) (types.ToolResult, error) {
	taskID := getString(input, "task_id")
	if taskID == "" {
		return types.ToolResult{Error: "task_id is required", IsError: true}, nil
	}

	task := map[string]any{
		"id":     taskID,
		"status": "pending",
	}

	taskJSON, _ := json.Marshal(task)
	return types.ToolResult{
		Content: string(taskJSON),
	}, nil
}

// TaskListTool 列出所有任务
type TaskListTool struct {
	BaseTool
}

func NewTaskListTool() *TaskListTool {
	return &TaskListTool{
		BaseTool: NewBaseTool("task_list", GetToolDescription("task_list"), true, true, []schema.Field{}),
	}
}

func (t *TaskListTool) Execute(ctx context.Context, input map[string]any, toolCtx types.ToolContext) (types.ToolResult, error) {
	tasks := []map[string]any{}

	tasksJSON, _ := json.Marshal(tasks)
	return types.ToolResult{
		Content: string(tasksJSON),
	}, nil
}

// TaskUpdateTool 更新任务
type TaskUpdateTool struct {
	BaseTool
}

func NewTaskUpdateTool() *TaskUpdateTool {
	return &TaskUpdateTool{
		BaseTool: NewBaseTool("task_update", GetToolDescription("task_update"), false, false, []schema.Field{
			{Name: "task_id", Type: schema.TypeString, Description: "任务 ID", Required: true},
			{Name: "status", Type: schema.TypeString, Description: "任务状态: pending, in_progress, completed, deleted"},
			{Name: "subject", Type: schema.TypeString, Description: "新标题"},
			{Name: "description", Type: schema.TypeString, Description: "新描述"},
			{Name: "owner", Type: schema.TypeString, Description: "负责人"},
		}),
	}
}

func (t *TaskUpdateTool) Execute(ctx context.Context, input map[string]any, toolCtx types.ToolContext) (types.ToolResult, error) {
	taskID := getString(input, "task_id")
	if taskID == "" {
		return types.ToolResult{Error: "task_id is required", IsError: true}, nil
	}

	status := getString(input, "status")
	subject := getString(input, "subject")
	description := getString(input, "description")
	owner := getString(input, "owner")

	updates := map[string]any{
		"id":          taskID,
		"status":      status,
		"subject":     redactedRuntimeValueSummary(subject),
		"description": redactedRuntimeValueSummary(description),
		"owner":       redactedRuntimeValueSummary(owner),
	}

	updatesJSON, _ := json.Marshal(updates)
	return types.ToolResult{
		Content: string(updatesJSON),
	}, nil
}
