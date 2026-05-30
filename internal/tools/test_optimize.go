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
// 测试优化工具
// ============================================================================

// TestCoverageTool 测试覆盖分析工具
type TestCoverageTool struct {
	BaseTool
	workingDir string
}

func NewTestCoverageTool(workingDir string) *TestCoverageTool {
	return &TestCoverageTool{
		BaseTool: NewBaseTool("test_coverage", GetToolDescription("test_coverage"), true, true, []schema.Field{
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

	// 构建覆盖分析请求
	request := map[string]any{
		"file_path": filePath,
		"language":  language,
	}

	requestJSON, _ := json.Marshal(request)
	return types.ToolResult{
		Content: fmt.Sprintf("测试覆盖分析请求: %s", string(requestJSON)),
	}, nil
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

	// 构建生成请求
	request := map[string]any{
		"file_path":   filePath,
		"function":    functionName,
		"language":    language,
		"test_type":   testType,
	}

	requestJSON, _ := json.Marshal(request)
	return types.ToolResult{
		Content: fmt.Sprintf("智能测试生成请求: %s", string(requestJSON)),
	}, nil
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

	// 构建执行请求
	request := map[string]any{
		"file_path": filePath,
		"language":  language,
		"verbose":   verbose,
	}

	requestJSON, _ := json.Marshal(request)
	return types.ToolResult{
		Content: fmt.Sprintf("测试执行请求: %s", string(requestJSON)),
	}, nil
}

// TestReportTool 测试报告工具
type TestReportTool struct {
	BaseTool
	workingDir string
}

func NewTestReportTool(workingDir string) *TestReportTool {
	return &TestReportTool{
		BaseTool: NewBaseTool("test_report", GetToolDescription("test_report"), true, true, []schema.Field{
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

	// 构建报告请求
	request := map[string]any{
		"file_path": filePath,
		"format":    format,
	}

	requestJSON, _ := json.Marshal(request)
	return types.ToolResult{
		Content: fmt.Sprintf("测试报告请求: %s", string(requestJSON)),
	}, nil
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

	// 构建质量评估请求
	request := map[string]any{
		"file_path": filePath,
	}

	requestJSON, _ := json.Marshal(request)
	return types.ToolResult{
		Content: fmt.Sprintf("测试质量评估请求: %s", string(requestJSON)),
	}, nil
}

// TestCoverageResult 覆盖率结果
type TestCoverageResult struct {
	TotalLines   int              `json:"total_lines"`
	CoveredLines int              `json:"covered_lines"`
	Coverage     float64          `json:"coverage"`
	Files        []FileCoverage   `json:"files"`
}

// FileCoverage 文件覆盖率
type FileCoverage struct {
	Path         string  `json:"path"`
	TotalLines   int     `json:"total_lines"`
	CoveredLines int     `json:"covered_lines"`
	Coverage     float64 `json:"coverage"`
}

// TestQualityResult 测试质量结果
type TestQualityResult struct {
	Score       float64          `json:"score"`
	TotalTests  int              `json:"total_tests"`
	PassedTests int              `json:"passed_tests"`
	FailedTests int              `json:"failed_tests"`
	Suggestions []string         `json:"suggestions"`
}

// FormatCoverageResult 格式化覆盖率结果
func FormatCoverageResult(result *TestCoverageResult) string {
	var sb strings.Builder

	sb.WriteString("测试覆盖率报告:\n\n")
	sb.WriteString(fmt.Sprintf("总行数: %d\n", result.TotalLines))
	sb.WriteString(fmt.Sprintf("覆盖行数: %d\n", result.CoveredLines))
	sb.WriteString(fmt.Sprintf("覆盖率: %.2f%%\n\n", result.Coverage))

	sb.WriteString("文件覆盖率:\n")
	for _, file := range result.Files {
		sb.WriteString(fmt.Sprintf("  %s: %.2f%% (%d/%d)\n", file.Path, file.Coverage, file.CoveredLines, file.TotalLines))
	}

	return sb.String()
}

// FormatQualityResult 格式化质量结果
func FormatQualityResult(result *TestQualityResult) string {
	var sb strings.Builder

	sb.WriteString("测试质量报告:\n\n")
	sb.WriteString(fmt.Sprintf("质量评分: %.2f\n", result.Score))
	sb.WriteString(fmt.Sprintf("总测试数: %d\n", result.TotalTests))
	sb.WriteString(fmt.Sprintf("通过: %d\n", result.PassedTests))
	sb.WriteString(fmt.Sprintf("失败: %d\n\n", result.FailedTests))

	if len(result.Suggestions) > 0 {
		sb.WriteString("改进建议:\n")
		for _, suggestion := range result.Suggestions {
			sb.WriteString(fmt.Sprintf("  - %s\n", suggestion))
		}
	}

	return sb.String()
}

// CoverageResultToJSON 将覆盖率结果转换为 JSON
func CoverageResultToJSON(result *TestCoverageResult) string {
	data, _ := json.MarshalIndent(result, "", "  ")
	return string(data)
}

// QualityResultToJSON 将质量结果转换为 JSON
func QualityResultToJSON(result *TestQualityResult) string {
	data, _ := json.MarshalIndent(result, "", "  ")
	return string(data)
}
