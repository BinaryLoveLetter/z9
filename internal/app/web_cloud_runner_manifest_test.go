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

func TestWebCloudRunnerManifestScrubsValidationCommands(t *testing.T) {
	commandSecret := strings.Join([]string{"sk", "cloudmanifest123456"}, "-")
	labelSecret := strings.Join([]string{"ghp", "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"}, "_")
	sourceSecret := "source_token=" + strings.Repeat("b", 20)
	manifest := &webCloudRunnerDryRunManifest{
		ValidationCommands: []webCloudRunnerManifestCommand{{
			Category: "test",
			Label:    "Release " + labelSecret,
			Command:  "echo api_key=" + commandSecret,
			Source:   sourceSecret,
		}},
	}
	manifest.ValidationCommands = webCloudRunnerSafeManifestCommands(manifest.ValidationCommands)

	if len(manifest.ValidationCommands) != 1 {
		t.Fatalf("validation command missing after scrub: %#v", manifest.ValidationCommands)
	}
	command := manifest.ValidationCommands[0]
	if command.Command != "echo api_key=<redacted>" {
		t.Fatalf("validation command not scrubbed: %#v", command)
	}
	text := fmt.Sprintf("%#v", webCloudRunnerManifestAuditMap(manifest))
	for _, forbidden := range []string{commandSecret, labelSecret, sourceSecret} {
		if strings.Contains(text, forbidden) {
			t.Fatalf("manifest audit leaked validation command metadata %q in %s", forbidden, text)
		}
	}
	if !strings.Contains(text, "api_key=<redacted>") {
		t.Fatalf("manifest audit should retain redacted command summary: %s", text)
	}
}

func TestWebCloudRunnerManifestAuditFromAnyPreservesScrubbedValidationCommands(t *testing.T) {
	commandSecret := strings.Join([]string{"sk", "cloudfromany123456"}, "-")
	labelSecret := strings.Join([]string{"ghp", "ZYXWVUTSRQPONMLKJIHGFEDCBA9876543210"}, "_")
	sourceSecret := "source_token=" + strings.Repeat("c", 20)
	audit := webCloudRunnerManifestAuditFromAny(map[string]any{
		"schema_version": 1,
		"mode":           "dry_run",
		"runner_kind":    "cloud",
		"remote_write":   false,
		"no_upload":      true,
		"validation_commands": []any{map[string]any{
			"category": "release",
			"label":    "Release " + labelSecret,
			"command":  "echo api_key=" + commandSecret,
			"source":   sourceSecret,
		}},
	})

	commands, _ := audit["validation_commands"].([]webCloudRunnerManifestCommand)
	if len(commands) != 1 {
		t.Fatalf("validation commands missing from manifest audit: %#v", audit)
	}
	if commands[0].Command != "echo api_key=<redacted>" {
		t.Fatalf("validation command not scrubbed: %#v", commands[0])
	}
	text := fmt.Sprintf("%#v", audit)
	for _, forbidden := range []string{commandSecret, labelSecret, sourceSecret} {
		if strings.Contains(text, forbidden) {
			t.Fatalf("manifest audit leaked validation command metadata %q in %s", forbidden, text)
		}
	}
	if !strings.Contains(text, "api_key=<redacted>") {
		t.Fatalf("manifest audit should retain redacted command summary: %s", text)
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
	envelope, _ := audit["provider_request_envelope"].(map[string]any)
	if envelope["status"] != "review" || envelope["no_upload"] != true || envelope["remote_write"] != false {
		t.Fatalf("provider request envelope should require handshake review and remain no-upload: %#v", envelope)
	}
	if envelope["endpoint_host"] != "cloud.example.invalid" || envelope["manifest_status"] != "dry_run_only" || envelope["approval_preview_status"] != "ready_for_manual_approval" {
		t.Fatalf("provider request envelope should expose only safe summary fields: %#v", envelope)
	}
	if !containsAnyString(envelope["blocked_reasons"], "handshake_health_missing") {
		t.Fatalf("provider request envelope should require handshake health before ready: %#v", envelope)
	}
	if _, ok := envelope["endpoint"]; ok {
		t.Fatalf("provider request envelope must not include full endpoint: %#v", envelope)
	}
}

func TestWebCloudRunnerProviderRequestEnvelopeReadyAfterHandshake(t *testing.T) {
	dir := t.TempDir()
	mustWriteCloudManifestTestFile(t, dir, "README.md", []byte("# test\n"))
	plan := buildWebCapabilityPlan(webCapabilityPlanContext{
		message:    "preview cloud runner package",
		workingDir: dir,
		gitSummary: webGitSummary{Branch: "main", DirtyFiles: 1},
		cloudRunner: config.CloudRunnerConfig{
			Enabled:           true,
			Provider:          "alaric-cloud",
			Endpoint:          "https://cloud.example.invalid",
			WorkspaceTemplate: "go-ci",
			Timeout:           "20m",
			NetworkPolicy:     config.CloudNetworkPolicyRestricted,
		},
	})
	plan.CloudRunner.Handshake = &config.CloudRunnerHandshakeResult{Status: "ready", Reason: "ok", RemoteWrite: false}

	audit := webCloudRunnerPlanAuditMap(plan.CloudRunner)
	envelope, _ := audit["provider_request_envelope"].(map[string]any)
	if envelope["status"] != "ready" || envelope["handshake_health_status"] != "ready" || envelope["no_upload"] != true || envelope["remote_write"] != false {
		t.Fatalf("provider request envelope should be ready only after safe handshake summary: %#v", envelope)
	}
	if reasons := webAuditStringList(envelope["blocked_reasons"], webAuditValidationLimit, 160); len(reasons) > 0 {
		t.Fatalf("ready provider request envelope should not have blocked reasons: %#v", envelope)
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
	if envelope := webAuditMap(cloud["provider_request_envelope"]); envelope["status"] != "blocked" || envelope["no_upload"] != true {
		t.Fatalf("final report cloud provider request envelope missing: %#v", cloud)
	}
	if export.DeliverySummary.CloudRequestEnvelopeStatus != "blocked" {
		t.Fatalf("delivery summary missing cloud request envelope status: %#v", export.DeliverySummary)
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

func TestWebCloudRunnerProviderRequestEnvelopeDenyByDefault(t *testing.T) {
	blocked := webCloudRunnerPlanAuditMap(webCloudRunnerPlan{
		TargetKind:    "cloud",
		ExecutionMode: "dry_run",
		Status:        "blocked",
		RemoteWrite:   true,
		Endpoint:      "https://user:secret@cloud.example.invalid/path?token=hidden#frag",
		NextAction:    "fix cloud runner metadata",
	})
	envelope, _ := blocked["provider_request_envelope"].(map[string]any)
	if envelope["status"] != "blocked" || envelope["no_upload"] != false || envelope["remote_write"] != true {
		t.Fatalf("provider request envelope should deny by default: %#v", envelope)
	}
	for _, want := range []string{"no_upload_not_confirmed", "remote_write_requested", "adapter_readiness_not_ready", "approval_preview_not_ready"} {
		if !containsAnyString(envelope["blocked_reasons"], want) {
			t.Fatalf("provider request envelope missing blocked reason %q: %#v", want, envelope)
		}
	}
	if envelope["endpoint_host"] != "cloud.example.invalid" {
		t.Fatalf("provider request envelope should keep only endpoint host: %#v", envelope)
	}
	text := fmt.Sprintf("%#v", envelope)
	for _, forbidden := range []string{"user:secret", "token=hidden", "/path", "#frag"} {
		if strings.Contains(text, forbidden) {
			t.Fatalf("provider request envelope leaked endpoint detail %q in %s", forbidden, text)
		}
	}
}

func TestWebCloudRunnerProviderRequestEnvelopeFixtureMatrix(t *testing.T) {
	tests := []struct {
		name            string
		mutate          func(webCloudRunnerPlan) webCloudRunnerPlan
		wantStatus      string
		wantNoUpload    bool
		wantRemoteWrite bool
		wantReasons     []string
		wantHost        string
		forbidden       []string
	}{
		{
			name:            "ready_envelope",
			mutate:          func(plan webCloudRunnerPlan) webCloudRunnerPlan { return plan },
			wantStatus:      "ready",
			wantNoUpload:    true,
			wantRemoteWrite: false,
			wantHost:        "cloud.example.invalid",
		},
		{
			name: "review_missing_handshake",
			mutate: func(plan webCloudRunnerPlan) webCloudRunnerPlan {
				plan.Handshake = nil
				return plan
			},
			wantStatus:      "review",
			wantNoUpload:    true,
			wantRemoteWrite: false,
			wantReasons:     []string{"handshake_health_missing"},
			wantHost:        "cloud.example.invalid",
		},
		{
			name: "blocked_handshake_credential",
			mutate: func(plan webCloudRunnerPlan) webCloudRunnerPlan {
				plan.Handshake = &config.CloudRunnerHandshakeResult{Status: "unavailable", Reason: "auth_missing", RemoteWrite: false}
				return plan
			},
			wantStatus:      "blocked",
			wantNoUpload:    true,
			wantRemoteWrite: false,
			wantReasons:     []string{"handshake_health_blocked", "handshake_health:credential"},
			wantHost:        "cloud.example.invalid",
		},
		{
			name: "blocked_approval_preview",
			mutate: func(plan webCloudRunnerPlan) webCloudRunnerPlan {
				plan.Manifest = nil
				return plan
			},
			wantStatus:      "blocked",
			wantNoUpload:    true,
			wantRemoteWrite: false,
			wantReasons:     []string{"approval_preview_not_ready", "manifest_missing"},
			wantHost:        "cloud.example.invalid",
		},
		{
			name: "blocked_remote_write",
			mutate: func(plan webCloudRunnerPlan) webCloudRunnerPlan {
				plan.RemoteWrite = true
				return plan
			},
			wantStatus:      "blocked",
			wantNoUpload:    false,
			wantRemoteWrite: true,
			wantReasons:     []string{"no_upload_not_confirmed", "remote_write_requested"},
			wantHost:        "cloud.example.invalid",
		},
		{
			name: "not_configured",
			mutate: func(plan webCloudRunnerPlan) webCloudRunnerPlan {
				return webCloudRunnerPlanForConfig(config.CloudRunnerConfig{})
			},
			wantStatus:      "blocked",
			wantNoUpload:    true,
			wantRemoteWrite: false,
			wantReasons:     []string{"missing_provider", "missing_endpoint_host", "manifest_missing", "approval_preview_not_ready"},
		},
		{
			name: "endpoint_sanitized",
			mutate: func(plan webCloudRunnerPlan) webCloudRunnerPlan {
				plan.Endpoint = "https://user:secret@cloud.example.invalid/path?token=hidden#frag"
				return plan
			},
			wantStatus:      "ready",
			wantNoUpload:    true,
			wantRemoteWrite: false,
			wantHost:        "cloud.example.invalid",
			forbidden:       []string{"user:secret", "token=hidden", "/path", "#frag"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			plan := tt.mutate(webCloudRunnerProviderRequestEnvelopeFixturePlan(t))
			audit := webCloudRunnerPlanAuditMap(plan)
			envelope, _ := audit["provider_request_envelope"].(map[string]any)
			if envelope["status"] != tt.wantStatus || envelope["no_upload"] != tt.wantNoUpload || envelope["remote_write"] != tt.wantRemoteWrite {
				t.Fatalf("provider request envelope matrix mismatch: %#v", envelope)
			}
			if tt.wantHost != "" && envelope["endpoint_host"] != tt.wantHost {
				t.Fatalf("provider request envelope host mismatch: %#v", envelope)
			}
			if _, ok := envelope["endpoint"]; ok {
				t.Fatalf("provider request envelope must not include full endpoint: %#v", envelope)
			}
			for _, want := range tt.wantReasons {
				if !containsAnyString(envelope["blocked_reasons"], want) {
					t.Fatalf("provider request envelope missing blocked reason %q: %#v", want, envelope)
				}
			}
			text := fmt.Sprintf("%#v", envelope)
			for _, forbidden := range tt.forbidden {
				if strings.Contains(text, forbidden) {
					t.Fatalf("provider request envelope leaked endpoint detail %q in %s", forbidden, text)
				}
			}
		})
	}
}

func webCloudRunnerProviderRequestEnvelopeFixturePlan(t *testing.T) webCloudRunnerPlan {
	t.Helper()
	dir := t.TempDir()
	mustWriteCloudManifestTestFile(t, dir, "README.md", []byte("# test\n"))
	plan := buildWebCapabilityPlan(webCapabilityPlanContext{
		message:    "preview cloud runner package",
		workingDir: dir,
		gitSummary: webGitSummary{Branch: "main", DirtyFiles: 1},
		cloudRunner: config.CloudRunnerConfig{
			Enabled:           true,
			Provider:          "alaric-cloud",
			Endpoint:          "https://cloud.example.invalid",
			WorkspaceTemplate: "go-ci",
			Timeout:           "20m",
			NetworkPolicy:     config.CloudNetworkPolicyRestricted,
		},
	})
	plan.CloudRunner.Handshake = &config.CloudRunnerHandshakeResult{Status: "ready", Reason: "ok", RemoteWrite: false}
	return plan.CloudRunner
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
