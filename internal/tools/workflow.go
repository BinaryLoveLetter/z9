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
// 工作流工具
// ============================================================================

// WorkflowRunTool 运行工作流工具
type WorkflowRunTool struct {
	BaseTool
	workingDir string
}

func NewWorkflowRunTool(workingDir string) *WorkflowRunTool {
	return &WorkflowRunTool{
		BaseTool: NewBaseTool("workflow_run", GetToolDescription("workflow_run"), false, false, []schema.Field{
			{Name: "workflow_name", Type: schema.TypeString, Description: "工作流名称", Required: true},
			{Name: "params", Type: schema.TypeObject, Description: "工作流参数"},
		}),
		workingDir: workingDir,
	}
}

func (t *WorkflowRunTool) Execute(ctx context.Context, input map[string]any, toolCtx types.ToolContext) (types.ToolResult, error) {
	workflowName := getString(input, "workflow_name")
	if workflowName == "" {
		return types.ToolResult{Error: "workflow_name is required", IsError: true}, nil
	}

	params, _ := input["params"].(map[string]any)

	// 获取工作流
	workflow, ok := getWorkflow(workflowName)
	if !ok {
		return types.ToolResult{Error: fmt.Sprintf("workflow not found: %s", workflowName), IsError: true}, nil
	}

	// 构建结果
	result := map[string]any{
		"workflow": workflow.Name,
		"status":   "started",
		"params":   redactedWorkflowValueSummary(params),
		"steps":    workflow.Steps,
	}

	resultJSON, _ := json.MarshalIndent(result, "", "  ")
	return types.ToolResult{
		Content: string(resultJSON),
	}, nil
}

// WorkflowListTool 列出工作流工具
type WorkflowListTool struct {
	BaseTool
	workingDir string
}

func NewWorkflowListTool(workingDir string) *WorkflowListTool {
	return &WorkflowListTool{
		BaseTool:   NewBaseTool("workflow_list", GetToolDescription("workflow_list"), true, true, []schema.Field{}),
		workingDir: workingDir,
	}
}

func (t *WorkflowListTool) Execute(ctx context.Context, input map[string]any, toolCtx types.ToolContext) (types.ToolResult, error) {
	// 获取所有工作流
	workflows := getAllWorkflows()

	// 构建结果
	result := map[string]any{
		"total":     len(workflows),
		"workflows": workflows,
	}

	resultJSON, _ := json.MarshalIndent(result, "", "  ")
	return types.ToolResult{
		Content: string(resultJSON),
	}, nil
}

// WorkflowSearchTool 搜索工作流工具
type WorkflowSearchTool struct {
	BaseTool
	workingDir string
}

func NewWorkflowSearchTool(workingDir string) *WorkflowSearchTool {
	return &WorkflowSearchTool{
		BaseTool: NewBaseTool("workflow_search", GetToolDescription("workflow_search"), true, true, []schema.Field{
			{Name: "keyword", Type: schema.TypeString, Description: "搜索关键词", Required: true},
		}),
		workingDir: workingDir,
	}
}

func (t *WorkflowSearchTool) Execute(ctx context.Context, input map[string]any, toolCtx types.ToolContext) (types.ToolResult, error) {
	keyword := getString(input, "keyword")
	if keyword == "" {
		return types.ToolResult{Error: "keyword is required", IsError: true}, nil
	}

	// 搜索工作流
	workflows := searchWorkflows(keyword)

	// 构建结果
	result := map[string]any{
		"keyword":   redactedRuntimeValueSummary(keyword),
		"total":     len(workflows),
		"workflows": workflows,
	}

	resultJSON, _ := json.MarshalIndent(result, "", "  ")
	return types.ToolResult{
		Content: string(resultJSON),
	}, nil
}

// WorkflowInfoTool 获取工作流信息工具
type WorkflowInfoTool struct {
	BaseTool
	workingDir string
}

func NewWorkflowInfoTool(workingDir string) *WorkflowInfoTool {
	return &WorkflowInfoTool{
		BaseTool: NewBaseTool("workflow_info", GetToolDescription("workflow_info"), true, true, []schema.Field{
			{Name: "workflow_name", Type: schema.TypeString, Description: "工作流名称", Required: true},
		}),
		workingDir: workingDir,
	}
}

func (t *WorkflowInfoTool) Execute(ctx context.Context, input map[string]any, toolCtx types.ToolContext) (types.ToolResult, error) {
	workflowName := getString(input, "workflow_name")
	if workflowName == "" {
		return types.ToolResult{Error: "workflow_name is required", IsError: true}, nil
	}

	// 获取工作流信息
	workflow, ok := getWorkflow(workflowName)
	if !ok {
		return types.ToolResult{Error: fmt.Sprintf("workflow not found: %s", workflowName), IsError: true}, nil
	}

	// 构建结果
	result := map[string]any{
		"workflow": workflow,
	}

	resultJSON, _ := json.MarshalIndent(result, "", "  ")
	return types.ToolResult{
		Content: string(resultJSON),
	}, nil
}

// Workflow 工作流
type Workflow struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	Tags        []string       `json:"tags"`
	Steps       []WorkflowStep `json:"steps"`
}

// WorkflowStep 工作流步骤
type WorkflowStep struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	Tool        string         `json:"tool"`
	Params      map[string]any `json:"params,omitempty"`
}

// 工作流数据库
var workflowDatabase = map[string]Workflow{
	"code_review": {
		Name:        "代码审查",
		Description: "完整的代码审查流程",
		Tags:        []string{"审查", "review", "检查", "check"},
		Steps: []WorkflowStep{
			{Name: "Lint 检查", Description: "运行代码 lint 检查", Tool: "lint"},
			{Name: "密钥扫描", Description: "扫描硬编码密钥", Tool: "secret_scan"},
			{Name: "SQL 注入检测", Description: "检测 SQL 注入漏洞", Tool: "sql_injection"},
			{Name: "XSS 检测", Description: "检测 XSS 漏洞", Tool: "xss_detection"},
			{Name: "测试覆盖", Description: "分析测试覆盖率", Tool: "test_coverage"},
			{Name: "安全报告", Description: "生成安全扫描报告", Tool: "security_report"},
		},
	},
	"test_generation": {
		Name:        "测试生成",
		Description: "完整的测试生成流程",
		Tags:        []string{"测试", "test", "单测", "unit"},
		Steps: []WorkflowStep{
			{Name: "代码分析", Description: "分析代码结构", Tool: "ast"},
			{Name: "智能测试生成", Description: "生成测试用例", Tool: "test_smart_generate"},
			{Name: "运行测试", Description: "运行生成的测试", Tool: "test_run"},
			{Name: "测试覆盖", Description: "分析测试覆盖率", Tool: "test_coverage"},
			{Name: "测试报告", Description: "生成测试报告", Tool: "test_report"},
		},
	},
	"commit_code": {
		Name:        "提交代码",
		Description: "完整的代码提交流程",
		Tags:        []string{"提交", "commit", "git"},
		Steps: []WorkflowStep{
			{Name: "Git 状态", Description: "查看 Git 状态", Tool: "git_status"},
			{Name: "分析变更", Description: "分析代码变更", Tool: "git_analyze_change"},
			{Name: "Lint 检查", Description: "运行代码 lint 检查", Tool: "lint"},
			{Name: "自动提交", Description: "自动提交代码", Tool: "git_auto_commit"},
			{Name: "智能推送", Description: "推送到远程仓库", Tool: "git_smart_push"},
		},
	},
	"code_generation": {
		Name:        "代码生成",
		Description: "完整的代码生成流程",
		Tags:        []string{"生成", "generate", "创建", "create"},
		Steps: []WorkflowStep{
			{Name: "代码生成", Description: "生成代码", Tool: "code_generate"},
			{Name: "代码格式化", Description: "格式化生成的代码", Tool: "format_code_v2"},
			{Name: "Lint 检查", Description: "运行代码 lint 检查", Tool: "lint"},
			{Name: "测试生成", Description: "生成测试用例", Tool: "test_smart_generate"},
		},
	},
	"refactoring": {
		Name:        "重构代码",
		Description: "完整的代码重构流程",
		Tags:        []string{"重构", "refactor", "优化", "optimize"},
		Steps: []WorkflowStep{
			{Name: "代码分析", Description: "分析代码结构", Tool: "ast"},
			{Name: "重构建议", Description: "获取重构建议", Tool: "refactor"},
			{Name: "测试覆盖", Description: "分析测试覆盖率", Tool: "test_coverage"},
			{Name: "Lint 检查", Description: "运行代码 lint 检查", Tool: "lint"},
			{Name: "运行测试", Description: "运行测试确保重构正确", Tool: "test_run"},
		},
	},
	"security_scan": {
		Name:        "安全扫描",
		Description: "完整的安全扫描流程",
		Tags:        []string{"安全", "security", "漏洞", "vulnerability"},
		Steps: []WorkflowStep{
			{Name: "密钥扫描", Description: "扫描硬编码密钥", Tool: "secret_scan"},
			{Name: "SQL 注入检测", Description: "检测 SQL 注入漏洞", Tool: "sql_injection"},
			{Name: "XSS 检测", Description: "检测 XSS 漏洞", Tool: "xss_detection"},
			{Name: "路径遍历检测", Description: "检测路径遍历漏洞", Tool: "path_traversal"},
			{Name: "命令注入检测", Description: "检测命令注入漏洞", Tool: "command_injection"},
			{Name: "依赖漏洞", Description: "检测依赖漏洞", Tool: "dependency_vuln"},
			{Name: "安全报告", Description: "生成安全报告", Tool: "security_report"},
		},
	},
	"dependency_management": {
		Name:        "依赖管理",
		Description: "完整的依赖管理流程",
		Tags:        []string{"依赖", "dependency", "包", "package"},
		Steps: []WorkflowStep{
			{Name: "依赖分析", Description: "分析项目依赖", Tool: "dependency_analyze"},
			{Name: "依赖漏洞", Description: "检测依赖漏洞", Tool: "dependency_vuln"},
			{Name: "安全报告", Description: "生成安全报告", Tool: "security_report"},
		},
	},
	"documentation": {
		Name:        "文档生成",
		Description: "完整的文档生成流程",
		Tags:        []string{"文档", "doc", "说明", "readme"},
		Steps: []WorkflowStep{
			{Name: "代码分析", Description: "分析代码结构", Tool: "ast"},
			{Name: "解释代码", Description: "解释代码功能", Tool: "explain"},
			{Name: "生成摘要", Description: "生成代码摘要", Tool: "summarize"},
			{Name: "导出 Markdown", Description: "导出为 Markdown 文档", Tool: "export_to_markdown"},
		},
	},
}

// getWorkflow 获取工作流
func getWorkflow(name string) (Workflow, bool) {
	workflow, ok := workflowDatabase[name]
	return workflow, ok
}

// getAllWorkflows 获取所有工作流
func getAllWorkflows() []Workflow {
	var workflows []Workflow
	for _, workflow := range workflowDatabase {
		workflows = append(workflows, workflow)
	}
	return workflows
}

// searchWorkflows 搜索工作流
func searchWorkflows(keyword string) []Workflow {
	var workflows []Workflow
	keyword = strings.ToLower(keyword)

	for _, workflow := range workflowDatabase {
		// 搜索名称
		if strings.Contains(strings.ToLower(workflow.Name), keyword) {
			workflows = append(workflows, workflow)
			continue
		}

		// 搜索描述
		if strings.Contains(strings.ToLower(workflow.Description), keyword) {
			workflows = append(workflows, workflow)
			continue
		}

		// 搜索标签
		for _, tag := range workflow.Tags {
			if strings.Contains(strings.ToLower(tag), keyword) {
				workflows = append(workflows, workflow)
				break
			}
		}
	}

	return workflows
}

// FormatWorkflow 格式化工作流
func FormatWorkflow(workflow Workflow) string {
	var sb strings.Builder

	sb.WriteString(fmt.Sprintf("工作流: %s\n", workflow.Name))
	sb.WriteString(fmt.Sprintf("描述: %s\n", workflow.Description))
	sb.WriteString(fmt.Sprintf("标签: %s\n", strings.Join(workflow.Tags, ", ")))
	sb.WriteString(fmt.Sprintf("步骤数: %d\n\n", len(workflow.Steps)))

	for i, step := range workflow.Steps {
		sb.WriteString(fmt.Sprintf("%d. %s (%s)\n", i+1, step.Name, step.Tool))
		sb.WriteString(fmt.Sprintf("   %s\n", step.Description))
		sb.WriteString("\n")
	}

	return sb.String()
}

// WorkflowToJSON 将工作流转换为 JSON
func WorkflowToJSON(workflow Workflow) string {
	data, _ := json.MarshalIndent(workflow, "", "  ")
	return string(data)
}

func redactedWorkflowValueSummary(value any) any {
	if value == nil {
		return nil
	}
	return redactedRuntimeValueSummary(value)
}
