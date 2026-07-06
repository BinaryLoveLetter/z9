package acp

import (
	"errors"
	"strings"
)

type ACPPromptRunnerNoOpResponseFlushBridgeRequest struct {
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
	NoOpResponseFlushSwitchEnabled          bool
	PendingResponseFlushReady               bool
	CompletionFlushReady                    bool
	CancelledFlushReady                     bool
	ResponseFlushRedactionReady             bool
	ResponseFlushStopReasonReady            bool
	ResponseFlushMetaEnvelopeReady          bool
	PendingResponseFlushEnabled             bool
	PromptResponseCompletionEnabled         bool
	ClientResponseDispatchEnabled           bool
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
	FinalResponsePayloadStorageEnabled      bool
	NoOpResponseFlushPayloadStorageEnabled  bool
	MaxTurnRequests                         int
	ToolCallBudget                          int
	EventCount                              int
	PendingUpdateCount                      int
	PendingPermissionRequestCount           int
}

type ACPPromptRunnerNoOpResponseFlushBridgeCheck struct {
	Condition     string `json:"condition"`
	RequiredState string `json:"requiredState"`
	ActualState   string `json:"actualState"`
	Ready         bool   `json:"ready"`
	BlocksFlush   bool   `json:"blocksFlush"`
	BlockedReason string `json:"blockedReason,omitempty"`
}

type ACPPromptRunnerNoOpResponseFlushBridgeReport struct {
	Mode                                                        string                                        `json:"mode"`
	SessionID                                                   string                                        `json:"sessionId,omitempty"`
	AdapterRunID                                                string                                        `json:"adapterRunId,omitempty"`
	Source                                                      string                                        `json:"source"`
	StopReason                                                  string                                        `json:"stopReason"`
	Readiness                                                   string                                        `json:"readiness"`
	Ready                                                       bool                                          `json:"ready"`
	SafeSummary                                                 string                                        `json:"safeSummary"`
	BlockedReasons                                              []string                                      `json:"blockedReasons"`
	FlushChecks                                                 []ACPPromptRunnerNoOpResponseFlushBridgeCheck `json:"flushChecks"`
	NoOpEventUpdateBridgeReadiness                              string                                        `json:"noOpEventUpdateBridgeReadiness"`
	NoOpEventUpdateBridgeBlockedReasonCount                     int                                           `json:"noOpEventUpdateBridgeBlockedReasonCount"`
	NoOpEventUpdateBridgeCheckCount                             int                                           `json:"noOpEventUpdateBridgeCheckCount"`
	NoOpResponseFlushSwitchEnabled                              bool                                          `json:"noOpResponseFlushSwitchEnabled"`
	PendingResponseFlushReady                                   bool                                          `json:"pendingResponseFlushReady"`
	CompletionFlushReady                                        bool                                          `json:"completionFlushReady"`
	CancelledFlushReady                                         bool                                          `json:"cancelledFlushReady"`
	ResponseFlushRedactionReady                                 bool                                          `json:"responseFlushRedactionReady"`
	ResponseFlushStopReasonReady                                bool                                          `json:"responseFlushStopReasonReady"`
	ResponseFlushMetaEnvelopeReady                              bool                                          `json:"responseFlushMetaEnvelopeReady"`
	MaxTurnRequests                                             int                                           `json:"maxTurnRequests"`
	ToolCallBudget                                              int                                           `json:"toolCallBudget"`
	EventCount                                                  int                                           `json:"eventCount"`
	PendingUpdateCount                                          int                                           `json:"pendingUpdateCount"`
	PendingPermissionRequestCount                               int                                           `json:"pendingPermissionRequestCount"`
	PromptRunnerNoOpResponseFlushBridgeReady                    bool                                          `json:"promptRunnerNoOpResponseFlushBridgeReady"`
	PromptRunnerNoOpResponseFlushBridgeSkeleton                 bool                                          `json:"promptRunnerNoOpResponseFlushBridgeSkeleton"`
	PromptRunnerNoOpResponseFlushBridgeAllowed                  bool                                          `json:"promptRunnerNoOpResponseFlushBridgeAllowed"`
	PromptRunnerNoOpResponseFlushBridgeMethodCallable           bool                                          `json:"promptRunnerNoOpResponseFlushBridgeMethodCallable"`
	PromptRunnerNoOpResponseFlushBridgeEvaluatesEventBridge     bool                                          `json:"promptRunnerNoOpResponseFlushBridgeEvaluatesEventBridge"`
	PromptRunnerNoOpResponseFlushBridgeEventBridgeReady         bool                                          `json:"promptRunnerNoOpResponseFlushBridgeEventBridgeReady"`
	PromptRunnerNoOpResponseFlushBridgeSwitchEnabled            bool                                          `json:"promptRunnerNoOpResponseFlushBridgeSwitchEnabled"`
	PromptRunnerNoOpResponseFlushBridgePendingFlushReady        bool                                          `json:"promptRunnerNoOpResponseFlushBridgePendingFlushReady"`
	PromptRunnerNoOpResponseFlushBridgeCompletionFlushReady     bool                                          `json:"promptRunnerNoOpResponseFlushBridgeCompletionFlushReady"`
	PromptRunnerNoOpResponseFlushBridgeCancelledFlushReady      bool                                          `json:"promptRunnerNoOpResponseFlushBridgeCancelledFlushReady"`
	PromptRunnerNoOpResponseFlushBridgeRedactionReady           bool                                          `json:"promptRunnerNoOpResponseFlushBridgeRedactionReady"`
	PromptRunnerNoOpResponseFlushBridgeStopReasonReady          bool                                          `json:"promptRunnerNoOpResponseFlushBridgeStopReasonReady"`
	PromptRunnerNoOpResponseFlushBridgeMetaEnvelopeReady        bool                                          `json:"promptRunnerNoOpResponseFlushBridgeMetaEnvelopeReady"`
	PromptRunnerNoOpResponseFlushBridgeNoStorePolicyReady       bool                                          `json:"promptRunnerNoOpResponseFlushBridgeNoStorePolicyReady"`
	PromptRunnerNoOpResponseFlushBridgeBlockedReasonCount       int                                           `json:"promptRunnerNoOpResponseFlushBridgeBlockedReasonCount"`
	PromptRunnerNoOpResponseFlushBridgeCheckCount               int                                           `json:"promptRunnerNoOpResponseFlushBridgeCheckCount"`
	PromptRunnerNoOpResponseFlushBridgeSummaryCount             int                                           `json:"promptRunnerNoOpResponseFlushBridgeSummaryCount"`
	PromptRunnerNoOpResponseFlushBridgeFlushesPendingResponse   bool                                          `json:"promptRunnerNoOpResponseFlushBridgeFlushesPendingResponse"`
	PromptRunnerNoOpResponseFlushBridgeCompletesPrompt          bool                                          `json:"promptRunnerNoOpResponseFlushBridgeCompletesPrompt"`
	PromptRunnerNoOpResponseFlushBridgeDispatchesClientResponse bool                                          `json:"promptRunnerNoOpResponseFlushBridgeDispatchesClientResponse"`
	PromptRunnerNoOpResponseFlushBridgeStartsRunner             bool                                          `json:"promptRunnerNoOpResponseFlushBridgeStartsRunner"`
	PromptRunnerNoOpResponseFlushBridgePassesControl            bool                                          `json:"promptRunnerNoOpResponseFlushBridgePassesControl"`
	PromptRunnerNoOpResponseFlushBridgeCallsModelRunner         bool                                          `json:"promptRunnerNoOpResponseFlushBridgeCallsModelRunner"`
	PromptRunnerNoOpResponseFlushBridgeCallsToolRunner          bool                                          `json:"promptRunnerNoOpResponseFlushBridgeCallsToolRunner"`
	PromptRunnerNoOpResponseFlushBridgeStartsModelRunner        bool                                          `json:"promptRunnerNoOpResponseFlushBridgeStartsModelRunner"`
	PromptRunnerNoOpResponseFlushBridgeStartsToolRunner         bool                                          `json:"promptRunnerNoOpResponseFlushBridgeStartsToolRunner"`
	EmitsPromptRunnerNoOpResponseFlushBridgeContent             bool                                          `json:"emitsPromptRunnerNoOpResponseFlushBridgeContent"`
	CallsModelRunner                                            bool                                          `json:"callsModelRunner"`
	CallsToolRunner                                             bool                                          `json:"callsToolRunner"`
	StartsModelRunner                                           bool                                          `json:"startsModelRunner"`
	StartsToolRunner                                            bool                                          `json:"startsToolRunner"`
	ModelExecutionStartEnabled                                  bool                                          `json:"modelExecutionStartEnabled"`
	ToolExecutionStartEnabled                                   bool                                          `json:"toolExecutionStartEnabled"`
	Redacted                                                    bool                                          `json:"redacted"`
	ExecutesPrompt                                              bool                                          `json:"executesPrompt"`
	ExecutesTools                                               bool                                          `json:"executesTools"`
	WritesFiles                                                 bool                                          `json:"writesFiles"`
	StoresPromptContent                                         bool                                          `json:"storesPromptContent"`
	StoresMessageBody                                           bool                                          `json:"storesMessageBody"`
	StoresEventData                                             bool                                          `json:"storesEventData"`
	StoresAuditInput                                            bool                                          `json:"storesAuditInput"`
	StoresRunnerInput                                           bool                                          `json:"storesRunnerInput"`
	StoresModelInput                                            bool                                          `json:"storesModelInput"`
	StoresToolInput                                             bool                                          `json:"storesToolInput"`
	StoresExecutionHandoffPayload                               bool                                          `json:"storesExecutionHandoffPayload"`
	StoresExecutionBudget                                       bool                                          `json:"storesExecutionBudget"`
	StoresRunnerEventPayload                                    bool                                          `json:"storesRunnerEventPayload"`
	StoresModelRunnerEventPayload                               bool                                          `json:"storesModelRunnerEventPayload"`
	StoresToolRunnerEventPayload                                bool                                          `json:"storesToolRunnerEventPayload"`
	StoresStopReasonPayload                                     bool                                          `json:"storesStopReasonPayload"`
	StoresFinalResponsePayload                                  bool                                          `json:"storesFinalResponsePayload"`
	StoresRunnerExecutionPayload                                bool                                          `json:"storesRunnerExecutionPayload"`
	StoresPromptRunnerActivationPayload                         bool                                          `json:"storesPromptRunnerActivationPayload"`
	StoresPromptRunnerActivationAuditPayload                    bool                                          `json:"storesPromptRunnerActivationAuditPayload"`
	StoresPromptRunnerActivationKillSwitchBindingPayload        bool                                          `json:"storesPromptRunnerActivationKillSwitchBindingPayload"`
	StoresPromptRunnerActivationReadinessMatrixPayload          bool                                          `json:"storesPromptRunnerActivationReadinessMatrixPayload"`
	StoresPromptRunnerActivationDryRunUnlockPolicyPayload       bool                                          `json:"storesPromptRunnerActivationDryRunUnlockPolicyPayload"`
	StoresPromptRunnerActivationImplementationEntryPayload      bool                                          `json:"storesPromptRunnerActivationImplementationEntryPayload"`
	StoresPromptRunnerNoOpActivationHarnessPayload              bool                                          `json:"storesPromptRunnerNoOpActivationHarnessPayload"`
	StoresPromptRunnerNoOpEventUpdateBridgePayload              bool                                          `json:"storesPromptRunnerNoOpEventUpdateBridgePayload"`
	StoresPromptRunnerNoOpResponseFlushBridgePayload            bool                                          `json:"storesPromptRunnerNoOpResponseFlushBridgePayload"`
	StoresToolOutput                                            bool                                          `json:"storesToolOutput"`
	StoresRawInput                                              bool                                          `json:"storesRawInput"`
	StoresRawOutput                                             bool                                          `json:"storesRawOutput"`
	StoresUsageCost                                             bool                                          `json:"storesUsageCost"`
	StoresDiffContent                                           bool                                          `json:"storesDiffContent"`
	StoresFileContent                                           bool                                          `json:"storesFileContent"`
	StoresStdoutStderr                                          bool                                          `json:"storesStdoutStderr"`
}

type ACPPromptRunnerNoOpResponseFlushBridge struct{}

func NewACPPromptRunnerNoOpResponseFlushBridge() ACPPromptRunnerNoOpResponseFlushBridge {
	return ACPPromptRunnerNoOpResponseFlushBridge{}
}

func (g ACPPromptRunnerNoOpResponseFlushBridge) Evaluate(request ACPPromptRunnerNoOpResponseFlushBridgeRequest) (ACPPromptRunnerNoOpResponseFlushBridgeReport, error) {
	parent, err := NewACPPromptRunnerNoOpEventUpdateBridge().Evaluate(acpRequestAs[ACPPromptRunnerNoOpEventUpdateBridgeRequest](request))
	if err != nil {
		return ACPPromptRunnerNoOpResponseFlushBridgeReport{}, err
	}
	parentInfo := acpParentInfoFromReport(parent, "PromptRunnerNoOpEventUpdateBridge")
	extraStrings, extraInts := acpParentExtras("NoOpEventUpdateBridgeReadiness", "NoOpEventUpdateBridgeBlockedReasonCount", "NoOpEventUpdateBridgeCheckCount", parentInfo)
	var report ACPPromptRunnerNoOpResponseFlushBridgeReport
	spec := acpGateReportSpec{
		mode:             "non_executing_prompt_runner_noop_response_flush_bridge",
		fieldPrefix:      "PromptRunnerNoOpResponseFlushBridge",
		reasonPrefix:     "prompt_runner_noop_response_flush_bridge",
		phrase:           "prompt runner no-op response flush bridge",
		blockedReadiness: "noop_response_flush_bridge_blocked",
		readyReadiness:   "noop_response_flush_bridge_ready",
		checkSliceField:  "FlushChecks",
		checkCount:       30,
		conditions: []acpGateCondition{
			acpCondition("no_op_event_update_bridge", "ready", "ready", "not_ready", parentInfo.ready, "prompt_runner_noop_response_flush_bridge_event_update_bridge_not_ready", "PromptRunnerNoOpResponseFlushBridgeEventBridgeReady"),
			acpSwitchCondition(request, "no_op_response_flush_switch", "NoOpResponseFlushSwitchEnabled", "prompt_runner_noop_response_flush_bridge_switch_disabled"),
			acpReadyCondition(request, "pending_response_flush", "PendingResponseFlushReady", "prompt_runner_noop_response_flush_bridge_pending_response_flush_not_ready", "PromptRunnerNoOpResponseFlushBridgePendingFlushReady"),
			acpReadyCondition(request, "completion_flush", "CompletionFlushReady", "prompt_runner_noop_response_flush_bridge_completion_flush_not_ready", "PromptRunnerNoOpResponseFlushBridgeCompletionFlushReady"),
			acpReadyCondition(request, "cancelled_flush", "CancelledFlushReady", "prompt_runner_noop_response_flush_bridge_cancelled_flush_not_ready", "PromptRunnerNoOpResponseFlushBridgeCancelledFlushReady"),
			acpReadyCondition(request, "redaction", "ResponseFlushRedactionReady", "prompt_runner_noop_response_flush_bridge_redaction_not_ready", "PromptRunnerNoOpResponseFlushBridgeRedactionReady"),
			acpReadyCondition(request, "stop_reason", "ResponseFlushStopReasonReady", "prompt_runner_noop_response_flush_bridge_stop_reason_not_ready", "PromptRunnerNoOpResponseFlushBridgeStopReasonReady"),
			acpReadyCondition(request, "meta_envelope", "ResponseFlushMetaEnvelopeReady", "prompt_runner_noop_response_flush_bridge_meta_envelope_not_ready", "PromptRunnerNoOpResponseFlushBridgeMetaEnvelopeReady"),
		},
		dangers: []acpGateDanger{
			acpDanger(request, "ModelRunnerStartEnabled", "prompt_runner_noop_response_flush_bridge"),
			acpDanger(request, "ToolRunnerStartEnabled", "prompt_runner_noop_response_flush_bridge"),
			acpDanger(request, "PendingResponseFlushEnabled", "prompt_runner_noop_response_flush_bridge"),
			acpPayloadStorageDanger("NoOpResponseFlushPayloadStorageEnabled", "prompt_runner_noop_response_flush_bridge"),
		},
		extraStrings: extraStrings,
		extraInts:    extraInts,
	}
	if err := buildACPNonExecutingGateReport(&report, request, spec); err != nil {
		return ACPPromptRunnerNoOpResponseFlushBridgeReport{}, err
	}
	return report, nil
}

func (s *Server) NewPromptRunnerNoOpResponseFlushBridgeReport(request ACPPromptRunnerNoOpResponseFlushBridgeRequest) (ACPPromptRunnerNoOpResponseFlushBridgeReport, error) {
	sessionID := strings.TrimSpace(request.SessionID)
	if sessionID != "" && !s.hasSession(sessionID) {
		return ACPPromptRunnerNoOpResponseFlushBridgeReport{}, errors.New("sessionId is unknown")
	}
	if sessionID != "" && strings.TrimSpace(request.AdapterRunID) != "" {
		s.mu.Lock()
		run, ok := s.activeRuns[sessionID]
		s.mu.Unlock()
		if !ok || run.ID != sanitizeUpdateIdentifier(request.AdapterRunID) {
			return ACPPromptRunnerNoOpResponseFlushBridgeReport{}, errors.New("adapterRunId does not match active prompt run")
		}
	}
	return NewACPPromptRunnerNoOpResponseFlushBridge().Evaluate(request)
}
