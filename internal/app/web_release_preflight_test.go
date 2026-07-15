package app

import (
	"strings"
	"testing"
	"time"

	"github.com/alaric-ai/alaric/internal/config"
	"github.com/alaric-ai/alaric/internal/release"
)

func TestWebReleasePreflightSummaryPendingChecklist(t *testing.T) {
	summary := webReleasePreflightSummaryFromChecklist(release.DefaultChecklist(), webCloudRunnerPlanForConfig(config.CloudRunnerConfig{}))

	if summary.OverallStatus != "review" || summary.RequiredStatus != "pending" || summary.ChecklistStatus != "pending" {
		t.Fatalf("unexpected preflight status: %#v", summary)
	}
	if summary.SecretScan.Status != string(release.StatusPending) || summary.LocalRunner.Status != string(release.StatusPending) {
		t.Fatalf("expected pending check statuses: %#v", summary)
	}
	if cloudStatus := summary.CloudRunner["status"]; cloudStatus != "not_configured" {
		t.Fatalf("cloud runner status = %#v", summary.CloudRunner)
	}
	if summary.CloudRunner["remote_write"] != false {
		t.Fatalf("cloud runner must remain dry-run only: %#v", summary.CloudRunner)
	}
	if summary.RecommendedNextAction == "" {
		t.Fatalf("expected next action: %#v", summary)
	}
	if summary.RerunPlan == nil || summary.RerunPlan.Status != "blocked" || len(summary.RerunPlan.Items) == 0 {
		t.Fatalf("expected pending required checks in rerun plan: %#v", summary.RerunPlan)
	}
	if summary.ReleaseHealthMatrix.Status != "review" || !releaseHealthMatrixHasItem(summary.ReleaseHealthMatrix, "required_checks", "review") || !releaseHealthMatrixHasItem(summary.ReleaseHealthMatrix, "secret_scan", "review") {
		t.Fatalf("pending preflight should expose release health review matrix: %#v", summary.ReleaseHealthMatrix)
	}
	localRunner, ok := findReleaseHealthMatrixItem(summary.ReleaseHealthMatrix, "local_runner")
	if !ok || !releaseHealthReasonContains(localRunner, "local_runner_preflight_not_run") {
		t.Fatalf("pending local runner preflight should request verification of the enabled default: %#v", localRunner)
	}
}

func TestWebReleasePreflightSummaryBlocksOnRequiredFailure(t *testing.T) {
	checklist := release.DefaultChecklist()
	if !checklist.SetResult("go-build", release.StatusFailed, "compile failed", time.Millisecond, time.Now(), time.Now()) {
		t.Fatal("go-build missing from default checklist")
	}
	checklist.SetResult("secret-scan", release.StatusPassed, "no secrets detected", time.Millisecond, time.Now(), time.Now())

	summary := webReleasePreflightSummaryFromChecklist(checklist, webCloudRunnerPlanForConfig(config.CloudRunnerConfig{}))

	if summary.OverallStatus != "blocked" || summary.RequiredStatus != "failed" {
		t.Fatalf("expected blocked summary: %#v", summary)
	}
	if len(summary.Failed) != 1 || summary.Failed[0].ID != "go-build" || !summary.Failed[0].Required {
		t.Fatalf("failed checks not summarized: %#v", summary.Failed)
	}
	if summary.SecretScan.Status != string(release.StatusPassed) {
		t.Fatalf("secret scan status missing: %#v", summary.SecretScan)
	}
	if summary.RerunPlan == nil || summary.RerunPlan.Status != "blocked" {
		t.Fatalf("expected blocked rerun plan: %#v", summary.RerunPlan)
	}
	if !rerunPlanContains(summary.RerunPlan.Items, "go-build") {
		t.Fatalf("failed required check not in rerun plan: %#v", summary.RerunPlan)
	}
	if summary.ReleaseHealthMatrix.Status != "blocked" || !releaseHealthMatrixHasItem(summary.ReleaseHealthMatrix, "required_checks", "blocked") {
		t.Fatalf("required failure should block release health matrix: %#v", summary.ReleaseHealthMatrix)
	}
}

func rerunPlanContains(items []webReleasePreflightRerunItem, id string) bool {
	for _, item := range items {
		if item.ID == id && item.Action != "" {
			return true
		}
	}
	return false
}

func rerunPlanContainsOptionalReview(items []webReleasePreflightRerunItem, id string) bool {
	for _, item := range items {
		if item.ID == id && !item.Required && item.Action != "" {
			return true
		}
	}
	return false
}

func TestWebReleasePreflightSummaryAllowsOptionalFrontendUISmokeFailure(t *testing.T) {
	checklist := release.DefaultChecklist()
	for i := range checklist.Runs {
		if checklist.Runs[i].Definition.Required {
			checklist.Runs[i].Status = release.StatusPassed
			continue
		}
		checklist.Runs[i].Status = release.StatusSkipped
		checklist.Runs[i].Summary = "not selected"
	}
	if !checklist.SetResult("frontend-ui-smoke", release.StatusFailed, "smoke failed", time.Millisecond, time.Now(), time.Now()) {
		t.Fatal("frontend-ui-smoke missing from default checklist")
	}

	summary := webReleasePreflightSummaryFromChecklist(checklist, webCloudRunnerPlanForConfig(config.CloudRunnerConfig{}))

	if summary.RequiredStatus != "passed" || summary.ChecklistStatus != "failed" || summary.OverallStatus != "ready" {
		t.Fatalf("optional frontend smoke should not block required preflight: %#v", summary)
	}
	if len(summary.Failed) != 1 || summary.Failed[0].ID != "frontend-ui-smoke" || summary.Failed[0].Required {
		t.Fatalf("optional failure not summarized correctly: %#v", summary.Failed)
	}
	if summary.RecommendedNextAction != "进入人工复核或发布前最小验收流程。" {
		t.Fatalf("optional failure should not ask for required check repair: %#v", summary)
	}
	if summary.RerunPlan == nil || summary.RerunPlan.Status != "review" || len(summary.RerunPlan.Items) != 0 {
		t.Fatalf("optional failure should only require review: %#v", summary.RerunPlan)
	}
	if !rerunPlanContainsOptionalReview(summary.RerunPlan.ReviewItems, "frontend-ui-smoke") {
		t.Fatalf("optional review item missing: %#v", summary.RerunPlan)
	}
	if summary.ReleaseHealthMatrix.Status != "review" || !releaseHealthMatrixHasItem(summary.ReleaseHealthMatrix, "optional_smokes", "review") {
		t.Fatalf("optional failure should review release health matrix: %#v", summary.ReleaseHealthMatrix)
	}
}

func TestWebReleasePreflightSummaryBlocksOnCloudRunnerBlocked(t *testing.T) {
	checklist := release.DefaultChecklist()
	for i := range checklist.Runs {
		checklist.Runs[i].Status = release.StatusPassed
	}
	cloudRunner := webCloudRunnerPlanForConfig(config.CloudRunnerConfig{
		Enabled: true,
		Timeout: "20m",
	})

	summary := webReleasePreflightSummaryFromChecklist(checklist, cloudRunner)

	if summary.RequiredStatus != "passed" || summary.OverallStatus != "blocked" {
		t.Fatalf("cloud blocked status should block preflight summary: %#v", summary)
	}
	if summary.CloudRunner["status"] != "blocked" || summary.CloudRunner["remote_write"] != false {
		t.Fatalf("cloud runner blocked status missing: %#v", summary.CloudRunner)
	}
	if !containsAnyString(summary.CloudRunner["missing"], "missing_provider") {
		t.Fatalf("cloud runner missing reasons not preserved: %#v", summary.CloudRunner)
	}
	if summary.RerunPlan == nil || summary.RerunPlan.Status != "review" || len(summary.RerunPlan.ReviewItems) == 0 {
		t.Fatalf("cloud blocked should be in review rerun plan: %#v", summary.RerunPlan)
	}
	if summary.ReleaseHealthMatrix.Status != "review" || !releaseHealthMatrixHasItem(summary.ReleaseHealthMatrix, "cloud_runner", "review") {
		t.Fatalf("cloud blocked should be review-only in release health matrix: %#v", summary.ReleaseHealthMatrix)
	}
}

func TestWebReleasePreflightSummaryIncludesHandshakeAudit(t *testing.T) {
	checklist := release.DefaultChecklist()
	for i := range checklist.Runs {
		checklist.Runs[i].Status = release.StatusPassed
	}
	cloudRunner := webCloudRunnerPlanForConfig(config.CloudRunnerConfig{
		Enabled:           true,
		Provider:          "alaric-cloud",
		Endpoint:          "https://cloud.example.invalid",
		WorkspaceTemplate: "go-ci",
		Timeout:           "20m",
		NetworkPolicy:     config.CloudNetworkPolicyRestricted,
	})
	cloudRunner.Handshake = &config.CloudRunnerHandshakeResult{
		Status:       "unavailable",
		Reason:       "timeout",
		Capabilities: []string{"prepare_supported"},
		Message:      "handshake timed out",
		RemoteWrite:  false,
	}

	summary := webReleasePreflightSummaryFromChecklist(checklist, cloudRunner)

	if summary.CloudRunner["handshake_status"] != "unavailable" || summary.CloudRunner["handshake_reason"] != "timeout" {
		t.Fatalf("handshake summary missing: %#v", summary.CloudRunner)
	}
	if !containsAnyString(summary.CloudRunner["handshake_capabilities"], "prepare_supported") {
		t.Fatalf("handshake capabilities missing: %#v", summary.CloudRunner)
	}
	if summary.CloudRunner["remote_write"] != false {
		t.Fatalf("handshake summary must keep remote_write false: %#v", summary.CloudRunner)
	}
}

func TestWebReleaseHealthMatrixBlocksSecretScanFailure(t *testing.T) {
	checklist := release.DefaultChecklist()
	for i := range checklist.Runs {
		checklist.Runs[i].Status = release.StatusPassed
	}
	if !checklist.SetResult("secret-scan", release.StatusFailed, "secret pattern found", time.Millisecond, time.Now(), time.Now()) {
		t.Fatal("secret-scan missing from default checklist")
	}

	summary := webReleasePreflightSummaryFromChecklist(checklist, webCloudRunnerPlanForConfig(config.CloudRunnerConfig{}))

	if summary.ReleaseHealthMatrix.Status != "blocked" || !releaseHealthMatrixHasItem(summary.ReleaseHealthMatrix, "secret_scan", "blocked") {
		t.Fatalf("secret scan failure should block release health matrix: %#v", summary.ReleaseHealthMatrix)
	}
}

func TestWebReleaseHealthMatrixReviewsDisabledOrLegacyLocalRunnerSetting(t *testing.T) {
	checklist := release.DefaultChecklist()
	for i := range checklist.Runs {
		checklist.Runs[i].Status = release.StatusPassed
	}
	if !checklist.SetResult("local-runner-preflight", release.StatusSkipped, "local runner disabled by current settings; review whether this is intentional or legacy configuration", time.Millisecond, time.Now(), time.Now()) {
		t.Fatal("local-runner-preflight missing from default checklist")
	}

	summary := webReleasePreflightSummaryFromChecklist(checklist, webCloudRunnerPlanForConfig(config.CloudRunnerConfig{}))

	localRunner, ok := findReleaseHealthMatrixItem(summary.ReleaseHealthMatrix, "local_runner")
	if !ok || localRunner.Status != "review" || !releaseHealthReasonContains(localRunner, "local_runner_config_disabled_or_legacy") {
		t.Fatalf("disabled or legacy local runner setting should be review-only in release health matrix: %#v", summary.ReleaseHealthMatrix)
	}
	if !strings.Contains(localRunner.NextAction, "旧配置") || !strings.Contains(localRunner.NextAction, "默认开启") {
		t.Fatalf("local runner review should require checking legacy settings and explain how to restore the default: %#v", localRunner)
	}
}

func TestWebReleaseHealthMatrixReviewsRunningLocalRunnerPreflight(t *testing.T) {
	checklist := release.DefaultChecklist()
	for i := range checklist.Runs {
		checklist.Runs[i].Status = release.StatusPassed
	}
	if !checklist.SetResult("local-runner-preflight", release.StatusRunning, "local runner preflight is still running", time.Millisecond, time.Now(), time.Time{}) {
		t.Fatal("local-runner-preflight missing from default checklist")
	}

	summary := webReleasePreflightSummaryFromChecklist(checklist, webCloudRunnerPlanForConfig(config.CloudRunnerConfig{}))

	localRunner, ok := findReleaseHealthMatrixItem(summary.ReleaseHealthMatrix, "local_runner")
	if !ok || localRunner.Status != "review" || !releaseHealthReasonContains(localRunner, "local_runner_preflight_running") {
		t.Fatalf("running local runner preflight should remain under review: %#v", summary.ReleaseHealthMatrix)
	}
	if !strings.Contains(localRunner.NextAction, "等待") {
		t.Fatalf("running local runner review should tell the operator to wait for completion: %#v", localRunner)
	}
}

func releaseHealthMatrixHasItem(matrix webReleaseHealthMatrix, id, status string) bool {
	for _, item := range matrix.Items {
		if item.ID == id && item.Status == status {
			return true
		}
	}
	return false
}

func findReleaseHealthMatrixItem(matrix webReleaseHealthMatrix, id string) (webReleaseHealthMatrixItem, bool) {
	for _, item := range matrix.Items {
		if item.ID == id {
			return item, true
		}
	}
	return webReleaseHealthMatrixItem{}, false
}

func releaseHealthReasonContains(item webReleaseHealthMatrixItem, reason string) bool {
	for _, candidate := range item.Reasons {
		if candidate == reason {
			return true
		}
	}
	return false
}
