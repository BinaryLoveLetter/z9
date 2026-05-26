package app

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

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
						"summary": strings.Repeat("ok ", 200),
					}},
				},
				"evidence_gate": webEvidenceGateResult{Status: "passed", Items: []webEvidenceGateItem{{ID: "final_report", Status: "present"}}},
				"changed_files": []map[string]any{{"path": "internal/app/app.go", "kind": "modified", "summary": "changed"}},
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
