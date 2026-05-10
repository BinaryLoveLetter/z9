package lsp

import (
	"fmt"
	"sort"
	"strings"
)

// ============================================================================
// DiagnosticsSummary — LSP 诊断信息摘要
// 用于注入到 LLM 的 system prompt 中
// ============================================================================

// DiagnosticSummary 诊断汇总
type DiagnosticSummary struct {
	FileCount    int               `json:"file_count"`
	ErrorCount   int               `json:"error_count"`
	WarningCount int               `json:"warning_count"`
	HintCount    int               `json:"hint_count"`
	Files        []FileDiagnostics `json:"files"`
}

// FileDiagnostics 单个文件的诊断
type FileDiagnostics struct {
	Path     string       `json:"path"`
	Errors   []Diagnostic `json:"errors"`
	Warnings []Diagnostic `json:"warnings"`
	Hints    []Diagnostic `json:"hints"`
}

// ============================================================================
// BuildDiagnosticsSummary — 构建诊断摘要
// ============================================================================

// BuildDiagnosticsSummary 构建诊断摘要
func (c *Client) BuildDiagnosticsSummary() *DiagnosticSummary {
	return BuildDiagnosticsSummary(c.GetAllDiagnostics())
}

func BuildDiagnosticsSummary(all map[string][]Diagnostic) *DiagnosticSummary {
	summary := &DiagnosticSummary{}

	for file, diags := range all {
		fd := FileDiagnostics{Path: file}
		for _, d := range diags {
			summary.FileCount++
			switch d.Severity {
			case 1:
				fd.Errors = append(fd.Errors, d)
				summary.ErrorCount++
			case 2:
				fd.Warnings = append(fd.Warnings, d)
				summary.WarningCount++
			case 3, 4:
				fd.Hints = append(fd.Hints, d)
				summary.HintCount++
			}
		}
		if len(fd.Errors) > 0 || len(fd.Warnings) > 0 {
			summary.Files = append(summary.Files, fd)
		}
	}
	return summary
}

// ============================================================================
// ToSystemPrompt — 生成可注入 system prompt 的诊断文本
// ============================================================================

// ToPromptInjection 生成 prompt 注入文本（不超过 2000 字符）
func (s *DiagnosticSummary) ToPromptInjection() string {
	if s.ErrorCount+s.WarningCount == 0 {
		return ""
	}

	var sb strings.Builder
	sb.WriteString("\n\n[LSP 诊断信息]\n")
	sb.WriteString(fmt.Sprintf("发现 %d 个错误, %d 个警告（共 %d 个文件）:\n\n",
		s.ErrorCount, s.WarningCount, len(s.Files)))

	for _, fd := range s.Files {
		if len(fd.Errors)+len(fd.Warnings) == 0 {
			continue
		}
		sb.WriteString(fmt.Sprintf("📄 %s:\n", fd.Path))
		for _, e := range fd.Errors {
			sb.WriteString(fmt.Sprintf("  ❌ L%d:%d — %s\n", e.Line+1, e.Column+1, e.Message))
		}
		for _, w := range fd.Warnings {
			sb.WriteString(fmt.Sprintf("  ⚠️ L%d:%d — %s\n", w.Line+1, w.Column+1, w.Message))
		}
		sb.WriteString("\n")

		// 限制 2000 字符
		if sb.Len() > 2000 {
			sb.WriteString("... [LSP 诊断信息已截断]\n")
			break
		}
	}

	return sb.String()
}

// ============================================================================
// IsFileOpen — 检查文件是否已打开
// ============================================================================

// IsFileOpen 检查文件是否已在 LSP 中打开
func (c *Client) IsFileOpen(path string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	_, ok := c.fileVersions[path]
	return ok
}

// OpenFiles 返回已打开的文件列表
func (c *Client) OpenFiles() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	files := make([]string, 0, len(c.fileVersions))
	for f := range c.fileVersions {
		files = append(files, f)
	}
	sort.Strings(files)
	return files
}
