package acp

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestACPPromptTurnRunRegistryRetentionPurgeCommitReportsBlockedChecks(t *testing.T) {
	report, err := NewACPPromptTurnRunRegistryRetentionPurgeCommit().Evaluate(ACPPromptTurnRunRegistryRetentionPurgeCommitRequest{
		ACPPromptTurnRunRegistryRetentionPurgeRehearsalRequest: newPromptTurnRunRegistryRetentionPurgeRehearsalRequestForSession("session-1", "run-1"),
	})
	if err != nil {
		t.Fatalf("Evaluate prompt turn run registry retention purge commit: %v", err)
	}
	if report.Mode != "non_executing_prompt_turn_run_registry_retention_purge_commit" ||
		report.SessionID != "session-1" ||
		report.AdapterRunID != "run-1" ||
		report.Source != MethodSessionPrompt ||
		report.StopReason != StopReasonRefusal ||
		report.Readiness != "prompt_turn_run_registry_retention_purge_commit_blocked" ||
		!report.Ready ||
		report.SafeSummary != "prompt turn run registry retention purge commit fixture blocked" ||
		len(report.BlockedReasons) != 7 ||
		len(report.PromptTurnRunRegistryRetentionPurgeCommitChecks) != 50 ||
		report.RunRegistryRetentionPurgeRehearsalReadiness != "prompt_turn_run_registry_retention_purge_rehearsal_blocked" ||
		report.RunRegistryRetentionPurgeRehearsalBlockedReasonCount != 7 ||
		report.RunRegistryRetentionPurgeRehearsalCheckCount != 49 ||
		report.KillSwitchState != "engaged" ||
		!report.KillSwitchEngaged ||
		!report.RemoteEndpointClosed ||
		report.PromptTurnRunRegistryRetentionPurgeCommitMode != "non_executing_prompt_turn_run_registry_retention_purge_commit" ||
		report.PromptTurnRunRegistryRetentionPurgeCommitReady ||
		!report.PromptTurnRunRegistryRetentionPurgeCommitSkeleton ||
		report.PromptTurnRunRegistryRetentionPurgeCommitAllowed ||
		report.PromptTurnRunRegistryRetentionPurgeCommitMethodCallable ||
		!report.PromptTurnRunRegistryRetentionPurgeCommitEvaluatesPurgeRehearsal ||
		report.PromptTurnRunRegistryRetentionPurgeCommitPurgeRehearsalReady ||
		report.PromptTurnRunRegistryRetentionPurgeCommitSwitchEnabled ||
		report.PromptTurnRunRegistryRetentionPurgeCommitKillSwitchDisengaged ||
		report.PromptTurnRunRegistryRetentionPurgeCommitPolicyReady ||
		report.PromptTurnRunRegistryRetentionPurgeCommitEnvelopeReady ||
		report.PromptTurnRunRegistryRetentionPurgeCommitBoundaryReady ||
		report.PromptTurnRunRegistryRetentionPurgeCommitAuditReady ||
		report.PromptTurnRunRegistryRetentionPurgeCommitRedactionReady ||
		!report.PromptTurnRunRegistryRetentionPurgeCommitRemoteEndpointClosed ||
		!report.PromptTurnRunRegistryRetentionPurgeCommitNoStorePolicyReady ||
		report.PromptTurnRunRegistryRetentionPurgeCommitBlockedReasonCount != 7 ||
		report.PromptTurnRunRegistryRetentionPurgeCommitCheckCount != 50 ||
		report.PromptTurnRunRegistryRetentionPurgeCommitSummaryCount != 1 ||
		report.PromptTurnRunRegistryRetentionPurgeCommitCallsAdapter ||
		report.PromptTurnRunRegistryRetentionPurgeCommitConsumesAdapterResult ||
		report.PromptTurnRunRegistryRetentionPurgeCommitStartsRunner ||
		report.PromptTurnRunRegistryRetentionPurgeCommitPassesControl ||
		report.PromptTurnRunRegistryRetentionPurgeCommitCallsModelRunner ||
		report.PromptTurnRunRegistryRetentionPurgeCommitCallsToolRunner ||
		report.PromptTurnRunRegistryRetentionPurgeCommitStartsModelRunner ||
		report.PromptTurnRunRegistryRetentionPurgeCommitStartsToolRunner ||
		report.PromptTurnRunRegistryRetentionPurgeCommitFlushesPendingResponse ||
		report.PromptTurnRunRegistryRetentionPurgeCommitCompletesPrompt ||
		report.PromptTurnRunRegistryRetentionPurgeCommitDispatchesClientResponse ||
		report.PromptTurnRunRegistryRetentionPurgeCommitClosesRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeCommitCleansRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeCommitAppliesRetention ||
		report.PromptTurnRunRegistryRetentionPurgeCommitDeletesExpiredEntries ||
		report.EmitsPromptTurnRunRegistryRetentionPurgeCommitContent ||
		report.StoresPromptTurnRunRegistryRetentionPurgeCommitPayload ||
		report.CallsAdapter ||
		report.ConsumesAdapterResult ||
		report.CallsModelRunner ||
		report.CallsToolRunner ||
		report.StartsModelRunner ||
		report.StartsToolRunner ||
		report.ModelExecutionStartEnabled ||
		report.ToolExecutionStartEnabled ||
		!report.Redacted {
		t.Fatalf("unexpected prompt turn run registry retention purge commit report: %#v", report)
	}
	for index, expected := range []struct {
		condition     string
		requiredState string
		actualState   string
		ready         bool
		reason        string
	}{
		{"prompt_turn_run_registry_retention_purge_rehearsal", "ready", "not_ready", false, "prompt_turn_run_registry_retention_purge_commit_rehearsal_not_ready"},
		{"prompt_turn_run_registry_retention_purge_commit_switch", "enabled", "disabled", false, "prompt_turn_run_registry_retention_purge_commit_switch_disabled"},
		{"prompt_turn_run_registry_retention_purge_commit", "ready", "not_ready", false, "prompt_turn_run_registry_retention_purge_commit_not_ready"},
	} {
		check := report.PromptTurnRunRegistryRetentionPurgeCommitChecks[index]
		if check.Condition != expected.condition ||
			check.RequiredState != expected.requiredState ||
			check.ActualState != expected.actualState ||
			check.Ready != expected.ready ||
			!check.BlocksPromptTurnRunRegistryRetentionPurgeCommit ||
			check.BlockedReason != expected.reason {
			t.Fatalf("unexpected prompt turn run registry retention purge commit check %d: %#v", index, check)
		}
	}
	blockedReasons := strings.Join(report.BlockedReasons, ",")
	for _, reason := range []string{
		"prompt_turn_run_registry_retention_purge_commit_rehearsal_not_ready",
		"prompt_turn_run_registry_retention_purge_commit_switch_disabled",
		"prompt_turn_run_registry_retention_purge_commit_not_ready",
		"prompt_turn_run_registry_retention_purge_commit_envelope_not_ready",
		"prompt_turn_run_registry_retention_purge_commit_boundary_not_ready",
		"prompt_turn_run_registry_retention_purge_commit_audit_not_ready",
		"prompt_turn_run_registry_retention_purge_commit_redaction_not_ready",
	} {
		if !strings.Contains(blockedReasons, reason) {
			t.Fatalf("prompt turn run registry retention purge commit missing blocked reason %q: %#v", reason, report.BlockedReasons)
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
		report.StoresPromptTurnRunRegistryRetentionPurgeCommitPayload ||
		report.StoresToolOutput || report.StoresRawInput || report.StoresRawOutput ||
		report.StoresUsageCost || report.StoresDiffContent || report.StoresFileContent ||
		report.StoresStdoutStderr {
		t.Fatalf("prompt turn run registry retention purge commit report must stay non-executing and non-storing: %#v", report)
	}

	readyRequest := newReadyPromptTurnRunRegistryRetentionPurgeCommitRequest()
	readyReport, err := NewACPPromptTurnRunRegistryRetentionPurgeCommit().Evaluate(readyRequest)
	if err != nil {
		t.Fatalf("Evaluate prompt turn run registry retention purge commit ready case: %v", err)
	}
	if readyReport.Readiness != "prompt_turn_run_registry_retention_purge_commit_ready" ||
		readyReport.SafeSummary != "prompt turn run registry retention purge commit fixture ready" ||
		len(readyReport.BlockedReasons) != 0 ||
		readyReport.RunRegistryRetentionPurgeRehearsalReadiness != "prompt_turn_run_registry_retention_purge_rehearsal_ready" ||
		readyReport.RunRegistryRetentionPurgeRehearsalBlockedReasonCount != 0 ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeCommitReady ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeCommitAllowed ||
		readyReport.PromptTurnRunRegistryRetentionPurgeCommitMethodCallable ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeCommitPurgeRehearsalReady ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeCommitSwitchEnabled ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeCommitKillSwitchDisengaged ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeCommitPolicyReady ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeCommitEnvelopeReady ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeCommitBoundaryReady ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeCommitAuditReady ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeCommitRedactionReady ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeCommitRemoteEndpointClosed ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeCommitNoStorePolicyReady ||
		readyReport.PromptTurnRunRegistryRetentionPurgeCommitCallsAdapter ||
		readyReport.PromptTurnRunRegistryRetentionPurgeCommitConsumesAdapterResult ||
		readyReport.PromptTurnRunRegistryRetentionPurgeCommitStartsRunner ||
		readyReport.PromptTurnRunRegistryRetentionPurgeCommitPassesControl ||
		readyReport.PromptTurnRunRegistryRetentionPurgeCommitClosesRunRegistry ||
		readyReport.PromptTurnRunRegistryRetentionPurgeCommitCleansRunRegistry ||
		readyReport.PromptTurnRunRegistryRetentionPurgeCommitAppliesRetention ||
		readyReport.PromptTurnRunRegistryRetentionPurgeCommitDeletesExpiredEntries ||
		readyReport.EmitsPromptTurnRunRegistryRetentionPurgeCommitContent ||
		readyReport.StoresPromptTurnRunRegistryRetentionPurgeCommitPayload {
		t.Fatalf("unexpected ready prompt turn run registry retention purge commit report: %#v", readyReport)
	}

	blockedRequest := readyRequest
	blockedRequest.PromptTurnRunRegistryRetentionPurgeRehearsalReady = false
	blockedRequest.ModelRunnerStartEnabled = true
	blockedRequest.PromptTurnRunRegistryRetentionPurgeCommitPayloadStorageEnabled = true
	blockedReport, err := NewACPPromptTurnRunRegistryRetentionPurgeCommit().Evaluate(blockedRequest)
	if err != nil {
		t.Fatalf("Evaluate prompt turn run registry retention purge commit blocked case: %v", err)
	}
	blockedReasons = strings.Join(blockedReport.BlockedReasons, ",")
	if len(blockedReport.BlockedReasons) != 4 ||
		!strings.Contains(blockedReasons, "prompt_turn_run_registry_retention_purge_commit_rehearsal_not_ready") ||
		!strings.Contains(blockedReasons, "prompt_turn_run_registry_retention_purge_commit_no_store_policy_not_ready") ||
		!strings.Contains(blockedReasons, "prompt_turn_run_registry_retention_purge_commit_model_runner_start_enabled") ||
		!strings.Contains(blockedReasons, "prompt_turn_run_registry_retention_purge_commit_payload_storage_enabled") ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeCommitAllowed ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeCommitCallsAdapter ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeCommitConsumesAdapterResult ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeCommitStartsRunner ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeCommitCallsModelRunner ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeCommitClosesRunRegistry ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeCommitCleansRunRegistry ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeCommitAppliesRetention ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeCommitDeletesExpiredEntries ||
		blockedReport.StoresPromptTurnRunRegistryRetentionPurgeCommitPayload {
		t.Fatalf("unexpected blocked prompt turn run registry retention purge commit report: %#v", blockedReport)
	}

	data, err := json.Marshal(report)
	if err != nil {
		t.Fatalf("marshal prompt turn run registry retention purge commit report: %v", err)
	}
	body := string(data)
	for _, forbidden := range []string{"demo-secret", "sk-testsecret", `"prompt"`, `"message"`, `"rawInput"`, `"rawOutput"`, `"toolOutput"`, `"content"`, `"cost"`} {
		if strings.Contains(body, forbidden) {
			t.Fatalf("prompt turn run registry retention purge commit report leaked forbidden field/value %q: %s", forbidden, body)
		}
	}
	for name, mutate := range map[string]func(*ACPPromptTurnRunRegistryRetentionPurgeCommitRequest){
		"max turn requests": func(request *ACPPromptTurnRunRegistryRetentionPurgeCommitRequest) {
			request.MaxTurnRequests = -1
		},
		"tool call budget": func(request *ACPPromptTurnRunRegistryRetentionPurgeCommitRequest) {
			request.ToolCallBudget = -1
		},
		"event count": func(request *ACPPromptTurnRunRegistryRetentionPurgeCommitRequest) {
			request.EventCount = -1
		},
		"pending update count": func(request *ACPPromptTurnRunRegistryRetentionPurgeCommitRequest) {
			request.PendingUpdateCount = -1
		},
		"pending permission request count": func(request *ACPPromptTurnRunRegistryRetentionPurgeCommitRequest) {
			request.PendingPermissionRequestCount = -1
		},
	} {
		request := ACPPromptTurnRunRegistryRetentionPurgeCommitRequest{}
		mutate(&request)
		if _, err := NewACPPromptTurnRunRegistryRetentionPurgeCommit().Evaluate(request); err == nil {
			t.Fatalf("expected negative %s error", name)
		}
	}

	srv := NewServer("test")
	sessionID := createSessionForTest(t, srv)
	if _, err := srv.NewPromptTurnRunRegistryRetentionPurgeCommitReport(newPromptTurnRunRegistryRetentionPurgeCommitRequestForSession("missing-session", "")); err == nil {
		t.Fatal("expected unknown session error")
	}
	if _, err := srv.NewPromptTurnRunRegistryRetentionPurgeCommitReport(newPromptTurnRunRegistryRetentionPurgeCommitRequestForSession(sessionID, "missing-run")); err == nil {
		t.Fatal("expected adapter run mismatch error")
	}
	run, err := srv.beginPromptRun(sessionID, json.RawMessage(`"prompt-1"`))
	if err != nil {
		t.Fatalf("beginPromptRun: %v", err)
	}
	defer func() {
		_, _, _ = srv.finishPromptRun(sessionID, run.ID, StopReasonRefusal, "prompt_run_registry_non_executing_skeleton")
	}()
	report, err = srv.NewPromptTurnRunRegistryRetentionPurgeCommitReport(newPromptTurnRunRegistryRetentionPurgeCommitRequestForSession(sessionID, run.ID))
	if err != nil {
		t.Fatalf("NewPromptTurnRunRegistryRetentionPurgeCommitReport: %v", err)
	}
	if !report.PromptTurnRunRegistryRetentionPurgeCommitSkeleton ||
		report.SessionID != sessionID ||
		report.AdapterRunID != run.ID ||
		report.PromptTurnRunRegistryRetentionPurgeCommitBlockedReasonCount != 7 ||
		report.PromptTurnRunRegistryRetentionPurgeCommitCheckCount != 50 ||
		report.PromptTurnRunRegistryRetentionPurgeCommitCallsAdapter ||
		report.PromptTurnRunRegistryRetentionPurgeCommitConsumesAdapterResult ||
		report.PromptTurnRunRegistryRetentionPurgeCommitStartsRunner ||
		report.PromptTurnRunRegistryRetentionPurgeCommitPassesControl ||
		report.PromptTurnRunRegistryRetentionPurgeCommitFlushesPendingResponse ||
		report.PromptTurnRunRegistryRetentionPurgeCommitClosesRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeCommitCleansRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeCommitAppliesRetention ||
		report.PromptTurnRunRegistryRetentionPurgeCommitDeletesExpiredEntries ||
		report.EmitsPromptTurnRunRegistryRetentionPurgeCommitContent ||
		report.StoresPromptTurnRunRegistryRetentionPurgeCommitPayload {
		t.Fatalf("unexpected server prompt turn run registry retention purge commit report: %#v", report)
	}
}

func TestACPPromptTurnRunRegistryRetentionPurgeAuditTrailReportsBlockedChecks(t *testing.T) {
	report, err := NewACPPromptTurnRunRegistryRetentionPurgeAuditTrail().Evaluate(ACPPromptTurnRunRegistryRetentionPurgeAuditTrailRequest{
		ACPPromptTurnRunRegistryRetentionPurgeCommitRequest: newPromptTurnRunRegistryRetentionPurgeCommitRequestForSession("session-1", "run-1"),
	})
	if err != nil {
		t.Fatalf("Evaluate prompt turn run registry retention purge audit trail: %v", err)
	}
	if report.Mode != "non_executing_prompt_turn_run_registry_retention_purge_audit_trail" ||
		report.SessionID != "session-1" ||
		report.AdapterRunID != "run-1" ||
		report.Source != MethodSessionPrompt ||
		report.StopReason != StopReasonRefusal ||
		report.Readiness != "prompt_turn_run_registry_retention_purge_audit_trail_blocked" ||
		!report.Ready ||
		report.SafeSummary != "prompt turn run registry retention purge audit trail fixture blocked" ||
		len(report.BlockedReasons) != 7 ||
		len(report.PromptTurnRunRegistryRetentionPurgeAuditTrailChecks) != 51 ||
		report.RunRegistryRetentionPurgeCommitReadiness != "prompt_turn_run_registry_retention_purge_commit_blocked" ||
		report.RunRegistryRetentionPurgeCommitBlockedReasonCount != 7 ||
		report.RunRegistryRetentionPurgeCommitCheckCount != 50 ||
		report.KillSwitchState != "engaged" ||
		!report.KillSwitchEngaged ||
		!report.RemoteEndpointClosed ||
		report.PromptTurnRunRegistryRetentionPurgeAuditTrailMode != "non_executing_prompt_turn_run_registry_retention_purge_audit_trail" ||
		report.PromptTurnRunRegistryRetentionPurgeAuditTrailReady ||
		!report.PromptTurnRunRegistryRetentionPurgeAuditTrailSkeleton ||
		report.PromptTurnRunRegistryRetentionPurgeAuditTrailAllowed ||
		report.PromptTurnRunRegistryRetentionPurgeAuditTrailMethodCallable ||
		!report.PromptTurnRunRegistryRetentionPurgeAuditTrailEvaluatesPurgeCommit ||
		report.PromptTurnRunRegistryRetentionPurgeAuditTrailPurgeCommitReady ||
		report.PromptTurnRunRegistryRetentionPurgeAuditTrailSwitchEnabled ||
		report.PromptTurnRunRegistryRetentionPurgeAuditTrailKillSwitchDisengaged ||
		report.PromptTurnRunRegistryRetentionPurgeAuditTrailPolicyReady ||
		report.PromptTurnRunRegistryRetentionPurgeAuditTrailEnvelopeReady ||
		report.PromptTurnRunRegistryRetentionPurgeAuditTrailBoundaryReady ||
		report.PromptTurnRunRegistryRetentionPurgeAuditTrailRecordReady ||
		report.PromptTurnRunRegistryRetentionPurgeAuditTrailRedactionReady ||
		!report.PromptTurnRunRegistryRetentionPurgeAuditTrailRemoteEndpointClosed ||
		!report.PromptTurnRunRegistryRetentionPurgeAuditTrailNoStorePolicyReady ||
		report.PromptTurnRunRegistryRetentionPurgeAuditTrailBlockedReasonCount != 7 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditTrailCheckCount != 51 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditTrailSummaryCount != 1 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditTrailCallsAdapter ||
		report.PromptTurnRunRegistryRetentionPurgeAuditTrailConsumesAdapterResult ||
		report.PromptTurnRunRegistryRetentionPurgeAuditTrailStartsRunner ||
		report.PromptTurnRunRegistryRetentionPurgeAuditTrailPassesControl ||
		report.PromptTurnRunRegistryRetentionPurgeAuditTrailCallsModelRunner ||
		report.PromptTurnRunRegistryRetentionPurgeAuditTrailCallsToolRunner ||
		report.PromptTurnRunRegistryRetentionPurgeAuditTrailStartsModelRunner ||
		report.PromptTurnRunRegistryRetentionPurgeAuditTrailStartsToolRunner ||
		report.PromptTurnRunRegistryRetentionPurgeAuditTrailFlushesPendingResponse ||
		report.PromptTurnRunRegistryRetentionPurgeAuditTrailCompletesPrompt ||
		report.PromptTurnRunRegistryRetentionPurgeAuditTrailDispatchesClientResponse ||
		report.PromptTurnRunRegistryRetentionPurgeAuditTrailClosesRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditTrailCleansRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditTrailAppliesRetention ||
		report.PromptTurnRunRegistryRetentionPurgeAuditTrailDeletesExpiredEntries ||
		report.EmitsPromptTurnRunRegistryRetentionPurgeAuditTrailContent ||
		report.StoresPromptTurnRunRegistryRetentionPurgeAuditTrailPayload ||
		report.CallsAdapter ||
		report.ConsumesAdapterResult ||
		report.CallsModelRunner ||
		report.CallsToolRunner ||
		report.StartsModelRunner ||
		report.StartsToolRunner ||
		report.ModelExecutionStartEnabled ||
		report.ToolExecutionStartEnabled ||
		!report.Redacted {
		t.Fatalf("unexpected prompt turn run registry retention purge audit trail report: %#v", report)
	}
	for index, expected := range []struct {
		condition     string
		requiredState string
		actualState   string
		ready         bool
		reason        string
	}{
		{"prompt_turn_run_registry_retention_purge_commit", "ready", "not_ready", false, "prompt_turn_run_registry_retention_purge_audit_trail_commit_not_ready"},
		{"prompt_turn_run_registry_retention_purge_audit_trail_switch", "enabled", "disabled", false, "prompt_turn_run_registry_retention_purge_audit_trail_switch_disabled"},
		{"prompt_turn_run_registry_retention_purge_audit_trail", "ready", "not_ready", false, "prompt_turn_run_registry_retention_purge_audit_trail_not_ready"},
	} {
		check := report.PromptTurnRunRegistryRetentionPurgeAuditTrailChecks[index]
		if check.Condition != expected.condition ||
			check.RequiredState != expected.requiredState ||
			check.ActualState != expected.actualState ||
			check.Ready != expected.ready ||
			!check.BlocksPromptTurnRunRegistryRetentionPurgeAuditTrail ||
			check.BlockedReason != expected.reason {
			t.Fatalf("unexpected prompt turn run registry retention purge audit trail check %d: %#v", index, check)
		}
	}
	blockedReasons := strings.Join(report.BlockedReasons, ",")
	for _, reason := range []string{
		"prompt_turn_run_registry_retention_purge_audit_trail_commit_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_trail_switch_disabled",
		"prompt_turn_run_registry_retention_purge_audit_trail_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_trail_envelope_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_trail_boundary_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_trail_record_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_trail_redaction_not_ready",
	} {
		if !strings.Contains(blockedReasons, reason) {
			t.Fatalf("prompt turn run registry retention purge audit trail missing blocked reason %q: %#v", reason, report.BlockedReasons)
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
		report.StoresPromptTurnRunRegistryRetentionPurgeCommitPayload ||
		report.StoresPromptTurnRunRegistryRetentionPurgeAuditTrailPayload ||
		report.StoresToolOutput || report.StoresRawInput || report.StoresRawOutput ||
		report.StoresUsageCost || report.StoresDiffContent || report.StoresFileContent ||
		report.StoresStdoutStderr {
		t.Fatalf("prompt turn run registry retention purge audit trail report must stay non-executing and non-storing: %#v", report)
	}

	readyRequest := newReadyPromptTurnRunRegistryRetentionPurgeAuditTrailRequest()
	readyReport, err := NewACPPromptTurnRunRegistryRetentionPurgeAuditTrail().Evaluate(readyRequest)
	if err != nil {
		t.Fatalf("Evaluate prompt turn run registry retention purge audit trail ready case: %v", err)
	}
	if readyReport.Readiness != "prompt_turn_run_registry_retention_purge_audit_trail_ready" ||
		readyReport.SafeSummary != "prompt turn run registry retention purge audit trail fixture ready" ||
		len(readyReport.BlockedReasons) != 0 ||
		readyReport.RunRegistryRetentionPurgeCommitReadiness != "prompt_turn_run_registry_retention_purge_commit_ready" ||
		readyReport.RunRegistryRetentionPurgeCommitBlockedReasonCount != 0 ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditTrailReady ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditTrailAllowed ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditTrailMethodCallable ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditTrailPurgeCommitReady ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditTrailSwitchEnabled ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditTrailKillSwitchDisengaged ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditTrailPolicyReady ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditTrailEnvelopeReady ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditTrailBoundaryReady ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditTrailRecordReady ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditTrailRedactionReady ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditTrailRemoteEndpointClosed ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditTrailNoStorePolicyReady ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditTrailCallsAdapter ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditTrailConsumesAdapterResult ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditTrailStartsRunner ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditTrailPassesControl ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditTrailClosesRunRegistry ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditTrailCleansRunRegistry ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditTrailAppliesRetention ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditTrailDeletesExpiredEntries ||
		readyReport.EmitsPromptTurnRunRegistryRetentionPurgeAuditTrailContent ||
		readyReport.StoresPromptTurnRunRegistryRetentionPurgeAuditTrailPayload ||
		readyReport.StoresPromptTurnRunRegistryRetentionPurgeCommitPayload {
		t.Fatalf("unexpected ready prompt turn run registry retention purge audit trail report: %#v", readyReport)
	}

	blockedRequest := readyRequest
	blockedRequest.PromptTurnRunRegistryRetentionPurgeCommitReady = false
	blockedRequest.ModelRunnerStartEnabled = true
	blockedRequest.PromptTurnRunRegistryRetentionPurgeAuditTrailPayloadStorageEnabled = true
	blockedReport, err := NewACPPromptTurnRunRegistryRetentionPurgeAuditTrail().Evaluate(blockedRequest)
	if err != nil {
		t.Fatalf("Evaluate prompt turn run registry retention purge audit trail blocked case: %v", err)
	}
	blockedReasons = strings.Join(blockedReport.BlockedReasons, ",")
	if len(blockedReport.BlockedReasons) != 4 ||
		!strings.Contains(blockedReasons, "prompt_turn_run_registry_retention_purge_audit_trail_commit_not_ready") ||
		!strings.Contains(blockedReasons, "prompt_turn_run_registry_retention_purge_audit_trail_no_store_policy_not_ready") ||
		!strings.Contains(blockedReasons, "prompt_turn_run_registry_retention_purge_audit_trail_model_runner_start_enabled") ||
		!strings.Contains(blockedReasons, "prompt_turn_run_registry_retention_purge_audit_trail_payload_storage_enabled") ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditTrailAllowed ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditTrailCallsAdapter ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditTrailConsumesAdapterResult ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditTrailStartsRunner ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditTrailCallsModelRunner ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditTrailClosesRunRegistry ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditTrailCleansRunRegistry ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditTrailAppliesRetention ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditTrailDeletesExpiredEntries ||
		blockedReport.StoresPromptTurnRunRegistryRetentionPurgeCommitPayload ||
		blockedReport.StoresPromptTurnRunRegistryRetentionPurgeAuditTrailPayload {
		t.Fatalf("unexpected blocked prompt turn run registry retention purge audit trail report: %#v", blockedReport)
	}

	data, err := json.Marshal(report)
	if err != nil {
		t.Fatalf("marshal prompt turn run registry retention purge audit trail report: %v", err)
	}
	body := string(data)
	for _, forbidden := range []string{"demo-secret", "sk-testsecret", `"prompt"`, `"message"`, `"rawInput"`, `"rawOutput"`, `"toolOutput"`, `"content"`, `"cost"`} {
		if strings.Contains(body, forbidden) {
			t.Fatalf("prompt turn run registry retention purge audit trail report leaked forbidden field/value %q: %s", forbidden, body)
		}
	}
	for name, mutate := range map[string]func(*ACPPromptTurnRunRegistryRetentionPurgeAuditTrailRequest){
		"max turn requests": func(request *ACPPromptTurnRunRegistryRetentionPurgeAuditTrailRequest) {
			request.MaxTurnRequests = -1
		},
		"tool call budget": func(request *ACPPromptTurnRunRegistryRetentionPurgeAuditTrailRequest) {
			request.ToolCallBudget = -1
		},
		"event count": func(request *ACPPromptTurnRunRegistryRetentionPurgeAuditTrailRequest) {
			request.EventCount = -1
		},
		"pending update count": func(request *ACPPromptTurnRunRegistryRetentionPurgeAuditTrailRequest) {
			request.PendingUpdateCount = -1
		},
		"pending permission request count": func(request *ACPPromptTurnRunRegistryRetentionPurgeAuditTrailRequest) {
			request.PendingPermissionRequestCount = -1
		},
	} {
		request := ACPPromptTurnRunRegistryRetentionPurgeAuditTrailRequest{}
		mutate(&request)
		if _, err := NewACPPromptTurnRunRegistryRetentionPurgeAuditTrail().Evaluate(request); err == nil {
			t.Fatalf("expected negative %s error", name)
		}
	}

	srv := NewServer("test")
	sessionID := createSessionForTest(t, srv)
	if _, err := srv.NewPromptTurnRunRegistryRetentionPurgeAuditTrailReport(newPromptTurnRunRegistryRetentionPurgeAuditTrailRequestForSession("missing-session", "")); err == nil {
		t.Fatal("expected unknown session error")
	}
	if _, err := srv.NewPromptTurnRunRegistryRetentionPurgeAuditTrailReport(newPromptTurnRunRegistryRetentionPurgeAuditTrailRequestForSession(sessionID, "missing-run")); err == nil {
		t.Fatal("expected adapter run mismatch error")
	}
	run, err := srv.beginPromptRun(sessionID, json.RawMessage(`"prompt-1"`))
	if err != nil {
		t.Fatalf("beginPromptRun: %v", err)
	}
	defer func() {
		_, _, _ = srv.finishPromptRun(sessionID, run.ID, StopReasonRefusal, "prompt_run_registry_non_executing_skeleton")
	}()
	report, err = srv.NewPromptTurnRunRegistryRetentionPurgeAuditTrailReport(newPromptTurnRunRegistryRetentionPurgeAuditTrailRequestForSession(sessionID, run.ID))
	if err != nil {
		t.Fatalf("NewPromptTurnRunRegistryRetentionPurgeAuditTrailReport: %v", err)
	}
	if !report.PromptTurnRunRegistryRetentionPurgeAuditTrailSkeleton ||
		report.SessionID != sessionID ||
		report.AdapterRunID != run.ID ||
		report.PromptTurnRunRegistryRetentionPurgeAuditTrailBlockedReasonCount != 7 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditTrailCheckCount != 51 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditTrailCallsAdapter ||
		report.PromptTurnRunRegistryRetentionPurgeAuditTrailConsumesAdapterResult ||
		report.PromptTurnRunRegistryRetentionPurgeAuditTrailStartsRunner ||
		report.PromptTurnRunRegistryRetentionPurgeAuditTrailPassesControl ||
		report.PromptTurnRunRegistryRetentionPurgeAuditTrailFlushesPendingResponse ||
		report.PromptTurnRunRegistryRetentionPurgeAuditTrailClosesRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditTrailCleansRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditTrailAppliesRetention ||
		report.PromptTurnRunRegistryRetentionPurgeAuditTrailDeletesExpiredEntries ||
		report.EmitsPromptTurnRunRegistryRetentionPurgeAuditTrailContent ||
		report.StoresPromptTurnRunRegistryRetentionPurgeCommitPayload ||
		report.StoresPromptTurnRunRegistryRetentionPurgeAuditTrailPayload {
		t.Fatalf("unexpected server prompt turn run registry retention purge audit trail report: %#v", report)
	}
}

func TestACPPromptTurnRunRegistryRetentionPurgeAuditExportReportsBlockedChecks(t *testing.T) {
	report, err := NewACPPromptTurnRunRegistryRetentionPurgeAuditExport().Evaluate(ACPPromptTurnRunRegistryRetentionPurgeAuditExportRequest{
		ACPPromptTurnRunRegistryRetentionPurgeAuditTrailRequest: newPromptTurnRunRegistryRetentionPurgeAuditTrailRequestForSession("session-1", "run-1"),
	})
	if err != nil {
		t.Fatalf("Evaluate prompt turn run registry retention purge audit export: %v", err)
	}
	if report.Mode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export" ||
		report.SessionID != "session-1" ||
		report.AdapterRunID != "run-1" ||
		report.Source != MethodSessionPrompt ||
		report.StopReason != StopReasonRefusal ||
		report.Readiness != "prompt_turn_run_registry_retention_purge_audit_export_blocked" ||
		!report.Ready ||
		report.SafeSummary != "prompt turn run registry retention purge audit export fixture blocked" ||
		len(report.BlockedReasons) != 7 ||
		len(report.PromptTurnRunRegistryRetentionPurgeAuditExportChecks) != 52 ||
		report.RunRegistryRetentionPurgeAuditTrailReadiness != "prompt_turn_run_registry_retention_purge_audit_trail_blocked" ||
		report.RunRegistryRetentionPurgeAuditTrailBlockedReasonCount != 7 ||
		report.RunRegistryRetentionPurgeAuditTrailCheckCount != 51 ||
		report.KillSwitchState != "engaged" ||
		!report.KillSwitchEngaged ||
		!report.RemoteEndpointClosed ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportMode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export" ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportReady ||
		!report.PromptTurnRunRegistryRetentionPurgeAuditExportSkeleton ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportAllowed ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportMethodCallable ||
		!report.PromptTurnRunRegistryRetentionPurgeAuditExportEvaluatesPurgeAuditTrail ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportPurgeAuditTrailReady ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportSwitchEnabled ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportKillSwitchDisengaged ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportPolicyReady ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportEnvelopeReady ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportBoundaryReady ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportRecordReady ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportRedactionReady ||
		!report.PromptTurnRunRegistryRetentionPurgeAuditExportRemoteEndpointClosed ||
		!report.PromptTurnRunRegistryRetentionPurgeAuditExportNoStorePolicyReady ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportBlockedReasonCount != 7 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportCheckCount != 52 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportSummaryCount != 1 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportCallsAdapter ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportConsumesAdapterResult ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportStartsRunner ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportPassesControl ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportCallsModelRunner ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportCallsToolRunner ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportStartsModelRunner ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportStartsToolRunner ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportFlushesPendingResponse ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportCompletesPrompt ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportDispatchesClientResponse ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportClosesRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportCleansRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportAppliesRetention ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportDeletesExpiredEntries ||
		report.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportContent ||
		report.StoresPromptTurnRunRegistryRetentionPurgeAuditExportPayload ||
		report.CallsAdapter ||
		report.ConsumesAdapterResult ||
		report.CallsModelRunner ||
		report.CallsToolRunner ||
		report.StartsModelRunner ||
		report.StartsToolRunner ||
		report.ModelExecutionStartEnabled ||
		report.ToolExecutionStartEnabled ||
		!report.Redacted {
		t.Fatalf("unexpected prompt turn run registry retention purge audit export report: %#v", report)
	}
	for index, expected := range []struct {
		condition     string
		requiredState string
		actualState   string
		ready         bool
		reason        string
	}{
		{"prompt_turn_run_registry_retention_purge_audit_trail", "ready", "not_ready", false, "prompt_turn_run_registry_retention_purge_audit_export_audit_trail_not_ready"},
		{"prompt_turn_run_registry_retention_purge_audit_export_switch", "enabled", "disabled", false, "prompt_turn_run_registry_retention_purge_audit_export_switch_disabled"},
		{"prompt_turn_run_registry_retention_purge_audit_export", "ready", "not_ready", false, "prompt_turn_run_registry_retention_purge_audit_export_not_ready"},
	} {
		check := report.PromptTurnRunRegistryRetentionPurgeAuditExportChecks[index]
		if check.Condition != expected.condition ||
			check.RequiredState != expected.requiredState ||
			check.ActualState != expected.actualState ||
			check.Ready != expected.ready ||
			!check.BlocksPromptTurnRunRegistryRetentionPurgeAuditExport ||
			check.BlockedReason != expected.reason {
			t.Fatalf("unexpected prompt turn run registry retention purge audit export check %d: %#v", index, check)
		}
	}
	blockedReasons := strings.Join(report.BlockedReasons, ",")
	for _, reason := range []string{
		"prompt_turn_run_registry_retention_purge_audit_export_audit_trail_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_switch_disabled",
		"prompt_turn_run_registry_retention_purge_audit_export_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_envelope_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_boundary_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_record_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_redaction_not_ready",
	} {
		if !strings.Contains(blockedReasons, reason) {
			t.Fatalf("prompt turn run registry retention purge audit export missing blocked reason %q: %#v", reason, report.BlockedReasons)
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
		report.StoresPromptTurnRunRegistryRetentionPurgeCommitPayload ||
		report.StoresPromptTurnRunRegistryRetentionPurgeAuditTrailPayload ||
		report.StoresPromptTurnRunRegistryRetentionPurgeAuditExportPayload ||
		report.StoresToolOutput || report.StoresRawInput || report.StoresRawOutput ||
		report.StoresUsageCost || report.StoresDiffContent || report.StoresFileContent ||
		report.StoresStdoutStderr {
		t.Fatalf("prompt turn run registry retention purge audit export report must stay non-executing and non-storing: %#v", report)
	}

	readyRequest := newReadyPromptTurnRunRegistryRetentionPurgeAuditExportRequest()
	readyReport, err := NewACPPromptTurnRunRegistryRetentionPurgeAuditExport().Evaluate(readyRequest)
	if err != nil {
		t.Fatalf("Evaluate prompt turn run registry retention purge audit export ready case: %v", err)
	}
	if readyReport.Readiness != "prompt_turn_run_registry_retention_purge_audit_export_ready" ||
		readyReport.SafeSummary != "prompt turn run registry retention purge audit export fixture ready" ||
		len(readyReport.BlockedReasons) != 0 ||
		readyReport.RunRegistryRetentionPurgeAuditTrailReadiness != "prompt_turn_run_registry_retention_purge_audit_trail_ready" ||
		readyReport.RunRegistryRetentionPurgeAuditTrailBlockedReasonCount != 0 ||
		readyReport.RunRegistryRetentionPurgeAuditTrailCheckCount != 51 ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportReady ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportAllowed ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportMethodCallable ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportPurgeAuditTrailReady ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportSwitchEnabled ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportKillSwitchDisengaged ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportPolicyReady ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportEnvelopeReady ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportBoundaryReady ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportRecordReady ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportRedactionReady ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportRemoteEndpointClosed ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportNoStorePolicyReady ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportCallsAdapter ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportConsumesAdapterResult ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportStartsRunner ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportPassesControl ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportClosesRunRegistry ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportCleansRunRegistry ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportAppliesRetention ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportDeletesExpiredEntries ||
		readyReport.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportContent ||
		readyReport.StoresPromptTurnRunRegistryRetentionPurgeAuditTrailPayload ||
		readyReport.StoresPromptTurnRunRegistryRetentionPurgeAuditExportPayload {
		t.Fatalf("unexpected ready prompt turn run registry retention purge audit export report: %#v", readyReport)
	}

	blockedRequest := readyRequest
	blockedRequest.PromptTurnRunRegistryRetentionPurgeAuditTrailReady = false
	blockedRequest.ModelRunnerStartEnabled = true
	blockedRequest.PromptTurnRunRegistryRetentionPurgeAuditExportPayloadStorageEnabled = true
	blockedReport, err := NewACPPromptTurnRunRegistryRetentionPurgeAuditExport().Evaluate(blockedRequest)
	if err != nil {
		t.Fatalf("Evaluate prompt turn run registry retention purge audit export blocked case: %v", err)
	}
	blockedReasons = strings.Join(blockedReport.BlockedReasons, ",")
	if len(blockedReport.BlockedReasons) != 4 ||
		!strings.Contains(blockedReasons, "prompt_turn_run_registry_retention_purge_audit_export_audit_trail_not_ready") ||
		!strings.Contains(blockedReasons, "prompt_turn_run_registry_retention_purge_audit_export_no_store_policy_not_ready") ||
		!strings.Contains(blockedReasons, "prompt_turn_run_registry_retention_purge_audit_export_model_runner_start_enabled") ||
		!strings.Contains(blockedReasons, "prompt_turn_run_registry_retention_purge_audit_export_payload_storage_enabled") ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportAllowed ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportCallsAdapter ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportConsumesAdapterResult ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportStartsRunner ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportCallsModelRunner ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportClosesRunRegistry ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportCleansRunRegistry ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportAppliesRetention ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportDeletesExpiredEntries ||
		blockedReport.StoresPromptTurnRunRegistryRetentionPurgeAuditTrailPayload ||
		blockedReport.StoresPromptTurnRunRegistryRetentionPurgeAuditExportPayload {
		t.Fatalf("unexpected blocked prompt turn run registry retention purge audit export report: %#v", blockedReport)
	}

	data, err := json.Marshal(report)
	if err != nil {
		t.Fatalf("marshal prompt turn run registry retention purge audit export report: %v", err)
	}
	body := string(data)
	for _, forbidden := range []string{"demo-secret", "sk-testsecret", `"prompt"`, `"message"`, `"rawInput"`, `"rawOutput"`, `"toolOutput"`, `"content"`, `"cost"`} {
		if strings.Contains(body, forbidden) {
			t.Fatalf("prompt turn run registry retention purge audit export report leaked forbidden field/value %q: %s", forbidden, body)
		}
	}
	for name, mutate := range map[string]func(*ACPPromptTurnRunRegistryRetentionPurgeAuditExportRequest){
		"max turn requests": func(request *ACPPromptTurnRunRegistryRetentionPurgeAuditExportRequest) {
			request.MaxTurnRequests = -1
		},
		"tool call budget": func(request *ACPPromptTurnRunRegistryRetentionPurgeAuditExportRequest) {
			request.ToolCallBudget = -1
		},
		"event count": func(request *ACPPromptTurnRunRegistryRetentionPurgeAuditExportRequest) {
			request.EventCount = -1
		},
		"pending update count": func(request *ACPPromptTurnRunRegistryRetentionPurgeAuditExportRequest) {
			request.PendingUpdateCount = -1
		},
		"pending permission request count": func(request *ACPPromptTurnRunRegistryRetentionPurgeAuditExportRequest) {
			request.PendingPermissionRequestCount = -1
		},
	} {
		request := ACPPromptTurnRunRegistryRetentionPurgeAuditExportRequest{}
		mutate(&request)
		if _, err := NewACPPromptTurnRunRegistryRetentionPurgeAuditExport().Evaluate(request); err == nil {
			t.Fatalf("expected negative %s error", name)
		}
	}

	srv := NewServer("test")
	sessionID := createSessionForTest(t, srv)
	if _, err := srv.NewPromptTurnRunRegistryRetentionPurgeAuditExportReport(newPromptTurnRunRegistryRetentionPurgeAuditExportRequestForSession("missing-session", "")); err == nil {
		t.Fatal("expected unknown session error")
	}
	if _, err := srv.NewPromptTurnRunRegistryRetentionPurgeAuditExportReport(newPromptTurnRunRegistryRetentionPurgeAuditExportRequestForSession(sessionID, "missing-run")); err == nil {
		t.Fatal("expected adapter run mismatch error")
	}
	run, err := srv.beginPromptRun(sessionID, json.RawMessage(`"prompt-1"`))
	if err != nil {
		t.Fatalf("beginPromptRun: %v", err)
	}
	defer func() {
		_, _, _ = srv.finishPromptRun(sessionID, run.ID, StopReasonRefusal, "prompt_run_registry_non_executing_skeleton")
	}()
	report, err = srv.NewPromptTurnRunRegistryRetentionPurgeAuditExportReport(newPromptTurnRunRegistryRetentionPurgeAuditExportRequestForSession(sessionID, run.ID))
	if err != nil {
		t.Fatalf("NewPromptTurnRunRegistryRetentionPurgeAuditExportReport: %v", err)
	}
	if !report.PromptTurnRunRegistryRetentionPurgeAuditExportSkeleton ||
		report.SessionID != sessionID ||
		report.AdapterRunID != run.ID ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportBlockedReasonCount != 7 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportCheckCount != 52 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportCallsAdapter ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportConsumesAdapterResult ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportStartsRunner ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportPassesControl ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportFlushesPendingResponse ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportClosesRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportCleansRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportAppliesRetention ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportDeletesExpiredEntries ||
		report.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportContent ||
		report.StoresPromptTurnRunRegistryRetentionPurgeAuditTrailPayload ||
		report.StoresPromptTurnRunRegistryRetentionPurgeAuditExportPayload {
		t.Fatalf("unexpected server prompt turn run registry retention purge audit export report: %#v", report)
	}
}
