package acp

import (
	"errors"
	"strings"
)

type ACPPromptTurnRunRegistryRetentionPurgeAuditTrailRequest struct {
	ACPPromptTurnRunRegistryRetentionPurgeCommitRequest
	PromptTurnRunRegistryRetentionPurgeAuditTrailSwitchEnabled         bool
	PromptTurnRunRegistryRetentionPurgeAuditTrailReady                 bool
	PromptTurnRunRegistryRetentionPurgeAuditTrailEnvelopeReady         bool
	PromptTurnRunRegistryRetentionPurgeAuditTrailBoundaryReady         bool
	PromptTurnRunRegistryRetentionPurgeAuditTrailRecordReady           bool
	PromptTurnRunRegistryRetentionPurgeAuditTrailRedactionReady        bool
	PromptTurnRunRegistryRetentionPurgeAuditTrailPayloadStorageEnabled bool
}

type ACPPromptTurnRunRegistryRetentionPurgeAuditTrailCheck struct {
	Condition                                           string `json:"condition"`
	RequiredState                                       string `json:"requiredState"`
	ActualState                                         string `json:"actualState"`
	Ready                                               bool   `json:"ready"`
	BlocksPromptTurnRunRegistryRetentionPurgeAuditTrail bool   `json:"blocksPromptTurnRunRegistryRetentionPurgeAuditTrail"`
	BlockedReason                                       string `json:"blockedReason,omitempty"`
}

type ACPPromptTurnRunRegistryRetentionPurgeAuditTrailMeta struct {
	PromptTurnRunRegistryRetentionPurgeAuditTrailMode                     string `json:"promptTurnRunRegistryRetentionPurgeAuditTrailMode,omitempty"`
	PromptTurnRunRegistryRetentionPurgeAuditTrailReady                    bool   `json:"promptTurnRunRegistryRetentionPurgeAuditTrailReady"`
	PromptTurnRunRegistryRetentionPurgeAuditTrailSkeleton                 bool   `json:"promptTurnRunRegistryRetentionPurgeAuditTrailSkeleton"`
	PromptTurnRunRegistryRetentionPurgeAuditTrailAllowed                  bool   `json:"promptTurnRunRegistryRetentionPurgeAuditTrailAllowed"`
	PromptTurnRunRegistryRetentionPurgeAuditTrailMethodCallable           bool   `json:"promptTurnRunRegistryRetentionPurgeAuditTrailMethodCallable"`
	PromptTurnRunRegistryRetentionPurgeAuditTrailEvaluatesPurgeCommit     bool   `json:"promptTurnRunRegistryRetentionPurgeAuditTrailEvaluatesPurgeCommit"`
	PromptTurnRunRegistryRetentionPurgeAuditTrailPurgeCommitReady         bool   `json:"promptTurnRunRegistryRetentionPurgeAuditTrailPurgeCommitReady"`
	PromptTurnRunRegistryRetentionPurgeAuditTrailSwitchEnabled            bool   `json:"promptTurnRunRegistryRetentionPurgeAuditTrailSwitchEnabled"`
	PromptTurnRunRegistryRetentionPurgeAuditTrailKillSwitchDisengaged     bool   `json:"promptTurnRunRegistryRetentionPurgeAuditTrailKillSwitchDisengaged"`
	PromptTurnRunRegistryRetentionPurgeAuditTrailPolicyReady              bool   `json:"promptTurnRunRegistryRetentionPurgeAuditTrailPolicyReady"`
	PromptTurnRunRegistryRetentionPurgeAuditTrailEnvelopeReady            bool   `json:"promptTurnRunRegistryRetentionPurgeAuditTrailEnvelopeReady"`
	PromptTurnRunRegistryRetentionPurgeAuditTrailBoundaryReady            bool   `json:"promptTurnRunRegistryRetentionPurgeAuditTrailBoundaryReady"`
	PromptTurnRunRegistryRetentionPurgeAuditTrailRecordReady              bool   `json:"promptTurnRunRegistryRetentionPurgeAuditTrailRecordReady"`
	PromptTurnRunRegistryRetentionPurgeAuditTrailRedactionReady           bool   `json:"promptTurnRunRegistryRetentionPurgeAuditTrailRedactionReady"`
	PromptTurnRunRegistryRetentionPurgeAuditTrailRemoteEndpointClosed     bool   `json:"promptTurnRunRegistryRetentionPurgeAuditTrailRemoteEndpointClosed"`
	PromptTurnRunRegistryRetentionPurgeAuditTrailNoStorePolicyReady       bool   `json:"promptTurnRunRegistryRetentionPurgeAuditTrailNoStorePolicyReady"`
	PromptTurnRunRegistryRetentionPurgeAuditTrailBlockedReasonCount       int    `json:"promptTurnRunRegistryRetentionPurgeAuditTrailBlockedReasonCount"`
	PromptTurnRunRegistryRetentionPurgeAuditTrailCheckCount               int    `json:"promptTurnRunRegistryRetentionPurgeAuditTrailCheckCount"`
	PromptTurnRunRegistryRetentionPurgeAuditTrailSummaryCount             int    `json:"promptTurnRunRegistryRetentionPurgeAuditTrailSummaryCount"`
	PromptTurnRunRegistryRetentionPurgeAuditTrailCallsAdapter             bool   `json:"promptTurnRunRegistryRetentionPurgeAuditTrailCallsAdapter"`
	PromptTurnRunRegistryRetentionPurgeAuditTrailConsumesAdapterResult    bool   `json:"promptTurnRunRegistryRetentionPurgeAuditTrailConsumesAdapterResult"`
	PromptTurnRunRegistryRetentionPurgeAuditTrailStartsRunner             bool   `json:"promptTurnRunRegistryRetentionPurgeAuditTrailStartsRunner"`
	PromptTurnRunRegistryRetentionPurgeAuditTrailPassesControl            bool   `json:"promptTurnRunRegistryRetentionPurgeAuditTrailPassesControl"`
	PromptTurnRunRegistryRetentionPurgeAuditTrailCallsModelRunner         bool   `json:"promptTurnRunRegistryRetentionPurgeAuditTrailCallsModelRunner"`
	PromptTurnRunRegistryRetentionPurgeAuditTrailCallsToolRunner          bool   `json:"promptTurnRunRegistryRetentionPurgeAuditTrailCallsToolRunner"`
	PromptTurnRunRegistryRetentionPurgeAuditTrailStartsModelRunner        bool   `json:"promptTurnRunRegistryRetentionPurgeAuditTrailStartsModelRunner"`
	PromptTurnRunRegistryRetentionPurgeAuditTrailStartsToolRunner         bool   `json:"promptTurnRunRegistryRetentionPurgeAuditTrailStartsToolRunner"`
	PromptTurnRunRegistryRetentionPurgeAuditTrailFlushesPendingResponse   bool   `json:"promptTurnRunRegistryRetentionPurgeAuditTrailFlushesPendingResponse"`
	PromptTurnRunRegistryRetentionPurgeAuditTrailCompletesPrompt          bool   `json:"promptTurnRunRegistryRetentionPurgeAuditTrailCompletesPrompt"`
	PromptTurnRunRegistryRetentionPurgeAuditTrailDispatchesClientResponse bool   `json:"promptTurnRunRegistryRetentionPurgeAuditTrailDispatchesClientResponse"`
	PromptTurnRunRegistryRetentionPurgeAuditTrailClosesRunRegistry        bool   `json:"promptTurnRunRegistryRetentionPurgeAuditTrailClosesRunRegistry"`
	PromptTurnRunRegistryRetentionPurgeAuditTrailCleansRunRegistry        bool   `json:"promptTurnRunRegistryRetentionPurgeAuditTrailCleansRunRegistry"`
	PromptTurnRunRegistryRetentionPurgeAuditTrailAppliesRetention         bool   `json:"promptTurnRunRegistryRetentionPurgeAuditTrailAppliesRetention"`
	PromptTurnRunRegistryRetentionPurgeAuditTrailDeletesExpiredEntries    bool   `json:"promptTurnRunRegistryRetentionPurgeAuditTrailDeletesExpiredEntries"`
	EmitsPromptTurnRunRegistryRetentionPurgeAuditTrailContent             bool   `json:"emitsPromptTurnRunRegistryRetentionPurgeAuditTrailContent"`
	StoresPromptTurnRunRegistryRetentionPurgeAuditTrailPayload            bool   `json:"storesPromptTurnRunRegistryRetentionPurgeAuditTrailPayload"`
}

type ACPPromptTurnRunRegistryRetentionPurgeAuditTrailReport struct {
	Mode                                                string                                                  `json:"mode"`
	SessionID                                           string                                                  `json:"sessionId,omitempty"`
	AdapterRunID                                        string                                                  `json:"adapterRunId,omitempty"`
	Source                                              string                                                  `json:"source"`
	StopReason                                          string                                                  `json:"stopReason"`
	Readiness                                           string                                                  `json:"readiness"`
	Ready                                               bool                                                    `json:"ready"`
	SafeSummary                                         string                                                  `json:"safeSummary"`
	BlockedReasons                                      []string                                                `json:"blockedReasons"`
	PromptTurnRunRegistryRetentionPurgeAuditTrailChecks []ACPPromptTurnRunRegistryRetentionPurgeAuditTrailCheck `json:"promptTurnRunRegistryRetentionPurgeAuditTrailChecks"`
	RunRegistryRetentionPurgeCommitReadiness            string                                                  `json:"runRegistryRetentionPurgeCommitReadiness"`
	RunRegistryRetentionPurgeCommitBlockedReasonCount   int                                                     `json:"runRegistryRetentionPurgeCommitBlockedReasonCount"`
	RunRegistryRetentionPurgeCommitCheckCount           int                                                     `json:"runRegistryRetentionPurgeCommitCheckCount"`
	KillSwitchState                                     string                                                  `json:"killSwitchState"`
	KillSwitchEngaged                                   bool                                                    `json:"killSwitchEngaged"`
	RemoteEndpointClosed                                bool                                                    `json:"remoteEndpointClosed"`
	MaxTurnRequests                                     int                                                     `json:"maxTurnRequests"`
	ToolCallBudget                                      int                                                     `json:"toolCallBudget"`
	EventCount                                          int                                                     `json:"eventCount"`
	PendingUpdateCount                                  int                                                     `json:"pendingUpdateCount"`
	PendingPermissionRequestCount                       int                                                     `json:"pendingPermissionRequestCount"`
	ACPPromptTurnRunRegistryRetentionPurgeAuditTrailMeta
	CallsAdapter                                               bool `json:"callsAdapter"`
	ConsumesAdapterResult                                      bool `json:"consumesAdapterResult"`
	CallsModelRunner                                           bool `json:"callsModelRunner"`
	CallsToolRunner                                            bool `json:"callsToolRunner"`
	StartsModelRunner                                          bool `json:"startsModelRunner"`
	StartsToolRunner                                           bool `json:"startsToolRunner"`
	ModelExecutionStartEnabled                                 bool `json:"modelExecutionStartEnabled"`
	ToolExecutionStartEnabled                                  bool `json:"toolExecutionStartEnabled"`
	Redacted                                                   bool `json:"redacted"`
	ExecutesPrompt                                             bool `json:"executesPrompt"`
	ExecutesTools                                              bool `json:"executesTools"`
	WritesFiles                                                bool `json:"writesFiles"`
	StoresPromptContent                                        bool `json:"storesPromptContent"`
	StoresMessageBody                                          bool `json:"storesMessageBody"`
	StoresEventData                                            bool `json:"storesEventData"`
	StoresAuditInput                                           bool `json:"storesAuditInput"`
	StoresRunnerInput                                          bool `json:"storesRunnerInput"`
	StoresModelInput                                           bool `json:"storesModelInput"`
	StoresToolInput                                            bool `json:"storesToolInput"`
	StoresExecutionHandoffPayload                              bool `json:"storesExecutionHandoffPayload"`
	StoresExecutionBudget                                      bool `json:"storesExecutionBudget"`
	StoresRunnerEventPayload                                   bool `json:"storesRunnerEventPayload"`
	StoresModelRunnerEventPayload                              bool `json:"storesModelRunnerEventPayload"`
	StoresToolRunnerEventPayload                               bool `json:"storesToolRunnerEventPayload"`
	StoresStopReasonPayload                                    bool `json:"storesStopReasonPayload"`
	StoresFinalResponsePayload                                 bool `json:"storesFinalResponsePayload"`
	StoresRunnerExecutionPayload                               bool `json:"storesRunnerExecutionPayload"`
	StoresPromptRunnerActivationPayload                        bool `json:"storesPromptRunnerActivationPayload"`
	StoresPromptRunnerActivationAuditPayload                   bool `json:"storesPromptRunnerActivationAuditPayload"`
	StoresPromptRunnerActivationKillSwitchBindingPayload       bool `json:"storesPromptRunnerActivationKillSwitchBindingPayload"`
	StoresPromptRunnerActivationReadinessMatrixPayload         bool `json:"storesPromptRunnerActivationReadinessMatrixPayload"`
	StoresPromptRunnerActivationDryRunUnlockPolicyPayload      bool `json:"storesPromptRunnerActivationDryRunUnlockPolicyPayload"`
	StoresPromptRunnerActivationImplementationEntryPayload     bool `json:"storesPromptRunnerActivationImplementationEntryPayload"`
	StoresPromptRunnerNoOpActivationHarnessPayload             bool `json:"storesPromptRunnerNoOpActivationHarnessPayload"`
	StoresPromptRunnerNoOpEventUpdateBridgePayload             bool `json:"storesPromptRunnerNoOpEventUpdateBridgePayload"`
	StoresPromptRunnerNoOpResponseFlushBridgePayload           bool `json:"storesPromptRunnerNoOpResponseFlushBridgePayload"`
	StoresPromptRunnerRealRunReadinessReviewPayload            bool `json:"storesPromptRunnerRealRunReadinessReviewPayload"`
	StoresPromptRunnerRealRunActivationRehearsalGatePayload    bool `json:"storesPromptRunnerRealRunActivationRehearsalGatePayload"`
	StoresPromptRunnerOperatorEnablementChecklistPayload       bool `json:"storesPromptRunnerOperatorEnablementChecklistPayload"`
	StoresPromptRunnerControlledActivationEntryPayload         bool `json:"storesPromptRunnerControlledActivationEntryPayload"`
	StoresPromptRunnerAdapterWiringProofPayload                bool `json:"storesPromptRunnerAdapterWiringProofPayload"`
	StoresPromptRunnerAdapterInvocationQuarantinePayload       bool `json:"storesPromptRunnerAdapterInvocationQuarantinePayload"`
	StoresPromptRunnerAdapterResultQuarantinePayload           bool `json:"storesPromptRunnerAdapterResultQuarantinePayload"`
	StoresPromptRunnerResponseDispatchQuarantinePayload        bool `json:"storesPromptRunnerResponseDispatchQuarantinePayload"`
	StoresPromptTurnCompletionQuarantinePayload                bool `json:"storesPromptTurnCompletionQuarantinePayload"`
	StoresPromptTurnFinalResponseHandoffPayload                bool `json:"storesPromptTurnFinalResponseHandoffPayload"`
	StoresPromptTurnResponseCommitQuarantinePayload            bool `json:"storesPromptTurnResponseCommitQuarantinePayload"`
	StoresPromptTurnTerminalResponseDeliveryPayload            bool `json:"storesPromptTurnTerminalResponseDeliveryPayload"`
	StoresPromptTurnCompletionStateCommitPayload               bool `json:"storesPromptTurnCompletionStateCommitPayload"`
	StoresPromptTurnLifecycleClosePayload                      bool `json:"storesPromptTurnLifecycleClosePayload"`
	StoresPromptTurnRunRegistryFinalizerPayload                bool `json:"storesPromptTurnRunRegistryFinalizerPayload"`
	StoresPromptTurnRunRegistryCloseCommitPayload              bool `json:"storesPromptTurnRunRegistryCloseCommitPayload"`
	StoresPromptTurnRunRegistryCleanupAuditPayload             bool `json:"storesPromptTurnRunRegistryCleanupAuditPayload"`
	StoresPromptTurnRunRegistryRetentionPolicyPayload          bool `json:"storesPromptTurnRunRegistryRetentionPolicyPayload"`
	StoresPromptTurnRunRegistryRetentionExpiryReviewPayload    bool `json:"storesPromptTurnRunRegistryRetentionExpiryReviewPayload"`
	StoresPromptTurnRunRegistryRetentionPurgeRehearsalPayload  bool `json:"storesPromptTurnRunRegistryRetentionPurgeRehearsalPayload"`
	StoresPromptTurnRunRegistryRetentionPurgeCommitPayload     bool `json:"storesPromptTurnRunRegistryRetentionPurgeCommitPayload"`
	StoresPromptTurnRunRegistryRetentionPurgeAuditTrailPayload bool `json:"storesPromptTurnRunRegistryRetentionPurgeAuditTrailPayload"`
	StoresToolOutput                                           bool `json:"storesToolOutput"`
	StoresRawInput                                             bool `json:"storesRawInput"`
	StoresRawOutput                                            bool `json:"storesRawOutput"`
	StoresUsageCost                                            bool `json:"storesUsageCost"`
	StoresDiffContent                                          bool `json:"storesDiffContent"`
	StoresFileContent                                          bool `json:"storesFileContent"`
	StoresStdoutStderr                                         bool `json:"storesStdoutStderr"`
}

type ACPPromptTurnRunRegistryRetentionPurgeAuditTrail struct{}

func NewACPPromptTurnRunRegistryRetentionPurgeAuditTrail() ACPPromptTurnRunRegistryRetentionPurgeAuditTrail {
	return ACPPromptTurnRunRegistryRetentionPurgeAuditTrail{}
}

func (g ACPPromptTurnRunRegistryRetentionPurgeAuditTrail) Evaluate(request ACPPromptTurnRunRegistryRetentionPurgeAuditTrailRequest) (ACPPromptTurnRunRegistryRetentionPurgeAuditTrailReport, error) {
	parent, err := NewACPPromptTurnRunRegistryRetentionPurgeCommit().Evaluate(acpRequestAs[ACPPromptTurnRunRegistryRetentionPurgeCommitRequest](request))
	if err != nil {
		return ACPPromptTurnRunRegistryRetentionPurgeAuditTrailReport{}, err
	}
	parentInfo := acpParentInfoFromReport(parent, "PromptTurnRunRegistryRetentionPurgeCommit")
	var report ACPPromptTurnRunRegistryRetentionPurgeAuditTrailReport
	err = buildACPRunRegistryReviewReport(&report, request, parentInfo,
		"RunRegistryRetentionPurgeCommitReadiness", "RunRegistryRetentionPurgeCommitBlockedReasonCount", "RunRegistryRetentionPurgeCommitCheckCount",
		"prompt_turn_run_registry_retention_purge_commit", "prompt_turn_run_registry_retention_purge_audit_trail_commit_not_ready", "PromptTurnRunRegistryRetentionPurgeAuditTrailPurgeCommitReady",
		"non_executing_prompt_turn_run_registry_retention_purge_audit_trail", "PromptTurnRunRegistryRetentionPurgeAuditTrail", "prompt_turn_run_registry_retention_purge_audit_trail", "prompt turn run registry retention purge audit trail",
		"prompt_turn_run_registry_retention_purge_audit_trail_blocked", "prompt_turn_run_registry_retention_purge_audit_trail_ready", "PromptTurnRunRegistryRetentionPurgeAuditTrailChecks", 51,
		"PromptTurnRunRegistryRetentionPurgeAuditTrailSwitchEnabled", "PromptTurnRunRegistryRetentionPurgeAuditTrailReady", "PromptTurnRunRegistryRetentionPurgeAuditTrailEnvelopeReady", "PromptTurnRunRegistryRetentionPurgeAuditTrailBoundaryReady", "PromptTurnRunRegistryRetentionPurgeAuditTrailRecordReady", "PromptTurnRunRegistryRetentionPurgeAuditTrailRedactionReady", "PromptTurnRunRegistryRetentionPurgeAuditTrailPayloadStorageEnabled")
	if err != nil {
		return ACPPromptTurnRunRegistryRetentionPurgeAuditTrailReport{}, err
	}
	return report, nil
}

func (s *Server) NewPromptTurnRunRegistryRetentionPurgeAuditTrailReport(request ACPPromptTurnRunRegistryRetentionPurgeAuditTrailRequest) (ACPPromptTurnRunRegistryRetentionPurgeAuditTrailReport, error) {
	sessionID := strings.TrimSpace(request.SessionID)
	if sessionID != "" && !s.hasSession(sessionID) {
		return ACPPromptTurnRunRegistryRetentionPurgeAuditTrailReport{}, errors.New("sessionId is unknown")
	}
	if sessionID != "" && strings.TrimSpace(request.AdapterRunID) != "" {
		s.mu.Lock()
		run, ok := s.activeRuns[sessionID]
		s.mu.Unlock()
		if !ok || run.ID != sanitizeUpdateIdentifier(request.AdapterRunID) {
			return ACPPromptTurnRunRegistryRetentionPurgeAuditTrailReport{}, errors.New("adapterRunId does not match active prompt run")
		}
	}
	return NewACPPromptTurnRunRegistryRetentionPurgeAuditTrail().Evaluate(request)
}
