package app

import (
	"encoding/json"
	"net/http"
	"os/exec"
	"strings"

	"github.com/alaric-ai/alaric/internal/db"
	"github.com/alaric-ai/alaric/internal/types"
)

func (s *webServer) handleUsage(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		webJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	sessionID := strings.TrimSpace(r.URL.Query().Get("session_id"))
	if sessionID == "" {
		webJSONError(w, http.StatusBadRequest, "session_id required")
		return
	}
	if !validWebSessionID(sessionID) {
		webJSONError(w, http.StatusBadRequest, "invalid session_id")
		return
	}
	if s == nil || s.app == nil || s.app.DB == nil {
		webJSONError(w, http.StatusServiceUnavailable, "db not available")
		return
	}
	sessionUsage, todayUsage, monthUsage := s.app.DB.GetUsageSummary(sessionID)
	webJSON(w, http.StatusOK, map[string]any{
		"session_cost":          sessionUsage.Cost,
		"today_cost":            todayUsage.Cost,
		"month_cost":            monthUsage.Cost,
		"session_usage":         sessionUsage,
		"today_usage":           todayUsage,
		"month_usage":           monthUsage,
		"cache_hit_rate":        monthUsage.CacheHitRate,
		"cache_reusable_rate":   monthUsage.CacheReusableRate,
		"cache_read_tokens":     monthUsage.CacheReadTokens,
		"cache_creation_tokens": monthUsage.CacheCreationTokens,
		"input_tokens":          monthUsage.InputTokens,
		"output_tokens":         monthUsage.OutputTokens,
		"by_model":              monthUsage.ByModel,
	})
}

func (s *webServer) handleSessionTitle(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		webJSONError(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	var req struct {
		SessionID string `json:"session_id"`
		Title     string `json:"title"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		webJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid json"})
		return
	}
	req.SessionID = strings.TrimSpace(req.SessionID)
	req.Title = strings.TrimSpace(req.Title)
	if req.SessionID == "" || req.Title == "" {
		webJSON(w, http.StatusBadRequest, map[string]any{"error": "session_id and title required"})
		return
	}
	if !validWebSessionID(req.SessionID) {
		webJSONError(w, http.StatusBadRequest, "invalid session_id")
		return
	}
	if s == nil || s.app == nil || s.app.DB == nil {
		webJSONError(w, http.StatusServiceUnavailable, "db not available")
		return
	}
	if err := s.app.DB.SetSessionTitle(req.SessionID, req.Title); err != nil {
		webJSON(w, http.StatusOK, map[string]any{"error": webFriendlyError(err)})
		return
	}
	webJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *webServer) handleSessionModel(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		webJSONError(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	var req struct {
		SessionID string `json:"session_id"`
		ModelID   string `json:"model_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		webJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid json"})
		return
	}
	req.SessionID = strings.TrimSpace(req.SessionID)
	req.ModelID = strings.TrimSpace(req.ModelID)
	if req.SessionID == "" {
		webJSON(w, http.StatusBadRequest, map[string]any{"error": "session_id required"})
		return
	}
	if !validWebSessionID(req.SessionID) {
		webJSONError(w, http.StatusBadRequest, "invalid session_id")
		return
	}
	if s == nil || s.app == nil || s.app.DB == nil {
		webJSONError(w, http.StatusServiceUnavailable, "db not available")
		return
	}
	if err := s.app.DB.SetSessionModel(req.SessionID, req.ModelID); err != nil {
		webJSON(w, http.StatusOK, map[string]any{"error": webFriendlyError(err)})
		return
	}
	webJSON(w, http.StatusOK, map[string]any{"ok": true})
}

// handleSettings serves GET (read) and POST (update) for web settings.
// The AI can also modify the underlying file with its edit tool.
func (s *webServer) handleSettings(w http.ResponseWriter, r *http.Request) {
	if s == nil || s.settings == nil {
		webJSONError(w, http.StatusServiceUnavailable, "settings not available")
		return
	}
	switch r.Method {
	case "GET":
		s.settings.Reload()
		webJSON(w, http.StatusOK, s.settings.Snapshot())
	case "POST":
		var raw map[string]any
		if err := json.NewDecoder(r.Body).Decode(&raw); err != nil {
			webHTTPError(w, err, http.StatusBadRequest)
			return
		}

		s.settings.mu.Lock()
		if v, ok := raw["storyline_enabled"]; ok {
			if b, ok2 := v.(bool); ok2 {
				s.settings.StorylineEnabled = b
			}
		}
		if v, ok := raw["achievements_enabled"]; ok {
			if b, ok2 := v.(bool); ok2 {
				s.settings.AchievementsEnabled = b
			}
		}
		if v, ok := raw["mcp_enabled"]; ok {
			if b, ok2 := v.(bool); ok2 {
				s.settings.MCPEnabled = b
			}
		}
		if v, ok := raw["health_report_enabled"]; ok {
			if b, ok2 := v.(bool); ok2 {
				s.settings.HealthReportEnabled = b
			}
		}
		if v, ok := raw["digest_enabled"]; ok {
			if b, ok2 := v.(bool); ok2 {
				s.settings.DigestEnabled = b
			}
		}
		if v, ok := raw["context_hints_enabled"]; ok {
			if b, ok2 := v.(bool); ok2 {
				s.settings.ContextHintsEnabled = b
			}
		}
		if v, ok := raw["memory_enabled"]; ok {
			if b, ok2 := v.(bool); ok2 {
				s.settings.MemoryEnabled = b
			}
		}
		if v, ok := raw["approval_mode"]; ok {
			if str, ok2 := v.(string); ok2 {
				s.settings.ApprovalMode = str
			}
		}
		if v, ok := raw["auto_approve_safe"]; ok {
			if b, ok2 := v.(bool); ok2 {
				s.settings.AutoApproveSafe = b
			}
		}
		if v, ok := raw["auto_run_heavy_validation"]; ok {
			if b, ok2 := v.(bool); ok2 {
				s.settings.AutoRunHeavyValidation = b
			}
		}
		if v, ok := raw["local_runner_enabled"]; ok {
			if b, ok2 := v.(bool); ok2 {
				s.settings.LocalRunnerEnabled = b
			}
		}
		s.settings.mu.Unlock()

		if err := s.settings.Save(); err != nil {
			webJSONError(w, http.StatusInternalServerError, webFriendlyError(err))
			return
		}
		syncApprovalMode(s, s.settings.ApprovalMode)
		webJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	default:
		webJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func (s *webServer) handleChronicle(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		webJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if s == nil || s.app == nil || s.app.DB == nil {
		webJSONError(w, http.StatusServiceUnavailable, "db not available")
		return
	}
	cat := r.URL.Query().Get("category")
	results, _ := s.app.DB.GetChronicle(cat, 20)
	if results == nil {
		results = []map[string]any{}
	}
	webJSON(w, http.StatusOK, map[string]any{"entries": results})
}

// handleChronicleGenerate generates a grouped project memory entry from recent session messages.
func (s *webServer) handleChronicleGenerate(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		webJSONError(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	if s == nil || s.app == nil || s.app.DB == nil {
		webJSONError(w, http.StatusServiceUnavailable, "db not available")
		return
	}

	summary := s.latestChronicleSourceMessage()
	written := false
	group, key := "", ""
	if summary != "" {
		group, key = inferGeneratedMemoryTarget(summary)
		content := formatProjectMemoryKey(group, key) + ": " + summary
		if err := s.app.DB.WriteChronicle(content, "memory", "", 3); err == nil {
			written = true
		}
	}

	webJSON(w, http.StatusOK, map[string]any{
		"ok":      true,
		"written": written,
		"group":   group,
		"key":     key,
		"summary": summary,
	})
}

func (s *webServer) latestChronicleSourceMessage() string {
	if s == nil {
		return ""
	}
	type msgInfo struct{ role, text string }
	var recentMsgs []msgInfo
	s.sessions.Range(func(_, value any) bool {
		ws, ok := value.(*webSession)
		if !ok || ws == nil {
			return true
		}
		ws.mu.Lock()
		defer ws.mu.Unlock()
		for _, m := range ws.messages {
			if m.Role != types.RoleUser && m.Role != types.RoleAssistant {
				continue
			}
			text := ""
			for _, part := range m.Parts {
				switch p := part.(type) {
				case types.TextContent:
					text += p.Text
				case types.ReasoningContent:
					text += p.Content
				}
			}
			text = truncateForWebEvent(webRuntimeLogMessage(text), 200)
			if text != "" {
				recentMsgs = append(recentMsgs, msgInfo{string(m.Role), text})
			}
		}
		return true
	})
	for i := len(recentMsgs) - 1; i >= 0; i-- {
		if recentMsgs[i].role == string(types.RoleUser) {
			return truncateForWebEvent(recentMsgs[i].text, 80)
		}
	}
	return ""
}

func inferGeneratedMemoryTarget(summary string) (string, string) {
	lower := strings.ToLower(strings.TrimSpace(summary))
	switch {
	case strings.Contains(lower, "test") || strings.Contains(lower, "build") || strings.Contains(lower, "lint") || strings.Contains(lower, "验证") || strings.Contains(lower, "测试") || strings.Contains(lower, "构建"):
		return "validation", "recent"
	case strings.Contains(lower, "workflow") || strings.Contains(lower, "process") || strings.Contains(lower, "step") || strings.Contains(lower, "流程") || strings.Contains(lower, "步骤"):
		return "workflow", "recent"
	case strings.Contains(lower, "prefer") || strings.Contains(lower, "style") || strings.Contains(lower, "rule") || strings.Contains(lower, "偏好") || strings.Contains(lower, "风格") || strings.Contains(lower, "规则"):
		return "preference", "recent"
	default:
		return "other", "recent"
	}
}

func (s *webServer) handleSearch(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		webJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	q := r.URL.Query().Get("q")
	if q == "" {
		webJSON(w, http.StatusOK, map[string]any{"results": []any{}})
		return
	}
	if s == nil || s.app == nil || s.app.DB == nil {
		webJSONError(w, http.StatusServiceUnavailable, "db not available")
		return
	}
	results, _ := s.app.DB.SearchMessages(q, 10)
	if results == nil {
		results = make([]db.SearchResult, 0)
	}
	webJSON(w, http.StatusOK, map[string]any{"results": results})
}

func (s *webServer) handleGitDiff(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		webJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	source := r.URL.Query().Get("source")
	file := r.URL.Query().Get("file")
	path := r.URL.Query().Get("path")
	if file == "" && path == "" {
		if source == "worktree" || source == "staged" || source == "untracked" || source == "all" {
			files := s.listGitChangedFiles(source)
			webJSON(w, http.StatusOK, map[string]any{"ok": true, "files": files})
			return
		}
	}
	if file != "" {
		root := s.webWorkingDir()
		_, rel, err := safeWorkspaceRelPath(root, file)
		if err != nil {
			webJSON(w, http.StatusBadRequest, webGitDiffResponse{Path: rel, Lines: []webPermissionDiffLine{}, Error: webFriendlyError(err)})
			return
		}
		if webWorkspaceSkipRel(rel) {
			webJSON(w, http.StatusForbidden, webGitDiffResponse{Path: rel, Lines: []webPermissionDiffLine{}, Error: "file is blocked from Web diff preview"})
			return
		}
		// #nosec G204 -- fixed git executable; rel is constrained by safeWorkspaceRelPath.
		cmd := exec.Command("git", "-C", root, "diff", "HEAD", "--", rel)
		out, _ := cmd.Output()
		safeDiff, _ := webSafeContent(string(out))
		webJSON(w, http.StatusOK, webGitDiffResponse{Path: rel, Diff: safeDiff})
		return
	}

	root := s.webWorkingDir()
	_, rel, err := safeWorkspaceRelPath(root, r.URL.Query().Get("path"))
	out := webGitDiffResponse{Path: rel, Lines: []webPermissionDiffLine{}}
	if err != nil {
		out.Error = webFriendlyError(err)
		webJSON(w, http.StatusBadRequest, out)
		return
	}
	if webWorkspaceSkipRel(rel) {
		out.Error = "file is blocked from Web diff preview"
		webJSON(w, http.StatusForbidden, out)
		return
	}
	out.Sources = webGitDiffSourcesFor(root, rel)
	out.Compare = webGitDiffCompareFor(out.Sources)
	diff, source, err := webGitDiffFor(root, rel, r.URL.Query().Get("source"))
	if err != nil {
		out.Error = webFriendlyError(err)
		webJSON(w, http.StatusBadRequest, out)
		return
	}
	text, redacted := webSafeContent(diff)
	lines, truncated := parseWebGitDiffLines(text, webWorkspaceDiffLineLimit)
	added, removed := webGitDiffStats(text)
	out.OK = true
	out.Path = rel
	out.Source = source
	out.Lines = lines
	out.Added = added
	out.Removed = removed
	out.Truncated = truncated
	out.Redacted = redacted
	webJSON(w, http.StatusOK, out)
}
