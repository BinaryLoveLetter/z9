package acp

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestACPPromptTurnCompletionQuarantineReportsBlockedChecks(t *testing.T) {
	report, err := NewACPPromptTurnCompletionQuarantine().Evaluate(ACPPromptTurnCompletionQuarantineRequest{
		ACPPromptRunnerResponseDispatchQuarantineRequest: ACPPromptRunnerResponseDispatchQuarantineRequest{
			ACPPromptRunnerAdapterResultQuarantineRequest: ACPPromptRunnerAdapterResultQuarantineRequest{
				ACPPromptRunnerAdapterInvocationQuarantineRequest: ACPPromptRunnerAdapterInvocationQuarantineRequest{
					ACPPromptRunnerAdapterWiringProofRequest: ACPPromptRunnerAdapterWiringProofRequest{
						ACPPromptRunnerControlledActivationEntryRequest: ACPPromptRunnerControlledActivationEntryRequest{
							ACPPromptRunnerOperatorEnablementChecklistRequest: ACPPromptRunnerOperatorEnablementChecklistRequest{
								ACPPromptRunnerRealRunActivationRehearsalGateRequest: ACPPromptRunnerRealRunActivationRehearsalGateRequest{
									ACPPromptRunnerRealRunReadinessReviewRequest: ACPPromptRunnerRealRunReadinessReviewRequest{
										SessionID:                     "session-1",
										AdapterRunID:                  "run-1",
										Source:                        MethodSessionPrompt,
										StopReason:                    StopReasonRefusal,
										MaxTurnRequests:               8,
										ToolCallBudget:                5,
										EventCount:                    2,
										PendingUpdateCount:            1,
										PendingPermissionRequestCount: 0,
									},
								},
							},
						},
					},
				},
			},
		},
	})
	if err != nil {
		t.Fatalf("Evaluate prompt turn completion quarantine: %v", err)
	}
	if report.Mode != "non_executing_prompt_turn_completion_quarantine" ||
		report.SessionID != "session-1" ||
		report.AdapterRunID != "run-1" ||
		report.Source != MethodSessionPrompt ||
		report.StopReason != StopReasonRefusal ||
		report.Readiness != "prompt_turn_completion_quarantine_blocked" ||
		!report.Ready ||
		report.SafeSummary != "prompt turn completion quarantine fixture blocked" ||
		len(report.BlockedReasons) != 7 ||
		len(report.PromptTurnCompletionQuarantineChecks) != 38 ||
		report.ResponseDispatchQuarantineReadiness != "response_dispatch_quarantine_blocked" ||
		report.ResponseDispatchQuarantineBlockedReasonCount != 7 ||
		report.ResponseDispatchQuarantineCheckCount != 37 ||
		report.KillSwitchState != "engaged" ||
		!report.KillSwitchEngaged ||
		!report.RemoteEndpointClosed ||
		report.MaxTurnRequests != 8 ||
		report.ToolCallBudget != 5 ||
		report.EventCount != 2 ||
		report.PendingUpdateCount != 1 ||
		report.PendingPermissionRequestCount != 0 ||
		report.PromptTurnCompletionQuarantineMode != "non_executing_prompt_turn_completion_quarantine" ||
		report.PromptTurnCompletionQuarantineReady ||
		!report.PromptTurnCompletionQuarantineSkeleton ||
		report.PromptTurnCompletionQuarantineAllowed ||
		report.PromptTurnCompletionQuarantineMethodCallable ||
		!report.PromptTurnCompletionQuarantineEvaluatesResponseDispatch ||
		report.PromptTurnCompletionQuarantineResponseDispatchReady ||
		report.PromptTurnCompletionQuarantineSwitchEnabled ||
		report.PromptTurnCompletionQuarantineKillSwitchDisengaged ||
		report.PromptTurnCompletionQuarantinePolicyReady ||
		report.PromptTurnCompletionQuarantineEnvelopeReady ||
		report.PromptTurnTerminalStopReasonQuarantineReady ||
		report.PromptTurnCompletionAuditHandoffReady ||
		report.PromptTurnCompletionRedactionReady ||
		!report.PromptTurnCompletionQuarantineRemoteEndpointClosed ||
		!report.PromptTurnCompletionQuarantineNoStorePolicyReady ||
		report.PromptTurnCompletionQuarantineBlockedReasonCount != 7 ||
		report.PromptTurnCompletionQuarantineCheckCount != 38 ||
		report.PromptTurnCompletionQuarantineSummaryCount != 1 ||
		report.PromptTurnCompletionQuarantineCallsAdapter ||
		report.PromptTurnCompletionQuarantineConsumesAdapterResult ||
		report.PromptTurnCompletionQuarantineStartsRunner ||
		report.PromptTurnCompletionQuarantinePassesControl ||
		report.PromptTurnCompletionQuarantineCallsModelRunner ||
		report.PromptTurnCompletionQuarantineCallsToolRunner ||
		report.PromptTurnCompletionQuarantineStartsModelRunner ||
		report.PromptTurnCompletionQuarantineStartsToolRunner ||
		report.PromptTurnCompletionQuarantineFlushesPendingResponse ||
		report.PromptTurnCompletionQuarantineCompletesPrompt ||
		report.PromptTurnCompletionQuarantineDispatchesClientResponse ||
		report.EmitsPromptTurnCompletionQuarantineContent ||
		report.StoresPromptTurnCompletionQuarantinePayload ||
		report.CallsAdapter ||
		report.ConsumesAdapterResult ||
		report.CallsModelRunner ||
		report.CallsToolRunner ||
		report.StartsModelRunner ||
		report.StartsToolRunner ||
		report.ModelExecutionStartEnabled ||
		report.ToolExecutionStartEnabled ||
		!report.Redacted {
		t.Fatalf("unexpected prompt turn completion quarantine report: %#v", report)
	}
	for index, expected := range []struct {
		condition     string
		requiredState string
		actualState   string
		ready         bool
		reason        string
	}{
		{"response_dispatch_quarantine", "ready", "not_ready", false, "prompt_turn_completion_quarantine_response_dispatch_quarantine_not_ready"},
		{"prompt_turn_completion_quarantine_switch", "enabled", "disabled", false, "prompt_turn_completion_quarantine_switch_disabled"},
		{"prompt_turn_completion_quarantine_policy", "ready", "not_ready", false, "prompt_turn_completion_quarantine_policy_not_ready"},
	} {
		check := report.PromptTurnCompletionQuarantineChecks[index]
		if check.Condition != expected.condition ||
			check.RequiredState != expected.requiredState ||
			check.ActualState != expected.actualState ||
			check.Ready != expected.ready ||
			!check.BlocksPromptTurnCompletion ||
			check.BlockedReason != expected.reason {
			t.Fatalf("unexpected prompt turn completion quarantine check %d: %#v", index, check)
		}
	}
	blockedReasons := strings.Join(report.BlockedReasons, ",")
	for _, reason := range []string{
		"prompt_turn_completion_quarantine_response_dispatch_quarantine_not_ready",
		"prompt_turn_completion_quarantine_switch_disabled",
		"prompt_turn_completion_quarantine_policy_not_ready",
		"prompt_turn_completion_quarantine_envelope_not_ready",
		"prompt_turn_completion_quarantine_terminal_stop_reason_not_ready",
		"prompt_turn_completion_quarantine_audit_handoff_not_ready",
		"prompt_turn_completion_quarantine_redaction_not_ready",
	} {
		if !strings.Contains(blockedReasons, reason) {
			t.Fatalf("prompt turn completion quarantine missing blocked reason %q: %#v", reason, report.BlockedReasons)
		}
	}
	if report.ExecutesPrompt || report.ExecutesTools || report.WritesFiles ||
		report.StoresPromptContent || report.StoresMessageBody || report.StoresEventData ||
		report.StoresAuditInput || report.StoresRunnerInput || report.StoresModelInput ||
		report.StoresToolInput || report.StoresExecutionHandoffPayload ||
		report.StoresExecutionBudget || report.StoresRunnerEventPayload ||
		report.StoresModelRunnerEventPayload || report.StoresToolRunnerEventPayload ||
		report.StoresStopReasonPayload || report.StoresFinalResponsePayload ||
		report.StoresRunnerExecutionPayload || report.StoresPromptRunnerActivationPayload ||
		report.StoresPromptRunnerActivationAuditPayload ||
		report.StoresPromptRunnerActivationKillSwitchBindingPayload ||
		report.StoresPromptRunnerActivationReadinessMatrixPayload ||
		report.StoresPromptRunnerActivationDryRunUnlockPolicyPayload ||
		report.StoresPromptRunnerActivationImplementationEntryPayload ||
		report.StoresPromptRunnerNoOpActivationHarnessPayload ||
		report.StoresPromptRunnerNoOpEventUpdateBridgePayload ||
		report.StoresPromptRunnerNoOpResponseFlushBridgePayload ||
		report.StoresPromptRunnerRealRunReadinessReviewPayload ||
		report.StoresPromptRunnerRealRunActivationRehearsalGatePayload ||
		report.StoresPromptRunnerOperatorEnablementChecklistPayload ||
		report.StoresPromptRunnerControlledActivationEntryPayload ||
		report.StoresPromptRunnerAdapterWiringProofPayload ||
		report.StoresPromptRunnerAdapterInvocationQuarantinePayload ||
		report.StoresPromptRunnerAdapterResultQuarantinePayload ||
		report.StoresPromptRunnerResponseDispatchQuarantinePayload ||
		report.StoresPromptTurnCompletionQuarantinePayload ||
		report.StoresToolOutput || report.StoresRawInput || report.StoresRawOutput ||
		report.StoresUsageCost || report.StoresDiffContent || report.StoresFileContent ||
		report.StoresStdoutStderr {
		t.Fatalf("prompt turn completion quarantine report must stay non-executing and non-storing: %#v", report)
	}

	readyRequest := newReadyPromptTurnCompletionQuarantineRequest()
	readyReport, err := NewACPPromptTurnCompletionQuarantine().Evaluate(readyRequest)
	if err != nil {
		t.Fatalf("Evaluate prompt turn completion quarantine ready case: %v", err)
	}
	if readyReport.Readiness != "prompt_turn_completion_quarantine_ready" ||
		readyReport.SafeSummary != "prompt turn completion quarantine fixture ready" ||
		len(readyReport.BlockedReasons) != 0 ||
		readyReport.ResponseDispatchQuarantineReadiness != "response_dispatch_quarantine_ready" ||
		readyReport.ResponseDispatchQuarantineBlockedReasonCount != 0 ||
		!readyReport.PromptTurnCompletionQuarantineReady ||
		!readyReport.PromptTurnCompletionQuarantineAllowed ||
		readyReport.PromptTurnCompletionQuarantineMethodCallable ||
		!readyReport.PromptTurnCompletionQuarantineResponseDispatchReady ||
		!readyReport.PromptTurnCompletionQuarantineSwitchEnabled ||
		!readyReport.PromptTurnCompletionQuarantineKillSwitchDisengaged ||
		!readyReport.PromptTurnCompletionQuarantinePolicyReady ||
		!readyReport.PromptTurnCompletionQuarantineEnvelopeReady ||
		!readyReport.PromptTurnTerminalStopReasonQuarantineReady ||
		!readyReport.PromptTurnCompletionAuditHandoffReady ||
		!readyReport.PromptTurnCompletionRedactionReady ||
		!readyReport.PromptTurnCompletionQuarantineRemoteEndpointClosed ||
		!readyReport.PromptTurnCompletionQuarantineNoStorePolicyReady ||
		readyReport.PromptTurnCompletionQuarantineCallsAdapter ||
		readyReport.PromptTurnCompletionQuarantineConsumesAdapterResult ||
		readyReport.PromptTurnCompletionQuarantineStartsRunner ||
		readyReport.PromptTurnCompletionQuarantinePassesControl ||
		readyReport.PromptTurnCompletionQuarantineFlushesPendingResponse ||
		readyReport.PromptTurnCompletionQuarantineCompletesPrompt ||
		readyReport.PromptTurnCompletionQuarantineDispatchesClientResponse ||
		readyReport.EmitsPromptTurnCompletionQuarantineContent ||
		readyReport.StoresPromptTurnCompletionQuarantinePayload {
		t.Fatalf("unexpected ready prompt turn completion quarantine report: %#v", readyReport)
	}
	blockedRequest := readyRequest
	blockedRequest.PromptTurnCompletionQuarantinePolicyReady = false
	blockedRequest.ModelRunnerStartEnabled = true
	blockedRequest.PromptTurnCompletionQuarantinePayloadStorageEnabled = true
	blockedReport, err := NewACPPromptTurnCompletionQuarantine().Evaluate(blockedRequest)
	if err != nil {
		t.Fatalf("Evaluate prompt turn completion quarantine blocked case: %v", err)
	}
	blockedReasons = strings.Join(blockedReport.BlockedReasons, ",")
	if len(blockedReport.BlockedReasons) != 5 ||
		!strings.Contains(blockedReasons, "prompt_turn_completion_quarantine_response_dispatch_quarantine_not_ready") ||
		!strings.Contains(blockedReasons, "prompt_turn_completion_quarantine_policy_not_ready") ||
		!strings.Contains(blockedReasons, "prompt_turn_completion_quarantine_no_store_policy_not_ready") ||
		!strings.Contains(blockedReasons, "prompt_turn_completion_quarantine_model_runner_start_enabled") ||
		!strings.Contains(blockedReasons, "prompt_turn_completion_quarantine_payload_storage_enabled") ||
		blockedReport.PromptTurnCompletionQuarantineAllowed ||
		blockedReport.PromptTurnCompletionQuarantineCallsAdapter ||
		blockedReport.PromptTurnCompletionQuarantineConsumesAdapterResult ||
		blockedReport.PromptTurnCompletionQuarantineStartsRunner ||
		blockedReport.PromptTurnCompletionQuarantineCallsModelRunner ||
		blockedReport.StoresPromptTurnCompletionQuarantinePayload {
		t.Fatalf("unexpected blocked prompt turn completion quarantine report: %#v", blockedReport)
	}

	data, err := json.Marshal(report)
	if err != nil {
		t.Fatalf("marshal prompt turn completion quarantine report: %v", err)
	}
	body := string(data)
	for _, forbidden := range []string{"demo-secret", "sk-testsecret", `"prompt"`, `"message"`, `"rawInput"`, `"rawOutput"`, `"toolOutput"`, `"content"`, `"cost"`} {
		if strings.Contains(body, forbidden) {
			t.Fatalf("prompt turn completion quarantine report leaked forbidden field/value %q: %s", forbidden, body)
		}
	}
	for name, mutate := range map[string]func(*ACPPromptTurnCompletionQuarantineRequest){
		"max turn requests": func(request *ACPPromptTurnCompletionQuarantineRequest) {
			request.MaxTurnRequests = -1
		},
		"tool call budget": func(request *ACPPromptTurnCompletionQuarantineRequest) {
			request.ToolCallBudget = -1
		},
		"event count": func(request *ACPPromptTurnCompletionQuarantineRequest) {
			request.EventCount = -1
		},
		"pending update count": func(request *ACPPromptTurnCompletionQuarantineRequest) {
			request.PendingUpdateCount = -1
		},
		"pending permission request count": func(request *ACPPromptTurnCompletionQuarantineRequest) {
			request.PendingPermissionRequestCount = -1
		},
	} {
		request := ACPPromptTurnCompletionQuarantineRequest{}
		mutate(&request)
		if _, err := NewACPPromptTurnCompletionQuarantine().Evaluate(request); err == nil {
			t.Fatalf("expected negative %s error", name)
		}
	}

	srv := NewServer("test")
	sessionID := createSessionForTest(t, srv)
	if _, err := srv.NewPromptTurnCompletionQuarantineReport(newPromptTurnCompletionQuarantineRequestForSession("missing-session", "")); err == nil {
		t.Fatal("expected unknown session error")
	}
	if _, err := srv.NewPromptTurnCompletionQuarantineReport(newPromptTurnCompletionQuarantineRequestForSession(sessionID, "missing-run")); err == nil {
		t.Fatal("expected adapter run mismatch error")
	}
	run, err := srv.beginPromptRun(sessionID, json.RawMessage(`"prompt-1"`))
	if err != nil {
		t.Fatalf("beginPromptRun: %v", err)
	}
	defer func() {
		_, _, _ = srv.finishPromptRun(sessionID, run.ID, StopReasonRefusal, "prompt_run_registry_non_executing_skeleton")
	}()
	report, err = srv.NewPromptTurnCompletionQuarantineReport(newPromptTurnCompletionQuarantineRequestForSession(sessionID, run.ID))
	if err != nil {
		t.Fatalf("NewPromptTurnCompletionQuarantineReport: %v", err)
	}
	if !report.PromptTurnCompletionQuarantineSkeleton ||
		report.SessionID != sessionID ||
		report.AdapterRunID != run.ID ||
		report.PromptTurnCompletionQuarantineBlockedReasonCount != 7 ||
		report.PromptTurnCompletionQuarantineCheckCount != 38 ||
		report.PromptTurnCompletionQuarantineCallsAdapter ||
		report.PromptTurnCompletionQuarantineConsumesAdapterResult ||
		report.PromptTurnCompletionQuarantineStartsRunner ||
		report.PromptTurnCompletionQuarantinePassesControl ||
		report.PromptTurnCompletionQuarantineFlushesPendingResponse ||
		report.EmitsPromptTurnCompletionQuarantineContent ||
		report.StoresPromptTurnCompletionQuarantinePayload {
		t.Fatalf("unexpected server prompt turn completion quarantine report: %#v", report)
	}
}

func TestACPPromptTurnFinalResponseHandoffReportsBlockedChecks(t *testing.T) {
	report, err := NewACPPromptTurnFinalResponseHandoff().Evaluate(ACPPromptTurnFinalResponseHandoffRequest{
		ACPPromptTurnCompletionQuarantineRequest: ACPPromptTurnCompletionQuarantineRequest{
			ACPPromptRunnerResponseDispatchQuarantineRequest: ACPPromptRunnerResponseDispatchQuarantineRequest{
				ACPPromptRunnerAdapterResultQuarantineRequest: ACPPromptRunnerAdapterResultQuarantineRequest{
					ACPPromptRunnerAdapterInvocationQuarantineRequest: ACPPromptRunnerAdapterInvocationQuarantineRequest{
						ACPPromptRunnerAdapterWiringProofRequest: ACPPromptRunnerAdapterWiringProofRequest{
							ACPPromptRunnerControlledActivationEntryRequest: ACPPromptRunnerControlledActivationEntryRequest{
								ACPPromptRunnerOperatorEnablementChecklistRequest: ACPPromptRunnerOperatorEnablementChecklistRequest{
									ACPPromptRunnerRealRunActivationRehearsalGateRequest: ACPPromptRunnerRealRunActivationRehearsalGateRequest{
										ACPPromptRunnerRealRunReadinessReviewRequest: ACPPromptRunnerRealRunReadinessReviewRequest{
											SessionID:                     "session-1",
											AdapterRunID:                  "run-1",
											Source:                        MethodSessionPrompt,
											StopReason:                    StopReasonRefusal,
											MaxTurnRequests:               8,
											ToolCallBudget:                5,
											EventCount:                    2,
											PendingUpdateCount:            1,
											PendingPermissionRequestCount: 0,
										},
									},
								},
							},
						},
					},
				},
			},
		},
	})
	if err != nil {
		t.Fatalf("Evaluate prompt turn final response handoff: %v", err)
	}
	if report.Mode != "non_executing_prompt_turn_final_response_handoff" ||
		report.SessionID != "session-1" ||
		report.AdapterRunID != "run-1" ||
		report.Source != MethodSessionPrompt ||
		report.StopReason != StopReasonRefusal ||
		report.Readiness != "prompt_turn_final_response_handoff_blocked" ||
		!report.Ready ||
		report.SafeSummary != "prompt turn final response handoff fixture blocked" ||
		len(report.BlockedReasons) != 7 ||
		len(report.PromptTurnFinalResponseHandoffChecks) != 39 ||
		report.CompletionQuarantineReadiness != "prompt_turn_completion_quarantine_blocked" ||
		report.CompletionQuarantineBlockedReasonCount != 7 ||
		report.CompletionQuarantineCheckCount != 38 ||
		report.KillSwitchState != "engaged" ||
		!report.KillSwitchEngaged ||
		!report.RemoteEndpointClosed ||
		report.MaxTurnRequests != 8 ||
		report.ToolCallBudget != 5 ||
		report.EventCount != 2 ||
		report.PendingUpdateCount != 1 ||
		report.PendingPermissionRequestCount != 0 ||
		report.PromptTurnFinalResponseHandoffMode != "non_executing_prompt_turn_final_response_handoff" ||
		report.PromptTurnFinalResponseHandoffReady ||
		!report.PromptTurnFinalResponseHandoffSkeleton ||
		report.PromptTurnFinalResponseHandoffAllowed ||
		report.PromptTurnFinalResponseHandoffMethodCallable ||
		!report.PromptTurnFinalResponseHandoffEvaluatesCompletionQuarantine ||
		report.PromptTurnFinalResponseHandoffCompletionQuarantineReady ||
		report.PromptTurnFinalResponseHandoffSwitchEnabled ||
		report.PromptTurnFinalResponseHandoffKillSwitchDisengaged ||
		report.PromptTurnFinalResponseHandoffPolicyReady ||
		report.PromptTurnFinalResponseHandoffEnvelopeReady ||
		report.PromptTurnFinalResponseSingleResponseGuaranteeReady ||
		report.PromptTurnFinalResponseStopReasonHandoffReady ||
		report.PromptTurnFinalResponseHandoffRedactionReady ||
		!report.PromptTurnFinalResponseHandoffRemoteEndpointClosed ||
		!report.PromptTurnFinalResponseHandoffNoStorePolicyReady ||
		report.PromptTurnFinalResponseHandoffBlockedReasonCount != 7 ||
		report.PromptTurnFinalResponseHandoffCheckCount != 39 ||
		report.PromptTurnFinalResponseHandoffSummaryCount != 1 ||
		report.PromptTurnFinalResponseHandoffCallsAdapter ||
		report.PromptTurnFinalResponseHandoffConsumesAdapterResult ||
		report.PromptTurnFinalResponseHandoffStartsRunner ||
		report.PromptTurnFinalResponseHandoffPassesControl ||
		report.PromptTurnFinalResponseHandoffCallsModelRunner ||
		report.PromptTurnFinalResponseHandoffCallsToolRunner ||
		report.PromptTurnFinalResponseHandoffStartsModelRunner ||
		report.PromptTurnFinalResponseHandoffStartsToolRunner ||
		report.PromptTurnFinalResponseHandoffFlushesPendingResponse ||
		report.PromptTurnFinalResponseHandoffCompletesPrompt ||
		report.PromptTurnFinalResponseHandoffDispatchesClientResponse ||
		report.EmitsPromptTurnFinalResponseHandoffContent ||
		report.StoresPromptTurnFinalResponseHandoffPayload ||
		report.CallsAdapter ||
		report.ConsumesAdapterResult ||
		report.CallsModelRunner ||
		report.CallsToolRunner ||
		report.StartsModelRunner ||
		report.StartsToolRunner ||
		report.ModelExecutionStartEnabled ||
		report.ToolExecutionStartEnabled ||
		!report.Redacted {
		t.Fatalf("unexpected prompt turn final response handoff report: %#v", report)
	}
	for index, expected := range []struct {
		condition     string
		requiredState string
		actualState   string
		ready         bool
		reason        string
	}{
		{"prompt_turn_completion_quarantine", "ready", "not_ready", false, "prompt_turn_final_response_handoff_completion_quarantine_not_ready"},
		{"prompt_turn_final_response_handoff_switch", "enabled", "disabled", false, "prompt_turn_final_response_handoff_switch_disabled"},
		{"prompt_turn_final_response_handoff_policy", "ready", "not_ready", false, "prompt_turn_final_response_handoff_policy_not_ready"},
	} {
		check := report.PromptTurnFinalResponseHandoffChecks[index]
		if check.Condition != expected.condition ||
			check.RequiredState != expected.requiredState ||
			check.ActualState != expected.actualState ||
			check.Ready != expected.ready ||
			!check.BlocksPromptTurnFinalResponse ||
			check.BlockedReason != expected.reason {
			t.Fatalf("unexpected prompt turn final response handoff check %d: %#v", index, check)
		}
	}
	blockedReasons := strings.Join(report.BlockedReasons, ",")
	for _, reason := range []string{
		"prompt_turn_final_response_handoff_completion_quarantine_not_ready",
		"prompt_turn_final_response_handoff_switch_disabled",
		"prompt_turn_final_response_handoff_policy_not_ready",
		"prompt_turn_final_response_handoff_envelope_not_ready",
		"prompt_turn_final_response_handoff_single_response_guarantee_not_ready",
		"prompt_turn_final_response_handoff_stop_reason_not_ready",
		"prompt_turn_final_response_handoff_redaction_not_ready",
	} {
		if !strings.Contains(blockedReasons, reason) {
			t.Fatalf("prompt turn final response handoff missing blocked reason %q: %#v", reason, report.BlockedReasons)
		}
	}
	if report.ExecutesPrompt || report.ExecutesTools || report.WritesFiles ||
		report.StoresPromptContent || report.StoresMessageBody || report.StoresEventData ||
		report.StoresAuditInput || report.StoresRunnerInput || report.StoresModelInput ||
		report.StoresToolInput || report.StoresExecutionHandoffPayload ||
		report.StoresExecutionBudget || report.StoresRunnerEventPayload ||
		report.StoresModelRunnerEventPayload || report.StoresToolRunnerEventPayload ||
		report.StoresStopReasonPayload || report.StoresFinalResponsePayload ||
		report.StoresRunnerExecutionPayload || report.StoresPromptRunnerActivationPayload ||
		report.StoresPromptRunnerActivationAuditPayload ||
		report.StoresPromptRunnerActivationKillSwitchBindingPayload ||
		report.StoresPromptRunnerActivationReadinessMatrixPayload ||
		report.StoresPromptRunnerActivationDryRunUnlockPolicyPayload ||
		report.StoresPromptRunnerActivationImplementationEntryPayload ||
		report.StoresPromptRunnerNoOpActivationHarnessPayload ||
		report.StoresPromptRunnerNoOpEventUpdateBridgePayload ||
		report.StoresPromptRunnerNoOpResponseFlushBridgePayload ||
		report.StoresPromptRunnerRealRunReadinessReviewPayload ||
		report.StoresPromptRunnerRealRunActivationRehearsalGatePayload ||
		report.StoresPromptRunnerOperatorEnablementChecklistPayload ||
		report.StoresPromptRunnerControlledActivationEntryPayload ||
		report.StoresPromptRunnerAdapterWiringProofPayload ||
		report.StoresPromptRunnerAdapterInvocationQuarantinePayload ||
		report.StoresPromptRunnerAdapterResultQuarantinePayload ||
		report.StoresPromptRunnerResponseDispatchQuarantinePayload ||
		report.StoresPromptTurnCompletionQuarantinePayload ||
		report.StoresPromptTurnFinalResponseHandoffPayload ||
		report.StoresToolOutput || report.StoresRawInput || report.StoresRawOutput ||
		report.StoresUsageCost || report.StoresDiffContent || report.StoresFileContent ||
		report.StoresStdoutStderr {
		t.Fatalf("prompt turn final response handoff report must stay non-executing and non-storing: %#v", report)
	}

	readyRequest := newReadyPromptTurnFinalResponseHandoffRequest()
	readyReport, err := NewACPPromptTurnFinalResponseHandoff().Evaluate(readyRequest)
	if err != nil {
		t.Fatalf("Evaluate prompt turn final response handoff ready case: %v", err)
	}
	if readyReport.Readiness != "prompt_turn_final_response_handoff_ready" ||
		readyReport.SafeSummary != "prompt turn final response handoff fixture ready" ||
		len(readyReport.BlockedReasons) != 0 ||
		readyReport.CompletionQuarantineReadiness != "prompt_turn_completion_quarantine_ready" ||
		readyReport.CompletionQuarantineBlockedReasonCount != 0 ||
		!readyReport.PromptTurnFinalResponseHandoffReady ||
		!readyReport.PromptTurnFinalResponseHandoffAllowed ||
		readyReport.PromptTurnFinalResponseHandoffMethodCallable ||
		!readyReport.PromptTurnFinalResponseHandoffCompletionQuarantineReady ||
		!readyReport.PromptTurnFinalResponseHandoffSwitchEnabled ||
		!readyReport.PromptTurnFinalResponseHandoffKillSwitchDisengaged ||
		!readyReport.PromptTurnFinalResponseHandoffPolicyReady ||
		!readyReport.PromptTurnFinalResponseHandoffEnvelopeReady ||
		!readyReport.PromptTurnFinalResponseSingleResponseGuaranteeReady ||
		!readyReport.PromptTurnFinalResponseStopReasonHandoffReady ||
		!readyReport.PromptTurnFinalResponseHandoffRedactionReady ||
		!readyReport.PromptTurnFinalResponseHandoffRemoteEndpointClosed ||
		!readyReport.PromptTurnFinalResponseHandoffNoStorePolicyReady ||
		readyReport.PromptTurnFinalResponseHandoffCallsAdapter ||
		readyReport.PromptTurnFinalResponseHandoffConsumesAdapterResult ||
		readyReport.PromptTurnFinalResponseHandoffStartsRunner ||
		readyReport.PromptTurnFinalResponseHandoffPassesControl ||
		readyReport.PromptTurnFinalResponseHandoffFlushesPendingResponse ||
		readyReport.PromptTurnFinalResponseHandoffCompletesPrompt ||
		readyReport.PromptTurnFinalResponseHandoffDispatchesClientResponse ||
		readyReport.EmitsPromptTurnFinalResponseHandoffContent ||
		readyReport.StoresPromptTurnFinalResponseHandoffPayload {
		t.Fatalf("unexpected ready prompt turn final response handoff report: %#v", readyReport)
	}
	blockedRequest := readyRequest
	blockedRequest.PromptTurnCompletionQuarantinePolicyReady = false
	blockedRequest.PromptTurnFinalResponseHandoffPolicyReady = false
	blockedRequest.ModelRunnerStartEnabled = true
	blockedRequest.PromptTurnFinalResponseHandoffPayloadStorageEnabled = true
	blockedReport, err := NewACPPromptTurnFinalResponseHandoff().Evaluate(blockedRequest)
	if err != nil {
		t.Fatalf("Evaluate prompt turn final response handoff blocked case: %v", err)
	}
	blockedReasons = strings.Join(blockedReport.BlockedReasons, ",")
	if len(blockedReport.BlockedReasons) != 5 ||
		!strings.Contains(blockedReasons, "prompt_turn_final_response_handoff_completion_quarantine_not_ready") ||
		!strings.Contains(blockedReasons, "prompt_turn_final_response_handoff_policy_not_ready") ||
		!strings.Contains(blockedReasons, "prompt_turn_final_response_handoff_no_store_policy_not_ready") ||
		!strings.Contains(blockedReasons, "prompt_turn_final_response_handoff_model_runner_start_enabled") ||
		!strings.Contains(blockedReasons, "prompt_turn_final_response_handoff_payload_storage_enabled") ||
		blockedReport.PromptTurnFinalResponseHandoffAllowed ||
		blockedReport.PromptTurnFinalResponseHandoffCallsAdapter ||
		blockedReport.PromptTurnFinalResponseHandoffConsumesAdapterResult ||
		blockedReport.PromptTurnFinalResponseHandoffStartsRunner ||
		blockedReport.PromptTurnFinalResponseHandoffCallsModelRunner ||
		blockedReport.StoresPromptTurnFinalResponseHandoffPayload {
		t.Fatalf("unexpected blocked prompt turn final response handoff report: %#v", blockedReport)
	}

	data, err := json.Marshal(report)
	if err != nil {
		t.Fatalf("marshal prompt turn final response handoff report: %v", err)
	}
	body := string(data)
	for _, forbidden := range []string{"demo-secret", "sk-testsecret", `"prompt"`, `"message"`, `"rawInput"`, `"rawOutput"`, `"toolOutput"`, `"content"`, `"cost"`} {
		if strings.Contains(body, forbidden) {
			t.Fatalf("prompt turn final response handoff report leaked forbidden field/value %q: %s", forbidden, body)
		}
	}
	for name, mutate := range map[string]func(*ACPPromptTurnFinalResponseHandoffRequest){
		"max turn requests": func(request *ACPPromptTurnFinalResponseHandoffRequest) {
			request.MaxTurnRequests = -1
		},
		"tool call budget": func(request *ACPPromptTurnFinalResponseHandoffRequest) {
			request.ToolCallBudget = -1
		},
		"event count": func(request *ACPPromptTurnFinalResponseHandoffRequest) {
			request.EventCount = -1
		},
		"pending update count": func(request *ACPPromptTurnFinalResponseHandoffRequest) {
			request.PendingUpdateCount = -1
		},
		"pending permission request count": func(request *ACPPromptTurnFinalResponseHandoffRequest) {
			request.PendingPermissionRequestCount = -1
		},
	} {
		request := ACPPromptTurnFinalResponseHandoffRequest{}
		mutate(&request)
		if _, err := NewACPPromptTurnFinalResponseHandoff().Evaluate(request); err == nil {
			t.Fatalf("expected negative %s error", name)
		}
	}

	srv := NewServer("test")
	sessionID := createSessionForTest(t, srv)
	if _, err := srv.NewPromptTurnFinalResponseHandoffReport(newPromptTurnFinalResponseHandoffRequestForSession("missing-session", "")); err == nil {
		t.Fatal("expected unknown session error")
	}
	if _, err := srv.NewPromptTurnFinalResponseHandoffReport(newPromptTurnFinalResponseHandoffRequestForSession(sessionID, "missing-run")); err == nil {
		t.Fatal("expected adapter run mismatch error")
	}
	run, err := srv.beginPromptRun(sessionID, json.RawMessage(`"prompt-1"`))
	if err != nil {
		t.Fatalf("beginPromptRun: %v", err)
	}
	defer func() {
		_, _, _ = srv.finishPromptRun(sessionID, run.ID, StopReasonRefusal, "prompt_run_registry_non_executing_skeleton")
	}()
	report, err = srv.NewPromptTurnFinalResponseHandoffReport(newPromptTurnFinalResponseHandoffRequestForSession(sessionID, run.ID))
	if err != nil {
		t.Fatalf("NewPromptTurnFinalResponseHandoffReport: %v", err)
	}
	if !report.PromptTurnFinalResponseHandoffSkeleton ||
		report.SessionID != sessionID ||
		report.AdapterRunID != run.ID ||
		report.PromptTurnFinalResponseHandoffBlockedReasonCount != 7 ||
		report.PromptTurnFinalResponseHandoffCheckCount != 39 ||
		report.PromptTurnFinalResponseHandoffCallsAdapter ||
		report.PromptTurnFinalResponseHandoffConsumesAdapterResult ||
		report.PromptTurnFinalResponseHandoffStartsRunner ||
		report.PromptTurnFinalResponseHandoffPassesControl ||
		report.PromptTurnFinalResponseHandoffFlushesPendingResponse ||
		report.EmitsPromptTurnFinalResponseHandoffContent ||
		report.StoresPromptTurnFinalResponseHandoffPayload {
		t.Fatalf("unexpected server prompt turn final response handoff report: %#v", report)
	}
}

func TestACPPromptTurnResponseCommitQuarantineReportsBlockedChecks(t *testing.T) {
	report, err := NewACPPromptTurnResponseCommitQuarantine().Evaluate(ACPPromptTurnResponseCommitQuarantineRequest{
		ACPPromptTurnFinalResponseHandoffRequest: ACPPromptTurnFinalResponseHandoffRequest{
			ACPPromptTurnCompletionQuarantineRequest: ACPPromptTurnCompletionQuarantineRequest{
				ACPPromptRunnerResponseDispatchQuarantineRequest: ACPPromptRunnerResponseDispatchQuarantineRequest{
					ACPPromptRunnerAdapterResultQuarantineRequest: ACPPromptRunnerAdapterResultQuarantineRequest{
						ACPPromptRunnerAdapterInvocationQuarantineRequest: ACPPromptRunnerAdapterInvocationQuarantineRequest{
							ACPPromptRunnerAdapterWiringProofRequest: ACPPromptRunnerAdapterWiringProofRequest{
								ACPPromptRunnerControlledActivationEntryRequest: ACPPromptRunnerControlledActivationEntryRequest{
									ACPPromptRunnerOperatorEnablementChecklistRequest: ACPPromptRunnerOperatorEnablementChecklistRequest{
										ACPPromptRunnerRealRunActivationRehearsalGateRequest: ACPPromptRunnerRealRunActivationRehearsalGateRequest{
											ACPPromptRunnerRealRunReadinessReviewRequest: ACPPromptRunnerRealRunReadinessReviewRequest{
												SessionID:                     "session-1",
												AdapterRunID:                  "run-1",
												Source:                        MethodSessionPrompt,
												StopReason:                    StopReasonRefusal,
												MaxTurnRequests:               8,
												ToolCallBudget:                5,
												EventCount:                    2,
												PendingUpdateCount:            1,
												PendingPermissionRequestCount: 0,
											},
										},
									},
								},
							},
						},
					},
				},
			},
		},
	})
	if err != nil {
		t.Fatalf("Evaluate prompt turn response commit quarantine: %v", err)
	}
	if report.Mode != "non_executing_prompt_turn_response_commit_quarantine" ||
		report.SessionID != "session-1" ||
		report.AdapterRunID != "run-1" ||
		report.Source != MethodSessionPrompt ||
		report.StopReason != StopReasonRefusal ||
		report.Readiness != "prompt_turn_response_commit_quarantine_blocked" ||
		!report.Ready ||
		report.SafeSummary != "prompt turn response commit quarantine fixture blocked" ||
		len(report.BlockedReasons) != 7 ||
		len(report.PromptTurnResponseCommitQuarantineChecks) != 40 ||
		report.FinalResponseHandoffReadiness != "prompt_turn_final_response_handoff_blocked" ||
		report.FinalResponseHandoffBlockedReasonCount != 7 ||
		report.FinalResponseHandoffCheckCount != 39 ||
		report.KillSwitchState != "engaged" ||
		!report.KillSwitchEngaged ||
		!report.RemoteEndpointClosed ||
		report.MaxTurnRequests != 8 ||
		report.ToolCallBudget != 5 ||
		report.EventCount != 2 ||
		report.PendingUpdateCount != 1 ||
		report.PendingPermissionRequestCount != 0 ||
		report.PromptTurnResponseCommitQuarantineMode != "non_executing_prompt_turn_response_commit_quarantine" ||
		report.PromptTurnResponseCommitQuarantineReady ||
		!report.PromptTurnResponseCommitQuarantineSkeleton ||
		report.PromptTurnResponseCommitQuarantineAllowed ||
		report.PromptTurnResponseCommitQuarantineMethodCallable ||
		!report.PromptTurnResponseCommitQuarantineEvaluatesFinalResponseHandoff ||
		report.PromptTurnResponseCommitQuarantineFinalResponseHandoffReady ||
		report.PromptTurnResponseCommitQuarantineSwitchEnabled ||
		report.PromptTurnResponseCommitQuarantineKillSwitchDisengaged ||
		report.PromptTurnResponseCommitQuarantinePolicyReady ||
		report.PromptTurnResponseCommitEnvelopeReady ||
		report.PromptTurnSingleResponseCommitReady ||
		report.PromptTurnClientResponseWriteBarrierReady ||
		report.PromptTurnResponseCommitRedactionReady ||
		!report.PromptTurnResponseCommitQuarantineRemoteEndpointClosed ||
		!report.PromptTurnResponseCommitQuarantineNoStorePolicyReady ||
		report.PromptTurnResponseCommitQuarantineBlockedReasonCount != 7 ||
		report.PromptTurnResponseCommitQuarantineCheckCount != 40 ||
		report.PromptTurnResponseCommitQuarantineSummaryCount != 1 ||
		report.PromptTurnResponseCommitQuarantineCallsAdapter ||
		report.PromptTurnResponseCommitQuarantineConsumesAdapterResult ||
		report.PromptTurnResponseCommitQuarantineStartsRunner ||
		report.PromptTurnResponseCommitQuarantinePassesControl ||
		report.PromptTurnResponseCommitQuarantineCallsModelRunner ||
		report.PromptTurnResponseCommitQuarantineCallsToolRunner ||
		report.PromptTurnResponseCommitQuarantineStartsModelRunner ||
		report.PromptTurnResponseCommitQuarantineStartsToolRunner ||
		report.PromptTurnResponseCommitQuarantineFlushesPendingResponse ||
		report.PromptTurnResponseCommitQuarantineCompletesPrompt ||
		report.PromptTurnResponseCommitQuarantineDispatchesClientResponse ||
		report.EmitsPromptTurnResponseCommitQuarantineContent ||
		report.StoresPromptTurnResponseCommitQuarantinePayload ||
		report.CallsAdapter ||
		report.ConsumesAdapterResult ||
		report.CallsModelRunner ||
		report.CallsToolRunner ||
		report.StartsModelRunner ||
		report.StartsToolRunner ||
		report.ModelExecutionStartEnabled ||
		report.ToolExecutionStartEnabled ||
		!report.Redacted {
		t.Fatalf("unexpected prompt turn response commit quarantine report: %#v", report)
	}
	for index, expected := range []struct {
		condition     string
		requiredState string
		actualState   string
		ready         bool
		reason        string
	}{
		{"prompt_turn_final_response_handoff", "ready", "not_ready", false, "prompt_turn_response_commit_quarantine_final_response_handoff_not_ready"},
		{"prompt_turn_response_commit_quarantine_switch", "enabled", "disabled", false, "prompt_turn_response_commit_quarantine_switch_disabled"},
		{"prompt_turn_response_commit_quarantine_policy", "ready", "not_ready", false, "prompt_turn_response_commit_quarantine_policy_not_ready"},
	} {
		check := report.PromptTurnResponseCommitQuarantineChecks[index]
		if check.Condition != expected.condition ||
			check.RequiredState != expected.requiredState ||
			check.ActualState != expected.actualState ||
			check.Ready != expected.ready ||
			!check.BlocksPromptTurnResponseCommit ||
			check.BlockedReason != expected.reason {
			t.Fatalf("unexpected prompt turn response commit quarantine check %d: %#v", index, check)
		}
	}
	blockedReasons := strings.Join(report.BlockedReasons, ",")
	for _, reason := range []string{
		"prompt_turn_response_commit_quarantine_final_response_handoff_not_ready",
		"prompt_turn_response_commit_quarantine_switch_disabled",
		"prompt_turn_response_commit_quarantine_policy_not_ready",
		"prompt_turn_response_commit_quarantine_envelope_not_ready",
		"prompt_turn_response_commit_quarantine_single_response_commit_not_ready",
		"prompt_turn_response_commit_quarantine_client_response_write_barrier_not_ready",
		"prompt_turn_response_commit_quarantine_redaction_not_ready",
	} {
		if !strings.Contains(blockedReasons, reason) {
			t.Fatalf("prompt turn response commit quarantine missing blocked reason %q: %#v", reason, report.BlockedReasons)
		}
	}
	if report.ExecutesPrompt || report.ExecutesTools || report.WritesFiles ||
		report.StoresPromptContent || report.StoresMessageBody || report.StoresEventData ||
		report.StoresAuditInput || report.StoresRunnerInput || report.StoresModelInput ||
		report.StoresToolInput || report.StoresExecutionHandoffPayload ||
		report.StoresExecutionBudget || report.StoresRunnerEventPayload ||
		report.StoresModelRunnerEventPayload || report.StoresToolRunnerEventPayload ||
		report.StoresStopReasonPayload || report.StoresFinalResponsePayload ||
		report.StoresRunnerExecutionPayload || report.StoresPromptRunnerActivationPayload ||
		report.StoresPromptRunnerActivationAuditPayload ||
		report.StoresPromptRunnerActivationKillSwitchBindingPayload ||
		report.StoresPromptRunnerActivationReadinessMatrixPayload ||
		report.StoresPromptRunnerActivationDryRunUnlockPolicyPayload ||
		report.StoresPromptRunnerActivationImplementationEntryPayload ||
		report.StoresPromptRunnerNoOpActivationHarnessPayload ||
		report.StoresPromptRunnerNoOpEventUpdateBridgePayload ||
		report.StoresPromptRunnerNoOpResponseFlushBridgePayload ||
		report.StoresPromptRunnerRealRunReadinessReviewPayload ||
		report.StoresPromptRunnerRealRunActivationRehearsalGatePayload ||
		report.StoresPromptRunnerOperatorEnablementChecklistPayload ||
		report.StoresPromptRunnerControlledActivationEntryPayload ||
		report.StoresPromptRunnerAdapterWiringProofPayload ||
		report.StoresPromptRunnerAdapterInvocationQuarantinePayload ||
		report.StoresPromptRunnerAdapterResultQuarantinePayload ||
		report.StoresPromptRunnerResponseDispatchQuarantinePayload ||
		report.StoresPromptTurnCompletionQuarantinePayload ||
		report.StoresPromptTurnFinalResponseHandoffPayload ||
		report.StoresPromptTurnResponseCommitQuarantinePayload ||
		report.StoresToolOutput || report.StoresRawInput || report.StoresRawOutput ||
		report.StoresUsageCost || report.StoresDiffContent || report.StoresFileContent ||
		report.StoresStdoutStderr {
		t.Fatalf("prompt turn response commit quarantine report must stay non-executing and non-storing: %#v", report)
	}

	readyRequest := newReadyPromptTurnResponseCommitQuarantineRequest()
	readyReport, err := NewACPPromptTurnResponseCommitQuarantine().Evaluate(readyRequest)
	if err != nil {
		t.Fatalf("Evaluate prompt turn response commit quarantine ready case: %v", err)
	}
	if readyReport.Readiness != "prompt_turn_response_commit_quarantine_ready" ||
		readyReport.SafeSummary != "prompt turn response commit quarantine fixture ready" ||
		len(readyReport.BlockedReasons) != 0 ||
		readyReport.FinalResponseHandoffReadiness != "prompt_turn_final_response_handoff_ready" ||
		readyReport.FinalResponseHandoffBlockedReasonCount != 0 ||
		!readyReport.PromptTurnResponseCommitQuarantineReady ||
		!readyReport.PromptTurnResponseCommitQuarantineAllowed ||
		readyReport.PromptTurnResponseCommitQuarantineMethodCallable ||
		!readyReport.PromptTurnResponseCommitQuarantineFinalResponseHandoffReady ||
		!readyReport.PromptTurnResponseCommitQuarantineSwitchEnabled ||
		!readyReport.PromptTurnResponseCommitQuarantineKillSwitchDisengaged ||
		!readyReport.PromptTurnResponseCommitQuarantinePolicyReady ||
		!readyReport.PromptTurnResponseCommitEnvelopeReady ||
		!readyReport.PromptTurnSingleResponseCommitReady ||
		!readyReport.PromptTurnClientResponseWriteBarrierReady ||
		!readyReport.PromptTurnResponseCommitRedactionReady ||
		!readyReport.PromptTurnResponseCommitQuarantineRemoteEndpointClosed ||
		!readyReport.PromptTurnResponseCommitQuarantineNoStorePolicyReady ||
		readyReport.PromptTurnResponseCommitQuarantineCallsAdapter ||
		readyReport.PromptTurnResponseCommitQuarantineConsumesAdapterResult ||
		readyReport.PromptTurnResponseCommitQuarantineStartsRunner ||
		readyReport.PromptTurnResponseCommitQuarantinePassesControl ||
		readyReport.PromptTurnResponseCommitQuarantineFlushesPendingResponse ||
		readyReport.PromptTurnResponseCommitQuarantineCompletesPrompt ||
		readyReport.PromptTurnResponseCommitQuarantineDispatchesClientResponse ||
		readyReport.EmitsPromptTurnResponseCommitQuarantineContent ||
		readyReport.StoresPromptTurnResponseCommitQuarantinePayload {
		t.Fatalf("unexpected ready prompt turn response commit quarantine report: %#v", readyReport)
	}
	blockedRequest := readyRequest
	blockedRequest.PromptTurnFinalResponseHandoffPolicyReady = false
	blockedRequest.PromptTurnResponseCommitQuarantinePolicyReady = false
	blockedRequest.ModelRunnerStartEnabled = true
	blockedRequest.PromptTurnResponseCommitQuarantinePayloadStorageEnabled = true
	blockedReport, err := NewACPPromptTurnResponseCommitQuarantine().Evaluate(blockedRequest)
	if err != nil {
		t.Fatalf("Evaluate prompt turn response commit quarantine blocked case: %v", err)
	}
	blockedReasons = strings.Join(blockedReport.BlockedReasons, ",")
	if len(blockedReport.BlockedReasons) != 5 ||
		!strings.Contains(blockedReasons, "prompt_turn_response_commit_quarantine_final_response_handoff_not_ready") ||
		!strings.Contains(blockedReasons, "prompt_turn_response_commit_quarantine_policy_not_ready") ||
		!strings.Contains(blockedReasons, "prompt_turn_response_commit_quarantine_no_store_policy_not_ready") ||
		!strings.Contains(blockedReasons, "prompt_turn_response_commit_quarantine_model_runner_start_enabled") ||
		!strings.Contains(blockedReasons, "prompt_turn_response_commit_quarantine_payload_storage_enabled") ||
		blockedReport.PromptTurnResponseCommitQuarantineAllowed ||
		blockedReport.PromptTurnResponseCommitQuarantineCallsAdapter ||
		blockedReport.PromptTurnResponseCommitQuarantineConsumesAdapterResult ||
		blockedReport.PromptTurnResponseCommitQuarantineStartsRunner ||
		blockedReport.PromptTurnResponseCommitQuarantineCallsModelRunner ||
		blockedReport.StoresPromptTurnResponseCommitQuarantinePayload {
		t.Fatalf("unexpected blocked prompt turn response commit quarantine report: %#v", blockedReport)
	}

	data, err := json.Marshal(report)
	if err != nil {
		t.Fatalf("marshal prompt turn response commit quarantine report: %v", err)
	}
	body := string(data)
	for _, forbidden := range []string{"demo-secret", "sk-testsecret", `"prompt"`, `"message"`, `"rawInput"`, `"rawOutput"`, `"toolOutput"`, `"content"`, `"cost"`} {
		if strings.Contains(body, forbidden) {
			t.Fatalf("prompt turn response commit quarantine report leaked forbidden field/value %q: %s", forbidden, body)
		}
	}
	for name, mutate := range map[string]func(*ACPPromptTurnResponseCommitQuarantineRequest){
		"max turn requests": func(request *ACPPromptTurnResponseCommitQuarantineRequest) {
			request.MaxTurnRequests = -1
		},
		"tool call budget": func(request *ACPPromptTurnResponseCommitQuarantineRequest) {
			request.ToolCallBudget = -1
		},
		"event count": func(request *ACPPromptTurnResponseCommitQuarantineRequest) {
			request.EventCount = -1
		},
		"pending update count": func(request *ACPPromptTurnResponseCommitQuarantineRequest) {
			request.PendingUpdateCount = -1
		},
		"pending permission request count": func(request *ACPPromptTurnResponseCommitQuarantineRequest) {
			request.PendingPermissionRequestCount = -1
		},
	} {
		request := ACPPromptTurnResponseCommitQuarantineRequest{}
		mutate(&request)
		if _, err := NewACPPromptTurnResponseCommitQuarantine().Evaluate(request); err == nil {
			t.Fatalf("expected negative %s error", name)
		}
	}

	srv := NewServer("test")
	sessionID := createSessionForTest(t, srv)
	if _, err := srv.NewPromptTurnResponseCommitQuarantineReport(newPromptTurnResponseCommitQuarantineRequestForSession("missing-session", "")); err == nil {
		t.Fatal("expected unknown session error")
	}
	if _, err := srv.NewPromptTurnResponseCommitQuarantineReport(newPromptTurnResponseCommitQuarantineRequestForSession(sessionID, "missing-run")); err == nil {
		t.Fatal("expected adapter run mismatch error")
	}
	run, err := srv.beginPromptRun(sessionID, json.RawMessage(`"prompt-1"`))
	if err != nil {
		t.Fatalf("beginPromptRun: %v", err)
	}
	defer func() {
		_, _, _ = srv.finishPromptRun(sessionID, run.ID, StopReasonRefusal, "prompt_run_registry_non_executing_skeleton")
	}()
	report, err = srv.NewPromptTurnResponseCommitQuarantineReport(newPromptTurnResponseCommitQuarantineRequestForSession(sessionID, run.ID))
	if err != nil {
		t.Fatalf("NewPromptTurnResponseCommitQuarantineReport: %v", err)
	}
	if !report.PromptTurnResponseCommitQuarantineSkeleton ||
		report.SessionID != sessionID ||
		report.AdapterRunID != run.ID ||
		report.PromptTurnResponseCommitQuarantineBlockedReasonCount != 7 ||
		report.PromptTurnResponseCommitQuarantineCheckCount != 40 ||
		report.PromptTurnResponseCommitQuarantineCallsAdapter ||
		report.PromptTurnResponseCommitQuarantineConsumesAdapterResult ||
		report.PromptTurnResponseCommitQuarantineStartsRunner ||
		report.PromptTurnResponseCommitQuarantinePassesControl ||
		report.PromptTurnResponseCommitQuarantineFlushesPendingResponse ||
		report.EmitsPromptTurnResponseCommitQuarantineContent ||
		report.StoresPromptTurnResponseCommitQuarantinePayload {
		t.Fatalf("unexpected server prompt turn response commit quarantine report: %#v", report)
	}
}
