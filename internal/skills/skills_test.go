package skills

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParseFrontMatter(t *testing.T) {
	content := `---
name: my-skill
description: 这是一个测试技能
when_to_use: 当需要测试时使用
tools: read, write, bash
---
# 技能内容

这是技能的详细说明。
`
	meta, body := parseFrontMatter(content)
	if meta["name"] != "my-skill" {
		t.Errorf("name 应为 my-skill，得到 %s", meta["name"])
	}
	if meta["description"] != "这是一个测试技能" {
		t.Errorf("description 不匹配")
	}
	if meta["when_to_use"] != "当需要测试时使用" {
		t.Errorf("when_to_use 不匹配")
	}
	if !contains(body, "技能内容") {
		t.Error("body 应包含技能内容")
	}
}

func TestParseFrontMatter_NoFrontMatter(t *testing.T) {
	content := "只是普通文本"
	meta, body := parseFrontMatter(content)
	if len(meta) != 0 {
		t.Error("无 front matter 应返回空 map")
	}
	if body != content {
		t.Error("body 应与原始相同")
	}
}

func TestLoader_ScanSkillDir(t *testing.T) {
	tmpDir := t.TempDir()
	skillDir := filepath.Join(tmpDir, "my-skill")
	os.MkdirAll(skillDir, 0755)
	os.WriteFile(filepath.Join(skillDir, "skill.md"), []byte(`---
name: test-skill
description: 测试
---
技能内容
`), 0644)

	loader := NewLoader([]string{tmpDir})
	skills, err := loader.Load()
	if err != nil {
		t.Fatalf("加载失败: %v", err)
	}
	if len(skills) != 1 {
		t.Fatalf("期待 1 个技能，得到 %d", len(skills))
	}
	if skills[0].Name != "test-skill" {
		t.Errorf("skill name 应为 test-skill（front matter 优先），得到 %s", skills[0].Name)
	}
}

func TestLoader_ScanSkillDir_FallbackToDirName(t *testing.T) {
	tmpDir := t.TempDir()
	skillDir := filepath.Join(tmpDir, "my-skill")
	os.MkdirAll(skillDir, 0755)
	os.WriteFile(filepath.Join(skillDir, "skill.md"), []byte(`---
description: 测试
---
技能内容
`), 0644)

	loader := NewLoader([]string{tmpDir})
	skills, err := loader.Load()
	if err != nil {
		t.Fatalf("加载失败: %v", err)
	}
	if len(skills) != 1 {
		t.Fatalf("期待 1 个技能，得到 %d", len(skills))
	}
	if skills[0].Name != "my-skill" {
		t.Errorf("无 name 字段时应 fallback 到目录名 my-skill，得到 %s", skills[0].Name)
	}
}

func TestLoader_SkipHiddenDirs(t *testing.T) {
	tmpDir := t.TempDir()
	hiddenDir := filepath.Join(tmpDir, ".hidden-skill")
	os.MkdirAll(hiddenDir, 0755)
	os.WriteFile(filepath.Join(hiddenDir, "skill.md"), []byte(`---
name: hidden
---
hidden content
`), 0644)

	loader := NewLoader([]string{tmpDir})
	skills, _ := loader.Load()
	if len(skills) != 0 {
		t.Errorf("隐藏目录应被跳过，得到 %d", len(skills))
	}
}

func TestLoader_MultipleRoots(t *testing.T) {
	root1 := t.TempDir()
	root2 := t.TempDir()
	os.MkdirAll(filepath.Join(root1, "skill-a"), 0755)
	os.WriteFile(filepath.Join(root1, "skill-a", "skill.md"), []byte("---\nname: skill-a\n---\n"), 0644)
	os.MkdirAll(filepath.Join(root2, "skill-b"), 0755)
	os.WriteFile(filepath.Join(root2, "skill-b", "skill.md"), []byte("---\nname: skill-b\n---\n"), 0644)

	loader := NewLoader([]string{root1, root2})
	skills, _ := loader.Load()
	if len(skills) != 2 {
		t.Errorf("期待 2 个技能，得到 %d", len(skills))
	}
}

func TestRenderer_ProgressiveDisclosure(t *testing.T) {
	skills := []Skill{
		{Name: "skill1", Scope: ScopeSystem, Description: "系统技能",
			Content: "很长的内容" + string(make([]byte, 5000)), Path: "/tmp/skill1"},
	}
	budget := NewBudget(500)
	renderer := NewRenderer(budget)
	result := renderer.Render(skills)
	if !contains(result, "skill1") {
		t.Error("Progressive Disclosure 模式应包含技能名称")
	}
	if !contains(result, "系统技能") {
		t.Error("Progressive Disclosure 模式应包含描述")
	}
	if contains(result, "很长的内容") {
		t.Error("Progressive Disclosure 模式不应包含完整内容")
	}
}

func TestRenderer_ProgressiveDisclosure_WithFilePath(t *testing.T) {
	skills := []Skill{
		{Name: "my-skill", Description: "测试技能", WhenToUse: "需要时",
			Tools: []string{"read", "bash"}, Path: "/project/.alaric/skills/my-skill"},
	}
	renderer := NewRenderer(NewBudget(1000))
	result := renderer.Render(skills)
	if !contains(result, "my-skill") {
		t.Error("应包含技能名称")
	}
	if !contains(result, "skill.md") {
		t.Error("Progressive Disclosure 模式应包含 skill.md 文件路径")
	}
	if !contains(result, "需要时") {
		t.Error("应包含 when_to_use")
	}
}

func TestRenderer_FullMode(t *testing.T) {
	skills := []Skill{
		{Name: "skill1", Scope: ScopeSystem, Description: "系统技能",
			Content: "详细内容在这里", Path: "/tmp/skill1"},
	}
	budget := NewBudget(5000)
	renderer := NewRenderer(budget)
	result := renderer.RenderFull(skills)
	if !contains(result, "详细内容在这里") {
		t.Error("Full 模式应包含完整内容")
	}
}

func TestRenderer_FullMode_BudgetLimit(t *testing.T) {
	skills := []Skill{
		{Name: "skill1", Scope: ScopeSystem, Description: "系统技能",
			Content: "很长的内容" + string(make([]byte, 5000)), Path: "/tmp/skill1"},
	}
	budget := NewBudget(100)
	renderer := NewRenderer(budget)
	result := renderer.RenderFull(skills)
	if len(result) > 200 {
		t.Errorf("Full 模式渲染结果应受预算限制，长度 %d", len(result))
	}
}

func TestRenderer_EmptySkills(t *testing.T) {
	renderer := NewRenderer(NewBudget(1000))
	result := renderer.Render([]Skill{})
	if result == "" {
		return
	}
	t.Logf("空技能列表输出长度: %d", len(result))
}

func TestSortByScope(t *testing.T) {
	skills := []Skill{
		{Name: "user", Scope: ScopeUser},
		{Name: "project", Scope: ScopeProject},
		{Name: "system", Scope: ScopeSystem},
		{Name: "admin", Scope: ScopeAdmin},
	}
	sortByScope(skills)
	expected := []string{"system", "admin", "project", "user"}
	for i, exp := range expected {
		if skills[i].Name != exp {
			t.Errorf("位置 %d: 期待 %s，得到 %s", i, exp, skills[i].Name)
		}
	}
}

func TestManager_GetPrompt(t *testing.T) {
	tmpDir := t.TempDir()
	os.MkdirAll(filepath.Join(tmpDir, "code-review"), 0755)
	os.WriteFile(filepath.Join(tmpDir, "code-review", "skill.md"), []byte(`---
name: code-review
description: 代码审查技能
---
## Code Review 流程
1. 检查 bug
2. 检查安全
3. 检查性能
`), 0644)

	m := NewManager([]string{tmpDir}, 2000)
	err := m.Reload()
	if err != nil {
		t.Fatalf("Reload 失败: %v", err)
	}

	prompt := m.GetPrompt()
	if !contains(prompt, "code-review") {
		t.Error("prompt 应包含技能名称")
	}
	if !contains(prompt, "代码审查") {
		t.Error("prompt 应包含描述")
	}
}

func TestManager_GetPromptStableAcrossCalls(t *testing.T) {
	tmpDir := t.TempDir()
	os.MkdirAll(filepath.Join(tmpDir, "project-rule"), 0755)
	os.WriteFile(filepath.Join(tmpDir, "project-rule", "skill.md"), []byte(`---
name: project-rule
description: 项目规则
---
始终先阅读项目约定。
`), 0644)

	m := NewManager([]string{tmpDir}, 2000)
	first := m.GetPrompt()
	second := m.GetPrompt()
	if first == "" || second == "" {
		t.Fatalf("prompt should not be empty across calls: first=%q second=%q", first, second)
	}
	if first != second {
		t.Fatalf("prompt should be stable across calls\nfirst=%q\nsecond=%q", first, second)
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && findInString(s, substr))
}

func findInString(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
