package tools

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/alaric-ai/alaric/internal/schema"
	"github.com/alaric-ai/alaric/internal/types"
)

// ============================================================================
// 输出导出工具
// ============================================================================

// ExportToFileTool 导出到文件工具
type ExportToFileTool struct {
	BaseTool
	workingDir string
}

func NewExportToFileTool(workingDir string) *ExportToFileTool {
	return &ExportToFileTool{
		BaseTool: NewBaseTool("export_to_file", GetToolDescription("export_to_file"), false, false, []schema.Field{
			{Name: "content", Type: schema.TypeString, Description: "要导出的内容", Required: true},
			{Name: "file_path", Type: schema.TypeString, Description: "文件路径", Required: true},
			{Name: "format", Type: schema.TypeString, Description: "文件格式：txt, json, md, html"},
		}),
		workingDir: workingDir,
	}
}

func (t *ExportToFileTool) Execute(ctx context.Context, input map[string]any, toolCtx types.ToolContext) (types.ToolResult, error) {
	content := getString(input, "content")
	filePath := getString(input, "file_path")
	format := getString(input, "format")

	if content == "" || filePath == "" {
		return types.ToolResult{Error: "content and file_path are required", IsError: true}, nil
	}

	if format == "" {
		format = "txt"
	}

	if result, denied := denySensitiveFileMutationTargets(filePath); denied {
		return result, nil
	}

	// 构建导出请求
	request := map[string]any{
		"content":   redactedRuntimeValueSummary(content),
		"file_path": redactCommandOutput(filePath),
		"format":    format,
	}

	requestJSON, _ := json.Marshal(request)
	return types.ToolResult{
		Content: fmt.Sprintf("导出到文件请求: %s", string(requestJSON)),
	}, nil
}

func (t *ExportToFileTool) CheckPermissions(input map[string]any, ctx types.ToolContext) types.PermissionDecision {
	return checkFileMutationPermissions("export_to_file", []string{getString(input, "file_path")}, ctx)
}

// ExportToJSONTool 导出为 JSON 工具
type ExportToJSONTool struct {
	BaseTool
	workingDir string
}

func NewExportToJSONTool(workingDir string) *ExportToJSONTool {
	return &ExportToJSONTool{
		BaseTool: NewBaseTool("export_to_json", GetToolDescription("export_to_json"), true, true, []schema.Field{
			{Name: "data", Type: schema.TypeObject, Description: "要导出的数据", Required: true},
			{Name: "pretty", Type: schema.TypeBoolean, Description: "格式化输出"},
		}),
		workingDir: workingDir,
	}
}

func (t *ExportToJSONTool) Execute(ctx context.Context, input map[string]any, toolCtx types.ToolContext) (types.ToolResult, error) {
	data, ok := input["data"]
	if !ok {
		return types.ToolResult{Error: "data is required", IsError: true}, nil
	}

	pretty := getBool(input, "pretty")

	var result []byte
	if pretty {
		result, _ = json.MarshalIndent(data, "", "  ")
	} else {
		result, _ = json.Marshal(data)
	}

	return types.ToolResult{
		Content: string(result),
	}, nil
}

// ExportToMarkdownTool 导出为 Markdown 工具
type ExportToMarkdownTool struct {
	BaseTool
	workingDir string
}

func NewExportToMarkdownTool(workingDir string) *ExportToMarkdownTool {
	return &ExportToMarkdownTool{
		BaseTool: NewBaseTool("export_to_markdown", GetToolDescription("export_to_markdown"), true, true, []schema.Field{
			{Name: "title", Type: schema.TypeString, Description: "标题", Required: true},
			{Name: "content", Type: schema.TypeString, Description: "内容", Required: true},
			{Name: "sections", Type: schema.TypeArray, Description: "章节列表"},
		}),
		workingDir: workingDir,
	}
}

func (t *ExportToMarkdownTool) Execute(ctx context.Context, input map[string]any, toolCtx types.ToolContext) (types.ToolResult, error) {
	title := getString(input, "title")
	content := getString(input, "content")

	if title == "" || content == "" {
		return types.ToolResult{Error: "title and content are required", IsError: true}, nil
	}

	sections, _ := input["sections"].([]any)

	// 构建 Markdown
	result := exportToMarkdown(title, content, sections)

	return types.ToolResult{
		Content: result,
	}, nil
}

// exportToMarkdown 导出为 Markdown
func exportToMarkdown(title string, content string, sections []any) string {
	var sb string

	sb += fmt.Sprintf("# %s\n\n", title)
	sb += content + "\n\n"

	for _, section := range sections {
		if sectionMap, ok := section.(map[string]any); ok {
			sectionTitle, _ := sectionMap["title"].(string)
			sectionContent, _ := sectionMap["content"].(string)
			if sectionTitle != "" {
				sb += fmt.Sprintf("## %s\n\n", sectionTitle)
			}
			if sectionContent != "" {
				sb += sectionContent + "\n\n"
			}
		}
	}

	return sb
}

// ExportToHTMLTool 导出为 HTML 工具
type ExportToHTMLTool struct {
	BaseTool
	workingDir string
}

func NewExportToHTMLTool(workingDir string) *ExportToHTMLTool {
	return &ExportToHTMLTool{
		BaseTool: NewBaseTool("export_to_html", GetToolDescription("export_to_html"), true, true, []schema.Field{
			{Name: "title", Type: schema.TypeString, Description: "标题", Required: true},
			{Name: "content", Type: schema.TypeString, Description: "内容", Required: true},
			{Name: "style", Type: schema.TypeString, Description: "样式"},
		}),
		workingDir: workingDir,
	}
}

func (t *ExportToHTMLTool) Execute(ctx context.Context, input map[string]any, toolCtx types.ToolContext) (types.ToolResult, error) {
	title := getString(input, "title")
	content := getString(input, "content")
	style := getString(input, "style")

	if title == "" || content == "" {
		return types.ToolResult{Error: "title and content are required", IsError: true}, nil
	}

	// 构建 HTML
	result := exportToHTML(title, content, style)

	return types.ToolResult{
		Content: result,
	}, nil
}

// exportToHTML 导出为 HTML
func exportToHTML(title string, content string, style string) string {
	var sb string

	sb += "<!DOCTYPE html>\n<html>\n<head>\n"
	sb += fmt.Sprintf("<title>%s</title>\n", title)
	if style != "" {
		sb += fmt.Sprintf("<style>%s</style>\n", style)
	}
	sb += "</head>\n<body>\n"
	sb += fmt.Sprintf("<h1>%s</h1>\n", title)
	sb += content
	sb += "\n</body>\n</html>"

	return sb
}
