package acp

import (
	"errors"
	"strings"
)

type ACPPromptTurnRunRegistryCloseCommitRequest struct {
	ACPPromptTurnRunRegistryFinalizerRequest
	PromptTurnRunRegistryCloseCommitSwitchEnabled         bool
	PromptTurnRunRegistryCloseCommitPolicyReady           bool
	PromptTurnRunRegistryCloseCommitEnvelopeReady         bool
	PromptTurnRunRegistrySingleCloseCommitReady           bool
	PromptTurnRunRegistryCloseCommitAuditReady            bool
	PromptTurnRunRegistryCloseCommitRedactionReady        bool
	PromptTurnRunRegistryCloseCommitPayloadStorageEnabled bool
}

type ACPPromptTurnRunRegistryCloseCommitCheck struct {
	Condition                              string `json:"condition"`
	RequiredState                          string `json:"requiredState"`
	ActualState                            string `json:"actualState"`
	Ready                                  bool   `json:"ready"`
	BlocksPromptTurnRunRegistryCloseCommit bool   `json:"blocksPromptTurnRunRegistryCloseCommit"`
	BlockedReason                          string `json:"blockedReason,omitempty"`
}

type ACPPromptTurnRunRegistryCloseCommitMeta struct {
	PromptTurnRunRegistryCloseCommitMode                          string `json:"promptTurnRunRegistryCloseCommitMode,omitempty"`
	PromptTurnRunRegistryCloseCommitReady                         bool   `json:"promptTurnRunRegistryCloseCommitReady"`
	PromptTurnRunRegistryCloseCommitSkeleton                      bool   `json:"promptTurnRunRegistryCloseCommitSkeleton"`
	PromptTurnRunRegistryCloseCommitAllowed                       bool   `json:"promptTurnRunRegistryCloseCommitAllowed"`
	PromptTurnRunRegistryCloseCommitMethodCallable                bool   `json:"promptTurnRunRegistryCloseCommitMethodCallable"`
	PromptTurnRunRegistryCloseCommitEvaluatesRunRegistryFinalizer bool   `json:"promptTurnRunRegistryCloseCommitEvaluatesRunRegistryFinalizer"`
	PromptTurnRunRegistryCloseCommitRunRegistryFinalizerReady     bool   `json:"promptTurnRunRegistryCloseCommitRunRegistryFinalizerReady"`
	PromptTurnRunRegistryCloseCommitSwitchEnabled                 bool   `json:"promptTurnRunRegistryCloseCommitSwitchEnabled"`
	PromptTurnRunRegistryCloseCommitKillSwitchDisengaged          bool   `json:"promptTurnRunRegistryCloseCommitKillSwitchDisengaged"`
	PromptTurnRunRegistryCloseCommitPolicyReady                   bool   `json:"promptTurnRunRegistryCloseCommitPolicyReady"`
	PromptTurnRunRegistryCloseCommitEnvelopeReady                 bool   `json:"promptTurnRunRegistryCloseCommitEnvelopeReady"`
	PromptTurnRunRegistrySingleCloseCommitReady                   bool   `json:"promptTurnRunRegistrySingleCloseCommitReady"`
	PromptTurnRunRegistryCloseCommitAuditReady                    bool   `json:"promptTurnRunRegistryCloseCommitAuditReady"`
	PromptTurnRunRegistryCloseCommitRedactionReady                bool   `json:"promptTurnRunRegistryCloseCommitRedactionReady"`
	PromptTurnRunRegistryCloseCommitRemoteEndpointClosed          bool   `json:"promptTurnRunRegistryCloseCommitRemoteEndpointClosed"`
	PromptTurnRunRegistryCloseCommitNoStorePolicyReady            bool   `json:"promptTurnRunRegistryCloseCommitNoStorePolicyReady"`
	PromptTurnRunRegistryCloseCommitBlockedReasonCount            int    `json:"promptTurnRunRegistryCloseCommitBlockedReasonCount"`
	PromptTurnRunRegistryCloseCommitCheckCount                    int    `json:"promptTurnRunRegistryCloseCommitCheckCount"`
	PromptTurnRunRegistryCloseCommitSummaryCount                  int    `json:"promptTurnRunRegistryCloseCommitSummaryCount"`
	PromptTurnRunRegistryCloseCommitCallsAdapter                  bool   `json:"promptTurnRunRegistryCloseCommitCallsAdapter"`
	PromptTurnRunRegistryCloseCommitConsumesAdapterResult         bool   `json:"promptTurnRunRegistryCloseCommitConsumesAdapterResult"`
	PromptTurnRunRegistryCloseCommitStartsRunner                  bool   `json:"promptTurnRunRegistryCloseCommitStartsRunner"`
	PromptTurnRunRegistryCloseCommitPassesControl                 bool   `json:"promptTurnRunRegistryCloseCommitPassesControl"`
	PromptTurnRunRegistryCloseCommitCallsModelRunner              bool   `json:"promptTurnRunRegistryCloseCommitCallsModelRunner"`
	PromptTurnRunRegistryCloseCommitCallsToolRunner               bool   `json:"promptTurnRunRegistryCloseCommitCallsToolRunner"`
	PromptTurnRunRegistryCloseCommitStartsModelRunner             bool   `json:"promptTurnRunRegistryCloseCommitStartsModelRunner"`
	PromptTurnRunRegistryCloseCommitStartsToolRunner              bool   `json:"promptTurnRunRegistryCloseCommitStartsToolRunner"`
	PromptTurnRunRegistryCloseCommitFlushesPendingResponse        bool   `json:"promptTurnRunRegistryCloseCommitFlushesPendingResponse"`
	PromptTurnRunRegistryCloseCommitCompletesPrompt               bool   `json:"promptTurnRunRegistryCloseCommitCompletesPrompt"`
	PromptTurnRunRegistryCloseCommitDispatchesClientResponse      bool   `json:"promptTurnRunRegistryCloseCommitDispatchesClientResponse"`
	PromptTurnRunRegistryCloseCommitClosesRunRegistry             bool   `json:"promptTurnRunRegistryCloseCommitClosesRunRegistry"`
	EmitsPromptTurnRunRegistryCloseCommitContent                  bool   `json:"emitsPromptTurnRunRegistryCloseCommitContent"`
	StoresPromptTurnRunRegistryCloseCommitPayload                 bool   `json:"storesPromptTurnRunRegistryCloseCommitPayload"`
}

type ACPPromptTurnRunRegistryCloseCommitReport struct {
	Mode                                   string                                     `json:"mode"`
	SessionID                              string                                     `json:"sessionId,omitempty"`
	AdapterRunID                           string                                     `json:"adapterRunId,omitempty"`
	Source                                 string                                     `json:"source"`
	StopReason                             string                                     `json:"stopReason"`
	Readiness                              string                                     `json:"readiness"`
	Ready                                  bool                                       `json:"ready"`
	SafeSummary                            string                                     `json:"safeSummary"`
	BlockedReasons                         []string                                   `json:"blockedReasons"`
	PromptTurnRunRegistryCloseCommitChecks []ACPPromptTurnRunRegistryCloseCommitCheck `json:"promptTurnRunRegistryCloseCommitChecks"`
	RunRegistryFinalizerReadiness          string                                     `json:"runRegistryFinalizerReadiness"`
	RunRegistryFinalizerBlockedReasonCount int                                        `json:"runRegistryFinalizerBlockedReasonCount"`
	RunRegistryFinalizerCheckCount         int                                        `json:"runRegistryFinalizerCheckCount"`
	KillSwitchState                        string                                     `json:"killSwitchState"`
	KillSwitchEngaged                      bool                                       `json:"killSwitchEngaged"`
	RemoteEndpointClosed                   bool                                       `json:"remoteEndpointClosed"`
	MaxTurnRequests                        int                                        `json:"maxTurnRequests"`
	ToolCallBudget                         int                                        `json:"toolCallBudget"`
	EventCount                             int                                        `json:"eventCount"`
	PendingUpdateCount                     int                                        `json:"pendingUpdateCount"`
	PendingPermissionRequestCount          int                                        `json:"pendingPermissionRequestCount"`
	ACPPromptTurnRunRegistryCloseCommitMeta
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
	StoresPromptTurnRunRegistryFinalizerPayload             bool `json:"storesPromptTurnRunRegistryFinalizerPayload"`
	StoresToolOutput                                        bool `json:"storesToolOutput"`
	StoresRawInput                                          bool `json:"storesRawInput"`
	StoresRawOutput                                         bool `json:"storesRawOutput"`
	StoresUsageCost                                         bool `json:"storesUsageCost"`
	StoresDiffContent                                       bool `json:"storesDiffContent"`
	StoresFileContent                                       bool `json:"storesFileContent"`
	StoresStdoutStderr                                      bool `json:"storesStdoutStderr"`
}

type ACPPromptTurnRunRegistryCloseCommit struct{}

func NewACPPromptTurnRunRegistryCloseCommit() ACPPromptTurnRunRegistryCloseCommit {
	return ACPPromptTurnRunRegistryCloseCommit{}
}

func (g ACPPromptTurnRunRegistryCloseCommit) Evaluate(request ACPPromptTurnRunRegistryCloseCommitRequest) (ACPPromptTurnRunRegistryCloseCommitReport, error) {
	parent, err := NewACPPromptTurnRunRegistryFinalizer().Evaluate(acpRequestAs[ACPPromptTurnRunRegistryFinalizerRequest](request))
	if err != nil {
		return ACPPromptTurnRunRegistryCloseCommitReport{}, err
	}
	parentInfo := acpParentInfoFromReport(parent, "PromptTurnRunRegistryFinalizer")
	extraStrings, extraInts := acpParentExtras("RunRegistryFinalizerReadiness", "RunRegistryFinalizerBlockedReasonCount", "RunRegistryFinalizerCheckCount", parentInfo)
	var report ACPPromptTurnRunRegistryCloseCommitReport
	spec := acpGateReportSpec{
		mode:             "non_executing_prompt_turn_run_registry_close_commit",
		fieldPrefix:      "PromptTurnRunRegistryCloseCommit",
		reasonPrefix:     "prompt_turn_run_registry_close_commit",
		phrase:           "prompt turn run registry close commit",
		blockedReadiness: "prompt_turn_run_registry_close_commit_blocked",
		readyReadiness:   "prompt_turn_run_registry_close_commit_ready",
		checkSliceField:  "PromptTurnRunRegistryCloseCommitChecks",
		checkCount:       45,
		conditions: acpStandardGateConditions(request, parentInfo,
			"prompt_turn_run_registry_finalizer", "prompt_turn_run_registry_close_commit_finalizer_not_ready", "PromptTurnRunRegistryCloseCommitRunRegistryFinalizerReady",
			"prompt_turn_run_registry_close_commit_switch", "PromptTurnRunRegistryCloseCommitSwitchEnabled", "prompt_turn_run_registry_close_commit_switch_disabled",
			acpReadyFieldSpec{"prompt_turn_run_registry_close_commit_policy", "PromptTurnRunRegistryCloseCommitPolicyReady", "prompt_turn_run_registry_close_commit_policy_not_ready", nil},
			acpReadyFieldSpec{"prompt_turn_run_registry_close_commit_envelope", "PromptTurnRunRegistryCloseCommitEnvelopeReady", "prompt_turn_run_registry_close_commit_envelope_not_ready", nil},
			acpReadyFieldSpec{"prompt_turn_run_registry_single_close_commit", "PromptTurnRunRegistrySingleCloseCommitReady", "prompt_turn_run_registry_close_commit_single_close_commit_not_ready", nil},
			acpReadyFieldSpec{"prompt_turn_run_registry_close_commit_audit", "PromptTurnRunRegistryCloseCommitAuditReady", "prompt_turn_run_registry_close_commit_audit_not_ready", nil},
			acpReadyFieldSpec{"prompt_turn_run_registry_close_commit_redaction", "PromptTurnRunRegistryCloseCommitRedactionReady", "prompt_turn_run_registry_close_commit_redaction_not_ready", nil},
		),
		dangers: []acpGateDanger{
			acpDanger(request, "ModelRunnerStartEnabled", "prompt_turn_run_registry_close_commit"),
			acpDanger(request, "ToolRunnerStartEnabled", "prompt_turn_run_registry_close_commit"),
			acpPayloadStorageDanger("PromptTurnRunRegistryCloseCommitPayloadStorageEnabled", "prompt_turn_run_registry_close_commit"),
		},
		extraStrings: extraStrings,
		extraInts:    extraInts,
	}
	if err := buildACPNonExecutingGateReport(&report, request, spec); err != nil {
		return ACPPromptTurnRunRegistryCloseCommitReport{}, err
	}
	return report, nil
}

func (s *Server) NewPromptTurnRunRegistryCloseCommitReport(request ACPPromptTurnRunRegistryCloseCommitRequest) (ACPPromptTurnRunRegistryCloseCommitReport, error) {
	sessionID := strings.TrimSpace(request.SessionID)
	if sessionID != "" && !s.hasSession(sessionID) {
		return ACPPromptTurnRunRegistryCloseCommitReport{}, errors.New("sessionId is unknown")
	}
	if sessionID != "" && strings.TrimSpace(request.AdapterRunID) != "" {
		s.mu.Lock()
		run, ok := s.activeRuns[sessionID]
		s.mu.Unlock()
		if !ok || run.ID != sanitizeUpdateIdentifier(request.AdapterRunID) {
			return ACPPromptTurnRunRegistryCloseCommitReport{}, errors.New("adapterRunId does not match active prompt run")
		}
	}
	return NewACPPromptTurnRunRegistryCloseCommit().Evaluate(request)
}
