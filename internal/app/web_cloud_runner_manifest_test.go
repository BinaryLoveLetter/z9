package app

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alaric-ai/alaric/internal/config"
	"github.com/alaric-ai/alaric/internal/release"
	"github.com/alaric-ai/alaric/internal/types"
)

func TestWebCloudRunnerDryRunManifestDeniesSensitiveFiles(t *testing.T) {
	dir := t.TempDir()
	mustWriteCloudManifestTestFile(t, dir, "main.go", []byte("package main\nfunc main() {}\n"))
	mustWriteCloudManifestTestFile(t, dir, ".env", []byte("SECRET_VALUE_FOR_TEST=do-not-export\n"))
	mustWriteCloudManifestTestFile(t, dir, "id_rsa.pem", []byte("PRIVATE KEY VALUE FOR TEST\n"))
	mustWriteCloudManifestTestFile(t, dir, "config/secret-token.txt", []byte("token value for test\n"))

	manifest := webCloudRunnerDryRunManifestForContext(webCapabilityPlanContext{
		workingDir: dir,
		gitSummary: webGitSummary{Branch: "main", DirtyFiles: 1},
	})

	if manifest == nil || manifest.Mode != "dry_run" || manifest.RunnerKind != "cloud" || manifest.RemoteWrite {
		t.Fatalf("manifest identity mismatch: %#v", manifest)
	}
	if len(manifest.AllowedFiles) != 1 || manifest.AllowedFiles[0].Path != "main.go" {
		t.Fatalf("expected only main.go allowed, got %#v", manifest.AllowedFiles)
	}
	for _, want := range []string{"sensitive_env_path", "sensitive_or_database_file", "sensitive_name"} {
		if !manifestHasDeniedReason(manifest, want) {
			t.Fatalf("manifest missing denied reason %q: %#v", want, manifest.DeniedFiles)
		}
	}
	text := fmt.Sprintf("%#v", webCloudRunnerManifestAuditMap(manifest))
	for _, forbidden := range []string{"do-not-export", "PRIVATE KEY VALUE", "token value for test"} {
		if strings.Contains(text, forbidden) {
			t.Fatalf("manifest audit leaked file content %q in %s", forbidden, text)
		}
	}
	if !strings.Contains(text, "sensitive_env_path") {
		t.Fatalf("manifest audit should include deny reason summary: %s", text)
	}
}

func TestWebCloudRunnerPlanAuditIncludesDryRunManifest(t *testing.T) {
	dir := t.TempDir()
	mustWriteCloudManifestTestFile(t, dir, "README.md", []byte("# test\n"))
	plan := buildWebCapabilityPlan(webCapabilityPlanContext{
		message:    "preview cloud runner package",
		workingDir: dir,
		gitSummary: webGitSummary{Branch: "main", DirtyFiles: 2},
		cloudRunner: config.CloudRunnerConfig{
			Enabled:           true,
			Provider:          "alaric-cloud",
			Endpoint:          "https://cloud.example.invalid",
			WorkspaceTemplate: "go-ci",
			Timeout:           "20m",
			NetworkPolicy:     config.CloudNetworkPolicyRestricted,
		},
	})

	audit := webCloudRunnerPlanAuditMap(plan.CloudRunner)

	if audit["package_manifest_status"] != "dry_run_only" || audit["package_manifest_no_upload"] != true {
		t.Fatalf("manifest status missing from cloud audit: %#v", audit)
	}
	manifest, _ := audit["manifest"].(map[string]any)
	if manifest["mode"] != "dry_run" || manifest["remote_write"] != false || manifest["no_upload"] != true {
		t.Fatalf("manifest audit must remain dry-run/no-upload: %#v", manifest)
	}
	summary, _ := manifest["summary"].(map[string]any)
	if summary["allowed_files"] != 1 || summary["status"] != "dry_run_only" {
		t.Fatalf("manifest summary mismatch: %#v", summary)
	}
	decision, _ := audit["review_decision"].(map[string]any)
	if decision["status"] != "ready" || decision["no_upload_confirmed"] != true || decision["manifest_status"] != "dry_run_only" {
		t.Fatalf("review decision should be ready for manual review with no-upload confirmed: %#v", decision)
	}
	readiness, _ := audit["adapter_readiness"].(map[string]any)
	if readiness["status"] != "ready_for_adapter_design" || readiness["contract_version"] != 1 {
		t.Fatalf("adapter readiness should be ready for design only: %#v", readiness)
	}
	if !containsAnyString(readiness["approval_required"], "remote_write") || !containsAnyString(readiness["required_inputs"], "manual_remote_write_approval") {
		t.Fatalf("adapter readiness should preserve approval requirements: %#v", readiness)
	}
	approval, _ := audit["approval_preview"].(map[string]any)
	if approval["status"] != "ready_for_manual_approval" || approval["preview_only"] != true {
		t.Fatalf("approval preview should be ready but preview-only: %#v", approval)
	}
	if !approvalPreviewHasItem(approval["items"], "workspace_upload") || !approvalPreviewHasItem(approval["items"], "remote_execution") {
		t.Fatalf("approval preview should include provider approval items: %#v", approval)
	}
}

func TestWebAuditExportIncludesCloudManifestSummary(t *testing.T) {
	dir := t.TempDir()
	mustWriteCloudManifestTestFile(t, dir, "README.md", []byte("# test\n"))
	evt := webFinalReportEvent(&pollRequest{
		runID:     "run-1",
		sessionID: "session-1",
		metadata: map[string]any{
			"capability_plan": buildWebCapabilityPlan(webCapabilityPlanContext{
				message:    "preview cloud runner dry-run package",
				workingDir: dir,
				gitSummary: webGitSummary{Branch: "main"},
			}),
		},
	}, "done", release.Checklist{}, 0, "")
	data, _ := evt["data"].(map[string]any)
	export := webAuditExportFromEvents("session-1", "run-1", []types.SessionEvent{{
		Type:      types.SessionEventRunReport,
		SessionID: "session-1",
		ThreadID:  "run-1",
		Data:      data,
	}})

	if export.DeliverySummary.CloudManifestStatus != "dry_run_only" {
		t.Fatalf("delivery summary missing manifest status: %#v", export.DeliverySummary)
	}
	cloud, _ := export.FinalReport["cloud_runner"].(map[string]any)
	if cloud["package_manifest_no_upload"] != true {
		t.Fatalf("final report cloud manifest no-upload missing: %#v", cloud)
	}
	decision, _ := cloud["review_decision"].(map[string]any)
	if decision["status"] != "review" || decision["no_upload_confirmed"] != true {
		t.Fatalf("final report cloud review decision missing: %#v", decision)
	}
	if export.DeliverySummary.CloudReviewStatus != "review" {
		t.Fatalf("delivery summary missing cloud review status: %#v", export.DeliverySummary)
	}
	if export.DeliverySummary.CloudAdapterReadinessStatus != "blocked" {
		t.Fatalf("delivery summary missing cloud adapter readiness status: %#v", export.DeliverySummary)
	}
	if export.DeliverySummary.CloudApprovalPreviewStatus != "blocked" {
		t.Fatalf("delivery summary missing cloud approval preview status: %#v", export.DeliverySummary)
	}
	if approval := webAuditMap(cloud["approval_preview"]); approval["preview_only"] != true {
		t.Fatalf("final report cloud approval preview missing: %#v", cloud)
	}
}

func TestWebCloudRunnerReviewDecisionDenyByDefault(t *testing.T) {
	blocked := webCloudRunnerPlanAuditMap(webCloudRunnerPlan{
		TargetKind:    "cloud",
		ExecutionMode: "dry_run",
		Status:        "blocked",
		RemoteWrite:   true,
		NextAction:    "fix cloud runner metadata",
	})
	decision, _ := blocked["review_decision"].(map[string]any)
	if decision["status"] != "blocked" || decision["no_upload_confirmed"] != false {
		t.Fatalf("blocked decision should deny by default: %#v", decision)
	}
	if !containsAnyString(decision["reasons"], "manifest_missing") || !containsAnyString(decision["reasons"], "remote_write_requested") {
		t.Fatalf("blocked decision missing deny reasons: %#v", decision)
	}

	dir := t.TempDir()
	mustWriteCloudManifestTestFile(t, dir, "main.go", []byte("package main\n"))
	mustWriteCloudManifestTestFile(t, dir, ".env.local", []byte("IGNORED_TEST_VALUE=1\n"))
	plan := buildWebCapabilityPlan(webCapabilityPlanContext{
		message:    "preview cloud runner package",
		workingDir: dir,
		gitSummary: webGitSummary{Branch: "main"},
		cloudRunner: config.CloudRunnerConfig{
			Enabled:           true,
			Provider:          "alaric-cloud",
			Endpoint:          "https://cloud.example.invalid",
			WorkspaceTemplate: "go-ci",
			Timeout:           "20m",
			NetworkPolicy:     config.CloudNetworkPolicyRestricted,
		},
	})
	review, _ := webCloudRunnerPlanAuditMap(plan.CloudRunner)["review_decision"].(map[string]any)
	if review["status"] != "review" || review["no_upload_confirmed"] != true {
		t.Fatalf("denied files should require review without upload: %#v", review)
	}
	if !containsAnyString(review["reasons"], "manifest_denied_files_present") {
		t.Fatalf("review decision missing denied-files reason: %#v", review)
	}
}

func TestWebCloudRunnerAdapterReadinessDenyByDefault(t *testing.T) {
	blocked := webCloudRunnerPlanAuditMap(webCloudRunnerPlan{
		TargetKind:    "cloud",
		ExecutionMode: "dry_run",
		Status:        "blocked",
		RemoteWrite:   true,
		NextAction:    "fix cloud runner metadata",
	})
	readiness, _ := blocked["adapter_readiness"].(map[string]any)
	if readiness["status"] != "blocked" || readiness["contract_version"] != 1 {
		t.Fatalf("adapter readiness should block by default: %#v", readiness)
	}
	for _, want := range []string{"review_decision_not_ready", "manifest_missing", "remote_write_requested", "missing_provider"} {
		if !containsAnyString(readiness["blocked_reasons"], want) {
			t.Fatalf("adapter readiness missing blocked reason %q: %#v", want, readiness)
		}
	}
	if !containsAnyString(readiness["approval_required"], "workspace_upload") || !containsAnyString(readiness["approval_required"], "provider_credentials") {
		t.Fatalf("adapter readiness missing approval requirements: %#v", readiness)
	}

	dir := t.TempDir()
	mustWriteCloudManifestTestFile(t, dir, "main.go", []byte("package main\n"))
	mustWriteCloudManifestTestFile(t, dir, ".env.local", []byte("IGNORED_TEST_VALUE=1\n"))
	plan := buildWebCapabilityPlan(webCapabilityPlanContext{
		message:    "preview cloud runner package",
		workingDir: dir,
		gitSummary: webGitSummary{Branch: "main"},
		cloudRunner: config.CloudRunnerConfig{
			Enabled:           true,
			Provider:          "alaric-cloud",
			Endpoint:          "https://cloud.example.invalid",
			WorkspaceTemplate: "go-ci",
			Timeout:           "20m",
			NetworkPolicy:     config.CloudNetworkPolicyRestricted,
		},
	})
	review, _ := webCloudRunnerPlanAuditMap(plan.CloudRunner)["adapter_readiness"].(map[string]any)
	if review["status"] != "blocked" {
		t.Fatalf("adapter readiness should block when review decision is not ready: %#v", review)
	}
	if !containsAnyString(review["blocked_reasons"], "review_decision_not_ready") || !containsAnyString(review["blocked_reasons"], "manifest_denied_files_present") {
		t.Fatalf("adapter readiness missing review blockers: %#v", review)
	}
}

func TestWebCloudRunnerApprovalPreviewDenyByDefault(t *testing.T) {
	blocked := webCloudRunnerPlanAuditMap(webCloudRunnerPlan{
		TargetKind:    "cloud",
		ExecutionMode: "dry_run",
		Status:        "blocked",
		RemoteWrite:   true,
		NextAction:    "fix cloud runner metadata",
	})
	approval, _ := blocked["approval_preview"].(map[string]any)
	if approval["status"] != "blocked" || approval["preview_only"] != true {
		t.Fatalf("approval preview should block by default and remain preview-only: %#v", approval)
	}
	for _, want := range []string{"adapter_readiness_not_ready", "manifest_missing", "remote_write_requested"} {
		if !containsAnyString(approval["blocked_reasons"], want) {
			t.Fatalf("approval preview missing blocked reason %q: %#v", want, approval)
		}
	}
	if !approvalPreviewHasItem(approval["items"], "workspace_upload") || !approvalPreviewHasItem(approval["items"], "provider_credentials") {
		t.Fatalf("approval preview missing approval items: %#v", approval)
	}

	dir := t.TempDir()
	mustWriteCloudManifestTestFile(t, dir, "main.go", []byte("package main\n"))
	mustWriteCloudManifestTestFile(t, dir, ".env.local", []byte("IGNORED_TEST_VALUE=1\n"))
	plan := buildWebCapabilityPlan(webCapabilityPlanContext{
		message:    "preview cloud runner package",
		workingDir: dir,
		gitSummary: webGitSummary{Branch: "main"},
		cloudRunner: config.CloudRunnerConfig{
			Enabled:           true,
			Provider:          "alaric-cloud",
			Endpoint:          "https://cloud.example.invalid",
			WorkspaceTemplate: "go-ci",
			Timeout:           "20m",
			NetworkPolicy:     config.CloudNetworkPolicyRestricted,
		},
	})
	review, _ := webCloudRunnerPlanAuditMap(plan.CloudRunner)["approval_preview"].(map[string]any)
	if review["status"] != "blocked" {
		t.Fatalf("approval preview should block when adapter readiness is not ready: %#v", review)
	}
	if !containsAnyString(review["blocked_reasons"], "adapter_readiness_not_ready") || !containsAnyString(review["blocked_reasons"], "manifest_denied_files_present") {
		t.Fatalf("approval preview missing adapter blockers: %#v", review)
	}
}

func manifestHasDeniedReason(manifest *webCloudRunnerDryRunManifest, reason string) bool {
	for _, item := range manifest.DeniedFiles {
		if item.Reason == reason {
			return true
		}
	}
	return false
}

func mustWriteCloudManifestTestFile(t *testing.T, root, rel string, data []byte) {
	t.Helper()
	path := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatalf("mkdir %s: %v", rel, err)
	}
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatalf("write %s: %v", rel, err)
	}
}

func approvalPreviewHasItem(raw any, id string) bool {
	for _, item := range webAuditMapList(raw) {
		if item["id"] == id {
			return true
		}
	}
	return false
}
