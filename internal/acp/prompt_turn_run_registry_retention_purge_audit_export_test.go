package acp

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestACPPromptTurnRunRegistryRetentionPurgeAuditExportReviewReportsBlockedChecks(t *testing.T) {
	request := newPromptTurnRunRegistryRetentionPurgeAuditExportReviewRequestForSession("session-secret", "run-secret")
	request.Source = MethodSessionPrompt
	request.StopReason = StopReasonRefusal
	request.ToolCallBudget = 1
	report, err := NewACPPromptTurnRunRegistryRetentionPurgeAuditExportReview().Evaluate(request)
	if err != nil {
		t.Fatalf("Evaluate prompt turn run registry retention purge audit export review: %v", err)
	}
	if report.Mode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export_review" ||
		report.Readiness != "prompt_turn_run_registry_retention_purge_audit_export_review_blocked" ||
		report.SafeSummary != "prompt turn run registry retention purge audit export review fixture blocked" ||
		len(report.PromptTurnRunRegistryRetentionPurgeAuditExportReviewChecks) != 53 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportReviewMode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export_review" ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportReviewReady ||
		!report.PromptTurnRunRegistryRetentionPurgeAuditExportReviewSkeleton ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportReviewAllowed ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportReviewMethodCallable ||
		!report.PromptTurnRunRegistryRetentionPurgeAuditExportReviewEvaluatesPurgeAuditExport ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportReviewPurgeAuditExportReady ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportReviewSwitchEnabled ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportReviewKillSwitchDisengaged ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportReviewPolicyReady ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportReviewEnvelopeReady ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportReviewBoundaryReady ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportReviewRecordReady ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportReviewRedactionReady ||
		!report.PromptTurnRunRegistryRetentionPurgeAuditExportReviewRemoteEndpointClosed ||
		!report.PromptTurnRunRegistryRetentionPurgeAuditExportReviewNoStorePolicyReady ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportReviewBlockedReasonCount != 7 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportReviewCheckCount != 53 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportReviewSummaryCount != 1 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportReviewCallsAdapter ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportReviewConsumesAdapterResult ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportReviewStartsRunner ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportReviewPassesControl ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportReviewCallsModelRunner ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportReviewCallsToolRunner ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportReviewStartsModelRunner ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportReviewStartsToolRunner ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportReviewFlushesPendingResponse ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportReviewCompletesPrompt ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportReviewDispatchesClientResponse ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportReviewClosesRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportReviewCleansRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportReviewAppliesRetention ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportReviewDeletesExpiredEntries ||
		report.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportReviewContent ||
		report.StoresPromptTurnRunRegistryRetentionPurgeAuditExportReviewPayload ||
		report.SessionID != "session-secret" ||
		report.AdapterRunID != "run-secret" ||
		report.ToolCallBudget != 1 {
		t.Fatalf("unexpected prompt turn run registry retention purge audit export review report: %#v", report)
	}

	expectedReasons := []string{
		"prompt_turn_run_registry_retention_purge_audit_export_review_audit_export_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_review_switch_disabled",
		"prompt_turn_run_registry_retention_purge_audit_export_review_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_review_envelope_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_review_boundary_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_review_record_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_review_redaction_not_ready",
	}
	for _, reason := range expectedReasons {
		if !containsString(report.BlockedReasons, reason) {
			t.Fatalf("prompt turn run registry retention purge audit export review missing blocked reason %q: %#v", reason, report.BlockedReasons)
		}
	}

	readyReport, err := NewACPPromptTurnRunRegistryRetentionPurgeAuditExportReview().Evaluate(newReadyPromptTurnRunRegistryRetentionPurgeAuditExportReviewRequest())
	if err != nil {
		t.Fatalf("Evaluate prompt turn run registry retention purge audit export review ready case: %v", err)
	}
	if readyReport.Readiness != "prompt_turn_run_registry_retention_purge_audit_export_review_ready" ||
		readyReport.SafeSummary != "prompt turn run registry retention purge audit export review fixture ready" ||
		len(readyReport.BlockedReasons) != 0 ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportReviewReady ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportReviewAllowed ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportReviewMethodCallable ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportReviewPurgeAuditExportReady ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportReviewSwitchEnabled ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportReviewKillSwitchDisengaged ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportReviewPolicyReady ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportReviewEnvelopeReady ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportReviewBoundaryReady ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportReviewRecordReady ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportReviewRedactionReady ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportReviewRemoteEndpointClosed ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportReviewNoStorePolicyReady ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportReviewCallsAdapter ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportReviewConsumesAdapterResult ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportReviewStartsRunner ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportReviewClosesRunRegistry ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportReviewCleansRunRegistry ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportReviewAppliesRetention ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportReviewDeletesExpiredEntries ||
		readyReport.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportReviewContent ||
		readyReport.StoresPromptTurnRunRegistryRetentionPurgeAuditExportReviewPayload {
		t.Fatalf("unexpected ready prompt turn run registry retention purge audit export review report: %#v", readyReport)
	}

	blockedRequest := newReadyPromptTurnRunRegistryRetentionPurgeAuditExportReviewRequest()
	blockedRequest.PromptTurnRunRegistryRetentionPurgeAuditExportReviewPayloadStorageEnabled = true
	blockedReport, err := NewACPPromptTurnRunRegistryRetentionPurgeAuditExportReview().Evaluate(blockedRequest)
	if err != nil {
		t.Fatalf("Evaluate prompt turn run registry retention purge audit export review blocked case: %v", err)
	}
	blockedReasons := strings.Join(blockedReport.BlockedReasons, ",")
	if !strings.Contains(blockedReasons, "prompt_turn_run_registry_retention_purge_audit_export_review_no_store_policy_not_ready") ||
		!strings.Contains(blockedReasons, "prompt_turn_run_registry_retention_purge_audit_export_review_payload_storage_enabled") ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportReviewAllowed ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportReviewCallsAdapter ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportReviewConsumesAdapterResult ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportReviewStartsRunner ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportReviewCallsModelRunner ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportReviewClosesRunRegistry ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportReviewCleansRunRegistry ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportReviewAppliesRetention ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportReviewDeletesExpiredEntries ||
		blockedReport.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportReviewContent ||
		blockedReport.StoresPromptTurnRunRegistryRetentionPurgeAuditExportReviewPayload {
		t.Fatalf("unexpected blocked prompt turn run registry retention purge audit export review report: %#v", blockedReport)
	}

	bodyBytes, err := json.Marshal(report)
	if err != nil {
		t.Fatalf("marshal prompt turn run registry retention purge audit export review report: %v", err)
	}
	body := string(bodyBytes)
	for _, forbidden := range []string{"rawInput", "rawOutput", "toolOutput", "sk-testsecret"} {
		if strings.Contains(body, forbidden) {
			t.Fatalf("prompt turn run registry retention purge audit export review report leaked forbidden field/value %q: %s", forbidden, body)
		}
	}

	for name, mutate := range map[string]func(*ACPPromptTurnRunRegistryRetentionPurgeAuditExportReviewRequest){
		"max turn requests": func(request *ACPPromptTurnRunRegistryRetentionPurgeAuditExportReviewRequest) {
			request.MaxTurnRequests = -1
		},
		"tool call budget": func(request *ACPPromptTurnRunRegistryRetentionPurgeAuditExportReviewRequest) {
			request.ToolCallBudget = -1
		},
		"event count": func(request *ACPPromptTurnRunRegistryRetentionPurgeAuditExportReviewRequest) {
			request.EventCount = -1
		},
		"pending update count": func(request *ACPPromptTurnRunRegistryRetentionPurgeAuditExportReviewRequest) {
			request.PendingUpdateCount = -1
		},
		"pending permission request count": func(request *ACPPromptTurnRunRegistryRetentionPurgeAuditExportReviewRequest) {
			request.PendingPermissionRequestCount = -1
		},
	} {
		request := ACPPromptTurnRunRegistryRetentionPurgeAuditExportReviewRequest{}
		mutate(&request)
		if _, err := NewACPPromptTurnRunRegistryRetentionPurgeAuditExportReview().Evaluate(request); err == nil {
			t.Fatalf("expected negative %s error", name)
		}
	}

	srv := NewServer("test")
	sessionID := createSessionForTest(t, srv)
	if _, err := srv.NewPromptTurnRunRegistryRetentionPurgeAuditExportReviewReport(newPromptTurnRunRegistryRetentionPurgeAuditExportReviewRequestForSession("missing-session", "")); err == nil {
		t.Fatal("expected unknown session error")
	}
	if _, err := srv.NewPromptTurnRunRegistryRetentionPurgeAuditExportReviewReport(newPromptTurnRunRegistryRetentionPurgeAuditExportReviewRequestForSession(sessionID, "missing-run")); err == nil {
		t.Fatal("expected adapter run mismatch error")
	}
	run, err := srv.beginPromptRun(sessionID, json.RawMessage(`"prompt-1"`))
	if err != nil {
		t.Fatalf("beginPromptRun: %v", err)
	}
	defer func() {
		_, _, _ = srv.finishPromptRun(sessionID, run.ID, StopReasonRefusal, "prompt_run_registry_non_executing_skeleton")
	}()
	report, err = srv.NewPromptTurnRunRegistryRetentionPurgeAuditExportReviewReport(newPromptTurnRunRegistryRetentionPurgeAuditExportReviewRequestForSession(sessionID, run.ID))
	if err != nil {
		t.Fatalf("NewPromptTurnRunRegistryRetentionPurgeAuditExportReviewReport: %v", err)
	}
	if !report.PromptTurnRunRegistryRetentionPurgeAuditExportReviewSkeleton ||
		report.SessionID != sessionID ||
		report.AdapterRunID != run.ID ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportReviewBlockedReasonCount != 7 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportReviewCheckCount != 53 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportReviewCallsAdapter ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportReviewConsumesAdapterResult ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportReviewStartsRunner ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportReviewPassesControl ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportReviewFlushesPendingResponse ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportReviewClosesRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportReviewCleansRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportReviewAppliesRetention ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportReviewDeletesExpiredEntries ||
		report.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportReviewContent ||
		report.StoresPromptTurnRunRegistryRetentionPurgeAuditExportReviewPayload {
		t.Fatalf("unexpected server prompt turn run registry retention purge audit export review report: %#v", report)
	}
}

func TestACPPromptTurnRunRegistryRetentionPurgeAuditExportPublishReportsBlockedChecks(t *testing.T) {
	request := newPromptTurnRunRegistryRetentionPurgeAuditExportPublishRequestForSession("session-secret", "run-secret")
	request.Source = MethodSessionPrompt
	request.StopReason = StopReasonRefusal
	request.ToolCallBudget = 1
	report, err := NewACPPromptTurnRunRegistryRetentionPurgeAuditExportPublish().Evaluate(request)
	if err != nil {
		t.Fatalf("Evaluate prompt turn run registry retention purge audit export publish: %v", err)
	}
	if report.Mode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export_publish" ||
		report.Readiness != "prompt_turn_run_registry_retention_purge_audit_export_publish_blocked" ||
		report.SafeSummary != "prompt turn run registry retention purge audit export publish fixture blocked" ||
		len(report.PromptTurnRunRegistryRetentionPurgeAuditExportPublishChecks) != 54 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportPublishMode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export_publish" ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportPublishReady ||
		!report.PromptTurnRunRegistryRetentionPurgeAuditExportPublishSkeleton ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportPublishAllowed ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportPublishMethodCallable ||
		!report.PromptTurnRunRegistryRetentionPurgeAuditExportPublishEvaluatesPurgeAuditExportReview ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportPublishPurgeAuditExportReviewReady ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportPublishSwitchEnabled ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportPublishKillSwitchDisengaged ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportPublishPolicyReady ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportPublishEnvelopeReady ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportPublishBoundaryReady ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportPublishRecordReady ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportPublishRedactionReady ||
		!report.PromptTurnRunRegistryRetentionPurgeAuditExportPublishRemoteEndpointClosed ||
		!report.PromptTurnRunRegistryRetentionPurgeAuditExportPublishNoStorePolicyReady ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportPublishBlockedReasonCount != 7 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportPublishCheckCount != 54 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportPublishSummaryCount != 1 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportPublishCallsAdapter ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportPublishConsumesAdapterResult ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportPublishStartsRunner ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportPublishPassesControl ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportPublishCallsModelRunner ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportPublishCallsToolRunner ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportPublishStartsModelRunner ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportPublishStartsToolRunner ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportPublishFlushesPendingResponse ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportPublishCompletesPrompt ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportPublishDispatchesClientResponse ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportPublishClosesRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportPublishCleansRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportPublishAppliesRetention ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportPublishDeletesExpiredEntries ||
		report.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportPublishContent ||
		report.StoresPromptTurnRunRegistryRetentionPurgeAuditExportReviewPayload ||
		report.StoresPromptTurnRunRegistryRetentionPurgeAuditExportPublishPayload ||
		report.SessionID != "session-secret" ||
		report.AdapterRunID != "run-secret" ||
		report.ToolCallBudget != 1 {
		t.Fatalf("unexpected prompt turn run registry retention purge audit export publish report: %#v", report)
	}

	for _, reason := range []string{
		"prompt_turn_run_registry_retention_purge_audit_export_publish_review_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_publish_switch_disabled",
		"prompt_turn_run_registry_retention_purge_audit_export_publish_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_publish_envelope_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_publish_boundary_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_publish_record_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_publish_redaction_not_ready",
	} {
		if !containsString(report.BlockedReasons, reason) {
			t.Fatalf("prompt turn run registry retention purge audit export publish missing blocked reason %q: %#v", reason, report.BlockedReasons)
		}
	}

	readyReport, err := NewACPPromptTurnRunRegistryRetentionPurgeAuditExportPublish().Evaluate(newReadyPromptTurnRunRegistryRetentionPurgeAuditExportPublishRequest())
	if err != nil {
		t.Fatalf("Evaluate prompt turn run registry retention purge audit export publish ready case: %v", err)
	}
	if readyReport.Readiness != "prompt_turn_run_registry_retention_purge_audit_export_publish_ready" ||
		readyReport.SafeSummary != "prompt turn run registry retention purge audit export publish fixture ready" ||
		len(readyReport.BlockedReasons) != 0 ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportPublishReady ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportPublishAllowed ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportPublishMethodCallable ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportPublishPurgeAuditExportReviewReady ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportPublishSwitchEnabled ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportPublishKillSwitchDisengaged ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportPublishPolicyReady ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportPublishEnvelopeReady ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportPublishBoundaryReady ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportPublishRecordReady ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportPublishRedactionReady ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportPublishRemoteEndpointClosed ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportPublishNoStorePolicyReady ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportPublishCallsAdapter ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportPublishConsumesAdapterResult ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportPublishStartsRunner ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportPublishClosesRunRegistry ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportPublishCleansRunRegistry ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportPublishAppliesRetention ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportPublishDeletesExpiredEntries ||
		readyReport.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportPublishContent ||
		readyReport.StoresPromptTurnRunRegistryRetentionPurgeAuditExportPublishPayload {
		t.Fatalf("unexpected ready prompt turn run registry retention purge audit export publish report: %#v", readyReport)
	}

	blockedRequest := newReadyPromptTurnRunRegistryRetentionPurgeAuditExportPublishRequest()
	blockedRequest.PromptTurnRunRegistryRetentionPurgeAuditExportPublishPayloadStorageEnabled = true
	blockedReport, err := NewACPPromptTurnRunRegistryRetentionPurgeAuditExportPublish().Evaluate(blockedRequest)
	if err != nil {
		t.Fatalf("Evaluate prompt turn run registry retention purge audit export publish blocked case: %v", err)
	}
	blockedReasons := strings.Join(blockedReport.BlockedReasons, ",")
	if !strings.Contains(blockedReasons, "prompt_turn_run_registry_retention_purge_audit_export_publish_no_store_policy_not_ready") ||
		!strings.Contains(blockedReasons, "prompt_turn_run_registry_retention_purge_audit_export_publish_payload_storage_enabled") ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportPublishAllowed ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportPublishCallsAdapter ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportPublishConsumesAdapterResult ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportPublishStartsRunner ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportPublishCallsModelRunner ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportPublishClosesRunRegistry ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportPublishCleansRunRegistry ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportPublishAppliesRetention ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportPublishDeletesExpiredEntries ||
		blockedReport.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportPublishContent ||
		blockedReport.StoresPromptTurnRunRegistryRetentionPurgeAuditExportPublishPayload {
		t.Fatalf("unexpected blocked prompt turn run registry retention purge audit export publish report: %#v", blockedReport)
	}

	bodyBytes, err := json.Marshal(report)
	if err != nil {
		t.Fatalf("marshal prompt turn run registry retention purge audit export publish report: %v", err)
	}
	body := string(bodyBytes)
	for _, forbidden := range []string{"rawInput", "rawOutput", "toolOutput", "sk-testsecret"} {
		if strings.Contains(body, forbidden) {
			t.Fatalf("prompt turn run registry retention purge audit export publish report leaked forbidden field/value %q: %s", forbidden, body)
		}
	}

	for name, mutate := range map[string]func(*ACPPromptTurnRunRegistryRetentionPurgeAuditExportPublishRequest){
		"max turn requests": func(request *ACPPromptTurnRunRegistryRetentionPurgeAuditExportPublishRequest) {
			request.MaxTurnRequests = -1
		},
		"tool call budget": func(request *ACPPromptTurnRunRegistryRetentionPurgeAuditExportPublishRequest) {
			request.ToolCallBudget = -1
		},
		"event count": func(request *ACPPromptTurnRunRegistryRetentionPurgeAuditExportPublishRequest) {
			request.EventCount = -1
		},
		"pending update count": func(request *ACPPromptTurnRunRegistryRetentionPurgeAuditExportPublishRequest) {
			request.PendingUpdateCount = -1
		},
		"pending permission request count": func(request *ACPPromptTurnRunRegistryRetentionPurgeAuditExportPublishRequest) {
			request.PendingPermissionRequestCount = -1
		},
	} {
		request := ACPPromptTurnRunRegistryRetentionPurgeAuditExportPublishRequest{}
		mutate(&request)
		if _, err := NewACPPromptTurnRunRegistryRetentionPurgeAuditExportPublish().Evaluate(request); err == nil {
			t.Fatalf("expected negative %s error", name)
		}
	}

	srv := NewServer("test")
	sessionID := createSessionForTest(t, srv)
	if _, err := srv.NewPromptTurnRunRegistryRetentionPurgeAuditExportPublishReport(newPromptTurnRunRegistryRetentionPurgeAuditExportPublishRequestForSession("missing-session", "")); err == nil {
		t.Fatal("expected unknown session error")
	}
	if _, err := srv.NewPromptTurnRunRegistryRetentionPurgeAuditExportPublishReport(newPromptTurnRunRegistryRetentionPurgeAuditExportPublishRequestForSession(sessionID, "missing-run")); err == nil {
		t.Fatal("expected adapter run mismatch error")
	}
	run, err := srv.beginPromptRun(sessionID, json.RawMessage(`"prompt-1"`))
	if err != nil {
		t.Fatalf("beginPromptRun: %v", err)
	}
	defer func() {
		_, _, _ = srv.finishPromptRun(sessionID, run.ID, StopReasonRefusal, "prompt_run_registry_non_executing_skeleton")
	}()
	report, err = srv.NewPromptTurnRunRegistryRetentionPurgeAuditExportPublishReport(newPromptTurnRunRegistryRetentionPurgeAuditExportPublishRequestForSession(sessionID, run.ID))
	if err != nil {
		t.Fatalf("NewPromptTurnRunRegistryRetentionPurgeAuditExportPublishReport: %v", err)
	}
	if !report.PromptTurnRunRegistryRetentionPurgeAuditExportPublishSkeleton ||
		report.SessionID != sessionID ||
		report.AdapterRunID != run.ID ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportPublishBlockedReasonCount != 7 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportPublishCheckCount != 54 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportPublishCallsAdapter ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportPublishConsumesAdapterResult ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportPublishStartsRunner ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportPublishPassesControl ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportPublishFlushesPendingResponse ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportPublishClosesRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportPublishCleansRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportPublishAppliesRetention ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportPublishDeletesExpiredEntries ||
		report.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportPublishContent ||
		report.StoresPromptTurnRunRegistryRetentionPurgeAuditExportPublishPayload {
		t.Fatalf("unexpected server prompt turn run registry retention purge audit export publish report: %#v", report)
	}
}

func TestACPPromptTurnRunRegistryRetentionPurgeAuditExportArchiveReportsBlockedChecks(t *testing.T) {
	request := newPromptTurnRunRegistryRetentionPurgeAuditExportArchiveRequestForSession("session-secret", "run-secret")
	request.Source = MethodSessionPrompt
	request.StopReason = StopReasonRefusal
	request.ToolCallBudget = 1
	report, err := NewACPPromptTurnRunRegistryRetentionPurgeAuditExportArchive().Evaluate(request)
	if err != nil {
		t.Fatalf("Evaluate prompt turn run registry retention purge audit export archive: %v", err)
	}
	if report.Mode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export_archive" ||
		report.Readiness != "prompt_turn_run_registry_retention_purge_audit_export_archive_blocked" ||
		report.SafeSummary != "prompt turn run registry retention purge audit export archive fixture blocked" ||
		len(report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveChecks) != 55 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveMode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export_archive" ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReady ||
		!report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveSkeleton ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveAllowed ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveMethodCallable ||
		!report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveEvaluatesPurgeAuditExportPublish ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePurgeAuditExportPublishReady ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveSwitchEnabled ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveKillSwitchDisengaged ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePolicyReady ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveEnvelopeReady ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveBoundaryReady ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveRecordReady ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveRedactionReady ||
		!report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveRemoteEndpointClosed ||
		!report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveNoStorePolicyReady ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveBlockedReasonCount != 7 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveCheckCount != 55 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveSummaryCount != 1 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveCallsAdapter ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveConsumesAdapterResult ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveStartsRunner ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePassesControl ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveCallsModelRunner ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveCallsToolRunner ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveStartsModelRunner ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveStartsToolRunner ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveFlushesPendingResponse ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveCompletesPrompt ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveDispatchesClientResponse ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveClosesRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveCleansRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveAppliesRetention ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveDeletesExpiredEntries ||
		report.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchiveContent ||
		report.StoresPromptTurnRunRegistryRetentionPurgeAuditExportPublishPayload ||
		report.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePayload ||
		report.SessionID != "session-secret" ||
		report.AdapterRunID != "run-secret" ||
		report.ToolCallBudget != 1 {
		t.Fatalf("unexpected prompt turn run registry retention purge audit export archive report: %#v", report)
	}

	for _, reason := range []string{
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_switch_disabled",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_envelope_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_boundary_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_record_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_redaction_not_ready",
	} {
		if !containsString(report.BlockedReasons, reason) {
			t.Fatalf("prompt turn run registry retention purge audit export archive missing blocked reason %q: %#v", reason, report.BlockedReasons)
		}
	}

	readyReport, err := NewACPPromptTurnRunRegistryRetentionPurgeAuditExportArchive().Evaluate(newReadyPromptTurnRunRegistryRetentionPurgeAuditExportArchiveRequest())
	if err != nil {
		t.Fatalf("Evaluate prompt turn run registry retention purge audit export archive ready case: %v", err)
	}
	if readyReport.Readiness != "prompt_turn_run_registry_retention_purge_audit_export_archive_ready" ||
		readyReport.SafeSummary != "prompt turn run registry retention purge audit export archive fixture ready" ||
		len(readyReport.BlockedReasons) != 0 ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReady ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveAllowed ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveMethodCallable ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePurgeAuditExportPublishReady ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveSwitchEnabled ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveKillSwitchDisengaged ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePolicyReady ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveEnvelopeReady ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveBoundaryReady ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveRecordReady ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveRedactionReady ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveRemoteEndpointClosed ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveNoStorePolicyReady ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveCallsAdapter ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveConsumesAdapterResult ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveStartsRunner ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveClosesRunRegistry ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveCleansRunRegistry ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveAppliesRetention ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveDeletesExpiredEntries ||
		readyReport.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchiveContent ||
		readyReport.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePayload {
		t.Fatalf("unexpected ready prompt turn run registry retention purge audit export archive report: %#v", readyReport)
	}

	blockedRequest := newReadyPromptTurnRunRegistryRetentionPurgeAuditExportArchiveRequest()
	blockedRequest.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePayloadStorageEnabled = true
	blockedReport, err := NewACPPromptTurnRunRegistryRetentionPurgeAuditExportArchive().Evaluate(blockedRequest)
	if err != nil {
		t.Fatalf("Evaluate prompt turn run registry retention purge audit export archive blocked case: %v", err)
	}
	blockedReasons := strings.Join(blockedReport.BlockedReasons, ",")
	if !strings.Contains(blockedReasons, "prompt_turn_run_registry_retention_purge_audit_export_archive_no_store_policy_not_ready") ||
		!strings.Contains(blockedReasons, "prompt_turn_run_registry_retention_purge_audit_export_archive_payload_storage_enabled") ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveAllowed ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveCallsAdapter ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveConsumesAdapterResult ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveStartsRunner ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveCallsModelRunner ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveClosesRunRegistry ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveCleansRunRegistry ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveAppliesRetention ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveDeletesExpiredEntries ||
		blockedReport.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchiveContent ||
		blockedReport.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePayload {
		t.Fatalf("unexpected blocked prompt turn run registry retention purge audit export archive report: %#v", blockedReport)
	}

	bodyBytes, err := json.Marshal(report)
	if err != nil {
		t.Fatalf("marshal prompt turn run registry retention purge audit export archive report: %v", err)
	}
	body := string(bodyBytes)
	for _, forbidden := range []string{"rawInput", "rawOutput", "toolOutput", "sk-testsecret"} {
		if strings.Contains(body, forbidden) {
			t.Fatalf("prompt turn run registry retention purge audit export archive report leaked forbidden field/value %q: %s", forbidden, body)
		}
	}

	for name, mutate := range map[string]func(*ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchiveRequest){
		"max turn requests": func(request *ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchiveRequest) {
			request.MaxTurnRequests = -1
		},
		"tool call budget": func(request *ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchiveRequest) {
			request.ToolCallBudget = -1
		},
		"event count": func(request *ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchiveRequest) {
			request.EventCount = -1
		},
		"pending update count": func(request *ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchiveRequest) {
			request.PendingUpdateCount = -1
		},
		"pending permission request count": func(request *ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchiveRequest) {
			request.PendingPermissionRequestCount = -1
		},
	} {
		request := ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchiveRequest{}
		mutate(&request)
		if _, err := NewACPPromptTurnRunRegistryRetentionPurgeAuditExportArchive().Evaluate(request); err == nil {
			t.Fatalf("expected negative %s error", name)
		}
	}

	srv := NewServer("test")
	sessionID := createSessionForTest(t, srv)
	if _, err := srv.NewPromptTurnRunRegistryRetentionPurgeAuditExportArchiveReport(newPromptTurnRunRegistryRetentionPurgeAuditExportArchiveRequestForSession("missing-session", "")); err == nil {
		t.Fatal("expected unknown session error")
	}
	if _, err := srv.NewPromptTurnRunRegistryRetentionPurgeAuditExportArchiveReport(newPromptTurnRunRegistryRetentionPurgeAuditExportArchiveRequestForSession(sessionID, "missing-run")); err == nil {
		t.Fatal("expected adapter run mismatch error")
	}
	run, err := srv.beginPromptRun(sessionID, json.RawMessage(`"prompt-1"`))
	if err != nil {
		t.Fatalf("beginPromptRun: %v", err)
	}
	defer func() {
		_, _, _ = srv.finishPromptRun(sessionID, run.ID, StopReasonRefusal, "prompt_run_registry_non_executing_skeleton")
	}()
	report, err = srv.NewPromptTurnRunRegistryRetentionPurgeAuditExportArchiveReport(newPromptTurnRunRegistryRetentionPurgeAuditExportArchiveRequestForSession(sessionID, run.ID))
	if err != nil {
		t.Fatalf("NewPromptTurnRunRegistryRetentionPurgeAuditExportArchiveReport: %v", err)
	}
	if !report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveSkeleton ||
		report.SessionID != sessionID ||
		report.AdapterRunID != run.ID ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveBlockedReasonCount != 7 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveCheckCount != 55 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveCallsAdapter ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveConsumesAdapterResult ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveStartsRunner ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePassesControl ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveFlushesPendingResponse ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveClosesRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveCleansRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveAppliesRetention ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveDeletesExpiredEntries ||
		report.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchiveContent ||
		report.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePayload {
		t.Fatalf("unexpected server prompt turn run registry retention purge audit export archive report: %#v", report)
	}
}
