package app

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/alaric-ai/alaric/internal/commands"
	"github.com/alaric-ai/alaric/internal/harness"
	"github.com/alaric-ai/alaric/internal/release"
	"github.com/alaric-ai/alaric/internal/research"
	"github.com/alaric-ai/alaric/internal/runner"
	"github.com/alaric-ai/alaric/internal/safego"
	"github.com/alaric-ai/alaric/internal/sandbox"
	"github.com/alaric-ai/alaric/internal/types"
	"github.com/alaric-ai/alaric/internal/vault"
)

func (s *webServer) handleStart(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		webJSONError(w, http.StatusMethodNotAllowed, "POST required")
		return
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		webHTTPError(w, err, http.StatusBadRequest)
		return
	}

	var req webStartRequest
	if err := json.Unmarshal(body, &req); err != nil {
		webHTTPError(w, err, http.StatusBadRequest)
		return
	}
	req.SessionID = strings.TrimSpace(req.SessionID)
	if req.SessionID != "" && !validWebSessionID(req.SessionID) {
		webJSONError(w, http.StatusBadRequest, "invalid session_id")
		return
	}
	resp, err := s.startWebRun(r.Context(), req)
	if err != nil {
		webHTTPError(w, err, http.StatusInternalServerError)
		return
	}
	webJSON(w, http.StatusOK, resp)
}

func (s *webServer) startWebRun(requestCtx context.Context, req webStartRequest) (webStartResponse, error) {
	if req.SessionID == "" {
		sessionID, err := s.ensureWebSession("")
		if err != nil {
			return webStartResponse{}, err
		}
		req.SessionID = sessionID
	} else {
		sessionID, err := s.ensureWebSession(req.SessionID)
		if err != nil {
			return webStartResponse{}, err
		}
		req.SessionID = sessionID
	}

	traceID := webTraceID(requestCtx)
	slog.Info("web.start.received",
		"trace_id", traceID,
		"session_id", req.SessionID,
		"message", vault.ScrubSecrets(req.Message),
	)
	req = s.prepareWebStartImageRequest(requestCtx, req)

	ws := s.getSession(req.SessionID)
	ws.mu.Lock()
	plan := s.planWebStart(requestCtx, req.SessionID, ws, req)
	ws.mu.Unlock()
	if plan.sessionID != "" && plan.sessionID != req.SessionID {
		req.SessionID = plan.sessionID
		ws = s.getSession(req.SessionID)
	}

	reqID := fmt.Sprintf("req_%d", reqCounter.Add(1))
	runID := webRunIDForRequest(reqID)
	if plan.metadata == nil {
		plan.metadata = map[string]any{}
	}
	for key, val := range req.startMetadata {
		if _, exists := plan.metadata[key]; !exists {
			plan.metadata[key] = val
		}
	}
	plan.metadata["request_id"] = reqID
	plan.metadata["run_id"] = runID
	attachWebResearchMessageBoundary(&plan)
	plan.metadata["policy_snapshot"] = s.policySnapshotForRun()
	env := s.runnerEnvironmentForPlan(plan.metadata)
	if env.Package.Version > 0 {
		plan.metadata["runner_environment"] = env.Package
	}
	useLocalRunner := plan.runHarness && s.localRunnerEnabled()
	plan.metadata["runner_plan"] = webRunnerPlanForStart(env, plan.runHarness, useLocalRunner)
	if workingDir, ok := s.configuredWorkingDir(); ok {
		plan.metadata["working_dir"] = workingDir
	}
	if strings.TrimSpace(req.SessionID) != "" {
		plan.metadata["session_id"] = req.SessionID
	}
	if plan.runHarness {
		if err := s.beginWebGoalRun(plan.metadata); err != nil {
			return webStartResponse{}, err
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	pr := &pollRequest{
		cancelFn:      cancel,
		sessionID:     req.SessionID,
		requestID:     reqID,
		runID:         runID,
		metadata:      plan.metadata,
		notifyCh:      make(chan struct{}, 64),
		eventRecorder: s.recordRunSessionEvent,
	}
	s.requests.Store(reqID, pr)
	pr.appendTaskRunStatus("planning", "任务已创建", s.webRunRecoveryStartMetadata(plan.metadata))
	startExtra := map[string]any{"turn": 0}
	if intent, ok := plan.metadata["task_intent"].(map[string]any); ok {
		startExtra["task_intent"] = intent
	}
	if validation, ok := plan.metadata["validation_strategy"].(map[string]any); ok {
		startExtra["validation_strategy"] = validation
	}
	pr.appendEvent(webStatusEvent(req.SessionID, ws, true, startExtra))
	if summaryEvt := webExecutionSummaryEvent(plan.metadata); summaryEvt != nil {
		pr.appendEvent(summaryEvt)
	}
	if planEvt := webExecutionPlanEvent(plan.metadata); planEvt != nil {
		pr.appendEvent(planEvt)
	}
	if loopEvt := webExecutionLoopEvent(plan.metadata); loopEvt != nil {
		pr.appendEvent(loopEvt)
	}
	if goalEvt := webGoalEventFromMetadata(plan.metadata, "active"); goalEvt != nil {
		pr.appendEvent(goalEvt)
	}
	if stepEvt := s.startGoalStepRun(plan.metadata); stepEvt != nil {
		pr.appendEvent(stepEvt)
	}

	if !plan.runHarness {
		if stepEvt := s.finishGoalStepRun(plan.metadata, nil); stepEvt != nil {
			pr.appendEvent(stepEvt)
		}
		if plan.updateSession {
			ws.mu.Lock()
			ws.messages = plan.sessionMessages
			ws.mu.Unlock()
			s.sessions.Store(req.SessionID, ws)
		}
		for _, evt := range plan.events {
			s.recordRuntimeEvent(evt)
			pr.appendEvent(evt)
		}
		localStatus := webLocalPlanTaskRunStatus(plan.events)
		localChecklist := s.maybeRunRetryPolicyValidation(ctx, pr, plan.metadata, release.Checklist{})
		if webValidationChecklistFailed(localChecklist) {
			localStatus = "failed"
		}
		pr.appendTaskRunStatus(localStatus, "本地命令已结束", nil)
		pr.appendFinalReport(localStatus, localChecklist, 0, webFinalReportErrorFromEvents(plan.events))
		pr.appendEvent(webStatusEvent(req.SessionID, ws, false, nil))
		pr.done.Store(true)

		slog.Info("web.start.created",
			"trace_id", traceID,
			"request_id", reqID,
			"run_id", runID,
			"session_id", req.SessionID,
			"run_harness", false,
		)
		return webStartResponse{RequestID: reqID, RunID: runID, SessionID: req.SessionID}, nil
	}

	if useLocalRunner {
		s.startLocalRunnerWebRun(ctx, pr, req, plan, env, ws, traceID)
		slog.Info("web.start.created",
			"trace_id", traceID,
			"request_id", reqID,
			"run_id", runID,
			"session_id", req.SessionID,
			"run_harness", true,
			"runner", "local",
		)
		return webStartResponse{RequestID: reqID, RunID: runID, SessionID: req.SessionID}, nil
	}

	maxTurns := s.webStartMaxTurns()
	h, _, err := s.createWebHarness(&req.SessionID, maxTurns, runID)
	if err != nil {
		slog.Error("web.start.new_harness_failed",
			"trace_id", traceID,
			"session_id", req.SessionID,
			"error", err,
		)
		s.recordRuntimeLog("error", err.Error())
		s.finishWebGoalRunStateWithStats(pr, plan.metadata, harness.RunStats{}, err)
		pr.appendTaskRunStatus("failed", "执行环境初始化失败", nil)
		pr.appendFinalReport("failed", release.Checklist{}, 0, webFriendlyRuntimeError(err.Error()))
		s.requests.Delete(reqID)
		cancel()
		return webStartResponse{}, err
	}
	h.SetPermissionRequester(newWebPermissionBrokerWithServer(s, reqID, req.SessionID, pr, ws, s.app.DB))
	configureWebResearchObservationBudget(h, plan.metadata)
	pr.appendTaskRunStatus("executing", "正在执行任务", nil)

	safego.Go("web.start_request", func() {
		defer func() {
			pr.cancelFn()
			pr.done.Store(true)
			slog.Info("web.start.done",
				"trace_id", traceID,
				"request_id", reqID,
				"session_id", req.SessionID,
			)
		}()

		safego.Go("web.harness_run", func() {
			defer h.CloseEvents()
			msgs, runErr := h.Run(ctx, plan.messages)
			runStats := webHarnessRunStats(h)
			if runErr != nil {
				s.finishWebGoalRunStateWithStats(pr, plan.metadata, runStats, runErr)
				if isGoalAbortError(runErr) {
					pr.appendEvent(map[string]any{"event": "abort", "data": "Command aborted"})
					pr.appendTaskRunStatus("aborted", "任务已中止", nil)
					pr.appendFinalReport("aborted", release.Checklist{}, 0, "Command aborted")
					pr.appendEvent(webStatusEvent(req.SessionID, ws, false, nil))
				} else {
					errMsg := webFriendlyRuntimeError(runErr.Error())
					s.recordRuntimeLog("error", errMsg)
					pr.appendEvent(map[string]any{"event": "error", "data": errMsg})
					pr.appendTaskRunStatus("failed", errMsg, nil)
					pr.appendFinalReport("failed", release.Checklist{}, 0, errMsg)
					pr.appendEvent(webStatusEvent(req.SessionID, ws, false, nil))
				}
				return
			}
			ws.mu.Lock()
			ws.messages = msgs
			ws.mu.Unlock()
			s.sessions.Store(req.SessionID, ws)
			var researchEnabled bool
			var researchRetryCount int
			msgs, runStats, _, researchRetryCount, researchEnabled, runErr = completeWebResearch(
				ctx,
				plan.metadata,
				msgs,
				runStats,
				func(_ context.Context, retryMessages []types.Message, attempt int, assessment research.Assessment) ([]types.Message, harness.RunStats, error) {
					pr.appendTaskRunStatus("retrying", "研究证据仍有缺口，准备续跑", map[string]any{"attempt": attempt})
					if retryEvt := webResearchRetryEvent(attempt, assessment); retryEvt != nil {
						pr.appendEvent(retryEvt)
					}
					retryHarness, _, retryHarnessErr := s.createWebHarness(&req.SessionID, maxTurns, runID)
					if retryHarnessErr != nil {
						return nil, harness.RunStats{}, retryHarnessErr
					}
					retryHarness.SetPermissionRequester(newWebPermissionBrokerWithServer(s, reqID, req.SessionID, pr, ws, s.app.DB))
					configureWebResearchObservationBudget(retryHarness, plan.metadata)
					defer retryHarness.CloseEvents()
					safego.Go("web.research_retry_harness_events", func() {
						forwardWebHarnessEvents(ctx, retryHarness, req.SessionID, ws, pr, s)
					})
					pr.appendTaskRunStatus("executing", fmt.Sprintf("正在执行第 %d 次研究续跑", attempt), map[string]any{"attempt": attempt})
					nextMessages, retryErr := retryHarness.Run(ctx, retryMessages)
					return nextMessages, webHarnessRunStats(retryHarness), retryErr
				},
			)
			if researchEnabled {
				if assessmentEvt := webResearchAssessmentEvent(plan.metadata); assessmentEvt != nil {
					pr.appendEvent(assessmentEvt)
				}
				if len(msgs) > 0 {
					ws.mu.Lock()
					ws.messages = msgs
					ws.mu.Unlock()
					s.sessions.Store(req.SessionID, ws)
				}
			}
			if runErr != nil {
				s.finishWebGoalRunStateWithStats(pr, plan.metadata, runStats, runErr)
				errMsg := webFriendlyRuntimeError(runErr.Error())
				s.recordRuntimeLog("error", errMsg)
				pr.appendEvent(map[string]any{"event": "error", "data": errMsg})
				pr.appendTaskRunStatus("failed", errMsg, nil)
				pr.appendFinalReport("failed", release.Checklist{}, researchRetryCount, errMsg)
				pr.appendEvent(webStatusEvent(req.SessionID, ws, false, nil))
				return
			}
			checklist := s.maybeStartAutoValidation(ctx, pr, plan.metadata)
			finalChecklist := checklist
			retryCount := researchRetryCount
			if shouldRetryExecutionLoop(plan.metadata, 1, checklist) {
				retryCount++
				pr.appendTaskRunStatus("retrying", "自动验证失败，准备重试", map[string]any{"attempt": 1})
				if retryEvt := webExecutionRetryEvent(1, checklist); retryEvt != nil {
					pr.appendEvent(retryEvt)
				}
				retryHarness, _, retryHarnessErr := s.createWebHarness(&req.SessionID, maxTurns, runID)
				if retryHarnessErr != nil {
					runErr = retryHarnessErr
				} else {
					retryHarness.SetPermissionRequester(newWebPermissionBrokerWithServer(s, reqID, req.SessionID, pr, ws, s.app.DB))
					defer retryHarness.CloseEvents()
					safego.Go("web.retry_harness_events", func() {
						forwardWebHarnessEvents(ctx, retryHarness, req.SessionID, ws, pr, s)
					})
					retryMessages := append(append([]types.Message(nil), msgs...), executionLoopRetryMessage(1, checklist))
					pr.appendTaskRunStatus("executing", "正在执行第 1 次自动重试", map[string]any{"attempt": 1})
					msgs, runErr = retryHarness.Run(ctx, retryMessages)
					runStats = combineWebHarnessRunStats(runStats, webHarnessRunStats(retryHarness))
				}
				if runErr != nil {
					s.finishWebGoalRunStateWithStats(pr, plan.metadata, runStats, runErr)
					errMsg := webFriendlyRuntimeError(runErr.Error())
					s.recordRuntimeLog("error", errMsg)
					pr.appendEvent(map[string]any{"event": "error", "data": errMsg})
					pr.appendTaskRunStatus("failed", errMsg, nil)
					pr.appendFinalReport("failed", finalChecklist, retryCount, errMsg)
					pr.appendEvent(webStatusEvent(req.SessionID, ws, false, nil))
					return
				}
				ws.mu.Lock()
				ws.messages = msgs
				ws.mu.Unlock()
				s.sessions.Store(req.SessionID, ws)
				finalChecklist = s.maybeStartAutoValidation(ctx, pr, plan.metadata)
			}
			finalChecklist = s.maybeRunRetryPolicyValidation(ctx, pr, plan.metadata, finalChecklist)
			s.concludeWebGoalRun(pr, plan.metadata, runStats, finalChecklist, retryCount)
			pr.appendEvent(webStatusEvent(req.SessionID, ws, false, nil))
		})

		toolCalls := make(map[string]webToolCallState)
		forwardWebHarnessEventsWithState(ctx, h, req.SessionID, ws, pr, s, toolCalls)
	})

	slog.Info("web.start.created",
		"trace_id", traceID,
		"request_id", reqID,
		"run_id", runID,
		"session_id", req.SessionID,
		"run_harness", true,
	)
	return webStartResponse{RequestID: reqID, RunID: runID, SessionID: req.SessionID}, nil
}

func (s *webServer) startLocalRunnerWebRun(ctx context.Context, pr *pollRequest, req webStartRequest, plan webStartPlan, env runner.Environment, ws *webSession, traceID string) {
	if pr == nil {
		return
	}
	runnerCtx, runnerCancel := context.WithCancel(ctx)
	local := runner.NewLocalRunner(func(ctx context.Context, spec runner.Spec) (runner.LocalHarness, error) {
		maxTurns := s.webStartMaxTurns()
		var database webSessionPermissionStore
		if s != nil && s.app != nil {
			database = s.app.DB
		}
		h, _, err := s.createWebHarness(&req.SessionID, maxTurns, spec.ThreadID)
		if err != nil {
			return nil, err
		}
		h.SetPermissionRequester(newWebPermissionBrokerWithServer(s, pr.requestID, req.SessionID, pr, ws, database))
		configureWebResearchObservationBudget(h, spec.Metadata)
		return h, nil
	})
	spec := runner.Spec{
		ID:          pr.runID,
		SessionID:   req.SessionID,
		ThreadID:    pr.runID,
		Kind:        runner.KindLocal,
		WorkingDir:  strings.TrimSpace(fmt.Sprint(plan.metadata["working_dir"])),
		Messages:    plan.messages,
		Metadata:    plan.metadata,
		Environment: env,
	}
	safego.Go("web.local_runner", func() {
		forwardDone := make(chan struct{})
		defer func() {
			runnerCancel()
			<-forwardDone
			pr.done.Store(true)
			slog.Info("web.local_runner.done",
				"trace_id", traceID,
				"request_id", pr.requestID,
				"session_id", req.SessionID,
			)
		}()
		safego.Go("web.local_runner_events", func() {
			defer close(forwardDone)
			forwardWebRunnerEvents(runnerCtx, req.SessionID, local.Events(), pr)
		})
		prepared, err := local.Prepare(runnerCtx, spec)
		if err != nil {
			s.finishWebGoalRunStateWithStats(pr, plan.metadata, harness.RunStats{}, err)
			errMsg := webFriendlyRuntimeError(err.Error())
			pr.appendEvent(map[string]any{"event": "error", "data": errMsg})
			pr.appendTaskRunStatus("failed", errMsg, nil)
			pr.appendFinalReport("failed", release.Checklist{}, 0, errMsg)
			pr.appendEvent(webStatusEvent(req.SessionID, ws, false, nil))
			return
		}
		result, runErr := local.Run(runnerCtx, prepared, spec)
		runStats := result.RunStats
		if result.Artifact.RunID != "" {
			for _, evt := range webRunnerEventToSessionEvents(req.SessionID, runner.Event{
				Type:      runner.EventArtifactReady,
				RunID:     pr.runID,
				Data:      map[string]any{"artifact": result.Artifact},
				CreatedAt: time.Now(),
			}) {
				pr.appendEvent(evt)
			}
		}
		if len(result.Messages) > 0 {
			ws.mu.Lock()
			ws.messages = result.Messages
			ws.mu.Unlock()
			s.sessions.Store(req.SessionID, ws)
		}
		if runErr != nil {
			s.finishWebGoalRunStateWithStats(pr, plan.metadata, runStats, runErr)
			errMsg := webFriendlyRuntimeError(runErr.Error())
			s.recordRuntimeLog("error", errMsg)
			pr.appendEvent(map[string]any{"event": "error", "data": errMsg})
			pr.appendTaskRunStatus("failed", errMsg, nil)
			pr.appendFinalReport("failed", release.Checklist{}, 0, errMsg)
			pr.appendEvent(webStatusEvent(req.SessionID, ws, false, nil))
			return
		}
		latestResult := result
		var researchEnabled bool
		var researchRetryCount int
		var researchMessages []types.Message
		researchMessages, runStats, _, researchRetryCount, researchEnabled, runErr = completeWebResearch(
			runnerCtx,
			plan.metadata,
			result.Messages,
			runStats,
			func(_ context.Context, retryMessages []types.Message, attempt int, assessment research.Assessment) ([]types.Message, harness.RunStats, error) {
				pr.appendTaskRunStatus("retrying", "研究证据仍有缺口，准备续跑", map[string]any{"attempt": attempt})
				if retryEvt := webResearchRetryEvent(attempt, assessment); retryEvt != nil {
					pr.appendEvent(retryEvt)
				}
				retrySpec := spec
				retrySpec.Messages = retryMessages
				pr.appendTaskRunStatus("executing", fmt.Sprintf("正在执行第 %d 次研究续跑", attempt), map[string]any{"attempt": attempt})
				retryResult, retryErr := local.Run(runnerCtx, prepared, retrySpec)
				latestResult = retryResult
				if retryResult.Artifact.RunID != "" {
					for _, evt := range webRunnerEventToSessionEvents(req.SessionID, runner.Event{
						Type:      runner.EventArtifactReady,
						RunID:     pr.runID,
						Data:      map[string]any{"artifact": retryResult.Artifact},
						CreatedAt: time.Now(),
					}) {
						pr.appendEvent(evt)
					}
				}
				return retryResult.Messages, retryResult.RunStats, retryErr
			},
		)
		result = latestResult
		if researchEnabled {
			if assessmentEvt := webResearchAssessmentEvent(plan.metadata); assessmentEvt != nil {
				pr.appendEvent(assessmentEvt)
			}
			if len(researchMessages) > 0 {
				result.Messages = researchMessages
				ws.mu.Lock()
				ws.messages = researchMessages
				ws.mu.Unlock()
				s.sessions.Store(req.SessionID, ws)
			}
		}
		if runErr != nil {
			s.finishWebGoalRunStateWithStats(pr, plan.metadata, runStats, runErr)
			errMsg := webFriendlyRuntimeError(runErr.Error())
			s.recordRuntimeLog("error", errMsg)
			pr.appendEvent(map[string]any{"event": "error", "data": errMsg})
			pr.appendTaskRunStatus("failed", errMsg, nil)
			pr.appendFinalReport("failed", release.Checklist{}, researchRetryCount, errMsg)
			pr.appendEvent(webStatusEvent(req.SessionID, ws, false, nil))
			return
		}
		checklist := s.maybeStartAutoValidation(runnerCtx, pr, plan.metadata)
		finalChecklist := checklist
		retryCount := researchRetryCount
		if shouldRetryExecutionLoop(plan.metadata, 1, checklist) {
			retryCount++
			pr.appendTaskRunStatus("retrying", "自动验证失败，准备重试", map[string]any{"attempt": 1})
			if retryEvt := webExecutionRetryEvent(1, checklist); retryEvt != nil {
				pr.appendEvent(retryEvt)
			}
			retrySpec := spec
			retrySpec.Messages = append(append([]types.Message(nil), result.Messages...), executionLoopRetryMessage(1, checklist))
			pr.appendTaskRunStatus("executing", "正在执行第 1 次自动重试", map[string]any{"attempt": 1})
			var retryResult runner.Result
			retryResult, runErr = local.Run(runnerCtx, prepared, retrySpec)
			runStats = combineWebHarnessRunStats(runStats, retryResult.RunStats)
			result = retryResult
			if result.Artifact.RunID != "" {
				for _, evt := range webRunnerEventToSessionEvents(req.SessionID, runner.Event{
					Type:      runner.EventArtifactReady,
					RunID:     pr.runID,
					Data:      map[string]any{"artifact": result.Artifact},
					CreatedAt: time.Now(),
				}) {
					pr.appendEvent(evt)
				}
			}
			if len(result.Messages) > 0 {
				ws.mu.Lock()
				ws.messages = result.Messages
				ws.mu.Unlock()
				s.sessions.Store(req.SessionID, ws)
			}
			if runErr != nil {
				s.finishWebGoalRunStateWithStats(pr, plan.metadata, runStats, runErr)
				errMsg := webFriendlyRuntimeError(runErr.Error())
				s.recordRuntimeLog("error", errMsg)
				pr.appendEvent(map[string]any{"event": "error", "data": errMsg})
				pr.appendTaskRunStatus("failed", errMsg, nil)
				pr.appendFinalReport("failed", finalChecklist, retryCount, errMsg)
				pr.appendEvent(webStatusEvent(req.SessionID, ws, false, nil))
				return
			}
			finalChecklist = s.maybeStartAutoValidation(runnerCtx, pr, plan.metadata)
		}
		finalChecklist = s.maybeRunRetryPolicyValidation(runnerCtx, pr, plan.metadata, finalChecklist)
		s.concludeWebGoalRun(pr, plan.metadata, runStats, finalChecklist, retryCount)
		pr.appendEvent(webStatusEvent(req.SessionID, ws, false, nil))
	})
}

func forwardWebRunnerEvents(ctx context.Context, sessionID string, events <-chan runner.Event, pr *pollRequest) {
	for {
		select {
		case <-ctx.Done():
			drainWebRunnerEvents(sessionID, events, pr)
			return
		case event, ok := <-events:
			if !ok {
				return
			}
			appendWebRunnerEvent(sessionID, event, pr)
		}
	}
}

func drainWebRunnerEvents(sessionID string, events <-chan runner.Event, pr *pollRequest) {
	for {
		select {
		case event, ok := <-events:
			if !ok {
				return
			}
			appendWebRunnerEvent(sessionID, event, pr)
		default:
			return
		}
	}
}

func appendWebRunnerEvent(sessionID string, event runner.Event, pr *pollRequest) {
	for _, evt := range webRunnerEventToSessionEvents(sessionID, event) {
		pr.appendEvent(evt)
	}
}

func forwardWebHarnessEvents(ctx context.Context, h webHarnessRunner, sessionID string, ws *webSession, pr *pollRequest, s *webServer) {
	forwardWebHarnessEventsWithState(ctx, h, sessionID, ws, pr, s, make(map[string]webToolCallState))
}

func forwardWebHarnessEventsWithState(ctx context.Context, h webHarnessRunner, sessionID string, ws *webSession, pr *pollRequest, s *webServer, toolCalls map[string]webToolCallState) {
	for {
		select {
		case <-ctx.Done():
			return
		case event, ok := <-h.Events():
			if !ok {
				return
			}
			evt := harnessEventToMapWithState(event, toolCalls)
			if evt != nil {
				if event.Type == harness.EventToolResult {
					if data, ok := evt["data"].(map[string]any); ok {
						if summary, ok := data["test_summary"].(*webTestSummary); ok {
							s.recordTestHistory(summary)
						}
					}
				}
				s.recordRuntimeEvent(evt)
				pr.appendEvent(evt)
			}
			statusEvt := webStatusEventForHarness(sessionID, ws, event)
			if statusEvt != nil {
				pr.appendEvent(statusEvt)
			}
			stepEvt := webStepEventForHarness(event)
			if stepEvt != nil {
				pr.appendEvent(stepEvt)
			}
		}
	}
}

func (s *webServer) createWebHarness(sessionID *string, maxTurns int, threadID string) (webHarnessRunner, *types.Session, error) {
	if s != nil && s.newHarness != nil {
		return s.newHarness(sessionID, maxTurns, threadID)
	}
	return s.app.NewHarnessForThread(sessionID, maxTurns, threadID)
}

func (s *webServer) webStartMaxTurns() int {
	if cfg := s.effectiveConfig(); cfg != nil && cfg.MaxTurns > 0 {
		return cfg.MaxTurns
	}
	return 0
}

func (s *webServer) localRunnerEnabled() bool {
	if s == nil || s.settings == nil {
		return false
	}
	s.settings.mu.RLock()
	defer s.settings.mu.RUnlock()
	return s.settings.LocalRunnerEnabled
}

func (s *webServer) runnerEnvironmentForPlan(metadata map[string]any) runner.Environment {
	workingDir := ""
	if configured, ok := s.configuredWorkingDir(); ok {
		workingDir = configured
	}
	var profile types.EnvironmentProfile
	if s != nil && s.app != nil && s.app.DB != nil {
		if active, err := s.app.DB.GetActiveEnvironmentProfile(); err == nil && active != nil {
			profile = *active
		}
	}
	if profile.WorkingDir == "" && workingDir != "" {
		profile = sandboxDefaultProfileForRunner(workingDir)
	}
	policy, _ := metadata["policy_snapshot"].(map[string]any)
	if len(policy) == 0 {
		policy = webPolicySnapshotFromAny(metadata["policy_snapshot"])
	}
	gitSummary := webGitSummary{}
	if workingDir != "" {
		gitSummary = webGitSummaryFor(workingDir)
	}
	return runner.Environment{Package: runner.BuildEnvironmentPackage(runner.EnvironmentPackageInput{
		WorkingDir:     workingDir,
		GitBranch:      gitSummary.Branch,
		DirtyFiles:     gitSummary.DirtyFiles,
		Profile:        profile,
		PolicySnapshot: policy,
	})}
}

func sandboxDefaultProfileForRunner(workingDir string) types.EnvironmentProfile {
	return sandbox.DefaultEnvironmentProfile(workingDir)
}

// ============================================================================
// handlePoll — GET 轮询获取事件
// 参数: ?request_id=xxx&after=0  (after 是上次已消费的事件索引)
// ============================================================================

func (s *webServer) planWebStart(ctx context.Context, sessionID string, ws *webSession, req webStartRequest) webStartPlan {
	messages := make([]types.Message, len(ws.messages))
	copy(messages, ws.messages)

	makeUserMessageWithImages := func(text string, images []webStartImage) types.Message {
		parts := make([]types.ContentPart, 0, 1+len(images))
		if strings.TrimSpace(text) != "" {
			parts = append(parts, types.TextContent{Text: text})
		}
		for _, img := range images {
			url := strings.TrimSpace(img.URL)
			if url == "" {
				continue
			}
			parts = append(parts, types.ImageURLContent{URL: url, Detail: img.Detail})
		}
		return types.Message{Role: types.RoleUser, Parts: parts}
	}

	input := req.Message
	trimmed := strings.TrimSpace(input)

	// 处理图片附件
	if len(req.Images) > 0 && strings.HasPrefix(trimmed, "/") {
		return webStartPlan{
			events: []map[string]any{{"event": "error", "data": "image attachments are only supported for normal chat messages"}},
		}
	}

	// 斜杠命令处理
	if strings.HasPrefix(trimmed, "/") {
		command, args, ok := s.parseWebSlashCommand(trimmed)
		if !ok {
			return webStartPlan{
				events: []map[string]any{{"event": "error", "data": "command system is not initialized"}},
			}
		}
		if command == nil {
			name := trimmed
			if fields := strings.Fields(trimmed); len(fields) > 0 {
				name = fields[0]
			}
			return webStartPlan{
				events: []map[string]any{{"event": "error", "data": fmt.Sprintf("unknown command: %s", name)}},
			}
		}

		result, err := command.Handler.Handle(ctx, args, s.webCommandContext(sessionID, ws, messages, trimmed))
		if err != nil {
			return webStartPlan{
				events: []map[string]any{{"event": "error", "data": "command failed: " + webFriendlyError(err)}},
			}
		}

		if commands.ShouldRunHarness(command.Def, result) {
			runSessionID := sessionID
			if restoreID, _ := result.Metadata["restore_session_id"].(string); restoreID != "" {
				runSessionID = restoreID
				restored, err := s.webMessagesForSession(restoreID)
				if err != nil {
					return webStartPlan{
						events: []map[string]any{{"event": "error", "data": "restore session failed: " + webFriendlyError(err)}},
					}
				}
				messages = restored
			}
			intent := inferWebTaskIntent(trimmed, len(req.Images))
			plan := webStartPlan{
				runHarness: true,
				messages:   append(messages, makeUserMessageWithImages(result.Content, nil)),
				metadata:   result.Metadata,
				sessionID:  runSessionID,
			}
			if plan.metadata == nil {
				plan.metadata = map[string]any{}
			}
			validation := s.validationStrategyForIntent(intent)
			plan.metadata["task_intent"] = map[string]any{
				"kind":       string(intent.Kind),
				"confidence": intent.Confidence,
				"reason":     intent.Reason,
			}
			plan.metadata["validation_strategy"] = validationStrategyPayload(validation)
			plan.metadata["capability_plan"] = s.capabilityPlanFor(result.Content, 0)
			s.attachGoalStepRunMetadata(plan.metadata, &plan, runSessionID, req)
			return plan
		}

		events := make([]map[string]any, 0, 4)
		updateSession := false
		sessionMessages := messages
		if clear, _ := result.Metadata["clear"].(bool); clear {
			events = append(events, map[string]any{"event": "clear", "data": true})
			sessionMessages = nil
			updateSession = true
			if s.app != nil && s.app.DB != nil {
				if err := s.app.DB.ClearMessages(sessionID); err != nil {
					slog.Warn("web.start: failed to clear messages", "session_id", sessionID, "error", err)
				}
			}
		}
		if result.Content != "" && result.Action != commands.ActionCompact && result.Action != commands.ActionAbort {
			events = append(events,
				map[string]any{"event": "delta", "data": result.Content},
				map[string]any{"event": "content_done", "data": result.Content},
			)
		}
		if result.Action == commands.ActionCompact {
			events = append(events, map[string]any{"event": "compact", "data": result.Content})
		}
		if result.Action == commands.ActionAbort {
			events = append(events, map[string]any{"event": "exit", "data": result.Content})
		}
		return webStartPlan{
			events:          events,
			updateSession:   updateSession,
			sessionMessages: sessionMessages,
		}
	}

	// 所有非命令消息：直接发给 LLM，让 LLM 自己判断是聊天还是任务
	// 不再硬编码关键词判断！LLM 会自己决定是否调用工具
	intent := inferWebTaskIntent(trimmed, len(req.Images))
	validation := s.validationStrategyForIntent(intent)
	loop := executionLoopForIntent(intent)
	userMessages := append(messages, makeUserMessageWithImages(input, req.Images))
	var researchContract *research.Contract
	if intent.Kind == taskIntentResearch {
		contract := research.InferContract(input)
		researchContract = &contract
		userMessages = append([]types.Message{{
			Role:  types.RoleSystem,
			Parts: []types.ContentPart{types.TextContent{Text: research.Prompt(contract)}},
		}}, userMessages...)
	}
	if loop.Enabled {
		userMessages = appendProjectStatusContext(userMessages, s.webProjectStatusContextMessage(sessionID))
	}

	plan := webStartPlan{
		runHarness: true,
		messages:   appendExecutionLoopSystemMessage(userMessages, loop, validation),
		metadata: map[string]any{
			"task_intent": map[string]any{
				"kind":       string(intent.Kind),
				"confidence": intent.Confidence,
				"reason":     intent.Reason,
			},
			"validation_strategy": validationStrategyPayload(validation),
		},
	}

	if payload := executionLoopPayload(loop); payload != nil {
		plan.metadata["execution_loop"] = payload
	}
	if researchContract != nil {
		plan.metadata["research_contract"] = researchContract.Metadata()
	}
	if recent := s.webRecentRunContext(sessionID); len(recent) > 0 {
		plan.metadata["recent_run_context"] = recent
	}
	plan.metadata["capability_plan"] = s.capabilityPlanFor(input, len(req.Images))
	s.attachGoalStepRunMetadata(plan.metadata, &plan, sessionID, req)
	return plan
}

func (s *webServer) attachGoalStepRunMetadata(metadata map[string]any, plan *webStartPlan, sessionID string, req webStartRequest) {
	if plan == nil {
		return
	}
	goalID := strings.TrimSpace(req.GoalID)
	stepID := strings.TrimSpace(req.GoalStepID)
	if goalID == "" || stepID == "" {
		return
	}
	if metadata == nil {
		metadata = map[string]any{}
	}
	metadata["goal_id"] = goalID
	metadata["goal_step_id"] = stepID
	metadata["goal_step_run"] = true
	metadata["goal_step_source"] = strings.TrimSpace(req.Source)
	if _, ok := metadata["session_id"]; !ok && strings.TrimSpace(sessionID) != "" {
		metadata["session_id"] = sessionID
	}
	if _, ok := metadata["description"]; !ok {
		if goalInfo := s.webGoalInfo(goalID); goalInfo != nil {
			metadata["description"] = goalInfo.Description
			metadata["steps"] = goalInfo.Steps
		}
	}
	plan.metadata = metadata
}

func (s *webServer) validationStrategyForIntent(intent taskIntent) validationStrategy {
	workingDir, ok := s.configuredWorkingDir()
	if !ok {
		return inferValidationStrategy(intent, nil)
	}
	return inferValidationStrategy(intent, webGitChangedPaths(webGitSummaryFor(workingDir)))
}

func (s *webServer) parseWebSlashCommand(input string) (*commands.Command, []string, bool) {
	if s.app == nil || s.app.CommandRegistry == nil {
		return nil, nil, false
	}
	fields := strings.Fields(input)
	if len(fields) == 0 {
		return nil, nil, true
	}
	cmd, ok := s.app.CommandRegistry.Get(fields[0])
	if !ok {
		return nil, fields[1:], true
	}
	return cmd, fields[1:], true
}

func (s *webServer) webCommandContext(sessionID string, ws *webSession, messages []types.Message, input string) commands.CommandContext {
	workingDir := ""
	if configured, ok := s.configuredWorkingDir(); ok {
		workingDir = configured
	}
	services := (*commands.ServiceContext)(nil)
	if s != nil && s.app != nil {
		if s.app.CommandServices != nil {
			svcCopy := *s.app.CommandServices
			services = &svcCopy
		}
	}
	if services != nil {
		if services.WorkingDir != "" {
			workingDir = services.WorkingDir
		}
		services.OnCompact = func() error {
			return s.compactWebSession(sessionID, ws)
		}
	}
	return commands.CommandContext{
		SessionID:  sessionID,
		WorkingDir: workingDir,
		Input:      input,
		Messages:   messages,
		Services:   services,
	}
}

func appendProjectStatusContext(messages []types.Message, text string) []types.Message {
	text = strings.TrimSpace(text)
	if text == "" {
		return messages
	}
	msg := types.Message{
		Role:  types.RoleSystem,
		Parts: []types.ContentPart{types.TextContent{Text: text}},
	}
	out := make([]types.Message, 0, len(messages)+1)
	out = append(out, msg)
	out = append(out, messages...)
	return out
}

func (s *webServer) webProjectStatusContextMessage(sessionID string) string {
	workingDir := strings.TrimSpace(s.webWorkingDir())
	if workingDir == "" {
		return ""
	}
	git := webGitSummaryFor(workingDir)
	history := s.historySummary()
	var sb strings.Builder
	sb.WriteString("[project status summary]\n")
	sb.WriteString("Use this as lightweight task context. Do not expose or invent secrets.\n")
	sb.WriteString(fmt.Sprintf("- Working dir: %s\n", truncateForWebEvent(webRuntimeLogMessage(workingDir), 160)))
	if files := projectInstructionFiles(workingDir); len(files) > 0 {
		sb.WriteString(fmt.Sprintf("- Project instructions found: %s\n", strings.Join(files, ", ")))
	}
	if summary := webProjectSummaryContextMessage(workingDir); summary != "" {
		sb.WriteString(summary)
		sb.WriteString("\n")
	}
	if rules := webPersonalRulesContextMessage(workingDir); rules != "" {
		sb.WriteString(rules)
		sb.WriteString("\n")
	}
	if git.Error != "" {
		sb.WriteString(fmt.Sprintf("- Git status unavailable: %s\n", truncateForWebEvent(webRuntimeLogMessage(git.Error), 160)))
	} else {
		sb.WriteString(fmt.Sprintf("- Git: branch=%s, dirty=%d, staged=%d, unstaged=%d, untracked=%d\n",
			truncateForWebEvent(git.Branch, 80), git.DirtyFiles, git.StagedFiles, git.UnstagedFiles, git.UntrackedFiles))
		if git.LastCommit != "" {
			sb.WriteString(fmt.Sprintf("- Last commit: %s %s\n",
				truncateForWebEvent(git.LastCommit, 24), truncateForWebEvent(webRuntimeLogMessage(git.LastCommitMsg), 120)))
		}
		if len(git.Files) > 0 {
			paths := make([]string, 0, min(len(git.Files), 6))
			for i, file := range git.Files {
				if i >= 6 {
					break
				}
				paths = append(paths, truncateForWebEvent(webRuntimeLogMessage(file.Path), 120))
			}
			sb.WriteString(fmt.Sprintf("- Recent changed files: %s\n", strings.Join(paths, ", ")))
		}
	}
	if len(history.TestRuns) > 0 {
		run := history.TestRuns[0]
		sb.WriteString(fmt.Sprintf("- Latest test: %s status=%s\n",
			truncateForWebEvent(webRuntimeLogMessage(run.Command), 120), truncateForWebEvent(run.Status, 40)))
		if len(run.Failures) > 0 {
			sb.WriteString(fmt.Sprintf("- Latest test failure: %s\n", truncateForWebEvent(webRuntimeLogMessage(run.Failures[0]), 180)))
		}
	}
	if len(history.Diagnostics) > 0 {
		diag := history.Diagnostics[0]
		sb.WriteString(fmt.Sprintf("- Latest diagnostic: %s:%d %s %s\n",
			truncateForWebEvent(webRuntimeLogMessage(diag.File), 100), diag.Line,
			truncateForWebEvent(diag.Severity, 40), truncateForWebEvent(webRuntimeLogMessage(diag.Message), 160)))
	}
	if memory := s.webProjectMemoryContextMessage(); memory != "" {
		sb.WriteString(memory)
		sb.WriteString("\n")
	}
	if recent := s.webRecentRunContextMessage(sessionID); recent != "" {
		sb.WriteString(recent)
		sb.WriteString("\n")
	}
	sb.WriteString("- Follow repository instructions; repository documents should be Chinese except professional terms.\n")
	return strings.TrimSpace(sb.String())
}

func webProjectSummaryContextMessage(workingDir string) string {
	return webMarkdownContextMessage(workingDir, filepath.Join("docs", "PROJECT_CONTEXT_SUMMARY.md"), "- Local project summary: docs/PROJECT_CONTEXT_SUMMARY.md")
}

func webPersonalRulesContextMessage(workingDir string) string {
	return webMarkdownContextMessage(workingDir, filepath.Join("docs", "PERSONAL_WORKING_RULES.md"), "- Personal working rules: docs/PERSONAL_WORKING_RULES.md")
}

func webMarkdownContextMessage(workingDir, relPath, title string) string {
	path := filepath.Join(strings.TrimSpace(workingDir), relPath)
	content, err := os.ReadFile(path) // #nosec G304 -- path is fixed to a known markdown context file under the selected working directory.
	if err != nil || len(content) == 0 {
		return ""
	}
	lines := []string{title}
	for _, raw := range strings.Split(string(content), "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		line = strings.TrimSpace(strings.TrimPrefix(line, "-"))
		line = strings.TrimSpace(strings.TrimPrefix(line, "*"))
		if line == "" {
			continue
		}
		line = truncateForWebEvent(webRuntimeLogMessage(line), 180)
		if line == "" {
			continue
		}
		lines = append(lines, "  - "+line)
		if len(lines) >= 9 {
			break
		}
	}
	if len(lines) == 1 {
		return ""
	}
	return strings.Join(lines, "\n")
}

func (s *webServer) webRecentRunContextMessage(sessionID string) string {
	return webRecentRunContextMessageFromMap(s.webRecentRunContext(sessionID))
}

func (s *webServer) webRecentRunContext(sessionID string) map[string]any {
	sessionID = strings.TrimSpace(sessionID)
	if sessionID == "" || s == nil || s.app == nil || s.app.DB == nil {
		return nil
	}
	events, err := s.app.DB.ListSessionEvents(sessionID, types.SessionEventFilter{
		Type:  types.SessionEventRunReport,
		Limit: 50,
	})
	if err != nil || len(events) == 0 {
		return nil
	}
	for i := len(events) - 1; i >= 0; i-- {
		if data := webAuditMap(events[i].Data); len(data) > 0 {
			return webRecentRunContextFromReport(data)
		}
	}
	return nil
}

func webRecentRunContextFromReport(data map[string]any) map[string]any {
	status := webAuditSafeString(data["status"], 60)
	runID := webAuditSafeString(data["run_id"], 80)
	summary := webAuditSafeString(data["summary"], 180)
	if status == "" && summary == "" {
		return nil
	}
	out := map[string]any{}
	if runID != "" {
		out["run_id"] = runID
	}
	if status != "" {
		out["status"] = status
	}
	if summary != "" {
		out["summary"] = summary
	}
	validation := webAuditMap(data["validation"])
	if validationStatus := webAuditSafeString(validation["status"], 60); validationStatus != "" {
		out["validation_status"] = validationStatus
	}
	failure := webAuditValidationFailure(data["validation_failure"])
	if len(failure) > 0 {
		out["validation_failure"] = failure
	}
	if steps := webAuditStringList(data["next_steps"], 2, 180); len(steps) > 0 {
		out["next_step"] = steps[0]
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func webRecentRunContextMessageFromMap(context map[string]any) string {
	if len(context) == 0 {
		return ""
	}
	lines := make([]string, 0, 6)
	status := webAuditSafeString(context["status"], 60)
	runID := webAuditSafeString(context["run_id"], 80)
	if runID != "" {
		lines = append(lines, fmt.Sprintf("- Recent run: id=%s status=%s", runID, status))
	} else {
		lines = append(lines, fmt.Sprintf("- Recent run: status=%s", status))
	}
	if summary := webAuditSafeString(context["summary"], 180); summary != "" {
		lines = append(lines, "- Recent run summary: "+summary)
	}
	if validationStatus := webAuditSafeString(context["validation_status"], 60); validationStatus != "" {
		lines = append(lines, "- Recent validation: status="+validationStatus)
	}
	failure := webAuditValidationFailure(context["validation_failure"])
	if len(failure) > 0 {
		label := webFinalReportValidationFailureLabel(failure)
		lines = append(lines, "- Recent failed validation: "+label)
		if command := webAuditSafeString(failure["command"], 180); command != "" {
			lines = append(lines, "- Recent rerun command: "+command)
		}
		if failureSummary := webAuditSafeString(failure["summary"], 180); failureSummary != "" {
			lines = append(lines, "- Recent failure summary: "+failureSummary)
		}
	}
	if nextStep := webAuditSafeString(context["next_step"], 180); nextStep != "" {
		lines = append(lines, "- Recent next step: "+nextStep)
	}
	return strings.Join(lines, "\n")
}

func (s *webServer) webProjectMemoryContextMessage() string {
	if s == nil || !s.webMemoryEnabled() || s.app == nil || s.app.DB == nil {
		return ""
	}
	entries, err := s.app.DB.GetChronicle("memory", 20)
	if err != nil || len(entries) == 0 {
		return ""
	}
	deleted := map[string]bool{}
	seen := map[string]bool{}
	groups := map[string][]string{
		"preference": {},
		"workflow":   {},
		"validation": {},
		"other":      {},
	}
	order := []string{"preference", "workflow", "validation", "other"}
	labels := map[string]string{
		"preference": "preferences",
		"workflow":   "workflows",
		"validation": "validation conclusions",
		"other":      "other notes",
	}
	for _, entry := range entries {
		content, _ := entry["content"].(string)
		content = webRuntimeLogMessage(content)
		if content == "" {
			continue
		}
		idx := strings.Index(content, ": ")
		if idx < 0 {
			continue
		}
		key := strings.TrimSpace(content[:idx])
		value := strings.TrimSpace(content[idx+2:])
		group, key := splitProjectMemoryKey(key)
		if key == "" || seen[key] {
			continue
		}
		source, _ := entry["source_session"].(string)
		if source == "low_confidence" {
			deleted[key] = true
			continue
		}
		if strings.HasSuffix(value, "__deleted__") || strings.HasSuffix(value, "__expired__") {
			deleted[key] = true
			continue
		}
		if deleted[key] {
			continue
		}
		seen[key] = true
		groups[group] = append(groups[group], fmt.Sprintf("%s=%s",
			truncateForWebEvent(key, 60), truncateForWebEvent(value, 180)))
		if projectMemoryLineCount(groups) >= 6 {
			break
		}
	}
	if projectMemoryLineCount(groups) == 0 {
		return ""
	}
	lines := make([]string, 0, 10)
	lines = append(lines, "- Project memory:")
	for _, group := range order {
		items := groups[group]
		if len(items) == 0 {
			continue
		}
		lines = append(lines, fmt.Sprintf("  - %s: %s", labels[group], strings.Join(items, "; ")))
	}
	return strings.Join(lines, "\n")
}

func splitProjectMemoryKey(key string) (string, string) {
	key = strings.TrimSpace(key)
	if idx := strings.Index(key, "."); idx > 0 {
		group := normalizeProjectMemoryGroup(key[:idx], "")
		rest := strings.TrimSpace(key[idx+1:])
		if group != "" && rest != "" {
			return group, rest
		}
	}
	return projectMemoryGroup(key), key
}

func normalizeProjectMemoryGroup(group, fallbackKey string) string {
	switch strings.ToLower(strings.TrimSpace(group)) {
	case "preference", "preferences", "pref":
		return "preference"
	case "workflow", "workflows", "flow", "process":
		return "workflow"
	case "validation", "validate", "verify", "test", "tests":
		return "validation"
	case "other", "note", "notes":
		return "other"
	default:
		if strings.TrimSpace(fallbackKey) == "" {
			return ""
		}
		return projectMemoryGroup(fallbackKey)
	}
}

func projectMemoryGroup(key string) string {
	lower := strings.ToLower(strings.TrimSpace(key))
	switch {
	case strings.Contains(lower, "workflow") || strings.Contains(lower, "process") || strings.Contains(lower, "flow") || strings.Contains(lower, "步骤"):
		return "workflow"
	case strings.Contains(lower, "validation") || strings.Contains(lower, "test") || strings.Contains(lower, "verify") || strings.Contains(lower, "check") || strings.Contains(lower, "验证") || strings.Contains(lower, "测试"):
		return "validation"
	case strings.Contains(lower, "style") || strings.Contains(lower, "preference") || strings.Contains(lower, "prefer") || strings.Contains(lower, "rule") || strings.Contains(lower, "偏好") || strings.Contains(lower, "风格") || strings.Contains(lower, "规则"):
		return "preference"
	default:
		return "other"
	}
}

func projectMemoryLineCount(groups map[string][]string) int {
	total := 0
	for _, items := range groups {
		total += len(items)
	}
	return total
}

func (s *webServer) webMemoryEnabled() bool {
	if s == nil || s.settings == nil {
		return false
	}
	s.settings.mu.RLock()
	defer s.settings.mu.RUnlock()
	return s.settings.MemoryEnabled
}

func projectInstructionFiles(workingDir string) []string {
	names := []string{"AGENTS.md", "ALARIC.md", "README.md"}
	out := make([]string, 0, len(names))
	for _, name := range names {
		if _, err := os.Stat(filepath.Join(workingDir, name)); err == nil {
			out = append(out, name)
		}
	}
	return out
}

func (s *webServer) compactWebSession(sessionID string, ws *webSession) error {
	if ws == nil {
		ws = s.getSession(sessionID)
	}
	ws.mu.Lock()
	defer ws.mu.Unlock()
	if len(ws.messages) == 0 {
		return nil
	}
	summary := types.Message{
		Role: types.RoleSystem,
		Parts: []types.ContentPart{types.TextContent{
			Text: summarizeWebMessages(ws.messages),
		}},
	}
	keepFrom := webCompactKeepFrom(ws.messages, 5)
	recent := append([]types.Message(nil), ws.messages[keepFrom:]...)
	ws.messages = append([]types.Message{summary}, recent...)
	s.sessions.Store(sessionID, ws)
	if s.app != nil && s.app.DB != nil {
		if err := s.app.DB.ClearMessages(sessionID); err != nil {
			return err
		}
		for i := range ws.messages {
			ws.messages[i].SessionID = sessionID
			if err := s.app.DB.SaveMessage(&ws.messages[i]); err != nil {
				return err
			}
		}
	}
	return nil
}

func webCompactKeepFrom(messages []types.Message, keepUsers int) int {
	if keepUsers <= 0 {
		return len(messages)
	}
	userCount := 0
	for i := len(messages) - 1; i >= 0; i-- {
		if messages[i].Role == types.RoleUser {
			userCount++
			if userCount >= keepUsers {
				return i
			}
		}
	}
	return len(messages)
}

func summarizeWebMessages(messages []types.Message) string {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("[context compact summary]\n%d earlier messages were compacted.\n", len(messages)))
	for i, msg := range messages {
		if i >= 8 {
			sb.WriteString("...\n")
			break
		}
		for _, part := range msg.Parts {
			if text, ok := part.(types.TextContent); ok {
				content := text.Text
				if len(content) > 160 {
					content = content[:160] + "..."
				}
				sb.WriteString(fmt.Sprintf("[%s] %s\n", msg.Role, content))
			}
		}
	}
	return sb.String()
}

// ============================================================================
// handleStream — SSE 流式端点 (替代轮询)
// ============================================================================
