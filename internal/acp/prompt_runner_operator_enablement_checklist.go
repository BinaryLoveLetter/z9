package acp

import (
	"errors"
	"strings"
)

type ACPPromptRunnerOperatorEnablementChecklistRequest struct {
	ACPPromptRunnerRealRunActivationRehearsalGateRequest
	OperatorEnablementChecklistSwitchEnabled         bool
	OperatorRunbookReady                             bool
	OperatorRollbackConfirmationReady                bool
	ReleaseReadinessReady                            bool
	OperatorEnablementChecklistPayloadStorageEnabled bool
}

type ACPPromptRunnerOperatorEnablementChecklistCheck struct {
	Condition       string `json:"condition"`
	RequiredState   string `json:"requiredState"`
	ActualState     string `json:"actualState"`
	Ready           bool   `json:"ready"`
	BlocksChecklist bool   `json:"blocksChecklist"`
	BlockedReason   string `json:"blockedReason,omitempty"`
}

type ACPPromptRunnerOperatorEnablementChecklistMeta struct {
	PromptRunnerOperatorEnablementChecklistMode                             string `json:"promptRunnerOperatorEnablementChecklistMode,omitempty"`
	PromptRunnerOperatorEnablementChecklistReady                            bool   `json:"promptRunnerOperatorEnablementChecklistReady"`
	PromptRunnerOperatorEnablementChecklistSkeleton                         bool   `json:"promptRunnerOperatorEnablementChecklistSkeleton"`
	PromptRunnerOperatorEnablementChecklistAllowed                          bool   `json:"promptRunnerOperatorEnablementChecklistAllowed"`
	PromptRunnerOperatorEnablementChecklistMethodCallable                   bool   `json:"promptRunnerOperatorEnablementChecklistMethodCallable"`
	PromptRunnerOperatorEnablementChecklistEvaluatesActivationRehearsalGate bool   `json:"promptRunnerOperatorEnablementChecklistEvaluatesActivationRehearsalGate"`
	PromptRunnerOperatorEnablementChecklistActivationRehearsalGateReady     bool   `json:"promptRunnerOperatorEnablementChecklistActivationRehearsalGateReady"`
	PromptRunnerOperatorEnablementChecklistSwitchEnabled                    bool   `json:"promptRunnerOperatorEnablementChecklistSwitchEnabled"`
	PromptRunnerOperatorEnablementChecklistKillSwitchDisengaged             bool   `json:"promptRunnerOperatorEnablementChecklistKillSwitchDisengaged"`
	PromptRunnerOperatorEnablementChecklistOperatorConfirmation             bool   `json:"promptRunnerOperatorEnablementChecklistOperatorConfirmation"`
	PromptRunnerOperatorEnablementChecklistRunbookReady                     bool   `json:"promptRunnerOperatorEnablementChecklistRunbookReady"`
	PromptRunnerOperatorEnablementChecklistRollbackConfirmationReady        bool   `json:"promptRunnerOperatorEnablementChecklistRollbackConfirmationReady"`
	PromptRunnerOperatorEnablementChecklistTestGateReady                    bool   `json:"promptRunnerOperatorEnablementChecklistTestGateReady"`
	PromptRunnerOperatorEnablementChecklistRegressionGateReady              bool   `json:"promptRunnerOperatorEnablementChecklistRegressionGateReady"`
	PromptRunnerOperatorEnablementChecklistReleaseReadinessReady            bool   `json:"promptRunnerOperatorEnablementChecklistReleaseReadinessReady"`
	PromptRunnerOperatorEnablementChecklistRemoteEndpointClosed             bool   `json:"promptRunnerOperatorEnablementChecklistRemoteEndpointClosed"`
	PromptRunnerOperatorEnablementChecklistNoStorePolicyReady               bool   `json:"promptRunnerOperatorEnablementChecklistNoStorePolicyReady"`
	PromptRunnerOperatorEnablementChecklistBlockedReasonCount               int    `json:"promptRunnerOperatorEnablementChecklistBlockedReasonCount"`
	PromptRunnerOperatorEnablementChecklistCheckCount                       int    `json:"promptRunnerOperatorEnablementChecklistCheckCount"`
	PromptRunnerOperatorEnablementChecklistSummaryCount                     int    `json:"promptRunnerOperatorEnablementChecklistSummaryCount"`
	PromptRunnerOperatorEnablementChecklistStartsRunner                     bool   `json:"promptRunnerOperatorEnablementChecklistStartsRunner"`
	PromptRunnerOperatorEnablementChecklistPassesControl                    bool   `json:"promptRunnerOperatorEnablementChecklistPassesControl"`
	PromptRunnerOperatorEnablementChecklistCallsModelRunner                 bool   `json:"promptRunnerOperatorEnablementChecklistCallsModelRunner"`
	PromptRunnerOperatorEnablementChecklistCallsToolRunner                  bool   `json:"promptRunnerOperatorEnablementChecklistCallsToolRunner"`
	PromptRunnerOperatorEnablementChecklistStartsModelRunner                bool   `json:"promptRunnerOperatorEnablementChecklistStartsModelRunner"`
	PromptRunnerOperatorEnablementChecklistStartsToolRunner                 bool   `json:"promptRunnerOperatorEnablementChecklistStartsToolRunner"`
	PromptRunnerOperatorEnablementChecklistFlushesPendingResponse           bool   `json:"promptRunnerOperatorEnablementChecklistFlushesPendingResponse"`
	PromptRunnerOperatorEnablementChecklistCompletesPrompt                  bool   `json:"promptRunnerOperatorEnablementChecklistCompletesPrompt"`
	PromptRunnerOperatorEnablementChecklistDispatchesClientResponse         bool   `json:"promptRunnerOperatorEnablementChecklistDispatchesClientResponse"`
	EmitsPromptRunnerOperatorEnablementChecklistContent                     bool   `json:"emitsPromptRunnerOperatorEnablementChecklistContent"`
	StoresPromptRunnerOperatorEnablementChecklistPayload                    bool   `json:"storesPromptRunnerOperatorEnablementChecklistPayload"`
}

type ACPPromptRunnerOperatorEnablementChecklistReport struct {
	Mode                                             string                                            `json:"mode"`
	SessionID                                        string                                            `json:"sessionId,omitempty"`
	AdapterRunID                                     string                                            `json:"adapterRunId,omitempty"`
	Source                                           string                                            `json:"source"`
	StopReason                                       string                                            `json:"stopReason"`
	Readiness                                        string                                            `json:"readiness"`
	Ready                                            bool                                              `json:"ready"`
	SafeSummary                                      string                                            `json:"safeSummary"`
	BlockedReasons                                   []string                                          `json:"blockedReasons"`
	ChecklistChecks                                  []ACPPromptRunnerOperatorEnablementChecklistCheck `json:"checklistChecks"`
	RealRunActivationRehearsalGateReadiness          string                                            `json:"realRunActivationRehearsalGateReadiness"`
	RealRunActivationRehearsalGateBlockedReasonCount int                                               `json:"realRunActivationRehearsalGateBlockedReasonCount"`
	RealRunActivationRehearsalGateCheckCount         int                                               `json:"realRunActivationRehearsalGateCheckCount"`
	KillSwitchState                                  string                                            `json:"killSwitchState"`
	KillSwitchEngaged                                bool                                              `json:"killSwitchEngaged"`
	OperatorEnablementChecklistSwitchEnabled         bool                                              `json:"operatorEnablementChecklistSwitchEnabled"`
	OperatorRunbookReady                             bool                                              `json:"operatorRunbookReady"`
	OperatorRollbackConfirmationReady                bool                                              `json:"operatorRollbackConfirmationReady"`
	ReleaseReadinessReady                            bool                                              `json:"releaseReadinessReady"`
	OperatorConfirmationBoundaryReady                bool                                              `json:"operatorConfirmationBoundaryReady"`
	TestGateReady                                    bool                                              `json:"testGateReady"`
	RegressionGateReady                              bool                                              `json:"regressionGateReady"`
	RemoteEndpointClosed                             bool                                              `json:"remoteEndpointClosed"`
	MaxTurnRequests                                  int                                               `json:"maxTurnRequests"`
	ToolCallBudget                                   int                                               `json:"toolCallBudget"`
	EventCount                                       int                                               `json:"eventCount"`
	PendingUpdateCount                               int                                               `json:"pendingUpdateCount"`
	PendingPermissionRequestCount                    int                                               `json:"pendingPermissionRequestCount"`
	ACPPromptRunnerOperatorEnablementChecklistMeta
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

type ACPPromptRunnerOperatorEnablementChecklist struct{}

func NewACPPromptRunnerOperatorEnablementChecklist() ACPPromptRunnerOperatorEnablementChecklist {
	return ACPPromptRunnerOperatorEnablementChecklist{}
}

func (g ACPPromptRunnerOperatorEnablementChecklist) Evaluate(request ACPPromptRunnerOperatorEnablementChecklistRequest) (ACPPromptRunnerOperatorEnablementChecklistReport, error) {
	parent, err := NewACPPromptRunnerRealRunActivationRehearsalGate().Evaluate(acpRequestAs[ACPPromptRunnerRealRunActivationRehearsalGateRequest](request))
	if err != nil {
		return ACPPromptRunnerOperatorEnablementChecklistReport{}, err
	}
	parentInfo := acpParentInfoFromReport(parent, "PromptRunnerRealRunActivationRehearsalGate")
	extraStrings, extraInts := acpParentExtras("RealRunActivationRehearsalGateReadiness", "RealRunActivationRehearsalGateBlockedReasonCount", "RealRunActivationRehearsalGateCheckCount", parentInfo)
	killSwitch := newACPActivationKillSwitchSnapshot(acpStringField(request, "KillSwitchConfigState"), acpStringField(request, "KillSwitchEnvVarName"))
	var report ACPPromptRunnerOperatorEnablementChecklistReport
	spec := acpGateReportSpec{
		mode:             "non_executing_prompt_runner_operator_enablement_checklist",
		fieldPrefix:      "PromptRunnerOperatorEnablementChecklist",
		reasonPrefix:     "prompt_runner_operator_enablement_checklist",
		phrase:           "prompt runner operator enablement checklist",
		blockedReadiness: "operator_enablement_blocked",
		readyReadiness:   "operator_enablement_ready",
		checkSliceField:  "ChecklistChecks",
		checkCount:       34,
		conditions: []acpGateCondition{
			acpCondition("activation_rehearsal_gate", "ready", "ready", "not_ready", parentInfo.ready, "prompt_runner_operator_enablement_checklist_activation_rehearsal_gate_not_ready", "PromptRunnerOperatorEnablementChecklistActivationRehearsalGateReady"),
			acpSwitchCondition(request, "operator_enablement_switch", "OperatorEnablementChecklistSwitchEnabled", "prompt_runner_operator_enablement_checklist_switch_disabled"),
			acpKillSwitchCondition(killSwitch, "kill_switch_state", "prompt_runner_operator_enablement_checklist_kill_switch_engaged", "PromptRunnerOperatorEnablementChecklistKillSwitchDisengaged"),
			acpReadyCondition(request, "operator_confirmation", "OperatorConfirmationBoundaryReady", "prompt_runner_operator_enablement_checklist_operator_confirmation_not_ready", "PromptRunnerOperatorEnablementChecklistOperatorConfirmation"),
			acpReadyCondition(request, "operator_runbook", "OperatorRunbookReady", "prompt_runner_operator_enablement_checklist_runbook_not_ready"),
			acpReadyCondition(request, "operator_rollback_confirmation", "OperatorRollbackConfirmationReady", "prompt_runner_operator_enablement_checklist_rollback_confirmation_not_ready"),
			acpReadyCondition(request, "test_gate", "TestGateReady", "prompt_runner_operator_enablement_checklist_test_gate_not_ready"),
			acpReadyCondition(request, "regression_gate", "RegressionGateReady", "prompt_runner_operator_enablement_checklist_regression_gate_not_ready"),
			acpReadyCondition(request, "release_readiness", "ReleaseReadinessReady", "prompt_runner_operator_enablement_checklist_release_readiness_not_ready"),
		},
		dangers: []acpGateDanger{
			acpDanger(request, "ModelRunnerStartEnabled", "prompt_runner_operator_enablement_checklist"),
			acpDanger(request, "ToolRunnerStartEnabled", "prompt_runner_operator_enablement_checklist"),
			acpPayloadStorageDanger("OperatorEnablementChecklistPayloadStorageEnabled", "prompt_runner_operator_enablement_checklist"),
		},
		extraStrings: extraStrings,
		extraInts:    extraInts,
	}
	if err := buildACPNonExecutingGateReport(&report, request, spec); err != nil {
		return ACPPromptRunnerOperatorEnablementChecklistReport{}, err
	}
	return report, nil
}

func (s *Server) NewPromptRunnerOperatorEnablementChecklistReport(request ACPPromptRunnerOperatorEnablementChecklistRequest) (ACPPromptRunnerOperatorEnablementChecklistReport, error) {
	sessionID := strings.TrimSpace(request.SessionID)
	if sessionID != "" && !s.hasSession(sessionID) {
		return ACPPromptRunnerOperatorEnablementChecklistReport{}, errors.New("sessionId is unknown")
	}
	if sessionID != "" && strings.TrimSpace(request.AdapterRunID) != "" {
		s.mu.Lock()
		run, ok := s.activeRuns[sessionID]
		s.mu.Unlock()
		if !ok || run.ID != sanitizeUpdateIdentifier(request.AdapterRunID) {
			return ACPPromptRunnerOperatorEnablementChecklistReport{}, errors.New("adapterRunId does not match active prompt run")
		}
	}
	return NewACPPromptRunnerOperatorEnablementChecklist().Evaluate(request)
}
