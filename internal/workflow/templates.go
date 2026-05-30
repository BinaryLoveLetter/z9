package workflow

import (
	"fmt"
	"strings"
)

// ============================================================================
// 预设工作流模板
// ============================================================================

// WorkflowTemplate 工作流模板
type WorkflowTemplate struct {
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Steps       []Step   `json:"steps"`
	Tags        []string `json:"tags"`
}

// Step 工作流步骤
type Step struct {
	Name     string `json:"name"`
	Tool     string `json:"tool"`
	Args     map[string]any `json:"args,omitempty"`
	Optional bool   `json:"optional,omitempty"`
}

// WorkflowTemplateManager 工作流模板管理器
type WorkflowTemplateManager struct {
	templates map[string]*WorkflowTemplate
}

// NewWorkflowTemplateManager 创建工作流模板管理器
func NewWorkflowTemplateManager() *WorkflowTemplateManager {
	m := &WorkflowTemplateManager{
		templates: make(map[string]*WorkflowTemplate),
	}
	m.loadBuiltinTemplates()
	return m
}

// loadBuiltinTemplates 加载内置模板
func (m *WorkflowTemplateManager) loadBuiltinTemplates() {
	// 代码审查工作流
	m.templates["code-review"] = &WorkflowTemplate{
		Name:        "代码审查",
		Description: "自动运行 lint、安全扫描、生成报告",
		Steps: []Step{
			{Name: "运行 lint", Tool: "lint"},
			{Name: "密钥扫描", Tool: "secret_scan"},
			{Name: "SQL 注入检测", Tool: "sql_injection"},
			{Name: "XSS 检测", Tool: "xss_detection"},
			{Name: "路径遍历检测", Tool: "path_traversal"},
			{Name: "生成报告", Tool: "security_report"},
		},
		Tags: []string{"code", "review", "security"},
	}

	// 测试生成工作流
	m.templates["test-generate"] = &WorkflowTemplate{
		Name:        "测试生成",
		Description: "自动分析代码、生成测试、运行测试",
		Steps: []Step{
			{Name: "分析代码", Tool: "ast"},
			{Name: "生成测试", Tool: "test_smart_generate"},
			{Name: "运行测试", Tool: "test_run"},
			{Name: "生成报告", Tool: "test_report"},
		},
		Tags: []string{"test", "generate"},
	}

	// 依赖更新工作流
	m.templates["dependency-update"] = &WorkflowTemplate{
		Name:        "依赖更新",
		Description: "自动检查依赖、更新依赖、运行测试",
		Steps: []Step{
			{Name: "分析依赖", Tool: "dependency_analyze"},
			{Name: "检查漏洞", Tool: "dependency_vuln"},
			{Name: "运行测试", Tool: "test_run"},
		},
		Tags: []string{"dependency", "update"},
	}

	// 安全扫描工作流
	m.templates["security-scan"] = &WorkflowTemplate{
		Name:        "安全扫描",
		Description: "自动扫描密钥、SQL注入、XSS、路径遍历",
		Steps: []Step{
			{Name: "密钥扫描", Tool: "secret_scan"},
			{Name: "SQL 注入检测", Tool: "sql_injection"},
			{Name: "XSS 检测", Tool: "xss_detection"},
			{Name: "路径遍历检测", Tool: "path_traversal"},
			{Name: "命令注入检测", Tool: "command_injection"},
			{Name: "生成报告", Tool: "security_report"},
		},
		Tags: []string{"security", "scan"},
	}

	// 文档生成工作流
	m.templates["doc-generate"] = &WorkflowTemplate{
		Name:        "文档生成",
		Description: "自动分析代码、生成文档",
		Steps: []Step{
			{Name: "分析代码", Tool: "ast"},
			{Name: "生成文档", Tool: "summarize"},
		},
		Tags: []string{"doc", "generate"},
	}

	// Git 提交工作流
	m.templates["git-commit"] = &WorkflowTemplate{
		Name:        "Git 提交",
		Description: "自动分析变更、生成提交信息、提交代码",
		Steps: []Step{
			{Name: "分析变更", Tool: "git_analyze_change"},
			{Name: "自动提交", Tool: "git_auto_commit"},
		},
		Tags: []string{"git", "commit"},
	}

	// 代码重构工作流
	m.templates["refactor"] = &WorkflowTemplate{
		Name:        "代码重构",
		Description: "分析代码、提供重构建议、执行重构",
		Steps: []Step{
			{Name: "分析代码", Tool: "ast"},
			{Name: "重构建议", Tool: "refactor"},
		},
		Tags: []string{"refactor", "code"},
	}

	// 性能优化工作流
	m.templates["performance"] = &WorkflowTemplate{
		Name:        "性能优化",
		Description: "分析代码性能、提供优化建议",
		Steps: []Step{
			{Name: "分析代码", Tool: "ast"},
			{Name: "依赖分析", Tool: "dependency_analyze"},
		},
		Tags: []string{"performance", "optimize"},
	}
}

// GetTemplate 获取模板
func (m *WorkflowTemplateManager) GetTemplate(name string) (*WorkflowTemplate, error) {
	template, ok := m.templates[name]
	if !ok {
		return nil, fmt.Errorf("模板不存在: %s", name)
	}
	return template, nil
}

// ListTemplates 列出所有模板
func (m *WorkflowTemplateManager) ListTemplates() map[string]*WorkflowTemplate {
	return m.templates
}

// SearchTemplates 搜索模板
func (m *WorkflowTemplateManager) SearchTemplates(keyword string) []*WorkflowTemplate {
	var results []*WorkflowTemplate
	for _, template := range m.templates {
		if containsKeyword(template.Name, keyword) || containsKeyword(template.Description, keyword) {
			results = append(results, template)
		}
		for _, tag := range template.Tags {
			if containsKeyword(tag, keyword) {
				results = append(results, template)
				break
			}
		}
	}
	return results
}

// containsKeyword 检查是否包含关键词
func containsKeyword(s, keyword string) bool {
	return strings.Contains(strings.ToLower(s), strings.ToLower(keyword))
}

// FormatTemplate 格式化模板
func FormatTemplate(template *WorkflowTemplate) string {
	var sb strings.Builder

	sb.WriteString(fmt.Sprintf("工作流: %s\n", template.Name))
	sb.WriteString(fmt.Sprintf("描述: %s\n\n", template.Description))

	sb.WriteString("步骤:\n")
	for i, step := range template.Rows() {
		sb.WriteString(fmt.Sprintf("  %d. %s (工具: %s)\n", i+1, step.Name, step.Tool))
	}

	if len(template.Tags) > 0 {
		sb.WriteString(fmt.Sprintf("\n标签: %s\n", strings.Join(template.Tags, ", ")))
	}

	return sb.String()
}

// Rows 返回步骤列表
func (t *WorkflowTemplate) Rows() []Step {
	return t.Steps
}

// FormatTemplateList 格式化模板列表
func FormatTemplateList(templates map[string]*WorkflowTemplate) string {
	var sb strings.Builder

	sb.WriteString("可用工作流模板:\n\n")
	for name, template := range templates {
		sb.WriteString(fmt.Sprintf("- %s: %s\n", name, template.Description))
	}

	return sb.String()
}
