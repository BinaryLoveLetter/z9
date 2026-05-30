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
// 语法高亮工具
// ============================================================================

// SyntaxHighlightTool 语法高亮工具
type SyntaxHighlightTool struct {
	BaseTool
	workingDir string
}

func NewSyntaxHighlightTool(workingDir string) *SyntaxHighlightTool {
	return &SyntaxHighlightTool{
		BaseTool: NewBaseTool("syntax_highlight", GetToolDescription("syntax_highlight"), true, true, []schema.Field{
			{Name: "content", Type: schema.TypeString, Description: "代码内容", Required: true},
			{Name: "language", Type: schema.TypeString, Description: "编程语言", Required: true},
			{Name: "theme", Type: schema.TypeString, Description: "主题：light, dark"},
		}),
		workingDir: workingDir,
	}
}

func (t *SyntaxHighlightTool) Execute(ctx context.Context, input map[string]any, toolCtx types.ToolContext) (types.ToolResult, error) {
	content := getString(input, "content")
	language := getString(input, "language")
	theme := getString(input, "theme")

	if content == "" || language == "" {
		return types.ToolResult{Error: "content and language are required", IsError: true}, nil
	}

	if theme == "" {
		theme = "dark"
	}

	// 高亮代码
	result := highlightCode(content, language, theme)

	return types.ToolResult{
		Content: result,
	}, nil
}

// highlightCode 高亮代码
func highlightCode(content string, language string, theme string) string {
	// 简单的语法高亮
	lines := strings.Split(content, "\n")
	var result []string

	for _, line := range lines {
		highlighted := highlightLine(line, language)
		result = append(result, highlighted)
	}

	return strings.Join(result, "\n")
}

// highlightLine 高亮单行
func highlightLine(line string, language string) string {
	// 简单的关键字高亮
	keywords := getKeywords(language)
	for _, keyword := range keywords {
		if strings.Contains(line, keyword) {
			line = strings.ReplaceAll(line, keyword, fmt.Sprintf("\033[1;34m%s\033[0m", keyword))
		}
	}

	return line
}

// getKeywords 获取语言关键字
func getKeywords(language string) []string {
	switch language {
	case "go":
		return []string{"func", "var", "const", "type", "struct", "interface", "return", "if", "else", "for", "range", "switch", "case", "default", "package", "import"}
	case "javascript", "typescript":
		return []string{"function", "var", "let", "const", "return", "if", "else", "for", "while", "switch", "case", "default", "class", "extends", "import", "export"}
	case "python":
		return []string{"def", "class", "return", "if", "else", "elif", "for", "while", "import", "from", "as", "try", "except", "finally", "raise", "with"}
	default:
		return []string{}
	}
}

// SyntaxHighlightResult 高亮结果
type SyntaxHighlightResult struct {
	Content     string `json:"content"`
	Language    string `json:"language"`
	Theme       string `json:"theme"`
	LineCount   int    `json:"line_count"`
	Highlighted bool   `json:"highlighted"`
}

// FormatHighlightResult 格式化高亮结果
func FormatHighlightResult(result *SyntaxHighlightResult) string {
	var sb strings.Builder

	sb.WriteString(fmt.Sprintf("语法高亮结果:\n"))
	sb.WriteString(fmt.Sprintf("语言: %s\n", result.Language))
	sb.WriteString(fmt.Sprintf("主题: %s\n", result.Theme))
	sb.WriteString(fmt.Sprintf("行数: %d\n\n", result.LineCount))
	sb.WriteString(result.Content)

	return sb.String()
}

// HighlightResultToJSON 将高亮结果转换为 JSON
func HighlightResultToJSON(result *SyntaxHighlightResult) string {
	data, _ := json.MarshalIndent(result, "", "  ")
	return string(data)
}
