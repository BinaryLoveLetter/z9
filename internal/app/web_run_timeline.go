package app

import (
	"fmt"
	"strings"
	"time"
)

const webRunTimelineItemLimit = 40

func webRunTimelineArtifactEvent(pr *pollRequest) map[string]any {
	if pr == nil {
		return nil
	}
	runID := strings.TrimSpace(pr.runID)
	sessionID := strings.TrimSpace(pr.sessionID)
	if runID == "" || sessionID == "" {
		return nil
	}
	items := webRunTimelineItems(pr.eventSnapshot())
	if len(items) == 0 {
		return nil
	}
	return map[string]any{"event": "run_artifact", "data": map[string]any{
		"session_id":    sessionID,
		"run_id":        runID,
		"request_id":    strings.TrimSpace(pr.requestID),
		"artifact_type": "timeline",
		"summary":       fmt.Sprintf("%d timeline events captured", len(items)),
		"items":         items,
		"timestamp_ms":  time.Now().UnixMilli(),
	}}
}

func webRunTimelineItems(events []map[string]any) []map[string]any {
	items := make([]map[string]any, 0, min(len(events), webRunTimelineItemLimit))
	for _, evt := range events {
		if len(items) >= webRunTimelineItemLimit {
			break
		}
		name, _ := evt["event"].(string)
		item := webRunTimelineItem(name, evt["data"])
		if len(item) == 0 {
			continue
		}
		items = append(items, item)
	}
	return items
}

func webRunTimelineItem(eventName string, rawData any) map[string]any {
	data, _ := rawData.(map[string]any)
	item := map[string]any{}
	switch eventName {
	case "tool":
		item["kind"] = "tool"
		copyTimelineString(item, data, "name", "name", 120)
		copyTimelineString(item, data, "status", "status", 40)
		copyTimelineString(item, data, "target", "target", 180)
		copyTimelineString(item, data, "id", "call_id", 100)
	case "tool_result":
		item["kind"] = "tool_result"
		copyTimelineString(item, data, "name", "name", 120)
		copyTimelineString(item, data, "status", "status", 40)
		copyTimelineString(item, data, "target", "target", 180)
		copyTimelineString(item, data, "callId", "call_id", 100)
		if isErr, ok := data["isError"].(bool); ok {
			item["is_error"] = isErr
		}
		if summary, ok := data["test_summary"].(*webTestSummary); ok && summary != nil {
			item["test_status"] = truncateForWebEvent(summary.Status, 60)
			item["test_command"] = truncateForWebEvent(webRuntimeLogMessage(summary.Command), 180)
		}
	case "validation_start":
		item["kind"] = "validation_start"
		item["status"] = "running"
		copyTimelineString(item, data, "message", "summary", 220)
	case "validation_summary":
		item["kind"] = "validation_summary"
		copyTimelineString(item, data, "status", "status", 60)
		copyTimelineString(item, data, "message", "summary", 220)
	case "execution_retry":
		item["kind"] = "execution_retry"
		item["status"] = "retrying"
	case "error", "abort":
		item["kind"] = eventName
		item["status"] = eventName
		if text := strings.TrimSpace(fmt.Sprint(rawData)); text != "" && text != "<nil>" {
			item["summary"] = truncateForWebEvent(webRuntimeLogMessage(text), 220)
		}
	default:
		return nil
	}
	if data != nil {
		if ts, ok := webFinalReportInt64(data["timestamp_ms"]); ok && ts > 0 {
			item["timestamp_ms"] = ts
		}
	}
	return item
}

func copyTimelineString(out map[string]any, data map[string]any, from, to string, limit int) {
	if out == nil || data == nil {
		return
	}
	text := strings.TrimSpace(fmt.Sprint(data[from]))
	if text == "" || text == "<nil>" {
		return
	}
	out[to] = truncateForWebEvent(webRuntimeLogMessage(text), limit)
}
