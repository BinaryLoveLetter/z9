package acp

import (
	"errors"
	"strings"
)

type ACPPromptTurnCompletionStateCommitRequest struct {
	ACPPromptTurnTerminalResponseDeliveryRequest
	PromptTurnCompletionStateCommitSwitchEnabled         bool
	PromptTurnCompletionStateCommitPolicyReady           bool
	PromptTurnCompletionStateEnvelopeReady               bool
	PromptTurnSingleTerminalCompletionReady              bool
	PromptTurnCompletionStatePersistenceBarrierReady     bool
	PromptTurnCompletionStateCommitRedactionReady        bool
	PromptTurnCompletionStateCommitPayloadStorageEnabled bool
}

type ACPPromptTurnCompletionStateCommitCheck struct {
	Condition                             string `json:"condition"`
	RequiredState                         string `json:"requiredState"`
	ActualState                           string `json:"actualState"`
	Ready                                 bool   `json:"ready"`
	BlocksPromptTurnCompletionStateCommit bool   `json:"blocksPromptTurnCompletionStateCommit"`
	BlockedReason                         string `json:"blockedReason,omitempty"`
}

type ACPPromptTurnCompletionStateCommitMeta struct {
	PromptTurnCompletionStateCommitMode                              string `json:"promptTurnCompletionStateCommitMode,omitempty"`
	PromptTurnCompletionStateCommitReady                             bool   `json:"promptTurnCompletionStateCommitReady"`
	PromptTurnCompletionStateCommitSkeleton                          bool   `json:"promptTurnCompletionStateCommitSkeleton"`
	PromptTurnCompletionStateCommitAllowed                           bool   `json:"promptTurnCompletionStateCommitAllowed"`
	PromptTurnCompletionStateCommitMethodCallable                    bool   `json:"promptTurnCompletionStateCommitMethodCallable"`
	PromptTurnCompletionStateCommitEvaluatesTerminalResponseDelivery bool   `json:"promptTurnCompletionStateCommitEvaluatesTerminalResponseDelivery"`
	PromptTurnCompletionStateCommitTerminalResponseDeliveryReady     bool   `json:"promptTurnCompletionStateCommitTerminalResponseDeliveryReady"`
	PromptTurnCompletionStateCommitSwitchEnabled                     bool   `json:"promptTurnCompletionStateCommitSwitchEnabled"`
	PromptTurnCompletionStateCommitKillSwitchDisengaged              bool   `json:"promptTurnCompletionStateCommitKillSwitchDisengaged"`
	PromptTurnCompletionStateCommitPolicyReady                       bool   `json:"promptTurnCompletionStateCommitPolicyReady"`
	PromptTurnCompletionStateEnvelopeReady                           bool   `json:"promptTurnCompletionStateEnvelopeReady"`
	PromptTurnSingleTerminalCompletionReady                          bool   `json:"promptTurnSingleTerminalCompletionReady"`
	PromptTurnCompletionStatePersistenceBarrierReady                 bool   `json:"promptTurnCompletionStatePersistenceBarrierReady"`
	PromptTurnCompletionStateCommitRedactionReady                    bool   `json:"promptTurnCompletionStateCommitRedactionReady"`
	PromptTurnCompletionStateCommitRemoteEndpointClosed              bool   `json:"promptTurnCompletionStateCommitRemoteEndpointClosed"`
	PromptTurnCompletionStateCommitNoStorePolicyReady                bool   `json:"promptTurnCompletionStateCommitNoStorePolicyReady"`
	PromptTurnCompletionStateCommitBlockedReasonCount                int    `json:"promptTurnCompletionStateCommitBlockedReasonCount"`
	PromptTurnCompletionStateCommitCheckCount                        int    `json:"promptTurnCompletionStateCommitCheckCount"`
	PromptTurnCompletionStateCommitSummaryCount                      int    `json:"promptTurnCompletionStateCommitSummaryCount"`
	PromptTurnCompletionStateCommitCallsAdapter                      bool   `json:"promptTurnCompletionStateCommitCallsAdapter"`
	PromptTurnCompletionStateCommitConsumesAdapterResult             bool   `json:"promptTurnCompletionStateCommitConsumesAdapterResult"`
	PromptTurnCompletionStateCommitStartsRunner                      bool   `json:"promptTurnCompletionStateCommitStartsRunner"`
	PromptTurnCompletionStateCommitPassesControl                     bool   `json:"promptTurnCompletionStateCommitPassesControl"`
	PromptTurnCompletionStateCommitCallsModelRunner                  bool   `json:"promptTurnCompletionStateCommitCallsModelRunner"`
	PromptTurnCompletionStateCommitCallsToolRunner                   bool   `json:"promptTurnCompletionStateCommitCallsToolRunner"`
	PromptTurnCompletionStateCommitStartsModelRunner                 bool   `json:"promptTurnCompletionStateCommitStartsModelRunner"`
	PromptTurnCompletionStateCommitStartsToolRunner                  bool   `json:"promptTurnCompletionStateCommitStartsToolRunner"`
	PromptTurnCompletionStateCommitFlushesPendingResponse            bool   `json:"promptTurnCompletionStateCommitFlushesPendingResponse"`
	PromptTurnCompletionStateCommitCompletesPrompt                   bool   `json:"promptTurnCompletionStateCommitCompletesPrompt"`
	PromptTurnCompletionStateCommitDispatchesClientResponse          bool   `json:"promptTurnCompletionStateCommitDispatchesClientResponse"`
	EmitsPromptTurnCompletionStateCommitContent                      bool   `json:"emitsPromptTurnCompletionStateCommitContent"`
	StoresPromptTurnCompletionStateCommitPayload                     bool   `json:"storesPromptTurnCompletionStateCommitPayload"`
}

type ACPPromptTurnCompletionStateCommitReport struct {
	Mode                                       string                                    `json:"mode"`
	SessionID                                  string                                    `json:"sessionId,omitempty"`
	AdapterRunID                               string                                    `json:"adapterRunId,omitempty"`
	Source                                     string                                    `json:"source"`
	StopReason                                 string                                    `json:"stopReason"`
	Readiness                                  string                                    `json:"readiness"`
	Ready                                      bool                                      `json:"ready"`
	SafeSummary                                string                                    `json:"safeSummary"`
	BlockedReasons                             []string                                  `json:"blockedReasons"`
	PromptTurnCompletionStateCommitChecks      []ACPPromptTurnCompletionStateCommitCheck `json:"promptTurnCompletionStateCommitChecks"`
	TerminalResponseDeliveryReadiness          string                                    `json:"terminalResponseDeliveryReadiness"`
	TerminalResponseDeliveryBlockedReasonCount int                                       `json:"terminalResponseDeliveryBlockedReasonCount"`
	TerminalResponseDeliveryCheckCount         int                                       `json:"terminalResponseDeliveryCheckCount"`
	KillSwitchState                            string                                    `json:"killSwitchState"`
	KillSwitchEngaged                          bool                                      `json:"killSwitchEngaged"`
	RemoteEndpointClosed                       bool                                      `json:"remoteEndpointClosed"`
	MaxTurnRequests                            int                                       `json:"maxTurnRequests"`
	ToolCallBudget                             int                                       `json:"toolCallBudget"`
	EventCount                                 int                                       `json:"eventCount"`
	PendingUpdateCount                         int                                       `json:"pendingUpdateCount"`
	PendingPermissionRequestCount              int                                       `json:"pendingPermissionRequestCount"`
	ACPPromptTurnCompletionStateCommitMeta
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
	StoresPromptTurnTerminalResponseDeliveryPayload         bool `json:"storesPromptTurnTerminalResponseDeliveryPayload"`
	StoresToolOutput                                        bool `json:"storesToolOutput"`
	StoresRawInput                                          bool `json:"storesRawInput"`
	StoresRawOutput                                         bool `json:"storesRawOutput"`
	StoresUsageCost                                         bool `json:"storesUsageCost"`
	StoresDiffContent                                       bool `json:"storesDiffContent"`
	StoresFileContent                                       bool `json:"storesFileContent"`
	StoresStdoutStderr                                      bool `json:"storesStdoutStderr"`
}

type ACPPromptTurnCompletionStateCommit struct{}

func NewACPPromptTurnCompletionStateCommit() ACPPromptTurnCompletionStateCommit {
	return ACPPromptTurnCompletionStateCommit{}
}

func (g ACPPromptTurnCompletionStateCommit) Evaluate(request ACPPromptTurnCompletionStateCommitRequest) (ACPPromptTurnCompletionStateCommitReport, error) {
	parent, err := NewACPPromptTurnTerminalResponseDelivery().Evaluate(acpRequestAs[ACPPromptTurnTerminalResponseDeliveryRequest](request))
	if err != nil {
		return ACPPromptTurnCompletionStateCommitReport{}, err
	}
	parentInfo := acpParentInfoFromReport(parent, "PromptTurnTerminalResponseDelivery")
	extraStrings, extraInts := acpParentExtras("TerminalResponseDeliveryReadiness", "TerminalResponseDeliveryBlockedReasonCount", "TerminalResponseDeliveryCheckCount", parentInfo)
	var report ACPPromptTurnCompletionStateCommitReport
	spec := acpGateReportSpec{
		mode:             "non_executing_prompt_turn_completion_state_commit",
		fieldPrefix:      "PromptTurnCompletionStateCommit",
		reasonPrefix:     "prompt_turn_completion_state_commit",
		phrase:           "prompt turn completion state commit",
		blockedReadiness: "prompt_turn_completion_state_commit_blocked",
		readyReadiness:   "prompt_turn_completion_state_commit_ready",
		checkSliceField:  "PromptTurnCompletionStateCommitChecks",
		checkCount:       42,
		conditions: []acpGateCondition{
			acpCondition("prompt_turn_terminal_response_delivery", "ready", "ready", "not_ready", parentInfo.ready, "prompt_turn_completion_state_commit_terminal_response_delivery_not_ready", "PromptTurnCompletionStateCommitTerminalResponseDeliveryReady"),
			acpSwitchCondition(request, "prompt_turn_completion_state_commit_switch", "PromptTurnCompletionStateCommitSwitchEnabled", "prompt_turn_completion_state_commit_switch_disabled"),
			acpReadyCondition(request, "prompt_turn_completion_state_commit_policy", "PromptTurnCompletionStateCommitPolicyReady", "prompt_turn_completion_state_commit_policy_not_ready"),
			acpReadyCondition(request, "prompt_turn_completion_state_envelope", "PromptTurnCompletionStateEnvelopeReady", "prompt_turn_completion_state_commit_envelope_not_ready"),
			acpReadyCondition(request, "prompt_turn_single_terminal_completion", "PromptTurnSingleTerminalCompletionReady", "prompt_turn_completion_state_commit_single_terminal_completion_not_ready"),
			acpReadyCondition(request, "prompt_turn_completion_state_persistence_barrier", "PromptTurnCompletionStatePersistenceBarrierReady", "prompt_turn_completion_state_commit_persistence_barrier_not_ready"),
			acpReadyCondition(request, "prompt_turn_completion_state_commit_redaction", "PromptTurnCompletionStateCommitRedactionReady", "prompt_turn_completion_state_commit_redaction_not_ready"),
		},
		dangers: []acpGateDanger{
			acpDanger(request, "ModelRunnerStartEnabled", "prompt_turn_completion_state_commit"),
			acpDanger(request, "ToolRunnerStartEnabled", "prompt_turn_completion_state_commit"),
			acpPayloadStorageDanger("PromptTurnCompletionStateCommitPayloadStorageEnabled", "prompt_turn_completion_state_commit"),
		},
		extraStrings: extraStrings,
		extraInts:    extraInts,
	}
	if err := buildACPNonExecutingGateReport(&report, request, spec); err != nil {
		return ACPPromptTurnCompletionStateCommitReport{}, err
	}
	return report, nil
}

func (s *Server) NewPromptTurnCompletionStateCommitReport(request ACPPromptTurnCompletionStateCommitRequest) (ACPPromptTurnCompletionStateCommitReport, error) {
	sessionID := strings.TrimSpace(request.SessionID)
	if sessionID != "" && !s.hasSession(sessionID) {
		return ACPPromptTurnCompletionStateCommitReport{}, errors.New("sessionId is unknown")
	}
	if sessionID != "" && strings.TrimSpace(request.AdapterRunID) != "" {
		s.mu.Lock()
		run, ok := s.activeRuns[sessionID]
		s.mu.Unlock()
		if !ok || run.ID != sanitizeUpdateIdentifier(request.AdapterRunID) {
			return ACPPromptTurnCompletionStateCommitReport{}, errors.New("adapterRunId does not match active prompt run")
		}
	}
	return NewACPPromptTurnCompletionStateCommit().Evaluate(request)
}
