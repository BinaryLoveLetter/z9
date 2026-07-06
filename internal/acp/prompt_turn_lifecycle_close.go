package acp

import (
	"errors"
	"strings"
)

type ACPPromptTurnLifecycleCloseRequest struct {
	ACPPromptTurnCompletionStateCommitRequest
	PromptTurnLifecycleCloseSwitchEnabled         bool
	PromptTurnLifecycleClosePolicyReady           bool
	PromptTurnLifecycleCloseEnvelopeReady         bool
	PromptTurnRunRegistryCloseReady               bool
	PromptTurnLifecycleCloseAuditReady            bool
	PromptTurnLifecycleCloseRedactionReady        bool
	PromptTurnLifecycleClosePayloadStorageEnabled bool
}

type ACPPromptTurnLifecycleCloseCheck struct {
	Condition                      string `json:"condition"`
	RequiredState                  string `json:"requiredState"`
	ActualState                    string `json:"actualState"`
	Ready                          bool   `json:"ready"`
	BlocksPromptTurnLifecycleClose bool   `json:"blocksPromptTurnLifecycleClose"`
	BlockedReason                  string `json:"blockedReason,omitempty"`
}

type ACPPromptTurnLifecycleCloseMeta struct {
	PromptTurnLifecycleCloseMode                           string `json:"promptTurnLifecycleCloseMode,omitempty"`
	PromptTurnLifecycleCloseReady                          bool   `json:"promptTurnLifecycleCloseReady"`
	PromptTurnLifecycleCloseSkeleton                       bool   `json:"promptTurnLifecycleCloseSkeleton"`
	PromptTurnLifecycleCloseAllowed                        bool   `json:"promptTurnLifecycleCloseAllowed"`
	PromptTurnLifecycleCloseMethodCallable                 bool   `json:"promptTurnLifecycleCloseMethodCallable"`
	PromptTurnLifecycleCloseEvaluatesCompletionStateCommit bool   `json:"promptTurnLifecycleCloseEvaluatesCompletionStateCommit"`
	PromptTurnLifecycleCloseCompletionStateCommitReady     bool   `json:"promptTurnLifecycleCloseCompletionStateCommitReady"`
	PromptTurnLifecycleCloseSwitchEnabled                  bool   `json:"promptTurnLifecycleCloseSwitchEnabled"`
	PromptTurnLifecycleCloseKillSwitchDisengaged           bool   `json:"promptTurnLifecycleCloseKillSwitchDisengaged"`
	PromptTurnLifecycleClosePolicyReady                    bool   `json:"promptTurnLifecycleClosePolicyReady"`
	PromptTurnLifecycleCloseEnvelopeReady                  bool   `json:"promptTurnLifecycleCloseEnvelopeReady"`
	PromptTurnRunRegistryCloseReady                        bool   `json:"promptTurnRunRegistryCloseReady"`
	PromptTurnLifecycleCloseAuditReady                     bool   `json:"promptTurnLifecycleCloseAuditReady"`
	PromptTurnLifecycleCloseRedactionReady                 bool   `json:"promptTurnLifecycleCloseRedactionReady"`
	PromptTurnLifecycleCloseRemoteEndpointClosed           bool   `json:"promptTurnLifecycleCloseRemoteEndpointClosed"`
	PromptTurnLifecycleCloseNoStorePolicyReady             bool   `json:"promptTurnLifecycleCloseNoStorePolicyReady"`
	PromptTurnLifecycleCloseBlockedReasonCount             int    `json:"promptTurnLifecycleCloseBlockedReasonCount"`
	PromptTurnLifecycleCloseCheckCount                     int    `json:"promptTurnLifecycleCloseCheckCount"`
	PromptTurnLifecycleCloseSummaryCount                   int    `json:"promptTurnLifecycleCloseSummaryCount"`
	PromptTurnLifecycleCloseCallsAdapter                   bool   `json:"promptTurnLifecycleCloseCallsAdapter"`
	PromptTurnLifecycleCloseConsumesAdapterResult          bool   `json:"promptTurnLifecycleCloseConsumesAdapterResult"`
	PromptTurnLifecycleCloseStartsRunner                   bool   `json:"promptTurnLifecycleCloseStartsRunner"`
	PromptTurnLifecycleClosePassesControl                  bool   `json:"promptTurnLifecycleClosePassesControl"`
	PromptTurnLifecycleCloseCallsModelRunner               bool   `json:"promptTurnLifecycleCloseCallsModelRunner"`
	PromptTurnLifecycleCloseCallsToolRunner                bool   `json:"promptTurnLifecycleCloseCallsToolRunner"`
	PromptTurnLifecycleCloseStartsModelRunner              bool   `json:"promptTurnLifecycleCloseStartsModelRunner"`
	PromptTurnLifecycleCloseStartsToolRunner               bool   `json:"promptTurnLifecycleCloseStartsToolRunner"`
	PromptTurnLifecycleCloseFlushesPendingResponse         bool   `json:"promptTurnLifecycleCloseFlushesPendingResponse"`
	PromptTurnLifecycleCloseCompletesPrompt                bool   `json:"promptTurnLifecycleCloseCompletesPrompt"`
	PromptTurnLifecycleCloseDispatchesClientResponse       bool   `json:"promptTurnLifecycleCloseDispatchesClientResponse"`
	PromptTurnLifecycleCloseClosesRunRegistry              bool   `json:"promptTurnLifecycleCloseClosesRunRegistry"`
	EmitsPromptTurnLifecycleCloseContent                   bool   `json:"emitsPromptTurnLifecycleCloseContent"`
	StoresPromptTurnLifecycleClosePayload                  bool   `json:"storesPromptTurnLifecycleClosePayload"`
}

type ACPPromptTurnLifecycleCloseReport struct {
	Mode                                    string                             `json:"mode"`
	SessionID                               string                             `json:"sessionId,omitempty"`
	AdapterRunID                            string                             `json:"adapterRunId,omitempty"`
	Source                                  string                             `json:"source"`
	StopReason                              string                             `json:"stopReason"`
	Readiness                               string                             `json:"readiness"`
	Ready                                   bool                               `json:"ready"`
	SafeSummary                             string                             `json:"safeSummary"`
	BlockedReasons                          []string                           `json:"blockedReasons"`
	PromptTurnLifecycleCloseChecks          []ACPPromptTurnLifecycleCloseCheck `json:"promptTurnLifecycleCloseChecks"`
	CompletionStateCommitReadiness          string                             `json:"completionStateCommitReadiness"`
	CompletionStateCommitBlockedReasonCount int                                `json:"completionStateCommitBlockedReasonCount"`
	CompletionStateCommitCheckCount         int                                `json:"completionStateCommitCheckCount"`
	KillSwitchState                         string                             `json:"killSwitchState"`
	KillSwitchEngaged                       bool                               `json:"killSwitchEngaged"`
	RemoteEndpointClosed                    bool                               `json:"remoteEndpointClosed"`
	MaxTurnRequests                         int                                `json:"maxTurnRequests"`
	ToolCallBudget                          int                                `json:"toolCallBudget"`
	EventCount                              int                                `json:"eventCount"`
	PendingUpdateCount                      int                                `json:"pendingUpdateCount"`
	PendingPermissionRequestCount           int                                `json:"pendingPermissionRequestCount"`
	ACPPromptTurnLifecycleCloseMeta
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
	StoresPromptTurnCompletionStateCommitPayload            bool `json:"storesPromptTurnCompletionStateCommitPayload"`
	StoresToolOutput                                        bool `json:"storesToolOutput"`
	StoresRawInput                                          bool `json:"storesRawInput"`
	StoresRawOutput                                         bool `json:"storesRawOutput"`
	StoresUsageCost                                         bool `json:"storesUsageCost"`
	StoresDiffContent                                       bool `json:"storesDiffContent"`
	StoresFileContent                                       bool `json:"storesFileContent"`
	StoresStdoutStderr                                      bool `json:"storesStdoutStderr"`
}

type ACPPromptTurnLifecycleClose struct{}

func NewACPPromptTurnLifecycleClose() ACPPromptTurnLifecycleClose {
	return ACPPromptTurnLifecycleClose{}
}

func (g ACPPromptTurnLifecycleClose) Evaluate(request ACPPromptTurnLifecycleCloseRequest) (ACPPromptTurnLifecycleCloseReport, error) {
	parent, err := NewACPPromptTurnCompletionStateCommit().Evaluate(acpRequestAs[ACPPromptTurnCompletionStateCommitRequest](request))
	if err != nil {
		return ACPPromptTurnLifecycleCloseReport{}, err
	}
	parentInfo := acpParentInfoFromReport(parent, "PromptTurnCompletionStateCommit")
	extraStrings, extraInts := acpParentExtras("CompletionStateCommitReadiness", "CompletionStateCommitBlockedReasonCount", "CompletionStateCommitCheckCount", parentInfo)
	var report ACPPromptTurnLifecycleCloseReport
	spec := acpGateReportSpec{
		mode:             "non_executing_prompt_turn_lifecycle_close",
		fieldPrefix:      "PromptTurnLifecycleClose",
		reasonPrefix:     "prompt_turn_lifecycle_close",
		phrase:           "prompt turn lifecycle close",
		blockedReadiness: "prompt_turn_lifecycle_close_blocked",
		readyReadiness:   "prompt_turn_lifecycle_close_ready",
		checkSliceField:  "PromptTurnLifecycleCloseChecks",
		checkCount:       43,
		conditions: []acpGateCondition{
			acpCondition("prompt_turn_completion_state_commit", "ready", "ready", "not_ready", parentInfo.ready, "prompt_turn_lifecycle_close_completion_state_commit_not_ready", "PromptTurnLifecycleCloseCompletionStateCommitReady"),
			acpSwitchCondition(request, "prompt_turn_lifecycle_close_switch", "PromptTurnLifecycleCloseSwitchEnabled", "prompt_turn_lifecycle_close_switch_disabled"),
			acpReadyCondition(request, "prompt_turn_lifecycle_close_policy", "PromptTurnLifecycleClosePolicyReady", "prompt_turn_lifecycle_close_policy_not_ready"),
			acpReadyCondition(request, "prompt_turn_lifecycle_close_envelope", "PromptTurnLifecycleCloseEnvelopeReady", "prompt_turn_lifecycle_close_envelope_not_ready"),
			acpReadyCondition(request, "prompt_turn_run_registry_close", "PromptTurnRunRegistryCloseReady", "prompt_turn_lifecycle_close_run_registry_close_not_ready"),
			acpReadyCondition(request, "prompt_turn_lifecycle_close_audit", "PromptTurnLifecycleCloseAuditReady", "prompt_turn_lifecycle_close_audit_not_ready"),
			acpReadyCondition(request, "prompt_turn_lifecycle_close_redaction", "PromptTurnLifecycleCloseRedactionReady", "prompt_turn_lifecycle_close_redaction_not_ready"),
		},
		dangers: []acpGateDanger{
			acpDanger(request, "ModelRunnerStartEnabled", "prompt_turn_lifecycle_close"),
			acpDanger(request, "ToolRunnerStartEnabled", "prompt_turn_lifecycle_close"),
			acpPayloadStorageDanger("PromptTurnLifecycleClosePayloadStorageEnabled", "prompt_turn_lifecycle_close"),
		},
		extraStrings: extraStrings,
		extraInts:    extraInts,
	}
	if err := buildACPNonExecutingGateReport(&report, request, spec); err != nil {
		return ACPPromptTurnLifecycleCloseReport{}, err
	}
	return report, nil
}

func (s *Server) NewPromptTurnLifecycleCloseReport(request ACPPromptTurnLifecycleCloseRequest) (ACPPromptTurnLifecycleCloseReport, error) {
	sessionID := strings.TrimSpace(request.SessionID)
	if sessionID != "" && !s.hasSession(sessionID) {
		return ACPPromptTurnLifecycleCloseReport{}, errors.New("sessionId is unknown")
	}
	if sessionID != "" && strings.TrimSpace(request.AdapterRunID) != "" {
		s.mu.Lock()
		run, ok := s.activeRuns[sessionID]
		s.mu.Unlock()
		if !ok || run.ID != sanitizeUpdateIdentifier(request.AdapterRunID) {
			return ACPPromptTurnLifecycleCloseReport{}, errors.New("adapterRunId does not match active prompt run")
		}
	}
	return NewACPPromptTurnLifecycleClose().Evaluate(request)
}
