package permission

import (
	"path"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/alaric-ai/alaric/internal/types"
)

// ============================================================================
// 权限系统 — 通配符匹配 + 三级行为 + 多源规则合并
// 参考: Claude Code 权限系统 (permissions.ts + bashPermissions.ts)
// ============================================================================

// RuleSource 规则来源
type RuleSource string

const (
	SourceUserSettings    RuleSource = "user_settings"
	SourceProjectSettings RuleSource = "project_settings"
	SourceCLIArg          RuleSource = "cli_arg"
	SourceCommand         RuleSource = "command"
	SourceSession         RuleSource = "session"
)

// Engine 权限引擎
type Engine struct {
	rules map[string][]types.PermissionRule // key: tool_name
	mode  types.PermissionMode
}

// NewEngine 创建权限引擎
func NewEngine(mode types.PermissionMode) *Engine {
	return &Engine{
		rules: make(map[string][]types.PermissionRule),
		mode:  mode,
	}
}

// SetMode updates the permission mode at runtime (e.g. when settings change).
func (e *Engine) SetMode(mode types.PermissionMode) {
	e.mode = mode
}

// AddRule 添加权限规则
func (e *Engine) AddRule(rule types.PermissionRule) {
	e.rules[rule.ToolName] = append(e.rules[rule.ToolName], rule)
}

// AddRules 批量添加规则
func (e *Engine) AddRules(rules []types.PermissionRule) {
	for _, rule := range rules {
		e.AddRule(rule)
	}
}

// ============================================================================
// Check — 核心权限检查
// 参考: Claude Code bashToolHasPermission() 完整管线
// ============================================================================

// Check 检查工具是否可执行
// 输入: tool_name, input_value（命令路径或文件路径的字符串表示）
func (e *Engine) Check(toolName string, input string, toolCtx types.ToolContext) types.PermissionDecision {
	// 0. 绕过权限模式 — 所有操作自动允许
	if e.mode == types.ModeBypass {
		return types.PermissionDecision{Behavior: "allow", Reason: "bypass_permissions mode"}
	}

	// 1. 规划模式 — 只允许只读操作
	if e.mode == types.ModePlan {
		return e.checkPlanMode(toolName)
	}

	// 1.5 accept_edits 模式 — 自动允许文件编辑类工具，命令仍走规则/确认
	if e.mode == types.ModeAcceptEdits && isEditTool(toolName) {
		return types.PermissionDecision{Behavior: "allow", Reason: "accept_edits mode"}
	}

	// 1.6 auto 模式 — 自动允许只读和安全工具，其他走规则/确认
	if e.mode == types.ModeAuto {
		if isReadOnlyTool(toolName) {
			return types.PermissionDecision{Behavior: "allow", Reason: "auto mode: read-only tool"}
		}
		if isEditTool(toolName) {
			return types.PermissionDecision{Behavior: "allow", Reason: "auto mode: edit tool"}
		}
	}

	// 2. 检查 deny 规则 — 最高优先级
	rules, hasRules := e.rules[toolName]
	if hasRules {
		decision := e.matchRules(rules, input)
		if decision != nil {
			return *decision
		}
	}

	// 3. 自定义规则检查（来自 ToolContext）
	if toolCtx.Permissions != nil {
		decision := e.matchCustomRules(toolName, input, toolCtx.Permissions)
		if decision != nil {
			return *decision
		}
	}

	// 4. 默认行为 — 询问用户
	if e.mode == types.ModeDontAsk {
		return types.PermissionDecision{Behavior: "deny", Reason: "no matching rule in dont_ask mode"}
	}
	return types.PermissionDecision{Behavior: "ask", Reason: "no matching permission rule"}
}

func isEditTool(toolName string) bool {
	switch toolName {
	case "write", "edit", "patch":
		return true
	default:
		return false
	}
}

func isReadOnlyTool(toolName string) bool {
	switch toolName {
	case "read", "grep", "glob", "ls", "ast", "web_search", "web_fetch",
		"git_status", "git_diff", "git_log":
		return true
	default:
		return false
	}
}

// matchRules 匹配规则列表
func (e *Engine) matchRules(rules []types.PermissionRule, input string) *types.PermissionDecision {
	// 先收集所有匹配的规则，按优先级: deny > ask > allow
	var denyMatches []types.PermissionRule
	var askMatches []types.PermissionRule
	var allowMatches []types.PermissionRule

	for _, rule := range rules {
		if !matchWildcard(input, rule.Pattern) {
			continue
		}
		switch rule.Behavior {
		case "deny":
			denyMatches = append(denyMatches, rule)
		case "ask":
			askMatches = append(askMatches, rule)
		case "allow":
			allowMatches = append(allowMatches, rule)
		}
	}

	// deny 优先级最高
	if len(denyMatches) > 0 {
		return &types.PermissionDecision{
			Behavior: "deny",
			Reason:   "matched deny rule: " + denyMatches[0].Pattern,
			Rule:     denyMatches[0].Pattern,
		}
	}
	if len(askMatches) > 0 {
		return &types.PermissionDecision{
			Behavior: "ask",
			Reason:   "matched ask rule: " + askMatches[0].Pattern,
			Rule:     askMatches[0].Pattern,
		}
	}
	if len(allowMatches) > 0 {
		return &types.PermissionDecision{
			Behavior: "allow",
			Reason:   "matched allow rule: " + allowMatches[0].Pattern,
			Rule:     allowMatches[0].Pattern,
		}
	}
	return nil
}

// matchCustomRules 匹配 ToolContext 中的自定义规则
func (e *Engine) matchCustomRules(toolName string, input string, pc *types.PermissionContext) *types.PermissionDecision {
	// 合并所有自定义规则: deny > ask > allow 按优先级
	allRules := make([]types.PermissionRule, 0)
	if pc.AlwaysDenyRules != nil {
		allRules = append(allRules, pc.AlwaysDenyRules[toolName]...)
	}
	if pc.AlwaysAskRules != nil {
		allRules = append(allRules, pc.AlwaysAskRules[toolName]...)
	}
	if pc.AlwaysAllowRules != nil {
		allRules = append(allRules, pc.AlwaysAllowRules[toolName]...)
	}
	return e.matchRules(allRules, input)
}

// checkPlanMode 规划模式 — 只允许只读操作
func (e *Engine) checkPlanMode(toolName string) types.PermissionDecision {
	readOnlyTools := map[string]bool{
		"read": true, "view": true, "grep": true, "glob": true,
		"ls": true, "list": true, "web_search": true, "web_fetch": true,
		"lsp_diagnostics": true, "lsp_references": true, "lsp_definition": true, "lsp_hover": true,
		"task": true, "question": true,
	}
	if readOnlyTools[toolName] {
		return types.PermissionDecision{Behavior: "allow", Reason: "read-only in plan mode"}
	}
	return types.PermissionDecision{Behavior: "deny", Reason: "write operations not allowed in plan mode"}
}

// ============================================================================
// matchWildcard — 通配符匹配核心算法
// 参考: Claude Code matchWildcardPattern()
// ============================================================================

// matchWildcard 通配符匹配
// 支持三种模式:
//  1. 精确匹配: "npm install" === "npm install"
//  2. 前缀匹配: "npm *" 匹配 "npm install"、"npm run test"
//  3. 通配符匹配: "npm run *" 匹配 "npm run test"、"npm run build"
//  4. filepath.Match 风格: "*.go" 匹配 "main.go"
func matchWildcard(input, pattern string) bool {
	input = strings.TrimSpace(input)
	pattern = strings.TrimSpace(pattern)

	// 1. 精确匹配
	if input == pattern {
		return true
	}

	// 2. 前缀匹配（pattern 以 * 结尾，且 input 不含命令操作符）
	if strings.HasSuffix(pattern, "*") {
		prefix := strings.TrimSuffix(pattern, "*")
		if strings.HasPrefix(input, prefix) && !isCompoundCommand(input) {
			return true
		}
	}

	// 3. filepath.Match 风格的 glob 匹配
	if matchGlob(input, pattern) {
		return true
	}

	return false
}

func matchGlob(input, pattern string) bool {
	input = filepath.ToSlash(input)
	pattern = filepath.ToSlash(pattern)

	if matched, err := path.Match(pattern, input); err == nil && matched {
		return true
	}
	if !strings.Contains(pattern, "/") {
		if matched, err := path.Match(pattern, path.Base(input)); err == nil && matched {
			return true
		}
	}
	if strings.Contains(pattern, "**") {
		return globstarMatch(input, pattern)
	}
	return false
}

func globstarMatch(input, pattern string) bool {
	var b strings.Builder
	b.WriteString("^")
	for i := 0; i < len(pattern); i++ {
		switch pattern[i] {
		case '*':
			if i+1 < len(pattern) && pattern[i+1] == '*' {
				b.WriteString(".*")
				i++
			} else {
				b.WriteString("[^/]*")
			}
		case '?':
			b.WriteString("[^/]")
		default:
			b.WriteString(regexp.QuoteMeta(string(pattern[i])))
		}
	}
	b.WriteString("$")
	matched, err := regexp.MatchString(b.String(), input)
	return err == nil && matched
}

// isCompoundCommand 检测是否为复合命令（含 &&, ||, ;, |）
// 参考: Claude Code 复合命令保护
func isCompoundCommand(input string) bool {
	// 简单启发式：包含这些符号且不在引号内
	operators := []string{"&&", "||", ";", "|"}
	for _, op := range operators {
		if strings.Contains(input, op) {
			return true
		}
	}
	return false
}

// ============================================================================
// BuildPermissionString — 构建权限输入字符串
// 参考: Claude Code "ToolName(args)" 格式
// ============================================================================

// BuildPermissionString 构建权限匹配用的输入字符串
// 格式: "Bash(npm install)"、"Read(src/main.go)"
func BuildPermissionString(toolName string, args ...string) string {
	return toolName + "(" + strings.Join(args, " ") + ")"
}

// ============================================================================
// 内置权限规则 — 常见场景的预定义规则
// ============================================================================

// DefaultDenyRules 默认禁止规则
func DefaultDenyRules() []types.PermissionRule {
	rules := []types.PermissionRule{
		{ToolName: "bash", Pattern: "rm -rf /*", Behavior: "deny", Source: "system"},
		{ToolName: "bash", Pattern: "sudo *", Behavior: "deny", Source: "system"},
		{ToolName: "bash", Pattern: "chmod 777 *", Behavior: "deny", Source: "system"},
	}
	sensitivePatterns := []string{
		".env", ".env.*", "*/.env", "*/.env.*",
		".ssh/*", "*/.ssh/*", "*/etc/passwd", "*/etc/shadow",
	}
	for _, tool := range []string{"write", "edit", "patch"} {
		for _, pattern := range sensitivePatterns {
			rules = append(rules, types.PermissionRule{
				ToolName: tool,
				Pattern:  pattern,
				Behavior: "deny",
				Source:   "system",
			})
		}
	}
	return rules
}

// DefaultAllowRules 默认允许规则（只读操作）
func DefaultAllowRules() []types.PermissionRule {
	return []types.PermissionRule{
		{ToolName: "read", Pattern: "*", Behavior: "allow", Source: "system"},
		{ToolName: "grep", Pattern: "*", Behavior: "allow", Source: "system"},
		{ToolName: "glob", Pattern: "*", Behavior: "allow", Source: "system"},
		{ToolName: "ls", Pattern: "*", Behavior: "allow", Source: "system"},
		{ToolName: "web_search", Pattern: "*", Behavior: "allow", Source: "system"},
		{ToolName: "web_fetch", Pattern: "*", Behavior: "allow", Source: "system"},
	}
}

// SafeGitRules Git 安全操作的允许规则
func SafeGitRules() []types.PermissionRule {
	return []types.PermissionRule{
		{ToolName: "bash", Pattern: "git status", Behavior: "allow", Source: "default"},
		{ToolName: "bash", Pattern: "git diff *", Behavior: "allow", Source: "default"},
		{ToolName: "bash", Pattern: "git log *", Behavior: "allow", Source: "default"},
		{ToolName: "bash", Pattern: "git branch *", Behavior: "allow", Source: "default"},
	}
}

// SafeNpmRules npm 安全操作的允许规则
func SafeNpmRules() []types.PermissionRule {
	return []types.PermissionRule{
		{ToolName: "bash", Pattern: "npm test *", Behavior: "allow", Source: "default"},
		{ToolName: "bash", Pattern: "npm run *", Behavior: "allow", Source: "default"},
		{ToolName: "bash", Pattern: "npm ls *", Behavior: "allow", Source: "default"},
		{ToolName: "bash", Pattern: "npm list *", Behavior: "allow", Source: "default"},
	}
}

// SafeBuildRules 常见只读/测试类开发命令的允许规则
func SafeBuildRules() []types.PermissionRule {
	return []types.PermissionRule{
		{ToolName: "bash", Pattern: "go test *", Behavior: "allow", Source: "default"},
		{ToolName: "bash", Pattern: "go test", Behavior: "allow", Source: "default"},
		{ToolName: "bash", Pattern: "go vet *", Behavior: "allow", Source: "default"},
		{ToolName: "bash", Pattern: "go list *", Behavior: "allow", Source: "default"},
		{ToolName: "bash", Pattern: "cargo test *", Behavior: "allow", Source: "default"},
		{ToolName: "bash", Pattern: "cargo check *", Behavior: "allow", Source: "default"},
		{ToolName: "bash", Pattern: "pytest *", Behavior: "allow", Source: "default"},
		{ToolName: "bash", Pattern: "python -m pytest *", Behavior: "allow", Source: "default"},
	}
}
