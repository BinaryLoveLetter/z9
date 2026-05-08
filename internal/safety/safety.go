package safety

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/z9-ai/z9/internal/patch"
)

// ============================================================================
// 安全评估系统 — 代码变更的安全审查
// 参考: Codex safety.rs + Claude Code 权限系统
// ============================================================================

// Decision 安全决策三级
type Decision int

const (
	AutoApprove Decision = iota // 自动批准
	AskUser                     // 需用户确认
	Reject                      // 拒绝
)

func (d Decision) String() string {
	switch d {
	case AutoApprove:
		return "AutoApprove"
	case AskUser:
		return "AskUser"
	case Reject:
		return "Reject"
	}
	return "Unknown"
}

// StringToBehavior 转换为权限系统的 behavior 字符串
func (d Decision) StringToBehavior() string {
	switch d {
	case AutoApprove:
		return "allow"
	case AskUser:
		return "ask"
	case Reject:
		return "deny"
	}
	return "ask"
}

// SafetyResult 安全检查结果
type SafetyResult struct {
	Decision Decision `json:"decision"`
	Reason   string   `json:"reason"`
	Rule     string   `json:"rule,omitempty"`
}

// ============================================================================
// FileChecker — 文件安全检测
// ============================================================================

// FileChecker 文件安全检查器
type FileChecker struct {
	// WritableRoots 允许写入的根目录
	WritableRoots []string
	// DenyPaths 禁止访问的路径模式
	DenyPaths []string
	// SensitiveContentPatterns 敏感内容正则
	SensitiveContentPatterns []*regexp.Regexp
}

// DefaultFileChecker 创建默认安全检查器
func DefaultFileChecker() *FileChecker {
	return &FileChecker{
		DenyPaths: defaultDenyPaths(),
		SensitiveContentPatterns: defaultSensitivePatterns(),
	}
}

// ============================================================================
// AssessPatch — 安全评估 Patch（完整管线）
// 参考: Codex safety.rs assess_patch_safety()
// ============================================================================

// AssessPatch 安全评估一个 Patch
func (c *FileChecker) AssessPatch(p *patch.Patch) *SafetyResult {
	// 聚合所有 Hunks 的决策，取最严格的
	finalDecision := AutoApprove
	finalReason := ""

	for _, hunk := range p.Hunks {
		result := c.assessHunk(&hunk)
		if result.Decision > finalDecision {
			finalDecision = result.Decision
			finalReason = result.Reason
		}
	}

	if finalDecision == AutoApprove && finalReason == "" {
		finalReason = "safe"
	}

	return &SafetyResult{
		Decision: finalDecision,
		Reason:   finalReason,
	}
}

func (c *FileChecker) assessHunk(hunk *patch.Hunk) *SafetyResult {
	switch hunk.Type {
	case patch.HunkAddFile:
		return c.assessAddFile(hunk)
	case patch.HunkDeleteFile:
		return c.assessDeleteFile(hunk)
	case patch.HunkMoveFile:
		return c.assessMoveFile(hunk)
	case patch.HunkUpdateFile:
		return c.assessUpdateFile(hunk)
	}
	return &SafetyResult{Decision: AutoApprove}
}

// ============================================================================
// 文件操作安全评估
// ============================================================================

func (c *FileChecker) assessAddFile(hunk *patch.Hunk) *SafetyResult {
	// 1. 路径安全检查
	if result := c.checkFilePath(hunk.File); result.Decision > AutoApprove {
		return result
	}

	// 2. 项目外写入检查
	if result := c.checkOutsideWritableRoots(hunk.File); result.Decision > AutoApprove {
		return result
	}

	// 3. 新文件内容检查
	content := strings.Join(hunk.NewLines, "\n")
	return c.checkFileContent(hunk.File, content)
}

func (c *FileChecker) assessDeleteFile(hunk *patch.Hunk) *SafetyResult {
	return c.checkFilePath(hunk.File)
}

func (c *FileChecker) assessMoveFile(hunk *patch.Hunk) *SafetyResult {
	// 源文件和目标文件都要检查
	if result := c.checkFilePath(hunk.FromFile); result.Decision > AutoApprove {
		return result
	}
	if result := c.checkFilePath(hunk.ToFile); result.Decision > AutoApprove {
		return result
	}
	return &SafetyResult{Decision: AutoApprove}
}

func (c *FileChecker) assessUpdateFile(hunk *patch.Hunk) *SafetyResult {
	// 1. 路径检查
	if result := c.checkFilePath(hunk.File); result.Decision > AutoApprove {
		return result
	}

	// 2. 内容检查
	newContent := strings.Join(hunk.NewLines, "\n")
	return c.checkFileContent(hunk.File, newContent)
}

// ============================================================================
// 文件路径安全检查
// ============================================================================

func (c *FileChecker) checkFilePath(path string) *SafetyResult {
	// 1. 路径遍历攻击检测
	if strings.Contains(path, "..") {
		return &SafetyResult{
			Decision: Reject,
			Reason:   fmt.Sprintf("路径遍历攻击: %s", path),
		}
	}

	// 2. 敏感系统文件检测
	for _, denyPath := range c.DenyPaths {
		matched, _ := filepath.Match(denyPath, filepath.Base(path))
		if matched {
			return &SafetyResult{
				Decision: Reject,
				Reason:   fmt.Sprintf("敏感系统文件: %s (匹配规则: %s)", path, denyPath),
				Rule:     denyPath,
			}
		}

		// 也做子路径匹配
		normalized := filepath.ToSlash(path)
		if strings.Contains(normalized, strings.TrimSuffix(strings.TrimPrefix(denyPath, "*"), "*")) {
			return &SafetyResult{
				Decision: Reject,
				Reason:   fmt.Sprintf("敏感路径: %s (匹配规则: %s)", path, denyPath),
				Rule:     denyPath,
			}
		}
	}

	// 3. 符号链接检测（生产环境应通过 os.Lstat 检查）
	if strings.Contains(path, ".ssh") || strings.Contains(path, ".gnupg") {
		return &SafetyResult{
			Decision: AskUser,
			Reason:   fmt.Sprintf("敏感目录: %s", path),
		}
	}

	return &SafetyResult{Decision: AutoApprove}
}

// checkOutsideWritableRoots 检查是否在允许的写入范围内
func (c *FileChecker) checkOutsideWritableRoots(path string) *SafetyResult {
	if len(c.WritableRoots) == 0 {
		return &SafetyResult{Decision: AutoApprove}
	}

	absPath, err := filepath.Abs(path)
	if err != nil {
		return &SafetyResult{Decision: AskUser, Reason: "无法解析文件路径"}
	}

	for _, root := range c.WritableRoots {
		absRoot, err := filepath.Abs(root)
		if err != nil {
			continue
		}
		rel, err := filepath.Rel(absRoot, absPath)
		if err == nil && !strings.HasPrefix(rel, "..") {
			return &SafetyResult{Decision: AutoApprove}
		}
	}

	return &SafetyResult{
		Decision: AskUser,
		Reason:   fmt.Sprintf("文件在允许的写入范围之外: %s", path),
	}
}

// ============================================================================
// 文件内容安全检查
// ============================================================================

func (c *FileChecker) checkFileContent(path string, content string) *SafetyResult {
	// 1. 敏感模式检测
	for _, pat := range c.SensitiveContentPatterns {
		if pat.MatchString(content) {
			return &SafetyResult{
				Decision: AskUser,
				Reason:   fmt.Sprintf("检测到可能的敏感内容: %s", pat.String()),
			}
		}
	}

	// 2. 机密信息检测（API Key / Token / Password）
	if detectSecrets(content) {
		return &SafetyResult{
			Decision: AskUser,
			Reason:   "检测到可能的机密信息（API Key / Token / Password）",
		}
	}

	return &SafetyResult{Decision: AutoApprove}
}

// ============================================================================
// execpolicy — 执行策略引擎
// 参考: Codex execpolicy/src/policy.rs + decision.rs
// ============================================================================

// ExecPolicy 执行策略
type ExecPolicy struct {
	rules       []ExecRule
	hostExes    map[string]ExecRule
}

// ExecRule 执行规则
type ExecRule struct {
	ProgramName string   `json:"program_name"`
	Pattern     string   `json:"pattern"`
	Decision    Decision `json:"decision"`
	Source      string   `json:"source"`
}

// ExecCheckResult 执行检查结果
type ExecCheckResult struct {
	Fatal    []ExecRule `json:"fatal"`
	Warning  []ExecRule `json:"warning"`
	Allowed  []ExecRule `json:"allowed"`
}

// NewExecPolicy 创建执行策略引擎
func NewExecPolicy() *ExecPolicy {
	p := &ExecPolicy{
		hostExes: make(map[string]ExecRule),
	}
	p.initDefaultRules()
	return p
}

func (p *ExecPolicy) initDefaultRules() {
	defaults := []ExecRule{
		{ProgramName: "rm", Pattern: "rm -rf /*", Decision: Reject, Source: "default"},
		{ProgramName: "chmod", Pattern: "chmod 777", Decision: Reject, Source: "default"},
		{ProgramName: "sudo", Pattern: "*", Decision: AskUser, Source: "default"},
		{ProgramName: "su", Pattern: "*", Decision: Reject, Source: "default"},
		{ProgramName: "dd", Pattern: "dd if=* of=/dev/*", Decision: Reject, Source: "default"},
		{ProgramName: "mkfs", Pattern: "*", Decision: Reject, Source: "default"},
		{ProgramName: "git", Pattern: "git push *", Decision: AskUser, Source: "default"},
		{ProgramName: "git", Pattern: "git status", Decision: AutoApprove, Source: "default"},
		{ProgramName: "git", Pattern: "git diff *", Decision: AutoApprove, Source: "default"},
		{ProgramName: "git", Pattern: "git log *", Decision: AutoApprove, Source: "default"},
		{ProgramName: "npm", Pattern: "npm test *", Decision: AutoApprove, Source: "default"},
		{ProgramName: "npm", Pattern: "npm run *", Decision: AutoApprove, Source: "default"},
		{ProgramName: "npm", Pattern: "npm install *", Decision: AskUser, Source: "default"},
		{ProgramName: "go", Pattern: "go build *", Decision: AutoApprove, Source: "default"},
		{ProgramName: "go", Pattern: "go test *", Decision: AutoApprove, Source: "default"},
		{ProgramName: "cargo", Pattern: "cargo build *", Decision: AutoApprove, Source: "default"},
		{ProgramName: "cargo", Pattern: "cargo test *", Decision: AutoApprove, Source: "default"},
	}
	for _, rule := range defaults {
		p.AddRule(rule)
	}
}

// AddRule 添加规则
func (p *ExecPolicy) AddRule(rule ExecRule) {
	p.rules = append(p.rules, rule)
}

// Check 检查命令是否可以执行
func (p *ExecPolicy) Check(command string) *ExecCheckResult {
	result := &ExecCheckResult{}
	programName := extractProgramName(command)

	// 1. 精确程序名匹配
	for _, rule := range p.rules {
		if rule.ProgramName != programName {
			continue
		}
		if matchExecPattern(command, rule.Pattern) {
			switch rule.Decision {
			case Reject:
				result.Fatal = append(result.Fatal, rule)
			case AskUser:
				result.Warning = append(result.Warning, rule)
			case AutoApprove:
				result.Allowed = append(result.Allowed, rule)
			}
		}
	}

	return result
}

// FinalDecision 获取最终决策（取最严格的）
func (r *ExecCheckResult) FinalDecision() Decision {
	if len(r.Fatal) > 0 {
		return Reject
	}
	if len(r.Warning) > 0 {
		return AskUser
	}
	return AutoApprove
}

// AllowAll 是否全部允许
func (r *ExecCheckResult) AllowAll() bool {
	return len(r.Fatal) == 0 && len(r.Warning) == 0
}

// ============================================================================
// 辅助函数
// ============================================================================

// extractProgramName 提取命令的第一个 token 作为程序名
func extractProgramName(command string) string {
	parts := strings.Fields(command)
	if len(parts) == 0 {
		return ""
	}
	// 去除非程序名的前缀（env var 设置等）
	name := parts[0]
	if strings.Contains(name, "=") {
		for _, p := range parts {
			if !strings.Contains(p, "=") {
				return p
			}
		}
	}
	return name
}

// matchExecPattern 匹配执行模式
func matchExecPattern(command string, pattern string) bool {
	if pattern == "*" {
		return true
	}
	matched, err := filepath.Match(pattern, command)
	if err != nil {
		return false
	}
	return matched
}

// detectSecrets 检测机密信息
func detectSecrets(content string) bool {
	patterns := []*regexp.Regexp{
		regexp.MustCompile(`(?i)(api[_-]?key|apikey|secret[_-]?key|access[_-]?key)\s*[:=]\s*['"]?[\w-]{20,}['"]?`),
		regexp.MustCompile(`(?i)(password|passwd|pwd)\s*[:=]\s*['"]?[^\s'"]{6,}['"]?`),
		regexp.MustCompile(`(?i)(token|auth[_-]?token)\s*[:=]\s*['"]?[\w.-]{20,}['"]?`),
		regexp.MustCompile(`\b[A-Za-z0-9+/]{40,}\b`), // 疑似 base64 编码的密钥
		regexp.MustCompile(`\bghp_[A-Za-z0-9]{36}\b`), // GitHub Personal Access Token
		regexp.MustCompile(`\bsk-[A-Za-z0-9]{32,}\b`), // OpenAI API Key
		regexp.MustCompile(`\bAKIA[0-9A-Z]{16}\b`), // AWS Access Key
	}
	for _, pat := range patterns {
		if pat.MatchString(content) {
			return true
		}
	}
	return false
}

// ============================================================================
// 默认配置
// ============================================================================

func defaultDenyPaths() []string {
	return []string{
		"/etc/passwd", "/etc/shadow", "/etc/sudoers", "/etc/group",
		".ssh/id_rsa", ".ssh/id_ed25519", ".ssh/authorized_keys",
		".env", ".env.local", ".env.production",
		"credentials.json", "service-account.json",
		"*.pem", "*.key", "*.pfx",
	}
}

func defaultSensitivePatterns() []*regexp.Regexp {
	return []*regexp.Regexp{
		regexp.MustCompile(`(?i)eval\s*\(`),
		regexp.MustCompile(`(?i)exec\s*\(.*base64`),
		regexp.MustCompile(`(?i)subprocess\.call\s*\(.*shell\s*=\s*True`),
		regexp.MustCompile(`\bos\.system\s*\(`),
		regexp.MustCompile(`(?i)<script.*crossorigin\s*=\s*['"]anonymous['"]`),
	}
}
