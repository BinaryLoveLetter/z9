package acp

import (
	"errors"
	"strings"
)

type ACPPromptTurnRunRegistryRetentionPurgeCommitRequest struct {
	ACPPromptTurnRunRegistryRetentionPurgeRehearsalRequest
	PromptTurnRunRegistryRetentionPurgeCommitSwitchEnabled         bool
	PromptTurnRunRegistryRetentionPurgeCommitReady                 bool
	PromptTurnRunRegistryRetentionPurgeCommitEnvelopeReady         bool
	PromptTurnRunRegistryRetentionPurgeCommitBoundaryReady         bool
	PromptTurnRunRegistryRetentionPurgeCommitAuditReady            bool
	PromptTurnRunRegistryRetentionPurgeCommitRedactionReady        bool
	PromptTurnRunRegistryRetentionPurgeCommitPayloadStorageEnabled bool
}

type ACPPromptTurnRunRegistryRetentionPurgeCommitCheck struct {
	Condition                                       string `json:"condition"`
	RequiredState                                   string `json:"requiredState"`
	ActualState                                     string `json:"actualState"`
	Ready                                           bool   `json:"ready"`
	BlocksPromptTurnRunRegistryRetentionPurgeCommit bool   `json:"blocksPromptTurnRunRegistryRetentionPurgeCommit"`
	BlockedReason                                   string `json:"blockedReason,omitempty"`
}

type ACPPromptTurnRunRegistryRetentionPurgeCommitMeta struct {
	PromptTurnRunRegistryRetentionPurgeCommitMode                     string `json:"promptTurnRunRegistryRetentionPurgeCommitMode,omitempty"`
	PromptTurnRunRegistryRetentionPurgeCommitReady                    bool   `json:"promptTurnRunRegistryRetentionPurgeCommitReady"`
	PromptTurnRunRegistryRetentionPurgeCommitSkeleton                 bool   `json:"promptTurnRunRegistryRetentionPurgeCommitSkeleton"`
	PromptTurnRunRegistryRetentionPurgeCommitAllowed                  bool   `json:"promptTurnRunRegistryRetentionPurgeCommitAllowed"`
	PromptTurnRunRegistryRetentionPurgeCommitMethodCallable           bool   `json:"promptTurnRunRegistryRetentionPurgeCommitMethodCallable"`
	PromptTurnRunRegistryRetentionPurgeCommitEvaluatesPurgeRehearsal  bool   `json:"promptTurnRunRegistryRetentionPurgeCommitEvaluatesPurgeRehearsal"`
	PromptTurnRunRegistryRetentionPurgeCommitPurgeRehearsalReady      bool   `json:"promptTurnRunRegistryRetentionPurgeCommitPurgeRehearsalReady"`
	PromptTurnRunRegistryRetentionPurgeCommitSwitchEnabled            bool   `json:"promptTurnRunRegistryRetentionPurgeCommitSwitchEnabled"`
	PromptTurnRunRegistryRetentionPurgeCommitKillSwitchDisengaged     bool   `json:"promptTurnRunRegistryRetentionPurgeCommitKillSwitchDisengaged"`
	PromptTurnRunRegistryRetentionPurgeCommitPolicyReady              bool   `json:"promptTurnRunRegistryRetentionPurgeCommitPolicyReady"`
	PromptTurnRunRegistryRetentionPurgeCommitEnvelopeReady            bool   `json:"promptTurnRunRegistryRetentionPurgeCommitEnvelopeReady"`
	PromptTurnRunRegistryRetentionPurgeCommitBoundaryReady            bool   `json:"promptTurnRunRegistryRetentionPurgeCommitBoundaryReady"`
	PromptTurnRunRegistryRetentionPurgeCommitAuditReady               bool   `json:"promptTurnRunRegistryRetentionPurgeCommitAuditReady"`
	PromptTurnRunRegistryRetentionPurgeCommitRedactionReady           bool   `json:"promptTurnRunRegistryRetentionPurgeCommitRedactionReady"`
	PromptTurnRunRegistryRetentionPurgeCommitRemoteEndpointClosed     bool   `json:"promptTurnRunRegistryRetentionPurgeCommitRemoteEndpointClosed"`
	PromptTurnRunRegistryRetentionPurgeCommitNoStorePolicyReady       bool   `json:"promptTurnRunRegistryRetentionPurgeCommitNoStorePolicyReady"`
	PromptTurnRunRegistryRetentionPurgeCommitBlockedReasonCount       int    `json:"promptTurnRunRegistryRetentionPurgeCommitBlockedReasonCount"`
	PromptTurnRunRegistryRetentionPurgeCommitCheckCount               int    `json:"promptTurnRunRegistryRetentionPurgeCommitCheckCount"`
	PromptTurnRunRegistryRetentionPurgeCommitSummaryCount             int    `json:"promptTurnRunRegistryRetentionPurgeCommitSummaryCount"`
	PromptTurnRunRegistryRetentionPurgeCommitCallsAdapter             bool   `json:"promptTurnRunRegistryRetentionPurgeCommitCallsAdapter"`
	PromptTurnRunRegistryRetentionPurgeCommitConsumesAdapterResult    bool   `json:"promptTurnRunRegistryRetentionPurgeCommitConsumesAdapterResult"`
	PromptTurnRunRegistryRetentionPurgeCommitStartsRunner             bool   `json:"promptTurnRunRegistryRetentionPurgeCommitStartsRunner"`
	PromptTurnRunRegistryRetentionPurgeCommitPassesControl            bool   `json:"promptTurnRunRegistryRetentionPurgeCommitPassesControl"`
	PromptTurnRunRegistryRetentionPurgeCommitCallsModelRunner         bool   `json:"promptTurnRunRegistryRetentionPurgeCommitCallsModelRunner"`
	PromptTurnRunRegistryRetentionPurgeCommitCallsToolRunner          bool   `json:"promptTurnRunRegistryRetentionPurgeCommitCallsToolRunner"`
	PromptTurnRunRegistryRetentionPurgeCommitStartsModelRunner        bool   `json:"promptTurnRunRegistryRetentionPurgeCommitStartsModelRunner"`
	PromptTurnRunRegistryRetentionPurgeCommitStartsToolRunner         bool   `json:"promptTurnRunRegistryRetentionPurgeCommitStartsToolRunner"`
	PromptTurnRunRegistryRetentionPurgeCommitFlushesPendingResponse   bool   `json:"promptTurnRunRegistryRetentionPurgeCommitFlushesPendingResponse"`
	PromptTurnRunRegistryRetentionPurgeCommitCompletesPrompt          bool   `json:"promptTurnRunRegistryRetentionPurgeCommitCompletesPrompt"`
	PromptTurnRunRegistryRetentionPurgeCommitDispatchesClientResponse bool   `json:"promptTurnRunRegistryRetentionPurgeCommitDispatchesClientResponse"`
	PromptTurnRunRegistryRetentionPurgeCommitClosesRunRegistry        bool   `json:"promptTurnRunRegistryRetentionPurgeCommitClosesRunRegistry"`
	PromptTurnRunRegistryRetentionPurgeCommitCleansRunRegistry        bool   `json:"promptTurnRunRegistryRetentionPurgeCommitCleansRunRegistry"`
	PromptTurnRunRegistryRetentionPurgeCommitAppliesRetention         bool   `json:"promptTurnRunRegistryRetentionPurgeCommitAppliesRetention"`
	PromptTurnRunRegistryRetentionPurgeCommitDeletesExpiredEntries    bool   `json:"promptTurnRunRegistryRetentionPurgeCommitDeletesExpiredEntries"`
	EmitsPromptTurnRunRegistryRetentionPurgeCommitContent             bool   `json:"emitsPromptTurnRunRegistryRetentionPurgeCommitContent"`
	StoresPromptTurnRunRegistryRetentionPurgeCommitPayload            bool   `json:"storesPromptTurnRunRegistryRetentionPurgeCommitPayload"`
}

type ACPPromptTurnRunRegistryRetentionPurgeCommitReport struct {
	Mode                                                 string                                              `json:"mode"`
	SessionID                                            string                                              `json:"sessionId,omitempty"`
	AdapterRunID                                         string                                              `json:"adapterRunId,omitempty"`
	Source                                               string                                              `json:"source"`
	StopReason                                           string                                              `json:"stopReason"`
	Readiness                                            string                                              `json:"readiness"`
	Ready                                                bool                                                `json:"ready"`
	SafeSummary                                          string                                              `json:"safeSummary"`
	BlockedReasons                                       []string                                            `json:"blockedReasons"`
	PromptTurnRunRegistryRetentionPurgeCommitChecks      []ACPPromptTurnRunRegistryRetentionPurgeCommitCheck `json:"promptTurnRunRegistryRetentionPurgeCommitChecks"`
	RunRegistryRetentionPurgeRehearsalReadiness          string                                              `json:"runRegistryRetentionPurgeRehearsalReadiness"`
	RunRegistryRetentionPurgeRehearsalBlockedReasonCount int                                                 `json:"runRegistryRetentionPurgeRehearsalBlockedReasonCount"`
	RunRegistryRetentionPurgeRehearsalCheckCount         int                                                 `json:"runRegistryRetentionPurgeRehearsalCheckCount"`
	KillSwitchState                                      string                                              `json:"killSwitchState"`
	KillSwitchEngaged                                    bool                                                `json:"killSwitchEngaged"`
	RemoteEndpointClosed                                 bool                                                `json:"remoteEndpointClosed"`
	MaxTurnRequests                                      int                                                 `json:"maxTurnRequests"`
	ToolCallBudget                                       int                                                 `json:"toolCallBudget"`
	EventCount                                           int                                                 `json:"eventCount"`
	PendingUpdateCount                                   int                                                 `json:"pendingUpdateCount"`
	PendingPermissionRequestCount                        int                                                 `json:"pendingPermissionRequestCount"`
	ACPPromptTurnRunRegistryRetentionPurgeCommitMeta
	CallsAdapter                                              bool `json:"callsAdapter"`
	ConsumesAdapterResult                                     bool `json:"consumesAdapterResult"`
	CallsModelRunner                                          bool `json:"callsModelRunner"`
	CallsToolRunner                                           bool `json:"callsToolRunner"`
	StartsModelRunner                                         bool `json:"startsModelRunner"`
	StartsToolRunner                                          bool `json:"startsToolRunner"`
	ModelExecutionStartEnabled                                bool `json:"modelExecutionStartEnabled"`
	ToolExecutionStartEnabled                                 bool `json:"toolExecutionStartEnabled"`
	Redacted                                                  bool `json:"redacted"`
	ExecutesPrompt                                            bool `json:"executesPrompt"`
	ExecutesTools                                             bool `json:"executesTools"`
	WritesFiles                                               bool `json:"writesFiles"`
	StoresPromptContent                                       bool `json:"storesPromptContent"`
	StoresMessageBody                                         bool `json:"storesMessageBody"`
	StoresEventData                                           bool `json:"storesEventData"`
	StoresAuditInput                                          bool `json:"storesAuditInput"`
	StoresRunnerInput                                         bool `json:"storesRunnerInput"`
	StoresModelInput                                          bool `json:"storesModelInput"`
	StoresToolInput                                           bool `json:"storesToolInput"`
	StoresExecutionHandoffPayload                             bool `json:"storesExecutionHandoffPayload"`
	StoresExecutionBudget                                     bool `json:"storesExecutionBudget"`
	StoresRunnerEventPayload                                  bool `json:"storesRunnerEventPayload"`
	StoresModelRunnerEventPayload                             bool `json:"storesModelRunnerEventPayload"`
	StoresToolRunnerEventPayload                              bool `json:"storesToolRunnerEventPayload"`
	StoresStopReasonPayload                                   bool `json:"storesStopReasonPayload"`
	StoresFinalResponsePayload                                bool `json:"storesFinalResponsePayload"`
	StoresRunnerExecutionPayload                              bool `json:"storesRunnerExecutionPayload"`
	StoresPromptRunnerActivationPayload                       bool `json:"storesPromptRunnerActivationPayload"`
	StoresPromptRunnerActivationAuditPayload                  bool `json:"storesPromptRunnerActivationAuditPayload"`
	StoresPromptRunnerActivationKillSwitchBindingPayload      bool `json:"storesPromptRunnerActivationKillSwitchBindingPayload"`
	StoresPromptRunnerActivationReadinessMatrixPayload        bool `json:"storesPromptRunnerActivationReadinessMatrixPayload"`
	StoresPromptRunnerActivationDryRunUnlockPolicyPayload     bool `json:"storesPromptRunnerActivationDryRunUnlockPolicyPayload"`
	StoresPromptRunnerActivationImplementationEntryPayload    bool `json:"storesPromptRunnerActivationImplementationEntryPayload"`
	StoresPromptRunnerNoOpActivationHarnessPayload            bool `json:"storesPromptRunnerNoOpActivationHarnessPayload"`
	StoresPromptRunnerNoOpEventUpdateBridgePayload            bool `json:"storesPromptRunnerNoOpEventUpdateBridgePayload"`
	StoresPromptRunnerNoOpResponseFlushBridgePayload          bool `json:"storesPromptRunnerNoOpResponseFlushBridgePayload"`
	StoresPromptRunnerRealRunReadinessReviewPayload           bool `json:"storesPromptRunnerRealRunReadinessReviewPayload"`
	StoresPromptRunnerRealRunActivationRehearsalGatePayload   bool `json:"storesPromptRunnerRealRunActivationRehearsalGatePayload"`
	StoresPromptRunnerOperatorEnablementChecklistPayload      bool `json:"storesPromptRunnerOperatorEnablementChecklistPayload"`
	StoresPromptRunnerControlledActivationEntryPayload        bool `json:"storesPromptRunnerControlledActivationEntryPayload"`
	StoresPromptRunnerAdapterWiringProofPayload               bool `json:"storesPromptRunnerAdapterWiringProofPayload"`
	StoresPromptRunnerAdapterInvocationQuarantinePayload      bool `json:"storesPromptRunnerAdapterInvocationQuarantinePayload"`
	StoresPromptRunnerAdapterResultQuarantinePayload          bool `json:"storesPromptRunnerAdapterResultQuarantinePayload"`
	StoresPromptRunnerResponseDispatchQuarantinePayload       bool `json:"storesPromptRunnerResponseDispatchQuarantinePayload"`
	StoresPromptTurnCompletionQuarantinePayload               bool `json:"storesPromptTurnCompletionQuarantinePayload"`
	StoresPromptTurnFinalResponseHandoffPayload               bool `json:"storesPromptTurnFinalResponseHandoffPayload"`
	StoresPromptTurnResponseCommitQuarantinePayload           bool `json:"storesPromptTurnResponseCommitQuarantinePayload"`
	StoresPromptTurnTerminalResponseDeliveryPayload           bool `json:"storesPromptTurnTerminalResponseDeliveryPayload"`
	StoresPromptTurnCompletionStateCommitPayload              bool `json:"storesPromptTurnCompletionStateCommitPayload"`
	StoresPromptTurnLifecycleClosePayload                     bool `json:"storesPromptTurnLifecycleClosePayload"`
	StoresPromptTurnRunRegistryFinalizerPayload               bool `json:"storesPromptTurnRunRegistryFinalizerPayload"`
	StoresPromptTurnRunRegistryCloseCommitPayload             bool `json:"storesPromptTurnRunRegistryCloseCommitPayload"`
	StoresPromptTurnRunRegistryCleanupAuditPayload            bool `json:"storesPromptTurnRunRegistryCleanupAuditPayload"`
	StoresPromptTurnRunRegistryRetentionPolicyPayload         bool `json:"storesPromptTurnRunRegistryRetentionPolicyPayload"`
	StoresPromptTurnRunRegistryRetentionExpiryReviewPayload   bool `json:"storesPromptTurnRunRegistryRetentionExpiryReviewPayload"`
	StoresPromptTurnRunRegistryRetentionPurgeRehearsalPayload bool `json:"storesPromptTurnRunRegistryRetentionPurgeRehearsalPayload"`
	StoresToolOutput                                          bool `json:"storesToolOutput"`
	StoresRawInput                                            bool `json:"storesRawInput"`
	StoresRawOutput                                           bool `json:"storesRawOutput"`
	StoresUsageCost                                           bool `json:"storesUsageCost"`
	StoresDiffContent                                         bool `json:"storesDiffContent"`
	StoresFileContent                                         bool `json:"storesFileContent"`
	StoresStdoutStderr                                        bool `json:"storesStdoutStderr"`
}

type ACPPromptTurnRunRegistryRetentionPurgeCommit struct{}

func NewACPPromptTurnRunRegistryRetentionPurgeCommit() ACPPromptTurnRunRegistryRetentionPurgeCommit {
	return ACPPromptTurnRunRegistryRetentionPurgeCommit{}
}

func (g ACPPromptTurnRunRegistryRetentionPurgeCommit) Evaluate(request ACPPromptTurnRunRegistryRetentionPurgeCommitRequest) (ACPPromptTurnRunRegistryRetentionPurgeCommitReport, error) {
	parent, err := NewACPPromptTurnRunRegistryRetentionPurgeRehearsal().Evaluate(acpRequestAs[ACPPromptTurnRunRegistryRetentionPurgeRehearsalRequest](request))
	if err != nil {
		return ACPPromptTurnRunRegistryRetentionPurgeCommitReport{}, err
	}
	parentInfo := acpParentInfoFromReport(parent, "PromptTurnRunRegistryRetentionPurgeRehearsal")
	extraStrings, extraInts := acpParentExtras("RunRegistryRetentionPurgeRehearsalReadiness", "RunRegistryRetentionPurgeRehearsalBlockedReasonCount", "RunRegistryRetentionPurgeRehearsalCheckCount", parentInfo)
	var report ACPPromptTurnRunRegistryRetentionPurgeCommitReport
	spec := acpGateReportSpec{
		mode:             "non_executing_prompt_turn_run_registry_retention_purge_commit",
		fieldPrefix:      "PromptTurnRunRegistryRetentionPurgeCommit",
		reasonPrefix:     "prompt_turn_run_registry_retention_purge_commit",
		phrase:           "prompt turn run registry retention purge commit",
		blockedReadiness: "prompt_turn_run_registry_retention_purge_commit_blocked",
		readyReadiness:   "prompt_turn_run_registry_retention_purge_commit_ready",
		checkSliceField:  "PromptTurnRunRegistryRetentionPurgeCommitChecks",
		checkCount:       50,
		conditions: acpStandardGateConditions(request, parentInfo,
			"prompt_turn_run_registry_retention_purge_rehearsal", "prompt_turn_run_registry_retention_purge_commit_rehearsal_not_ready", "PromptTurnRunRegistryRetentionPurgeCommitPurgeRehearsalReady",
			"prompt_turn_run_registry_retention_purge_commit_switch", "PromptTurnRunRegistryRetentionPurgeCommitSwitchEnabled", "prompt_turn_run_registry_retention_purge_commit_switch_disabled",
			acpReadyFieldSpec{"prompt_turn_run_registry_retention_purge_commit", "PromptTurnRunRegistryRetentionPurgeCommitReady", "prompt_turn_run_registry_retention_purge_commit_not_ready", []string{"PromptTurnRunRegistryRetentionPurgeCommitPolicyReady"}},
			acpReadyFieldSpec{"prompt_turn_run_registry_retention_purge_commit_envelope", "PromptTurnRunRegistryRetentionPurgeCommitEnvelopeReady", "prompt_turn_run_registry_retention_purge_commit_envelope_not_ready", nil},
			acpReadyFieldSpec{"prompt_turn_run_registry_retention_purge_commit_boundary", "PromptTurnRunRegistryRetentionPurgeCommitBoundaryReady", "prompt_turn_run_registry_retention_purge_commit_boundary_not_ready", nil},
			acpReadyFieldSpec{"prompt_turn_run_registry_retention_purge_commit_audit", "PromptTurnRunRegistryRetentionPurgeCommitAuditReady", "prompt_turn_run_registry_retention_purge_commit_audit_not_ready", nil},
			acpReadyFieldSpec{"prompt_turn_run_registry_retention_purge_commit_redaction", "PromptTurnRunRegistryRetentionPurgeCommitRedactionReady", "prompt_turn_run_registry_retention_purge_commit_redaction_not_ready", nil},
		),
		dangers: []acpGateDanger{
			acpDanger(request, "ModelRunnerStartEnabled", "prompt_turn_run_registry_retention_purge_commit"),
			acpDanger(request, "ToolRunnerStartEnabled", "prompt_turn_run_registry_retention_purge_commit"),
			acpPayloadStorageDanger("PromptTurnRunRegistryRetentionPurgeCommitPayloadStorageEnabled", "prompt_turn_run_registry_retention_purge_commit"),
		},
		extraStrings: extraStrings,
		extraInts:    extraInts,
	}
	if err := buildACPNonExecutingGateReport(&report, request, spec); err != nil {
		return ACPPromptTurnRunRegistryRetentionPurgeCommitReport{}, err
	}
	return report, nil
}

func (s *Server) NewPromptTurnRunRegistryRetentionPurgeCommitReport(request ACPPromptTurnRunRegistryRetentionPurgeCommitRequest) (ACPPromptTurnRunRegistryRetentionPurgeCommitReport, error) {
	sessionID := strings.TrimSpace(request.SessionID)
	if sessionID != "" && !s.hasSession(sessionID) {
		return ACPPromptTurnRunRegistryRetentionPurgeCommitReport{}, errors.New("sessionId is unknown")
	}
	if sessionID != "" && strings.TrimSpace(request.AdapterRunID) != "" {
		s.mu.Lock()
		run, ok := s.activeRuns[sessionID]
		s.mu.Unlock()
		if !ok || run.ID != sanitizeUpdateIdentifier(request.AdapterRunID) {
			return ACPPromptTurnRunRegistryRetentionPurgeCommitReport{}, errors.New("adapterRunId does not match active prompt run")
		}
	}
	return NewACPPromptTurnRunRegistryRetentionPurgeCommit().Evaluate(request)
}
