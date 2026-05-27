package app

import (
	"fmt"
	"strings"
	"time"
)

const webRunDiffSummaryFileLimit = 40

func webRunDiffSummaryArtifactEvent(pr *pollRequest, files []map[string]any) map[string]any {
	if pr == nil {
		return nil
	}
	runID := strings.TrimSpace(pr.runID)
	sessionID := strings.TrimSpace(pr.sessionID)
	if runID == "" || sessionID == "" {
		return nil
	}
	items := webRunDiffSummaryFiles(files)
	if len(items) == 0 {
		return nil
	}
	return map[string]any{"event": "run_artifact", "data": map[string]any{
		"session_id":    sessionID,
		"run_id":        runID,
		"request_id":    strings.TrimSpace(pr.requestID),
		"artifact_type": "diff_summary",
		"summary":       fmt.Sprintf("%d changed files captured", len(items)),
		"files":         items,
		"timestamp_ms":  time.Now().UnixMilli(),
	}}
}

func webRunDiffSummaryFiles(files []map[string]any) []map[string]any {
	out := make([]map[string]any, 0, min(len(files), webRunDiffSummaryFileLimit))
	for _, file := range files {
		if len(out) >= webRunDiffSummaryFileLimit {
			break
		}
		item := webRunDiffSummaryFile(file)
		if len(item) > 0 {
			out = append(out, item)
		}
	}
	return out
}

func webRunDiffSummaryFile(file map[string]any) map[string]any {
	if len(file) == 0 {
		return nil
	}
	out := map[string]any{}
	for _, key := range []string{"path", "kind", "summary", "source", "blocked_reason"} {
		if text := webAuditSafeString(file[key], 220); text != "" {
			out[key] = text
		}
	}
	if truncated, ok := file["truncated"].(bool); ok {
		out["truncated"] = truncated
	}
	if len(out) == 0 {
		return nil
	}
	return out
}
