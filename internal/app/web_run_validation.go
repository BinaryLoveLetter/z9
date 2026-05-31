package app

import (
	"fmt"
	"strings"
	"time"
)

const (
	webRunValidationEvidenceItemLimit = 20
	webRunValidationEvidenceTextLimit = 220
)

func webRunValidationEvidenceArtifactEvent(pr *pollRequest, events []map[string]any) map[string]any {
	if pr == nil {
		return nil
	}
	runID := strings.TrimSpace(pr.runID)
	sessionID := strings.TrimSpace(pr.sessionID)
	if runID == "" || sessionID == "" {
		return nil
	}
	data := webRunValidationEvidenceData(pr.metadata, events)
	if len(data) == 0 {
		return nil
	}
	data["session_id"] = sessionID
	data["run_id"] = runID
	data["request_id"] = strings.TrimSpace(pr.requestID)
	data["artifact_type"] = "validation_evidence"
	data["timestamp_ms"] = time.Now().UnixMilli()
	if _, ok := data["summary"]; !ok {
		data["summary"] = webRunValidationEvidenceSummary(data)
	}
	return map[string]any{"event": "run_artifact", "data": data}
}

func webRunValidationEvidenceData(metadata map[string]any, events []map[string]any) map[string]any {
	recommended := webRunValidationRecommended(metadata)
	executed := webRunValidationExecuted(events)
	skipped := webRunValidationSkipped(events, recommended)
	if len(recommended) == 0 && len(executed) == 0 && len(skipped) == 0 {
		return nil
	}
	status := webRunValidationEvidenceStatus(executed, skipped, recommended)
	data := map[string]any{
		"status":      status,
		"summary":     webRunValidationEvidenceSummaryParts(status, len(recommended), len(executed), len(skipped)),
		"next_action": webRunValidationEvidenceNextAction(status, executed),
	}
	if len(recommended) > 0 {
		data["recommended"] = recommended
	}
	if len(executed) > 0 {
		data["executed"] = executed
	}
	if len(skipped) > 0 {
		data["skipped"] = skipped
	}
	return data
}

func webRunValidationRecommended(metadata map[string]any) []map[string]any {
	checks := validationStrategyChecks(metadata)
	out := make([]map[string]any, 0, min(len(checks), webRunValidationEvidenceItemLimit))
	seen := map[string]struct{}{}
	for _, check := range checks {
		if len(out) >= webRunValidationEvidenceItemLimit {
			break
		}
		item := webRunValidationEvidenceCheck(check, "recommended")
		if len(item) == 0 {
			continue
		}
		key := strings.TrimSpace(fmt.Sprint(item["id"]))
		if key == "" {
			key = strings.TrimSpace(fmt.Sprint(item["title"]))
		}
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, item)
	}
	return out
}

func webRunValidationExecuted(events []map[string]any) []map[string]any {
	var out []map[string]any
	for _, evt := range events {
		if strings.TrimSpace(fmt.Sprint(evt["event"])) != "validation_summary" {
			continue
		}
		data := webAuditMap(evt["data"])
		for _, result := range webAuditMapList(data["results"]) {
			if len(out) >= webRunValidationEvidenceItemLimit {
				return out
			}
			item := webRunValidationEvidenceCheck(result, "executed")
			if len(item) == 0 {
				continue
			}
			if status := webAuditSafeString(result["status"], 60); status != "" {
				item["status"] = status
			}
			if summary := webAuditSafeString(result["summary"], webRunValidationEvidenceTextLimit); summary != "" {
				item["summary"] = summary
			}
			if command := webAuditSafeString(result["command"], webRunValidationEvidenceTextLimit); command != "" {
				item["command"] = command
			}
			out = append(out, item)
		}
	}
	return out
}

func webRunValidationSkipped(events []map[string]any, recommended []map[string]any) []map[string]any {
	out := make([]map[string]any, 0)
	seen := map[string]struct{}{}
	for _, evt := range events {
		name := strings.TrimSpace(fmt.Sprint(evt["event"]))
		data := webAuditMap(evt["data"])
		if name == "task_run" {
			for _, skipped := range webAuditMapList(data["skipped"]) {
				if len(out) >= webRunValidationEvidenceItemLimit {
					return out
				}
				item := webRunValidationEvidenceCheck(skipped, "skipped")
				if len(item) == 0 {
					continue
				}
				item["status"] = "skipped"
				if reason := webAuditSafeString(skipped["reason"], webRunValidationEvidenceTextLimit); reason != "" {
					item["reason"] = reason
				}
				key := webRunValidationEvidenceItemKey(item)
				if _, ok := seen[key]; ok {
					continue
				}
				seen[key] = struct{}{}
				out = append(out, item)
			}
			continue
		}
		if name != "validation_summary" || strings.TrimSpace(fmt.Sprint(data["status"])) != "skipped" {
			continue
		}
		message := webAuditSafeString(data["message"], webRunValidationEvidenceTextLimit)
		if message == "" {
			continue
		}
		for _, check := range recommended {
			if len(out) >= webRunValidationEvidenceItemLimit {
				return out
			}
			item := map[string]any{"source": "skipped", "status": "skipped", "reason": message}
			copyValidationEvidenceField(item, check, "id")
			copyValidationEvidenceField(item, check, "title")
			key := webRunValidationEvidenceItemKey(item)
			if _, ok := seen[key]; ok {
				continue
			}
			seen[key] = struct{}{}
			out = append(out, item)
		}
	}
	return out
}

func webRunValidationEvidenceCheck(raw map[string]any, source string) map[string]any {
	item := map[string]any{}
	for _, key := range []string{"id", "title", "command"} {
		if text := webAuditSafeString(raw[key], webRunValidationEvidenceTextLimit); text != "" {
			item[key] = text
		}
	}
	if len(item) == 0 {
		return nil
	}
	item["source"] = source
	if reason := webAuditSafeString(raw["reason"], webRunValidationEvidenceTextLimit); reason != "" {
		item["reason"] = reason
	}
	return item
}

func webRunValidationEvidenceStatus(executed, skipped, recommended []map[string]any) string {
	if len(executed) == 0 {
		if len(skipped) > 0 {
			return "skipped"
		}
		if len(recommended) > 0 {
			return "not_run"
		}
		return ""
	}
	hasFailed := false
	hasPending := false
	for _, item := range executed {
		switch strings.ToLower(strings.TrimSpace(fmt.Sprint(item["status"]))) {
		case "failed", "error":
			hasFailed = true
		case "pending", "running":
			hasPending = true
		}
	}
	if hasFailed {
		return "failed"
	}
	if hasPending {
		return "pending"
	}
	if len(skipped) > 0 {
		return "review"
	}
	return "passed"
}

func webRunValidationEvidenceSummary(data map[string]any) string {
	return webRunValidationEvidenceSummaryParts(
		webAuditSafeString(data["status"], 60),
		len(webAuditMapList(data["recommended"])),
		len(webAuditMapList(data["executed"])),
		len(webAuditMapList(data["skipped"])),
	)
}

func webRunValidationEvidenceSummaryParts(status string, recommended, executed, skipped int) string {
	status = strings.TrimSpace(status)
	if status == "" {
		status = "unknown"
	}
	return fmt.Sprintf("validation evidence %s: %d recommended, %d executed, %d skipped", status, recommended, executed, skipped)
}

func webRunValidationEvidenceNextAction(status string, executed []map[string]any) string {
	if strings.ToLower(strings.TrimSpace(status)) == "failed" {
		if failed := webRunValidationFirstFailedExecuted(executed); len(failed) > 0 {
			label := webRunValidationEvidenceItemKey(failed)
			if title := strings.TrimSpace(fmt.Sprint(failed["title"])); title != "" && title != "<nil>" {
				label = title
			}
			if command := strings.TrimSpace(fmt.Sprint(failed["command"])); command != "" && command != "<nil>" {
				return "修复验证项 " + label + " 后重新运行：" + command
			}
			return "修复验证项 " + label + " 后重新运行对应验证。"
		}
	}
	switch strings.ToLower(strings.TrimSpace(status)) {
	case "passed":
		return "验证已通过，可继续交付复核。"
	case "failed":
		return "修复失败验证项后重新运行验证。"
	case "skipped":
		return "复核跳过原因，必要时开启对应验证后重跑。"
	case "not_run":
		return "补充人工或自动验证后再交付。"
	case "pending", "review":
		return "复核验证状态和跳过项后再交付。"
	default:
		return "复核验证证据后再交付。"
	}
}

func webRunValidationFirstFailedExecuted(executed []map[string]any) map[string]any {
	for _, item := range executed {
		switch strings.ToLower(strings.TrimSpace(fmt.Sprint(item["status"]))) {
		case "failed", "error":
			return item
		}
	}
	return nil
}

func webRunValidationEvidenceItemKey(item map[string]any) string {
	key := strings.TrimSpace(fmt.Sprint(item["id"]))
	if key == "" || key == "<nil>" {
		key = strings.TrimSpace(fmt.Sprint(item["title"]))
	}
	return key
}

func copyValidationEvidenceField(out, in map[string]any, key string) {
	if text := webAuditSafeString(in[key], webRunValidationEvidenceTextLimit); text != "" {
		out[key] = text
	}
}
