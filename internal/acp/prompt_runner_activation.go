package acp

import (
	"errors"
	"strings"
)

type ACPPromptRunnerActivationRequest struct {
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

type ACPPromptRunnerActivationReport struct {
	Mode                                        string   `json:"mode"`
	SessionID                                   string   `json:"sessionId,omitempty"`
	AdapterRunID                                string   `json:"adapterRunId,omitempty"`
	Source                                      string   `json:"source"`
	StopReason                                  string   `json:"stopReason"`
	Readiness                                   string   `json:"readiness"`
	Ready                                       bool     `json:"ready"`
	SafeSummary                                 string   `json:"safeSummary"`
	BlockedReasons                              []string `json:"blockedReasons"`
	MaxTurnRequests                             int      `json:"maxTurnRequests"`
	ToolCallBudget                              int      `json:"toolCallBudget"`
	EventCount                                  int      `json:"eventCount"`
	PendingUpdateCount                          int      `json:"pendingUpdateCount"`
	PendingPermissionRequestCount               int      `json:"pendingPermissionRequestCount"`
	PromptRunnerActivationGateReady             bool     `json:"promptRunnerActivationGateReady"`
	PromptRunnerActivationGateSkeleton          bool     `json:"promptRunnerActivationGateSkeleton"`
	PromptRunnerActivationDryRunReady           bool     `json:"promptRunnerActivationDryRunReady"`
	PromptRunnerActivationSwitchEnabled         bool     `json:"promptRunnerActivationSwitchEnabled"`
	PromptRunnerActivationModelRunnerEnabled    bool     `json:"promptRunnerActivationModelRunnerEnabled"`
	PromptRunnerActivationToolRunnerEnabled     bool     `json:"promptRunnerActivationToolRunnerEnabled"`
	PromptRunnerActivationAllowed               bool     `json:"promptRunnerActivationAllowed"`
	PromptRunnerActivationBlockedReasonCount    int      `json:"promptRunnerActivationBlockedReasonCount"`
	PromptRunnerActivationSummaryCount          int      `json:"promptRunnerActivationSummaryCount"`
	PromptRunnerActivationStartsRunner          bool     `json:"promptRunnerActivationStartsRunner"`
	PromptRunnerActivationPassesControlToRunner bool     `json:"promptRunnerActivationPassesControlToRunner"`
	EmitsPromptRunnerActivationContent          bool     `json:"emitsPromptRunnerActivationContent"`
	CallsModelRunner                            bool     `json:"callsModelRunner"`
	CallsToolRunner                             bool     `json:"callsToolRunner"`
	StartsModelRunner                           bool     `json:"startsModelRunner"`
	StartsToolRunner                            bool     `json:"startsToolRunner"`
	ModelExecutionStartEnabled                  bool     `json:"modelExecutionStartEnabled"`
	ToolExecutionStartEnabled                   bool     `json:"toolExecutionStartEnabled"`
	Redacted                                    bool     `json:"redacted"`
	ExecutesPrompt                              bool     `json:"executesPrompt"`
	ExecutesTools                               bool     `json:"executesTools"`
	WritesFiles                                 bool     `json:"writesFiles"`
	StoresPromptContent                         bool     `json:"storesPromptContent"`
	StoresMessageBody                           bool     `json:"storesMessageBody"`
	StoresEventData                             bool     `json:"storesEventData"`
	StoresAuditInput                            bool     `json:"storesAuditInput"`
	StoresRunnerInput                           bool     `json:"storesRunnerInput"`
	StoresModelInput                            bool     `json:"storesModelInput"`
	StoresToolInput                             bool     `json:"storesToolInput"`
	StoresExecutionHandoffPayload               bool     `json:"storesExecutionHandoffPayload"`
	StoresExecutionBudget                       bool     `json:"storesExecutionBudget"`
	StoresRunnerEventPayload                    bool     `json:"storesRunnerEventPayload"`
	StoresModelRunnerEventPayload               bool     `json:"storesModelRunnerEventPayload"`
	StoresToolRunnerEventPayload                bool     `json:"storesToolRunnerEventPayload"`
	StoresStopReasonPayload                     bool     `json:"storesStopReasonPayload"`
	StoresFinalResponsePayload                  bool     `json:"storesFinalResponsePayload"`
	StoresRunnerExecutionPayload                bool     `json:"storesRunnerExecutionPayload"`
	StoresPromptRunnerActivationPayload         bool     `json:"storesPromptRunnerActivationPayload"`
	StoresToolOutput                            bool     `json:"storesToolOutput"`
	StoresRawInput                              bool     `json:"storesRawInput"`
	StoresRawOutput                             bool     `json:"storesRawOutput"`
	StoresUsageCost                             bool     `json:"storesUsageCost"`
	StoresDiffContent                           bool     `json:"storesDiffContent"`
	StoresFileContent                           bool     `json:"storesFileContent"`
	StoresStdoutStderr                          bool     `json:"storesStdoutStderr"`
}

type ACPPromptRunnerActivationGate struct{}

type promptRunnerActivationSnapshot struct {
	PromptRunnerActivationMode                  string
	PromptRunnerActivationGateReady             bool
	PromptRunnerActivationGateSkeleton          bool
	PromptRunnerActivationDryRunReady           bool
	PromptRunnerActivationSwitchEnabled         bool
	PromptRunnerActivationModelRunnerEnabled    bool
	PromptRunnerActivationToolRunnerEnabled     bool
	PromptRunnerActivationAllowed               bool
	PromptRunnerActivationBlockedReasonCount    int
	PromptRunnerActivationSummaryCount          int
	PromptRunnerActivationStartsRunner          bool
	PromptRunnerActivationPassesControlToRunner bool
	EmitsPromptRunnerActivationContent          bool
	CallsModelRunner                            bool
	CallsToolRunner                             bool
	StartsModelRunner                           bool
	StartsToolRunner                            bool
	ModelExecutionStartEnabled                  bool
	ToolExecutionStartEnabled                   bool
	StoresRunnerInput                           bool
	StoresModelInput                            bool
	StoresToolInput                             bool
	StoresExecutionHandoffPayload               bool
	StoresExecutionBudget                       bool
	StoresRunnerEventPayload                    bool
	StoresModelRunnerEventPayload               bool
	StoresToolRunnerEventPayload                bool
	StoresStopReasonPayload                     bool
	StoresFinalResponsePayload                  bool
	StoresRunnerExecutionPayload                bool
	StoresPromptRunnerActivationPayload         bool
}

func NewACPPromptRunnerActivationGate() ACPPromptRunnerActivationGate {
	return ACPPromptRunnerActivationGate{}
}

func (g ACPPromptRunnerActivationGate) Evaluate(request ACPPromptRunnerActivationRequest) (ACPPromptRunnerActivationReport, error) {
	if request.MaxTurnRequests < 0 {
		return ACPPromptRunnerActivationReport{}, errors.New("maxTurnRequests cannot be negative")
	}
	if request.ToolCallBudget < 0 {
		return ACPPromptRunnerActivationReport{}, errors.New("toolCallBudget cannot be negative")
	}
	if request.EventCount < 0 {
		return ACPPromptRunnerActivationReport{}, errors.New("eventCount cannot be negative")
	}
	if request.PendingUpdateCount < 0 {
		return ACPPromptRunnerActivationReport{}, errors.New("pendingUpdateCount cannot be negative")
	}
	if request.PendingPermissionRequestCount < 0 {
		return ACPPromptRunnerActivationReport{}, errors.New("pendingPermissionRequestCount cannot be negative")
	}

	dryRun := newRunnerExecutionDryRunSnapshot(request.SessionID, request.AdapterRunID)
	blockedReasons := []string{
		"prompt_runner_activation_disabled",
		"prompt_runner_model_activation_disabled",
		"prompt_runner_tool_activation_disabled",
		"prompt_runner_activation_payload_storage_disabled",
	}
	return ACPPromptRunnerActivationReport{
		Mode:                                        "non_executing_prompt_runner_activation_gate",
		SessionID:                                   sanitizeUpdateIdentifier(request.SessionID),
		AdapterRunID:                                sanitizeUpdateIdentifier(request.AdapterRunID),
		Source:                                      normalizeACPReportSource(request.Source),
		StopReason:                                  normalizeACPReportStopReason(request.StopReason),
		Readiness:                                   "activation_blocked",
		Ready:                                       false,
		SafeSummary:                                 "prompt runner activation gate skeleton blocked",
		BlockedReasons:                              blockedReasons,
		MaxTurnRequests:                             request.MaxTurnRequests,
		ToolCallBudget:                              request.ToolCallBudget,
		EventCount:                                  request.EventCount,
		PendingUpdateCount:                          request.PendingUpdateCount,
		PendingPermissionRequestCount:               request.PendingPermissionRequestCount,
		PromptRunnerActivationGateReady:             true,
		PromptRunnerActivationGateSkeleton:          true,
		PromptRunnerActivationDryRunReady:           dryRun.RunnerExecutionDryRunReady,
		PromptRunnerActivationSwitchEnabled:         false,
		PromptRunnerActivationModelRunnerEnabled:    false,
		PromptRunnerActivationToolRunnerEnabled:     false,
		PromptRunnerActivationAllowed:               false,
		PromptRunnerActivationBlockedReasonCount:    len(blockedReasons),
		PromptRunnerActivationSummaryCount:          1,
		PromptRunnerActivationStartsRunner:          false,
		PromptRunnerActivationPassesControlToRunner: false,
		EmitsPromptRunnerActivationContent:          false,
		CallsModelRunner:                            false,
		CallsToolRunner:                             false,
		StartsModelRunner:                           false,
		StartsToolRunner:                            false,
		ModelExecutionStartEnabled:                  false,
		ToolExecutionStartEnabled:                   false,
		Redacted:                                    true,
		ExecutesPrompt:                              false,
		ExecutesTools:                               false,
		WritesFiles:                                 false,
		StoresRunnerInput:                           false,
		StoresModelInput:                            false,
		StoresToolInput:                             false,
		StoresExecutionHandoffPayload:               false,
		StoresExecutionBudget:                       false,
		StoresRunnerEventPayload:                    false,
		StoresModelRunnerEventPayload:               false,
		StoresToolRunnerEventPayload:                false,
		StoresStopReasonPayload:                     false,
		StoresFinalResponsePayload:                  false,
		StoresRunnerExecutionPayload:                false,
		StoresPromptRunnerActivationPayload:         false,
	}, nil
}

func (s *Server) NewPromptRunnerActivationReport(request ACPPromptRunnerActivationRequest) (ACPPromptRunnerActivationReport, error) {
	sessionID := strings.TrimSpace(request.SessionID)
	if sessionID != "" && !s.hasSession(sessionID) {
		return ACPPromptRunnerActivationReport{}, errors.New("sessionId is unknown")
	}
	if sessionID != "" && strings.TrimSpace(request.AdapterRunID) != "" {
		s.mu.Lock()
		run, ok := s.activeRuns[sessionID]
		s.mu.Unlock()
		if !ok || run.ID != sanitizeUpdateIdentifier(request.AdapterRunID) {
			return ACPPromptRunnerActivationReport{}, errors.New("adapterRunId does not match active prompt run")
		}
	}
	return NewACPPromptRunnerActivationGate().Evaluate(request)
}

func newPromptRunnerActivationSnapshot(sessionID, runID string) promptRunnerActivationSnapshot {
	report, err := NewACPPromptRunnerActivationGate().Evaluate(ACPPromptRunnerActivationRequest{
		SessionID:    sessionID,
		AdapterRunID: runID,
		Source:       MethodSessionPrompt,
		StopReason:   StopReasonRefusal,
	})
	if err != nil {
		return promptRunnerActivationSnapshot{PromptRunnerActivationMode: "non_executing_prompt_runner_activation_gate"}
	}
	return promptRunnerActivationSnapshot{
		PromptRunnerActivationMode:                  report.Mode,
		PromptRunnerActivationGateReady:             report.PromptRunnerActivationGateReady,
		PromptRunnerActivationGateSkeleton:          report.PromptRunnerActivationGateSkeleton,
		PromptRunnerActivationDryRunReady:           report.PromptRunnerActivationDryRunReady,
		PromptRunnerActivationSwitchEnabled:         report.PromptRunnerActivationSwitchEnabled,
		PromptRunnerActivationModelRunnerEnabled:    report.PromptRunnerActivationModelRunnerEnabled,
		PromptRunnerActivationToolRunnerEnabled:     report.PromptRunnerActivationToolRunnerEnabled,
		PromptRunnerActivationAllowed:               report.PromptRunnerActivationAllowed,
		PromptRunnerActivationBlockedReasonCount:    report.PromptRunnerActivationBlockedReasonCount,
		PromptRunnerActivationSummaryCount:          report.PromptRunnerActivationSummaryCount,
		PromptRunnerActivationStartsRunner:          report.PromptRunnerActivationStartsRunner,
		PromptRunnerActivationPassesControlToRunner: report.PromptRunnerActivationPassesControlToRunner,
		EmitsPromptRunnerActivationContent:          report.EmitsPromptRunnerActivationContent,
		CallsModelRunner:                            report.CallsModelRunner,
		CallsToolRunner:                             report.CallsToolRunner,
		StartsModelRunner:                           report.StartsModelRunner,
		StartsToolRunner:                            report.StartsToolRunner,
		ModelExecutionStartEnabled:                  report.ModelExecutionStartEnabled,
		ToolExecutionStartEnabled:                   report.ToolExecutionStartEnabled,
		StoresRunnerInput:                           report.StoresRunnerInput,
		StoresModelInput:                            report.StoresModelInput,
		StoresToolInput:                             report.StoresToolInput,
		StoresExecutionHandoffPayload:               report.StoresExecutionHandoffPayload,
		StoresExecutionBudget:                       report.StoresExecutionBudget,
		StoresRunnerEventPayload:                    report.StoresRunnerEventPayload,
		StoresModelRunnerEventPayload:               report.StoresModelRunnerEventPayload,
		StoresToolRunnerEventPayload:                report.StoresToolRunnerEventPayload,
		StoresStopReasonPayload:                     report.StoresStopReasonPayload,
		StoresFinalResponsePayload:                  report.StoresFinalResponsePayload,
		StoresRunnerExecutionPayload:                report.StoresRunnerExecutionPayload,
		StoresPromptRunnerActivationPayload:         report.StoresPromptRunnerActivationPayload,
	}
}
