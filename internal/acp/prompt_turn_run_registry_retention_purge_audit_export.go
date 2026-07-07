package acp

import (
	"errors"
	"strings"
)

type ACPPromptTurnRunRegistryRetentionPurgeAuditExportRequest struct {
	ACPPromptTurnRunRegistryRetentionPurgeAuditTrailRequest
	PromptTurnRunRegistryRetentionPurgeAuditExportSwitchEnabled         bool
	PromptTurnRunRegistryRetentionPurgeAuditExportReady                 bool
	PromptTurnRunRegistryRetentionPurgeAuditExportEnvelopeReady         bool
	PromptTurnRunRegistryRetentionPurgeAuditExportBoundaryReady         bool
	PromptTurnRunRegistryRetentionPurgeAuditExportRecordReady           bool
	PromptTurnRunRegistryRetentionPurgeAuditExportRedactionReady        bool
	PromptTurnRunRegistryRetentionPurgeAuditExportPayloadStorageEnabled bool
}

type ACPPromptTurnRunRegistryRetentionPurgeAuditExportCheck struct {
	Condition                                            string `json:"condition"`
	RequiredState                                        string `json:"requiredState"`
	ActualState                                          string `json:"actualState"`
	Ready                                                bool   `json:"ready"`
	BlocksPromptTurnRunRegistryRetentionPurgeAuditExport bool   `json:"blocksPromptTurnRunRegistryRetentionPurgeAuditExport"`
	BlockedReason                                        string `json:"blockedReason,omitempty"`
}

type ACPPromptTurnRunRegistryRetentionPurgeAuditExportMeta struct {
	PromptTurnRunRegistryRetentionPurgeAuditExportMode                     string `json:"promptTurnRunRegistryRetentionPurgeAuditExportMode,omitempty"`
	PromptTurnRunRegistryRetentionPurgeAuditExportReady                    bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportReady"`
	PromptTurnRunRegistryRetentionPurgeAuditExportSkeleton                 bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportSkeleton"`
	PromptTurnRunRegistryRetentionPurgeAuditExportAllowed                  bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportAllowed"`
	PromptTurnRunRegistryRetentionPurgeAuditExportMethodCallable           bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportMethodCallable"`
	PromptTurnRunRegistryRetentionPurgeAuditExportEvaluatesPurgeAuditTrail bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportEvaluatesPurgeAuditTrail"`
	PromptTurnRunRegistryRetentionPurgeAuditExportPurgeAuditTrailReady     bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportPurgeAuditTrailReady"`
	PromptTurnRunRegistryRetentionPurgeAuditExportSwitchEnabled            bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportSwitchEnabled"`
	PromptTurnRunRegistryRetentionPurgeAuditExportKillSwitchDisengaged     bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportKillSwitchDisengaged"`
	PromptTurnRunRegistryRetentionPurgeAuditExportPolicyReady              bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportPolicyReady"`
	PromptTurnRunRegistryRetentionPurgeAuditExportEnvelopeReady            bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportEnvelopeReady"`
	PromptTurnRunRegistryRetentionPurgeAuditExportBoundaryReady            bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportBoundaryReady"`
	PromptTurnRunRegistryRetentionPurgeAuditExportRecordReady              bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportRecordReady"`
	PromptTurnRunRegistryRetentionPurgeAuditExportRedactionReady           bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportRedactionReady"`
	PromptTurnRunRegistryRetentionPurgeAuditExportRemoteEndpointClosed     bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportRemoteEndpointClosed"`
	PromptTurnRunRegistryRetentionPurgeAuditExportNoStorePolicyReady       bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportNoStorePolicyReady"`
	PromptTurnRunRegistryRetentionPurgeAuditExportBlockedReasonCount       int    `json:"promptTurnRunRegistryRetentionPurgeAuditExportBlockedReasonCount"`
	PromptTurnRunRegistryRetentionPurgeAuditExportCheckCount               int    `json:"promptTurnRunRegistryRetentionPurgeAuditExportCheckCount"`
	PromptTurnRunRegistryRetentionPurgeAuditExportSummaryCount             int    `json:"promptTurnRunRegistryRetentionPurgeAuditExportSummaryCount"`
	PromptTurnRunRegistryRetentionPurgeAuditExportCallsAdapter             bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportCallsAdapter"`
	PromptTurnRunRegistryRetentionPurgeAuditExportConsumesAdapterResult    bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportConsumesAdapterResult"`
	PromptTurnRunRegistryRetentionPurgeAuditExportStartsRunner             bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportStartsRunner"`
	PromptTurnRunRegistryRetentionPurgeAuditExportPassesControl            bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportPassesControl"`
	PromptTurnRunRegistryRetentionPurgeAuditExportCallsModelRunner         bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportCallsModelRunner"`
	PromptTurnRunRegistryRetentionPurgeAuditExportCallsToolRunner          bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportCallsToolRunner"`
	PromptTurnRunRegistryRetentionPurgeAuditExportStartsModelRunner        bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportStartsModelRunner"`
	PromptTurnRunRegistryRetentionPurgeAuditExportStartsToolRunner         bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportStartsToolRunner"`
	PromptTurnRunRegistryRetentionPurgeAuditExportFlushesPendingResponse   bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportFlushesPendingResponse"`
	PromptTurnRunRegistryRetentionPurgeAuditExportCompletesPrompt          bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportCompletesPrompt"`
	PromptTurnRunRegistryRetentionPurgeAuditExportDispatchesClientResponse bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportDispatchesClientResponse"`
	PromptTurnRunRegistryRetentionPurgeAuditExportClosesRunRegistry        bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportClosesRunRegistry"`
	PromptTurnRunRegistryRetentionPurgeAuditExportCleansRunRegistry        bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportCleansRunRegistry"`
	PromptTurnRunRegistryRetentionPurgeAuditExportAppliesRetention         bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportAppliesRetention"`
	PromptTurnRunRegistryRetentionPurgeAuditExportDeletesExpiredEntries    bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportDeletesExpiredEntries"`
	EmitsPromptTurnRunRegistryRetentionPurgeAuditExportContent             bool   `json:"emitsPromptTurnRunRegistryRetentionPurgeAuditExportContent"`
	StoresPromptTurnRunRegistryRetentionPurgeAuditExportPayload            bool   `json:"storesPromptTurnRunRegistryRetentionPurgeAuditExportPayload"`
}

type ACPPromptTurnRunRegistryRetentionPurgeAuditExportReport struct {
	Mode                                                  string                                                   `json:"mode"`
	SessionID                                             string                                                   `json:"sessionId,omitempty"`
	AdapterRunID                                          string                                                   `json:"adapterRunId,omitempty"`
	Source                                                string                                                   `json:"source"`
	StopReason                                            string                                                   `json:"stopReason"`
	Readiness                                             string                                                   `json:"readiness"`
	Ready                                                 bool                                                     `json:"ready"`
	SafeSummary                                           string                                                   `json:"safeSummary"`
	BlockedReasons                                        []string                                                 `json:"blockedReasons"`
	PromptTurnRunRegistryRetentionPurgeAuditExportChecks  []ACPPromptTurnRunRegistryRetentionPurgeAuditExportCheck `json:"promptTurnRunRegistryRetentionPurgeAuditExportChecks"`
	RunRegistryRetentionPurgeAuditTrailReadiness          string                                                   `json:"runRegistryRetentionPurgeAuditTrailReadiness"`
	RunRegistryRetentionPurgeAuditTrailBlockedReasonCount int                                                      `json:"runRegistryRetentionPurgeAuditTrailBlockedReasonCount"`
	RunRegistryRetentionPurgeAuditTrailCheckCount         int                                                      `json:"runRegistryRetentionPurgeAuditTrailCheckCount"`
	KillSwitchState                                       string                                                   `json:"killSwitchState"`
	KillSwitchEngaged                                     bool                                                     `json:"killSwitchEngaged"`
	RemoteEndpointClosed                                  bool                                                     `json:"remoteEndpointClosed"`
	MaxTurnRequests                                       int                                                      `json:"maxTurnRequests"`
	ToolCallBudget                                        int                                                      `json:"toolCallBudget"`
	EventCount                                            int                                                      `json:"eventCount"`
	PendingUpdateCount                                    int                                                      `json:"pendingUpdateCount"`
	PendingPermissionRequestCount                         int                                                      `json:"pendingPermissionRequestCount"`
	ACPPromptTurnRunRegistryRetentionPurgeAuditExportMeta
	CallsAdapter                                                bool `json:"callsAdapter"`
	ConsumesAdapterResult                                       bool `json:"consumesAdapterResult"`
	CallsModelRunner                                            bool `json:"callsModelRunner"`
	CallsToolRunner                                             bool `json:"callsToolRunner"`
	StartsModelRunner                                           bool `json:"startsModelRunner"`
	StartsToolRunner                                            bool `json:"startsToolRunner"`
	ModelExecutionStartEnabled                                  bool `json:"modelExecutionStartEnabled"`
	ToolExecutionStartEnabled                                   bool `json:"toolExecutionStartEnabled"`
	Redacted                                                    bool `json:"redacted"`
	ExecutesPrompt                                              bool `json:"executesPrompt"`
	ExecutesTools                                               bool `json:"executesTools"`
	WritesFiles                                                 bool `json:"writesFiles"`
	StoresPromptContent                                         bool `json:"storesPromptContent"`
	StoresMessageBody                                           bool `json:"storesMessageBody"`
	StoresEventData                                             bool `json:"storesEventData"`
	StoresAuditInput                                            bool `json:"storesAuditInput"`
	StoresRunnerInput                                           bool `json:"storesRunnerInput"`
	StoresModelInput                                            bool `json:"storesModelInput"`
	StoresToolInput                                             bool `json:"storesToolInput"`
	StoresExecutionHandoffPayload                               bool `json:"storesExecutionHandoffPayload"`
	StoresExecutionBudget                                       bool `json:"storesExecutionBudget"`
	StoresRunnerEventPayload                                    bool `json:"storesRunnerEventPayload"`
	StoresModelRunnerEventPayload                               bool `json:"storesModelRunnerEventPayload"`
	StoresToolRunnerEventPayload                                bool `json:"storesToolRunnerEventPayload"`
	StoresStopReasonPayload                                     bool `json:"storesStopReasonPayload"`
	StoresFinalResponsePayload                                  bool `json:"storesFinalResponsePayload"`
	StoresRunnerExecutionPayload                                bool `json:"storesRunnerExecutionPayload"`
	StoresPromptRunnerActivationPayload                         bool `json:"storesPromptRunnerActivationPayload"`
	StoresPromptRunnerActivationAuditPayload                    bool `json:"storesPromptRunnerActivationAuditPayload"`
	StoresPromptRunnerActivationKillSwitchBindingPayload        bool `json:"storesPromptRunnerActivationKillSwitchBindingPayload"`
	StoresPromptRunnerActivationReadinessMatrixPayload          bool `json:"storesPromptRunnerActivationReadinessMatrixPayload"`
	StoresPromptRunnerActivationDryRunUnlockPolicyPayload       bool `json:"storesPromptRunnerActivationDryRunUnlockPolicyPayload"`
	StoresPromptRunnerActivationImplementationEntryPayload      bool `json:"storesPromptRunnerActivationImplementationEntryPayload"`
	StoresPromptRunnerNoOpActivationHarnessPayload              bool `json:"storesPromptRunnerNoOpActivationHarnessPayload"`
	StoresPromptRunnerNoOpEventUpdateBridgePayload              bool `json:"storesPromptRunnerNoOpEventUpdateBridgePayload"`
	StoresPromptRunnerNoOpResponseFlushBridgePayload            bool `json:"storesPromptRunnerNoOpResponseFlushBridgePayload"`
	StoresPromptRunnerRealRunReadinessReviewPayload             bool `json:"storesPromptRunnerRealRunReadinessReviewPayload"`
	StoresPromptRunnerRealRunActivationRehearsalGatePayload     bool `json:"storesPromptRunnerRealRunActivationRehearsalGatePayload"`
	StoresPromptRunnerOperatorEnablementChecklistPayload        bool `json:"storesPromptRunnerOperatorEnablementChecklistPayload"`
	StoresPromptRunnerControlledActivationEntryPayload          bool `json:"storesPromptRunnerControlledActivationEntryPayload"`
	StoresPromptRunnerAdapterWiringProofPayload                 bool `json:"storesPromptRunnerAdapterWiringProofPayload"`
	StoresPromptRunnerAdapterInvocationQuarantinePayload        bool `json:"storesPromptRunnerAdapterInvocationQuarantinePayload"`
	StoresPromptRunnerAdapterResultQuarantinePayload            bool `json:"storesPromptRunnerAdapterResultQuarantinePayload"`
	StoresPromptRunnerResponseDispatchQuarantinePayload         bool `json:"storesPromptRunnerResponseDispatchQuarantinePayload"`
	StoresPromptTurnCompletionQuarantinePayload                 bool `json:"storesPromptTurnCompletionQuarantinePayload"`
	StoresPromptTurnFinalResponseHandoffPayload                 bool `json:"storesPromptTurnFinalResponseHandoffPayload"`
	StoresPromptTurnResponseCommitQuarantinePayload             bool `json:"storesPromptTurnResponseCommitQuarantinePayload"`
	StoresPromptTurnTerminalResponseDeliveryPayload             bool `json:"storesPromptTurnTerminalResponseDeliveryPayload"`
	StoresPromptTurnCompletionStateCommitPayload                bool `json:"storesPromptTurnCompletionStateCommitPayload"`
	StoresPromptTurnLifecycleClosePayload                       bool `json:"storesPromptTurnLifecycleClosePayload"`
	StoresPromptTurnRunRegistryFinalizerPayload                 bool `json:"storesPromptTurnRunRegistryFinalizerPayload"`
	StoresPromptTurnRunRegistryCloseCommitPayload               bool `json:"storesPromptTurnRunRegistryCloseCommitPayload"`
	StoresPromptTurnRunRegistryCleanupAuditPayload              bool `json:"storesPromptTurnRunRegistryCleanupAuditPayload"`
	StoresPromptTurnRunRegistryRetentionPolicyPayload           bool `json:"storesPromptTurnRunRegistryRetentionPolicyPayload"`
	StoresPromptTurnRunRegistryRetentionExpiryReviewPayload     bool `json:"storesPromptTurnRunRegistryRetentionExpiryReviewPayload"`
	StoresPromptTurnRunRegistryRetentionPurgeRehearsalPayload   bool `json:"storesPromptTurnRunRegistryRetentionPurgeRehearsalPayload"`
	StoresPromptTurnRunRegistryRetentionPurgeCommitPayload      bool `json:"storesPromptTurnRunRegistryRetentionPurgeCommitPayload"`
	StoresPromptTurnRunRegistryRetentionPurgeAuditTrailPayload  bool `json:"storesPromptTurnRunRegistryRetentionPurgeAuditTrailPayload"`
	StoresPromptTurnRunRegistryRetentionPurgeAuditExportPayload bool `json:"storesPromptTurnRunRegistryRetentionPurgeAuditExportPayload"`
	StoresToolOutput                                            bool `json:"storesToolOutput"`
	StoresRawInput                                              bool `json:"storesRawInput"`
	StoresRawOutput                                             bool `json:"storesRawOutput"`
	StoresUsageCost                                             bool `json:"storesUsageCost"`
	StoresDiffContent                                           bool `json:"storesDiffContent"`
	StoresFileContent                                           bool `json:"storesFileContent"`
	StoresStdoutStderr                                          bool `json:"storesStdoutStderr"`
}

type ACPPromptTurnRunRegistryRetentionPurgeAuditExport struct{}

func NewACPPromptTurnRunRegistryRetentionPurgeAuditExport() ACPPromptTurnRunRegistryRetentionPurgeAuditExport {
	return ACPPromptTurnRunRegistryRetentionPurgeAuditExport{}
}

func (g ACPPromptTurnRunRegistryRetentionPurgeAuditExport) Evaluate(request ACPPromptTurnRunRegistryRetentionPurgeAuditExportRequest) (ACPPromptTurnRunRegistryRetentionPurgeAuditExportReport, error) {
	parent, err := NewACPPromptTurnRunRegistryRetentionPurgeAuditTrail().Evaluate(acpRequestAs[ACPPromptTurnRunRegistryRetentionPurgeAuditTrailRequest](request))
	if err != nil {
		return ACPPromptTurnRunRegistryRetentionPurgeAuditExportReport{}, err
	}
	parentInfo := acpParentInfoFromReport(parent, "PromptTurnRunRegistryRetentionPurgeAuditTrail")
	var report ACPPromptTurnRunRegistryRetentionPurgeAuditExportReport
	err = buildACPRunRegistryReviewReport(&report, request, parentInfo,
		"RunRegistryRetentionPurgeAuditTrailReadiness", "RunRegistryRetentionPurgeAuditTrailBlockedReasonCount", "RunRegistryRetentionPurgeAuditTrailCheckCount",
		"prompt_turn_run_registry_retention_purge_audit_trail", "prompt_turn_run_registry_retention_purge_audit_export_audit_trail_not_ready", "PromptTurnRunRegistryRetentionPurgeAuditExportPurgeAuditTrailReady",
		"non_executing_prompt_turn_run_registry_retention_purge_audit_export", "PromptTurnRunRegistryRetentionPurgeAuditExport", "prompt_turn_run_registry_retention_purge_audit_export", "prompt turn run registry retention purge audit export",
		"prompt_turn_run_registry_retention_purge_audit_export_blocked", "prompt_turn_run_registry_retention_purge_audit_export_ready", "PromptTurnRunRegistryRetentionPurgeAuditExportChecks", 52,
		"PromptTurnRunRegistryRetentionPurgeAuditExportSwitchEnabled", "PromptTurnRunRegistryRetentionPurgeAuditExportReady", "PromptTurnRunRegistryRetentionPurgeAuditExportEnvelopeReady", "PromptTurnRunRegistryRetentionPurgeAuditExportBoundaryReady", "PromptTurnRunRegistryRetentionPurgeAuditExportRecordReady", "PromptTurnRunRegistryRetentionPurgeAuditExportRedactionReady", "PromptTurnRunRegistryRetentionPurgeAuditExportPayloadStorageEnabled")
	if err != nil {
		return ACPPromptTurnRunRegistryRetentionPurgeAuditExportReport{}, err
	}
	return report, nil
}

func (s *Server) NewPromptTurnRunRegistryRetentionPurgeAuditExportReport(request ACPPromptTurnRunRegistryRetentionPurgeAuditExportRequest) (ACPPromptTurnRunRegistryRetentionPurgeAuditExportReport, error) {
	sessionID := strings.TrimSpace(request.SessionID)
	if sessionID != "" && !s.hasSession(sessionID) {
		return ACPPromptTurnRunRegistryRetentionPurgeAuditExportReport{}, errors.New("sessionId is unknown")
	}
	if sessionID != "" && strings.TrimSpace(request.AdapterRunID) != "" {
		s.mu.Lock()
		run, ok := s.activeRuns[sessionID]
		s.mu.Unlock()
		if !ok || run.ID != sanitizeUpdateIdentifier(request.AdapterRunID) {
			return ACPPromptTurnRunRegistryRetentionPurgeAuditExportReport{}, errors.New("adapterRunId does not match active prompt run")
		}
	}
	return NewACPPromptTurnRunRegistryRetentionPurgeAuditExport().Evaluate(request)
}
