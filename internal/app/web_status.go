package app

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/alaric-ai/alaric/internal/commands"
	"github.com/alaric-ai/alaric/internal/desktop"
	"github.com/alaric-ai/alaric/internal/types"
)

func (s *webServer) handleStatus(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if r.Method != http.MethodGet && r.Method != http.MethodPost {
		webJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	if r.Method == "POST" {
		var action struct {
			Action  string `json:"action"`
			Command string `json:"command"`
			Key     string `json:"key"`
			Value   string `json:"value"`
			Group   string `json:"group"`
		}
		if err := json.NewDecoder(r.Body).Decode(&action); err != nil {
			webHTTPError(w, err, http.StatusBadRequest)
			return
		}
		switch action.Action {
		case "shell":
			if action.Command == "" {
				webJSONError(w, http.StatusBadRequest, "command required")
				return
			}
			if !isShellCommandAllowed(action.Command) {
				webJSONError(w, http.StatusForbidden, "command not allowed")
				return
			}
			workingDir := ""
			if s != nil && s.app != nil && s.app.Config != nil {
				workingDir = strings.TrimSpace(s.app.Config.WorkingDir)
			}
			if workingDir == "" {
				webJSONError(w, http.StatusServiceUnavailable, "working directory not configured")
				return
			}
			out, err := runShellCmd(workingDir, action.Command)
			if err != nil {
				webJSON(w, http.StatusOK, map[string]string{"error": webFriendlyError(err), "output": out})
			} else {
				webJSON(w, http.StatusOK, map[string]string{"output": out})
			}
			return
		case "pick_folder":
			path, err := nativeFolderPicker()
			if err != nil {
				webJSONError(w, http.StatusInternalServerError, webFriendlyError(err))
			} else {
				webJSON(w, http.StatusOK, map[string]string{"path": path})
			}
			return
		case "update_memory":
			if s.app != nil && s.app.DB != nil && action.Key != "" {
				key := formatProjectMemoryKey(action.Group, action.Key)
				if err := s.app.DB.WriteChronicle(key+": "+action.Value, "memory", "manual", 3); err != nil {
					slog.Warn("web.status.chronicle_write_failed", "key", key, "error", err)
				}
			}
			s.clearStatusCache()
			webJSON(w, http.StatusOK, map[string]string{"status": "ok"})
			return
		case "delete_memory":
			if s.app != nil && s.app.DB != nil && action.Key != "" {
				key := formatProjectMemoryKey(action.Group, action.Key)
				if err := s.app.DB.WriteChronicle(key+": __deleted__", "memory", "manual", 99); err != nil {
					slog.Warn("web.status.chronicle_write_failed", "key", key, "error", err)
				}
			}
			s.clearStatusCache()
			webJSON(w, http.StatusOK, map[string]string{"status": "ok"})
			return
		case "expire_memory":
			if s.app != nil && s.app.DB != nil && action.Key != "" {
				key := formatProjectMemoryKey(action.Group, action.Key)
				if err := s.app.DB.WriteChronicle(key+": __expired__", "memory", "manual", 99); err != nil {
					slog.Warn("web.status.chronicle_write_failed", "key", key, "error", err)
				}
			}
			s.clearStatusCache()
			webJSON(w, http.StatusOK, map[string]string{"status": "ok"})
			return
		case "low_confidence_memory":
			if s.app != nil && s.app.DB != nil && action.Key != "" {
				key := formatProjectMemoryKey(action.Group, action.Key)
				value := strings.TrimSpace(action.Value)
				if value == "" {
					value = "needs review"
				}
				if err := s.app.DB.WriteChronicle(key+": "+value, "memory", "low_confidence", 99); err != nil {
					slog.Warn("write low confidence memory failed", "error", err)
				}
			}
			s.clearStatusCache()
			webJSON(w, http.StatusOK, map[string]string{"status": "ok"})
			return
		default:
			webJSONError(w, http.StatusBadRequest, "unknown action: "+action.Action)
			return
		}
	}

	sessionID := strings.TrimSpace(r.URL.Query().Get("session_id"))
	if sessionID != "" && !validWebSessionID(sessionID) {
		webJSONError(w, http.StatusBadRequest, "invalid session_id")
		return
	}
	includeGitDiff := webStatusIncludeGitDiff(r)
	if cached, ok := s.cachedStatusResponse(sessionID, includeGitDiff); ok {
		_, _ = w.Write(cached)
		return
	}

	type commandInfo struct {
		Name         string `json:"name"`
		Description  string `json:"description"`
		Type         string `json:"type"`
		Category     string `json:"category"`
		ArgumentHint string `json:"argument_hint"`
		WhenToUse    string `json:"when_to_use"`
		Priority     int    `json:"priority"`
	}
	type statusInfo struct {
		Model           string                        `json:"model"`
		Provider        string                        `json:"provider"`
		WorkingDir      string                        `json:"working_dir"`
		PermissionMode  string                        `json:"permission_mode"`
		SandboxLevel    string                        `json:"sandbox_level"`
		MaxTurns        int                           `json:"max_turns"`
		ModelRuntime    commands.ModelRuntimeSummary  `json:"model_runtime"`
		Commands        []commandInfo                 `json:"commands"`
		Hooks           commands.HookSummary          `json:"hooks"`
		Skills          commands.SkillSummary         `json:"skills"`
		Sandbox         commands.SandboxSummary       `json:"sandbox"`
		LSP             commands.LSPSummary           `json:"lsp"`
		MCP             commands.MCPSummary           `json:"mcp"`
		GoalScheduler   commands.GoalSchedulerSummary `json:"goal_scheduler"`
		Goals           []commands.GoalInfo           `json:"goals"`
		Git             webGitSummary                 `json:"git"`
		Logs            webLogSummary                 `json:"logs"`
		AgentGovernance webAgentGovernance            `json:"agent_governance"`
		Memories        []webMemoryItem               `json:"memories"`
		Credentials     webCredentialSummary          `json:"credentials"`
		LocalEnv        webLocalEnvironmentSummary    `json:"local_environment"`
		DeepSeekLong    webDeepSeekLongSessionSummary `json:"deepseek_long_session"`
		ProcessHealth   webProcessHealthSummary       `json:"process_health"`
		History         webHistorySummary             `json:"history"`
		Vision          types.VisionCapabilities      `json:"vision"`
		Desktop         desktop.Capabilities          `json:"desktop"`
		SessionStats    *webSessionRuntimeStats       `json:"session_stats,omitempty"`
		RecoverySummary webRecoverySummary            `json:"recovery_summary"`
	}

	out := statusInfo{
		Model:          "unknown",
		Provider:       "unknown",
		PermissionMode: "default",
		SandboxLevel:   "unknown",
		Hooks: commands.HookSummary{
			ByEvent:  map[string]int{},
			Handlers: []commands.HookHandlerInfo{},
			Recent:   []commands.HookDiagnostic{},
		},
		Skills: commands.SkillSummary{
			ByScope: map[string]int{},
			Skills:  []commands.SkillInfo{},
		},
		Sandbox:         commands.SandboxSummary{Level: "unknown", Driver: "unknown"},
		LSP:             commands.LSPSummary{},
		MCP:             commands.MCPSummary{Servers: []commands.MCPServerInfo{}},
		GoalScheduler:   commands.GoalSchedulerSummary{State: "stopped"},
		Goals:           []commands.GoalInfo{},
		Git:             webGitSummary{Branch: "unknown", Files: []webGitFileSummary{}},
		Logs:            webLogSummary{RecentErrors: []string{}},
		Memories:        s.loadMemoriesForStatus(),
		LocalEnv:        webLocalEnvironmentSummaryFor(s.effectiveConfig()),
		ProcessHealth:   s.processHealthSummary(),
		History:         webHistorySummary{TestRuns: []webHistoryTestRun{}, Diagnostics: []webHistoryDiagnostic{}, Process: []webProcessHealthPoint{}},
		Vision:          webVisionCapabilities(s.cfg),
		Desktop:         webDesktopCapabilities(),
		RecoverySummary: s.recoverySummary(),
	}
	if s.cfg != nil {
		out.ModelRuntime = modelRuntimeSummaryForConfig(s.cfg)
		if s.cfg.WorkingDir != "" {
			out.WorkingDir = s.cfg.WorkingDir
		}
		if s.cfg.DefaultModel != "" {
			out.Model = string(s.cfg.DefaultModel)
		}
		if s.cfg.DefaultProvider != "" {
			out.Provider = string(s.cfg.DefaultProvider)
		}
		if s.cfg.PermissionMode != "" {
			out.PermissionMode = string(s.cfg.PermissionMode)
		}
		if s.cfg.MaxTurns > 0 {
			out.MaxTurns = s.cfg.MaxTurns
		}
		if s.cfg.SandboxEnabled {
			out.SandboxLevel = "enabled"
		} else {
			out.SandboxLevel = "disabled"
		}
	}
	if s.app != nil && s.app.CommandServices != nil {
		svc := s.app.CommandServices
		out.Model = string(svc.DefaultModel)
		out.Provider = string(svc.DefaultProvider)
		out.WorkingDir = svc.WorkingDir
		out.PermissionMode = string(svc.PermissionMode)
		out.SandboxLevel = svc.SandboxLevel
		out.MaxTurns = svc.MaxTurns
		if svc.ModelRuntime != nil {
			out.ModelRuntime = svc.ModelRuntime()
		}
		if svc.HookSummary != nil {
			out.Hooks = svc.HookSummary()
		}
		if svc.SkillSummary != nil {
			out.Skills = svc.SkillSummary()
		}
		if svc.SandboxSummary != nil {
			out.Sandbox = svc.SandboxSummary()
		}
		if svc.LSPSummary != nil {
			out.LSP = svc.LSPSummary()
		}
		if svc.MCPSummary != nil {
			out.MCP = svc.MCPSummary()
		}
		if svc.GoalScheduler != nil {
			out.GoalScheduler = svc.GoalScheduler()
		}
		if svc.GoalList != nil {
			out.Goals = svc.GoalList()
		}
	}
	if s.app != nil && s.app.HookEngine != nil && out.Hooks.TotalHandlers == 0 && len(out.Hooks.Recent) == 0 {
		out.Hooks = hookSummaryForCommands(s.app.HookEngine)
	}
	if s.app != nil && s.app.SkillManager != nil && out.Skills.TotalSkills == 0 && len(out.Skills.Skills) == 0 {
		out.Skills = skillSummaryForCommands(s.app.SkillManager)
	}
	if s.app != nil && s.app.SandboxManager != nil {
		out.SandboxLevel = s.app.SandboxManager.Level().String()
		out.Sandbox = sandboxSummaryForCommands(s.app.SandboxManager)
	}
	if s.app != nil && s.app.LSPManager != nil && out.LSP.ActiveServers == 0 && len(out.LSP.OpenFiles) == 0 {
		out.LSP = lspSummaryForCommands(s.app.LSPManager)
	}
	if s.app != nil && s.app.MCPManager != nil && out.MCP.Configured == 0 && len(out.MCP.Servers) == 0 {
		out.MCP = mcpSummaryForCommands(s.app.MCPManager)
	}
	if s.app != nil && s.app.CommandRegistry != nil {
		for _, def := range s.app.CommandRegistry.List() {
			out.Commands = append(out.Commands, commandInfo{
				Name:         def.Name,
				Description:  def.Description,
				Type:         string(def.Type),
				Category:     string(def.Category),
				ArgumentHint: def.ArgumentHint,
				WhenToUse:    def.WhenToUse,
				Priority:     def.Priority,
			})
		}
	}
	if includeGitDiff {
		out.Git = s.gitSummaryFor(out.WorkingDir)
	} else {
		out.Git = s.gitSummaryQuickFor(out.WorkingDir)
	}
	out.Logs = s.runtimeLogSummary(out.Hooks)
	out.AgentGovernance = s.agentGovernanceForSession(sessionID)
	if sessionID != "" && s.app != nil && s.app.DB != nil {
		out.SessionStats = s.sessionRuntimeStats(sessionID)
	}
	out.DeepSeekLong = s.deepSeekLongSessionSummary(sessionID, out.SessionStats)
	out.Credentials = webCredentialSummaryFor(s.cfg)
	if len(out.LSP.Diagnostics) > 0 {
		s.recordDiagnosticsHistory(out.LSP.Diagnostics)
	}
	out.History = s.historySummary()

	var buf bytes.Buffer
	if err := json.NewEncoder(&buf).Encode(out); err != nil {
		webHTTPError(w, err, http.StatusInternalServerError)
		return
	}
	body := buf.Bytes()
	s.storeStatusResponse(sessionID, includeGitDiff, body)
	_, _ = w.Write(body)
}

const webStatusCacheTTL = time.Second

type webStatusCacheEntry struct {
	SessionID      string
	IncludeGitDiff bool
	ExpiresAt      int64
	Body           []byte
}

func (s *webServer) cachedStatusResponse(sessionID string, includeGitDiff bool) ([]byte, bool) {
	if s == nil {
		return nil, false
	}
	now := time.Now().UnixNano()
	s.statusMu.Lock()
	defer s.statusMu.Unlock()
	cached := s.statusCache
	if cached.SessionID != sessionID || cached.IncludeGitDiff != includeGitDiff || cached.ExpiresAt <= now || len(cached.Body) == 0 {
		return nil, false
	}
	body := make([]byte, len(cached.Body))
	copy(body, cached.Body)
	return body, true
}

func (s *webServer) storeStatusResponse(sessionID string, includeGitDiff bool, body []byte) {
	if s == nil || len(body) == 0 {
		return
	}
	cached := make([]byte, len(body))
	copy(cached, body)
	s.statusMu.Lock()
	defer s.statusMu.Unlock()
	s.statusCache = webStatusCacheEntry{
		SessionID:      sessionID,
		IncludeGitDiff: includeGitDiff,
		ExpiresAt:      time.Now().Add(webStatusCacheTTL).UnixNano(),
		Body:           cached,
	}
}

func (s *webServer) clearStatusCache() {
	if s == nil {
		return
	}
	s.statusMu.Lock()
	defer s.statusMu.Unlock()
	s.statusCache = webStatusCacheEntry{}
}

func webStatusIncludeGitDiff(r *http.Request) bool {
	if r == nil {
		return false
	}
	raw := strings.TrimSpace(r.URL.Query().Get("include_git_diff"))
	return raw == "1" || strings.EqualFold(raw, "true") || strings.EqualFold(raw, "yes")
}

func formatProjectMemoryKey(group, key string) string {
	key = strings.TrimSpace(key)
	if key == "" {
		return ""
	}
	normalized := normalizeProjectMemoryGroup(group, key)
	if normalized == "" {
		return key
	}
	if existing, rest := splitProjectMemoryKey(key); rest != key && existing == normalized {
		return fmt.Sprintf("%s.%s", existing, rest)
	}
	return fmt.Sprintf("%s.%s", normalized, key)
}

// shellAllowedPrefixes 定义 shell action 允许执行的命令前缀白名单。
// 可通过 ALARIC_SHELL_ALLOW_EXTRA 环境变量追加额外命令（逗号分隔）。
var shellAllowedPrefixes = []string{
	"git status", "git log", "git diff", "git branch", "git remote",
	"ls", "dir", "pwd", "echo", "cat", "head", "tail", "find", "which",
	"npm run", "npm test", "npm lint", "npm list",
	"go test", "go build", "go vet", "go mod", "go list", "go run",
	"python3", "python", "node",
	"cargo test", "cargo build", "cargo check",
	"make", "cmake",
}

// shellMetaChars 包含不允许紧跟在白名单前缀后的 shell 元字符。
// 如果白名单前缀后紧跟这些字符，说明命令被注入了额外操作。
var shellMetaChars = ";|&$`()><\n\r"

// shellExtraAllowed 缓存 ALARIC_SHELL_ALLOW_EXTRA 解析后的合法条目。
var shellExtraAllowed []string

var shellExtraOnce sync.Once

// loadShellExtra 解析 ALARIC_SHELL_ALLOW_EXTRA 环境变量，过滤含元字符的条目并记录审计日志。
func loadShellExtra() {
	extra := os.Getenv("ALARIC_SHELL_ALLOW_EXTRA")
	if extra == "" {
		return
	}
	var valid []string
	for _, p := range strings.Split(extra, ",") {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		if strings.ContainsAny(p, shellMetaChars) {
			slog.Warn("shell.extra_rejected", "entry", p, "reason", "contains shell meta characters")
			continue
		}
		valid = append(valid, strings.ToLower(p))
	}
	if len(valid) > 0 {
		slog.Info("shell.extra_loaded", "commands", valid)
	}
	shellExtraAllowed = valid
}

// shellCodeExecFlags 是解释器中可执行任意代码的参数，必须拒绝
var shellCodeExecFlags = []string{"-c", "-e", "--eval", "--exec", "--command"}

func isShellCommandAllowed(cmd string) bool {
	lower := strings.ToLower(strings.TrimSpace(cmd))
	for _, prefix := range shellAllowedPrefixes {
		if !strings.HasPrefix(lower, prefix) {
			continue
		}
		rest := lower[len(prefix):]
		if rest == "" {
			return true
		}
		// 前缀后紧跟 shell 元字符 → 拒绝（如 "git log;rm -rf /"）
		if strings.ContainsAny(string(rest[0]), shellMetaChars) {
			return false
		}
		// 前缀后是空格，检查参数部分是否包含注入的元字符
		if rest[0] == ' ' && strings.ContainsAny(rest, shellMetaChars) {
			return false
		}
		// 检查解释器代码执行参数（如 "python -c ..."、"node -e ..."）
		if rest[0] == ' ' {
			args := strings.Fields(rest)
			for _, arg := range args {
				for _, flag := range shellCodeExecFlags {
					if arg == flag {
						return false
					}
				}
			}
		}
		return true
	}
	// 支持通过环境变量追加额外允许的命令（延迟加载+格式校验）
	shellExtraOnce.Do(loadShellExtra)
	for _, prefix := range shellExtraAllowed {
		if !strings.HasPrefix(lower, prefix) {
			continue
		}
		rest := lower[len(prefix):]
		if rest == "" {
			return true
		}
		if strings.ContainsAny(string(rest[0]), shellMetaChars) {
			return false
		}
		if rest[0] == ' ' && strings.ContainsAny(rest, shellMetaChars) {
			return false
		}
		if rest[0] == ' ' {
			args := strings.Fields(rest)
			for _, arg := range args {
				for _, flag := range shellCodeExecFlags {
					if arg == flag {
						return false
					}
				}
			}
		}
		return true
	}
	return false
}
