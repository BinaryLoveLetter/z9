package acp

import (
	"errors"
	"strings"
)

type ACPPromptRunnerResponseDispatchQuarantineRequest struct {
	ACPPromptRunnerAdapterResultQuarantineRequest
	RunnerResponseDispatchQuarantineSwitchEnabled         bool
	RunnerResponseDispatchQuarantinePolicyReady           bool
	RunnerResponseDispatchEnvelopeReady                   bool
	RunnerClientResponseQuarantineReady                   bool
	RunnerCompletionHandoffReady                          bool
	RunnerResponseDispatchRedactionReady                  bool
	RunnerResponseDispatchQuarantinePayloadStorageEnabled bool
}

type ACPPromptRunnerResponseDispatchQuarantineCheck struct {
	Condition              string `json:"condition"`
	RequiredState          string `json:"requiredState"`
	ActualState            string `json:"actualState"`
	Ready                  bool   `json:"ready"`
	BlocksResponseDispatch bool   `json:"blocksResponseDispatch"`
	BlockedReason          string `json:"blockedReason,omitempty"`
}

type ACPPromptRunnerResponseDispatchQuarantineMeta struct {
	PromptRunnerResponseDispatchQuarantineMode                     string `json:"promptRunnerResponseDispatchQuarantineMode,omitempty"`
	PromptRunnerResponseDispatchQuarantineReady                    bool   `json:"promptRunnerResponseDispatchQuarantineReady"`
	PromptRunnerResponseDispatchQuarantineSkeleton                 bool   `json:"promptRunnerResponseDispatchQuarantineSkeleton"`
	PromptRunnerResponseDispatchQuarantineAllowed                  bool   `json:"promptRunnerResponseDispatchQuarantineAllowed"`
	PromptRunnerResponseDispatchQuarantineMethodCallable           bool   `json:"promptRunnerResponseDispatchQuarantineMethodCallable"`
	PromptRunnerResponseDispatchQuarantineEvaluatesAdapterResult   bool   `json:"promptRunnerResponseDispatchQuarantineEvaluatesAdapterResult"`
	PromptRunnerResponseDispatchQuarantineAdapterResultReady       bool   `json:"promptRunnerResponseDispatchQuarantineAdapterResultReady"`
	PromptRunnerResponseDispatchQuarantineSwitchEnabled            bool   `json:"promptRunnerResponseDispatchQuarantineSwitchEnabled"`
	PromptRunnerResponseDispatchQuarantineKillSwitchDisengaged     bool   `json:"promptRunnerResponseDispatchQuarantineKillSwitchDisengaged"`
	PromptRunnerResponseDispatchQuarantinePolicyReady              bool   `json:"promptRunnerResponseDispatchQuarantinePolicyReady"`
	PromptRunnerResponseDispatchQuarantineEnvelopeReady            bool   `json:"promptRunnerResponseDispatchQuarantineEnvelopeReady"`
	PromptRunnerResponseDispatchQuarantineClientResponseReady      bool   `json:"promptRunnerResponseDispatchQuarantineClientResponseReady"`
	PromptRunnerResponseDispatchQuarantineCompletionHandoffReady   bool   `json:"promptRunnerResponseDispatchQuarantineCompletionHandoffReady"`
	PromptRunnerResponseDispatchQuarantineRedactionReady           bool   `json:"promptRunnerResponseDispatchQuarantineRedactionReady"`
	PromptRunnerResponseDispatchQuarantineRemoteEndpointClosed     bool   `json:"promptRunnerResponseDispatchQuarantineRemoteEndpointClosed"`
	PromptRunnerResponseDispatchQuarantineNoStorePolicyReady       bool   `json:"promptRunnerResponseDispatchQuarantineNoStorePolicyReady"`
	PromptRunnerResponseDispatchQuarantineBlockedReasonCount       int    `json:"promptRunnerResponseDispatchQuarantineBlockedReasonCount"`
	PromptRunnerResponseDispatchQuarantineCheckCount               int    `json:"promptRunnerResponseDispatchQuarantineCheckCount"`
	PromptRunnerResponseDispatchQuarantineSummaryCount             int    `json:"promptRunnerResponseDispatchQuarantineSummaryCount"`
	PromptRunnerResponseDispatchQuarantineCallsAdapter             bool   `json:"promptRunnerResponseDispatchQuarantineCallsAdapter"`
	PromptRunnerResponseDispatchQuarantineConsumesAdapterResult    bool   `json:"promptRunnerResponseDispatchQuarantineConsumesAdapterResult"`
	PromptRunnerResponseDispatchQuarantineStartsRunner             bool   `json:"promptRunnerResponseDispatchQuarantineStartsRunner"`
	PromptRunnerResponseDispatchQuarantinePassesControl            bool   `json:"promptRunnerResponseDispatchQuarantinePassesControl"`
	PromptRunnerResponseDispatchQuarantineCallsModelRunner         bool   `json:"promptRunnerResponseDispatchQuarantineCallsModelRunner"`
	PromptRunnerResponseDispatchQuarantineCallsToolRunner          bool   `json:"promptRunnerResponseDispatchQuarantineCallsToolRunner"`
	PromptRunnerResponseDispatchQuarantineStartsModelRunner        bool   `json:"promptRunnerResponseDispatchQuarantineStartsModelRunner"`
	PromptRunnerResponseDispatchQuarantineStartsToolRunner         bool   `json:"promptRunnerResponseDispatchQuarantineStartsToolRunner"`
	PromptRunnerResponseDispatchQuarantineFlushesPendingResponse   bool   `json:"promptRunnerResponseDispatchQuarantineFlushesPendingResponse"`
	PromptRunnerResponseDispatchQuarantineCompletesPrompt          bool   `json:"promptRunnerResponseDispatchQuarantineCompletesPrompt"`
	PromptRunnerResponseDispatchQuarantineDispatchesClientResponse bool   `json:"promptRunnerResponseDispatchQuarantineDispatchesClientResponse"`
	EmitsPromptRunnerResponseDispatchQuarantineContent             bool   `json:"emitsPromptRunnerResponseDispatchQuarantineContent"`
	StoresPromptRunnerResponseDispatchQuarantinePayload            bool   `json:"storesPromptRunnerResponseDispatchQuarantinePayload"`
}

type ACPPromptRunnerResponseDispatchQuarantineReport struct {
	Mode                                          string                                           `json:"mode"`
	SessionID                                     string                                           `json:"sessionId,omitempty"`
	AdapterRunID                                  string                                           `json:"adapterRunId,omitempty"`
	Source                                        string                                           `json:"source"`
	StopReason                                    string                                           `json:"stopReason"`
	Readiness                                     string                                           `json:"readiness"`
	Ready                                         bool                                             `json:"ready"`
	SafeSummary                                   string                                           `json:"safeSummary"`
	BlockedReasons                                []string                                         `json:"blockedReasons"`
	ResponseDispatchQuarantineChecks              []ACPPromptRunnerResponseDispatchQuarantineCheck `json:"responseDispatchQuarantineChecks"`
	AdapterResultQuarantineReadiness              string                                           `json:"adapterResultQuarantineReadiness"`
	AdapterResultQuarantineBlockedReasonCount     int                                              `json:"adapterResultQuarantineBlockedReasonCount"`
	AdapterResultQuarantineCheckCount             int                                              `json:"adapterResultQuarantineCheckCount"`
	KillSwitchState                               string                                           `json:"killSwitchState"`
	KillSwitchEngaged                             bool                                             `json:"killSwitchEngaged"`
	RunnerResponseDispatchQuarantineSwitchEnabled bool                                             `json:"runnerResponseDispatchQuarantineSwitchEnabled"`
	RunnerResponseDispatchQuarantinePolicyReady   bool                                             `json:"runnerResponseDispatchQuarantinePolicyReady"`
	RunnerResponseDispatchEnvelopeReady           bool                                             `json:"runnerResponseDispatchEnvelopeReady"`
	RunnerClientResponseQuarantineReady           bool                                             `json:"runnerClientResponseQuarantineReady"`
	RunnerCompletionHandoffReady                  bool                                             `json:"runnerCompletionHandoffReady"`
	RunnerResponseDispatchRedactionReady          bool                                             `json:"runnerResponseDispatchRedactionReady"`
	RemoteEndpointClosed                          bool                                             `json:"remoteEndpointClosed"`
	MaxTurnRequests                               int                                              `json:"maxTurnRequests"`
	ToolCallBudget                                int                                              `json:"toolCallBudget"`
	EventCount                                    int                                              `json:"eventCount"`
	PendingUpdateCount                            int                                              `json:"pendingUpdateCount"`
	PendingPermissionRequestCount                 int                                              `json:"pendingPermissionRequestCount"`
	ACPPromptRunnerResponseDispatchQuarantineMeta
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
	StoresToolOutput                                        bool `json:"storesToolOutput"`
	StoresRawInput                                          bool `json:"storesRawInput"`
	StoresRawOutput                                         bool `json:"storesRawOutput"`
	StoresUsageCost                                         bool `json:"storesUsageCost"`
	StoresDiffContent                                       bool `json:"storesDiffContent"`
	StoresFileContent                                       bool `json:"storesFileContent"`
	StoresStdoutStderr                                      bool `json:"storesStdoutStderr"`
}

type ACPPromptRunnerResponseDispatchQuarantine struct{}

func NewACPPromptRunnerResponseDispatchQuarantine() ACPPromptRunnerResponseDispatchQuarantine {
	return ACPPromptRunnerResponseDispatchQuarantine{}
}

func (g ACPPromptRunnerResponseDispatchQuarantine) Evaluate(request ACPPromptRunnerResponseDispatchQuarantineRequest) (ACPPromptRunnerResponseDispatchQuarantineReport, error) {
	parent, err := NewACPPromptRunnerAdapterResultQuarantine().Evaluate(acpRequestAs[ACPPromptRunnerAdapterResultQuarantineRequest](request))
	if err != nil {
		return ACPPromptRunnerResponseDispatchQuarantineReport{}, err
	}
	parentInfo := acpParentInfoFromReport(parent, "PromptRunnerAdapterResultQuarantine")
	extraStrings, extraInts := acpParentExtras("AdapterResultQuarantineReadiness", "AdapterResultQuarantineBlockedReasonCount", "AdapterResultQuarantineCheckCount", parentInfo)
	var report ACPPromptRunnerResponseDispatchQuarantineReport
	spec := acpGateReportSpec{
		mode:             "non_executing_prompt_runner_response_dispatch_quarantine",
		fieldPrefix:      "PromptRunnerResponseDispatchQuarantine",
		reasonPrefix:     "prompt_runner_response_dispatch_quarantine",
		phrase:           "prompt runner response dispatch quarantine",
		blockedReadiness: "response_dispatch_quarantine_blocked",
		readyReadiness:   "response_dispatch_quarantine_ready",
		checkSliceField:  "ResponseDispatchQuarantineChecks",
		checkCount:       37,
		conditions: []acpGateCondition{
			acpCondition("adapter_result_quarantine", "ready", "ready", "not_ready", parentInfo.ready, "prompt_runner_response_dispatch_quarantine_adapter_result_not_ready", "PromptRunnerResponseDispatchQuarantineAdapterResultReady"),
			acpSwitchCondition(request, "runner_response_dispatch_quarantine_switch", "RunnerResponseDispatchQuarantineSwitchEnabled", "prompt_runner_response_dispatch_quarantine_switch_disabled"),
			acpReadyCondition(request, "runner_response_dispatch_quarantine_policy", "RunnerResponseDispatchQuarantinePolicyReady", "prompt_runner_response_dispatch_quarantine_policy_not_ready"),
			acpReadyCondition(request, "runner_response_dispatch_envelope", "RunnerResponseDispatchEnvelopeReady", "prompt_runner_response_dispatch_quarantine_envelope_not_ready", "PromptRunnerResponseDispatchQuarantineEnvelopeReady"),
			acpReadyCondition(request, "runner_client_response", "RunnerClientResponseQuarantineReady", "prompt_runner_response_dispatch_quarantine_client_response_not_ready", "PromptRunnerResponseDispatchQuarantineClientResponseReady"),
			acpReadyCondition(request, "runner_completion_handoff", "RunnerCompletionHandoffReady", "prompt_runner_response_dispatch_quarantine_completion_handoff_not_ready", "PromptRunnerResponseDispatchQuarantineCompletionHandoffReady"),
			acpReadyCondition(request, "runner_response_dispatch_redaction", "RunnerResponseDispatchRedactionReady", "prompt_runner_response_dispatch_quarantine_redaction_not_ready", "PromptRunnerResponseDispatchQuarantineRedactionReady"),
		},
		dangers: []acpGateDanger{
			acpDanger(request, "ModelRunnerStartEnabled", "prompt_runner_response_dispatch_quarantine"),
			acpDanger(request, "ToolRunnerStartEnabled", "prompt_runner_response_dispatch_quarantine"),
			acpPayloadStorageDanger("RunnerResponseDispatchQuarantinePayloadStorageEnabled", "prompt_runner_response_dispatch_quarantine"),
		},
		extraStrings: extraStrings,
		extraInts:    extraInts,
	}
	if err := buildACPNonExecutingGateReport(&report, request, spec); err != nil {
		return ACPPromptRunnerResponseDispatchQuarantineReport{}, err
	}
	return report, nil
}

func (s *Server) NewPromptRunnerResponseDispatchQuarantineReport(request ACPPromptRunnerResponseDispatchQuarantineRequest) (ACPPromptRunnerResponseDispatchQuarantineReport, error) {
	sessionID := strings.TrimSpace(request.SessionID)
	if sessionID != "" && !s.hasSession(sessionID) {
		return ACPPromptRunnerResponseDispatchQuarantineReport{}, errors.New("sessionId is unknown")
	}
	if sessionID != "" && strings.TrimSpace(request.AdapterRunID) != "" {
		s.mu.Lock()
		run, ok := s.activeRuns[sessionID]
		s.mu.Unlock()
		if !ok || run.ID != sanitizeUpdateIdentifier(request.AdapterRunID) {
			return ACPPromptRunnerResponseDispatchQuarantineReport{}, errors.New("adapterRunId does not match active prompt run")
		}
	}
	return NewACPPromptRunnerResponseDispatchQuarantine().Evaluate(request)
}
