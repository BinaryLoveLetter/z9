package app

import (
	"fmt"
	"strings"
	"time"

	"github.com/alaric-ai/alaric/internal/runner"
)

func webRunnerEventToSessionEvents(sessionID string, event runner.Event) []map[string]any {
	sessionID = strings.TrimSpace(sessionID)
	runID := strings.TrimSpace(event.RunID)
	if sessionID == "" || runID == "" {
		return nil
	}
	switch event.Type {
	case runner.EventPrepared:
		return webRunnerTaskRunEvents(runID, sessionID, "planning", event.Message, event)
	case runner.EventStarted:
		return webRunnerTaskRunEvents(runID, sessionID, "executing", event.Message, event)
	case runner.EventCompleted:
		return webRunnerTaskRunEvents(runID, sessionID, "done", event.Message, event)
	case runner.EventFailed:
		return webRunnerTaskRunEvents(runID, sessionID, "failed", event.Message, event)
	case runner.EventCleanup:
		return webRunnerTaskRunEvents(runID, sessionID, "done", event.Message, event)
	case runner.EventArtifactReady:
		return webRunnerArtifactEvents(sessionID, event)
	default:
		return nil
	}
}

func webRunnerTaskRunEvents(runID, sessionID, status, message string, event runner.Event) []map[string]any {
	if strings.TrimSpace(message) == "" {
		message = webRunnerEventDefaultMessage(event.Type)
	}
	extra := map[string]any{
		"runner_event": string(event.Type),
	}
	if ts := webRunnerEventTimestamp(event); ts > 0 {
		extra["timestamp_ms"] = ts
	}
	evt := webTaskRunEvent(runID, sessionID, status, message, extra)
	if evt == nil {
		return nil
	}
	return []map[string]any{webSafeRuntimeEvent(evt)}
}

func webRunnerArtifactEvents(sessionID string, event runner.Event) []map[string]any {
	artifact, ok := webRunnerArtifactFromEvent(event)
	if !ok {
		return nil
	}
	out := make([]map[string]any, 0, 2)
	if evt := webRunnerTimelineArtifactEvent(sessionID, event, artifact); evt != nil {
		out = append(out, webSafeRuntimeEvent(evt))
	}
	if evt := webRunnerDiffSummaryArtifactEvent(sessionID, event, artifact); evt != nil {
		out = append(out, webSafeRuntimeEvent(evt))
	}
	return out
}

func webRunnerTimelineArtifactEvent(sessionID string, event runner.Event, artifact runner.Artifact) map[string]any {
	runID := strings.TrimSpace(event.RunID)
	if runID == "" {
		runID = strings.TrimSpace(artifact.RunID)
	}
	if strings.TrimSpace(sessionID) == "" || runID == "" {
		return nil
	}
	item := map[string]any{
		"kind":         "runner_artifact",
		"status":       webRunnerStatusLabel(artifact.Status),
		"summary":      truncateForWebEvent(webRuntimeLogMessage(webRunnerFirstNonEmptyString(artifact.Summary, artifact.ErrorMessage, event.Message)), 240),
		"timestamp_ms": webRunnerEventTimestamp(event),
	}
	if strings.TrimSpace(artifact.Worktree) != "" {
		item["target"] = truncateForWebEvent(webRuntimeLogMessage(artifact.Worktree), 220)
	}
	return map[string]any{"event": "run_artifact", "data": map[string]any{
		"session_id":    strings.TrimSpace(sessionID),
		"run_id":        runID,
		"artifact_type": "timeline",
		"summary":       "runner artifact ready",
		"items":         []map[string]any{item},
		"timestamp_ms":  webRunnerEventTimestamp(event),
	}}
}

func webRunnerDiffSummaryArtifactEvent(sessionID string, event runner.Event, artifact runner.Artifact) map[string]any {
	runID := strings.TrimSpace(event.RunID)
	if runID == "" {
		runID = strings.TrimSpace(artifact.RunID)
	}
	if strings.TrimSpace(sessionID) == "" || runID == "" || len(artifact.DiffFiles) == 0 {
		return nil
	}
	files := make([]map[string]any, 0, min(len(artifact.DiffFiles), webRunDiffSummaryFileLimit))
	for _, path := range artifact.DiffFiles {
		path = strings.TrimSpace(path)
		if path == "" {
			continue
		}
		item := map[string]any{
			"path":   truncateForWebEvent(webRuntimeLogMessage(path), 220),
			"kind":   "changed",
			"source": "runner_artifact",
		}
		if strings.TrimSpace(artifact.DiffStat) != "" {
			item["summary"] = truncateForWebEvent(webRuntimeLogMessage(artifact.DiffStat), 180)
		}
		files = append(files, item)
		if len(files) >= webRunDiffSummaryFileLimit {
			break
		}
	}
	if len(files) == 0 {
		return nil
	}
	return map[string]any{"event": "run_artifact", "data": map[string]any{
		"session_id":    strings.TrimSpace(sessionID),
		"run_id":        runID,
		"artifact_type": "diff_summary",
		"summary":       fmt.Sprintf("%d changed files from runner artifact", len(files)),
		"files":         files,
		"timestamp_ms":  webRunnerEventTimestamp(event),
	}}
}

func webRunnerArtifactFromEvent(event runner.Event) (runner.Artifact, bool) {
	if len(event.Data) == 0 {
		return runner.Artifact{}, false
	}
	switch raw := event.Data["artifact"].(type) {
	case runner.Artifact:
		return raw, true
	case *runner.Artifact:
		if raw != nil {
			return *raw, true
		}
	case map[string]any:
		artifact := runner.Artifact{
			RunID:        strings.TrimSpace(fmt.Sprint(raw["run_id"])),
			Summary:      strings.TrimSpace(fmt.Sprint(raw["summary"])),
			DiffStat:     strings.TrimSpace(fmt.Sprint(raw["diff_stat"])),
			TestOutput:   strings.TrimSpace(fmt.Sprint(raw["test_output"])),
			ErrorMessage: strings.TrimSpace(fmt.Sprint(raw["error_message"])),
			Worktree:     strings.TrimSpace(fmt.Sprint(raw["worktree"])),
		}
		if status := strings.TrimSpace(fmt.Sprint(raw["status"])); status != "" && status != "<nil>" {
			artifact.Status = runner.Status(status)
		}
		artifact.DiffFiles = webRunnerStringList(raw["diff_files"])
		return artifact, artifact.RunID != "" || artifact.Summary != "" || len(artifact.DiffFiles) > 0
	}
	return runner.Artifact{}, false
}

func webRunnerStringList(raw any) []string {
	switch values := raw.(type) {
	case []string:
		return append([]string(nil), values...)
	case []any:
		out := make([]string, 0, len(values))
		for _, value := range values {
			if text := strings.TrimSpace(fmt.Sprint(value)); text != "" && text != "<nil>" {
				out = append(out, text)
			}
		}
		return out
	default:
		return nil
	}
}

func webRunnerStatusLabel(status runner.Status) string {
	switch status {
	case runner.StatusCompleted:
		return "done"
	case runner.StatusFailed:
		return "failed"
	case runner.StatusCanceled:
		return "aborted"
	case runner.StatusSkipped:
		return "skipped"
	default:
		if strings.TrimSpace(string(status)) != "" {
			return string(status)
		}
		return "done"
	}
}

func webRunnerEventDefaultMessage(eventType runner.EventType) string {
	switch eventType {
	case runner.EventPrepared:
		return "runner prepared"
	case runner.EventStarted:
		return "runner started"
	case runner.EventCompleted:
		return "runner completed"
	case runner.EventFailed:
		return "runner failed"
	case runner.EventCleanup:
		return "runner cleanup complete"
	default:
		return string(eventType)
	}
}

func webRunnerEventTimestamp(event runner.Event) int64 {
	if event.CreatedAt.IsZero() {
		return time.Now().UnixMilli()
	}
	return event.CreatedAt.UnixMilli()
}

func webRunnerFirstNonEmptyString(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}
	return ""
}
