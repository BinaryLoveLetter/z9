package app

import (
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
