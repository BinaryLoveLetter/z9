package app

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strings"

	alaricgit "github.com/alaric-ai/alaric/internal/git"
)

// handleGitRollback 回滚指定文件的工作区改动到 HEAD 状态。
// 等价于 `git restore --worktree -- <files...>`，仅影响已跟踪文件。
// 路径校验复用 webRunUnifiedDiffSafePath，拒绝目录穿越、绝对路径、.env、secret。
func (s *webServer) handleGitRollback(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		webJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	var body struct {
		Files     []string `json:"files"`
		SessionID string   `json:"session_id,omitempty"`
		RunID     string   `json:"run_id,omitempty"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		webJSONError(w, http.StatusBadRequest, "invalid json")
		return
	}
	if len(body.Files) == 0 {
		webJSONError(w, http.StatusBadRequest, "files required")
		return
	}
	// 路径校验：拒绝目录穿越、绝对路径、.env、secret
	safeFiles := make([]string, 0, len(body.Files))
	for _, f := range body.Files {
		safe := webRunUnifiedDiffSafePath(f)
		if safe == "" {
			webJSONError(w, http.StatusBadRequest, fmt.Sprintf("unsafe file path: %s", f))
			return
		}
		safeFiles = append(safeFiles, safe)
	}
	workingDir, ok := s.phaseWorkingDir()
	if !ok {
		webJSONError(w, http.StatusServiceUnavailable, "app not available")
		return
	}
	if err := alaricgit.RestoreFiles(workingDir, safeFiles); err != nil {
		slog.Warn("web.git.rollback_failed",
			"session_id", body.SessionID,
			"run_id", body.RunID,
			"files", strings.Join(safeFiles, ","),
			"error", err,
		)
		webJSONError(w, http.StatusInternalServerError, webFriendlyError(err))
		return
	}
	slog.Info("web.git.rollback_ok",
		"session_id", body.SessionID,
		"run_id", body.RunID,
		"files", strings.Join(safeFiles, ","),
	)
	webJSON(w, http.StatusOK, map[string]any{"ok": true, "restored": safeFiles})
}
