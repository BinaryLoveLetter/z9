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
	files := getStringArray(input, "files")
	pattern := getString(input, "pattern")
	replacement := getString(input, "replacement")

	if len(files) == 0 || pattern == "" {
		return types.ToolResult{Error: "files and pattern are required", IsError: true}, nil
	}

	// 编译正则表达式
	regex, err := regexp.Compile(pattern)
	if err != nil {
		return types.ToolResult{Error: redactedToolMessage("invalid pattern: %v", err), IsError: true}, nil
	}

	paths := append([]string(nil), files...)
	for _, filePath := range files {
		oldName := filepath.Base(filePath)
		newName := regex.ReplaceAllString(oldName, replacement)
		if oldName != newName {
			paths = append(paths, filepath.Join(filepath.Dir(filePath), newName))
		}
	}
	if result, denied := denySensitiveFileMutationTargets(paths...); denied {
		return result, nil
	}

	// 批量重命名
	var results []map[string]any
	var errors []string

	for _, filePath := range files {
		fullPath, err := resolveSafePath(t.workingDir, filePath)
		if err != nil {
			errors = append(errors, redactedToolMessage("%s: %v", filePath, err))
			continue
		}
		oldName := filepath.Base(fullPath)
		newName := regex.ReplaceAllString(oldName, replacement)

		if oldName == newName {
			continue
		}

		newRelativePath := filepath.Join(filepath.Dir(filePath), newName)
		newPath, err := resolveSafePath(t.workingDir, newRelativePath)
		if err != nil {
			errors = append(errors, redactedToolMessage("%s: %v", filePath, err))
			continue
		}
		if err := os.Rename(fullPath, newPath); err != nil {
			errors = append(errors, redactedToolMessage("%s: %v", filePath, err))
			continue
		}

		results = append(results, map[string]any{
			"old": redactCommandOutput(filePath),
			"new": redactCommandOutput(newRelativePath),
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

func (t *BatchRenameTool) CheckPermissions(input map[string]any, ctx types.ToolContext) types.PermissionDecision {
	files := getStringArray(input, "files")
	paths := append([]string(nil), files...)

	pattern := getString(input, "pattern")
	replacement := getString(input, "replacement")
	if pattern != "" {
		if regex, err := regexp.Compile(pattern); err == nil {
			for _, filePath := range files {
				oldName := filepath.Base(filePath)
				newName := regex.ReplaceAllString(oldName, replacement)
				if oldName != newName {
					paths = append(paths, filepath.Join(filepath.Dir(filePath), newName))
				}
			}
		}
	}

	return checkFileMutationPermissions("batch_rename", paths, ctx)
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
	files := getStringArray(input, "files")
	oldText := getString(input, "old_text")
	newText := getString(input, "new_text")

	if len(files) == 0 || oldText == "" {
		return types.ToolResult{Error: "files and old_text are required", IsError: true}, nil
	}

	if result, denied := denySensitiveFileMutationTargets(files...); denied {
		return result, nil
	}

	// 批量替换
	var results []map[string]any
	var errors []string

	for _, filePath := range files {
		fullPath, err := resolveSafePath(t.workingDir, filePath)
		if err != nil {
			errors = append(errors, redactedToolMessage("%s: %v", filePath, err))
			continue
		}
		content, err := os.ReadFile(fullPath) // #nosec G304 -- fullPath is constrained by resolveSafePath.
		if err != nil {
			errors = append(errors, redactedToolMessage("%s: %v", filePath, err))
			continue
		}

		oldContent := string(content)
		newContent := strings.ReplaceAll(oldContent, oldText, newText)

		if oldContent == newContent {
			continue
		}

		if err := os.WriteFile(fullPath, []byte(newContent), 0600); err != nil { // #nosec G703 -- fullPath is constrained by resolveSafePath.
			errors = append(errors, redactedToolMessage("%s: %v", filePath, err))
			continue
		}

		count := strings.Count(oldContent, oldText)
		results = append(results, map[string]any{
			"file":         redactCommandOutput(filePath),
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

func (t *BatchReplaceTool) CheckPermissions(input map[string]any, ctx types.ToolContext) types.PermissionDecision {
	return checkFileMutationPermissions("batch_replace", getStringArray(input, "files"), ctx)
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
	files := getStringArray(input, "files")
	confirm := getBool(input, "confirm")

	if len(files) == 0 {
		return types.ToolResult{Error: "files is required", IsError: true}, nil
	}

	if result, denied := denySensitiveFileMutationTargets(files...); denied {
		return result, nil
	}

	if !confirm {
		return types.ToolResult{
			Content: fmt.Sprintf("确认删除 %d 个文件？请设置 confirm=true", len(files)),
		}, nil
	}

	// 批量删除
	var results []map[string]any
	var errors []string

	for _, filePath := range files {
		fullPath, err := resolveSafePath(t.workingDir, filePath)
		if err != nil {
			errors = append(errors, redactedToolMessage("%s: %v", filePath, err))
			continue
		}
		if err := os.Remove(fullPath); err != nil {
			errors = append(errors, redactedToolMessage("%s: %v", filePath, err))
			continue
		}

		results = append(results, map[string]any{
			"file": redactCommandOutput(filePath),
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

func (t *BatchDeleteTool) CheckPermissions(input map[string]any, ctx types.ToolContext) types.PermissionDecision {
	return checkFileMutationPermissions("batch_delete", getStringArray(input, "files"), ctx)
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
	files := getStringArray(input, "files")
	destination := getString(input, "destination")

	if len(files) == 0 || destination == "" {
		return types.ToolResult{Error: "files and destination are required", IsError: true}, nil
	}

	paths := make([]string, 0, 1+len(files)*2)
	paths = append(paths, destination)
	for _, filePath := range files {
		paths = append(paths, filePath, filepath.Join(destination, filepath.Base(filePath)))
	}
	if result, denied := denySensitiveFileMutationTargets(paths...); denied {
		return result, nil
	}

	destPath, err := resolveSafePath(t.workingDir, destination)
	if err != nil {
		return types.ToolResult{Error: redactCommandOutput(err.Error()), IsError: true}, nil
	}

	pairs, errors := resolveBatchTransferPairs(t.workingDir, files, destination)
	if len(pairs) > 0 {
		if err := os.MkdirAll(destPath, 0750); err != nil {
			return types.ToolResult{Error: redactedToolMessage("failed to create destination: %v", err), IsError: true}, nil
		}
	}

	// 批量复制
	var results []map[string]any

	for _, pair := range pairs {
		// 读取源文件
		content, err := os.ReadFile(pair.sourcePath) // #nosec G304 -- sourcePath is constrained by resolveSafePath.
		if err != nil {
			errors = append(errors, redactedToolMessage("%s: %v", pair.sourceInput, err))
			continue
		}

		// 写入目标文件
		if err := os.WriteFile(pair.destinationPath, content, 0600); err != nil { // #nosec G703 -- destinationPath is constrained by resolveSafePath.
			errors = append(errors, redactedToolMessage("%s: %v", pair.sourceInput, err))
			continue
		}

		results = append(results, map[string]any{
			"source":      redactCommandOutput(pair.sourceInput),
			"destination": redactCommandOutput(pair.destinationInput),
		})
	}

	// 构建结果
	result := map[string]any{
		"total":       len(files),
		"copied":      len(results),
		"errors":      len(errors),
		"destination": redactCommandOutput(destination),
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

func (t *BatchCopyTool) CheckPermissions(input map[string]any, ctx types.ToolContext) types.PermissionDecision {
	files := getStringArray(input, "files")
	destination := getString(input, "destination")
	paths := make([]string, 0, 1+len(files)*2)
	paths = append(paths, destination)
	for _, filePath := range files {
		paths = append(paths, filePath)
		if destination != "" {
			paths = append(paths, filepath.Join(destination, filepath.Base(filePath)))
		}
	}
	return checkFileMutationPermissions("batch_copy", paths, ctx)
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
	files := getStringArray(input, "files")
	destination := getString(input, "destination")

	if len(files) == 0 || destination == "" {
		return types.ToolResult{Error: "files and destination are required", IsError: true}, nil
	}

	paths := make([]string, 0, 1+len(files)*2)
	paths = append(paths, destination)
	for _, filePath := range files {
		paths = append(paths, filePath, filepath.Join(destination, filepath.Base(filePath)))
	}
	if result, denied := denySensitiveFileMutationTargets(paths...); denied {
		return result, nil
	}

	destPath, err := resolveSafePath(t.workingDir, destination)
	if err != nil {
		return types.ToolResult{Error: redactCommandOutput(err.Error()), IsError: true}, nil
	}

	pairs, errors := resolveBatchTransferPairs(t.workingDir, files, destination)
	if len(pairs) > 0 {
		if err := os.MkdirAll(destPath, 0750); err != nil {
			return types.ToolResult{Error: redactedToolMessage("failed to create destination: %v", err), IsError: true}, nil
		}
	}

	// 批量移动
	var results []map[string]any

	for _, pair := range pairs {
		// 移动文件
		if err := os.Rename(pair.sourcePath, pair.destinationPath); err != nil {
			errors = append(errors, redactedToolMessage("%s: %v", pair.sourceInput, err))
			continue
		}

		results = append(results, map[string]any{
			"source":      redactCommandOutput(pair.sourceInput),
			"destination": redactCommandOutput(pair.destinationInput),
		})
	}

	// 构建结果
	result := map[string]any{
		"total":       len(files),
		"moved":       len(results),
		"errors":      len(errors),
		"destination": redactCommandOutput(destination),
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

func (t *BatchMoveTool) CheckPermissions(input map[string]any, ctx types.ToolContext) types.PermissionDecision {
	files := getStringArray(input, "files")
	destination := getString(input, "destination")
	paths := make([]string, 0, 1+len(files)*2)
	paths = append(paths, destination)
	for _, filePath := range files {
		paths = append(paths, filePath)
		if destination != "" {
			paths = append(paths, filepath.Join(destination, filepath.Base(filePath)))
		}
	}
	return checkFileMutationPermissions("batch_move", paths, ctx)
}

type batchTransferPair struct {
	sourceInput      string
	destinationInput string
	sourcePath       string
	destinationPath  string
}

func resolveBatchTransferPairs(workingDir string, files []string, destination string) ([]batchTransferPair, []string) {
	pairs := make([]batchTransferPair, 0, len(files))
	var errors []string
	for _, filePath := range files {
		srcPath, err := resolveSafePath(workingDir, filePath)
		if err != nil {
			errors = append(errors, redactedToolMessage("%s: %v", filePath, err))
			continue
		}

		destinationFile := filepath.Join(destination, filepath.Base(filePath))
		dstPath, err := resolveSafePath(workingDir, destinationFile)
		if err != nil {
			errors = append(errors, redactedToolMessage("%s: %v", filePath, err))
			continue
		}

		pairs = append(pairs, batchTransferPair{
			sourceInput:      filePath,
			destinationInput: destinationFile,
			sourcePath:       srcPath,
			destinationPath:  dstPath,
		})
	}
	return pairs, errors
}
