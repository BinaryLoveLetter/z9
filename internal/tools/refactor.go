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
// 重构建议工具
// ============================================================================

// RefactorTool 重构建议工具
type RefactorTool struct {
	BaseTool
	workingDir string
}

func NewRefactorTool(workingDir string) *RefactorTool {
	return &RefactorTool{
		BaseTool: NewBaseTool("refactor", GetToolDescription("refactor"), true, true, []schema.Field{
			{Name: "file_path", Type: schema.TypeString, Description: "文件路径", Required: true},
			{Name: "function", Type: schema.TypeString, Description: "函数名（可选）"},
			{Name: "type", Type: schema.TypeString, Description: "重构类型：extract, rename, move, inline"},
		}),
		workingDir: workingDir,
	}
}

func (t *RefactorTool) Execute(ctx context.Context, input map[string]any, toolCtx types.ToolContext) (types.ToolResult, error) {
	filePath := getString(input, "file_path")
	if filePath == "" {
		return types.ToolResult{Error: "file_path is required", IsError: true}, nil
	}

	functionName := getString(input, "function")
	refactorType := getString(input, "type")

	// 构建重构请求
	request := map[string]any{
		"file_path": redactCommandOutput(filePath),
		"function":  redactCommandOutput(functionName),
		"type":      refactorType,
	}

	requestJSON, _ := json.Marshal(request)
	return types.ToolResult{
		Content: fmt.Sprintf("重构分析请求: %s", string(requestJSON)),
	}, nil
}

// RefactorResult 重构结果
type RefactorResult struct {
	Suggestions []RefactorSuggestion `json:"suggestions"`
}

// RefactorSuggestion 重构建议
type RefactorSuggestion struct {
	Type        string `json:"type"` // extract, rename, move, inline
	Description string `json:"description"`
	Line        int    `json:"line"`
	Column      int    `json:"column"`
	Code        string `json:"code"`
	Suggestion  string `json:"suggestion"`
}

// FormatRefactorResult 格式化重构结果
func FormatRefactorResult(result *RefactorResult) string {
	if len(result.Suggestions) == 0 {
		return "No refactor suggestions found"
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("Found %d refactor suggestions:\n\n", len(result.Suggestions)))

	for i, suggestion := range result.Suggestions {
		sb.WriteString(fmt.Sprintf("%d. %s: %s\n", i+1, suggestion.Type, suggestion.Description))
		sb.WriteString(fmt.Sprintf("   Location: %d:%d\n", suggestion.Line, suggestion.Column))
		if suggestion.Suggestion != "" {
			sb.WriteString(fmt.Sprintf("   Suggestion: %s\n", suggestion.Suggestion))
		}
		sb.WriteString("\n")
	}

	return sb.String()
}

// RefactorResultToJSON 将重构结果转换为 JSON
func RefactorResultToJSON(result *RefactorResult) string {
	data, _ := json.MarshalIndent(result, "", "  ")
	return string(data)
}
