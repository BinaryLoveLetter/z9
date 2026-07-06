package acp

import (
	"errors"
	"strings"
)

type ACPPromptRunnerAdapterResultQuarantineRequest struct {
	ACPPromptRunnerAdapterInvocationQuarantineRequest
	RunnerAdapterResultQuarantineSwitchEnabled         bool
	RunnerAdapterResultQuarantinePolicyReady           bool
	RunnerAdapterResultEnvelopeReady                   bool
	RunnerAdapterResponseCaptureQuarantineReady        bool
	RunnerAdapterResultFailureEnvelopeReady            bool
	RunnerAdapterResultRedactionReady                  bool
	RunnerAdapterResultQuarantinePayloadStorageEnabled bool
}

type ACPPromptRunnerAdapterResultQuarantineCheck struct {
	Condition           string `json:"condition"`
	RequiredState       string `json:"requiredState"`
	ActualState         string `json:"actualState"`
	Ready               bool   `json:"ready"`
	BlocksAdapterResult bool   `json:"blocksAdapterResult"`
	BlockedReason       string `json:"blockedReason,omitempty"`
}

type ACPPromptRunnerAdapterResultQuarantineMeta struct {
	PromptRunnerAdapterResultQuarantineMode                                 string `json:"promptRunnerAdapterResultQuarantineMode,omitempty"`
	PromptRunnerAdapterResultQuarantineReady                                bool   `json:"promptRunnerAdapterResultQuarantineReady"`
	PromptRunnerAdapterResultQuarantineSkeleton                             bool   `json:"promptRunnerAdapterResultQuarantineSkeleton"`
	PromptRunnerAdapterResultQuarantineAllowed                              bool   `json:"promptRunnerAdapterResultQuarantineAllowed"`
	PromptRunnerAdapterResultQuarantineMethodCallable                       bool   `json:"promptRunnerAdapterResultQuarantineMethodCallable"`
	PromptRunnerAdapterResultQuarantineEvaluatesAdapterInvocationQuarantine bool   `json:"promptRunnerAdapterResultQuarantineEvaluatesAdapterInvocationQuarantine"`
	PromptRunnerAdapterResultQuarantineAdapterInvocationQuarantineReady     bool   `json:"promptRunnerAdapterResultQuarantineAdapterInvocationQuarantineReady"`
	PromptRunnerAdapterResultQuarantineSwitchEnabled                        bool   `json:"promptRunnerAdapterResultQuarantineSwitchEnabled"`
	PromptRunnerAdapterResultQuarantineKillSwitchDisengaged                 bool   `json:"promptRunnerAdapterResultQuarantineKillSwitchDisengaged"`
	PromptRunnerAdapterResultQuarantinePolicyReady                          bool   `json:"promptRunnerAdapterResultQuarantinePolicyReady"`
	PromptRunnerAdapterResultQuarantineEnvelopeReady                        bool   `json:"promptRunnerAdapterResultQuarantineEnvelopeReady"`
	PromptRunnerAdapterResultQuarantineResponseCaptureReady                 bool   `json:"promptRunnerAdapterResultQuarantineResponseCaptureReady"`
	PromptRunnerAdapterResultQuarantineFailureEnvelopeReady                 bool   `json:"promptRunnerAdapterResultQuarantineFailureEnvelopeReady"`
	PromptRunnerAdapterResultQuarantineRedactionReady                       bool   `json:"promptRunnerAdapterResultQuarantineRedactionReady"`
	PromptRunnerAdapterResultQuarantineRemoteEndpointClosed                 bool   `json:"promptRunnerAdapterResultQuarantineRemoteEndpointClosed"`
	PromptRunnerAdapterResultQuarantineNoStorePolicyReady                   bool   `json:"promptRunnerAdapterResultQuarantineNoStorePolicyReady"`
	PromptRunnerAdapterResultQuarantineBlockedReasonCount                   int    `json:"promptRunnerAdapterResultQuarantineBlockedReasonCount"`
	PromptRunnerAdapterResultQuarantineCheckCount                           int    `json:"promptRunnerAdapterResultQuarantineCheckCount"`
	PromptRunnerAdapterResultQuarantineSummaryCount                         int    `json:"promptRunnerAdapterResultQuarantineSummaryCount"`
	PromptRunnerAdapterResultQuarantineCallsAdapter                         bool   `json:"promptRunnerAdapterResultQuarantineCallsAdapter"`
	PromptRunnerAdapterResultQuarantineConsumesAdapterResult                bool   `json:"promptRunnerAdapterResultQuarantineConsumesAdapterResult"`
	PromptRunnerAdapterResultQuarantineStartsRunner                         bool   `json:"promptRunnerAdapterResultQuarantineStartsRunner"`
	PromptRunnerAdapterResultQuarantinePassesControl                        bool   `json:"promptRunnerAdapterResultQuarantinePassesControl"`
	PromptRunnerAdapterResultQuarantineCallsModelRunner                     bool   `json:"promptRunnerAdapterResultQuarantineCallsModelRunner"`
	PromptRunnerAdapterResultQuarantineCallsToolRunner                      bool   `json:"promptRunnerAdapterResultQuarantineCallsToolRunner"`
	PromptRunnerAdapterResultQuarantineStartsModelRunner                    bool   `json:"promptRunnerAdapterResultQuarantineStartsModelRunner"`
	PromptRunnerAdapterResultQuarantineStartsToolRunner                     bool   `json:"promptRunnerAdapterResultQuarantineStartsToolRunner"`
	PromptRunnerAdapterResultQuarantineFlushesPendingResponse               bool   `json:"promptRunnerAdapterResultQuarantineFlushesPendingResponse"`
	PromptRunnerAdapterResultQuarantineCompletesPrompt                      bool   `json:"promptRunnerAdapterResultQuarantineCompletesPrompt"`
	PromptRunnerAdapterResultQuarantineDispatchesClientResponse             bool   `json:"promptRunnerAdapterResultQuarantineDispatchesClientResponse"`
	EmitsPromptRunnerAdapterResultQuarantineContent                         bool   `json:"emitsPromptRunnerAdapterResultQuarantineContent"`
	StoresPromptRunnerAdapterResultQuarantinePayload                        bool   `json:"storesPromptRunnerAdapterResultQuarantinePayload"`
}

type ACPPromptRunnerAdapterResultQuarantineReport struct {
	Mode                                          string                                        `json:"mode"`
	SessionID                                     string                                        `json:"sessionId,omitempty"`
	AdapterRunID                                  string                                        `json:"adapterRunId,omitempty"`
	Source                                        string                                        `json:"source"`
	StopReason                                    string                                        `json:"stopReason"`
	Readiness                                     string                                        `json:"readiness"`
	Ready                                         bool                                          `json:"ready"`
	SafeSummary                                   string                                        `json:"safeSummary"`
	BlockedReasons                                []string                                      `json:"blockedReasons"`
	AdapterResultQuarantineChecks                 []ACPPromptRunnerAdapterResultQuarantineCheck `json:"adapterResultQuarantineChecks"`
	AdapterInvocationQuarantineReadiness          string                                        `json:"adapterInvocationQuarantineReadiness"`
	AdapterInvocationQuarantineBlockedReasonCount int                                           `json:"adapterInvocationQuarantineBlockedReasonCount"`
	AdapterInvocationQuarantineCheckCount         int                                           `json:"adapterInvocationQuarantineCheckCount"`
	KillSwitchState                               string                                        `json:"killSwitchState"`
	KillSwitchEngaged                             bool                                          `json:"killSwitchEngaged"`
	RunnerAdapterResultQuarantineSwitchEnabled    bool                                          `json:"runnerAdapterResultQuarantineSwitchEnabled"`
	RunnerAdapterResultQuarantinePolicyReady      bool                                          `json:"runnerAdapterResultQuarantinePolicyReady"`
	RunnerAdapterResultEnvelopeReady              bool                                          `json:"runnerAdapterResultEnvelopeReady"`
	RunnerAdapterResponseCaptureQuarantineReady   bool                                          `json:"runnerAdapterResponseCaptureQuarantineReady"`
	RunnerAdapterResultFailureEnvelopeReady       bool                                          `json:"runnerAdapterResultFailureEnvelopeReady"`
	RunnerAdapterResultRedactionReady             bool                                          `json:"runnerAdapterResultRedactionReady"`
	RemoteEndpointClosed                          bool                                          `json:"remoteEndpointClosed"`
	MaxTurnRequests                               int                                           `json:"maxTurnRequests"`
	ToolCallBudget                                int                                           `json:"toolCallBudget"`
	EventCount                                    int                                           `json:"eventCount"`
	PendingUpdateCount                            int                                           `json:"pendingUpdateCount"`
	PendingPermissionRequestCount                 int                                           `json:"pendingPermissionRequestCount"`
	ACPPromptRunnerAdapterResultQuarantineMeta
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
	StoresToolOutput                                        bool `json:"storesToolOutput"`
	StoresRawInput                                          bool `json:"storesRawInput"`
	StoresRawOutput                                         bool `json:"storesRawOutput"`
	StoresUsageCost                                         bool `json:"storesUsageCost"`
	StoresDiffContent                                       bool `json:"storesDiffContent"`
	StoresFileContent                                       bool `json:"storesFileContent"`
	StoresStdoutStderr                                      bool `json:"storesStdoutStderr"`
}

type ACPPromptRunnerAdapterResultQuarantine struct{}

func NewACPPromptRunnerAdapterResultQuarantine() ACPPromptRunnerAdapterResultQuarantine {
	return ACPPromptRunnerAdapterResultQuarantine{}
}

func (g ACPPromptRunnerAdapterResultQuarantine) Evaluate(request ACPPromptRunnerAdapterResultQuarantineRequest) (ACPPromptRunnerAdapterResultQuarantineReport, error) {
	parent, err := NewACPPromptRunnerAdapterInvocationQuarantine().Evaluate(acpRequestAs[ACPPromptRunnerAdapterInvocationQuarantineRequest](request))
	if err != nil {
		return ACPPromptRunnerAdapterResultQuarantineReport{}, err
	}
	parentInfo := acpParentInfoFromReport(parent, "PromptRunnerAdapterInvocationQuarantine")
	extraStrings, extraInts := acpParentExtras("AdapterInvocationQuarantineReadiness", "AdapterInvocationQuarantineBlockedReasonCount", "AdapterInvocationQuarantineCheckCount", parentInfo)
	var report ACPPromptRunnerAdapterResultQuarantineReport
	spec := acpGateReportSpec{
		mode:             "non_executing_prompt_runner_adapter_result_quarantine",
		fieldPrefix:      "PromptRunnerAdapterResultQuarantine",
		reasonPrefix:     "prompt_runner_adapter_result_quarantine",
		phrase:           "prompt runner adapter result quarantine",
		blockedReadiness: "adapter_result_quarantine_blocked",
		readyReadiness:   "adapter_result_quarantine_ready",
		checkSliceField:  "AdapterResultQuarantineChecks",
		checkCount:       36,
		conditions: []acpGateCondition{
			acpCondition("adapter_invocation_quarantine", "ready", "ready", "not_ready", parentInfo.ready, "prompt_runner_adapter_result_quarantine_adapter_invocation_quarantine_not_ready", "PromptRunnerAdapterResultQuarantineAdapterInvocationQuarantineReady"),
			acpSwitchCondition(request, "runner_adapter_result_quarantine_switch", "RunnerAdapterResultQuarantineSwitchEnabled", "prompt_runner_adapter_result_quarantine_switch_disabled"),
			acpReadyCondition(request, "runner_adapter_result_quarantine_policy", "RunnerAdapterResultQuarantinePolicyReady", "prompt_runner_adapter_result_quarantine_policy_not_ready"),
			acpReadyCondition(request, "runner_adapter_result_envelope", "RunnerAdapterResultEnvelopeReady", "prompt_runner_adapter_result_quarantine_envelope_not_ready", "PromptRunnerAdapterResultQuarantineEnvelopeReady"),
			acpReadyCondition(request, "runner_adapter_response_capture", "RunnerAdapterResponseCaptureQuarantineReady", "prompt_runner_adapter_result_quarantine_response_capture_not_ready", "PromptRunnerAdapterResultQuarantineResponseCaptureReady"),
			acpReadyCondition(request, "runner_adapter_result_failure_envelope", "RunnerAdapterResultFailureEnvelopeReady", "prompt_runner_adapter_result_quarantine_failure_envelope_not_ready", "PromptRunnerAdapterResultQuarantineFailureEnvelopeReady"),
			acpReadyCondition(request, "runner_adapter_result_redaction", "RunnerAdapterResultRedactionReady", "prompt_runner_adapter_result_quarantine_redaction_not_ready", "PromptRunnerAdapterResultQuarantineRedactionReady"),
		},
		dangers: []acpGateDanger{
			acpDanger(request, "ModelRunnerStartEnabled", "prompt_runner_adapter_result_quarantine"),
			acpDanger(request, "ToolRunnerStartEnabled", "prompt_runner_adapter_result_quarantine"),
			acpPayloadStorageDanger("RunnerAdapterResultQuarantinePayloadStorageEnabled", "prompt_runner_adapter_result_quarantine"),
		},
		extraStrings: extraStrings,
		extraInts:    extraInts,
	}
	if err := buildACPNonExecutingGateReport(&report, request, spec); err != nil {
		return ACPPromptRunnerAdapterResultQuarantineReport{}, err
	}
	return report, nil
}

func (s *Server) NewPromptRunnerAdapterResultQuarantineReport(request ACPPromptRunnerAdapterResultQuarantineRequest) (ACPPromptRunnerAdapterResultQuarantineReport, error) {
	sessionID := strings.TrimSpace(request.SessionID)
	if sessionID != "" && !s.hasSession(sessionID) {
		return ACPPromptRunnerAdapterResultQuarantineReport{}, errors.New("sessionId is unknown")
	}
	if sessionID != "" && strings.TrimSpace(request.AdapterRunID) != "" {
		s.mu.Lock()
		run, ok := s.activeRuns[sessionID]
		s.mu.Unlock()
		if !ok || run.ID != sanitizeUpdateIdentifier(request.AdapterRunID) {
			return ACPPromptRunnerAdapterResultQuarantineReport{}, errors.New("adapterRunId does not match active prompt run")
		}
	}
	return NewACPPromptRunnerAdapterResultQuarantine().Evaluate(request)
}
