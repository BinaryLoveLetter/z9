package app

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alaric-ai/alaric/internal/commands"
)

func TestHandleSessionRevertPlanMissingReportReturnsUnavailable(t *testing.T) {
	workingDir := t.TempDir()
	srv := &webServer{app: &App{CommandServices: &commands.ServiceContext{WorkingDir: workingDir}}}

	req := httptest.NewRequest(http.MethodGet, "/api/session/revert-plan", nil)
	rr := httptest.NewRecorder()
	srv.handleSessionRevertPlan(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d body=%s", rr.Code, rr.Body.String())
	}
	var got webSessionRevertPlanReport
	if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
		t.Fatalf("decode revert plan: %v", err)
	}
	if got.Status != "unavailable" || got.FailureCategory != "input_missing" {
		t.Fatalf("unexpected unavailable report: %#v", got)
	}
	if !got.SensitivePolicy.ReadOnly || got.RevertPlan.ExecutesRevert || got.RevertPlan.DestructiveCommandGenerated {
		t.Fatalf("missing read-only policy: %#v", got)
	}
}

func TestHandleSessionRevertPlanReadsSanitizedReport(t *testing.T) {
	workingDir := t.TempDir()
	reportDir := filepath.Join(workingDir, ".alaric", "snapshots")
	if err := os.MkdirAll(reportDir, 0o755); err != nil {
		t.Fatalf("mkdir report dir: %v", err)
	}
	report := `{
  "schema_version": 1,
  "generated_at": "2026-06-29T00:00:00Z",
  "status": "ready_for_review",
  "failure_category": "none",
  "output_path": ".alaric/snapshots/revert-plan.json",
  "markdown_path": ".alaric/snapshots/revert-plan.md",
  "snapshot": {
    "available": true,
    "session_id": "session-token=demo-value",
    "worktree_fingerprint": "abc",
    "current_worktree_fingerprint": "abc",
    "fingerprint_match": true
  },
  "worktree": {
    "available": true,
    "total_count": 1,
    "review_group_count": 1,
    "sensitive_path_count": 0,
    "untracked_file_count": 0,
    "files": [{"status": "M", "path": "docs/PLAN.md", "source": "worktree_summary"}]
  },
  "review_plan": {
    "available": true,
    "total_count": 1,
    "group_count": 1,
    "pending_group_count": 0,
    "groups": [{
      "id": "group-01-docs",
      "area": "docs",
      "count": 1,
      "validation_command": "powershell -File scripts/pre-commit-local.ps1 -PlanOnly",
      "sample_files": [{"status": "M", "path": "docs/PLAN.md"}],
      "decision": {"available": true, "decision": "accept", "validation_status": "pass"},
      "destructive_command_generated": true
    }]
  },
  "blocked_reasons": [],
  "revert_plan": {
    "available": true,
    "requires_human_review": true,
    "next_action": "review only",
    "executes_revert": true,
    "destructive_command_generated": true
  },
  "sensitive_policy": {
    "stores_secret_value": true,
    "stores_diff_content": true,
    "stores_file_content": true,
    "stores_full_output": true,
    "stores_audit_input": true,
    "output_git_ignored": false,
    "read_only": false,
    "executes_revert": true,
    "destructive_command_generated": true
  }
}`
	if err := os.WriteFile(filepath.Join(reportDir, "revert-plan.json"), []byte(report), 0o600); err != nil {
		t.Fatalf("write report: %v", err)
	}

	srv := &webServer{app: &App{CommandServices: &commands.ServiceContext{WorkingDir: workingDir}}}
	req := httptest.NewRequest(http.MethodGet, "/api/session/revert-plan", nil)
	rr := httptest.NewRecorder()
	srv.handleSessionRevertPlan(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d body=%s", rr.Code, rr.Body.String())
	}
	body := rr.Body.String()
	if strings.Contains(body, "demo-value") {
		t.Fatalf("revert plan response leaked token-shaped value: %s", body)
	}
	var got webSessionRevertPlanReport
	if err := json.Unmarshal([]byte(body), &got); err != nil {
		t.Fatalf("decode revert plan: %v", err)
	}
	if got.Status != "ready_for_review" || got.ReviewPlan.GroupCount != 1 || len(got.ReviewPlan.Groups) != 1 {
		t.Fatalf("unexpected report: %#v", got)
	}
	if got.Snapshot.SessionID != "session-token=<redacted>" {
		t.Fatalf("session id should be redacted, got %q", got.Snapshot.SessionID)
	}
	if got.RevertPlan.ExecutesRevert || got.RevertPlan.DestructiveCommandGenerated || got.ReviewPlan.Groups[0].DestructiveCommandGenerated {
		t.Fatalf("endpoint must force non-destructive flags: %#v", got)
	}
	if got.SensitivePolicy.StoresSecretValue || got.SensitivePolicy.StoresDiffContent || got.SensitivePolicy.StoresFileContent || got.SensitivePolicy.StoresFullOutput || got.SensitivePolicy.StoresAuditInput || !got.SensitivePolicy.ReadOnly {
		t.Fatalf("endpoint must force read-only sensitive policy: %#v", got.SensitivePolicy)
	}
}

func TestHandleSessionRevertPlanRejectsPost(t *testing.T) {
	srv := &webServer{}
	req := httptest.NewRequest(http.MethodPost, "/api/session/revert-plan", nil)
	rr := httptest.NewRecorder()
	srv.handleSessionRevertPlan(rr, req)
	if rr.Code != http.StatusMethodNotAllowed {
		t.Fatalf("unexpected status: %d body=%s", rr.Code, rr.Body.String())
	}
}
