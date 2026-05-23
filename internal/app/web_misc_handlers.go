package app

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os/exec"
	"strings"

	"github.com/alaric-ai/alaric/internal/db"
	"github.com/alaric-ai/alaric/internal/types"
)

func (s *webServer) handleUsage(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	sessionID := r.URL.Query().Get("session_id")
	if sessionID == "" {
		json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": "session_id required"})
		return
	}
	if s == nil || s.app == nil || s.app.DB == nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": "db not available"})
		return
	}
	sessionCost := s.app.DB.GetSessionCost(sessionID)
	todayCost, monthCost := s.app.DB.GetCostSummary()
	json.NewEncoder(w).Encode(map[string]any{
		"session_cost": sessionCost,
		"today_cost":   todayCost,
		"month_cost":   monthCost,
	})
}

func (s *webServer) handleSessionTitle(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if r.Method != http.MethodPost {
		http.Error(w, "POST required", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		SessionID string `json:"session_id"`
		Title     string `json:"title"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.SessionID == "" || req.Title == "" {
		json.NewEncoder(w).Encode(map[string]any{"error": "session_id and title required"})
		return
	}
	if s == nil || s.app == nil || s.app.DB == nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": "db not available"})
		return
	}
	if err := s.app.DB.SetSessionTitle(req.SessionID, req.Title); err != nil {
		json.NewEncoder(w).Encode(map[string]any{"error": err.Error()})
		return
	}
	json.NewEncoder(w).Encode(map[string]any{"ok": true})
}

// handleSettings serves GET (read) and POST (update) for web settings.
// The AI can also modify the underlying file with its edit tool.
func (s *webServer) handleSettings(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if s == nil || s.settings == nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": "settings not available"})
		return
	}
	switch r.Method {
	case "GET":
		// Reload from disk in case AI edited the file
		s.settings.Reload()
		json.NewEncoder(w).Encode(s.settings.Snapshot())
	case "POST":
		var raw map[string]interface{}
		if err := json.NewDecoder(r.Body).Decode(&raw); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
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
		if v, ok := raw["review_enabled"]; ok {
			if b, ok2 := v.(bool); ok2 {
				s.settings.ReviewEnabled = b
			}
		}
		if v, ok := raw["war_room_enabled"]; ok {
			if b, ok2 := v.(bool); ok2 {
				s.settings.WarRoomEnabled = b
			}
		}
		if v, ok := raw["workshop_enabled"]; ok {
			if b, ok2 := v.(bool); ok2 {
				s.settings.WorkshopEnabled = b
			}
		}
		if v, ok := raw["memory_enabled"]; ok {
			if b, ok2 := v.(bool); ok2 {
				s.settings.MemoryEnabled = b
			}
		}
		if v, ok := raw["release_notes_enabled"]; ok {
			if b, ok2 := v.(bool); ok2 {
				s.settings.ReleaseNotesEnabled = b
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
		s.settings.mu.Unlock()

		if err := s.settings.Save(); err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": err.Error()})
			return
		}
		syncApprovalMode(s, s.settings.ApprovalMode)
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (s *webServer) handleChronicle(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if s == nil || s.app == nil || s.app.DB == nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": "db not available"})
		return
	}
	cat := r.URL.Query().Get("category")
	results, _ := s.app.DB.GetChronicle(cat, 20)
	if results == nil {
		results = []map[string]any{}
	}
	json.NewEncoder(w).Encode(map[string]any{"entries": results})
}

// handleChronicleGenerate generates a chronicle entry from recent session messages.
func (s *webServer) handleChronicleGenerate(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "POST required", http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if s == nil || s.app == nil || s.app.DB == nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": "db not available"})
		return
	}

	// Collect recent session messages as context
	type msgInfo struct{ role, text string }
	var recentMsgs []msgInfo
	s.sessions.Range(func(key, value any) bool {
		ws := value.(*webSession)
		ws.mu.Lock()
		for _, m := range ws.messages {
			if m.Role == "user" || m.Role == "assistant" {
				// Extract text from ContentPart interface
				var text string
				for _, part := range m.Parts {
					switch p := part.(type) {
					case types.TextContent:
						text += p.Text
					case types.ReasoningContent:
						text += p.Content
					}
				}
				if len(text) > 200 {
					text = text[:200] + "..."
				}
				recentMsgs = append(recentMsgs, msgInfo{string(m.Role), text})
			}
		}
		ws.mu.Unlock()
		return true
	})

	// Generate a chronicle entry based on recent context
	if len(recentMsgs) > 0 {
		summary := fmt.Sprintf("会话摘要 (%d 条消息)", len(recentMsgs)/2)
		// Try to extract a meaningful summary from the last user message
		for i := len(recentMsgs) - 1; i >= 0; i-- {
			if recentMsgs[i].role == "user" {
				summary = recentMsgs[i].text
				if len(summary) > 80 {
					summary = summary[:80] + "..."
				}
				break
			}
		}

		// Determine category from message content
		category := "general"
		lower := strings.ToLower(summary)
		switch {
		case strings.Contains(lower, "bug") || strings.Contains(lower, "fix") || strings.Contains(lower, "修复") || strings.Contains(lower, "错误"):
			category = "bug_fix"
		case strings.Contains(lower, "new") || strings.Contains(lower, "add") || strings.Contains(lower, "新增") || strings.Contains(lower, "实现"):
			category = "feature"
		case strings.Contains(lower, "refactor") || strings.Contains(lower, "重构") || strings.Contains(lower, "优化") || strings.Contains(lower, "改进"):
			category = "refactor"
		case strings.Contains(lower, "doc") || strings.Contains(lower, "文档") || strings.Contains(lower, "注释"):
			category = "docs"
		case strings.Contains(lower, "test") || strings.Contains(lower, "测试"):
			category = "test"
		}

		s.app.DB.WriteChronicle(summary, category, "", 3)
	}

	json.NewEncoder(w).Encode(map[string]any{"ok": true})
}

func (s *webServer) handleSearch(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	q := r.URL.Query().Get("q")
	if q == "" {
		json.NewEncoder(w).Encode(map[string]any{"results": []any{}})
		return
	}
	if s == nil || s.app == nil || s.app.DB == nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": "db not available"})
		return
	}
	results, _ := s.app.DB.SearchMessages(q, 10)
	if results == nil {
		results = make([]db.SearchResult, 0)
	}
	json.NewEncoder(w).Encode(map[string]any{"results": results})
}

func (s *webServer) handleGitDiff(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// If a specific file is requested, return its unified diff
	source := r.URL.Query().Get("source")
	file := r.URL.Query().Get("file")
	path := r.URL.Query().Get("path")
	if file == "" && path == "" {
		if source == "worktree" || source == "staged" || source == "untracked" || source == "all" {
			files := s.listGitChangedFiles(source)
			json.NewEncoder(w).Encode(map[string]any{"ok": true, "files": files})
			return
		}
	}
	if file != "" {
		root := s.webWorkingDir()
		cmd := exec.Command("git", "-C", root, "diff", "HEAD", "--", file)
		out, _ := cmd.Output()
		w.Header().Set("Content-Type", "text/plain")
		w.Write(out)
		return
	}

	root := s.webWorkingDir()
	_, rel, err := safeWorkspaceRelPath(root, r.URL.Query().Get("path"))
	out := webGitDiffResponse{Path: rel, Lines: []webPermissionDiffLine{}}
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		out.Error = err.Error()
		json.NewEncoder(w).Encode(out)
		return
	}
	if webWorkspaceSkipRel(rel) {
		w.WriteHeader(http.StatusForbidden)
		out.Error = "file is blocked from Web diff preview"
		json.NewEncoder(w).Encode(out)
		return
	}
	out.Sources = webGitDiffSourcesFor(root, rel)
	out.Compare = webGitDiffCompareFor(out.Sources)
	diff, source, err := webGitDiffFor(root, rel, r.URL.Query().Get("source"))
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		out.Error = err.Error()
		json.NewEncoder(w).Encode(out)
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
	json.NewEncoder(w).Encode(out)
}
