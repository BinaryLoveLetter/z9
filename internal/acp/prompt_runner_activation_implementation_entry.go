package acp

import (
	"errors"
	"strings"
)

type ACPPromptRunnerActivationImplementationEntryRequest struct {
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
	MaxTurnRequests                   int
	ToolCallBudget                    int
	EventCount                        int
	PendingUpdateCount                int
	PendingPermissionRequestCount     int
}

type ACPPromptRunnerActivationImplementationEntryCheck struct {
	Condition                 string `json:"condition"`
	RequiredState             string `json:"requiredState"`
	ActualState               string `json:"actualState"`
	Ready                     bool   `json:"ready"`
	BlocksImplementationEntry bool   `json:"blocksImplementationEntry"`
	BlockedReason             string `json:"blockedReason,omitempty"`
}

type ACPPromptRunnerActivationImplementationEntryReport struct {
	Mode                                                                     string                                              `json:"mode"`
	SessionID                                                                string                                              `json:"sessionId,omitempty"`
	AdapterRunID                                                             string                                              `json:"adapterRunId,omitempty"`
	Source                                                                   string                                              `json:"source"`
	StopReason                                                               string                                              `json:"stopReason"`
	Readiness                                                                string                                              `json:"readiness"`
	Ready                                                                    bool                                                `json:"ready"`
	SafeSummary                                                              string                                              `json:"safeSummary"`
	BlockedReasons                                                           []string                                            `json:"blockedReasons"`
	EntryChecks                                                              []ACPPromptRunnerActivationImplementationEntryCheck `json:"entryChecks"`
	ActivationGateReadiness                                                  string                                              `json:"activationGateReadiness"`
	ActivationAuditReadiness                                                 string                                              `json:"activationAuditReadiness"`
	DryRunUnlockPolicyReadiness                                              string                                              `json:"dryRunUnlockPolicyReadiness"`
	KillSwitchState                                                          string                                              `json:"killSwitchState"`
	KillSwitchEngaged                                                        bool                                                `json:"killSwitchEngaged"`
	ActivationGateFailClosed                                                 bool                                                `json:"activationGateFailClosed"`
	DryRunUnlockPolicyBlocksUnlock                                           bool                                                `json:"dryRunUnlockPolicyBlocksUnlock"`
	RemoteEndpointPublicationClosed                                          bool                                                `json:"remoteEndpointPublicationClosed"`
	ImplementationSwitchEnabled                                              bool                                                `json:"implementationSwitchEnabled"`
	RollbackSwitchEnabled                                                    bool                                                `json:"rollbackSwitchEnabled"`
	RollbackPlanReady                                                        bool                                                `json:"rollbackPlanReady"`
	LocalOnlyBoundaryReady                                                   bool                                                `json:"localOnlyBoundaryReady"`
	OperatorConfirmationBoundaryReady                                        bool                                                `json:"operatorConfirmationBoundaryReady"`
	TestGateReady                                                            bool                                                `json:"testGateReady"`
	MaxTurnRequests                                                          int                                                 `json:"maxTurnRequests"`
	ToolCallBudget                                                           int                                                 `json:"toolCallBudget"`
	EventCount                                                               int                                                 `json:"eventCount"`
	PendingUpdateCount                                                       int                                                 `json:"pendingUpdateCount"`
	PendingPermissionRequestCount                                            int                                                 `json:"pendingPermissionRequestCount"`
	PromptRunnerActivationImplementationEntryReady                           bool                                                `json:"promptRunnerActivationImplementationEntryReady"`
	PromptRunnerActivationImplementationEntrySkeleton                        bool                                                `json:"promptRunnerActivationImplementationEntrySkeleton"`
	PromptRunnerActivationImplementationEntryAllowed                         bool                                                `json:"promptRunnerActivationImplementationEntryAllowed"`
	PromptRunnerActivationImplementationEntryMethodCallable                  bool                                                `json:"promptRunnerActivationImplementationEntryMethodCallable"`
	PromptRunnerActivationImplementationEntryEvaluatesActivationGate         bool                                                `json:"promptRunnerActivationImplementationEntryEvaluatesActivationGate"`
	PromptRunnerActivationImplementationEntryEvaluatesKillSwitch             bool                                                `json:"promptRunnerActivationImplementationEntryEvaluatesKillSwitch"`
	PromptRunnerActivationImplementationEntryEvaluatesDryRunUnlockPolicy     bool                                                `json:"promptRunnerActivationImplementationEntryEvaluatesDryRunUnlockPolicy"`
	PromptRunnerActivationImplementationEntryEvaluatesImplementationSwitch   bool                                                `json:"promptRunnerActivationImplementationEntryEvaluatesImplementationSwitch"`
	PromptRunnerActivationImplementationEntryEvaluatesRollbackPlan           bool                                                `json:"promptRunnerActivationImplementationEntryEvaluatesRollbackPlan"`
	PromptRunnerActivationImplementationEntryEvaluatesRemoteEndpointBoundary bool                                                `json:"promptRunnerActivationImplementationEntryEvaluatesRemoteEndpointBoundary"`
	PromptRunnerActivationImplementationEntryActivationGateFailClosed        bool                                                `json:"promptRunnerActivationImplementationEntryActivationGateFailClosed"`
	PromptRunnerActivationImplementationEntryKillSwitchDisengaged            bool                                                `json:"promptRunnerActivationImplementationEntryKillSwitchDisengaged"`
	PromptRunnerActivationImplementationEntryDryRunUnlockFixtureReady        bool                                                `json:"promptRunnerActivationImplementationEntryDryRunUnlockFixtureReady"`
	PromptRunnerActivationImplementationEntryImplementationSwitchEnabled     bool                                                `json:"promptRunnerActivationImplementationEntryImplementationSwitchEnabled"`
	PromptRunnerActivationImplementationEntryRollbackSwitchEnabled           bool                                                `json:"promptRunnerActivationImplementationEntryRollbackSwitchEnabled"`
	PromptRunnerActivationImplementationEntryRollbackPlanReady               bool                                                `json:"promptRunnerActivationImplementationEntryRollbackPlanReady"`
	PromptRunnerActivationImplementationEntryLocalOnlyBoundaryReady          bool                                                `json:"promptRunnerActivationImplementationEntryLocalOnlyBoundaryReady"`
	PromptRunnerActivationImplementationEntryOperatorConfirmationReady       bool                                                `json:"promptRunnerActivationImplementationEntryOperatorConfirmationReady"`
	PromptRunnerActivationImplementationEntryRemoteEndpointClosed            bool                                                `json:"promptRunnerActivationImplementationEntryRemoteEndpointClosed"`
	PromptRunnerActivationImplementationEntryNoStorePolicyReady              bool                                                `json:"promptRunnerActivationImplementationEntryNoStorePolicyReady"`
	PromptRunnerActivationImplementationEntryTestGateReady                   bool                                                `json:"promptRunnerActivationImplementationEntryTestGateReady"`
	PromptRunnerActivationImplementationEntryBlockedReasonCount              int                                                 `json:"promptRunnerActivationImplementationEntryBlockedReasonCount"`
	PromptRunnerActivationImplementationEntryCheckCount                      int                                                 `json:"promptRunnerActivationImplementationEntryCheckCount"`
	PromptRunnerActivationImplementationEntrySummaryCount                    int                                                 `json:"promptRunnerActivationImplementationEntrySummaryCount"`
	PromptRunnerActivationImplementationEntryStartsRunner                    bool                                                `json:"promptRunnerActivationImplementationEntryStartsRunner"`
	PromptRunnerActivationImplementationEntryPassesControl                   bool                                                `json:"promptRunnerActivationImplementationEntryPassesControl"`
	EmitsPromptRunnerActivationImplementationEntryContent                    bool                                                `json:"emitsPromptRunnerActivationImplementationEntryContent"`
	CallsModelRunner                                                         bool                                                `json:"callsModelRunner"`
	CallsToolRunner                                                          bool                                                `json:"callsToolRunner"`
	StartsModelRunner                                                        bool                                                `json:"startsModelRunner"`
	StartsToolRunner                                                         bool                                                `json:"startsToolRunner"`
	ModelExecutionStartEnabled                                               bool                                                `json:"modelExecutionStartEnabled"`
	ToolExecutionStartEnabled                                                bool                                                `json:"toolExecutionStartEnabled"`
	Redacted                                                                 bool                                                `json:"redacted"`
	ExecutesPrompt                                                           bool                                                `json:"executesPrompt"`
	ExecutesTools                                                            bool                                                `json:"executesTools"`
	WritesFiles                                                              bool                                                `json:"writesFiles"`
	StoresPromptContent                                                      bool                                                `json:"storesPromptContent"`
	StoresMessageBody                                                        bool                                                `json:"storesMessageBody"`
	StoresEventData                                                          bool                                                `json:"storesEventData"`
	StoresAuditInput                                                         bool                                                `json:"storesAuditInput"`
	StoresRunnerInput                                                        bool                                                `json:"storesRunnerInput"`
	StoresModelInput                                                         bool                                                `json:"storesModelInput"`
	StoresToolInput                                                          bool                                                `json:"storesToolInput"`
	StoresExecutionHandoffPayload                                            bool                                                `json:"storesExecutionHandoffPayload"`
	StoresExecutionBudget                                                    bool                                                `json:"storesExecutionBudget"`
	StoresRunnerEventPayload                                                 bool                                                `json:"storesRunnerEventPayload"`
	StoresModelRunnerEventPayload                                            bool                                                `json:"storesModelRunnerEventPayload"`
	StoresToolRunnerEventPayload                                             bool                                                `json:"storesToolRunnerEventPayload"`
	StoresStopReasonPayload                                                  bool                                                `json:"storesStopReasonPayload"`
	StoresFinalResponsePayload                                               bool                                                `json:"storesFinalResponsePayload"`
	StoresRunnerExecutionPayload                                             bool                                                `json:"storesRunnerExecutionPayload"`
	StoresPromptRunnerActivationPayload                                      bool                                                `json:"storesPromptRunnerActivationPayload"`
	StoresPromptRunnerActivationAuditPayload                                 bool                                                `json:"storesPromptRunnerActivationAuditPayload"`
	StoresPromptRunnerActivationKillSwitchBindingPayload                     bool                                                `json:"storesPromptRunnerActivationKillSwitchBindingPayload"`
	StoresPromptRunnerActivationReadinessMatrixPayload                       bool                                                `json:"storesPromptRunnerActivationReadinessMatrixPayload"`
	StoresPromptRunnerActivationDryRunUnlockPolicyPayload                    bool                                                `json:"storesPromptRunnerActivationDryRunUnlockPolicyPayload"`
	StoresPromptRunnerActivationImplementationEntryPayload                   bool                                                `json:"storesPromptRunnerActivationImplementationEntryPayload"`
	StoresToolOutput                                                         bool                                                `json:"storesToolOutput"`
	StoresRawInput                                                           bool                                                `json:"storesRawInput"`
	StoresRawOutput                                                          bool                                                `json:"storesRawOutput"`
	StoresUsageCost                                                          bool                                                `json:"storesUsageCost"`
	StoresDiffContent                                                        bool                                                `json:"storesDiffContent"`
	StoresFileContent                                                        bool                                                `json:"storesFileContent"`
	StoresStdoutStderr                                                       bool                                                `json:"storesStdoutStderr"`
}

type ACPPromptRunnerActivationImplementationEntry struct{}

func NewACPPromptRunnerActivationImplementationEntry() ACPPromptRunnerActivationImplementationEntry {
	return ACPPromptRunnerActivationImplementationEntry{}
}

func (g ACPPromptRunnerActivationImplementationEntry) Evaluate(request ACPPromptRunnerActivationImplementationEntryRequest) (ACPPromptRunnerActivationImplementationEntryReport, error) {
	var report ACPPromptRunnerActivationImplementationEntryReport
	killSwitch := newACPActivationKillSwitchSnapshot(request.KillSwitchConfigState, request.KillSwitchEnvVarName)
	spec := acpGateReportSpec{
		mode:             "non_executing_prompt_runner_activation_implementation_entry",
		fieldPrefix:      "PromptRunnerActivationImplementationEntry",
		reasonPrefix:     "prompt_runner_activation_implementation_entry",
		phrase:           "prompt runner activation implementation entry",
		blockedReadiness: "activation_implementation_entry_blocked",
		readyReadiness:   "activation_implementation_entry_ready",
		checkSliceField:  "EntryChecks",
		checkCount:       27,
		conditions: []acpGateCondition{
			acpCondition("runner_execution_dry_run", "ready", "ready", "not_ready", true, ""),
			acpCondition("activation_gate_fail_closed", "closed", "closed", "open", true, "", "PromptRunnerActivationImplementationEntryActivationGateFailClosed"),
			acpCondition("activation_audit_trail", "ready", "ready", "not_ready", true, ""),
			acpCondition("kill_switch_binding", "ready", "ready", "not_ready", true, ""),
			acpKillSwitchCondition(killSwitch, "kill_switch_state", "prompt_runner_activation_implementation_entry_kill_switch_engaged", "PromptRunnerActivationImplementationEntryKillSwitchDisengaged"),
			acpSwitchCondition(request, "implementation_switch", "ImplementationSwitchEnabled", "prompt_runner_activation_implementation_entry_switch_disabled"),
			acpSwitchCondition(request, "rollback_switch", "RollbackSwitchEnabled", "prompt_runner_activation_implementation_entry_rollback_switch_disabled"),
			acpReadyCondition(request, "rollback_plan", "RollbackPlanReady", "prompt_runner_activation_implementation_entry_rollback_plan_not_ready"),
			acpReadyCondition(request, "local_only_boundary", "LocalOnlyBoundaryReady", "prompt_runner_activation_implementation_entry_local_only_boundary_not_ready"),
			acpReadyCondition(request, "operator_confirmation", "OperatorConfirmationBoundaryReady", "prompt_runner_activation_implementation_entry_operator_confirmation_not_ready", "PromptRunnerActivationImplementationEntryOperatorConfirmationReady"),
			acpReadyCondition(request, "test_gate", "TestGateReady", "prompt_runner_activation_implementation_entry_test_gate_not_ready"),
		},
		dangers: []acpGateDanger{
			acpDanger(request, "ModelRunnerStartEnabled", "prompt_runner_activation_implementation_entry"),
			acpDanger(request, "ToolRunnerStartEnabled", "prompt_runner_activation_implementation_entry"),
			{RequestField: "ActivationPayloadStorageEnabled", BlockedReason: "prompt_runner_activation_implementation_entry_activation_payload_storage_enabled"},
		},
		extraStrings: map[string]string{
			"ActivationGateReadiness":     "activation_blocked",
			"ActivationAuditReadiness":    "audit_trail_ready",
			"DryRunUnlockPolicyReadiness": "unlock_blocked",
			"KillSwitchState":             killSwitch.state,
		},
		extraBools: map[string]bool{
			"KillSwitchEngaged":                                                 killSwitch.engaged,
			"ActivationGateFailClosed":                                          true,
			"DryRunUnlockPolicyBlocksUnlock":                                    true,
			"RemoteEndpointPublicationClosed":                                   true,
			"PromptRunnerActivationImplementationEntryDryRunUnlockFixtureReady": true,
		},
	}
	if err := buildACPNonExecutingGateReport(&report, request, spec); err != nil {
		return ACPPromptRunnerActivationImplementationEntryReport{}, err
	}
	return report, nil
}

func (s *Server) NewPromptRunnerActivationImplementationEntryReport(request ACPPromptRunnerActivationImplementationEntryRequest) (ACPPromptRunnerActivationImplementationEntryReport, error) {
	sessionID := strings.TrimSpace(request.SessionID)
	if sessionID != "" && !s.hasSession(sessionID) {
		return ACPPromptRunnerActivationImplementationEntryReport{}, errors.New("sessionId is unknown")
	}
	if sessionID != "" && strings.TrimSpace(request.AdapterRunID) != "" {
		s.mu.Lock()
		run, ok := s.activeRuns[sessionID]
		s.mu.Unlock()
		if !ok || run.ID != sanitizeUpdateIdentifier(request.AdapterRunID) {
			return ACPPromptRunnerActivationImplementationEntryReport{}, errors.New("adapterRunId does not match active prompt run")
		}
	}
	return NewACPPromptRunnerActivationImplementationEntry().Evaluate(request)
}
