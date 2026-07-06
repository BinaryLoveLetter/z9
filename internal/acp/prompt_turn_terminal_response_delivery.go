package acp

import (
	"errors"
	"strings"
)

type ACPPromptTurnTerminalResponseDeliveryRequest struct {
	ACPPromptTurnResponseCommitQuarantineRequest
	PromptTurnTerminalResponseDeliverySwitchEnabled         bool
	PromptTurnTerminalResponseDeliveryPolicyReady           bool
	PromptTurnTerminalResponseEnvelopeReady                 bool
	PromptTurnSingleTerminalResponseReady                   bool
	PromptTurnClientDeliveryBarrierReady                    bool
	PromptTurnTerminalResponseDeliveryRedactionReady        bool
	PromptTurnTerminalResponseDeliveryPayloadStorageEnabled bool
}

type ACPPromptTurnTerminalResponseDeliveryCheck struct {
	Condition                        string `json:"condition"`
	RequiredState                    string `json:"requiredState"`
	ActualState                      string `json:"actualState"`
	Ready                            bool   `json:"ready"`
	BlocksPromptTurnTerminalResponse bool   `json:"blocksPromptTurnTerminalResponse"`
	BlockedReason                    string `json:"blockedReason,omitempty"`
}

type ACPPromptTurnTerminalResponseDeliveryMeta struct {
	PromptTurnTerminalResponseDeliveryMode                              string `json:"promptTurnTerminalResponseDeliveryMode,omitempty"`
	PromptTurnTerminalResponseDeliveryReady                             bool   `json:"promptTurnTerminalResponseDeliveryReady"`
	PromptTurnTerminalResponseDeliverySkeleton                          bool   `json:"promptTurnTerminalResponseDeliverySkeleton"`
	PromptTurnTerminalResponseDeliveryAllowed                           bool   `json:"promptTurnTerminalResponseDeliveryAllowed"`
	PromptTurnTerminalResponseDeliveryMethodCallable                    bool   `json:"promptTurnTerminalResponseDeliveryMethodCallable"`
	PromptTurnTerminalResponseDeliveryEvaluatesResponseCommitQuarantine bool   `json:"promptTurnTerminalResponseDeliveryEvaluatesResponseCommitQuarantine"`
	PromptTurnTerminalResponseDeliveryResponseCommitQuarantineReady     bool   `json:"promptTurnTerminalResponseDeliveryResponseCommitQuarantineReady"`
	PromptTurnTerminalResponseDeliverySwitchEnabled                     bool   `json:"promptTurnTerminalResponseDeliverySwitchEnabled"`
	PromptTurnTerminalResponseDeliveryKillSwitchDisengaged              bool   `json:"promptTurnTerminalResponseDeliveryKillSwitchDisengaged"`
	PromptTurnTerminalResponseDeliveryPolicyReady                       bool   `json:"promptTurnTerminalResponseDeliveryPolicyReady"`
	PromptTurnTerminalResponseEnvelopeReady                             bool   `json:"promptTurnTerminalResponseEnvelopeReady"`
	PromptTurnSingleTerminalResponseReady                               bool   `json:"promptTurnSingleTerminalResponseReady"`
	PromptTurnClientDeliveryBarrierReady                                bool   `json:"promptTurnClientDeliveryBarrierReady"`
	PromptTurnTerminalResponseDeliveryRedactionReady                    bool   `json:"promptTurnTerminalResponseDeliveryRedactionReady"`
	PromptTurnTerminalResponseDeliveryRemoteEndpointClosed              bool   `json:"promptTurnTerminalResponseDeliveryRemoteEndpointClosed"`
	PromptTurnTerminalResponseDeliveryNoStorePolicyReady                bool   `json:"promptTurnTerminalResponseDeliveryNoStorePolicyReady"`
	PromptTurnTerminalResponseDeliveryBlockedReasonCount                int    `json:"promptTurnTerminalResponseDeliveryBlockedReasonCount"`
	PromptTurnTerminalResponseDeliveryCheckCount                        int    `json:"promptTurnTerminalResponseDeliveryCheckCount"`
	PromptTurnTerminalResponseDeliverySummaryCount                      int    `json:"promptTurnTerminalResponseDeliverySummaryCount"`
	PromptTurnTerminalResponseDeliveryCallsAdapter                      bool   `json:"promptTurnTerminalResponseDeliveryCallsAdapter"`
	PromptTurnTerminalResponseDeliveryConsumesAdapterResult             bool   `json:"promptTurnTerminalResponseDeliveryConsumesAdapterResult"`
	PromptTurnTerminalResponseDeliveryStartsRunner                      bool   `json:"promptTurnTerminalResponseDeliveryStartsRunner"`
	PromptTurnTerminalResponseDeliveryPassesControl                     bool   `json:"promptTurnTerminalResponseDeliveryPassesControl"`
	PromptTurnTerminalResponseDeliveryCallsModelRunner                  bool   `json:"promptTurnTerminalResponseDeliveryCallsModelRunner"`
	PromptTurnTerminalResponseDeliveryCallsToolRunner                   bool   `json:"promptTurnTerminalResponseDeliveryCallsToolRunner"`
	PromptTurnTerminalResponseDeliveryStartsModelRunner                 bool   `json:"promptTurnTerminalResponseDeliveryStartsModelRunner"`
	PromptTurnTerminalResponseDeliveryStartsToolRunner                  bool   `json:"promptTurnTerminalResponseDeliveryStartsToolRunner"`
	PromptTurnTerminalResponseDeliveryFlushesPendingResponse            bool   `json:"promptTurnTerminalResponseDeliveryFlushesPendingResponse"`
	PromptTurnTerminalResponseDeliveryCompletesPrompt                   bool   `json:"promptTurnTerminalResponseDeliveryCompletesPrompt"`
	PromptTurnTerminalResponseDeliveryDispatchesClientResponse          bool   `json:"promptTurnTerminalResponseDeliveryDispatchesClientResponse"`
	EmitsPromptTurnTerminalResponseDeliveryContent                      bool   `json:"emitsPromptTurnTerminalResponseDeliveryContent"`
	StoresPromptTurnTerminalResponseDeliveryPayload                     bool   `json:"storesPromptTurnTerminalResponseDeliveryPayload"`
}

type ACPPromptTurnTerminalResponseDeliveryReport struct {
	Mode                                       string                                       `json:"mode"`
	SessionID                                  string                                       `json:"sessionId,omitempty"`
	AdapterRunID                               string                                       `json:"adapterRunId,omitempty"`
	Source                                     string                                       `json:"source"`
	StopReason                                 string                                       `json:"stopReason"`
	Readiness                                  string                                       `json:"readiness"`
	Ready                                      bool                                         `json:"ready"`
	SafeSummary                                string                                       `json:"safeSummary"`
	BlockedReasons                             []string                                     `json:"blockedReasons"`
	PromptTurnTerminalResponseDeliveryChecks   []ACPPromptTurnTerminalResponseDeliveryCheck `json:"promptTurnTerminalResponseDeliveryChecks"`
	ResponseCommitQuarantineReadiness          string                                       `json:"responseCommitQuarantineReadiness"`
	ResponseCommitQuarantineBlockedReasonCount int                                          `json:"responseCommitQuarantineBlockedReasonCount"`
	ResponseCommitQuarantineCheckCount         int                                          `json:"responseCommitQuarantineCheckCount"`
	KillSwitchState                            string                                       `json:"killSwitchState"`
	KillSwitchEngaged                          bool                                         `json:"killSwitchEngaged"`
	RemoteEndpointClosed                       bool                                         `json:"remoteEndpointClosed"`
	MaxTurnRequests                            int                                          `json:"maxTurnRequests"`
	ToolCallBudget                             int                                          `json:"toolCallBudget"`
	EventCount                                 int                                          `json:"eventCount"`
	PendingUpdateCount                         int                                          `json:"pendingUpdateCount"`
	PendingPermissionRequestCount              int                                          `json:"pendingPermissionRequestCount"`
	ACPPromptTurnTerminalResponseDeliveryMeta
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
	StoresPromptTurnFinalResponseHandoffPayload             bool `json:"storesPromptTurnFinalResponseHandoffPayload"`
	StoresPromptTurnResponseCommitQuarantinePayload         bool `json:"storesPromptTurnResponseCommitQuarantinePayload"`
	StoresToolOutput                                        bool `json:"storesToolOutput"`
	StoresRawInput                                          bool `json:"storesRawInput"`
	StoresRawOutput                                         bool `json:"storesRawOutput"`
	StoresUsageCost                                         bool `json:"storesUsageCost"`
	StoresDiffContent                                       bool `json:"storesDiffContent"`
	StoresFileContent                                       bool `json:"storesFileContent"`
	StoresStdoutStderr                                      bool `json:"storesStdoutStderr"`
}

type ACPPromptTurnTerminalResponseDelivery struct{}

func NewACPPromptTurnTerminalResponseDelivery() ACPPromptTurnTerminalResponseDelivery {
	return ACPPromptTurnTerminalResponseDelivery{}
}

func (g ACPPromptTurnTerminalResponseDelivery) Evaluate(request ACPPromptTurnTerminalResponseDeliveryRequest) (ACPPromptTurnTerminalResponseDeliveryReport, error) {
	parent, err := NewACPPromptTurnResponseCommitQuarantine().Evaluate(acpRequestAs[ACPPromptTurnResponseCommitQuarantineRequest](request))
	if err != nil {
		return ACPPromptTurnTerminalResponseDeliveryReport{}, err
	}
	parentInfo := acpParentInfoFromReport(parent, "PromptTurnResponseCommitQuarantine")
	extraStrings, extraInts := acpParentExtras("ResponseCommitQuarantineReadiness", "ResponseCommitQuarantineBlockedReasonCount", "ResponseCommitQuarantineCheckCount", parentInfo)
	var report ACPPromptTurnTerminalResponseDeliveryReport
	spec := acpGateReportSpec{
		mode:             "non_executing_prompt_turn_terminal_response_delivery",
		fieldPrefix:      "PromptTurnTerminalResponseDelivery",
		reasonPrefix:     "prompt_turn_terminal_response_delivery",
		phrase:           "prompt turn terminal response delivery",
		blockedReadiness: "prompt_turn_terminal_response_delivery_blocked",
		readyReadiness:   "prompt_turn_terminal_response_delivery_ready",
		checkSliceField:  "PromptTurnTerminalResponseDeliveryChecks",
		checkCount:       41,
		conditions: []acpGateCondition{
			acpCondition("prompt_turn_response_commit_quarantine", "ready", "ready", "not_ready", parentInfo.ready, "prompt_turn_terminal_response_delivery_response_commit_quarantine_not_ready", "PromptTurnTerminalResponseDeliveryResponseCommitQuarantineReady"),
			acpSwitchCondition(request, "prompt_turn_terminal_response_delivery_switch", "PromptTurnTerminalResponseDeliverySwitchEnabled", "prompt_turn_terminal_response_delivery_switch_disabled"),
			acpReadyCondition(request, "prompt_turn_terminal_response_delivery_policy", "PromptTurnTerminalResponseDeliveryPolicyReady", "prompt_turn_terminal_response_delivery_policy_not_ready"),
			acpReadyCondition(request, "prompt_turn_terminal_response_envelope", "PromptTurnTerminalResponseEnvelopeReady", "prompt_turn_terminal_response_delivery_envelope_not_ready"),
			acpReadyCondition(request, "prompt_turn_single_terminal_response", "PromptTurnSingleTerminalResponseReady", "prompt_turn_terminal_response_delivery_single_terminal_response_not_ready"),
			acpReadyCondition(request, "prompt_turn_client_delivery_barrier", "PromptTurnClientDeliveryBarrierReady", "prompt_turn_terminal_response_delivery_client_delivery_barrier_not_ready"),
			acpReadyCondition(request, "prompt_turn_terminal_response_delivery_redaction", "PromptTurnTerminalResponseDeliveryRedactionReady", "prompt_turn_terminal_response_delivery_redaction_not_ready"),
		},
		dangers: []acpGateDanger{
			acpDanger(request, "ModelRunnerStartEnabled", "prompt_turn_terminal_response_delivery"),
			acpDanger(request, "ToolRunnerStartEnabled", "prompt_turn_terminal_response_delivery"),
			acpPayloadStorageDanger("PromptTurnTerminalResponseDeliveryPayloadStorageEnabled", "prompt_turn_terminal_response_delivery"),
		},
		extraStrings: extraStrings,
		extraInts:    extraInts,
	}
	if err := buildACPNonExecutingGateReport(&report, request, spec); err != nil {
		return ACPPromptTurnTerminalResponseDeliveryReport{}, err
	}
	return report, nil
}

func (s *Server) NewPromptTurnTerminalResponseDeliveryReport(request ACPPromptTurnTerminalResponseDeliveryRequest) (ACPPromptTurnTerminalResponseDeliveryReport, error) {
	sessionID := strings.TrimSpace(request.SessionID)
	if sessionID != "" && !s.hasSession(sessionID) {
		return ACPPromptTurnTerminalResponseDeliveryReport{}, errors.New("sessionId is unknown")
	}
	if sessionID != "" && strings.TrimSpace(request.AdapterRunID) != "" {
		s.mu.Lock()
		run, ok := s.activeRuns[sessionID]
		s.mu.Unlock()
		if !ok || run.ID != sanitizeUpdateIdentifier(request.AdapterRunID) {
			return ACPPromptTurnTerminalResponseDeliveryReport{}, errors.New("adapterRunId does not match active prompt run")
		}
	}
	return NewACPPromptTurnTerminalResponseDelivery().Evaluate(request)
}
