package acp

import (
	"errors"
	"strings"
)

type ACPPromptRunnerControlledActivationEntryRequest struct {
	ACPPromptRunnerOperatorEnablementChecklistRequest
	ControlledActivationEntrySwitchEnabled         bool
	ControlledActivationAllowlistReady             bool
	ControlledActivationRollbackReady              bool
	ControlledActivationGateChainReady             bool
	ControlledActivationEntryPayloadStorageEnabled bool
}

type ACPPromptRunnerControlledActivationEntryCheck struct {
	Condition                  string `json:"condition"`
	RequiredState              string `json:"requiredState"`
	ActualState                string `json:"actualState"`
	Ready                      bool   `json:"ready"`
	BlocksControlledActivation bool   `json:"blocksControlledActivation"`
	BlockedReason              string `json:"blockedReason,omitempty"`
}

type ACPPromptRunnerControlledActivationEntryMeta struct {
	PromptRunnerControlledActivationEntryMode                       string `json:"promptRunnerControlledActivationEntryMode,omitempty"`
	PromptRunnerControlledActivationEntryReady                      bool   `json:"promptRunnerControlledActivationEntryReady"`
	PromptRunnerControlledActivationEntrySkeleton                   bool   `json:"promptRunnerControlledActivationEntrySkeleton"`
	PromptRunnerControlledActivationEntryAllowed                    bool   `json:"promptRunnerControlledActivationEntryAllowed"`
	PromptRunnerControlledActivationEntryMethodCallable             bool   `json:"promptRunnerControlledActivationEntryMethodCallable"`
	PromptRunnerControlledActivationEntryEvaluatesOperatorChecklist bool   `json:"promptRunnerControlledActivationEntryEvaluatesOperatorChecklist"`
	PromptRunnerControlledActivationEntryOperatorChecklistReady     bool   `json:"promptRunnerControlledActivationEntryOperatorChecklistReady"`
	PromptRunnerControlledActivationEntrySwitchEnabled              bool   `json:"promptRunnerControlledActivationEntrySwitchEnabled"`
	PromptRunnerControlledActivationEntryKillSwitchDisengaged       bool   `json:"promptRunnerControlledActivationEntryKillSwitchDisengaged"`
	PromptRunnerControlledActivationEntryAllowlistReady             bool   `json:"promptRunnerControlledActivationEntryAllowlistReady"`
	PromptRunnerControlledActivationEntryRollbackReady              bool   `json:"promptRunnerControlledActivationEntryRollbackReady"`
	PromptRunnerControlledActivationEntryGateChainReady             bool   `json:"promptRunnerControlledActivationEntryGateChainReady"`
	PromptRunnerControlledActivationEntryOperatorConfirmation       bool   `json:"promptRunnerControlledActivationEntryOperatorConfirmation"`
	PromptRunnerControlledActivationEntryTestGateReady              bool   `json:"promptRunnerControlledActivationEntryTestGateReady"`
	PromptRunnerControlledActivationEntryRegressionGateReady        bool   `json:"promptRunnerControlledActivationEntryRegressionGateReady"`
	PromptRunnerControlledActivationEntryReleaseReadinessReady      bool   `json:"promptRunnerControlledActivationEntryReleaseReadinessReady"`
	PromptRunnerControlledActivationEntryRemoteEndpointClosed       bool   `json:"promptRunnerControlledActivationEntryRemoteEndpointClosed"`
	PromptRunnerControlledActivationEntryNoStorePolicyReady         bool   `json:"promptRunnerControlledActivationEntryNoStorePolicyReady"`
	PromptRunnerControlledActivationEntryBlockedReasonCount         int    `json:"promptRunnerControlledActivationEntryBlockedReasonCount"`
	PromptRunnerControlledActivationEntryCheckCount                 int    `json:"promptRunnerControlledActivationEntryCheckCount"`
	PromptRunnerControlledActivationEntrySummaryCount               int    `json:"promptRunnerControlledActivationEntrySummaryCount"`
	PromptRunnerControlledActivationEntryStartsRunner               bool   `json:"promptRunnerControlledActivationEntryStartsRunner"`
	PromptRunnerControlledActivationEntryPassesControl              bool   `json:"promptRunnerControlledActivationEntryPassesControl"`
	PromptRunnerControlledActivationEntryCallsModelRunner           bool   `json:"promptRunnerControlledActivationEntryCallsModelRunner"`
	PromptRunnerControlledActivationEntryCallsToolRunner            bool   `json:"promptRunnerControlledActivationEntryCallsToolRunner"`
	PromptRunnerControlledActivationEntryStartsModelRunner          bool   `json:"promptRunnerControlledActivationEntryStartsModelRunner"`
	PromptRunnerControlledActivationEntryStartsToolRunner           bool   `json:"promptRunnerControlledActivationEntryStartsToolRunner"`
	PromptRunnerControlledActivationEntryFlushesPendingResponse     bool   `json:"promptRunnerControlledActivationEntryFlushesPendingResponse"`
	PromptRunnerControlledActivationEntryCompletesPrompt            bool   `json:"promptRunnerControlledActivationEntryCompletesPrompt"`
	PromptRunnerControlledActivationEntryDispatchesClientResponse   bool   `json:"promptRunnerControlledActivationEntryDispatchesClientResponse"`
	EmitsPromptRunnerControlledActivationEntryContent               bool   `json:"emitsPromptRunnerControlledActivationEntryContent"`
	StoresPromptRunnerControlledActivationEntryPayload              bool   `json:"storesPromptRunnerControlledActivationEntryPayload"`
}

type ACPPromptRunnerControlledActivationEntryReport struct {
	Mode                                          string                                          `json:"mode"`
	SessionID                                     string                                          `json:"sessionId,omitempty"`
	AdapterRunID                                  string                                          `json:"adapterRunId,omitempty"`
	Source                                        string                                          `json:"source"`
	StopReason                                    string                                          `json:"stopReason"`
	Readiness                                     string                                          `json:"readiness"`
	Ready                                         bool                                            `json:"ready"`
	SafeSummary                                   string                                          `json:"safeSummary"`
	BlockedReasons                                []string                                        `json:"blockedReasons"`
	ControlledActivationChecks                    []ACPPromptRunnerControlledActivationEntryCheck `json:"controlledActivationChecks"`
	OperatorEnablementChecklistReadiness          string                                          `json:"operatorEnablementChecklistReadiness"`
	OperatorEnablementChecklistBlockedReasonCount int                                             `json:"operatorEnablementChecklistBlockedReasonCount"`
	OperatorEnablementChecklistCheckCount         int                                             `json:"operatorEnablementChecklistCheckCount"`
	KillSwitchState                               string                                          `json:"killSwitchState"`
	KillSwitchEngaged                             bool                                            `json:"killSwitchEngaged"`
	ControlledActivationEntrySwitchEnabled        bool                                            `json:"controlledActivationEntrySwitchEnabled"`
	ControlledActivationAllowlistReady            bool                                            `json:"controlledActivationAllowlistReady"`
	ControlledActivationRollbackReady             bool                                            `json:"controlledActivationRollbackReady"`
	ControlledActivationGateChainReady            bool                                            `json:"controlledActivationGateChainReady"`
	OperatorConfirmationBoundaryReady             bool                                            `json:"operatorConfirmationBoundaryReady"`
	TestGateReady                                 bool                                            `json:"testGateReady"`
	RegressionGateReady                           bool                                            `json:"regressionGateReady"`
	ReleaseReadinessReady                         bool                                            `json:"releaseReadinessReady"`
	RemoteEndpointClosed                          bool                                            `json:"remoteEndpointClosed"`
	MaxTurnRequests                               int                                             `json:"maxTurnRequests"`
	ToolCallBudget                                int                                             `json:"toolCallBudget"`
	EventCount                                    int                                             `json:"eventCount"`
	PendingUpdateCount                            int                                             `json:"pendingUpdateCount"`
	PendingPermissionRequestCount                 int                                             `json:"pendingPermissionRequestCount"`
	ACPPromptRunnerControlledActivationEntryMeta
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
	StoresToolOutput                                        bool `json:"storesToolOutput"`
	StoresRawInput                                          bool `json:"storesRawInput"`
	StoresRawOutput                                         bool `json:"storesRawOutput"`
	StoresUsageCost                                         bool `json:"storesUsageCost"`
	StoresDiffContent                                       bool `json:"storesDiffContent"`
	StoresFileContent                                       bool `json:"storesFileContent"`
	StoresStdoutStderr                                      bool `json:"storesStdoutStderr"`
}

type ACPPromptRunnerControlledActivationEntry struct{}

func NewACPPromptRunnerControlledActivationEntry() ACPPromptRunnerControlledActivationEntry {
	return ACPPromptRunnerControlledActivationEntry{}
}

func (g ACPPromptRunnerControlledActivationEntry) Evaluate(request ACPPromptRunnerControlledActivationEntryRequest) (ACPPromptRunnerControlledActivationEntryReport, error) {
	parent, err := NewACPPromptRunnerOperatorEnablementChecklist().Evaluate(acpRequestAs[ACPPromptRunnerOperatorEnablementChecklistRequest](request))
	if err != nil {
		return ACPPromptRunnerControlledActivationEntryReport{}, err
	}
	parentInfo := acpParentInfoFromReport(parent, "PromptRunnerOperatorEnablementChecklist")
	extraStrings, extraInts := acpParentExtras("OperatorEnablementChecklistReadiness", "OperatorEnablementChecklistBlockedReasonCount", "OperatorEnablementChecklistCheckCount", parentInfo)
	killSwitch := newACPActivationKillSwitchSnapshot(acpStringField(request, "KillSwitchConfigState"), acpStringField(request, "KillSwitchEnvVarName"))
	var report ACPPromptRunnerControlledActivationEntryReport
	spec := acpGateReportSpec{
		mode:             "non_executing_prompt_runner_controlled_activation_entry",
		fieldPrefix:      "PromptRunnerControlledActivationEntry",
		reasonPrefix:     "prompt_runner_controlled_activation_entry",
		phrase:           "prompt runner controlled activation entry",
		blockedReadiness: "controlled_activation_entry_blocked",
		readyReadiness:   "controlled_activation_entry_ready",
		checkSliceField:  "ControlledActivationChecks",
		checkCount:       36,
		conditions: []acpGateCondition{
			acpCondition("operator_enablement_checklist", "ready", "ready", "not_ready", parentInfo.ready, "prompt_runner_controlled_activation_entry_operator_checklist_not_ready", "PromptRunnerControlledActivationEntryOperatorChecklistReady"),
			acpSwitchCondition(request, "controlled_activation_entry_switch", "ControlledActivationEntrySwitchEnabled", "prompt_runner_controlled_activation_entry_switch_disabled"),
			acpKillSwitchCondition(killSwitch, "kill_switch_state", "prompt_runner_controlled_activation_entry_kill_switch_engaged", "PromptRunnerControlledActivationEntryKillSwitchDisengaged"),
			acpReadyCondition(request, "controlled_activation_allowlist", "ControlledActivationAllowlistReady", "prompt_runner_controlled_activation_entry_allowlist_not_ready"),
			acpReadyCondition(request, "controlled_activation_rollback", "ControlledActivationRollbackReady", "prompt_runner_controlled_activation_entry_rollback_not_ready"),
			acpReadyCondition(request, "controlled_activation_gate_chain", "ControlledActivationGateChainReady", "prompt_runner_controlled_activation_entry_gate_chain_not_ready"),
			acpReadyCondition(request, "operator_confirmation", "OperatorConfirmationBoundaryReady", "prompt_runner_controlled_activation_entry_operator_confirmation_not_ready", "PromptRunnerControlledActivationEntryOperatorConfirmation"),
			acpReadyCondition(request, "test_gate", "TestGateReady", "prompt_runner_controlled_activation_entry_test_gate_not_ready"),
			acpReadyCondition(request, "regression_gate", "RegressionGateReady", "prompt_runner_controlled_activation_entry_regression_gate_not_ready"),
			acpReadyCondition(request, "release_readiness", "ReleaseReadinessReady", "prompt_runner_controlled_activation_entry_release_readiness_not_ready"),
		},
		dangers: []acpGateDanger{
			acpDanger(request, "ModelRunnerStartEnabled", "prompt_runner_controlled_activation_entry"),
			acpDanger(request, "ToolRunnerStartEnabled", "prompt_runner_controlled_activation_entry"),
			acpPayloadStorageDanger("ControlledActivationEntryPayloadStorageEnabled", "prompt_runner_controlled_activation_entry"),
		},
		extraStrings: extraStrings,
		extraInts:    extraInts,
	}
	if err := buildACPNonExecutingGateReport(&report, request, spec); err != nil {
		return ACPPromptRunnerControlledActivationEntryReport{}, err
	}
	return report, nil
}

func (s *Server) NewPromptRunnerControlledActivationEntryReport(request ACPPromptRunnerControlledActivationEntryRequest) (ACPPromptRunnerControlledActivationEntryReport, error) {
	sessionID := strings.TrimSpace(request.SessionID)
	if sessionID != "" && !s.hasSession(sessionID) {
		return ACPPromptRunnerControlledActivationEntryReport{}, errors.New("sessionId is unknown")
	}
	if sessionID != "" && strings.TrimSpace(request.AdapterRunID) != "" {
		s.mu.Lock()
		run, ok := s.activeRuns[sessionID]
		s.mu.Unlock()
		if !ok || run.ID != sanitizeUpdateIdentifier(request.AdapterRunID) {
			return ACPPromptRunnerControlledActivationEntryReport{}, errors.New("adapterRunId does not match active prompt run")
		}
	}
	return NewACPPromptRunnerControlledActivationEntry().Evaluate(request)
}
