package acp

import (
	"errors"
	"strings"
)

type ACPPromptRunnerAdapterInvocationQuarantineRequest struct {
	ACPPromptRunnerAdapterWiringProofRequest
	RunnerAdapterInvocationQuarantineSwitchEnabled         bool
	RunnerAdapterInvocationQuarantinePolicyReady           bool
	RunnerAdapterInvocationAllowlistReady                  bool
	RunnerAdapterInvocationDryRunEnvelopeReady             bool
	RunnerAdapterInvocationResponseBoundaryReady           bool
	RunnerAdapterInvocationSideEffectBoundaryReady         bool
	RunnerAdapterInvocationQuarantinePayloadStorageEnabled bool
}

type ACPPromptRunnerAdapterInvocationQuarantineCheck struct {
	Condition               string `json:"condition"`
	RequiredState           string `json:"requiredState"`
	ActualState             string `json:"actualState"`
	Ready                   bool   `json:"ready"`
	BlocksAdapterInvocation bool   `json:"blocksAdapterInvocation"`
	BlockedReason           string `json:"blockedReason,omitempty"`
}

type ACPPromptRunnerAdapterInvocationQuarantineMeta struct {
	PromptRunnerAdapterInvocationQuarantineMode                        string `json:"promptRunnerAdapterInvocationQuarantineMode,omitempty"`
	PromptRunnerAdapterInvocationQuarantineReady                       bool   `json:"promptRunnerAdapterInvocationQuarantineReady"`
	PromptRunnerAdapterInvocationQuarantineSkeleton                    bool   `json:"promptRunnerAdapterInvocationQuarantineSkeleton"`
	PromptRunnerAdapterInvocationQuarantineAllowed                     bool   `json:"promptRunnerAdapterInvocationQuarantineAllowed"`
	PromptRunnerAdapterInvocationQuarantineMethodCallable              bool   `json:"promptRunnerAdapterInvocationQuarantineMethodCallable"`
	PromptRunnerAdapterInvocationQuarantineEvaluatesAdapterWiringProof bool   `json:"promptRunnerAdapterInvocationQuarantineEvaluatesAdapterWiringProof"`
	PromptRunnerAdapterInvocationQuarantineAdapterWiringProofReady     bool   `json:"promptRunnerAdapterInvocationQuarantineAdapterWiringProofReady"`
	PromptRunnerAdapterInvocationQuarantineSwitchEnabled               bool   `json:"promptRunnerAdapterInvocationQuarantineSwitchEnabled"`
	PromptRunnerAdapterInvocationQuarantineKillSwitchDisengaged        bool   `json:"promptRunnerAdapterInvocationQuarantineKillSwitchDisengaged"`
	PromptRunnerAdapterInvocationQuarantinePolicyReady                 bool   `json:"promptRunnerAdapterInvocationQuarantinePolicyReady"`
	PromptRunnerAdapterInvocationQuarantineAllowlistReady              bool   `json:"promptRunnerAdapterInvocationQuarantineAllowlistReady"`
	PromptRunnerAdapterInvocationQuarantineDryRunEnvelopeReady         bool   `json:"promptRunnerAdapterInvocationQuarantineDryRunEnvelopeReady"`
	PromptRunnerAdapterInvocationQuarantineResponseBoundaryReady       bool   `json:"promptRunnerAdapterInvocationQuarantineResponseBoundaryReady"`
	PromptRunnerAdapterInvocationQuarantineSideEffectBoundaryReady     bool   `json:"promptRunnerAdapterInvocationQuarantineSideEffectBoundaryReady"`
	PromptRunnerAdapterInvocationQuarantineRemoteEndpointClosed        bool   `json:"promptRunnerAdapterInvocationQuarantineRemoteEndpointClosed"`
	PromptRunnerAdapterInvocationQuarantineNoStorePolicyReady          bool   `json:"promptRunnerAdapterInvocationQuarantineNoStorePolicyReady"`
	PromptRunnerAdapterInvocationQuarantineBlockedReasonCount          int    `json:"promptRunnerAdapterInvocationQuarantineBlockedReasonCount"`
	PromptRunnerAdapterInvocationQuarantineCheckCount                  int    `json:"promptRunnerAdapterInvocationQuarantineCheckCount"`
	PromptRunnerAdapterInvocationQuarantineSummaryCount                int    `json:"promptRunnerAdapterInvocationQuarantineSummaryCount"`
	PromptRunnerAdapterInvocationQuarantineCallsAdapter                bool   `json:"promptRunnerAdapterInvocationQuarantineCallsAdapter"`
	PromptRunnerAdapterInvocationQuarantineStartsRunner                bool   `json:"promptRunnerAdapterInvocationQuarantineStartsRunner"`
	PromptRunnerAdapterInvocationQuarantinePassesControl               bool   `json:"promptRunnerAdapterInvocationQuarantinePassesControl"`
	PromptRunnerAdapterInvocationQuarantineCallsModelRunner            bool   `json:"promptRunnerAdapterInvocationQuarantineCallsModelRunner"`
	PromptRunnerAdapterInvocationQuarantineCallsToolRunner             bool   `json:"promptRunnerAdapterInvocationQuarantineCallsToolRunner"`
	PromptRunnerAdapterInvocationQuarantineStartsModelRunner           bool   `json:"promptRunnerAdapterInvocationQuarantineStartsModelRunner"`
	PromptRunnerAdapterInvocationQuarantineStartsToolRunner            bool   `json:"promptRunnerAdapterInvocationQuarantineStartsToolRunner"`
	PromptRunnerAdapterInvocationQuarantineFlushesPendingResponse      bool   `json:"promptRunnerAdapterInvocationQuarantineFlushesPendingResponse"`
	PromptRunnerAdapterInvocationQuarantineCompletesPrompt             bool   `json:"promptRunnerAdapterInvocationQuarantineCompletesPrompt"`
	PromptRunnerAdapterInvocationQuarantineDispatchesClientResponse    bool   `json:"promptRunnerAdapterInvocationQuarantineDispatchesClientResponse"`
	EmitsPromptRunnerAdapterInvocationQuarantineContent                bool   `json:"emitsPromptRunnerAdapterInvocationQuarantineContent"`
	StoresPromptRunnerAdapterInvocationQuarantinePayload               bool   `json:"storesPromptRunnerAdapterInvocationQuarantinePayload"`
}

type ACPPromptRunnerAdapterInvocationQuarantineReport struct {
	Mode                                           string                                            `json:"mode"`
	SessionID                                      string                                            `json:"sessionId,omitempty"`
	AdapterRunID                                   string                                            `json:"adapterRunId,omitempty"`
	Source                                         string                                            `json:"source"`
	StopReason                                     string                                            `json:"stopReason"`
	Readiness                                      string                                            `json:"readiness"`
	Ready                                          bool                                              `json:"ready"`
	SafeSummary                                    string                                            `json:"safeSummary"`
	BlockedReasons                                 []string                                          `json:"blockedReasons"`
	AdapterInvocationQuarantineChecks              []ACPPromptRunnerAdapterInvocationQuarantineCheck `json:"adapterInvocationQuarantineChecks"`
	AdapterWiringProofReadiness                    string                                            `json:"adapterWiringProofReadiness"`
	AdapterWiringProofBlockedReasonCount           int                                               `json:"adapterWiringProofBlockedReasonCount"`
	AdapterWiringProofCheckCount                   int                                               `json:"adapterWiringProofCheckCount"`
	KillSwitchState                                string                                            `json:"killSwitchState"`
	KillSwitchEngaged                              bool                                              `json:"killSwitchEngaged"`
	RunnerAdapterInvocationQuarantineSwitchEnabled bool                                              `json:"runnerAdapterInvocationQuarantineSwitchEnabled"`
	RunnerAdapterInvocationQuarantinePolicyReady   bool                                              `json:"runnerAdapterInvocationQuarantinePolicyReady"`
	RunnerAdapterInvocationAllowlistReady          bool                                              `json:"runnerAdapterInvocationAllowlistReady"`
	RunnerAdapterInvocationDryRunEnvelopeReady     bool                                              `json:"runnerAdapterInvocationDryRunEnvelopeReady"`
	RunnerAdapterInvocationResponseBoundaryReady   bool                                              `json:"runnerAdapterInvocationResponseBoundaryReady"`
	RunnerAdapterInvocationSideEffectBoundaryReady bool                                              `json:"runnerAdapterInvocationSideEffectBoundaryReady"`
	RemoteEndpointClosed                           bool                                              `json:"remoteEndpointClosed"`
	MaxTurnRequests                                int                                               `json:"maxTurnRequests"`
	ToolCallBudget                                 int                                               `json:"toolCallBudget"`
	EventCount                                     int                                               `json:"eventCount"`
	PendingUpdateCount                             int                                               `json:"pendingUpdateCount"`
	PendingPermissionRequestCount                  int                                               `json:"pendingPermissionRequestCount"`
	ACPPromptRunnerAdapterInvocationQuarantineMeta
	CallsAdapter                                            bool `json:"callsAdapter"`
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
	StoresToolOutput                                        bool `json:"storesToolOutput"`
	StoresRawInput                                          bool `json:"storesRawInput"`
	StoresRawOutput                                         bool `json:"storesRawOutput"`
	StoresUsageCost                                         bool `json:"storesUsageCost"`
	StoresDiffContent                                       bool `json:"storesDiffContent"`
	StoresFileContent                                       bool `json:"storesFileContent"`
	StoresStdoutStderr                                      bool `json:"storesStdoutStderr"`
}

type ACPPromptRunnerAdapterInvocationQuarantine struct{}

func NewACPPromptRunnerAdapterInvocationQuarantine() ACPPromptRunnerAdapterInvocationQuarantine {
	return ACPPromptRunnerAdapterInvocationQuarantine{}
}

func (g ACPPromptRunnerAdapterInvocationQuarantine) Evaluate(request ACPPromptRunnerAdapterInvocationQuarantineRequest) (ACPPromptRunnerAdapterInvocationQuarantineReport, error) {
	parent, err := NewACPPromptRunnerAdapterWiringProof().Evaluate(acpRequestAs[ACPPromptRunnerAdapterWiringProofRequest](request))
	if err != nil {
		return ACPPromptRunnerAdapterInvocationQuarantineReport{}, err
	}
	parentInfo := acpParentInfoFromReport(parent, "PromptRunnerAdapterWiringProof")
	extraStrings, extraInts := acpParentExtras("AdapterWiringProofReadiness", "AdapterWiringProofBlockedReasonCount", "AdapterWiringProofCheckCount", parentInfo)
	var report ACPPromptRunnerAdapterInvocationQuarantineReport
	spec := acpGateReportSpec{
		mode:             "non_executing_prompt_runner_adapter_invocation_quarantine",
		fieldPrefix:      "PromptRunnerAdapterInvocationQuarantine",
		reasonPrefix:     "prompt_runner_adapter_invocation_quarantine",
		phrase:           "prompt runner adapter invocation quarantine",
		blockedReadiness: "adapter_invocation_quarantine_blocked",
		readyReadiness:   "adapter_invocation_quarantine_ready",
		checkSliceField:  "AdapterInvocationQuarantineChecks",
		checkCount:       35,
		conditions: []acpGateCondition{
			acpCondition("adapter_wiring_proof", "ready", "ready", "not_ready", parentInfo.ready, "prompt_runner_adapter_invocation_quarantine_adapter_wiring_proof_not_ready", "PromptRunnerAdapterInvocationQuarantineAdapterWiringProofReady"),
			acpSwitchCondition(request, "runner_adapter_invocation_quarantine_switch", "RunnerAdapterInvocationQuarantineSwitchEnabled", "prompt_runner_adapter_invocation_quarantine_switch_disabled"),
			acpReadyCondition(request, "runner_adapter_invocation_quarantine_policy", "RunnerAdapterInvocationQuarantinePolicyReady", "prompt_runner_adapter_invocation_quarantine_policy_not_ready"),
			acpReadyCondition(request, "runner_adapter_invocation_allowlist", "RunnerAdapterInvocationAllowlistReady", "prompt_runner_adapter_invocation_quarantine_allowlist_not_ready", "PromptRunnerAdapterInvocationQuarantineAllowlistReady"),
			acpReadyCondition(request, "runner_adapter_invocation_dry_run_envelope", "RunnerAdapterInvocationDryRunEnvelopeReady", "prompt_runner_adapter_invocation_quarantine_dry_run_envelope_not_ready", "PromptRunnerAdapterInvocationQuarantineDryRunEnvelopeReady"),
			acpReadyCondition(request, "runner_adapter_invocation_response_boundary", "RunnerAdapterInvocationResponseBoundaryReady", "prompt_runner_adapter_invocation_quarantine_response_boundary_not_ready", "PromptRunnerAdapterInvocationQuarantineResponseBoundaryReady"),
			acpReadyCondition(request, "runner_adapter_invocation_side_effect_boundary", "RunnerAdapterInvocationSideEffectBoundaryReady", "prompt_runner_adapter_invocation_quarantine_side_effect_boundary_not_ready", "PromptRunnerAdapterInvocationQuarantineSideEffectBoundaryReady"),
		},
		dangers: []acpGateDanger{
			acpDanger(request, "ModelRunnerStartEnabled", "prompt_runner_adapter_invocation_quarantine"),
			acpDanger(request, "ToolRunnerStartEnabled", "prompt_runner_adapter_invocation_quarantine"),
			acpPayloadStorageDanger("RunnerAdapterInvocationQuarantinePayloadStorageEnabled", "prompt_runner_adapter_invocation_quarantine"),
		},
		extraStrings: extraStrings,
		extraInts:    extraInts,
	}
	if err := buildACPNonExecutingGateReport(&report, request, spec); err != nil {
		return ACPPromptRunnerAdapterInvocationQuarantineReport{}, err
	}
	return report, nil
}

func (s *Server) NewPromptRunnerAdapterInvocationQuarantineReport(request ACPPromptRunnerAdapterInvocationQuarantineRequest) (ACPPromptRunnerAdapterInvocationQuarantineReport, error) {
	sessionID := strings.TrimSpace(request.SessionID)
	if sessionID != "" && !s.hasSession(sessionID) {
		return ACPPromptRunnerAdapterInvocationQuarantineReport{}, errors.New("sessionId is unknown")
	}
	if sessionID != "" && strings.TrimSpace(request.AdapterRunID) != "" {
		s.mu.Lock()
		run, ok := s.activeRuns[sessionID]
		s.mu.Unlock()
		if !ok || run.ID != sanitizeUpdateIdentifier(request.AdapterRunID) {
			return ACPPromptRunnerAdapterInvocationQuarantineReport{}, errors.New("adapterRunId does not match active prompt run")
		}
	}
	return NewACPPromptRunnerAdapterInvocationQuarantine().Evaluate(request)
}
