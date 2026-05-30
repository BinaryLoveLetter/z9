package review

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/BurntSushi/toml"
)

// ============================================================================
// 审查模板
// ============================================================================

// ReviewTemplate 审查模板配置
type ReviewTemplate struct {
	Name        string            `toml:"name"`
	Description string            `toml:"description"`
	Rules       []ReviewRule      `toml:"rules"`
	Severity    map[string]string `toml:"severity"`
}

// ReviewRule 审查规则
type ReviewRule struct {
	ID          string `toml:"id"`
	Name        string `toml:"name"`
	Description string `toml:"description"`
	Category    string `toml:"category"` // style, security, performance, test
	Enabled     bool   `toml:"enabled"`
	Severity    string `toml:"severity"` // error, warning, info
}

// ReviewTemplateManager 审查模板管理器
type ReviewTemplateManager struct {
	templates map[string]*ReviewTemplate
	workingDir string
}

// NewReviewTemplateManager 创建审查模板管理器
func NewReviewTemplateManager(workingDir string) *ReviewTemplateManager {
	m := &ReviewTemplateManager{
		templates: make(map[string]*ReviewTemplate),
		workingDir: workingDir,
	}
	m.loadBuiltinTemplates()
	m.loadCustomTemplates()
	return m
}

// loadBuiltinTemplates 加载内置模板
func (m *ReviewTemplateManager) loadBuiltinTemplates() {
	// 代码风格模板
	m.templates["style"] = &ReviewTemplate{
		Name:        "代码风格",
		Description: "检查代码风格和规范",
		Rules: []ReviewRule{
			{ID: "style-001", Name: "命名规范", Description: "检查变量、函数、类命名是否符合规范", Category: "style", Enabled: true, Severity: "warning"},
			{ID: "style-002", Name: "代码格式", Description: "检查代码格式是否符合规范", Category: "style", Enabled: true, Severity: "warning"},
			{ID: "style-003", Name: "注释规范", Description: "检查注释是否符合规范", Category: "style", Enabled: true, Severity: "info"},
			{ID: "style-004", Name: "代码复杂度", Description: "检查代码复杂度是否过高", Category: "style", Enabled: true, Severity: "warning"},
		},
	}

	// 安全检查模板
	m.templates["security"] = &ReviewTemplate{
		Name:        "安全检查",
		Description: "检查代码安全问题",
		Rules: []ReviewRule{
			{ID: "sec-001", Name: "SQL 注入", Description: "检查是否存在 SQL 注入风险", Category: "security", Enabled: true, Severity: "error"},
			{ID: "sec-002", Name: "XSS 攻击", Description: "检查是否存在 XSS 攻击风险", Category: "security", Enabled: true, Severity: "error"},
			{ID: "sec-003", Name: "密钥泄露", Description: "检查是否存在密钥泄露风险", Category: "security", Enabled: true, Severity: "error"},
			{ID: "sec-004", Name: "路径遍历", Description: "检查是否存在路径遍历风险", Category: "security", Enabled: true, Severity: "error"},
			{ID: "sec-005", Name: "命令注入", Description: "检查是否存在命令注入风险", Category: "security", Enabled: true, Severity: "error"},
		},
	}

	// 性能检查模板
	m.templates["performance"] = &ReviewTemplate{
		Name:        "性能检查",
		Description: "检查代码性能问题",
		Rules: []ReviewRule{
			{ID: "perf-001", Name: "循环嵌套", Description: "检查是否存在过深的循环嵌套", Category: "performance", Enabled: true, Severity: "warning"},
			{ID: "perf-002", Name: "内存泄漏", Description: "检查是否存在内存泄漏风险", Category: "performance", Enabled: true, Severity: "warning"},
			{ID: "perf-003", Name: "N+1 查询", Description: "检查是否存在 N+1 查询问题", Category: "performance", Enabled: true, Severity: "warning"},
			{ID: "perf-004", Name: "不必要的拷贝", Description: "检查是否存在不必要的拷贝", Category: "performance", Enabled: true, Severity: "info"},
		},
	}

	// 测试检查模板
	m.templates["test"] = &ReviewTemplate{
		Name:        "测试检查",
		Description: "检查测试覆盖和质量",
		Rules: []ReviewRule{
			{ID: "test-001", Name: "测试覆盖", Description: "检查测试是否覆盖变更", Category: "test", Enabled: true, Severity: "warning"},
			{ID: "test-002", Name: "测试质量", Description: "检查测试质量", Category: "test", Enabled: true, Severity: "warning"},
			{ID: "test-003", Name: "边界测试", Description: "检查是否测试边界情况", Category: "test", Enabled: true, Severity: "info"},
		},
	}
}

// loadCustomTemplates 加载自定义模板
func (m *ReviewTemplateManager) loadCustomTemplates() {
	templateDir := filepath.Join(m.workingDir, ".alaric", "review-templates")
	if _, err := os.Stat(templateDir); os.IsNotExist(err) {
		return
	}

	entries, err := os.ReadDir(templateDir)
	if err != nil {
		return
	}

	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".toml" {
			continue
		}

		templatePath := filepath.Join(templateDir, entry.Name())
		var template ReviewTemplate
		if _, err := toml.DecodeFile(templatePath, &template); err != nil {
			continue
		}

		name := entry.Name()[:len(entry.Name())-5] // remove .toml
		m.templates[name] = &template
	}
}

// GetTemplate 获取模板
func (m *ReviewTemplateManager) GetTemplate(name string) (*ReviewTemplate, error) {
	template, ok := m.templates[name]
	if !ok {
		return nil, fmt.Errorf("template not found: %s", name)
	}
	return template, nil
}

// ListTemplates 列出所有模板
func (m *ReviewTemplateManager) ListTemplates() map[string]*ReviewTemplate {
	return m.templates
}

// GetRules 获取所有启用的规则
func (m *ReviewTemplateManager) GetRules(templateName string) ([]ReviewRule, error) {
	template, err := m.GetTemplate(templateName)
	if err != nil {
		return nil, err
	}

	var rules []ReviewRule
	for _, rule := range template.Rules {
		if rule.Enabled {
			rules = append(rules, rule)
		}
	}
	return rules, nil
}
