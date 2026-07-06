package acp

import (
	"errors"
	"strings"
)

type ACPPromptTurnCompletionQuarantineRequest struct {
	ACPPromptRunnerResponseDispatchQuarantineRequest
	PromptTurnCompletionQuarantineSwitchEnabled         bool
	PromptTurnCompletionQuarantinePolicyReady           bool
	PromptTurnCompletionEnvelopeReady                   bool
	PromptTurnTerminalStopReasonQuarantineReady         bool
	PromptTurnCompletionAuditHandoffReady               bool
	PromptTurnCompletionRedactionReady                  bool
	PromptTurnCompletionQuarantinePayloadStorageEnabled bool
}

type ACPPromptTurnCompletionQuarantineCheck struct {
	Condition                  string `json:"condition"`
	RequiredState              string `json:"requiredState"`
	ActualState                string `json:"actualState"`
	Ready                      bool   `json:"ready"`
	BlocksPromptTurnCompletion bool   `json:"blocksPromptTurnCompletion"`
	BlockedReason              string `json:"blockedReason,omitempty"`
}

type ACPPromptTurnCompletionQuarantineMeta struct {
	PromptTurnCompletionQuarantineMode                      string `json:"promptTurnCompletionQuarantineMode,omitempty"`
	PromptTurnCompletionQuarantineReady                     bool   `json:"promptTurnCompletionQuarantineReady"`
	PromptTurnCompletionQuarantineSkeleton                  bool   `json:"promptTurnCompletionQuarantineSkeleton"`
	PromptTurnCompletionQuarantineAllowed                   bool   `json:"promptTurnCompletionQuarantineAllowed"`
	PromptTurnCompletionQuarantineMethodCallable            bool   `json:"promptTurnCompletionQuarantineMethodCallable"`
	PromptTurnCompletionQuarantineEvaluatesResponseDispatch bool   `json:"promptTurnCompletionQuarantineEvaluatesResponseDispatch"`
	PromptTurnCompletionQuarantineResponseDispatchReady     bool   `json:"promptTurnCompletionQuarantineResponseDispatchReady"`
	PromptTurnCompletionQuarantineSwitchEnabled             bool   `json:"promptTurnCompletionQuarantineSwitchEnabled"`
	PromptTurnCompletionQuarantineKillSwitchDisengaged      bool   `json:"promptTurnCompletionQuarantineKillSwitchDisengaged"`
	PromptTurnCompletionQuarantinePolicyReady               bool   `json:"promptTurnCompletionQuarantinePolicyReady"`
	PromptTurnCompletionQuarantineEnvelopeReady             bool   `json:"promptTurnCompletionQuarantineEnvelopeReady"`
	PromptTurnTerminalStopReasonQuarantineReady             bool   `json:"promptTurnTerminalStopReasonQuarantineReady"`
	PromptTurnCompletionAuditHandoffReady                   bool   `json:"promptTurnCompletionAuditHandoffReady"`
	PromptTurnCompletionRedactionReady                      bool   `json:"promptTurnCompletionRedactionReady"`
	PromptTurnCompletionQuarantineRemoteEndpointClosed      bool   `json:"promptTurnCompletionQuarantineRemoteEndpointClosed"`
	PromptTurnCompletionQuarantineNoStorePolicyReady        bool   `json:"promptTurnCompletionQuarantineNoStorePolicyReady"`
	PromptTurnCompletionQuarantineBlockedReasonCount        int    `json:"promptTurnCompletionQuarantineBlockedReasonCount"`
	PromptTurnCompletionQuarantineCheckCount                int    `json:"promptTurnCompletionQuarantineCheckCount"`
	PromptTurnCompletionQuarantineSummaryCount              int    `json:"promptTurnCompletionQuarantineSummaryCount"`
	PromptTurnCompletionQuarantineCallsAdapter              bool   `json:"promptTurnCompletionQuarantineCallsAdapter"`
	PromptTurnCompletionQuarantineConsumesAdapterResult     bool   `json:"promptTurnCompletionQuarantineConsumesAdapterResult"`
	PromptTurnCompletionQuarantineStartsRunner              bool   `json:"promptTurnCompletionQuarantineStartsRunner"`
	PromptTurnCompletionQuarantinePassesControl             bool   `json:"promptTurnCompletionQuarantinePassesControl"`
	PromptTurnCompletionQuarantineCallsModelRunner          bool   `json:"promptTurnCompletionQuarantineCallsModelRunner"`
	PromptTurnCompletionQuarantineCallsToolRunner           bool   `json:"promptTurnCompletionQuarantineCallsToolRunner"`
	PromptTurnCompletionQuarantineStartsModelRunner         bool   `json:"promptTurnCompletionQuarantineStartsModelRunner"`
	PromptTurnCompletionQuarantineStartsToolRunner          bool   `json:"promptTurnCompletionQuarantineStartsToolRunner"`
	PromptTurnCompletionQuarantineFlushesPendingResponse    bool   `json:"promptTurnCompletionQuarantineFlushesPendingResponse"`
	PromptTurnCompletionQuarantineCompletesPrompt           bool   `json:"promptTurnCompletionQuarantineCompletesPrompt"`
	PromptTurnCompletionQuarantineDispatchesClientResponse  bool   `json:"promptTurnCompletionQuarantineDispatchesClientResponse"`
	EmitsPromptTurnCompletionQuarantineContent              bool   `json:"emitsPromptTurnCompletionQuarantineContent"`
	StoresPromptTurnCompletionQuarantinePayload             bool   `json:"storesPromptTurnCompletionQuarantinePayload"`
}

type ACPPromptTurnCompletionQuarantineReport struct {
	Mode                                         string                                   `json:"mode"`
	SessionID                                    string                                   `json:"sessionId,omitempty"`
	AdapterRunID                                 string                                   `json:"adapterRunId,omitempty"`
	Source                                       string                                   `json:"source"`
	StopReason                                   string                                   `json:"stopReason"`
	Readiness                                    string                                   `json:"readiness"`
	Ready                                        bool                                     `json:"ready"`
	SafeSummary                                  string                                   `json:"safeSummary"`
	BlockedReasons                               []string                                 `json:"blockedReasons"`
	PromptTurnCompletionQuarantineChecks         []ACPPromptTurnCompletionQuarantineCheck `json:"promptTurnCompletionQuarantineChecks"`
	ResponseDispatchQuarantineReadiness          string                                   `json:"responseDispatchQuarantineReadiness"`
	ResponseDispatchQuarantineBlockedReasonCount int                                      `json:"responseDispatchQuarantineBlockedReasonCount"`
	ResponseDispatchQuarantineCheckCount         int                                      `json:"responseDispatchQuarantineCheckCount"`
	KillSwitchState                              string                                   `json:"killSwitchState"`
	KillSwitchEngaged                            bool                                     `json:"killSwitchEngaged"`
	RemoteEndpointClosed                         bool                                     `json:"remoteEndpointClosed"`
	MaxTurnRequests                              int                                      `json:"maxTurnRequests"`
	ToolCallBudget                               int                                      `json:"toolCallBudget"`
	EventCount                                   int                                      `json:"eventCount"`
	PendingUpdateCount                           int                                      `json:"pendingUpdateCount"`
	PendingPermissionRequestCount                int                                      `json:"pendingPermissionRequestCount"`
	ACPPromptTurnCompletionQuarantineMeta
	CallsAdapter                                            bool `json:"callsAdapter"`
	ConsumesAdapterResult                                   bool `json:"consumesAdapterResult"`
	CallsModelRunner                                        bool `json:"callsModelRunner"`
	CallsToolRunner                                         bool `json:"callsToolRunner"`
	StartsModelRunner                                       bool `json:"startsModelRunner"`
	StartsToolRunner                                        bool `json:"startsToolRunner"`
	ModelExecutionStartEnabled                              bool `json:"modelExecutionStartEnabled"`
	ToolExecutionStartEnabled                               bool `json:"toolExecutionStartEnabled"`
	Redacted                                                bool `json:"redacted"`
	ExecutesPrompt                                          bool `json:"executesPrompt"`
	ExecutesTools                                           bool `json:"executesTools"`
	WritesFiles                                             bool `json:"writesFiles"`
	StoresPromptContent                                     bool `json:"storesPromptContent"`
	StoresMessageBody                                       bool `json:"storesMessageBody"`
	StoresEventData                                         bool `json:"storesEventData"`
	StoresAuditInput                                        bool `json:"storesAuditInput"`
	StoresRunnerInput                                       bool `json:"storesRunnerInput"`
	StoresModelInput                                        bool `json:"storesModelInput"`
	StoresToolInput                                         bool `json:"storesToolInput"`
	StoresExecutionHandoffPayload                           bool `json:"storesExecutionHandoffPayload"`
	StoresExecutionBudget                                   bool `json:"storesExecutionBudget"`
	StoresRunnerEventPayload                                bool `json:"storesRunnerEventPayload"`
	StoresModelRunnerEventPayload                           bool `json:"storesModelRunnerEventPayload"`
	StoresToolRunnerEventPayload                            bool `json:"storesToolRunnerEventPayload"`
	StoresStopReasonPayload                                 bool `json:"storesStopReasonPayload"`
	StoresFinalResponsePayload                              bool `json:"storesFinalResponsePayload"`
	StoresRunnerExecutionPayload                            bool `json:"storesRunnerExecutionPayload"`
	StoresPromptRunnerActivationPayload                     bool `json:"storesPromptRunnerActivationPayload"`
	StoresPromptRunnerActivationAuditPayload                bool `json:"storesPromptRunnerActivationAuditPayload"`
	StoresPromptRunnerActivationKillSwitchBindingPayload    bool `json:"storesPromptRunnerActivationKillSwitchBindingPayload"`
	StoresPromptRunnerActivationReadinessMatrixPayload      bool `json:"storesPromptRunnerActivationReadinessMatrixPayload"`
	StoresPromptRunnerActivationDryRunUnlockPolicyPayload   bool `json:"storesPromptRunnerActivationDryRunUnlockPolicyPayload"`
	StoresPromptRunnerActivationImplementationEntryPayload  bool `json:"storesPromptRunnerActivationImplementationEntryPayload"`
	StoresPromptRunnerNoOpActivationHarnessPayload          bool `json:"storesPromptRunnerNoOpActivationHarnessPayload"`
	StoresPromptRunnerNoOpEventUpdateBridgePayload          bool `json:"storesPromptRunnerNoOpEventUpdateBridgePayload"`
	StoresPromptRunnerNoOpResponseFlushBridgePayload        bool `json:"storesPromptRunnerNoOpResponseFlushBridgePayload"`
	StoresPromptRunnerRealRunReadinessReviewPayload         bool `json:"storesPromptRunnerRealRunReadinessReviewPayload"`
	StoresPromptRunnerRealRunActivationRehearsalGatePayload bool `json:"storesPromptRunnerRealRunActivationRehearsalGatePayload"`
	StoresPromptRunnerOperatorEnablementChecklistPayload    bool `json:"storesPromptRunnerOperatorEnablementChecklistPayload"`
	StoresPromptRunnerControlledActivationEntryPayload      bool `json:"storesPromptRunnerControlledActivationEntryPayload"`
	StoresPromptRunnerAdapterWiringProofPayload             bool `json:"storesPromptRunnerAdapterWiringProofPayload"`
	StoresPromptRunnerAdapterInvocationQuarantinePayload    bool `json:"storesPromptRunnerAdapterInvocationQuarantinePayload"`
	StoresPromptRunnerAdapterResultQuarantinePayload        bool `json:"storesPromptRunnerAdapterResultQuarantinePayload"`
	StoresPromptRunnerResponseDispatchQuarantinePayload     bool `json:"storesPromptRunnerResponseDispatchQuarantinePayload"`
	StoresToolOutput                                        bool `json:"storesToolOutput"`
	StoresRawInput                                          bool `json:"storesRawInput"`
	StoresRawOutput                                         bool `json:"storesRawOutput"`
	StoresUsageCost                                         bool `json:"storesUsageCost"`
	StoresDiffContent                                       bool `json:"storesDiffContent"`
	StoresFileContent                                       bool `json:"storesFileContent"`
	StoresStdoutStderr                                      bool `json:"storesStdoutStderr"`
}

type ACPPromptTurnCompletionQuarantine struct{}

func NewACPPromptTurnCompletionQuarantine() ACPPromptTurnCompletionQuarantine {
	return ACPPromptTurnCompletionQuarantine{}
}

func (g ACPPromptTurnCompletionQuarantine) Evaluate(request ACPPromptTurnCompletionQuarantineRequest) (ACPPromptTurnCompletionQuarantineReport, error) {
	parent, err := NewACPPromptRunnerResponseDispatchQuarantine().Evaluate(acpRequestAs[ACPPromptRunnerResponseDispatchQuarantineRequest](request))
	if err != nil {
		return ACPPromptTurnCompletionQuarantineReport{}, err
	}
	parentInfo := acpParentInfoFromReport(parent, "PromptRunnerResponseDispatchQuarantine")
	extraStrings, extraInts := acpParentExtras("ResponseDispatchQuarantineReadiness", "ResponseDispatchQuarantineBlockedReasonCount", "ResponseDispatchQuarantineCheckCount", parentInfo)
	var report ACPPromptTurnCompletionQuarantineReport
	spec := acpGateReportSpec{
		mode:             "non_executing_prompt_turn_completion_quarantine",
		fieldPrefix:      "PromptTurnCompletionQuarantine",
		reasonPrefix:     "prompt_turn_completion_quarantine",
		phrase:           "prompt turn completion quarantine",
		blockedReadiness: "prompt_turn_completion_quarantine_blocked",
		readyReadiness:   "prompt_turn_completion_quarantine_ready",
		checkSliceField:  "PromptTurnCompletionQuarantineChecks",
		checkCount:       38,
		conditions: []acpGateCondition{
			acpCondition("response_dispatch_quarantine", "ready", "ready", "not_ready", parentInfo.ready, "prompt_turn_completion_quarantine_response_dispatch_quarantine_not_ready", "PromptTurnCompletionQuarantineResponseDispatchReady"),
			acpSwitchCondition(request, "prompt_turn_completion_quarantine_switch", "PromptTurnCompletionQuarantineSwitchEnabled", "prompt_turn_completion_quarantine_switch_disabled"),
			acpReadyCondition(request, "prompt_turn_completion_quarantine_policy", "PromptTurnCompletionQuarantinePolicyReady", "prompt_turn_completion_quarantine_policy_not_ready"),
			acpReadyCondition(request, "prompt_turn_completion_envelope", "PromptTurnCompletionEnvelopeReady", "prompt_turn_completion_quarantine_envelope_not_ready"),
			acpReadyCondition(request, "prompt_turn_terminal_stop_reason", "PromptTurnTerminalStopReasonQuarantineReady", "prompt_turn_completion_quarantine_terminal_stop_reason_not_ready"),
			acpReadyCondition(request, "prompt_turn_completion_audit_handoff", "PromptTurnCompletionAuditHandoffReady", "prompt_turn_completion_quarantine_audit_handoff_not_ready"),
			acpReadyCondition(request, "prompt_turn_completion_redaction", "PromptTurnCompletionRedactionReady", "prompt_turn_completion_quarantine_redaction_not_ready"),
		},
		dangers: []acpGateDanger{
			acpDanger(request, "ModelRunnerStartEnabled", "prompt_turn_completion_quarantine"),
			acpDanger(request, "ToolRunnerStartEnabled", "prompt_turn_completion_quarantine"),
			acpPayloadStorageDanger("PromptTurnCompletionQuarantinePayloadStorageEnabled", "prompt_turn_completion_quarantine"),
		},
		extraStrings: extraStrings,
		extraInts:    extraInts,
	}
	if err := buildACPNonExecutingGateReport(&report, request, spec); err != nil {
		return ACPPromptTurnCompletionQuarantineReport{}, err
	}
	return report, nil
}

func (s *Server) NewPromptTurnCompletionQuarantineReport(request ACPPromptTurnCompletionQuarantineRequest) (ACPPromptTurnCompletionQuarantineReport, error) {
	sessionID := strings.TrimSpace(request.SessionID)
	if sessionID != "" && !s.hasSession(sessionID) {
		return ACPPromptTurnCompletionQuarantineReport{}, errors.New("sessionId is unknown")
	}
	if sessionID != "" && strings.TrimSpace(request.AdapterRunID) != "" {
		s.mu.Lock()
		run, ok := s.activeRuns[sessionID]
		s.mu.Unlock()
		if !ok || run.ID != sanitizeUpdateIdentifier(request.AdapterRunID) {
			return ACPPromptTurnCompletionQuarantineReport{}, errors.New("adapterRunId does not match active prompt run")
		}
	}
	return NewACPPromptTurnCompletionQuarantine().Evaluate(request)
}
