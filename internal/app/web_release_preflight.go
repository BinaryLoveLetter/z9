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
	RerunPlan             *webReleasePreflightRerunPlan  `json:"rerun_plan,omitempty"`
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

type webReleasePreflightRerunPlan struct {
	Status        string                         `json:"status"`
	PriorityOrder []string                       `json:"priority_order"`
	Items         []webReleasePreflightRerunItem `json:"items,omitempty"`
	ReviewItems   []webReleasePreflightRerunItem `json:"review_items,omitempty"`
	NextAction    string                         `json:"next_action"`
}

type webReleasePreflightRerunItem struct {
	ID       string `json:"id"`
	Title    string `json:"title,omitempty"`
	Required bool   `json:"required"`
	Status   string `json:"status"`
	Reason   string `json:"reason,omitempty"`
	Action   string `json:"action,omitempty"`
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
	summary.RerunPlan = webReleasePreflightRerunPlanFromChecklist(summary, checklist)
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

func webReleasePreflightRerunPlanFromChecklist(summary webReleasePreflightSummary, checklist release.Checklist) *webReleasePreflightRerunPlan {
	plan := &webReleasePreflightRerunPlan{
		PriorityOrder: []string{"required_failed", "required_missing", "secret_scan", "cloud_runner", "optional_review"},
	}
	items := make([]webReleasePreflightRerunItem, 0, len(checklist.Runs))
	reviewItems := make([]webReleasePreflightRerunItem, 0, len(checklist.Runs))
	for _, run := range checklist.Runs {
		item := webReleasePreflightRerunItem{
			ID:       webAuditSafeString(run.Definition.ID, 120),
			Title:    webAuditSafeString(run.Definition.Title, 160),
			Required: run.Definition.Required,
			Status:   string(run.Status),
		}
		if item.ID == "" {
			continue
		}
		status := strings.TrimSpace(strings.ToLower(string(run.Status)))
		switch {
		case run.Definition.ID == "secret-scan" && status == "failed":
			item.Reason = safeRerunReason(run.Summary, "敏感扫描失败")
			item.Action = "先修复敏感信息问题，再复跑该检查。"
			items = append(items, item)
		case run.Definition.Required && (status == "failed" || status == "skipped"):
			item.Reason = safeRerunReason(run.Summary, "必需检查未通过")
			if status == "skipped" {
				item.Status = "missing"
				item.Action = "运行必需 release check 或完整 preflight 后再判断。"
			} else {
				item.Action = "修复失败项后复跑该检查。"
			}
			items = append(items, item)
		case run.Definition.Required && (status == "pending" || status == "missing"):
			item.Status = "missing"
			item.Reason = "必需检查尚未运行"
			item.Action = "运行必需 release check 或完整 preflight 后再判断。"
			items = append(items, item)
		case !run.Definition.Required && status == "failed":
			item.Reason = safeRerunReason(run.Summary, "可选检查失败")
			item.Action = "复核该可选项；它不阻断 required preflight。"
			reviewItems = append(reviewItems, item)
		case run.Definition.ID == "local-runner-preflight" && status == "skipped":
			item.Reason = safeRerunReason(run.Summary, "local runner 当前跳过")
			item.Action = "复核本地 runner 是否需要扩大灰度。"
			reviewItems = append(reviewItems, item)
		}
	}
	cloud := webReleasePreflightCloudReview(summary.CloudRunner)
	if len(cloud) > 0 {
		reviewItems = append(reviewItems, cloud...)
	}
	if len(items) == 0 && len(reviewItems) == 0 {
		return nil
	}
	plan.Items = items
	plan.ReviewItems = reviewItems
	plan.Status = webReleasePreflightRerunPlanStatus(items, reviewItems)
	plan.NextAction = webReleasePreflightRerunPlanNextAction(plan.Status)
	return plan
}

func webReleasePreflightCloudReview(cloud map[string]any) []webReleasePreflightRerunItem {
	status := strings.TrimSpace(strings.ToLower(webAuditSafeString(cloud["status"], 80)))
	gate := strings.TrimSpace(strings.ToLower(webAuditSafeString(cloud["readiness_gate"], 80)))
	if status != "blocked" && gate != "blocked" {
		return nil
	}
	reason := webAuditSafeString(cloud["handshake_reason"], 180)
	if reason == "" {
		reason = webAuditSafeString(cloud["next_action"], 180)
	}
	if reason == "" {
		reason = "cloud runner 门禁未满足"
	}
	item := webReleasePreflightRerunItem{
		ID:     "cloud-runner",
		Title:  "Cloud runner",
		Status: "blocked",
		Reason: reason,
		Action: "补齐 cloud runner 元信息或保持本地执行。",
	}
	return []webReleasePreflightRerunItem{item}
}

func webReleasePreflightRerunPlanStatus(items, reviewItems []webReleasePreflightRerunItem) string {
	if len(items) > 0 {
		return "blocked"
	}
	if len(reviewItems) > 0 {
		return "review"
	}
	return "ready"
}

func webReleasePreflightRerunPlanNextAction(status string) string {
	switch status {
	case "blocked":
		return "先修复阻断项后复跑 release preflight。"
	case "review":
		return "先复核 review 项，再决定是否复跑对应检查。"
	default:
		return "可继续发布前最小验收流程。"
	}
}

func safeRerunReason(summary, fallback string) string {
	text := strings.TrimSpace(webAuditSafeString(summary, 180))
	if text != "" {
		return text
	}
	return fallback
}

func webReleasePreflightHasRequiredFailure(failed []webReleasePreflightIssue) bool {
	for _, item := range failed {
		if item.Required {
			return true
		}
	}
	return false
}
