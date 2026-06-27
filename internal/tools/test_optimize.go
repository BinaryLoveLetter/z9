package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"html"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/alaric-ai/alaric/internal/schema"
	"github.com/alaric-ai/alaric/internal/types"
)

// ============================================================================
// 测试优化工具
// ============================================================================

// TestCoverageTool 测试覆盖分析工具
type TestCoverageTool struct {
	BaseTool
	workingDir string
}

func NewTestCoverageTool(workingDir string) *TestCoverageTool {
	return &TestCoverageTool{
		BaseTool: NewBaseTool("test_coverage", GetToolDescription("test_coverage"), false, false, []schema.Field{
			{Name: "file_path", Type: schema.TypeString, Description: "文件路径（可选，分析整个项目）"},
			{Name: "language", Type: schema.TypeString, Description: "编程语言（可选，自动检测）"},
		}),
		workingDir: workingDir,
	}
}

func (t *TestCoverageTool) Execute(ctx context.Context, input map[string]any, toolCtx types.ToolContext) (types.ToolResult, error) {
	filePath := getString(input, "file_path")
	language := getString(input, "language")

	// 自动检测语言
	if language == "" && filePath != "" {
		language = detectLanguage(filePath)
	}

	cmd, err := newTestCoverageCommand(ctx, t.workingDir, language, filePath)
	if err != nil {
		return types.ToolResult{Error: err.Error(), IsError: true}, nil
	}
	out, err := cmd.CombinedOutput()
	content := redactCommandOutput(string(out))
	if err != nil {
		return types.ToolResult{
			Content: content,
			IsError: false, // 测试失败不是工具错误
		}, nil
	}

	return types.ToolResult{
		Content: content,
	}, nil
}

func (t *TestCoverageTool) CheckPermissions(input map[string]any, ctx types.ToolContext) types.PermissionDecision {
	filePath := getString(input, "file_path")
	language := getString(input, "language")
	if language == "" && filePath != "" {
		language = detectLanguage(filePath)
	}
	return checkTestExecutionPermission("test_coverage", testExecutionOperation(language, filePath), ctx)
}

func newTestCoverageCommand(ctx context.Context, workingDir, language, filePath string) (*exec.Cmd, error) {
	dir, err := resolveCommandWorkingDir(workingDir)
	if err != nil {
		return nil, err
	}

	var cmd *exec.Cmd
	switch language {
	case "go":
		if filePath != "" {
			target, err := safeTestCommandTarget(workingDir, filePath)
			if err != nil {
				return nil, err
			}
			cmd = exec.CommandContext(ctx, "go", "test", "-coverprofile=coverage.out", target) // #nosec G204 -- test executable is selected from a language whitelist.
		} else {
			cmd = exec.CommandContext(ctx, "go", "test", "-coverprofile=coverage.out", "./...") // #nosec G204 -- test executable is selected from a language whitelist.
		}
	case "javascript", "typescript":
		cmd = exec.CommandContext(ctx, "npm", "run", "test:coverage") // #nosec G204 -- test executable is selected from a language whitelist.
	case "python":
		cmd = exec.CommandContext(ctx, "pytest", "--cov", "--cov-report=term-missing") // #nosec G204 -- test executable is selected from a language whitelist.
	default:
		return nil, fmt.Errorf("unsupported language: %s", language)
	}
	cmd.Dir = dir
	cmd.Env = nonInteractiveCommandEnv(os.Environ())
	cmd.WaitDelay = bashCommandWaitDelay
	return cmd, nil
}

func coverageMutationPaths(language string) []string {
	switch language {
	case "go":
		return []string{"coverage.out"}
	case "javascript", "typescript":
		return []string{"coverage"}
	case "python":
		return []string{".coverage", "htmlcov"}
	default:
		return []string{"coverage.out", "coverage", ".coverage", "htmlcov"}
	}
}

func checkTestExecutionPermission(toolName, operation string, ctx types.ToolContext) types.PermissionDecision {
	operation = redactCommandOutput(strings.TrimSpace(operation))
	if operation == "" {
		operation = toolName
	}
	rule := toolName
	if operation != toolName {
		rule = toolName + ":" + operation
	}
	if ctx.PermChecker != nil {
		return ctx.PermChecker.Check(toolName, operation, ctx)
	}
	if ctx.Permissions != nil {
		switch ctx.Permissions.Mode {
		case types.ModeBypass:
			return types.PermissionDecision{Behavior: "allow", Reason: "bypass_permissions mode", Rule: rule}
		case types.ModeDontAsk:
			return types.PermissionDecision{Behavior: "deny", Reason: "test execution requires confirmation", Rule: rule}
		case types.ModePlan:
			return types.PermissionDecision{Behavior: "deny", Reason: "test execution not allowed in plan mode", Rule: rule}
		}
	}
	return types.PermissionDecision{Behavior: "ask", Reason: "test execution requires confirmation", Rule: rule}
}

func testExecutionOperation(language, filePath string) string {
	parts := []string{}
	if strings.TrimSpace(language) != "" {
		parts = append(parts, strings.TrimSpace(language))
	}
	if strings.TrimSpace(filePath) != "" {
		parts = append(parts, strings.TrimSpace(filePath))
	}
	return strings.Join(parts, ":")
}

func safeTestCommandTarget(workingDir, filePath string) (string, error) {
	filePath = strings.TrimSpace(filePath)
	if filePath == "" {
		return "", nil
	}
	fullPath, err := resolveSafePath(workingDir, filePath)
	if err != nil {
		return "", err
	}
	if filepath.IsAbs(filePath) {
		base, err := filepath.Abs(workingDir)
		if err != nil {
			return "", fmt.Errorf("解析工作目录失败: %w", err)
		}
		rel, err := filepath.Rel(base, fullPath)
		if err != nil {
			return "", fmt.Errorf("解析相对路径失败: %w", err)
		}
		return localTestTarget(rel), nil
	}
	return localTestTarget(filePath), nil
}

func localTestTarget(target string) string {
	target = strings.TrimSpace(filepath.ToSlash(target))
	if target == "" {
		return ""
	}
	if target == "." || strings.HasPrefix(target, "./") {
		return target
	}
	return "./" + target
}

// TestSmartGenerateTool 智能测试生成工具
type TestSmartGenerateTool struct {
	BaseTool
	workingDir string
}

func NewTestSmartGenerateTool(workingDir string) *TestSmartGenerateTool {
	return &TestSmartGenerateTool{
		BaseTool: NewBaseTool("test_smart_generate", GetToolDescription("test_smart_generate"), false, false, []schema.Field{
			{Name: "file_path", Type: schema.TypeString, Description: "源文件路径", Required: true},
			{Name: "function", Type: schema.TypeString, Description: "函数名（可选，生成特定函数测试）"},
			{Name: "language", Type: schema.TypeString, Description: "编程语言（可选，自动检测）"},
			{Name: "test_type", Type: schema.TypeString, Description: "测试类型：unit, integration, benchmark"},
		}),
		workingDir: workingDir,
	}
}

func (t *TestSmartGenerateTool) Execute(ctx context.Context, input map[string]any, toolCtx types.ToolContext) (types.ToolResult, error) {
	filePath := getString(input, "file_path")
	if filePath == "" {
		return types.ToolResult{Error: "file_path is required", IsError: true}, nil
	}

	functionName := getString(input, "function")
	language := getString(input, "language")
	testType := getString(input, "test_type")

	// 自动检测语言
	if language == "" {
		language = detectLanguage(filePath)
	}

	fullPath, err := resolveSafePath(t.workingDir, filePath)
	if err != nil {
		return types.ToolResult{Error: err.Error(), IsError: true}, nil
	}
	content, err := readFileContent(fullPath)
	if err != nil {
		return types.ToolResult{Error: fmt.Sprintf("failed to read file: %v", err), IsError: true}, nil
	}

	// 生成测试代码
	testCode := generateTestCode(content, language, functionName, testType)

	// 构建结果
	result := map[string]any{
		"source_file": filePath,
		"language":    language,
		"function":    functionName,
		"test_type":   testType,
		"test_code":   testCode,
	}

	resultJSON, _ := json.MarshalIndent(result, "", "  ")
	return types.ToolResult{
		Content: string(resultJSON),
	}, nil
}

// readFileContent 读取文件内容
func readFileContent(filePath string) (string, error) {
	out, err := os.ReadFile(filePath) // #nosec G304 -- callers pass paths already resolved by tool path handling.
	if err != nil {
		return "", err
	}
	return string(out), nil
}

// generateTestCode 生成测试代码
func generateTestCode(content string, language string, functionName string, testType string) string {
	// 简单的测试代码生成
	var sb strings.Builder

	switch language {
	case "go":
		sb.WriteString("package main\n\n")
		sb.WriteString("import \"testing\"\n\n")
		if functionName != "" {
			sb.WriteString(fmt.Sprintf("func Test%s(t *testing.T) {\n", functionName))
			sb.WriteString("\t// TODO: Add test cases\n")
			sb.WriteString("}\n")
		} else {
			sb.WriteString("// TODO: Add test functions\n")
		}
	case "javascript", "typescript":
		sb.WriteString("describe('Test Suite', () => {\n")
		if functionName != "" {
			sb.WriteString(fmt.Sprintf("  test('%s', () => {\n", functionName))
			sb.WriteString("    // TODO: Add test cases\n")
			sb.WriteString("  });\n")
		} else {
			sb.WriteString("  // TODO: Add test cases\n")
		}
		sb.WriteString("});\n")
	case "python":
		sb.WriteString("import unittest\n\n")
		sb.WriteString("class TestSuite(unittest.TestCase):\n")
		if functionName != "" {
			sb.WriteString(fmt.Sprintf("    def test_%s(self):\n", functionName))
			sb.WriteString("        # TODO: Add test cases\n")
			sb.WriteString("        pass\n")
		} else {
			sb.WriteString("    # TODO: Add test methods\n")
			sb.WriteString("    pass\n")
		}
	}

	return sb.String()
}

// TestRunTool 测试执行工具
type TestRunTool struct {
	BaseTool
	workingDir string
}

func NewTestRunTool(workingDir string) *TestRunTool {
	return &TestRunTool{
		BaseTool: NewBaseTool("test_run", GetToolDescription("test_run"), false, false, []schema.Field{
			{Name: "file_path", Type: schema.TypeString, Description: "测试文件路径（可选，运行所有测试）"},
			{Name: "language", Type: schema.TypeString, Description: "编程语言（可选，自动检测）"},
			{Name: "verbose", Type: schema.TypeBoolean, Description: "详细输出"},
		}),
		workingDir: workingDir,
	}
}

func (t *TestRunTool) Execute(ctx context.Context, input map[string]any, toolCtx types.ToolContext) (types.ToolResult, error) {
	filePath := getString(input, "file_path")
	language := getString(input, "language")
	verbose := getBool(input, "verbose")

	// 自动检测语言
	if language == "" && filePath != "" {
		language = detectLanguage(filePath)
	}

	cmd, err := newTestRunCommand(ctx, t.workingDir, language, filePath, verbose)
	if err != nil {
		return types.ToolResult{Error: err.Error(), IsError: true}, nil
	}
	out, err := cmd.CombinedOutput()
	content := redactCommandOutput(string(out))
	if err != nil {
		return types.ToolResult{
			Content: content,
			IsError: false, // 测试失败不是工具错误
		}, nil
	}

	return types.ToolResult{
		Content: content,
	}, nil
}

func (t *TestRunTool) CheckPermissions(input map[string]any, ctx types.ToolContext) types.PermissionDecision {
	filePath := getString(input, "file_path")
	language := getString(input, "language")
	if language == "" && filePath != "" {
		language = detectLanguage(filePath)
	}
	return checkTestExecutionPermission("test_run", testExecutionOperation(language, filePath), ctx)
}

func newTestRunCommand(ctx context.Context, workingDir, language, filePath string, verbose bool) (*exec.Cmd, error) {
	dir, err := resolveCommandWorkingDir(workingDir)
	if err != nil {
		return nil, err
	}

	var cmd *exec.Cmd
	switch language {
	case "go":
		if filePath != "" {
			target, err := safeTestCommandTarget(workingDir, filePath)
			if err != nil {
				return nil, err
			}
			cmd = exec.CommandContext(ctx, "go", "test", "-v", target) // #nosec G204 -- test executable is selected from a language whitelist.
		} else {
			cmd = exec.CommandContext(ctx, "go", "test", "-v", "./...") // #nosec G204 -- test executable is selected from a language whitelist.
		}
	case "javascript", "typescript":
		cmd = exec.CommandContext(ctx, "npm", "test") // #nosec G204 -- test executable is selected from a language whitelist.
	case "python":
		if verbose {
			cmd = exec.CommandContext(ctx, "pytest", "-v") // #nosec G204 -- test executable is selected from a language whitelist.
		} else {
			cmd = exec.CommandContext(ctx, "pytest") // #nosec G204 -- test executable is selected from a language whitelist.
		}
	default:
		return nil, fmt.Errorf("unsupported language: %s", language)
	}
	cmd.Dir = dir
	cmd.Env = nonInteractiveCommandEnv(os.Environ())
	cmd.WaitDelay = bashCommandWaitDelay
	return cmd, nil
}

// TestReportTool 测试报告工具
type TestReportTool struct {
	BaseTool
	workingDir string
}

func NewTestReportTool(workingDir string) *TestReportTool {
	return &TestReportTool{
		BaseTool: NewBaseTool("test_report", GetToolDescription("test_report"), false, false, []schema.Field{
			{Name: "file_path", Type: schema.TypeString, Description: "测试结果文件路径（可选）"},
			{Name: "format", Type: schema.TypeString, Description: "报告格式：text, json, html"},
		}),
		workingDir: workingDir,
	}
}

func (t *TestReportTool) Execute(ctx context.Context, input map[string]any, toolCtx types.ToolContext) (types.ToolResult, error) {
	filePath := getString(input, "file_path")
	format := getString(input, "format")

	if format == "" {
		format = "text"
	}

	// 读取测试结果
	var content string
	if filePath != "" {
		fullPath, err := resolveSafePath(t.workingDir, filePath)
		if err != nil {
			return types.ToolResult{Error: err.Error(), IsError: true}, nil
		}
		data, err := readFileContent(fullPath)
		if err != nil {
			return types.ToolResult{Error: fmt.Sprintf("failed to read file: %v", err), IsError: true}, nil
		}
		content = data
	} else {
		// 运行测试并获取结果
		cmd, err := newTestRunCommand(ctx, t.workingDir, "go", "", true)
		if err != nil {
			return types.ToolResult{Error: err.Error(), IsError: true}, nil
		}
		out, err := cmd.CombinedOutput()
		content = redactCommandOutput(string(out))
		_ = err // 测试失败不是报告生成错误，报告内容保留脱敏后的测试输出。
	}

	// 生成报告
	report := generateTestReport(content, format)

	return types.ToolResult{
		Content: report,
	}, nil
}

func (t *TestReportTool) CheckPermissions(input map[string]any, ctx types.ToolContext) types.PermissionDecision {
	filePath := getString(input, "file_path")
	if filePath != "" {
		if ctx.PermChecker != nil {
			return ctx.PermChecker.Check("read", filePath, ctx)
		}
		return types.PermissionDecision{Behavior: "allow", Reason: "test_report reads an existing report file"}
	}
	return checkTestExecutionPermission("test_report", "go", ctx)
}

// generateTestReport 生成测试报告
func generateTestReport(content string, format string) string {
	switch format {
	case "json":
		return fmt.Sprintf(`{"content": %q}`, content)
	case "html":
		return fmt.Sprintf("<html><body><pre>%s</pre></body></html>", html.EscapeString(content))
	default:
		return content
	}
}

// TestQualityTool 测试质量评估工具
type TestQualityTool struct {
	BaseTool
	workingDir string
}

func NewTestQualityTool(workingDir string) *TestQualityTool {
	return &TestQualityTool{
		BaseTool: NewBaseTool("test_quality", GetToolDescription("test_quality"), true, true, []schema.Field{
			{Name: "file_path", Type: schema.TypeString, Description: "测试文件路径", Required: true},
		}),
		workingDir: workingDir,
	}
}

func (t *TestQualityTool) Execute(ctx context.Context, input map[string]any, toolCtx types.ToolContext) (types.ToolResult, error) {
	filePath := getString(input, "file_path")
	if filePath == "" {
		return types.ToolResult{Error: "file_path is required", IsError: true}, nil
	}

	fullPath, err := resolveSafePath(t.workingDir, filePath)
	if err != nil {
		return types.ToolResult{Error: err.Error(), IsError: true}, nil
	}
	content, err := readFileContent(fullPath)
	if err != nil {
		return types.ToolResult{Error: fmt.Sprintf("failed to read file: %v", err), IsError: true}, nil
	}

	// 分析测试质量
	quality := analyzeTestQuality(content)

	// 构建结果
	result := map[string]any{
		"file":    filePath,
		"quality": quality,
	}

	resultJSON, _ := json.MarshalIndent(result, "", "  ")
	return types.ToolResult{
		Content: string(resultJSON),
	}, nil
}

// analyzeTestQuality 分析测试质量
func analyzeTestQuality(content string) map[string]any {
	lines := strings.Split(content, "\n")
	totalLines := len(lines)
	testFunctions := 0
	assertions := 0

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "func Test") || strings.HasPrefix(line, "test(") || strings.HasPrefix(line, "def test_") {
			testFunctions++
		}
		if strings.Contains(line, "assert") || strings.Contains(line, "expect") || strings.Contains(line, "require") {
			assertions++
		}
	}

	score := 0.0
	if testFunctions > 0 {
		score = float64(assertions) / float64(testFunctions) * 10
		if score > 100 {
			score = 100
		}
	}

	return map[string]any{
		"total_lines":    totalLines,
		"test_functions": testFunctions,
		"assertions":     assertions,
		"score":          score,
	}
}
