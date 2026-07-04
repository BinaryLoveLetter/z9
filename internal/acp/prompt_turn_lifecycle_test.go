package acp

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestACPPromptTurnTerminalResponseDeliveryReportsBlockedChecks(t *testing.T) {
	report, err := NewACPPromptTurnTerminalResponseDelivery().Evaluate(ACPPromptTurnTerminalResponseDeliveryRequest{
		ACPPromptTurnResponseCommitQuarantineRequest: ACPPromptTurnResponseCommitQuarantineRequest{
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
		},
	})
	if err != nil {
		t.Fatalf("Evaluate prompt turn terminal response delivery: %v", err)
	}
	if report.Mode != "non_executing_prompt_turn_terminal_response_delivery" ||
		report.SessionID != "session-1" ||
		report.AdapterRunID != "run-1" ||
		report.Source != MethodSessionPrompt ||
		report.StopReason != StopReasonRefusal ||
		report.Readiness != "prompt_turn_terminal_response_delivery_blocked" ||
		!report.Ready ||
		report.SafeSummary != "prompt turn terminal response delivery fixture blocked" ||
		len(report.BlockedReasons) != 7 ||
		len(report.PromptTurnTerminalResponseDeliveryChecks) != 41 ||
		report.ResponseCommitQuarantineReadiness != "prompt_turn_response_commit_quarantine_blocked" ||
		report.ResponseCommitQuarantineBlockedReasonCount != 7 ||
		report.ResponseCommitQuarantineCheckCount != 40 ||
		report.KillSwitchState != "engaged" ||
		!report.KillSwitchEngaged ||
		!report.RemoteEndpointClosed ||
		report.MaxTurnRequests != 8 ||
		report.ToolCallBudget != 5 ||
		report.EventCount != 2 ||
		report.PendingUpdateCount != 1 ||
		report.PendingPermissionRequestCount != 0 ||
		report.PromptTurnTerminalResponseDeliveryMode != "non_executing_prompt_turn_terminal_response_delivery" ||
		report.PromptTurnTerminalResponseDeliveryReady ||
		!report.PromptTurnTerminalResponseDeliverySkeleton ||
		report.PromptTurnTerminalResponseDeliveryAllowed ||
		report.PromptTurnTerminalResponseDeliveryMethodCallable ||
		!report.PromptTurnTerminalResponseDeliveryEvaluatesResponseCommitQuarantine ||
		report.PromptTurnTerminalResponseDeliveryResponseCommitQuarantineReady ||
		report.PromptTurnTerminalResponseDeliverySwitchEnabled ||
		report.PromptTurnTerminalResponseDeliveryKillSwitchDisengaged ||
		report.PromptTurnTerminalResponseDeliveryPolicyReady ||
		report.PromptTurnTerminalResponseEnvelopeReady ||
		report.PromptTurnSingleTerminalResponseReady ||
		report.PromptTurnClientDeliveryBarrierReady ||
		report.PromptTurnTerminalResponseDeliveryRedactionReady ||
		!report.PromptTurnTerminalResponseDeliveryRemoteEndpointClosed ||
		!report.PromptTurnTerminalResponseDeliveryNoStorePolicyReady ||
		report.PromptTurnTerminalResponseDeliveryBlockedReasonCount != 7 ||
		report.PromptTurnTerminalResponseDeliveryCheckCount != 41 ||
		report.PromptTurnTerminalResponseDeliverySummaryCount != 1 ||
		report.PromptTurnTerminalResponseDeliveryCallsAdapter ||
		report.PromptTurnTerminalResponseDeliveryConsumesAdapterResult ||
		report.PromptTurnTerminalResponseDeliveryStartsRunner ||
		report.PromptTurnTerminalResponseDeliveryPassesControl ||
		report.PromptTurnTerminalResponseDeliveryCallsModelRunner ||
		report.PromptTurnTerminalResponseDeliveryCallsToolRunner ||
		report.PromptTurnTerminalResponseDeliveryStartsModelRunner ||
		report.PromptTurnTerminalResponseDeliveryStartsToolRunner ||
		report.PromptTurnTerminalResponseDeliveryFlushesPendingResponse ||
		report.PromptTurnTerminalResponseDeliveryCompletesPrompt ||
		report.PromptTurnTerminalResponseDeliveryDispatchesClientResponse ||
		report.EmitsPromptTurnTerminalResponseDeliveryContent ||
		report.StoresPromptTurnTerminalResponseDeliveryPayload ||
		report.CallsAdapter ||
		report.ConsumesAdapterResult ||
		report.CallsModelRunner ||
		report.CallsToolRunner ||
		report.StartsModelRunner ||
		report.StartsToolRunner ||
		report.ModelExecutionStartEnabled ||
		report.ToolExecutionStartEnabled ||
		!report.Redacted {
		t.Fatalf("unexpected prompt turn terminal response delivery report: %#v", report)
	}
	for index, expected := range []struct {
		condition     string
		requiredState string
		actualState   string
		ready         bool
		reason        string
	}{
		{"prompt_turn_response_commit_quarantine", "ready", "not_ready", false, "prompt_turn_terminal_response_delivery_response_commit_quarantine_not_ready"},
		{"prompt_turn_terminal_response_delivery_switch", "enabled", "disabled", false, "prompt_turn_terminal_response_delivery_switch_disabled"},
		{"prompt_turn_terminal_response_delivery_policy", "ready", "not_ready", false, "prompt_turn_terminal_response_delivery_policy_not_ready"},
	} {
		check := report.PromptTurnTerminalResponseDeliveryChecks[index]
		if check.Condition != expected.condition ||
			check.RequiredState != expected.requiredState ||
			check.ActualState != expected.actualState ||
			check.Ready != expected.ready ||
			!check.BlocksPromptTurnTerminalResponse ||
			check.BlockedReason != expected.reason {
			t.Fatalf("unexpected prompt turn terminal response delivery check %d: %#v", index, check)
		}
	}
	blockedReasons := strings.Join(report.BlockedReasons, ",")
	for _, reason := range []string{
		"prompt_turn_terminal_response_delivery_response_commit_quarantine_not_ready",
		"prompt_turn_terminal_response_delivery_switch_disabled",
		"prompt_turn_terminal_response_delivery_policy_not_ready",
		"prompt_turn_terminal_response_delivery_envelope_not_ready",
		"prompt_turn_terminal_response_delivery_single_terminal_response_not_ready",
		"prompt_turn_terminal_response_delivery_client_delivery_barrier_not_ready",
		"prompt_turn_terminal_response_delivery_redaction_not_ready",
	} {
		if !strings.Contains(blockedReasons, reason) {
			t.Fatalf("prompt turn terminal response delivery missing blocked reason %q: %#v", reason, report.BlockedReasons)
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
		report.StoresPromptTurnTerminalResponseDeliveryPayload ||
		report.StoresToolOutput || report.StoresRawInput || report.StoresRawOutput ||
		report.StoresUsageCost || report.StoresDiffContent || report.StoresFileContent ||
		report.StoresStdoutStderr {
		t.Fatalf("prompt turn terminal response delivery report must stay non-executing and non-storing: %#v", report)
	}

	readyRequest := newReadyPromptTurnTerminalResponseDeliveryRequest()
	readyReport, err := NewACPPromptTurnTerminalResponseDelivery().Evaluate(readyRequest)
	if err != nil {
		t.Fatalf("Evaluate prompt turn terminal response delivery ready case: %v", err)
	}
	if readyReport.Readiness != "prompt_turn_terminal_response_delivery_ready" ||
		readyReport.SafeSummary != "prompt turn terminal response delivery fixture ready" ||
		len(readyReport.BlockedReasons) != 0 ||
		readyReport.ResponseCommitQuarantineReadiness != "prompt_turn_response_commit_quarantine_ready" ||
		readyReport.ResponseCommitQuarantineBlockedReasonCount != 0 ||
		!readyReport.PromptTurnTerminalResponseDeliveryReady ||
		!readyReport.PromptTurnTerminalResponseDeliveryAllowed ||
		readyReport.PromptTurnTerminalResponseDeliveryMethodCallable ||
		!readyReport.PromptTurnTerminalResponseDeliveryResponseCommitQuarantineReady ||
		!readyReport.PromptTurnTerminalResponseDeliverySwitchEnabled ||
		!readyReport.PromptTurnTerminalResponseDeliveryKillSwitchDisengaged ||
		!readyReport.PromptTurnTerminalResponseDeliveryPolicyReady ||
		!readyReport.PromptTurnTerminalResponseEnvelopeReady ||
		!readyReport.PromptTurnSingleTerminalResponseReady ||
		!readyReport.PromptTurnClientDeliveryBarrierReady ||
		!readyReport.PromptTurnTerminalResponseDeliveryRedactionReady ||
		!readyReport.PromptTurnTerminalResponseDeliveryRemoteEndpointClosed ||
		!readyReport.PromptTurnTerminalResponseDeliveryNoStorePolicyReady ||
		readyReport.PromptTurnTerminalResponseDeliveryCallsAdapter ||
		readyReport.PromptTurnTerminalResponseDeliveryConsumesAdapterResult ||
		readyReport.PromptTurnTerminalResponseDeliveryStartsRunner ||
		readyReport.PromptTurnTerminalResponseDeliveryPassesControl ||
		readyReport.PromptTurnTerminalResponseDeliveryFlushesPendingResponse ||
		readyReport.PromptTurnTerminalResponseDeliveryCompletesPrompt ||
		readyReport.PromptTurnTerminalResponseDeliveryDispatchesClientResponse ||
		readyReport.EmitsPromptTurnTerminalResponseDeliveryContent ||
		readyReport.StoresPromptTurnTerminalResponseDeliveryPayload {
		t.Fatalf("unexpected ready prompt turn terminal response delivery report: %#v", readyReport)
	}
	blockedRequest := readyRequest
	blockedRequest.PromptTurnResponseCommitQuarantinePolicyReady = false
	blockedRequest.PromptTurnTerminalResponseDeliveryPolicyReady = false
	blockedRequest.ModelRunnerStartEnabled = true
	blockedRequest.PromptTurnTerminalResponseDeliveryPayloadStorageEnabled = true
	blockedReport, err := NewACPPromptTurnTerminalResponseDelivery().Evaluate(blockedRequest)
	if err != nil {
		t.Fatalf("Evaluate prompt turn terminal response delivery blocked case: %v", err)
	}
	blockedReasons = strings.Join(blockedReport.BlockedReasons, ",")
	if len(blockedReport.BlockedReasons) != 5 ||
		!strings.Contains(blockedReasons, "prompt_turn_terminal_response_delivery_response_commit_quarantine_not_ready") ||
		!strings.Contains(blockedReasons, "prompt_turn_terminal_response_delivery_policy_not_ready") ||
		!strings.Contains(blockedReasons, "prompt_turn_terminal_response_delivery_no_store_policy_not_ready") ||
		!strings.Contains(blockedReasons, "prompt_turn_terminal_response_delivery_model_runner_start_enabled") ||
		!strings.Contains(blockedReasons, "prompt_turn_terminal_response_delivery_payload_storage_enabled") ||
		blockedReport.PromptTurnTerminalResponseDeliveryAllowed ||
		blockedReport.PromptTurnTerminalResponseDeliveryCallsAdapter ||
		blockedReport.PromptTurnTerminalResponseDeliveryConsumesAdapterResult ||
		blockedReport.PromptTurnTerminalResponseDeliveryStartsRunner ||
		blockedReport.PromptTurnTerminalResponseDeliveryCallsModelRunner ||
		blockedReport.StoresPromptTurnTerminalResponseDeliveryPayload {
		t.Fatalf("unexpected blocked prompt turn terminal response delivery report: %#v", blockedReport)
	}

	data, err := json.Marshal(report)
	if err != nil {
		t.Fatalf("marshal prompt turn terminal response delivery report: %v", err)
	}
	body := string(data)
	for _, forbidden := range []string{"demo-secret", "sk-testsecret", `"prompt"`, `"message"`, `"rawInput"`, `"rawOutput"`, `"toolOutput"`, `"content"`, `"cost"`} {
		if strings.Contains(body, forbidden) {
			t.Fatalf("prompt turn terminal response delivery report leaked forbidden field/value %q: %s", forbidden, body)
		}
	}
	for name, mutate := range map[string]func(*ACPPromptTurnTerminalResponseDeliveryRequest){
		"max turn requests": func(request *ACPPromptTurnTerminalResponseDeliveryRequest) {
			request.MaxTurnRequests = -1
		},
		"tool call budget": func(request *ACPPromptTurnTerminalResponseDeliveryRequest) {
			request.ToolCallBudget = -1
		},
		"event count": func(request *ACPPromptTurnTerminalResponseDeliveryRequest) {
			request.EventCount = -1
		},
		"pending update count": func(request *ACPPromptTurnTerminalResponseDeliveryRequest) {
			request.PendingUpdateCount = -1
		},
		"pending permission request count": func(request *ACPPromptTurnTerminalResponseDeliveryRequest) {
			request.PendingPermissionRequestCount = -1
		},
	} {
		request := ACPPromptTurnTerminalResponseDeliveryRequest{}
		mutate(&request)
		if _, err := NewACPPromptTurnTerminalResponseDelivery().Evaluate(request); err == nil {
			t.Fatalf("expected negative %s error", name)
		}
	}

	srv := NewServer("test")
	sessionID := createSessionForTest(t, srv)
	if _, err := srv.NewPromptTurnTerminalResponseDeliveryReport(newPromptTurnTerminalResponseDeliveryRequestForSession("missing-session", "")); err == nil {
		t.Fatal("expected unknown session error")
	}
	if _, err := srv.NewPromptTurnTerminalResponseDeliveryReport(newPromptTurnTerminalResponseDeliveryRequestForSession(sessionID, "missing-run")); err == nil {
		t.Fatal("expected adapter run mismatch error")
	}
	run, err := srv.beginPromptRun(sessionID, json.RawMessage(`"prompt-1"`))
	if err != nil {
		t.Fatalf("beginPromptRun: %v", err)
	}
	defer func() {
		_, _, _ = srv.finishPromptRun(sessionID, run.ID, StopReasonRefusal, "prompt_run_registry_non_executing_skeleton")
	}()
	report, err = srv.NewPromptTurnTerminalResponseDeliveryReport(newPromptTurnTerminalResponseDeliveryRequestForSession(sessionID, run.ID))
	if err != nil {
		t.Fatalf("NewPromptTurnTerminalResponseDeliveryReport: %v", err)
	}
	if !report.PromptTurnTerminalResponseDeliverySkeleton ||
		report.SessionID != sessionID ||
		report.AdapterRunID != run.ID ||
		report.PromptTurnTerminalResponseDeliveryBlockedReasonCount != 7 ||
		report.PromptTurnTerminalResponseDeliveryCheckCount != 41 ||
		report.PromptTurnTerminalResponseDeliveryCallsAdapter ||
		report.PromptTurnTerminalResponseDeliveryConsumesAdapterResult ||
		report.PromptTurnTerminalResponseDeliveryStartsRunner ||
		report.PromptTurnTerminalResponseDeliveryPassesControl ||
		report.PromptTurnTerminalResponseDeliveryFlushesPendingResponse ||
		report.EmitsPromptTurnTerminalResponseDeliveryContent ||
		report.StoresPromptTurnTerminalResponseDeliveryPayload {
		t.Fatalf("unexpected server prompt turn terminal response delivery report: %#v", report)
	}
}

func TestACPPromptTurnCompletionStateCommitReportsBlockedChecks(t *testing.T) {
	report, err := NewACPPromptTurnCompletionStateCommit().Evaluate(ACPPromptTurnCompletionStateCommitRequest{
		ACPPromptTurnTerminalResponseDeliveryRequest: ACPPromptTurnTerminalResponseDeliveryRequest{
			ACPPromptTurnResponseCommitQuarantineRequest: ACPPromptTurnResponseCommitQuarantineRequest{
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
			},
		},
	})
	if err != nil {
		t.Fatalf("Evaluate prompt turn completion state commit: %v", err)
	}
	if report.Mode != "non_executing_prompt_turn_completion_state_commit" ||
		report.SessionID != "session-1" ||
		report.AdapterRunID != "run-1" ||
		report.Source != MethodSessionPrompt ||
		report.StopReason != StopReasonRefusal ||
		report.Readiness != "prompt_turn_completion_state_commit_blocked" ||
		!report.Ready ||
		report.SafeSummary != "prompt turn completion state commit fixture blocked" ||
		len(report.BlockedReasons) != 7 ||
		len(report.PromptTurnCompletionStateCommitChecks) != 42 ||
		report.TerminalResponseDeliveryReadiness != "prompt_turn_terminal_response_delivery_blocked" ||
		report.TerminalResponseDeliveryBlockedReasonCount != 7 ||
		report.TerminalResponseDeliveryCheckCount != 41 ||
		report.KillSwitchState != "engaged" ||
		!report.KillSwitchEngaged ||
		!report.RemoteEndpointClosed ||
		report.MaxTurnRequests != 8 ||
		report.ToolCallBudget != 5 ||
		report.EventCount != 2 ||
		report.PendingUpdateCount != 1 ||
		report.PendingPermissionRequestCount != 0 ||
		report.PromptTurnCompletionStateCommitMode != "non_executing_prompt_turn_completion_state_commit" ||
		report.PromptTurnCompletionStateCommitReady ||
		!report.PromptTurnCompletionStateCommitSkeleton ||
		report.PromptTurnCompletionStateCommitAllowed ||
		report.PromptTurnCompletionStateCommitMethodCallable ||
		!report.PromptTurnCompletionStateCommitEvaluatesTerminalResponseDelivery ||
		report.PromptTurnCompletionStateCommitTerminalResponseDeliveryReady ||
		report.PromptTurnCompletionStateCommitSwitchEnabled ||
		report.PromptTurnCompletionStateCommitKillSwitchDisengaged ||
		report.PromptTurnCompletionStateCommitPolicyReady ||
		report.PromptTurnCompletionStateEnvelopeReady ||
		report.PromptTurnSingleTerminalCompletionReady ||
		report.PromptTurnCompletionStatePersistenceBarrierReady ||
		report.PromptTurnCompletionStateCommitRedactionReady ||
		!report.PromptTurnCompletionStateCommitRemoteEndpointClosed ||
		!report.PromptTurnCompletionStateCommitNoStorePolicyReady ||
		report.PromptTurnCompletionStateCommitBlockedReasonCount != 7 ||
		report.PromptTurnCompletionStateCommitCheckCount != 42 ||
		report.PromptTurnCompletionStateCommitSummaryCount != 1 ||
		report.PromptTurnCompletionStateCommitCallsAdapter ||
		report.PromptTurnCompletionStateCommitConsumesAdapterResult ||
		report.PromptTurnCompletionStateCommitStartsRunner ||
		report.PromptTurnCompletionStateCommitPassesControl ||
		report.PromptTurnCompletionStateCommitCallsModelRunner ||
		report.PromptTurnCompletionStateCommitCallsToolRunner ||
		report.PromptTurnCompletionStateCommitStartsModelRunner ||
		report.PromptTurnCompletionStateCommitStartsToolRunner ||
		report.PromptTurnCompletionStateCommitFlushesPendingResponse ||
		report.PromptTurnCompletionStateCommitCompletesPrompt ||
		report.PromptTurnCompletionStateCommitDispatchesClientResponse ||
		report.EmitsPromptTurnCompletionStateCommitContent ||
		report.StoresPromptTurnCompletionStateCommitPayload ||
		report.CallsAdapter ||
		report.ConsumesAdapterResult ||
		report.CallsModelRunner ||
		report.CallsToolRunner ||
		report.StartsModelRunner ||
		report.StartsToolRunner ||
		report.ModelExecutionStartEnabled ||
		report.ToolExecutionStartEnabled ||
		!report.Redacted {
		t.Fatalf("unexpected prompt turn completion state commit report: %#v", report)
	}
	for index, expected := range []struct {
		condition     string
		requiredState string
		actualState   string
		ready         bool
		reason        string
	}{
		{"prompt_turn_terminal_response_delivery", "ready", "not_ready", false, "prompt_turn_completion_state_commit_terminal_response_delivery_not_ready"},
		{"prompt_turn_completion_state_commit_switch", "enabled", "disabled", false, "prompt_turn_completion_state_commit_switch_disabled"},
		{"prompt_turn_completion_state_commit_policy", "ready", "not_ready", false, "prompt_turn_completion_state_commit_policy_not_ready"},
	} {
		check := report.PromptTurnCompletionStateCommitChecks[index]
		if check.Condition != expected.condition ||
			check.RequiredState != expected.requiredState ||
			check.ActualState != expected.actualState ||
			check.Ready != expected.ready ||
			!check.BlocksPromptTurnCompletionStateCommit ||
			check.BlockedReason != expected.reason {
			t.Fatalf("unexpected prompt turn completion state commit check %d: %#v", index, check)
		}
	}
	blockedReasons := strings.Join(report.BlockedReasons, ",")
	for _, reason := range []string{
		"prompt_turn_completion_state_commit_terminal_response_delivery_not_ready",
		"prompt_turn_completion_state_commit_switch_disabled",
		"prompt_turn_completion_state_commit_policy_not_ready",
		"prompt_turn_completion_state_commit_envelope_not_ready",
		"prompt_turn_completion_state_commit_single_terminal_completion_not_ready",
		"prompt_turn_completion_state_commit_persistence_barrier_not_ready",
		"prompt_turn_completion_state_commit_redaction_not_ready",
	} {
		if !strings.Contains(blockedReasons, reason) {
			t.Fatalf("prompt turn completion state commit missing blocked reason %q: %#v", reason, report.BlockedReasons)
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
		report.StoresPromptTurnTerminalResponseDeliveryPayload ||
		report.StoresPromptTurnCompletionStateCommitPayload ||
		report.StoresToolOutput || report.StoresRawInput || report.StoresRawOutput ||
		report.StoresUsageCost || report.StoresDiffContent || report.StoresFileContent ||
		report.StoresStdoutStderr {
		t.Fatalf("prompt turn completion state commit report must stay non-executing and non-storing: %#v", report)
	}

	readyRequest := newReadyPromptTurnCompletionStateCommitRequest()
	readyReport, err := NewACPPromptTurnCompletionStateCommit().Evaluate(readyRequest)
	if err != nil {
		t.Fatalf("Evaluate prompt turn completion state commit ready case: %v", err)
	}
	if readyReport.Readiness != "prompt_turn_completion_state_commit_ready" ||
		readyReport.SafeSummary != "prompt turn completion state commit fixture ready" ||
		len(readyReport.BlockedReasons) != 0 ||
		readyReport.TerminalResponseDeliveryReadiness != "prompt_turn_terminal_response_delivery_ready" ||
		readyReport.TerminalResponseDeliveryBlockedReasonCount != 0 ||
		!readyReport.PromptTurnCompletionStateCommitReady ||
		!readyReport.PromptTurnCompletionStateCommitAllowed ||
		readyReport.PromptTurnCompletionStateCommitMethodCallable ||
		!readyReport.PromptTurnCompletionStateCommitTerminalResponseDeliveryReady ||
		!readyReport.PromptTurnCompletionStateCommitSwitchEnabled ||
		!readyReport.PromptTurnCompletionStateCommitKillSwitchDisengaged ||
		!readyReport.PromptTurnCompletionStateCommitPolicyReady ||
		!readyReport.PromptTurnCompletionStateEnvelopeReady ||
		!readyReport.PromptTurnSingleTerminalCompletionReady ||
		!readyReport.PromptTurnCompletionStatePersistenceBarrierReady ||
		!readyReport.PromptTurnCompletionStateCommitRedactionReady ||
		!readyReport.PromptTurnCompletionStateCommitRemoteEndpointClosed ||
		!readyReport.PromptTurnCompletionStateCommitNoStorePolicyReady ||
		readyReport.PromptTurnCompletionStateCommitCallsAdapter ||
		readyReport.PromptTurnCompletionStateCommitConsumesAdapterResult ||
		readyReport.PromptTurnCompletionStateCommitStartsRunner ||
		readyReport.PromptTurnCompletionStateCommitPassesControl ||
		readyReport.PromptTurnCompletionStateCommitFlushesPendingResponse ||
		readyReport.PromptTurnCompletionStateCommitCompletesPrompt ||
		readyReport.PromptTurnCompletionStateCommitDispatchesClientResponse ||
		readyReport.EmitsPromptTurnCompletionStateCommitContent ||
		readyReport.StoresPromptTurnCompletionStateCommitPayload {
		t.Fatalf("unexpected ready prompt turn completion state commit report: %#v", readyReport)
	}
	blockedRequest := readyRequest
	blockedRequest.PromptTurnTerminalResponseDeliveryPolicyReady = false
	blockedRequest.PromptTurnCompletionStateCommitPolicyReady = false
	blockedRequest.ModelRunnerStartEnabled = true
	blockedRequest.PromptTurnCompletionStateCommitPayloadStorageEnabled = true
	blockedReport, err := NewACPPromptTurnCompletionStateCommit().Evaluate(blockedRequest)
	if err != nil {
		t.Fatalf("Evaluate prompt turn completion state commit blocked case: %v", err)
	}
	blockedReasons = strings.Join(blockedReport.BlockedReasons, ",")
	if len(blockedReport.BlockedReasons) != 5 ||
		!strings.Contains(blockedReasons, "prompt_turn_completion_state_commit_terminal_response_delivery_not_ready") ||
		!strings.Contains(blockedReasons, "prompt_turn_completion_state_commit_policy_not_ready") ||
		!strings.Contains(blockedReasons, "prompt_turn_completion_state_commit_no_store_policy_not_ready") ||
		!strings.Contains(blockedReasons, "prompt_turn_completion_state_commit_model_runner_start_enabled") ||
		!strings.Contains(blockedReasons, "prompt_turn_completion_state_commit_payload_storage_enabled") ||
		blockedReport.PromptTurnCompletionStateCommitAllowed ||
		blockedReport.PromptTurnCompletionStateCommitCallsAdapter ||
		blockedReport.PromptTurnCompletionStateCommitConsumesAdapterResult ||
		blockedReport.PromptTurnCompletionStateCommitStartsRunner ||
		blockedReport.PromptTurnCompletionStateCommitCallsModelRunner ||
		blockedReport.StoresPromptTurnCompletionStateCommitPayload {
		t.Fatalf("unexpected blocked prompt turn completion state commit report: %#v", blockedReport)
	}

	data, err := json.Marshal(report)
	if err != nil {
		t.Fatalf("marshal prompt turn completion state commit report: %v", err)
	}
	body := string(data)
	for _, forbidden := range []string{"demo-secret", "sk-testsecret", `"prompt"`, `"message"`, `"rawInput"`, `"rawOutput"`, `"toolOutput"`, `"content"`, `"cost"`} {
		if strings.Contains(body, forbidden) {
			t.Fatalf("prompt turn completion state commit report leaked forbidden field/value %q: %s", forbidden, body)
		}
	}
	for name, mutate := range map[string]func(*ACPPromptTurnCompletionStateCommitRequest){
		"max turn requests": func(request *ACPPromptTurnCompletionStateCommitRequest) {
			request.MaxTurnRequests = -1
		},
		"tool call budget": func(request *ACPPromptTurnCompletionStateCommitRequest) {
			request.ToolCallBudget = -1
		},
		"event count": func(request *ACPPromptTurnCompletionStateCommitRequest) {
			request.EventCount = -1
		},
		"pending update count": func(request *ACPPromptTurnCompletionStateCommitRequest) {
			request.PendingUpdateCount = -1
		},
		"pending permission request count": func(request *ACPPromptTurnCompletionStateCommitRequest) {
			request.PendingPermissionRequestCount = -1
		},
	} {
		request := ACPPromptTurnCompletionStateCommitRequest{}
		mutate(&request)
		if _, err := NewACPPromptTurnCompletionStateCommit().Evaluate(request); err == nil {
			t.Fatalf("expected negative %s error", name)
		}
	}

	srv := NewServer("test")
	sessionID := createSessionForTest(t, srv)
	if _, err := srv.NewPromptTurnCompletionStateCommitReport(newPromptTurnCompletionStateCommitRequestForSession("missing-session", "")); err == nil {
		t.Fatal("expected unknown session error")
	}
	if _, err := srv.NewPromptTurnCompletionStateCommitReport(newPromptTurnCompletionStateCommitRequestForSession(sessionID, "missing-run")); err == nil {
		t.Fatal("expected adapter run mismatch error")
	}
	run, err := srv.beginPromptRun(sessionID, json.RawMessage(`"prompt-1"`))
	if err != nil {
		t.Fatalf("beginPromptRun: %v", err)
	}
	defer func() {
		_, _, _ = srv.finishPromptRun(sessionID, run.ID, StopReasonRefusal, "prompt_run_registry_non_executing_skeleton")
	}()
	report, err = srv.NewPromptTurnCompletionStateCommitReport(newPromptTurnCompletionStateCommitRequestForSession(sessionID, run.ID))
	if err != nil {
		t.Fatalf("NewPromptTurnCompletionStateCommitReport: %v", err)
	}
	if !report.PromptTurnCompletionStateCommitSkeleton ||
		report.SessionID != sessionID ||
		report.AdapterRunID != run.ID ||
		report.PromptTurnCompletionStateCommitBlockedReasonCount != 7 ||
		report.PromptTurnCompletionStateCommitCheckCount != 42 ||
		report.PromptTurnCompletionStateCommitCallsAdapter ||
		report.PromptTurnCompletionStateCommitConsumesAdapterResult ||
		report.PromptTurnCompletionStateCommitStartsRunner ||
		report.PromptTurnCompletionStateCommitPassesControl ||
		report.PromptTurnCompletionStateCommitFlushesPendingResponse ||
		report.EmitsPromptTurnCompletionStateCommitContent ||
		report.StoresPromptTurnCompletionStateCommitPayload {
		t.Fatalf("unexpected server prompt turn completion state commit report: %#v", report)
	}
}

func TestACPPromptTurnLifecycleCloseReportsBlockedChecks(t *testing.T) {
	report, err := NewACPPromptTurnLifecycleClose().Evaluate(ACPPromptTurnLifecycleCloseRequest{
		ACPPromptTurnCompletionStateCommitRequest: newPromptTurnCompletionStateCommitRequestForSession("session-1", "run-1"),
	})
	if err != nil {
		t.Fatalf("Evaluate prompt turn lifecycle close: %v", err)
	}
	if report.Mode != "non_executing_prompt_turn_lifecycle_close" ||
		report.SessionID != "session-1" ||
		report.AdapterRunID != "run-1" ||
		report.Source != MethodSessionPrompt ||
		report.StopReason != StopReasonRefusal ||
		report.Readiness != "prompt_turn_lifecycle_close_blocked" ||
		!report.Ready ||
		report.SafeSummary != "prompt turn lifecycle close fixture blocked" ||
		len(report.BlockedReasons) != 7 ||
		len(report.PromptTurnLifecycleCloseChecks) != 43 ||
		report.CompletionStateCommitReadiness != "prompt_turn_completion_state_commit_blocked" ||
		report.CompletionStateCommitBlockedReasonCount != 7 ||
		report.CompletionStateCommitCheckCount != 42 ||
		report.KillSwitchState != "engaged" ||
		!report.KillSwitchEngaged ||
		!report.RemoteEndpointClosed ||
		report.PromptTurnLifecycleCloseMode != "non_executing_prompt_turn_lifecycle_close" ||
		report.PromptTurnLifecycleCloseReady ||
		!report.PromptTurnLifecycleCloseSkeleton ||
		report.PromptTurnLifecycleCloseAllowed ||
		report.PromptTurnLifecycleCloseMethodCallable ||
		!report.PromptTurnLifecycleCloseEvaluatesCompletionStateCommit ||
		report.PromptTurnLifecycleCloseCompletionStateCommitReady ||
		report.PromptTurnLifecycleCloseSwitchEnabled ||
		report.PromptTurnLifecycleCloseKillSwitchDisengaged ||
		report.PromptTurnLifecycleClosePolicyReady ||
		report.PromptTurnLifecycleCloseEnvelopeReady ||
		report.PromptTurnRunRegistryCloseReady ||
		report.PromptTurnLifecycleCloseAuditReady ||
		report.PromptTurnLifecycleCloseRedactionReady ||
		!report.PromptTurnLifecycleCloseRemoteEndpointClosed ||
		!report.PromptTurnLifecycleCloseNoStorePolicyReady ||
		report.PromptTurnLifecycleCloseBlockedReasonCount != 7 ||
		report.PromptTurnLifecycleCloseCheckCount != 43 ||
		report.PromptTurnLifecycleCloseSummaryCount != 1 ||
		report.PromptTurnLifecycleCloseCallsAdapter ||
		report.PromptTurnLifecycleCloseConsumesAdapterResult ||
		report.PromptTurnLifecycleCloseStartsRunner ||
		report.PromptTurnLifecycleClosePassesControl ||
		report.PromptTurnLifecycleCloseCallsModelRunner ||
		report.PromptTurnLifecycleCloseCallsToolRunner ||
		report.PromptTurnLifecycleCloseStartsModelRunner ||
		report.PromptTurnLifecycleCloseStartsToolRunner ||
		report.PromptTurnLifecycleCloseFlushesPendingResponse ||
		report.PromptTurnLifecycleCloseCompletesPrompt ||
		report.PromptTurnLifecycleCloseDispatchesClientResponse ||
		report.PromptTurnLifecycleCloseClosesRunRegistry ||
		report.EmitsPromptTurnLifecycleCloseContent ||
		report.StoresPromptTurnLifecycleClosePayload ||
		report.CallsAdapter ||
		report.ConsumesAdapterResult ||
		report.CallsModelRunner ||
		report.CallsToolRunner ||
		report.StartsModelRunner ||
		report.StartsToolRunner ||
		report.ModelExecutionStartEnabled ||
		report.ToolExecutionStartEnabled ||
		!report.Redacted {
		t.Fatalf("unexpected prompt turn lifecycle close report: %#v", report)
	}
	for index, expected := range []struct {
		condition     string
		requiredState string
		actualState   string
		ready         bool
		reason        string
	}{
		{"prompt_turn_completion_state_commit", "ready", "not_ready", false, "prompt_turn_lifecycle_close_completion_state_commit_not_ready"},
		{"prompt_turn_lifecycle_close_switch", "enabled", "disabled", false, "prompt_turn_lifecycle_close_switch_disabled"},
		{"prompt_turn_lifecycle_close_policy", "ready", "not_ready", false, "prompt_turn_lifecycle_close_policy_not_ready"},
	} {
		check := report.PromptTurnLifecycleCloseChecks[index]
		if check.Condition != expected.condition ||
			check.RequiredState != expected.requiredState ||
			check.ActualState != expected.actualState ||
			check.Ready != expected.ready ||
			!check.BlocksPromptTurnLifecycleClose ||
			check.BlockedReason != expected.reason {
			t.Fatalf("unexpected prompt turn lifecycle close check %d: %#v", index, check)
		}
	}
	blockedReasons := strings.Join(report.BlockedReasons, ",")
	for _, reason := range []string{
		"prompt_turn_lifecycle_close_completion_state_commit_not_ready",
		"prompt_turn_lifecycle_close_switch_disabled",
		"prompt_turn_lifecycle_close_policy_not_ready",
		"prompt_turn_lifecycle_close_envelope_not_ready",
		"prompt_turn_lifecycle_close_run_registry_close_not_ready",
		"prompt_turn_lifecycle_close_audit_not_ready",
		"prompt_turn_lifecycle_close_redaction_not_ready",
	} {
		if !strings.Contains(blockedReasons, reason) {
			t.Fatalf("prompt turn lifecycle close missing blocked reason %q: %#v", reason, report.BlockedReasons)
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
		report.StoresPromptTurnTerminalResponseDeliveryPayload ||
		report.StoresPromptTurnCompletionStateCommitPayload ||
		report.StoresPromptTurnLifecycleClosePayload ||
		report.StoresToolOutput || report.StoresRawInput || report.StoresRawOutput ||
		report.StoresUsageCost || report.StoresDiffContent || report.StoresFileContent ||
		report.StoresStdoutStderr {
		t.Fatalf("prompt turn lifecycle close report must stay non-executing and non-storing: %#v", report)
	}

	readyRequest := newReadyPromptTurnLifecycleCloseRequest()
	readyReport, err := NewACPPromptTurnLifecycleClose().Evaluate(readyRequest)
	if err != nil {
		t.Fatalf("Evaluate prompt turn lifecycle close ready case: %v", err)
	}
	if readyReport.Readiness != "prompt_turn_lifecycle_close_ready" ||
		readyReport.SafeSummary != "prompt turn lifecycle close fixture ready" ||
		len(readyReport.BlockedReasons) != 0 ||
		readyReport.CompletionStateCommitReadiness != "prompt_turn_completion_state_commit_ready" ||
		readyReport.CompletionStateCommitBlockedReasonCount != 0 ||
		!readyReport.PromptTurnLifecycleCloseReady ||
		!readyReport.PromptTurnLifecycleCloseAllowed ||
		readyReport.PromptTurnLifecycleCloseMethodCallable ||
		!readyReport.PromptTurnLifecycleCloseCompletionStateCommitReady ||
		!readyReport.PromptTurnLifecycleCloseSwitchEnabled ||
		!readyReport.PromptTurnLifecycleCloseKillSwitchDisengaged ||
		!readyReport.PromptTurnLifecycleClosePolicyReady ||
		!readyReport.PromptTurnLifecycleCloseEnvelopeReady ||
		!readyReport.PromptTurnRunRegistryCloseReady ||
		!readyReport.PromptTurnLifecycleCloseAuditReady ||
		!readyReport.PromptTurnLifecycleCloseRedactionReady ||
		!readyReport.PromptTurnLifecycleCloseRemoteEndpointClosed ||
		!readyReport.PromptTurnLifecycleCloseNoStorePolicyReady ||
		readyReport.PromptTurnLifecycleCloseCallsAdapter ||
		readyReport.PromptTurnLifecycleCloseConsumesAdapterResult ||
		readyReport.PromptTurnLifecycleCloseStartsRunner ||
		readyReport.PromptTurnLifecycleClosePassesControl ||
		readyReport.PromptTurnLifecycleCloseFlushesPendingResponse ||
		readyReport.PromptTurnLifecycleCloseCompletesPrompt ||
		readyReport.PromptTurnLifecycleCloseDispatchesClientResponse ||
		readyReport.PromptTurnLifecycleCloseClosesRunRegistry ||
		readyReport.EmitsPromptTurnLifecycleCloseContent ||
		readyReport.StoresPromptTurnLifecycleClosePayload {
		t.Fatalf("unexpected ready prompt turn lifecycle close report: %#v", readyReport)
	}
	blockedRequest := readyRequest
	blockedRequest.PromptTurnCompletionStateCommitPolicyReady = false
	blockedRequest.PromptTurnLifecycleClosePolicyReady = false
	blockedRequest.ModelRunnerStartEnabled = true
	blockedRequest.PromptTurnLifecycleClosePayloadStorageEnabled = true
	blockedReport, err := NewACPPromptTurnLifecycleClose().Evaluate(blockedRequest)
	if err != nil {
		t.Fatalf("Evaluate prompt turn lifecycle close blocked case: %v", err)
	}
	blockedReasons = strings.Join(blockedReport.BlockedReasons, ",")
	if len(blockedReport.BlockedReasons) != 5 ||
		!strings.Contains(blockedReasons, "prompt_turn_lifecycle_close_completion_state_commit_not_ready") ||
		!strings.Contains(blockedReasons, "prompt_turn_lifecycle_close_policy_not_ready") ||
		!strings.Contains(blockedReasons, "prompt_turn_lifecycle_close_no_store_policy_not_ready") ||
		!strings.Contains(blockedReasons, "prompt_turn_lifecycle_close_model_runner_start_enabled") ||
		!strings.Contains(blockedReasons, "prompt_turn_lifecycle_close_payload_storage_enabled") ||
		blockedReport.PromptTurnLifecycleCloseAllowed ||
		blockedReport.PromptTurnLifecycleCloseCallsAdapter ||
		blockedReport.PromptTurnLifecycleCloseConsumesAdapterResult ||
		blockedReport.PromptTurnLifecycleCloseStartsRunner ||
		blockedReport.PromptTurnLifecycleCloseCallsModelRunner ||
		blockedReport.PromptTurnLifecycleCloseClosesRunRegistry ||
		blockedReport.StoresPromptTurnLifecycleClosePayload {
		t.Fatalf("unexpected blocked prompt turn lifecycle close report: %#v", blockedReport)
	}

	data, err := json.Marshal(report)
	if err != nil {
		t.Fatalf("marshal prompt turn lifecycle close report: %v", err)
	}
	body := string(data)
	for _, forbidden := range []string{"demo-secret", "sk-testsecret", `"prompt"`, `"message"`, `"rawInput"`, `"rawOutput"`, `"toolOutput"`, `"content"`, `"cost"`} {
		if strings.Contains(body, forbidden) {
			t.Fatalf("prompt turn lifecycle close report leaked forbidden field/value %q: %s", forbidden, body)
		}
	}
	for name, mutate := range map[string]func(*ACPPromptTurnLifecycleCloseRequest){
		"max turn requests": func(request *ACPPromptTurnLifecycleCloseRequest) {
			request.MaxTurnRequests = -1
		},
		"tool call budget": func(request *ACPPromptTurnLifecycleCloseRequest) {
			request.ToolCallBudget = -1
		},
		"event count": func(request *ACPPromptTurnLifecycleCloseRequest) {
			request.EventCount = -1
		},
		"pending update count": func(request *ACPPromptTurnLifecycleCloseRequest) {
			request.PendingUpdateCount = -1
		},
		"pending permission request count": func(request *ACPPromptTurnLifecycleCloseRequest) {
			request.PendingPermissionRequestCount = -1
		},
	} {
		request := ACPPromptTurnLifecycleCloseRequest{}
		mutate(&request)
		if _, err := NewACPPromptTurnLifecycleClose().Evaluate(request); err == nil {
			t.Fatalf("expected negative %s error", name)
		}
	}

	srv := NewServer("test")
	sessionID := createSessionForTest(t, srv)
	if _, err := srv.NewPromptTurnLifecycleCloseReport(newPromptTurnLifecycleCloseRequestForSession("missing-session", "")); err == nil {
		t.Fatal("expected unknown session error")
	}
	if _, err := srv.NewPromptTurnLifecycleCloseReport(newPromptTurnLifecycleCloseRequestForSession(sessionID, "missing-run")); err == nil {
		t.Fatal("expected adapter run mismatch error")
	}
	run, err := srv.beginPromptRun(sessionID, json.RawMessage(`"prompt-1"`))
	if err != nil {
		t.Fatalf("beginPromptRun: %v", err)
	}
	defer func() {
		_, _, _ = srv.finishPromptRun(sessionID, run.ID, StopReasonRefusal, "prompt_run_registry_non_executing_skeleton")
	}()
	report, err = srv.NewPromptTurnLifecycleCloseReport(newPromptTurnLifecycleCloseRequestForSession(sessionID, run.ID))
	if err != nil {
		t.Fatalf("NewPromptTurnLifecycleCloseReport: %v", err)
	}
	if !report.PromptTurnLifecycleCloseSkeleton ||
		report.SessionID != sessionID ||
		report.AdapterRunID != run.ID ||
		report.PromptTurnLifecycleCloseBlockedReasonCount != 7 ||
		report.PromptTurnLifecycleCloseCheckCount != 43 ||
		report.PromptTurnLifecycleCloseCallsAdapter ||
		report.PromptTurnLifecycleCloseConsumesAdapterResult ||
		report.PromptTurnLifecycleCloseStartsRunner ||
		report.PromptTurnLifecycleClosePassesControl ||
		report.PromptTurnLifecycleCloseFlushesPendingResponse ||
		report.PromptTurnLifecycleCloseClosesRunRegistry ||
		report.EmitsPromptTurnLifecycleCloseContent ||
		report.StoresPromptTurnLifecycleClosePayload {
		t.Fatalf("unexpected server prompt turn lifecycle close report: %#v", report)
	}
}
