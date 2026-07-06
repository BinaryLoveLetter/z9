package acp

import (
	"errors"
	"strings"
)

type ACPPromptTurnRunRegistryRetentionExpiryReviewRequest struct {
	ACPPromptTurnRunRegistryRetentionPolicyRequest
	PromptTurnRunRegistryRetentionExpiryReviewSwitchEnabled         bool
	PromptTurnRunRegistryRetentionExpiryReviewReady                 bool
	PromptTurnRunRegistryRetentionExpiryEnvelopeReady               bool
	PromptTurnRunRegistryRetentionExpiryBoundaryReady               bool
	PromptTurnRunRegistryRetentionExpiryAuditReady                  bool
	PromptTurnRunRegistryRetentionExpiryRedactionReady              bool
	PromptTurnRunRegistryRetentionExpiryReviewPayloadStorageEnabled bool
}

type ACPPromptTurnRunRegistryRetentionExpiryReviewCheck struct {
	Condition                                        string `json:"condition"`
	RequiredState                                    string `json:"requiredState"`
	ActualState                                      string `json:"actualState"`
	Ready                                            bool   `json:"ready"`
	BlocksPromptTurnRunRegistryRetentionExpiryReview bool   `json:"blocksPromptTurnRunRegistryRetentionExpiryReview"`
	BlockedReason                                    string `json:"blockedReason,omitempty"`
}

type ACPPromptTurnRunRegistryRetentionExpiryReviewMeta struct {
	PromptTurnRunRegistryRetentionExpiryReviewMode                     string `json:"promptTurnRunRegistryRetentionExpiryReviewMode,omitempty"`
	PromptTurnRunRegistryRetentionExpiryReviewReady                    bool   `json:"promptTurnRunRegistryRetentionExpiryReviewReady"`
	PromptTurnRunRegistryRetentionExpiryReviewSkeleton                 bool   `json:"promptTurnRunRegistryRetentionExpiryReviewSkeleton"`
	PromptTurnRunRegistryRetentionExpiryReviewAllowed                  bool   `json:"promptTurnRunRegistryRetentionExpiryReviewAllowed"`
	PromptTurnRunRegistryRetentionExpiryReviewMethodCallable           bool   `json:"promptTurnRunRegistryRetentionExpiryReviewMethodCallable"`
	PromptTurnRunRegistryRetentionExpiryReviewEvaluatesRetentionPolicy bool   `json:"promptTurnRunRegistryRetentionExpiryReviewEvaluatesRetentionPolicy"`
	PromptTurnRunRegistryRetentionExpiryReviewRetentionPolicyReady     bool   `json:"promptTurnRunRegistryRetentionExpiryReviewRetentionPolicyReady"`
	PromptTurnRunRegistryRetentionExpiryReviewSwitchEnabled            bool   `json:"promptTurnRunRegistryRetentionExpiryReviewSwitchEnabled"`
	PromptTurnRunRegistryRetentionExpiryReviewKillSwitchDisengaged     bool   `json:"promptTurnRunRegistryRetentionExpiryReviewKillSwitchDisengaged"`
	PromptTurnRunRegistryRetentionExpiryReviewPolicyReady              bool   `json:"promptTurnRunRegistryRetentionExpiryReviewPolicyReady"`
	PromptTurnRunRegistryRetentionExpiryEnvelopeReady                  bool   `json:"promptTurnRunRegistryRetentionExpiryEnvelopeReady"`
	PromptTurnRunRegistryRetentionExpiryBoundaryReady                  bool   `json:"promptTurnRunRegistryRetentionExpiryBoundaryReady"`
	PromptTurnRunRegistryRetentionExpiryAuditReady                     bool   `json:"promptTurnRunRegistryRetentionExpiryAuditReady"`
	PromptTurnRunRegistryRetentionExpiryRedactionReady                 bool   `json:"promptTurnRunRegistryRetentionExpiryRedactionReady"`
	PromptTurnRunRegistryRetentionExpiryReviewRemoteEndpointClosed     bool   `json:"promptTurnRunRegistryRetentionExpiryReviewRemoteEndpointClosed"`
	PromptTurnRunRegistryRetentionExpiryReviewNoStorePolicyReady       bool   `json:"promptTurnRunRegistryRetentionExpiryReviewNoStorePolicyReady"`
	PromptTurnRunRegistryRetentionExpiryReviewBlockedReasonCount       int    `json:"promptTurnRunRegistryRetentionExpiryReviewBlockedReasonCount"`
	PromptTurnRunRegistryRetentionExpiryReviewCheckCount               int    `json:"promptTurnRunRegistryRetentionExpiryReviewCheckCount"`
	PromptTurnRunRegistryRetentionExpiryReviewSummaryCount             int    `json:"promptTurnRunRegistryRetentionExpiryReviewSummaryCount"`
	PromptTurnRunRegistryRetentionExpiryReviewCallsAdapter             bool   `json:"promptTurnRunRegistryRetentionExpiryReviewCallsAdapter"`
	PromptTurnRunRegistryRetentionExpiryReviewConsumesAdapterResult    bool   `json:"promptTurnRunRegistryRetentionExpiryReviewConsumesAdapterResult"`
	PromptTurnRunRegistryRetentionExpiryReviewStartsRunner             bool   `json:"promptTurnRunRegistryRetentionExpiryReviewStartsRunner"`
	PromptTurnRunRegistryRetentionExpiryReviewPassesControl            bool   `json:"promptTurnRunRegistryRetentionExpiryReviewPassesControl"`
	PromptTurnRunRegistryRetentionExpiryReviewCallsModelRunner         bool   `json:"promptTurnRunRegistryRetentionExpiryReviewCallsModelRunner"`
	PromptTurnRunRegistryRetentionExpiryReviewCallsToolRunner          bool   `json:"promptTurnRunRegistryRetentionExpiryReviewCallsToolRunner"`
	PromptTurnRunRegistryRetentionExpiryReviewStartsModelRunner        bool   `json:"promptTurnRunRegistryRetentionExpiryReviewStartsModelRunner"`
	PromptTurnRunRegistryRetentionExpiryReviewStartsToolRunner         bool   `json:"promptTurnRunRegistryRetentionExpiryReviewStartsToolRunner"`
	PromptTurnRunRegistryRetentionExpiryReviewFlushesPendingResponse   bool   `json:"promptTurnRunRegistryRetentionExpiryReviewFlushesPendingResponse"`
	PromptTurnRunRegistryRetentionExpiryReviewCompletesPrompt          bool   `json:"promptTurnRunRegistryRetentionExpiryReviewCompletesPrompt"`
	PromptTurnRunRegistryRetentionExpiryReviewDispatchesClientResponse bool   `json:"promptTurnRunRegistryRetentionExpiryReviewDispatchesClientResponse"`
	PromptTurnRunRegistryRetentionExpiryReviewClosesRunRegistry        bool   `json:"promptTurnRunRegistryRetentionExpiryReviewClosesRunRegistry"`
	PromptTurnRunRegistryRetentionExpiryReviewCleansRunRegistry        bool   `json:"promptTurnRunRegistryRetentionExpiryReviewCleansRunRegistry"`
	PromptTurnRunRegistryRetentionExpiryReviewAppliesRetention         bool   `json:"promptTurnRunRegistryRetentionExpiryReviewAppliesRetention"`
	PromptTurnRunRegistryRetentionExpiryReviewDeletesExpiredEntries    bool   `json:"promptTurnRunRegistryRetentionExpiryReviewDeletesExpiredEntries"`
	EmitsPromptTurnRunRegistryRetentionExpiryReviewContent             bool   `json:"emitsPromptTurnRunRegistryRetentionExpiryReviewContent"`
	StoresPromptTurnRunRegistryRetentionExpiryReviewPayload            bool   `json:"storesPromptTurnRunRegistryRetentionExpiryReviewPayload"`
}

type ACPPromptTurnRunRegistryRetentionExpiryReviewReport struct {
	Mode                                             string                                               `json:"mode"`
	SessionID                                        string                                               `json:"sessionId,omitempty"`
	AdapterRunID                                     string                                               `json:"adapterRunId,omitempty"`
	Source                                           string                                               `json:"source"`
	StopReason                                       string                                               `json:"stopReason"`
	Readiness                                        string                                               `json:"readiness"`
	Ready                                            bool                                                 `json:"ready"`
	SafeSummary                                      string                                               `json:"safeSummary"`
	BlockedReasons                                   []string                                             `json:"blockedReasons"`
	PromptTurnRunRegistryRetentionExpiryReviewChecks []ACPPromptTurnRunRegistryRetentionExpiryReviewCheck `json:"promptTurnRunRegistryRetentionExpiryReviewChecks"`
	RunRegistryRetentionPolicyReadiness              string                                               `json:"runRegistryRetentionPolicyReadiness"`
	RunRegistryRetentionPolicyBlockedReasonCount     int                                                  `json:"runRegistryRetentionPolicyBlockedReasonCount"`
	RunRegistryRetentionPolicyCheckCount             int                                                  `json:"runRegistryRetentionPolicyCheckCount"`
	KillSwitchState                                  string                                               `json:"killSwitchState"`
	KillSwitchEngaged                                bool                                                 `json:"killSwitchEngaged"`
	RemoteEndpointClosed                             bool                                                 `json:"remoteEndpointClosed"`
	MaxTurnRequests                                  int                                                  `json:"maxTurnRequests"`
	ToolCallBudget                                   int                                                  `json:"toolCallBudget"`
	EventCount                                       int                                                  `json:"eventCount"`
	PendingUpdateCount                               int                                                  `json:"pendingUpdateCount"`
	PendingPermissionRequestCount                    int                                                  `json:"pendingPermissionRequestCount"`
	ACPPromptTurnRunRegistryRetentionExpiryReviewMeta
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
	StoresToolOutput                                        bool `json:"storesToolOutput"`
	StoresRawInput                                          bool `json:"storesRawInput"`
	StoresRawOutput                                         bool `json:"storesRawOutput"`
	StoresUsageCost                                         bool `json:"storesUsageCost"`
	StoresDiffContent                                       bool `json:"storesDiffContent"`
	StoresFileContent                                       bool `json:"storesFileContent"`
	StoresStdoutStderr                                      bool `json:"storesStdoutStderr"`
}

type ACPPromptTurnRunRegistryRetentionExpiryReview struct{}

func NewACPPromptTurnRunRegistryRetentionExpiryReview() ACPPromptTurnRunRegistryRetentionExpiryReview {
	return ACPPromptTurnRunRegistryRetentionExpiryReview{}
}

func (g ACPPromptTurnRunRegistryRetentionExpiryReview) Evaluate(request ACPPromptTurnRunRegistryRetentionExpiryReviewRequest) (ACPPromptTurnRunRegistryRetentionExpiryReviewReport, error) {
	parent, err := NewACPPromptTurnRunRegistryRetentionPolicy().Evaluate(acpRequestAs[ACPPromptTurnRunRegistryRetentionPolicyRequest](request))
	if err != nil {
		return ACPPromptTurnRunRegistryRetentionExpiryReviewReport{}, err
	}
	parentInfo := acpParentInfoFromReport(parent, "PromptTurnRunRegistryRetentionPolicy")
	extraStrings, extraInts := acpParentExtras("RunRegistryRetentionPolicyReadiness", "RunRegistryRetentionPolicyBlockedReasonCount", "RunRegistryRetentionPolicyCheckCount", parentInfo)
	var report ACPPromptTurnRunRegistryRetentionExpiryReviewReport
	spec := acpGateReportSpec{
		mode:             "non_executing_prompt_turn_run_registry_retention_expiry_review",
		fieldPrefix:      "PromptTurnRunRegistryRetentionExpiryReview",
		reasonPrefix:     "prompt_turn_run_registry_retention_expiry_review",
		phrase:           "prompt turn run registry retention expiry review",
		blockedReadiness: "prompt_turn_run_registry_retention_expiry_review_blocked",
		readyReadiness:   "prompt_turn_run_registry_retention_expiry_review_ready",
		checkSliceField:  "PromptTurnRunRegistryRetentionExpiryReviewChecks",
		checkCount:       48,
		conditions: acpStandardGateConditions(request, parentInfo,
			"prompt_turn_run_registry_retention_policy", "prompt_turn_run_registry_retention_expiry_review_retention_policy_not_ready", "PromptTurnRunRegistryRetentionExpiryReviewRetentionPolicyReady",
			"prompt_turn_run_registry_retention_expiry_review_switch", "PromptTurnRunRegistryRetentionExpiryReviewSwitchEnabled", "prompt_turn_run_registry_retention_expiry_review_switch_disabled",
			acpReadyFieldSpec{"prompt_turn_run_registry_retention_expiry_review", "PromptTurnRunRegistryRetentionExpiryReviewReady", "prompt_turn_run_registry_retention_expiry_review_not_ready", []string{"PromptTurnRunRegistryRetentionExpiryReviewPolicyReady"}},
			acpReadyFieldSpec{"prompt_turn_run_registry_retention_expiry_envelope", "PromptTurnRunRegistryRetentionExpiryEnvelopeReady", "prompt_turn_run_registry_retention_expiry_review_envelope_not_ready", nil},
			acpReadyFieldSpec{"prompt_turn_run_registry_retention_expiry_boundary", "PromptTurnRunRegistryRetentionExpiryBoundaryReady", "prompt_turn_run_registry_retention_expiry_review_boundary_not_ready", nil},
			acpReadyFieldSpec{"prompt_turn_run_registry_retention_expiry_audit", "PromptTurnRunRegistryRetentionExpiryAuditReady", "prompt_turn_run_registry_retention_expiry_review_audit_not_ready", nil},
			acpReadyFieldSpec{"prompt_turn_run_registry_retention_expiry_redaction", "PromptTurnRunRegistryRetentionExpiryRedactionReady", "prompt_turn_run_registry_retention_expiry_review_redaction_not_ready", nil},
		),
		dangers: []acpGateDanger{
			acpDanger(request, "ModelRunnerStartEnabled", "prompt_turn_run_registry_retention_expiry_review"),
			acpDanger(request, "ToolRunnerStartEnabled", "prompt_turn_run_registry_retention_expiry_review"),
			acpPayloadStorageDanger("PromptTurnRunRegistryRetentionExpiryReviewPayloadStorageEnabled", "prompt_turn_run_registry_retention_expiry_review"),
		},
		extraStrings: extraStrings,
		extraInts:    extraInts,
	}
	if err := buildACPNonExecutingGateReport(&report, request, spec); err != nil {
		return ACPPromptTurnRunRegistryRetentionExpiryReviewReport{}, err
	}
	return report, nil
}

func (s *Server) NewPromptTurnRunRegistryRetentionExpiryReviewReport(request ACPPromptTurnRunRegistryRetentionExpiryReviewRequest) (ACPPromptTurnRunRegistryRetentionExpiryReviewReport, error) {
	sessionID := strings.TrimSpace(request.SessionID)
	if sessionID != "" && !s.hasSession(sessionID) {
		return ACPPromptTurnRunRegistryRetentionExpiryReviewReport{}, errors.New("sessionId is unknown")
	}
	if sessionID != "" && strings.TrimSpace(request.AdapterRunID) != "" {
		s.mu.Lock()
		run, ok := s.activeRuns[sessionID]
		s.mu.Unlock()
		if !ok || run.ID != sanitizeUpdateIdentifier(request.AdapterRunID) {
			return ACPPromptTurnRunRegistryRetentionExpiryReviewReport{}, errors.New("adapterRunId does not match active prompt run")
		}
	}
	return NewACPPromptTurnRunRegistryRetentionExpiryReview().Evaluate(request)
}
