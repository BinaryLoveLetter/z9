package app

import (
	"os"
	"sort"
	"strings"

	"github.com/alaric-ai/alaric/internal/agent"
	"github.com/alaric-ai/alaric/internal/types"
)

const (
	webAgentReviewSessionScanLimit = 3
	webAgentReviewItemLimit        = 10
	webAgentReviewFilePreviewLimit = 8
)

type webAgentReviewSummary struct {
	Status            string               `json:"status"`
	NextAction        string               `json:"next_action"`
	PendingCount      int                  `json:"pending_count"`
	ReadyCount        int                  `json:"ready_count"`
	ManualReviewCount int                  `json:"manual_review_count"`
	StaleCount        int                  `json:"stale_count"`
	ResolvedCount     int                  `json:"resolved_count"`
	ScannedSessions   int                  `json:"scanned_sessions"`
	ScannedArtifacts  int                  `json:"scanned_artifacts"`
	Items             []webAgentReviewItem `json:"items"`
}

type webAgentReviewItem struct {
	SessionID      string   `json:"session_id"`
	SessionTitle   string   `json:"session_title,omitempty"`
	ThreadID       string   `json:"thread_id"`
	AgentName      string   `json:"agent_name,omitempty"`
	AgentRole      string   `json:"agent_role,omitempty"`
	RunStatus      string   `json:"run_status,omitempty"`
	ReviewStatus   string   `json:"review_status"`
	ReviewAction   string   `json:"review_action"`
	ReviewReason   string   `json:"review_reason,omitempty"`
	Worktree       string   `json:"worktree,omitempty"`
	WorktreeExists bool     `json:"worktree_exists"`
	FileCount      int      `json:"file_count"`
	Files          []string `json:"files,omitempty"`
	TruncatedFiles int      `json:"truncated_files,omitempty"`
	UpdatedAt      int64    `json:"updated_at,omitempty"`
}

type webAgentReviewArtifactState struct {
	Artifact  *agent.RunArtifact
	UpdatedAt int64
}

func (s *webServer) agentReviewSummary(sessionID string) webAgentReviewSummary {
	out := webAgentReviewSummary{
		Status:     "ready",
		NextAction: "none",
		Items:      []webAgentReviewItem{},
	}
	if s == nil || s.app == nil || s.app.DB == nil {
		out.Status = "unavailable"
		out.NextAction = "check_database"
		return out
	}
	sessions, ok := s.agentReviewScanSessions(sessionID)
	if !ok {
		out.Status = "unavailable"
		out.NextAction = "check_database"
		return out
	}
	for _, session := range sessions {
		events, err := s.app.DB.ListSessionEvents(session.ID, types.SessionEventFilter{
			Type:  types.SessionEventRunArtifact,
			Limit: 500,
		})
		if err != nil {
			continue
		}
		out.ScannedSessions++
		states := latestAgentReviewArtifactStates(events)
		out.ScannedArtifacts += len(states)
		for _, state := range states {
			art := state.Artifact
			if art == nil {
				continue
			}
			switch strings.TrimSpace(art.ReviewStatus) {
			case "ready":
				out.ReadyCount++
				out.PendingCount++
			case "manual_review":
				out.ManualReviewCount++
				out.PendingCount++
			case "applied", "discarded", "manual_merged":
				out.ResolvedCount++
				continue
			default:
				continue
			}
			item := buildAgentReviewItem(session, art, state.UpdatedAt)
			if !item.WorktreeExists {
				out.StaleCount++
			}
			if len(out.Items) < webAgentReviewItemLimit {
				out.Items = append(out.Items, item)
			}
		}
	}
	if out.PendingCount == 0 {
		return out
	}
	out.Status = "attention"
	switch {
	case out.StaleCount > 0:
		out.NextAction = "inspect_stale_worktree"
	case out.ManualReviewCount > 0:
		out.NextAction = "manual_merge_or_discard"
	default:
		out.NextAction = "open_agent_review"
	}
	return out
}

func (s *webServer) agentReviewScanSessions(sessionID string) ([]types.Session, bool) {
	sessionID = strings.TrimSpace(sessionID)
	if sessionID != "" {
		session, err := s.app.DB.GetSession(sessionID)
		if err != nil || session == nil {
			return nil, false
		}
		return []types.Session{*session}, true
	}
	sessions, err := s.app.DB.ListSessions()
	if err != nil {
		return nil, false
	}
	sort.SliceStable(sessions, func(i, j int) bool {
		return sessions[i].UpdatedAt.After(sessions[j].UpdatedAt)
	})
	if len(sessions) > webAgentReviewSessionScanLimit {
		sessions = sessions[:webAgentReviewSessionScanLimit]
	}
	return sessions, true
}

func latestAgentReviewArtifactStates(events []types.SessionEvent) []webAgentReviewArtifactState {
	seen := map[string]bool{}
	var out []webAgentReviewArtifactState
	for i := len(events) - 1; i >= 0; i-- {
		evt := events[i]
		if evt.Type != types.SessionEventRunArtifact {
			continue
		}
		art, err := agent.RunArtifactFromJSON(evt.Data)
		if err != nil || art == nil {
			continue
		}
		threadID := strings.TrimSpace(art.ThreadID)
		if threadID == "" {
			threadID = strings.TrimSpace(evt.ThreadID)
			art.ThreadID = threadID
		}
		if threadID == "" || seen[threadID] {
			continue
		}
		seen[threadID] = true
		updatedAt := evt.CreatedAt.Unix()
		if !art.FinishedAt.IsZero() {
			updatedAt = art.FinishedAt.Unix()
		}
		out = append(out, webAgentReviewArtifactState{Artifact: art, UpdatedAt: updatedAt})
	}
	return out
}

func buildAgentReviewItem(session types.Session, art *agent.RunArtifact, updatedAt int64) webAgentReviewItem {
	files, fileCount, truncated := agentReviewFilePreview(art, webAgentReviewFilePreviewLimit)
	return webAgentReviewItem{
		SessionID:      session.ID,
		SessionTitle:   session.Title,
		ThreadID:       strings.TrimSpace(art.ThreadID),
		AgentName:      strings.TrimSpace(art.AgentName),
		AgentRole:      strings.TrimSpace(art.AgentRole),
		RunStatus:      strings.TrimSpace(art.Status),
		ReviewStatus:   strings.TrimSpace(art.ReviewStatus),
		ReviewAction:   strings.TrimSpace(art.ReviewAction),
		ReviewReason:   truncateForWebEvent(webRuntimeLogMessage(art.ReviewReason), 220),
		Worktree:       strings.TrimSpace(art.Worktree),
		WorktreeExists: agentReviewWorktreeExists(art.Worktree),
		FileCount:      fileCount,
		Files:          files,
		TruncatedFiles: truncated,
		UpdatedAt:      updatedAt,
	}
}

func agentReviewWorktreeExists(path string) bool {
	path = strings.TrimSpace(path)
	if path == "" {
		return false
	}
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

func agentReviewFilePreview(art *agent.RunArtifact, limit int) ([]string, int, int) {
	files := agentReviewFiles(art)
	fileCount := len(files)
	if art != nil && art.DiffCount > fileCount {
		fileCount = art.DiffCount
	}
	if limit <= 0 || len(files) <= limit {
		return files, fileCount, 0
	}
	return files[:limit], fileCount, len(files) - limit
}

func agentReviewFiles(art *agent.RunArtifact) []string {
	if art == nil {
		return nil
	}
	seen := map[string]bool{}
	var out []string
	add := func(file string) {
		file = strings.TrimSpace(strings.ReplaceAll(file, "\\", "/"))
		if file == "" || seen[file] || webWorkspaceSensitiveRel(file) {
			return
		}
		seen[file] = true
		out = append(out, file)
	}
	for _, file := range art.DiffFiles {
		add(file)
	}
	for _, file := range art.FilesCreated {
		add(file)
	}
	for _, file := range art.FilesModified {
		add(file)
	}
	for _, file := range art.FilesDeleted {
		add(file)
	}
	return out
}
