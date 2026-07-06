package acp

import (
	"errors"
	"strings"
)

type ACPPromptTurnRunRegistryRetentionPolicyRequest struct {
	ACPPromptTurnRunRegistryCleanupAuditRequest
	PromptTurnRunRegistryRetentionPolicySwitchEnabled         bool
	PromptTurnRunRegistryRetentionPolicyReady                 bool
	PromptTurnRunRegistryRetentionEnvelopeReady               bool
	PromptTurnRunRegistryLocalRetentionBoundaryReady          bool
	PromptTurnRunRegistryRetentionAuditSummaryReady           bool
	PromptTurnRunRegistryRetentionRedactionReady              bool
	PromptTurnRunRegistryRetentionPolicyPayloadStorageEnabled bool
}

type ACPPromptTurnRunRegistryRetentionPolicyCheck struct {
	Condition                            string `json:"condition"`
	RequiredState                        string `json:"requiredState"`
	ActualState                          string `json:"actualState"`
	Ready                                bool   `json:"ready"`
	BlocksPromptTurnRunRegistryRetention bool   `json:"blocksPromptTurnRunRegistryRetention"`
	BlockedReason                        string `json:"blockedReason,omitempty"`
}

type ACPPromptTurnRunRegistryRetentionPolicyMeta struct {
	PromptTurnRunRegistryRetentionPolicyMode                     string `json:"promptTurnRunRegistryRetentionPolicyMode,omitempty"`
	PromptTurnRunRegistryRetentionPolicyReady                    bool   `json:"promptTurnRunRegistryRetentionPolicyReady"`
	PromptTurnRunRegistryRetentionPolicySkeleton                 bool   `json:"promptTurnRunRegistryRetentionPolicySkeleton"`
	PromptTurnRunRegistryRetentionPolicyAllowed                  bool   `json:"promptTurnRunRegistryRetentionPolicyAllowed"`
	PromptTurnRunRegistryRetentionPolicyMethodCallable           bool   `json:"promptTurnRunRegistryRetentionPolicyMethodCallable"`
	PromptTurnRunRegistryRetentionPolicyEvaluatesCleanupAudit    bool   `json:"promptTurnRunRegistryRetentionPolicyEvaluatesCleanupAudit"`
	PromptTurnRunRegistryRetentionPolicyCleanupAuditReady        bool   `json:"promptTurnRunRegistryRetentionPolicyCleanupAuditReady"`
	PromptTurnRunRegistryRetentionPolicySwitchEnabled            bool   `json:"promptTurnRunRegistryRetentionPolicySwitchEnabled"`
	PromptTurnRunRegistryRetentionPolicyKillSwitchDisengaged     bool   `json:"promptTurnRunRegistryRetentionPolicyKillSwitchDisengaged"`
	PromptTurnRunRegistryRetentionPolicyPolicyReady              bool   `json:"promptTurnRunRegistryRetentionPolicyPolicyReady"`
	PromptTurnRunRegistryRetentionPolicyEnvelopeReady            bool   `json:"promptTurnRunRegistryRetentionPolicyEnvelopeReady"`
	PromptTurnRunRegistryLocalRetentionBoundaryReady             bool   `json:"promptTurnRunRegistryLocalRetentionBoundaryReady"`
	PromptTurnRunRegistryRetentionAuditSummaryReady              bool   `json:"promptTurnRunRegistryRetentionAuditSummaryReady"`
	PromptTurnRunRegistryRetentionRedactionReady                 bool   `json:"promptTurnRunRegistryRetentionRedactionReady"`
	PromptTurnRunRegistryRetentionPolicyRemoteEndpointClosed     bool   `json:"promptTurnRunRegistryRetentionPolicyRemoteEndpointClosed"`
	PromptTurnRunRegistryRetentionPolicyNoStorePolicyReady       bool   `json:"promptTurnRunRegistryRetentionPolicyNoStorePolicyReady"`
	PromptTurnRunRegistryRetentionPolicyBlockedReasonCount       int    `json:"promptTurnRunRegistryRetentionPolicyBlockedReasonCount"`
	PromptTurnRunRegistryRetentionPolicyCheckCount               int    `json:"promptTurnRunRegistryRetentionPolicyCheckCount"`
	PromptTurnRunRegistryRetentionPolicySummaryCount             int    `json:"promptTurnRunRegistryRetentionPolicySummaryCount"`
	PromptTurnRunRegistryRetentionPolicyCallsAdapter             bool   `json:"promptTurnRunRegistryRetentionPolicyCallsAdapter"`
	PromptTurnRunRegistryRetentionPolicyConsumesAdapterResult    bool   `json:"promptTurnRunRegistryRetentionPolicyConsumesAdapterResult"`
	PromptTurnRunRegistryRetentionPolicyStartsRunner             bool   `json:"promptTurnRunRegistryRetentionPolicyStartsRunner"`
	PromptTurnRunRegistryRetentionPolicyPassesControl            bool   `json:"promptTurnRunRegistryRetentionPolicyPassesControl"`
	PromptTurnRunRegistryRetentionPolicyCallsModelRunner         bool   `json:"promptTurnRunRegistryRetentionPolicyCallsModelRunner"`
	PromptTurnRunRegistryRetentionPolicyCallsToolRunner          bool   `json:"promptTurnRunRegistryRetentionPolicyCallsToolRunner"`
	PromptTurnRunRegistryRetentionPolicyStartsModelRunner        bool   `json:"promptTurnRunRegistryRetentionPolicyStartsModelRunner"`
	PromptTurnRunRegistryRetentionPolicyStartsToolRunner         bool   `json:"promptTurnRunRegistryRetentionPolicyStartsToolRunner"`
	PromptTurnRunRegistryRetentionPolicyFlushesPendingResponse   bool   `json:"promptTurnRunRegistryRetentionPolicyFlushesPendingResponse"`
	PromptTurnRunRegistryRetentionPolicyCompletesPrompt          bool   `json:"promptTurnRunRegistryRetentionPolicyCompletesPrompt"`
	PromptTurnRunRegistryRetentionPolicyDispatchesClientResponse bool   `json:"promptTurnRunRegistryRetentionPolicyDispatchesClientResponse"`
	PromptTurnRunRegistryRetentionPolicyClosesRunRegistry        bool   `json:"promptTurnRunRegistryRetentionPolicyClosesRunRegistry"`
	PromptTurnRunRegistryRetentionPolicyCleansRunRegistry        bool   `json:"promptTurnRunRegistryRetentionPolicyCleansRunRegistry"`
	PromptTurnRunRegistryRetentionPolicyAppliesRetention         bool   `json:"promptTurnRunRegistryRetentionPolicyAppliesRetention"`
	EmitsPromptTurnRunRegistryRetentionPolicyContent             bool   `json:"emitsPromptTurnRunRegistryRetentionPolicyContent"`
	StoresPromptTurnRunRegistryRetentionPolicyPayload            bool   `json:"storesPromptTurnRunRegistryRetentionPolicyPayload"`
}

type ACPPromptTurnRunRegistryRetentionPolicyReport struct {
	Mode                                       string                                         `json:"mode"`
	SessionID                                  string                                         `json:"sessionId,omitempty"`
	AdapterRunID                               string                                         `json:"adapterRunId,omitempty"`
	Source                                     string                                         `json:"source"`
	StopReason                                 string                                         `json:"stopReason"`
	Readiness                                  string                                         `json:"readiness"`
	Ready                                      bool                                           `json:"ready"`
	SafeSummary                                string                                         `json:"safeSummary"`
	BlockedReasons                             []string                                       `json:"blockedReasons"`
	PromptTurnRunRegistryRetentionPolicyChecks []ACPPromptTurnRunRegistryRetentionPolicyCheck `json:"promptTurnRunRegistryRetentionPolicyChecks"`
	RunRegistryCleanupAuditReadiness           string                                         `json:"runRegistryCleanupAuditReadiness"`
	RunRegistryCleanupAuditBlockedReasonCount  int                                            `json:"runRegistryCleanupAuditBlockedReasonCount"`
	RunRegistryCleanupAuditCheckCount          int                                            `json:"runRegistryCleanupAuditCheckCount"`
	KillSwitchState                            string                                         `json:"killSwitchState"`
	KillSwitchEngaged                          bool                                           `json:"killSwitchEngaged"`
	RemoteEndpointClosed                       bool                                           `json:"remoteEndpointClosed"`
	MaxTurnRequests                            int                                            `json:"maxTurnRequests"`
	ToolCallBudget                             int                                            `json:"toolCallBudget"`
	EventCount                                 int                                            `json:"eventCount"`
	PendingUpdateCount                         int                                            `json:"pendingUpdateCount"`
	PendingPermissionRequestCount              int                                            `json:"pendingPermissionRequestCount"`
	ACPPromptTurnRunRegistryRetentionPolicyMeta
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
	StoresToolOutput                                        bool `json:"storesToolOutput"`
	StoresRawInput                                          bool `json:"storesRawInput"`
	StoresRawOutput                                         bool `json:"storesRawOutput"`
	StoresUsageCost                                         bool `json:"storesUsageCost"`
	StoresDiffContent                                       bool `json:"storesDiffContent"`
	StoresFileContent                                       bool `json:"storesFileContent"`
	StoresStdoutStderr                                      bool `json:"storesStdoutStderr"`
}

type ACPPromptTurnRunRegistryRetentionPolicy struct{}

func NewACPPromptTurnRunRegistryRetentionPolicy() ACPPromptTurnRunRegistryRetentionPolicy {
	return ACPPromptTurnRunRegistryRetentionPolicy{}
}

func (g ACPPromptTurnRunRegistryRetentionPolicy) Evaluate(request ACPPromptTurnRunRegistryRetentionPolicyRequest) (ACPPromptTurnRunRegistryRetentionPolicyReport, error) {
	parent, err := NewACPPromptTurnRunRegistryCleanupAudit().Evaluate(acpRequestAs[ACPPromptTurnRunRegistryCleanupAuditRequest](request))
	if err != nil {
		return ACPPromptTurnRunRegistryRetentionPolicyReport{}, err
	}
	parentInfo := acpParentInfoFromReport(parent, "PromptTurnRunRegistryCleanupAudit")
	extraStrings, extraInts := acpParentExtras("RunRegistryCleanupAuditReadiness", "RunRegistryCleanupAuditBlockedReasonCount", "RunRegistryCleanupAuditCheckCount", parentInfo)
	var report ACPPromptTurnRunRegistryRetentionPolicyReport
	spec := acpGateReportSpec{
		mode:             "non_executing_prompt_turn_run_registry_retention_policy",
		fieldPrefix:      "PromptTurnRunRegistryRetentionPolicy",
		reasonPrefix:     "prompt_turn_run_registry_retention_policy",
		phrase:           "prompt turn run registry retention policy",
		blockedReadiness: "prompt_turn_run_registry_retention_policy_blocked",
		readyReadiness:   "prompt_turn_run_registry_retention_policy_ready",
		checkSliceField:  "PromptTurnRunRegistryRetentionPolicyChecks",
		checkCount:       47,
		conditions: acpStandardGateConditions(request, parentInfo,
			"prompt_turn_run_registry_cleanup_audit", "prompt_turn_run_registry_retention_policy_cleanup_audit_not_ready", "PromptTurnRunRegistryRetentionPolicyCleanupAuditReady",
			"prompt_turn_run_registry_retention_policy_switch", "PromptTurnRunRegistryRetentionPolicySwitchEnabled", "prompt_turn_run_registry_retention_policy_switch_disabled",
			acpReadyFieldSpec{"prompt_turn_run_registry_retention_policy", "PromptTurnRunRegistryRetentionPolicyReady", "prompt_turn_run_registry_retention_policy_not_ready", []string{"PromptTurnRunRegistryRetentionPolicyPolicyReady"}},
		),
		dangers: []acpGateDanger{
			acpDanger(request, "ModelRunnerStartEnabled", "prompt_turn_run_registry_retention_policy"),
			acpDanger(request, "ToolRunnerStartEnabled", "prompt_turn_run_registry_retention_policy"),
			acpPayloadStorageDanger("PromptTurnRunRegistryRetentionPolicyPayloadStorageEnabled", "prompt_turn_run_registry_retention_policy"),
		},
		extraStrings: extraStrings,
		extraInts:    extraInts,
	}
	spec.conditions = append(spec.conditions,
		acpReadyCondition(request, "prompt_turn_run_registry_retention_envelope", "PromptTurnRunRegistryRetentionEnvelopeReady", "prompt_turn_run_registry_retention_envelope_not_ready", "PromptTurnRunRegistryRetentionPolicyEnvelopeReady"),
		acpReadyCondition(request, "prompt_turn_run_registry_local_retention_boundary", "PromptTurnRunRegistryLocalRetentionBoundaryReady", "prompt_turn_run_registry_local_retention_boundary_not_ready"),
		acpReadyCondition(request, "prompt_turn_run_registry_retention_audit_summary", "PromptTurnRunRegistryRetentionAuditSummaryReady", "prompt_turn_run_registry_retention_audit_summary_not_ready"),
		acpReadyCondition(request, "prompt_turn_run_registry_retention_redaction", "PromptTurnRunRegistryRetentionRedactionReady", "prompt_turn_run_registry_retention_redaction_not_ready"),
	)
	if err := buildACPNonExecutingGateReport(&report, request, spec); err != nil {
		return ACPPromptTurnRunRegistryRetentionPolicyReport{}, err
	}
	return report, nil
}

func (s *Server) NewPromptTurnRunRegistryRetentionPolicyReport(request ACPPromptTurnRunRegistryRetentionPolicyRequest) (ACPPromptTurnRunRegistryRetentionPolicyReport, error) {
	sessionID := strings.TrimSpace(request.SessionID)
	if sessionID != "" && !s.hasSession(sessionID) {
		return ACPPromptTurnRunRegistryRetentionPolicyReport{}, errors.New("sessionId is unknown")
	}
	if sessionID != "" && strings.TrimSpace(request.AdapterRunID) != "" {
		s.mu.Lock()
		run, ok := s.activeRuns[sessionID]
		s.mu.Unlock()
		if !ok || run.ID != sanitizeUpdateIdentifier(request.AdapterRunID) {
			return ACPPromptTurnRunRegistryRetentionPolicyReport{}, errors.New("adapterRunId does not match active prompt run")
		}
	}
	return NewACPPromptTurnRunRegistryRetentionPolicy().Evaluate(request)
}
