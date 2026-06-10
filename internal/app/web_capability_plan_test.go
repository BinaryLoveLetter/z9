package app

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/alaric-ai/alaric/internal/config"
	"github.com/alaric-ai/alaric/internal/db"
	"github.com/alaric-ai/alaric/internal/desktop"
	"github.com/alaric-ai/alaric/internal/git"
	"github.com/alaric-ai/alaric/internal/release"
	"github.com/alaric-ai/alaric/internal/runner"
	"github.com/alaric-ai/alaric/internal/types"
)

func TestBuildWebCapabilityPlanForCodeTask(t *testing.T) {
	plan := buildWebCapabilityPlan(webCapabilityPlanContext{
		message:      "请修复登录 bug 并运行测试",
		workingDir:   t.TempDir(),
		gitSummary:   webGitSummary{Branch: "main", DirtyFiles: 2, Files: []webGitFileSummary{{Path: "app.go"}}},
		githubStatus: git.GitHubStatus{State: "no_remote", Message: "Git origin remote is not configured."},
		vision:       types.VisionCapabilities{Enabled: true, Mode: "local_fallback", SupportsImages: false},
		desktop:      desktop.Capabilities{Status: "available", Available: true},
	})

	if plan.TaskKind != string(taskIntentDebug) {
		t.Fatalf("task kind = %s", plan.TaskKind)
	}
	if !toolNeed(plan, "workspace") || toolMode(plan, "workspace") != "read_write" {
		t.Fatalf("workspace tool not planned for write: %#v", plan.Tools)
	}
	if !toolNeed(plan, "shell") || !containsString(plan.Evidence, "validation_summary") || !containsString(plan.Evidence, "git_diff") {
		t.Fatalf("validation/diff evidence missing: %#v", plan)
	}
	if !containsString(plan.Approvals, "file_write_review") || containsString(plan.Approvals, "remote_write_confirm") {
		t.Fatalf("unexpected local write approvals: %#v", plan.Approvals)
	}
}

func TestBuildWebCapabilityPlanForGitHubTaskWarnsWhenUnavailable(t *testing.T) {
	plan := buildWebCapabilityPlan(webCapabilityPlanContext{
		message:      "读取 PR review comment 并检查 CI",
		workingDir:   t.TempDir(),
		gitSummary:   webGitSummary{Branch: "feature", Files: []webGitFileSummary{}},
		githubStatus: git.GitHubStatus{State: "auth_missing", Message: "GitHub CLI is not authenticated."},
		vision:       types.VisionCapabilities{Enabled: true, Mode: "local_fallback"},
		desktop:      desktop.Capabilities{Status: "available", Available: true},
	})

	if !toolNeed(plan, "github") || toolAvailable(plan, "github") {
		t.Fatalf("github tool availability mismatch: %#v", plan.Tools)
	}
	if !containsString(plan.Evidence, "github_status") {
		t.Fatalf("github evidence missing: %#v", plan.Evidence)
	}
	if len(plan.Warnings) == 0 {
		t.Fatal("expected unavailable GitHub warning")
	}
	if !hasDegradation(plan, "github", "auth_missing") {
		t.Fatalf("expected github degradation: %#v", plan.Degradations)
	}
	if !containsString(plan.Approvals, "remote_write_confirm") {
		t.Fatalf("remote write approval missing: %#v", plan.Approvals)
	}
}

func TestBuildWebCapabilityPlanForDesktopAndVisionTask(t *testing.T) {
	plan := buildWebCapabilityPlan(webCapabilityPlanContext{
		message:      "看一下截图里的页面有没有布局问题，然后必要时点击窗口",
		imageCount:   1,
		workingDir:   t.TempDir(),
		gitSummary:   webGitSummary{Branch: "main", Files: []webGitFileSummary{}},
		githubStatus: git.GitHubStatus{State: "available"},
		vision:       types.VisionCapabilities{Enabled: true, Mode: "native", SupportsImages: true},
		desktop:      desktop.Capabilities{Status: "available", Available: true},
	})

	if !toolNeed(plan, "desktop") || !toolNeed(plan, "vision") {
		t.Fatalf("desktop/vision tools not planned: %#v", plan.Tools)
	}
	if !containsString(plan.Approvals, "desktop_input") {
		t.Fatalf("desktop approval missing: %#v", plan.Approvals)
	}
	if !plan.Environment.HasImages {
		t.Fatal("expected image context")
	}
}

func TestBuildWebCapabilityPlanAddsUnifiedDegradations(t *testing.T) {
	plan := buildWebCapabilityPlan(webCapabilityPlanContext{
		message:      "看一下截图并读取 GitHub PR",
		imageCount:   1,
		workingDir:   t.TempDir(),
		gitSummary:   webGitSummary{Branch: "main", Files: []webGitFileSummary{}},
		githubStatus: git.GitHubStatus{State: "gh_missing", Message: "GitHub CLI is not installed."},
		vision:       types.VisionCapabilities{Enabled: false, Status: "missing_provider", SupportsImages: false},
		desktop:      desktop.Capabilities{Status: "desktop unavailable", Available: false, Error: "desktop automation is not available"},
	})

	for _, want := range []struct {
		capability string
		status     string
	}{
		{"github", "gh_missing"},
		{"desktop", "desktop unavailable"},
		{"vision", "missing_provider"},
		{"runner.cloud", "not_configured"},
	} {
		if !hasDegradation(plan, want.capability, want.status) {
			t.Fatalf("missing degradation %s/%s in %#v", want.capability, want.status, plan.Degradations)
		}
	}
	for _, degradation := range plan.Degradations {
		if degradation.Reason == "" || degradation.Impact == "" || degradation.NextAction == "" {
			t.Fatalf("degradation missing display fields: %#v", degradation)
		}
	}
}

func TestBuildWebCapabilityPlanAddsCloudRunnerDryRunDefault(t *testing.T) {
	plan := buildWebCapabilityPlan(webCapabilityPlanContext{
		message:      "运行云端托管任务预览",
		workingDir:   t.TempDir(),
		gitSummary:   webGitSummary{Branch: "main", Files: []webGitFileSummary{}},
		githubStatus: git.GitHubStatus{State: "available"},
		vision:       types.VisionCapabilities{Enabled: true, Mode: "native", SupportsImages: true},
		desktop:      desktop.Capabilities{Status: "available", Available: true},
	})

	if plan.CloudRunner.TargetKind != "cloud" || plan.CloudRunner.ExecutionMode != "dry_run" {
		t.Fatalf("cloud runner plan missing dry-run identity: %#v", plan.CloudRunner)
	}
	if plan.CloudRunner.RemoteWrite {
		t.Fatalf("cloud runner dry-run must not allow remote write: %#v", plan.CloudRunner)
	}
	if plan.CloudRunner.Status != "not_configured" || !containsString(plan.CloudRunner.Missing, "cloud_runner_disabled") {
		t.Fatalf("cloud runner default missing reasons = %#v", plan.CloudRunner)
	}
	if !hasDegradation(plan, "runner.cloud", "not_configured") {
		t.Fatalf("expected runner.cloud degradation: %#v", plan.Degradations)
	}
}

func TestBuildWebCapabilityPlanAddsCloudRunnerDryRunReady(t *testing.T) {
	t.Setenv("ALARIC_CLOUD_TOKEN", "placeholder")
	plan := buildWebCapabilityPlan(webCapabilityPlanContext{
		message:      "运行云端托管任务预览",
		workingDir:   t.TempDir(),
		gitSummary:   webGitSummary{Branch: "main", Files: []webGitFileSummary{}},
		githubStatus: git.GitHubStatus{State: "available"},
		vision:       types.VisionCapabilities{Enabled: true, Mode: "native", SupportsImages: true},
		desktop:      desktop.Capabilities{Status: "available", Available: true},
		cloudRunner: config.CloudRunnerConfig{
			Enabled:           true,
			Provider:          "alaric-cloud",
			Endpoint:          "https://cloud.example.invalid",
			WorkspaceTemplate: "go-ci",
			Timeout:           "20m",
			NetworkPolicy:     config.CloudNetworkPolicyRestricted,
			RequiredEnv:       []string{"ALARIC_CLOUD_TOKEN"},
		},
	})

	if plan.CloudRunner.Status != "dry_run_ready" || plan.CloudRunner.RemoteWrite {
		t.Fatalf("cloud runner dry-run readiness mismatch: %#v", plan.CloudRunner)
	}
	if plan.CloudRunner.Provider != "alaric-cloud" || plan.CloudRunner.PermissionStatus != "required_env_present" {
		t.Fatalf("cloud runner metadata mismatch: %#v", plan.CloudRunner)
	}
	if !plan.CloudRunner.RequiredEnvPresent["ALARIC_CLOUD_TOKEN"] {
		t.Fatalf("cloud runner should record env presence as boolean metadata only: %#v", plan.CloudRunner.RequiredEnvPresent)
	}
	if len(plan.CloudRunner.Missing) != 0 {
		t.Fatalf("cloud runner should not have missing reasons: %#v", plan.CloudRunner.Missing)
	}
	if !hasDegradation(plan, "runner.cloud", "dry_run_ready") {
		t.Fatalf("expected dry-run degradation to keep remote execution unavailable: %#v", plan.Degradations)
	}
}

func TestWebCloudRunnerPlanAuditIncludesHandshakeSummary(t *testing.T) {
	plan := webCloudRunnerPlanForConfig(config.CloudRunnerConfig{
		Enabled:           true,
		Provider:          "alaric-cloud",
		Endpoint:          "https://cloud.example.invalid",
		WorkspaceTemplate: "go-ci",
		Timeout:           "20m",
		NetworkPolicy:     config.CloudNetworkPolicyRestricted,
	})
	plan.Handshake = &config.CloudRunnerHandshakeResult{
		Status:       "unavailable",
		Reason:       "auth_missing",
		Capabilities: []string{"prepare_supported"},
		Message:      "provider rejected placeholder",
		NextAction:   "configure required env names",
		RemoteWrite:  false,
	}

	audit := webCloudRunnerPlanAuditMap(plan)

	if audit["handshake_status"] != "unavailable" || audit["handshake_reason"] != "auth_missing" {
		t.Fatalf("handshake audit fields missing: %#v", audit)
	}
	if !containsAnyString(audit["handshake_capabilities"], "prepare_supported") {
		t.Fatalf("handshake capabilities missing: %#v", audit)
	}
	if audit["remote_write"] != false {
		t.Fatalf("cloud runner audit must remain no-upload/no-run: %#v", audit)
	}
	health, _ := audit["handshake_health"].(map[string]any)
	if health["status"] != "blocked" || health["category"] != "credential" || health["severity"] != "blocked" {
		t.Fatalf("handshake health should classify auth failures: %#v", audit)
	}
	envelope, _ := audit["provider_request_envelope"].(map[string]any)
	if envelope["status"] != "blocked" || envelope["handshake_health_status"] != "blocked" || envelope["no_upload"] != true {
		t.Fatalf("provider request envelope should block credential failures and stay no-upload: %#v", audit)
	}
	if !containsAnyString(envelope["blocked_reasons"], "handshake_health_blocked") {
		t.Fatalf("provider request envelope missing handshake blocker: %#v", envelope)
	}
}

func TestWebCloudRunnerHandshakeHealthMatrix(t *testing.T) {
	tests := []struct {
		name         string
		handshake    *config.CloudRunnerHandshakeResult
		wantStatus   string
		wantCategory string
	}{
		{
			name:         "ready",
			handshake:    &config.CloudRunnerHandshakeResult{Status: "ready", Reason: "ok"},
			wantStatus:   "ready",
			wantCategory: "provider_ready",
		},
		{
			name:         "capacity",
			handshake:    &config.CloudRunnerHandshakeResult{Status: "unavailable", Reason: "capacity_unavailable"},
			wantStatus:   "review",
			wantCategory: "provider_capacity",
		},
		{
			name:         "invalid response",
			handshake:    &config.CloudRunnerHandshakeResult{Status: "unavailable", Reason: "invalid_response"},
			wantStatus:   "blocked",
			wantCategory: "protocol_mismatch",
		},
		{
			name:         "timeout",
			handshake:    &config.CloudRunnerHandshakeResult{Status: "unavailable", Reason: "timeout"},
			wantStatus:   "review",
			wantCategory: "network_timeout",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			plan := webCloudRunnerPlanForConfig(config.CloudRunnerConfig{
				Enabled:           true,
				Provider:          "alaric-cloud",
				Endpoint:          "https://cloud.example.invalid",
				WorkspaceTemplate: "go-ci",
				Timeout:           "20m",
				NetworkPolicy:     config.CloudNetworkPolicyRestricted,
			})
			plan.Handshake = tt.handshake

			audit := webCloudRunnerPlanAuditMap(plan)
			health, _ := audit["handshake_health"].(map[string]any)
			if health["status"] != tt.wantStatus || health["category"] != tt.wantCategory {
				t.Fatalf("handshake health mismatch: %#v", audit)
			}
			if audit["remote_write"] != false {
				t.Fatalf("handshake health must not change no-upload boundary: %#v", audit)
			}
		})
	}
}

func TestWebCloudRunnerHandshakeHealthForBlockedGate(t *testing.T) {
	plan := webCloudRunnerPlanForConfig(config.CloudRunnerConfig{
		Enabled: true,
		Timeout: "20m",
	})

	audit := webCloudRunnerPlanAuditMap(plan)
	health, _ := audit["handshake_health"].(map[string]any)
	if health["status"] != "blocked" || health["category"] != "readiness_gate" {
		t.Fatalf("blocked readiness should produce handshake health: %#v", audit)
	}
	if health["reason"] != "missing_provider" {
		t.Fatalf("handshake health should expose first missing reason only: %#v", health)
	}
}

func TestWebCloudRunnerPlanAuditIncludesRequiredEnvPresence(t *testing.T) {
	t.Setenv("ALARIC_CLOUD_TOKEN", "placeholder")
	plan := webCloudRunnerPlanForConfig(config.CloudRunnerConfig{
		Enabled:           true,
		Provider:          "alaric-cloud",
		Endpoint:          "https://cloud.example.invalid",
		WorkspaceTemplate: "go-ci",
		Timeout:           "20m",
		NetworkPolicy:     config.CloudNetworkPolicyRestricted,
		RequiredEnv:       []string{"ALARIC_CLOUD_TOKEN", "MISSING_CLOUD_TOKEN"},
	})

	audit := webCloudRunnerPlanAuditMap(plan)
	present, _ := audit["required_env_present"].(map[string]any)
	if present["ALARIC_CLOUD_TOKEN"] != true || present["MISSING_CLOUD_TOKEN"] != false {
		t.Fatalf("required env presence should expose only boolean metadata: %#v", audit)
	}
	text, _ := json.Marshal(audit)
	if bytes.Contains(text, []byte("placeholder")) {
		t.Fatalf("required env presence leaked env value: %s", text)
	}
}

func TestWebCloudRunnerPlanAuditFromAnyIncludesHandshakeMap(t *testing.T) {
	audit := webCloudRunnerPlanAuditFromAny(map[string]any{
		"target_kind":  "cloud",
		"remote_write": false,
		"handshake": map[string]any{
			"status":       "blocked",
			"reason":       "capacity_unavailable",
			"capabilities": []any{"artifact_summary_supported"},
			"message":      "capacity unavailable",
			"next_action":  "retry later",
		},
	})

	if audit["handshake_status"] != "blocked" || audit["handshake_reason"] != "capacity_unavailable" {
		t.Fatalf("handshake map not preserved: %#v", audit)
	}
	if !containsAnyString(audit["handshake_capabilities"], "artifact_summary_supported") {
		t.Fatalf("handshake map capabilities missing: %#v", audit)
	}
}

func TestWebFinalReportIncludesCloudRunnerUnavailableAudit(t *testing.T) {
	evt := webFinalReportEvent(&pollRequest{
		runID:     "run-1",
		sessionID: "session-1",
		metadata: map[string]any{
			"capability_plan": buildWebCapabilityPlan(webCapabilityPlanContext{
				message:    "运行 cloud runner dry-run",
				workingDir: t.TempDir(),
			}),
		},
	}, "done", release.Checklist{}, 0, "")
	data, _ := evt["data"].(map[string]any)
	cloudRunner, _ := data["cloud_runner"].(map[string]any)

	if cloudRunner["status"] != "not_configured" || cloudRunner["remote_write"] != false {
		t.Fatalf("final report cloud runner audit mismatch: %#v", cloudRunner)
	}
	if !containsAnyString(cloudRunner["missing"], "cloud_runner_disabled") {
		t.Fatalf("cloud runner missing reason not preserved: %#v", cloudRunner)
	}
}

func TestWebFinalReportIncludesCloudRunnerBlockedReadinessGate(t *testing.T) {
	evt := webFinalReportEvent(&pollRequest{
		runID:     "run-1",
		sessionID: "session-1",
		metadata: map[string]any{
			"capability_plan": buildWebCapabilityPlan(webCapabilityPlanContext{
				message:    "运行 cloud runner dry-run",
				workingDir: t.TempDir(),
				cloudRunner: config.CloudRunnerConfig{
					Enabled: true,
					Timeout: "20m",
				},
			}),
		},
	}, "done", release.Checklist{}, 0, "")
	data, _ := evt["data"].(map[string]any)
	cloudRunner, _ := data["cloud_runner"].(map[string]any)

	if cloudRunner["status"] != "blocked" || cloudRunner["readiness_gate"] != "blocked" {
		t.Fatalf("cloud runner blocked readiness missing: %#v", cloudRunner)
	}
	if !containsAnyString(cloudRunner["blocked_reasons"], "missing_provider") {
		t.Fatalf("cloud runner blocked reasons missing: %#v", cloudRunner)
	}
}

func TestHandleCapabilityPlan(t *testing.T) {
	dir := t.TempDir()
	srv := &webServer{cfg: &config.Config{WorkingDir: dir}}
	body := bytes.NewBufferString(`{"message":"请解释这个函数为什么失败"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/capability/plan", body)
	rr := httptest.NewRecorder()

	srv.handleCapabilityPlan(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d body=%s", rr.Code, rr.Body.String())
	}
	var got struct {
		OK   bool              `json:"ok"`
		Plan webCapabilityPlan `json:"plan"`
	}
	if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !got.OK || got.Plan.Version != 1 || len(got.Plan.Tools) == 0 {
		t.Fatalf("unexpected response: %#v", got)
	}
}

func TestPlanWebStartAttachesCapabilityPlan(t *testing.T) {
	dir := t.TempDir()
	srv := &webServer{app: &App{Config: &config.Config{WorkingDir: dir}}, cfg: &config.Config{WorkingDir: dir}}

	plan := srv.planWebStart(context.Background(), "session-1", &webSession{}, webStartRequest{Message: "请修复登录 bug 并测试"})
	capability, ok := plan.metadata["capability_plan"].(webCapabilityPlan)
	if !ok {
		t.Fatalf("capability_plan metadata missing: %#v", plan.metadata)
	}
	if !toolNeed(capability, "workspace") || !toolNeed(capability, "shell") {
		t.Fatalf("capability plan did not select expected tools: %#v", capability.Tools)
	}
}

func TestRunnerEnvironmentForPlanUsesActiveProfile(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()
	workingDir := t.TempDir()
	profile := &types.EnvironmentProfile{
		ID:              "profile-1",
		Name:            "测试环境",
		WorkingDir:      workingDir,
		SandboxLevel:    types.SandboxLevelPolicy,
		NetworkAllowed:  false,
		AllowedCommands: []string{"go", "npm"},
		DeniedCommands:  []string{"sudo"},
		Commands: []types.EnvironmentCommand{
			{Category: "test", Label: "Go test", Command: "go test ./..."},
		},
		IsActive: true,
	}
	if err := database.SaveEnvironmentProfile(profile); err != nil {
		t.Fatalf("save profile: %v", err)
	}
	srv := &webServer{app: &App{DB: database, Config: &config.Config{WorkingDir: workingDir}}, cfg: &config.Config{WorkingDir: workingDir}}
	policy := map[string]any{
		"sensitive_rules": map[string]any{
			"deny_paths":      []any{".env"},
			"secret_scanning": true,
		},
	}

	env := srv.runnerEnvironmentForPlan(map[string]any{"policy_snapshot": policy})

	if err := runner.ValidateEnvironment(env); err != nil {
		t.Fatalf("ValidateEnvironment failed: %v", err)
	}
	if env.Package.Profile.ID != "profile-1" || env.Package.Profile.SandboxLevel != "policy" {
		t.Fatalf("profile summary mismatch: %#v", env.Package.Profile)
	}
	if !sameStringSet(env.Package.AllowedCommands, []string{"go", "npm"}) {
		t.Fatalf("allowed commands = %#v", env.Package.AllowedCommands)
	}
	if len(env.Package.Validation) != 1 || env.Package.Validation[0].Command != "go test ./..." {
		t.Fatalf("validation package = %#v", env.Package.Validation)
	}
	if !env.Package.SensitiveRules.SecretScanning || !containsString(env.Package.SensitiveRules.DenyPaths, ".env") {
		t.Fatalf("sensitive rules = %#v", env.Package.SensitiveRules)
	}
}

func toolNeed(plan webCapabilityPlan, id string) bool {
	for _, tool := range plan.Tools {
		if tool.ID == id {
			return tool.Need
		}
	}
	return false
}

func toolMode(plan webCapabilityPlan, id string) string {
	for _, tool := range plan.Tools {
		if tool.ID == id {
			return tool.Mode
		}
	}
	return ""
}

func toolAvailable(plan webCapabilityPlan, id string) bool {
	for _, tool := range plan.Tools {
		if tool.ID == id {
			return tool.Available
		}
	}
	return false
}

func containsString(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}

func containsAnyString(raw any, want string) bool {
	switch values := raw.(type) {
	case []string:
		return containsString(values, want)
	case []any:
		for _, value := range values {
			if text, _ := value.(string); text == want {
				return true
			}
		}
	}
	return false
}

func hasDegradation(plan webCapabilityPlan, capability, status string) bool {
	for _, degradation := range plan.Degradations {
		if degradation.Capability == capability && degradation.Status == status {
			return true
		}
	}
	return false
}
