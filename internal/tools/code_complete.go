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
// 智能代码补全工具
// ============================================================================

// CodeCompleteTool 智能代码补全工具
type CodeCompleteTool struct {
	BaseTool
	workingDir string
}

func NewCodeCompleteTool(workingDir string) *CodeCompleteTool {
	return &CodeCompleteTool{
		BaseTool: NewBaseTool("code_complete", GetToolDescription("code_complete"), true, true, []schema.Field{
			{Name: "file_path", Type: schema.TypeString, Description: "文件路径", Required: true},
			{Name: "position", Type: schema.TypeObject, Description: "光标位置 {line, column}"},
			{Name: "context", Type: schema.TypeString, Description: "补全上下文（可选）"},
			{Name: "language", Type: schema.TypeString, Description: "编程语言（可选，自动检测）"},
		}),
		workingDir: workingDir,
	}
}

func (t *CodeCompleteTool) Execute(ctx context.Context, input map[string]any, toolCtx types.ToolContext) (types.ToolResult, error) {
	filePath := getString(input, "file_path")
	if filePath == "" {
		return types.ToolResult{Error: "file_path is required", IsError: true}, nil
	}

	// 获取光标位置
	position, _ := input["position"].(map[string]any)
	line := 0
	column := 0
	if position != nil {
		if l, ok := position["line"].(float64); ok {
			line = int(l)
		}
		if c, ok := position["column"].(float64); ok {
			column = int(c)
		}
	}

	// 获取上下文
	contextStr := getString(input, "context")
	language := getString(input, "language")

	// 自动检测语言
	if language == "" {
		language = detectLanguage(filePath)
	}

	// 构建补全请求
	request := map[string]any{
		"file_path": redactCommandOutput(filePath),
		"line":      line,
		"column":    column,
		"context":   redactedRuntimeValueSummary(contextStr),
		"language":  language,
	}

	requestJSON, _ := json.Marshal(request)
	return types.ToolResult{
		Content: fmt.Sprintf("代码补全请求: %s", string(requestJSON)),
	}, nil
}

// CodeCompleteResult 补全结果
type CodeCompleteResult struct {
	Items []CompleteItem `json:"items"`
}

// CompleteItem 补全项
type CompleteItem struct {
	Text        string  `json:"text"`
	Kind        string  `json:"kind"` // function, variable, class, keyword, snippet
	Description string  `json:"description"`
	Score       float64 `json:"score"`
}

// FormatCompleteResult 格式化补全结果
func FormatCompleteResult(result *CodeCompleteResult) string {
	if len(result.Items) == 0 {
		return "No completions found"
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("Found %d completions:\n\n", len(result.Items)))

	for i, item := range result.Items {
		sb.WriteString(fmt.Sprintf("%d. %s (%s)\n", i+1, item.Text, item.Kind))
		if item.Description != "" {
			sb.WriteString(fmt.Sprintf("   %s\n", item.Description))
		}
	}

	return sb.String()
}

// CompleteResultToJSON 将补全结果转换为 JSON
func CompleteResultToJSON(result *CodeCompleteResult) string {
	data, _ := json.MarshalIndent(result, "", "  ")
	return string(data)
}
