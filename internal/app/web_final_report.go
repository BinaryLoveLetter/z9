package app

import (
	"fmt"
	"strings"
	"time"

	"github.com/alaric-ai/alaric/internal/release"
)

const (
	webFinalReportChangedFileLimit = 12
	webFinalReportResultLimit      = 12
	webFinalReportRiskLimit        = 6
)

func webFinalReportEvent(pr *pollRequest, status string, checklist release.Checklist, retryCount int, errText string) map[string]any {
	if pr == nil {
		return nil
	}
	runID := strings.TrimSpace(pr.runID)
	sessionID := strings.TrimSpace(pr.sessionID)
	if runID == "" || sessionID == "" {
		return nil
	}
	status = strings.TrimSpace(status)
	if status == "" {
		status = "unknown"
	}
	events := pr.eventSnapshot()
	if retryCount <= 0 {
		retryCount = webFinalReportRetryCount(events)
	}
	validation := webFinalReportValidation(checklist, events)
	validationFailure := webFinalReportFirstFailedValidation(validation)
	nextSteps := webFinalReportNextSteps(status, validation)
	if len(validationFailure) > 0 {
		nextSteps = webFinalReportNextStepsWithValidationFailure(nextSteps, validationFailure)
	}
	data := map[string]any{
		"session_id":      sessionID,
		"run_id":          runID,
		"status":          status,
		"summary":         webFinalReportSummary(status, validation, retryCount, errText),
		"validation":      validation,
		"retry_count":     retryCount,
		"timestamp_ms":    time.Now().UnixMilli(),
		"remaining_risks": webFinalReportRisks(status, validation, errText),
		"next_steps":      nextSteps,
	}
	if len(validationFailure) > 0 {
		data["validation_failure"] = validationFailure
	}
	if requestID := strings.TrimSpace(pr.requestID); requestID != "" {
		data["request_id"] = requestID
	}
	if durationMs := webFinalReportDurationMs(events); durationMs > 0 {
		data["duration_ms"] = durationMs
	}
	if intent, label := webFinalReportIntent(pr.metadata); intent != "" {
		data["intent"] = intent
		if label != "" {
			data["intent_label"] = label
		}
	}
	if goal := webFinalReportGoal(pr.metadata); goal != "" {
		data["goal"] = goal
	}
	if files := webFinalReportChangedFiles(pr, events); len(files) > 0 {
		data["changed_files"] = files
	}
	if capabilityStatus := webFinalReportCapabilityStatus(pr.metadata); len(capabilityStatus) > 0 {
		data["capability_status"] = capabilityStatus
	}
	if cloudRunner := webFinalReportCloudRunnerStatus(pr.metadata); len(cloudRunner) > 0 {
		data["cloud_runner"] = cloudRunner
	}
	if policySnapshot := webPolicySnapshotFromAny(pr.metadata["policy_snapshot"]); len(policySnapshot) > 0 {
		data["policy_snapshot"] = policySnapshot
	}
	if runnerPlan := webRunnerPlanFromAny(pr.metadata["runner_plan"]); len(runnerPlan) > 0 {
		data["runner_plan"] = runnerPlan
	}
	if triggerEvent := webFinalReportTriggerEvent(pr.metadata); len(triggerEvent) > 0 {
		data["trigger_event"] = triggerEvent
	}
	if metrics := webFinalReportGoalRunMetrics(pr.metadata); len(metrics) > 0 {
		data["goal_run_metrics"] = metrics
	}
	if resolution := webFinalReportGoalResolution(pr.metadata); len(resolution) > 0 {
		data["goal_resolution"] = resolution
	}
	if researchAssessment := webFinalReportResearchAssessment(pr.metadata); len(researchAssessment) > 0 {
		data["research_assessment"] = researchAssessment
		if passed, _ := researchAssessment["passed"].(bool); !passed {
			data["remaining_risks"] = webFinalReportRisksWithResearch(data["remaining_risks"], researchAssessment)
			data["next_steps"] = webFinalReportNextStepsWithResearch(data["next_steps"], researchAssessment)
		}
	}
	if planReview := webFinalReportPlanReview(pr.metadata, data); len(planReview) > 0 {
		data["plan_review"] = planReview
	}
	evidenceGate := webEvidenceGateForReport(pr.metadata, data)
	data["evidence_gate"] = evidenceGate
	if evidenceGate.Status == "missing" {
		data["remaining_risks"] = webFinalReportRisksWithEvidence(data["remaining_risks"], evidenceGate)
		data["next_steps"] = webFinalReportNextStepsWithEvidence(data["next_steps"], evidenceGate)
	}
	if planReview := webAuditMap(data["plan_review"]); len(planReview) > 0 {
		data["remaining_risks"] = webFinalReportRisksWithPlanReview(data["remaining_risks"], planReview)
		data["next_steps"] = webFinalReportNextStepsWithPlanReview(data["next_steps"], planReview)
	}
	return map[string]any{"event": "final_report", "data": data}
}

func webFinalReportGoalRunMetrics(metadata map[string]any) map[string]any {
	raw := webAuditMap(metadata["goal_run_metrics"])
	if len(raw) == 0 {
		return nil
	}
	out := map[string]any{}
	for _, key := range []string{"run_id", "transition"} {
		if value := webAuditSafeString(raw[key], 120); value != "" {
			out[key] = value
		}
	}
	for _, key := range []string{"turn_count", "tool_call_count", "input_tokens", "output_tokens", "elapsed_ms"} {
		if value, ok := webFinalReportInt64(raw[key]); ok && value >= 0 {
			out[key] = value
		}
	}
	return out
}

func webFinalReportGoalResolution(metadata map[string]any) map[string]any {
	raw := webAuditMap(metadata["goal_resolution"])
	if len(raw) == 0 {
		return nil
	}
	out := map[string]any{}
	for _, key := range []string{"decision", "status"} {
		if value := webAuditSafeString(raw[key], 80); value != "" {
			out[key] = value
		}
	}
	for _, key := range []string{"contract_enforced", "should_continue", "duplicate"} {
		if value, ok := raw[key].(bool); ok {
			out[key] = value
		}
	}
	if reason := webAuditSafeString(raw["reason"], 220); reason != "" {
		out["reason"] = reason
	}
	if evaluation := webAuditMap(raw["evaluation"]); len(evaluation) > 0 {
		out["evaluation"] = evaluation
	}
	return out
}

func (pr *pollRequest) eventSnapshot() []map[string]any {
	if pr == nil {
		return nil
	}
	pr.mu.Lock()
	defer pr.mu.Unlock()
	return append([]map[string]any(nil), pr.events...)
}

func webFinalReportTriggerEvent(metadata map[string]any) map[string]any {
	if len(metadata) == 0 {
		return nil
	}
	raw, _ := metadata["trigger_event"].(map[string]any)
	if len(raw) == 0 {
		return nil
	}
	out := map[string]any{}
	for _, key := range []string{"id", "source", "event_type", "dedupe_key", "original_status", "original_status_reason"} {
		if value := strings.TrimSpace(fmt.Sprint(raw[key])); value != "" && value != "<nil>" {
			out[key] = truncateForWebEvent(webRuntimeLogMessage(value), 220)
		}
	}
	if retry, ok := raw["retry"].(bool); ok {
		out["retry"] = retry
	}
	if summary, ok := raw["payload_summary"].(map[string]any); ok && len(summary) > 0 {
		out["payload_summary"] = summary
	}
	return out
}

func webFinalReportIntent(metadata map[string]any) (string, string) {
	intentPayload, _ := metadata["task_intent"].(map[string]any)
	kind := strings.TrimSpace(fmt.Sprint(intentPayload["kind"]))
	if kind == "" {
		return "", ""
	}
	return kind, taskIntentLabel(kind)
}

func webFinalReportGoal(metadata map[string]any) string {
	for _, key := range []string{"description", "goal_description", "goal"} {
		if val := strings.TrimSpace(fmt.Sprint(metadata[key])); val != "" && val != "<nil>" {
			return truncateForWebEvent(webRuntimeLogMessage(val), 220)
		}
	}
	goalID := strings.TrimSpace(fmt.Sprint(metadata["goal_id"]))
	stepID := strings.TrimSpace(fmt.Sprint(metadata["goal_step_id"]))
	if goalID == "" || goalID == "<nil>" {
		return ""
	}
	if stepID != "" && stepID != "<nil>" {
		return truncateForWebEvent("Goal "+goalID+" / step "+stepID, 220)
	}
	return truncateForWebEvent("Goal "+goalID, 220)
}

func webFinalReportCapabilityStatus(metadata map[string]any) map[string]any {
	if len(metadata) == 0 {
		return nil
	}
	if plan, ok := metadata["capability_plan"].(webCapabilityPlan); ok {
		return map[string]any{
			"github":  plan.Status.GitHub,
			"vision":  plan.Status.Vision,
			"desktop": plan.Status.Desktop,
		}
	}
	planMap, ok := metadata["capability_plan"].(map[string]any)
	if !ok {
		return nil
	}
	status, _ := planMap["status"].(map[string]any)
	if len(status) == 0 {
		return nil
	}
	out := map[string]any{}
	for _, key := range []string{"github", "vision", "desktop"} {
		if val := strings.TrimSpace(fmt.Sprint(status[key])); val != "" && val != "<nil>" {
			out[key] = truncateForWebEvent(webRuntimeLogMessage(val), 80)
		}
	}
	return out
}

func webFinalReportCloudRunnerStatus(metadata map[string]any) map[string]any {
	if len(metadata) == 0 {
		return nil
	}
	if plan, ok := metadata["capability_plan"].(webCapabilityPlan); ok {
		return webCloudRunnerPlanAuditMap(plan.CloudRunner)
	}
	planMap, ok := metadata["capability_plan"].(map[string]any)
	if !ok {
		return nil
	}
	return webCloudRunnerPlanAuditFromAny(planMap["cloud_runner"])
}

func webFinalReportPlanReview(metadata map[string]any, report map[string]any) map[string]any {
	if len(metadata) == 0 {
		return nil
	}
	planEvt := webExecutionPlanEvent(metadata)
	plan, _ := planEvt["data"].(map[string]any)
	if len(plan) == 0 {
		return nil
	}
	items := make([]map[string]any, 0, 6)
	add := func(id, status, summary, cause, nextAction string) {
		id = webAuditSafeString(id, 80)
		status = webAuditSafeString(status, 40)
		summary = webAuditSafeString(summary, 180)
		if id == "" || status == "" {
			return
		}
		item := map[string]any{"id": id, "status": status}
		if summary != "" {
			item["summary"] = summary
		}
		if cause = webAuditSafeString(cause, 80); cause != "" {
			item["cause"] = cause
		}
		if nextAction = webAuditSafeString(nextAction, 220); nextAction != "" {
			item["next_action"] = nextAction
		}
		items = append(items, item)
	}

	intent := webAuditSafeString(plan["intent"], 80)
	reportIntent := webAuditSafeString(report["intent"], 80)
	if intent != "" && reportIntent == intent {
		add("intent", "matched", "final report preserved planned intent "+intent, "", "")
	} else if intent != "" {
		add("intent", "missing", "planned intent was not preserved in final report", "intent_not_preserved", "复核任务意图识别并重新生成执行计划。")
	}

	validationChecks := webAuditMapList(plan["validation_checks"])
	validation := webAuditMap(report["validation"])
	validationStatus := webAuditSafeString(validation["status"], 60)
	if len(validationChecks) > 0 && validationStatus != "" && validationStatus != "not_run" {
		add("validation", "executed", "planned validation completed with status "+validationStatus, "", "")
	} else if len(validationChecks) > 0 {
		add("validation", "missing", "planned validation checks were not executed", "validation_not_run", webFinalReportPlannedValidationNextAction(validationChecks))
	}

	plannedRunner := webAuditMap(plan["runner_plan"])
	reportRunner := webAuditMap(report["runner_plan"])
	if len(plannedRunner) > 0 && len(reportRunner) > 0 {
		plannedMode := webAuditSafeString(plannedRunner["execution_mode"], 80)
		reportMode := webAuditSafeString(reportRunner["execution_mode"], 80)
		if plannedMode == "" || plannedMode == reportMode {
			add("runner", "matched", "runner mode "+reportMode, "", "")
		} else {
			add("runner", "changed", "planned "+plannedMode+", final "+reportMode, "runner_mode_changed", "复核运行器配置，确认是否应保持 "+plannedMode+" 或接受 "+reportMode+"。")
		}
	} else if len(plannedRunner) > 0 {
		add("runner", "missing", "planned runner was not reported", "runner_not_reported", "复核 runner 计划生成和 final_report runner_plan 写入链路。")
	}

	recent := webAuditMap(plan["recent_run_context"])
	if len(recent) > 0 {
		if failure := webAuditValidationFailure(report["validation_failure"]); len(failure) > 0 {
			add("recent_failure", "used", "final report kept failed validation "+webFinalReportValidationFailureLabel(failure), "", "")
		} else {
			add("recent_failure", "checked", "recent run context was available", "", "")
		}
	}

	quality := webAuditMapList(plan["quality_checks"])
	if len(quality) > 0 {
		missing := 0
		for _, item := range quality {
			if webAuditSafeString(item["status"], 40) != "passed" {
				missing++
			}
		}
		if missing == 0 {
			add("quality_checks", "passed", "all plan quality checks passed", "", "")
		} else {
			add("quality_checks", "review", fmt.Sprintf("%d plan quality checks need review", missing), "plan_quality_incomplete", "复核 execution_plan quality_checks，补齐缺失的意图、验证或 runner 信息。")
		}
	}

	if len(items) == 0 {
		return nil
	}
	status := "aligned"
	for _, item := range items {
		switch item["status"] {
		case "missing", "changed", "review":
			status = "review"
		}
	}
	review := map[string]any{
		"status":                   status,
		"items":                    items,
		"planned_validation_count": len(validationChecks),
	}
	if policy := webFinalReportRetryPolicy(items); len(policy) > 0 {
		review["retry_policy"] = policy
	}
	return review
}

func webFinalReportPlannedValidationNextAction(checks []map[string]any) string {
	for _, check := range checks {
		if command := webAuditSafeString(check["command"], 180); command != "" {
			return "运行计划中的验证命令：" + command
		}
		if title := webAuditSafeString(check["title"], 120); title != "" {
			return "运行计划中的验证项：" + title
		}
		if id := webAuditSafeString(check["id"], 120); id != "" {
			return "运行计划中的验证项：" + id
		}
	}
	return "运行计划中的验证检查。"
}

func webFinalReportRetryPolicy(items []map[string]any) map[string]any {
	for _, item := range items {
		status := webAuditSafeString(item["status"], 40)
		if status != "missing" && status != "changed" && status != "review" {
			continue
		}
		cause := webAuditSafeString(item["cause"], 80)
		nextAction := webAuditSafeString(item["next_action"], 220)
		policy := map[string]any{
			"cause":              cause,
			"source_item":        webAuditSafeString(item["id"], 80),
			"next_action":        nextAction,
			"auto_retry_allowed": false,
		}
		switch cause {
		case "validation_not_run":
			policy["decision"] = "retry_validation"
			policy["auto_retry_allowed"] = true
			policy["reason"] = "planned validation did not run and can be retried without changing files"
		case "runner_mode_changed", "runner_not_reported":
			policy["decision"] = "manual_review"
			policy["reason"] = "runner mismatch can change execution semantics"
		case "intent_not_preserved", "plan_quality_incomplete":
			policy["decision"] = "replan"
			policy["reason"] = "execution plan should be regenerated before retry"
		default:
			policy["decision"] = "manual_review"
			policy["reason"] = "plan review needs human or higher-level policy review"
		}
		return policy
	}
	return nil
}

func webFinalReportValidation(checklist release.Checklist, events []map[string]any) map[string]any {
	if len(checklist.Runs) > 0 {
		return webFinalReportValidationFromChecklist(checklist)
	}
	if data := webFinalReportLatestValidationSummary(events); len(data) > 0 {
		return webFinalReportValidationFromEventData(data)
	}
	return map[string]any{"status": "not_run"}
}

func webFinalReportValidationFromChecklist(checklist release.Checklist) map[string]any {
	results := make([]map[string]any, 0, min(len(checklist.Runs), webFinalReportResultLimit))
	for _, run := range checklist.Runs {
		if len(results) >= webFinalReportResultLimit {
			break
		}
		item := map[string]any{
			"id":     truncateForWebEvent(webRuntimeLogMessage(run.Definition.ID), 80),
			"title":  truncateForWebEvent(webRuntimeLogMessage(run.Definition.Title), 120),
			"status": string(run.Status),
		}
		if cmd := strings.TrimSpace(run.Definition.Command); cmd != "" {
			item["command"] = truncateForWebEvent(webRuntimeLogMessage(cmd), 180)
		}
		if summary := strings.TrimSpace(run.Summary); summary != "" {
			item["summary"] = truncateForWebEvent(webRuntimeLogMessage(summary), 240)
		}
		results = append(results, item)
	}
	counts := checklist.Counts()
	return map[string]any{
		"status":  webFinalReportValidationStatus(counts),
		"counts":  webFinalReportCounts(counts),
		"results": results,
	}
}

func webFinalReportValidationStatus(counts map[release.Status]int) string {
	switch {
	case counts[release.StatusFailed] > 0:
		return "failed"
	case counts[release.StatusPending] > 0 || counts[release.StatusRunning] > 0:
		return "pending"
	case counts[release.StatusPassed] > 0:
		return "passed"
	case counts[release.StatusSkipped] > 0:
		return "skipped"
	default:
		return "not_run"
	}
}

func webFinalReportCounts(counts map[release.Status]int) map[string]int {
	out := make(map[string]int, len(counts))
	for status, count := range counts {
		out[string(status)] = count
	}
	return out
}

func webFinalReportLatestValidationSummary(events []map[string]any) map[string]any {
	for i := len(events) - 1; i >= 0; i-- {
		if events[i]["event"] != "validation_summary" {
			continue
		}
		data, _ := events[i]["data"].(map[string]any)
		if len(data) > 0 {
			return data
		}
	}
	return nil
}

func webFinalReportErrorFromEvents(events []map[string]any) string {
	for i := len(events) - 1; i >= 0; i-- {
		name, _ := events[i]["event"].(string)
		if name != "error" && name != "abort" && name != "exit" {
			continue
		}
		msg := strings.TrimSpace(fmt.Sprint(events[i]["data"]))
		if msg != "" && msg != "<nil>" {
			return msg
		}
	}
	return ""
}

func webFinalReportValidationFromEventData(data map[string]any) map[string]any {
	status := strings.TrimSpace(fmt.Sprint(data["status"]))
	if status == "" || status == "<nil>" {
		status = "unknown"
	}
	out := map[string]any{"status": status}
	if msg := strings.TrimSpace(fmt.Sprint(data["message"])); msg != "" && msg != "<nil>" {
		out["message"] = truncateForWebEvent(webRuntimeLogMessage(msg), 220)
	}
	if results := webFinalReportResultsAny(data["results"]); len(results) > 0 {
		out["results"] = results
	}
	if counts := webFinalReportCountsAny(data["counts"]); len(counts) > 0 {
		out["counts"] = counts
	}
	return out
}

func webFinalReportResultsAny(raw any) []map[string]any {
	var items []any
	switch v := raw.(type) {
	case []map[string]any:
		items = make([]any, 0, len(v))
		for _, item := range v {
			items = append(items, item)
		}
	case []any:
		items = v
	default:
		return nil
	}
	out := make([]map[string]any, 0, min(len(items), webFinalReportResultLimit))
	for _, rawItem := range items {
		if len(out) >= webFinalReportResultLimit {
			break
		}
		item, _ := rawItem.(map[string]any)
		if len(item) == 0 {
			continue
		}
		result := map[string]any{}
		for _, key := range []string{"id", "title", "status", "command", "summary"} {
			val := strings.TrimSpace(fmt.Sprint(item[key]))
			if val != "" && val != "<nil>" {
				result[key] = truncateForWebEvent(webRuntimeLogMessage(val), 220)
			}
		}
		if len(result) > 0 {
			out = append(out, result)
		}
	}
	return out
}

func webFinalReportCountsAny(raw any) map[string]int {
	out := map[string]int{}
	switch v := raw.(type) {
	case map[release.Status]int:
		for key, val := range v {
			out[string(key)] = val
		}
	case map[string]int:
		for key, val := range v {
			out[key] = val
		}
	case map[string]any:
		for key, val := range v {
			if n, ok := webFinalReportInt(val); ok {
				out[key] = n
			}
		}
	}
	return out
}

func webFinalReportChangedFiles(pr *pollRequest, events []map[string]any) []map[string]any {
	out := make([]map[string]any, 0, webFinalReportChangedFileLimit)
	seen := map[string]struct{}{}
	add := func(item map[string]any) {
		if len(out) >= webFinalReportChangedFileLimit {
			return
		}
		path, _ := item["path"].(string)
		path = strings.TrimSpace(path)
		if path == "" {
			return
		}
		if _, ok := seen[path]; ok {
			return
		}
		seen[path] = struct{}{}
		out = append(out, item)
	}
	for _, evt := range events {
		if len(out) >= webFinalReportChangedFileLimit {
			break
		}
		data, _ := evt["data"].(map[string]any)
		if len(data) == 0 {
			continue
		}
		item := webFinalReportChangedFile(data["diff"])
		add(item)
	}
	for _, item := range webFinalReportGitSnapshotFiles(pr) {
		add(item)
	}
	return out
}

func webFinalReportGitSnapshotFiles(pr *pollRequest) []map[string]any {
	if pr == nil || pr.metadata == nil {
		return nil
	}
	workingDir, _ := pr.metadata["working_dir"].(string)
	if strings.TrimSpace(workingDir) == "" {
		return nil
	}
	summary := webGitSummaryFor(workingDir)
	if len(summary.Files) == 0 {
		return nil
	}
	out := make([]map[string]any, 0, min(len(summary.Files), webFinalReportChangedFileLimit))
	for _, file := range summary.Files {
		item := webFinalReportChangedFileItem(file.Path, webFinalReportGitFileKind(file), webFinalReportGitFileSummary(file), file.Truncated)
		if item == nil {
			continue
		}
		item["source"] = "git_snapshot"
		out = append(out, item)
		if len(out) >= webFinalReportChangedFileLimit {
			break
		}
	}
	return out
}

func webFinalReportGitFileKind(file webGitFileSummary) string {
	switch {
	case strings.TrimSpace(file.Group) != "":
		return file.Group
	case strings.TrimSpace(file.Unstaged) != "":
		return file.Unstaged
	case strings.TrimSpace(file.Staged) != "":
		return file.Staged
	default:
		return "changed"
	}
}

func webFinalReportGitFileSummary(file webGitFileSummary) string {
	parts := make([]string, 0, 4)
	if file.Staged != "" {
		parts = append(parts, "staged "+file.Staged)
	}
	if file.Unstaged != "" {
		parts = append(parts, "worktree "+file.Unstaged)
	}
	if file.Added > 0 {
		parts = append(parts, fmt.Sprintf("+%d", file.Added))
	}
	if file.Removed > 0 {
		parts = append(parts, fmt.Sprintf("-%d", file.Removed))
	}
	return strings.Join(parts, ", ")
}

func webFinalReportChangedFile(raw any) map[string]any {
	switch diff := raw.(type) {
	case *webPermissionDiff:
		if diff == nil {
			return nil
		}
		return webFinalReportChangedFileItem(diff.File, diff.Kind, diff.Summary, diff.Truncated)
	case webPermissionDiff:
		return webFinalReportChangedFileItem(diff.File, diff.Kind, diff.Summary, diff.Truncated)
	case map[string]any:
		path := strings.TrimSpace(fmt.Sprint(diff["file"]))
		kind := strings.TrimSpace(fmt.Sprint(diff["kind"]))
		summary := strings.TrimSpace(fmt.Sprint(diff["summary"]))
		truncated, _ := diff["truncated"].(bool)
		return webFinalReportChangedFileItem(path, kind, summary, truncated)
	default:
		return nil
	}
}

func webFinalReportChangedFileItem(path, kind, summary string, truncated bool) map[string]any {
	path = strings.TrimSpace(path)
	if path == "" {
		return nil
	}
	item := map[string]any{
		"path": truncateForWebEvent(webRuntimeLogMessage(path), 220),
	}
	if kind = strings.TrimSpace(kind); kind != "" {
		item["kind"] = truncateForWebEvent(webRuntimeLogMessage(kind), 60)
	}
	if summary = strings.TrimSpace(summary); summary != "" {
		item["summary"] = truncateForWebEvent(webRuntimeLogMessage(summary), 180)
	}
	if truncated {
		item["truncated"] = true
	}
	return item
}

func webFinalReportSummary(status string, validation map[string]any, retryCount int, errText string) string {
	validationStatus := strings.TrimSpace(fmt.Sprint(validation["status"]))
	switch status {
	case "done":
		switch validationStatus {
		case "passed":
			if retryCount > 0 {
				return "任务已完成，自动验证在重试后通过。"
			}
			return "任务已完成，自动验证通过。"
		case "skipped":
			return "任务已完成，自动验证已跳过。"
		case "not_run", "":
			return "任务已完成，未运行自动验证。"
		default:
			return "任务已完成，验证状态为 " + validationStatus + "。"
		}
	case "aborted":
		return "任务已中止。"
	case "failed":
		msg := truncateForWebEvent(webRuntimeLogMessage(errText), 180)
		if msg == "" {
			msg = "任务失败。"
		}
		return msg
	default:
		return "任务结束，状态为 " + status + "。"
	}
}

func webFinalReportRisks(status string, validation map[string]any, errText string) []string {
	risks := make([]string, 0, webFinalReportRiskLimit)
	add := func(text string) {
		if len(risks) >= webFinalReportRiskLimit {
			return
		}
		text = truncateForWebEvent(webRuntimeLogMessage(text), 220)
		if text != "" {
			risks = append(risks, text)
		}
	}
	if status != "done" {
		if strings.TrimSpace(errText) != "" {
			add(errText)
		} else {
			add("任务未正常完成")
		}
	}
	switch strings.TrimSpace(fmt.Sprint(validation["status"])) {
	case "failed":
		add("存在失败验证项")
		if results, ok := validation["results"].([]map[string]any); ok {
			for _, item := range results {
				if fmt.Sprint(item["status"]) != "failed" {
					continue
				}
				label := strings.TrimSpace(fmt.Sprint(item["title"]))
				if label == "" || label == "<nil>" {
					label = strings.TrimSpace(fmt.Sprint(item["id"]))
				}
				summary := strings.TrimSpace(fmt.Sprint(item["summary"]))
				if summary != "" && summary != "<nil>" {
					add(label + ": " + summary)
				} else {
					add(label)
				}
			}
		}
	case "not_run":
		add("未运行自动验证")
	case "skipped":
		add("自动验证已跳过")
	}
	return risks
}

func webFinalReportRisksWithEvidence(raw any, gate webEvidenceGateResult) []string {
	risks := webFinalReportStringSlice(raw)
	for _, id := range gate.Missing {
		if len(risks) >= webFinalReportRiskLimit {
			break
		}
		risks = append(risks, "缺少任务证据："+id)
	}
	return uniqueStrings(risks)
}

func webFinalReportRisksWithPlanReview(raw any, review map[string]any) []string {
	risks := webFinalReportStringSlice(raw)
	for _, item := range webAuditMapList(review["items"]) {
		status := webAuditSafeString(item["status"], 40)
		if status != "missing" && status != "changed" && status != "review" {
			continue
		}
		if len(risks) >= webFinalReportRiskLimit {
			break
		}
		id := webAuditSafeString(item["id"], 80)
		cause := webAuditSafeString(item["cause"], 80)
		if cause != "" {
			risks = append(risks, "计划复盘异常："+id+"（"+cause+"）")
		} else {
			risks = append(risks, "计划复盘异常："+id)
		}
	}
	return uniqueStrings(risks)
}

func webFinalReportNextStepsWithEvidence(raw any, gate webEvidenceGateResult) []string {
	steps := webFinalReportStringSlice(raw)
	if len(gate.Missing) > 0 {
		steps = append([]string{"补齐缺失任务证据后再交付：" + strings.Join(gate.Missing, ", ")}, steps...)
	}
	return uniqueStrings(steps)
}

func webFinalReportNextStepsWithPlanReview(raw any, review map[string]any) []string {
	steps := webFinalReportStringSlice(raw)
	for _, item := range webAuditMapList(review["items"]) {
		status := webAuditSafeString(item["status"], 40)
		if status != "missing" && status != "changed" && status != "review" {
			continue
		}
		nextAction := webAuditSafeString(item["next_action"], 220)
		if nextAction == "" {
			continue
		}
		return uniqueStrings(append([]string{nextAction}, steps...))
	}
	return uniqueStrings(steps)
}

func webFinalReportStringSlice(raw any) []string {
	switch v := raw.(type) {
	case []string:
		return append([]string(nil), v...)
	case []any:
		out := make([]string, 0, len(v))
		for _, item := range v {
			if text := strings.TrimSpace(fmt.Sprint(item)); text != "" && text != "<nil>" {
				out = append(out, text)
			}
		}
		return out
	default:
		return nil
	}
}

func webFinalReportNextStepsWithValidationFailure(raw any, failure map[string]any) []string {
	steps := webFinalReportStringSlice(raw)
	label := webFinalReportValidationFailureLabel(failure)
	command := strings.TrimSpace(fmt.Sprint(failure["command"]))
	summary := strings.TrimSpace(fmt.Sprint(failure["summary"]))
	specific := ""
	if command != "" && command != "<nil>" {
		specific = "修复验证项 " + label + " 后重新运行：" + command
	} else {
		specific = "修复验证项 " + label + " 后重新运行对应验证。"
	}
	if summary != "" && summary != "<nil>" {
		steps = append([]string{specific, "优先查看失败摘要：" + summary}, steps...)
	} else {
		steps = append([]string{specific}, steps...)
	}
	return uniqueStrings(steps)
}

func webFinalReportFirstFailedValidation(validation map[string]any) map[string]any {
	if strings.ToLower(strings.TrimSpace(fmt.Sprint(validation["status"]))) != "failed" {
		return nil
	}
	for _, item := range webAuditMapList(validation["results"]) {
		switch strings.ToLower(strings.TrimSpace(fmt.Sprint(item["status"]))) {
		case "failed", "error":
		default:
			continue
		}
		out := map[string]any{}
		for _, key := range []string{"id", "title", "command", "summary"} {
			if text := webAuditSafeString(item[key], 220); text != "" {
				out[key] = text
			}
		}
		if len(out) > 0 {
			return out
		}
	}
	return nil
}

func webFinalReportValidationFailureLabel(failure map[string]any) string {
	for _, key := range []string{"title", "id"} {
		if text := strings.TrimSpace(fmt.Sprint(failure[key])); text != "" && text != "<nil>" {
			return text
		}
	}
	return "unknown"
}

func webFinalReportNextSteps(status string, validation map[string]any) []string {
	switch {
	case status == "aborted":
		return []string{"确认是否需要恢复任务并重新执行。"}
	case status != "done":
		return []string{"根据错误事件修复后重新运行任务。"}
	case fmt.Sprint(validation["status"]) == "failed":
		return []string{"修复失败验证项后重新运行验证。"}
	case fmt.Sprint(validation["status"]) == "not_run":
		return []string{"按任务类型补充人工或自动验证。"}
	default:
		return []string{"进入人工复核或后续交付流程。"}
	}
}

func webFinalReportRetryCount(events []map[string]any) int {
	count := 0
	for _, evt := range events {
		if evt["event"] == "execution_retry" || evt["event"] == "research_retry" {
			count++
		}
	}
	return count
}

func webFinalReportDurationMs(events []map[string]any) int64 {
	var first int64
	var last int64
	for _, evt := range events {
		if evt["event"] != "task_run" {
			continue
		}
		data, _ := evt["data"].(map[string]any)
		if ts, ok := webFinalReportInt64(data["timestamp_ms"]); ok {
			if first == 0 {
				first = ts
			}
			last = ts
		}
	}
	if first == 0 || last <= first {
		return 0
	}
	return last - first
}

func webFinalReportInt(raw any) (int, bool) {
	switch v := raw.(type) {
	case int:
		return v, true
	case int64:
		return int(v), true
	case float64:
		return int(v), true
	default:
		return 0, false
	}
}

func webFinalReportInt64(raw any) (int64, bool) {
	switch v := raw.(type) {
	case int:
		return int64(v), true
	case int64:
		return v, true
	case float64:
		return int64(v), true
	default:
		return 0, false
	}
}
