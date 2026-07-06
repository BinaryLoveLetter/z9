package acp

import (
	"errors"
	"strings"
)

type ACPPromptRunnerAdapterWiringProofRequest struct {
	ACPPromptRunnerControlledActivationEntryRequest
	RunnerAdapterWiringProofSwitchEnabled         bool
	RunnerAdapterWiringReady                      bool
	RunnerAdapterRollbackDrillReady               bool
	RunnerAdapterFailureEnvelopeReady             bool
	RunnerAdapterBoundaryReady                    bool
	RunnerAdapterWiringProofPayloadStorageEnabled bool
}

type ACPPromptRunnerAdapterWiringProofCheck struct {
	Condition           string `json:"condition"`
	RequiredState       string `json:"requiredState"`
	ActualState         string `json:"actualState"`
	Ready               bool   `json:"ready"`
	BlocksAdapterWiring bool   `json:"blocksAdapterWiring"`
	BlockedReason       string `json:"blockedReason,omitempty"`
}

type ACPPromptRunnerAdapterWiringProofMeta struct {
	PromptRunnerAdapterWiringProofMode                               string `json:"promptRunnerAdapterWiringProofMode,omitempty"`
	PromptRunnerAdapterWiringProofReady                              bool   `json:"promptRunnerAdapterWiringProofReady"`
	PromptRunnerAdapterWiringProofSkeleton                           bool   `json:"promptRunnerAdapterWiringProofSkeleton"`
	PromptRunnerAdapterWiringProofAllowed                            bool   `json:"promptRunnerAdapterWiringProofAllowed"`
	PromptRunnerAdapterWiringProofMethodCallable                     bool   `json:"promptRunnerAdapterWiringProofMethodCallable"`
	PromptRunnerAdapterWiringProofEvaluatesControlledActivationEntry bool   `json:"promptRunnerAdapterWiringProofEvaluatesControlledActivationEntry"`
	PromptRunnerAdapterWiringProofControlledActivationEntryReady     bool   `json:"promptRunnerAdapterWiringProofControlledActivationEntryReady"`
	PromptRunnerAdapterWiringProofSwitchEnabled                      bool   `json:"promptRunnerAdapterWiringProofSwitchEnabled"`
	PromptRunnerAdapterWiringProofKillSwitchDisengaged               bool   `json:"promptRunnerAdapterWiringProofKillSwitchDisengaged"`
	PromptRunnerAdapterWiringProofAdapterWiringReady                 bool   `json:"promptRunnerAdapterWiringProofAdapterWiringReady"`
	PromptRunnerAdapterWiringProofRollbackDrillReady                 bool   `json:"promptRunnerAdapterWiringProofRollbackDrillReady"`
	PromptRunnerAdapterWiringProofFailureEnvelopeReady               bool   `json:"promptRunnerAdapterWiringProofFailureEnvelopeReady"`
	PromptRunnerAdapterWiringProofAdapterBoundaryReady               bool   `json:"promptRunnerAdapterWiringProofAdapterBoundaryReady"`
	PromptRunnerAdapterWiringProofRemoteEndpointClosed               bool   `json:"promptRunnerAdapterWiringProofRemoteEndpointClosed"`
	PromptRunnerAdapterWiringProofNoStorePolicyReady                 bool   `json:"promptRunnerAdapterWiringProofNoStorePolicyReady"`
	PromptRunnerAdapterWiringProofBlockedReasonCount                 int    `json:"promptRunnerAdapterWiringProofBlockedReasonCount"`
	PromptRunnerAdapterWiringProofCheckCount                         int    `json:"promptRunnerAdapterWiringProofCheckCount"`
	PromptRunnerAdapterWiringProofSummaryCount                       int    `json:"promptRunnerAdapterWiringProofSummaryCount"`
	PromptRunnerAdapterWiringProofStartsRunner                       bool   `json:"promptRunnerAdapterWiringProofStartsRunner"`
	PromptRunnerAdapterWiringProofPassesControl                      bool   `json:"promptRunnerAdapterWiringProofPassesControl"`
	PromptRunnerAdapterWiringProofCallsModelRunner                   bool   `json:"promptRunnerAdapterWiringProofCallsModelRunner"`
	PromptRunnerAdapterWiringProofCallsToolRunner                    bool   `json:"promptRunnerAdapterWiringProofCallsToolRunner"`
	PromptRunnerAdapterWiringProofStartsModelRunner                  bool   `json:"promptRunnerAdapterWiringProofStartsModelRunner"`
	PromptRunnerAdapterWiringProofStartsToolRunner                   bool   `json:"promptRunnerAdapterWiringProofStartsToolRunner"`
	PromptRunnerAdapterWiringProofFlushesPendingResponse             bool   `json:"promptRunnerAdapterWiringProofFlushesPendingResponse"`
	PromptRunnerAdapterWiringProofCompletesPrompt                    bool   `json:"promptRunnerAdapterWiringProofCompletesPrompt"`
	PromptRunnerAdapterWiringProofDispatchesClientResponse           bool   `json:"promptRunnerAdapterWiringProofDispatchesClientResponse"`
	EmitsPromptRunnerAdapterWiringProofContent                       bool   `json:"emitsPromptRunnerAdapterWiringProofContent"`
	StoresPromptRunnerAdapterWiringProofPayload                      bool   `json:"storesPromptRunnerAdapterWiringProofPayload"`
}

type ACPPromptRunnerAdapterWiringProofReport struct {
	Mode                                        string                                   `json:"mode"`
	SessionID                                   string                                   `json:"sessionId,omitempty"`
	AdapterRunID                                string                                   `json:"adapterRunId,omitempty"`
	Source                                      string                                   `json:"source"`
	StopReason                                  string                                   `json:"stopReason"`
	Readiness                                   string                                   `json:"readiness"`
	Ready                                       bool                                     `json:"ready"`
	SafeSummary                                 string                                   `json:"safeSummary"`
	BlockedReasons                              []string                                 `json:"blockedReasons"`
	AdapterWiringProofChecks                    []ACPPromptRunnerAdapterWiringProofCheck `json:"adapterWiringProofChecks"`
	ControlledActivationEntryReadiness          string                                   `json:"controlledActivationEntryReadiness"`
	ControlledActivationEntryBlockedReasonCount int                                      `json:"controlledActivationEntryBlockedReasonCount"`
	ControlledActivationEntryCheckCount         int                                      `json:"controlledActivationEntryCheckCount"`
	KillSwitchState                             string                                   `json:"killSwitchState"`
	KillSwitchEngaged                           bool                                     `json:"killSwitchEngaged"`
	RunnerAdapterWiringProofSwitchEnabled       bool                                     `json:"runnerAdapterWiringProofSwitchEnabled"`
	RunnerAdapterWiringReady                    bool                                     `json:"runnerAdapterWiringReady"`
	RunnerAdapterRollbackDrillReady             bool                                     `json:"runnerAdapterRollbackDrillReady"`
	RunnerAdapterFailureEnvelopeReady           bool                                     `json:"runnerAdapterFailureEnvelopeReady"`
	RunnerAdapterBoundaryReady                  bool                                     `json:"runnerAdapterBoundaryReady"`
	RemoteEndpointClosed                        bool                                     `json:"remoteEndpointClosed"`
	MaxTurnRequests                             int                                      `json:"maxTurnRequests"`
	ToolCallBudget                              int                                      `json:"toolCallBudget"`
	EventCount                                  int                                      `json:"eventCount"`
	PendingUpdateCount                          int                                      `json:"pendingUpdateCount"`
	PendingPermissionRequestCount               int                                      `json:"pendingPermissionRequestCount"`
	ACPPromptRunnerAdapterWiringProofMeta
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
	StoresToolOutput                                        bool `json:"storesToolOutput"`
	StoresRawInput                                          bool `json:"storesRawInput"`
	StoresRawOutput                                         bool `json:"storesRawOutput"`
	StoresUsageCost                                         bool `json:"storesUsageCost"`
	StoresDiffContent                                       bool `json:"storesDiffContent"`
	StoresFileContent                                       bool `json:"storesFileContent"`
	StoresStdoutStderr                                      bool `json:"storesStdoutStderr"`
}

type ACPPromptRunnerAdapterWiringProof struct{}

func NewACPPromptRunnerAdapterWiringProof() ACPPromptRunnerAdapterWiringProof {
	return ACPPromptRunnerAdapterWiringProof{}
}

func (g ACPPromptRunnerAdapterWiringProof) Evaluate(request ACPPromptRunnerAdapterWiringProofRequest) (ACPPromptRunnerAdapterWiringProofReport, error) {
	parent, err := NewACPPromptRunnerControlledActivationEntry().Evaluate(acpRequestAs[ACPPromptRunnerControlledActivationEntryRequest](request))
	if err != nil {
		return ACPPromptRunnerAdapterWiringProofReport{}, err
	}
	parentInfo := acpParentInfoFromReport(parent, "PromptRunnerControlledActivationEntry")
	extraStrings, extraInts := acpParentExtras("ControlledActivationEntryReadiness", "ControlledActivationEntryBlockedReasonCount", "ControlledActivationEntryCheckCount", parentInfo)
	var report ACPPromptRunnerAdapterWiringProofReport
	spec := acpGateReportSpec{
		mode:             "non_executing_prompt_runner_adapter_wiring_proof",
		fieldPrefix:      "PromptRunnerAdapterWiringProof",
		reasonPrefix:     "prompt_runner_adapter_wiring_proof",
		phrase:           "prompt runner adapter wiring proof",
		blockedReadiness: "adapter_wiring_proof_blocked",
		readyReadiness:   "adapter_wiring_proof_ready",
		checkSliceField:  "AdapterWiringProofChecks",
		checkCount:       33,
		conditions: []acpGateCondition{
			acpCondition("controlled_activation_entry", "ready", "ready", "not_ready", parentInfo.ready, "prompt_runner_adapter_wiring_proof_controlled_activation_entry_not_ready", "PromptRunnerAdapterWiringProofControlledActivationEntryReady"),
			acpSwitchCondition(request, "runner_adapter_wiring_proof_switch", "RunnerAdapterWiringProofSwitchEnabled", "prompt_runner_adapter_wiring_proof_switch_disabled"),
			acpReadyCondition(request, "runner_adapter_wiring", "RunnerAdapterWiringReady", "prompt_runner_adapter_wiring_proof_adapter_wiring_not_ready", "PromptRunnerAdapterWiringProofAdapterWiringReady"),
			acpReadyCondition(request, "runner_adapter_rollback_drill", "RunnerAdapterRollbackDrillReady", "prompt_runner_adapter_wiring_proof_rollback_drill_not_ready", "PromptRunnerAdapterWiringProofRollbackDrillReady"),
			acpReadyCondition(request, "runner_adapter_failure_envelope", "RunnerAdapterFailureEnvelopeReady", "prompt_runner_adapter_wiring_proof_failure_envelope_not_ready", "PromptRunnerAdapterWiringProofFailureEnvelopeReady"),
			acpReadyCondition(request, "runner_adapter_boundary", "RunnerAdapterBoundaryReady", "prompt_runner_adapter_wiring_proof_adapter_boundary_not_ready", "PromptRunnerAdapterWiringProofAdapterBoundaryReady"),
		},
		dangers: []acpGateDanger{
			acpDanger(request, "ModelRunnerStartEnabled", "prompt_runner_adapter_wiring_proof"),
			acpDanger(request, "ToolRunnerStartEnabled", "prompt_runner_adapter_wiring_proof"),
			acpPayloadStorageDanger("RunnerAdapterWiringProofPayloadStorageEnabled", "prompt_runner_adapter_wiring_proof"),
		},
		extraStrings: extraStrings,
		extraInts:    extraInts,
	}
	if err := buildACPNonExecutingGateReport(&report, request, spec); err != nil {
		return ACPPromptRunnerAdapterWiringProofReport{}, err
	}
	return report, nil
}

func (s *Server) NewPromptRunnerAdapterWiringProofReport(request ACPPromptRunnerAdapterWiringProofRequest) (ACPPromptRunnerAdapterWiringProofReport, error) {
	sessionID := strings.TrimSpace(request.SessionID)
	if sessionID != "" && !s.hasSession(sessionID) {
		return ACPPromptRunnerAdapterWiringProofReport{}, errors.New("sessionId is unknown")
	}
	if sessionID != "" && strings.TrimSpace(request.AdapterRunID) != "" {
		s.mu.Lock()
		run, ok := s.activeRuns[sessionID]
		s.mu.Unlock()
		if !ok || run.ID != sanitizeUpdateIdentifier(request.AdapterRunID) {
			return ACPPromptRunnerAdapterWiringProofReport{}, errors.New("adapterRunId does not match active prompt run")
		}
	}
	return NewACPPromptRunnerAdapterWiringProof().Evaluate(request)
}
