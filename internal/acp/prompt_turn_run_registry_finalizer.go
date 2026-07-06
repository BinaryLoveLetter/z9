package acp

import (
	"errors"
	"strings"
)

type ACPPromptTurnRunRegistryFinalizerRequest struct {
	ACPPromptTurnLifecycleCloseRequest
	PromptTurnRunRegistryFinalizerSwitchEnabled           bool
	PromptTurnRunRegistryFinalizerPolicyReady             bool
	PromptTurnRunRegistryFinalizerEnvelopeReady           bool
	PromptTurnRunRegistryFinalizerSingleCloseBarrierReady bool
	PromptTurnRunRegistryFinalizerAuditReady              bool
	PromptTurnRunRegistryFinalizerRedactionReady          bool
	PromptTurnRunRegistryFinalizerPayloadStorageEnabled   bool
}

type ACPPromptTurnRunRegistryFinalizerCheck struct {
	Condition                            string `json:"condition"`
	RequiredState                        string `json:"requiredState"`
	ActualState                          string `json:"actualState"`
	Ready                                bool   `json:"ready"`
	BlocksPromptTurnRunRegistryFinalizer bool   `json:"blocksPromptTurnRunRegistryFinalizer"`
	BlockedReason                        string `json:"blockedReason,omitempty"`
}

type ACPPromptTurnRunRegistryFinalizerMeta struct {
	PromptTurnRunRegistryFinalizerMode                     string `json:"promptTurnRunRegistryFinalizerMode,omitempty"`
	PromptTurnRunRegistryFinalizerReady                    bool   `json:"promptTurnRunRegistryFinalizerReady"`
	PromptTurnRunRegistryFinalizerSkeleton                 bool   `json:"promptTurnRunRegistryFinalizerSkeleton"`
	PromptTurnRunRegistryFinalizerAllowed                  bool   `json:"promptTurnRunRegistryFinalizerAllowed"`
	PromptTurnRunRegistryFinalizerMethodCallable           bool   `json:"promptTurnRunRegistryFinalizerMethodCallable"`
	PromptTurnRunRegistryFinalizerEvaluatesLifecycleClose  bool   `json:"promptTurnRunRegistryFinalizerEvaluatesLifecycleClose"`
	PromptTurnRunRegistryFinalizerLifecycleCloseReady      bool   `json:"promptTurnRunRegistryFinalizerLifecycleCloseReady"`
	PromptTurnRunRegistryFinalizerSwitchEnabled            bool   `json:"promptTurnRunRegistryFinalizerSwitchEnabled"`
	PromptTurnRunRegistryFinalizerKillSwitchDisengaged     bool   `json:"promptTurnRunRegistryFinalizerKillSwitchDisengaged"`
	PromptTurnRunRegistryFinalizerPolicyReady              bool   `json:"promptTurnRunRegistryFinalizerPolicyReady"`
	PromptTurnRunRegistryFinalizerEnvelopeReady            bool   `json:"promptTurnRunRegistryFinalizerEnvelopeReady"`
	PromptTurnRunRegistryFinalizerSingleCloseBarrierReady  bool   `json:"promptTurnRunRegistryFinalizerSingleCloseBarrierReady"`
	PromptTurnRunRegistryFinalizerAuditReady               bool   `json:"promptTurnRunRegistryFinalizerAuditReady"`
	PromptTurnRunRegistryFinalizerRedactionReady           bool   `json:"promptTurnRunRegistryFinalizerRedactionReady"`
	PromptTurnRunRegistryFinalizerRemoteEndpointClosed     bool   `json:"promptTurnRunRegistryFinalizerRemoteEndpointClosed"`
	PromptTurnRunRegistryFinalizerNoStorePolicyReady       bool   `json:"promptTurnRunRegistryFinalizerNoStorePolicyReady"`
	PromptTurnRunRegistryFinalizerBlockedReasonCount       int    `json:"promptTurnRunRegistryFinalizerBlockedReasonCount"`
	PromptTurnRunRegistryFinalizerCheckCount               int    `json:"promptTurnRunRegistryFinalizerCheckCount"`
	PromptTurnRunRegistryFinalizerSummaryCount             int    `json:"promptTurnRunRegistryFinalizerSummaryCount"`
	PromptTurnRunRegistryFinalizerCallsAdapter             bool   `json:"promptTurnRunRegistryFinalizerCallsAdapter"`
	PromptTurnRunRegistryFinalizerConsumesAdapterResult    bool   `json:"promptTurnRunRegistryFinalizerConsumesAdapterResult"`
	PromptTurnRunRegistryFinalizerStartsRunner             bool   `json:"promptTurnRunRegistryFinalizerStartsRunner"`
	PromptTurnRunRegistryFinalizerPassesControl            bool   `json:"promptTurnRunRegistryFinalizerPassesControl"`
	PromptTurnRunRegistryFinalizerCallsModelRunner         bool   `json:"promptTurnRunRegistryFinalizerCallsModelRunner"`
	PromptTurnRunRegistryFinalizerCallsToolRunner          bool   `json:"promptTurnRunRegistryFinalizerCallsToolRunner"`
	PromptTurnRunRegistryFinalizerStartsModelRunner        bool   `json:"promptTurnRunRegistryFinalizerStartsModelRunner"`
	PromptTurnRunRegistryFinalizerStartsToolRunner         bool   `json:"promptTurnRunRegistryFinalizerStartsToolRunner"`
	PromptTurnRunRegistryFinalizerFlushesPendingResponse   bool   `json:"promptTurnRunRegistryFinalizerFlushesPendingResponse"`
	PromptTurnRunRegistryFinalizerCompletesPrompt          bool   `json:"promptTurnRunRegistryFinalizerCompletesPrompt"`
	PromptTurnRunRegistryFinalizerDispatchesClientResponse bool   `json:"promptTurnRunRegistryFinalizerDispatchesClientResponse"`
	PromptTurnRunRegistryFinalizerClosesRunRegistry        bool   `json:"promptTurnRunRegistryFinalizerClosesRunRegistry"`
	EmitsPromptTurnRunRegistryFinalizerContent             bool   `json:"emitsPromptTurnRunRegistryFinalizerContent"`
	StoresPromptTurnRunRegistryFinalizerPayload            bool   `json:"storesPromptTurnRunRegistryFinalizerPayload"`
}

type ACPPromptTurnRunRegistryFinalizerReport struct {
	Mode                                 string                                   `json:"mode"`
	SessionID                            string                                   `json:"sessionId,omitempty"`
	AdapterRunID                         string                                   `json:"adapterRunId,omitempty"`
	Source                               string                                   `json:"source"`
	StopReason                           string                                   `json:"stopReason"`
	Readiness                            string                                   `json:"readiness"`
	Ready                                bool                                     `json:"ready"`
	SafeSummary                          string                                   `json:"safeSummary"`
	BlockedReasons                       []string                                 `json:"blockedReasons"`
	PromptTurnRunRegistryFinalizerChecks []ACPPromptTurnRunRegistryFinalizerCheck `json:"promptTurnRunRegistryFinalizerChecks"`
	LifecycleCloseReadiness              string                                   `json:"lifecycleCloseReadiness"`
	LifecycleCloseBlockedReasonCount     int                                      `json:"lifecycleCloseBlockedReasonCount"`
	LifecycleCloseCheckCount             int                                      `json:"lifecycleCloseCheckCount"`
	KillSwitchState                      string                                   `json:"killSwitchState"`
	KillSwitchEngaged                    bool                                     `json:"killSwitchEngaged"`
	RemoteEndpointClosed                 bool                                     `json:"remoteEndpointClosed"`
	MaxTurnRequests                      int                                      `json:"maxTurnRequests"`
	ToolCallBudget                       int                                      `json:"toolCallBudget"`
	EventCount                           int                                      `json:"eventCount"`
	PendingUpdateCount                   int                                      `json:"pendingUpdateCount"`
	PendingPermissionRequestCount        int                                      `json:"pendingPermissionRequestCount"`
	ACPPromptTurnRunRegistryFinalizerMeta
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
	StoresPromptTurnLifecycleClosePayload                   bool `json:"storesPromptTurnLifecycleClosePayload"`
	StoresToolOutput                                        bool `json:"storesToolOutput"`
	StoresRawInput                                          bool `json:"storesRawInput"`
	StoresRawOutput                                         bool `json:"storesRawOutput"`
	StoresUsageCost                                         bool `json:"storesUsageCost"`
	StoresDiffContent                                       bool `json:"storesDiffContent"`
	StoresFileContent                                       bool `json:"storesFileContent"`
	StoresStdoutStderr                                      bool `json:"storesStdoutStderr"`
}

type ACPPromptTurnRunRegistryFinalizer struct{}

func NewACPPromptTurnRunRegistryFinalizer() ACPPromptTurnRunRegistryFinalizer {
	return ACPPromptTurnRunRegistryFinalizer{}
}

func (g ACPPromptTurnRunRegistryFinalizer) Evaluate(request ACPPromptTurnRunRegistryFinalizerRequest) (ACPPromptTurnRunRegistryFinalizerReport, error) {
	parent, err := NewACPPromptTurnLifecycleClose().Evaluate(acpRequestAs[ACPPromptTurnLifecycleCloseRequest](request))
	if err != nil {
		return ACPPromptTurnRunRegistryFinalizerReport{}, err
	}
	parentInfo := acpParentInfoFromReport(parent, "PromptTurnLifecycleClose")
	extraStrings, extraInts := acpParentExtras("LifecycleCloseReadiness", "LifecycleCloseBlockedReasonCount", "LifecycleCloseCheckCount", parentInfo)
	var report ACPPromptTurnRunRegistryFinalizerReport
	spec := acpGateReportSpec{
		mode:             "non_executing_prompt_turn_run_registry_finalizer",
		fieldPrefix:      "PromptTurnRunRegistryFinalizer",
		reasonPrefix:     "prompt_turn_run_registry_finalizer",
		phrase:           "prompt turn run registry finalizer",
		blockedReadiness: "prompt_turn_run_registry_finalizer_blocked",
		readyReadiness:   "prompt_turn_run_registry_finalizer_ready",
		checkSliceField:  "PromptTurnRunRegistryFinalizerChecks",
		checkCount:       44,
		conditions: acpStandardGateConditions(request, parentInfo,
			"prompt_turn_lifecycle_close", "prompt_turn_run_registry_finalizer_lifecycle_close_not_ready", "PromptTurnRunRegistryFinalizerLifecycleCloseReady",
			"prompt_turn_run_registry_finalizer_switch", "PromptTurnRunRegistryFinalizerSwitchEnabled", "prompt_turn_run_registry_finalizer_switch_disabled",
			acpReadyFieldSpec{"prompt_turn_run_registry_finalizer_policy", "PromptTurnRunRegistryFinalizerPolicyReady", "prompt_turn_run_registry_finalizer_policy_not_ready", nil},
			acpReadyFieldSpec{"prompt_turn_run_registry_finalizer_envelope", "PromptTurnRunRegistryFinalizerEnvelopeReady", "prompt_turn_run_registry_finalizer_envelope_not_ready", nil},
			acpReadyFieldSpec{"prompt_turn_run_registry_finalizer_single_close_barrier", "PromptTurnRunRegistryFinalizerSingleCloseBarrierReady", "prompt_turn_run_registry_finalizer_single_close_barrier_not_ready", nil},
			acpReadyFieldSpec{"prompt_turn_run_registry_finalizer_audit", "PromptTurnRunRegistryFinalizerAuditReady", "prompt_turn_run_registry_finalizer_audit_not_ready", nil},
			acpReadyFieldSpec{"prompt_turn_run_registry_finalizer_redaction", "PromptTurnRunRegistryFinalizerRedactionReady", "prompt_turn_run_registry_finalizer_redaction_not_ready", nil},
		),
		dangers: []acpGateDanger{
			acpDanger(request, "ModelRunnerStartEnabled", "prompt_turn_run_registry_finalizer"),
			acpDanger(request, "ToolRunnerStartEnabled", "prompt_turn_run_registry_finalizer"),
			acpPayloadStorageDanger("PromptTurnRunRegistryFinalizerPayloadStorageEnabled", "prompt_turn_run_registry_finalizer"),
		},
		extraStrings: extraStrings,
		extraInts:    extraInts,
	}
	if err := buildACPNonExecutingGateReport(&report, request, spec); err != nil {
		return ACPPromptTurnRunRegistryFinalizerReport{}, err
	}
	return report, nil
}

func (s *Server) NewPromptTurnRunRegistryFinalizerReport(request ACPPromptTurnRunRegistryFinalizerRequest) (ACPPromptTurnRunRegistryFinalizerReport, error) {
	sessionID := strings.TrimSpace(request.SessionID)
	if sessionID != "" && !s.hasSession(sessionID) {
		return ACPPromptTurnRunRegistryFinalizerReport{}, errors.New("sessionId is unknown")
	}
	if sessionID != "" && strings.TrimSpace(request.AdapterRunID) != "" {
		s.mu.Lock()
		run, ok := s.activeRuns[sessionID]
		s.mu.Unlock()
		if !ok || run.ID != sanitizeUpdateIdentifier(request.AdapterRunID) {
			return ACPPromptTurnRunRegistryFinalizerReport{}, errors.New("adapterRunId does not match active prompt run")
		}
	}
	return NewACPPromptTurnRunRegistryFinalizer().Evaluate(request)
}
