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
// 智能格式化工具
// ============================================================================

// FormatJSONTool JSON 格式化工具
type FormatJSONTool struct {
	BaseTool
	workingDir string
}

func NewFormatJSONTool(workingDir string) *FormatJSONTool {
	return &FormatJSONTool{
		BaseTool: NewBaseTool("format_json", GetToolDescription("format_json"), true, true, []schema.Field{
			{Name: "content", Type: schema.TypeString, Description: "JSON 内容", Required: true},
			{Name: "indent", Type: schema.TypeNumber, Description: "缩进空格数"},
		}),
		workingDir: workingDir,
	}
}

func (t *FormatJSONTool) Execute(ctx context.Context, input map[string]any, toolCtx types.ToolContext) (types.ToolResult, error) {
	content := getString(input, "content")
	if content == "" {
		return types.ToolResult{Error: "content is required", IsError: true}, nil
	}

	indent := getInt(input, "indent")
	if indent == 0 {
		indent = 2
	}

	// 解析 JSON
	var data any
	if err := json.Unmarshal([]byte(content), &data); err != nil {
		return types.ToolResult{Error: fmt.Sprintf("invalid JSON: %v", err), IsError: true}, nil
	}

	// 格式化 JSON
	result, _ := json.MarshalIndent(data, "", strings.Repeat(" ", indent))

	return types.ToolResult{
		Content: string(result),
	}, nil
}

// FormatTableTool 表格格式化工具
type FormatTableTool struct {
	BaseTool
	workingDir string
}

func NewFormatTableTool(workingDir string) *FormatTableTool {
	return &FormatTableTool{
		BaseTool: NewBaseTool("format_table", GetToolDescription("format_table"), true, true, []schema.Field{
			{Name: "data", Type: schema.TypeArray, Description: "表格数据", Required: true},
			{Name: "headers", Type: schema.TypeArray, Description: "表头"},
		}),
		workingDir: workingDir,
	}
}

func (t *FormatTableTool) Execute(ctx context.Context, input map[string]any, toolCtx types.ToolContext) (types.ToolResult, error) {
	data, _ := input["data"].([]any)
	if len(data) == 0 {
		return types.ToolResult{Error: "data is required", IsError: true}, nil
	}

	// 获取表头
	headers, _ := input["headers"].([]any)
	if len(headers) == 0 {
		// 从第一行数据获取表头
		if firstRow, ok := data[0].(map[string]any); ok {
			for key := range firstRow {
				headers = append(headers, key)
			}
		}
	}

	// 格式化表格
	result := formatTable(data, headers)

	return types.ToolResult{
		Content: result,
	}, nil
}

// formatTable 格式化表格
func formatTable(data []any, headers []any) string {
	if len(data) == 0 || len(headers) == 0 {
		return "No data"
	}

	// 计算列宽
	colWidths := make([]int, len(headers))
	for i, header := range headers {
		colWidths[i] = len(fmt.Sprintf("%v", header))
	}

	for _, row := range data {
		if rowMap, ok := row.(map[string]any); ok {
			for i, header := range headers {
				key := fmt.Sprintf("%v", header)
				if val, exists := rowMap[key]; exists {
					width := len(fmt.Sprintf("%v", val))
					if width > colWidths[i] {
						colWidths[i] = width
					}
				}
			}
		}
	}

	// 构建表格
	var sb strings.Builder

	// 表头
	sb.WriteString("|")
	for i, header := range headers {
		sb.WriteString(fmt.Sprintf(" %-*s |", colWidths[i], header))
	}
	sb.WriteString("\n")

	// 分隔线
	sb.WriteString("|")
	for i := range headers {
		sb.WriteString(strings.Repeat("-", colWidths[i]+2) + "|")
	}
	sb.WriteString("\n")

	// 数据行
	for _, row := range data {
		if rowMap, ok := row.(map[string]any); ok {
			sb.WriteString("|")
			for i, header := range headers {
				key := fmt.Sprintf("%v", header)
				val := ""
				if v, exists := rowMap[key]; exists {
					val = fmt.Sprintf("%v", v)
				}
				sb.WriteString(fmt.Sprintf(" %-*s |", colWidths[i], val))
			}
			sb.WriteString("\n")
		}
	}

	return sb.String()
}

// FormatCodeTool 代码格式化工具
type FormatCodeTool2 struct {
	BaseTool
	workingDir string
}

func NewFormatCodeTool2(workingDir string) *FormatCodeTool2 {
	return &FormatCodeTool2{
		BaseTool: NewBaseTool("format_code_v2", GetToolDescription("format_code_v2"), true, true, []schema.Field{
			{Name: "content", Type: schema.TypeString, Description: "代码内容", Required: true},
			{Name: "language", Type: schema.TypeString, Description: "编程语言", Required: true},
		}),
		workingDir: workingDir,
	}
}

func (t *FormatCodeTool2) Execute(ctx context.Context, input map[string]any, toolCtx types.ToolContext) (types.ToolResult, error) {
	content := getString(input, "content")
	language := getString(input, "language")

	if content == "" || language == "" {
		return types.ToolResult{Error: "content and language are required", IsError: true}, nil
	}

	// 格式化代码
	result := formatCode(content, language)

	return types.ToolResult{
		Content: result,
	}, nil
}

// formatCode 格式化代码
func formatCode(content string, language string) string {
	// 简单的代码格式化
	lines := strings.Split(content, "\n")
	var result []string

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed != "" {
			result = append(result, trimmed)
		}
	}

	return strings.Join(result, "\n")
}

// FormatMarkdownTool Markdown 格式化工具
type FormatMarkdownTool struct {
	BaseTool
	workingDir string
}

func NewFormatMarkdownTool(workingDir string) *FormatMarkdownTool {
	return &FormatMarkdownTool{
		BaseTool: NewBaseTool("format_markdown", GetToolDescription("format_markdown"), true, true, []schema.Field{
			{Name: "content", Type: schema.TypeString, Description: "Markdown 内容", Required: true},
		}),
		workingDir: workingDir,
	}
}

func (t *FormatMarkdownTool) Execute(ctx context.Context, input map[string]any, toolCtx types.ToolContext) (types.ToolResult, error) {
	content := getString(input, "content")
	if content == "" {
		return types.ToolResult{Error: "content is required", IsError: true}, nil
	}

	// 格式化 Markdown
	result := formatMarkdown(content)

	return types.ToolResult{
		Content: result,
	}, nil
}

// formatMarkdown 格式化 Markdown
func formatMarkdown(content string) string {
	lines := strings.Split(content, "\n")
	var result []string

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed != "" {
			result = append(result, trimmed)
		}
	}

	return strings.Join(result, "\n")
}
