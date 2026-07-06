package acp

import (
	"errors"
	"strings"
)

type ACPPromptTurnResponseCommitQuarantineRequest struct {
	ACPPromptTurnFinalResponseHandoffRequest
	PromptTurnResponseCommitQuarantineSwitchEnabled         bool
	PromptTurnResponseCommitQuarantinePolicyReady           bool
	PromptTurnResponseCommitEnvelopeReady                   bool
	PromptTurnSingleResponseCommitReady                     bool
	PromptTurnClientResponseWriteBarrierReady               bool
	PromptTurnResponseCommitRedactionReady                  bool
	PromptTurnResponseCommitQuarantinePayloadStorageEnabled bool
}

type ACPPromptTurnResponseCommitQuarantineCheck struct {
	Condition                      string `json:"condition"`
	RequiredState                  string `json:"requiredState"`
	ActualState                    string `json:"actualState"`
	Ready                          bool   `json:"ready"`
	BlocksPromptTurnResponseCommit bool   `json:"blocksPromptTurnResponseCommit"`
	BlockedReason                  string `json:"blockedReason,omitempty"`
}

type ACPPromptTurnResponseCommitQuarantineMeta struct {
	PromptTurnResponseCommitQuarantineMode                          string `json:"promptTurnResponseCommitQuarantineMode,omitempty"`
	PromptTurnResponseCommitQuarantineReady                         bool   `json:"promptTurnResponseCommitQuarantineReady"`
	PromptTurnResponseCommitQuarantineSkeleton                      bool   `json:"promptTurnResponseCommitQuarantineSkeleton"`
	PromptTurnResponseCommitQuarantineAllowed                       bool   `json:"promptTurnResponseCommitQuarantineAllowed"`
	PromptTurnResponseCommitQuarantineMethodCallable                bool   `json:"promptTurnResponseCommitQuarantineMethodCallable"`
	PromptTurnResponseCommitQuarantineEvaluatesFinalResponseHandoff bool   `json:"promptTurnResponseCommitQuarantineEvaluatesFinalResponseHandoff"`
	PromptTurnResponseCommitQuarantineFinalResponseHandoffReady     bool   `json:"promptTurnResponseCommitQuarantineFinalResponseHandoffReady"`
	PromptTurnResponseCommitQuarantineSwitchEnabled                 bool   `json:"promptTurnResponseCommitQuarantineSwitchEnabled"`
	PromptTurnResponseCommitQuarantineKillSwitchDisengaged          bool   `json:"promptTurnResponseCommitQuarantineKillSwitchDisengaged"`
	PromptTurnResponseCommitQuarantinePolicyReady                   bool   `json:"promptTurnResponseCommitQuarantinePolicyReady"`
	PromptTurnResponseCommitEnvelopeReady                           bool   `json:"promptTurnResponseCommitEnvelopeReady"`
	PromptTurnSingleResponseCommitReady                             bool   `json:"promptTurnSingleResponseCommitReady"`
	PromptTurnClientResponseWriteBarrierReady                       bool   `json:"promptTurnClientResponseWriteBarrierReady"`
	PromptTurnResponseCommitRedactionReady                          bool   `json:"promptTurnResponseCommitRedactionReady"`
	PromptTurnResponseCommitQuarantineRemoteEndpointClosed          bool   `json:"promptTurnResponseCommitQuarantineRemoteEndpointClosed"`
	PromptTurnResponseCommitQuarantineNoStorePolicyReady            bool   `json:"promptTurnResponseCommitQuarantineNoStorePolicyReady"`
	PromptTurnResponseCommitQuarantineBlockedReasonCount            int    `json:"promptTurnResponseCommitQuarantineBlockedReasonCount"`
	PromptTurnResponseCommitQuarantineCheckCount                    int    `json:"promptTurnResponseCommitQuarantineCheckCount"`
	PromptTurnResponseCommitQuarantineSummaryCount                  int    `json:"promptTurnResponseCommitQuarantineSummaryCount"`
	PromptTurnResponseCommitQuarantineCallsAdapter                  bool   `json:"promptTurnResponseCommitQuarantineCallsAdapter"`
	PromptTurnResponseCommitQuarantineConsumesAdapterResult         bool   `json:"promptTurnResponseCommitQuarantineConsumesAdapterResult"`
	PromptTurnResponseCommitQuarantineStartsRunner                  bool   `json:"promptTurnResponseCommitQuarantineStartsRunner"`
	PromptTurnResponseCommitQuarantinePassesControl                 bool   `json:"promptTurnResponseCommitQuarantinePassesControl"`
	PromptTurnResponseCommitQuarantineCallsModelRunner              bool   `json:"promptTurnResponseCommitQuarantineCallsModelRunner"`
	PromptTurnResponseCommitQuarantineCallsToolRunner               bool   `json:"promptTurnResponseCommitQuarantineCallsToolRunner"`
	PromptTurnResponseCommitQuarantineStartsModelRunner             bool   `json:"promptTurnResponseCommitQuarantineStartsModelRunner"`
	PromptTurnResponseCommitQuarantineStartsToolRunner              bool   `json:"promptTurnResponseCommitQuarantineStartsToolRunner"`
	PromptTurnResponseCommitQuarantineFlushesPendingResponse        bool   `json:"promptTurnResponseCommitQuarantineFlushesPendingResponse"`
	PromptTurnResponseCommitQuarantineCompletesPrompt               bool   `json:"promptTurnResponseCommitQuarantineCompletesPrompt"`
	PromptTurnResponseCommitQuarantineDispatchesClientResponse      bool   `json:"promptTurnResponseCommitQuarantineDispatchesClientResponse"`
	EmitsPromptTurnResponseCommitQuarantineContent                  bool   `json:"emitsPromptTurnResponseCommitQuarantineContent"`
	StoresPromptTurnResponseCommitQuarantinePayload                 bool   `json:"storesPromptTurnResponseCommitQuarantinePayload"`
}

type ACPPromptTurnResponseCommitQuarantineReport struct {
	Mode                                     string                                       `json:"mode"`
	SessionID                                string                                       `json:"sessionId,omitempty"`
	AdapterRunID                             string                                       `json:"adapterRunId,omitempty"`
	Source                                   string                                       `json:"source"`
	StopReason                               string                                       `json:"stopReason"`
	Readiness                                string                                       `json:"readiness"`
	Ready                                    bool                                         `json:"ready"`
	SafeSummary                              string                                       `json:"safeSummary"`
	BlockedReasons                           []string                                     `json:"blockedReasons"`
	PromptTurnResponseCommitQuarantineChecks []ACPPromptTurnResponseCommitQuarantineCheck `json:"promptTurnResponseCommitQuarantineChecks"`
	FinalResponseHandoffReadiness            string                                       `json:"finalResponseHandoffReadiness"`
	FinalResponseHandoffBlockedReasonCount   int                                          `json:"finalResponseHandoffBlockedReasonCount"`
	FinalResponseHandoffCheckCount           int                                          `json:"finalResponseHandoffCheckCount"`
	KillSwitchState                          string                                       `json:"killSwitchState"`
	KillSwitchEngaged                        bool                                         `json:"killSwitchEngaged"`
	RemoteEndpointClosed                     bool                                         `json:"remoteEndpointClosed"`
	MaxTurnRequests                          int                                          `json:"maxTurnRequests"`
	ToolCallBudget                           int                                          `json:"toolCallBudget"`
	EventCount                               int                                          `json:"eventCount"`
	PendingUpdateCount                       int                                          `json:"pendingUpdateCount"`
	PendingPermissionRequestCount            int                                          `json:"pendingPermissionRequestCount"`
	ACPPromptTurnResponseCommitQuarantineMeta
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
	StoresPromptRunnerResponseDispatchQuarantinePayload     bool `json:"storesPromptRunnerResponseDispatchQuarantinePayload"`
	StoresPromptTurnCompletionQuarantinePayload             bool `json:"storesPromptTurnCompletionQuarantinePayload"`
	StoresPromptTurnFinalResponseHandoffPayload             bool `json:"storesPromptTurnFinalResponseHandoffPayload"`
	StoresToolOutput                                        bool `json:"storesToolOutput"`
	StoresRawInput                                          bool `json:"storesRawInput"`
	StoresRawOutput                                         bool `json:"storesRawOutput"`
	StoresUsageCost                                         bool `json:"storesUsageCost"`
	StoresDiffContent                                       bool `json:"storesDiffContent"`
	StoresFileContent                                       bool `json:"storesFileContent"`
	StoresStdoutStderr                                      bool `json:"storesStdoutStderr"`
}

type ACPPromptTurnResponseCommitQuarantine struct{}

func NewACPPromptTurnResponseCommitQuarantine() ACPPromptTurnResponseCommitQuarantine {
	return ACPPromptTurnResponseCommitQuarantine{}
}

func (g ACPPromptTurnResponseCommitQuarantine) Evaluate(request ACPPromptTurnResponseCommitQuarantineRequest) (ACPPromptTurnResponseCommitQuarantineReport, error) {
	parent, err := NewACPPromptTurnFinalResponseHandoff().Evaluate(acpRequestAs[ACPPromptTurnFinalResponseHandoffRequest](request))
	if err != nil {
		return ACPPromptTurnResponseCommitQuarantineReport{}, err
	}
	parentInfo := acpParentInfoFromReport(parent, "PromptTurnFinalResponseHandoff")
	extraStrings, extraInts := acpParentExtras("FinalResponseHandoffReadiness", "FinalResponseHandoffBlockedReasonCount", "FinalResponseHandoffCheckCount", parentInfo)
	var report ACPPromptTurnResponseCommitQuarantineReport
	spec := acpGateReportSpec{
		mode:             "non_executing_prompt_turn_response_commit_quarantine",
		fieldPrefix:      "PromptTurnResponseCommitQuarantine",
		reasonPrefix:     "prompt_turn_response_commit_quarantine",
		phrase:           "prompt turn response commit quarantine",
		blockedReadiness: "prompt_turn_response_commit_quarantine_blocked",
		readyReadiness:   "prompt_turn_response_commit_quarantine_ready",
		checkSliceField:  "PromptTurnResponseCommitQuarantineChecks",
		checkCount:       40,
		conditions: []acpGateCondition{
			acpCondition("prompt_turn_final_response_handoff", "ready", "ready", "not_ready", parentInfo.ready, "prompt_turn_response_commit_quarantine_final_response_handoff_not_ready", "PromptTurnResponseCommitQuarantineFinalResponseHandoffReady"),
			acpSwitchCondition(request, "prompt_turn_response_commit_quarantine_switch", "PromptTurnResponseCommitQuarantineSwitchEnabled", "prompt_turn_response_commit_quarantine_switch_disabled"),
			acpReadyCondition(request, "prompt_turn_response_commit_quarantine_policy", "PromptTurnResponseCommitQuarantinePolicyReady", "prompt_turn_response_commit_quarantine_policy_not_ready"),
			acpReadyCondition(request, "prompt_turn_response_commit_envelope", "PromptTurnResponseCommitEnvelopeReady", "prompt_turn_response_commit_quarantine_envelope_not_ready"),
			acpReadyCondition(request, "prompt_turn_single_response_commit", "PromptTurnSingleResponseCommitReady", "prompt_turn_response_commit_quarantine_single_response_commit_not_ready"),
			acpReadyCondition(request, "prompt_turn_client_response_write_barrier", "PromptTurnClientResponseWriteBarrierReady", "prompt_turn_response_commit_quarantine_client_response_write_barrier_not_ready"),
			acpReadyCondition(request, "prompt_turn_response_commit_redaction", "PromptTurnResponseCommitRedactionReady", "prompt_turn_response_commit_quarantine_redaction_not_ready"),
		},
		dangers: []acpGateDanger{
			acpDanger(request, "ModelRunnerStartEnabled", "prompt_turn_response_commit_quarantine"),
			acpDanger(request, "ToolRunnerStartEnabled", "prompt_turn_response_commit_quarantine"),
			acpPayloadStorageDanger("PromptTurnResponseCommitQuarantinePayloadStorageEnabled", "prompt_turn_response_commit_quarantine"),
		},
		extraStrings: extraStrings,
		extraInts:    extraInts,
	}
	if err := buildACPNonExecutingGateReport(&report, request, spec); err != nil {
		return ACPPromptTurnResponseCommitQuarantineReport{}, err
	}
	return report, nil
}

func (s *Server) NewPromptTurnResponseCommitQuarantineReport(request ACPPromptTurnResponseCommitQuarantineRequest) (ACPPromptTurnResponseCommitQuarantineReport, error) {
	sessionID := strings.TrimSpace(request.SessionID)
	if sessionID != "" && !s.hasSession(sessionID) {
		return ACPPromptTurnResponseCommitQuarantineReport{}, errors.New("sessionId is unknown")
	}
	if sessionID != "" && strings.TrimSpace(request.AdapterRunID) != "" {
		s.mu.Lock()
		run, ok := s.activeRuns[sessionID]
		s.mu.Unlock()
		if !ok || run.ID != sanitizeUpdateIdentifier(request.AdapterRunID) {
			return ACPPromptTurnResponseCommitQuarantineReport{}, errors.New("adapterRunId does not match active prompt run")
		}
	}
	return NewACPPromptTurnResponseCommitQuarantine().Evaluate(request)
}
