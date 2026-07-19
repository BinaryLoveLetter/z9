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
	"github.com/alaric-ai/alaric/internal/permission"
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
			Path    string `json:"path"`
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
			shellAllowed := isShellCommandAllowed(action.Command)
			s.recordWebStatusShellPermissionAudit(r, action.Command, shellAllowed)
			if !shellAllowed {
				webJSONError(w, http.StatusForbidden, "command not allowed")
				return
			}
			workingDir, ok := s.configuredWorkingDir()
			if !ok {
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
		case "open_project":
			path, canceled, err := s.openProjectFolder(action.Path)
			if err != nil {
				webJSONError(w, http.StatusInternalServerError, webFriendlyError(err))
			} else {
				webJSON(w, http.StatusOK, map[string]any{"path": path, "canceled": canceled})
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

	type statusInfo struct {
		Model           string                        `json:"model"`
		Provider        string                        `json:"provider"`
		WorkingDir      string                        `json:"working_dir"`
		PermissionMode  string                        `json:"permission_mode"`
		SandboxLevel    string                        `json:"sandbox_level"`
		MaxTurns        int                           `json:"max_turns"`
		ModelRuntime    commands.ModelRuntimeSummary  `json:"model_runtime"`
		Commands        []webStatusCommandInfo        `json:"commands"`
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
		AgentReviews    webAgentReviewSummary         `json:"agent_reviews"`
		Memories        []webMemoryItem               `json:"memories"`
		Credentials     webCredentialSummary          `json:"credentials"`
		LocalEnv        webLocalEnvironmentSummary    `json:"local_environment"`
		PermissionAudit webPermissionAuditSummary     `json:"permission_audit"`
		DeepSeekLong    webDeepSeekLongSessionSummary `json:"deepseek_long_session"`
		ProcessHealth   webProcessHealthSummary       `json:"process_health"`
		History         webHistorySummary             `json:"history"`
		Vision          types.VisionCapabilities      `json:"vision"`
		Desktop         desktop.Capabilities          `json:"desktop"`
		SessionStats    *webSessionRuntimeStats       `json:"session_stats,omitempty"`
		RecoverySummary webRecoverySummary            `json:"recovery_summary"`
	}

	cfg := s.effectiveConfig()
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
		LocalEnv:        webLocalEnvironmentSummaryFor(cfg),
		PermissionAudit: s.permissionAuditSummary(),
		ProcessHealth:   s.processHealthSummary(),
		History:         webHistorySummary{TestRuns: []webHistoryTestRun{}, Diagnostics: []webHistoryDiagnostic{}, Process: []webProcessHealthPoint{}},
		Vision:          webVisionCapabilities(cfg),
		Desktop:         webDesktopCapabilities(),
		RecoverySummary: s.recoverySummary(),
	}
	if cfg != nil {
		out.ModelRuntime = modelRuntimeSummaryForConfig(cfg)
		if cfg.WorkingDir != "" {
			out.WorkingDir = cfg.WorkingDir
		}
		if cfg.DefaultModel != "" {
			out.Model = string(cfg.DefaultModel)
		}
		if cfg.DefaultProvider != "" {
			out.Provider = string(cfg.DefaultProvider)
		}
		if cfg.PermissionMode != "" {
			out.PermissionMode = string(cfg.PermissionMode)
		}
		if cfg.MaxTurns > 0 {
			out.MaxTurns = cfg.MaxTurns
		}
		if cfg.SandboxEnabled {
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
	if s.app != nil {
		out.Commands = webStatusCommandInfoList(s.app.CommandRegistry)
	}
	if includeGitDiff {
		out.Git = s.gitSummaryFor(out.WorkingDir)
	} else {
		out.Git = s.gitSummaryQuickFor(out.WorkingDir)
	}
	out.Logs = s.runtimeLogSummary(out.Hooks)
	out.AgentGovernance = s.agentGovernanceForSession(sessionID)
	out.AgentReviews = s.agentReviewSummary(sessionID)
	if sessionID != "" && s.app != nil && s.app.DB != nil {
		out.SessionStats = s.sessionRuntimeStats(sessionID)
	}
	out.DeepSeekLong = s.deepSeekLongSessionSummary(sessionID, out.SessionStats)
	out.Credentials = webCredentialSummaryFor(cfg)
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

type webStatusCommandInfo struct {
	Name         string `json:"name"`
	Description  string `json:"description"`
	Type         string `json:"type"`
	Category     string `json:"category"`
	ArgumentHint string `json:"argument_hint"`
	WhenToUse    string `json:"when_to_use"`
	Priority     int    `json:"priority"`
}

func webStatusCommandInfoList(registry *commands.Registry) []webStatusCommandInfo {
	if registry == nil {
		return nil
	}
	defs := registry.List()
	out := make([]webStatusCommandInfo, 0, len(defs))
	for _, def := range defs {
		out = append(out, webStatusCommandInfo{
			Name:         def.Name,
			Description:  def.Description,
			Type:         string(def.Type),
			Category:     string(def.Category),
			ArgumentHint: def.ArgumentHint,
			WhenToUse:    def.WhenToUse,
			Priority:     def.Priority,
		})
	}
	return out
}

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
	// storeStatusResponse owns this immutable copy; callers must treat the returned body as read-only.
	return cached.Body, true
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

type webPermissionAuditSummary struct {
	Enabled          bool                                 `json:"enabled"`
	Count            int                                  `json:"count"`
	Recent           []permission.PermissionAuditRecord   `json:"recent"`
	Replay           webPermissionAuditReplaySummary      `json:"replay"`
	BoundaryCoverage []webPermissionAuditBoundaryCoverage `json:"boundary_coverage"`
}

type webPermissionAuditReplaySummary struct {
	CheckedCount int                              `json:"checked_count"`
	DriftCount   int                              `json:"drift_count"`
	Recent       []webPermissionAuditReplayRecord `json:"recent"`
}

type webPermissionAuditReplayRecord struct {
	Sequence          int64  `json:"sequence"`
	ToolName          string `json:"tool_name"`
	OriginalBehavior  string `json:"original_behavior"`
	CurrentBehavior   string `json:"current_behavior"`
	CurrentReason     string `json:"current_reason,omitempty"`
	CurrentRule       string `json:"current_rule,omitempty"`
	MatchesHistorical bool   `json:"matches_historical"`
	InputWasTruncated bool   `json:"input_was_truncated,omitempty"`
}

type webPermissionAuditBoundaryCoverage struct {
	Boundary      string   `json:"boundary"`
	Tools         []string `json:"tools"`
	ObservedTools []string `json:"observed_tools"`
	RecentCount   int      `json:"recent_count"`
	LastSequence  int64    `json:"last_sequence,omitempty"`
	LastCheckedAt int64    `json:"last_checked_at,omitempty"`
	LastBehavior  string   `json:"last_behavior,omitempty"`
	LastRule      string   `json:"last_rule,omitempty"`
	LastReason    string   `json:"last_reason,omitempty"`
}

type webPermissionAuditBoundarySpec struct {
	Boundary string
	Tools    []string
	Match    func(permission.PermissionAuditRecord) bool
}

const webStatusShellAllowlistRule = "web_status_shell_allowlist"

func (s *webServer) recordWebStatusShellPermissionAudit(r *http.Request, command string, allowed bool) {
	if s == nil || s.app == nil || s.app.PermissionEngine == nil {
		return
	}
	decision := types.PermissionDecision{
		Behavior: "allow",
		Reason:   "status shell command matched local allowlist",
		Rule:     webStatusShellAllowlistRule,
	}
	if !allowed {
		decision = types.PermissionDecision{
			Behavior: "deny",
			Reason:   "status shell command rejected by local allowlist",
			Rule:     webStatusShellAllowlistRule,
		}
	}
	sessionID := ""
	if r != nil {
		sessionID = strings.TrimSpace(r.URL.Query().Get("session_id"))
	}
	s.app.PermissionEngine.RecordAuditDecision("bash", command, types.ToolContext{
		SessionID: sessionID,
		CallID:    "web-status-shell",
	}, decision)
}

func (s *webServer) permissionAuditSummary() webPermissionAuditSummary {
	out := webPermissionAuditSummary{Recent: []permission.PermissionAuditRecord{}}
	if s == nil || s.app == nil || s.app.PermissionEngine == nil {
		return out
	}
	trail := s.app.PermissionEngine.AuditTrail()
	return s.permissionAuditSummaryForTrail(trail)
}

func (s *webServer) permissionAuditSummaryForSession(sessionID string) webPermissionAuditSummary {
	out := webPermissionAuditSummary{Recent: []permission.PermissionAuditRecord{}}
	if s == nil || s.app == nil || s.app.PermissionEngine == nil {
		return out
	}
	sessionID = strings.TrimSpace(sessionID)
	trail := s.app.PermissionEngine.AuditTrail()
	if sessionID != "" {
		filtered := trail[:0]
		for _, record := range trail {
			if record.SessionID == sessionID {
				filtered = append(filtered, record)
			}
		}
		trail = filtered
	}
	return s.permissionAuditSummaryForTrail(trail)
}

func (s *webServer) permissionAuditSummaryForTrail(trail []permission.PermissionAuditRecord) webPermissionAuditSummary {
	out := webPermissionAuditSummary{Recent: []permission.PermissionAuditRecord{}}
	out.Enabled = true
	out.Count = len(trail)
	out.BoundaryCoverage = permissionAuditBoundaryCoverage(trail)
	if len(trail) > 20 {
		trail = trail[len(trail)-20:]
	}
	out.Recent = append([]permission.PermissionAuditRecord(nil), trail...)
	out.Replay = s.permissionAuditReplaySummary(trail)
	return out
}

func permissionAuditBoundaryCoverage(trail []permission.PermissionAuditRecord) []webPermissionAuditBoundaryCoverage {
	specs := permissionAuditBoundarySpecs()
	out := make([]webPermissionAuditBoundaryCoverage, 0, len(specs))
	for _, spec := range specs {
		coverage := webPermissionAuditBoundaryCoverage{
			Boundary:      spec.Boundary,
			Tools:         append([]string(nil), spec.Tools...),
			ObservedTools: []string{},
		}
		seenTools := map[string]bool{}
		for _, record := range trail {
			if !spec.Match(record) {
				continue
			}
			coverage.RecentCount++
			if !seenTools[record.ToolName] {
				seenTools[record.ToolName] = true
				coverage.ObservedTools = append(coverage.ObservedTools, record.ToolName)
			}
			coverage.LastSequence = record.Sequence
			coverage.LastCheckedAt = record.CheckedAt.Unix()
			coverage.LastBehavior = record.Behavior
			coverage.LastRule = record.Rule
			coverage.LastReason = record.Reason
		}
		out = append(out, coverage)
	}
	return out
}

func permissionAuditBoundarySpecs() []webPermissionAuditBoundarySpec {
	return []webPermissionAuditBoundarySpec{
		{
			Boundary: "bash",
			Tools:    []string{"bash"},
			Match: func(record permission.PermissionAuditRecord) bool {
				return record.ToolName == "bash"
			},
		},
		{
			Boundary: "mcp",
			Tools:    []string{"mcp_call_tool", "mcp_*"},
			Match: func(record permission.PermissionAuditRecord) bool {
				return record.ToolName == "mcp_call_tool" || strings.HasPrefix(record.ToolName, "mcp_")
			},
		},
		{
			Boundary: "network",
			Tools:    []string{"web_fetch", "web_search"},
			Match: func(record permission.PermissionAuditRecord) bool {
				return record.ToolName == "web_fetch" || record.ToolName == "web_search"
			},
		},
		{
			Boundary: "file_write",
			Tools: []string{
				"write", "edit", "patch", "search_replace", "create_directory", "delete_file",
				"copy_file", "move_file", "code_generate", "format_code", "batch_rename",
				"batch_replace", "batch_delete", "batch_copy", "batch_move", "export_to_file",
			},
			Match: func(record permission.PermissionAuditRecord) bool {
				return permissionAuditFileWriteTool(record.ToolName)
			},
		},
		{
			Boundary: "git",
			Tools: []string{
				"git_commit", "git_branch", "git_auto_commit", "git_smart_push",
				"git_smart_pull", "git_conflict_resolver", "bash:git *",
			},
			Match: func(record permission.PermissionAuditRecord) bool {
				return permissionAuditGitTool(record.ToolName) || permissionAuditBashGitCommand(record)
			},
		},
	}
}

func permissionAuditFileWriteTool(toolName string) bool {
	switch toolName {
	case "write", "edit", "patch", "search_replace", "create_directory", "delete_file",
		"copy_file", "move_file", "code_generate", "format_code", "batch_rename",
		"batch_replace", "batch_delete", "batch_copy", "batch_move", "export_to_file":
		return true
	default:
		return false
	}
}

func permissionAuditGitTool(toolName string) bool {
	switch toolName {
	case "git_commit", "git_branch", "git_auto_commit", "git_smart_push", "git_smart_pull", "git_conflict_resolver":
		return true
	default:
		return false
	}
}

func permissionAuditBashGitCommand(record permission.PermissionAuditRecord) bool {
	if record.ToolName != "bash" {
		return false
	}
	return strings.HasPrefix(strings.ToLower(strings.TrimSpace(record.Input)), "git ")
}

func (s *webServer) permissionAuditReplaySummary(trail []permission.PermissionAuditRecord) webPermissionAuditReplaySummary {
	out := webPermissionAuditReplaySummary{Recent: []webPermissionAuditReplayRecord{}}
	if s == nil || s.app == nil || s.app.PermissionEngine == nil || len(trail) == 0 {
		return out
	}
	out.CheckedCount = len(trail)
	for _, record := range trail {
		current := s.permissionAuditReplayDecision(record)
		matches := current.Behavior == record.Behavior && current.Rule == record.Rule
		if !matches {
			out.DriftCount++
		}
		out.Recent = append(out.Recent, webPermissionAuditReplayRecord{
			Sequence:          record.Sequence,
			ToolName:          record.ToolName,
			OriginalBehavior:  record.Behavior,
			CurrentBehavior:   current.Behavior,
			CurrentReason:     current.Reason,
			CurrentRule:       current.Rule,
			MatchesHistorical: matches,
			InputWasTruncated: record.InputTruncated,
		})
	}
	return out
}

func (s *webServer) permissionAuditReplayDecision(record permission.PermissionAuditRecord) types.PermissionDecision {
	if record.ToolName == "bash" && record.Rule == webStatusShellAllowlistRule {
		if record.InputTruncated || strings.Contains(record.Input, "<redacted>") {
			return types.PermissionDecision{
				Behavior: record.Behavior,
				Reason:   "status shell replay kept historical decision for redacted input",
				Rule:     webStatusShellAllowlistRule,
			}
		}
		if isShellCommandAllowed(record.Input) {
			return types.PermissionDecision{
				Behavior: "allow",
				Reason:   "status shell command still matches local allowlist",
				Rule:     webStatusShellAllowlistRule,
			}
		}
		return types.PermissionDecision{
			Behavior: "deny",
			Reason:   "status shell command no longer matches local allowlist",
			Rule:     webStatusShellAllowlistRule,
		}
	}
	return s.app.PermissionEngine.ReplayAuditRecord(record, types.ToolContext{})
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
	if lower == "" {
		return false
	}

	decision := shellPermissionDecision(cmd)
	if decision.Behavior == "deny" {
		return false
	}

	allowed := decision.Behavior == "allow" || shellAllowedByPrefixes(lower, shellAllowedPrefixes)
	if !allowed {
		// 支持通过环境变量追加额外允许的命令（延迟加载+格式校验）
		shellExtraOnce.Do(loadShellExtra)
		allowed = shellAllowedByPrefixes(lower, shellExtraAllowed)
	}
	if !allowed {
		return false
	}
	return shellCommandArgumentsAllowed(lower)
}

func shellPermissionDecision(cmd string) types.PermissionDecision {
	engine := permission.NewEngine(types.ModeDefault)
	engine.AddRules(permission.DefaultDenyRules())
	engine.AddRules(permission.SafeGitRules())
	engine.AddRules(permission.SafeNpmRules())
	engine.AddRules(permission.SafeBuildRules())
	return engine.Check("bash", cmd, types.ToolContext{})
}

func shellCommandArgumentsAllowed(lower string) bool {
	tokens := shellCommandTokens(lower)
	if len(tokens) == 0 {
		return false
	}
	switch tokens[0] {
	case "git":
		return shellGitArgumentsAllowed(tokens[1:])
	case "cat", "head", "tail":
		return shellHasPositionalArg(tokens[1:]) && !shellArgsContainUnsafePath(tokens[1:])
	case "find":
		return shellFindArgumentsAllowed(tokens[1:])
	case "ls", "dir":
		return !shellArgsContainUnsafePath(tokens[1:])
	case "python", "python3", "node":
		return !shellArgsContainUnsafePath(tokens[1:])
	case "go":
		if len(tokens) <= 2 {
			return true
		}
		return !shellArgsContainUnsafePath(tokens[2:])
	default:
		return true
	}
}

func shellCommandTokens(cmd string) []string {
	raw := strings.Fields(cmd)
	tokens := make([]string, 0, len(raw))
	for _, token := range raw {
		token = strings.Trim(token, " \t\r\n\"'`")
		if token != "" {
			tokens = append(tokens, token)
		}
	}
	return tokens
}

func shellGitArgumentsAllowed(args []string) bool {
	if len(args) == 0 {
		return false
	}
	switch args[0] {
	case "status", "branch", "remote":
		return !shellArgsContainDisallowed(args[1:], "--output", "--output=") && !shellArgsContainUnsafePath(args[1:])
	case "diff":
		return !shellArgsContainDisallowed(args[1:], "--output", "--output=", "--no-index", "--ext-diff", "--textconv") && !shellArgsContainUnsafePath(args[1:])
	case "log":
		return !shellArgsContainDisallowed(args[1:], "--output", "--output=", "--ext-diff") && !shellArgsContainUnsafePath(args[1:])
	default:
		return false
	}
}

func shellFindArgumentsAllowed(args []string) bool {
	if len(args) == 0 {
		return false
	}
	if shellArgsContainDisallowed(args, "-delete", "-exec", "-execdir", "-ok", "-okdir", "-fprint", "-fprintf", "-fls") {
		return false
	}
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch arg {
		case "-name", "-iname":
			if i+1 >= len(args) || shellFindNamePatternUnsafe(args[i+1]) {
				return false
			}
			i++
			continue
		}
		if shellArgContainsUnsafePath(arg) {
			return false
		}
	}
	return true
}

func shellFindNamePatternUnsafe(pattern string) bool {
	pattern = strings.Trim(pattern, " \t\r\n\"'`")
	if pattern == "" {
		return true
	}
	normalized := strings.ReplaceAll(pattern, "\\", "/")
	lower := strings.ToLower(normalized)
	if strings.Contains(lower, "/") || strings.Contains(lower, "..") || strings.Contains(lower, ".env") {
		return true
	}
	return webWorkspaceSensitiveLowerName(lower)
}

func shellHasPositionalArg(args []string) bool {
	for _, arg := range args {
		if arg == "--" {
			continue
		}
		if strings.HasPrefix(arg, "-") {
			continue
		}
		return true
	}
	return false
}

func shellArgsContainDisallowed(args []string, disallowed ...string) bool {
	for _, arg := range args {
		for _, prefix := range disallowed {
			if arg == prefix || strings.HasPrefix(arg, prefix+"=") {
				return true
			}
		}
	}
	return false
}

func shellArgsContainUnsafePath(args []string) bool {
	for _, arg := range args {
		if shellArgContainsUnsafePath(arg) {
			return true
		}
	}
	return false
}

func shellArgContainsUnsafePath(arg string) bool {
	arg = strings.Trim(arg, " \t\r\n\"'`")
	if arg == "" || arg == "--" {
		return false
	}
	if strings.HasPrefix(arg, "--") {
		if idx := strings.Index(arg, "="); idx >= 0 {
			return shellPathSyntaxUnsafe(arg[idx+1:])
		}
		return false
	}
	if strings.HasPrefix(arg, "-") {
		return false
	}
	return shellPathSyntaxUnsafe(arg)
}

func shellPathSyntaxUnsafe(value string) bool {
	value = strings.Trim(value, " \t\r\n\"'`")
	if value == "" {
		return false
	}
	normalized := strings.ReplaceAll(value, "\\", "/")
	lower := strings.ToLower(normalized)
	switch {
	case strings.HasPrefix(lower, "/"):
		return true
	case strings.HasPrefix(lower, "~/") || lower == "~":
		return true
	case strings.HasPrefix(lower, "$home") || strings.HasPrefix(lower, "%userprofile%"):
		return true
	case len(lower) >= 2 && lower[1] == ':':
		return true
	}
	trimmed := strings.Trim(normalized, "/")
	for _, part := range strings.Split(trimmed, "/") {
		if part == ".." {
			return true
		}
	}
	if strings.ContainsAny(normalized, "*?[") {
		return true
	}
	rel := strings.TrimPrefix(trimmed, "./")
	return webWorkspaceSkipRel(rel)
}

func shellAllowedByPrefixes(lower string, prefixes []string) bool {
	for _, prefix := range prefixes {
		if !strings.HasPrefix(lower, prefix) {
			continue
		}
		rest := lower[len(prefix):]
		if rest == "" {
			return true
		}
		if !isShellArgSeparator(rest[0]) {
			return false
		}
		if strings.ContainsAny(rest, shellMetaChars) {
			return false
		}
		args := strings.Fields(rest)
		for _, arg := range args {
			for _, flag := range shellCodeExecFlags {
				if arg == flag || strings.HasPrefix(arg, flag+"=") {
					return false
				}
			}
		}
		return true
	}
	return false
}

func isShellArgSeparator(ch byte) bool {
	return ch == ' ' || ch == '\t' || ch == '\n' || ch == '\r'
}
