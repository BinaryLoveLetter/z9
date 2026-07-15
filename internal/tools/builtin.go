package tools

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/alaric-ai/alaric/internal/patch"
	"github.com/alaric-ai/alaric/internal/permission"
	"github.com/alaric-ai/alaric/internal/schema"
	"github.com/alaric-ai/alaric/internal/types"
)

// ============================================================================
// BuiltinTools — 返回所有内置工具
// 参考: Claude Code getAllBaseTools() + Codex tool registry
// ============================================================================

// BuiltinTools 返回所有内置工具
func BuiltinTools(workingDir string) []Tool {
	return []Tool{
		// 核心文件操作
		NewReadTool(workingDir),
		NewWriteTool(workingDir),
		NewEditTool(workingDir),
		NewPatchTool(workingDir),
		NewSearchReplaceTool(workingDir),
		// 文件管理
		NewCreateDirectoryTool(workingDir),
		NewDeleteFileTool(workingDir),
		NewCopyFileTool(workingDir),
		NewMoveFileTool(workingDir),
		// 命令执行
		NewBashTool(workingDir),
		// 搜索工具
		NewGrepTool(workingDir),
		NewGlobTool(workingDir),
		NewLSTool(workingDir),
		// 代码分析
		NewAstTool(workingDir),
		NewDiffCompareTool(workingDir),
		NewDependencyAnalyzeTool(workingDir),
		// 代码质量
		NewFormatCodeTool(workingDir),
		NewLintCheckTool(workingDir),
		// 浏览器和桌面
		NewBrowserTool(),
		NewDesktopTool(),
		// Git 工具
		NewGitStatusTool(workingDir),
		NewGitDiffTool(workingDir),
		NewGitCommitTool(workingDir),
		NewGitLogTool(workingDir),
		NewGitBranchTool(workingDir),
		// 思考和任务管理
		NewThinkTool(),
		NewTodoTool(),
		// AI 辅助工具
		NewExplainTool(),
		NewSummarizeTool(),
		NewTestGenerateTool(),
		// 网络工具
		NewWebFetchTool(),
		NewWebSearchTool(),
		NewResearchReportSubmitTool(),
		// Agent 编排工具
		NewAgentSpawnTool(),
		NewAgentSendMessageTool(),
		NewAgentListTool(),
		NewAgentStatusTool(),
		NewAgentAbortTool(),
		// MCP 工具
		NewMCPListServersTool(),
		NewMCPListToolsTool(),
		NewMCPCallToolTool(),
		NewMCPListResourcesTool(),
		NewMCPReadResourceTool(),
		// 任务管理工具
		NewTaskCreateTool(),
		NewTaskGetTool(),
		NewTaskListTool(),
		NewTaskUpdateTool(),
		// Lint 工具
		NewLintTool(workingDir),
		// 智能代码编辑工具
		NewCodeCompleteTool(workingDir),
		NewCodeGenerateTool(workingDir),
		NewRefactorTool(workingDir),
		// 自动 Git 工作流工具
		NewGitAutoCommitTool(workingDir),
		NewGitAnalyzeChangeTool(workingDir),
		NewGitSmartPushTool(workingDir),
		NewGitSmartPullTool(workingDir),
		NewGitConflictResolverTool(workingDir),
		// 测试优化工具
		NewTestCoverageTool(workingDir),
		NewTestSmartGenerateTool(workingDir),
		NewTestRunTool(workingDir),
		NewTestReportTool(workingDir),
		NewTestQualityTool(workingDir),
		// 安全扫描工具
		NewSecretScanTool(workingDir),
		NewSQLInjectionTool(workingDir),
		NewXSSDetectionTool(workingDir),
		NewPathTraversalTool(workingDir),
		NewCommandInjectionTool(workingDir),
		// 依赖漏洞检测工具
		NewDependencyVulnTool(workingDir),
		// 安全报告和修复工具
		NewSecurityReportTool(workingDir),
		NewSecurityFixTool(workingDir),
		// 错误处理工具
		NewErrorHandlerTool(workingDir),
		NewErrorListTool(workingDir),
		NewErrorSearchTool(workingDir),
		// 工作流工具
		NewWorkflowRunTool(workingDir),
		NewWorkflowListTool(workingDir),
		NewWorkflowSearchTool(workingDir),
		NewWorkflowInfoTool(workingDir),
		// 工具推荐
		NewToolRecommendTool(workingDir),
		// 批量文件操作
		NewBatchRenameTool(workingDir),
		NewBatchReplaceTool(workingDir),
		NewBatchDeleteTool(workingDir),
		NewBatchCopyTool(workingDir),
		NewBatchMoveTool(workingDir),
		// 智能格式化
		NewFormatJSONTool(workingDir),
		NewFormatTableTool(workingDir),
		NewFormatCodeTool2(workingDir),
		NewFormatMarkdownTool(workingDir),
		// 语法高亮
		NewSyntaxHighlightTool(workingDir),
		// 结果过滤
		NewFilterOutputTool(workingDir),
		NewFilterJSONTool(workingDir),
		NewFilterLinesTool(workingDir),
		// 输出导出
		NewExportToFileTool(workingDir),
		NewExportToJSONTool(workingDir),
		NewExportToMarkdownTool(workingDir),
		NewExportToHTMLTool(workingDir),
		// 工具组合
		NewToolComboTool(workingDir),
	}
}

// ============================================================================
// ReadTool — 文件读取工具
// ============================================================================

type ReadTool struct {
	BaseTool
	workingDir string
}

func NewReadTool(workingDir string) *ReadTool {
	return &ReadTool{
		BaseTool:   NewBaseTool("read", GetToolDescription("read"), true, true, schema.ReadToolSchema),
		workingDir: workingDir,
	}
}

func (t *ReadTool) Execute(ctx context.Context, input map[string]any, toolCtx types.ToolContext) (types.ToolResult, error) {
	path := getString(input, "file_path")
	if path == "" {
		return types.ToolResult{Error: "file_path is required", IsError: true}, nil
	}

	fullPath, err := resolveSafePath(t.workingDir, path)
	if err != nil {
		return types.ToolResult{Error: redactCommandOutput(err.Error()), IsError: true}, nil
	}
	content, err := os.ReadFile(fullPath) // #nosec G304 -- fullPath is constrained by resolveSafePath.
	if err != nil {
		return types.ToolResult{Error: redactedToolMessage("读取文件失败: %v", err), IsError: true}, nil
	}

	result := string(content)
	offset := getInt(input, "offset")
	limit := getInt(input, "limit")

	if offset > 0 || limit > 0 {
		lines := strings.Split(result, "\n")
		if offset > 0 && offset <= len(lines) {
			lines = lines[offset-1:]
		}
		if limit > 0 && limit < len(lines) {
			lines = lines[:limit]
		}
		result = strings.Join(lines, "\n")
	}

	return types.ToolResult{
		Content:    result,
		ToolCallID: toolCtx.CallID,
	}, nil
}

// ============================================================================
// WriteTool — 文件写入工具
// ============================================================================

type WriteTool struct {
	BaseTool
	workingDir string
}

func NewWriteTool(workingDir string) *WriteTool {
	return &WriteTool{
		BaseTool:   NewBaseTool("write", GetToolDescription("write"), false, false, schema.WriteToolSchema),
		workingDir: workingDir,
	}
}

func (t *WriteTool) Execute(ctx context.Context, input map[string]any, toolCtx types.ToolContext) (types.ToolResult, error) {
	path := getString(input, "file_path")
	content := getString(input, "content")

	if result, denied := denySensitiveFileMutationTargets(path); denied {
		return result, nil
	}

	fullPath, err := resolveSafePath(t.workingDir, path)
	if err != nil {
		return types.ToolResult{Error: redactCommandOutput(err.Error()), IsError: true}, nil
	}

	if err := patch.AtomicWriteFile(fullPath, []byte(content)); err != nil {
		return types.ToolResult{Error: redactedToolMessage("写入文件失败: %v", err), IsError: true}, nil
	}

	return types.ToolResult{
		Content:    redactedToolMessage("文件已写入: %s (%d字节)", path, len(content)),
		ToolCallID: toolCtx.CallID,
	}, nil
}

func (t *WriteTool) CheckPermissions(input map[string]any, ctx types.ToolContext) types.PermissionDecision {
	path := getString(input, "file_path")

	if ctx.PermChecker != nil {
		return ctx.PermChecker.Check("write", path, ctx)
	}
	engine := permission.NewEngine(permissionMode(ctx))
	engine.AddRules(permission.DefaultDenyRules())
	return engine.Check("write", path, ctx)
}

// ============================================================================
// EditTool — 文件编辑工具（Git 风格 search/replace）
// ============================================================================

type EditTool struct {
	BaseTool
	workingDir string
}

func NewEditTool(workingDir string) *EditTool {
	return &EditTool{
		BaseTool:   NewBaseTool("edit", GetToolDescription("edit"), false, false, schema.EditToolSchema),
		workingDir: workingDir,
	}
}

func (t *EditTool) Execute(ctx context.Context, input map[string]any, toolCtx types.ToolContext) (types.ToolResult, error) {
	filePath := getString(input, "file_path")
	oldStr := getString(input, "old_string")
	newStr := getString(input, "new_string")
	replaceAll := getBool(input, "replace_all")

	if result, denied := denySensitiveFileMutationTargets(filePath); denied {
		return result, nil
	}

	fullPath, err := resolveSafePath(t.workingDir, filePath)
	if err != nil {
		return types.ToolResult{Error: redactCommandOutput(err.Error()), IsError: true}, nil
	}

	content, err := os.ReadFile(fullPath) // #nosec G304 -- fullPath is constrained by resolveSafePath.
	if err != nil {
		return types.ToolResult{Error: redactedToolMessage("读取文件失败: %v", err), IsError: true}, nil
	}

	text := string(content)
	count := strings.Count(text, oldStr)
	if count == 0 {
		return types.ToolResult{
			Error:   fmt.Sprintf("未找到要替换的文本 %s", redactedRuntimeValueSummary(oldStr)),
			IsError: true,
		}, nil
	}

	var newText string
	if replaceAll {
		newText = strings.ReplaceAll(text, oldStr, newStr)
	} else {
		newText = strings.Replace(text, oldStr, newStr, 1)
	}

	if err := patch.AtomicWriteFile(fullPath, []byte(newText)); err != nil {
		return types.ToolResult{Error: redactedToolMessage("写入文件失败: %v", err), IsError: true}, nil
	}

	return types.ToolResult{
		Content:    redactedToolMessage("文件已编辑: %s (%d处替换)", filePath, min(count, 1)),
		ToolCallID: toolCtx.CallID,
	}, nil
}

func (t *EditTool) CheckPermissions(input map[string]any, ctx types.ToolContext) types.PermissionDecision {
	path := getString(input, "file_path")

	if ctx.PermChecker != nil {
		return ctx.PermChecker.Check("edit", path, ctx)
	}
	engine := permission.NewEngine(permissionMode(ctx))
	engine.AddRules(permission.DefaultDenyRules())
	return engine.Check("edit", path, ctx)
}

// ============================================================================
// PatchTool — Codex 风格精确 patch 工具
// ============================================================================

type PatchTool struct {
	BaseTool
	workingDir string
}

func NewPatchTool(workingDir string) *PatchTool {
	return &PatchTool{
		BaseTool:   NewBaseTool("patch", GetToolDescription("patch"), false, false, schema.PatchToolSchema),
		workingDir: workingDir,
	}
}

func (t *PatchTool) Execute(ctx context.Context, input map[string]any, toolCtx types.ToolContext) (types.ToolResult, error) {
	filePath := getString(input, "file_path")
	changeContext := getString(input, "change_context")
	newLines := getStringArray(input, "new_lines")
	oldLines := getStringArray(input, "old_lines")

	hunks := []patch.Hunk{{
		Type:          patch.HunkUpdateFile,
		File:          filePath,
		ChangeContext: changeContext,
		OldLines:      oldLines,
		NewLines:      newLines,
	}}

	if result, denied := denySensitiveFileMutationTargets(filePath); denied {
		return result, nil
	}

	fullPath, err := resolveSafePath(t.workingDir, filePath)
	if err != nil {
		return types.ToolResult{Error: redactCommandOutput(err.Error()), IsError: true}, nil
	}

	if err := patch.ApplyToFile(fullPath, &patch.Patch{Hunks: hunks}); err != nil {
		return types.ToolResult{Error: redactedToolMessage("patch 应用失败: %v", err), IsError: true}, nil
	}

	return types.ToolResult{
		Content:    redactedToolMessage("Patch 已应用: %s (%d行 → %d行)", filePath, len(oldLines), len(newLines)),
		ToolCallID: toolCtx.CallID,
	}, nil
}

func (t *PatchTool) CheckPermissions(input map[string]any, ctx types.ToolContext) types.PermissionDecision {
	path := getString(input, "file_path")

	if ctx.PermChecker != nil {
		return ctx.PermChecker.Check("patch", path, ctx)
	}
	engine := permission.NewEngine(permissionMode(ctx))
	engine.AddRules(permission.DefaultDenyRules())
	return engine.Check("patch", path, ctx)
}

// ============================================================================
// BashTool — Shell 命令执行工具
// ============================================================================

type BashTool struct {
	BaseTool
	workingDir string
}

const bashCommandWaitDelay = 2 * time.Second

func NewBashTool(workingDir string) *BashTool {
	return &BashTool{
		BaseTool:   NewBaseTool("bash", GetToolDescription("bash"), false, false, schema.BashToolSchema),
		workingDir: workingDir,
	}
}

func (t *BashTool) Execute(ctx context.Context, input map[string]any, toolCtx types.ToolContext) (types.ToolResult, error) {
	command := getString(input, "command")
	timeout := getInt(input, "timeout")
	if timeout <= 0 {
		timeout = 30000 // 默认 30 秒
	}

	cmdCtx, cancel := context.WithTimeout(ctx, commandDuration(timeout))
	defer cancel()

	cmd, err := newBashCommand(cmdCtx, t.workingDir, command)
	if err != nil {
		return types.ToolResult{Error: err.Error(), IsError: true}, nil
	}
	if toolCtx.Runtime != nil {
		wrapped, err := toolCtx.Runtime.PrepareCommand(cmdCtx, cmd)
		if err != nil {
			return types.ToolResult{Error: redactedToolMessage("沙箱拒绝命令: %v", err), IsError: true}, nil
		}
		cmd = wrapped
		defer toolCtx.Runtime.CleanupCommand(cmd)
	}

	output, err := cmd.CombinedOutput()

	result := redactCommandOutput(string(output))
	if len(result) > 100000 {
		result = result[:100000] + "\n... [输出已截断]"
	}

	if err != nil {
		exitCode := 1
		if exitError, ok := err.(*exec.ExitError); ok {
			exitCode = exitError.ExitCode()
		}
		return types.ToolResult{
			Content:    result + fmt.Sprintf("\n退出码: %d", exitCode),
			IsError:    true,
			ToolCallID: toolCtx.CallID,
		}, nil
	}

	return types.ToolResult{
		Content:    result,
		ToolCallID: toolCtx.CallID,
	}, nil
}

func (t *BashTool) CheckPermissions(input map[string]any, ctx types.ToolContext) types.PermissionDecision {
	command := getString(input, "command")

	if ctx.PermChecker != nil {
		return ctx.PermChecker.Check("bash", command, ctx)
	}
	engine := permission.NewEngine(permissionMode(ctx))
	engine.AddRules(permission.DefaultDenyRules())
	engine.AddRules(permission.SafeGitRules())
	engine.AddRules(permission.SafeNpmRules())
	engine.AddRules(permission.SafeBuildRules())
	return engine.Check("bash", command, ctx)
}

func newBashCommand(ctx context.Context, workingDir, command string) (*exec.Cmd, error) {
	dir, err := resolveCommandWorkingDir(workingDir)
	if err != nil {
		return nil, err
	}

	var cmd *exec.Cmd
	if isWindows() {
		cmd = exec.CommandContext(ctx, "cmd.exe", "/C", command) // #nosec G204 -- explicit local shell tool; permission/runtime checks gate execution.
	} else {
		cmd = exec.CommandContext(ctx, "sh", "-c", command) // #nosec G204 -- explicit local shell tool; permission/runtime checks gate execution.
	}
	cmd.Dir = dir
	cmd.Env = nonInteractiveCommandEnv(os.Environ())
	cmd.WaitDelay = bashCommandWaitDelay
	return cmd, nil
}

func resolveCommandWorkingDir(workingDir string) (string, error) {
	if strings.TrimSpace(workingDir) == "" {
		return "", fmt.Errorf("命令工作目录不可用: empty working directory")
	}
	dir, err := filepath.Abs(workingDir)
	if err != nil {
		return "", fmt.Errorf("命令工作目录不可用: %w", err)
	}
	info, err := os.Stat(dir)
	if err != nil {
		return "", fmt.Errorf("命令工作目录不可用: %w", err)
	}
	if !info.IsDir() {
		return "", fmt.Errorf("命令工作目录不可用: not a directory: %s", workingDir)
	}
	return dir, nil
}

func nonInteractiveCommandEnv(base []string) []string {
	env := append([]string(nil), base...)
	for key, value := range map[string]string{
		"GIT_TERMINAL_PROMPT": "0",
		"GIT_OPTIONAL_LOCKS":  "0",
		"GIT_PAGER":           "cat",
		"PAGER":               "cat",
		"TERM":                "dumb",
		"NO_COLOR":            "1",
	} {
		env = upsertEnv(env, key, value)
	}
	return env
}

func upsertEnv(env []string, key, value string) []string {
	prefix := strings.ToUpper(key) + "="
	item := key + "=" + value
	for i, existing := range env {
		if strings.HasPrefix(strings.ToUpper(existing), prefix) {
			env[i] = item
			return env
		}
	}
	return append(env, item)
}

var commandOutputSecretPatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?i)bearer\s+[a-z0-9._~+/=-]+`),
	regexp.MustCompile(`(?i)(api[_-]?key|token|password|secret)\s*[:=]\s*[^\s;&|]+`),
	regexp.MustCompile(`sk-[A-Za-z0-9_-]{10,}`),
	regexp.MustCompile(`github_pat_[A-Za-z0-9_]+`),
	regexp.MustCompile(`ya29\.[A-Za-z0-9_-]+`),
	regexp.MustCompile(`xox[baprs]-[A-Za-z0-9-]+`),
}

func redactCommandOutput(output string) string {
	safe := output
	for _, pattern := range commandOutputSecretPatterns {
		safe = pattern.ReplaceAllStringFunc(safe, redactCommandOutputMatch)
	}
	return safe
}

func redactedToolMessage(format string, args ...any) string {
	return redactCommandOutput(fmt.Sprintf(format, args...))
}

func redactCommandOutputMatch(match string) string {
	lower := strings.ToLower(match)
	separatorIndex := -1
	separator := ""
	for _, sep := range []string{":", "="} {
		if idx := strings.Index(match, sep); idx > 0 {
			if separatorIndex == -1 || idx < separatorIndex {
				separatorIndex = idx
				separator = sep
			}
		}
	}
	if separatorIndex > 0 {
		return strings.TrimSpace(match[:separatorIndex]) + separator + "<redacted>"
	}
	if strings.HasPrefix(lower, "bearer ") {
		return "Bearer <redacted>"
	}
	return "<redacted>"
}

// ============================================================================
// GrepTool — 内容搜索工具
// ============================================================================

type GrepTool struct {
	BaseTool
	workingDir string
}

func NewGrepTool(workingDir string) *GrepTool {
	return &GrepTool{
		BaseTool:   NewBaseTool("grep", GetToolDescription("grep"), true, true, schema.GrepToolSchema),
		workingDir: workingDir,
	}
}

func (t *GrepTool) Execute(ctx context.Context, input map[string]any, toolCtx types.ToolContext) (types.ToolResult, error) {
	pattern := getString(input, "pattern")
	searchPath := getString(input, "path")
	if searchPath == "" {
		searchPath = t.workingDir
	} else {
		var err error
		searchPath, err = resolveSafePath(t.workingDir, searchPath)
		if err != nil {
			return types.ToolResult{Error: redactCommandOutput(err.Error()), IsError: true}, nil
		}
	}
	fileGlob := getString(input, "glob")

	args := []string{"-n", "--color=never", "--heading"}
	if fileGlob != "" {
		args = append(args, "-g", fileGlob)
	}
	args = append(args, pattern, searchPath)

	cmd, err := newGrepCommand(ctx, t.workingDir, args...)
	if err != nil {
		return types.ToolResult{Error: redactCommandOutput(err.Error()), IsError: true}, nil
	}
	output, err := cmd.CombinedOutput()

	result := redactCommandOutput(string(output))
	if len(result) > 50000 {
		result = result[:50000] + "\n... [结果已截断]"
	}
	if err != nil && result == "" {
		return types.ToolResult{Content: "未找到匹配结果", ToolCallID: toolCtx.CallID}, nil
	}

	return types.ToolResult{Content: result, ToolCallID: toolCtx.CallID}, nil
}

func newGrepCommand(ctx context.Context, workingDir string, args ...string) (*exec.Cmd, error) {
	dir, err := resolveCommandWorkingDir(workingDir)
	if err != nil {
		return nil, err
	}
	cmd := exec.CommandContext(ctx, "rg", args...) // #nosec G204 -- fixed search executable; args are tool-controlled after safe path resolution.
	cmd.Dir = dir
	cmd.Env = nonInteractiveCommandEnv(os.Environ())
	cmd.WaitDelay = bashCommandWaitDelay
	return cmd, nil
}

// ============================================================================
// GlobTool — 文件搜索工具
// ============================================================================

type GlobTool struct {
	BaseTool
	workingDir string
}

func NewGlobTool(workingDir string) *GlobTool {
	return &GlobTool{
		BaseTool:   NewBaseTool("glob", GetToolDescription("glob"), true, true, schema.GlobToolSchema),
		workingDir: workingDir,
	}
}

func (t *GlobTool) Execute(ctx context.Context, input map[string]any, toolCtx types.ToolContext) (types.ToolResult, error) {
	pattern := getString(input, "pattern")
	searchPath := getString(input, "path")
	if searchPath == "" {
		searchPath = t.workingDir
	} else {
		var err error
		searchPath, err = resolveSafePath(t.workingDir, searchPath)
		if err != nil {
			return types.ToolResult{Error: redactCommandOutput(err.Error()), IsError: true}, nil
		}
	}

	matches, err := filepath.Glob(filepath.Join(searchPath, pattern))
	if err != nil {
		return types.ToolResult{Error: redactedToolMessage("glob 错误: %v", err), IsError: true}, nil
	}

	if len(matches) == 0 {
		return types.ToolResult{Content: "未找到匹配文件", ToolCallID: toolCtx.CallID}, nil
	}

	var sb strings.Builder
	for _, m := range matches {
		rel, _ := filepath.Rel(t.workingDir, m)
		if rel == "" {
			rel = m
		}
		sb.WriteString(redactCommandOutput(rel) + "\n")
	}
	result := sb.String()
	if len(result) > 50000 {
		result = result[:50000] + "\n... [结果已截断]"
	}

	return types.ToolResult{
		Content:    fmt.Sprintf("找到 %d 个文件:\n%s", len(matches), result),
		ToolCallID: toolCtx.CallID,
	}, nil
}

// ============================================================================
// LSTool — 目录列表工具
// ============================================================================

type LSTool struct {
	BaseTool
	workingDir string
}

func NewLSTool(workingDir string) *LSTool {
	return &LSTool{
		BaseTool: NewBaseTool("ls", GetToolDescription("ls"), true, true, []schema.Field{
			{Name: "path", Type: schema.TypeString, Description: "目录路径"},
		}),
		workingDir: workingDir,
	}
}

func (t *LSTool) Execute(ctx context.Context, input map[string]any, toolCtx types.ToolContext) (types.ToolResult, error) {
	path := getString(input, "path")
	if path == "" {
		path = t.workingDir
	} else {
		var err error
		path, err = resolveSafePath(t.workingDir, path)
		if err != nil {
			return types.ToolResult{Error: redactCommandOutput(err.Error()), IsError: true}, nil
		}
	}

	entries, err := os.ReadDir(path)
	if err != nil {
		return types.ToolResult{Error: redactedToolMessage("读取目录失败: %v", err), IsError: true}, nil
	}

	var sb strings.Builder
	for _, entry := range entries {
		var prefix string
		if entry.IsDir() {
			prefix = "📁"
		} else {
			prefix = "📄"
		}
		info, _ := entry.Info()
		size := ""
		if info != nil && !entry.IsDir() {
			size = fmt.Sprintf(" (%s)", formatSize(info.Size()))
		}
		fmt.Fprintf(&sb, "%s %s%s\n", prefix, redactCommandOutput(entry.Name()), size)
	}

	return types.ToolResult{
		Content:    sb.String(),
		ToolCallID: toolCtx.CallID,
	}, nil
}

// ============================================================================
// 辅助函数
// ============================================================================

func resolveSafePath(workingDir, path string) (string, error) {
	if strings.TrimSpace(path) == "" {
		return "", fmt.Errorf("path is required")
	}
	// 防止 null byte 注入
	if strings.ContainsRune(path, 0) {
		return "", fmt.Errorf("path contains null byte")
	}

	base, err := filepath.Abs(workingDir)
	if err != nil {
		return "", fmt.Errorf("解析工作目录失败: %w", err)
	}

	var full string
	if filepath.IsAbs(path) {
		full = path
	} else {
		full = filepath.Join(base, path)
	}

	full, err = filepath.Abs(full)
	if err != nil {
		return "", fmt.Errorf("解析路径失败: %w", err)
	}

	rel, err := filepath.Rel(base, full)
	if err != nil {
		return "", fmt.Errorf("解析相对路径失败: %w", err)
	}
	if rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) || filepath.IsAbs(rel) {
		return "", fmt.Errorf("拒绝访问工作目录外路径: %s", path)
	}
	if err := ensureNoSymlinkEscape(base, full, path); err != nil {
		return "", err
	}

	return full, nil
}

func ensureNoSymlinkEscape(base, full, originalPath string) error {
	baseReal, err := filepath.EvalSymlinks(base)
	if err != nil {
		return fmt.Errorf("解析工作目录符号链接失败: %w", err)
	}
	baseReal, err = filepath.Abs(baseReal)
	if err != nil {
		return fmt.Errorf("解析工作目录失败: %w", err)
	}

	rel, err := filepath.Rel(base, full)
	if err != nil {
		return fmt.Errorf("解析相对路径失败: %w", err)
	}
	current := base
	for _, part := range strings.Split(rel, string(filepath.Separator)) {
		if part == "" || part == "." {
			continue
		}
		current = filepath.Join(current, part)
		info, err := os.Lstat(current)
		if err != nil {
			if os.IsNotExist(err) {
				return nil
			}
			return fmt.Errorf("检查路径失败: %w", err)
		}
		if info.Mode()&os.ModeSymlink == 0 {
			continue
		}
		resolved, err := filepath.EvalSymlinks(current)
		if err != nil {
			return fmt.Errorf("解析符号链接失败: %w", err)
		}
		resolved, err = filepath.Abs(resolved)
		if err != nil {
			return fmt.Errorf("解析符号链接失败: %w", err)
		}
		if !pathInsideBase(baseReal, resolved) {
			return fmt.Errorf("拒绝访问工作目录外路径: %s", originalPath)
		}
		current = resolved
	}
	return nil
}

func pathInsideBase(base, target string) bool {
	rel, err := filepath.Rel(base, target)
	if err != nil {
		return false
	}
	return rel == "." || (rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) && !filepath.IsAbs(rel))
}

func permissionMode(ctx types.ToolContext) types.PermissionMode {
	if ctx.Permissions == nil || ctx.Permissions.Mode == "" {
		return types.ModeDefault
	}
	return ctx.Permissions.Mode
}

func getString(input map[string]any, key string) string {
	if v, ok := input[key]; ok {
		return fmt.Sprintf("%v", v)
	}
	return ""
}

func getInt(input map[string]any, key string) int {
	if v, ok := input[key]; ok {
		switch val := v.(type) {
		case float64:
			return int(val)
		case int:
			return val
		case string:
			// 语义化数字
			var i int
			if _, err := fmt.Sscanf(val, "%d", &i); err != nil {
				return 0
			}
			return i
		}
	}
	return 0
}

func getBool(input map[string]any, key string) bool {
	if v, ok := input[key]; ok {
		switch val := v.(type) {
		case bool:
			return val
		case string:
			return strings.ToLower(val) == "true"
		}
	}
	return false
}

func getStringArray(input map[string]any, key string) []string {
	if v, ok := input[key]; ok {
		if arr, ok := v.([]string); ok {
			result := make([]string, len(arr))
			copy(result, arr)
			return result
		}
		if arr, ok := v.([]any); ok {
			result := make([]string, len(arr))
			for i, item := range arr {
				result[i] = fmt.Sprintf("%v", item)
			}
			return result
		}
	}
	return nil
}

func truncateStr(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}

func commandDuration(ms int) time.Duration {
	return time.Duration(ms) * time.Millisecond
}

func isWindows() bool {
	return os.PathSeparator == '\\'
}

func formatSize(size int64) string {
	const unit = 1024
	if size < unit {
		return fmt.Sprintf("%d B", size)
	}
	div, exp := int64(unit), 0
	for n := size / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(size)/float64(div), "KMGTPE"[exp])
}
