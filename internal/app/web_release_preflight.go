package app

import (
	"strings"

	"github.com/alaric-ai/alaric/internal/release"
)

type webReleasePreflightSummary struct {
	OverallStatus         string                         `json:"overall_status"`
	ChecklistStatus       string                         `json:"checklist_status"`
	RequiredStatus        string                         `json:"required_status"`
	Counts                map[string]int                 `json:"counts,omitempty"`
	Failed                []webReleasePreflightIssue     `json:"failed,omitempty"`
	LocalRunner           webReleasePreflightCheckStatus `json:"local_runner"`
	CloudRunner           map[string]any                 `json:"cloud_runner"`
	SecretScan            webReleasePreflightCheckStatus `json:"secret_scan"`
	RecommendedNextAction string                         `json:"recommended_next_action"`
}

type webReleasePreflightIssue struct {
	ID       string `json:"id"`
	Title    string `json:"title,omitempty"`
	Required bool   `json:"required"`
	Status   string `json:"status"`
	Summary  string `json:"summary,omitempty"`
}

type webReleasePreflightCheckStatus struct {
	ID       string `json:"id"`
	Title    string `json:"title,omitempty"`
	Required bool   `json:"required"`
	Status   string `json:"status"`
	Summary  string `json:"summary,omitempty"`
}

func webReleasePreflightSummaryFromChecklist(checklist release.Checklist, cloudRunner webCloudRunnerPlan) webReleasePreflightSummary {
	summary := webReleasePreflightSummary{
		Counts:          webReleasePreflightCounts(checklist),
		Failed:          webReleasePreflightFailed(checklist),
		LocalRunner:     webReleasePreflightCheck(checklist, "local-runner-preflight"),
		CloudRunner:     webCloudRunnerPlanAuditMap(cloudRunner),
		SecretScan:      webReleasePreflightCheck(checklist, "secret-scan"),
		ChecklistStatus: "unknown",
		RequiredStatus:  "unknown",
	}
	summary.ChecklistStatus = webReleasePreflightChecklistStatus(checklist, false)
	summary.RequiredStatus = webReleasePreflightChecklistStatus(checklist, true)
	summary.OverallStatus = webReleasePreflightOverallStatus(summary)
	summary.RecommendedNextAction = webReleasePreflightNextAction(summary)
	return summary
}

func webReleasePreflightCounts(checklist release.Checklist) map[string]int {
	counts := checklist.Counts()
	out := map[string]int{}
	for status, count := range counts {
		if count > 0 {
			out[string(status)] = count
		}
	}
	return out
}

func webReleasePreflightFailed(checklist release.Checklist) []webReleasePreflightIssue {
	out := []webReleasePreflightIssue{}
	for _, run := range checklist.Runs {
		if run.Status != release.StatusFailed {
			continue
		}
		out = append(out, webReleasePreflightIssue{
			ID:       webAuditSafeString(run.Definition.ID, 120),
			Title:    webAuditSafeString(run.Definition.Title, 160),
			Required: run.Definition.Required,
			Status:   string(run.Status),
			Summary:  webAuditSafeString(run.Summary, 220),
		})
	}
	return out
}

func webReleasePreflightCheck(checklist release.Checklist, id string) webReleasePreflightCheckStatus {
	for _, run := range checklist.Runs {
		if run.Definition.ID != id {
			continue
		}
		return webReleasePreflightCheckStatus{
			ID:       webAuditSafeString(run.Definition.ID, 120),
			Title:    webAuditSafeString(run.Definition.Title, 160),
			Required: run.Definition.Required,
			Status:   string(run.Status),
			Summary:  webAuditSafeString(run.Summary, 220),
		}
	}
	return webReleasePreflightCheckStatus{ID: id, Status: "missing"}
}

func webReleasePreflightChecklistStatus(checklist release.Checklist, requiredOnly bool) string {
	seen := false
	hasPending := false
	hasRunning := false
	hasFailed := false
	for _, run := range checklist.Runs {
		if requiredOnly && !run.Definition.Required {
			continue
		}
		seen = true
		switch run.Status {
		case release.StatusFailed:
			hasFailed = true
		case release.StatusRunning:
			hasRunning = true
		case release.StatusPending:
			hasPending = true
		case release.StatusSkipped:
			if run.Definition.Required {
				hasFailed = true
			}
		}
	}
	switch {
	case !seen:
		return "missing"
	case hasFailed:
		return "failed"
	case hasRunning:
		return "running"
	case hasPending:
		return "pending"
	default:
		return "passed"
	}
}

func webReleasePreflightOverallStatus(summary webReleasePreflightSummary) string {
	switch summary.RequiredStatus {
	case "failed", "missing":
		return "blocked"
	case "running":
		return "running"
	case "pending":
		return "review"
	}
	if status := strings.TrimSpace(webAuditSafeString(summary.CloudRunner["status"], 80)); status == "blocked" {
		return "blocked"
	}
	return "ready"
}

func webReleasePreflightNextAction(summary webReleasePreflightSummary) string {
	if webReleasePreflightHasRequiredFailure(summary.Failed) || summary.RequiredStatus == "failed" {
		return "先修复失败的必需 release check，再重新运行 preflight。"
	}
	if summary.RequiredStatus == "running" {
		return "等待当前 release check 完成后再复盘。"
	}
	if summary.RequiredStatus == "pending" {
		return "运行 release checklist 或选择最小 preflight 项后再判断。"
	}
	if status := strings.TrimSpace(webAuditSafeString(summary.CloudRunner["status"], 80)); status == "blocked" {
		return "补齐 cloud runner 元信息或保持本地执行。"
	}
	return "进入人工复核或发布前最小验收流程。"
}

func webReleasePreflightHasRequiredFailure(failed []webReleasePreflightIssue) bool {
	for _, item := range failed {
		if item.Required {
			return true
		}
	}
	return false
}
