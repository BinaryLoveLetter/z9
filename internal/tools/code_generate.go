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
// 代码生成工具
// ============================================================================

// CodeGenerateTool 代码生成工具
type CodeGenerateTool struct {
	BaseTool
	workingDir string
}

func NewCodeGenerateTool(workingDir string) *CodeGenerateTool {
	return &CodeGenerateTool{
		BaseTool: NewBaseTool("code_generate", GetToolDescription("code_generate"), false, false, []schema.Field{
			{Name: "description", Type: schema.TypeString, Description: "代码描述", Required: true},
			{Name: "language", Type: schema.TypeString, Description: "编程语言", Required: true},
			{Name: "type", Type: schema.TypeString, Description: "代码类型：function, class, module, test"},
			{Name: "file_path", Type: schema.TypeString, Description: "目标文件路径（可选）"},
			{Name: "context", Type: schema.TypeString, Description: "上下文信息（可选）"},
		}),
		workingDir: workingDir,
	}
}

func (t *CodeGenerateTool) Execute(ctx context.Context, input map[string]any, toolCtx types.ToolContext) (types.ToolResult, error) {
	description := getString(input, "description")
	language := getString(input, "language")

	if description == "" || language == "" {
		return types.ToolResult{Error: "description and language are required", IsError: true}, nil
	}

	codeType := getString(input, "type")
	filePath := getString(input, "file_path")
	contextStr := getString(input, "context")

	// 构建生成请求
	request := map[string]any{
		"description": description,
		"language":    language,
		"type":        codeType,
		"file_path":   filePath,
		"context":     contextStr,
	}

	requestJSON, _ := json.Marshal(request)
	return types.ToolResult{
		Content: fmt.Sprintf("代码生成请求: %s", string(requestJSON)),
	}, nil
}

// CodeGenerateResult 生成结果
type CodeGenerateResult struct {
	Code        string `json:"code"`
	Language    string `json:"language"`
	Type        string `json:"type"`
	Description string `json:"description"`
}

// FormatGenerateResult 格式化生成结果
func FormatGenerateResult(result *CodeGenerateResult) string {
	var sb strings.Builder

	sb.WriteString(fmt.Sprintf("生成代码 (%s - %s):\n\n", result.Language, result.Type))
	sb.WriteString("```" + result.Language + "\n")
	sb.WriteString(result.Code)
	sb.WriteString("\n```\n")

	if result.Description != "" {
		sb.WriteString(fmt.Sprintf("\n说明: %s\n", result.Description))
	}

	return sb.String()
}

// GenerateResultToJSON 将生成结果转换为 JSON
func GenerateResultToJSON(result *CodeGenerateResult) string {
	data, _ := json.MarshalIndent(result, "", "  ")
	return string(data)
}
