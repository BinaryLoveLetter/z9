package acp

import (
	"errors"
	"strings"
)

type ACPPromptTurnRunRegistryCleanupAuditRequest struct {
	ACPPromptTurnRunRegistryCloseCommitRequest
	PromptTurnRunRegistryCleanupAuditSwitchEnabled         bool
	PromptTurnRunRegistryCleanupAuditPolicyReady           bool
	PromptTurnRunRegistryCleanupAuditEnvelopeReady         bool
	PromptTurnRunRegistrySingleCleanupAuditReady           bool
	PromptTurnRunRegistryCleanupAuditRecordReady           bool
	PromptTurnRunRegistryCleanupAuditRedactionReady        bool
	PromptTurnRunRegistryCleanupAuditPayloadStorageEnabled bool
}

type ACPPromptTurnRunRegistryCleanupAuditCheck struct {
	Condition                               string `json:"condition"`
	RequiredState                           string `json:"requiredState"`
	ActualState                             string `json:"actualState"`
	Ready                                   bool   `json:"ready"`
	BlocksPromptTurnRunRegistryCleanupAudit bool   `json:"blocksPromptTurnRunRegistryCleanupAudit"`
	BlockedReason                           string `json:"blockedReason,omitempty"`
}

type ACPPromptTurnRunRegistryCleanupAuditMeta struct {
	PromptTurnRunRegistryCleanupAuditMode                     string `json:"promptTurnRunRegistryCleanupAuditMode,omitempty"`
	PromptTurnRunRegistryCleanupAuditReady                    bool   `json:"promptTurnRunRegistryCleanupAuditReady"`
	PromptTurnRunRegistryCleanupAuditSkeleton                 bool   `json:"promptTurnRunRegistryCleanupAuditSkeleton"`
	PromptTurnRunRegistryCleanupAuditAllowed                  bool   `json:"promptTurnRunRegistryCleanupAuditAllowed"`
	PromptTurnRunRegistryCleanupAuditMethodCallable           bool   `json:"promptTurnRunRegistryCleanupAuditMethodCallable"`
	PromptTurnRunRegistryCleanupAuditEvaluatesCloseCommit     bool   `json:"promptTurnRunRegistryCleanupAuditEvaluatesCloseCommit"`
	PromptTurnRunRegistryCleanupAuditCloseCommitReady         bool   `json:"promptTurnRunRegistryCleanupAuditCloseCommitReady"`
	PromptTurnRunRegistryCleanupAuditSwitchEnabled            bool   `json:"promptTurnRunRegistryCleanupAuditSwitchEnabled"`
	PromptTurnRunRegistryCleanupAuditKillSwitchDisengaged     bool   `json:"promptTurnRunRegistryCleanupAuditKillSwitchDisengaged"`
	PromptTurnRunRegistryCleanupAuditPolicyReady              bool   `json:"promptTurnRunRegistryCleanupAuditPolicyReady"`
	PromptTurnRunRegistryCleanupAuditEnvelopeReady            bool   `json:"promptTurnRunRegistryCleanupAuditEnvelopeReady"`
	PromptTurnRunRegistrySingleCleanupAuditReady              bool   `json:"promptTurnRunRegistrySingleCleanupAuditReady"`
	PromptTurnRunRegistryCleanupAuditRecordReady              bool   `json:"promptTurnRunRegistryCleanupAuditRecordReady"`
	PromptTurnRunRegistryCleanupAuditRedactionReady           bool   `json:"promptTurnRunRegistryCleanupAuditRedactionReady"`
	PromptTurnRunRegistryCleanupAuditRemoteEndpointClosed     bool   `json:"promptTurnRunRegistryCleanupAuditRemoteEndpointClosed"`
	PromptTurnRunRegistryCleanupAuditNoStorePolicyReady       bool   `json:"promptTurnRunRegistryCleanupAuditNoStorePolicyReady"`
	PromptTurnRunRegistryCleanupAuditBlockedReasonCount       int    `json:"promptTurnRunRegistryCleanupAuditBlockedReasonCount"`
	PromptTurnRunRegistryCleanupAuditCheckCount               int    `json:"promptTurnRunRegistryCleanupAuditCheckCount"`
	PromptTurnRunRegistryCleanupAuditSummaryCount             int    `json:"promptTurnRunRegistryCleanupAuditSummaryCount"`
	PromptTurnRunRegistryCleanupAuditCallsAdapter             bool   `json:"promptTurnRunRegistryCleanupAuditCallsAdapter"`
	PromptTurnRunRegistryCleanupAuditConsumesAdapterResult    bool   `json:"promptTurnRunRegistryCleanupAuditConsumesAdapterResult"`
	PromptTurnRunRegistryCleanupAuditStartsRunner             bool   `json:"promptTurnRunRegistryCleanupAuditStartsRunner"`
	PromptTurnRunRegistryCleanupAuditPassesControl            bool   `json:"promptTurnRunRegistryCleanupAuditPassesControl"`
	PromptTurnRunRegistryCleanupAuditCallsModelRunner         bool   `json:"promptTurnRunRegistryCleanupAuditCallsModelRunner"`
	PromptTurnRunRegistryCleanupAuditCallsToolRunner          bool   `json:"promptTurnRunRegistryCleanupAuditCallsToolRunner"`
	PromptTurnRunRegistryCleanupAuditStartsModelRunner        bool   `json:"promptTurnRunRegistryCleanupAuditStartsModelRunner"`
	PromptTurnRunRegistryCleanupAuditStartsToolRunner         bool   `json:"promptTurnRunRegistryCleanupAuditStartsToolRunner"`
	PromptTurnRunRegistryCleanupAuditFlushesPendingResponse   bool   `json:"promptTurnRunRegistryCleanupAuditFlushesPendingResponse"`
	PromptTurnRunRegistryCleanupAuditCompletesPrompt          bool   `json:"promptTurnRunRegistryCleanupAuditCompletesPrompt"`
	PromptTurnRunRegistryCleanupAuditDispatchesClientResponse bool   `json:"promptTurnRunRegistryCleanupAuditDispatchesClientResponse"`
	PromptTurnRunRegistryCleanupAuditClosesRunRegistry        bool   `json:"promptTurnRunRegistryCleanupAuditClosesRunRegistry"`
	PromptTurnRunRegistryCleanupAuditCleansRunRegistry        bool   `json:"promptTurnRunRegistryCleanupAuditCleansRunRegistry"`
	EmitsPromptTurnRunRegistryCleanupAuditContent             bool   `json:"emitsPromptTurnRunRegistryCleanupAuditContent"`
	StoresPromptTurnRunRegistryCleanupAuditPayload            bool   `json:"storesPromptTurnRunRegistryCleanupAuditPayload"`
}

type ACPPromptTurnRunRegistryCleanupAuditReport struct {
	Mode                                     string                                      `json:"mode"`
	SessionID                                string                                      `json:"sessionId,omitempty"`
	AdapterRunID                             string                                      `json:"adapterRunId,omitempty"`
	Source                                   string                                      `json:"source"`
	StopReason                               string                                      `json:"stopReason"`
	Readiness                                string                                      `json:"readiness"`
	Ready                                    bool                                        `json:"ready"`
	SafeSummary                              string                                      `json:"safeSummary"`
	BlockedReasons                           []string                                    `json:"blockedReasons"`
	PromptTurnRunRegistryCleanupAuditChecks  []ACPPromptTurnRunRegistryCleanupAuditCheck `json:"promptTurnRunRegistryCleanupAuditChecks"`
	RunRegistryCloseCommitReadiness          string                                      `json:"runRegistryCloseCommitReadiness"`
	RunRegistryCloseCommitBlockedReasonCount int                                         `json:"runRegistryCloseCommitBlockedReasonCount"`
	RunRegistryCloseCommitCheckCount         int                                         `json:"runRegistryCloseCommitCheckCount"`
	KillSwitchState                          string                                      `json:"killSwitchState"`
	KillSwitchEngaged                        bool                                        `json:"killSwitchEngaged"`
	RemoteEndpointClosed                     bool                                        `json:"remoteEndpointClosed"`
	MaxTurnRequests                          int                                         `json:"maxTurnRequests"`
	ToolCallBudget                           int                                         `json:"toolCallBudget"`
	EventCount                               int                                         `json:"eventCount"`
	PendingUpdateCount                       int                                         `json:"pendingUpdateCount"`
	PendingPermissionRequestCount            int                                         `json:"pendingPermissionRequestCount"`
	ACPPromptTurnRunRegistryCleanupAuditMeta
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
	StoresToolOutput                                        bool `json:"storesToolOutput"`
	StoresRawInput                                          bool `json:"storesRawInput"`
	StoresRawOutput                                         bool `json:"storesRawOutput"`
	StoresUsageCost                                         bool `json:"storesUsageCost"`
	StoresDiffContent                                       bool `json:"storesDiffContent"`
	StoresFileContent                                       bool `json:"storesFileContent"`
	StoresStdoutStderr                                      bool `json:"storesStdoutStderr"`
}

type ACPPromptTurnRunRegistryCleanupAudit struct{}

func NewACPPromptTurnRunRegistryCleanupAudit() ACPPromptTurnRunRegistryCleanupAudit {
	return ACPPromptTurnRunRegistryCleanupAudit{}
}

func (g ACPPromptTurnRunRegistryCleanupAudit) Evaluate(request ACPPromptTurnRunRegistryCleanupAuditRequest) (ACPPromptTurnRunRegistryCleanupAuditReport, error) {
	parent, err := NewACPPromptTurnRunRegistryCloseCommit().Evaluate(acpRequestAs[ACPPromptTurnRunRegistryCloseCommitRequest](request))
	if err != nil {
		return ACPPromptTurnRunRegistryCleanupAuditReport{}, err
	}
	parentInfo := acpParentInfoFromReport(parent, "PromptTurnRunRegistryCloseCommit")
	extraStrings, extraInts := acpParentExtras("RunRegistryCloseCommitReadiness", "RunRegistryCloseCommitBlockedReasonCount", "RunRegistryCloseCommitCheckCount", parentInfo)
	var report ACPPromptTurnRunRegistryCleanupAuditReport
	spec := acpGateReportSpec{
		mode:             "non_executing_prompt_turn_run_registry_cleanup_audit",
		fieldPrefix:      "PromptTurnRunRegistryCleanupAudit",
		reasonPrefix:     "prompt_turn_run_registry_cleanup_audit",
		phrase:           "prompt turn run registry cleanup audit",
		blockedReadiness: "prompt_turn_run_registry_cleanup_audit_blocked",
		readyReadiness:   "prompt_turn_run_registry_cleanup_audit_ready",
		checkSliceField:  "PromptTurnRunRegistryCleanupAuditChecks",
		checkCount:       46,
		conditions: acpStandardGateConditions(request, parentInfo,
			"prompt_turn_run_registry_close_commit", "prompt_turn_run_registry_cleanup_audit_close_commit_not_ready", "PromptTurnRunRegistryCleanupAuditCloseCommitReady",
			"prompt_turn_run_registry_cleanup_audit_switch", "PromptTurnRunRegistryCleanupAuditSwitchEnabled", "prompt_turn_run_registry_cleanup_audit_switch_disabled",
			acpReadyFieldSpec{"prompt_turn_run_registry_cleanup_audit_policy", "PromptTurnRunRegistryCleanupAuditPolicyReady", "prompt_turn_run_registry_cleanup_audit_policy_not_ready", nil},
			acpReadyFieldSpec{"prompt_turn_run_registry_cleanup_audit_envelope", "PromptTurnRunRegistryCleanupAuditEnvelopeReady", "prompt_turn_run_registry_cleanup_audit_envelope_not_ready", nil},
			acpReadyFieldSpec{"prompt_turn_run_registry_single_cleanup_audit", "PromptTurnRunRegistrySingleCleanupAuditReady", "prompt_turn_run_registry_cleanup_audit_single_cleanup_audit_not_ready", nil},
			acpReadyFieldSpec{"prompt_turn_run_registry_cleanup_audit_record", "PromptTurnRunRegistryCleanupAuditRecordReady", "prompt_turn_run_registry_cleanup_audit_record_not_ready", nil},
			acpReadyFieldSpec{"prompt_turn_run_registry_cleanup_audit_redaction", "PromptTurnRunRegistryCleanupAuditRedactionReady", "prompt_turn_run_registry_cleanup_audit_redaction_not_ready", nil},
		),
		dangers: []acpGateDanger{
			acpDanger(request, "ModelRunnerStartEnabled", "prompt_turn_run_registry_cleanup_audit"),
			acpDanger(request, "ToolRunnerStartEnabled", "prompt_turn_run_registry_cleanup_audit"),
			acpPayloadStorageDanger("PromptTurnRunRegistryCleanupAuditPayloadStorageEnabled", "prompt_turn_run_registry_cleanup_audit"),
		},
		extraStrings: extraStrings,
		extraInts:    extraInts,
	}
	if err := buildACPNonExecutingGateReport(&report, request, spec); err != nil {
		return ACPPromptTurnRunRegistryCleanupAuditReport{}, err
	}
	return report, nil
}

func (s *Server) NewPromptTurnRunRegistryCleanupAuditReport(request ACPPromptTurnRunRegistryCleanupAuditRequest) (ACPPromptTurnRunRegistryCleanupAuditReport, error) {
	sessionID := strings.TrimSpace(request.SessionID)
	if sessionID != "" && !s.hasSession(sessionID) {
		return ACPPromptTurnRunRegistryCleanupAuditReport{}, errors.New("sessionId is unknown")
	}
	if sessionID != "" && strings.TrimSpace(request.AdapterRunID) != "" {
		s.mu.Lock()
		run, ok := s.activeRuns[sessionID]
		s.mu.Unlock()
		if !ok || run.ID != sanitizeUpdateIdentifier(request.AdapterRunID) {
			return ACPPromptTurnRunRegistryCleanupAuditReport{}, errors.New("adapterRunId does not match active prompt run")
		}
	}
	return NewACPPromptTurnRunRegistryCleanupAudit().Evaluate(request)
}
