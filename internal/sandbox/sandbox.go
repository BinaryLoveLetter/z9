package sandbox

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/alaric-ai/alaric/internal/types"
)

// ============================================================================
// 四层沙箱抽象 — 跨平台安全隔离
// 参考: Codex sandboxing/ (Landlock + Seatbelt + Bubblewrap + RestrictedToken)
// ============================================================================

// Level 沙箱层级
type Level int

const (
	LevelNone     Level = iota // 无沙箱
	LevelPolicy                // 策略评估层（纯 Go，跨平台）
	LevelPlatform              // 平台沙箱层（OS 原生）
	LevelKernel                // 内核级沙箱（可选，Linux only）
)

func (l Level) String() string {
	switch l {
	case LevelNone:
		return "none"
	case LevelPolicy:
		return "policy"
	case LevelPlatform:
		return "platform"
	case LevelKernel:
		return "kernel"
	}
	return "unknown"
}

// ============================================================================
// Config 沙箱配置
// ============================================================================

// NetworkLevel 网络隔离级别
type NetworkLevel string

const (
	NetworkNone  NetworkLevel = "none"  // 完全禁止网络
	NetworkLocal NetworkLevel = "local" // 仅允许 localhost
	NetworkAll   NetworkLevel = "all"   // 允许所有网络
)

// Config 沙箱配置
type Config struct {
	Enabled          bool          `json:"enabled"`
	Level            Level         `json:"level"`
	ReadablePaths    []string      `json:"readable_paths"`
	WritablePaths    []string      `json:"writable_paths"`
	DeniedPaths      []string      `json:"denied_paths"`
	NetworkAllowed   bool          `json:"network_allowed"` // Deprecated: use NetworkLevel
	NetworkLevel     NetworkLevel  `json:"network_level"`   // none/local/all
	MaxFileSize      int64         `json:"max_file_size"`   // 0 = 无限制
	Timeout          time.Duration `json:"timeout"`
	AllowedCommands  []string      `json:"allowed_commands"`
	DeniedCommands   []string      `json:"denied_commands"`
	ProtectSensitive bool          `json:"protect_sensitive"` // 保护 .env/.git/config 等
	KillProcessTree  bool          `json:"kill_process_tree"` // 超时时 Kill 进程树
	MaxMemoryMB      int64         `json:"max_memory_mb"`     // 最大内存 (MB), 0=不限
}

type Status struct {
	Enabled         bool   `json:"enabled"`
	Level           string `json:"level"`
	Driver          string `json:"driver"`
	NativeAvailable bool   `json:"native_available"`
	FallbackReason  string `json:"fallback_reason,omitempty"`
}

// DefaultConfig 默认沙箱配置
func DefaultConfig() Config {
	return Config{
		Enabled:          true,
		Level:            defaultSandboxLevel(),
		NetworkAllowed:   true,
		NetworkLevel:     NetworkLocal,
		Timeout:          30 * time.Second,
		MaxFileSize:      100 * 1024 * 1024, // 100MB
		MaxMemoryMB:      0,
		ProtectSensitive: true,
		KillProcessTree:  true,
		AllowedCommands: []string{
			"go", "cargo", "npm", "yarn", "pnpm", "node", "python", "python3",
			"git", "ls", "cat", "grep", "find", "echo", "mkdir", "touch",
			"cp", "mv", "rm", "chmod", "curl", "wget", "make", "cmake",
			"docker", "kubectl", "gh", "code", "rustc", "javac", "gcc", "g++",
		},
		DeniedCommands: []string{
			"sudo", "su", "shutdown", "reboot", "mkfs", "dd",
			"kill", "killall", "pkill", "passwd",
		},
	}
}

func defaultSandboxLevel() Level {
	if runtime.GOOS == "windows" {
		return LevelPlatform
	}
	return LevelPolicy
}

// ConfigFromProfile 从 EnvironmentProfile 生成 sandbox.Config
func ConfigFromProfile(p types.EnvironmentProfile) Config {
	level := LevelPolicy
	switch p.SandboxLevel {
	case types.SandboxLevelNone:
		level = LevelNone
	case types.SandboxLevelPolicy:
		level = LevelPolicy
	case types.SandboxLevelPlatform:
		level = LevelPlatform
	case types.SandboxLevelKernel:
		level = LevelKernel
	}

	timeout := time.Duration(p.Timeout) * time.Millisecond
	if timeout <= 0 {
		timeout = 30 * time.Second
	}

	return Config{
		Enabled:         level != LevelNone,
		Level:           level,
		ReadablePaths:   p.ReadablePaths,
		WritablePaths:   p.WritablePaths,
		DeniedPaths:     p.DeniedPaths,
		NetworkAllowed:  p.NetworkAllowed,
		MaxFileSize:     p.MaxFileSize,
		Timeout:         timeout,
		AllowedCommands: p.AllowedCommands,
		DeniedCommands:  p.DeniedCommands,
	}
}

// DefaultEnvironmentProfile 返回默认环境配置
func DefaultEnvironmentProfile(workingDir string) types.EnvironmentProfile {
	cfg := DefaultConfig()
	return types.EnvironmentProfile{
		Name:            "默认环境",
		Description:     "系统默认沙箱配置",
		WorkingDir:      workingDir,
		SandboxLevel:    types.SandboxLevelPlatform,
		NetworkAllowed:  cfg.NetworkAllowed,
		ReadablePaths:   []string{workingDir},
		WritablePaths:   []string{workingDir},
		AllowedCommands: cfg.AllowedCommands,
		DeniedCommands:  cfg.DeniedCommands,
		MaxFileSize:     cfg.MaxFileSize,
		Timeout:         cfg.Timeout.Milliseconds(),
		PackageManagers: []types.PackageManager{types.PackageManagerGo, types.PackageManagerNpm},
		IsActive:        true,
	}
}

// ============================================================================
// Sandbox 沙箱接口
// ============================================================================

// Sandbox 沙箱接口
type Sandbox interface {
	// Wrap 包装命令（添加沙箱限制）
	Wrap(ctx context.Context, cmd *exec.Cmd) (*exec.Cmd, error)
	// Validate 验证命令是否可以执行
	Validate(cmd string, args []string) error
	// Level 返回沙箱层级
	SandboxLevel() Level
}

// ============================================================================
// PolicySandbox — 策略评估层（跨平台，纯 Go）
// ============================================================================

// PolicySandbox 策略沙箱
type PolicySandbox struct {
	config Config
}

// NewPolicySandbox 创建策略沙箱
func NewPolicySandbox(config Config) *PolicySandbox {
	return &PolicySandbox{config: config}
}

func (s *PolicySandbox) SandboxLevel() Level {
	return LevelPolicy
}

func (s *PolicySandbox) Status() Status {
	return Status{
		Enabled:         true,
		Level:           LevelPolicy.String(),
		Driver:          "policy",
		NativeAvailable: true,
	}
}

// Validate 策略级验证
func (s *PolicySandbox) Validate(cmd string, args []string) error {
	cmd = normalizeCommandName(cmd)

	// 1. 禁止命令检查
	for _, denied := range s.config.DeniedCommands {
		if cmd == normalizeCommandName(denied) {
			return fmt.Errorf("命令被策略禁止: %s", cmd)
		}
	}

	// 2. 白名单命令检查（如果配置了白名单）
	fullCmd := cmd + " " + strings.Join(args, " ")
	if err := s.checkDeniedCommandReferences(fullCmd); err != nil {
		return err
	}

	if len(s.config.AllowedCommands) > 0 {
		allowed := false
		for _, a := range s.config.AllowedCommands {
			if cmd == normalizeCommandName(a) {
				allowed = true
				break
			}
		}
		if !allowed {
			return fmt.Errorf("命令不在允许列表中: %s", cmd)
		}
	}

	// 3. 危险参数检测
	if err := s.checkDangerousArgs(fullCmd); err != nil {
		return err
	}

	// 4. 敏感文件保护
	if s.config.ProtectSensitive {
		if err := s.checkSensitivePaths(fullCmd); err != nil {
			return err
		}
	}

	// 5. 网络隔离
	if s.config.NetworkLevel == NetworkNone {
		if err := s.checkNetworkAccess(fullCmd); err != nil {
			return err
		}
	}

	return nil
}

// Sensitive file patterns that should be protected by default.
var sensitiveFilePatterns = []string{
	".env", ".env.local", ".env.production",
	".git/config", ".git/credentials",
	"credentials.json", "service-account.json",
	"id_rsa", "id_ed25519", "*.pem", "*.key",
	"secrets.yml", "secrets.yaml",
}

func (s *PolicySandbox) checkSensitivePaths(fullCmd string) error {
	lower := strings.ToLower(fullCmd)
	for _, pattern := range sensitiveFilePatterns {
		check := strings.ToLower(pattern)
		if strings.Contains(lower, check) {
			// Allow read (cat, ls) but block write/delete (>, rm, mv, cp to)
			if strings.Contains(lower, "> "+check) ||
				strings.Contains(lower, "rm "+check) ||
				strings.Contains(lower, "mv "+check) ||
				strings.Contains(lower, "chmod "+check) {
				return fmt.Errorf("敏感文件写操作被阻止: %s", pattern)
			}
		}
	}
	return nil
}

// checkNetworkAccess blocks commands that access external network.
func (s *PolicySandbox) checkNetworkAccess(fullCmd string) error {
	networkCommands := []string{"curl", "wget", "nc", "ncat", "telnet", "ssh", "scp", "rsync", "git clone", "git fetch"}
	lower := strings.ToLower(fullCmd)
	for _, nc := range networkCommands {
		if strings.Contains(lower, nc) {
			return fmt.Errorf("网络命令被阻止 (network=none): %s", nc)
		}
	}
	return nil
}

func (s *PolicySandbox) checkDeniedCommandReferences(fullCmd string) error {
	for _, token := range commandLineFields(fullCmd) {
		for _, denied := range s.config.DeniedCommands {
			if normalizeCommandName(token) == normalizeCommandName(denied) {
				return fmt.Errorf("鍛戒护琚瓥鐣ョ姝? %s", denied)
			}
		}
	}
	return nil
}

func (s *PolicySandbox) checkDangerousArgs(fullCmd string) error {
	fullCmd = strings.ToLower(fullCmd)
	dangerousPatterns := []string{
		"rm -rf /",
		"rm -rf /*",
		"mkfs.",
		"dd if=",
		"> /dev/sda",
		"chmod 777 /",
		"fork bomb",
		":(){ :|:& };:",
	}
	// 检测命令注入分隔符：攻击者可能通过 ; && || | 等注入额外命令
	injectionSeps := []string{";", "&&", "||", "`"}
	for _, sep := range injectionSeps {
		if strings.Contains(fullCmd, sep) {
			return fmt.Errorf("命令包含注入分隔符: %s", sep)
		}
	}
	// 检测反引号命令替换
	if strings.Contains(fullCmd, "$(") {
		return fmt.Errorf("命令包含注入模式: $()")
	}
	for _, pattern := range dangerousPatterns {
		if strings.Contains(fullCmd, pattern) {
			return fmt.Errorf("检测到危险操作: %s", pattern)
		}
	}
	return nil
}

// Wrap 策略层不修改命令本身
func (s *PolicySandbox) Wrap(ctx context.Context, cmd *exec.Cmd) (*exec.Cmd, error) {
	return cmd, nil
}

// ============================================================================
// PlatformSandbox — 平台沙箱层
// ============================================================================

// PlatformSandbox 平台原生沙箱
type PlatformSandbox struct {
	config    Config
	inner     *PolicySandbox
	driver    string
	cleanupMu sync.Mutex
	cleanups  map[*exec.Cmd]func()

	mu             sync.Mutex
	nativeUsed     bool
	fallbackReason string
}

// NewPlatformSandbox 创建平台沙箱
func NewPlatformSandbox(config Config) *PlatformSandbox {
	return &PlatformSandbox{
		config:   config,
		inner:    NewPolicySandbox(config),
		driver:   platformDriverName(),
		cleanups: make(map[*exec.Cmd]func()),
	}
}

func (s *PlatformSandbox) SandboxLevel() Level {
	return LevelPlatform
}

func (s *PlatformSandbox) Status() Status {
	if s == nil {
		return Status{Enabled: false, Level: LevelNone.String(), Driver: "none"}
	}
	s.mu.Lock()
	fallbackReason := s.fallbackReason
	s.mu.Unlock()
	return Status{
		Enabled:         true,
		Level:           LevelPlatform.String(),
		Driver:          s.driver,
		NativeAvailable: platformNativeAvailable(),
		FallbackReason:  fallbackReason,
	}
}

func (s *PlatformSandbox) Validate(cmd string, args []string) error {
	return s.inner.Validate(cmd, args)
}

// Wrap 平台特定的命令包装
func (s *PlatformSandbox) Wrap(ctx context.Context, cmd *exec.Cmd) (*exec.Cmd, error) {
	switch runtime.GOOS {
	case "windows":
		return s.wrapWindows(ctx, cmd)
	case "darwin":
		return s.wrapDarwin(ctx, cmd)
	case "linux":
		return s.wrapLinux(ctx, cmd)
	default:
		return cmd, nil
	}
}

func platformDriverName() string {
	switch runtime.GOOS {
	case "windows":
		return "restricted_token"
	case "darwin":
		return "seatbelt"
	case "linux":
		return "bubblewrap"
	default:
		return "none"
	}
}

func platformNativeAvailable() bool {
	switch runtime.GOOS {
	case "windows":
		return true
	case "darwin":
		_, err := exec.LookPath("sandbox-exec")
		return err == nil
	case "linux":
		_, err := exec.LookPath("bwrap")
		return err == nil
	default:
		return false
	}
}

func (s *PlatformSandbox) markNativeUsed() {
	if s == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.nativeUsed = true
	s.fallbackReason = ""
}

func (s *PlatformSandbox) markFallback(reason string) {
	if s == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.nativeUsed = false
	s.fallbackReason = reason
}

// wrapDarwin macOS — 使用 sandbox-exec（Seatbelt）
// 参考: Codex sandboxing/src/seatbelt.rs
func (s *PlatformSandbox) wrapDarwin(ctx context.Context, cmd *exec.Cmd) (*exec.Cmd, error) {
	// 检查 sandbox-exec 是否可用
	sandboxExec, err := exec.LookPath("sandbox-exec")
	if err != nil {
		s.markFallback("sandbox-exec not found")
		// 降级到策略层
		return cmd, nil
	}

	// 构建 Seatbelt 策略
	profile := s.buildSeatbeltProfile()
	if profile == "" {
		s.markFallback("seatbelt profile is empty")
		return cmd, nil
	}

	// 包装命令: sandbox-exec -p <profile> -- <original_cmd>
	originalArgs := append([]string{cmd.Path}, cmd.Args[1:]...)
	newArgs := []string{
		"-p", profile,
		"--",
	}
	newArgs = append(newArgs, originalArgs...)

	wrapped := exec.CommandContext(ctx, sandboxExec, newArgs...) // #nosec G204 -- sandboxExec is resolved by lookupSandboxExecPath and args are passed without a shell.
	wrapped.Env = ensureCommandEnv(cmd.Env)
	wrapped.Dir = cmd.Dir
	wrapped.Stdin = cmd.Stdin
	wrapped.Stdout = cmd.Stdout
	wrapped.Stderr = cmd.Stderr

	s.markNativeUsed()
	return wrapped, nil
}

// buildSeatbeltProfile 构建 macOS Seatbelt 沙箱策略
func (s *PlatformSandbox) buildSeatbeltProfile() string {
	var sb strings.Builder
	sb.WriteString("(version 1)\n")
	sb.WriteString("(deny default)\n")

	// 基础系统权限
	sb.WriteString("(allow sysctl-read)\n")
	sb.WriteString("(allow signal (target self))\n")
	sb.WriteString("(allow process-exec)\n")

	// 可读路径
	for _, path := range s.config.ReadablePaths {
		clean := cleanSeatbeltPath(path)
		if clean == "" {
			continue
		}
		sb.WriteString(fmt.Sprintf("(allow file-read* (subpath %q))\n", clean))
	}

	// 可写路径
	for _, path := range s.config.WritablePaths {
		clean := cleanSeatbeltPath(path)
		if clean == "" {
			continue
		}
		sb.WriteString(fmt.Sprintf("(allow file-read* (subpath %q))\n", clean))
		sb.WriteString(fmt.Sprintf("(allow file-write* (subpath %q))\n", clean))
	}

	for _, path := range s.config.DeniedPaths {
		clean := cleanSeatbeltPath(path)
		if clean == "" {
			continue
		}
		sb.WriteString(fmt.Sprintf("(deny file-read* file-write* (subpath %q))\n", clean))
	}

	// 网络
	if s.config.NetworkAllowed {
		sb.WriteString("(allow network*)\n")
	}

	return sb.String()
}

// wrapLinux Linux — 使用 Bubblewrap
// 参考: Codex sandboxing/src/bwrap.rs
func (s *PlatformSandbox) wrapLinux(ctx context.Context, cmd *exec.Cmd) (*exec.Cmd, error) {
	// 检查 bubblewrap 是否可用
	bwrap, err := exec.LookPath("bwrap")
	if err != nil {
		s.markFallback("bwrap not found")
		return cmd, nil
	}

	bwrapArgs := s.buildBubblewrapArgs(cmd)

	wrapped := exec.CommandContext(ctx, bwrap, bwrapArgs...) // #nosec G204 -- bwrap is resolved from PATH and args are constructed without a shell.
	wrapped.Env = ensureCommandEnv(cmd.Env)
	wrapped.Dir = cmd.Dir
	wrapped.Stdin = cmd.Stdin
	wrapped.Stdout = cmd.Stdout
	wrapped.Stderr = cmd.Stderr

	s.markNativeUsed()
	return wrapped, nil
}

func (s *PlatformSandbox) buildBubblewrapArgs(cmd *exec.Cmd) []string {
	args := []string{
		"--unshare-all",
		"--die-with-parent",
		"--proc", "/proc",
		"--dev", "/dev",
		"--tmpfs", "/tmp",
		"--ro-bind-try", "/usr", "/usr",
		"--ro-bind-try", "/bin", "/bin",
		"--ro-bind-try", "/lib", "/lib",
		"--ro-bind-try", "/lib64", "/lib64",
		"--ro-bind-try", "/etc", "/etc",
	}

	for _, path := range s.config.ReadablePaths {
		clean := cleanUnixPath(path)
		if clean == "" {
			continue
		}
		args = append(args, "--ro-bind-try", clean, clean)
	}
	for _, path := range s.config.WritablePaths {
		clean := cleanUnixPath(path)
		if clean == "" {
			continue
		}
		args = append(args, "--bind-try", clean, clean)
	}
	for _, path := range s.config.DeniedPaths {
		clean := cleanUnixPath(path)
		if clean == "" {
			continue
		}
		args = append(args, "--tmpfs", clean)
	}

	if !s.config.NetworkAllowed {
		args = append(args, "--unshare-net")
	}

	if cmd == nil {
		return args
	}
	executable := cmd.Path
	if executable == "" && len(cmd.Args) > 0 {
		executable = cmd.Args[0]
	}
	if executable == "" {
		return args
	}
	args = append(args, "--", executable)
	if len(cmd.Args) > 1 {
		args = append(args, cmd.Args[1:]...)
	}
	return args
}

// wrapWindows Windows — 使用 Restricted Token
// 参考: Codex sandboxing via PseudoConsole
func (s *PlatformSandbox) wrapWindows(ctx context.Context, cmd *exec.Cmd) (*exec.Cmd, error) {
	cmd.Env = setCommandEnv(cmd.Env, "Z9_SANDBOX_ENABLED=1")
	if !s.config.NetworkAllowed {
		cmd.Env = setCommandEnv(cmd.Env, "Z9_SANDBOX_NETWORK_DISABLED=1")
	}
	cleanup, err := applyWindowsRestrictedToken(cmd, s.config)
	if err != nil {
		return nil, err
	}
	s.registerCleanup(cmd, cleanup)
	return cmd, nil
}

func (s *PlatformSandbox) registerCleanup(cmd *exec.Cmd, cleanup func()) {
	if s == nil || cmd == nil || cleanup == nil {
		return
	}
	s.cleanupMu.Lock()
	defer s.cleanupMu.Unlock()
	s.cleanups[cmd] = cleanup
}

func (s *PlatformSandbox) CleanupCommand(cmd *exec.Cmd) {
	if s == nil || cmd == nil {
		return
	}
	var cleanup func()
	s.cleanupMu.Lock()
	if s.cleanups != nil {
		cleanup = s.cleanups[cmd]
		delete(s.cleanups, cmd)
	}
	s.cleanupMu.Unlock()
	if cleanup != nil {
		cleanup()
	}
}

func setCommandEnv(env []string, kv string) []string {
	if env == nil {
		env = os.Environ()
	}
	key, _, ok := strings.Cut(kv, "=")
	if !ok {
		return append(env, kv)
	}
	for i, existing := range env {
		existingKey, _, existingOK := strings.Cut(existing, "=")
		if existingOK && strings.EqualFold(existingKey, key) {
			env[i] = kv
			return env
		}
	}
	return append(env, kv)
}

func ensureCommandEnv(env []string) []string {
	if env != nil {
		return env
	}
	return os.Environ()
}

func cleanSeatbeltPath(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	clean := filepath.ToSlash(filepath.Clean(raw))
	if clean == "." {
		return ""
	}
	return clean
}

func cleanUnixPath(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	clean := filepath.ToSlash(filepath.Clean(raw))
	if clean == "." {
		return ""
	}
	if !path.IsAbs(clean) {
		return ""
	}
	return path.Clean(clean)
}

// ============================================================================
// SandboxManager — 沙箱管理器
// ============================================================================

// Manager 沙箱管理器
type Manager struct {
	config  Config
	sandbox Sandbox
}

// NewManager 创建沙箱管理器
func NewManager(config Config) *Manager {
	m := &Manager{config: config}

	if !config.Enabled {
		return m
	}

	switch config.Level {
	case LevelNone:
		m.sandbox = nil
	case LevelPolicy:
		m.sandbox = NewPolicySandbox(config)
	case LevelPlatform:
		m.sandbox = NewPlatformSandbox(config)
	case LevelKernel:
		// Linux only — 通过 Landlock syscall 实现
		// 生产环境应通过 golang.org/x/sys/unix 调用
		if runtime.GOOS == "linux" {
			m.sandbox = NewPlatformSandbox(config)
		} else {
			m.sandbox = NewPlatformSandbox(config)
		}
	default:
		m.sandbox = NewPolicySandbox(config)
	}

	return m
}

// Prepare 准备命令执行（验证 + 包装）
func (m *Manager) Prepare(ctx context.Context, cmd *exec.Cmd) (*exec.Cmd, error) {
	if m.sandbox == nil {
		return cmd, nil
	}

	// 1. 策略验证
	validateCmd := cmd.Path
	validateArgs := cmd.Args[1:]
	if shellCommand, ok := unwrapShellCommand(cmd); ok {
		validateCmd, validateArgs = splitShellCommand(shellCommand)
		if validateCmd == "" {
			return nil, fmt.Errorf("empty shell command")
		}
	}

	if err := m.sandbox.Validate(validateCmd, validateArgs); err != nil {
		return nil, err
	}

	// 2. 沙箱包装
	return m.sandbox.Wrap(ctx, cmd)
}

func (m *Manager) CleanupCommand(cmd *exec.Cmd) {
	if m == nil || m.sandbox == nil {
		return
	}
	// Kill process tree if configured
	if m.config.KillProcessTree && cmd != nil && cmd.Process != nil {
		killProcessTree(cmd.Process.Pid)
	}
	cleaner, ok := m.sandbox.(interface {
		CleanupCommand(*exec.Cmd)
	})
	if ok {
		cleaner.CleanupCommand(cmd)
	}
}

// killProcessTree kills a process and all its children.
func killProcessTree(pid int) {
	if pid <= 0 {
		return
	}
	if runtime.GOOS == "windows" {
		if err := exec.Command("taskkill", "/F", "/T", "/PID", fmt.Sprint(pid)).Run(); err != nil { // #nosec G204 -- fixed executable and arguments; pid is validated above.
			slog.Warn("sandbox.kill_process_tree_failed", "pid", pid, "error", err)
		}
	} else {
		if err := exec.Command("kill", "-9", fmt.Sprintf("-%d", pid)).Run(); err != nil { // #nosec G204 -- fixed executable and arguments; pid is validated above.
			slog.Warn("sandbox.kill_process_group_failed", "pid", pid, "error", err)
		}
		if err := exec.Command("kill", "-9", fmt.Sprint(pid)).Run(); err != nil { // #nosec G204 -- fixed executable and arguments; pid is validated above.
			slog.Warn("sandbox.kill_process_failed", "pid", pid, "error", err)
		}
	}
}

// Level 返回当前沙箱层级
func (m *Manager) Status() Status {
	if m == nil || !m.config.Enabled || m.sandbox == nil {
		return Status{
			Enabled: false,
			Level:   LevelNone.String(),
			Driver:  "none",
		}
	}
	reporter, ok := m.sandbox.(interface {
		Status() Status
	})
	if ok {
		return reporter.Status()
	}
	return Status{
		Enabled:         true,
		Level:           m.sandbox.SandboxLevel().String(),
		Driver:          "unknown",
		NativeAvailable: m.sandbox.SandboxLevel() == LevelPolicy,
	}
}

// Config returns a copy of the active sandbox configuration for audit/reporting.
func (m *Manager) Config() Config {
	if m == nil {
		return Config{}
	}
	cfg := m.config
	cfg.ReadablePaths = append([]string(nil), m.config.ReadablePaths...)
	cfg.WritablePaths = append([]string(nil), m.config.WritablePaths...)
	cfg.DeniedPaths = append([]string(nil), m.config.DeniedPaths...)
	cfg.AllowedCommands = append([]string(nil), m.config.AllowedCommands...)
	cfg.DeniedCommands = append([]string(nil), m.config.DeniedCommands...)
	return cfg
}

func unwrapShellCommand(cmd *exec.Cmd) (string, bool) {
	if cmd == nil || len(cmd.Args) < 2 {
		return "", false
	}

	name := normalizeCommandName(cmd.Path)
	args := cmd.Args[1:]
	switch name {
	case "cmd":
		for i, arg := range args {
			if strings.EqualFold(arg, "/c") {
				return strings.Join(args[i+1:], " "), true
			}
		}
	case "sh", "bash":
		for i, arg := range args {
			if arg == "-c" {
				return strings.Join(args[i+1:], " "), true
			}
		}
	case "powershell", "pwsh":
		for i, arg := range args {
			if strings.EqualFold(arg, "-command") || strings.EqualFold(arg, "-c") {
				return strings.Join(args[i+1:], " "), true
			}
		}
	}
	return "", false
}

func splitShellCommand(command string) (string, []string) {
	fields := commandLineFields(command)
	if len(fields) == 0 {
		return "", nil
	}
	return fields[0], fields[1:]
}

func commandLineFields(command string) []string {
	fields := strings.Fields(command)
	for i, field := range fields {
		fields[i] = strings.Trim(field, `"'`)
	}
	return fields
}

func normalizeCommandName(cmd string) string {
	cmd = strings.TrimSpace(cmd)
	cmd = strings.Trim(cmd, `"'`)
	cmd = strings.ToLower(filepath.Base(cmd))
	cmd = strings.TrimSuffix(cmd, ".exe")
	return cmd
}

func (m *Manager) Level() Level {
	if m.sandbox == nil {
		return LevelNone
	}
	return m.sandbox.SandboxLevel()
}

// ============================================================================
// RestrictedFileOp — 受限文件操作
// ============================================================================

// RestrictedFileOp 受限文件操作（受沙箱配置约束）
type RestrictedFileOp struct {
	config Config
}

// NewRestrictedFileOp 创建受限文件操作器
func NewRestrictedFileOp(config Config) *RestrictedFileOp {
	return &RestrictedFileOp{config: config}
}

// IsReadable 检查路径是否可读
func (r *RestrictedFileOp) IsReadable(path string) bool {
	if len(r.config.ReadablePaths) == 0 {
		return true
	}
	for _, rp := range r.config.ReadablePaths {
		if strings.HasPrefix(path, rp) {
			return true
		}
	}
	return false
}

// IsWritable 检查路径是否可写
func (r *RestrictedFileOp) IsWritable(path string) bool {
	for _, dp := range r.config.DeniedPaths {
		if strings.HasPrefix(path, dp) {
			return false
		}
	}
	if len(r.config.WritablePaths) == 0 {
		return true
	}
	for _, wp := range r.config.WritablePaths {
		if strings.HasPrefix(path, wp) {
			return true
		}
	}
	return false
}

// CheckFileSize 检查文件大小是否在限制内
func (r *RestrictedFileOp) CheckFileSize(path string) error {
	if r.config.MaxFileSize == 0 {
		return nil
	}
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	if info.Size() > r.config.MaxFileSize {
		return fmt.Errorf("文件大小 %d 超出限制 %d", info.Size(), r.config.MaxFileSize)
	}
	return nil
}
