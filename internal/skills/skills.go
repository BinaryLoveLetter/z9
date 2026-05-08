package skills

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// ============================================================================
// Skills 系统 — 可复用团队规范
// 参考: Codex core-skills (loader.rs + manager.rs + render.rs)
// ============================================================================

// Scope 技能作用域
type Scope int

const (
	ScopeSystem  Scope = iota // 最高优先级（系统内置）
	ScopeAdmin                // 管理员级
	ScopeProject              // 项目级
	ScopeUser                 // 用户级（最低优先级）
)

func (s Scope) String() string {
	switch s {
	case ScopeSystem:
		return "system"
	case ScopeAdmin:
		return "admin"
	case ScopeProject:
		return "project"
	case ScopeUser:
		return "user"
	}
	return "unknown"
}

// ============================================================================
// Skill 定义
// ============================================================================

// Skill 技能定义
type Skill struct {
	Name        string            `json:"name"`
	Path        string            `json:"path"`
	Scope       Scope             `json:"scope"`
	Description string            `json:"description"`
	Content     string            `json:"content"`     // skill.md 完整内容
	WhenToUse   string            `json:"when_to_use"` // 何时使用
	Tools       []string          `json:"tools"`       // 需要的工具列表
	Metadata    map[string]string `json:"metadata"`    // 额外元数据
}

// ============================================================================
// Loader — BFS 扫描技能目录
// ============================================================================

const maxScanDepth = 6
const maxSkillsDirsPerRoot = 2000

// Loader 技能加载器
type Loader struct {
	roots []string
}

// NewLoader 创建加载器
func NewLoader(roots []string) *Loader {
	return &Loader{roots: roots}
}

// Load 加载所有技能
func (l *Loader) Load() ([]Skill, error) {
	var allSkills []Skill

	for _, root := range l.roots {
		skills, err := l.scanRoot(root)
		if err != nil {
			continue // 不存在的目录静默跳过
		}
		allSkills = append(allSkills, skills...)
	}

	return allSkills, nil
}

// scanRoot BFS 扫描一个根目录
func (l *Loader) scanRoot(root string) ([]Skill, error) {
	var skills []Skill
	dirCount := 0

	// BFS 遍历
	queue := []string{root}
	depth := 0

	for len(queue) > 0 && depth < maxScanDepth {
		var nextQueue []string
		for _, dir := range queue {
			dirCount++
			if dirCount > maxSkillsDirsPerRoot {
				return skills, nil
			}

			entries, err := os.ReadDir(dir)
			if err != nil {
				continue
			}

			for _, entry := range entries {
				fullPath := filepath.Join(dir, entry.Name())

				if entry.IsDir() {
					// 跳过隐藏目录
					if strings.HasPrefix(entry.Name(), ".") {
						continue
					}
					nextQueue = append(nextQueue, fullPath)
					continue
				}

				// 查找 skill.md
				if entry.Name() == "skill.md" {
					skill, err := l.parseSkillFile(fullPath, dir)
					if err == nil {
						skills = append(skills, *skill)
					}
				}
			}
		}

		queue = nextQueue
		depth++
	}

	return skills, nil
}

// parseSkillFile 解析 skill.md 文件
func (l *Loader) parseSkillFile(filePath, dirPath string) (*Skill, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, err
	}

	content := string(data)
	frontMatter, body := parseFrontMatter(content)

	skill := &Skill{
		Name:        filepath.Base(dirPath),
		Path:        dirPath,
		Scope:       ScopeProject,
		Description: frontMatter["description"],
		Content:     body,
		WhenToUse:   frontMatter["when_to_use"],
		Metadata:    frontMatter,
	}

	if tools, ok := frontMatter["tools"]; ok {
		skill.Tools = strings.Split(tools, ",")
		for i := range skill.Tools {
			skill.Tools[i] = strings.TrimSpace(skill.Tools[i])
		}
	}

	return skill, nil
}

// ============================================================================
// Front Matter 解析 — YAML 风格
// ============================================================================

func parseFrontMatter(content string) (map[string]string, string) {
	meta := make(map[string]string)

	lines := strings.Split(content, "\n")
	if len(lines) < 3 {
		return meta, content
	}

	if strings.TrimSpace(lines[0]) != "---" {
		return meta, content
	}

	// 查找结束 ---
	endIdx := -1
	for i := 1; i < len(lines); i++ {
		if strings.TrimSpace(lines[i]) == "---" {
			endIdx = i
			break
		}
	}

	if endIdx == -1 {
		return meta, content
	}

	// 解析 YAML 风格的 key: value
	for i := 1; i < endIdx; i++ {
		line := strings.TrimSpace(lines[i])
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, ":", 2)
		if len(parts) == 2 {
			key := strings.TrimSpace(parts[0])
			val := strings.TrimSpace(parts[1])
			meta[key] = val
		}
	}

	// 返回 body（front matter 之后的内容）
	body := strings.Join(lines[endIdx+1:], "\n")
	return meta, body
}

// ============================================================================
// Renderer — 预算感知的渲染器
// ============================================================================

// Budget 预算
type Budget struct {
	Total int    // 总预算（字符数）
	Used  int    // 已使用
	Unit  string // "characters" | "tokens"
}

// NewBudget 创建预算
func NewBudget(total int) Budget {
	return Budget{Total: total, Unit: "characters"}
}

// Remaining 剩余预算
func (b Budget) Remaining() int {
	return b.Total - b.Used
}

// Consume 消费预算
func (b *Budget) Consume(n int) {
	b.Used += n
}

// RenderItem 渲染项
type RenderItem struct {
	Skill      *Skill
	Rendered   string
	BudgetUsed int
}

// Renderer 技能渲染器
type Renderer struct {
	budget Budget
}

// NewRenderer 创建渲染器
func NewRenderer(budget Budget) *Renderer {
	return &Renderer{budget: budget}
}

// Render 渲染技能列表为 prompt 注入文本
// 按 Scope 优先级排序，高优先级先分配预算
func (r *Renderer) Render(skills []Skill) string {
	// 1. 按 Scope 排序
	sorted := make([]Skill, len(skills))
	copy(sorted, skills)
	sortByScope(sorted)

	// 2. 逐技能分配预算
	var items []RenderItem
	for i := range sorted {
		skill := &sorted[i]

		// 预算检查
		minNeeded := len(skill.Description) + len(skill.Content) + 100
		if r.budget.Remaining() < minNeeded {
			break
		}

		// 渲染技能文本
		text := r.renderSkill(skill)
		textLen := len(text)
		if textLen > r.budget.Remaining() {
			text = text[:r.budget.Remaining()] + "..."
			textLen = len(text)
		}

		items = append(items, RenderItem{
			Skill:      skill,
			Rendered:   text,
			BudgetUsed: textLen,
		})
		r.budget.Consume(textLen)
	}

	// 3. 拼接最终文本
	var sb strings.Builder
	sb.WriteString("\n[可用技能]\n")
	if len(items) == 0 {
		sb.WriteString("无可用技能\n")
		return ""
	}

	for _, item := range items {
		sb.WriteString(fmt.Sprintf("\n## %s\n", item.Skill.Name))
		sb.WriteString(item.Skill.Description + "\n")
		if item.Skill.WhenToUse != "" {
			sb.WriteString(fmt.Sprintf("使用场景: %s\n", item.Skill.WhenToUse))
		}
		sb.WriteString("\n---\n")
		sb.WriteString(item.Skill.Content + "\n")
	}

	sb.WriteString(fmt.Sprintf("\n[技能预算: %d/%d 字符]\n", r.budget.Used, r.budget.Total))
	return sb.String()
}

func (r *Renderer) renderSkill(skill *Skill) string {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("\n## %s\n", skill.Name))
	sb.WriteString(skill.Description + "\n")
	if skill.WhenToUse != "" {
		sb.WriteString(fmt.Sprintf("使用场景: %s\n", skill.WhenToUse))
	}
	if len(skill.Tools) > 0 {
		sb.WriteString(fmt.Sprintf("工具: %s\n", strings.Join(skill.Tools, ", ")))
	}
	sb.WriteString("\n" + skill.Content)
	return sb.String()
}

// ============================================================================
// sortByScope — 按 Scope 优先级排序
// ============================================================================

func sortByScope(skills []Skill) {
	// System(0) > Admin(1) > Project(2) > User(3)
	scopeOrder := map[Scope]int{
		ScopeSystem:  0,
		ScopeAdmin:   1,
		ScopeProject: 2,
		ScopeUser:    3,
	}

	// 冒泡排序（简单，skills 数量通常 < 50）
	n := len(skills)
	for i := 0; i < n; i++ {
		for j := 0; j < n-i-1; j++ {
			if scopeOrder[skills[j].Scope] > scopeOrder[skills[j+1].Scope] {
				skills[j], skills[j+1] = skills[j+1], skills[j]
			}
		}
	}
}

// ============================================================================
// Injector — 注入到 system prompt
// ============================================================================

// Injector 技能注入器
type Injector struct {
	renderer *Renderer
	loader   *Loader
}

// NewInjector 创建注入器
func NewInjector(roots []string, budget int) *Injector {
	return &Injector{
		renderer: NewRenderer(NewBudget(budget)),
		loader:   NewLoader(roots),
	}
}

// BuildPrompt 构建技能注入文本
func (inj *Injector) BuildPrompt() string {
	skills, err := inj.loader.Load()
	if err != nil || len(skills) == 0 {
		return ""
	}
	return inj.renderer.Render(skills)
}

// ============================================================================
// Manager — 技能管理器（缓存 + 监控）
// ============================================================================

// Manager 技能管理器
type Manager struct {
	loader   *Loader
	renderer *Renderer
	cache    []Skill
}

// NewManager 创建管理器
func NewManager(roots []string, budget int) *Manager {
	return &Manager{
		loader:   NewLoader(roots),
		renderer: NewRenderer(NewBudget(budget)),
	}
}

// Reload 重新加载
func (m *Manager) Reload() error {
	skills, err := m.loader.Load()
	if err != nil {
		return err
	}
	m.cache = skills
	return nil
}

// GetPrompt 获取 prompt 注入文本
func (m *Manager) GetPrompt() string {
	if len(m.cache) == 0 {
		m.Reload()
	}
	return m.renderer.Render(m.cache)
}

// List 列出所有技能
func (m *Manager) List() []Skill {
	if len(m.cache) == 0 {
		m.Reload()
	}
	return m.cache
}
