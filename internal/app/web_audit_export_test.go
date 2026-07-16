package app

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/alaric-ai/alaric/internal/db"
	"github.com/alaric-ai/alaric/internal/permission"
	"github.com/alaric-ai/alaric/internal/types"
)

func TestWebAuditExportFromEventsBuildsSafeSchema(t *testing.T) {
	now := time.Now()
	events := []types.SessionEvent{
		{
			SessionID: "session-1",
			ThreadID:  "run-1",
			Type:      types.SessionEventTaskRun,
			Data: map[string]any{
				"status":       "planning",
				"message":      "start",
				"timestamp_ms": int64(100),
			},
			CreatedAt: now,
		},
		{
			SessionID: "session-1",
			ThreadID:  "run-1",
			Type:      types.SessionEventRunReport,
			Data: map[string]any{
				"status":  "done",
				"summary": "finished without leaking secret=SECRET_VALUE_FOR_TEST",
				"intent":  "debug",
				"validation": map[string]any{
					"status": "passed",
					"results": []map[string]any{{
						"id":      "go-test",
						"title":   "Go tests",
						"status":  "passed",
						"command": "go test ./internal/app",
						"summary": strings.Repeat("ok ", 200),
					}},
				},
				"validation_failure": map[string]any{
					"id":      "go-test",
					"title":   "Go tests",
					"command": "go test ./internal/app",
					"summary": "failed before retry",
				},
				"evidence_gate": webEvidenceGateResult{Status: "passed", Items: []webEvidenceGateItem{{ID: "final_report", Status: "present"}}},
				"runner_plan": map[string]any{
					"target_kind":                 "local",
					"execution_mode":              "local_runner",
					"environment_package_version": 1,
				},
				"plan_review": map[string]any{
					"status":                   "aligned",
					"planned_validation_count": 1,
					"items": []map[string]any{{
						"id":          "validation",
						"status":      "missing",
						"summary":     "planned validation completed secret=SECRET_VALUE_FOR_TEST",
						"cause":       "validation_not_run",
						"next_action": "go test ./internal/app",
						"raw":         "RAW_SHOULD_NOT_APPEAR",
					}},
					"retry_policy": map[string]any{
						"decision":           "retry_validation",
						"cause":              "validation_not_run",
						"source_item":        "validation",
						"reason":             "safe to retry secret=SECRET_VALUE_FOR_TEST",
						"next_action":        "go test ./internal/app",
						"auto_retry_allowed": true,
						"raw":                "RAW_SHOULD_NOT_APPEAR",
					},
				},
				"cloud_runner": map[string]any{
					"target_kind":       "cloud",
					"execution_mode":    "dry_run",
					"status":            "blocked",
					"remote_write":      false,
					"missing":           []string{"missing_provider"},
					"blocked_reasons":   []string{"missing_provider"},
					"readiness_gate":    "blocked",
					"permission_status": "metadata_only",
					"next_action":       "complete cloud runner metadata",
				},
				"trigger_event": map[string]any{
					"id":                     "trigger-1",
					"source":                 "github",
					"event_type":             "issues.opened",
					"dedupe_key":             "issue-9",
					"retry":                  true,
					"original_status":        "failed",
					"original_status_reason": "dry-run failed secret=SECRET_VALUE_FOR_TEST",
					"payload_summary":        map[string]any{"title": "build failed", "token": "SECRET_VALUE_FOR_TEST"},
				},
				"policy_snapshot": webPolicySnapshot{
					Version:             1,
					PermissionMode:      "default",
					GeneratedAtRunStart: true,
					Sandbox: webPolicySandboxSnapshot{
						Enabled:          true,
						Level:            "policy",
						Driver:           "policy",
						NetworkAllowed:   false,
						ProtectSensitive: true,
						AllowedCommands:  []string{"go", "git"},
						DeniedCommands:   []string{"sudo"},
					},
					ExecutionPolicy: webPolicyExecutionSnapshot{
						Ask:  []string{"git git push *"},
						Deny: []string{"rm rm -rf /*"},
					},
					SensitiveRules: webPolicySensitiveSnapshot{
						DenyPaths:      []string{".env"},
						SecretScanning: true,
					},
				},
				"changed_files": []map[string]any{
					{"path": "internal/app/app.go", "kind": "modified", "summary": "changed"},
					{"path": "credentials.json", "kind": "modified", "summary": "hidden local credentials path"},
					{"path": "private.key", "kind": "modified", "summary": "hidden key file path"},
				},
			},
			CreatedAt: now,
		},
		{
			SessionID: "session-1",
			ThreadID:  "run-1",
			Type:      types.SessionEventRunArtifact,
			Data: map[string]any{
				"artifact_type": "timeline",
				"items": []map[string]any{{
					"kind":    "tool_result",
					"name":    "bash",
					"target":  "go test ./...",
					"summary": strings.Repeat("very long output ", 80),
				}},
			},
			CreatedAt: now,
		},
		{
			SessionID: "session-1",
			ThreadID:  "run-1",
			Type:      types.SessionEventRunArtifact,
			Data: map[string]any{
				"artifact_type": "validation_evidence",
				"status":        "failed",
				"summary":       "validation secret=SECRET_VALUE_FOR_TEST",
				"next_action":   "fix tests",
				"recommended": []map[string]any{{
					"id":     "frontend-lint",
					"title":  "Frontend lint",
					"reason": "source request",
				}},
				"executed": []map[string]any{{
					"id":      "secret-scan",
					"title":   "Secret scan",
					"status":  "passed",
					"command": "go test ./...",
					"summary": strings.Repeat("ok ", 200),
					"raw":     "RAW_SHOULD_NOT_APPEAR secret=SECRET_VALUE_FOR_TEST",
				}},
				"skipped": []map[string]any{{
					"id":     "frontend-build",
					"title":  "Frontend build",
					"status": "skipped",
					"reason": "heavy validation disabled",
				}},
			},
			CreatedAt: now,
		},
		{
			SessionID: "session-1",
			ThreadID:  "run-1",
			Type:      types.SessionEventRunArtifact,
			Data: map[string]any{
				"artifact_type": "diff_summary",
				"files": []map[string]any{
					{
						"path":           "internal/app/app.go",
						"kind":           "modified",
						"summary":        "removed secret=" + "SECRET_VALUE_FOR_TEST",
						"source":         "git_snapshot",
						"truncated":      true,
						"blocked_reason": "sensitive content",
					},
					{
						"path":    "credentials.json",
						"summary": "must not expose sensitive file name",
					},
					{
						"path":    "private.key",
						"summary": "must not expose key file path",
					},
					{
						"path":    "../outside.txt",
						"summary": "must not expose escaping path",
					},
				},
			},
			CreatedAt: now,
		},
		{
			SessionID: "session-1",
			ThreadID:  "run-1",
			Type:      types.SessionEventRunArtifact,
			Data: map[string]any{
				"artifact_type": "unified_diff",
				"files": []map[string]any{{
					"path":    "internal/app/app.go",
					"source":  "worktree",
					"added":   1,
					"removed": 1,
					"lines": []map[string]any{
						{"type": "remove", "text": "old secret=SECRET_VALUE_FOR_TEST"},
						{"type": "add", "text": "new value"},
						{"type": "unknown", "text": "ignored"},
					},
					"full_diff": "FULL_DIFF_SHOULD_NOT_APPEAR secret=SECRET_VALUE_FOR_TEST",
				}, {
					"path": "secret-token.txt",
					"lines": []map[string]any{
						{"type": "add", "text": "must not appear"},
					},
				}, {
					"path": "private.key",
					"lines": []map[string]any{
						{"type": "add", "text": "must not expose key file"},
					},
				}},
			},
			CreatedAt: now,
		},
	}

	export := webAuditExportFromEvents("session-1", "run-1", events)

	if export.SchemaVersion != webAuditExportSchemaVersion {
		t.Fatalf("schema version = %d", export.SchemaVersion)
	}
	if export.Summary.Status != "done" || export.Summary.ValidationStatus != "passed" || export.Summary.EvidenceStatus != "passed" {
		t.Fatalf("summary = %#v", export.Summary)
	}
	if len(export.TaskRun) != 1 || len(export.Timeline) != 1 {
		t.Fatalf("task/timeline missing: %#v", export)
	}
	if len(export.DiffSummary) != 1 || export.Summary.DiffFiles != 1 {
		t.Fatalf("diff summary missing: %#v", export)
	}
	if len(export.UnifiedDiff) != 1 {
		t.Fatalf("unified diff missing: %#v", export)
	}
	if len(export.ValidationEvidence) != 1 {
		t.Fatalf("validation evidence missing: %#v", export)
	}
	planReview, _ := export.FinalReport["plan_review"].(map[string]any)
	if planReview["status"] != "aligned" || planReview["planned_validation_count"] != 1 {
		t.Fatalf("plan review missing from export: %#v", export.FinalReport)
	}
	planReviewItems, _ := planReview["items"].([]map[string]any)
	if len(planReviewItems) != 1 || planReviewItems[0]["id"] != "validation" || planReviewItems[0]["status"] != "missing" || planReviewItems[0]["cause"] != "validation_not_run" || planReviewItems[0]["next_action"] != "go test ./internal/app" {
		t.Fatalf("plan review items missing from export: %#v", planReview)
	}
	if _, ok := planReviewItems[0]["raw"]; ok {
		t.Fatalf("plan review exported raw field: %#v", planReview)
	}
	retryPolicy, _ := planReview["retry_policy"].(map[string]any)
	if retryPolicy["decision"] != "retry_validation" || retryPolicy["auto_retry_allowed"] != true || retryPolicy["cause"] != "validation_not_run" {
		t.Fatalf("plan review retry policy missing from export: %#v", planReview)
	}
	if _, ok := retryPolicy["raw"]; ok {
		t.Fatalf("plan review retry policy exported raw field: %#v", retryPolicy)
	}
	validationResults, _ := export.FinalReport["validation"].(map[string]any)["results"].([]map[string]any)
	if len(validationResults) != 1 || validationResults[0]["command"] != "go test ./internal/app" {
		t.Fatalf("final report validation command missing from export: %#v", export.FinalReport)
	}
	validationFailure, _ := export.FinalReport["validation_failure"].(map[string]any)
	if validationFailure["command"] != "go test ./internal/app" {
		t.Fatalf("validation failure missing from export: %#v", export.FinalReport)
	}
	if export.ValidationEvidence[0]["status"] != "failed" {
		t.Fatalf("validation evidence status missing: %#v", export.ValidationEvidence)
	}
	executedEvidence, _ := export.ValidationEvidence[0]["executed"].([]map[string]any)
	if len(executedEvidence) != 1 || executedEvidence[0]["command"] != "go test ./..." {
		t.Fatalf("validation executed evidence missing: %#v", export.ValidationEvidence)
	}
	if _, ok := executedEvidence[0]["raw"]; ok {
		t.Fatalf("validation evidence exported raw field: %#v", export.ValidationEvidence)
	}
	unifiedLines, _ := export.UnifiedDiff[0]["lines"].([]map[string]any)
	if len(unifiedLines) != 2 {
		t.Fatalf("unified diff lines not sanitized: %#v", export.UnifiedDiff)
	}
	if export.DeliverySummary.OverallStatus != "ready" ||
		export.DeliverySummary.ValidationStatus != "passed" ||
		export.DeliverySummary.EvidenceStatus != "passed" ||
		export.DeliverySummary.DiffFiles != 1 ||
		export.DeliverySummary.RunnerMode != "local_runner" ||
		export.DeliverySummary.CloudStatus != "blocked" ||
		export.DeliverySummary.CloudReadinessGate != "blocked" ||
		export.DeliverySummary.RecommendedNextAction == "" {
		t.Fatalf("delivery summary = %#v", export.DeliverySummary)
	}
	if !equalAuditStringSlices(export.DeliverySummary.PriorityOrder, webAuditDeliveryPriorityOrder()) {
		t.Fatalf("delivery priority order = %#v", export.DeliverySummary.PriorityOrder)
	}
	if export.DiffSummary[0]["blocked_reason"] != "sensitive content" || export.DiffSummary[0]["truncated"] != true {
		t.Fatalf("diff summary metadata missing: %#v", export.DiffSummary)
	}
	if runnerPlan, _ := export.FinalReport["runner_plan"].(map[string]any); runnerPlan["execution_mode"] != "local_runner" {
		t.Fatalf("runner plan missing from export: %#v", export.FinalReport)
	}
	cloudRunner, _ := export.FinalReport["cloud_runner"].(map[string]any)
	if cloudRunner["status"] != "blocked" || cloudRunner["readiness_gate"] != "blocked" || cloudRunner["remote_write"] != false || !containsAnyString(cloudRunner["blocked_reasons"], "missing_provider") {
		t.Fatalf("cloud runner audit missing from export: %#v", export.FinalReport)
	}
	triggerEvent, _ := export.FinalReport["trigger_event"].(map[string]any)
	if triggerEvent["id"] != "trigger-1" || triggerEvent["retry"] != true || triggerEvent["original_status"] != "failed" {
		t.Fatalf("trigger event missing from export: %#v", export.FinalReport)
	}
	if policy, _ := export.FinalReport["policy_snapshot"].(map[string]any); len(policy) == 0 {
		t.Fatalf("policy snapshot missing from export: %#v", export.FinalReport)
	}
	if export.Security.RawToolOutputIncluded || export.Security.RawSecretIncluded || !export.Security.Redacted {
		t.Fatalf("security flags unsafe: %#v", export.Security)
	}
	encoded, err := json.Marshal(export)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	text := string(encoded)
	if strings.Contains(text, "SECRET_VALUE_FOR_TEST") {
		t.Fatalf("audit export leaked secret: %s", text)
	}
	if strings.Count(text, "very long output") > 20 {
		t.Fatalf("audit export kept too much raw output: %d", strings.Count(text, "very long output"))
	}
	for _, unsafe := range []string{"credentials.json", "private.key", "../outside.txt", "secret-token.txt", "must not expose", "must not appear"} {
		if strings.Contains(text, unsafe) {
			t.Fatalf("audit export leaked unsafe path value %q: %s", unsafe, text)
		}
	}
}

func TestWebRunValidationEvidenceArtifactEventBuildsSafeSchema(t *testing.T) {
	pr := &pollRequest{
		sessionID: "session-1",
		runID:     "run-1",
		requestID: "request-1",
		metadata: map[string]any{"validation_strategy": map[string]any{"checks": []map[string]any{
			{"id": "secret-scan", "title": "Secret scan", "reason": "baseline"},
			{"id": "frontend-build", "title": "Frontend build", "reason": "heavy"},
		}}},
	}
	events := []map[string]any{
		{"event": "task_run", "data": map[string]any{
			"status": "validating",
			"skipped": []map[string]any{{
				"id":     "frontend-build",
				"title":  "Frontend build",
				"reason": "heavy validation disabled",
			}},
		}},
		{"event": "validation_summary", "data": map[string]any{
			"status": "passed",
			"results": []map[string]any{{
				"id":      "secret-scan",
				"title":   "Secret scan",
				"status":  "passed",
				"command": "secret-scan",
				"summary": "ok secret=SECRET_VALUE_FOR_TEST",
			}},
		}},
	}
	evt := webRunValidationEvidenceArtifactEvent(pr, events)
	data, _ := evt["data"].(map[string]any)
	if data["artifact_type"] != "validation_evidence" || data["run_id"] != "run-1" || data["session_id"] != "session-1" {
		t.Fatalf("validation evidence artifact mismatch: %#v", data)
	}
	if data["status"] != "review" {
		t.Fatalf("validation evidence status = %#v", data["status"])
	}
	recommended, _ := data["recommended"].([]map[string]any)
	executed, _ := data["executed"].([]map[string]any)
	skipped, _ := data["skipped"].([]map[string]any)
	if len(recommended) != 2 || len(executed) != 1 || len(skipped) != 1 {
		t.Fatalf("validation evidence item counts mismatch: %#v", data)
	}
	text := fmt.Sprintf("%#v", data)
	if strings.Contains(text, "SECRET_VALUE_FOR_TEST") {
		t.Fatalf("validation evidence leaked secret: %#v", data)
	}
	if data["next_action"] == "" || data["summary"] == "" {
		t.Fatalf("validation evidence missing summary/action: %#v", data)
	}
}

func TestWebRunValidationEvidenceNextActionNamesFailedCommand(t *testing.T) {
	data := webRunValidationEvidenceData(nil, []map[string]any{{
		"event": "validation_summary",
		"data": map[string]any{
			"status": "failed",
			"results": []map[string]any{{
				"id":      "go-test-short",
				"title":   "Go short tests",
				"status":  "failed",
				"command": "go test -short -count=1 ./...",
				"summary": "unit test failed",
			}},
		},
	}})

	if data["status"] != "failed" {
		t.Fatalf("validation evidence status = %#v", data)
	}
	nextAction, _ := data["next_action"].(string)
	if !strings.Contains(nextAction, "Go short tests") || !strings.Contains(nextAction, "go test -short -count=1 ./...") {
		t.Fatalf("next action should name failed command: %#v", data)
	}
}

func TestWebAuditDeliverySummaryPriorityOrderIncludesCloudHandshake(t *testing.T) {
	export := webAuditExportFromEvents("session-1", "run-1", []types.SessionEvent{{
		SessionID: "session-1",
		ThreadID:  "run-1",
		Type:      types.SessionEventRunReport,
		Data: map[string]any{
			"status": "done",
			"validation": map[string]any{
				"status": "passed",
			},
			"evidence_gate": map[string]any{
				"status": "passed",
			},
			"runner_plan": map[string]any{
				"execution_mode": "local_runner",
			},
			"cloud_runner": map[string]any{
				"status":                "blocked",
				"readiness_gate":        "blocked",
				"handshake_status":      "unavailable",
				"handshake_reason":      "timeout",
				"handshake_next_action": "retry handshake later",
				"remote_write":          false,
			},
		},
	}})

	summary := export.DeliverySummary
	if !equalAuditStringSlices(summary.PriorityOrder, []string{
		"overall_status",
		"blockers",
		"validation",
		"evidence",
		"runner",
		"cloud",
		"handshake",
		"recommended_next_action",
	}) {
		t.Fatalf("priority order = %#v", summary.PriorityOrder)
	}
	if summary.OverallStatus != "ready" || summary.ValidationStatus != "passed" || summary.EvidenceStatus != "passed" {
		t.Fatalf("unexpected summary status: %#v", summary)
	}
	if summary.RunnerMode != "local_runner" || summary.CloudStatus != "blocked" || summary.CloudReadinessGate != "blocked" {
		t.Fatalf("runner/cloud summary missing: %#v", summary)
	}
	if summary.HandshakeStatus != "unavailable" || summary.HandshakeReason != "timeout" || summary.HandshakeNextAction != "retry handshake later" {
		t.Fatalf("handshake summary missing: %#v", summary)
	}
}

func TestWebAuditExportIncludesToolBatchTimelineItem(t *testing.T) {
	export := webAuditExportFromEvents("session-1", "run-1", []types.SessionEvent{{
		SessionID: "session-1",
		ThreadID:  "run-1",
		Type:      types.SessionEventAgentToolBatch,
		Data: map[string]any{
			"summary":                    "tools=2 read_only=1 mutating=1 validation=1 errors=1 bearer local-example-value",
			"status":                     "error",
			"tool_call_count":            2,
			"read_only_tool_call_count":  1,
			"mutating_tool_call_count":   1,
			"validation_tool_call_count": 1,
			"error_count":                1,
			"primary_error_cause":        "permission_denied",
		},
	}})

	if len(export.Timeline) != 1 {
		t.Fatalf("expected one tool batch timeline item, got %#v", export.Timeline)
	}
	item := export.Timeline[0]
	if item["kind"] != "tool_batch" || item["status"] != "error" || item["tool_call_count"] != 2 || item["mutating_tool_call_count"] != 1 {
		t.Fatalf("unexpected tool batch timeline item: %#v", item)
	}
	encoded, err := json.Marshal(export)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if strings.Contains(string(encoded), "local-example-value") {
		t.Fatalf("tool batch export leaked secret-like value: %s", encoded)
	}
}

func TestWebAuditExportCompatibilityKeepsLegacyShapeWithoutNewAuditFields(t *testing.T) {
	export := webAuditExportFromEvents("session-legacy", "run-legacy", []types.SessionEvent{
		{
			SessionID: "session-legacy",
			ThreadID:  "run-legacy",
			Type:      types.SessionEventTaskRun,
			Data: map[string]any{
				"status":  "done",
				"message": "legacy task finished",
			},
		},
		{
			SessionID: "session-legacy",
			ThreadID:  "run-legacy",
			Type:      types.SessionEventRunReport,
			Data: map[string]any{
				"status":  "done",
				"summary": "legacy final report",
				"changed_files": []map[string]any{{
					"path":    "README.md",
					"kind":    "modified",
					"summary": "updated docs",
				}},
			},
		},
		{
			SessionID: "session-legacy",
			ThreadID:  "run-legacy",
			Type:      types.SessionEventRunArtifact,
			Data: map[string]any{
				"artifact_type": "diff_summary",
				"files": []map[string]any{{
					"path":    "README.md",
					"kind":    "modified",
					"summary": "updated docs",
				}},
			},
		},
	})

	if export.SchemaVersion != webAuditExportSchemaVersion || export.SessionID != "session-legacy" || export.RunID != "run-legacy" {
		t.Fatalf("legacy identity changed: %#v", export)
	}
	if export.Summary.Status != "done" || export.Summary.ChangedFiles != 1 || export.Summary.DiffFiles != 1 {
		t.Fatalf("legacy summary fields changed: %#v", export.Summary)
	}
	if len(export.TaskRun) != 1 || export.TaskRun[0].Status != "done" {
		t.Fatalf("legacy task run changed: %#v", export.TaskRun)
	}
	if export.FinalReport["status"] != "done" || export.FinalReport["summary"] != "legacy final report" {
		t.Fatalf("legacy final report changed: %#v", export.FinalReport)
	}
	if len(export.DiffSummary) != 1 || export.DiffSummary[0]["path"] != "README.md" {
		t.Fatalf("legacy diff summary changed: %#v", export.DiffSummary)
	}
	if export.DeliverySummary.OverallStatus != "ready" ||
		export.DeliverySummary.ValidationStatus != "" ||
		export.DeliverySummary.EvidenceStatus != "" ||
		export.DeliverySummary.CloudStatus != "" ||
		export.DeliverySummary.HandshakeStatus != "" ||
		export.DeliverySummary.DiffFiles != 1 ||
		export.DeliverySummary.RecommendedNextAction == "" {
		t.Fatalf("legacy delivery summary incompatible: %#v", export.DeliverySummary)
	}
	if !equalAuditStringSlices(export.DeliverySummary.PriorityOrder, webAuditDeliveryPriorityOrder()) {
		t.Fatalf("legacy delivery priority order missing: %#v", export.DeliverySummary.PriorityOrder)
	}
	encoded, err := json.Marshal(export)
	if err != nil {
		t.Fatalf("marshal legacy export: %v", err)
	}
	var decoded map[string]any
	if err := json.Unmarshal(encoded, &decoded); err != nil {
		t.Fatalf("decode legacy export: %v", err)
	}
	for _, key := range []string{"schema_version", "session_id", "run_id", "summary", "delivery_summary", "task_run", "final_report", "diff_summary", "security"} {
		if _, ok := decoded[key]; !ok {
			t.Fatalf("legacy export missing key %q: %s", key, string(encoded))
		}
	}
}

func equalAuditStringSlices(got, want []string) bool {
	if len(got) != len(want) {
		return false
	}
	for i := range got {
		if got[i] != want[i] {
			return false
		}
	}
	return true
}

func TestAuditExportIncludesRedactedResearchAssessment(t *testing.T) {
	report := webAuditFinalReport(map[string]any{
		"status":  "incomplete",
		"summary": "research incomplete",
		"research_assessment": map[string]any{
			"status":                "incomplete",
			"profile":               "entity_analysis",
			"source_count":          1,
			"sample_count":          5,
			"target_sample_count":   8,
			"missing_deliverables":  []string{"audience"},
			"gaps":                  []string{"仍缺受众证据"},
			"next_action":           "继续读取作品评论",
			"sources":               []string{"https://example.test/account?token=private"},
			"raw_page":              "PRIVATE_PAGE_CONTENT",
			"untrusted_model_claim": "passed",
		},
	})
	assessment := webAuditMap(report["research_assessment"])
	if assessment["status"] != "incomplete" || assessment["sample_count"] != 5 || assessment["target_sample_count"] != 8 {
		t.Fatalf("audit export lost safe research facts: %#v", assessment)
	}
	encoded, err := json.Marshal(report)
	if err != nil {
		t.Fatalf("marshal research audit report: %v", err)
	}
	for _, forbidden := range []string{"token=private", "PRIVATE_PAGE_CONTENT", "untrusted_model_claim", "sources"} {
		if strings.Contains(string(encoded), forbidden) {
			t.Fatalf("audit export leaked forbidden research field %q: %s", forbidden, string(encoded))
		}
	}
}

func TestAuditExportPreservesRetryCount(t *testing.T) {
	for _, want := range []int{0, 1} {
		report := webAuditFinalReport(map[string]any{
			"status":      "done",
			"retry_count": want,
		})
		retries, ok := webFinalReportInt(report["retry_count"])
		if !ok || retries != want {
			t.Fatalf("retry_count %d missing or distorted: %#v", want, report)
		}
	}
}

func TestWebRunDiffSummaryArtifactEventBuildsSafeSchema(t *testing.T) {
	pr := &pollRequest{
		requestID: "req-1",
		runID:     "run-1",
		sessionID: "session-1",
	}
	evt := webRunDiffSummaryArtifactEvent(pr, []map[string]any{
		{
			"path":           "internal/app/app.go",
			"kind":           "modified",
			"summary":        "changed secret=SECRET_VALUE_FOR_TEST",
			"source":         "git_snapshot",
			"truncated":      true,
			"blocked_reason": "sensitive content",
		},
		{
			"path":    "credentials.json",
			"summary": "must not expose sensitive file name",
		},
		{
			"path":    "private.key",
			"summary": "must not expose key file path",
		},
		{
			"path":    "../outside.txt",
			"summary": "must not expose escaping path",
		},
	})
	if evt == nil || evt["event"] != "run_artifact" {
		t.Fatalf("expected run_artifact event, got %#v", evt)
	}
	data, _ := evt["data"].(map[string]any)
	if data["artifact_type"] != "diff_summary" || data["run_id"] != "run-1" || data["session_id"] != "session-1" {
		t.Fatalf("unexpected artifact data: %#v", data)
	}
	files, _ := data["files"].([]map[string]any)
	if len(files) != 1 {
		t.Fatalf("unsafe paths should be dropped, files=%#v", files)
	}
	if files[0]["truncated"] != true || files[0]["blocked_reason"] != "sensitive content" {
		t.Fatalf("file metadata missing: %#v", files[0])
	}
	encoded, err := json.Marshal(evt)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if strings.Contains(string(encoded), "SECRET_VALUE_FOR_TEST") {
		t.Fatalf("diff artifact leaked secret: %s", string(encoded))
	}
	for _, unsafe := range []string{"credentials.json", "private.key", "../outside.txt", "must not expose"} {
		if strings.Contains(string(encoded), unsafe) {
			t.Fatalf("diff artifact leaked unsafe path value %q: %s", unsafe, string(encoded))
		}
	}
}

func TestWebRunUnifiedDiffArtifactEventBuildsSafeSchema(t *testing.T) {
	pr := &pollRequest{
		requestID: "req-1",
		runID:     "run-1",
		sessionID: "session-1",
	}
	evt := webRunUnifiedDiffArtifactEvent(pr, []map[string]any{
		{
			"path":    "internal/app/app.go",
			"source":  "worktree",
			"added":   2,
			"removed": 1,
			"lines": []map[string]any{
				{"type": "meta", "text": "@@ -1 +1 @@"},
				{"type": "remove", "text": "old secret=SECRET_VALUE_FOR_TEST"},
				{"type": "add", "text": "new value"},
				{"type": "unknown", "text": "ignored"},
			},
		},
		{
			"path":           "../outside.txt",
			"blocked_reason": "path escaped workspace",
			"lines":          []map[string]any{{"type": "add", "text": "must not appear"}},
		},
		{
			"path":  "credentials.json",
			"lines": []map[string]any{{"type": "add", "text": "must not expose"}},
		},
		{
			"path":  "private.key",
			"lines": []map[string]any{{"type": "add", "text": "must not expose key file"}},
		},
		{
			"path":           "binary.bin",
			"blocked_reason": "binary file",
			"truncated":      true,
		},
	})
	if evt == nil || evt["event"] != "run_artifact" {
		t.Fatalf("expected run_artifact event, got %#v", evt)
	}
	data, _ := evt["data"].(map[string]any)
	if data["artifact_type"] != "unified_diff" || data["run_id"] != "run-1" || data["session_id"] != "session-1" {
		t.Fatalf("unexpected artifact data: %#v", data)
	}
	files, _ := data["files"].([]map[string]any)
	if len(files) != 2 {
		t.Fatalf("unsafe path should be dropped, files=%#v", files)
	}
	lines, _ := files[0]["lines"].([]map[string]any)
	if len(lines) != 3 {
		t.Fatalf("unexpected sanitized lines: %#v", lines)
	}
	if lines[1]["text"] == "old secret=SECRET_VALUE_FOR_TEST" {
		t.Fatalf("line leaked secret: %#v", lines)
	}
	if files[1]["blocked_reason"] != "binary file" || files[1]["truncated"] != true {
		t.Fatalf("blocked file metadata missing: %#v", files[1])
	}
	encoded, err := json.Marshal(evt)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	text := string(encoded)
	for _, unsafe := range []string{"SECRET_VALUE_FOR_TEST", "../outside.txt", "credentials.json", "private.key", "must not appear", "must not expose"} {
		if strings.Contains(text, unsafe) {
			t.Fatalf("unified diff artifact leaked unsafe value %q: %s", unsafe, text)
		}
	}
}

func TestWebAuditExportFiltersRunID(t *testing.T) {
	events := []types.SessionEvent{
		{SessionID: "session-1", ThreadID: "run-1", Type: types.SessionEventTaskRun, Data: map[string]any{"status": "done"}},
		{SessionID: "session-1", ThreadID: "run-2", Type: types.SessionEventTaskRun, Data: map[string]any{"status": "failed"}},
	}
	export := webAuditExportFromEvents("session-1", "run-1", events)

	if len(export.TaskRun) != 1 || export.TaskRun[0].Status != "done" {
		t.Fatalf("run filter failed: %#v", export.TaskRun)
	}
}

func TestHandleAuditExportRequiresSessionID(t *testing.T) {
	srv := &webServer{app: &App{}}
	req := httptest.NewRequest(http.MethodGet, "/api/audit/export", nil)
	rr := httptest.NewRecorder()

	srv.handleAuditExport(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("status = %d body=%s", rr.Code, rr.Body.String())
	}
}

func TestHandleAuditExportNoDB(t *testing.T) {
	srv := &webServer{app: &App{}}
	req := httptest.NewRequest(http.MethodGet, "/api/audit/export?session_id=s1", nil)
	rr := httptest.NewRecorder()

	srv.handleAuditExport(rr, req)

	if rr.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d body=%s", rr.Code, rr.Body.String())
	}
}

func TestHandleAuditExportIncludesMaintenanceSummary(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()
	auditSession, err := database.CreateSession(nil, "audit-maintenance", "")
	if err != nil {
		t.Fatalf("create audit session: %v", err)
	}
	if _, err := database.AppendSessionEvent(&types.SessionEvent{
		SessionID: auditSession.ID,
		ThreadID:  "run-1",
		Type:      types.SessionEventRunReport,
		Data:      map[string]any{"status": "done", "summary": "finished"},
	}); err != nil {
		t.Fatalf("append report: %v", err)
	}
	staleSession, err := database.CreateSession(nil, "stale", "")
	if err != nil {
		t.Fatalf("create stale session: %v", err)
	}
	if _, err := database.AppendSessionEvent(&types.SessionEvent{
		SessionID: staleSession.ID,
		Type:      types.SessionEventAgentToolResult,
		Data:      map[string]any{"summary": "old low value"},
		CreatedAt: time.Now().Add(-40 * 24 * time.Hour),
	}); err != nil {
		t.Fatalf("append stale event: %v", err)
	}
	if _, err := database.RunMaintenance(db.MaintenanceOptions{RetentionDays: 30}); err != nil {
		t.Fatalf("run maintenance: %v", err)
	}

	srv := &webServer{app: &App{DB: database}}
	req := httptest.NewRequest(http.MethodGet, "/api/audit/export?session_id="+auditSession.ID+"&run_id=run-1", nil)
	rr := httptest.NewRecorder()
	srv.handleAuditExport(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d body=%s", rr.Code, rr.Body.String())
	}
	var got struct {
		OK     bool           `json:"ok"`
		Export webAuditExport `json:"export"`
	}
	if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !got.OK || !got.Export.MaintenanceSummary.Available {
		t.Fatalf("maintenance summary missing: %#v", got.Export.MaintenanceSummary)
	}
	if n, ok := webFinalReportInt64(got.Export.MaintenanceSummary.Preview["old_low_value_events"]); !ok || n != 0 {
		t.Fatalf("maintenance preview should reflect post-cleanup state: %#v", got.Export.MaintenanceSummary.Preview)
	}
	if len(got.Export.MaintenanceSummary.Recent) == 0 || !strings.Contains(fmt.Sprint(got.Export.MaintenanceSummary.Recent[0]["summary"]), "deleted_events=1") {
		t.Fatalf("recent maintenance result missing: %#v", got.Export.MaintenanceSummary.Recent)
	}
	encoded, err := json.Marshal(got)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	text := string(encoded)
	for _, unsafe := range []string{"alaric.db", ".alaric", "SECRET_VALUE_FOR_TEST"} {
		if strings.Contains(text, unsafe) {
			t.Fatalf("maintenance audit leaked unsafe value %q: %s", unsafe, text)
		}
	}
}

func TestHandleAuditExportIncludesPermissionAuditSummary(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()
	session, err := database.CreateSession(nil, "audit-permission", "")
	if err != nil {
		t.Fatalf("create session: %v", err)
	}
	if _, err := database.AppendSessionEvent(&types.SessionEvent{
		SessionID: session.ID,
		ThreadID:  "run-1",
		Type:      types.SessionEventRunReport,
		Data:      map[string]any{"status": "done", "summary": "finished"},
	}); err != nil {
		t.Fatalf("append report: %v", err)
	}

	engine := permission.NewEngine(types.ModeDefault)
	engine.AddRules(permission.SafeGitRules())
	engine.Check("bash", "git status --short "+"token"+"=demo-value", types.ToolContext{SessionID: session.ID, CallID: "call-1"})
	engine.Check("web_fetch", "https://example.test/?api_"+"key=demo-value", types.ToolContext{SessionID: session.ID, CallID: "call-2"})
	engine.Check("bash", "git log --oneline -1", types.ToolContext{SessionID: "other-session", CallID: "other-call"})

	srv := &webServer{app: &App{DB: database, PermissionEngine: engine}}
	req := httptest.NewRequest(http.MethodGet, "/api/audit/export?session_id="+session.ID+"&run_id=run-1", nil)
	rr := httptest.NewRecorder()
	srv.handleAuditExport(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d body=%s", rr.Code, rr.Body.String())
	}
	var got struct {
		OK     bool           `json:"ok"`
		Export webAuditExport `json:"export"`
	}
	if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
		t.Fatalf("decode: %v", err)
	}
	audit := got.Export.Security.PermissionAudit
	if !got.OK || audit == nil || !audit.Enabled || audit.Count != 2 || len(audit.Recent) != 2 {
		t.Fatalf("permission audit missing from export: %#v", got.Export.Security)
	}
	if audit.Replay.CheckedCount != 2 || audit.Replay.DriftCount != 0 || len(audit.Replay.Recent) != 2 {
		t.Fatalf("permission audit replay missing from export: %#v", audit.Replay)
	}
	coverage := map[string]webPermissionAuditBoundaryCoverage{}
	for _, item := range audit.BoundaryCoverage {
		coverage[item.Boundary] = item
	}
	if coverage["bash"].RecentCount != 1 || coverage["network"].RecentCount != 1 || coverage["git"].RecentCount != 1 {
		t.Fatalf("permission audit boundary coverage missing: %#v", audit.BoundaryCoverage)
	}
	joinedInputs := audit.Recent[0].Input + " " + audit.Recent[1].Input
	if !strings.Contains(joinedInputs, "<redacted>") {
		t.Fatalf("permission audit export should keep redacted input markers: %#v", audit.Recent)
	}
	encoded, err := json.Marshal(got)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	text := string(encoded)
	if strings.Contains(text, "demo-value") {
		t.Fatalf("permission audit export leaked raw sensitive fixture value: %s", text)
	}
	if strings.Contains(text, "other-call") || strings.Contains(text, "git log --oneline -1") {
		t.Fatalf("permission audit export included another session's audit record: %s", text)
	}
	if len(engine.AuditTrail()) != 3 {
		t.Fatalf("permission audit export replay should not append audit records")
	}
}

func TestHandleAuditExportReturnsRunAuditPackage(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()
	session, err := database.CreateSession(nil, "audit", "")
	if err != nil {
		t.Fatalf("create session: %v", err)
	}
	if _, err := database.AppendSessionEvent(&types.SessionEvent{
		SessionID: session.ID,
		ThreadID:  "run-1",
		Type:      types.SessionEventTaskRun,
		Data:      map[string]any{"status": "planning", "message": "start"},
	}); err != nil {
		t.Fatalf("append task event: %v", err)
	}
	if _, err := database.AppendSessionEvent(&types.SessionEvent{
		SessionID: session.ID,
		ThreadID:  "run-1",
		Type:      types.SessionEventRunReport,
		Data: map[string]any{
			"status":  "done",
			"summary": "completed with secret=SECRET_VALUE_FOR_TEST",
			"validation": map[string]any{
				"status": "passed",
			},
			"evidence_gate": map[string]any{"status": "passed"},
			"runner_plan": map[string]any{
				"target_kind":                 "local",
				"execution_mode":              "legacy_harness",
				"fallback_to":                 "web_harness",
				"fallback_reason":             "runner_execution_not_enabled",
				"environment_package_version": 1,
			},
			"cloud_runner": map[string]any{
				"status":                "blocked",
				"readiness_gate":        "blocked",
				"missing":               []string{"missing_provider"},
				"blocked_reasons":       []string{"missing_provider"},
				"next_action":           "complete cloud runner metadata",
				"handshake_status":      "unavailable",
				"handshake_reason":      "timeout",
				"handshake_message":     "provider handshake timed out",
				"handshake_next_action": "retry handshake later",
				"remote_write":          false,
			},
		},
	}); err != nil {
		t.Fatalf("append report event: %v", err)
	}
	if _, err := database.AppendSessionEvent(&types.SessionEvent{
		SessionID: session.ID,
		ThreadID:  "run-1",
		Type:      types.SessionEventRunArtifact,
		Data: map[string]any{
			"artifact_type": "timeline",
			"items": []map[string]any{{
				"kind":       "tool_result",
				"name":       "shell",
				"status":     "passed",
				"summary":    "test completed",
				"raw_output": "FULL_COMMAND_OUTPUT_SHOULD_NOT_APPEAR secret=SECRET_VALUE_FOR_TEST",
			}},
		},
	}); err != nil {
		t.Fatalf("append timeline event: %v", err)
	}
	if _, err := database.AppendSessionEvent(&types.SessionEvent{
		SessionID: session.ID,
		ThreadID:  "run-1",
		Type:      types.SessionEventRunArtifact,
		Data: map[string]any{
			"artifact_type": "diff_summary",
			"files": []map[string]any{{
				"path":      "internal/app/app.go",
				"kind":      "modified",
				"summary":   "changed",
				"source":    "git_snapshot",
				"full_diff": "FULL_DIFF_SHOULD_NOT_APPEAR secret=SECRET_VALUE_FOR_TEST",
				"lines":     []string{"+FULL_DIFF_LINE_SHOULD_NOT_APPEAR"},
			}},
		},
	}); err != nil {
		t.Fatalf("append diff event: %v", err)
	}
	if _, err := database.AppendSessionEvent(&types.SessionEvent{
		SessionID: session.ID,
		ThreadID:  "run-2",
		Type:      types.SessionEventTaskRun,
		Data:      map[string]any{"status": "failed"},
	}); err != nil {
		t.Fatalf("append other run event: %v", err)
	}

	srv := &webServer{app: &App{DB: database}}
	req := httptest.NewRequest(http.MethodGet, "/api/audit/export?session_id="+session.ID+"&run_id=run-1", nil)
	rr := httptest.NewRecorder()

	srv.handleAuditExport(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d body=%s", rr.Code, rr.Body.String())
	}
	var got struct {
		OK     bool           `json:"ok"`
		Count  int            `json:"count"`
		Export webAuditExport `json:"export"`
	}
	if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !got.OK || got.Count != 4 || got.Export.RunID != "run-1" || got.Export.Summary.Status != "done" {
		t.Fatalf("unexpected response: %#v", got)
	}
	if got.Export.Summary.ValidationStatus != "passed" || len(got.Export.FinalReport) == 0 || len(got.Export.DiffSummary) != 1 {
		t.Fatalf("audit export lost compatible fields: %#v", got.Export)
	}
	if got.Export.DeliverySummary.OverallStatus != "ready" ||
		got.Export.DeliverySummary.ValidationStatus != "passed" ||
		got.Export.DeliverySummary.RunnerMode != "legacy_harness" ||
		got.Export.DeliverySummary.FallbackTo != "web_harness" ||
		got.Export.DeliverySummary.FallbackReason != "runner_execution_not_enabled" ||
		got.Export.DeliverySummary.CloudStatus != "blocked" ||
		got.Export.DeliverySummary.CloudReadinessGate != "blocked" ||
		got.Export.DeliverySummary.HandshakeStatus != "unavailable" ||
		got.Export.DeliverySummary.HandshakeReason != "timeout" ||
		got.Export.DeliverySummary.HandshakeNextAction != "retry handshake later" ||
		got.Export.DeliverySummary.DiffFiles != 1 {
		t.Fatalf("delivery summary missing from download: %#v", got.Export.DeliverySummary)
	}
	if !equalAuditStringSlices(got.Export.DeliverySummary.PriorityOrder, webAuditDeliveryPriorityOrder()) {
		t.Fatalf("delivery priority order missing from download: %#v", got.Export.DeliverySummary.PriorityOrder)
	}
	runnerPlan, _ := got.Export.FinalReport["runner_plan"].(map[string]any)
	if runnerPlan["fallback_to"] != "web_harness" || runnerPlan["fallback_reason"] != "runner_execution_not_enabled" {
		t.Fatalf("runner fallback missing from final report: %#v", got.Export.FinalReport)
	}
	cloudRunner, _ := got.Export.FinalReport["cloud_runner"].(map[string]any)
	if cloudRunner["status"] != "blocked" || cloudRunner["readiness_gate"] != "blocked" || cloudRunner["handshake_status"] != "unavailable" || cloudRunner["handshake_reason"] != "timeout" || cloudRunner["handshake_next_action"] != "retry handshake later" || cloudRunner["remote_write"] != false {
		t.Fatalf("cloud handshake missing from final report: %#v", got.Export.FinalReport)
	}
	encoded, err := json.Marshal(got)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	text := string(encoded)
	for _, unsafe := range []string{
		"SECRET_VALUE_FOR_TEST",
		"FULL_COMMAND_OUTPUT_SHOULD_NOT_APPEAR",
		"FULL_DIFF_SHOULD_NOT_APPEAR",
		"FULL_DIFF_LINE_SHOULD_NOT_APPEAR",
		"raw_output",
		"full_diff",
	} {
		if strings.Contains(text, unsafe) {
			t.Fatalf("audit response leaked unsafe value %q: %s", unsafe, text)
		}
	}
	if strings.Contains(text, "SECRET_VALUE_FOR_TEST") {
		t.Fatalf("audit response leaked secret fixture: %s", text)
	}
}
