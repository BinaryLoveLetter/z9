package review

import (
	"os"
	"path/filepath"
	"testing"
)

func TestNewReviewTemplateManager_BuiltinCount(t *testing.T) {
	m := NewReviewTemplateManager(t.TempDir())
	templates := m.ListTemplates()
	if len(templates) < 4 {
		t.Errorf("内置模板数量 = %d, 至少应有 4 个", len(templates))
	}
}

func TestGetTemplate_Known(t *testing.T) {
	m := NewReviewTemplateManager(t.TempDir())
	tpl, err := m.GetTemplate("security")
	if err != nil {
		t.Fatalf("GetTemplate(security) 出错: %v", err)
	}
	if tpl.Name != "安全检查" {
		t.Errorf("Name = %q, want %q", tpl.Name, "安全检查")
	}
}

func TestGetTemplate_Unknown(t *testing.T) {
	m := NewReviewTemplateManager(t.TempDir())
	_, err := m.GetTemplate("nonexistent")
	if err == nil {
		t.Error("不存在的模板应返回错误")
	}
}

func TestGetRules_OnlyEnabled(t *testing.T) {
	m := NewReviewTemplateManager(t.TempDir())
	rules, err := m.GetRules("style")
	if err != nil {
		t.Fatalf("GetRules 出错: %v", err)
	}
	for _, rule := range rules {
		if !rule.Enabled {
			t.Errorf("GetRules 应只返回启用的规则，发现禁用的: %s", rule.ID)
		}
	}
}

func TestGetRules_UnknownTemplate(t *testing.T) {
	m := NewReviewTemplateManager(t.TempDir())
	_, err := m.GetRules("nonexistent")
	if err == nil {
		t.Error("不存在的模板应返回错误")
	}
}

func TestLoadCustomTemplates_NonexistentDir(t *testing.T) {
	// 工作目录不存在 .alaric/review-templates，不应报错
	m := NewReviewTemplateManager(t.TempDir())
	templates := m.ListTemplates()
	if len(templates) < 4 {
		t.Error("即使无自定义模板，内置模板也应存在")
	}
}

func TestLoadCustomTemplates_WithTOML(t *testing.T) {
	dir := t.TempDir()
	templateDir := filepath.Join(dir, ".alaric", "review-templates")
	if err := os.MkdirAll(templateDir, 0o755); err != nil {
		t.Fatalf("创建目录失败: %v", err)
	}

	customTOML := `
name = "自定义模板"
description = "测试自定义模板"

[[rules]]
id = "custom-001"
name = "自定义规则"
description = "测试规则"
category = "style"
enabled = true
severity = "warning"
`
	if err := os.WriteFile(filepath.Join(templateDir, "custom.toml"), []byte(customTOML), 0o644); err != nil {
		t.Fatalf("写入文件失败: %v", err)
	}

	m := NewReviewTemplateManager(dir)
	tpl, err := m.GetTemplate("custom")
	if err != nil {
		t.Fatalf("应加载自定义模板，出错: %v", err)
	}
	if tpl.Name != "自定义模板" {
		t.Errorf("Name = %q, want %q", tpl.Name, "自定义模板")
	}
}

func TestLoadCustomTemplates_InvalidTOML(t *testing.T) {
	dir := t.TempDir()
	templateDir := filepath.Join(dir, ".alaric", "review-templates")
	if err := os.MkdirAll(templateDir, 0o755); err != nil {
		t.Fatalf("创建目录失败: %v", err)
	}

	// 写入无效 TOML
	if err := os.WriteFile(filepath.Join(templateDir, "bad.toml"), []byte("not valid toml {{{"), 0o644); err != nil {
		t.Fatalf("写入文件失败: %v", err)
	}

	m := NewReviewTemplateManager(dir)
	// 无效 TOML 应被跳过，不应 panic
	_, err := m.GetTemplate("bad")
	if err == nil {
		t.Error("无效 TOML 应被跳过，模板不应存在")
	}
}

func TestBuiltinTemplates_DataIntegrity(t *testing.T) {
	m := NewReviewTemplateManager(t.TempDir())
	templates := m.ListTemplates()
	for name, tpl := range templates {
		if tpl.Name == "" {
			t.Errorf("模板 %q 的 Name 为空", name)
		}
		if tpl.Description == "" {
			t.Errorf("模板 %q 的 Description 为空", name)
		}
		for _, rule := range tpl.Rules {
			if rule.ID == "" {
				t.Errorf("模板 %q 中有规则 ID 为空", name)
			}
			if rule.Name == "" {
				t.Errorf("模板 %q 中规则 %s 的 Name 为空", name, rule.ID)
			}
		}
	}
}
