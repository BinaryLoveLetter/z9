package acp

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestACPPromptTurnRunRegistryFinalizerReportsBlockedChecks(t *testing.T) {
	report, err := NewACPPromptTurnRunRegistryFinalizer().Evaluate(ACPPromptTurnRunRegistryFinalizerRequest{
		ACPPromptTurnLifecycleCloseRequest: newPromptTurnLifecycleCloseRequestForSession("session-1", "run-1"),
	})
	if err != nil {
		t.Fatalf("Evaluate prompt turn run registry finalizer: %v", err)
	}
	if report.Mode != "non_executing_prompt_turn_run_registry_finalizer" ||
		report.SessionID != "session-1" ||
		report.AdapterRunID != "run-1" ||
		report.Source != MethodSessionPrompt ||
		report.StopReason != StopReasonRefusal ||
		report.Readiness != "prompt_turn_run_registry_finalizer_blocked" ||
		!report.Ready ||
		report.SafeSummary != "prompt turn run registry finalizer fixture blocked" ||
		len(report.BlockedReasons) != 7 ||
		len(report.PromptTurnRunRegistryFinalizerChecks) != 44 ||
		report.LifecycleCloseReadiness != "prompt_turn_lifecycle_close_blocked" ||
		report.LifecycleCloseBlockedReasonCount != 7 ||
		report.LifecycleCloseCheckCount != 43 ||
		report.KillSwitchState != "engaged" ||
		!report.KillSwitchEngaged ||
		!report.RemoteEndpointClosed ||
		report.PromptTurnRunRegistryFinalizerMode != "non_executing_prompt_turn_run_registry_finalizer" ||
		report.PromptTurnRunRegistryFinalizerReady ||
		!report.PromptTurnRunRegistryFinalizerSkeleton ||
		report.PromptTurnRunRegistryFinalizerAllowed ||
		report.PromptTurnRunRegistryFinalizerMethodCallable ||
		!report.PromptTurnRunRegistryFinalizerEvaluatesLifecycleClose ||
		report.PromptTurnRunRegistryFinalizerLifecycleCloseReady ||
		report.PromptTurnRunRegistryFinalizerSwitchEnabled ||
		report.PromptTurnRunRegistryFinalizerKillSwitchDisengaged ||
		report.PromptTurnRunRegistryFinalizerPolicyReady ||
		report.PromptTurnRunRegistryFinalizerEnvelopeReady ||
		report.PromptTurnRunRegistryFinalizerSingleCloseBarrierReady ||
		report.PromptTurnRunRegistryFinalizerAuditReady ||
		report.PromptTurnRunRegistryFinalizerRedactionReady ||
		!report.PromptTurnRunRegistryFinalizerRemoteEndpointClosed ||
		!report.PromptTurnRunRegistryFinalizerNoStorePolicyReady ||
		report.PromptTurnRunRegistryFinalizerBlockedReasonCount != 7 ||
		report.PromptTurnRunRegistryFinalizerCheckCount != 44 ||
		report.PromptTurnRunRegistryFinalizerSummaryCount != 1 ||
		report.PromptTurnRunRegistryFinalizerCallsAdapter ||
		report.PromptTurnRunRegistryFinalizerConsumesAdapterResult ||
		report.PromptTurnRunRegistryFinalizerStartsRunner ||
		report.PromptTurnRunRegistryFinalizerPassesControl ||
		report.PromptTurnRunRegistryFinalizerCallsModelRunner ||
		report.PromptTurnRunRegistryFinalizerCallsToolRunner ||
		report.PromptTurnRunRegistryFinalizerStartsModelRunner ||
		report.PromptTurnRunRegistryFinalizerStartsToolRunner ||
		report.PromptTurnRunRegistryFinalizerFlushesPendingResponse ||
		report.PromptTurnRunRegistryFinalizerCompletesPrompt ||
		report.PromptTurnRunRegistryFinalizerDispatchesClientResponse ||
		report.PromptTurnRunRegistryFinalizerClosesRunRegistry ||
		report.EmitsPromptTurnRunRegistryFinalizerContent ||
		report.StoresPromptTurnRunRegistryFinalizerPayload ||
		report.CallsAdapter ||
		report.ConsumesAdapterResult ||
		report.CallsModelRunner ||
		report.CallsToolRunner ||
		report.StartsModelRunner ||
		report.StartsToolRunner ||
		report.ModelExecutionStartEnabled ||
		report.ToolExecutionStartEnabled ||
		!report.Redacted {
		t.Fatalf("unexpected prompt turn run registry finalizer report: %#v", report)
	}
	for index, expected := range []struct {
		condition     string
		requiredState string
		actualState   string
		ready         bool
		reason        string
	}{
		{"prompt_turn_lifecycle_close", "ready", "not_ready", false, "prompt_turn_run_registry_finalizer_lifecycle_close_not_ready"},
		{"prompt_turn_run_registry_finalizer_switch", "enabled", "disabled", false, "prompt_turn_run_registry_finalizer_switch_disabled"},
		{"prompt_turn_run_registry_finalizer_policy", "ready", "not_ready", false, "prompt_turn_run_registry_finalizer_policy_not_ready"},
	} {
		check := report.PromptTurnRunRegistryFinalizerChecks[index]
		if check.Condition != expected.condition ||
			check.RequiredState != expected.requiredState ||
			check.ActualState != expected.actualState ||
			check.Ready != expected.ready ||
			!check.BlocksPromptTurnRunRegistryFinalizer ||
			check.BlockedReason != expected.reason {
			t.Fatalf("unexpected prompt turn run registry finalizer check %d: %#v", index, check)
		}
	}
	blockedReasons := strings.Join(report.BlockedReasons, ",")
	for _, reason := range []string{
		"prompt_turn_run_registry_finalizer_lifecycle_close_not_ready",
		"prompt_turn_run_registry_finalizer_switch_disabled",
		"prompt_turn_run_registry_finalizer_policy_not_ready",
		"prompt_turn_run_registry_finalizer_envelope_not_ready",
		"prompt_turn_run_registry_finalizer_single_close_barrier_not_ready",
		"prompt_turn_run_registry_finalizer_audit_not_ready",
		"prompt_turn_run_registry_finalizer_redaction_not_ready",
	} {
		if !strings.Contains(blockedReasons, reason) {
			t.Fatalf("prompt turn run registry finalizer missing blocked reason %q: %#v", reason, report.BlockedReasons)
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
		report.StoresPromptTurnRunRegistryFinalizerPayload ||
		report.StoresToolOutput || report.StoresRawInput || report.StoresRawOutput ||
		report.StoresUsageCost || report.StoresDiffContent || report.StoresFileContent ||
		report.StoresStdoutStderr {
		t.Fatalf("prompt turn run registry finalizer report must stay non-executing and non-storing: %#v", report)
	}

	readyRequest := newReadyPromptTurnRunRegistryFinalizerRequest()
	readyReport, err := NewACPPromptTurnRunRegistryFinalizer().Evaluate(readyRequest)
	if err != nil {
		t.Fatalf("Evaluate prompt turn run registry finalizer ready case: %v", err)
	}
	if readyReport.Readiness != "prompt_turn_run_registry_finalizer_ready" ||
		readyReport.SafeSummary != "prompt turn run registry finalizer fixture ready" ||
		len(readyReport.BlockedReasons) != 0 ||
		readyReport.LifecycleCloseReadiness != "prompt_turn_lifecycle_close_ready" ||
		readyReport.LifecycleCloseBlockedReasonCount != 0 ||
		!readyReport.PromptTurnRunRegistryFinalizerReady ||
		!readyReport.PromptTurnRunRegistryFinalizerAllowed ||
		readyReport.PromptTurnRunRegistryFinalizerMethodCallable ||
		!readyReport.PromptTurnRunRegistryFinalizerLifecycleCloseReady ||
		!readyReport.PromptTurnRunRegistryFinalizerSwitchEnabled ||
		!readyReport.PromptTurnRunRegistryFinalizerKillSwitchDisengaged ||
		!readyReport.PromptTurnRunRegistryFinalizerPolicyReady ||
		!readyReport.PromptTurnRunRegistryFinalizerEnvelopeReady ||
		!readyReport.PromptTurnRunRegistryFinalizerSingleCloseBarrierReady ||
		!readyReport.PromptTurnRunRegistryFinalizerAuditReady ||
		!readyReport.PromptTurnRunRegistryFinalizerRedactionReady ||
		!readyReport.PromptTurnRunRegistryFinalizerRemoteEndpointClosed ||
		!readyReport.PromptTurnRunRegistryFinalizerNoStorePolicyReady ||
		readyReport.PromptTurnRunRegistryFinalizerCallsAdapter ||
		readyReport.PromptTurnRunRegistryFinalizerConsumesAdapterResult ||
		readyReport.PromptTurnRunRegistryFinalizerStartsRunner ||
		readyReport.PromptTurnRunRegistryFinalizerPassesControl ||
		readyReport.PromptTurnRunRegistryFinalizerFlushesPendingResponse ||
		readyReport.PromptTurnRunRegistryFinalizerCompletesPrompt ||
		readyReport.PromptTurnRunRegistryFinalizerDispatchesClientResponse ||
		readyReport.PromptTurnRunRegistryFinalizerClosesRunRegistry ||
		readyReport.EmitsPromptTurnRunRegistryFinalizerContent ||
		readyReport.StoresPromptTurnRunRegistryFinalizerPayload {
		t.Fatalf("unexpected ready prompt turn run registry finalizer report: %#v", readyReport)
	}
	blockedRequest := readyRequest
	blockedRequest.PromptTurnLifecycleClosePolicyReady = false
	blockedRequest.PromptTurnRunRegistryFinalizerPolicyReady = false
	blockedRequest.ModelRunnerStartEnabled = true
	blockedRequest.PromptTurnRunRegistryFinalizerPayloadStorageEnabled = true
	blockedReport, err := NewACPPromptTurnRunRegistryFinalizer().Evaluate(blockedRequest)
	if err != nil {
		t.Fatalf("Evaluate prompt turn run registry finalizer blocked case: %v", err)
	}
	blockedReasons = strings.Join(blockedReport.BlockedReasons, ",")
	if len(blockedReport.BlockedReasons) != 5 ||
		!strings.Contains(blockedReasons, "prompt_turn_run_registry_finalizer_lifecycle_close_not_ready") ||
		!strings.Contains(blockedReasons, "prompt_turn_run_registry_finalizer_policy_not_ready") ||
		!strings.Contains(blockedReasons, "prompt_turn_run_registry_finalizer_no_store_policy_not_ready") ||
		!strings.Contains(blockedReasons, "prompt_turn_run_registry_finalizer_model_runner_start_enabled") ||
		!strings.Contains(blockedReasons, "prompt_turn_run_registry_finalizer_payload_storage_enabled") ||
		blockedReport.PromptTurnRunRegistryFinalizerAllowed ||
		blockedReport.PromptTurnRunRegistryFinalizerCallsAdapter ||
		blockedReport.PromptTurnRunRegistryFinalizerConsumesAdapterResult ||
		blockedReport.PromptTurnRunRegistryFinalizerStartsRunner ||
		blockedReport.PromptTurnRunRegistryFinalizerCallsModelRunner ||
		blockedReport.PromptTurnRunRegistryFinalizerClosesRunRegistry ||
		blockedReport.StoresPromptTurnRunRegistryFinalizerPayload {
		t.Fatalf("unexpected blocked prompt turn run registry finalizer report: %#v", blockedReport)
	}

	data, err := json.Marshal(report)
	if err != nil {
		t.Fatalf("marshal prompt turn run registry finalizer report: %v", err)
	}
	body := string(data)
	for _, forbidden := range []string{"demo-secret", "sk-testsecret", `"prompt"`, `"message"`, `"rawInput"`, `"rawOutput"`, `"toolOutput"`, `"content"`, `"cost"`} {
		if strings.Contains(body, forbidden) {
			t.Fatalf("prompt turn run registry finalizer report leaked forbidden field/value %q: %s", forbidden, body)
		}
	}
	for name, mutate := range map[string]func(*ACPPromptTurnRunRegistryFinalizerRequest){
		"max turn requests": func(request *ACPPromptTurnRunRegistryFinalizerRequest) {
			request.MaxTurnRequests = -1
		},
		"tool call budget": func(request *ACPPromptTurnRunRegistryFinalizerRequest) {
			request.ToolCallBudget = -1
		},
		"event count": func(request *ACPPromptTurnRunRegistryFinalizerRequest) {
			request.EventCount = -1
		},
		"pending update count": func(request *ACPPromptTurnRunRegistryFinalizerRequest) {
			request.PendingUpdateCount = -1
		},
		"pending permission request count": func(request *ACPPromptTurnRunRegistryFinalizerRequest) {
			request.PendingPermissionRequestCount = -1
		},
	} {
		request := ACPPromptTurnRunRegistryFinalizerRequest{}
		mutate(&request)
		if _, err := NewACPPromptTurnRunRegistryFinalizer().Evaluate(request); err == nil {
			t.Fatalf("expected negative %s error", name)
		}
	}

	srv := NewServer("test")
	sessionID := createSessionForTest(t, srv)
	if _, err := srv.NewPromptTurnRunRegistryFinalizerReport(newPromptTurnRunRegistryFinalizerRequestForSession("missing-session", "")); err == nil {
		t.Fatal("expected unknown session error")
	}
	if _, err := srv.NewPromptTurnRunRegistryFinalizerReport(newPromptTurnRunRegistryFinalizerRequestForSession(sessionID, "missing-run")); err == nil {
		t.Fatal("expected adapter run mismatch error")
	}
	run, err := srv.beginPromptRun(sessionID, json.RawMessage(`"prompt-1"`))
	if err != nil {
		t.Fatalf("beginPromptRun: %v", err)
	}
	defer func() {
		_, _, _ = srv.finishPromptRun(sessionID, run.ID, StopReasonRefusal, "prompt_run_registry_non_executing_skeleton")
	}()
	report, err = srv.NewPromptTurnRunRegistryFinalizerReport(newPromptTurnRunRegistryFinalizerRequestForSession(sessionID, run.ID))
	if err != nil {
		t.Fatalf("NewPromptTurnRunRegistryFinalizerReport: %v", err)
	}
	if !report.PromptTurnRunRegistryFinalizerSkeleton ||
		report.SessionID != sessionID ||
		report.AdapterRunID != run.ID ||
		report.PromptTurnRunRegistryFinalizerBlockedReasonCount != 7 ||
		report.PromptTurnRunRegistryFinalizerCheckCount != 44 ||
		report.PromptTurnRunRegistryFinalizerCallsAdapter ||
		report.PromptTurnRunRegistryFinalizerConsumesAdapterResult ||
		report.PromptTurnRunRegistryFinalizerStartsRunner ||
		report.PromptTurnRunRegistryFinalizerPassesControl ||
		report.PromptTurnRunRegistryFinalizerFlushesPendingResponse ||
		report.PromptTurnRunRegistryFinalizerClosesRunRegistry ||
		report.EmitsPromptTurnRunRegistryFinalizerContent ||
		report.StoresPromptTurnRunRegistryFinalizerPayload {
		t.Fatalf("unexpected server prompt turn run registry finalizer report: %#v", report)
	}
}

func TestACPPromptTurnRunRegistryCloseCommitReportsBlockedChecks(t *testing.T) {
	report, err := NewACPPromptTurnRunRegistryCloseCommit().Evaluate(ACPPromptTurnRunRegistryCloseCommitRequest{
		ACPPromptTurnRunRegistryFinalizerRequest: newPromptTurnRunRegistryFinalizerRequestForSession("session-1", "run-1"),
	})
	if err != nil {
		t.Fatalf("Evaluate prompt turn run registry close commit: %v", err)
	}
	if report.Mode != "non_executing_prompt_turn_run_registry_close_commit" ||
		report.SessionID != "session-1" ||
		report.AdapterRunID != "run-1" ||
		report.Source != MethodSessionPrompt ||
		report.StopReason != StopReasonRefusal ||
		report.Readiness != "prompt_turn_run_registry_close_commit_blocked" ||
		!report.Ready ||
		report.SafeSummary != "prompt turn run registry close commit fixture blocked" ||
		len(report.BlockedReasons) != 7 ||
		len(report.PromptTurnRunRegistryCloseCommitChecks) != 45 ||
		report.RunRegistryFinalizerReadiness != "prompt_turn_run_registry_finalizer_blocked" ||
		report.RunRegistryFinalizerBlockedReasonCount != 7 ||
		report.RunRegistryFinalizerCheckCount != 44 ||
		report.KillSwitchState != "engaged" ||
		!report.KillSwitchEngaged ||
		!report.RemoteEndpointClosed ||
		report.PromptTurnRunRegistryCloseCommitMode != "non_executing_prompt_turn_run_registry_close_commit" ||
		report.PromptTurnRunRegistryCloseCommitReady ||
		!report.PromptTurnRunRegistryCloseCommitSkeleton ||
		report.PromptTurnRunRegistryCloseCommitAllowed ||
		report.PromptTurnRunRegistryCloseCommitMethodCallable ||
		!report.PromptTurnRunRegistryCloseCommitEvaluatesRunRegistryFinalizer ||
		report.PromptTurnRunRegistryCloseCommitRunRegistryFinalizerReady ||
		report.PromptTurnRunRegistryCloseCommitSwitchEnabled ||
		report.PromptTurnRunRegistryCloseCommitKillSwitchDisengaged ||
		report.PromptTurnRunRegistryCloseCommitPolicyReady ||
		report.PromptTurnRunRegistryCloseCommitEnvelopeReady ||
		report.PromptTurnRunRegistrySingleCloseCommitReady ||
		report.PromptTurnRunRegistryCloseCommitAuditReady ||
		report.PromptTurnRunRegistryCloseCommitRedactionReady ||
		!report.PromptTurnRunRegistryCloseCommitRemoteEndpointClosed ||
		!report.PromptTurnRunRegistryCloseCommitNoStorePolicyReady ||
		report.PromptTurnRunRegistryCloseCommitBlockedReasonCount != 7 ||
		report.PromptTurnRunRegistryCloseCommitCheckCount != 45 ||
		report.PromptTurnRunRegistryCloseCommitSummaryCount != 1 ||
		report.PromptTurnRunRegistryCloseCommitCallsAdapter ||
		report.PromptTurnRunRegistryCloseCommitConsumesAdapterResult ||
		report.PromptTurnRunRegistryCloseCommitStartsRunner ||
		report.PromptTurnRunRegistryCloseCommitPassesControl ||
		report.PromptTurnRunRegistryCloseCommitCallsModelRunner ||
		report.PromptTurnRunRegistryCloseCommitCallsToolRunner ||
		report.PromptTurnRunRegistryCloseCommitStartsModelRunner ||
		report.PromptTurnRunRegistryCloseCommitStartsToolRunner ||
		report.PromptTurnRunRegistryCloseCommitFlushesPendingResponse ||
		report.PromptTurnRunRegistryCloseCommitCompletesPrompt ||
		report.PromptTurnRunRegistryCloseCommitDispatchesClientResponse ||
		report.PromptTurnRunRegistryCloseCommitClosesRunRegistry ||
		report.EmitsPromptTurnRunRegistryCloseCommitContent ||
		report.StoresPromptTurnRunRegistryCloseCommitPayload ||
		report.CallsAdapter ||
		report.ConsumesAdapterResult ||
		report.CallsModelRunner ||
		report.CallsToolRunner ||
		report.StartsModelRunner ||
		report.StartsToolRunner ||
		report.ModelExecutionStartEnabled ||
		report.ToolExecutionStartEnabled ||
		!report.Redacted {
		t.Fatalf("unexpected prompt turn run registry close commit report: %#v", report)
	}
	for index, expected := range []struct {
		condition     string
		requiredState string
		actualState   string
		ready         bool
		reason        string
	}{
		{"prompt_turn_run_registry_finalizer", "ready", "not_ready", false, "prompt_turn_run_registry_close_commit_finalizer_not_ready"},
		{"prompt_turn_run_registry_close_commit_switch", "enabled", "disabled", false, "prompt_turn_run_registry_close_commit_switch_disabled"},
		{"prompt_turn_run_registry_close_commit_policy", "ready", "not_ready", false, "prompt_turn_run_registry_close_commit_policy_not_ready"},
	} {
		check := report.PromptTurnRunRegistryCloseCommitChecks[index]
		if check.Condition != expected.condition ||
			check.RequiredState != expected.requiredState ||
			check.ActualState != expected.actualState ||
			check.Ready != expected.ready ||
			!check.BlocksPromptTurnRunRegistryCloseCommit ||
			check.BlockedReason != expected.reason {
			t.Fatalf("unexpected prompt turn run registry close commit check %d: %#v", index, check)
		}
	}
	blockedReasons := strings.Join(report.BlockedReasons, ",")
	for _, reason := range []string{
		"prompt_turn_run_registry_close_commit_finalizer_not_ready",
		"prompt_turn_run_registry_close_commit_switch_disabled",
		"prompt_turn_run_registry_close_commit_policy_not_ready",
		"prompt_turn_run_registry_close_commit_envelope_not_ready",
		"prompt_turn_run_registry_close_commit_single_close_commit_not_ready",
		"prompt_turn_run_registry_close_commit_audit_not_ready",
		"prompt_turn_run_registry_close_commit_redaction_not_ready",
	} {
		if !strings.Contains(blockedReasons, reason) {
			t.Fatalf("prompt turn run registry close commit missing blocked reason %q: %#v", reason, report.BlockedReasons)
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
		report.StoresPromptTurnRunRegistryFinalizerPayload ||
		report.StoresPromptTurnRunRegistryCloseCommitPayload ||
		report.StoresToolOutput || report.StoresRawInput || report.StoresRawOutput ||
		report.StoresUsageCost || report.StoresDiffContent || report.StoresFileContent ||
		report.StoresStdoutStderr {
		t.Fatalf("prompt turn run registry close commit report must stay non-executing and non-storing: %#v", report)
	}

	readyRequest := newReadyPromptTurnRunRegistryCloseCommitRequest()
	readyReport, err := NewACPPromptTurnRunRegistryCloseCommit().Evaluate(readyRequest)
	if err != nil {
		t.Fatalf("Evaluate prompt turn run registry close commit ready case: %v", err)
	}
	if readyReport.Readiness != "prompt_turn_run_registry_close_commit_ready" ||
		readyReport.SafeSummary != "prompt turn run registry close commit fixture ready" ||
		len(readyReport.BlockedReasons) != 0 ||
		readyReport.RunRegistryFinalizerReadiness != "prompt_turn_run_registry_finalizer_ready" ||
		readyReport.RunRegistryFinalizerBlockedReasonCount != 0 ||
		!readyReport.PromptTurnRunRegistryCloseCommitReady ||
		!readyReport.PromptTurnRunRegistryCloseCommitAllowed ||
		readyReport.PromptTurnRunRegistryCloseCommitMethodCallable ||
		!readyReport.PromptTurnRunRegistryCloseCommitRunRegistryFinalizerReady ||
		!readyReport.PromptTurnRunRegistryCloseCommitSwitchEnabled ||
		!readyReport.PromptTurnRunRegistryCloseCommitKillSwitchDisengaged ||
		!readyReport.PromptTurnRunRegistryCloseCommitPolicyReady ||
		!readyReport.PromptTurnRunRegistryCloseCommitEnvelopeReady ||
		!readyReport.PromptTurnRunRegistrySingleCloseCommitReady ||
		!readyReport.PromptTurnRunRegistryCloseCommitAuditReady ||
		!readyReport.PromptTurnRunRegistryCloseCommitRedactionReady ||
		!readyReport.PromptTurnRunRegistryCloseCommitRemoteEndpointClosed ||
		!readyReport.PromptTurnRunRegistryCloseCommitNoStorePolicyReady ||
		readyReport.PromptTurnRunRegistryCloseCommitCallsAdapter ||
		readyReport.PromptTurnRunRegistryCloseCommitConsumesAdapterResult ||
		readyReport.PromptTurnRunRegistryCloseCommitStartsRunner ||
		readyReport.PromptTurnRunRegistryCloseCommitPassesControl ||
		readyReport.PromptTurnRunRegistryCloseCommitFlushesPendingResponse ||
		readyReport.PromptTurnRunRegistryCloseCommitCompletesPrompt ||
		readyReport.PromptTurnRunRegistryCloseCommitDispatchesClientResponse ||
		readyReport.PromptTurnRunRegistryCloseCommitClosesRunRegistry ||
		readyReport.EmitsPromptTurnRunRegistryCloseCommitContent ||
		readyReport.StoresPromptTurnRunRegistryCloseCommitPayload {
		t.Fatalf("unexpected ready prompt turn run registry close commit report: %#v", readyReport)
	}
	blockedRequest := readyRequest
	blockedRequest.PromptTurnRunRegistryFinalizerPolicyReady = false
	blockedRequest.PromptTurnRunRegistryCloseCommitPolicyReady = false
	blockedRequest.ModelRunnerStartEnabled = true
	blockedRequest.PromptTurnRunRegistryCloseCommitPayloadStorageEnabled = true
	blockedReport, err := NewACPPromptTurnRunRegistryCloseCommit().Evaluate(blockedRequest)
	if err != nil {
		t.Fatalf("Evaluate prompt turn run registry close commit blocked case: %v", err)
	}
	blockedReasons = strings.Join(blockedReport.BlockedReasons, ",")
	if len(blockedReport.BlockedReasons) != 5 ||
		!strings.Contains(blockedReasons, "prompt_turn_run_registry_close_commit_finalizer_not_ready") ||
		!strings.Contains(blockedReasons, "prompt_turn_run_registry_close_commit_policy_not_ready") ||
		!strings.Contains(blockedReasons, "prompt_turn_run_registry_close_commit_no_store_policy_not_ready") ||
		!strings.Contains(blockedReasons, "prompt_turn_run_registry_close_commit_model_runner_start_enabled") ||
		!strings.Contains(blockedReasons, "prompt_turn_run_registry_close_commit_payload_storage_enabled") ||
		blockedReport.PromptTurnRunRegistryCloseCommitAllowed ||
		blockedReport.PromptTurnRunRegistryCloseCommitCallsAdapter ||
		blockedReport.PromptTurnRunRegistryCloseCommitConsumesAdapterResult ||
		blockedReport.PromptTurnRunRegistryCloseCommitStartsRunner ||
		blockedReport.PromptTurnRunRegistryCloseCommitCallsModelRunner ||
		blockedReport.PromptTurnRunRegistryCloseCommitClosesRunRegistry ||
		blockedReport.StoresPromptTurnRunRegistryCloseCommitPayload {
		t.Fatalf("unexpected blocked prompt turn run registry close commit report: %#v", blockedReport)
	}

	data, err := json.Marshal(report)
	if err != nil {
		t.Fatalf("marshal prompt turn run registry close commit report: %v", err)
	}
	body := string(data)
	for _, forbidden := range []string{"demo-secret", "sk-testsecret", `"prompt"`, `"message"`, `"rawInput"`, `"rawOutput"`, `"toolOutput"`, `"content"`, `"cost"`} {
		if strings.Contains(body, forbidden) {
			t.Fatalf("prompt turn run registry close commit report leaked forbidden field/value %q: %s", forbidden, body)
		}
	}
	for name, mutate := range map[string]func(*ACPPromptTurnRunRegistryCloseCommitRequest){
		"max turn requests": func(request *ACPPromptTurnRunRegistryCloseCommitRequest) {
			request.MaxTurnRequests = -1
		},
		"tool call budget": func(request *ACPPromptTurnRunRegistryCloseCommitRequest) {
			request.ToolCallBudget = -1
		},
		"event count": func(request *ACPPromptTurnRunRegistryCloseCommitRequest) {
			request.EventCount = -1
		},
		"pending update count": func(request *ACPPromptTurnRunRegistryCloseCommitRequest) {
			request.PendingUpdateCount = -1
		},
		"pending permission request count": func(request *ACPPromptTurnRunRegistryCloseCommitRequest) {
			request.PendingPermissionRequestCount = -1
		},
	} {
		request := ACPPromptTurnRunRegistryCloseCommitRequest{}
		mutate(&request)
		if _, err := NewACPPromptTurnRunRegistryCloseCommit().Evaluate(request); err == nil {
			t.Fatalf("expected negative %s error", name)
		}
	}

	srv := NewServer("test")
	sessionID := createSessionForTest(t, srv)
	if _, err := srv.NewPromptTurnRunRegistryCloseCommitReport(newPromptTurnRunRegistryCloseCommitRequestForSession("missing-session", "")); err == nil {
		t.Fatal("expected unknown session error")
	}
	if _, err := srv.NewPromptTurnRunRegistryCloseCommitReport(newPromptTurnRunRegistryCloseCommitRequestForSession(sessionID, "missing-run")); err == nil {
		t.Fatal("expected adapter run mismatch error")
	}
	run, err := srv.beginPromptRun(sessionID, json.RawMessage(`"prompt-1"`))
	if err != nil {
		t.Fatalf("beginPromptRun: %v", err)
	}
	defer func() {
		_, _, _ = srv.finishPromptRun(sessionID, run.ID, StopReasonRefusal, "prompt_run_registry_non_executing_skeleton")
	}()
	report, err = srv.NewPromptTurnRunRegistryCloseCommitReport(newPromptTurnRunRegistryCloseCommitRequestForSession(sessionID, run.ID))
	if err != nil {
		t.Fatalf("NewPromptTurnRunRegistryCloseCommitReport: %v", err)
	}
	if !report.PromptTurnRunRegistryCloseCommitSkeleton ||
		report.SessionID != sessionID ||
		report.AdapterRunID != run.ID ||
		report.PromptTurnRunRegistryCloseCommitBlockedReasonCount != 7 ||
		report.PromptTurnRunRegistryCloseCommitCheckCount != 45 ||
		report.PromptTurnRunRegistryCloseCommitCallsAdapter ||
		report.PromptTurnRunRegistryCloseCommitConsumesAdapterResult ||
		report.PromptTurnRunRegistryCloseCommitStartsRunner ||
		report.PromptTurnRunRegistryCloseCommitPassesControl ||
		report.PromptTurnRunRegistryCloseCommitFlushesPendingResponse ||
		report.PromptTurnRunRegistryCloseCommitClosesRunRegistry ||
		report.EmitsPromptTurnRunRegistryCloseCommitContent ||
		report.StoresPromptTurnRunRegistryCloseCommitPayload {
		t.Fatalf("unexpected server prompt turn run registry close commit report: %#v", report)
	}
}

func TestACPPromptTurnRunRegistryCleanupAuditReportsBlockedChecks(t *testing.T) {
	report, err := NewACPPromptTurnRunRegistryCleanupAudit().Evaluate(ACPPromptTurnRunRegistryCleanupAuditRequest{
		ACPPromptTurnRunRegistryCloseCommitRequest: newPromptTurnRunRegistryCloseCommitRequestForSession("session-1", "run-1"),
	})
	if err != nil {
		t.Fatalf("Evaluate prompt turn run registry cleanup audit: %v", err)
	}
	if report.Mode != "non_executing_prompt_turn_run_registry_cleanup_audit" ||
		report.SessionID != "session-1" ||
		report.AdapterRunID != "run-1" ||
		report.Source != MethodSessionPrompt ||
		report.StopReason != StopReasonRefusal ||
		report.Readiness != "prompt_turn_run_registry_cleanup_audit_blocked" ||
		!report.Ready ||
		report.SafeSummary != "prompt turn run registry cleanup audit fixture blocked" ||
		len(report.BlockedReasons) != 7 ||
		len(report.PromptTurnRunRegistryCleanupAuditChecks) != 46 ||
		report.RunRegistryCloseCommitReadiness != "prompt_turn_run_registry_close_commit_blocked" ||
		report.RunRegistryCloseCommitBlockedReasonCount != 7 ||
		report.RunRegistryCloseCommitCheckCount != 45 ||
		report.KillSwitchState != "engaged" ||
		!report.KillSwitchEngaged ||
		!report.RemoteEndpointClosed ||
		report.PromptTurnRunRegistryCleanupAuditMode != "non_executing_prompt_turn_run_registry_cleanup_audit" ||
		report.PromptTurnRunRegistryCleanupAuditReady ||
		!report.PromptTurnRunRegistryCleanupAuditSkeleton ||
		report.PromptTurnRunRegistryCleanupAuditAllowed ||
		report.PromptTurnRunRegistryCleanupAuditMethodCallable ||
		!report.PromptTurnRunRegistryCleanupAuditEvaluatesCloseCommit ||
		report.PromptTurnRunRegistryCleanupAuditCloseCommitReady ||
		report.PromptTurnRunRegistryCleanupAuditSwitchEnabled ||
		report.PromptTurnRunRegistryCleanupAuditKillSwitchDisengaged ||
		report.PromptTurnRunRegistryCleanupAuditPolicyReady ||
		report.PromptTurnRunRegistryCleanupAuditEnvelopeReady ||
		report.PromptTurnRunRegistrySingleCleanupAuditReady ||
		report.PromptTurnRunRegistryCleanupAuditRecordReady ||
		report.PromptTurnRunRegistryCleanupAuditRedactionReady ||
		!report.PromptTurnRunRegistryCleanupAuditRemoteEndpointClosed ||
		!report.PromptTurnRunRegistryCleanupAuditNoStorePolicyReady ||
		report.PromptTurnRunRegistryCleanupAuditBlockedReasonCount != 7 ||
		report.PromptTurnRunRegistryCleanupAuditCheckCount != 46 ||
		report.PromptTurnRunRegistryCleanupAuditSummaryCount != 1 ||
		report.PromptTurnRunRegistryCleanupAuditCallsAdapter ||
		report.PromptTurnRunRegistryCleanupAuditConsumesAdapterResult ||
		report.PromptTurnRunRegistryCleanupAuditStartsRunner ||
		report.PromptTurnRunRegistryCleanupAuditPassesControl ||
		report.PromptTurnRunRegistryCleanupAuditCallsModelRunner ||
		report.PromptTurnRunRegistryCleanupAuditCallsToolRunner ||
		report.PromptTurnRunRegistryCleanupAuditStartsModelRunner ||
		report.PromptTurnRunRegistryCleanupAuditStartsToolRunner ||
		report.PromptTurnRunRegistryCleanupAuditFlushesPendingResponse ||
		report.PromptTurnRunRegistryCleanupAuditCompletesPrompt ||
		report.PromptTurnRunRegistryCleanupAuditDispatchesClientResponse ||
		report.PromptTurnRunRegistryCleanupAuditClosesRunRegistry ||
		report.PromptTurnRunRegistryCleanupAuditCleansRunRegistry ||
		report.EmitsPromptTurnRunRegistryCleanupAuditContent ||
		report.StoresPromptTurnRunRegistryCleanupAuditPayload ||
		report.CallsAdapter ||
		report.ConsumesAdapterResult ||
		report.CallsModelRunner ||
		report.CallsToolRunner ||
		report.StartsModelRunner ||
		report.StartsToolRunner ||
		report.ModelExecutionStartEnabled ||
		report.ToolExecutionStartEnabled ||
		!report.Redacted {
		t.Fatalf("unexpected prompt turn run registry cleanup audit report: %#v", report)
	}
	for index, expected := range []struct {
		condition     string
		requiredState string
		actualState   string
		ready         bool
		reason        string
	}{
		{"prompt_turn_run_registry_close_commit", "ready", "not_ready", false, "prompt_turn_run_registry_cleanup_audit_close_commit_not_ready"},
		{"prompt_turn_run_registry_cleanup_audit_switch", "enabled", "disabled", false, "prompt_turn_run_registry_cleanup_audit_switch_disabled"},
		{"prompt_turn_run_registry_cleanup_audit_policy", "ready", "not_ready", false, "prompt_turn_run_registry_cleanup_audit_policy_not_ready"},
	} {
		check := report.PromptTurnRunRegistryCleanupAuditChecks[index]
		if check.Condition != expected.condition ||
			check.RequiredState != expected.requiredState ||
			check.ActualState != expected.actualState ||
			check.Ready != expected.ready ||
			!check.BlocksPromptTurnRunRegistryCleanupAudit ||
			check.BlockedReason != expected.reason {
			t.Fatalf("unexpected prompt turn run registry cleanup audit check %d: %#v", index, check)
		}
	}
	blockedReasons := strings.Join(report.BlockedReasons, ",")
	for _, reason := range []string{
		"prompt_turn_run_registry_cleanup_audit_close_commit_not_ready",
		"prompt_turn_run_registry_cleanup_audit_switch_disabled",
		"prompt_turn_run_registry_cleanup_audit_policy_not_ready",
		"prompt_turn_run_registry_cleanup_audit_envelope_not_ready",
		"prompt_turn_run_registry_cleanup_audit_single_cleanup_audit_not_ready",
		"prompt_turn_run_registry_cleanup_audit_record_not_ready",
		"prompt_turn_run_registry_cleanup_audit_redaction_not_ready",
	} {
		if !strings.Contains(blockedReasons, reason) {
			t.Fatalf("prompt turn run registry cleanup audit missing blocked reason %q: %#v", reason, report.BlockedReasons)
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
		report.StoresPromptTurnRunRegistryFinalizerPayload ||
		report.StoresPromptTurnRunRegistryCloseCommitPayload ||
		report.StoresPromptTurnRunRegistryCleanupAuditPayload ||
		report.StoresToolOutput || report.StoresRawInput || report.StoresRawOutput ||
		report.StoresUsageCost || report.StoresDiffContent || report.StoresFileContent ||
		report.StoresStdoutStderr {
		t.Fatalf("prompt turn run registry cleanup audit report must stay non-executing and non-storing: %#v", report)
	}

	readyRequest := newReadyPromptTurnRunRegistryCleanupAuditRequest()
	readyReport, err := NewACPPromptTurnRunRegistryCleanupAudit().Evaluate(readyRequest)
	if err != nil {
		t.Fatalf("Evaluate prompt turn run registry cleanup audit ready case: %v", err)
	}
	if readyReport.Readiness != "prompt_turn_run_registry_cleanup_audit_ready" ||
		readyReport.SafeSummary != "prompt turn run registry cleanup audit fixture ready" ||
		len(readyReport.BlockedReasons) != 0 ||
		readyReport.RunRegistryCloseCommitReadiness != "prompt_turn_run_registry_close_commit_ready" ||
		readyReport.RunRegistryCloseCommitBlockedReasonCount != 0 ||
		!readyReport.PromptTurnRunRegistryCleanupAuditReady ||
		!readyReport.PromptTurnRunRegistryCleanupAuditAllowed ||
		readyReport.PromptTurnRunRegistryCleanupAuditMethodCallable ||
		!readyReport.PromptTurnRunRegistryCleanupAuditCloseCommitReady ||
		!readyReport.PromptTurnRunRegistryCleanupAuditSwitchEnabled ||
		!readyReport.PromptTurnRunRegistryCleanupAuditKillSwitchDisengaged ||
		!readyReport.PromptTurnRunRegistryCleanupAuditPolicyReady ||
		!readyReport.PromptTurnRunRegistryCleanupAuditEnvelopeReady ||
		!readyReport.PromptTurnRunRegistrySingleCleanupAuditReady ||
		!readyReport.PromptTurnRunRegistryCleanupAuditRecordReady ||
		!readyReport.PromptTurnRunRegistryCleanupAuditRedactionReady ||
		!readyReport.PromptTurnRunRegistryCleanupAuditRemoteEndpointClosed ||
		!readyReport.PromptTurnRunRegistryCleanupAuditNoStorePolicyReady ||
		readyReport.PromptTurnRunRegistryCleanupAuditCallsAdapter ||
		readyReport.PromptTurnRunRegistryCleanupAuditConsumesAdapterResult ||
		readyReport.PromptTurnRunRegistryCleanupAuditStartsRunner ||
		readyReport.PromptTurnRunRegistryCleanupAuditPassesControl ||
		readyReport.PromptTurnRunRegistryCleanupAuditFlushesPendingResponse ||
		readyReport.PromptTurnRunRegistryCleanupAuditCompletesPrompt ||
		readyReport.PromptTurnRunRegistryCleanupAuditDispatchesClientResponse ||
		readyReport.PromptTurnRunRegistryCleanupAuditClosesRunRegistry ||
		readyReport.PromptTurnRunRegistryCleanupAuditCleansRunRegistry ||
		readyReport.EmitsPromptTurnRunRegistryCleanupAuditContent ||
		readyReport.StoresPromptTurnRunRegistryCleanupAuditPayload {
		t.Fatalf("unexpected ready prompt turn run registry cleanup audit report: %#v", readyReport)
	}
	blockedRequest := readyRequest
	blockedRequest.PromptTurnRunRegistryCloseCommitPolicyReady = false
	blockedRequest.PromptTurnRunRegistryCleanupAuditPolicyReady = false
	blockedRequest.ModelRunnerStartEnabled = true
	blockedRequest.PromptTurnRunRegistryCleanupAuditPayloadStorageEnabled = true
	blockedReport, err := NewACPPromptTurnRunRegistryCleanupAudit().Evaluate(blockedRequest)
	if err != nil {
		t.Fatalf("Evaluate prompt turn run registry cleanup audit blocked case: %v", err)
	}
	blockedReasons = strings.Join(blockedReport.BlockedReasons, ",")
	if len(blockedReport.BlockedReasons) != 5 ||
		!strings.Contains(blockedReasons, "prompt_turn_run_registry_cleanup_audit_close_commit_not_ready") ||
		!strings.Contains(blockedReasons, "prompt_turn_run_registry_cleanup_audit_policy_not_ready") ||
		!strings.Contains(blockedReasons, "prompt_turn_run_registry_cleanup_audit_no_store_policy_not_ready") ||
		!strings.Contains(blockedReasons, "prompt_turn_run_registry_cleanup_audit_model_runner_start_enabled") ||
		!strings.Contains(blockedReasons, "prompt_turn_run_registry_cleanup_audit_payload_storage_enabled") ||
		blockedReport.PromptTurnRunRegistryCleanupAuditAllowed ||
		blockedReport.PromptTurnRunRegistryCleanupAuditCallsAdapter ||
		blockedReport.PromptTurnRunRegistryCleanupAuditConsumesAdapterResult ||
		blockedReport.PromptTurnRunRegistryCleanupAuditStartsRunner ||
		blockedReport.PromptTurnRunRegistryCleanupAuditCallsModelRunner ||
		blockedReport.PromptTurnRunRegistryCleanupAuditClosesRunRegistry ||
		blockedReport.PromptTurnRunRegistryCleanupAuditCleansRunRegistry ||
		blockedReport.StoresPromptTurnRunRegistryCleanupAuditPayload {
		t.Fatalf("unexpected blocked prompt turn run registry cleanup audit report: %#v", blockedReport)
	}

	data, err := json.Marshal(report)
	if err != nil {
		t.Fatalf("marshal prompt turn run registry cleanup audit report: %v", err)
	}
	body := string(data)
	for _, forbidden := range []string{"demo-secret", "sk-testsecret", `"prompt"`, `"message"`, `"rawInput"`, `"rawOutput"`, `"toolOutput"`, `"content"`, `"cost"`} {
		if strings.Contains(body, forbidden) {
			t.Fatalf("prompt turn run registry cleanup audit report leaked forbidden field/value %q: %s", forbidden, body)
		}
	}
	for name, mutate := range map[string]func(*ACPPromptTurnRunRegistryCleanupAuditRequest){
		"max turn requests": func(request *ACPPromptTurnRunRegistryCleanupAuditRequest) {
			request.MaxTurnRequests = -1
		},
		"tool call budget": func(request *ACPPromptTurnRunRegistryCleanupAuditRequest) {
			request.ToolCallBudget = -1
		},
		"event count": func(request *ACPPromptTurnRunRegistryCleanupAuditRequest) {
			request.EventCount = -1
		},
		"pending update count": func(request *ACPPromptTurnRunRegistryCleanupAuditRequest) {
			request.PendingUpdateCount = -1
		},
		"pending permission request count": func(request *ACPPromptTurnRunRegistryCleanupAuditRequest) {
			request.PendingPermissionRequestCount = -1
		},
	} {
		request := ACPPromptTurnRunRegistryCleanupAuditRequest{}
		mutate(&request)
		if _, err := NewACPPromptTurnRunRegistryCleanupAudit().Evaluate(request); err == nil {
			t.Fatalf("expected negative %s error", name)
		}
	}

	srv := NewServer("test")
	sessionID := createSessionForTest(t, srv)
	if _, err := srv.NewPromptTurnRunRegistryCleanupAuditReport(newPromptTurnRunRegistryCleanupAuditRequestForSession("missing-session", "")); err == nil {
		t.Fatal("expected unknown session error")
	}
	if _, err := srv.NewPromptTurnRunRegistryCleanupAuditReport(newPromptTurnRunRegistryCleanupAuditRequestForSession(sessionID, "missing-run")); err == nil {
		t.Fatal("expected adapter run mismatch error")
	}
	run, err := srv.beginPromptRun(sessionID, json.RawMessage(`"prompt-1"`))
	if err != nil {
		t.Fatalf("beginPromptRun: %v", err)
	}
	defer func() {
		_, _, _ = srv.finishPromptRun(sessionID, run.ID, StopReasonRefusal, "prompt_run_registry_non_executing_skeleton")
	}()
	report, err = srv.NewPromptTurnRunRegistryCleanupAuditReport(newPromptTurnRunRegistryCleanupAuditRequestForSession(sessionID, run.ID))
	if err != nil {
		t.Fatalf("NewPromptTurnRunRegistryCleanupAuditReport: %v", err)
	}
	if !report.PromptTurnRunRegistryCleanupAuditSkeleton ||
		report.SessionID != sessionID ||
		report.AdapterRunID != run.ID ||
		report.PromptTurnRunRegistryCleanupAuditBlockedReasonCount != 7 ||
		report.PromptTurnRunRegistryCleanupAuditCheckCount != 46 ||
		report.PromptTurnRunRegistryCleanupAuditCallsAdapter ||
		report.PromptTurnRunRegistryCleanupAuditConsumesAdapterResult ||
		report.PromptTurnRunRegistryCleanupAuditStartsRunner ||
		report.PromptTurnRunRegistryCleanupAuditPassesControl ||
		report.PromptTurnRunRegistryCleanupAuditFlushesPendingResponse ||
		report.PromptTurnRunRegistryCleanupAuditClosesRunRegistry ||
		report.PromptTurnRunRegistryCleanupAuditCleansRunRegistry ||
		report.EmitsPromptTurnRunRegistryCleanupAuditContent ||
		report.StoresPromptTurnRunRegistryCleanupAuditPayload {
		t.Fatalf("unexpected server prompt turn run registry cleanup audit report: %#v", report)
	}
}
