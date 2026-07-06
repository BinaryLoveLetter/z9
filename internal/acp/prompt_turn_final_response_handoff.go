package acp

import (
	"errors"
	"strings"
)

type ACPPromptTurnFinalResponseHandoffRequest struct {
	ACPPromptTurnCompletionQuarantineRequest
	PromptTurnFinalResponseHandoffSwitchEnabled         bool
	PromptTurnFinalResponseHandoffPolicyReady           bool
	PromptTurnFinalResponseHandoffEnvelopeReady         bool
	PromptTurnFinalResponseSingleResponseGuaranteeReady bool
	PromptTurnFinalResponseStopReasonHandoffReady       bool
	PromptTurnFinalResponseHandoffRedactionReady        bool
	PromptTurnFinalResponseHandoffPayloadStorageEnabled bool
}

type ACPPromptTurnFinalResponseHandoffCheck struct {
	Condition                     string `json:"condition"`
	RequiredState                 string `json:"requiredState"`
	ActualState                   string `json:"actualState"`
	Ready                         bool   `json:"ready"`
	BlocksPromptTurnFinalResponse bool   `json:"blocksPromptTurnFinalResponse"`
	BlockedReason                 string `json:"blockedReason,omitempty"`
}

type ACPPromptTurnFinalResponseHandoffMeta struct {
	PromptTurnFinalResponseHandoffMode                          string `json:"promptTurnFinalResponseHandoffMode,omitempty"`
	PromptTurnFinalResponseHandoffReady                         bool   `json:"promptTurnFinalResponseHandoffReady"`
	PromptTurnFinalResponseHandoffSkeleton                      bool   `json:"promptTurnFinalResponseHandoffSkeleton"`
	PromptTurnFinalResponseHandoffAllowed                       bool   `json:"promptTurnFinalResponseHandoffAllowed"`
	PromptTurnFinalResponseHandoffMethodCallable                bool   `json:"promptTurnFinalResponseHandoffMethodCallable"`
	PromptTurnFinalResponseHandoffEvaluatesCompletionQuarantine bool   `json:"promptTurnFinalResponseHandoffEvaluatesCompletionQuarantine"`
	PromptTurnFinalResponseHandoffCompletionQuarantineReady     bool   `json:"promptTurnFinalResponseHandoffCompletionQuarantineReady"`
	PromptTurnFinalResponseHandoffSwitchEnabled                 bool   `json:"promptTurnFinalResponseHandoffSwitchEnabled"`
	PromptTurnFinalResponseHandoffKillSwitchDisengaged          bool   `json:"promptTurnFinalResponseHandoffKillSwitchDisengaged"`
	PromptTurnFinalResponseHandoffPolicyReady                   bool   `json:"promptTurnFinalResponseHandoffPolicyReady"`
	PromptTurnFinalResponseHandoffEnvelopeReady                 bool   `json:"promptTurnFinalResponseHandoffEnvelopeReady"`
	PromptTurnFinalResponseSingleResponseGuaranteeReady         bool   `json:"promptTurnFinalResponseSingleResponseGuaranteeReady"`
	PromptTurnFinalResponseStopReasonHandoffReady               bool   `json:"promptTurnFinalResponseStopReasonHandoffReady"`
	PromptTurnFinalResponseHandoffRedactionReady                bool   `json:"promptTurnFinalResponseHandoffRedactionReady"`
	PromptTurnFinalResponseHandoffRemoteEndpointClosed          bool   `json:"promptTurnFinalResponseHandoffRemoteEndpointClosed"`
	PromptTurnFinalResponseHandoffNoStorePolicyReady            bool   `json:"promptTurnFinalResponseHandoffNoStorePolicyReady"`
	PromptTurnFinalResponseHandoffBlockedReasonCount            int    `json:"promptTurnFinalResponseHandoffBlockedReasonCount"`
	PromptTurnFinalResponseHandoffCheckCount                    int    `json:"promptTurnFinalResponseHandoffCheckCount"`
	PromptTurnFinalResponseHandoffSummaryCount                  int    `json:"promptTurnFinalResponseHandoffSummaryCount"`
	PromptTurnFinalResponseHandoffCallsAdapter                  bool   `json:"promptTurnFinalResponseHandoffCallsAdapter"`
	PromptTurnFinalResponseHandoffConsumesAdapterResult         bool   `json:"promptTurnFinalResponseHandoffConsumesAdapterResult"`
	PromptTurnFinalResponseHandoffStartsRunner                  bool   `json:"promptTurnFinalResponseHandoffStartsRunner"`
	PromptTurnFinalResponseHandoffPassesControl                 bool   `json:"promptTurnFinalResponseHandoffPassesControl"`
	PromptTurnFinalResponseHandoffCallsModelRunner              bool   `json:"promptTurnFinalResponseHandoffCallsModelRunner"`
	PromptTurnFinalResponseHandoffCallsToolRunner               bool   `json:"promptTurnFinalResponseHandoffCallsToolRunner"`
	PromptTurnFinalResponseHandoffStartsModelRunner             bool   `json:"promptTurnFinalResponseHandoffStartsModelRunner"`
	PromptTurnFinalResponseHandoffStartsToolRunner              bool   `json:"promptTurnFinalResponseHandoffStartsToolRunner"`
	PromptTurnFinalResponseHandoffFlushesPendingResponse        bool   `json:"promptTurnFinalResponseHandoffFlushesPendingResponse"`
	PromptTurnFinalResponseHandoffCompletesPrompt               bool   `json:"promptTurnFinalResponseHandoffCompletesPrompt"`
	PromptTurnFinalResponseHandoffDispatchesClientResponse      bool   `json:"promptTurnFinalResponseHandoffDispatchesClientResponse"`
	EmitsPromptTurnFinalResponseHandoffContent                  bool   `json:"emitsPromptTurnFinalResponseHandoffContent"`
	StoresPromptTurnFinalResponseHandoffPayload                 bool   `json:"storesPromptTurnFinalResponseHandoffPayload"`
}

type ACPPromptTurnFinalResponseHandoffReport struct {
	Mode                                   string                                   `json:"mode"`
	SessionID                              string                                   `json:"sessionId,omitempty"`
	AdapterRunID                           string                                   `json:"adapterRunId,omitempty"`
	Source                                 string                                   `json:"source"`
	StopReason                             string                                   `json:"stopReason"`
	Readiness                              string                                   `json:"readiness"`
	Ready                                  bool                                     `json:"ready"`
	SafeSummary                            string                                   `json:"safeSummary"`
	BlockedReasons                         []string                                 `json:"blockedReasons"`
	PromptTurnFinalResponseHandoffChecks   []ACPPromptTurnFinalResponseHandoffCheck `json:"promptTurnFinalResponseHandoffChecks"`
	CompletionQuarantineReadiness          string                                   `json:"completionQuarantineReadiness"`
	CompletionQuarantineBlockedReasonCount int                                      `json:"completionQuarantineBlockedReasonCount"`
	CompletionQuarantineCheckCount         int                                      `json:"completionQuarantineCheckCount"`
	KillSwitchState                        string                                   `json:"killSwitchState"`
	KillSwitchEngaged                      bool                                     `json:"killSwitchEngaged"`
	RemoteEndpointClosed                   bool                                     `json:"remoteEndpointClosed"`
	MaxTurnRequests                        int                                      `json:"maxTurnRequests"`
	ToolCallBudget                         int                                      `json:"toolCallBudget"`
	EventCount                             int                                      `json:"eventCount"`
	PendingUpdateCount                     int                                      `json:"pendingUpdateCount"`
	PendingPermissionRequestCount          int                                      `json:"pendingPermissionRequestCount"`
	ACPPromptTurnFinalResponseHandoffMeta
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
	StoresPromptTurnCompletionQuarantinePayload             bool `json:"storesPromptTurnCompletionQuarantinePayload"`
	StoresToolOutput                                        bool `json:"storesToolOutput"`
	StoresRawInput                                          bool `json:"storesRawInput"`
	StoresRawOutput                                         bool `json:"storesRawOutput"`
	StoresUsageCost                                         bool `json:"storesUsageCost"`
	StoresDiffContent                                       bool `json:"storesDiffContent"`
	StoresFileContent                                       bool `json:"storesFileContent"`
	StoresStdoutStderr                                      bool `json:"storesStdoutStderr"`
}

type ACPPromptTurnFinalResponseHandoff struct{}

func NewACPPromptTurnFinalResponseHandoff() ACPPromptTurnFinalResponseHandoff {
	return ACPPromptTurnFinalResponseHandoff{}
}

func (g ACPPromptTurnFinalResponseHandoff) Evaluate(request ACPPromptTurnFinalResponseHandoffRequest) (ACPPromptTurnFinalResponseHandoffReport, error) {
	parent, err := NewACPPromptTurnCompletionQuarantine().Evaluate(acpRequestAs[ACPPromptTurnCompletionQuarantineRequest](request))
	if err != nil {
		return ACPPromptTurnFinalResponseHandoffReport{}, err
	}
	parentInfo := acpParentInfoFromReport(parent, "PromptTurnCompletionQuarantine")
	extraStrings, extraInts := acpParentExtras("CompletionQuarantineReadiness", "CompletionQuarantineBlockedReasonCount", "CompletionQuarantineCheckCount", parentInfo)
	var report ACPPromptTurnFinalResponseHandoffReport
	spec := acpGateReportSpec{
		mode:             "non_executing_prompt_turn_final_response_handoff",
		fieldPrefix:      "PromptTurnFinalResponseHandoff",
		reasonPrefix:     "prompt_turn_final_response_handoff",
		phrase:           "prompt turn final response handoff",
		blockedReadiness: "prompt_turn_final_response_handoff_blocked",
		readyReadiness:   "prompt_turn_final_response_handoff_ready",
		checkSliceField:  "PromptTurnFinalResponseHandoffChecks",
		checkCount:       39,
		conditions: []acpGateCondition{
			acpCondition("prompt_turn_completion_quarantine", "ready", "ready", "not_ready", parentInfo.ready, "prompt_turn_final_response_handoff_completion_quarantine_not_ready", "PromptTurnFinalResponseHandoffCompletionQuarantineReady"),
			acpSwitchCondition(request, "prompt_turn_final_response_handoff_switch", "PromptTurnFinalResponseHandoffSwitchEnabled", "prompt_turn_final_response_handoff_switch_disabled"),
			acpReadyCondition(request, "prompt_turn_final_response_handoff_policy", "PromptTurnFinalResponseHandoffPolicyReady", "prompt_turn_final_response_handoff_policy_not_ready"),
			acpReadyCondition(request, "prompt_turn_final_response_handoff_envelope", "PromptTurnFinalResponseHandoffEnvelopeReady", "prompt_turn_final_response_handoff_envelope_not_ready"),
			acpReadyCondition(request, "prompt_turn_final_response_single_response_guarantee", "PromptTurnFinalResponseSingleResponseGuaranteeReady", "prompt_turn_final_response_handoff_single_response_guarantee_not_ready"),
			acpReadyCondition(request, "prompt_turn_final_response_stop_reason", "PromptTurnFinalResponseStopReasonHandoffReady", "prompt_turn_final_response_handoff_stop_reason_not_ready"),
			acpReadyCondition(request, "prompt_turn_final_response_handoff_redaction", "PromptTurnFinalResponseHandoffRedactionReady", "prompt_turn_final_response_handoff_redaction_not_ready"),
		},
		dangers: []acpGateDanger{
			acpDanger(request, "ModelRunnerStartEnabled", "prompt_turn_final_response_handoff"),
			acpDanger(request, "ToolRunnerStartEnabled", "prompt_turn_final_response_handoff"),
			acpPayloadStorageDanger("PromptTurnFinalResponseHandoffPayloadStorageEnabled", "prompt_turn_final_response_handoff"),
		},
		extraStrings: extraStrings,
		extraInts:    extraInts,
	}
	if err := buildACPNonExecutingGateReport(&report, request, spec); err != nil {
		return ACPPromptTurnFinalResponseHandoffReport{}, err
	}
	return report, nil
}

func (s *Server) NewPromptTurnFinalResponseHandoffReport(request ACPPromptTurnFinalResponseHandoffRequest) (ACPPromptTurnFinalResponseHandoffReport, error) {
	sessionID := strings.TrimSpace(request.SessionID)
	if sessionID != "" && !s.hasSession(sessionID) {
		return ACPPromptTurnFinalResponseHandoffReport{}, errors.New("sessionId is unknown")
	}
	if sessionID != "" && strings.TrimSpace(request.AdapterRunID) != "" {
		s.mu.Lock()
		run, ok := s.activeRuns[sessionID]
		s.mu.Unlock()
		if !ok || run.ID != sanitizeUpdateIdentifier(request.AdapterRunID) {
			return ACPPromptTurnFinalResponseHandoffReport{}, errors.New("adapterRunId does not match active prompt run")
		}
	}
	return NewACPPromptTurnFinalResponseHandoff().Evaluate(request)
}
