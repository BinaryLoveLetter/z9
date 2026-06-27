package app

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/alaric-ai/alaric/internal/vault"
)

const (
	webRunDiffSummaryFileLimit     = 40
	webRunUnifiedDiffFileLimit     = 20
	webRunUnifiedDiffLineLimit     = 120
	webRunUnifiedDiffLineTextLimit = 240
)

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
	path := webRunSafeArtifactPath(file["path"])
	if path == "" {
		return nil
	}
	out := map[string]any{"path": path}
	for _, key := range []string{"kind", "summary", "source", "blocked_reason"} {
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

func webRunUnifiedDiffArtifactEvent(pr *pollRequest, files []map[string]any) map[string]any {
	if pr == nil {
		return nil
	}
	runID := strings.TrimSpace(pr.runID)
	sessionID := strings.TrimSpace(pr.sessionID)
	if runID == "" || sessionID == "" {
		return nil
	}
	items := webRunUnifiedDiffFiles(files)
	if len(items) == 0 {
		return nil
	}
	return map[string]any{"event": "run_artifact", "data": map[string]any{
		"session_id":    sessionID,
		"run_id":        runID,
		"request_id":    strings.TrimSpace(pr.requestID),
		"artifact_type": "unified_diff",
		"summary":       fmt.Sprintf("%d unified diff files captured", len(items)),
		"files":         items,
		"timestamp_ms":  time.Now().UnixMilli(),
	}}
}

func webRunUnifiedDiffFiles(files []map[string]any) []map[string]any {
	out := make([]map[string]any, 0, min(len(files), webRunUnifiedDiffFileLimit))
	for _, file := range files {
		if len(out) >= webRunUnifiedDiffFileLimit {
			break
		}
		item := webRunUnifiedDiffFile(file)
		if len(item) > 0 {
			out = append(out, item)
		}
	}
	return out
}

func webRunUnifiedDiffInputs(pr *pollRequest, files []map[string]any) []map[string]any {
	if pr == nil || pr.metadata == nil || len(files) == 0 {
		return nil
	}
	workingDir, _ := pr.metadata["working_dir"].(string)
	if strings.TrimSpace(workingDir) == "" {
		return nil
	}
	out := make([]map[string]any, 0, min(len(files), webRunUnifiedDiffFileLimit))
	for _, file := range files {
		if len(out) >= webRunUnifiedDiffFileLimit {
			break
		}
		item := webRunUnifiedDiffInput(workingDir, file)
		if len(item) > 0 {
			out = append(out, item)
		}
	}
	return out
}

func webRunUnifiedDiffInput(workingDir string, file map[string]any) map[string]any {
	path := webRunUnifiedDiffSafePath(file["path"])
	if path == "" {
		return nil
	}
	item := map[string]any{"path": path}
	diff, source, err := webGitDiffFor(workingDir, path, "auto")
	if err != nil {
		item["blocked_reason"] = vault.ScrubSecrets(err.Error())
		item["truncated"] = true
		return item
	}
	text, redacted := webSafeContent(diff)
	lines, truncated := parseWebGitDiffLines(text, webRunUnifiedDiffLineLimit)
	added, removed := webGitDiffStats(text)
	item["source"] = source
	item["added"] = added
	item["removed"] = removed
	item["truncated"] = truncated || redacted
	if redacted {
		item["blocked_reason"] = "sensitive content redacted"
	}
	if len(lines) > 0 {
		item["lines"] = webRunUnifiedDiffLineInputs(lines)
	}
	return item
}

func webRunUnifiedDiffLineInputs(lines []webPermissionDiffLine) []map[string]any {
	out := make([]map[string]any, 0, min(len(lines), webRunUnifiedDiffLineLimit))
	for _, line := range lines {
		if len(out) >= webRunUnifiedDiffLineLimit {
			break
		}
		kind := strings.ToLower(strings.TrimSpace(line.Type))
		switch kind {
		case "context", "add", "remove":
		default:
			kind = "meta"
		}
		out = append(out, map[string]any{
			"type": kind,
			"text": line.Text,
		})
	}
	return out
}

func webRunUnifiedDiffFile(file map[string]any) map[string]any {
	if len(file) == 0 {
		return nil
	}
	path := webRunSafeArtifactPath(file["path"])
	if path == "" {
		return nil
	}
	out := map[string]any{"path": path}
	for _, key := range []string{"source", "blocked_reason"} {
		if text := webAuditSafeString(file[key], 120); text != "" {
			out[key] = text
		}
	}
	if added, ok := webFinalReportInt(file["added"]); ok && added > 0 {
		out["added"] = added
	}
	if removed, ok := webFinalReportInt(file["removed"]); ok && removed > 0 {
		out["removed"] = removed
	}
	if truncated, ok := file["truncated"].(bool); ok {
		out["truncated"] = truncated
	}
	if lines := webRunUnifiedDiffLines(file["lines"]); len(lines) > 0 {
		out["lines"] = lines
	} else if _, blocked := out["blocked_reason"]; !blocked {
		out["blocked_reason"] = "diff lines unavailable"
	}
	return out
}

func webRunUnifiedDiffSafePath(raw any) string {
	return webRunSafeArtifactPath(raw)
}

func webRunSafeArtifactPath(raw any) string {
	path := strings.TrimSpace(fmt.Sprint(raw))
	if path == "" || path == "<nil>" {
		return ""
	}
	path = filepath.ToSlash(filepath.Clean(path))
	if path == "." || strings.HasPrefix(path, "../") || strings.HasPrefix(path, "/") || filepath.IsAbs(path) {
		return ""
	}
	if webWorkspaceSensitiveRel(path) {
		return ""
	}
	return webAuditSafeString(path, 220)
}

func webRunUnifiedDiffLines(raw any) []map[string]any {
	items := webAuditMapList(raw)
	out := make([]map[string]any, 0, min(len(items), webRunUnifiedDiffLineLimit))
	for _, item := range items {
		if len(out) >= webRunUnifiedDiffLineLimit {
			break
		}
		line := webRunUnifiedDiffLine(item)
		if len(line) > 0 {
			out = append(out, line)
		}
	}
	return out
}

func webRunUnifiedDiffLine(item map[string]any) map[string]any {
	if len(item) == 0 {
		return nil
	}
	kind := strings.ToLower(strings.TrimSpace(fmt.Sprint(item["type"])))
	switch kind {
	case "context", "add", "remove", "meta":
	default:
		return nil
	}
	text := webAuditSafeString(item["text"], webRunUnifiedDiffLineTextLimit)
	if text == "" {
		return nil
	}
	return map[string]any{
		"type": kind,
		"text": text,
	}
}
