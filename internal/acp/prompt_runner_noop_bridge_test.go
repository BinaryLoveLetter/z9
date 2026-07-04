package acp

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestACPPromptRunnerNoOpEventUpdateBridgeReportsBlockedChecks(t *testing.T) {
	report, err := NewACPPromptRunnerNoOpEventUpdateBridge().Evaluate(ACPPromptRunnerNoOpEventUpdateBridgeRequest{
		SessionID:                     "session-1",
		AdapterRunID:                  "run-1",
		Source:                        MethodSessionPrompt,
		StopReason:                    StopReasonRefusal,
		MaxTurnRequests:               4,
		ToolCallBudget:                2,
		EventCount:                    3,
		PendingUpdateCount:            1,
		PendingPermissionRequestCount: 1,
	})
	if err != nil {
		t.Fatalf("Evaluate prompt runner no-op event/update bridge: %v", err)
	}
	if report.Mode != "non_executing_prompt_runner_noop_event_update_bridge" ||
		report.SessionID != "session-1" ||
		report.AdapterRunID != "run-1" ||
		report.Source != MethodSessionPrompt ||
		report.StopReason != StopReasonRefusal ||
		report.Readiness != "noop_event_update_bridge_blocked" ||
		!report.Ready ||
		report.SafeSummary != "prompt runner no-op event/update bridge fixture blocked" ||
		len(report.BlockedReasons) != 9 ||
		len(report.BridgeChecks) != 26 ||
		report.NoOpHarnessReadiness != "noop_activation_harness_blocked" ||
		report.NoOpHarnessBlockedReasonCount != 10 ||
		report.NoOpEventBridgeSwitchEnabled ||
		report.NoOpEventSequenceReady ||
		report.NoOpUpdateEnvelopeReady ||
		report.NoOpCompletionEnvelopeReady ||
		report.NoOpCancelEnvelopeReady ||
		report.NoOpUpdateRedactionReady ||
		report.NoOpCompletionStopReasonReady ||
		report.NoOpCancelStopReasonReady ||
		report.MaxTurnRequests != 4 ||
		report.ToolCallBudget != 2 ||
		report.EventCount != 3 ||
		report.PendingUpdateCount != 1 ||
		report.PendingPermissionRequestCount != 1 ||
		report.PromptRunnerNoOpEventUpdateBridgeReady ||
		!report.PromptRunnerNoOpEventUpdateBridgeSkeleton ||
		report.PromptRunnerNoOpEventUpdateBridgeAllowed ||
		report.PromptRunnerNoOpEventUpdateBridgeMethodCallable ||
		!report.PromptRunnerNoOpEventUpdateBridgeEvaluatesNoOpHarness ||
		report.PromptRunnerNoOpEventUpdateBridgeNoOpHarnessReady ||
		report.PromptRunnerNoOpEventUpdateBridgeSwitchEnabled ||
		report.PromptRunnerNoOpEventUpdateBridgeEventSequenceReady ||
		report.PromptRunnerNoOpEventUpdateBridgeUpdateEnvelopeReady ||
		report.PromptRunnerNoOpEventUpdateBridgeCompletionEnvelopeReady ||
		report.PromptRunnerNoOpEventUpdateBridgeCancelEnvelopeReady ||
		report.PromptRunnerNoOpEventUpdateBridgeUpdateRedactionReady ||
		report.PromptRunnerNoOpEventUpdateBridgeCompletionStopReasonReady ||
		report.PromptRunnerNoOpEventUpdateBridgeCancelStopReasonReady ||
		!report.PromptRunnerNoOpEventUpdateBridgeNoStorePolicyReady ||
		report.PromptRunnerNoOpEventUpdateBridgeBlockedReasonCount != 9 ||
		report.PromptRunnerNoOpEventUpdateBridgeCheckCount != 26 ||
		report.PromptRunnerNoOpEventUpdateBridgeSummaryCount != 1 ||
		report.PromptRunnerNoOpEventUpdateBridgeConsumesRunnerEvents ||
		report.PromptRunnerNoOpEventUpdateBridgeConsumesRunnerCompletion ||
		report.PromptRunnerNoOpEventUpdateBridgeConsumesRunnerResult ||
		report.PromptRunnerNoOpEventUpdateBridgeDispatchesClientUpdate ||
		report.PromptRunnerNoOpEventUpdateBridgeStartsRunner ||
		report.PromptRunnerNoOpEventUpdateBridgePassesControl ||
		report.PromptRunnerNoOpEventUpdateBridgeCallsModelRunner ||
		report.PromptRunnerNoOpEventUpdateBridgeCallsToolRunner ||
		report.PromptRunnerNoOpEventUpdateBridgeStartsModelRunner ||
		report.PromptRunnerNoOpEventUpdateBridgeStartsToolRunner ||
		report.EmitsPromptRunnerNoOpEventUpdateBridgeContent ||
		report.CallsModelRunner ||
		report.CallsToolRunner ||
		report.StartsModelRunner ||
		report.StartsToolRunner ||
		report.ModelExecutionStartEnabled ||
		report.ToolExecutionStartEnabled ||
		!report.Redacted {
		t.Fatalf("unexpected prompt runner no-op event/update bridge report: %#v", report)
	}
	for index, expected := range []struct {
		condition     string
		requiredState string
		actualState   string
		ready         bool
		reason        string
	}{
		{"no_op_activation_harness", "ready", "not_ready", false, "prompt_runner_noop_event_update_bridge_harness_not_ready"},
		{"no_op_event_bridge_switch", "enabled", "disabled", false, "prompt_runner_noop_event_update_bridge_switch_disabled"},
		{"no_op_event_sequence", "ready", "not_ready", false, "prompt_runner_noop_event_update_bridge_event_sequence_not_ready"},
	} {
		check := report.BridgeChecks[index]
		if check.Condition != expected.condition ||
			check.RequiredState != expected.requiredState ||
			check.ActualState != expected.actualState ||
			check.Ready != expected.ready ||
			check.BlockedReason != expected.reason {
			t.Fatalf("unexpected prompt runner no-op event/update bridge check %d: %#v", index, check)
		}
	}
	blockedReasons := strings.Join(report.BlockedReasons, ",")
	for _, reason := range []string{
		"prompt_runner_noop_event_update_bridge_harness_not_ready",
		"prompt_runner_noop_event_update_bridge_switch_disabled",
		"prompt_runner_noop_event_update_bridge_event_sequence_not_ready",
		"prompt_runner_noop_event_update_bridge_update_envelope_not_ready",
		"prompt_runner_noop_event_update_bridge_completion_envelope_not_ready",
		"prompt_runner_noop_event_update_bridge_cancel_envelope_not_ready",
		"prompt_runner_noop_event_update_bridge_update_redaction_not_ready",
		"prompt_runner_noop_event_update_bridge_completion_stop_reason_not_ready",
		"prompt_runner_noop_event_update_bridge_cancel_stop_reason_not_ready",
	} {
		if !strings.Contains(blockedReasons, reason) {
			t.Fatalf("prompt runner no-op event/update bridge missing blocked reason %q: %#v", reason, report.BlockedReasons)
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
		report.StoresToolOutput || report.StoresRawInput || report.StoresRawOutput ||
		report.StoresUsageCost || report.StoresDiffContent || report.StoresFileContent ||
		report.StoresStdoutStderr {
		t.Fatalf("prompt runner no-op event/update bridge report must stay non-executing and non-storing: %#v", report)
	}

	readyRequest := ACPPromptRunnerNoOpEventUpdateBridgeRequest{
		KillSwitchConfigState:             "off",
		ActivationSwitchEnabled:           true,
		ModelRunnerSwitchEnabled:          true,
		ToolRunnerSwitchEnabled:           true,
		RollbackSwitchEnabled:             true,
		ImplementationSwitchEnabled:       true,
		RollbackPlanReady:                 true,
		LocalOnlyBoundaryReady:            true,
		OperatorConfirmationBoundaryReady: true,
		TestGateReady:                     true,
		NoOpHarnessSwitchEnabled:          true,
		NoOpAdapterWiringReady:            true,
		NoOpRollbackBindingReady:          true,
		NoOpAuditBindingReady:             true,
		NoOpUpdateBindingReady:            true,
		NoOpCancelBindingReady:            true,
		NoOpPermissionBoundaryReady:       true,
		NoOpResultEnvelopeReady:           true,
		NoOpCompletionPolicyReady:         true,
		NoOpEventBridgeSwitchEnabled:      true,
		NoOpEventSequenceReady:            true,
		NoOpUpdateEnvelopeReady:           true,
		NoOpCompletionEnvelopeReady:       true,
		NoOpCancelEnvelopeReady:           true,
		NoOpUpdateRedactionReady:          true,
		NoOpCompletionStopReasonReady:     true,
		NoOpCancelStopReasonReady:         true,
	}
	readyReport, err := NewACPPromptRunnerNoOpEventUpdateBridge().Evaluate(readyRequest)
	if err != nil {
		t.Fatalf("Evaluate prompt runner no-op event/update bridge ready case: %v", err)
	}
	if readyReport.Readiness != "noop_event_update_bridge_ready" ||
		len(readyReport.BlockedReasons) != 0 ||
		!readyReport.PromptRunnerNoOpEventUpdateBridgeReady ||
		!readyReport.PromptRunnerNoOpEventUpdateBridgeAllowed ||
		readyReport.PromptRunnerNoOpEventUpdateBridgeMethodCallable ||
		!readyReport.PromptRunnerNoOpEventUpdateBridgeNoOpHarnessReady ||
		!readyReport.PromptRunnerNoOpEventUpdateBridgeSwitchEnabled ||
		!readyReport.PromptRunnerNoOpEventUpdateBridgeEventSequenceReady ||
		!readyReport.PromptRunnerNoOpEventUpdateBridgeUpdateEnvelopeReady ||
		!readyReport.PromptRunnerNoOpEventUpdateBridgeCompletionEnvelopeReady ||
		!readyReport.PromptRunnerNoOpEventUpdateBridgeCancelEnvelopeReady ||
		!readyReport.PromptRunnerNoOpEventUpdateBridgeUpdateRedactionReady ||
		!readyReport.PromptRunnerNoOpEventUpdateBridgeCompletionStopReasonReady ||
		!readyReport.PromptRunnerNoOpEventUpdateBridgeCancelStopReasonReady ||
		!readyReport.PromptRunnerNoOpEventUpdateBridgeNoStorePolicyReady ||
		readyReport.PromptRunnerNoOpEventUpdateBridgeStartsRunner ||
		readyReport.PromptRunnerNoOpEventUpdateBridgePassesControl ||
		readyReport.PromptRunnerNoOpEventUpdateBridgeConsumesRunnerEvents ||
		readyReport.PromptRunnerNoOpEventUpdateBridgeDispatchesClientUpdate ||
		readyReport.StoresPromptRunnerNoOpEventUpdateBridgePayload {
		t.Fatalf("unexpected ready prompt runner no-op event/update bridge report: %#v", readyReport)
	}
	blockedRequest := readyRequest
	blockedRequest.RunnerResultConsumptionEnabled = true
	blockedRequest.NoOpBridgePayloadStorageEnabled = true
	blockedReport, err := NewACPPromptRunnerNoOpEventUpdateBridge().Evaluate(blockedRequest)
	if err != nil {
		t.Fatalf("Evaluate prompt runner no-op event/update bridge blocked case: %v", err)
	}
	blockedReasons = strings.Join(blockedReport.BlockedReasons, ",")
	if len(blockedReport.BlockedReasons) != 3 ||
		!strings.Contains(blockedReasons, "prompt_runner_noop_event_update_bridge_no_store_policy_not_ready") ||
		!strings.Contains(blockedReasons, "prompt_runner_noop_event_update_bridge_result_consumption_enabled") ||
		!strings.Contains(blockedReasons, "prompt_runner_noop_event_update_bridge_payload_storage_enabled") ||
		blockedReport.PromptRunnerNoOpEventUpdateBridgeAllowed ||
		blockedReport.PromptRunnerNoOpEventUpdateBridgeConsumesRunnerResult ||
		blockedReport.StoresPromptRunnerNoOpEventUpdateBridgePayload {
		t.Fatalf("unexpected blocked prompt runner no-op event/update bridge report: %#v", blockedReport)
	}

	data, err := json.Marshal(report)
	if err != nil {
		t.Fatalf("marshal prompt runner no-op event/update bridge report: %v", err)
	}
	body := string(data)
	for _, forbidden := range []string{"demo-secret", "sk-testsecret", `"prompt"`, `"message"`, `"rawInput"`, `"rawOutput"`, `"toolOutput"`, `"content"`, `"cost"`} {
		if strings.Contains(body, forbidden) {
			t.Fatalf("prompt runner no-op event/update bridge report leaked forbidden field/value %q: %s", forbidden, body)
		}
	}
	for name, request := range map[string]ACPPromptRunnerNoOpEventUpdateBridgeRequest{
		"max turn requests":                {MaxTurnRequests: -1},
		"tool call budget":                 {ToolCallBudget: -1},
		"event count":                      {EventCount: -1},
		"pending update count":             {PendingUpdateCount: -1},
		"pending permission request count": {PendingPermissionRequestCount: -1},
	} {
		if _, err := NewACPPromptRunnerNoOpEventUpdateBridge().Evaluate(request); err == nil {
			t.Fatalf("expected negative %s error", name)
		}
	}

	srv := NewServer("test")
	sessionID := createSessionForTest(t, srv)
	if _, err := srv.NewPromptRunnerNoOpEventUpdateBridgeReport(ACPPromptRunnerNoOpEventUpdateBridgeRequest{SessionID: "missing-session"}); err == nil {
		t.Fatal("expected unknown session error")
	}
	if _, err := srv.NewPromptRunnerNoOpEventUpdateBridgeReport(ACPPromptRunnerNoOpEventUpdateBridgeRequest{
		SessionID:    sessionID,
		AdapterRunID: "missing-run",
	}); err == nil {
		t.Fatal("expected adapter run mismatch error")
	}
	run, err := srv.beginPromptRun(sessionID, json.RawMessage(`"prompt-1"`))
	if err != nil {
		t.Fatalf("beginPromptRun: %v", err)
	}
	defer func() {
		_, _, _ = srv.finishPromptRun(sessionID, run.ID, StopReasonRefusal, "prompt_run_registry_non_executing_skeleton")
	}()
	report, err = srv.NewPromptRunnerNoOpEventUpdateBridgeReport(ACPPromptRunnerNoOpEventUpdateBridgeRequest{
		SessionID:    sessionID,
		AdapterRunID: run.ID,
	})
	if err != nil {
		t.Fatalf("NewPromptRunnerNoOpEventUpdateBridgeReport: %v", err)
	}
	if !report.PromptRunnerNoOpEventUpdateBridgeSkeleton ||
		report.SessionID != sessionID ||
		report.AdapterRunID != run.ID ||
		report.PromptRunnerNoOpEventUpdateBridgeBlockedReasonCount != 9 ||
		report.PromptRunnerNoOpEventUpdateBridgeCheckCount != 26 ||
		report.PromptRunnerNoOpEventUpdateBridgeStartsRunner ||
		report.PromptRunnerNoOpEventUpdateBridgePassesControl ||
		report.EmitsPromptRunnerNoOpEventUpdateBridgeContent ||
		report.StoresPromptRunnerNoOpEventUpdateBridgePayload {
		t.Fatalf("unexpected server prompt runner no-op event/update bridge report: %#v", report)
	}
}

func TestACPPromptRunnerNoOpResponseFlushBridgeReportsBlockedChecks(t *testing.T) {
	report, err := NewACPPromptRunnerNoOpResponseFlushBridge().Evaluate(ACPPromptRunnerNoOpResponseFlushBridgeRequest{
		SessionID:                     "session-1",
		AdapterRunID:                  "run-1",
		Source:                        MethodSessionPrompt,
		StopReason:                    StopReasonRefusal,
		MaxTurnRequests:               4,
		ToolCallBudget:                2,
		EventCount:                    3,
		PendingUpdateCount:            1,
		PendingPermissionRequestCount: 1,
	})
	if err != nil {
		t.Fatalf("Evaluate prompt runner no-op response flush bridge: %v", err)
	}
	if report.Mode != "non_executing_prompt_runner_noop_response_flush_bridge" ||
		report.SessionID != "session-1" ||
		report.AdapterRunID != "run-1" ||
		report.Source != MethodSessionPrompt ||
		report.StopReason != StopReasonRefusal ||
		report.Readiness != "noop_response_flush_bridge_blocked" ||
		!report.Ready ||
		report.SafeSummary != "prompt runner no-op response flush bridge fixture blocked" ||
		len(report.BlockedReasons) != 8 ||
		len(report.FlushChecks) != 30 ||
		report.NoOpEventUpdateBridgeReadiness != "noop_event_update_bridge_blocked" ||
		report.NoOpEventUpdateBridgeBlockedReasonCount != 9 ||
		report.NoOpEventUpdateBridgeCheckCount != 26 ||
		report.NoOpResponseFlushSwitchEnabled ||
		report.PendingResponseFlushReady ||
		report.CompletionFlushReady ||
		report.CancelledFlushReady ||
		report.ResponseFlushRedactionReady ||
		report.ResponseFlushStopReasonReady ||
		report.ResponseFlushMetaEnvelopeReady ||
		report.MaxTurnRequests != 4 ||
		report.ToolCallBudget != 2 ||
		report.EventCount != 3 ||
		report.PendingUpdateCount != 1 ||
		report.PendingPermissionRequestCount != 1 ||
		report.PromptRunnerNoOpResponseFlushBridgeReady ||
		!report.PromptRunnerNoOpResponseFlushBridgeSkeleton ||
		report.PromptRunnerNoOpResponseFlushBridgeAllowed ||
		report.PromptRunnerNoOpResponseFlushBridgeMethodCallable ||
		!report.PromptRunnerNoOpResponseFlushBridgeEvaluatesEventBridge ||
		report.PromptRunnerNoOpResponseFlushBridgeEventBridgeReady ||
		report.PromptRunnerNoOpResponseFlushBridgeSwitchEnabled ||
		report.PromptRunnerNoOpResponseFlushBridgePendingFlushReady ||
		report.PromptRunnerNoOpResponseFlushBridgeCompletionFlushReady ||
		report.PromptRunnerNoOpResponseFlushBridgeCancelledFlushReady ||
		report.PromptRunnerNoOpResponseFlushBridgeRedactionReady ||
		report.PromptRunnerNoOpResponseFlushBridgeStopReasonReady ||
		report.PromptRunnerNoOpResponseFlushBridgeMetaEnvelopeReady ||
		!report.PromptRunnerNoOpResponseFlushBridgeNoStorePolicyReady ||
		report.PromptRunnerNoOpResponseFlushBridgeBlockedReasonCount != 8 ||
		report.PromptRunnerNoOpResponseFlushBridgeCheckCount != 30 ||
		report.PromptRunnerNoOpResponseFlushBridgeSummaryCount != 1 ||
		report.PromptRunnerNoOpResponseFlushBridgeFlushesPendingResponse ||
		report.PromptRunnerNoOpResponseFlushBridgeCompletesPrompt ||
		report.PromptRunnerNoOpResponseFlushBridgeDispatchesClientResponse ||
		report.PromptRunnerNoOpResponseFlushBridgeStartsRunner ||
		report.PromptRunnerNoOpResponseFlushBridgePassesControl ||
		report.PromptRunnerNoOpResponseFlushBridgeCallsModelRunner ||
		report.PromptRunnerNoOpResponseFlushBridgeCallsToolRunner ||
		report.PromptRunnerNoOpResponseFlushBridgeStartsModelRunner ||
		report.PromptRunnerNoOpResponseFlushBridgeStartsToolRunner ||
		report.EmitsPromptRunnerNoOpResponseFlushBridgeContent ||
		report.CallsModelRunner ||
		report.CallsToolRunner ||
		report.StartsModelRunner ||
		report.StartsToolRunner ||
		report.ModelExecutionStartEnabled ||
		report.ToolExecutionStartEnabled ||
		!report.Redacted {
		t.Fatalf("unexpected prompt runner no-op response flush bridge report: %#v", report)
	}
	for index, expected := range []struct {
		condition     string
		requiredState string
		actualState   string
		ready         bool
		reason        string
	}{
		{"no_op_event_update_bridge", "ready", "not_ready", false, "prompt_runner_noop_response_flush_bridge_event_update_bridge_not_ready"},
		{"no_op_response_flush_switch", "enabled", "disabled", false, "prompt_runner_noop_response_flush_bridge_switch_disabled"},
		{"pending_response_flush", "ready", "not_ready", false, "prompt_runner_noop_response_flush_bridge_pending_response_flush_not_ready"},
	} {
		check := report.FlushChecks[index]
		if check.Condition != expected.condition ||
			check.RequiredState != expected.requiredState ||
			check.ActualState != expected.actualState ||
			check.Ready != expected.ready ||
			check.BlockedReason != expected.reason {
			t.Fatalf("unexpected prompt runner no-op response flush bridge check %d: %#v", index, check)
		}
	}
	blockedReasons := strings.Join(report.BlockedReasons, ",")
	for _, reason := range []string{
		"prompt_runner_noop_response_flush_bridge_event_update_bridge_not_ready",
		"prompt_runner_noop_response_flush_bridge_switch_disabled",
		"prompt_runner_noop_response_flush_bridge_pending_response_flush_not_ready",
		"prompt_runner_noop_response_flush_bridge_completion_flush_not_ready",
		"prompt_runner_noop_response_flush_bridge_cancelled_flush_not_ready",
		"prompt_runner_noop_response_flush_bridge_redaction_not_ready",
		"prompt_runner_noop_response_flush_bridge_stop_reason_not_ready",
		"prompt_runner_noop_response_flush_bridge_meta_envelope_not_ready",
	} {
		if !strings.Contains(blockedReasons, reason) {
			t.Fatalf("prompt runner no-op response flush bridge missing blocked reason %q: %#v", reason, report.BlockedReasons)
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
		report.StoresToolOutput || report.StoresRawInput || report.StoresRawOutput ||
		report.StoresUsageCost || report.StoresDiffContent || report.StoresFileContent ||
		report.StoresStdoutStderr {
		t.Fatalf("prompt runner no-op response flush bridge report must stay non-executing and non-storing: %#v", report)
	}

	readyRequest := ACPPromptRunnerNoOpResponseFlushBridgeRequest{
		KillSwitchConfigState:             "off",
		ActivationSwitchEnabled:           true,
		ModelRunnerSwitchEnabled:          true,
		ToolRunnerSwitchEnabled:           true,
		RollbackSwitchEnabled:             true,
		ImplementationSwitchEnabled:       true,
		RollbackPlanReady:                 true,
		LocalOnlyBoundaryReady:            true,
		OperatorConfirmationBoundaryReady: true,
		TestGateReady:                     true,
		NoOpHarnessSwitchEnabled:          true,
		NoOpAdapterWiringReady:            true,
		NoOpRollbackBindingReady:          true,
		NoOpAuditBindingReady:             true,
		NoOpUpdateBindingReady:            true,
		NoOpCancelBindingReady:            true,
		NoOpPermissionBoundaryReady:       true,
		NoOpResultEnvelopeReady:           true,
		NoOpCompletionPolicyReady:         true,
		NoOpEventBridgeSwitchEnabled:      true,
		NoOpEventSequenceReady:            true,
		NoOpUpdateEnvelopeReady:           true,
		NoOpCompletionEnvelopeReady:       true,
		NoOpCancelEnvelopeReady:           true,
		NoOpUpdateRedactionReady:          true,
		NoOpCompletionStopReasonReady:     true,
		NoOpCancelStopReasonReady:         true,
		NoOpResponseFlushSwitchEnabled:    true,
		PendingResponseFlushReady:         true,
		CompletionFlushReady:              true,
		CancelledFlushReady:               true,
		ResponseFlushRedactionReady:       true,
		ResponseFlushStopReasonReady:      true,
		ResponseFlushMetaEnvelopeReady:    true,
	}
	readyReport, err := NewACPPromptRunnerNoOpResponseFlushBridge().Evaluate(readyRequest)
	if err != nil {
		t.Fatalf("Evaluate prompt runner no-op response flush bridge ready case: %v", err)
	}
	if readyReport.Readiness != "noop_response_flush_bridge_ready" ||
		len(readyReport.BlockedReasons) != 0 ||
		!readyReport.PromptRunnerNoOpResponseFlushBridgeReady ||
		!readyReport.PromptRunnerNoOpResponseFlushBridgeAllowed ||
		readyReport.PromptRunnerNoOpResponseFlushBridgeMethodCallable ||
		!readyReport.PromptRunnerNoOpResponseFlushBridgeEventBridgeReady ||
		!readyReport.PromptRunnerNoOpResponseFlushBridgeSwitchEnabled ||
		!readyReport.PromptRunnerNoOpResponseFlushBridgePendingFlushReady ||
		!readyReport.PromptRunnerNoOpResponseFlushBridgeCompletionFlushReady ||
		!readyReport.PromptRunnerNoOpResponseFlushBridgeCancelledFlushReady ||
		!readyReport.PromptRunnerNoOpResponseFlushBridgeRedactionReady ||
		!readyReport.PromptRunnerNoOpResponseFlushBridgeStopReasonReady ||
		!readyReport.PromptRunnerNoOpResponseFlushBridgeMetaEnvelopeReady ||
		!readyReport.PromptRunnerNoOpResponseFlushBridgeNoStorePolicyReady ||
		readyReport.PromptRunnerNoOpResponseFlushBridgeFlushesPendingResponse ||
		readyReport.PromptRunnerNoOpResponseFlushBridgeCompletesPrompt ||
		readyReport.PromptRunnerNoOpResponseFlushBridgeDispatchesClientResponse ||
		readyReport.PromptRunnerNoOpResponseFlushBridgeStartsRunner ||
		readyReport.PromptRunnerNoOpResponseFlushBridgePassesControl ||
		readyReport.StoresPromptRunnerNoOpResponseFlushBridgePayload {
		t.Fatalf("unexpected ready prompt runner no-op response flush bridge report: %#v", readyReport)
	}
	blockedRequest := readyRequest
	blockedRequest.PendingResponseFlushEnabled = true
	blockedRequest.NoOpResponseFlushPayloadStorageEnabled = true
	blockedReport, err := NewACPPromptRunnerNoOpResponseFlushBridge().Evaluate(blockedRequest)
	if err != nil {
		t.Fatalf("Evaluate prompt runner no-op response flush bridge blocked case: %v", err)
	}
	blockedReasons = strings.Join(blockedReport.BlockedReasons, ",")
	if len(blockedReport.BlockedReasons) != 3 ||
		!strings.Contains(blockedReasons, "prompt_runner_noop_response_flush_bridge_no_store_policy_not_ready") ||
		!strings.Contains(blockedReasons, "prompt_runner_noop_response_flush_bridge_pending_response_flush_enabled") ||
		!strings.Contains(blockedReasons, "prompt_runner_noop_response_flush_bridge_payload_storage_enabled") ||
		blockedReport.PromptRunnerNoOpResponseFlushBridgeAllowed ||
		blockedReport.PromptRunnerNoOpResponseFlushBridgeFlushesPendingResponse ||
		blockedReport.StoresPromptRunnerNoOpResponseFlushBridgePayload {
		t.Fatalf("unexpected blocked prompt runner no-op response flush bridge report: %#v", blockedReport)
	}

	data, err := json.Marshal(report)
	if err != nil {
		t.Fatalf("marshal prompt runner no-op response flush bridge report: %v", err)
	}
	body := string(data)
	for _, forbidden := range []string{"demo-secret", "sk-testsecret", `"prompt"`, `"message"`, `"rawInput"`, `"rawOutput"`, `"toolOutput"`, `"content"`, `"cost"`} {
		if strings.Contains(body, forbidden) {
			t.Fatalf("prompt runner no-op response flush bridge report leaked forbidden field/value %q: %s", forbidden, body)
		}
	}
	for name, request := range map[string]ACPPromptRunnerNoOpResponseFlushBridgeRequest{
		"max turn requests":                {MaxTurnRequests: -1},
		"tool call budget":                 {ToolCallBudget: -1},
		"event count":                      {EventCount: -1},
		"pending update count":             {PendingUpdateCount: -1},
		"pending permission request count": {PendingPermissionRequestCount: -1},
	} {
		if _, err := NewACPPromptRunnerNoOpResponseFlushBridge().Evaluate(request); err == nil {
			t.Fatalf("expected negative %s error", name)
		}
	}

	srv := NewServer("test")
	sessionID := createSessionForTest(t, srv)
	if _, err := srv.NewPromptRunnerNoOpResponseFlushBridgeReport(ACPPromptRunnerNoOpResponseFlushBridgeRequest{SessionID: "missing-session"}); err == nil {
		t.Fatal("expected unknown session error")
	}
	if _, err := srv.NewPromptRunnerNoOpResponseFlushBridgeReport(ACPPromptRunnerNoOpResponseFlushBridgeRequest{
		SessionID:    sessionID,
		AdapterRunID: "missing-run",
	}); err == nil {
		t.Fatal("expected adapter run mismatch error")
	}
	run, err := srv.beginPromptRun(sessionID, json.RawMessage(`"prompt-1"`))
	if err != nil {
		t.Fatalf("beginPromptRun: %v", err)
	}
	defer func() {
		_, _, _ = srv.finishPromptRun(sessionID, run.ID, StopReasonRefusal, "prompt_run_registry_non_executing_skeleton")
	}()
	report, err = srv.NewPromptRunnerNoOpResponseFlushBridgeReport(ACPPromptRunnerNoOpResponseFlushBridgeRequest{
		SessionID:    sessionID,
		AdapterRunID: run.ID,
	})
	if err != nil {
		t.Fatalf("NewPromptRunnerNoOpResponseFlushBridgeReport: %v", err)
	}
	if !report.PromptRunnerNoOpResponseFlushBridgeSkeleton ||
		report.SessionID != sessionID ||
		report.AdapterRunID != run.ID ||
		report.PromptRunnerNoOpResponseFlushBridgeBlockedReasonCount != 8 ||
		report.PromptRunnerNoOpResponseFlushBridgeCheckCount != 30 ||
		report.PromptRunnerNoOpResponseFlushBridgeFlushesPendingResponse ||
		report.PromptRunnerNoOpResponseFlushBridgeCompletesPrompt ||
		report.EmitsPromptRunnerNoOpResponseFlushBridgeContent ||
		report.StoresPromptRunnerNoOpResponseFlushBridgePayload {
		t.Fatalf("unexpected server prompt runner no-op response flush bridge report: %#v", report)
	}
}

func TestACPPromptRunnerRealRunActivationRehearsalGateReportsBlockedChecks(t *testing.T) {
	report, err := NewACPPromptRunnerRealRunActivationRehearsalGate().Evaluate(ACPPromptRunnerRealRunActivationRehearsalGateRequest{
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
	})
	if err != nil {
		t.Fatalf("Evaluate prompt runner real-run activation rehearsal gate: %v", err)
	}
	if report.Mode != "non_executing_prompt_runner_real_run_activation_rehearsal_gate" ||
		report.SessionID != "session-1" ||
		report.AdapterRunID != "run-1" ||
		report.Source != MethodSessionPrompt ||
		report.StopReason != StopReasonRefusal ||
		report.Readiness != "activation_rehearsal_blocked" ||
		!report.Ready ||
		report.SafeSummary != "prompt runner real-run activation rehearsal gate fixture blocked" ||
		len(report.BlockedReasons) != 7 ||
		len(report.RehearsalChecks) != 31 ||
		report.RealRunReadinessReviewReadiness != "real_run_readiness_review_blocked" ||
		report.RealRunReadinessReviewBlockedReasonCount != 11 ||
		report.RealRunReadinessReviewCheckCount != 34 ||
		report.KillSwitchState != "engaged" ||
		!report.KillSwitchEngaged ||
		report.RealRunActivationRehearsalSwitchEnabled ||
		report.RollbackPlanReady ||
		report.OperatorConfirmationBoundaryReady ||
		report.TestGateReady ||
		report.RegressionGateReady ||
		!report.RemoteEndpointClosed ||
		report.MaxTurnRequests != 8 ||
		report.ToolCallBudget != 5 ||
		report.EventCount != 2 ||
		report.PendingUpdateCount != 1 ||
		report.PendingPermissionRequestCount != 0 ||
		report.PromptRunnerRealRunActivationRehearsalGateReady ||
		!report.PromptRunnerRealRunActivationRehearsalGateSkeleton ||
		report.PromptRunnerRealRunActivationRehearsalGateAllowed ||
		report.PromptRunnerRealRunActivationRehearsalGateMethodCallable ||
		!report.PromptRunnerRealRunActivationRehearsalGateEvaluatesReadinessReview ||
		report.PromptRunnerRealRunActivationRehearsalGateReadinessReviewReady ||
		report.PromptRunnerRealRunActivationRehearsalGateSwitchEnabled ||
		report.PromptRunnerRealRunActivationRehearsalGateKillSwitchDisengaged ||
		report.PromptRunnerRealRunActivationRehearsalGateRollbackPlanReady ||
		report.PromptRunnerRealRunActivationRehearsalGateOperatorConfirmation ||
		report.PromptRunnerRealRunActivationRehearsalGateTestGateReady ||
		report.PromptRunnerRealRunActivationRehearsalGateRegressionGateReady ||
		!report.PromptRunnerRealRunActivationRehearsalGateRemoteEndpointClosed ||
		!report.PromptRunnerRealRunActivationRehearsalGateNoStorePolicyReady ||
		report.PromptRunnerRealRunActivationRehearsalGateBlockedReasonCount != 7 ||
		report.PromptRunnerRealRunActivationRehearsalGateCheckCount != 31 ||
		report.PromptRunnerRealRunActivationRehearsalGateSummaryCount != 1 ||
		report.PromptRunnerRealRunActivationRehearsalGateStartsRunner ||
		report.PromptRunnerRealRunActivationRehearsalGatePassesControl ||
		report.PromptRunnerRealRunActivationRehearsalGateCallsModelRunner ||
		report.PromptRunnerRealRunActivationRehearsalGateCallsToolRunner ||
		report.PromptRunnerRealRunActivationRehearsalGateStartsModelRunner ||
		report.PromptRunnerRealRunActivationRehearsalGateStartsToolRunner ||
		report.PromptRunnerRealRunActivationRehearsalGateFlushesPendingResponse ||
		report.PromptRunnerRealRunActivationRehearsalGateCompletesPrompt ||
		report.PromptRunnerRealRunActivationRehearsalGateDispatchesClientResponse ||
		report.EmitsPromptRunnerRealRunActivationRehearsalGateContent ||
		report.CallsModelRunner ||
		report.CallsToolRunner ||
		report.StartsModelRunner ||
		report.StartsToolRunner ||
		report.ModelExecutionStartEnabled ||
		report.ToolExecutionStartEnabled ||
		!report.Redacted {
		t.Fatalf("unexpected prompt runner real-run activation rehearsal gate report: %#v", report)
	}
	for index, expected := range []struct {
		condition     string
		requiredState string
		actualState   string
		ready         bool
		reason        string
	}{
		{"real_run_readiness_review", "ready", "not_ready", false, "prompt_runner_real_run_activation_rehearsal_gate_readiness_review_not_ready"},
		{"activation_rehearsal_switch", "enabled", "disabled", false, "prompt_runner_real_run_activation_rehearsal_gate_switch_disabled"},
		{"kill_switch_state", "disengaged", "engaged", false, "prompt_runner_real_run_activation_rehearsal_gate_kill_switch_engaged"},
	} {
		check := report.RehearsalChecks[index]
		if check.Condition != expected.condition ||
			check.RequiredState != expected.requiredState ||
			check.ActualState != expected.actualState ||
			check.Ready != expected.ready ||
			!check.BlocksRehearsal ||
			check.BlockedReason != expected.reason {
			t.Fatalf("unexpected prompt runner real-run activation rehearsal gate check %d: %#v", index, check)
		}
	}
	blockedReasons := strings.Join(report.BlockedReasons, ",")
	for _, reason := range []string{
		"prompt_runner_real_run_activation_rehearsal_gate_readiness_review_not_ready",
		"prompt_runner_real_run_activation_rehearsal_gate_switch_disabled",
		"prompt_runner_real_run_activation_rehearsal_gate_kill_switch_engaged",
		"prompt_runner_real_run_activation_rehearsal_gate_rollback_plan_not_ready",
		"prompt_runner_real_run_activation_rehearsal_gate_operator_confirmation_not_ready",
		"prompt_runner_real_run_activation_rehearsal_gate_test_gate_not_ready",
		"prompt_runner_real_run_activation_rehearsal_gate_regression_gate_not_ready",
	} {
		if !strings.Contains(blockedReasons, reason) {
			t.Fatalf("prompt runner real-run activation rehearsal gate missing blocked reason %q: %#v", reason, report.BlockedReasons)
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
		report.StoresToolOutput || report.StoresRawInput || report.StoresRawOutput ||
		report.StoresUsageCost || report.StoresDiffContent || report.StoresFileContent ||
		report.StoresStdoutStderr {
		t.Fatalf("prompt runner real-run activation rehearsal gate report must stay non-executing and non-storing: %#v", report)
	}

	readyRequest := ACPPromptRunnerRealRunActivationRehearsalGateRequest{
		ACPPromptRunnerRealRunReadinessReviewRequest: ACPPromptRunnerRealRunReadinessReviewRequest{
			KillSwitchConfigState:               "off",
			ActivationSwitchEnabled:             true,
			ModelRunnerSwitchEnabled:            true,
			ToolRunnerSwitchEnabled:             true,
			RollbackSwitchEnabled:               true,
			ImplementationSwitchEnabled:         true,
			RollbackPlanReady:                   true,
			LocalOnlyBoundaryReady:              true,
			OperatorConfirmationBoundaryReady:   true,
			TestGateReady:                       true,
			NoOpHarnessSwitchEnabled:            true,
			NoOpAdapterWiringReady:              true,
			NoOpRollbackBindingReady:            true,
			NoOpAuditBindingReady:               true,
			NoOpUpdateBindingReady:              true,
			NoOpCancelBindingReady:              true,
			NoOpPermissionBoundaryReady:         true,
			NoOpResultEnvelopeReady:             true,
			NoOpCompletionPolicyReady:           true,
			NoOpEventBridgeSwitchEnabled:        true,
			NoOpEventSequenceReady:              true,
			NoOpUpdateEnvelopeReady:             true,
			NoOpCompletionEnvelopeReady:         true,
			NoOpCancelEnvelopeReady:             true,
			NoOpUpdateRedactionReady:            true,
			NoOpCompletionStopReasonReady:       true,
			NoOpCancelStopReasonReady:           true,
			NoOpResponseFlushSwitchEnabled:      true,
			PendingResponseFlushReady:           true,
			CompletionFlushReady:                true,
			CancelledFlushReady:                 true,
			ResponseFlushRedactionReady:         true,
			ResponseFlushStopReasonReady:        true,
			ResponseFlushMetaEnvelopeReady:      true,
			RealRunReadinessReviewSwitchEnabled: true,
			RegressionGateReady:                 true,
		},
		RealRunActivationRehearsalSwitchEnabled: true,
	}
	readyReport, err := NewACPPromptRunnerRealRunActivationRehearsalGate().Evaluate(readyRequest)
	if err != nil {
		t.Fatalf("Evaluate prompt runner real-run activation rehearsal gate ready case: %v", err)
	}
	if readyReport.Readiness != "activation_rehearsal_ready" ||
		readyReport.SafeSummary != "prompt runner real-run activation rehearsal gate fixture ready" ||
		len(readyReport.BlockedReasons) != 0 ||
		readyReport.RealRunReadinessReviewReadiness != "real_run_readiness_review_ready" ||
		readyReport.RealRunReadinessReviewBlockedReasonCount != 0 ||
		!readyReport.PromptRunnerRealRunActivationRehearsalGateReady ||
		!readyReport.PromptRunnerRealRunActivationRehearsalGateAllowed ||
		readyReport.PromptRunnerRealRunActivationRehearsalGateMethodCallable ||
		!readyReport.PromptRunnerRealRunActivationRehearsalGateReadinessReviewReady ||
		!readyReport.PromptRunnerRealRunActivationRehearsalGateSwitchEnabled ||
		!readyReport.PromptRunnerRealRunActivationRehearsalGateKillSwitchDisengaged ||
		!readyReport.PromptRunnerRealRunActivationRehearsalGateRollbackPlanReady ||
		!readyReport.PromptRunnerRealRunActivationRehearsalGateOperatorConfirmation ||
		!readyReport.PromptRunnerRealRunActivationRehearsalGateTestGateReady ||
		!readyReport.PromptRunnerRealRunActivationRehearsalGateRegressionGateReady ||
		!readyReport.PromptRunnerRealRunActivationRehearsalGateRemoteEndpointClosed ||
		!readyReport.PromptRunnerRealRunActivationRehearsalGateNoStorePolicyReady ||
		readyReport.PromptRunnerRealRunActivationRehearsalGateStartsRunner ||
		readyReport.PromptRunnerRealRunActivationRehearsalGatePassesControl ||
		readyReport.PromptRunnerRealRunActivationRehearsalGateFlushesPendingResponse ||
		readyReport.PromptRunnerRealRunActivationRehearsalGateCompletesPrompt ||
		readyReport.PromptRunnerRealRunActivationRehearsalGateDispatchesClientResponse ||
		readyReport.EmitsPromptRunnerRealRunActivationRehearsalGateContent ||
		readyReport.StoresPromptRunnerRealRunActivationRehearsalGatePayload {
		t.Fatalf("unexpected ready prompt runner real-run activation rehearsal gate report: %#v", readyReport)
	}
	blockedRequest := readyRequest
	blockedRequest.ModelRunnerStartEnabled = true
	blockedRequest.RealRunActivationRehearsalPayloadStorageEnabled = true
	blockedReport, err := NewACPPromptRunnerRealRunActivationRehearsalGate().Evaluate(blockedRequest)
	if err != nil {
		t.Fatalf("Evaluate prompt runner real-run activation rehearsal gate blocked case: %v", err)
	}
	blockedReasons = strings.Join(blockedReport.BlockedReasons, ",")
	if len(blockedReport.BlockedReasons) != 4 ||
		!strings.Contains(blockedReasons, "prompt_runner_real_run_activation_rehearsal_gate_readiness_review_not_ready") ||
		!strings.Contains(blockedReasons, "prompt_runner_real_run_activation_rehearsal_gate_no_store_policy_not_ready") ||
		!strings.Contains(blockedReasons, "prompt_runner_real_run_activation_rehearsal_gate_model_runner_start_enabled") ||
		!strings.Contains(blockedReasons, "prompt_runner_real_run_activation_rehearsal_gate_payload_storage_enabled") ||
		blockedReport.PromptRunnerRealRunActivationRehearsalGateAllowed ||
		blockedReport.PromptRunnerRealRunActivationRehearsalGateStartsRunner ||
		blockedReport.PromptRunnerRealRunActivationRehearsalGateCallsModelRunner ||
		blockedReport.StoresPromptRunnerRealRunActivationRehearsalGatePayload {
		t.Fatalf("unexpected blocked prompt runner real-run activation rehearsal gate report: %#v", blockedReport)
	}

	data, err := json.Marshal(report)
	if err != nil {
		t.Fatalf("marshal prompt runner real-run activation rehearsal gate report: %v", err)
	}
	body := string(data)
	for _, forbidden := range []string{"demo-secret", "sk-testsecret", `"prompt"`, `"message"`, `"rawInput"`, `"rawOutput"`, `"toolOutput"`, `"content"`, `"cost"`} {
		if strings.Contains(body, forbidden) {
			t.Fatalf("prompt runner real-run activation rehearsal gate report leaked forbidden field/value %q: %s", forbidden, body)
		}
	}
	for name, request := range map[string]ACPPromptRunnerRealRunActivationRehearsalGateRequest{
		"max turn requests":                {ACPPromptRunnerRealRunReadinessReviewRequest: ACPPromptRunnerRealRunReadinessReviewRequest{MaxTurnRequests: -1}},
		"tool call budget":                 {ACPPromptRunnerRealRunReadinessReviewRequest: ACPPromptRunnerRealRunReadinessReviewRequest{ToolCallBudget: -1}},
		"event count":                      {ACPPromptRunnerRealRunReadinessReviewRequest: ACPPromptRunnerRealRunReadinessReviewRequest{EventCount: -1}},
		"pending update count":             {ACPPromptRunnerRealRunReadinessReviewRequest: ACPPromptRunnerRealRunReadinessReviewRequest{PendingUpdateCount: -1}},
		"pending permission request count": {ACPPromptRunnerRealRunReadinessReviewRequest: ACPPromptRunnerRealRunReadinessReviewRequest{PendingPermissionRequestCount: -1}},
	} {
		if _, err := NewACPPromptRunnerRealRunActivationRehearsalGate().Evaluate(request); err == nil {
			t.Fatalf("expected negative %s error", name)
		}
	}

	srv := NewServer("test")
	sessionID := createSessionForTest(t, srv)
	if _, err := srv.NewPromptRunnerRealRunActivationRehearsalGateReport(ACPPromptRunnerRealRunActivationRehearsalGateRequest{
		ACPPromptRunnerRealRunReadinessReviewRequest: ACPPromptRunnerRealRunReadinessReviewRequest{SessionID: "missing-session"},
	}); err == nil {
		t.Fatal("expected unknown session error")
	}
	if _, err := srv.NewPromptRunnerRealRunActivationRehearsalGateReport(ACPPromptRunnerRealRunActivationRehearsalGateRequest{
		ACPPromptRunnerRealRunReadinessReviewRequest: ACPPromptRunnerRealRunReadinessReviewRequest{
			SessionID:    sessionID,
			AdapterRunID: "missing-run",
		},
	}); err == nil {
		t.Fatal("expected adapter run mismatch error")
	}
	run, err := srv.beginPromptRun(sessionID, json.RawMessage(`"prompt-1"`))
	if err != nil {
		t.Fatalf("beginPromptRun: %v", err)
	}
	defer func() {
		_, _, _ = srv.finishPromptRun(sessionID, run.ID, StopReasonRefusal, "prompt_run_registry_non_executing_skeleton")
	}()
	report, err = srv.NewPromptRunnerRealRunActivationRehearsalGateReport(ACPPromptRunnerRealRunActivationRehearsalGateRequest{
		ACPPromptRunnerRealRunReadinessReviewRequest: ACPPromptRunnerRealRunReadinessReviewRequest{
			SessionID:    sessionID,
			AdapterRunID: run.ID,
		},
	})
	if err != nil {
		t.Fatalf("NewPromptRunnerRealRunActivationRehearsalGateReport: %v", err)
	}
	if !report.PromptRunnerRealRunActivationRehearsalGateSkeleton ||
		report.SessionID != sessionID ||
		report.AdapterRunID != run.ID ||
		report.PromptRunnerRealRunActivationRehearsalGateBlockedReasonCount != 7 ||
		report.PromptRunnerRealRunActivationRehearsalGateCheckCount != 31 ||
		report.PromptRunnerRealRunActivationRehearsalGateStartsRunner ||
		report.PromptRunnerRealRunActivationRehearsalGatePassesControl ||
		report.PromptRunnerRealRunActivationRehearsalGateFlushesPendingResponse ||
		report.EmitsPromptRunnerRealRunActivationRehearsalGateContent ||
		report.StoresPromptRunnerRealRunActivationRehearsalGatePayload {
		t.Fatalf("unexpected server prompt runner real-run activation rehearsal gate report: %#v", report)
	}
}
