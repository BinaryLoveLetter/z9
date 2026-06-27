package tools

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alaric-ai/alaric/internal/permission"
	"github.com/alaric-ai/alaric/internal/types"
)

func TestResolveSafePath_RejectsEscape(t *testing.T) {
	root := t.TempDir()
	if _, err := resolveSafePath(root, "../outside.txt"); err == nil {
		t.Fatal("应拒绝工作目录外路径")
	}
}

func TestResolveSafePath_AllowsInsideRoot(t *testing.T) {
	root := t.TempDir()
	full, err := resolveSafePath(root, "sub/file.txt")
	if err != nil {
		t.Fatalf("应允许工作目录内路径: %v", err)
	}
	if full == "" {
		t.Fatal("解析后的路径不能为空")
	}
}

func TestResolveSafePath_RejectsSymlinkEscape(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	linkPath := filepath.Join(root, "outside-link")
	if err := os.Symlink(outside, linkPath); err != nil {
		t.Skipf("当前环境不支持创建符号链接: %v", err)
	}

	if _, err := resolveSafePath(root, filepath.Join("outside-link", "leak.txt")); err == nil {
		t.Fatal("应拒绝通过符号链接访问工作目录外路径")
	}
}

func TestBashPermissions_AllowGoTest(t *testing.T) {
	tool := NewBashTool(t.TempDir())
	decision := tool.CheckPermissions(map[string]any{"command": "go test ./..."}, types.ToolContext{})
	if decision.Behavior != "allow" {
		t.Fatalf("go test 应允许，得到 %s", decision.Behavior)
	}
}

func TestBashPermissions_DenyDangerousBashCommands(t *testing.T) {
	tool := NewBashTool(t.TempDir())
	cases := []string{
		"git push origin main",
		"git status; rm -rf /",
		`powershell -Command "Remove-Item -Recurse -Force ."`,
	}

	for _, command := range cases {
		decision := tool.CheckPermissions(map[string]any{"command": command}, types.ToolContext{})
		if decision.Behavior != "deny" {
			t.Fatalf("%q 应被 bash 权限拒绝，得到 %s", command, decision.Behavior)
		}
	}
}

func TestBashTool_PreparesNonInteractiveCommand(t *testing.T) {
	root := t.TempDir()
	tool := NewBashTool(root)
	runtime := &recordingRuntime{prepareErr: errors.New("stop before exec")}

	result, err := tool.Execute(context.Background(), map[string]any{
		"command": "git status",
	}, types.ToolContext{Runtime: runtime})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.IsError || !strings.Contains(result.Error, "沙箱拒绝命令") {
		t.Fatalf("expected runtime rejection after command preparation, got %#v", result)
	}
	if runtime.lastCommand == nil {
		t.Fatal("runtime did not receive prepared command")
	}
	if runtime.lastCommand.Dir == "" || !filepath.IsAbs(runtime.lastCommand.Dir) {
		t.Fatalf("command dir should be absolute, got %q", runtime.lastCommand.Dir)
	}
	if runtime.lastCommand.Dir != root {
		t.Fatalf("unexpected command dir: got %q want %q", runtime.lastCommand.Dir, root)
	}
	if runtime.lastCommand.WaitDelay != bashCommandWaitDelay {
		t.Fatalf("unexpected WaitDelay: got %v want %v", runtime.lastCommand.WaitDelay, bashCommandWaitDelay)
	}

	env := envMap(runtime.lastCommand.Env)
	for key, want := range map[string]string{
		"GIT_TERMINAL_PROMPT": "0",
		"GIT_OPTIONAL_LOCKS":  "0",
		"GIT_PAGER":           "cat",
		"PAGER":               "cat",
		"TERM":                "dumb",
		"NO_COLOR":            "1",
	} {
		if got := env[key]; got != want {
			t.Fatalf("expected env %s=%s, got %q", key, want, got)
		}
	}
}

func TestBashTool_RedactsPrepareCommandError(t *testing.T) {
	tool := NewBashTool(t.TempDir())
	runtime := &recordingRuntime{prepareErr: errors.New("sandbox token=demo-value")}

	result, err := tool.Execute(context.Background(), map[string]any{
		"command": "git status",
	}, types.ToolContext{Runtime: runtime})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.IsError {
		t.Fatalf("expected runtime rejection, got %#v", result)
	}
	if strings.Contains(result.Error, "demo-value") {
		t.Fatalf("runtime prepare error leaked sensitive value: %q", result.Error)
	}
	if !strings.Contains(result.Error, "token=<redacted>") {
		t.Fatalf("runtime prepare error should include redacted marker, got %q", result.Error)
	}
}

func TestBashTool_DeniesMissingWorkingDir(t *testing.T) {
	tool := NewBashTool(filepath.Join(t.TempDir(), "missing"))

	result, err := tool.Execute(context.Background(), map[string]any{
		"command": "go version",
	}, types.ToolContext{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.IsError || !strings.Contains(result.Error, "命令工作目录不可用") {
		t.Fatalf("expected missing working dir error, got %#v", result)
	}
}

func TestBashTool_RedactsSensitiveOutput(t *testing.T) {
	tool := NewBashTool(t.TempDir())

	result, err := tool.Execute(context.Background(), map[string]any{
		"command": "echo token=demo-value",
	}, types.ToolContext{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.IsError {
		t.Fatalf("expected command to succeed, got %#v", result)
	}
	if strings.Contains(result.Content, "demo-value") {
		t.Fatalf("command output leaked token value: %q", result.Content)
	}
	if !strings.Contains(result.Content, "token=<redacted>") {
		t.Fatalf("command output was not redacted: %q", result.Content)
	}
}

func TestRedactCommandOutputPrefersEarliestSecretSeparator(t *testing.T) {
	result := redactCommandOutput("../token=demo-value.txt: 拒绝访问工作目录外路径")
	if strings.Contains(result, "demo-value") {
		t.Fatalf("redaction leaked token value when ':' follows a token assignment: %q", result)
	}
	if !strings.Contains(result, "token=<redacted>") {
		t.Fatalf("redaction should preserve the token key and redact the value, got %q", result)
	}
}

func TestWritePermissions_DenyEnvFiles(t *testing.T) {
	tool := NewWriteTool(t.TempDir())
	decision := tool.CheckPermissions(map[string]any{"file_path": ".env"}, types.ToolContext{
		Permissions: &types.PermissionContext{Mode: types.ModeDefault},
	})
	if decision.Behavior != "deny" {
		t.Fatalf(".env 应被拒绝，得到 %s", decision.Behavior)
	}
}

func TestPermissionModeAcceptEdits_AllowsEdits(t *testing.T) {
	engine := permission.NewEngine(types.ModeAcceptEdits)
	engine.AddRules(permission.DefaultDenyRules())
	decision := engine.Check("write", "src/main.go", types.ToolContext{})
	if decision.Behavior != "allow" {
		t.Fatalf("accept_edits 应允许写入工具，得到 %s", decision.Behavior)
	}
}

func TestBaseToolAcceptEditsDoesNotAllowUnknownSideEffects(t *testing.T) {
	tool := NewBaseTool("side_effect_tool", "side effect", false, false, nil)
	decision := tool.CheckPermissions(nil, types.ToolContext{
		Permissions: &types.PermissionContext{Mode: types.ModeAcceptEdits},
	})
	if decision.Behavior != "ask" {
		t.Fatalf("accept_edits 不应默认放行未知副作用工具，得到 %#v", decision)
	}
}

func TestBaseToolPlanAndDontAskDenyUnknownSideEffects(t *testing.T) {
	tool := NewBaseTool("side_effect_tool", "side effect", false, false, nil)

	plan := tool.CheckPermissions(nil, types.ToolContext{
		Permissions: &types.PermissionContext{Mode: types.ModePlan},
	})
	if plan.Behavior != "deny" {
		t.Fatalf("plan 模式不应允许未知副作用工具确认执行，得到 %#v", plan)
	}

	dontAsk := tool.CheckPermissions(nil, types.ToolContext{
		Permissions: &types.PermissionContext{Mode: types.ModeDontAsk},
	})
	if dontAsk.Behavior != "deny" {
		t.Fatalf("dont_ask 模式不应允许未知副作用工具确认执行，得到 %#v", dontAsk)
	}
}

func TestNewGrepCommandUsesNonInteractiveEnvironment(t *testing.T) {
	root := t.TempDir()
	cmd, err := newGrepCommand(context.Background(), root, "-n", "--color=never", "needle", root)
	if err != nil {
		t.Fatalf("newGrepCommand returned error: %v", err)
	}
	if cmd.Dir == "" {
		t.Fatal("expected grep command to bind a working directory")
	}
	if cmd.WaitDelay != bashCommandWaitDelay {
		t.Fatalf("expected WaitDelay %s, got %s", bashCommandWaitDelay, cmd.WaitDelay)
	}
	if len(cmd.Args) < 4 || cmd.Args[0] != "rg" || cmd.Args[1] != "-n" || cmd.Args[2] != "--color=never" || cmd.Args[3] != "needle" {
		t.Fatalf("unexpected grep command args: %#v", cmd.Args)
	}

	env := strings.Join(cmd.Env, "\n")
	for _, want := range []string{
		"GIT_TERMINAL_PROMPT=0",
		"GIT_OPTIONAL_LOCKS=0",
		"GIT_PAGER=cat",
		"PAGER=cat",
		"TERM=dumb",
		"NO_COLOR=1",
	} {
		if !strings.Contains(env, want) {
			t.Fatalf("expected grep env to contain %q, got %q", want, env)
		}
	}
}

// ============================================================================
// ReadTool Execute Tests
// ============================================================================

func TestReadTool_Execute(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "test.txt"), []byte("hello world"), 0644)
	tool := NewReadTool(dir)
	ctx := context.Background()

	result, err := tool.Execute(ctx, map[string]any{"file_path": "test.txt"}, types.ToolContext{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.IsError {
		t.Fatalf("unexpected error: %s", result.Error)
	}
	if result.Content != "hello world" {
		t.Errorf("expected 'hello world', got %q", result.Content)
	}
}

func TestReadTool_MissingPath(t *testing.T) {
	tool := NewReadTool(t.TempDir())
	result, err := tool.Execute(context.Background(), map[string]any{}, types.ToolContext{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.IsError {
		t.Error("expected error for missing file_path")
	}
}

func TestReadTool_FileNotFound(t *testing.T) {
	tool := NewReadTool(t.TempDir())
	result, err := tool.Execute(context.Background(), map[string]any{"file_path": "nonexistent.txt"}, types.ToolContext{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.IsError {
		t.Error("expected error for missing file")
	}
}

func TestReadTool_PathEscape(t *testing.T) {
	tool := NewReadTool(t.TempDir())
	result, err := tool.Execute(context.Background(), map[string]any{"file_path": "../outside.txt"}, types.ToolContext{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.IsError {
		t.Error("expected error for path escape")
	}
}

func TestReadSearchListTools_RedactSensitivePaths(t *testing.T) {
	root := t.TempDir()
	privateDir := filepath.Join(root, "private")
	if err := os.MkdirAll(privateDir, 0o755); err != nil {
		t.Fatalf("create private dir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(privateDir, "token=demo.txt"), []byte("needle"), 0o644); err != nil {
		t.Fatalf("write fixture: %v", err)
	}

	readResult, err := NewReadTool(root).Execute(context.Background(), map[string]any{
		"file_path": "missing/token=demo.txt",
	}, types.ToolContext{})
	if err != nil {
		t.Fatalf("read returned unexpected error: %v", err)
	}
	if !readResult.IsError || strings.Contains(readResult.Error, "demo.txt") {
		t.Fatalf("read error should redact sensitive path, got %#v", readResult)
	}
	if !strings.Contains(readResult.Error, "token=<redacted>") {
		t.Fatalf("read error should keep redacted marker, got %q", readResult.Error)
	}

	grepResult, err := NewGrepTool(root).Execute(context.Background(), map[string]any{
		"pattern": "needle",
		"path":    "../token=demo.txt",
	}, types.ToolContext{})
	if err != nil {
		t.Fatalf("grep returned unexpected error: %v", err)
	}
	if !grepResult.IsError || strings.Contains(grepResult.Error, "demo.txt") {
		t.Fatalf("grep error should redact sensitive path, got %#v", grepResult)
	}
	if !strings.Contains(grepResult.Error, "token=<redacted>") {
		t.Fatalf("grep error should keep redacted marker, got %q", grepResult.Error)
	}

	globResult, err := NewGlobTool(root).Execute(context.Background(), map[string]any{
		"pattern": "*",
		"path":    "private",
	}, types.ToolContext{})
	if err != nil {
		t.Fatalf("glob returned unexpected error: %v", err)
	}
	if globResult.IsError || strings.Contains(globResult.Content, "demo.txt") {
		t.Fatalf("glob output should redact sensitive path, got %#v", globResult)
	}
	if !strings.Contains(globResult.Content, "token=<redacted>") {
		t.Fatalf("glob output should keep redacted marker, got %q", globResult.Content)
	}

	lsResult, err := NewLSTool(root).Execute(context.Background(), map[string]any{
		"path": "private",
	}, types.ToolContext{})
	if err != nil {
		t.Fatalf("ls returned unexpected error: %v", err)
	}
	if lsResult.IsError || strings.Contains(lsResult.Content, "demo.txt") {
		t.Fatalf("ls output should redact sensitive path, got %#v", lsResult)
	}
	if !strings.Contains(lsResult.Content, "token=<redacted>") {
		t.Fatalf("ls output should keep redacted marker, got %q", lsResult.Content)
	}
}

func TestReadTool_WithOffsetLimit(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "lines.txt"), []byte("line1\nline2\nline3\nline4\nline5"), 0644)
	tool := NewReadTool(dir)
	ctx := context.Background()

	result, err := tool.Execute(ctx, map[string]any{"file_path": "lines.txt", "offset": 2, "limit": 2}, types.ToolContext{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.IsError {
		t.Fatalf("unexpected error: %s", result.Error)
	}
	if !strings.Contains(result.Content, "line2") || !strings.Contains(result.Content, "line3") {
		t.Errorf("expected lines 2-3, got %q", result.Content)
	}
}

// ============================================================================
// WriteTool Execute Tests
// ============================================================================

func TestWriteTool_Execute(t *testing.T) {
	dir := t.TempDir()
	tool := NewWriteTool(dir)
	ctx := context.Background()

	result, err := tool.Execute(ctx, map[string]any{
		"file_path": "output.txt",
		"content":   "written content",
	}, types.ToolContext{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.IsError {
		t.Fatalf("unexpected error: %s", result.Error)
	}

	// Verify file was written
	data, err := os.ReadFile(filepath.Join(dir, "output.txt"))
	if err != nil {
		t.Fatalf("file not written: %v", err)
	}
	if string(data) != "written content" {
		t.Errorf("unexpected content: %q", string(data))
	}
}

func TestWriteTool_MissingPath(t *testing.T) {
	tool := NewWriteTool(t.TempDir())
	result, err := tool.Execute(context.Background(), map[string]any{"content": "data"}, types.ToolContext{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.IsError {
		t.Error("expected error for missing file_path")
	}
}

func TestWriteTool_PathEscape(t *testing.T) {
	tool := NewWriteTool(t.TempDir())
	result, err := tool.Execute(context.Background(), map[string]any{
		"file_path": "../outside.txt",
		"content":   "data",
	}, types.ToolContext{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.IsError {
		t.Error("expected error for path escape")
	}
}

// ============================================================================
// EditTool Execute Tests
// ============================================================================

func TestEditTool_Execute(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "edit.txt"), []byte("hello world"), 0644)
	tool := NewEditTool(dir)
	ctx := context.Background()

	result, err := tool.Execute(ctx, map[string]any{
		"file_path":  "edit.txt",
		"old_string": "world",
		"new_string": "golang",
	}, types.ToolContext{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.IsError {
		t.Fatalf("unexpected error: %s", result.Error)
	}

	data, _ := os.ReadFile(filepath.Join(dir, "edit.txt"))
	if string(data) != "hello golang" {
		t.Errorf("expected 'hello golang', got %q", string(data))
	}
}

func TestEditTool_ReplaceAll(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "edit.txt"), []byte("aaa bbb aaa"), 0644)
	tool := NewEditTool(dir)
	ctx := context.Background()

	result, err := tool.Execute(ctx, map[string]any{
		"file_path":   "edit.txt",
		"old_string":  "aaa",
		"new_string":  "ccc",
		"replace_all": true,
	}, types.ToolContext{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.IsError {
		t.Fatalf("unexpected error: %s", result.Error)
	}

	data, _ := os.ReadFile(filepath.Join(dir, "edit.txt"))
	if string(data) != "ccc bbb ccc" {
		t.Errorf("expected 'ccc bbb ccc', got %q", string(data))
	}
}

func TestEditTool_NotFound(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "edit.txt"), []byte("hello world"), 0644)
	tool := NewEditTool(dir)

	result, err := tool.Execute(context.Background(), map[string]any{
		"file_path":  "edit.txt",
		"old_string": "notfound",
		"new_string": "replacement",
	}, types.ToolContext{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.IsError {
		t.Error("expected error for not found string")
	}
}

func TestEditTool_MissingFields(t *testing.T) {
	tool := NewEditTool(t.TempDir())
	result, err := tool.Execute(context.Background(), map[string]any{
		"file_path": "edit.txt",
	}, types.ToolContext{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.IsError {
		t.Error("expected error for missing old_string/new_string")
	}
}

// ============================================================================
// PatchTool 执行测试
// ============================================================================

func TestPatchTool_Execute(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "patch.txt"), []byte("line1\nline2\nline3"), 0644)
	tool := NewPatchTool(dir)
	ctx := context.Background()

	result, err := tool.Execute(ctx, map[string]any{
		"file_path":      "patch.txt",
		"change_context": "line1",
		"old_lines":      []any{"line2"},
		"new_lines":      []any{"replaced"},
	}, types.ToolContext{})
	if err != nil {
		t.Fatalf("意外错误: %v", err)
	}
	if result.IsError {
		t.Fatalf("执行失败: %s", result.Error)
	}

	data, _ := os.ReadFile(filepath.Join(dir, "patch.txt"))
	if !strings.Contains(string(data), "replaced") {
		t.Errorf("patch 未生效，内容: %q", string(data))
	}
}

func TestPatchTool_PathEscape(t *testing.T) {
	tool := NewPatchTool(t.TempDir())
	result, err := tool.Execute(context.Background(), map[string]any{
		"file_path":      "../outside.txt",
		"old_lines":      []any{"old"},
		"new_lines":      []any{"new"},
		"change_context": "test",
	}, types.ToolContext{})
	if err != nil {
		t.Fatalf("意外错误: %v", err)
	}
	if !result.IsError {
		t.Error("路径逃逸应该报错")
	}
}

func TestPatchTool_FileNotFound(t *testing.T) {
	tool := NewPatchTool(t.TempDir())
	result, err := tool.Execute(context.Background(), map[string]any{
		"file_path":      "nonexistent.txt",
		"old_lines":      []any{"old"},
		"new_lines":      []any{"new"},
		"change_context": "test",
	}, types.ToolContext{})
	if err != nil {
		t.Fatalf("意外错误: %v", err)
	}
	if !result.IsError {
		t.Error("文件不存在应该报错")
	}
}

// ============================================================================
// getFloat 工具函数测试
// ============================================================================

func TestGetFloat_Float64(t *testing.T) {
	input := map[string]any{"val": float64(3.14)}
	if v := getFloat(input, "val"); v != 3.14 {
		t.Errorf("期望 3.14，得到 %v", v)
	}
}

func TestGetFloat_Int(t *testing.T) {
	input := map[string]any{"val": 42}
	if v := getFloat(input, "val"); v != 42.0 {
		t.Errorf("期望 42.0，得到 %v", v)
	}
}

func TestGetFloat_Int64(t *testing.T) {
	input := map[string]any{"val": int64(100)}
	if v := getFloat(input, "val"); v != 100.0 {
		t.Errorf("期望 100.0，得到 %v", v)
	}
}

func TestGetFloat_Missing(t *testing.T) {
	input := map[string]any{}
	if v := getFloat(input, "missing"); v != 0 {
		t.Errorf("期望 0，得到 %v", v)
	}
}

func TestGetFloat_StringType(t *testing.T) {
	input := map[string]any{"val": "not a number"}
	if v := getFloat(input, "val"); v != 0 {
		t.Errorf("字符串应该返回 0，得到 %v", v)
	}
}

// ============================================================================
// BuiltinTools 工厂函数测试
// ============================================================================

func TestBuiltinTools_ReturnsAllTools(t *testing.T) {
	tools := BuiltinTools(t.TempDir())
	if len(tools) < 20 {
		t.Errorf("期望至少 20 个工具，得到 %d", len(tools))
	}
}

func TestBuiltinTools_IncludesPostV1ToolExpansion(t *testing.T) {
	builtin := BuiltinTools(t.TempDir())
	seen := make(map[string]bool, len(builtin))
	for _, tool := range builtin {
		seen[tool.Info().Name] = true
	}

	expected := []string{
		"code_complete",
		"code_generate",
		"refactor",
		"git_auto_commit",
		"git_analyze_change",
		"git_smart_push",
		"git_smart_pull",
		"git_conflict_resolver",
		"test_coverage",
		"test_smart_generate",
		"test_run",
		"test_report",
		"test_quality",
		"secret_scan",
		"sql_injection",
		"xss_detection",
		"path_traversal",
		"command_injection",
		"dependency_vuln",
		"security_report",
		"security_fix",
		"error_handler",
		"error_list",
		"error_search",
		"workflow_run",
		"workflow_list",
		"workflow_search",
		"workflow_info",
		"tool_recommend",
		"batch_rename",
		"batch_replace",
		"batch_delete",
		"batch_copy",
		"batch_move",
		"format_json",
		"format_table",
		"format_code_v2",
		"format_markdown",
		"syntax_highlight",
		"filter_output",
		"filter_json",
		"filter_lines",
		"export_to_file",
		"export_to_json",
		"export_to_markdown",
		"export_to_html",
		"tool_combo",
	}

	for _, name := range expected {
		if !seen[name] {
			t.Errorf("BuiltinTools 缺少 v1.0 后新增工具: %s", name)
		}
	}
}

func TestBuiltinTools_AllHaveNames(t *testing.T) {
	tools := BuiltinTools(t.TempDir())
	for _, tool := range tools {
		info := tool.Info()
		if info.Name == "" {
			t.Errorf("工具缺少名称: %T", tool)
		}
	}
}

// ============================================================================
// PatchTool 权限检查测试
// ============================================================================

func TestPatchTool_CheckPermissions(t *testing.T) {
	tool := NewPatchTool(t.TempDir())
	decision := tool.CheckPermissions(map[string]any{"file_path": "test.txt"}, types.ToolContext{})
	if decision.Behavior == "" {
		t.Error("权限检查应该返回有效决策")
	}
}

// ============================================================================
// getInt 工具函数测试
// ============================================================================

func TestGetInt_Float64(t *testing.T) {
	input := map[string]any{"val": float64(3.14)}
	if v := getInt(input, "val"); v != 3 {
		t.Errorf("期望 3，得到 %v", v)
	}
}

func TestGetInt_Int(t *testing.T) {
	input := map[string]any{"val": 42}
	if v := getInt(input, "val"); v != 42 {
		t.Errorf("期望 42，得到 %v", v)
	}
}

func TestGetInt_String(t *testing.T) {
	input := map[string]any{"val": "100"}
	if v := getInt(input, "val"); v != 100 {
		t.Errorf("期望 100，得到 %v", v)
	}
}

func TestGetInt_Missing(t *testing.T) {
	input := map[string]any{}
	if v := getInt(input, "missing"); v != 0 {
		t.Errorf("期望 0，得到 %v", v)
	}
}

func TestGetInt_InvalidString(t *testing.T) {
	input := map[string]any{"val": "abc"}
	if v := getInt(input, "val"); v != 0 {
		t.Errorf("无效字符串应返回 0，得到 %v", v)
	}
}

// ============================================================================
// truncateStr 工具函数测试
// ============================================================================

func TestTruncateStr_Short(t *testing.T) {
	if v := truncateStr("hello", 10); v != "hello" {
		t.Errorf("短字符串不应截断，得到 %q", v)
	}
}

func TestTruncateStr_Long(t *testing.T) {
	if v := truncateStr("hello world", 5); v != "hello..." {
		t.Errorf("期望 'hello...'，得到 %q", v)
	}
}

func TestTruncateStr_ExactLength(t *testing.T) {
	if v := truncateStr("hello", 5); v != "hello" {
		t.Errorf("刚好长度不应截断，得到 %q", v)
	}
}

// ============================================================================
// GetToolDescription 测试
// ============================================================================

func TestGetToolDescription_Exists(t *testing.T) {
	desc := GetToolDescription("bash")
	if desc == "" {
		t.Error("bash 工具应该有描述")
	}
}

func TestGetToolDescription_NotExists(t *testing.T) {
	desc := GetToolDescription("nonexistent_tool_xyz")
	if desc != "" {
		t.Errorf("不存在的工具应返回空字符串，得到 %q", desc)
	}
}

func TestGetToolDescription_AllToolsHaveDescriptions(t *testing.T) {
	tools := BuiltinTools(t.TempDir())
	for _, tool := range tools {
		info := tool.Info()
		desc := GetToolDescription(info.Name)
		if desc == "" {
			t.Errorf("工具 %s 缺少描述", info.Name)
		}
	}
}

func envMap(env []string) map[string]string {
	out := make(map[string]string, len(env))
	for _, item := range env {
		key, value, ok := strings.Cut(item, "=")
		if !ok {
			continue
		}
		out[strings.ToUpper(key)] = value
	}
	return out
}
