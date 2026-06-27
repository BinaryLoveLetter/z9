package permission

import (
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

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
	rules      map[string][]types.PermissionRule // key: tool_name
	mode       types.PermissionMode
	auditMu    sync.Mutex
	auditSeq   int64
	auditLimit int
	auditTrail []PermissionAuditRecord
}

// PermissionAuditRecord is a local, redacted permission decision record.
// It is intentionally in-memory: callers can persist it to an ignored local
// artifact if needed, while the engine avoids writing sensitive values itself.
type PermissionAuditRecord struct {
	Sequence            int64                `json:"sequence"`
	CheckedAt           time.Time            `json:"checked_at"`
	Mode                types.PermissionMode `json:"mode"`
	ToolName            string               `json:"tool_name"`
	Input               string               `json:"input"`
	InputTruncated      bool                 `json:"input_truncated,omitempty"`
	OriginalInputLength int                  `json:"original_input_length"`
	Behavior            string               `json:"behavior"`
	Reason              string               `json:"reason,omitempty"`
	Rule                string               `json:"rule,omitempty"`
	SessionID           string               `json:"session_id,omitempty"`
	AgentID             string               `json:"agent_id,omitempty"`
	CallID              string               `json:"call_id,omitempty"`
}

const defaultAuditLimit = 200

// NewEngine 创建权限引擎
func NewEngine(mode types.PermissionMode) *Engine {
	return &Engine{
		rules:      make(map[string][]types.PermissionRule),
		mode:       mode,
		auditLimit: defaultAuditLimit,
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
	decision := e.check(toolName, input, toolCtx)
	e.appendAuditRecord(toolName, input, toolCtx, decision)
	return decision
}

// RecordAuditDecision appends a redacted audit record for a decision made by a
// caller-owned hard boundary. Use this when the caller has additional local
// checks that are intentionally stricter or more contextual than permission
// wildcard rules, but the decision still needs status/replay visibility.
func (e *Engine) RecordAuditDecision(toolName string, input string, toolCtx types.ToolContext, decision types.PermissionDecision) {
	e.appendAuditRecord(toolName, input, toolCtx, decision)
}

// ReplayAuditRecord reruns permission logic for a prior redacted audit record.
// It does not append another audit entry, so local review can compare the
// historical decision with current rules without changing the trail.
func (e *Engine) ReplayAuditRecord(record PermissionAuditRecord, toolCtx types.ToolContext) types.PermissionDecision {
	return e.check(record.ToolName, record.Input, toolCtx)
}

// AuditTrail returns a stable snapshot of recent permission decisions.
func (e *Engine) AuditTrail() []PermissionAuditRecord {
	if e == nil {
		return nil
	}
	e.auditMu.Lock()
	defer e.auditMu.Unlock()
	out := make([]PermissionAuditRecord, len(e.auditTrail))
	copy(out, e.auditTrail)
	return out
}

// ClearAuditTrail removes local in-memory audit records.
func (e *Engine) ClearAuditTrail() {
	if e == nil {
		return
	}
	e.auditMu.Lock()
	defer e.auditMu.Unlock()
	e.auditTrail = nil
	e.auditSeq = 0
}

// SetAuditLimit changes the number of recent decisions retained in memory.
// A non-positive limit disables retention while keeping Check behavior intact.
func (e *Engine) SetAuditLimit(limit int) {
	if e == nil {
		return
	}
	e.auditMu.Lock()
	defer e.auditMu.Unlock()
	e.auditLimit = limit
	if limit <= 0 {
		e.auditTrail = nil
		return
	}
	if len(e.auditTrail) > limit {
		e.auditTrail = append([]PermissionAuditRecord(nil), e.auditTrail[len(e.auditTrail)-limit:]...)
	}
}

func (e *Engine) check(toolName string, input string, toolCtx types.ToolContext) types.PermissionDecision {
	// 0. 绕过权限模式 — 所有操作自动允许
	if e.mode == types.ModeBypass {
		return types.PermissionDecision{Behavior: "allow", Reason: "bypass_permissions mode"}
	}

	// 0.5 高风险 bash 命令先走系统硬拒绝，避免复合命令落到人工确认。
	if toolName == "bash" {
		if reason := dangerousBashCommandReason(input); reason != "" {
			return types.PermissionDecision{
				Behavior: "deny",
				Reason:   reason,
				Rule:     "system_dangerous_bash",
			}
		}
	}

	// 0.6 文件写入类工具统一拒绝本地私有配置、凭据和密钥文件。
	if isEditTool(toolName) && isSensitivePermissionPath(input) {
		return types.PermissionDecision{
			Behavior: "deny",
			Reason:   "sensitive file path denied",
			Rule:     "system_sensitive_path",
		}
	}

	// 1. 规划模式 — 只允许只读操作
	if e.mode == types.ModePlan {
		return e.checkPlanMode(toolName)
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

	// 3.5 accept_edits 模式 — 自动允许文件编辑类工具，命令仍走规则/确认。
	// deny/ask 规则已在前面处理，因此敏感文件等硬边界仍然优先。
	if e.mode == types.ModeAcceptEdits && isEditTool(toolName) {
		return types.PermissionDecision{Behavior: "allow", Reason: "accept_edits mode"}
	}

	// 3.6 auto 模式 — 自动允许只读和安全工具，其他走规则/确认。
	if e.mode == types.ModeAuto {
		if isReadOnlyTool(toolName) {
			return types.PermissionDecision{Behavior: "allow", Reason: "auto mode: read-only tool"}
		}
		if isEditTool(toolName) {
			return types.PermissionDecision{Behavior: "allow", Reason: "auto mode: edit tool"}
		}
	}

	// 4. 默认行为 — 询问用户
	if e.mode == types.ModeDontAsk {
		return types.PermissionDecision{Behavior: "deny", Reason: "no matching rule in dont_ask mode"}
	}
	return types.PermissionDecision{Behavior: "ask", Reason: "no matching permission rule"}
}

func (e *Engine) appendAuditRecord(toolName, input string, toolCtx types.ToolContext, decision types.PermissionDecision) {
	if e == nil {
		return
	}
	e.auditMu.Lock()
	defer e.auditMu.Unlock()
	if e.auditLimit <= 0 {
		return
	}
	e.auditSeq++
	safeInput, truncated := safeAuditInput(input, 240)
	safeReason, _ := safeAuditInput(decision.Reason, 240)
	safeRule, _ := safeAuditInput(decision.Rule, 240)
	record := PermissionAuditRecord{
		Sequence:            e.auditSeq,
		CheckedAt:           time.Now(),
		Mode:                e.mode,
		ToolName:            toolName,
		Input:               safeInput,
		InputTruncated:      truncated,
		OriginalInputLength: len(input),
		Behavior:            decision.Behavior,
		Reason:              safeReason,
		Rule:                safeRule,
		SessionID:           toolCtx.SessionID,
		AgentID:             toolCtx.AgentID,
		CallID:              toolCtx.CallID,
	}
	e.auditTrail = append(e.auditTrail, record)
	if len(e.auditTrail) > e.auditLimit {
		e.auditTrail = append([]PermissionAuditRecord(nil), e.auditTrail[len(e.auditTrail)-e.auditLimit:]...)
	}
}

var auditSecretPatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?i)bearer\s+[a-z0-9._~+/=-]+`),
	regexp.MustCompile(`(?i)(api[_-]?key|token|password|secret)\s*[:=]\s*[^\s;&|]+`),
	regexp.MustCompile(`sk-[A-Za-z0-9_-]{10,}`),
	regexp.MustCompile(`github_pat_[A-Za-z0-9_]+`),
	regexp.MustCompile(`gh[pousr]_[A-Za-z0-9_]+`),
	regexp.MustCompile(`ya29\.[A-Za-z0-9_-]+`),
	regexp.MustCompile(`xox[baprs]-[A-Za-z0-9-]+`),
}

func safeAuditInput(input string, maxLen int) (string, bool) {
	text := strings.TrimSpace(input)
	text = strings.NewReplacer("\r\n", " ", "\n", " ", "\r", " ", "\t", " ").Replace(text)
	for strings.Contains(text, "  ") {
		text = strings.ReplaceAll(text, "  ", " ")
	}
	for _, pattern := range auditSecretPatterns {
		text = pattern.ReplaceAllStringFunc(text, redactAuditSecretMatch)
	}
	if maxLen > 0 && len(text) > maxLen {
		return text[:maxLen] + "...", true
	}
	return text, false
}

func redactAuditSecretMatch(match string) string {
	lower := strings.ToLower(match)
	separatorIndex := -1
	separator := ""
	for _, sep := range []string{":", "="} {
		if idx := strings.Index(match, sep); idx > 0 {
			if separatorIndex == -1 || idx < separatorIndex {
				separatorIndex = idx
				separator = sep
			}
		}
	}
	if separatorIndex > 0 {
		return strings.TrimSpace(match[:separatorIndex]) + separator + "<redacted>"
	}
	if strings.HasPrefix(lower, "bearer ") {
		return "Bearer <redacted>"
	}
	return "<redacted>"
}

func isEditTool(toolName string) bool {
	switch toolName {
	case "write", "edit", "patch",
		"search_replace", "create_directory", "delete_file", "copy_file", "move_file", "code_generate",
		"format_code", "test_coverage", "batch_rename", "batch_replace", "batch_delete", "batch_copy", "batch_move", "export_to_file":
		return true
	default:
		return false
	}
}

func isSensitivePermissionPath(input string) bool {
	normalized := filepath.ToSlash(strings.Trim(strings.TrimSpace(input), "\"'`"))
	if normalized == "" {
		return false
	}
	segments := strings.Split(normalized, "/")
	for _, segment := range segments {
		name := strings.ToLower(strings.TrimSpace(segment))
		if name == "" || name == "." || name == ".." {
			continue
		}
		switch {
		case name == ".env" || strings.HasPrefix(name, ".env."):
			return true
		case name == ".z9.toml" || name == ".z9.local.toml" || name == ".alaric.toml":
			return true
		case name == ".ssh":
			return true
		case name == "credentials" || name == "credential":
			return true
		case strings.HasPrefix(name, "credentials.") || strings.HasPrefix(name, "credentials-") || strings.HasPrefix(name, "credentials_"):
			return true
		case strings.HasPrefix(name, "credential.") || strings.HasPrefix(name, "credential-") || strings.HasPrefix(name, "credential_"):
			return true
		case name == "secrets.yml" || name == "secrets.yaml":
			return true
		case strings.HasPrefix(name, "service-account") && strings.HasSuffix(name, ".json"):
			return true
		case strings.HasPrefix(name, "service_account") && strings.HasSuffix(name, ".json"):
			return true
		case name == "id_rsa" || name == "id_ed25519" || name == "id_ecdsa":
			return true
		}
		switch path.Ext(name) {
		case ".pem", ".key", ".pkcs12", ".pfx", ".p12":
			return true
		}
	}
	return false
}

// IsSensitivePermissionPath reports whether a path-like value targets local
// private configuration, credential, or key material.
func IsSensitivePermissionPath(input string) bool {
	return isSensitivePermissionPath(input)
}

func isReadOnlyTool(toolName string) bool {
	switch toolName {
	case "read", "grep", "glob", "ls", "ast", "git_status", "git_diff", "git_log":
		return true
	default:
		return false
	}
}

func dangerousBashCommandReason(input string) string {
	for _, segment := range shellCommandSegments(input) {
		fields := shellFields(segment)
		if len(fields) == 0 {
			continue
		}
		command, args := shellCommand(fields)
		if command == "" {
			continue
		}

		switch command {
		case "rm":
			if hasRmRecursiveForce(args) && hasDangerousDeleteTarget(args) {
				return "dangerous recursive delete denied"
			}
		case "rmdir", "rd":
			if hasArg(args, "/s") && hasArg(args, "/q") {
				return "dangerous windows recursive delete denied"
			}
		case "del", "erase":
			if hasArg(args, "/s") && hasArg(args, "/q") {
				return "dangerous windows recursive delete denied"
			}
		case "remove-item":
			if hasArg(args, "-recurse") || hasArg(args, "-r") {
				return "dangerous powershell recursive delete denied"
			}
		case "git":
			if reason := dangerousGitReason(args); reason != "" {
				return reason
			}
		case "bash", "sh":
			if hasAnyArg(args, "-c") {
				return "nested shell execution denied"
			}
		case "cmd":
			if hasAnyArg(args, "/c") {
				return "nested shell execution denied"
			}
		case "powershell", "pwsh":
			if hasAnyArg(args, "-command", "-c", "/c") {
				return "nested shell execution denied"
			}
		case "python", "python3", "py", "node":
			if hasAnyArg(args, "-c", "-e", "--eval", "--exec", "--command") {
				return "inline code execution denied"
			}
		}
	}
	return ""
}

func shellCommandSegments(input string) []string {
	replacer := strings.NewReplacer("\r\n", "\n", "\n", ";", "&&", ";", "||", ";", "|", ";")
	return strings.Split(replacer.Replace(input), ";")
}

func shellFields(segment string) []string {
	rawFields := strings.Fields(strings.TrimSpace(segment))
	fields := make([]string, 0, len(rawFields))
	for _, field := range rawFields {
		token := trimShellToken(field)
		if token != "" {
			fields = append(fields, strings.ToLower(token))
		}
	}
	return fields
}

func trimShellToken(token string) string {
	return strings.Trim(token, " \t\r\n\"'`")
}

func shellCommand(fields []string) (string, []string) {
	index := 0
	if fields[index] == "env" || fields[index] == "command" {
		index++
	}
	for index < len(fields) && isShellAssignment(fields[index]) {
		index++
	}
	if index >= len(fields) {
		return "", nil
	}
	return normalizeShellCommandName(fields[index]), fields[index+1:]
}

func normalizeShellCommandName(command string) string {
	name := path.Base(filepath.ToSlash(strings.TrimSpace(command)))
	for _, ext := range []string{".exe", ".cmd", ".bat"} {
		if strings.HasSuffix(name, ext) {
			return strings.TrimSuffix(name, ext)
		}
	}
	return name
}

func isShellAssignment(token string) bool {
	if strings.HasPrefix(token, "-") {
		return false
	}
	equalsIndex := strings.Index(token, "=")
	return equalsIndex > 0
}

func hasRmRecursiveForce(args []string) bool {
	recursive := false
	force := false
	for _, arg := range args {
		switch arg {
		case "-r", "-R", "--recursive":
			recursive = true
		case "-f", "--force":
			force = true
		default:
			if strings.HasPrefix(arg, "-") && !strings.HasPrefix(arg, "--") {
				flags := strings.TrimLeft(arg, "-")
				recursive = recursive || strings.Contains(flags, "r")
				force = force || strings.Contains(flags, "f")
			}
		}
	}
	return recursive && force
}

func hasDangerousDeleteTarget(args []string) bool {
	for _, arg := range args {
		if arg == "--" || strings.HasPrefix(arg, "-") {
			continue
		}
		target := filepath.ToSlash(strings.TrimRight(strings.TrimSpace(arg), `/\`))
		switch target {
		case "", "/", "/*", "*", ".", "..", "./*", "../*", "~", "~/*", "$home", "$home/*", "%userprofile%", "%userprofile%/*":
			return true
		}
		if len(target) == 2 && target[1] == ':' {
			return true
		}
		if strings.HasSuffix(target, ":/*") || strings.HasSuffix(target, `:\*`) {
			return true
		}
	}
	return false
}

func dangerousGitReason(args []string) string {
	if len(args) == 0 {
		return ""
	}
	switch args[0] {
	case "push":
		return "git push denied in bash by default"
	case "reset":
		if hasAnyArg(args[1:], "--hard") {
			return "destructive git reset denied"
		}
	case "clean":
		if hasGitCleanForceDirectory(args[1:]) {
			return "destructive git clean denied"
		}
	}
	return ""
}

func hasGitCleanForceDirectory(args []string) bool {
	force := false
	directory := false
	for _, arg := range args {
		if !strings.HasPrefix(arg, "-") {
			continue
		}
		flags := strings.TrimLeft(arg, "-")
		force = force || strings.Contains(flags, "f")
		directory = directory || strings.Contains(flags, "d")
	}
	return force && directory
}

func hasArg(args []string, expected string) bool {
	return hasAnyArg(args, expected)
}

func hasAnyArg(args []string, expected ...string) bool {
	for _, arg := range args {
		for _, want := range expected {
			if arg == want || strings.HasPrefix(arg, want+"=") {
				return true
			}
			if (want == "-c" || want == "-e") && strings.HasPrefix(arg, want) {
				return true
			}
		}
	}
	return false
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
		"ls": true, "list": true,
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

	if isCommandPattern(pattern) && isCompoundCommand(input) {
		return false
	}

	// 3. filepath.Match 风格的 glob 匹配
	if matchGlob(input, pattern) {
		return true
	}

	return false
}

func isCommandPattern(pattern string) bool {
	return strings.ContainsAny(pattern, " \t") && !strings.ContainsAny(pattern, `/\`)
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
		".env", ".env/*", ".env.*", ".env.*/*", "*/.env", "*/.env/*", "*/.env.*", "*/.env.*/*",
		".ssh/*", "*/.ssh/*", "*/etc/passwd", "*/etc/shadow",
	}
	for _, tool := range []string{
		"write", "edit", "patch",
		"search_replace", "create_directory", "delete_file", "copy_file", "move_file", "code_generate",
		"format_code", "test_coverage", "batch_rename", "batch_replace", "batch_delete", "batch_copy", "batch_move", "export_to_file",
	} {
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
	}
}

// SafeGitRules Git 安全操作的允许规则
func SafeGitRules() []types.PermissionRule {
	return []types.PermissionRule{
		{ToolName: "bash", Pattern: "git status", Behavior: "allow", Source: "default"},
		{ToolName: "bash", Pattern: "git status *", Behavior: "allow", Source: "default"},
		{ToolName: "bash", Pattern: "git diff *", Behavior: "allow", Source: "default"},
		{ToolName: "bash", Pattern: "git log *", Behavior: "allow", Source: "default"},
		{ToolName: "bash", Pattern: "git branch", Behavior: "allow", Source: "default"},
		{ToolName: "bash", Pattern: "git branch -a", Behavior: "allow", Source: "default"},
		{ToolName: "bash", Pattern: "git branch --show-current", Behavior: "allow", Source: "default"},
		{ToolName: "bash", Pattern: "git branch --list *", Behavior: "allow", Source: "default"},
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
