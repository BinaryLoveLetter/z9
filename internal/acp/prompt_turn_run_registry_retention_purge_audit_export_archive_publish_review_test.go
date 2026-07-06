package acp

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeReportsBlockedChecks(t *testing.T) {
	request := newPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeRequestForSession("session-secret", "run-secret")
	request.Source = MethodSessionPrompt
	request.StopReason = StopReasonRefusal
	request.ToolCallBudget = 1
	report, err := NewACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalize().Evaluate(request)
	if err != nil {
		t.Fatalf("Evaluate prompt turn run registry retention purge audit export archive publish review finalize: %v", err)
	}
	if report.Mode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize" ||
		report.Readiness != "prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_blocked" ||
		report.SafeSummary != "prompt turn run registry retention purge audit export archive publish review finalize fixture blocked" ||
		len(report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeChecks) != 59 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeMode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize" ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeReady ||
		!report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeSkeleton ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeAllowed ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeMethodCallable ||
		!report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeEvaluatesPurgeAuditExportArchivePublishReview ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizePurgeAuditExportArchivePublishReviewReady ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeSwitchEnabled ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeKillSwitchDisengaged ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizePolicyReady ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeEnvelopeReady ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeBoundaryReady ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeRecordReady ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeRedactionReady ||
		!report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeRemoteEndpointClosed ||
		!report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeNoStorePolicyReady ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeBlockedReasonCount != 7 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeCheckCount != 59 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeSummaryCount != 1 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeCallsAdapter ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeConsumesAdapterResult ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeStartsRunner ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizePassesControl ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeCallsModelRunner ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeCallsToolRunner ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeStartsModelRunner ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeStartsToolRunner ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeFlushesPendingResponse ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeCompletesPrompt ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeDispatchesClientResponse ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeClosesRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeCleansRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeAppliesRetention ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeDeletesExpiredEntries ||
		report.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeContent ||
		report.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewPayload ||
		report.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizePayload ||
		report.RunRegistryRetentionPurgeAuditExportArchivePublishReviewBlockedReasonCount != 7 ||
		report.RunRegistryRetentionPurgeAuditExportArchivePublishReviewCheckCount != 58 ||
		report.SessionID != "session-secret" ||
		report.AdapterRunID != "run-secret" ||
		report.ToolCallBudget != 1 {
		t.Fatalf("unexpected prompt turn run registry retention purge audit export archive publish review finalize report: %#v", report)
	}

	for _, reason := range []string{
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_archive_publish_review_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_switch_disabled",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_envelope_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_boundary_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_record_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_redaction_not_ready",
	} {
		if !containsString(report.BlockedReasons, reason) {
			t.Fatalf("prompt turn run registry retention purge audit export archive publish review finalize missing blocked reason %q: %#v", reason, report.BlockedReasons)
		}
	}

	readyReport, err := NewACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalize().Evaluate(newReadyPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeRequest())
	if err != nil {
		t.Fatalf("Evaluate prompt turn run registry retention purge audit export archive publish review finalize ready case: %v", err)
	}
	if readyReport.Readiness != "prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_ready" ||
		readyReport.SafeSummary != "prompt turn run registry retention purge audit export archive publish review finalize fixture ready" ||
		len(readyReport.BlockedReasons) != 0 ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeReady ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeAllowed ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeMethodCallable ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizePurgeAuditExportArchivePublishReviewReady ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeSwitchEnabled ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeKillSwitchDisengaged ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizePolicyReady ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeEnvelopeReady ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeBoundaryReady ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeRecordReady ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeRedactionReady ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeRemoteEndpointClosed ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeNoStorePolicyReady ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeCallsAdapter ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeConsumesAdapterResult ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeStartsRunner ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeClosesRunRegistry ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeCleansRunRegistry ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeAppliesRetention ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeDeletesExpiredEntries ||
		readyReport.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeContent ||
		readyReport.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizePayload {
		t.Fatalf("unexpected ready prompt turn run registry retention purge audit export archive publish review finalize report: %#v", readyReport)
	}

	blockedRequest := newReadyPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeRequest()
	blockedRequest.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizePayloadStorageEnabled = true
	blockedReport, err := NewACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalize().Evaluate(blockedRequest)
	if err != nil {
		t.Fatalf("Evaluate prompt turn run registry retention purge audit export archive publish review finalize blocked case: %v", err)
	}
	blockedReasons := strings.Join(blockedReport.BlockedReasons, ",")
	if !strings.Contains(blockedReasons, "prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_no_store_policy_not_ready") ||
		!strings.Contains(blockedReasons, "prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_payload_storage_enabled") ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeAllowed ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeCallsAdapter ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeConsumesAdapterResult ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeStartsRunner ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeCallsModelRunner ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeClosesRunRegistry ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeCleansRunRegistry ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeAppliesRetention ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeDeletesExpiredEntries ||
		blockedReport.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeContent ||
		blockedReport.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizePayload {
		t.Fatalf("unexpected blocked prompt turn run registry retention purge audit export archive publish review finalize report: %#v", blockedReport)
	}

	bodyBytes, err := json.Marshal(report)
	if err != nil {
		t.Fatalf("marshal prompt turn run registry retention purge audit export archive publish review finalize report: %v", err)
	}
	body := string(bodyBytes)
	for _, forbidden := range []string{"rawInput", "rawOutput", "toolOutput", "sk-testsecret"} {
		if strings.Contains(body, forbidden) {
			t.Fatalf("prompt turn run registry retention purge audit export archive publish review finalize report leaked forbidden field/value %q: %s", forbidden, body)
		}
	}

	for name, mutate := range map[string]func(*ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeRequest){
		"max turn requests": func(request *ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeRequest) {
			request.MaxTurnRequests = -1
		},
		"tool call budget": func(request *ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeRequest) {
			request.ToolCallBudget = -1
		},
		"event count": func(request *ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeRequest) {
			request.EventCount = -1
		},
		"pending update count": func(request *ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeRequest) {
			request.PendingUpdateCount = -1
		},
		"pending permission request count": func(request *ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeRequest) {
			request.PendingPermissionRequestCount = -1
		},
	} {
		request := ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeRequest{}
		mutate(&request)
		if _, err := NewACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalize().Evaluate(request); err == nil {
			t.Fatalf("expected negative %s error", name)
		}
	}

	srv := NewServer("test")
	sessionID := createSessionForTest(t, srv)
	if _, err := srv.NewPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeReport(newPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeRequestForSession("missing-session", "")); err == nil {
		t.Fatal("expected unknown session error")
	}
	if _, err := srv.NewPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeReport(newPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeRequestForSession(sessionID, "missing-run")); err == nil {
		t.Fatal("expected adapter run mismatch error")
	}
	run, err := srv.beginPromptRun(sessionID, json.RawMessage(`"prompt-1"`))
	if err != nil {
		t.Fatalf("beginPromptRun: %v", err)
	}
	defer func() {
		_, _, _ = srv.finishPromptRun(sessionID, run.ID, StopReasonRefusal, "prompt_run_registry_non_executing_skeleton")
	}()
	report, err = srv.NewPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeReport(newPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeRequestForSession(sessionID, run.ID))
	if err != nil {
		t.Fatalf("NewPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeReport: %v", err)
	}
	if !report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeSkeleton ||
		report.SessionID != sessionID ||
		report.AdapterRunID != run.ID ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeBlockedReasonCount != 7 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeCheckCount != 59 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeCallsAdapter ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeConsumesAdapterResult ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeStartsRunner ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizePassesControl ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeFlushesPendingResponse ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeClosesRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeCleansRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeAppliesRetention ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeDeletesExpiredEntries ||
		report.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeContent ||
		report.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizePayload {
		t.Fatalf("unexpected server prompt turn run registry retention purge audit export archive publish review finalize report: %#v", report)
	}
}

func TestACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReportsBlockedChecks(t *testing.T) {
	request := newPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalRequestForSession("session-secret", "run-secret")
	request.Source = MethodSessionPrompt
	request.StopReason = StopReasonRefusal
	request.ToolCallBudget = 1
	report, err := NewACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApproval().Evaluate(request)
	if err != nil {
		t.Fatalf("Evaluate prompt turn run registry retention purge audit export archive publish review finalize approval: %v", err)
	}
	if report.Mode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval" ||
		report.Readiness != "prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_blocked" ||
		report.SafeSummary != "prompt turn run registry retention purge audit export archive publish review finalize approval fixture blocked" ||
		len(report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalChecks) != 60 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalMode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval" ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReady ||
		!report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalSkeleton ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalAllowed ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalMethodCallable ||
		!report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalEvaluatesPurgeAuditExportArchivePublishReviewFinalize ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalPurgeAuditExportArchivePublishReviewFinalizeReady ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalSwitchEnabled ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalKillSwitchDisengaged ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalPolicyReady ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalEnvelopeReady ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalBoundaryReady ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalRecordReady ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalRedactionReady ||
		!report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalRemoteEndpointClosed ||
		!report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalNoStorePolicyReady ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalBlockedReasonCount != 7 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalCheckCount != 60 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalSummaryCount != 1 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalCallsAdapter ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalConsumesAdapterResult ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalStartsRunner ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalPassesControl ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalCallsModelRunner ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalCallsToolRunner ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalStartsModelRunner ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalStartsToolRunner ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalFlushesPendingResponse ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalCompletesPrompt ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalDispatchesClientResponse ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalClosesRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalCleansRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalAppliesRetention ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalDeletesExpiredEntries ||
		report.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalContent ||
		report.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewPayload ||
		report.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalPayload ||
		report.RunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeBlockedReasonCount != 7 ||
		report.RunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeCheckCount != 59 ||
		report.SessionID != "session-secret" ||
		report.AdapterRunID != "run-secret" ||
		report.ToolCallBudget != 1 {
		t.Fatalf("unexpected prompt turn run registry retention purge audit export archive publish review finalize approval report: %#v", report)
	}

	for _, reason := range []string{
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_finalize_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_switch_disabled",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_envelope_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_boundary_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_record_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_redaction_not_ready",
	} {
		if !containsString(report.BlockedReasons, reason) {
			t.Fatalf("prompt turn run registry retention purge audit export archive publish review finalize approval missing blocked reason %q: %#v", reason, report.BlockedReasons)
		}
	}

	readyReport, err := NewACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApproval().Evaluate(newReadyPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalRequest())
	if err != nil {
		t.Fatalf("Evaluate prompt turn run registry retention purge audit export archive publish review finalize approval ready case: %v", err)
	}
	if readyReport.Readiness != "prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_ready" ||
		readyReport.SafeSummary != "prompt turn run registry retention purge audit export archive publish review finalize approval fixture ready" ||
		len(readyReport.BlockedReasons) != 0 ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReady ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalAllowed ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalMethodCallable ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalPurgeAuditExportArchivePublishReviewFinalizeReady ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalSwitchEnabled ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalKillSwitchDisengaged ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalPolicyReady ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalEnvelopeReady ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalBoundaryReady ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalRecordReady ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalRedactionReady ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalRemoteEndpointClosed ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalNoStorePolicyReady ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalCallsAdapter ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalConsumesAdapterResult ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalStartsRunner ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalClosesRunRegistry ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalCleansRunRegistry ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalAppliesRetention ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalDeletesExpiredEntries ||
		readyReport.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalContent ||
		readyReport.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalPayload {
		t.Fatalf("unexpected ready prompt turn run registry retention purge audit export archive publish review finalize approval report: %#v", readyReport)
	}

	blockedRequest := newReadyPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalRequest()
	blockedRequest.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalPayloadStorageEnabled = true
	blockedReport, err := NewACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApproval().Evaluate(blockedRequest)
	if err != nil {
		t.Fatalf("Evaluate prompt turn run registry retention purge audit export archive publish review finalize approval blocked case: %v", err)
	}
	blockedReasons := strings.Join(blockedReport.BlockedReasons, ",")
	if !strings.Contains(blockedReasons, "prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_no_store_policy_not_ready") ||
		!strings.Contains(blockedReasons, "prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_payload_storage_enabled") ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalAllowed ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalCallsAdapter ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalConsumesAdapterResult ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalStartsRunner ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalCallsModelRunner ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalClosesRunRegistry ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalCleansRunRegistry ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalAppliesRetention ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalDeletesExpiredEntries ||
		blockedReport.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalContent ||
		blockedReport.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalPayload {
		t.Fatalf("unexpected blocked prompt turn run registry retention purge audit export archive publish review finalize approval report: %#v", blockedReport)
	}

	bodyBytes, err := json.Marshal(report)
	if err != nil {
		t.Fatalf("marshal prompt turn run registry retention purge audit export archive publish review finalize approval report: %v", err)
	}
	body := string(bodyBytes)
	for _, forbidden := range []string{"rawInput", "rawOutput", "toolOutput", "sk-testsecret"} {
		if strings.Contains(body, forbidden) {
			t.Fatalf("prompt turn run registry retention purge audit export archive publish review finalize approval report leaked forbidden field/value %q: %s", forbidden, body)
		}
	}

	for name, mutate := range map[string]func(*ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalRequest){
		"max turn requests": func(request *ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalRequest) {
			request.MaxTurnRequests = -1
		},
		"tool call budget": func(request *ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalRequest) {
			request.ToolCallBudget = -1
		},
		"event count": func(request *ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalRequest) {
			request.EventCount = -1
		},
		"pending update count": func(request *ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalRequest) {
			request.PendingUpdateCount = -1
		},
		"pending permission request count": func(request *ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalRequest) {
			request.PendingPermissionRequestCount = -1
		},
	} {
		request := ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalRequest{}
		mutate(&request)
		if _, err := NewACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApproval().Evaluate(request); err == nil {
			t.Fatalf("expected negative %s error", name)
		}
	}

	srv := NewServer("test")
	sessionID := createSessionForTest(t, srv)
	if _, err := srv.NewPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReport(newPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalRequestForSession("missing-session", "")); err == nil {
		t.Fatal("expected unknown session error")
	}
	if _, err := srv.NewPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReport(newPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalRequestForSession(sessionID, "missing-run")); err == nil {
		t.Fatal("expected adapter run mismatch error")
	}
	run, err := srv.beginPromptRun(sessionID, json.RawMessage(`"prompt-1"`))
	if err != nil {
		t.Fatalf("beginPromptRun: %v", err)
	}
	defer func() {
		_, _, _ = srv.finishPromptRun(sessionID, run.ID, StopReasonRefusal, "prompt_run_registry_non_executing_skeleton")
	}()
	report, err = srv.NewPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReport(newPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalRequestForSession(sessionID, run.ID))
	if err != nil {
		t.Fatalf("NewPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReport: %v", err)
	}
	if !report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalSkeleton ||
		report.SessionID != sessionID ||
		report.AdapterRunID != run.ID ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalBlockedReasonCount != 7 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalCheckCount != 60 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalCallsAdapter ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalConsumesAdapterResult ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalStartsRunner ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalPassesControl ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalFlushesPendingResponse ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalClosesRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalCleansRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalAppliesRetention ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalDeletesExpiredEntries ||
		report.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalContent ||
		report.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalPayload {
		t.Fatalf("unexpected server prompt turn run registry retention purge audit export archive publish review finalize approval report: %#v", report)
	}
}

func TestACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewReportsBlockedChecks(t *testing.T) {
	request := newPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewRequestForSession("session-secret", "run-secret")
	request.Source = MethodSessionPrompt
	request.StopReason = StopReasonRefusal
	request.ToolCallBudget = 1
	report, err := NewACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReview().Evaluate(request)
	if err != nil {
		t.Fatalf("Evaluate prompt turn run registry retention purge audit export archive publish review finalize approval review: %v", err)
	}
	if report.Mode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review" ||
		report.Readiness != "prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_blocked" ||
		report.SafeSummary != "prompt turn run registry retention purge audit export archive publish review finalize approval review fixture blocked" ||
		len(report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewChecks) != 61 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewMode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review" ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewReady ||
		!report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewSkeleton ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewAllowed ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewMethodCallable ||
		!report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewEvaluatesPurgeAuditExportArchivePublishReviewFinalizeApproval ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewPurgeAuditExportArchivePublishReviewFinalizeApprovalReady ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewBlockedReasonCount != 7 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewCheckCount != 61 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewCallsAdapter ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewConsumesAdapterResult ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewStartsRunner ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFlushesPendingResponse ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewCompletesPrompt ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewDispatchesClientResponse ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewClosesRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewCleansRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewAppliesRetention ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewDeletesExpiredEntries ||
		report.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewContent ||
		report.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewPayload ||
		report.RunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalBlockedReasonCount != 7 ||
		report.RunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalCheckCount != 60 ||
		report.SessionID != "session-secret" ||
		report.AdapterRunID != "run-secret" ||
		report.ToolCallBudget != 1 {
		t.Fatalf("unexpected prompt turn run registry retention purge audit export archive publish review finalize approval review report: %#v", report)
	}
	for _, reason := range []string{
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_approval_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_switch_disabled",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_envelope_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_boundary_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_record_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_redaction_not_ready",
	} {
		if !containsString(report.BlockedReasons, reason) {
			t.Fatalf("prompt turn run registry retention purge audit export archive publish review finalize approval review missing blocked reason %q: %#v", reason, report.BlockedReasons)
		}
	}

	readyReport, err := NewACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReview().Evaluate(newReadyPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewRequest())
	if err != nil {
		t.Fatalf("Evaluate prompt turn run registry retention purge audit export archive publish review finalize approval review ready case: %v", err)
	}
	if readyReport.Readiness != "prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_ready" ||
		readyReport.SafeSummary != "prompt turn run registry retention purge audit export archive publish review finalize approval review fixture ready" ||
		len(readyReport.BlockedReasons) != 0 ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewReady ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewAllowed ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewPurgeAuditExportArchivePublishReviewFinalizeApprovalReady ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewNoStorePolicyReady ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewCallsAdapter ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewConsumesAdapterResult ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewStartsRunner ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewClosesRunRegistry ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewCleansRunRegistry ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewAppliesRetention ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewDeletesExpiredEntries ||
		readyReport.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewContent ||
		readyReport.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewPayload {
		t.Fatalf("unexpected ready prompt turn run registry retention purge audit export archive publish review finalize approval review report: %#v", readyReport)
	}

	blockedRequest := newReadyPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewRequest()
	blockedRequest.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewPayloadStorageEnabled = true
	blockedReport, err := NewACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReview().Evaluate(blockedRequest)
	if err != nil {
		t.Fatalf("Evaluate prompt turn run registry retention purge audit export archive publish review finalize approval review blocked case: %v", err)
	}
	blockedReasons := strings.Join(blockedReport.BlockedReasons, ",")
	if !strings.Contains(blockedReasons, "prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_no_store_policy_not_ready") ||
		!strings.Contains(blockedReasons, "prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_payload_storage_enabled") ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewAllowed ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewCallsAdapter ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewStartsRunner ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewClosesRunRegistry ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewCleansRunRegistry ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewAppliesRetention ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewDeletesExpiredEntries ||
		blockedReport.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewContent ||
		blockedReport.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewPayload {
		t.Fatalf("unexpected blocked prompt turn run registry retention purge audit export archive publish review finalize approval review report: %#v", blockedReport)
	}

	negativeRequest := ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewRequest{}
	negativeRequest.ToolCallBudget = -1
	if _, err := NewACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReview().Evaluate(negativeRequest); err == nil {
		t.Fatal("expected negative tool call budget error")
	}

	srv := NewServer("test")
	sessionID := createSessionForTest(t, srv)
	if _, err := srv.NewPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewReport(newPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewRequestForSession("missing-session", "")); err == nil {
		t.Fatal("expected unknown session error")
	}
	if _, err := srv.NewPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewReport(newPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewRequestForSession(sessionID, "missing-run")); err == nil {
		t.Fatal("expected adapter run mismatch error")
	}
	run, err := srv.beginPromptRun(sessionID, json.RawMessage(`"prompt-1"`))
	if err != nil {
		t.Fatalf("beginPromptRun: %v", err)
	}
	defer func() {
		_, _, _ = srv.finishPromptRun(sessionID, run.ID, StopReasonRefusal, "prompt_run_registry_non_executing_skeleton")
	}()
	report, err = srv.NewPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewReport(newPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewRequestForSession(sessionID, run.ID))
	if err != nil {
		t.Fatalf("NewPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewReport: %v", err)
	}
	if !report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewSkeleton ||
		report.SessionID != sessionID ||
		report.AdapterRunID != run.ID ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewBlockedReasonCount != 7 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewCheckCount != 61 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewCallsAdapter ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewStartsRunner ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewClosesRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewCleansRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewAppliesRetention ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewDeletesExpiredEntries ||
		report.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewContent ||
		report.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewPayload {
		t.Fatalf("unexpected server prompt turn run registry retention purge audit export archive publish review finalize approval review report: %#v", report)
	}
}

func newReadyPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewRequest() ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewRequest {
	return ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewRequest{
		ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalRequest:                  newReadyPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalRequest(),
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewSwitchEnabled:         true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewReady:                 true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewEnvelopeReady:         true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewBoundaryReady:         true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewRecordReady:           true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewRedactionReady:        true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewPayloadStorageEnabled: false,
	}
}

func newPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewRequestForSession(sessionID, runID string) ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewRequest {
	return ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewRequest{
		ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalRequest:                  newPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalRequestForSession(sessionID, runID),
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewPayloadStorageEnabled: false,
	}
}
