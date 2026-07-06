package acp

import (
	"errors"
	"strings"
)

type ACPPromptRunnerNoOpActivationHarnessRequest struct {
	SessionID                         string
	AdapterRunID                      string
	Source                            string
	StopReason                        string
	KillSwitchConfigState             string
	KillSwitchEnvVarName              string
	ActivationSwitchEnabled           bool
	ModelRunnerSwitchEnabled          bool
	ToolRunnerSwitchEnabled           bool
	DryRunUnlockSwitchEnabled         bool
	RollbackSwitchEnabled             bool
	ImplementationSwitchEnabled       bool
	RollbackPlanReady                 bool
	LocalOnlyBoundaryReady            bool
	OperatorConfirmationBoundaryReady bool
	TestGateReady                     bool
	NoOpHarnessSwitchEnabled          bool
	NoOpAdapterWiringReady            bool
	NoOpRollbackBindingReady          bool
	NoOpAuditBindingReady             bool
	NoOpUpdateBindingReady            bool
	NoOpCancelBindingReady            bool
	NoOpPermissionBoundaryReady       bool
	NoOpResultEnvelopeReady           bool
	NoOpCompletionPolicyReady         bool
	ModelRunnerStartEnabled           bool
	ToolRunnerStartEnabled            bool
	RunnerControlHandoffEnabled       bool
	RunnerProcessStartEnabled         bool
	RunnerEventConsumptionEnabled     bool
	ExternalPermissionDispatchEnabled bool
	RemoteEndpointPublicationEnabled  bool
	PromptPayloadStorageEnabled       bool
	RunnerInputStorageEnabled         bool
	RunnerOutputStorageEnabled        bool
	ActivationPayloadStorageEnabled   bool
	NoOpHarnessPayloadStorageEnabled  bool
	MaxTurnRequests                   int
	ToolCallBudget                    int
	EventCount                        int
	PendingUpdateCount                int
	PendingPermissionRequestCount     int
}

type ACPPromptRunnerNoOpActivationHarnessCheck struct {
	Condition     string `json:"condition"`
	RequiredState string `json:"requiredState"`
	ActualState   string `json:"actualState"`
	Ready         bool   `json:"ready"`
	BlocksHarness bool   `json:"blocksHarness"`
	BlockedReason string `json:"blockedReason,omitempty"`
}

type ACPPromptRunnerNoOpActivationHarnessReport struct {
	Mode                                                          string                                      `json:"mode"`
	SessionID                                                     string                                      `json:"sessionId,omitempty"`
	AdapterRunID                                                  string                                      `json:"adapterRunId,omitempty"`
	Source                                                        string                                      `json:"source"`
	StopReason                                                    string                                      `json:"stopReason"`
	Readiness                                                     string                                      `json:"readiness"`
	Ready                                                         bool                                        `json:"ready"`
	SafeSummary                                                   string                                      `json:"safeSummary"`
	BlockedReasons                                                []string                                    `json:"blockedReasons"`
	HarnessChecks                                                 []ACPPromptRunnerNoOpActivationHarnessCheck `json:"harnessChecks"`
	ImplementationEntryReadiness                                  string                                      `json:"implementationEntryReadiness"`
	ImplementationEntryBlockedReasonCount                         int                                         `json:"implementationEntryBlockedReasonCount"`
	NoOpHarnessSwitchEnabled                                      bool                                        `json:"noOpHarnessSwitchEnabled"`
	NoOpAdapterWiringReady                                        bool                                        `json:"noOpAdapterWiringReady"`
	NoOpRollbackBindingReady                                      bool                                        `json:"noOpRollbackBindingReady"`
	NoOpAuditBindingReady                                         bool                                        `json:"noOpAuditBindingReady"`
	NoOpUpdateBindingReady                                        bool                                        `json:"noOpUpdateBindingReady"`
	NoOpCancelBindingReady                                        bool                                        `json:"noOpCancelBindingReady"`
	NoOpPermissionBoundaryReady                                   bool                                        `json:"noOpPermissionBoundaryReady"`
	NoOpResultEnvelopeReady                                       bool                                        `json:"noOpResultEnvelopeReady"`
	NoOpCompletionPolicyReady                                     bool                                        `json:"noOpCompletionPolicyReady"`
	MaxTurnRequests                                               int                                         `json:"maxTurnRequests"`
	ToolCallBudget                                                int                                         `json:"toolCallBudget"`
	EventCount                                                    int                                         `json:"eventCount"`
	PendingUpdateCount                                            int                                         `json:"pendingUpdateCount"`
	PendingPermissionRequestCount                                 int                                         `json:"pendingPermissionRequestCount"`
	PromptRunnerNoOpActivationHarnessReady                        bool                                        `json:"promptRunnerNoOpActivationHarnessReady"`
	PromptRunnerNoOpActivationHarnessSkeleton                     bool                                        `json:"promptRunnerNoOpActivationHarnessSkeleton"`
	PromptRunnerNoOpActivationHarnessAllowed                      bool                                        `json:"promptRunnerNoOpActivationHarnessAllowed"`
	PromptRunnerNoOpActivationHarnessMethodCallable               bool                                        `json:"promptRunnerNoOpActivationHarnessMethodCallable"`
	PromptRunnerNoOpActivationHarnessEvaluatesImplementationEntry bool                                        `json:"promptRunnerNoOpActivationHarnessEvaluatesImplementationEntry"`
	PromptRunnerNoOpActivationHarnessImplementationEntryReady     bool                                        `json:"promptRunnerNoOpActivationHarnessImplementationEntryReady"`
	PromptRunnerNoOpActivationHarnessSwitchEnabled                bool                                        `json:"promptRunnerNoOpActivationHarnessSwitchEnabled"`
	PromptRunnerNoOpActivationHarnessAdapterWiringReady           bool                                        `json:"promptRunnerNoOpActivationHarnessAdapterWiringReady"`
	PromptRunnerNoOpActivationHarnessRollbackBindingReady         bool                                        `json:"promptRunnerNoOpActivationHarnessRollbackBindingReady"`
	PromptRunnerNoOpActivationHarnessAuditBindingReady            bool                                        `json:"promptRunnerNoOpActivationHarnessAuditBindingReady"`
	PromptRunnerNoOpActivationHarnessUpdateBindingReady           bool                                        `json:"promptRunnerNoOpActivationHarnessUpdateBindingReady"`
	PromptRunnerNoOpActivationHarnessCancelBindingReady           bool                                        `json:"promptRunnerNoOpActivationHarnessCancelBindingReady"`
	PromptRunnerNoOpActivationHarnessPermissionBoundaryReady      bool                                        `json:"promptRunnerNoOpActivationHarnessPermissionBoundaryReady"`
	PromptRunnerNoOpActivationHarnessResultEnvelopeReady          bool                                        `json:"promptRunnerNoOpActivationHarnessResultEnvelopeReady"`
	PromptRunnerNoOpActivationHarnessCompletionPolicyReady        bool                                        `json:"promptRunnerNoOpActivationHarnessCompletionPolicyReady"`
	PromptRunnerNoOpActivationHarnessNoStorePolicyReady           bool                                        `json:"promptRunnerNoOpActivationHarnessNoStorePolicyReady"`
	PromptRunnerNoOpActivationHarnessBlockedReasonCount           int                                         `json:"promptRunnerNoOpActivationHarnessBlockedReasonCount"`
	PromptRunnerNoOpActivationHarnessCheckCount                   int                                         `json:"promptRunnerNoOpActivationHarnessCheckCount"`
	PromptRunnerNoOpActivationHarnessSummaryCount                 int                                         `json:"promptRunnerNoOpActivationHarnessSummaryCount"`
	PromptRunnerNoOpActivationHarnessStartsRunner                 bool                                        `json:"promptRunnerNoOpActivationHarnessStartsRunner"`
	PromptRunnerNoOpActivationHarnessPassesControl                bool                                        `json:"promptRunnerNoOpActivationHarnessPassesControl"`
	PromptRunnerNoOpActivationHarnessCallsModelRunner             bool                                        `json:"promptRunnerNoOpActivationHarnessCallsModelRunner"`
	PromptRunnerNoOpActivationHarnessCallsToolRunner              bool                                        `json:"promptRunnerNoOpActivationHarnessCallsToolRunner"`
	PromptRunnerNoOpActivationHarnessStartsModelRunner            bool                                        `json:"promptRunnerNoOpActivationHarnessStartsModelRunner"`
	PromptRunnerNoOpActivationHarnessStartsToolRunner             bool                                        `json:"promptRunnerNoOpActivationHarnessStartsToolRunner"`
	EmitsPromptRunnerNoOpActivationHarnessContent                 bool                                        `json:"emitsPromptRunnerNoOpActivationHarnessContent"`
	CallsModelRunner                                              bool                                        `json:"callsModelRunner"`
	CallsToolRunner                                               bool                                        `json:"callsToolRunner"`
	StartsModelRunner                                             bool                                        `json:"startsModelRunner"`
	StartsToolRunner                                              bool                                        `json:"startsToolRunner"`
	ModelExecutionStartEnabled                                    bool                                        `json:"modelExecutionStartEnabled"`
	ToolExecutionStartEnabled                                     bool                                        `json:"toolExecutionStartEnabled"`
	Redacted                                                      bool                                        `json:"redacted"`
	ExecutesPrompt                                                bool                                        `json:"executesPrompt"`
	ExecutesTools                                                 bool                                        `json:"executesTools"`
	WritesFiles                                                   bool                                        `json:"writesFiles"`
	StoresPromptContent                                           bool                                        `json:"storesPromptContent"`
	StoresMessageBody                                             bool                                        `json:"storesMessageBody"`
	StoresEventData                                               bool                                        `json:"storesEventData"`
	StoresAuditInput                                              bool                                        `json:"storesAuditInput"`
	StoresRunnerInput                                             bool                                        `json:"storesRunnerInput"`
	StoresModelInput                                              bool                                        `json:"storesModelInput"`
	StoresToolInput                                               bool                                        `json:"storesToolInput"`
	StoresExecutionHandoffPayload                                 bool                                        `json:"storesExecutionHandoffPayload"`
	StoresExecutionBudget                                         bool                                        `json:"storesExecutionBudget"`
	StoresRunnerEventPayload                                      bool                                        `json:"storesRunnerEventPayload"`
	StoresModelRunnerEventPayload                                 bool                                        `json:"storesModelRunnerEventPayload"`
	StoresToolRunnerEventPayload                                  bool                                        `json:"storesToolRunnerEventPayload"`
	StoresStopReasonPayload                                       bool                                        `json:"storesStopReasonPayload"`
	StoresFinalResponsePayload                                    bool                                        `json:"storesFinalResponsePayload"`
	StoresRunnerExecutionPayload                                  bool                                        `json:"storesRunnerExecutionPayload"`
	StoresPromptRunnerActivationPayload                           bool                                        `json:"storesPromptRunnerActivationPayload"`
	StoresPromptRunnerActivationAuditPayload                      bool                                        `json:"storesPromptRunnerActivationAuditPayload"`
	StoresPromptRunnerActivationKillSwitchBindingPayload          bool                                        `json:"storesPromptRunnerActivationKillSwitchBindingPayload"`
	StoresPromptRunnerActivationReadinessMatrixPayload            bool                                        `json:"storesPromptRunnerActivationReadinessMatrixPayload"`
	StoresPromptRunnerActivationDryRunUnlockPolicyPayload         bool                                        `json:"storesPromptRunnerActivationDryRunUnlockPolicyPayload"`
	StoresPromptRunnerActivationImplementationEntryPayload        bool                                        `json:"storesPromptRunnerActivationImplementationEntryPayload"`
	StoresPromptRunnerNoOpActivationHarnessPayload                bool                                        `json:"storesPromptRunnerNoOpActivationHarnessPayload"`
	StoresToolOutput                                              bool                                        `json:"storesToolOutput"`
	StoresRawInput                                                bool                                        `json:"storesRawInput"`
	StoresRawOutput                                               bool                                        `json:"storesRawOutput"`
	StoresUsageCost                                               bool                                        `json:"storesUsageCost"`
	StoresDiffContent                                             bool                                        `json:"storesDiffContent"`
	StoresFileContent                                             bool                                        `json:"storesFileContent"`
	StoresStdoutStderr                                            bool                                        `json:"storesStdoutStderr"`
}

type ACPPromptRunnerNoOpActivationHarness struct{}

func NewACPPromptRunnerNoOpActivationHarness() ACPPromptRunnerNoOpActivationHarness {
	return ACPPromptRunnerNoOpActivationHarness{}
}

func (g ACPPromptRunnerNoOpActivationHarness) Evaluate(request ACPPromptRunnerNoOpActivationHarnessRequest) (ACPPromptRunnerNoOpActivationHarnessReport, error) {
	parent, err := NewACPPromptRunnerActivationImplementationEntry().Evaluate(acpRequestAs[ACPPromptRunnerActivationImplementationEntryRequest](request))
	if err != nil {
		return ACPPromptRunnerNoOpActivationHarnessReport{}, err
	}
	parentInfo := acpParentInfoFromReport(parent, "PromptRunnerActivationImplementationEntry")
	extraStrings, extraInts := acpParentExtras("ImplementationEntryReadiness", "ImplementationEntryBlockedReasonCount", "", parentInfo)
	var report ACPPromptRunnerNoOpActivationHarnessReport
	spec := acpGateReportSpec{
		mode:             "non_executing_prompt_runner_noop_activation_harness",
		fieldPrefix:      "PromptRunnerNoOpActivationHarness",
		reasonPrefix:     "prompt_runner_noop_activation_harness",
		phrase:           "prompt runner no-op activation harness",
		blockedReadiness: "noop_activation_harness_blocked",
		readyReadiness:   "noop_activation_harness_ready",
		checkSliceField:  "HarnessChecks",
		checkCount:       23,
		conditions: []acpGateCondition{
			acpCondition("activation_implementation_entry", "ready", "ready", "not_ready", parentInfo.ready, "prompt_runner_noop_activation_harness_implementation_entry_not_ready", "PromptRunnerNoOpActivationHarnessImplementationEntryReady"),
			acpSwitchCondition(request, "no_op_harness_switch", "NoOpHarnessSwitchEnabled", "prompt_runner_noop_activation_harness_switch_disabled"),
			acpReadyCondition(request, "no_op_adapter_wiring", "NoOpAdapterWiringReady", "prompt_runner_noop_activation_harness_adapter_wiring_not_ready"),
			acpReadyCondition(request, "no_op_rollback_binding", "NoOpRollbackBindingReady", "prompt_runner_noop_activation_harness_rollback_binding_not_ready"),
			acpReadyCondition(request, "no_op_audit_binding", "NoOpAuditBindingReady", "prompt_runner_noop_activation_harness_audit_binding_not_ready"),
			acpReadyCondition(request, "no_op_update_binding", "NoOpUpdateBindingReady", "prompt_runner_noop_activation_harness_update_binding_not_ready"),
			acpReadyCondition(request, "no_op_cancel_binding", "NoOpCancelBindingReady", "prompt_runner_noop_activation_harness_cancel_binding_not_ready"),
			acpReadyCondition(request, "no_op_permission_boundary", "NoOpPermissionBoundaryReady", "prompt_runner_noop_activation_harness_permission_boundary_not_ready"),
			acpReadyCondition(request, "no_op_result_envelope", "NoOpResultEnvelopeReady", "prompt_runner_noop_activation_harness_result_envelope_not_ready"),
			acpReadyCondition(request, "no_op_completion_policy", "NoOpCompletionPolicyReady", "prompt_runner_noop_activation_harness_completion_policy_not_ready"),
		},
		dangers: []acpGateDanger{
			acpDanger(request, "ModelRunnerStartEnabled", "prompt_runner_noop_activation_harness"),
			acpDanger(request, "ToolRunnerStartEnabled", "prompt_runner_noop_activation_harness"),
			acpPayloadStorageDanger("NoOpHarnessPayloadStorageEnabled", "prompt_runner_noop_activation_harness"),
		},
		extraStrings: extraStrings,
		extraInts:    extraInts,
	}
	if err := buildACPNonExecutingGateReport(&report, request, spec); err != nil {
		return ACPPromptRunnerNoOpActivationHarnessReport{}, err
	}
	return report, nil
}

func (s *Server) NewPromptRunnerNoOpActivationHarnessReport(request ACPPromptRunnerNoOpActivationHarnessRequest) (ACPPromptRunnerNoOpActivationHarnessReport, error) {
	sessionID := strings.TrimSpace(request.SessionID)
	if sessionID != "" && !s.hasSession(sessionID) {
		return ACPPromptRunnerNoOpActivationHarnessReport{}, errors.New("sessionId is unknown")
	}
	if sessionID != "" && strings.TrimSpace(request.AdapterRunID) != "" {
		s.mu.Lock()
		run, ok := s.activeRuns[sessionID]
		s.mu.Unlock()
		if !ok || run.ID != sanitizeUpdateIdentifier(request.AdapterRunID) {
			return ACPPromptRunnerNoOpActivationHarnessReport{}, errors.New("adapterRunId does not match active prompt run")
		}
	}
	return NewACPPromptRunnerNoOpActivationHarness().Evaluate(request)
}
