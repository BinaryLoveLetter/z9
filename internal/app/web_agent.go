package app

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/alaric-ai/alaric/internal/agent"
	"github.com/alaric-ai/alaric/internal/safego"
	"github.com/alaric-ai/alaric/internal/types"
	"github.com/google/uuid"
)

func writeAgentError(r *http.Request, w http.ResponseWriter, status int, userMessage string, err error) {
	if status == 0 {
		status = http.StatusInternalServerError
	}
	if userMessage == "" {
		userMessage = "agent request failed"
	}
	if err != nil {
		slog.Error("web.agent.error",
			"trace_id", webTraceID(r.Context()),
			"status", status,
			"user_message", userMessage,
			"error", err,
		)
	}
	webJSONError(w, status, userMessage)
}

func (s *webServer) handleAgentThreads(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		webJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	sessionID := strings.TrimSpace(r.URL.Query().Get("session_id"))
	if sessionID == "" {
		writeAgentError(r, w, http.StatusBadRequest, "session_id required", nil)
		return
	}
	if !validWebSessionID(sessionID) {
		writeAgentError(r, w, http.StatusBadRequest, "invalid session_id", nil)
		return
	}
	if s.app == nil || s.app.DB == nil {
		writeAgentError(r, w, http.StatusServiceUnavailable, "agent storage is not available", nil)
		return
	}
	threads, err := s.app.DB.ListAgentThreads(sessionID)
	if err != nil {
		writeAgentError(r, w, http.StatusInternalServerError, "failed to list agent threads", err)
		return
	}
	if threads == nil {
		threads = []types.AgentThread{}
	}
	webJSON(w, http.StatusOK, map[string]any{"ok": true, "threads": threads, "governance": s.agentGovernanceForSession(sessionID)})
}

func (s *webServer) handleAgentAbort(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		webJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	type req struct {
		ThreadID      string `json:"thread_id"`
		SessionID     string `json:"session_id,omitempty"`
		AgentThreadID string `json:"agent_thread_id,omitempty"`
	}
	var body req
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeAgentError(r, w, http.StatusBadRequest, "invalid json", err)
		return
	}
	body.ThreadID = strings.TrimSpace(body.ThreadID)
	body.SessionID = strings.TrimSpace(body.SessionID)
	body.AgentThreadID = strings.TrimSpace(body.AgentThreadID)
	if body.SessionID != "" && !validWebSessionID(body.SessionID) {
		writeAgentError(r, w, http.StatusBadRequest, "invalid session_id", nil)
		return
	}
	if body.ThreadID == "" {
		writeAgentError(r, w, http.StatusBadRequest, "thread_id required", nil)
		return
	}
	if s.app == nil || s.app.DB == nil {
		writeAgentError(r, w, http.StatusServiceUnavailable, "agent storage is not available", nil)
		return
	}
	thread, _ := s.app.DB.GetAgentThread(body.ThreadID)
	reason := "user aborted"
	sessionID := body.SessionID
	agentThreadID := body.AgentThreadID
	if thread != nil {
		if sessionID == "" {
			sessionID = thread.SessionID
		}
		if agentThreadID == "" {
			agentThreadID = thread.ThreadID
		}
	}
	runtimeCanceled := false
	if s.app.AgentOrchestrator != nil {
		runtimeCanceled = s.app.AgentOrchestrator.AbortThread(body.ThreadID)
		if agentThreadID != "" {
			runtimeCanceled = s.app.AgentOrchestrator.AbortThread(agentThreadID) || runtimeCanceled
		}
	}
	if err := s.app.DB.UpdateAgentThreadStatus(body.ThreadID, types.AgentThreadAborted, "", reason); err != nil {
		writeAgentError(r, w, http.StatusInternalServerError, "agent request failed", err)
		return
	}
	summary := s.appendAgentAbortEvent(sessionID, agentThreadID, reason)
	resp := map[string]any{"ok": true, "action": "aborted", "thread_id": body.ThreadID, "runtime_canceled": runtimeCanceled}
	if summary != "" {
		resp["summary"] = summary
	}
	webJSON(w, http.StatusOK, resp)
}

func (s *webServer) appendAgentAbortEvent(sessionID, threadID, reason string) string {
	if s == nil || s.app == nil || s.app.DB == nil || strings.TrimSpace(sessionID) == "" {
		return ""
	}
	policy := agent.DefaultGovernancePolicy(s.maxToolCallsPerTurn())
	summary := policy.FailureSummary(reason)
	if _, err := s.app.DB.AppendSessionEvent(&types.SessionEvent{
		SessionID: sessionID,
		ThreadID:  threadID,
		Type:      types.SessionEventSessionStatus,
		Data: map[string]any{
			"status":          string(types.AgentThreadAborted),
			"reason":          reason,
			"failure_summary": summary,
			"governance":      s.agentGovernanceForSession(sessionID),
		},
	}); err != nil {
		slog.Error("web.agent.record_abort_event_failed",
			"session_id", sessionID,
			"thread_id", threadID,
			"error", err,
		)
	}
	return summary
}

func (s *webServer) handleAgentRun(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		webJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	type reqBody struct {
		SessionID string   `json:"session_id"`
		Task      string   `json:"task"`
		Roles     []string `json:"roles,omitempty"`
		DryRun    bool     `json:"dry_run,omitempty"`
	}
	var body reqBody
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeAgentError(r, w, http.StatusBadRequest, "invalid json", err)
		return
	}
	body.SessionID = strings.TrimSpace(body.SessionID)
	body.Task = strings.TrimSpace(body.Task)
	if body.SessionID != "" && !validWebSessionID(body.SessionID) {
		writeAgentError(r, w, http.StatusBadRequest, "invalid session_id", nil)
		return
	}
	if body.Task == "" {
		writeAgentError(r, w, http.StatusBadRequest, "task required", nil)
		return
	}
	if len(body.Roles) == 0 {
		body.Roles = []string{"worker", "reviewer"}
	}
	// 过滤空字符串 role
	filtered := make([]string, 0, len(body.Roles))
	for _, r := range body.Roles {
		if strings.TrimSpace(r) != "" {
			filtered = append(filtered, r)
		}
	}
	body.Roles = filtered
	if s.app == nil {
		writeAgentError(r, w, http.StatusServiceUnavailable, "agent runtime is not available", nil)
		return
	}

	governance := s.agentGovernanceForSession(body.SessionID)

	if err := agent.DefaultGovernancePolicy(s.maxToolCallsPerTurn()).Validate(agent.GovernanceRequest{
		AgentCount:        governance.ActiveAgents + len(body.Roles),
		ToolCallsPerAgent: s.maxToolCallsPerTurn(),
	}); err != nil {
		statusCode := http.StatusConflict
		if govErr, ok := err.(*agent.GovernanceError); ok && govErr.Kind == "invalid_request" {
			statusCode = http.StatusBadRequest
		}
		webJSON(w, statusCode, map[string]any{
			"ok":         false,
			"error":      "agent governance limit reached",
			"governance": governance,
		})
		slog.Warn("web.agent.governance_rejected",
			"trace_id", webTraceID(r.Context()),
			"session_id", body.SessionID,
			"roles", body.Roles,
			"error", err,
		)
		return
	}

	if body.DryRun {
		webJSON(w, http.StatusOK, map[string]any{
			"ok":         true,
			"dry_run":    true,
			"governance": governance,
		})
		return
	}

	defaultProvider, err := s.app.MultiProvider.Default()
	if err != nil {
		writeAgentError(r, w, http.StatusServiceUnavailable, "agent provider is not available", err)
		return
	}

	allTools := s.app.AllTools()
	if body.SessionID == "" {
		var err error
		body.SessionID, err = s.ensureWebSession("")
		if err != nil {
			slog.Warn("web_agent: ensureWebSession failed", "error", err)
		}
	} else {
		var err error
		body.SessionID, err = s.ensureWebSession(body.SessionID)
		if err != nil {
			slog.Warn("web_agent: ensureWebSession failed", "session_id", body.SessionID, "error", err)
		}
	}
	if body.SessionID == "" {
		slog.Warn("web_agent: ensureWebSession returned empty session ID")
	}

	maxTurns, permMode := s.agentRunRuntimeDefaults()
	maxToolCalls := s.maxToolCallsPerTurn()
	permChecker := s.app.PermissionEngine
	// 检查是否包含 coordinator，决定是否走串行编排链路。
	hasCoordinator := false
	for _, role := range body.Roles {
		if role == "coordinator" {
			hasCoordinator = true
			break
		}
	}

	if hasCoordinator {
		parentThreadID := fmt.Sprintf("run-%s", uuid.New().String()[:8])
		if s.app.DB != nil {
			if _, err := s.app.DB.AppendSessionEvent(&types.SessionEvent{
				SessionID: body.SessionID,
				ThreadID:  parentThreadID,
				Type:      types.SessionEventSessionStatus,
				Data: map[string]any{
					"status":     "running",
					"task":       body.Task,
					"roles":      body.Roles,
					"mode":       "sequential",
					"governance": governance,
				},
			}); err != nil {
				slog.Warn("web.agent.session_event_append_failed", "thread_id", parentThreadID, "error", err)
			}
		}
		sessionID := body.SessionID
		parentID := parentThreadID
		safego.Go("web.agent_sequential", func() {
			// 使用独立 context，不依赖 HTTP 请求生命周期
			// Agent 运行可能持续数分钟，HTTP 响应发送后请求 context 会被取消
			seqCtx, seqCancel := context.WithTimeout(context.Background(), time.Duration(maxTurns*maxToolCalls)*time.Minute)
			defer seqCancel()
			run := s.app.AgentOrchestrator.RunSequentialContext(
				seqCtx,
				defaultProvider, allTools, sessionID, body.Task,
				maxTurns, maxToolCalls, permMode, permChecker,
			)
			select {
			case <-seqCtx.Done():
				return
			default:
			}
			// 收集所有结果并写入摘要事件。
			var allResults []agent.AgentResult
			if run.Coordinator != nil {
				allResults = append(allResults, *run.Coordinator)
			}
			allResults = append(allResults, run.Workers...)
			if run.Reviewer != nil {
				allResults = append(allResults, *run.Reviewer)
			}
			runResult := &agent.RunResult{
				SessionID:      sessionID,
				ParentThreadID: parentID,
				Tasks:          []string{body.Task},
				Profiles:       body.Roles,
				Results:        allResults,
			}
			summary := agent.BuildRunSummary(runResult)
			if s.app.DB != nil {
				if _, err := s.app.DB.AppendSessionEvent(&types.SessionEvent{
					SessionID: sessionID,
					ThreadID:  parentID,
					Type:      types.SessionEventSessionStatus,
					Data: map[string]any{
						"status":          "completed",
						"summary":         summary,
						"mode":            "sequential",
						"agent_count":     len(allResults),
						"governance":      governance,
						"completed_count": countResultsByStatus(allResults, types.AgentThreadCompleted),
						"failed_count":    countResultsByStatus(allResults, types.AgentThreadFailed),
						"stopped_count":   countResultsByStatus(allResults, types.AgentThreadStopped) + countResultsByStatus(allResults, types.AgentThreadAborted),
					},
				}); err != nil {
					slog.Warn("web.agent.session_event_append_failed", "thread_id", parentID, "error", err)
				}
			}
		})

		resp := map[string]any{
			"ok":         true,
			"session_id": body.SessionID,
			"thread_id":  parentThreadID,
			"mode":       "sequential",
			"governance": governance,
		}
		webJSON(w, http.StatusOK, resp)
		return
	}
	// 并行 fan-out 链路：无 coordinator 时按角色生成任务。
	tasks := make([]string, len(body.Roles))
	for i, role := range body.Roles {
		switch role {
		case "reviewer":
			tasks[i] = "Review task: " + body.Task
		default:
			tasks[i] = "Execute task: " + body.Task
		}
	}
	parentThreadID := fmt.Sprintf("run-%s", uuid.New().String()[:8])
	states, threads, runErr := s.app.AgentOrchestrator.SpawnParallelContext(
		context.Background(),
		defaultProvider, allTools, body.SessionID, parentThreadID,
		tasks, body.Roles,
		maxTurns, maxToolCalls, permMode, permChecker,
	)

	if s.app.DB != nil {
		if _, err := s.app.DB.AppendSessionEvent(&types.SessionEvent{
			SessionID: body.SessionID,
			ThreadID:  parentThreadID,
			Type:      types.SessionEventSessionStatus,
			Data: map[string]any{
				"status":      "running",
				"task":        body.Task,
				"roles":       body.Roles,
				"agent_count": len(states),
				"governance":  governance,
			},
		}); err != nil {
			slog.Error("web.agent.record_run_event_failed",
				"trace_id", webTraceID(r.Context()),
				"session_id", body.SessionID,
				"parent_thread_id", parentThreadID,
				"error", err,
			)
		}
		// 后台收集器：等待子线程完成后写入摘要事件。
		sessionID := body.SessionID
		parentID := parentThreadID
		task := body.Task
		roles := append([]string(nil), body.Roles...)
		sts := append([]*agent.State(nil), states...)
		gov := governance
		safego.Go("web.agent_parallel_collector", func() {
			collectPolicy := agent.DefaultGovernancePolicy(maxToolCalls)
			// 使用独立 context，不依赖 HTTP 请求生命周期
			collectCtx, collectCancel := context.WithTimeout(context.Background(), time.Duration(collectPolicy.MaxDurationSeconds)*time.Second+30*time.Second)
			defer collectCancel()
			if s.app == nil || s.app.DB == nil {
				return
			}
			collectTimeout := time.Duration(collectPolicy.MaxDurationSeconds) * time.Second
			deadline := time.Now().Add(collectTimeout)
			ticker := time.NewTicker(2 * time.Second)
			defer ticker.Stop()

			threadIDs := make(map[string]bool)
			for _, st := range sts {
				if st != nil {
					threadIDs[st.ThreadID] = true
				}
			}

			var results []agent.AgentResult
			timeout := time.After(time.Until(deadline))
			for range ticker.C {
				select {
				case <-timeout:
					allThreads, _ := s.app.DB.ListAgentThreads(sessionID)
					for tid := range threadIDs {
						for i := range allThreads {
							if allThreads[i].ThreadID == tid {
								th := allThreads[i]
								ar := agent.AgentResult{
									ThreadID:  th.ThreadID,
									AgentName: th.AgentName,
									AgentRole: th.AgentRole,
									Status:    th.Status,
									Summary:   th.ResultSummary,
									Error:     th.ErrorMessage,
								}
								if th.Status == types.AgentThreadPending || th.Status == types.AgentThreadRunning {
									ar.Status = types.AgentThreadStopped
									ar.Error = "agent collection timed out"
								}
								results = append(results, ar)
								break
							}
						}
					}
					runResult := &agent.RunResult{
						SessionID:      sessionID,
						ParentThreadID: parentID,
						Tasks:          []string{task},
						Profiles:       roles,
						Results:        results,
						Timeout:        true,
					}
					summary := agent.BuildRunSummary(runResult)
					if _, err := s.app.DB.AppendSessionEvent(&types.SessionEvent{
						SessionID: sessionID,
						ThreadID:  parentID,
						Type:      types.SessionEventSessionStatus,
						Data: map[string]any{
							"status":          "timeout",
							"summary":         summary,
							"agent_count":     len(results),
							"governance":      gov,
							"completed_count": countResultsByStatus(results, types.AgentThreadCompleted),
							"failed_count":    countResultsByStatus(results, types.AgentThreadFailed),
							"stopped_count":   countResultsByStatus(results, types.AgentThreadStopped) + countResultsByStatus(results, types.AgentThreadAborted),
						},
					}); err != nil {
						slog.Warn("web.agent.session_event_append_failed", "thread_id", parentID, "error", err)
					}
					return
				case <-collectCtx.Done():
					return
				default:
				}
				allDone := true
				allThreads, listErr := s.app.DB.ListAgentThreads(sessionID)
				if listErr == nil {
					for tid := range threadIDs {
						var found *types.AgentThread
						for i := range allThreads {
							if allThreads[i].ThreadID == tid {
								found = &allThreads[i]
								break
							}
						}
						if found == nil || found.Status == types.AgentThreadPending || found.Status == types.AgentThreadRunning {
							allDone = false
							break
						}
					}
				}
				if allDone {
					allThreads, _ := s.app.DB.ListAgentThreads(sessionID)
					for tid := range threadIDs {
						for i := range allThreads {
							if allThreads[i].ThreadID == tid {
								th := allThreads[i]
								ar := agent.AgentResult{
									ThreadID:  th.ThreadID,
									AgentName: th.AgentName,
									AgentRole: th.AgentRole,
									Status:    th.Status,
									Summary:   th.ResultSummary,
									Error:     th.ErrorMessage,
								}
								if th.Status == types.AgentThreadStopped {
									ar.Timeout = true
								}
								results = append(results, ar)
								break
							}
						}
					}
					runResult := &agent.RunResult{
						SessionID:      sessionID,
						ParentThreadID: parentID,
						Tasks:          []string{task},
						Profiles:       roles,
						Results:        results,
					}
					summary := agent.BuildRunSummary(runResult)
					if _, err := s.app.DB.AppendSessionEvent(&types.SessionEvent{
						SessionID: sessionID,
						ThreadID:  parentID,
						Type:      types.SessionEventSessionStatus,
						Data: map[string]any{
							"status":          "completed",
							"summary":         summary,
							"agent_count":     len(results),
							"governance":      gov,
							"completed_count": countResultsByStatus(results, types.AgentThreadCompleted),
							"failed_count":    countResultsByStatus(results, types.AgentThreadFailed),
							"stopped_count":   countResultsByStatus(results, types.AgentThreadStopped) + countResultsByStatus(results, types.AgentThreadAborted),
						},
					}); err != nil {
						slog.Warn("web.agent.session_event_append_failed", "thread_id", parentID, "error", err)
					}
					return
				}
			}
		})
	}

	resp := map[string]any{
		"ok":          true,
		"session_id":  body.SessionID,
		"thread_id":   parentThreadID,
		"agent_count": len(states),
		"governance":  governance,
	}
	if runErr != nil {
		resp["warning"] = "some agent threads failed to start"
		slog.Warn("web.agent.spawn_parallel_partial_failure",
			"trace_id", webTraceID(r.Context()),
			"session_id", body.SessionID,
			"parent_thread_id", parentThreadID,
			"error", runErr,
		)
	}

	type threadSummary struct {
		ThreadID  string `json:"thread_id"`
		AgentName string `json:"agent_name"`
		AgentRole string `json:"agent_role"`
		Status    string `json:"status"`
	}
	ts := make([]threadSummary, 0, len(threads))
	for _, th := range threads {
		if th == nil {
			continue
		}
		ts = append(ts, threadSummary{
			ThreadID:  th.ThreadID,
			AgentName: th.AgentName,
			AgentRole: th.AgentRole,
			Status:    string(th.Status),
		})
	}
	resp["threads"] = ts
	webJSON(w, http.StatusOK, resp)
}

func (s *webServer) agentRunRuntimeDefaults() (int, types.PermissionMode) {
	maxTurns := 2
	permMode := types.ModeDefault
	cfg := s.effectiveConfig()
	if cfg == nil {
		return maxTurns, permMode
	}
	if cfg.MaxTurns > 0 {
		maxTurns = cfg.MaxTurns
	}
	if cfg.PermissionMode != "" {
		permMode = cfg.PermissionMode
	}
	return maxTurns, permMode
}
