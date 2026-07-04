package acp

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestACPPromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewReportsBlockedChecks(t *testing.T) {
	request := newPromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewRequestForSession("session-secret", "run-secret")
	request.Source = MethodSessionPrompt
	request.StopReason = StopReasonRefusal
	request.ToolCallBudget = 1
	report, err := NewACPPromptTurnRunRegistryRetentionPurgeAuditExportArchiveReview().Evaluate(request)
	if err != nil {
		t.Fatalf("Evaluate prompt turn run registry retention purge audit export archive review: %v", err)
	}
	if report.Mode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export_archive_review" ||
		report.Readiness != "prompt_turn_run_registry_retention_purge_audit_export_archive_review_blocked" ||
		report.SafeSummary != "prompt turn run registry retention purge audit export archive review fixture blocked" ||
		len(report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewChecks) != 56 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewMode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export_archive_review" ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewReady ||
		!report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewSkeleton ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewAllowed ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewMethodCallable ||
		!report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewEvaluatesPurgeAuditExportArchive ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewPurgeAuditExportArchiveReady ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewSwitchEnabled ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewKillSwitchDisengaged ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewPolicyReady ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewEnvelopeReady ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewBoundaryReady ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewRecordReady ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewRedactionReady ||
		!report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewRemoteEndpointClosed ||
		!report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewNoStorePolicyReady ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewBlockedReasonCount != 7 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewCheckCount != 56 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewSummaryCount != 1 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewCallsAdapter ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewConsumesAdapterResult ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewStartsRunner ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewPassesControl ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewCallsModelRunner ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewCallsToolRunner ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewStartsModelRunner ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewStartsToolRunner ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewFlushesPendingResponse ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewCompletesPrompt ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewDispatchesClientResponse ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewClosesRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewCleansRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewAppliesRetention ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewDeletesExpiredEntries ||
		report.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewContent ||
		report.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePayload ||
		report.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewPayload ||
		report.SessionID != "session-secret" ||
		report.AdapterRunID != "run-secret" ||
		report.ToolCallBudget != 1 {
		t.Fatalf("unexpected prompt turn run registry retention purge audit export archive review report: %#v", report)
	}

	for _, reason := range []string{
		"prompt_turn_run_registry_retention_purge_audit_export_archive_review_archive_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_review_switch_disabled",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_review_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_review_envelope_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_review_boundary_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_review_record_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_review_redaction_not_ready",
	} {
		if !containsString(report.BlockedReasons, reason) {
			t.Fatalf("prompt turn run registry retention purge audit export archive review missing blocked reason %q: %#v", reason, report.BlockedReasons)
		}
	}

	readyReport, err := NewACPPromptTurnRunRegistryRetentionPurgeAuditExportArchiveReview().Evaluate(newReadyPromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewRequest())
	if err != nil {
		t.Fatalf("Evaluate prompt turn run registry retention purge audit export archive review ready case: %v", err)
	}
	if readyReport.Readiness != "prompt_turn_run_registry_retention_purge_audit_export_archive_review_ready" ||
		readyReport.SafeSummary != "prompt turn run registry retention purge audit export archive review fixture ready" ||
		len(readyReport.BlockedReasons) != 0 ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewReady ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewAllowed ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewMethodCallable ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewPurgeAuditExportArchiveReady ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewSwitchEnabled ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewKillSwitchDisengaged ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewPolicyReady ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewEnvelopeReady ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewBoundaryReady ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewRecordReady ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewRedactionReady ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewRemoteEndpointClosed ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewNoStorePolicyReady ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewCallsAdapter ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewConsumesAdapterResult ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewStartsRunner ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewClosesRunRegistry ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewCleansRunRegistry ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewAppliesRetention ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewDeletesExpiredEntries ||
		readyReport.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewContent ||
		readyReport.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewPayload {
		t.Fatalf("unexpected ready prompt turn run registry retention purge audit export archive review report: %#v", readyReport)
	}

	blockedRequest := newReadyPromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewRequest()
	blockedRequest.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewPayloadStorageEnabled = true
	blockedReport, err := NewACPPromptTurnRunRegistryRetentionPurgeAuditExportArchiveReview().Evaluate(blockedRequest)
	if err != nil {
		t.Fatalf("Evaluate prompt turn run registry retention purge audit export archive review blocked case: %v", err)
	}
	blockedReasons := strings.Join(blockedReport.BlockedReasons, ",")
	if !strings.Contains(blockedReasons, "prompt_turn_run_registry_retention_purge_audit_export_archive_review_no_store_policy_not_ready") ||
		!strings.Contains(blockedReasons, "prompt_turn_run_registry_retention_purge_audit_export_archive_review_payload_storage_enabled") ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewAllowed ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewCallsAdapter ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewConsumesAdapterResult ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewStartsRunner ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewCallsModelRunner ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewClosesRunRegistry ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewCleansRunRegistry ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewAppliesRetention ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewDeletesExpiredEntries ||
		blockedReport.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewContent ||
		blockedReport.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewPayload {
		t.Fatalf("unexpected blocked prompt turn run registry retention purge audit export archive review report: %#v", blockedReport)
	}

	bodyBytes, err := json.Marshal(report)
	if err != nil {
		t.Fatalf("marshal prompt turn run registry retention purge audit export archive review report: %v", err)
	}
	body := string(bodyBytes)
	for _, forbidden := range []string{"rawInput", "rawOutput", "toolOutput", "sk-testsecret"} {
		if strings.Contains(body, forbidden) {
			t.Fatalf("prompt turn run registry retention purge audit export archive review report leaked forbidden field/value %q: %s", forbidden, body)
		}
	}

	for name, mutate := range map[string]func(*ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewRequest){
		"max turn requests": func(request *ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewRequest) {
			request.MaxTurnRequests = -1
		},
		"tool call budget": func(request *ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewRequest) {
			request.ToolCallBudget = -1
		},
		"event count": func(request *ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewRequest) {
			request.EventCount = -1
		},
		"pending update count": func(request *ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewRequest) {
			request.PendingUpdateCount = -1
		},
		"pending permission request count": func(request *ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewRequest) {
			request.PendingPermissionRequestCount = -1
		},
	} {
		request := ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewRequest{}
		mutate(&request)
		if _, err := NewACPPromptTurnRunRegistryRetentionPurgeAuditExportArchiveReview().Evaluate(request); err == nil {
			t.Fatalf("expected negative %s error", name)
		}
	}

	srv := NewServer("test")
	sessionID := createSessionForTest(t, srv)
	if _, err := srv.NewPromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewReport(newPromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewRequestForSession("missing-session", "")); err == nil {
		t.Fatal("expected unknown session error")
	}
	if _, err := srv.NewPromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewReport(newPromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewRequestForSession(sessionID, "missing-run")); err == nil {
		t.Fatal("expected adapter run mismatch error")
	}
	run, err := srv.beginPromptRun(sessionID, json.RawMessage(`"prompt-1"`))
	if err != nil {
		t.Fatalf("beginPromptRun: %v", err)
	}
	defer func() {
		_, _, _ = srv.finishPromptRun(sessionID, run.ID, StopReasonRefusal, "prompt_run_registry_non_executing_skeleton")
	}()
	report, err = srv.NewPromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewReport(newPromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewRequestForSession(sessionID, run.ID))
	if err != nil {
		t.Fatalf("NewPromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewReport: %v", err)
	}
	if !report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewSkeleton ||
		report.SessionID != sessionID ||
		report.AdapterRunID != run.ID ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewBlockedReasonCount != 7 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewCheckCount != 56 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewCallsAdapter ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewConsumesAdapterResult ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewStartsRunner ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewPassesControl ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewFlushesPendingResponse ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewClosesRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewCleansRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewAppliesRetention ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewDeletesExpiredEntries ||
		report.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewContent ||
		report.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewPayload {
		t.Fatalf("unexpected server prompt turn run registry retention purge audit export archive review report: %#v", report)
	}
}

func TestACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReportsBlockedChecks(t *testing.T) {
	request := newPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishRequestForSession("session-secret", "run-secret")
	request.Source = MethodSessionPrompt
	request.StopReason = StopReasonRefusal
	request.ToolCallBudget = 1
	report, err := NewACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublish().Evaluate(request)
	if err != nil {
		t.Fatalf("Evaluate prompt turn run registry retention purge audit export archive publish: %v", err)
	}
	if report.Mode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export_archive_publish" ||
		report.Readiness != "prompt_turn_run_registry_retention_purge_audit_export_archive_publish_blocked" ||
		report.SafeSummary != "prompt turn run registry retention purge audit export archive publish fixture blocked" ||
		len(report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishChecks) != 57 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishMode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export_archive_publish" ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReady ||
		!report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishSkeleton ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishAllowed ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishMethodCallable ||
		!report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishEvaluatesPurgeAuditExportArchiveReview ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishPurgeAuditExportArchiveReviewReady ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishSwitchEnabled ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishKillSwitchDisengaged ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishPolicyReady ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishEnvelopeReady ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishBoundaryReady ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishRecordReady ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishRedactionReady ||
		!report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishRemoteEndpointClosed ||
		!report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishNoStorePolicyReady ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishBlockedReasonCount != 7 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishCheckCount != 57 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishSummaryCount != 1 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishCallsAdapter ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishConsumesAdapterResult ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishStartsRunner ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishPassesControl ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishCallsModelRunner ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishCallsToolRunner ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishStartsModelRunner ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishStartsToolRunner ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishFlushesPendingResponse ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishCompletesPrompt ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishDispatchesClientResponse ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishClosesRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishCleansRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishAppliesRetention ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishDeletesExpiredEntries ||
		report.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishContent ||
		report.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewPayload ||
		report.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishPayload ||
		report.SessionID != "session-secret" ||
		report.AdapterRunID != "run-secret" ||
		report.ToolCallBudget != 1 {
		t.Fatalf("unexpected prompt turn run registry retention purge audit export archive publish report: %#v", report)
	}

	for _, reason := range []string{
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_archive_review_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_switch_disabled",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_envelope_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_boundary_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_record_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_redaction_not_ready",
	} {
		if !containsString(report.BlockedReasons, reason) {
			t.Fatalf("prompt turn run registry retention purge audit export archive publish missing blocked reason %q: %#v", reason, report.BlockedReasons)
		}
	}

	readyReport, err := NewACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublish().Evaluate(newReadyPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishRequest())
	if err != nil {
		t.Fatalf("Evaluate prompt turn run registry retention purge audit export archive publish ready case: %v", err)
	}
	if readyReport.Readiness != "prompt_turn_run_registry_retention_purge_audit_export_archive_publish_ready" ||
		readyReport.SafeSummary != "prompt turn run registry retention purge audit export archive publish fixture ready" ||
		len(readyReport.BlockedReasons) != 0 ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReady ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishAllowed ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishMethodCallable ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishPurgeAuditExportArchiveReviewReady ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishSwitchEnabled ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishKillSwitchDisengaged ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishPolicyReady ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishEnvelopeReady ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishBoundaryReady ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishRecordReady ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishRedactionReady ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishRemoteEndpointClosed ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishNoStorePolicyReady ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishCallsAdapter ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishConsumesAdapterResult ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishStartsRunner ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishClosesRunRegistry ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishCleansRunRegistry ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishAppliesRetention ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishDeletesExpiredEntries ||
		readyReport.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishContent ||
		readyReport.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishPayload {
		t.Fatalf("unexpected ready prompt turn run registry retention purge audit export archive publish report: %#v", readyReport)
	}

	blockedRequest := newReadyPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishRequest()
	blockedRequest.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishPayloadStorageEnabled = true
	blockedReport, err := NewACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublish().Evaluate(blockedRequest)
	if err != nil {
		t.Fatalf("Evaluate prompt turn run registry retention purge audit export archive publish blocked case: %v", err)
	}
	blockedReasons := strings.Join(blockedReport.BlockedReasons, ",")
	if !strings.Contains(blockedReasons, "prompt_turn_run_registry_retention_purge_audit_export_archive_publish_no_store_policy_not_ready") ||
		!strings.Contains(blockedReasons, "prompt_turn_run_registry_retention_purge_audit_export_archive_publish_payload_storage_enabled") ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishAllowed ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishCallsAdapter ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishConsumesAdapterResult ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishStartsRunner ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishCallsModelRunner ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishClosesRunRegistry ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishCleansRunRegistry ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishAppliesRetention ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishDeletesExpiredEntries ||
		blockedReport.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishContent ||
		blockedReport.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishPayload {
		t.Fatalf("unexpected blocked prompt turn run registry retention purge audit export archive publish report: %#v", blockedReport)
	}

	bodyBytes, err := json.Marshal(report)
	if err != nil {
		t.Fatalf("marshal prompt turn run registry retention purge audit export archive publish report: %v", err)
	}
	body := string(bodyBytes)
	for _, forbidden := range []string{"rawInput", "rawOutput", "toolOutput", "sk-testsecret"} {
		if strings.Contains(body, forbidden) {
			t.Fatalf("prompt turn run registry retention purge audit export archive publish report leaked forbidden field/value %q: %s", forbidden, body)
		}
	}

	for name, mutate := range map[string]func(*ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishRequest){
		"max turn requests": func(request *ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishRequest) {
			request.MaxTurnRequests = -1
		},
		"tool call budget": func(request *ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishRequest) {
			request.ToolCallBudget = -1
		},
		"event count": func(request *ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishRequest) {
			request.EventCount = -1
		},
		"pending update count": func(request *ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishRequest) {
			request.PendingUpdateCount = -1
		},
		"pending permission request count": func(request *ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishRequest) {
			request.PendingPermissionRequestCount = -1
		},
	} {
		request := ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishRequest{}
		mutate(&request)
		if _, err := NewACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublish().Evaluate(request); err == nil {
			t.Fatalf("expected negative %s error", name)
		}
	}

	srv := NewServer("test")
	sessionID := createSessionForTest(t, srv)
	if _, err := srv.NewPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReport(newPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishRequestForSession("missing-session", "")); err == nil {
		t.Fatal("expected unknown session error")
	}
	if _, err := srv.NewPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReport(newPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishRequestForSession(sessionID, "missing-run")); err == nil {
		t.Fatal("expected adapter run mismatch error")
	}
	run, err := srv.beginPromptRun(sessionID, json.RawMessage(`"prompt-1"`))
	if err != nil {
		t.Fatalf("beginPromptRun: %v", err)
	}
	defer func() {
		_, _, _ = srv.finishPromptRun(sessionID, run.ID, StopReasonRefusal, "prompt_run_registry_non_executing_skeleton")
	}()
	report, err = srv.NewPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReport(newPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishRequestForSession(sessionID, run.ID))
	if err != nil {
		t.Fatalf("NewPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReport: %v", err)
	}
	if !report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishSkeleton ||
		report.SessionID != sessionID ||
		report.AdapterRunID != run.ID ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishBlockedReasonCount != 7 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishCheckCount != 57 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishCallsAdapter ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishConsumesAdapterResult ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishStartsRunner ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishPassesControl ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishFlushesPendingResponse ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishClosesRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishCleansRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishAppliesRetention ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishDeletesExpiredEntries ||
		report.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishContent ||
		report.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishPayload {
		t.Fatalf("unexpected server prompt turn run registry retention purge audit export archive publish report: %#v", report)
	}
}

func TestACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewReportsBlockedChecks(t *testing.T) {
	request := newPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewRequestForSession("session-secret", "run-secret")
	request.Source = MethodSessionPrompt
	request.StopReason = StopReasonRefusal
	request.ToolCallBudget = 1
	report, err := NewACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReview().Evaluate(request)
	if err != nil {
		t.Fatalf("Evaluate prompt turn run registry retention purge audit export archive publish review: %v", err)
	}
	if report.Mode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review" ||
		report.Readiness != "prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_blocked" ||
		report.SafeSummary != "prompt turn run registry retention purge audit export archive publish review fixture blocked" ||
		len(report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewChecks) != 58 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewMode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review" ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewReady ||
		!report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewSkeleton ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewAllowed ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewMethodCallable ||
		!report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewEvaluatesPurgeAuditExportArchivePublish ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewPurgeAuditExportArchivePublishReady ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewSwitchEnabled ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewKillSwitchDisengaged ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewPolicyReady ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewEnvelopeReady ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewBoundaryReady ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewRecordReady ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewRedactionReady ||
		!report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewRemoteEndpointClosed ||
		!report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewNoStorePolicyReady ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewBlockedReasonCount != 7 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewCheckCount != 58 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewSummaryCount != 1 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewCallsAdapter ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewConsumesAdapterResult ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewStartsRunner ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewPassesControl ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewCallsModelRunner ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewCallsToolRunner ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewStartsModelRunner ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewStartsToolRunner ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFlushesPendingResponse ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewCompletesPrompt ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewDispatchesClientResponse ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewClosesRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewCleansRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewAppliesRetention ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewDeletesExpiredEntries ||
		report.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewContent ||
		report.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishPayload ||
		report.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewPayload ||
		report.SessionID != "session-secret" ||
		report.AdapterRunID != "run-secret" ||
		report.ToolCallBudget != 1 {
		t.Fatalf("unexpected prompt turn run registry retention purge audit export archive publish review report: %#v", report)
	}

	for _, reason := range []string{
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_archive_publish_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_switch_disabled",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_envelope_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_boundary_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_record_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_redaction_not_ready",
	} {
		if !containsString(report.BlockedReasons, reason) {
			t.Fatalf("prompt turn run registry retention purge audit export archive publish review missing blocked reason %q: %#v", reason, report.BlockedReasons)
		}
	}

	readyReport, err := NewACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReview().Evaluate(newReadyPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewRequest())
	if err != nil {
		t.Fatalf("Evaluate prompt turn run registry retention purge audit export archive publish review ready case: %v", err)
	}
	if readyReport.Readiness != "prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_ready" ||
		readyReport.SafeSummary != "prompt turn run registry retention purge audit export archive publish review fixture ready" ||
		len(readyReport.BlockedReasons) != 0 ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewReady ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewAllowed ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewMethodCallable ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewPurgeAuditExportArchivePublishReady ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewSwitchEnabled ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewKillSwitchDisengaged ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewPolicyReady ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewEnvelopeReady ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewBoundaryReady ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewRecordReady ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewRedactionReady ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewRemoteEndpointClosed ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewNoStorePolicyReady ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewCallsAdapter ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewConsumesAdapterResult ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewStartsRunner ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewClosesRunRegistry ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewCleansRunRegistry ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewAppliesRetention ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewDeletesExpiredEntries ||
		readyReport.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewContent ||
		readyReport.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewPayload {
		t.Fatalf("unexpected ready prompt turn run registry retention purge audit export archive publish review report: %#v", readyReport)
	}

	blockedRequest := newReadyPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewRequest()
	blockedRequest.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewPayloadStorageEnabled = true
	blockedReport, err := NewACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReview().Evaluate(blockedRequest)
	if err != nil {
		t.Fatalf("Evaluate prompt turn run registry retention purge audit export archive publish review blocked case: %v", err)
	}
	blockedReasons := strings.Join(blockedReport.BlockedReasons, ",")
	if !strings.Contains(blockedReasons, "prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_no_store_policy_not_ready") ||
		!strings.Contains(blockedReasons, "prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_payload_storage_enabled") ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewAllowed ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewCallsAdapter ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewConsumesAdapterResult ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewStartsRunner ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewCallsModelRunner ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewClosesRunRegistry ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewCleansRunRegistry ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewAppliesRetention ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewDeletesExpiredEntries ||
		blockedReport.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewContent ||
		blockedReport.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewPayload {
		t.Fatalf("unexpected blocked prompt turn run registry retention purge audit export archive publish review report: %#v", blockedReport)
	}

	bodyBytes, err := json.Marshal(report)
	if err != nil {
		t.Fatalf("marshal prompt turn run registry retention purge audit export archive publish review report: %v", err)
	}
	body := string(bodyBytes)
	for _, forbidden := range []string{"rawInput", "rawOutput", "toolOutput", "sk-testsecret"} {
		if strings.Contains(body, forbidden) {
			t.Fatalf("prompt turn run registry retention purge audit export archive publish review report leaked forbidden field/value %q: %s", forbidden, body)
		}
	}

	for name, mutate := range map[string]func(*ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewRequest){
		"max turn requests": func(request *ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewRequest) {
			request.MaxTurnRequests = -1
		},
		"tool call budget": func(request *ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewRequest) {
			request.ToolCallBudget = -1
		},
		"event count": func(request *ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewRequest) {
			request.EventCount = -1
		},
		"pending update count": func(request *ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewRequest) {
			request.PendingUpdateCount = -1
		},
		"pending permission request count": func(request *ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewRequest) {
			request.PendingPermissionRequestCount = -1
		},
	} {
		request := ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewRequest{}
		mutate(&request)
		if _, err := NewACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReview().Evaluate(request); err == nil {
			t.Fatalf("expected negative %s error", name)
		}
	}

	srv := NewServer("test")
	sessionID := createSessionForTest(t, srv)
	if _, err := srv.NewPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewReport(newPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewRequestForSession("missing-session", "")); err == nil {
		t.Fatal("expected unknown session error")
	}
	if _, err := srv.NewPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewReport(newPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewRequestForSession(sessionID, "missing-run")); err == nil {
		t.Fatal("expected adapter run mismatch error")
	}
	run, err := srv.beginPromptRun(sessionID, json.RawMessage(`"prompt-1"`))
	if err != nil {
		t.Fatalf("beginPromptRun: %v", err)
	}
	defer func() {
		_, _, _ = srv.finishPromptRun(sessionID, run.ID, StopReasonRefusal, "prompt_run_registry_non_executing_skeleton")
	}()
	report, err = srv.NewPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewReport(newPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewRequestForSession(sessionID, run.ID))
	if err != nil {
		t.Fatalf("NewPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewReport: %v", err)
	}
	if !report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewSkeleton ||
		report.SessionID != sessionID ||
		report.AdapterRunID != run.ID ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewBlockedReasonCount != 7 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewCheckCount != 58 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewCallsAdapter ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewConsumesAdapterResult ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewStartsRunner ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewPassesControl ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFlushesPendingResponse ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewClosesRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewCleansRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewAppliesRetention ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewDeletesExpiredEntries ||
		report.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewContent ||
		report.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewPayload {
		t.Fatalf("unexpected server prompt turn run registry retention purge audit export archive publish review report: %#v", report)
	}
}
