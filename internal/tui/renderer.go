package tui

import (
	"strings"

	"github.com/charmbracelet/glamour"
	"github.com/charmbracelet/lipgloss"
)

var mdRenderer *glamour.TermRenderer

func init() {
	r, err := glamour.NewTermRenderer(
		glamour.WithAutoStyle(),
		glamour.WithWordWrap(100),
	)
	if err != nil {
		r, _ = glamour.NewTermRenderer(
			glamour.WithStandardStyle("dark"),
		)
	}
	mdRenderer = r
}

// RenderMarkdown 将 Markdown 文本渲染为 ANSI 终端字符串
func RenderMarkdown(content string, width int) string {
	if mdRenderer == nil || content == "" {
		return content
	}
	rendered, err := mdRenderer.Render(content)
	if err != nil {
		return content
	}
	return rendered
}

// RenderStreamingMarkdown 流式 Markdown（轻量版，参考 claude-code StreamingMarkdown 稳定前缀策略）
// 只对内容包含完整 ``` 代码块的进行 glamour 渲染，否则原样返回避免抖动
func RenderStreamingMarkdown(content string, width int) string {
	if strings.Count(content, "```")%2 == 0 && strings.Count(content, "```") > 0 {
		return RenderMarkdown(content, width)
	}
	return content
}

// Extra styles beyond theme.go
var (
	SpinnerStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("213"))

	ToolCallStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("117"))

	ToolResultStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("243"))
)

// TruncateWithEllipsis 截断文本到指定宽度
func TruncateWithEllipsis(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	if maxLen <= 3 {
		return s[:maxLen]
	}
	return s[:maxLen-3] + "..."
}

// StripANSI 去除 ANSI 转义序列
func StripANSI(s string) string {
	var result strings.Builder
	inEscape := false
	for _, r := range s {
		if r == '\x1b' {
			inEscape = true
			continue
		}
		if inEscape {
			if r >= 'A' && r <= 'Z' || r >= 'a' && r <= 'z' {
				inEscape = false
			}
			continue
		}
		result.WriteRune(r)
	}
	return result.String()
}
