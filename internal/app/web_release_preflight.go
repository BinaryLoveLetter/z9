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
	ReleaseHealthMatrix   webReleaseHealthMatrix         `json:"release_health_matrix"`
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

type webReleaseHealthMatrix struct {
	Status     string                       `json:"status"`
	Items      []webReleaseHealthMatrixItem `json:"items,omitempty"`
	NextAction string                       `json:"next_action"`
}

type webReleaseHealthMatrixItem struct {
	ID             string   `json:"id"`
	Label          string   `json:"label"`
	Status         string   `json:"status"`
	Source         string   `json:"source"`
	Blocking       bool     `json:"blocking"`
	Required       bool     `json:"required,omitempty"`
	Reasons        []string `json:"reasons,omitempty"`
	Evidence       []string `json:"evidence,omitempty"`
	NextAction     string   `json:"next_action,omitempty"`
	ExecutionScope string   `json:"execution_scope,omitempty"`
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
	summary.ReleaseHealthMatrix = webReleaseHealthMatrixFromSummary(summary)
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
			item.Reason = safeRerunReason(run.Summary, "local runner 当前配置为关闭；可能是主动选择或旧配置遗留")
			item.Action = "确认 local_runner_enabled=false 是有意配置还是旧配置遗留；若非有意，恢复默认开启并复跑 preflight。"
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

func webReleaseHealthMatrixFromSummary(summary webReleasePreflightSummary) webReleaseHealthMatrix {
	items := []webReleaseHealthMatrixItem{
		webReleaseHealthRequiredChecks(summary),
		webReleaseHealthOptionalSmokes(summary),
		webReleaseHealthSecretScan(summary),
		webReleaseHealthRunDetails(),
		webReleaseHealthAuditExport(),
		webReleaseHealthLocalRunner(summary),
		webReleaseHealthCloudRunner(summary),
	}
	matrix := webReleaseHealthMatrix{Items: items}
	hasBlocked := false
	hasReview := false
	for _, item := range items {
		switch item.Status {
		case "blocked":
			hasBlocked = true
		case "review":
			hasReview = true
		}
	}
	switch {
	case hasBlocked:
		matrix.Status = "blocked"
		matrix.NextAction = "先处理 release health matrix 中的阻断项，再复跑 preflight。"
	case hasReview:
		matrix.Status = "review"
		matrix.NextAction = "先复核 release health matrix 中的 review 项，再决定是否继续发布前验收。"
	default:
		matrix.Status = "ready"
		matrix.NextAction = "release health matrix 已满足最小复盘要求。"
	}
	return matrix
}

func webReleaseHealthRequiredChecks(summary webReleasePreflightSummary) webReleaseHealthMatrixItem {
	item := webReleaseHealthMatrixItem{
		ID:             "required_checks",
		Label:          "Required release checks",
		Status:         "ready",
		Source:         "release_checklist.required",
		Blocking:       false,
		Required:       true,
		Evidence:       []string{"required_status", "failed.required"},
		NextAction:     "必需 release check 已满足最小发布前复盘要求。",
		ExecutionScope: "local_preflight",
	}
	switch summary.RequiredStatus {
	case "failed", "missing":
		item.Status = "blocked"
		item.Blocking = true
		item.Reasons = append(item.Reasons, "required_checks_not_passing")
		item.NextAction = "先修复失败或缺失的必需 release check。"
	case "pending", "running":
		item.Status = "review"
		item.Reasons = append(item.Reasons, "required_checks_not_complete")
		item.NextAction = "运行或等待必需 release check 完成。"
	}
	return item
}

func webReleaseHealthOptionalSmokes(summary webReleasePreflightSummary) webReleaseHealthMatrixItem {
	item := webReleaseHealthMatrixItem{
		ID:             "optional_smokes",
		Label:          "Optional release smokes",
		Status:         "ready",
		Source:         "release_checklist.optional",
		Blocking:       false,
		Evidence:       []string{"checklist_status", "rerun_plan.review_items"},
		NextAction:     "可选 smoke 没有阻断 required preflight。",
		ExecutionScope: "local_optional",
	}
	if summary.ChecklistStatus == "failed" && summary.RequiredStatus == "passed" {
		item.Status = "review"
		item.Reasons = append(item.Reasons, "optional_smoke_review")
		item.NextAction = "复核失败的可选 smoke；它不阻断 required preflight。"
	}
	return item
}

func webReleaseHealthSecretScan(summary webReleasePreflightSummary) webReleaseHealthMatrixItem {
	item := webReleaseHealthMatrixItem{
		ID:             "secret_scan",
		Label:          "Secret scan",
		Status:         "ready",
		Source:         "release_checklist.secret_scan",
		Blocking:       false,
		Required:       summary.SecretScan.Required,
		Evidence:       []string{"secret_scan.status", "secret_scan.summary"},
		NextAction:     "敏感扫描未发现发布前阻断风险。",
		ExecutionScope: "local_preflight",
	}
	switch strings.TrimSpace(strings.ToLower(summary.SecretScan.Status)) {
	case "failed":
		item.Status = "blocked"
		item.Blocking = true
		item.Reasons = append(item.Reasons, "secret_scan_failed")
		item.NextAction = "先修复敏感信息扫描问题，再复跑 secret scan。"
	case "pending", "missing", "running":
		item.Status = "review"
		item.Reasons = append(item.Reasons, "secret_scan_not_complete")
		item.NextAction = "运行或等待 secret scan 完成后再判断。"
	}
	return item
}

func webReleaseHealthRunDetails() webReleaseHealthMatrixItem {
	return webReleaseHealthMatrixItem{
		ID:             "run_details",
		Label:          "Run Details evidence",
		Status:         "ready",
		Source:         "run_details.final_report",
		Blocking:       false,
		Evidence:       []string{"final_report", "validation_evidence", "diff_summary"},
		NextAction:     "Run Details 证据链保持可复盘。",
		ExecutionScope: "local_review",
	}
}

func webReleaseHealthAuditExport() webReleaseHealthMatrixItem {
	return webReleaseHealthMatrixItem{
		ID:             "audit_export",
		Label:          "Audit export",
		Status:         "ready",
		Source:         "audit_export.delivery_summary",
		Blocking:       false,
		Evidence:       []string{"delivery_summary", "security.redacted"},
		NextAction:     "audit export 保持可交付摘要和脱敏边界。",
		ExecutionScope: "local_review",
	}
}

func webReleaseHealthLocalRunner(summary webReleasePreflightSummary) webReleaseHealthMatrixItem {
	item := webReleaseHealthMatrixItem{
		ID:             "local_runner",
		Label:          "Local runner",
		Status:         "ready",
		Source:         "release_preflight.local_runner",
		Blocking:       false,
		Evidence:       []string{"local_runner.status", "rerun_plan.review_items"},
		NextAction:     "local runner 默认开启；发布前按需运行可选 smoke 复核本地执行链路。",
		ExecutionScope: "local_optional",
	}
	switch strings.TrimSpace(strings.ToLower(summary.LocalRunner.Status)) {
	case "failed":
		item.Status = "review"
		item.Reasons = append(item.Reasons, "local_runner_optional_failed")
		item.NextAction = "复核 local runner 可选 smoke；它不阻断 required preflight。"
	case "skipped":
		item.Status = "review"
		item.Reasons = append(item.Reasons, "local_runner_config_disabled_or_legacy")
		item.NextAction = "确认 local_runner_enabled=false 是有意配置还是旧配置遗留；若非有意，恢复默认开启并复跑 preflight。"
	case "running":
		item.Status = "review"
		item.Reasons = append(item.Reasons, "local_runner_preflight_running")
		item.NextAction = "等待 local-runner-preflight 完成后再复核本地执行链路。"
	case "missing", "pending":
		item.Status = "review"
		item.Reasons = append(item.Reasons, "local_runner_preflight_not_run")
		item.NextAction = "运行 local-runner-preflight，确认默认开启的本地执行链路。"
	}
	return item
}

func webReleaseHealthCloudRunner(summary webReleasePreflightSummary) webReleaseHealthMatrixItem {
	item := webReleaseHealthMatrixItem{
		ID:             "cloud_runner",
		Label:          "Cloud runner",
		Status:         "ready",
		Source:         "release_preflight.cloud_runner",
		Blocking:       false,
		Evidence:       []string{"cloud_runner.status", "cloud_runner.remote_write", "cloud_runner.provider_request_envelope"},
		NextAction:     "cloud runner 仍保持 no-upload / no remote write。",
		ExecutionScope: "cloud_no_upload_review",
	}
	status := strings.TrimSpace(strings.ToLower(webAuditSafeString(summary.CloudRunner["status"], 80)))
	gate := strings.TrimSpace(strings.ToLower(webAuditSafeString(summary.CloudRunner["readiness_gate"], 80)))
	switch {
	case status == "blocked" || gate == "blocked":
		item.Status = "review"
		item.Reasons = append(item.Reasons, "cloud_runner_review_only")
		item.NextAction = "复核 cloud runner no-upload 阻断原因；它不代表可远端执行。"
	case status == "not_configured" || gate == "not_configured":
		item.Status = "review"
		item.Reasons = append(item.Reasons, "cloud_runner_not_configured")
		item.NextAction = "保持本地执行，或仅补齐 cloud runner 元信息做 no-upload 复核。"
	}
	if remoteWrite, ok := summary.CloudRunner["remote_write"].(bool); ok && remoteWrite {
		item.Status = "blocked"
		item.Blocking = true
		item.Reasons = append(item.Reasons, "cloud_runner_remote_write_requested")
		item.NextAction = "关闭 cloud runner remote_write；本阶段不允许远端写入。"
	}
	return item
}
