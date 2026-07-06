package acp

import (
	"errors"
	"strings"
)

type ACPRunnerExecutionDryRunRequest struct {
	SessionID                     string
	AdapterRunID                  string
	Source                        string
	StopReason                    string
	MaxTurnRequests               int
	ToolCallBudget                int
	EventCount                    int
	PendingUpdateCount            int
	PendingPermissionRequestCount int
}

type ACPRunnerExecutionDryRunReport struct {
	Mode                                     string   `json:"mode"`
	SessionID                                string   `json:"sessionId,omitempty"`
	AdapterRunID                             string   `json:"adapterRunId,omitempty"`
	Source                                   string   `json:"source"`
	StopReason                               string   `json:"stopReason"`
	Readiness                                string   `json:"readiness"`
	Ready                                    bool     `json:"ready"`
	SafeSummary                              string   `json:"safeSummary"`
	BlockedReasons                           []string `json:"blockedReasons"`
	MaxTurnRequests                          int      `json:"maxTurnRequests"`
	ToolCallBudget                           int      `json:"toolCallBudget"`
	EventCount                               int      `json:"eventCount"`
	PendingUpdateCount                       int      `json:"pendingUpdateCount"`
	PendingPermissionRequestCount            int      `json:"pendingPermissionRequestCount"`
	RunnerExecutionDryRunReady               bool     `json:"runnerExecutionDryRunReady"`
	RunnerExecutionDryRunCoordinatorSkeleton bool     `json:"runnerExecutionDryRunCoordinatorSkeleton"`
	RunnerExecutionConnectorReady            bool     `json:"runnerExecutionConnectorReady"`
	RunnerExecutionHandoffReady              bool     `json:"runnerExecutionHandoffReady"`
	RunnerExecutionEventStreamReady          bool     `json:"runnerExecutionEventStreamReady"`
	RunnerExecutionStopReasonReady           bool     `json:"runnerExecutionStopReasonReady"`
	RunnerExecutionFinalResponseReady        bool     `json:"runnerExecutionFinalResponseReady"`
	RunnerExecutionBlockedReasonCount        int      `json:"runnerExecutionBlockedReasonCount"`
	RunnerExecutionSummaryCount              int      `json:"runnerExecutionSummaryCount"`
	RunnerExecutionDryRunCallsRunner         bool     `json:"runnerExecutionDryRunCallsRunner"`
	RunnerExecutionDryRunConsumesEvents      bool     `json:"runnerExecutionDryRunConsumesEvents"`
	RunnerExecutionDryRunCompletesPrompt     bool     `json:"runnerExecutionDryRunCompletesPrompt"`
	CallsModelRunner                         bool     `json:"callsModelRunner"`
	CallsToolRunner                          bool     `json:"callsToolRunner"`
	StartsModelRunner                        bool     `json:"startsModelRunner"`
	StartsToolRunner                         bool     `json:"startsToolRunner"`
	ModelExecutionStartEnabled               bool     `json:"modelExecutionStartEnabled"`
	ToolExecutionStartEnabled                bool     `json:"toolExecutionStartEnabled"`
	EmitsRunnerExecutionContent              bool     `json:"emitsRunnerExecutionContent"`
	Redacted                                 bool     `json:"redacted"`
	ExecutesPrompt                           bool     `json:"executesPrompt"`
	ExecutesTools                            bool     `json:"executesTools"`
	WritesFiles                              bool     `json:"writesFiles"`
	StoresPromptContent                      bool     `json:"storesPromptContent"`
	StoresMessageBody                        bool     `json:"storesMessageBody"`
	StoresEventData                          bool     `json:"storesEventData"`
	StoresAuditInput                         bool     `json:"storesAuditInput"`
	StoresRunnerInput                        bool     `json:"storesRunnerInput"`
	StoresModelInput                         bool     `json:"storesModelInput"`
	StoresToolInput                          bool     `json:"storesToolInput"`
	StoresExecutionHandoffPayload            bool     `json:"storesExecutionHandoffPayload"`
	StoresExecutionBudget                    bool     `json:"storesExecutionBudget"`
	StoresRunnerEventPayload                 bool     `json:"storesRunnerEventPayload"`
	StoresModelRunnerEventPayload            bool     `json:"storesModelRunnerEventPayload"`
	StoresToolRunnerEventPayload             bool     `json:"storesToolRunnerEventPayload"`
	StoresStopReasonPayload                  bool     `json:"storesStopReasonPayload"`
	StoresFinalResponsePayload               bool     `json:"storesFinalResponsePayload"`
	StoresRunnerExecutionPayload             bool     `json:"storesRunnerExecutionPayload"`
	StoresToolOutput                         bool     `json:"storesToolOutput"`
	StoresRawInput                           bool     `json:"storesRawInput"`
	StoresRawOutput                          bool     `json:"storesRawOutput"`
	StoresUsageCost                          bool     `json:"storesUsageCost"`
	StoresDiffContent                        bool     `json:"storesDiffContent"`
	StoresFileContent                        bool     `json:"storesFileContent"`
	StoresStdoutStderr                       bool     `json:"storesStdoutStderr"`
}

type ACPRunnerExecutionDryRunCoordinator struct{}

type runnerExecutionDryRunSnapshot struct {
	RunnerExecutionDryRunMode                string
	RunnerExecutionDryRunReady               bool
	RunnerExecutionDryRunCoordinatorSkeleton bool
	RunnerExecutionConnectorReady            bool
	RunnerExecutionHandoffReady              bool
	RunnerExecutionEventStreamReady          bool
	RunnerExecutionStopReasonReady           bool
	RunnerExecutionFinalResponseReady        bool
	RunnerExecutionBlockedReasonCount        int
	RunnerExecutionSummaryCount              int
	RunnerExecutionDryRunCallsRunner         bool
	RunnerExecutionDryRunConsumesEvents      bool
	RunnerExecutionDryRunCompletesPrompt     bool
	CallsModelRunner                         bool
	CallsToolRunner                          bool
	StartsModelRunner                        bool
	StartsToolRunner                         bool
	ModelExecutionStartEnabled               bool
	ToolExecutionStartEnabled                bool
	EmitsRunnerExecutionContent              bool
	StoresRunnerInput                        bool
	StoresModelInput                         bool
	StoresToolInput                          bool
	StoresExecutionHandoffPayload            bool
	StoresExecutionBudget                    bool
	StoresRunnerEventPayload                 bool
	StoresModelRunnerEventPayload            bool
	StoresToolRunnerEventPayload             bool
	StoresStopReasonPayload                  bool
	StoresFinalResponsePayload               bool
	StoresRunnerExecutionPayload             bool
}

func NewACPRunnerExecutionDryRunCoordinator() ACPRunnerExecutionDryRunCoordinator {
	return ACPRunnerExecutionDryRunCoordinator{}
}

func (g ACPRunnerExecutionDryRunCoordinator) Evaluate(request ACPRunnerExecutionDryRunRequest) (ACPRunnerExecutionDryRunReport, error) {
	if request.MaxTurnRequests < 0 {
		return ACPRunnerExecutionDryRunReport{}, errors.New("maxTurnRequests cannot be negative")
	}
	if request.ToolCallBudget < 0 {
		return ACPRunnerExecutionDryRunReport{}, errors.New("toolCallBudget cannot be negative")
	}
	if request.EventCount < 0 {
		return ACPRunnerExecutionDryRunReport{}, errors.New("eventCount cannot be negative")
	}
	if request.PendingUpdateCount < 0 {
		return ACPRunnerExecutionDryRunReport{}, errors.New("pendingUpdateCount cannot be negative")
	}
	if request.PendingPermissionRequestCount < 0 {
		return ACPRunnerExecutionDryRunReport{}, errors.New("pendingPermissionRequestCount cannot be negative")
	}

	connector := newRunnerConnectorSnapshot(request.SessionID, request.AdapterRunID)
	handoff := newExecutionHandoffSnapshot(request.SessionID, request.AdapterRunID)
	eventStream := newRunnerEventStreamSnapshot(request.SessionID, request.AdapterRunID)
	stopReasonMapping := newStopReasonMappingSnapshot(request.SessionID, request.AdapterRunID)
	finalResponse := newFinalResponseEnvelopeSnapshot(request.SessionID, request.AdapterRunID)
	blockedReasons := []string{
		"runner_execution_model_call_disabled",
		"runner_execution_tool_call_disabled",
		"runner_execution_result_consumption_disabled",
		"runner_execution_payload_storage_disabled",
	}
	return ACPRunnerExecutionDryRunReport{
		Mode:                                     "non_executing_runner_execution_dry_run_coordinator",
		SessionID:                                sanitizeUpdateIdentifier(request.SessionID),
		AdapterRunID:                             sanitizeUpdateIdentifier(request.AdapterRunID),
		Source:                                   normalizeACPReportSource(request.Source),
		StopReason:                               normalizeACPReportStopReason(request.StopReason),
		Readiness:                                "dry_run_ready",
		Ready:                                    true,
		SafeSummary:                              "runner execution dry-run coordinator skeleton ready",
		BlockedReasons:                           blockedReasons,
		MaxTurnRequests:                          request.MaxTurnRequests,
		ToolCallBudget:                           request.ToolCallBudget,
		EventCount:                               request.EventCount,
		PendingUpdateCount:                       request.PendingUpdateCount,
		PendingPermissionRequestCount:            request.PendingPermissionRequestCount,
		RunnerExecutionDryRunReady:               true,
		RunnerExecutionDryRunCoordinatorSkeleton: true,
		RunnerExecutionConnectorReady:            connector.RunnerConnectorReady,
		RunnerExecutionHandoffReady:              handoff.ExecutionHandoffReady,
		RunnerExecutionEventStreamReady:          eventStream.RunnerEventStreamReady,
		RunnerExecutionStopReasonReady:           stopReasonMapping.StopReasonMappingReady,
		RunnerExecutionFinalResponseReady:        finalResponse.FinalResponseEnvelopeReady,
		RunnerExecutionBlockedReasonCount:        len(blockedReasons),
		RunnerExecutionSummaryCount:              1,
		RunnerExecutionDryRunCallsRunner:         false,
		RunnerExecutionDryRunConsumesEvents:      false,
		RunnerExecutionDryRunCompletesPrompt:     false,
		CallsModelRunner:                         false,
		CallsToolRunner:                          false,
		StartsModelRunner:                        false,
		StartsToolRunner:                         false,
		ModelExecutionStartEnabled:               false,
		ToolExecutionStartEnabled:                false,
		EmitsRunnerExecutionContent:              false,
		Redacted:                                 true,
		ExecutesPrompt:                           false,
		ExecutesTools:                            false,
		WritesFiles:                              false,
		StoresRunnerInput:                        false,
		StoresModelInput:                         false,
		StoresToolInput:                          false,
		StoresExecutionHandoffPayload:            false,
		StoresExecutionBudget:                    false,
		StoresRunnerEventPayload:                 false,
		StoresModelRunnerEventPayload:            false,
		StoresToolRunnerEventPayload:             false,
		StoresStopReasonPayload:                  false,
		StoresFinalResponsePayload:               false,
		StoresRunnerExecutionPayload:             false,
	}, nil
}

func (s *Server) NewRunnerExecutionDryRunReport(request ACPRunnerExecutionDryRunRequest) (ACPRunnerExecutionDryRunReport, error) {
	sessionID := strings.TrimSpace(request.SessionID)
	if sessionID != "" && !s.hasSession(sessionID) {
		return ACPRunnerExecutionDryRunReport{}, errors.New("sessionId is unknown")
	}
	if sessionID != "" && strings.TrimSpace(request.AdapterRunID) != "" {
		s.mu.Lock()
		run, ok := s.activeRuns[sessionID]
		s.mu.Unlock()
		if !ok || run.ID != sanitizeUpdateIdentifier(request.AdapterRunID) {
			return ACPRunnerExecutionDryRunReport{}, errors.New("adapterRunId does not match active prompt run")
		}
	}
	return NewACPRunnerExecutionDryRunCoordinator().Evaluate(request)
}

func newRunnerExecutionDryRunSnapshot(sessionID, runID string) runnerExecutionDryRunSnapshot {
	report, err := NewACPRunnerExecutionDryRunCoordinator().Evaluate(ACPRunnerExecutionDryRunRequest{
		SessionID:    sessionID,
		AdapterRunID: runID,
		Source:       MethodSessionPrompt,
		StopReason:   StopReasonRefusal,
	})
	if err != nil {
		return runnerExecutionDryRunSnapshot{RunnerExecutionDryRunMode: "non_executing_runner_execution_dry_run_coordinator"}
	}
	return runnerExecutionDryRunSnapshot{
		RunnerExecutionDryRunMode:                report.Mode,
		RunnerExecutionDryRunReady:               report.RunnerExecutionDryRunReady,
		RunnerExecutionDryRunCoordinatorSkeleton: report.RunnerExecutionDryRunCoordinatorSkeleton,
		RunnerExecutionConnectorReady:            report.RunnerExecutionConnectorReady,
		RunnerExecutionHandoffReady:              report.RunnerExecutionHandoffReady,
		RunnerExecutionEventStreamReady:          report.RunnerExecutionEventStreamReady,
		RunnerExecutionStopReasonReady:           report.RunnerExecutionStopReasonReady,
		RunnerExecutionFinalResponseReady:        report.RunnerExecutionFinalResponseReady,
		RunnerExecutionBlockedReasonCount:        report.RunnerExecutionBlockedReasonCount,
		RunnerExecutionSummaryCount:              report.RunnerExecutionSummaryCount,
		RunnerExecutionDryRunCallsRunner:         report.RunnerExecutionDryRunCallsRunner,
		RunnerExecutionDryRunConsumesEvents:      report.RunnerExecutionDryRunConsumesEvents,
		RunnerExecutionDryRunCompletesPrompt:     report.RunnerExecutionDryRunCompletesPrompt,
		CallsModelRunner:                         report.CallsModelRunner,
		CallsToolRunner:                          report.CallsToolRunner,
		StartsModelRunner:                        report.StartsModelRunner,
		StartsToolRunner:                         report.StartsToolRunner,
		ModelExecutionStartEnabled:               report.ModelExecutionStartEnabled,
		ToolExecutionStartEnabled:                report.ToolExecutionStartEnabled,
		EmitsRunnerExecutionContent:              report.EmitsRunnerExecutionContent,
		StoresRunnerInput:                        report.StoresRunnerInput,
		StoresModelInput:                         report.StoresModelInput,
		StoresToolInput:                          report.StoresToolInput,
		StoresExecutionHandoffPayload:            report.StoresExecutionHandoffPayload,
		StoresExecutionBudget:                    report.StoresExecutionBudget,
		StoresRunnerEventPayload:                 report.StoresRunnerEventPayload,
		StoresModelRunnerEventPayload:            report.StoresModelRunnerEventPayload,
		StoresToolRunnerEventPayload:             report.StoresToolRunnerEventPayload,
		StoresStopReasonPayload:                  report.StoresStopReasonPayload,
		StoresFinalResponsePayload:               report.StoresFinalResponsePayload,
		StoresRunnerExecutionPayload:             report.StoresRunnerExecutionPayload,
	}
}
