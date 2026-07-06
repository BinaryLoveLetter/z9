package acp

import (
	"errors"
	"strings"
)

type ACPPromptRunnerRealRunReadinessReviewRequest struct {
	SessionID                                   string
	AdapterRunID                                string
	Source                                      string
	StopReason                                  string
	KillSwitchConfigState                       string
	KillSwitchEnvVarName                        string
	ActivationSwitchEnabled                     bool
	ModelRunnerSwitchEnabled                    bool
	ToolRunnerSwitchEnabled                     bool
	DryRunUnlockSwitchEnabled                   bool
	RollbackSwitchEnabled                       bool
	ImplementationSwitchEnabled                 bool
	RollbackPlanReady                           bool
	LocalOnlyBoundaryReady                      bool
	OperatorConfirmationBoundaryReady           bool
	TestGateReady                               bool
	NoOpHarnessSwitchEnabled                    bool
	NoOpAdapterWiringReady                      bool
	NoOpRollbackBindingReady                    bool
	NoOpAuditBindingReady                       bool
	NoOpUpdateBindingReady                      bool
	NoOpCancelBindingReady                      bool
	NoOpPermissionBoundaryReady                 bool
	NoOpResultEnvelopeReady                     bool
	NoOpCompletionPolicyReady                   bool
	NoOpEventBridgeSwitchEnabled                bool
	NoOpEventSequenceReady                      bool
	NoOpUpdateEnvelopeReady                     bool
	NoOpCompletionEnvelopeReady                 bool
	NoOpCancelEnvelopeReady                     bool
	NoOpUpdateRedactionReady                    bool
	NoOpCompletionStopReasonReady               bool
	NoOpCancelStopReasonReady                   bool
	NoOpResponseFlushSwitchEnabled              bool
	PendingResponseFlushReady                   bool
	CompletionFlushReady                        bool
	CancelledFlushReady                         bool
	ResponseFlushRedactionReady                 bool
	ResponseFlushStopReasonReady                bool
	ResponseFlushMetaEnvelopeReady              bool
	RealRunReadinessReviewSwitchEnabled         bool
	RegressionGateReady                         bool
	PendingResponseFlushEnabled                 bool
	PromptResponseCompletionEnabled             bool
	ClientResponseDispatchEnabled               bool
	ModelRunnerStartEnabled                     bool
	ToolRunnerStartEnabled                      bool
	RunnerControlHandoffEnabled                 bool
	RunnerProcessStartEnabled                   bool
	RunnerEventConsumptionEnabled               bool
	RunnerCompletionConsumptionEnabled          bool
	RunnerResultConsumptionEnabled              bool
	ClientUpdateDispatchEnabled                 bool
	ExternalPermissionDispatchEnabled           bool
	RemoteEndpointPublicationEnabled            bool
	PromptPayloadStorageEnabled                 bool
	RunnerInputStorageEnabled                   bool
	RunnerOutputStorageEnabled                  bool
	ActivationPayloadStorageEnabled             bool
	NoOpHarnessPayloadStorageEnabled            bool
	RunnerEventPayloadStorageEnabled            bool
	UpdateEnvelopePayloadStorageEnabled         bool
	CompletionEnvelopePayloadStorageEnabled     bool
	CancelEnvelopePayloadStorageEnabled         bool
	NoOpBridgePayloadStorageEnabled             bool
	FinalResponsePayloadStorageEnabled          bool
	NoOpResponseFlushPayloadStorageEnabled      bool
	RealRunReadinessReviewPayloadStorageEnabled bool
	MaxTurnRequests                             int
	ToolCallBudget                              int
	EventCount                                  int
	PendingUpdateCount                          int
	PendingPermissionRequestCount               int
}

type ACPPromptRunnerRealRunReadinessReviewCheck struct {
	Condition     string `json:"condition"`
	RequiredState string `json:"requiredState"`
	ActualState   string `json:"actualState"`
	Ready         bool   `json:"ready"`
	BlocksReview  bool   `json:"blocksReview"`
	BlockedReason string `json:"blockedReason,omitempty"`
}

type ACPPromptRunnerRealRunReadinessReviewReport struct {
	Mode                                                           string                                       `json:"mode"`
	SessionID                                                      string                                       `json:"sessionId,omitempty"`
	AdapterRunID                                                   string                                       `json:"adapterRunId,omitempty"`
	Source                                                         string                                       `json:"source"`
	StopReason                                                     string                                       `json:"stopReason"`
	Readiness                                                      string                                       `json:"readiness"`
	Ready                                                          bool                                         `json:"ready"`
	SafeSummary                                                    string                                       `json:"safeSummary"`
	BlockedReasons                                                 []string                                     `json:"blockedReasons"`
	ReviewChecks                                                   []ACPPromptRunnerRealRunReadinessReviewCheck `json:"reviewChecks"`
	NoOpResponseFlushBridgeReadiness                               string                                       `json:"noOpResponseFlushBridgeReadiness"`
	NoOpResponseFlushBridgeBlockedReasonCount                      int                                          `json:"noOpResponseFlushBridgeBlockedReasonCount"`
	NoOpResponseFlushBridgeCheckCount                              int                                          `json:"noOpResponseFlushBridgeCheckCount"`
	KillSwitchState                                                string                                       `json:"killSwitchState"`
	KillSwitchEngaged                                              bool                                         `json:"killSwitchEngaged"`
	RealRunReadinessReviewSwitchEnabled                            bool                                         `json:"realRunReadinessReviewSwitchEnabled"`
	ActivationSwitchEnabled                                        bool                                         `json:"activationSwitchEnabled"`
	ImplementationSwitchEnabled                                    bool                                         `json:"implementationSwitchEnabled"`
	RollbackSwitchEnabled                                          bool                                         `json:"rollbackSwitchEnabled"`
	RollbackPlanReady                                              bool                                         `json:"rollbackPlanReady"`
	LocalOnlyBoundaryReady                                         bool                                         `json:"localOnlyBoundaryReady"`
	OperatorConfirmationBoundaryReady                              bool                                         `json:"operatorConfirmationBoundaryReady"`
	TestGateReady                                                  bool                                         `json:"testGateReady"`
	RegressionGateReady                                            bool                                         `json:"regressionGateReady"`
	RemoteEndpointClosed                                           bool                                         `json:"remoteEndpointClosed"`
	MaxTurnRequests                                                int                                          `json:"maxTurnRequests"`
	ToolCallBudget                                                 int                                          `json:"toolCallBudget"`
	EventCount                                                     int                                          `json:"eventCount"`
	PendingUpdateCount                                             int                                          `json:"pendingUpdateCount"`
	PendingPermissionRequestCount                                  int                                          `json:"pendingPermissionRequestCount"`
	PromptRunnerRealRunReadinessReviewReady                        bool                                         `json:"promptRunnerRealRunReadinessReviewReady"`
	PromptRunnerRealRunReadinessReviewSkeleton                     bool                                         `json:"promptRunnerRealRunReadinessReviewSkeleton"`
	PromptRunnerRealRunReadinessReviewAllowed                      bool                                         `json:"promptRunnerRealRunReadinessReviewAllowed"`
	PromptRunnerRealRunReadinessReviewMethodCallable               bool                                         `json:"promptRunnerRealRunReadinessReviewMethodCallable"`
	PromptRunnerRealRunReadinessReviewEvaluatesResponseFlushBridge bool                                         `json:"promptRunnerRealRunReadinessReviewEvaluatesResponseFlushBridge"`
	PromptRunnerRealRunReadinessReviewResponseFlushBridgeReady     bool                                         `json:"promptRunnerRealRunReadinessReviewResponseFlushBridgeReady"`
	PromptRunnerRealRunReadinessReviewSwitchEnabled                bool                                         `json:"promptRunnerRealRunReadinessReviewSwitchEnabled"`
	PromptRunnerRealRunReadinessReviewKillSwitchDisengaged         bool                                         `json:"promptRunnerRealRunReadinessReviewKillSwitchDisengaged"`
	PromptRunnerRealRunReadinessReviewActivationSwitchEnabled      bool                                         `json:"promptRunnerRealRunReadinessReviewActivationSwitchEnabled"`
	PromptRunnerRealRunReadinessReviewImplementationSwitchEnabled  bool                                         `json:"promptRunnerRealRunReadinessReviewImplementationSwitchEnabled"`
	PromptRunnerRealRunReadinessReviewRollbackSwitchEnabled        bool                                         `json:"promptRunnerRealRunReadinessReviewRollbackSwitchEnabled"`
	PromptRunnerRealRunReadinessReviewRollbackPlanReady            bool                                         `json:"promptRunnerRealRunReadinessReviewRollbackPlanReady"`
	PromptRunnerRealRunReadinessReviewLocalOnlyBoundaryReady       bool                                         `json:"promptRunnerRealRunReadinessReviewLocalOnlyBoundaryReady"`
	PromptRunnerRealRunReadinessReviewOperatorConfirmation         bool                                         `json:"promptRunnerRealRunReadinessReviewOperatorConfirmation"`
	PromptRunnerRealRunReadinessReviewTestGateReady                bool                                         `json:"promptRunnerRealRunReadinessReviewTestGateReady"`
	PromptRunnerRealRunReadinessReviewRegressionGateReady          bool                                         `json:"promptRunnerRealRunReadinessReviewRegressionGateReady"`
	PromptRunnerRealRunReadinessReviewRemoteEndpointClosed         bool                                         `json:"promptRunnerRealRunReadinessReviewRemoteEndpointClosed"`
	PromptRunnerRealRunReadinessReviewNoStorePolicyReady           bool                                         `json:"promptRunnerRealRunReadinessReviewNoStorePolicyReady"`
	PromptRunnerRealRunReadinessReviewBlockedReasonCount           int                                          `json:"promptRunnerRealRunReadinessReviewBlockedReasonCount"`
	PromptRunnerRealRunReadinessReviewCheckCount                   int                                          `json:"promptRunnerRealRunReadinessReviewCheckCount"`
	PromptRunnerRealRunReadinessReviewSummaryCount                 int                                          `json:"promptRunnerRealRunReadinessReviewSummaryCount"`
	PromptRunnerRealRunReadinessReviewStartsRunner                 bool                                         `json:"promptRunnerRealRunReadinessReviewStartsRunner"`
	PromptRunnerRealRunReadinessReviewPassesControl                bool                                         `json:"promptRunnerRealRunReadinessReviewPassesControl"`
	PromptRunnerRealRunReadinessReviewCallsModelRunner             bool                                         `json:"promptRunnerRealRunReadinessReviewCallsModelRunner"`
	PromptRunnerRealRunReadinessReviewCallsToolRunner              bool                                         `json:"promptRunnerRealRunReadinessReviewCallsToolRunner"`
	PromptRunnerRealRunReadinessReviewStartsModelRunner            bool                                         `json:"promptRunnerRealRunReadinessReviewStartsModelRunner"`
	PromptRunnerRealRunReadinessReviewStartsToolRunner             bool                                         `json:"promptRunnerRealRunReadinessReviewStartsToolRunner"`
	PromptRunnerRealRunReadinessReviewFlushesPendingResponse       bool                                         `json:"promptRunnerRealRunReadinessReviewFlushesPendingResponse"`
	PromptRunnerRealRunReadinessReviewCompletesPrompt              bool                                         `json:"promptRunnerRealRunReadinessReviewCompletesPrompt"`
	PromptRunnerRealRunReadinessReviewDispatchesClientResponse     bool                                         `json:"promptRunnerRealRunReadinessReviewDispatchesClientResponse"`
	EmitsPromptRunnerRealRunReadinessReviewContent                 bool                                         `json:"emitsPromptRunnerRealRunReadinessReviewContent"`
	CallsModelRunner                                               bool                                         `json:"callsModelRunner"`
	CallsToolRunner                                                bool                                         `json:"callsToolRunner"`
	StartsModelRunner                                              bool                                         `json:"startsModelRunner"`
	StartsToolRunner                                               bool                                         `json:"startsToolRunner"`
	ModelExecutionStartEnabled                                     bool                                         `json:"modelExecutionStartEnabled"`
	ToolExecutionStartEnabled                                      bool                                         `json:"toolExecutionStartEnabled"`
	Redacted                                                       bool                                         `json:"redacted"`
	ExecutesPrompt                                                 bool                                         `json:"executesPrompt"`
	ExecutesTools                                                  bool                                         `json:"executesTools"`
	WritesFiles                                                    bool                                         `json:"writesFiles"`
	StoresPromptContent                                            bool                                         `json:"storesPromptContent"`
	StoresMessageBody                                              bool                                         `json:"storesMessageBody"`
	StoresEventData                                                bool                                         `json:"storesEventData"`
	StoresAuditInput                                               bool                                         `json:"storesAuditInput"`
	StoresRunnerInput                                              bool                                         `json:"storesRunnerInput"`
	StoresModelInput                                               bool                                         `json:"storesModelInput"`
	StoresToolInput                                                bool                                         `json:"storesToolInput"`
	StoresExecutionHandoffPayload                                  bool                                         `json:"storesExecutionHandoffPayload"`
	StoresExecutionBudget                                          bool                                         `json:"storesExecutionBudget"`
	StoresRunnerEventPayload                                       bool                                         `json:"storesRunnerEventPayload"`
	StoresModelRunnerEventPayload                                  bool                                         `json:"storesModelRunnerEventPayload"`
	StoresToolRunnerEventPayload                                   bool                                         `json:"storesToolRunnerEventPayload"`
	StoresStopReasonPayload                                        bool                                         `json:"storesStopReasonPayload"`
	StoresFinalResponsePayload                                     bool                                         `json:"storesFinalResponsePayload"`
	StoresRunnerExecutionPayload                                   bool                                         `json:"storesRunnerExecutionPayload"`
	StoresPromptRunnerActivationPayload                            bool                                         `json:"storesPromptRunnerActivationPayload"`
	StoresPromptRunnerActivationAuditPayload                       bool                                         `json:"storesPromptRunnerActivationAuditPayload"`
	StoresPromptRunnerActivationKillSwitchBindingPayload           bool                                         `json:"storesPromptRunnerActivationKillSwitchBindingPayload"`
	StoresPromptRunnerActivationReadinessMatrixPayload             bool                                         `json:"storesPromptRunnerActivationReadinessMatrixPayload"`
	StoresPromptRunnerActivationDryRunUnlockPolicyPayload          bool                                         `json:"storesPromptRunnerActivationDryRunUnlockPolicyPayload"`
	StoresPromptRunnerActivationImplementationEntryPayload         bool                                         `json:"storesPromptRunnerActivationImplementationEntryPayload"`
	StoresPromptRunnerNoOpActivationHarnessPayload                 bool                                         `json:"storesPromptRunnerNoOpActivationHarnessPayload"`
	StoresPromptRunnerNoOpEventUpdateBridgePayload                 bool                                         `json:"storesPromptRunnerNoOpEventUpdateBridgePayload"`
	StoresPromptRunnerNoOpResponseFlushBridgePayload               bool                                         `json:"storesPromptRunnerNoOpResponseFlushBridgePayload"`
	StoresPromptRunnerRealRunReadinessReviewPayload                bool                                         `json:"storesPromptRunnerRealRunReadinessReviewPayload"`
	StoresToolOutput                                               bool                                         `json:"storesToolOutput"`
	StoresRawInput                                                 bool                                         `json:"storesRawInput"`
	StoresRawOutput                                                bool                                         `json:"storesRawOutput"`
	StoresUsageCost                                                bool                                         `json:"storesUsageCost"`
	StoresDiffContent                                              bool                                         `json:"storesDiffContent"`
	StoresFileContent                                              bool                                         `json:"storesFileContent"`
	StoresStdoutStderr                                             bool                                         `json:"storesStdoutStderr"`
}

type ACPPromptRunnerRealRunReadinessReview struct{}

func NewACPPromptRunnerRealRunReadinessReview() ACPPromptRunnerRealRunReadinessReview {
	return ACPPromptRunnerRealRunReadinessReview{}
}

func (g ACPPromptRunnerRealRunReadinessReview) Evaluate(request ACPPromptRunnerRealRunReadinessReviewRequest) (ACPPromptRunnerRealRunReadinessReviewReport, error) {
	parent, err := NewACPPromptRunnerNoOpResponseFlushBridge().Evaluate(acpRequestAs[ACPPromptRunnerNoOpResponseFlushBridgeRequest](request))
	if err != nil {
		return ACPPromptRunnerRealRunReadinessReviewReport{}, err
	}
	parentInfo := acpParentInfoFromReport(parent, "PromptRunnerNoOpResponseFlushBridge")
	extraStrings, extraInts := acpParentExtras("NoOpResponseFlushBridgeReadiness", "NoOpResponseFlushBridgeBlockedReasonCount", "NoOpResponseFlushBridgeCheckCount", parentInfo)
	killSwitch := newACPActivationKillSwitchSnapshot(request.KillSwitchConfigState, request.KillSwitchEnvVarName)
	var report ACPPromptRunnerRealRunReadinessReviewReport
	spec := acpGateReportSpec{
		mode:             "non_executing_prompt_runner_real_run_readiness_review",
		fieldPrefix:      "PromptRunnerRealRunReadinessReview",
		reasonPrefix:     "prompt_runner_real_run_readiness_review",
		phrase:           "prompt runner real-run readiness review",
		blockedReadiness: "real_run_readiness_review_blocked",
		readyReadiness:   "real_run_readiness_review_ready",
		checkSliceField:  "ReviewChecks",
		checkCount:       34,
		conditions: []acpGateCondition{
			acpCondition("no_op_response_flush_bridge", "ready", "ready", "not_ready", parentInfo.ready, "prompt_runner_real_run_readiness_review_response_flush_bridge_not_ready", "PromptRunnerRealRunReadinessReviewResponseFlushBridgeReady"),
			acpSwitchCondition(request, "real_run_readiness_review_switch", "RealRunReadinessReviewSwitchEnabled", "prompt_runner_real_run_readiness_review_switch_disabled"),
			acpKillSwitchCondition(killSwitch, "kill_switch_state", "prompt_runner_real_run_readiness_review_kill_switch_engaged", "PromptRunnerRealRunReadinessReviewKillSwitchDisengaged"),
			acpSwitchCondition(request, "activation_switch", "ActivationSwitchEnabled", "prompt_runner_real_run_readiness_review_activation_switch_disabled"),
			acpSwitchCondition(request, "implementation_switch", "ImplementationSwitchEnabled", "prompt_runner_real_run_readiness_review_implementation_switch_disabled"),
			acpSwitchCondition(request, "rollback_switch", "RollbackSwitchEnabled", "prompt_runner_real_run_readiness_review_rollback_switch_disabled"),
			acpReadyCondition(request, "rollback_plan", "RollbackPlanReady", "prompt_runner_real_run_readiness_review_rollback_plan_not_ready"),
			acpReadyCondition(request, "local_only_boundary", "LocalOnlyBoundaryReady", "prompt_runner_real_run_readiness_review_local_only_boundary_not_ready"),
			acpReadyCondition(request, "operator_confirmation", "OperatorConfirmationBoundaryReady", "prompt_runner_real_run_readiness_review_operator_confirmation_not_ready", "PromptRunnerRealRunReadinessReviewOperatorConfirmation"),
			acpReadyCondition(request, "test_gate", "TestGateReady", "prompt_runner_real_run_readiness_review_test_gate_not_ready"),
			acpReadyCondition(request, "regression_gate", "RegressionGateReady", "prompt_runner_real_run_readiness_review_regression_gate_not_ready"),
		},
		dangers: []acpGateDanger{
			acpDanger(request, "ModelRunnerStartEnabled", "prompt_runner_real_run_readiness_review"),
			acpDanger(request, "ToolRunnerStartEnabled", "prompt_runner_real_run_readiness_review"),
			acpPayloadStorageDanger("RealRunReadinessReviewPayloadStorageEnabled", "prompt_runner_real_run_readiness_review"),
		},
		extraStrings: extraStrings,
		extraInts:    extraInts,
	}
	if err := buildACPNonExecutingGateReport(&report, request, spec); err != nil {
		return ACPPromptRunnerRealRunReadinessReviewReport{}, err
	}
	return report, nil
}

func (s *Server) NewPromptRunnerRealRunReadinessReviewReport(request ACPPromptRunnerRealRunReadinessReviewRequest) (ACPPromptRunnerRealRunReadinessReviewReport, error) {
	sessionID := strings.TrimSpace(request.SessionID)
	if sessionID != "" && !s.hasSession(sessionID) {
		return ACPPromptRunnerRealRunReadinessReviewReport{}, errors.New("sessionId is unknown")
	}
	if sessionID != "" && strings.TrimSpace(request.AdapterRunID) != "" {
		s.mu.Lock()
		run, ok := s.activeRuns[sessionID]
		s.mu.Unlock()
		if !ok || run.ID != sanitizeUpdateIdentifier(request.AdapterRunID) {
			return ACPPromptRunnerRealRunReadinessReviewReport{}, errors.New("adapterRunId does not match active prompt run")
		}
	}
	return NewACPPromptRunnerRealRunReadinessReview().Evaluate(request)
}
