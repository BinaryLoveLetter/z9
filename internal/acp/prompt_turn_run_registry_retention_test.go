package acp

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestACPPromptTurnRunRegistryRetentionPolicyReportsBlockedChecks(t *testing.T) {
	report, err := NewACPPromptTurnRunRegistryRetentionPolicy().Evaluate(ACPPromptTurnRunRegistryRetentionPolicyRequest{
		ACPPromptTurnRunRegistryCleanupAuditRequest: newPromptTurnRunRegistryCleanupAuditRequestForSession("session-1", "run-1"),
	})
	if err != nil {
		t.Fatalf("Evaluate prompt turn run registry retention policy: %v", err)
	}
	if report.Mode != "non_executing_prompt_turn_run_registry_retention_policy" ||
		report.SessionID != "session-1" ||
		report.AdapterRunID != "run-1" ||
		report.Source != MethodSessionPrompt ||
		report.StopReason != StopReasonRefusal ||
		report.Readiness != "prompt_turn_run_registry_retention_policy_blocked" ||
		!report.Ready ||
		report.SafeSummary != "prompt turn run registry retention policy fixture blocked" ||
		len(report.BlockedReasons) != 7 ||
		len(report.PromptTurnRunRegistryRetentionPolicyChecks) != 47 ||
		report.RunRegistryCleanupAuditReadiness != "prompt_turn_run_registry_cleanup_audit_blocked" ||
		report.RunRegistryCleanupAuditBlockedReasonCount != 7 ||
		report.RunRegistryCleanupAuditCheckCount != 46 ||
		report.KillSwitchState != "engaged" ||
		!report.KillSwitchEngaged ||
		!report.RemoteEndpointClosed ||
		report.PromptTurnRunRegistryRetentionPolicyMode != "non_executing_prompt_turn_run_registry_retention_policy" ||
		report.PromptTurnRunRegistryRetentionPolicyReady ||
		!report.PromptTurnRunRegistryRetentionPolicySkeleton ||
		report.PromptTurnRunRegistryRetentionPolicyAllowed ||
		report.PromptTurnRunRegistryRetentionPolicyMethodCallable ||
		!report.PromptTurnRunRegistryRetentionPolicyEvaluatesCleanupAudit ||
		report.PromptTurnRunRegistryRetentionPolicyCleanupAuditReady ||
		report.PromptTurnRunRegistryRetentionPolicySwitchEnabled ||
		report.PromptTurnRunRegistryRetentionPolicyKillSwitchDisengaged ||
		report.PromptTurnRunRegistryRetentionPolicyPolicyReady ||
		report.PromptTurnRunRegistryRetentionPolicyEnvelopeReady ||
		report.PromptTurnRunRegistryLocalRetentionBoundaryReady ||
		report.PromptTurnRunRegistryRetentionAuditSummaryReady ||
		report.PromptTurnRunRegistryRetentionRedactionReady ||
		!report.PromptTurnRunRegistryRetentionPolicyRemoteEndpointClosed ||
		!report.PromptTurnRunRegistryRetentionPolicyNoStorePolicyReady ||
		report.PromptTurnRunRegistryRetentionPolicyBlockedReasonCount != 7 ||
		report.PromptTurnRunRegistryRetentionPolicyCheckCount != 47 ||
		report.PromptTurnRunRegistryRetentionPolicySummaryCount != 1 ||
		report.PromptTurnRunRegistryRetentionPolicyCallsAdapter ||
		report.PromptTurnRunRegistryRetentionPolicyConsumesAdapterResult ||
		report.PromptTurnRunRegistryRetentionPolicyStartsRunner ||
		report.PromptTurnRunRegistryRetentionPolicyPassesControl ||
		report.PromptTurnRunRegistryRetentionPolicyCallsModelRunner ||
		report.PromptTurnRunRegistryRetentionPolicyCallsToolRunner ||
		report.PromptTurnRunRegistryRetentionPolicyStartsModelRunner ||
		report.PromptTurnRunRegistryRetentionPolicyStartsToolRunner ||
		report.PromptTurnRunRegistryRetentionPolicyFlushesPendingResponse ||
		report.PromptTurnRunRegistryRetentionPolicyCompletesPrompt ||
		report.PromptTurnRunRegistryRetentionPolicyDispatchesClientResponse ||
		report.PromptTurnRunRegistryRetentionPolicyClosesRunRegistry ||
		report.PromptTurnRunRegistryRetentionPolicyCleansRunRegistry ||
		report.PromptTurnRunRegistryRetentionPolicyAppliesRetention ||
		report.EmitsPromptTurnRunRegistryRetentionPolicyContent ||
		report.StoresPromptTurnRunRegistryRetentionPolicyPayload ||
		report.CallsAdapter ||
		report.ConsumesAdapterResult ||
		report.CallsModelRunner ||
		report.CallsToolRunner ||
		report.StartsModelRunner ||
		report.StartsToolRunner ||
		report.ModelExecutionStartEnabled ||
		report.ToolExecutionStartEnabled ||
		!report.Redacted {
		t.Fatalf("unexpected prompt turn run registry retention policy report: %#v", report)
	}
	for index, expected := range []struct {
		condition     string
		requiredState string
		actualState   string
		ready         bool
		reason        string
	}{
		{"prompt_turn_run_registry_cleanup_audit", "ready", "not_ready", false, "prompt_turn_run_registry_retention_policy_cleanup_audit_not_ready"},
		{"prompt_turn_run_registry_retention_policy_switch", "enabled", "disabled", false, "prompt_turn_run_registry_retention_policy_switch_disabled"},
		{"prompt_turn_run_registry_retention_policy", "ready", "not_ready", false, "prompt_turn_run_registry_retention_policy_not_ready"},
	} {
		check := report.PromptTurnRunRegistryRetentionPolicyChecks[index]
		if check.Condition != expected.condition ||
			check.RequiredState != expected.requiredState ||
			check.ActualState != expected.actualState ||
			check.Ready != expected.ready ||
			!check.BlocksPromptTurnRunRegistryRetention ||
			check.BlockedReason != expected.reason {
			t.Fatalf("unexpected prompt turn run registry retention policy check %d: %#v", index, check)
		}
	}
	blockedReasons := strings.Join(report.BlockedReasons, ",")
	for _, reason := range []string{
		"prompt_turn_run_registry_retention_policy_cleanup_audit_not_ready",
		"prompt_turn_run_registry_retention_policy_switch_disabled",
		"prompt_turn_run_registry_retention_policy_not_ready",
		"prompt_turn_run_registry_retention_envelope_not_ready",
		"prompt_turn_run_registry_local_retention_boundary_not_ready",
		"prompt_turn_run_registry_retention_audit_summary_not_ready",
		"prompt_turn_run_registry_retention_redaction_not_ready",
	} {
		if !strings.Contains(blockedReasons, reason) {
			t.Fatalf("prompt turn run registry retention policy missing blocked reason %q: %#v", reason, report.BlockedReasons)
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
		report.StoresPromptTurnRunRegistryRetentionPolicyPayload ||
		report.StoresToolOutput || report.StoresRawInput || report.StoresRawOutput ||
		report.StoresUsageCost || report.StoresDiffContent || report.StoresFileContent ||
		report.StoresStdoutStderr {
		t.Fatalf("prompt turn run registry retention policy report must stay non-executing and non-storing: %#v", report)
	}

	readyRequest := newReadyPromptTurnRunRegistryRetentionPolicyRequest()
	readyReport, err := NewACPPromptTurnRunRegistryRetentionPolicy().Evaluate(readyRequest)
	if err != nil {
		t.Fatalf("Evaluate prompt turn run registry retention policy ready case: %v", err)
	}
	if readyReport.Readiness != "prompt_turn_run_registry_retention_policy_ready" ||
		readyReport.SafeSummary != "prompt turn run registry retention policy fixture ready" ||
		len(readyReport.BlockedReasons) != 0 ||
		readyReport.RunRegistryCleanupAuditReadiness != "prompt_turn_run_registry_cleanup_audit_ready" ||
		readyReport.RunRegistryCleanupAuditBlockedReasonCount != 0 ||
		!readyReport.PromptTurnRunRegistryRetentionPolicyReady ||
		!readyReport.PromptTurnRunRegistryRetentionPolicyAllowed ||
		readyReport.PromptTurnRunRegistryRetentionPolicyMethodCallable ||
		!readyReport.PromptTurnRunRegistryRetentionPolicyCleanupAuditReady ||
		!readyReport.PromptTurnRunRegistryRetentionPolicySwitchEnabled ||
		!readyReport.PromptTurnRunRegistryRetentionPolicyKillSwitchDisengaged ||
		!readyReport.PromptTurnRunRegistryRetentionPolicyPolicyReady ||
		!readyReport.PromptTurnRunRegistryRetentionPolicyEnvelopeReady ||
		!readyReport.PromptTurnRunRegistryLocalRetentionBoundaryReady ||
		!readyReport.PromptTurnRunRegistryRetentionAuditSummaryReady ||
		!readyReport.PromptTurnRunRegistryRetentionRedactionReady ||
		!readyReport.PromptTurnRunRegistryRetentionPolicyRemoteEndpointClosed ||
		!readyReport.PromptTurnRunRegistryRetentionPolicyNoStorePolicyReady ||
		readyReport.PromptTurnRunRegistryRetentionPolicyCallsAdapter ||
		readyReport.PromptTurnRunRegistryRetentionPolicyConsumesAdapterResult ||
		readyReport.PromptTurnRunRegistryRetentionPolicyStartsRunner ||
		readyReport.PromptTurnRunRegistryRetentionPolicyPassesControl ||
		readyReport.PromptTurnRunRegistryRetentionPolicyFlushesPendingResponse ||
		readyReport.PromptTurnRunRegistryRetentionPolicyCompletesPrompt ||
		readyReport.PromptTurnRunRegistryRetentionPolicyDispatchesClientResponse ||
		readyReport.PromptTurnRunRegistryRetentionPolicyClosesRunRegistry ||
		readyReport.PromptTurnRunRegistryRetentionPolicyCleansRunRegistry ||
		readyReport.PromptTurnRunRegistryRetentionPolicyAppliesRetention ||
		readyReport.EmitsPromptTurnRunRegistryRetentionPolicyContent ||
		readyReport.StoresPromptTurnRunRegistryRetentionPolicyPayload {
		t.Fatalf("unexpected ready prompt turn run registry retention policy report: %#v", readyReport)
	}
	blockedRequest := readyRequest
	blockedRequest.PromptTurnRunRegistryCleanupAuditPolicyReady = false
	blockedRequest.PromptTurnRunRegistryRetentionPolicyReady = false
	blockedRequest.ModelRunnerStartEnabled = true
	blockedRequest.PromptTurnRunRegistryRetentionPolicyPayloadStorageEnabled = true
	blockedReport, err := NewACPPromptTurnRunRegistryRetentionPolicy().Evaluate(blockedRequest)
	if err != nil {
		t.Fatalf("Evaluate prompt turn run registry retention policy blocked case: %v", err)
	}
	blockedReasons = strings.Join(blockedReport.BlockedReasons, ",")
	if len(blockedReport.BlockedReasons) != 5 ||
		!strings.Contains(blockedReasons, "prompt_turn_run_registry_retention_policy_cleanup_audit_not_ready") ||
		!strings.Contains(blockedReasons, "prompt_turn_run_registry_retention_policy_not_ready") ||
		!strings.Contains(blockedReasons, "prompt_turn_run_registry_retention_policy_no_store_policy_not_ready") ||
		!strings.Contains(blockedReasons, "prompt_turn_run_registry_retention_policy_model_runner_start_enabled") ||
		!strings.Contains(blockedReasons, "prompt_turn_run_registry_retention_policy_payload_storage_enabled") ||
		blockedReport.PromptTurnRunRegistryRetentionPolicyAllowed ||
		blockedReport.PromptTurnRunRegistryRetentionPolicyCallsAdapter ||
		blockedReport.PromptTurnRunRegistryRetentionPolicyConsumesAdapterResult ||
		blockedReport.PromptTurnRunRegistryRetentionPolicyStartsRunner ||
		blockedReport.PromptTurnRunRegistryRetentionPolicyCallsModelRunner ||
		blockedReport.PromptTurnRunRegistryRetentionPolicyClosesRunRegistry ||
		blockedReport.PromptTurnRunRegistryRetentionPolicyCleansRunRegistry ||
		blockedReport.PromptTurnRunRegistryRetentionPolicyAppliesRetention ||
		blockedReport.StoresPromptTurnRunRegistryRetentionPolicyPayload {
		t.Fatalf("unexpected blocked prompt turn run registry retention policy report: %#v", blockedReport)
	}

	data, err := json.Marshal(report)
	if err != nil {
		t.Fatalf("marshal prompt turn run registry retention policy report: %v", err)
	}
	body := string(data)
	for _, forbidden := range []string{"demo-secret", "sk-testsecret", `"prompt"`, `"message"`, `"rawInput"`, `"rawOutput"`, `"toolOutput"`, `"content"`, `"cost"`} {
		if strings.Contains(body, forbidden) {
			t.Fatalf("prompt turn run registry retention policy report leaked forbidden field/value %q: %s", forbidden, body)
		}
	}
	for name, mutate := range map[string]func(*ACPPromptTurnRunRegistryRetentionPolicyRequest){
		"max turn requests": func(request *ACPPromptTurnRunRegistryRetentionPolicyRequest) {
			request.MaxTurnRequests = -1
		},
		"tool call budget": func(request *ACPPromptTurnRunRegistryRetentionPolicyRequest) {
			request.ToolCallBudget = -1
		},
		"event count": func(request *ACPPromptTurnRunRegistryRetentionPolicyRequest) {
			request.EventCount = -1
		},
		"pending update count": func(request *ACPPromptTurnRunRegistryRetentionPolicyRequest) {
			request.PendingUpdateCount = -1
		},
		"pending permission request count": func(request *ACPPromptTurnRunRegistryRetentionPolicyRequest) {
			request.PendingPermissionRequestCount = -1
		},
	} {
		request := ACPPromptTurnRunRegistryRetentionPolicyRequest{}
		mutate(&request)
		if _, err := NewACPPromptTurnRunRegistryRetentionPolicy().Evaluate(request); err == nil {
			t.Fatalf("expected negative %s error", name)
		}
	}

	srv := NewServer("test")
	sessionID := createSessionForTest(t, srv)
	if _, err := srv.NewPromptTurnRunRegistryRetentionPolicyReport(newPromptTurnRunRegistryRetentionPolicyRequestForSession("missing-session", "")); err == nil {
		t.Fatal("expected unknown session error")
	}
	if _, err := srv.NewPromptTurnRunRegistryRetentionPolicyReport(newPromptTurnRunRegistryRetentionPolicyRequestForSession(sessionID, "missing-run")); err == nil {
		t.Fatal("expected adapter run mismatch error")
	}
	run, err := srv.beginPromptRun(sessionID, json.RawMessage(`"prompt-1"`))
	if err != nil {
		t.Fatalf("beginPromptRun: %v", err)
	}
	defer func() {
		_, _, _ = srv.finishPromptRun(sessionID, run.ID, StopReasonRefusal, "prompt_run_registry_non_executing_skeleton")
	}()
	report, err = srv.NewPromptTurnRunRegistryRetentionPolicyReport(newPromptTurnRunRegistryRetentionPolicyRequestForSession(sessionID, run.ID))
	if err != nil {
		t.Fatalf("NewPromptTurnRunRegistryRetentionPolicyReport: %v", err)
	}
	if !report.PromptTurnRunRegistryRetentionPolicySkeleton ||
		report.SessionID != sessionID ||
		report.AdapterRunID != run.ID ||
		report.PromptTurnRunRegistryRetentionPolicyBlockedReasonCount != 7 ||
		report.PromptTurnRunRegistryRetentionPolicyCheckCount != 47 ||
		report.PromptTurnRunRegistryRetentionPolicyCallsAdapter ||
		report.PromptTurnRunRegistryRetentionPolicyConsumesAdapterResult ||
		report.PromptTurnRunRegistryRetentionPolicyStartsRunner ||
		report.PromptTurnRunRegistryRetentionPolicyPassesControl ||
		report.PromptTurnRunRegistryRetentionPolicyFlushesPendingResponse ||
		report.PromptTurnRunRegistryRetentionPolicyClosesRunRegistry ||
		report.PromptTurnRunRegistryRetentionPolicyCleansRunRegistry ||
		report.PromptTurnRunRegistryRetentionPolicyAppliesRetention ||
		report.EmitsPromptTurnRunRegistryRetentionPolicyContent ||
		report.StoresPromptTurnRunRegistryRetentionPolicyPayload {
		t.Fatalf("unexpected server prompt turn run registry retention policy report: %#v", report)
	}
}

func TestACPPromptTurnRunRegistryRetentionExpiryReviewReportsBlockedChecks(t *testing.T) {
	report, err := NewACPPromptTurnRunRegistryRetentionExpiryReview().Evaluate(ACPPromptTurnRunRegistryRetentionExpiryReviewRequest{
		ACPPromptTurnRunRegistryRetentionPolicyRequest: newPromptTurnRunRegistryRetentionPolicyRequestForSession("session-1", "run-1"),
	})
	if err != nil {
		t.Fatalf("Evaluate prompt turn run registry retention expiry review: %v", err)
	}
	if report.Mode != "non_executing_prompt_turn_run_registry_retention_expiry_review" ||
		report.SessionID != "session-1" ||
		report.AdapterRunID != "run-1" ||
		report.Source != MethodSessionPrompt ||
		report.StopReason != StopReasonRefusal ||
		report.Readiness != "prompt_turn_run_registry_retention_expiry_review_blocked" ||
		!report.Ready ||
		report.SafeSummary != "prompt turn run registry retention expiry review fixture blocked" ||
		len(report.BlockedReasons) != 7 ||
		len(report.PromptTurnRunRegistryRetentionExpiryReviewChecks) != 48 ||
		report.RunRegistryRetentionPolicyReadiness != "prompt_turn_run_registry_retention_policy_blocked" ||
		report.RunRegistryRetentionPolicyBlockedReasonCount != 7 ||
		report.RunRegistryRetentionPolicyCheckCount != 47 ||
		report.KillSwitchState != "engaged" ||
		!report.KillSwitchEngaged ||
		!report.RemoteEndpointClosed ||
		report.PromptTurnRunRegistryRetentionExpiryReviewMode != "non_executing_prompt_turn_run_registry_retention_expiry_review" ||
		report.PromptTurnRunRegistryRetentionExpiryReviewReady ||
		!report.PromptTurnRunRegistryRetentionExpiryReviewSkeleton ||
		report.PromptTurnRunRegistryRetentionExpiryReviewAllowed ||
		report.PromptTurnRunRegistryRetentionExpiryReviewMethodCallable ||
		!report.PromptTurnRunRegistryRetentionExpiryReviewEvaluatesRetentionPolicy ||
		report.PromptTurnRunRegistryRetentionExpiryReviewRetentionPolicyReady ||
		report.PromptTurnRunRegistryRetentionExpiryReviewSwitchEnabled ||
		report.PromptTurnRunRegistryRetentionExpiryReviewKillSwitchDisengaged ||
		report.PromptTurnRunRegistryRetentionExpiryReviewPolicyReady ||
		report.PromptTurnRunRegistryRetentionExpiryEnvelopeReady ||
		report.PromptTurnRunRegistryRetentionExpiryBoundaryReady ||
		report.PromptTurnRunRegistryRetentionExpiryAuditReady ||
		report.PromptTurnRunRegistryRetentionExpiryRedactionReady ||
		!report.PromptTurnRunRegistryRetentionExpiryReviewRemoteEndpointClosed ||
		!report.PromptTurnRunRegistryRetentionExpiryReviewNoStorePolicyReady ||
		report.PromptTurnRunRegistryRetentionExpiryReviewBlockedReasonCount != 7 ||
		report.PromptTurnRunRegistryRetentionExpiryReviewCheckCount != 48 ||
		report.PromptTurnRunRegistryRetentionExpiryReviewSummaryCount != 1 ||
		report.PromptTurnRunRegistryRetentionExpiryReviewCallsAdapter ||
		report.PromptTurnRunRegistryRetentionExpiryReviewConsumesAdapterResult ||
		report.PromptTurnRunRegistryRetentionExpiryReviewStartsRunner ||
		report.PromptTurnRunRegistryRetentionExpiryReviewPassesControl ||
		report.PromptTurnRunRegistryRetentionExpiryReviewCallsModelRunner ||
		report.PromptTurnRunRegistryRetentionExpiryReviewCallsToolRunner ||
		report.PromptTurnRunRegistryRetentionExpiryReviewStartsModelRunner ||
		report.PromptTurnRunRegistryRetentionExpiryReviewStartsToolRunner ||
		report.PromptTurnRunRegistryRetentionExpiryReviewFlushesPendingResponse ||
		report.PromptTurnRunRegistryRetentionExpiryReviewCompletesPrompt ||
		report.PromptTurnRunRegistryRetentionExpiryReviewDispatchesClientResponse ||
		report.PromptTurnRunRegistryRetentionExpiryReviewClosesRunRegistry ||
		report.PromptTurnRunRegistryRetentionExpiryReviewCleansRunRegistry ||
		report.PromptTurnRunRegistryRetentionExpiryReviewAppliesRetention ||
		report.PromptTurnRunRegistryRetentionExpiryReviewDeletesExpiredEntries ||
		report.EmitsPromptTurnRunRegistryRetentionExpiryReviewContent ||
		report.StoresPromptTurnRunRegistryRetentionExpiryReviewPayload ||
		report.CallsAdapter ||
		report.ConsumesAdapterResult ||
		report.CallsModelRunner ||
		report.CallsToolRunner ||
		report.StartsModelRunner ||
		report.StartsToolRunner ||
		report.ModelExecutionStartEnabled ||
		report.ToolExecutionStartEnabled ||
		!report.Redacted {
		t.Fatalf("unexpected prompt turn run registry retention expiry review report: %#v", report)
	}
	for index, expected := range []struct {
		condition     string
		requiredState string
		actualState   string
		ready         bool
		reason        string
	}{
		{"prompt_turn_run_registry_retention_policy", "ready", "not_ready", false, "prompt_turn_run_registry_retention_expiry_review_retention_policy_not_ready"},
		{"prompt_turn_run_registry_retention_expiry_review_switch", "enabled", "disabled", false, "prompt_turn_run_registry_retention_expiry_review_switch_disabled"},
		{"prompt_turn_run_registry_retention_expiry_review", "ready", "not_ready", false, "prompt_turn_run_registry_retention_expiry_review_not_ready"},
	} {
		check := report.PromptTurnRunRegistryRetentionExpiryReviewChecks[index]
		if check.Condition != expected.condition ||
			check.RequiredState != expected.requiredState ||
			check.ActualState != expected.actualState ||
			check.Ready != expected.ready ||
			!check.BlocksPromptTurnRunRegistryRetentionExpiryReview ||
			check.BlockedReason != expected.reason {
			t.Fatalf("unexpected prompt turn run registry retention expiry review check %d: %#v", index, check)
		}
	}
	blockedReasons := strings.Join(report.BlockedReasons, ",")
	for _, reason := range []string{
		"prompt_turn_run_registry_retention_expiry_review_retention_policy_not_ready",
		"prompt_turn_run_registry_retention_expiry_review_switch_disabled",
		"prompt_turn_run_registry_retention_expiry_review_not_ready",
		"prompt_turn_run_registry_retention_expiry_review_envelope_not_ready",
		"prompt_turn_run_registry_retention_expiry_review_boundary_not_ready",
		"prompt_turn_run_registry_retention_expiry_review_audit_not_ready",
		"prompt_turn_run_registry_retention_expiry_review_redaction_not_ready",
	} {
		if !strings.Contains(blockedReasons, reason) {
			t.Fatalf("prompt turn run registry retention expiry review missing blocked reason %q: %#v", reason, report.BlockedReasons)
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
		report.StoresPromptTurnRunRegistryRetentionPolicyPayload ||
		report.StoresPromptTurnRunRegistryRetentionExpiryReviewPayload ||
		report.StoresToolOutput || report.StoresRawInput || report.StoresRawOutput ||
		report.StoresUsageCost || report.StoresDiffContent || report.StoresFileContent ||
		report.StoresStdoutStderr {
		t.Fatalf("prompt turn run registry retention expiry review report must stay non-executing and non-storing: %#v", report)
	}

	readyRequest := newReadyPromptTurnRunRegistryRetentionExpiryReviewRequest()
	readyReport, err := NewACPPromptTurnRunRegistryRetentionExpiryReview().Evaluate(readyRequest)
	if err != nil {
		t.Fatalf("Evaluate prompt turn run registry retention expiry review ready case: %v", err)
	}
	if readyReport.Readiness != "prompt_turn_run_registry_retention_expiry_review_ready" ||
		readyReport.SafeSummary != "prompt turn run registry retention expiry review fixture ready" ||
		len(readyReport.BlockedReasons) != 0 ||
		readyReport.RunRegistryRetentionPolicyReadiness != "prompt_turn_run_registry_retention_policy_ready" ||
		readyReport.RunRegistryRetentionPolicyBlockedReasonCount != 0 ||
		!readyReport.PromptTurnRunRegistryRetentionExpiryReviewReady ||
		!readyReport.PromptTurnRunRegistryRetentionExpiryReviewAllowed ||
		readyReport.PromptTurnRunRegistryRetentionExpiryReviewMethodCallable ||
		!readyReport.PromptTurnRunRegistryRetentionExpiryReviewRetentionPolicyReady ||
		!readyReport.PromptTurnRunRegistryRetentionExpiryReviewSwitchEnabled ||
		!readyReport.PromptTurnRunRegistryRetentionExpiryReviewKillSwitchDisengaged ||
		!readyReport.PromptTurnRunRegistryRetentionExpiryReviewPolicyReady ||
		!readyReport.PromptTurnRunRegistryRetentionExpiryEnvelopeReady ||
		!readyReport.PromptTurnRunRegistryRetentionExpiryBoundaryReady ||
		!readyReport.PromptTurnRunRegistryRetentionExpiryAuditReady ||
		!readyReport.PromptTurnRunRegistryRetentionExpiryRedactionReady ||
		!readyReport.PromptTurnRunRegistryRetentionExpiryReviewRemoteEndpointClosed ||
		!readyReport.PromptTurnRunRegistryRetentionExpiryReviewNoStorePolicyReady ||
		readyReport.PromptTurnRunRegistryRetentionExpiryReviewCallsAdapter ||
		readyReport.PromptTurnRunRegistryRetentionExpiryReviewConsumesAdapterResult ||
		readyReport.PromptTurnRunRegistryRetentionExpiryReviewStartsRunner ||
		readyReport.PromptTurnRunRegistryRetentionExpiryReviewPassesControl ||
		readyReport.PromptTurnRunRegistryRetentionExpiryReviewFlushesPendingResponse ||
		readyReport.PromptTurnRunRegistryRetentionExpiryReviewCompletesPrompt ||
		readyReport.PromptTurnRunRegistryRetentionExpiryReviewDispatchesClientResponse ||
		readyReport.PromptTurnRunRegistryRetentionExpiryReviewClosesRunRegistry ||
		readyReport.PromptTurnRunRegistryRetentionExpiryReviewCleansRunRegistry ||
		readyReport.PromptTurnRunRegistryRetentionExpiryReviewAppliesRetention ||
		readyReport.PromptTurnRunRegistryRetentionExpiryReviewDeletesExpiredEntries ||
		readyReport.EmitsPromptTurnRunRegistryRetentionExpiryReviewContent ||
		readyReport.StoresPromptTurnRunRegistryRetentionExpiryReviewPayload {
		t.Fatalf("unexpected ready prompt turn run registry retention expiry review report: %#v", readyReport)
	}
	blockedRequest := readyRequest
	blockedRequest.PromptTurnRunRegistryRetentionPolicyReady = false
	blockedRequest.ModelRunnerStartEnabled = true
	blockedRequest.PromptTurnRunRegistryRetentionExpiryReviewPayloadStorageEnabled = true
	blockedReport, err := NewACPPromptTurnRunRegistryRetentionExpiryReview().Evaluate(blockedRequest)
	if err != nil {
		t.Fatalf("Evaluate prompt turn run registry retention expiry review blocked case: %v", err)
	}
	blockedReasons = strings.Join(blockedReport.BlockedReasons, ",")
	if len(blockedReport.BlockedReasons) != 4 ||
		!strings.Contains(blockedReasons, "prompt_turn_run_registry_retention_expiry_review_retention_policy_not_ready") ||
		!strings.Contains(blockedReasons, "prompt_turn_run_registry_retention_expiry_review_no_store_policy_not_ready") ||
		!strings.Contains(blockedReasons, "prompt_turn_run_registry_retention_expiry_review_model_runner_start_enabled") ||
		!strings.Contains(blockedReasons, "prompt_turn_run_registry_retention_expiry_review_payload_storage_enabled") ||
		blockedReport.PromptTurnRunRegistryRetentionExpiryReviewAllowed ||
		blockedReport.PromptTurnRunRegistryRetentionExpiryReviewCallsAdapter ||
		blockedReport.PromptTurnRunRegistryRetentionExpiryReviewConsumesAdapterResult ||
		blockedReport.PromptTurnRunRegistryRetentionExpiryReviewStartsRunner ||
		blockedReport.PromptTurnRunRegistryRetentionExpiryReviewCallsModelRunner ||
		blockedReport.PromptTurnRunRegistryRetentionExpiryReviewClosesRunRegistry ||
		blockedReport.PromptTurnRunRegistryRetentionExpiryReviewCleansRunRegistry ||
		blockedReport.PromptTurnRunRegistryRetentionExpiryReviewAppliesRetention ||
		blockedReport.PromptTurnRunRegistryRetentionExpiryReviewDeletesExpiredEntries ||
		blockedReport.StoresPromptTurnRunRegistryRetentionExpiryReviewPayload {
		t.Fatalf("unexpected blocked prompt turn run registry retention expiry review report: %#v", blockedReport)
	}

	data, err := json.Marshal(report)
	if err != nil {
		t.Fatalf("marshal prompt turn run registry retention expiry review report: %v", err)
	}
	body := string(data)
	for _, forbidden := range []string{"demo-secret", "sk-testsecret", `"prompt"`, `"message"`, `"rawInput"`, `"rawOutput"`, `"toolOutput"`, `"content"`, `"cost"`} {
		if strings.Contains(body, forbidden) {
			t.Fatalf("prompt turn run registry retention expiry review report leaked forbidden field/value %q: %s", forbidden, body)
		}
	}
	for name, mutate := range map[string]func(*ACPPromptTurnRunRegistryRetentionExpiryReviewRequest){
		"max turn requests": func(request *ACPPromptTurnRunRegistryRetentionExpiryReviewRequest) {
			request.MaxTurnRequests = -1
		},
		"tool call budget": func(request *ACPPromptTurnRunRegistryRetentionExpiryReviewRequest) {
			request.ToolCallBudget = -1
		},
		"event count": func(request *ACPPromptTurnRunRegistryRetentionExpiryReviewRequest) {
			request.EventCount = -1
		},
		"pending update count": func(request *ACPPromptTurnRunRegistryRetentionExpiryReviewRequest) {
			request.PendingUpdateCount = -1
		},
		"pending permission request count": func(request *ACPPromptTurnRunRegistryRetentionExpiryReviewRequest) {
			request.PendingPermissionRequestCount = -1
		},
	} {
		request := ACPPromptTurnRunRegistryRetentionExpiryReviewRequest{}
		mutate(&request)
		if _, err := NewACPPromptTurnRunRegistryRetentionExpiryReview().Evaluate(request); err == nil {
			t.Fatalf("expected negative %s error", name)
		}
	}

	srv := NewServer("test")
	sessionID := createSessionForTest(t, srv)
	if _, err := srv.NewPromptTurnRunRegistryRetentionExpiryReviewReport(newPromptTurnRunRegistryRetentionExpiryReviewRequestForSession("missing-session", "")); err == nil {
		t.Fatal("expected unknown session error")
	}
	if _, err := srv.NewPromptTurnRunRegistryRetentionExpiryReviewReport(newPromptTurnRunRegistryRetentionExpiryReviewRequestForSession(sessionID, "missing-run")); err == nil {
		t.Fatal("expected adapter run mismatch error")
	}
	run, err := srv.beginPromptRun(sessionID, json.RawMessage(`"prompt-1"`))
	if err != nil {
		t.Fatalf("beginPromptRun: %v", err)
	}
	defer func() {
		_, _, _ = srv.finishPromptRun(sessionID, run.ID, StopReasonRefusal, "prompt_run_registry_non_executing_skeleton")
	}()
	report, err = srv.NewPromptTurnRunRegistryRetentionExpiryReviewReport(newPromptTurnRunRegistryRetentionExpiryReviewRequestForSession(sessionID, run.ID))
	if err != nil {
		t.Fatalf("NewPromptTurnRunRegistryRetentionExpiryReviewReport: %v", err)
	}
	if !report.PromptTurnRunRegistryRetentionExpiryReviewSkeleton ||
		report.SessionID != sessionID ||
		report.AdapterRunID != run.ID ||
		report.PromptTurnRunRegistryRetentionExpiryReviewBlockedReasonCount != 7 ||
		report.PromptTurnRunRegistryRetentionExpiryReviewCheckCount != 48 ||
		report.PromptTurnRunRegistryRetentionExpiryReviewCallsAdapter ||
		report.PromptTurnRunRegistryRetentionExpiryReviewConsumesAdapterResult ||
		report.PromptTurnRunRegistryRetentionExpiryReviewStartsRunner ||
		report.PromptTurnRunRegistryRetentionExpiryReviewPassesControl ||
		report.PromptTurnRunRegistryRetentionExpiryReviewFlushesPendingResponse ||
		report.PromptTurnRunRegistryRetentionExpiryReviewClosesRunRegistry ||
		report.PromptTurnRunRegistryRetentionExpiryReviewCleansRunRegistry ||
		report.PromptTurnRunRegistryRetentionExpiryReviewAppliesRetention ||
		report.PromptTurnRunRegistryRetentionExpiryReviewDeletesExpiredEntries ||
		report.EmitsPromptTurnRunRegistryRetentionExpiryReviewContent ||
		report.StoresPromptTurnRunRegistryRetentionExpiryReviewPayload {
		t.Fatalf("unexpected server prompt turn run registry retention expiry review report: %#v", report)
	}
}

func TestACPPromptTurnRunRegistryRetentionPurgeRehearsalReportsBlockedChecks(t *testing.T) {
	report, err := NewACPPromptTurnRunRegistryRetentionPurgeRehearsal().Evaluate(ACPPromptTurnRunRegistryRetentionPurgeRehearsalRequest{
		ACPPromptTurnRunRegistryRetentionExpiryReviewRequest: newPromptTurnRunRegistryRetentionExpiryReviewRequestForSession("session-1", "run-1"),
	})
	if err != nil {
		t.Fatalf("Evaluate prompt turn run registry retention purge rehearsal: %v", err)
	}
	if report.Mode != "non_executing_prompt_turn_run_registry_retention_purge_rehearsal" ||
		report.SessionID != "session-1" ||
		report.AdapterRunID != "run-1" ||
		report.Source != MethodSessionPrompt ||
		report.StopReason != StopReasonRefusal ||
		report.Readiness != "prompt_turn_run_registry_retention_purge_rehearsal_blocked" ||
		!report.Ready ||
		report.SafeSummary != "prompt turn run registry retention purge rehearsal fixture blocked" ||
		len(report.BlockedReasons) != 7 ||
		len(report.PromptTurnRunRegistryRetentionPurgeRehearsalChecks) != 49 ||
		report.RunRegistryRetentionExpiryReviewReadiness != "prompt_turn_run_registry_retention_expiry_review_blocked" ||
		report.RunRegistryRetentionExpiryReviewBlockedReasonCount != 7 ||
		report.RunRegistryRetentionExpiryReviewCheckCount != 48 ||
		report.KillSwitchState != "engaged" ||
		!report.KillSwitchEngaged ||
		!report.RemoteEndpointClosed ||
		report.PromptTurnRunRegistryRetentionPurgeRehearsalMode != "non_executing_prompt_turn_run_registry_retention_purge_rehearsal" ||
		report.PromptTurnRunRegistryRetentionPurgeRehearsalReady ||
		!report.PromptTurnRunRegistryRetentionPurgeRehearsalSkeleton ||
		report.PromptTurnRunRegistryRetentionPurgeRehearsalAllowed ||
		report.PromptTurnRunRegistryRetentionPurgeRehearsalMethodCallable ||
		!report.PromptTurnRunRegistryRetentionPurgeRehearsalEvaluatesExpiryReview ||
		report.PromptTurnRunRegistryRetentionPurgeRehearsalExpiryReviewReady ||
		report.PromptTurnRunRegistryRetentionPurgeRehearsalSwitchEnabled ||
		report.PromptTurnRunRegistryRetentionPurgeRehearsalKillSwitchDisengaged ||
		report.PromptTurnRunRegistryRetentionPurgeRehearsalPolicyReady ||
		report.PromptTurnRunRegistryRetentionPurgeDryRunPlanReady ||
		report.PromptTurnRunRegistryRetentionPurgeBoundaryReady ||
		report.PromptTurnRunRegistryRetentionPurgeAuditReady ||
		report.PromptTurnRunRegistryRetentionPurgeRedactionReady ||
		!report.PromptTurnRunRegistryRetentionPurgeRehearsalRemoteEndpointClosed ||
		!report.PromptTurnRunRegistryRetentionPurgeRehearsalNoStorePolicyReady ||
		report.PromptTurnRunRegistryRetentionPurgeRehearsalBlockedReasonCount != 7 ||
		report.PromptTurnRunRegistryRetentionPurgeRehearsalCheckCount != 49 ||
		report.PromptTurnRunRegistryRetentionPurgeRehearsalSummaryCount != 1 ||
		report.PromptTurnRunRegistryRetentionPurgeRehearsalCallsAdapter ||
		report.PromptTurnRunRegistryRetentionPurgeRehearsalConsumesAdapterResult ||
		report.PromptTurnRunRegistryRetentionPurgeRehearsalStartsRunner ||
		report.PromptTurnRunRegistryRetentionPurgeRehearsalPassesControl ||
		report.PromptTurnRunRegistryRetentionPurgeRehearsalCallsModelRunner ||
		report.PromptTurnRunRegistryRetentionPurgeRehearsalCallsToolRunner ||
		report.PromptTurnRunRegistryRetentionPurgeRehearsalStartsModelRunner ||
		report.PromptTurnRunRegistryRetentionPurgeRehearsalStartsToolRunner ||
		report.PromptTurnRunRegistryRetentionPurgeRehearsalFlushesPendingResponse ||
		report.PromptTurnRunRegistryRetentionPurgeRehearsalCompletesPrompt ||
		report.PromptTurnRunRegistryRetentionPurgeRehearsalDispatchesClientResponse ||
		report.PromptTurnRunRegistryRetentionPurgeRehearsalClosesRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeRehearsalCleansRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeRehearsalAppliesRetention ||
		report.PromptTurnRunRegistryRetentionPurgeRehearsalDeletesExpiredEntries ||
		report.EmitsPromptTurnRunRegistryRetentionPurgeRehearsalContent ||
		report.StoresPromptTurnRunRegistryRetentionPurgeRehearsalPayload ||
		report.CallsAdapter ||
		report.ConsumesAdapterResult ||
		report.CallsModelRunner ||
		report.CallsToolRunner ||
		report.StartsModelRunner ||
		report.StartsToolRunner ||
		report.ModelExecutionStartEnabled ||
		report.ToolExecutionStartEnabled ||
		!report.Redacted {
		t.Fatalf("unexpected prompt turn run registry retention purge rehearsal report: %#v", report)
	}
	for index, expected := range []struct {
		condition     string
		requiredState string
		actualState   string
		ready         bool
		reason        string
	}{
		{"prompt_turn_run_registry_retention_expiry_review", "ready", "not_ready", false, "prompt_turn_run_registry_retention_purge_rehearsal_expiry_review_not_ready"},
		{"prompt_turn_run_registry_retention_purge_rehearsal_switch", "enabled", "disabled", false, "prompt_turn_run_registry_retention_purge_rehearsal_switch_disabled"},
		{"prompt_turn_run_registry_retention_purge_rehearsal", "ready", "not_ready", false, "prompt_turn_run_registry_retention_purge_rehearsal_not_ready"},
	} {
		check := report.PromptTurnRunRegistryRetentionPurgeRehearsalChecks[index]
		if check.Condition != expected.condition ||
			check.RequiredState != expected.requiredState ||
			check.ActualState != expected.actualState ||
			check.Ready != expected.ready ||
			!check.BlocksPromptTurnRunRegistryRetentionPurgeRehearsal ||
			check.BlockedReason != expected.reason {
			t.Fatalf("unexpected prompt turn run registry retention purge rehearsal check %d: %#v", index, check)
		}
	}
	blockedReasons := strings.Join(report.BlockedReasons, ",")
	for _, reason := range []string{
		"prompt_turn_run_registry_retention_purge_rehearsal_expiry_review_not_ready",
		"prompt_turn_run_registry_retention_purge_rehearsal_switch_disabled",
		"prompt_turn_run_registry_retention_purge_rehearsal_not_ready",
		"prompt_turn_run_registry_retention_purge_rehearsal_dry_run_plan_not_ready",
		"prompt_turn_run_registry_retention_purge_rehearsal_boundary_not_ready",
		"prompt_turn_run_registry_retention_purge_rehearsal_audit_not_ready",
		"prompt_turn_run_registry_retention_purge_rehearsal_redaction_not_ready",
	} {
		if !strings.Contains(blockedReasons, reason) {
			t.Fatalf("prompt turn run registry retention purge rehearsal missing blocked reason %q: %#v", reason, report.BlockedReasons)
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
		report.StoresPromptTurnRunRegistryRetentionPolicyPayload ||
		report.StoresPromptTurnRunRegistryRetentionExpiryReviewPayload ||
		report.StoresPromptTurnRunRegistryRetentionPurgeRehearsalPayload ||
		report.StoresToolOutput || report.StoresRawInput || report.StoresRawOutput ||
		report.StoresUsageCost || report.StoresDiffContent || report.StoresFileContent ||
		report.StoresStdoutStderr {
		t.Fatalf("prompt turn run registry retention purge rehearsal report must stay non-executing and non-storing: %#v", report)
	}

	readyRequest := newReadyPromptTurnRunRegistryRetentionPurgeRehearsalRequest()
	readyReport, err := NewACPPromptTurnRunRegistryRetentionPurgeRehearsal().Evaluate(readyRequest)
	if err != nil {
		t.Fatalf("Evaluate prompt turn run registry retention purge rehearsal ready case: %v", err)
	}
	if readyReport.Readiness != "prompt_turn_run_registry_retention_purge_rehearsal_ready" ||
		readyReport.SafeSummary != "prompt turn run registry retention purge rehearsal fixture ready" ||
		len(readyReport.BlockedReasons) != 0 ||
		readyReport.RunRegistryRetentionExpiryReviewReadiness != "prompt_turn_run_registry_retention_expiry_review_ready" ||
		readyReport.RunRegistryRetentionExpiryReviewBlockedReasonCount != 0 ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeRehearsalReady ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeRehearsalAllowed ||
		readyReport.PromptTurnRunRegistryRetentionPurgeRehearsalMethodCallable ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeRehearsalExpiryReviewReady ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeRehearsalSwitchEnabled ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeRehearsalKillSwitchDisengaged ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeRehearsalPolicyReady ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeDryRunPlanReady ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeBoundaryReady ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditReady ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeRedactionReady ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeRehearsalRemoteEndpointClosed ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeRehearsalNoStorePolicyReady ||
		readyReport.PromptTurnRunRegistryRetentionPurgeRehearsalCallsAdapter ||
		readyReport.PromptTurnRunRegistryRetentionPurgeRehearsalConsumesAdapterResult ||
		readyReport.PromptTurnRunRegistryRetentionPurgeRehearsalStartsRunner ||
		readyReport.PromptTurnRunRegistryRetentionPurgeRehearsalPassesControl ||
		readyReport.PromptTurnRunRegistryRetentionPurgeRehearsalFlushesPendingResponse ||
		readyReport.PromptTurnRunRegistryRetentionPurgeRehearsalCompletesPrompt ||
		readyReport.PromptTurnRunRegistryRetentionPurgeRehearsalDispatchesClientResponse ||
		readyReport.PromptTurnRunRegistryRetentionPurgeRehearsalClosesRunRegistry ||
		readyReport.PromptTurnRunRegistryRetentionPurgeRehearsalCleansRunRegistry ||
		readyReport.PromptTurnRunRegistryRetentionPurgeRehearsalAppliesRetention ||
		readyReport.PromptTurnRunRegistryRetentionPurgeRehearsalDeletesExpiredEntries ||
		readyReport.EmitsPromptTurnRunRegistryRetentionPurgeRehearsalContent ||
		readyReport.StoresPromptTurnRunRegistryRetentionPurgeRehearsalPayload {
		t.Fatalf("unexpected ready prompt turn run registry retention purge rehearsal report: %#v", readyReport)
	}
	blockedRequest := readyRequest
	blockedRequest.PromptTurnRunRegistryRetentionExpiryReviewReady = false
	blockedRequest.ModelRunnerStartEnabled = true
	blockedRequest.PromptTurnRunRegistryRetentionPurgeRehearsalPayloadStorageEnabled = true
	blockedReport, err := NewACPPromptTurnRunRegistryRetentionPurgeRehearsal().Evaluate(blockedRequest)
	if err != nil {
		t.Fatalf("Evaluate prompt turn run registry retention purge rehearsal blocked case: %v", err)
	}
	blockedReasons = strings.Join(blockedReport.BlockedReasons, ",")
	if len(blockedReport.BlockedReasons) != 4 ||
		!strings.Contains(blockedReasons, "prompt_turn_run_registry_retention_purge_rehearsal_expiry_review_not_ready") ||
		!strings.Contains(blockedReasons, "prompt_turn_run_registry_retention_purge_rehearsal_no_store_policy_not_ready") ||
		!strings.Contains(blockedReasons, "prompt_turn_run_registry_retention_purge_rehearsal_model_runner_start_enabled") ||
		!strings.Contains(blockedReasons, "prompt_turn_run_registry_retention_purge_rehearsal_payload_storage_enabled") ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeRehearsalAllowed ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeRehearsalCallsAdapter ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeRehearsalConsumesAdapterResult ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeRehearsalStartsRunner ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeRehearsalCallsModelRunner ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeRehearsalClosesRunRegistry ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeRehearsalCleansRunRegistry ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeRehearsalAppliesRetention ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeRehearsalDeletesExpiredEntries ||
		blockedReport.StoresPromptTurnRunRegistryRetentionPurgeRehearsalPayload {
		t.Fatalf("unexpected blocked prompt turn run registry retention purge rehearsal report: %#v", blockedReport)
	}

	data, err := json.Marshal(report)
	if err != nil {
		t.Fatalf("marshal prompt turn run registry retention purge rehearsal report: %v", err)
	}
	body := string(data)
	for _, forbidden := range []string{"demo-secret", "sk-testsecret", `"prompt"`, `"message"`, `"rawInput"`, `"rawOutput"`, `"toolOutput"`, `"content"`, `"cost"`} {
		if strings.Contains(body, forbidden) {
			t.Fatalf("prompt turn run registry retention purge rehearsal report leaked forbidden field/value %q: %s", forbidden, body)
		}
	}
	for name, mutate := range map[string]func(*ACPPromptTurnRunRegistryRetentionPurgeRehearsalRequest){
		"max turn requests": func(request *ACPPromptTurnRunRegistryRetentionPurgeRehearsalRequest) {
			request.MaxTurnRequests = -1
		},
		"tool call budget": func(request *ACPPromptTurnRunRegistryRetentionPurgeRehearsalRequest) {
			request.ToolCallBudget = -1
		},
		"event count": func(request *ACPPromptTurnRunRegistryRetentionPurgeRehearsalRequest) {
			request.EventCount = -1
		},
		"pending update count": func(request *ACPPromptTurnRunRegistryRetentionPurgeRehearsalRequest) {
			request.PendingUpdateCount = -1
		},
		"pending permission request count": func(request *ACPPromptTurnRunRegistryRetentionPurgeRehearsalRequest) {
			request.PendingPermissionRequestCount = -1
		},
	} {
		request := ACPPromptTurnRunRegistryRetentionPurgeRehearsalRequest{}
		mutate(&request)
		if _, err := NewACPPromptTurnRunRegistryRetentionPurgeRehearsal().Evaluate(request); err == nil {
			t.Fatalf("expected negative %s error", name)
		}
	}

	srv := NewServer("test")
	sessionID := createSessionForTest(t, srv)
	if _, err := srv.NewPromptTurnRunRegistryRetentionPurgeRehearsalReport(newPromptTurnRunRegistryRetentionPurgeRehearsalRequestForSession("missing-session", "")); err == nil {
		t.Fatal("expected unknown session error")
	}
	if _, err := srv.NewPromptTurnRunRegistryRetentionPurgeRehearsalReport(newPromptTurnRunRegistryRetentionPurgeRehearsalRequestForSession(sessionID, "missing-run")); err == nil {
		t.Fatal("expected adapter run mismatch error")
	}
	run, err := srv.beginPromptRun(sessionID, json.RawMessage(`"prompt-1"`))
	if err != nil {
		t.Fatalf("beginPromptRun: %v", err)
	}
	defer func() {
		_, _, _ = srv.finishPromptRun(sessionID, run.ID, StopReasonRefusal, "prompt_run_registry_non_executing_skeleton")
	}()
	report, err = srv.NewPromptTurnRunRegistryRetentionPurgeRehearsalReport(newPromptTurnRunRegistryRetentionPurgeRehearsalRequestForSession(sessionID, run.ID))
	if err != nil {
		t.Fatalf("NewPromptTurnRunRegistryRetentionPurgeRehearsalReport: %v", err)
	}
	if !report.PromptTurnRunRegistryRetentionPurgeRehearsalSkeleton ||
		report.SessionID != sessionID ||
		report.AdapterRunID != run.ID ||
		report.PromptTurnRunRegistryRetentionPurgeRehearsalBlockedReasonCount != 7 ||
		report.PromptTurnRunRegistryRetentionPurgeRehearsalCheckCount != 49 ||
		report.PromptTurnRunRegistryRetentionPurgeRehearsalCallsAdapter ||
		report.PromptTurnRunRegistryRetentionPurgeRehearsalConsumesAdapterResult ||
		report.PromptTurnRunRegistryRetentionPurgeRehearsalStartsRunner ||
		report.PromptTurnRunRegistryRetentionPurgeRehearsalPassesControl ||
		report.PromptTurnRunRegistryRetentionPurgeRehearsalFlushesPendingResponse ||
		report.PromptTurnRunRegistryRetentionPurgeRehearsalClosesRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeRehearsalCleansRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeRehearsalAppliesRetention ||
		report.PromptTurnRunRegistryRetentionPurgeRehearsalDeletesExpiredEntries ||
		report.EmitsPromptTurnRunRegistryRetentionPurgeRehearsalContent ||
		report.StoresPromptTurnRunRegistryRetentionPurgeRehearsalPayload {
		t.Fatalf("unexpected server prompt turn run registry retention purge rehearsal report: %#v", report)
	}
}
