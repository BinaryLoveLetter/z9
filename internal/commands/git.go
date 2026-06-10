package commands

import (
	"bytes"
	"context"
	"os/exec"
	"strings"
)

// /review — 代码审查
// ============================================================================

type reviewHandler struct{}

func (h *reviewHandler) Handle(ctx context.Context, args []string, sessionCtx CommandContext) (CommandResult, error) {
	prompt := `你正在进行代码审查。请系统性地检查当前工作目录中的所有代码变更：

1. **潜在 Bug** — 逻辑错误、空指针、数组越界、竞态条件
2. **安全问题** — 注入漏洞、认证缺陷、敏感信息泄露
3. **性能问题** — 不必要的分配、N+1 查询、阻塞操作
4. **可维护性** — 命名规范、函数长度、重复代码
5. **项目规范** — 是否遵循项目的编码标准和设计模式

对每个文件，请按严重程度排序（Critical > High > Medium > Low）。
对于 Critical 和 High 问题，提供具体的修复建议和代码示例。`

	return CommandResult{
		Content: prompt,
		Action:  ActionContinue,
	}, nil
}

// ============================================================================
// /commit — 分析变更生成中文 commit message
// ============================================================================
// ============================================================================
// /commit — analyze diff and generate Chinese commit message
// ============================================================================

type commitHandler struct{}

func (h *commitHandler) Handle(ctx context.Context, args []string, sessionCtx CommandContext) (CommandResult, error) {
	diff := runGitCmd(sessionCtx.WorkingDir, "diff", "--staged", "--stat")
	diffDetail := runGitCmd(sessionCtx.WorkingDir, "diff", "--staged")
	status := runGitCmd(sessionCtx.WorkingDir, "status", "--short")

	if strings.TrimSpace(status) == "" {
		return CommandResult{
			Content: "No staged changes. Use git add to stage files first.",
			Action:  ActionContinue,
		}, nil
	}

	diffText := diff
	if len(diffDetail) > 0 && len(diffDetail) < 4000 {
		diffText += "\n\nDetail:\n" + diffDetail
	} else if len(diffDetail) >= 4000 {
		diffText += "\n\nDetail(truncated):\n" + diffDetail[:4000] + "..."
	}

	prompt := "Generate a Chinese commit message following Conventional Commits for these changes:\n\nStaged files:\n" + status + "\n\n" + diffText

	return CommandResult{
		Content:  prompt,
		Action:   ActionContinue,
		Metadata: map[string]any{"commit_generate": true},
	}, nil
}

// ============================================================================
// /pr — generate PR title and description
// ============================================================================

type prHandler struct{ svc *ServiceContext }

func (h *prHandler) Handle(ctx context.Context, args []string, sessionCtx CommandContext) (CommandResult, error) {
	branchLog := runGitCmd(sessionCtx.WorkingDir, "log", "main..HEAD", "--oneline", "-20")
	diffStat := runGitCmd(sessionCtx.WorkingDir, "diff", "main...HEAD", "--stat")
	branchName := strings.TrimSpace(runGitCmd(sessionCtx.WorkingDir, "branch", "--show-current"))

	if strings.TrimSpace(branchLog) == "" {
		branchLog = "(no commits yet)"
	}

	// Generate PR title & description via AI prompt
	prompt := "Generate a Pull Request title and description in Chinese for branch " + branchName + ":\n\nCommits:\n" + branchLog + "\n\nChanges:\n" + diffStat + "\n\nFormat:\n## Title\n...\n## Summary\n...\n## Test Plan\n- [ ] ..."

	return CommandResult{
		Content:  prompt,
		Action:   ActionContinue,
		Metadata: map[string]any{"pr_generate": true},
	}, nil
}

// runGitCmd runs a git command in the working directory, returns empty on error
func runGitCmd(workingDir string, args ...string) string {
	cmd := exec.Command("git", args...) // #nosec G204 -- fixed executable; args are selected by command helpers and passed without a shell.
	cmd.Dir = workingDir
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return ""
	}
	return stdout.String()
}
