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
	data := map[string]any{
		"session_id":      sessionID,
		"run_id":          runID,
		"status":          status,
		"summary":         webFinalReportSummary(status, validation, retryCount, errText),
		"validation":      validation,
		"retry_count":     retryCount,
		"timestamp_ms":    time.Now().UnixMilli(),
		"remaining_risks": webFinalReportRisks(status, validation, errText),
		"next_steps":      webFinalReportNextSteps(status, validation),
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
	if files := webFinalReportChangedFiles(events); len(files) > 0 {
		data["changed_files"] = files
	}
	return map[string]any{"event": "final_report", "data": data}
}

func (pr *pollRequest) eventSnapshot() []map[string]any {
	if pr == nil {
		return nil
	}
	pr.mu.Lock()
	defer pr.mu.Unlock()
	return append([]map[string]any(nil), pr.events...)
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
		for _, key := range []string{"id", "title", "status", "summary"} {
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

func webFinalReportChangedFiles(events []map[string]any) []map[string]any {
	out := make([]map[string]any, 0, webFinalReportChangedFileLimit)
	seen := map[string]struct{}{}
	for _, evt := range events {
		if len(out) >= webFinalReportChangedFileLimit {
			break
		}
		data, _ := evt["data"].(map[string]any)
		if len(data) == 0 {
			continue
		}
		item := webFinalReportChangedFile(data["diff"])
		path, _ := item["path"].(string)
		if path == "" {
			continue
		}
		if _, ok := seen[path]; ok {
			continue
		}
		seen[path] = struct{}{}
		out = append(out, item)
	}
	return out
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
		if evt["event"] == "execution_retry" {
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
