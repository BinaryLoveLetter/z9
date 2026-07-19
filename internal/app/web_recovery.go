package app

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/alaric-ai/alaric/internal/commands"
	"github.com/alaric-ai/alaric/internal/config"
	"github.com/alaric-ai/alaric/internal/safego"
	"github.com/alaric-ai/alaric/internal/types"
)

type webRuntimeStateFile struct {
	StartedAt           int64 `json:"started_at,omitempty"`
	LastSeenAt          int64 `json:"last_seen_at,omitempty"`
	CleanShutdownAt     int64 `json:"clean_shutdown_at,omitempty"`
	LastAbnormalExitAt  int64 `json:"last_abnormal_exit_at,omitempty"`
	LastCleanShutdownAt int64 `json:"last_clean_shutdown_at,omitempty"`
}

func startWebRuntimeState(ctx context.Context, cfg *config.Config) func() {
	path := webRuntimeStatePath(cfg)
	if path == "" {
		return func() {}
	}
	now := time.Now().Unix()
	prev := readWebRuntimeState(path)
	state := webRuntimeStateFile{
		StartedAt:           now,
		LastSeenAt:          now,
		LastCleanShutdownAt: prev.CleanShutdownAt,
	}
	if prev.StartedAt > 0 && prev.CleanShutdownAt == 0 {
		state.LastAbnormalExitAt = prev.LastSeenAt
		if state.LastAbnormalExitAt == 0 {
			state.LastAbnormalExitAt = prev.StartedAt
		}
	} else {
		state.LastAbnormalExitAt = prev.LastAbnormalExitAt
	}
	writeWebRuntimeState(path, state)

	done := make(chan struct{})
	var stateMu sync.Mutex
	safego.Go("web.runtime_state_ticker", func() {
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				stateMu.Lock()
				state.LastSeenAt = time.Now().Unix()
				writeWebRuntimeState(path, state)
				stateMu.Unlock()
			case <-ctx.Done():
				return
			case <-done:
				return
			}
		}
	})

	return func() {
		close(done)
		stateMu.Lock()
		state.LastSeenAt = time.Now().Unix()
		state.CleanShutdownAt = state.LastSeenAt
		state.LastCleanShutdownAt = state.CleanShutdownAt
		writeWebRuntimeState(path, state)
		stateMu.Unlock()
	}
}

func webRuntimeStatePath(cfg *config.Config) string {
	if cfg == nil || strings.TrimSpace(cfg.DataDir) == "" {
		return ""
	}
	return filepath.Join(cfg.DataDir, "runtime", "web_state.json")
}

func readWebRuntimeState(path string) webRuntimeStateFile {
	var state webRuntimeStateFile
	data, err := os.ReadFile(path) // #nosec G304 -- path is fixed to runtime/web_state.json under the configured data directory.
	if err != nil {
		return state
	}
	if err := json.Unmarshal(data, &state); err != nil {
		slog.Warn("web_recovery: parse runtime state failed, using zero values", "path", path, "error", err)
	}
	return state
}

func writeWebRuntimeState(path string, state webRuntimeStateFile) {
	if path == "" {
		return
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		slog.Warn("web_recovery: failed to create runtime state directory", "path", filepath.Dir(path), "error", err)
		return
	}
	data, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return
	}
	if err := os.WriteFile(path, data, 0600); err != nil {
		slog.Warn("web_recovery: write runtime state failed", "path", path, "error", err)
	}
}

func (s *webServer) recoverySummary() webRecoverySummary {
	out := webRecoverySummary{
		Status:          "ready",
		Summary:         "已准备恢复最近工作。",
		NextAction:      "打开最近会话，查看 Run Details 或继续未完成 Goal。",
		InterruptedRuns: []webRecoveryRun{},
		ResumableGoals:  []webRecoveryGoal{},
	}
	if s == nil {
		out.Status = "unavailable"
		out.Summary = "恢复状态不可用。"
		out.NextAction = "重新加载 Web 状态后再检查。"
		return out
	}

	if statePath := webRuntimeStatePath(s.effectiveConfig()); statePath != "" {
		state := readWebRuntimeState(statePath)
		out.StartedAt = state.StartedAt
		out.LastSeenAt = state.LastSeenAt
		out.LastCleanShutdownAt = state.LastCleanShutdownAt
		out.LastAbnormalExitAt = state.LastAbnormalExitAt
	}

	out.LatestSession = s.latestRecoverySession()
	out.InterruptedRuns = s.interruptedRecoveryRuns()
	out.ResumableGoals = recoveryGoalsFrom(s.goalsForStatus())
	out.Automation = s.recoveryAutomation()

	recentAbnormalExit := out.LastAbnormalExitAt > 0 && out.LastAbnormalExitAt > out.LastCleanShutdownAt
	if len(out.InterruptedRuns) > 0 || len(out.ResumableGoals) > 0 || recentAbnormalExit {
		out.Status = "attention"
		out.Summary = "发现可恢复的中断状态。"
		if len(out.InterruptedRuns) > 0 {
			out.NextAction = "打开最近会话的 Run Details，复核中断运行后继续。"
		} else if len(out.ResumableGoals) > 0 {
			out.NextAction = "从 Goal 面板恢复暂停的任务。"
		} else {
			out.NextAction = "检查最近会话，确认异常退出前的最后操作。"
		}
		return out
	}
	if out.LatestSession == nil {
		out.Summary = "暂无可恢复会话。"
		out.NextAction = "新建会话开始任务。"
		return out
	}
	out.Summary = "最近会话和后台状态可恢复。"
	return out
}

func (s *webServer) latestRecoverySession() *webRecoverySession {
	if s == nil || s.app == nil || s.app.DB == nil {
		return nil
	}
	sessions, err := s.app.DB.ListSessions()
	if err != nil || len(sessions) == 0 {
		return nil
	}
	sort.SliceStable(sessions, func(i, j int) bool {
		return sessions[i].UpdatedAt.After(sessions[j].UpdatedAt)
	})
	latest := sessions[0]
	return &webRecoverySession{
		ID:           latest.ID,
		Title:        latest.Title,
		MessageCount: latest.MessageCount,
		UpdatedAt:    latest.UpdatedAt.Unix(),
	}
}

func (s *webServer) interruptedRecoveryRuns() []webRecoveryRun {
	if s == nil || s.app == nil || s.app.DB == nil {
		return []webRecoveryRun{}
	}
	sessions, err := s.app.DB.ListSessions()
	if err != nil {
		return []webRecoveryRun{}
	}
	sort.SliceStable(sessions, func(i, j int) bool {
		return sessions[i].UpdatedAt.After(sessions[j].UpdatedAt)
	})
	if len(sessions) > 5 {
		sessions = sessions[:5]
	}
	var out []webRecoveryRun
	workspace := s.currentWebRunRecoveryWorkspaceState()
	for _, session := range sessions {
		events, err := s.app.DB.ListSessionEvents(session.ID, types.SessionEventFilter{Limit: 120})
		if err != nil {
			continue
		}
		for _, run := range interruptedRunsFromSessionEvents(session.ID, events, workspace) {
			decision := s.applyWebRunRecoveryGoalConstraint(webRunRecoveryDecisionFromRun(run))
			if !decision.CanResume {
				continue
			}
			run = webRecoveryRunFromDecision(decision)
			out = append(out, run)
			if len(out) >= 5 {
				return out
			}
		}
	}
	return out
}

func interruptedRunsFromSessionEvents(sessionID string, events []types.SessionEvent, workspace webRunRecoveryWorkspaceState) []webRecoveryRun {
	byRun, order := webRunRecoveryStatesFromSessionEvents(events)
	var out []webRecoveryRun
	for i := len(order) - 1; i >= 0; i-- {
		state := byRun[order[i]]
		decision := webRunRecoveryDecisionForState(sessionID, state, workspace)
		if !decision.CanResume {
			continue
		}
		out = append(out, webRecoveryRunFromDecision(decision))
	}
	return out
}

func webRecoveryRunFromDecision(decision webRunRecoveryDecision) webRecoveryRun {
	return webRecoveryRun{
		SessionID:       decision.SessionID,
		RunID:           decision.RunID,
		Status:          decision.LastStatus,
		Summary:         decision.Summary,
		UpdatedAt:       decision.UpdatedAt,
		CanResume:       decision.CanResume,
		ConfirmRequired: decision.ConfirmRequired,
		ResumeEndpoint:  decision.ResumeEndpoint,
		Reason:          decision.Reason,
		Workspace:       decision.Workspace,
		Goal:            decision.Goal,
	}
}

func webRunRecoveryDecisionFromRun(run webRecoveryRun) webRunRecoveryDecision {
	mode := "inspect_only"
	if run.CanResume {
		mode = "continue"
	}
	return webRunRecoveryDecision{
		SessionID:       run.SessionID,
		RunID:           run.RunID,
		LastStatus:      run.Status,
		Summary:         run.Summary,
		UpdatedAt:       run.UpdatedAt,
		CanResume:       run.CanResume,
		ConfirmRequired: run.ConfirmRequired,
		ResumeEndpoint:  run.ResumeEndpoint,
		Reason:          run.Reason,
		Mode:            mode,
		Workspace:       run.Workspace,
		Goal:            run.Goal,
	}
}

func eventRunID(evt types.SessionEvent, data map[string]any) string {
	if data != nil {
		if runID, _ := data["run_id"].(string); strings.TrimSpace(runID) != "" {
			return strings.TrimSpace(runID)
		}
	}
	return strings.TrimSpace(evt.ThreadID)
}

func isInterruptedRunStatus(status string) bool {
	switch strings.ToLower(strings.TrimSpace(status)) {
	case "planning", "executing", "validating", "retrying", "running", "pending":
		return true
	default:
		return false
	}
}

func recoveryGoalsFrom(goals []commands.GoalInfo) []webRecoveryGoal {
	out := []webRecoveryGoal{}
	for _, g := range goals {
		switch strings.ToLower(strings.TrimSpace(g.Status)) {
		case "active", "paused", "running":
			out = append(out, webRecoveryGoal{
				ID:          g.ID,
				SessionID:   g.SessionID,
				Description: truncateForWebEvent(webRuntimeLogMessage(g.Description), 220),
				Status:      g.Status,
			})
		}
		if len(out) >= 5 {
			return out
		}
	}
	return out
}

func (s *webServer) recoveryAutomation() webRecoveryAutomation {
	var out webRecoveryAutomation
	if s == nil || s.app == nil || s.app.AutomationStore == nil {
		return out
	}
	items, err := s.app.AutomationStore.List()
	if err != nil {
		return out
	}
	for _, item := range items {
		if item.Enabled {
			out.Enabled++
		}
		if item.LastRunAt != "" && item.LastRunAt > out.LastRunAt {
			out.LastRunAt = item.LastRunAt
			out.LastRunError = truncateForWebEvent(webRuntimeLogMessage(item.LastRunErr), 220)
		}
	}
	return out
}

func isServerClosed(err error) bool {
	return errors.Is(err, os.ErrClosed) || strings.Contains(strings.ToLower(err.Error()), "server closed")
}
