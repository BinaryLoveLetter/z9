package acp

import (
	"errors"
	"strings"
)

type ACPPromptTurnRunRegistryRetentionPurgeRehearsalRequest struct {
	ACPPromptTurnRunRegistryRetentionExpiryReviewRequest
	PromptTurnRunRegistryRetentionPurgeRehearsalSwitchEnabled         bool
	PromptTurnRunRegistryRetentionPurgeRehearsalReady                 bool
	PromptTurnRunRegistryRetentionPurgeDryRunPlanReady                bool
	PromptTurnRunRegistryRetentionPurgeBoundaryReady                  bool
	PromptTurnRunRegistryRetentionPurgeAuditReady                     bool
	PromptTurnRunRegistryRetentionPurgeRedactionReady                 bool
	PromptTurnRunRegistryRetentionPurgeRehearsalPayloadStorageEnabled bool
}

type ACPPromptTurnRunRegistryRetentionPurgeRehearsalCheck struct {
	Condition                                          string `json:"condition"`
	RequiredState                                      string `json:"requiredState"`
	ActualState                                        string `json:"actualState"`
	Ready                                              bool   `json:"ready"`
	BlocksPromptTurnRunRegistryRetentionPurgeRehearsal bool   `json:"blocksPromptTurnRunRegistryRetentionPurgeRehearsal"`
	BlockedReason                                      string `json:"blockedReason,omitempty"`
}

type ACPPromptTurnRunRegistryRetentionPurgeRehearsalMeta struct {
	PromptTurnRunRegistryRetentionPurgeRehearsalMode                     string `json:"promptTurnRunRegistryRetentionPurgeRehearsalMode,omitempty"`
	PromptTurnRunRegistryRetentionPurgeRehearsalReady                    bool   `json:"promptTurnRunRegistryRetentionPurgeRehearsalReady"`
	PromptTurnRunRegistryRetentionPurgeRehearsalSkeleton                 bool   `json:"promptTurnRunRegistryRetentionPurgeRehearsalSkeleton"`
	PromptTurnRunRegistryRetentionPurgeRehearsalAllowed                  bool   `json:"promptTurnRunRegistryRetentionPurgeRehearsalAllowed"`
	PromptTurnRunRegistryRetentionPurgeRehearsalMethodCallable           bool   `json:"promptTurnRunRegistryRetentionPurgeRehearsalMethodCallable"`
	PromptTurnRunRegistryRetentionPurgeRehearsalEvaluatesExpiryReview    bool   `json:"promptTurnRunRegistryRetentionPurgeRehearsalEvaluatesExpiryReview"`
	PromptTurnRunRegistryRetentionPurgeRehearsalExpiryReviewReady        bool   `json:"promptTurnRunRegistryRetentionPurgeRehearsalExpiryReviewReady"`
	PromptTurnRunRegistryRetentionPurgeRehearsalSwitchEnabled            bool   `json:"promptTurnRunRegistryRetentionPurgeRehearsalSwitchEnabled"`
	PromptTurnRunRegistryRetentionPurgeRehearsalKillSwitchDisengaged     bool   `json:"promptTurnRunRegistryRetentionPurgeRehearsalKillSwitchDisengaged"`
	PromptTurnRunRegistryRetentionPurgeRehearsalPolicyReady              bool   `json:"promptTurnRunRegistryRetentionPurgeRehearsalPolicyReady"`
	PromptTurnRunRegistryRetentionPurgeDryRunPlanReady                   bool   `json:"promptTurnRunRegistryRetentionPurgeDryRunPlanReady"`
	PromptTurnRunRegistryRetentionPurgeBoundaryReady                     bool   `json:"promptTurnRunRegistryRetentionPurgeBoundaryReady"`
	PromptTurnRunRegistryRetentionPurgeAuditReady                        bool   `json:"promptTurnRunRegistryRetentionPurgeAuditReady"`
	PromptTurnRunRegistryRetentionPurgeRedactionReady                    bool   `json:"promptTurnRunRegistryRetentionPurgeRedactionReady"`
	PromptTurnRunRegistryRetentionPurgeRehearsalRemoteEndpointClosed     bool   `json:"promptTurnRunRegistryRetentionPurgeRehearsalRemoteEndpointClosed"`
	PromptTurnRunRegistryRetentionPurgeRehearsalNoStorePolicyReady       bool   `json:"promptTurnRunRegistryRetentionPurgeRehearsalNoStorePolicyReady"`
	PromptTurnRunRegistryRetentionPurgeRehearsalBlockedReasonCount       int    `json:"promptTurnRunRegistryRetentionPurgeRehearsalBlockedReasonCount"`
	PromptTurnRunRegistryRetentionPurgeRehearsalCheckCount               int    `json:"promptTurnRunRegistryRetentionPurgeRehearsalCheckCount"`
	PromptTurnRunRegistryRetentionPurgeRehearsalSummaryCount             int    `json:"promptTurnRunRegistryRetentionPurgeRehearsalSummaryCount"`
	PromptTurnRunRegistryRetentionPurgeRehearsalCallsAdapter             bool   `json:"promptTurnRunRegistryRetentionPurgeRehearsalCallsAdapter"`
	PromptTurnRunRegistryRetentionPurgeRehearsalConsumesAdapterResult    bool   `json:"promptTurnRunRegistryRetentionPurgeRehearsalConsumesAdapterResult"`
	PromptTurnRunRegistryRetentionPurgeRehearsalStartsRunner             bool   `json:"promptTurnRunRegistryRetentionPurgeRehearsalStartsRunner"`
	PromptTurnRunRegistryRetentionPurgeRehearsalPassesControl            bool   `json:"promptTurnRunRegistryRetentionPurgeRehearsalPassesControl"`
	PromptTurnRunRegistryRetentionPurgeRehearsalCallsModelRunner         bool   `json:"promptTurnRunRegistryRetentionPurgeRehearsalCallsModelRunner"`
	PromptTurnRunRegistryRetentionPurgeRehearsalCallsToolRunner          bool   `json:"promptTurnRunRegistryRetentionPurgeRehearsalCallsToolRunner"`
	PromptTurnRunRegistryRetentionPurgeRehearsalStartsModelRunner        bool   `json:"promptTurnRunRegistryRetentionPurgeRehearsalStartsModelRunner"`
	PromptTurnRunRegistryRetentionPurgeRehearsalStartsToolRunner         bool   `json:"promptTurnRunRegistryRetentionPurgeRehearsalStartsToolRunner"`
	PromptTurnRunRegistryRetentionPurgeRehearsalFlushesPendingResponse   bool   `json:"promptTurnRunRegistryRetentionPurgeRehearsalFlushesPendingResponse"`
	PromptTurnRunRegistryRetentionPurgeRehearsalCompletesPrompt          bool   `json:"promptTurnRunRegistryRetentionPurgeRehearsalCompletesPrompt"`
	PromptTurnRunRegistryRetentionPurgeRehearsalDispatchesClientResponse bool   `json:"promptTurnRunRegistryRetentionPurgeRehearsalDispatchesClientResponse"`
	PromptTurnRunRegistryRetentionPurgeRehearsalClosesRunRegistry        bool   `json:"promptTurnRunRegistryRetentionPurgeRehearsalClosesRunRegistry"`
	PromptTurnRunRegistryRetentionPurgeRehearsalCleansRunRegistry        bool   `json:"promptTurnRunRegistryRetentionPurgeRehearsalCleansRunRegistry"`
	PromptTurnRunRegistryRetentionPurgeRehearsalAppliesRetention         bool   `json:"promptTurnRunRegistryRetentionPurgeRehearsalAppliesRetention"`
	PromptTurnRunRegistryRetentionPurgeRehearsalDeletesExpiredEntries    bool   `json:"promptTurnRunRegistryRetentionPurgeRehearsalDeletesExpiredEntries"`
	EmitsPromptTurnRunRegistryRetentionPurgeRehearsalContent             bool   `json:"emitsPromptTurnRunRegistryRetentionPurgeRehearsalContent"`
	StoresPromptTurnRunRegistryRetentionPurgeRehearsalPayload            bool   `json:"storesPromptTurnRunRegistryRetentionPurgeRehearsalPayload"`
}

type ACPPromptTurnRunRegistryRetentionPurgeRehearsalReport struct {
	Mode                                               string                                                 `json:"mode"`
	SessionID                                          string                                                 `json:"sessionId,omitempty"`
	AdapterRunID                                       string                                                 `json:"adapterRunId,omitempty"`
	Source                                             string                                                 `json:"source"`
	StopReason                                         string                                                 `json:"stopReason"`
	Readiness                                          string                                                 `json:"readiness"`
	Ready                                              bool                                                   `json:"ready"`
	SafeSummary                                        string                                                 `json:"safeSummary"`
	BlockedReasons                                     []string                                               `json:"blockedReasons"`
	PromptTurnRunRegistryRetentionPurgeRehearsalChecks []ACPPromptTurnRunRegistryRetentionPurgeRehearsalCheck `json:"promptTurnRunRegistryRetentionPurgeRehearsalChecks"`
	RunRegistryRetentionExpiryReviewReadiness          string                                                 `json:"runRegistryRetentionExpiryReviewReadiness"`
	RunRegistryRetentionExpiryReviewBlockedReasonCount int                                                    `json:"runRegistryRetentionExpiryReviewBlockedReasonCount"`
	RunRegistryRetentionExpiryReviewCheckCount         int                                                    `json:"runRegistryRetentionExpiryReviewCheckCount"`
	KillSwitchState                                    string                                                 `json:"killSwitchState"`
	KillSwitchEngaged                                  bool                                                   `json:"killSwitchEngaged"`
	RemoteEndpointClosed                               bool                                                   `json:"remoteEndpointClosed"`
	MaxTurnRequests                                    int                                                    `json:"maxTurnRequests"`
	ToolCallBudget                                     int                                                    `json:"toolCallBudget"`
	EventCount                                         int                                                    `json:"eventCount"`
	PendingUpdateCount                                 int                                                    `json:"pendingUpdateCount"`
	PendingPermissionRequestCount                      int                                                    `json:"pendingPermissionRequestCount"`
	ACPPromptTurnRunRegistryRetentionPurgeRehearsalMeta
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
	StoresPromptTurnRunRegistryCloseCommitPayload           bool `json:"storesPromptTurnRunRegistryCloseCommitPayload"`
	StoresPromptTurnRunRegistryCleanupAuditPayload          bool `json:"storesPromptTurnRunRegistryCleanupAuditPayload"`
	StoresPromptTurnRunRegistryRetentionPolicyPayload       bool `json:"storesPromptTurnRunRegistryRetentionPolicyPayload"`
	StoresPromptTurnRunRegistryRetentionExpiryReviewPayload bool `json:"storesPromptTurnRunRegistryRetentionExpiryReviewPayload"`
	StoresToolOutput                                        bool `json:"storesToolOutput"`
	StoresRawInput                                          bool `json:"storesRawInput"`
	StoresRawOutput                                         bool `json:"storesRawOutput"`
	StoresUsageCost                                         bool `json:"storesUsageCost"`
	StoresDiffContent                                       bool `json:"storesDiffContent"`
	StoresFileContent                                       bool `json:"storesFileContent"`
	StoresStdoutStderr                                      bool `json:"storesStdoutStderr"`
}

type ACPPromptTurnRunRegistryRetentionPurgeRehearsal struct{}

func NewACPPromptTurnRunRegistryRetentionPurgeRehearsal() ACPPromptTurnRunRegistryRetentionPurgeRehearsal {
	return ACPPromptTurnRunRegistryRetentionPurgeRehearsal{}
}

func (g ACPPromptTurnRunRegistryRetentionPurgeRehearsal) Evaluate(request ACPPromptTurnRunRegistryRetentionPurgeRehearsalRequest) (ACPPromptTurnRunRegistryRetentionPurgeRehearsalReport, error) {
	parent, err := NewACPPromptTurnRunRegistryRetentionExpiryReview().Evaluate(acpRequestAs[ACPPromptTurnRunRegistryRetentionExpiryReviewRequest](request))
	if err != nil {
		return ACPPromptTurnRunRegistryRetentionPurgeRehearsalReport{}, err
	}
	parentInfo := acpParentInfoFromReport(parent, "PromptTurnRunRegistryRetentionExpiryReview")
	extraStrings, extraInts := acpParentExtras("RunRegistryRetentionExpiryReviewReadiness", "RunRegistryRetentionExpiryReviewBlockedReasonCount", "RunRegistryRetentionExpiryReviewCheckCount", parentInfo)
	var report ACPPromptTurnRunRegistryRetentionPurgeRehearsalReport
	spec := acpGateReportSpec{
		mode:             "non_executing_prompt_turn_run_registry_retention_purge_rehearsal",
		fieldPrefix:      "PromptTurnRunRegistryRetentionPurgeRehearsal",
		reasonPrefix:     "prompt_turn_run_registry_retention_purge_rehearsal",
		phrase:           "prompt turn run registry retention purge rehearsal",
		blockedReadiness: "prompt_turn_run_registry_retention_purge_rehearsal_blocked",
		readyReadiness:   "prompt_turn_run_registry_retention_purge_rehearsal_ready",
		checkSliceField:  "PromptTurnRunRegistryRetentionPurgeRehearsalChecks",
		checkCount:       49,
		conditions: acpStandardGateConditions(request, parentInfo,
			"prompt_turn_run_registry_retention_expiry_review", "prompt_turn_run_registry_retention_purge_rehearsal_expiry_review_not_ready", "PromptTurnRunRegistryRetentionPurgeRehearsalExpiryReviewReady",
			"prompt_turn_run_registry_retention_purge_rehearsal_switch", "PromptTurnRunRegistryRetentionPurgeRehearsalSwitchEnabled", "prompt_turn_run_registry_retention_purge_rehearsal_switch_disabled",
			acpReadyFieldSpec{"prompt_turn_run_registry_retention_purge_rehearsal", "PromptTurnRunRegistryRetentionPurgeRehearsalReady", "prompt_turn_run_registry_retention_purge_rehearsal_not_ready", []string{"PromptTurnRunRegistryRetentionPurgeRehearsalPolicyReady"}},
			acpReadyFieldSpec{"prompt_turn_run_registry_retention_purge_dry_run_plan", "PromptTurnRunRegistryRetentionPurgeDryRunPlanReady", "prompt_turn_run_registry_retention_purge_rehearsal_dry_run_plan_not_ready", nil},
			acpReadyFieldSpec{"prompt_turn_run_registry_retention_purge_boundary", "PromptTurnRunRegistryRetentionPurgeBoundaryReady", "prompt_turn_run_registry_retention_purge_rehearsal_boundary_not_ready", nil},
			acpReadyFieldSpec{"prompt_turn_run_registry_retention_purge_audit", "PromptTurnRunRegistryRetentionPurgeAuditReady", "prompt_turn_run_registry_retention_purge_rehearsal_audit_not_ready", nil},
			acpReadyFieldSpec{"prompt_turn_run_registry_retention_purge_redaction", "PromptTurnRunRegistryRetentionPurgeRedactionReady", "prompt_turn_run_registry_retention_purge_rehearsal_redaction_not_ready", nil},
		),
		dangers: []acpGateDanger{
			acpDanger(request, "ModelRunnerStartEnabled", "prompt_turn_run_registry_retention_purge_rehearsal"),
			acpDanger(request, "ToolRunnerStartEnabled", "prompt_turn_run_registry_retention_purge_rehearsal"),
			acpPayloadStorageDanger("PromptTurnRunRegistryRetentionPurgeRehearsalPayloadStorageEnabled", "prompt_turn_run_registry_retention_purge_rehearsal"),
		},
		extraStrings: extraStrings,
		extraInts:    extraInts,
	}
	if err := buildACPNonExecutingGateReport(&report, request, spec); err != nil {
		return ACPPromptTurnRunRegistryRetentionPurgeRehearsalReport{}, err
	}
	return report, nil
}

func (s *Server) NewPromptTurnRunRegistryRetentionPurgeRehearsalReport(request ACPPromptTurnRunRegistryRetentionPurgeRehearsalRequest) (ACPPromptTurnRunRegistryRetentionPurgeRehearsalReport, error) {
	sessionID := strings.TrimSpace(request.SessionID)
	if sessionID != "" && !s.hasSession(sessionID) {
		return ACPPromptTurnRunRegistryRetentionPurgeRehearsalReport{}, errors.New("sessionId is unknown")
	}
	if sessionID != "" && strings.TrimSpace(request.AdapterRunID) != "" {
		s.mu.Lock()
		run, ok := s.activeRuns[sessionID]
		s.mu.Unlock()
		if !ok || run.ID != sanitizeUpdateIdentifier(request.AdapterRunID) {
			return ACPPromptTurnRunRegistryRetentionPurgeRehearsalReport{}, errors.New("adapterRunId does not match active prompt run")
		}
	}
	return NewACPPromptTurnRunRegistryRetentionPurgeRehearsal().Evaluate(request)
}
