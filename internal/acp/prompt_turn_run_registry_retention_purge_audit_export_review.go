package acp

import (
	"errors"
	"strings"
)

type ACPPromptTurnRunRegistryRetentionPurgeAuditExportReviewRequest struct {
	ACPPromptTurnRunRegistryRetentionPurgeAuditExportRequest
	PromptTurnRunRegistryRetentionPurgeAuditExportReviewSwitchEnabled         bool
	PromptTurnRunRegistryRetentionPurgeAuditExportReviewReady                 bool
	PromptTurnRunRegistryRetentionPurgeAuditExportReviewEnvelopeReady         bool
	PromptTurnRunRegistryRetentionPurgeAuditExportReviewBoundaryReady         bool
	PromptTurnRunRegistryRetentionPurgeAuditExportReviewRecordReady           bool
	PromptTurnRunRegistryRetentionPurgeAuditExportReviewRedactionReady        bool
	PromptTurnRunRegistryRetentionPurgeAuditExportReviewPayloadStorageEnabled bool
}

type ACPPromptTurnRunRegistryRetentionPurgeAuditExportReviewCheck struct {
	Condition                                                  string `json:"condition"`
	RequiredState                                              string `json:"requiredState"`
	ActualState                                                string `json:"actualState"`
	Ready                                                      bool   `json:"ready"`
	BlocksPromptTurnRunRegistryRetentionPurgeAuditExportReview bool   `json:"blocksPromptTurnRunRegistryRetentionPurgeAuditExportReview"`
	BlockedReason                                              string `json:"blockedReason,omitempty"`
}

type ACPPromptTurnRunRegistryRetentionPurgeAuditExportReviewMeta struct {
	PromptTurnRunRegistryRetentionPurgeAuditExportReviewMode                      string `json:"promptTurnRunRegistryRetentionPurgeAuditExportReviewMode,omitempty"`
	PromptTurnRunRegistryRetentionPurgeAuditExportReviewReady                     bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportReviewReady"`
	PromptTurnRunRegistryRetentionPurgeAuditExportReviewSkeleton                  bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportReviewSkeleton"`
	PromptTurnRunRegistryRetentionPurgeAuditExportReviewAllowed                   bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportReviewAllowed"`
	PromptTurnRunRegistryRetentionPurgeAuditExportReviewMethodCallable            bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportReviewMethodCallable"`
	PromptTurnRunRegistryRetentionPurgeAuditExportReviewEvaluatesPurgeAuditExport bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportReviewEvaluatesPurgeAuditExport"`
	PromptTurnRunRegistryRetentionPurgeAuditExportReviewPurgeAuditExportReady     bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportReviewPurgeAuditExportReady"`
	PromptTurnRunRegistryRetentionPurgeAuditExportReviewSwitchEnabled             bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportReviewSwitchEnabled"`
	PromptTurnRunRegistryRetentionPurgeAuditExportReviewKillSwitchDisengaged      bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportReviewKillSwitchDisengaged"`
	PromptTurnRunRegistryRetentionPurgeAuditExportReviewPolicyReady               bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportReviewPolicyReady"`
	PromptTurnRunRegistryRetentionPurgeAuditExportReviewEnvelopeReady             bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportReviewEnvelopeReady"`
	PromptTurnRunRegistryRetentionPurgeAuditExportReviewBoundaryReady             bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportReviewBoundaryReady"`
	PromptTurnRunRegistryRetentionPurgeAuditExportReviewRecordReady               bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportReviewRecordReady"`
	PromptTurnRunRegistryRetentionPurgeAuditExportReviewRedactionReady            bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportReviewRedactionReady"`
	PromptTurnRunRegistryRetentionPurgeAuditExportReviewRemoteEndpointClosed      bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportReviewRemoteEndpointClosed"`
	PromptTurnRunRegistryRetentionPurgeAuditExportReviewNoStorePolicyReady        bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportReviewNoStorePolicyReady"`
	PromptTurnRunRegistryRetentionPurgeAuditExportReviewBlockedReasonCount        int    `json:"promptTurnRunRegistryRetentionPurgeAuditExportReviewBlockedReasonCount"`
	PromptTurnRunRegistryRetentionPurgeAuditExportReviewCheckCount                int    `json:"promptTurnRunRegistryRetentionPurgeAuditExportReviewCheckCount"`
	PromptTurnRunRegistryRetentionPurgeAuditExportReviewSummaryCount              int    `json:"promptTurnRunRegistryRetentionPurgeAuditExportReviewSummaryCount"`
	PromptTurnRunRegistryRetentionPurgeAuditExportReviewCallsAdapter              bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportReviewCallsAdapter"`
	PromptTurnRunRegistryRetentionPurgeAuditExportReviewConsumesAdapterResult     bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportReviewConsumesAdapterResult"`
	PromptTurnRunRegistryRetentionPurgeAuditExportReviewStartsRunner              bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportReviewStartsRunner"`
	PromptTurnRunRegistryRetentionPurgeAuditExportReviewPassesControl             bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportReviewPassesControl"`
	PromptTurnRunRegistryRetentionPurgeAuditExportReviewCallsModelRunner          bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportReviewCallsModelRunner"`
	PromptTurnRunRegistryRetentionPurgeAuditExportReviewCallsToolRunner           bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportReviewCallsToolRunner"`
	PromptTurnRunRegistryRetentionPurgeAuditExportReviewStartsModelRunner         bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportReviewStartsModelRunner"`
	PromptTurnRunRegistryRetentionPurgeAuditExportReviewStartsToolRunner          bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportReviewStartsToolRunner"`
	PromptTurnRunRegistryRetentionPurgeAuditExportReviewFlushesPendingResponse    bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportReviewFlushesPendingResponse"`
	PromptTurnRunRegistryRetentionPurgeAuditExportReviewCompletesPrompt           bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportReviewCompletesPrompt"`
	PromptTurnRunRegistryRetentionPurgeAuditExportReviewDispatchesClientResponse  bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportReviewDispatchesClientResponse"`
	PromptTurnRunRegistryRetentionPurgeAuditExportReviewClosesRunRegistry         bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportReviewClosesRunRegistry"`
	PromptTurnRunRegistryRetentionPurgeAuditExportReviewCleansRunRegistry         bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportReviewCleansRunRegistry"`
	PromptTurnRunRegistryRetentionPurgeAuditExportReviewAppliesRetention          bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportReviewAppliesRetention"`
	PromptTurnRunRegistryRetentionPurgeAuditExportReviewDeletesExpiredEntries     bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportReviewDeletesExpiredEntries"`
	EmitsPromptTurnRunRegistryRetentionPurgeAuditExportReviewContent              bool   `json:"emitsPromptTurnRunRegistryRetentionPurgeAuditExportReviewContent"`
	StoresPromptTurnRunRegistryRetentionPurgeAuditExportReviewPayload             bool   `json:"storesPromptTurnRunRegistryRetentionPurgeAuditExportReviewPayload"`
}

type ACPPromptTurnRunRegistryRetentionPurgeAuditExportReviewReport struct {
	Mode                                                       string                                                         `json:"mode"`
	SessionID                                                  string                                                         `json:"sessionId,omitempty"`
	AdapterRunID                                               string                                                         `json:"adapterRunId,omitempty"`
	Source                                                     string                                                         `json:"source"`
	StopReason                                                 string                                                         `json:"stopReason"`
	Readiness                                                  string                                                         `json:"readiness"`
	Ready                                                      bool                                                           `json:"ready"`
	SafeSummary                                                string                                                         `json:"safeSummary"`
	BlockedReasons                                             []string                                                       `json:"blockedReasons"`
	PromptTurnRunRegistryRetentionPurgeAuditExportReviewChecks []ACPPromptTurnRunRegistryRetentionPurgeAuditExportReviewCheck `json:"promptTurnRunRegistryRetentionPurgeAuditExportReviewChecks"`
	RunRegistryRetentionPurgeAuditExportReadiness              string                                                         `json:"runRegistryRetentionPurgeAuditExportReadiness"`
	RunRegistryRetentionPurgeAuditExportBlockedReasonCount     int                                                            `json:"runRegistryRetentionPurgeAuditExportBlockedReasonCount"`
	RunRegistryRetentionPurgeAuditExportCheckCount             int                                                            `json:"runRegistryRetentionPurgeAuditExportCheckCount"`
	KillSwitchState                                            string                                                         `json:"killSwitchState"`
	KillSwitchEngaged                                          bool                                                           `json:"killSwitchEngaged"`
	RemoteEndpointClosed                                       bool                                                           `json:"remoteEndpointClosed"`
	MaxTurnRequests                                            int                                                            `json:"maxTurnRequests"`
	ToolCallBudget                                             int                                                            `json:"toolCallBudget"`
	EventCount                                                 int                                                            `json:"eventCount"`
	PendingUpdateCount                                         int                                                            `json:"pendingUpdateCount"`
	PendingPermissionRequestCount                              int                                                            `json:"pendingPermissionRequestCount"`
	ACPPromptTurnRunRegistryRetentionPurgeAuditExportReviewMeta
	CallsAdapter                                                      bool `json:"callsAdapter"`
	ConsumesAdapterResult                                             bool `json:"consumesAdapterResult"`
	CallsModelRunner                                                  bool `json:"callsModelRunner"`
	CallsToolRunner                                                   bool `json:"callsToolRunner"`
	StartsModelRunner                                                 bool `json:"startsModelRunner"`
	StartsToolRunner                                                  bool `json:"startsToolRunner"`
	ModelExecutionStartEnabled                                        bool `json:"modelExecutionStartEnabled"`
	ToolExecutionStartEnabled                                         bool `json:"toolExecutionStartEnabled"`
	Redacted                                                          bool `json:"redacted"`
	ExecutesPrompt                                                    bool `json:"executesPrompt"`
	ExecutesTools                                                     bool `json:"executesTools"`
	WritesFiles                                                       bool `json:"writesFiles"`
	StoresPromptContent                                               bool `json:"storesPromptContent"`
	StoresMessageBody                                                 bool `json:"storesMessageBody"`
	StoresEventData                                                   bool `json:"storesEventData"`
	StoresAuditInput                                                  bool `json:"storesAuditInput"`
	StoresRunnerInput                                                 bool `json:"storesRunnerInput"`
	StoresModelInput                                                  bool `json:"storesModelInput"`
	StoresToolInput                                                   bool `json:"storesToolInput"`
	StoresExecutionHandoffPayload                                     bool `json:"storesExecutionHandoffPayload"`
	StoresExecutionBudget                                             bool `json:"storesExecutionBudget"`
	StoresRunnerEventPayload                                          bool `json:"storesRunnerEventPayload"`
	StoresModelRunnerEventPayload                                     bool `json:"storesModelRunnerEventPayload"`
	StoresToolRunnerEventPayload                                      bool `json:"storesToolRunnerEventPayload"`
	StoresStopReasonPayload                                           bool `json:"storesStopReasonPayload"`
	StoresFinalResponsePayload                                        bool `json:"storesFinalResponsePayload"`
	StoresRunnerExecutionPayload                                      bool `json:"storesRunnerExecutionPayload"`
	StoresPromptRunnerActivationPayload                               bool `json:"storesPromptRunnerActivationPayload"`
	StoresPromptRunnerActivationAuditPayload                          bool `json:"storesPromptRunnerActivationAuditPayload"`
	StoresPromptRunnerActivationKillSwitchBindingPayload              bool `json:"storesPromptRunnerActivationKillSwitchBindingPayload"`
	StoresPromptRunnerActivationReadinessMatrixPayload                bool `json:"storesPromptRunnerActivationReadinessMatrixPayload"`
	StoresPromptRunnerActivationDryRunUnlockPolicyPayload             bool `json:"storesPromptRunnerActivationDryRunUnlockPolicyPayload"`
	StoresPromptRunnerActivationImplementationEntryPayload            bool `json:"storesPromptRunnerActivationImplementationEntryPayload"`
	StoresPromptRunnerNoOpActivationHarnessPayload                    bool `json:"storesPromptRunnerNoOpActivationHarnessPayload"`
	StoresPromptRunnerNoOpEventUpdateBridgePayload                    bool `json:"storesPromptRunnerNoOpEventUpdateBridgePayload"`
	StoresPromptRunnerNoOpResponseFlushBridgePayload                  bool `json:"storesPromptRunnerNoOpResponseFlushBridgePayload"`
	StoresPromptRunnerRealRunReadinessReviewPayload                   bool `json:"storesPromptRunnerRealRunReadinessReviewPayload"`
	StoresPromptRunnerRealRunActivationRehearsalGatePayload           bool `json:"storesPromptRunnerRealRunActivationRehearsalGatePayload"`
	StoresPromptRunnerOperatorEnablementChecklistPayload              bool `json:"storesPromptRunnerOperatorEnablementChecklistPayload"`
	StoresPromptRunnerControlledActivationEntryPayload                bool `json:"storesPromptRunnerControlledActivationEntryPayload"`
	StoresPromptRunnerAdapterWiringProofPayload                       bool `json:"storesPromptRunnerAdapterWiringProofPayload"`
	StoresPromptRunnerAdapterInvocationQuarantinePayload              bool `json:"storesPromptRunnerAdapterInvocationQuarantinePayload"`
	StoresPromptRunnerAdapterResultQuarantinePayload                  bool `json:"storesPromptRunnerAdapterResultQuarantinePayload"`
	StoresPromptRunnerResponseDispatchQuarantinePayload               bool `json:"storesPromptRunnerResponseDispatchQuarantinePayload"`
	StoresPromptTurnCompletionQuarantinePayload                       bool `json:"storesPromptTurnCompletionQuarantinePayload"`
	StoresPromptTurnFinalResponseHandoffPayload                       bool `json:"storesPromptTurnFinalResponseHandoffPayload"`
	StoresPromptTurnResponseCommitQuarantinePayload                   bool `json:"storesPromptTurnResponseCommitQuarantinePayload"`
	StoresPromptTurnTerminalResponseDeliveryPayload                   bool `json:"storesPromptTurnTerminalResponseDeliveryPayload"`
	StoresPromptTurnCompletionStateCommitPayload                      bool `json:"storesPromptTurnCompletionStateCommitPayload"`
	StoresPromptTurnLifecycleClosePayload                             bool `json:"storesPromptTurnLifecycleClosePayload"`
	StoresPromptTurnRunRegistryFinalizerPayload                       bool `json:"storesPromptTurnRunRegistryFinalizerPayload"`
	StoresPromptTurnRunRegistryCloseCommitPayload                     bool `json:"storesPromptTurnRunRegistryCloseCommitPayload"`
	StoresPromptTurnRunRegistryCleanupAuditPayload                    bool `json:"storesPromptTurnRunRegistryCleanupAuditPayload"`
	StoresPromptTurnRunRegistryRetentionPolicyPayload                 bool `json:"storesPromptTurnRunRegistryRetentionPolicyPayload"`
	StoresPromptTurnRunRegistryRetentionExpiryReviewPayload           bool `json:"storesPromptTurnRunRegistryRetentionExpiryReviewPayload"`
	StoresPromptTurnRunRegistryRetentionPurgeRehearsalPayload         bool `json:"storesPromptTurnRunRegistryRetentionPurgeRehearsalPayload"`
	StoresPromptTurnRunRegistryRetentionPurgeCommitPayload            bool `json:"storesPromptTurnRunRegistryRetentionPurgeCommitPayload"`
	StoresPromptTurnRunRegistryRetentionPurgeAuditTrailPayload        bool `json:"storesPromptTurnRunRegistryRetentionPurgeAuditTrailPayload"`
	StoresPromptTurnRunRegistryRetentionPurgeAuditExportPayload       bool `json:"storesPromptTurnRunRegistryRetentionPurgeAuditExportPayload"`
	StoresPromptTurnRunRegistryRetentionPurgeAuditExportReviewPayload bool `json:"storesPromptTurnRunRegistryRetentionPurgeAuditExportReviewPayload"`
	StoresToolOutput                                                  bool `json:"storesToolOutput"`
	StoresRawInput                                                    bool `json:"storesRawInput"`
	StoresRawOutput                                                   bool `json:"storesRawOutput"`
	StoresUsageCost                                                   bool `json:"storesUsageCost"`
	StoresDiffContent                                                 bool `json:"storesDiffContent"`
	StoresFileContent                                                 bool `json:"storesFileContent"`
	StoresStdoutStderr                                                bool `json:"storesStdoutStderr"`
}

type ACPPromptTurnRunRegistryRetentionPurgeAuditExportReview struct{}

func NewACPPromptTurnRunRegistryRetentionPurgeAuditExportReview() ACPPromptTurnRunRegistryRetentionPurgeAuditExportReview {
	return ACPPromptTurnRunRegistryRetentionPurgeAuditExportReview{}
}

func (g ACPPromptTurnRunRegistryRetentionPurgeAuditExportReview) Evaluate(request ACPPromptTurnRunRegistryRetentionPurgeAuditExportReviewRequest) (ACPPromptTurnRunRegistryRetentionPurgeAuditExportReviewReport, error) {
	parent, err := NewACPPromptTurnRunRegistryRetentionPurgeAuditExport().Evaluate(acpRequestAs[ACPPromptTurnRunRegistryRetentionPurgeAuditExportRequest](request))
	if err != nil {
		return ACPPromptTurnRunRegistryRetentionPurgeAuditExportReviewReport{}, err
	}
	parentInfo := acpParentInfoFromReport(parent, "PromptTurnRunRegistryRetentionPurgeAuditExport")
	var report ACPPromptTurnRunRegistryRetentionPurgeAuditExportReviewReport
	err = buildACPRunRegistryReviewReport(&report, request, parentInfo,
		"RunRegistryRetentionPurgeAuditExportReadiness", "RunRegistryRetentionPurgeAuditExportBlockedReasonCount", "RunRegistryRetentionPurgeAuditExportCheckCount",
		"prompt_turn_run_registry_retention_purge_audit_export", "prompt_turn_run_registry_retention_purge_audit_export_review_audit_export_not_ready", "PromptTurnRunRegistryRetentionPurgeAuditExportReviewPurgeAuditExportReady",
		"non_executing_prompt_turn_run_registry_retention_purge_audit_export_review", "PromptTurnRunRegistryRetentionPurgeAuditExportReview", "prompt_turn_run_registry_retention_purge_audit_export_review", "prompt turn run registry retention purge audit export review",
		"prompt_turn_run_registry_retention_purge_audit_export_review_blocked", "prompt_turn_run_registry_retention_purge_audit_export_review_ready", "PromptTurnRunRegistryRetentionPurgeAuditExportReviewChecks", 53,
		"PromptTurnRunRegistryRetentionPurgeAuditExportReviewSwitchEnabled", "PromptTurnRunRegistryRetentionPurgeAuditExportReviewReady", "PromptTurnRunRegistryRetentionPurgeAuditExportReviewEnvelopeReady", "PromptTurnRunRegistryRetentionPurgeAuditExportReviewBoundaryReady", "PromptTurnRunRegistryRetentionPurgeAuditExportReviewRecordReady", "PromptTurnRunRegistryRetentionPurgeAuditExportReviewRedactionReady", "PromptTurnRunRegistryRetentionPurgeAuditExportReviewPayloadStorageEnabled")
	if err != nil {
		return ACPPromptTurnRunRegistryRetentionPurgeAuditExportReviewReport{}, err
	}
	return report, nil
}

func (s *Server) NewPromptTurnRunRegistryRetentionPurgeAuditExportReviewReport(request ACPPromptTurnRunRegistryRetentionPurgeAuditExportReviewRequest) (ACPPromptTurnRunRegistryRetentionPurgeAuditExportReviewReport, error) {
	sessionID := strings.TrimSpace(request.SessionID)
	if sessionID != "" && !s.hasSession(sessionID) {
		return ACPPromptTurnRunRegistryRetentionPurgeAuditExportReviewReport{}, errors.New("sessionId is unknown")
	}
	if sessionID != "" && strings.TrimSpace(request.AdapterRunID) != "" {
		s.mu.Lock()
		run, ok := s.activeRuns[sessionID]
		s.mu.Unlock()
		if !ok || run.ID != sanitizeUpdateIdentifier(request.AdapterRunID) {
			return ACPPromptTurnRunRegistryRetentionPurgeAuditExportReviewReport{}, errors.New("adapterRunId does not match active prompt run")
		}
	}
	return NewACPPromptTurnRunRegistryRetentionPurgeAuditExportReview().Evaluate(request)
}
