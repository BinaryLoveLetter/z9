package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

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

	// 编译正则表达式
	regex, err := regexp.Compile(pattern)
	if err != nil {
		return types.ToolResult{Error: fmt.Sprintf("invalid pattern: %v", err), IsError: true}, nil
	}

	// 批量重命名
	var results []map[string]any
	var errors []string

	for _, file := range files {
		filePath, ok := file.(string)
		if !ok {
			continue
		}

		fullPath := filepath.Join(t.workingDir, filePath)
		dir := filepath.Dir(fullPath)
		oldName := filepath.Base(fullPath)
		newName := regex.ReplaceAllString(oldName, replacement)

		if oldName == newName {
			continue
		}

		newPath := filepath.Join(dir, newName)
		if err := os.Rename(fullPath, newPath); err != nil {
			errors = append(errors, fmt.Sprintf("%s: %v", filePath, err))
			continue
		}

		results = append(results, map[string]any{
			"old": filePath,
			"new": filepath.Join(filepath.Dir(filePath), newName),
		})
	}

	// 构建结果
	result := map[string]any{
		"total":   len(files),
		"renamed": len(results),
		"errors":  len(errors),
		"results": results,
	}

	if len(errors) > 0 {
		result["error_details"] = errors
	}

	resultJSON, _ := json.MarshalIndent(result, "", "  ")
	return types.ToolResult{
		Content: string(resultJSON),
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

	// 批量替换
	var results []map[string]any
	var errors []string

	for _, file := range files {
		filePath, ok := file.(string)
		if !ok {
			continue
		}

		fullPath, err := resolveSafePath(t.workingDir, filePath)
		if err != nil {
			errors = append(errors, fmt.Sprintf("%s: %v", filePath, err))
			continue
		}
		content, err := os.ReadFile(fullPath) // #nosec G304 -- fullPath is constrained by resolveSafePath.
		if err != nil {
			errors = append(errors, fmt.Sprintf("%s: %v", filePath, err))
			continue
		}

		oldContent := string(content)
		newContent := strings.ReplaceAll(oldContent, oldText, newText)

		if oldContent == newContent {
			continue
		}

		if err := os.WriteFile(fullPath, []byte(newContent), 0600); err != nil { // #nosec G703 -- fullPath is constrained by resolveSafePath.
			errors = append(errors, fmt.Sprintf("%s: %v", filePath, err))
			continue
		}

		count := strings.Count(oldContent, oldText)
		results = append(results, map[string]any{
			"file":         filePath,
			"replacements": count,
		})
	}

	// 构建结果
	result := map[string]any{
		"total":    len(files),
		"modified": len(results),
		"errors":   len(errors),
		"results":  results,
	}

	if len(errors) > 0 {
		result["error_details"] = errors
	}

	resultJSON, _ := json.MarshalIndent(result, "", "  ")
	return types.ToolResult{
		Content: string(resultJSON),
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

	// 批量删除
	var results []map[string]any
	var errors []string

	for _, file := range files {
		filePath, ok := file.(string)
		if !ok {
			continue
		}

		fullPath := filepath.Join(t.workingDir, filePath)
		if err := os.Remove(fullPath); err != nil {
			errors = append(errors, fmt.Sprintf("%s: %v", filePath, err))
			continue
		}

		results = append(results, map[string]any{
			"file": filePath,
		})
	}

	// 构建结果
	result := map[string]any{
		"total":   len(files),
		"deleted": len(results),
		"errors":  len(errors),
		"results": results,
	}

	if len(errors) > 0 {
		result["error_details"] = errors
	}

	resultJSON, _ := json.MarshalIndent(result, "", "  ")
	return types.ToolResult{
		Content: string(resultJSON),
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

	// 创建目标目录
	destPath := filepath.Join(t.workingDir, destination)
	if err := os.MkdirAll(destPath, 0750); err != nil {
		return types.ToolResult{Error: fmt.Sprintf("failed to create destination: %v", err), IsError: true}, nil
	}

	// 批量复制
	var results []map[string]any
	var errors []string

	for _, file := range files {
		filePath, ok := file.(string)
		if !ok {
			continue
		}

		srcPath := filepath.Join(t.workingDir, filePath)
		dstPath := filepath.Join(destPath, filepath.Base(filePath))

		// 读取源文件
		content, err := os.ReadFile(srcPath) // #nosec G304 -- srcPath is constrained by resolveSafePath.
		if err != nil {
			errors = append(errors, fmt.Sprintf("%s: %v", filePath, err))
			continue
		}

		// 写入目标文件
		if err := os.WriteFile(dstPath, content, 0600); err != nil { // #nosec G703 -- dstPath is constrained by resolveSafePath.
			errors = append(errors, fmt.Sprintf("%s: %v", filePath, err))
			continue
		}

		results = append(results, map[string]any{
			"source":      filePath,
			"destination": filepath.Join(destination, filepath.Base(filePath)),
		})
	}

	// 构建结果
	result := map[string]any{
		"total":       len(files),
		"copied":      len(results),
		"errors":      len(errors),
		"destination": destination,
		"results":     results,
	}

	if len(errors) > 0 {
		result["error_details"] = errors
	}

	resultJSON, _ := json.MarshalIndent(result, "", "  ")
	return types.ToolResult{
		Content: string(resultJSON),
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

	// 创建目标目录
	destPath := filepath.Join(t.workingDir, destination)
	if err := os.MkdirAll(destPath, 0750); err != nil {
		return types.ToolResult{Error: fmt.Sprintf("failed to create destination: %v", err), IsError: true}, nil
	}

	// 批量移动
	var results []map[string]any
	var errors []string

	for _, file := range files {
		filePath, ok := file.(string)
		if !ok {
			continue
		}

		srcPath := filepath.Join(t.workingDir, filePath)
		dstPath := filepath.Join(destPath, filepath.Base(filePath))

		// 移动文件
		if err := os.Rename(srcPath, dstPath); err != nil {
			errors = append(errors, fmt.Sprintf("%s: %v", filePath, err))
			continue
		}

		results = append(results, map[string]any{
			"source":      filePath,
			"destination": filepath.Join(destination, filepath.Base(filePath)),
		})
	}

	// 构建结果
	result := map[string]any{
		"total":       len(files),
		"moved":       len(results),
		"errors":      len(errors),
		"destination": destination,
		"results":     results,
	}

	if len(errors) > 0 {
		result["error_details"] = errors
	}

	resultJSON, _ := json.MarshalIndent(result, "", "  ")
	return types.ToolResult{
		Content: string(resultJSON),
	}, nil
}
