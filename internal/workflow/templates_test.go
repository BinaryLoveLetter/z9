package workflow

import (
	"strings"
	"testing"
)

func TestNewWorkflowTemplateManager_BuiltinCount(t *testing.T) {
	m := NewWorkflowTemplateManager()
	templates := m.ListTemplates()
	if len(templates) != 8 {
		t.Errorf("内置模板数量 = %d, want 8", len(templates))
	}
}

func TestGetTemplate_Known(t *testing.T) {
	m := NewWorkflowTemplateManager()
	tpl, err := m.GetTemplate("code-review")
	if err != nil {
		t.Fatalf("GetTemplate(code-review) 出错: %v", err)
	}
	if tpl.Name != "代码审查" {
		t.Errorf("Name = %q, want %q", tpl.Name, "代码审查")
	}
}

func TestGetTemplate_Unknown(t *testing.T) {
	m := NewWorkflowTemplateManager()
	_, err := m.GetTemplate("nonexistent")
	if err == nil {
		t.Error("不存在的模板应返回错误")
	}
}

func TestListTemplates(t *testing.T) {
	m := NewWorkflowTemplateManager()
	templates := m.ListTemplates()
	expectedNames := []string{"code-review", "test-generate", "dependency-update",
		"security-scan", "doc-generate", "git-commit", "refactor", "performance"}
	for _, name := range expectedNames {
		if _, ok := templates[name]; !ok {
			t.Errorf("缺少内置模板: %s", name)
		}
	}
}

func TestSearchTemplates_Security(t *testing.T) {
	m := NewWorkflowTemplateManager()
	results := m.SearchTemplates("security")
	names := make(map[string]bool)
	for _, r := range results {
		names[r.Name] = true
	}
	if !names["代码审查"] && !names["安全扫描"] {
		t.Errorf("搜索 security 应匹配安全相关模板，实际: %v", names)
	}
}

func TestSearchTemplates_CaseInsensitive(t *testing.T) {
	m := NewWorkflowTemplateManager()
	results := m.SearchTemplates("SECURITY")
	if len(results) == 0 {
		t.Error("大小写不敏感搜索 SECURITY 应有结果")
	}
}

func TestSearchTemplates_NoMatch(t *testing.T) {
	m := NewWorkflowTemplateManager()
	results := m.SearchTemplates("nonexistent_keyword_xyz")
	if len(results) != 0 {
		t.Errorf("无匹配搜索应返回空，实际返回 %d 个", len(results))
	}
}

func TestSearchTemplates_Generate(t *testing.T) {
	m := NewWorkflowTemplateManager()
	results := m.SearchTemplates("generate")
	if len(results) < 2 {
		t.Errorf("搜索 generate 应匹配多个模板，实际 %d 个", len(results))
	}
}

func TestContainsKeyword_CaseInsensitive(t *testing.T) {
	if !containsKeyword("Hello World", "hello") {
		t.Error("containsKeyword 应大小写不敏感")
	}
}

func TestContainsKeyword_Chinese(t *testing.T) {
	if !containsKeyword("代码审查", "审查") {
		t.Error("containsKeyword 应支持中文匹配")
	}
}

func TestContainsKeyword_NoMatch(t *testing.T) {
	if containsKeyword("Hello", "xyz") {
		t.Error("不匹配时应返回 false")
	}
}

func TestFormatTemplate(t *testing.T) {
	m := NewWorkflowTemplateManager()
	tpl, _ := m.GetTemplate("code-review")
	output := FormatTemplate(tpl)
	if !strings.Contains(output, "工作流:") {
		t.Error("FormatTemplate 输出应包含 '工作流:'")
	}
	if !strings.Contains(output, "步骤:") {
		t.Error("FormatTemplate 输出应包含 '步骤:'")
	}
	if !strings.Contains(output, "标签:") {
		t.Error("FormatTemplate 输出应包含 '标签:'")
	}
}

func TestFormatTemplateList(t *testing.T) {
	m := NewWorkflowTemplateManager()
	templates := m.ListTemplates()
	output := FormatTemplateList(templates)
	if !strings.Contains(output, "可用工作流模板:") {
		t.Error("FormatTemplateList 输出应包含标题")
	}
	if !strings.Contains(output, "code-review") {
		t.Error("FormatTemplateList 输出应包含模板名称")
	}
}

func TestRows(t *testing.T) {
	m := NewWorkflowTemplateManager()
	tpl, _ := m.GetTemplate("code-review")
	rows := tpl.Rows()
	if len(rows) != len(tpl.Steps) {
		t.Errorf("Rows() 返回 %d 步，Steps 有 %d 步", len(rows), len(tpl.Steps))
	}
	for i, step := range rows {
		if step.Tool == "" {
			t.Errorf("第 %d 步的 Tool 为空", i+1)
		}
	}
}

func TestBuiltinTemplates_DataIntegrity(t *testing.T) {
	m := NewWorkflowTemplateManager()
	templates := m.ListTemplates()
	for name, tpl := range templates {
		if tpl.Name == "" {
			t.Errorf("模板 %q 的 Name 为空", name)
		}
		if tpl.Description == "" {
			t.Errorf("模板 %q 的 Description 为空", name)
		}
		if len(tpl.Steps) == 0 {
			t.Errorf("模板 %q 的 Steps 为空", name)
		}
		for j, step := range tpl.Steps {
			if step.Name == "" {
				t.Errorf("模板 %q 第 %d 步的 Name 为空", name, j+1)
			}
			if step.Tool == "" {
				t.Errorf("模板 %q 第 %d 步的 Tool 为空", name, j+1)
			}
		}
	}
}

func TestBuiltinTemplates_NoDuplicateNames(t *testing.T) {
	m := NewWorkflowTemplateManager()
	templates := m.ListTemplates()
	seen := make(map[string]bool)
	for name := range templates {
		if seen[name] {
			t.Errorf("重复的模板名称: %s", name)
		}
		seen[name] = true
	}
}
