package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/alaric-ai/alaric/internal/schema"
	"github.com/alaric-ai/alaric/internal/types"
)

// ============================================================================
// Lint 工具
// ============================================================================

// LintTool 运行 lint 工具
type LintTool struct {
	BaseTool
	workingDir string
}

func NewLintTool(workingDir string) *LintTool {
	return &LintTool{
		BaseTool: NewBaseTool("lint", GetToolDescription("lint"), false, false, []schema.Field{
			{Name: "file_path", Type: schema.TypeString, Description: "文件路径（可选，lint 整个项目）"},
			{Name: "language", Type: schema.TypeString, Description: "语言：go, typescript, python"},
			{Name: "linter", Type: schema.TypeString, Description: "Lint 工具：golangci-lint, eslint, pylint"},
		}),
		workingDir: workingDir,
	}
}

func (t *LintTool) Execute(ctx context.Context, input map[string]any, toolCtx types.ToolContext) (types.ToolResult, error) {
	filePath := getString(input, "file_path")
	language := getString(input, "language")
	linter := getString(input, "linter")

	// 自动检测语言
	if language == "" && filePath != "" {
		language = detectLanguage(filePath)
	}

	// 自动选择 linter
	if linter == "" {
		switch language {
		case "go":
			linter = "golangci-lint"
		case "typescript", "javascript":
			linter = "eslint"
		case "python":
			linter = "pylint"
		default:
			return types.ToolResult{Error: fmt.Sprintf("unsupported language: %s", language), IsError: true}, nil
		}
	}

	cmd, err := newLintCommand(ctx, t.workingDir, linter, filePath)
	if err != nil {
		return types.ToolResult{Error: err.Error(), IsError: true}, nil
	}
	out, err := cmd.CombinedOutput()
	content := redactCommandOutput(string(out))
	if err != nil {
		// lint 返回非零退出码表示发现问题
		return types.ToolResult{
			Content: content,
			IsError: false, // lint 错误不是工具错误
		}, nil
	}

	return types.ToolResult{
		Content: content,
	}, nil
}

func newLintCommand(ctx context.Context, workingDir, linter, filePath string) (*exec.Cmd, error) {
	dir, err := resolveCommandWorkingDir(workingDir)
	if err != nil {
		return nil, err
	}
	targetPath := filePath
	if filePath != "" {
		targetPath, err = resolveSafePath(workingDir, filePath)
		if err != nil {
			return nil, err
		}
	}

	var cmd *exec.Cmd
	switch linter {
	case "golangci-lint":
		if targetPath != "" {
			cmd = exec.CommandContext(ctx, "golangci-lint", "run", targetPath) // #nosec G204 -- linter executable is selected from a whitelist.
		} else {
			cmd = exec.CommandContext(ctx, "golangci-lint", "run", "./...") // #nosec G204 -- linter executable is selected from a whitelist.
		}
	case "eslint":
		if targetPath != "" {
			cmd = exec.CommandContext(ctx, "eslint", targetPath) // #nosec G204 -- linter executable is selected from a whitelist.
		} else {
			cmd = exec.CommandContext(ctx, "eslint", ".") // #nosec G204 -- linter executable is selected from a whitelist.
		}
	case "pylint":
		if targetPath != "" {
			cmd = exec.CommandContext(ctx, "pylint", targetPath) // #nosec G204 -- linter executable is selected from a whitelist.
		} else {
			cmd = exec.CommandContext(ctx, "pylint", ".") // #nosec G204 -- linter executable is selected from a whitelist.
		}
	default:
		return nil, fmt.Errorf("unsupported linter: %s", linter)
	}
	cmd.Dir = dir
	cmd.Env = nonInteractiveCommandEnv(os.Environ())
	cmd.WaitDelay = bashCommandWaitDelay
	return cmd, nil
}

// LintResult lint 结果
type LintResult struct {
	File     string `json:"file"`
	Line     int    `json:"line"`
	Column   int    `json:"column"`
	Severity string `json:"severity"` // error, warning, info
	Message  string `json:"message"`
	Rule     string `json:"rule"`
}

// ParseLintOutput 解析 lint 输出
func ParseLintOutput(output string, linter string) []LintResult {
	var results []LintResult

	lines := strings.Split(output, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		var result LintResult
		switch linter {
		case "golangci-lint":
			// 格式: file.go:line:col: message (rule)
			parts := strings.SplitN(line, ":", 4)
			if len(parts) >= 4 {
				result.File = parts[0]
				if _, err := fmt.Sscanf(parts[1], "%d", &result.Line); err != nil {
					result.Line = 0
				}
				if _, err := fmt.Sscanf(parts[2], "%d", &result.Column); err != nil {
					result.Column = 0
				}
				msg := parts[3]
				if idx := strings.Index(msg, "("); idx > 0 {
					result.Message = strings.TrimSpace(msg[:idx])
					result.Rule = strings.Trim(msg[idx:], "() ")
				} else {
					result.Message = strings.TrimSpace(msg)
				}
				result.Severity = "warning"
			}
		case "eslint":
			// 格式: file:line:col: severity message (rule)
			parts := strings.SplitN(line, ":", 4)
			if len(parts) >= 4 {
				result.File = parts[0]
				if _, err := fmt.Sscanf(parts[1], "%d", &result.Line); err != nil {
					result.Line = 0
				}
				if _, err := fmt.Sscanf(parts[2], "%d", &result.Column); err != nil {
					result.Column = 0
				}
				msg := parts[3]
				if strings.Contains(msg, "error") {
					result.Severity = "error"
				} else if strings.Contains(msg, "warning") {
					result.Severity = "warning"
				} else {
					result.Severity = "info"
				}
				if idx := strings.Index(msg, "("); idx > 0 {
					result.Message = strings.TrimSpace(msg[:idx])
					result.Rule = strings.Trim(msg[idx:], "() ")
				} else {
					result.Message = strings.TrimSpace(msg)
				}
			}
		case "pylint":
			// 格式: file.py:line:col: CODE: message
			parts := strings.SplitN(line, ":", 4)
			if len(parts) >= 4 {
				result.File = parts[0]
				if _, err := fmt.Sscanf(parts[1], "%d", &result.Line); err != nil {
					result.Line = 0
				}
				if _, err := fmt.Sscanf(parts[2], "%d", &result.Column); err != nil {
					result.Column = 0
				}
				msg := parts[3]
				if idx := strings.Index(msg, ":"); idx > 0 {
					result.Rule = strings.TrimSpace(msg[:idx])
					result.Message = strings.TrimSpace(msg[idx+1:])
				} else {
					result.Message = strings.TrimSpace(msg)
				}
				result.Severity = "warning"
			}
		}

		if result.File != "" {
			results = append(results, result)
		}
	}

	return results
}

// FormatLintResults 格式化 lint 结果
func FormatLintResults(results []LintResult) string {
	if len(results) == 0 {
		return "No issues found"
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("Found %d issues:\n\n", len(results)))

	for _, r := range results {
		sb.WriteString(fmt.Sprintf("%s:%d:%d: %s: %s", r.File, r.Line, r.Column, r.Severity, r.Message))
		if r.Rule != "" {
			sb.WriteString(fmt.Sprintf(" (%s)", r.Rule))
		}
		sb.WriteString("\n")
	}

	return sb.String()
}

// LintResultsToJSON 将 lint 结果转换为 JSON
func LintResultsToJSON(results []LintResult) string {
	data, _ := json.Marshal(results)
	return string(data)
}
