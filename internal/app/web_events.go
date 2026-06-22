package app

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/alaric-ai/alaric/internal/harness"
	"github.com/alaric-ai/alaric/internal/types"
)

var goTestPackageLineRE = regexp.MustCompile(`^(ok|FAIL|\?)\s+(\S+)(?:\s+([0-9.]+s|\[[^\]]+\]))?`)

// ============================================================================
// 事件转换
// ============================================================================

func harnessEventToMap(event harness.Event) map[string]any {
	return harnessEventToMapWithState(event, nil)
}

func harnessEventToMapWithState(event harness.Event, toolCalls map[string]webToolCallState) map[string]any {
	return webSafeRuntimeEvent(harnessEventToMapWithStateRaw(event, toolCalls))
}

func harnessEventToMapWithStateRaw(event harness.Event, toolCalls map[string]webToolCallState) map[string]any {
	switch event.Type {
	case harness.EventTurnStarted:
		if turn, ok := event.Data.(int); ok {
			return map[string]any{"event": "turn_start", "data": map[string]int{"turn": turn}}
		}
	case harness.EventTurnComplete:
		return map[string]any{"event": "turn_done", "data": "{}"}
	case harness.EventContentDelta:
		if delta, ok := event.Data.(string); ok {
			return map[string]any{"event": "delta", "data": delta}
		}
	case harness.EventContentDone:
		if text, ok := event.Data.(string); ok {
			return map[string]any{"event": "content_done", "data": text}
		}
	case harness.EventToolCall:
		if td, ok := event.Data.(harness.ToolCallData); ok {
			if toolCalls != nil && td.ID != "" {
				toolCalls[td.ID] = webToolCallState{Name: td.Name, Input: copyWebToolInput(td.Input)}
			}
			return map[string]any{"event": "tool", "data": map[string]any{
				"id": td.ID, "name": td.Name, "input": td.Input, "status": td.Status,
				"target": webToolTarget(td.Name, td.Input), "timestamp_ms": time.Now().UnixMilli(),
				"diff": webToolDiffFor(td.Name, td.Input),
			}}
		}
	case harness.EventToolResult:
		if tr, ok := event.Data.(harness.ToolResultData); ok {
			status := "done"
			if tr.IsError {
				status = "error"
			}
			var diff *webPermissionDiff
			var testSummary *webTestSummary
			if toolCalls != nil {
				if call, ok := toolCalls[tr.CallID]; ok {
					diff = webToolDiffFor(call.Name, call.Input)
					testSummary = webTestSummaryForTool(call.Name, call.Input, tr.Content, tr.IsError)
				}
			}
			target := webToolResultTarget(tr)
			if diff != nil && strings.TrimSpace(diff.File) != "" {
				target = truncateForWebEvent(diff.File, 120)
			}
			return map[string]any{"event": "tool_result", "data": map[string]any{
				"name": tr.Name, "content": tr.Content, "isError": tr.IsError,
				"callId": tr.CallID, "file": tr.File, "status": status,
				"error_cause": tr.ErrorCause,
				"target":      target, "timestamp_ms": time.Now().UnixMilli(),
				"diff": diff, "test_summary": testSummary,
			}}
		}
	case harness.EventError:
		if errStr, ok := event.Data.(string); ok {
			return map[string]any{"event": "error", "data": errStr}
		}
	case harness.EventBudgetExceeded:
		return map[string]any{"event": "budget", "data": "budget exceeded"}
	case harness.EventCompact:
		if info, ok := event.Data.(string); ok {
			return map[string]any{"event": "compact", "data": info}
		}
	case harness.EventThinking:
		if delta, ok := event.Data.(string); ok {
			return map[string]any{"event": "thinking", "data": delta}
		}
	case harness.EventUsage:
		if u, ok := event.Data.(harness.UsageData); ok {
			return map[string]any{"event": "usage", "data": map[string]any{
				"input": u.InputTokens, "output": u.OutputTokens,
			}}
		}
	case harness.EventTransactionStart, harness.EventTransactionCommit, harness.EventTransactionRollback:
		if td, ok := event.Data.(harness.TransactionData); ok {
			return map[string]any{"event": string(event.Type), "data": map[string]any{
				"operation": td.Operation, "stash_ref": td.StashRef, "working_dir": td.WorkingDir,
			}}
		}
	}
	return nil
}

func copyWebToolInput(input map[string]any) map[string]any {
	if input == nil {
		return nil
	}
	out := make(map[string]any, len(input))
	for key, val := range input {
		out[key] = val
	}
	return out
}

func webToolDiffFor(toolName string, input map[string]any) *webPermissionDiff {
	if toolName == "" || input == nil {
		return nil
	}
	return webPermissionDiffFor(types.PermissionRequestData{
		ToolName: toolName,
		Input:    input,
	})
}

func webToolTarget(name string, input map[string]any) string {
	if len(input) == 0 {
		return name
	}
	preferred := []string{"file_path", "path", "command", "pattern", "query", "url"}
	for _, key := range preferred {
		if val, ok := input[key]; ok && val != nil {
			text := fmt.Sprintf("%v", val)
			if strings.TrimSpace(text) != "" {
				return truncateForWebEvent(text, 120)
			}
		}
	}
	for key, val := range input {
		if val == nil {
			continue
		}
		text := strings.TrimSpace(fmt.Sprintf("%s=%v", key, val))
		if text != "" {
			return truncateForWebEvent(text, 120)
		}
	}
	return name
}

func webToolResultTarget(tr harness.ToolResultData) string {
	if strings.TrimSpace(tr.File) != "" {
		return truncateForWebEvent(tr.File, 120)
	}
	return truncateForWebEvent(tr.Name, 120)
}

func webTestSummaryForTool(name string, input map[string]any, output string, isErr bool) *webTestSummary {
	if name != "bash" {
		return nil
	}
	command := webInputString(input, "command")
	if !strings.Contains(command, "go test") {
		return nil
	}
	if summary := webGoTestJSONSummary(command, output, isErr); summary != nil {
		return summary
	}
	summary := &webTestSummary{
		Command: command,
		Status:  "passed",
	}
	if isErr {
		summary.Status = "failed"
	}
	lines := splitWebLines(output)
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		if match := goTestPackageLineRE.FindStringSubmatch(trimmed); match != nil {
			status := match[1]
			switch status {
			case "ok":
				status = "passed"
			case "FAIL":
				status = "failed"
				summary.Status = "failed"
			default:
				status = "skipped"
			}
			pkg := webTestPackageInfo{Package: match[2], Status: status}
			if len(match) > 3 {
				pkg.Duration = strings.Trim(match[3], "[]")
			}
			summary.Packages = append(summary.Packages, pkg)
			continue
		}
		if strings.HasPrefix(trimmed, "--- FAIL:") || strings.HasPrefix(trimmed, "FAIL") || strings.Contains(trimmed, ": expected ") || strings.Contains(trimmed, ": got ") {
			summary.Failures = append(summary.Failures, truncateForWebEvent(trimmed, 240))
			if summary.Status != "failed" && strings.HasPrefix(trimmed, "FAIL") {
				summary.Status = "failed"
			}
			continue
		}
		if isErr && len(summary.Failures) < webTestFailureLimit && i < len(lines) {
			if strings.Contains(trimmed, "Error") || strings.Contains(trimmed, "panic") {
				summary.Failures = append(summary.Failures, truncateForWebEvent(trimmed, 240))
			}
		}
		if len(summary.Failures) > webTestFailureLimit {
			summary.Failures = summary.Failures[:webTestFailureLimit]
		}
	}
	if len(summary.Packages) == 0 && len(summary.Failures) == 0 && strings.TrimSpace(output) == "" {
		return nil
	}
	return summary
}

func webGoTestJSONSummary(command, output string, isErr bool) *webTestSummary {
	lines := splitWebLines(output)
	summary := &webTestSummary{Command: command, Status: "passed"}
	if isErr {
		summary.Status = "failed"
	}
	seenJSON := false
	packages := make(map[string]int)
	type goTestJSONEvent struct {
		Action  string  `json:"Action"`
		Package string  `json:"Package"`
		Test    string  `json:"Test"`
		Output  string  `json:"Output"`
		Elapsed float64 `json:"Elapsed"`
	}
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || !strings.HasPrefix(line, "{") {
			continue
		}
		var evt goTestJSONEvent
		if err := json.Unmarshal([]byte(line), &evt); err != nil {
			continue
		}
		seenJSON = true
		pkg := strings.TrimSpace(evt.Package)
		switch evt.Action {
		case "pass", "fail", "skip":
			if pkg == "" {
				continue
			}
			status := map[string]string{"pass": "passed", "fail": "failed", "skip": "skipped"}[evt.Action]
			item := webTestPackageInfo{Package: pkg, Status: status}
			if evt.Elapsed > 0 {
				item.Duration = fmt.Sprintf("%.2fs", evt.Elapsed)
			}
			if pos, ok := packages[pkg]; ok {
				summary.Packages[pos] = item
			} else {
				packages[pkg] = len(summary.Packages)
				summary.Packages = append(summary.Packages, item)
			}
			if evt.Action == "fail" {
				summary.Status = "failed"
			}
		case "output":
			text := strings.TrimSpace(evt.Output)
			if text == "" {
				continue
			}
			if strings.HasPrefix(text, "--- FAIL:") || strings.HasPrefix(text, "FAIL") || strings.Contains(text, "panic:") {
				if len(summary.Failures) < webTestFailureLimit {
					summary.Failures = append(summary.Failures, truncateForWebEvent(text, 240))
				}
				summary.Status = "failed"
			}
		}
	}
	if !seenJSON {
		return nil
	}
	return summary
}
