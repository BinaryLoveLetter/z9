package acp

import (
	"errors"
	"strings"
)

type ACPPromptRunnerNoOpEventUpdateBridgeRequest struct {
	SessionID                               string
	AdapterRunID                            string
	Source                                  string
	StopReason                              string
	KillSwitchConfigState                   string
	KillSwitchEnvVarName                    string
	ActivationSwitchEnabled                 bool
	ModelRunnerSwitchEnabled                bool
	ToolRunnerSwitchEnabled                 bool
	DryRunUnlockSwitchEnabled               bool
	RollbackSwitchEnabled                   bool
	ImplementationSwitchEnabled             bool
	RollbackPlanReady                       bool
	LocalOnlyBoundaryReady                  bool
	OperatorConfirmationBoundaryReady       bool
	TestGateReady                           bool
	NoOpHarnessSwitchEnabled                bool
	NoOpAdapterWiringReady                  bool
	NoOpRollbackBindingReady                bool
	NoOpAuditBindingReady                   bool
	NoOpUpdateBindingReady                  bool
	NoOpCancelBindingReady                  bool
	NoOpPermissionBoundaryReady             bool
	NoOpResultEnvelopeReady                 bool
	NoOpCompletionPolicyReady               bool
	NoOpEventBridgeSwitchEnabled            bool
	NoOpEventSequenceReady                  bool
	NoOpUpdateEnvelopeReady                 bool
	NoOpCompletionEnvelopeReady             bool
	NoOpCancelEnvelopeReady                 bool
	NoOpUpdateRedactionReady                bool
	NoOpCompletionStopReasonReady           bool
	NoOpCancelStopReasonReady               bool
	ModelRunnerStartEnabled                 bool
	ToolRunnerStartEnabled                  bool
	RunnerControlHandoffEnabled             bool
	RunnerProcessStartEnabled               bool
	RunnerEventConsumptionEnabled           bool
	RunnerCompletionConsumptionEnabled      bool
	RunnerResultConsumptionEnabled          bool
	ClientUpdateDispatchEnabled             bool
	ExternalPermissionDispatchEnabled       bool
	RemoteEndpointPublicationEnabled        bool
	PromptPayloadStorageEnabled             bool
	RunnerInputStorageEnabled               bool
	RunnerOutputStorageEnabled              bool
	ActivationPayloadStorageEnabled         bool
	NoOpHarnessPayloadStorageEnabled        bool
	RunnerEventPayloadStorageEnabled        bool
	UpdateEnvelopePayloadStorageEnabled     bool
	CompletionEnvelopePayloadStorageEnabled bool
	CancelEnvelopePayloadStorageEnabled     bool
	NoOpBridgePayloadStorageEnabled         bool
	MaxTurnRequests                         int
	ToolCallBudget                          int
	EventCount                              int
	PendingUpdateCount                      int
	PendingPermissionRequestCount           int
}

type ACPPromptRunnerNoOpEventUpdateBridgeCheck struct {
	Condition     string `json:"condition"`
	RequiredState string `json:"requiredState"`
	ActualState   string `json:"actualState"`
	Ready         bool   `json:"ready"`
	BlocksBridge  bool   `json:"blocksBridge"`
	BlockedReason string `json:"blockedReason,omitempty"`
}

type ACPPromptRunnerNoOpEventUpdateBridgeReport struct {
	Mode                                                       string                                      `json:"mode"`
	SessionID                                                  string                                      `json:"sessionId,omitempty"`
	AdapterRunID                                               string                                      `json:"adapterRunId,omitempty"`
	Source                                                     string                                      `json:"source"`
	StopReason                                                 string                                      `json:"stopReason"`
	Readiness                                                  string                                      `json:"readiness"`
	Ready                                                      bool                                        `json:"ready"`
	SafeSummary                                                string                                      `json:"safeSummary"`
	BlockedReasons                                             []string                                    `json:"blockedReasons"`
	BridgeChecks                                               []ACPPromptRunnerNoOpEventUpdateBridgeCheck `json:"bridgeChecks"`
	NoOpHarnessReadiness                                       string                                      `json:"noOpHarnessReadiness"`
	NoOpHarnessBlockedReasonCount                              int                                         `json:"noOpHarnessBlockedReasonCount"`
	NoOpEventBridgeSwitchEnabled                               bool                                        `json:"noOpEventBridgeSwitchEnabled"`
	NoOpEventSequenceReady                                     bool                                        `json:"noOpEventSequenceReady"`
	NoOpUpdateEnvelopeReady                                    bool                                        `json:"noOpUpdateEnvelopeReady"`
	NoOpCompletionEnvelopeReady                                bool                                        `json:"noOpCompletionEnvelopeReady"`
	NoOpCancelEnvelopeReady                                    bool                                        `json:"noOpCancelEnvelopeReady"`
	NoOpUpdateRedactionReady                                   bool                                        `json:"noOpUpdateRedactionReady"`
	NoOpCompletionStopReasonReady                              bool                                        `json:"noOpCompletionStopReasonReady"`
	NoOpCancelStopReasonReady                                  bool                                        `json:"noOpCancelStopReasonReady"`
	MaxTurnRequests                                            int                                         `json:"maxTurnRequests"`
	ToolCallBudget                                             int                                         `json:"toolCallBudget"`
	EventCount                                                 int                                         `json:"eventCount"`
	PendingUpdateCount                                         int                                         `json:"pendingUpdateCount"`
	PendingPermissionRequestCount                              int                                         `json:"pendingPermissionRequestCount"`
	PromptRunnerNoOpEventUpdateBridgeReady                     bool                                        `json:"promptRunnerNoOpEventUpdateBridgeReady"`
	PromptRunnerNoOpEventUpdateBridgeSkeleton                  bool                                        `json:"promptRunnerNoOpEventUpdateBridgeSkeleton"`
	PromptRunnerNoOpEventUpdateBridgeAllowed                   bool                                        `json:"promptRunnerNoOpEventUpdateBridgeAllowed"`
	PromptRunnerNoOpEventUpdateBridgeMethodCallable            bool                                        `json:"promptRunnerNoOpEventUpdateBridgeMethodCallable"`
	PromptRunnerNoOpEventUpdateBridgeEvaluatesNoOpHarness      bool                                        `json:"promptRunnerNoOpEventUpdateBridgeEvaluatesNoOpHarness"`
	PromptRunnerNoOpEventUpdateBridgeNoOpHarnessReady          bool                                        `json:"promptRunnerNoOpEventUpdateBridgeNoOpHarnessReady"`
	PromptRunnerNoOpEventUpdateBridgeSwitchEnabled             bool                                        `json:"promptRunnerNoOpEventUpdateBridgeSwitchEnabled"`
	PromptRunnerNoOpEventUpdateBridgeEventSequenceReady        bool                                        `json:"promptRunnerNoOpEventUpdateBridgeEventSequenceReady"`
	PromptRunnerNoOpEventUpdateBridgeUpdateEnvelopeReady       bool                                        `json:"promptRunnerNoOpEventUpdateBridgeUpdateEnvelopeReady"`
	PromptRunnerNoOpEventUpdateBridgeCompletionEnvelopeReady   bool                                        `json:"promptRunnerNoOpEventUpdateBridgeCompletionEnvelopeReady"`
	PromptRunnerNoOpEventUpdateBridgeCancelEnvelopeReady       bool                                        `json:"promptRunnerNoOpEventUpdateBridgeCancelEnvelopeReady"`
	PromptRunnerNoOpEventUpdateBridgeUpdateRedactionReady      bool                                        `json:"promptRunnerNoOpEventUpdateBridgeUpdateRedactionReady"`
	PromptRunnerNoOpEventUpdateBridgeCompletionStopReasonReady bool                                        `json:"promptRunnerNoOpEventUpdateBridgeCompletionStopReasonReady"`
	PromptRunnerNoOpEventUpdateBridgeCancelStopReasonReady     bool                                        `json:"promptRunnerNoOpEventUpdateBridgeCancelStopReasonReady"`
	PromptRunnerNoOpEventUpdateBridgeNoStorePolicyReady        bool                                        `json:"promptRunnerNoOpEventUpdateBridgeNoStorePolicyReady"`
	PromptRunnerNoOpEventUpdateBridgeBlockedReasonCount        int                                         `json:"promptRunnerNoOpEventUpdateBridgeBlockedReasonCount"`
	PromptRunnerNoOpEventUpdateBridgeCheckCount                int                                         `json:"promptRunnerNoOpEventUpdateBridgeCheckCount"`
	PromptRunnerNoOpEventUpdateBridgeSummaryCount              int                                         `json:"promptRunnerNoOpEventUpdateBridgeSummaryCount"`
	PromptRunnerNoOpEventUpdateBridgeConsumesRunnerEvents      bool                                        `json:"promptRunnerNoOpEventUpdateBridgeConsumesRunnerEvents"`
	PromptRunnerNoOpEventUpdateBridgeConsumesRunnerCompletion  bool                                        `json:"promptRunnerNoOpEventUpdateBridgeConsumesRunnerCompletion"`
	PromptRunnerNoOpEventUpdateBridgeConsumesRunnerResult      bool                                        `json:"promptRunnerNoOpEventUpdateBridgeConsumesRunnerResult"`
	PromptRunnerNoOpEventUpdateBridgeDispatchesClientUpdate    bool                                        `json:"promptRunnerNoOpEventUpdateBridgeDispatchesClientUpdate"`
	PromptRunnerNoOpEventUpdateBridgeStartsRunner              bool                                        `json:"promptRunnerNoOpEventUpdateBridgeStartsRunner"`
	PromptRunnerNoOpEventUpdateBridgePassesControl             bool                                        `json:"promptRunnerNoOpEventUpdateBridgePassesControl"`
	PromptRunnerNoOpEventUpdateBridgeCallsModelRunner          bool                                        `json:"promptRunnerNoOpEventUpdateBridgeCallsModelRunner"`
	PromptRunnerNoOpEventUpdateBridgeCallsToolRunner           bool                                        `json:"promptRunnerNoOpEventUpdateBridgeCallsToolRunner"`
	PromptRunnerNoOpEventUpdateBridgeStartsModelRunner         bool                                        `json:"promptRunnerNoOpEventUpdateBridgeStartsModelRunner"`
	PromptRunnerNoOpEventUpdateBridgeStartsToolRunner          bool                                        `json:"promptRunnerNoOpEventUpdateBridgeStartsToolRunner"`
	EmitsPromptRunnerNoOpEventUpdateBridgeContent              bool                                        `json:"emitsPromptRunnerNoOpEventUpdateBridgeContent"`
	CallsModelRunner                                           bool                                        `json:"callsModelRunner"`
	CallsToolRunner                                            bool                                        `json:"callsToolRunner"`
	StartsModelRunner                                          bool                                        `json:"startsModelRunner"`
	StartsToolRunner                                           bool                                        `json:"startsToolRunner"`
	ModelExecutionStartEnabled                                 bool                                        `json:"modelExecutionStartEnabled"`
	ToolExecutionStartEnabled                                  bool                                        `json:"toolExecutionStartEnabled"`
	Redacted                                                   bool                                        `json:"redacted"`
	ExecutesPrompt                                             bool                                        `json:"executesPrompt"`
	ExecutesTools                                              bool                                        `json:"executesTools"`
	WritesFiles                                                bool                                        `json:"writesFiles"`
	StoresPromptContent                                        bool                                        `json:"storesPromptContent"`
	StoresMessageBody                                          bool                                        `json:"storesMessageBody"`
	StoresEventData                                            bool                                        `json:"storesEventData"`
	StoresAuditInput                                           bool                                        `json:"storesAuditInput"`
	StoresRunnerInput                                          bool                                        `json:"storesRunnerInput"`
	StoresModelInput                                           bool                                        `json:"storesModelInput"`
	StoresToolInput                                            bool                                        `json:"storesToolInput"`
	StoresExecutionHandoffPayload                              bool                                        `json:"storesExecutionHandoffPayload"`
	StoresExecutionBudget                                      bool                                        `json:"storesExecutionBudget"`
	StoresRunnerEventPayload                                   bool                                        `json:"storesRunnerEventPayload"`
	StoresModelRunnerEventPayload                              bool                                        `json:"storesModelRunnerEventPayload"`
	StoresToolRunnerEventPayload                               bool                                        `json:"storesToolRunnerEventPayload"`
	StoresStopReasonPayload                                    bool                                        `json:"storesStopReasonPayload"`
	StoresFinalResponsePayload                                 bool                                        `json:"storesFinalResponsePayload"`
	StoresRunnerExecutionPayload                               bool                                        `json:"storesRunnerExecutionPayload"`
	StoresPromptRunnerActivationPayload                        bool                                        `json:"storesPromptRunnerActivationPayload"`
	StoresPromptRunnerActivationAuditPayload                   bool                                        `json:"storesPromptRunnerActivationAuditPayload"`
	StoresPromptRunnerActivationKillSwitchBindingPayload       bool                                        `json:"storesPromptRunnerActivationKillSwitchBindingPayload"`
	StoresPromptRunnerActivationReadinessMatrixPayload         bool                                        `json:"storesPromptRunnerActivationReadinessMatrixPayload"`
	StoresPromptRunnerActivationDryRunUnlockPolicyPayload      bool                                        `json:"storesPromptRunnerActivationDryRunUnlockPolicyPayload"`
	StoresPromptRunnerActivationImplementationEntryPayload     bool                                        `json:"storesPromptRunnerActivationImplementationEntryPayload"`
	StoresPromptRunnerNoOpActivationHarnessPayload             bool                                        `json:"storesPromptRunnerNoOpActivationHarnessPayload"`
	StoresPromptRunnerNoOpEventUpdateBridgePayload             bool                                        `json:"storesPromptRunnerNoOpEventUpdateBridgePayload"`
	StoresToolOutput                                           bool                                        `json:"storesToolOutput"`
	StoresRawInput                                             bool                                        `json:"storesRawInput"`
	StoresRawOutput                                            bool                                        `json:"storesRawOutput"`
	StoresUsageCost                                            bool                                        `json:"storesUsageCost"`
	StoresDiffContent                                          bool                                        `json:"storesDiffContent"`
	StoresFileContent                                          bool                                        `json:"storesFileContent"`
	StoresStdoutStderr                                         bool                                        `json:"storesStdoutStderr"`
}

type ACPPromptRunnerNoOpEventUpdateBridge struct{}

func NewACPPromptRunnerNoOpEventUpdateBridge() ACPPromptRunnerNoOpEventUpdateBridge {
	return ACPPromptRunnerNoOpEventUpdateBridge{}
}

func (g ACPPromptRunnerNoOpEventUpdateBridge) Evaluate(request ACPPromptRunnerNoOpEventUpdateBridgeRequest) (ACPPromptRunnerNoOpEventUpdateBridgeReport, error) {
	parent, err := NewACPPromptRunnerNoOpActivationHarness().Evaluate(acpRequestAs[ACPPromptRunnerNoOpActivationHarnessRequest](request))
	if err != nil {
		return ACPPromptRunnerNoOpEventUpdateBridgeReport{}, err
	}
	parentInfo := acpParentInfoFromReport(parent, "PromptRunnerNoOpActivationHarness")
	extraStrings, extraInts := acpParentExtras("NoOpHarnessReadiness", "NoOpHarnessBlockedReasonCount", "", parentInfo)
	var report ACPPromptRunnerNoOpEventUpdateBridgeReport
	spec := acpGateReportSpec{
		mode:             "non_executing_prompt_runner_noop_event_update_bridge",
		fieldPrefix:      "PromptRunnerNoOpEventUpdateBridge",
		reasonPrefix:     "prompt_runner_noop_event_update_bridge",
		phrase:           "prompt runner no-op event/update bridge",
		blockedReadiness: "noop_event_update_bridge_blocked",
		readyReadiness:   "noop_event_update_bridge_ready",
		checkSliceField:  "BridgeChecks",
		checkCount:       26,
		conditions: []acpGateCondition{
			acpCondition("no_op_activation_harness", "ready", "ready", "not_ready", parentInfo.ready, "prompt_runner_noop_event_update_bridge_harness_not_ready", "PromptRunnerNoOpEventUpdateBridgeNoOpHarnessReady"),
			acpSwitchCondition(request, "no_op_event_bridge_switch", "NoOpEventBridgeSwitchEnabled", "prompt_runner_noop_event_update_bridge_switch_disabled"),
			acpReadyCondition(request, "no_op_event_sequence", "NoOpEventSequenceReady", "prompt_runner_noop_event_update_bridge_event_sequence_not_ready"),
			acpReadyCondition(request, "no_op_update_envelope", "NoOpUpdateEnvelopeReady", "prompt_runner_noop_event_update_bridge_update_envelope_not_ready"),
			acpReadyCondition(request, "no_op_completion_envelope", "NoOpCompletionEnvelopeReady", "prompt_runner_noop_event_update_bridge_completion_envelope_not_ready"),
			acpReadyCondition(request, "no_op_cancel_envelope", "NoOpCancelEnvelopeReady", "prompt_runner_noop_event_update_bridge_cancel_envelope_not_ready"),
			acpReadyCondition(request, "no_op_update_redaction", "NoOpUpdateRedactionReady", "prompt_runner_noop_event_update_bridge_update_redaction_not_ready"),
			acpReadyCondition(request, "no_op_completion_stop_reason", "NoOpCompletionStopReasonReady", "prompt_runner_noop_event_update_bridge_completion_stop_reason_not_ready"),
			acpReadyCondition(request, "no_op_cancel_stop_reason", "NoOpCancelStopReasonReady", "prompt_runner_noop_event_update_bridge_cancel_stop_reason_not_ready"),
		},
		dangers: []acpGateDanger{
			acpDanger(request, "ModelRunnerStartEnabled", "prompt_runner_noop_event_update_bridge"),
			acpDanger(request, "ToolRunnerStartEnabled", "prompt_runner_noop_event_update_bridge"),
			acpDanger(request, "RunnerResultConsumptionEnabled", "prompt_runner_noop_event_update_bridge"),
			acpPayloadStorageDanger("NoOpBridgePayloadStorageEnabled", "prompt_runner_noop_event_update_bridge"),
		},
		extraStrings: extraStrings,
		extraInts:    extraInts,
	}
	if err := buildACPNonExecutingGateReport(&report, request, spec); err != nil {
		return ACPPromptRunnerNoOpEventUpdateBridgeReport{}, err
	}
	return report, nil
}

func (s *Server) NewPromptRunnerNoOpEventUpdateBridgeReport(request ACPPromptRunnerNoOpEventUpdateBridgeRequest) (ACPPromptRunnerNoOpEventUpdateBridgeReport, error) {
	sessionID := strings.TrimSpace(request.SessionID)
	if sessionID != "" && !s.hasSession(sessionID) {
		return ACPPromptRunnerNoOpEventUpdateBridgeReport{}, errors.New("sessionId is unknown")
	}
	if sessionID != "" && strings.TrimSpace(request.AdapterRunID) != "" {
		s.mu.Lock()
		run, ok := s.activeRuns[sessionID]
		s.mu.Unlock()
		if !ok || run.ID != sanitizeUpdateIdentifier(request.AdapterRunID) {
			return ACPPromptRunnerNoOpEventUpdateBridgeReport{}, errors.New("adapterRunId does not match active prompt run")
		}
	}
	return NewACPPromptRunnerNoOpEventUpdateBridge().Evaluate(request)
}
