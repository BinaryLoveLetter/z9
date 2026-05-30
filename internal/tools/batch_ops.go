package tools

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/alaric-ai/alaric/internal/schema"
	"github.com/alaric-ai/alaric/internal/types"
)

// ============================================================================
// 批量文件操作工具
// ============================================================================

// BatchRenameTool 批量重命名工具
type BatchRenameTool struct {
	BaseTool
	workingDir string
}

func NewBatchRenameTool(workingDir string) *BatchRenameTool {
	return &BatchRenameTool{
		BaseTool: NewBaseTool("batch_rename", GetToolDescription("batch_rename"), false, false, []schema.Field{
			{Name: "files", Type: schema.TypeArray, Description: "文件列表", Required: true},
			{Name: "pattern", Type: schema.TypeString, Description: "匹配模式", Required: true},
			{Name: "replacement", Type: schema.TypeString, Description: "替换文本", Required: true},
		}),
		workingDir: workingDir,
	}
}

func (t *BatchRenameTool) Execute(ctx context.Context, input map[string]any, toolCtx types.ToolContext) (types.ToolResult, error) {
	files, _ := input["files"].([]any)
	pattern := getString(input, "pattern")
	replacement := getString(input, "replacement")

	if len(files) == 0 || pattern == "" {
		return types.ToolResult{Error: "files and pattern are required", IsError: true}, nil
	}

	// 构建批量重命名请求
	request := map[string]any{
		"files":       files,
		"pattern":     pattern,
		"replacement": replacement,
	}

	requestJSON, _ := json.Marshal(request)
	return types.ToolResult{
		Content: fmt.Sprintf("批量重命名请求: %s", string(requestJSON)),
	}, nil
}

// BatchReplaceTool 批量替换工具
type BatchReplaceTool struct {
	BaseTool
	workingDir string
}

func NewBatchReplaceTool(workingDir string) *BatchReplaceTool {
	return &BatchReplaceTool{
		BaseTool: NewBaseTool("batch_replace", GetToolDescription("batch_replace"), false, false, []schema.Field{
			{Name: "files", Type: schema.TypeArray, Description: "文件列表", Required: true},
			{Name: "old_text", Type: schema.TypeString, Description: "要替换的文本", Required: true},
			{Name: "new_text", Type: schema.TypeString, Description: "新文本", Required: true},
		}),
		workingDir: workingDir,
	}
}

func (t *BatchReplaceTool) Execute(ctx context.Context, input map[string]any, toolCtx types.ToolContext) (types.ToolResult, error) {
	files, _ := input["files"].([]any)
	oldText := getString(input, "old_text")
	newText := getString(input, "new_text")

	if len(files) == 0 || oldText == "" {
		return types.ToolResult{Error: "files and old_text are required", IsError: true}, nil
	}

	// 构建批量替换请求
	request := map[string]any{
		"files":   files,
		"old_text": oldText,
		"new_text": newText,
	}

	requestJSON, _ := json.Marshal(request)
	return types.ToolResult{
		Content: fmt.Sprintf("批量替换请求: %s", string(requestJSON)),
	}, nil
}

// BatchDeleteTool 批量删除工具
type BatchDeleteTool struct {
	BaseTool
	workingDir string
}

func NewBatchDeleteTool(workingDir string) *BatchDeleteTool {
	return &BatchDeleteTool{
		BaseTool: NewBaseTool("batch_delete", GetToolDescription("batch_delete"), false, false, []schema.Field{
			{Name: "files", Type: schema.TypeArray, Description: "文件列表", Required: true},
			{Name: "confirm", Type: schema.TypeBoolean, Description: "确认删除"},
		}),
		workingDir: workingDir,
	}
}

func (t *BatchDeleteTool) Execute(ctx context.Context, input map[string]any, toolCtx types.ToolContext) (types.ToolResult, error) {
	files, _ := input["files"].([]any)
	confirm := getBool(input, "confirm")

	if len(files) == 0 {
		return types.ToolResult{Error: "files is required", IsError: true}, nil
	}

	if !confirm {
		return types.ToolResult{
			Content: fmt.Sprintf("确认删除 %d 个文件？请设置 confirm=true", len(files)),
		}, nil
	}

	// 构建批量删除请求
	request := map[string]any{
		"files":   files,
		"confirm": confirm,
	}

	requestJSON, _ := json.Marshal(request)
	return types.ToolResult{
		Content: fmt.Sprintf("批量删除请求: %s", string(requestJSON)),
	}, nil
}

// BatchCopyTool 批量复制工具
type BatchCopyTool struct {
	BaseTool
	workingDir string
}

func NewBatchCopyTool(workingDir string) *BatchCopyTool {
	return &BatchCopyTool{
		BaseTool: NewBaseTool("batch_copy", GetToolDescription("batch_copy"), false, false, []schema.Field{
			{Name: "files", Type: schema.TypeArray, Description: "源文件列表", Required: true},
			{Name: "destination", Type: schema.TypeString, Description: "目标目录", Required: true},
		}),
		workingDir: workingDir,
	}
}

func (t *BatchCopyTool) Execute(ctx context.Context, input map[string]any, toolCtx types.ToolContext) (types.ToolResult, error) {
	files, _ := input["files"].([]any)
	destination := getString(input, "destination")

	if len(files) == 0 || destination == "" {
		return types.ToolResult{Error: "files and destination are required", IsError: true}, nil
	}

	// 构建批量复制请求
	request := map[string]any{
		"files":       files,
		"destination": destination,
	}

	requestJSON, _ := json.Marshal(request)
	return types.ToolResult{
		Content: fmt.Sprintf("批量复制请求: %s", string(requestJSON)),
	}, nil
}

// BatchMoveTool 批量移动工具
type BatchMoveTool struct {
	BaseTool
	workingDir string
}

func NewBatchMoveTool(workingDir string) *BatchMoveTool {
	return &BatchMoveTool{
		BaseTool: NewBaseTool("batch_move", GetToolDescription("batch_move"), false, false, []schema.Field{
			{Name: "files", Type: schema.TypeArray, Description: "源文件列表", Required: true},
			{Name: "destination", Type: schema.TypeString, Description: "目标目录", Required: true},
		}),
		workingDir: workingDir,
	}
}

func (t *BatchMoveTool) Execute(ctx context.Context, input map[string]any, toolCtx types.ToolContext) (types.ToolResult, error) {
	files, _ := input["files"].([]any)
	destination := getString(input, "destination")

	if len(files) == 0 || destination == "" {
		return types.ToolResult{Error: "files and destination are required", IsError: true}, nil
	}

	// 构建批量移动请求
	request := map[string]any{
		"files":       files,
		"destination": destination,
	}

	requestJSON, _ := json.Marshal(request)
	return types.ToolResult{
		Content: fmt.Sprintf("批量移动请求: %s", string(requestJSON)),
	}, nil
}
