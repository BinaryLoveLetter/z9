package acp

import (
	"errors"
	"strings"
)

type ACPPromptRunnerRealRunActivationRehearsalGateRequest struct {
	ACPPromptRunnerRealRunReadinessReviewRequest
	RealRunActivationRehearsalSwitchEnabled         bool
	RealRunActivationRehearsalPayloadStorageEnabled bool
}

type ACPPromptRunnerRealRunActivationRehearsalGateCheck struct {
	Condition       string `json:"condition"`
	RequiredState   string `json:"requiredState"`
	ActualState     string `json:"actualState"`
	Ready           bool   `json:"ready"`
	BlocksRehearsal bool   `json:"blocksRehearsal"`
	BlockedReason   string `json:"blockedReason,omitempty"`
}

type ACPPromptRunnerRealRunActivationRehearsalGateReport struct {
	Mode                                                               string                                               `json:"mode"`
	SessionID                                                          string                                               `json:"sessionId,omitempty"`
	AdapterRunID                                                       string                                               `json:"adapterRunId,omitempty"`
	Source                                                             string                                               `json:"source"`
	StopReason                                                         string                                               `json:"stopReason"`
	Readiness                                                          string                                               `json:"readiness"`
	Ready                                                              bool                                                 `json:"ready"`
	SafeSummary                                                        string                                               `json:"safeSummary"`
	BlockedReasons                                                     []string                                             `json:"blockedReasons"`
	RehearsalChecks                                                    []ACPPromptRunnerRealRunActivationRehearsalGateCheck `json:"rehearsalChecks"`
	RealRunReadinessReviewReadiness                                    string                                               `json:"realRunReadinessReviewReadiness"`
	RealRunReadinessReviewBlockedReasonCount                           int                                                  `json:"realRunReadinessReviewBlockedReasonCount"`
	RealRunReadinessReviewCheckCount                                   int                                                  `json:"realRunReadinessReviewCheckCount"`
	KillSwitchState                                                    string                                               `json:"killSwitchState"`
	KillSwitchEngaged                                                  bool                                                 `json:"killSwitchEngaged"`
	RealRunActivationRehearsalSwitchEnabled                            bool                                                 `json:"realRunActivationRehearsalSwitchEnabled"`
	RollbackPlanReady                                                  bool                                                 `json:"rollbackPlanReady"`
	OperatorConfirmationBoundaryReady                                  bool                                                 `json:"operatorConfirmationBoundaryReady"`
	TestGateReady                                                      bool                                                 `json:"testGateReady"`
	RegressionGateReady                                                bool                                                 `json:"regressionGateReady"`
	RemoteEndpointClosed                                               bool                                                 `json:"remoteEndpointClosed"`
	MaxTurnRequests                                                    int                                                  `json:"maxTurnRequests"`
	ToolCallBudget                                                     int                                                  `json:"toolCallBudget"`
	EventCount                                                         int                                                  `json:"eventCount"`
	PendingUpdateCount                                                 int                                                  `json:"pendingUpdateCount"`
	PendingPermissionRequestCount                                      int                                                  `json:"pendingPermissionRequestCount"`
	PromptRunnerRealRunActivationRehearsalGateReady                    bool                                                 `json:"promptRunnerRealRunActivationRehearsalGateReady"`
	PromptRunnerRealRunActivationRehearsalGateSkeleton                 bool                                                 `json:"promptRunnerRealRunActivationRehearsalGateSkeleton"`
	PromptRunnerRealRunActivationRehearsalGateAllowed                  bool                                                 `json:"promptRunnerRealRunActivationRehearsalGateAllowed"`
	PromptRunnerRealRunActivationRehearsalGateMethodCallable           bool                                                 `json:"promptRunnerRealRunActivationRehearsalGateMethodCallable"`
	PromptRunnerRealRunActivationRehearsalGateEvaluatesReadinessReview bool                                                 `json:"promptRunnerRealRunActivationRehearsalGateEvaluatesReadinessReview"`
	PromptRunnerRealRunActivationRehearsalGateReadinessReviewReady     bool                                                 `json:"promptRunnerRealRunActivationRehearsalGateReadinessReviewReady"`
	PromptRunnerRealRunActivationRehearsalGateSwitchEnabled            bool                                                 `json:"promptRunnerRealRunActivationRehearsalGateSwitchEnabled"`
	PromptRunnerRealRunActivationRehearsalGateKillSwitchDisengaged     bool                                                 `json:"promptRunnerRealRunActivationRehearsalGateKillSwitchDisengaged"`
	PromptRunnerRealRunActivationRehearsalGateRollbackPlanReady        bool                                                 `json:"promptRunnerRealRunActivationRehearsalGateRollbackPlanReady"`
	PromptRunnerRealRunActivationRehearsalGateOperatorConfirmation     bool                                                 `json:"promptRunnerRealRunActivationRehearsalGateOperatorConfirmation"`
	PromptRunnerRealRunActivationRehearsalGateTestGateReady            bool                                                 `json:"promptRunnerRealRunActivationRehearsalGateTestGateReady"`
	PromptRunnerRealRunActivationRehearsalGateRegressionGateReady      bool                                                 `json:"promptRunnerRealRunActivationRehearsalGateRegressionGateReady"`
	PromptRunnerRealRunActivationRehearsalGateRemoteEndpointClosed     bool                                                 `json:"promptRunnerRealRunActivationRehearsalGateRemoteEndpointClosed"`
	PromptRunnerRealRunActivationRehearsalGateNoStorePolicyReady       bool                                                 `json:"promptRunnerRealRunActivationRehearsalGateNoStorePolicyReady"`
	PromptRunnerRealRunActivationRehearsalGateBlockedReasonCount       int                                                  `json:"promptRunnerRealRunActivationRehearsalGateBlockedReasonCount"`
	PromptRunnerRealRunActivationRehearsalGateCheckCount               int                                                  `json:"promptRunnerRealRunActivationRehearsalGateCheckCount"`
	PromptRunnerRealRunActivationRehearsalGateSummaryCount             int                                                  `json:"promptRunnerRealRunActivationRehearsalGateSummaryCount"`
	PromptRunnerRealRunActivationRehearsalGateStartsRunner             bool                                                 `json:"promptRunnerRealRunActivationRehearsalGateStartsRunner"`
	PromptRunnerRealRunActivationRehearsalGatePassesControl            bool                                                 `json:"promptRunnerRealRunActivationRehearsalGatePassesControl"`
	PromptRunnerRealRunActivationRehearsalGateCallsModelRunner         bool                                                 `json:"promptRunnerRealRunActivationRehearsalGateCallsModelRunner"`
	PromptRunnerRealRunActivationRehearsalGateCallsToolRunner          bool                                                 `json:"promptRunnerRealRunActivationRehearsalGateCallsToolRunner"`
	PromptRunnerRealRunActivationRehearsalGateStartsModelRunner        bool                                                 `json:"promptRunnerRealRunActivationRehearsalGateStartsModelRunner"`
	PromptRunnerRealRunActivationRehearsalGateStartsToolRunner         bool                                                 `json:"promptRunnerRealRunActivationRehearsalGateStartsToolRunner"`
	PromptRunnerRealRunActivationRehearsalGateFlushesPendingResponse   bool                                                 `json:"promptRunnerRealRunActivationRehearsalGateFlushesPendingResponse"`
	PromptRunnerRealRunActivationRehearsalGateCompletesPrompt          bool                                                 `json:"promptRunnerRealRunActivationRehearsalGateCompletesPrompt"`
	PromptRunnerRealRunActivationRehearsalGateDispatchesClientResponse bool                                                 `json:"promptRunnerRealRunActivationRehearsalGateDispatchesClientResponse"`
	EmitsPromptRunnerRealRunActivationRehearsalGateContent             bool                                                 `json:"emitsPromptRunnerRealRunActivationRehearsalGateContent"`
	CallsModelRunner                                                   bool                                                 `json:"callsModelRunner"`
	CallsToolRunner                                                    bool                                                 `json:"callsToolRunner"`
	StartsModelRunner                                                  bool                                                 `json:"startsModelRunner"`
	StartsToolRunner                                                   bool                                                 `json:"startsToolRunner"`
	ModelExecutionStartEnabled                                         bool                                                 `json:"modelExecutionStartEnabled"`
	ToolExecutionStartEnabled                                          bool                                                 `json:"toolExecutionStartEnabled"`
	Redacted                                                           bool                                                 `json:"redacted"`
	ExecutesPrompt                                                     bool                                                 `json:"executesPrompt"`
	ExecutesTools                                                      bool                                                 `json:"executesTools"`
	WritesFiles                                                        bool                                                 `json:"writesFiles"`
	StoresPromptContent                                                bool                                                 `json:"storesPromptContent"`
	StoresMessageBody                                                  bool                                                 `json:"storesMessageBody"`
	StoresEventData                                                    bool                                                 `json:"storesEventData"`
	StoresAuditInput                                                   bool                                                 `json:"storesAuditInput"`
	StoresRunnerInput                                                  bool                                                 `json:"storesRunnerInput"`
	StoresModelInput                                                   bool                                                 `json:"storesModelInput"`
	StoresToolInput                                                    bool                                                 `json:"storesToolInput"`
	StoresExecutionHandoffPayload                                      bool                                                 `json:"storesExecutionHandoffPayload"`
	StoresExecutionBudget                                              bool                                                 `json:"storesExecutionBudget"`
	StoresRunnerEventPayload                                           bool                                                 `json:"storesRunnerEventPayload"`
	StoresModelRunnerEventPayload                                      bool                                                 `json:"storesModelRunnerEventPayload"`
	StoresToolRunnerEventPayload                                       bool                                                 `json:"storesToolRunnerEventPayload"`
	StoresStopReasonPayload                                            bool                                                 `json:"storesStopReasonPayload"`
	StoresFinalResponsePayload                                         bool                                                 `json:"storesFinalResponsePayload"`
	StoresRunnerExecutionPayload                                       bool                                                 `json:"storesRunnerExecutionPayload"`
	StoresPromptRunnerActivationPayload                                bool                                                 `json:"storesPromptRunnerActivationPayload"`
	StoresPromptRunnerActivationAuditPayload                           bool                                                 `json:"storesPromptRunnerActivationAuditPayload"`
	StoresPromptRunnerActivationKillSwitchBindingPayload               bool                                                 `json:"storesPromptRunnerActivationKillSwitchBindingPayload"`
	StoresPromptRunnerActivationReadinessMatrixPayload                 bool                                                 `json:"storesPromptRunnerActivationReadinessMatrixPayload"`
	StoresPromptRunnerActivationDryRunUnlockPolicyPayload              bool                                                 `json:"storesPromptRunnerActivationDryRunUnlockPolicyPayload"`
	StoresPromptRunnerActivationImplementationEntryPayload             bool                                                 `json:"storesPromptRunnerActivationImplementationEntryPayload"`
	StoresPromptRunnerNoOpActivationHarnessPayload                     bool                                                 `json:"storesPromptRunnerNoOpActivationHarnessPayload"`
	StoresPromptRunnerNoOpEventUpdateBridgePayload                     bool                                                 `json:"storesPromptRunnerNoOpEventUpdateBridgePayload"`
	StoresPromptRunnerNoOpResponseFlushBridgePayload                   bool                                                 `json:"storesPromptRunnerNoOpResponseFlushBridgePayload"`
	StoresPromptRunnerRealRunReadinessReviewPayload                    bool                                                 `json:"storesPromptRunnerRealRunReadinessReviewPayload"`
	StoresPromptRunnerRealRunActivationRehearsalGatePayload            bool                                                 `json:"storesPromptRunnerRealRunActivationRehearsalGatePayload"`
	StoresToolOutput                                                   bool                                                 `json:"storesToolOutput"`
	StoresRawInput                                                     bool                                                 `json:"storesRawInput"`
	StoresRawOutput                                                    bool                                                 `json:"storesRawOutput"`
	StoresUsageCost                                                    bool                                                 `json:"storesUsageCost"`
	StoresDiffContent                                                  bool                                                 `json:"storesDiffContent"`
	StoresFileContent                                                  bool                                                 `json:"storesFileContent"`
	StoresStdoutStderr                                                 bool                                                 `json:"storesStdoutStderr"`
}

type ACPPromptRunnerRealRunActivationRehearsalGate struct{}

func NewACPPromptRunnerRealRunActivationRehearsalGate() ACPPromptRunnerRealRunActivationRehearsalGate {
	return ACPPromptRunnerRealRunActivationRehearsalGate{}
}

func (g ACPPromptRunnerRealRunActivationRehearsalGate) Evaluate(request ACPPromptRunnerRealRunActivationRehearsalGateRequest) (ACPPromptRunnerRealRunActivationRehearsalGateReport, error) {
	parent, err := NewACPPromptRunnerRealRunReadinessReview().Evaluate(acpRequestAs[ACPPromptRunnerRealRunReadinessReviewRequest](request))
	if err != nil {
		return ACPPromptRunnerRealRunActivationRehearsalGateReport{}, err
	}
	parentInfo := acpParentInfoFromReport(parent, "PromptRunnerRealRunReadinessReview")
	extraStrings, extraInts := acpParentExtras("RealRunReadinessReviewReadiness", "RealRunReadinessReviewBlockedReasonCount", "RealRunReadinessReviewCheckCount", parentInfo)
	killSwitch := newACPActivationKillSwitchSnapshot(acpStringField(request, "KillSwitchConfigState"), acpStringField(request, "KillSwitchEnvVarName"))
	var report ACPPromptRunnerRealRunActivationRehearsalGateReport
	spec := acpGateReportSpec{
		mode:             "non_executing_prompt_runner_real_run_activation_rehearsal_gate",
		fieldPrefix:      "PromptRunnerRealRunActivationRehearsalGate",
		reasonPrefix:     "prompt_runner_real_run_activation_rehearsal_gate",
		phrase:           "prompt runner real-run activation rehearsal gate",
		blockedReadiness: "activation_rehearsal_blocked",
		readyReadiness:   "activation_rehearsal_ready",
		checkSliceField:  "RehearsalChecks",
		checkCount:       31,
		conditions: []acpGateCondition{
			acpCondition("real_run_readiness_review", "ready", "ready", "not_ready", parentInfo.ready, "prompt_runner_real_run_activation_rehearsal_gate_readiness_review_not_ready", "PromptRunnerRealRunActivationRehearsalGateReadinessReviewReady"),
			acpSwitchCondition(request, "activation_rehearsal_switch", "RealRunActivationRehearsalSwitchEnabled", "prompt_runner_real_run_activation_rehearsal_gate_switch_disabled"),
			acpKillSwitchCondition(killSwitch, "kill_switch_state", "prompt_runner_real_run_activation_rehearsal_gate_kill_switch_engaged", "PromptRunnerRealRunActivationRehearsalGateKillSwitchDisengaged"),
			acpReadyCondition(request, "rollback_plan", "RollbackPlanReady", "prompt_runner_real_run_activation_rehearsal_gate_rollback_plan_not_ready"),
			acpReadyCondition(request, "operator_confirmation", "OperatorConfirmationBoundaryReady", "prompt_runner_real_run_activation_rehearsal_gate_operator_confirmation_not_ready", "PromptRunnerRealRunActivationRehearsalGateOperatorConfirmation"),
			acpReadyCondition(request, "test_gate", "TestGateReady", "prompt_runner_real_run_activation_rehearsal_gate_test_gate_not_ready"),
			acpReadyCondition(request, "regression_gate", "RegressionGateReady", "prompt_runner_real_run_activation_rehearsal_gate_regression_gate_not_ready"),
		},
		dangers: []acpGateDanger{
			acpDanger(request, "ModelRunnerStartEnabled", "prompt_runner_real_run_activation_rehearsal_gate"),
			acpDanger(request, "ToolRunnerStartEnabled", "prompt_runner_real_run_activation_rehearsal_gate"),
			acpPayloadStorageDanger("RealRunActivationRehearsalPayloadStorageEnabled", "prompt_runner_real_run_activation_rehearsal_gate"),
		},
		extraStrings: extraStrings,
		extraInts:    extraInts,
	}
	if err := buildACPNonExecutingGateReport(&report, request, spec); err != nil {
		return ACPPromptRunnerRealRunActivationRehearsalGateReport{}, err
	}
	return report, nil
}

func (s *Server) NewPromptRunnerRealRunActivationRehearsalGateReport(request ACPPromptRunnerRealRunActivationRehearsalGateRequest) (ACPPromptRunnerRealRunActivationRehearsalGateReport, error) {
	sessionID := strings.TrimSpace(request.SessionID)
	if sessionID != "" && !s.hasSession(sessionID) {
		return ACPPromptRunnerRealRunActivationRehearsalGateReport{}, errors.New("sessionId is unknown")
	}
	if sessionID != "" && strings.TrimSpace(request.AdapterRunID) != "" {
		s.mu.Lock()
		run, ok := s.activeRuns[sessionID]
		s.mu.Unlock()
		if !ok || run.ID != sanitizeUpdateIdentifier(request.AdapterRunID) {
			return ACPPromptRunnerRealRunActivationRehearsalGateReport{}, errors.New("adapterRunId does not match active prompt run")
		}
	}
	return NewACPPromptRunnerRealRunActivationRehearsalGate().Evaluate(request)
}
