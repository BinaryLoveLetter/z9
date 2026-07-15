package app

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/alaric-ai/alaric/internal/agent"
	"github.com/alaric-ai/alaric/internal/commands"
	"github.com/alaric-ai/alaric/internal/config"
	"github.com/alaric-ai/alaric/internal/db"
	"github.com/alaric-ai/alaric/internal/harness"
	"github.com/alaric-ai/alaric/internal/runner"
	"github.com/alaric-ai/alaric/internal/types"
)

func TestRuntimeLogSummaryRetainsErrorsAfterPollCleanup(t *testing.T) {
	srv := &webServer{}
	reqID := "req_done"
	pr := &pollRequest{}
	pr.appendEvent(map[string]any{"event": "error", "data": "provider failed"})
	pr.done.Store(true)
	srv.requests.Store(reqID, pr)
	srv.recordRuntimeLog("error", "provider failed")

	pollReq := httptest.NewRequest(http.MethodGet, "/api/poll?request_id="+reqID+"&after=1", nil)
	pollRR := httptest.NewRecorder()
	srv.handlePoll(pollRR, pollReq)
	if pollRR.Code != http.StatusOK {
		t.Fatalf("unexpected poll status: %d", pollRR.Code)
	}
	if _, ok := srv.requests.Load(reqID); ok {
		t.Fatal("completed request should be removed after final poll")
	}

	logs := srv.runtimeLogSummary(commands.HookSummary{})
	if len(logs.RecentErrors) != 1 || logs.RecentErrors[0] != "provider failed" {
		t.Fatalf("expected retained runtime error, got %#v", logs)
	}
}

func TestRuntimeLogSummaryRecordsPermissionToolOnly(t *testing.T) {
	srv := &webServer{}
	ws := &webSession{permissionAllows: make(map[string]struct{})}
	pr := &pollRequest{}
	broker := newWebPermissionBrokerWithServer(srv, "req_perm", "session-1", pr, ws, nil)
	data := types.PermissionRequestData{
		ToolName: "bash",
		Input: map[string]any{
			"command": "echo private_marker=abc123",
		},
		Reason: "command requires confirmation",
	}

	done := make(chan types.PermissionDecision, 1)
	go func() {
		done <- broker.RequestPermission(t.Context(), data)
	}()

	permEvent := waitPermissionEvent(t, pr)
	permData := permEvent["data"].(map[string]any)
	permID, _ := permData["id"].(string)
	if permID == "" {
		t.Fatal("expected permission id")
	}

	logs := srv.runtimeLogSummary(commands.HookSummary{})
	if logs.LastPermission != "bash" {
		t.Fatalf("expected last permission tool only, got %#v", logs)
	}
	if strings.Contains(fmt.Sprintf("%#v", logs), "private_marker") || strings.Contains(fmt.Sprintf("%#v", logs), "abc123") {
		t.Fatalf("runtime log summary leaked permission input: %#v", logs)
	}

	if !pr.resolvePermission(permID, types.PermissionDecision{Behavior: "deny", Reason: "test complete"}, false) {
		t.Fatal("permission request should resolve")
	}
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("permission request did not resolve")
	}
}

func TestRuntimeLogMessageRedactsCredentials(t *testing.T) {
	rawAPIKey := "sk" + "-1234567890abcdef"
	got := webRuntimeLogMessage("provider failed: api" + "_key=" + rawAPIKey + " bear" + "er abc.def tok" + "en=abc123")
	for _, forbidden := range []string{rawAPIKey, "abc.def", "abc123"} {
		if strings.Contains(got, forbidden) {
			t.Fatalf("runtime log message leaked credential %q in %q", forbidden, got)
		}
	}
	if !strings.Contains(got, "<redacted>") {
		t.Fatalf("expected redacted marker in %q", got)
	}
}

func TestHarnessEventToMapRedactsEvidenceSecrets(t *testing.T) {
	rawAPIKey := "sk" + "-1234567890abcdef"
	state := make(map[string]webToolCallState)
	toolEvt := harnessEventToMapWithState(harness.Event{
		Type: harness.EventToolCall,
		Data: harness.ToolCallData{
			ID:   "call-secret",
			Name: "bash",
			Input: map[string]any{
				"command": "curl -H 'Authorization: Bearer " + "abc" + ".def.ghi' https://example.test?api_key=" + rawAPIKey,
			},
			Status: "running",
		},
	}, state)
	toolText := fmt.Sprintf("%#v", toolEvt)
	for _, forbidden := range []string{rawAPIKey, "abc.def.ghi"} {
		if strings.Contains(toolText, forbidden) {
			t.Fatalf("tool event leaked credential %q in %#v", forbidden, toolEvt)
		}
	}
	if !strings.Contains(toolText, "<redacted>") {
		t.Fatalf("tool event should contain redacted marker: %#v", toolEvt)
	}

	resultEvt := harnessEventToMapWithState(harness.Event{
		Type: harness.EventToolResult,
		Data: harness.ToolResultData{
			CallID:  "call-secret",
			Name:    "bash",
			Content: "command failed with token=" + rawAPIKey,
			IsError: true,
		},
	}, state)
	resultText := fmt.Sprintf("%#v", resultEvt)
	for _, forbidden := range []string{rawAPIKey, "abc.def.ghi"} {
		if strings.Contains(resultText, forbidden) {
			t.Fatalf("tool result event leaked credential %q in %#v", forbidden, resultEvt)
		}
	}
	if !strings.Contains(resultText, "<redacted>") {
		t.Fatalf("tool result event should contain redacted marker: %#v", resultEvt)
	}

	stepEvt := webStepEventForHarness(harness.Event{
		Type: harness.EventToolCall,
		Data: harness.ToolCallData{
			ID:   "call-step-secret",
			Name: "bash",
			Input: map[string]any{
				"command": "echo auth_token=" + "abcdefghijklmnopqrstuvwxyz123456",
			},
			Status: "running",
		},
	})
	stepText := fmt.Sprintf("%#v", stepEvt)
	if strings.Contains(stepText, "abcdefghijklmnopqrstuvwxyz123456") {
		t.Fatalf("step event leaked token in %#v", stepEvt)
	}
	if !strings.Contains(stepText, "<redacted>") {
		t.Fatalf("step event should contain redacted marker: %#v", stepEvt)
	}
}

func TestFriendlyRuntimeErrorExplainsAuthenticationFailure(t *testing.T) {
	got := webFriendlyRuntimeError("stream processing error: API error (401): Authentication Fails")
	if strings.Contains(got, "Authentication Fails") {
		t.Fatalf("expected user-friendly auth error, got %q", got)
	}
	if !strings.Contains(got, "服务商认证失败") || !strings.Contains(got, "环境变量") {
		t.Fatalf("auth error should explain next action, got %q", got)
	}
}

func TestWebStatusEventForHarness(t *testing.T) {
	ws := &webSession{
		messages: []types.Message{{
			Role:  types.RoleUser,
			Parts: []types.ContentPart{types.TextContent{Text: "hello"}},
		}},
	}

	evt := webStatusEventForHarness("session-1", ws, harness.Event{
		Type: harness.EventTurnStarted,
		Data: 3,
	})
	if evt == nil || evt["event"] != "status" {
		t.Fatalf("expected status event, got %#v", evt)
	}
	data, ok := evt["data"].(map[string]any)
	if !ok {
		t.Fatalf("expected status data map, got %#v", evt["data"])
	}
	if data["session_id"] != "session-1" || data["running"] != true || data["turn"] != 3 {
		t.Fatalf("unexpected status data: %#v", data)
	}
	if data["message_count"] != 1 {
		t.Fatalf("unexpected message count: %#v", data["message_count"])
	}

	done := webStatusEventForHarness("session-1", ws, harness.Event{Type: harness.EventTurnComplete})
	doneData := done["data"].(map[string]any)
	if doneData["running"] != false {
		t.Fatalf("turn complete should mark running false: %#v", doneData)
	}
}

func TestPollRequestAppendEventBindsRunMetadata(t *testing.T) {
	rawAPIKey := "sk" + "-1234567890abcdef"
	pr := &pollRequest{
		requestID: "req_42",
		runID:     "run_42",
		sessionID: "session-1",
	}
	originalData := map[string]any{"status": "running", "message": "api_key=" + rawAPIKey}
	originalEvent := map[string]any{"event": "task_run", "data": originalData}

	pr.appendEvent(originalEvent)

	if _, ok := originalEvent["run_id"]; ok {
		t.Fatalf("appendEvent should not mutate original event: %#v", originalEvent)
	}
	if _, ok := originalData["run_id"]; ok {
		t.Fatalf("appendEvent should not mutate original data: %#v", originalData)
	}
	pr.mu.Lock()
	defer pr.mu.Unlock()
	if len(pr.events) != 1 {
		t.Fatalf("expected one event, got %#v", pr.events)
	}
	got := pr.events[0]
	if got["run_id"] != "run_42" || got["request_id"] != "req_42" {
		t.Fatalf("run metadata missing from event: %#v", got)
	}
	data, _ := got["data"].(map[string]any)
	if data["run_id"] != "run_42" || data["request_id"] != "req_42" {
		t.Fatalf("run metadata missing from event data: %#v", data)
	}
	if strings.Contains(fmt.Sprintf("%#v", got), rawAPIKey) {
		t.Fatalf("appendEvent should scrub event data: %#v", got)
	}
	if originalData["message"] != "api_key="+rawAPIKey {
		t.Fatalf("appendEvent should not mutate original data: %#v", originalData)
	}
}

func TestHarnessEventToMapToolEventsIncludeTimelineMetadata(t *testing.T) {
	toolEvt := harnessEventToMap(harness.Event{
		Type: harness.EventToolCall,
		Data: harness.ToolCallData{
			ID:     "call-1",
			Name:   "bash",
			Input:  map[string]any{"command": "go test ./..."},
			Status: "running",
		},
	})
	if toolEvt["event"] != "tool" {
		t.Fatalf("expected tool event, got %#v", toolEvt)
	}
	toolData := toolEvt["data"].(map[string]any)
	if toolData["id"] != "call-1" || toolData["status"] != "running" {
		t.Fatalf("tool metadata missing: %#v", toolData)
	}
	if toolData["target"] != "go test ./..." {
		t.Fatalf("tool target = %#v", toolData["target"])
	}
	if ts, ok := toolData["timestamp_ms"].(int64); !ok || ts <= 0 {
		t.Fatalf("tool timestamp missing: %#v", toolData["timestamp_ms"])
	}

	resultEvt := harnessEventToMap(harness.Event{
		Type: harness.EventToolResult,
		Data: harness.ToolResultData{
			CallID:  "call-1",
			Name:    "bash",
			Content: "ok",
			IsError: true,
			File:    "internal/app/web.go",
		},
	})
	if resultEvt["event"] != "tool_result" {
		t.Fatalf("expected tool_result event, got %#v", resultEvt)
	}
	resultData := resultEvt["data"].(map[string]any)
	if resultData["callId"] != "call-1" || resultData["status"] != "error" || resultData["target"] != "internal/app/web.go" {
		t.Fatalf("result metadata missing: %#v", resultData)
	}
	if ts, ok := resultData["timestamp_ms"].(int64); !ok || ts <= 0 {
		t.Fatalf("result timestamp missing: %#v", resultData["timestamp_ms"])
	}
}

func TestHarnessEventToMapToolResultIncludesWriteDiff(t *testing.T) {
	state := make(map[string]webToolCallState)
	toolEvt := harnessEventToMapWithState(harness.Event{
		Type: harness.EventToolCall,
		Data: harness.ToolCallData{
			ID:   "call-write",
			Name: "write",
			Input: map[string]any{
				"file_path": "hello.txt",
				"content":   "hello\nworld",
			},
			Status: "running",
		},
	}, state)
	toolData := toolEvt["data"].(map[string]any)
	if diff, ok := toolData["diff"].(*webPermissionDiff); !ok || diff == nil || diff.Kind != "write" || diff.File != "hello.txt" {
		t.Fatalf("tool call should include write diff, got %#v", toolData["diff"])
	}

	resultEvt := harnessEventToMapWithState(harness.Event{
		Type: harness.EventToolResult,
		Data: harness.ToolResultData{
			CallID:  "call-write",
			Name:    "write",
			Content: "ok",
		},
	}, state)
	resultData := resultEvt["data"].(map[string]any)
	diff, ok := resultData["diff"].(*webPermissionDiff)
	if !ok || diff == nil {
		t.Fatalf("tool result should include write diff, got %#v", resultData["diff"])
	}
	if resultData["target"] != "hello.txt" {
		t.Fatalf("tool result target should use diff file, got %#v", resultData["target"])
	}
	if diff.Kind != "write" || diff.File != "hello.txt" || len(diff.Lines) != 2 {
		t.Fatalf("unexpected write diff: %#v", diff)
	}
}

func TestHarnessEventToMapToolResultIncludesGoTestSummary(t *testing.T) {
	state := make(map[string]webToolCallState)
	harnessEventToMapWithState(harness.Event{
		Type: harness.EventToolCall,
		Data: harness.ToolCallData{
			ID:     "call-test",
			Name:   "bash",
			Input:  map[string]any{"command": "go test ./..."},
			Status: "running",
		},
	}, state)

	resultEvt := harnessEventToMapWithState(harness.Event{
		Type: harness.EventToolResult,
		Data: harness.ToolResultData{
			CallID:  "call-test",
			Name:    "bash",
			Content: "ok  \tgithub.com/alaric-ai/alaric/internal/app\t0.12s\nFAIL\tgithub.com/alaric-ai/alaric/internal/web\t0.01s\n--- FAIL: TestThing (0.00s)\n",
			IsError: true,
		},
	}, state)
	resultData := resultEvt["data"].(map[string]any)
	summary, ok := resultData["test_summary"].(*webTestSummary)
	if !ok || summary == nil {
		t.Fatalf("expected test summary, got %#v", resultData["test_summary"])
	}
	if summary.Status != "failed" || len(summary.Packages) != 2 || len(summary.Failures) != 1 {
		t.Fatalf("unexpected test summary: %#v", summary)
	}
	if summary.Packages[0].Status != "passed" || summary.Packages[1].Status != "failed" {
		t.Fatalf("unexpected package statuses: %#v", summary.Packages)
	}
}

func TestHarnessEventToMapToolResultIncludesGoTestJSONSummary(t *testing.T) {
	state := make(map[string]webToolCallState)
	harnessEventToMapWithState(harness.Event{
		Type: harness.EventToolCall,
		Data: harness.ToolCallData{
			ID:     "call-json-test",
			Name:   "bash",
			Input:  map[string]any{"command": "go test -json ./internal/app"},
			Status: "running",
		},
	}, state)

	output := strings.Join([]string{
		`{"Action":"run","Package":"github.com/alaric-ai/alaric/internal/app","Test":"TestThing"}`,
		`{"Action":"output","Package":"github.com/alaric-ai/alaric/internal/app","Test":"TestThing","Output":"--- FAIL: TestThing (0.00s)\n"}`,
		`{"Action":"fail","Package":"github.com/alaric-ai/alaric/internal/app","Elapsed":0.12}`,
	}, "\n")
	resultEvt := harnessEventToMapWithState(harness.Event{
		Type: harness.EventToolResult,
		Data: harness.ToolResultData{
			CallID:  "call-json-test",
			Name:    "bash",
			Content: output,
			IsError: true,
		},
	}, state)
	resultData := resultEvt["data"].(map[string]any)
	summary, ok := resultData["test_summary"].(*webTestSummary)
	if !ok || summary == nil {
		t.Fatalf("expected JSON test summary, got %#v", resultData["test_summary"])
	}
	if summary.Status != "failed" || len(summary.Packages) != 1 || summary.Packages[0].Status != "failed" {
		t.Fatalf("unexpected JSON summary: %#v", summary)
	}
	if len(summary.Failures) != 1 || !strings.Contains(summary.Failures[0], "TestThing") {
		t.Fatalf("unexpected JSON failures: %#v", summary.Failures)
	}
}

func TestWebStepEventForHarness(t *testing.T) {
	evt := webStepEventForHarness(harness.Event{
		Type: harness.EventToolCall,
		Data: harness.ToolCallData{
			ID:     "call-step",
			Name:   "bash",
			Input:  map[string]any{"command": "go test ./..."},
			Status: "running",
		},
	})
	if evt == nil || evt["event"] != "step_update" {
		t.Fatalf("expected step_update event, got %#v", evt)
	}
	data := evt["data"].(map[string]any)
	if data["status"] != "running" || !strings.Contains(fmt.Sprint(data["title"]), "go test ./...") {
		t.Fatalf("unexpected step data: %#v", data)
	}
}

func TestWebRunnerEventToSessionEventsMapsTaskRunStatuses(t *testing.T) {
	created := time.Unix(1000, 0)
	cases := []struct {
		eventType runner.EventType
		want      string
	}{
		{runner.EventPrepared, "planning"},
		{runner.EventStarted, "executing"},
		{runner.EventCompleted, "done"},
		{runner.EventFailed, "failed"},
	}
	for _, tc := range cases {
		t.Run(string(tc.eventType), func(t *testing.T) {
			events := webRunnerEventToSessionEvents("session-1", runner.Event{
				Type:      tc.eventType,
				RunID:     "run-1",
				Message:   "runner message",
				CreatedAt: created,
			})
			if len(events) != 1 || events[0]["event"] != "task_run" {
				t.Fatalf("expected task_run event, got %#v", events)
			}
			data, _ := events[0]["data"].(map[string]any)
			if data["run_id"] != "run-1" || data["session_id"] != "session-1" || data["status"] != tc.want {
				t.Fatalf("task_run data mismatch: %#v", data)
			}
			if data["runner_event"] != string(tc.eventType) || data["timestamp_ms"] != created.UnixMilli() {
				t.Fatalf("runner metadata missing: %#v", data)
			}
		})
	}
}

func TestWebRunnerEventToSessionEventsMapsArtifacts(t *testing.T) {
	events := webRunnerEventToSessionEvents("session-1", runner.Event{
		Type:  runner.EventArtifactReady,
		RunID: "run-1",
		Data: map[string]any{"artifact": runner.Artifact{
			RunID:      "run-1",
			Status:     runner.StatusCompleted,
			Summary:    "changed files",
			DiffStat:   "2 files changed",
			DiffFiles:  []string{"internal/app/web.go", "frontend/src/App.tsx"},
			TestOutput: "ok",
			Worktree:   "C:/work/repo",
		}},
		CreatedAt: time.Unix(1000, 0),
	})
	if len(events) != 2 {
		t.Fatalf("expected timeline and diff artifacts, got %#v", events)
	}
	timeline, _ := events[0]["data"].(map[string]any)
	if timeline["artifact_type"] != "timeline" || timeline["run_id"] != "run-1" || timeline["session_id"] != "session-1" {
		t.Fatalf("timeline artifact mismatch: %#v", timeline)
	}
	items, _ := timeline["items"].([]map[string]any)
	if len(items) != 1 || items[0]["kind"] != "runner_artifact" || items[0]["status"] != "done" {
		t.Fatalf("timeline items mismatch: %#v", timeline["items"])
	}
	diff, _ := events[1]["data"].(map[string]any)
	if diff["artifact_type"] != "diff_summary" {
		t.Fatalf("diff artifact mismatch: %#v", diff)
	}
	files, _ := diff["files"].([]map[string]any)
	if len(files) != 2 || files[0]["path"] != "internal/app/web.go" || files[0]["source"] != "runner_artifact" {
		t.Fatalf("diff files mismatch: %#v", diff["files"])
	}
}

func TestWebRunnerEventToSessionEventsRedactsArtifactSecrets(t *testing.T) {
	rawAPIKey := "sk" + "-1234567890abcdef"
	events := webRunnerEventToSessionEvents("session-1", runner.Event{
		Type:  runner.EventArtifactReady,
		RunID: "run-1",
		Data: map[string]any{"artifact": runner.Artifact{
			RunID:        "run-1",
			Status:       runner.StatusFailed,
			Summary:      "failed with credential " + rawAPIKey,
			ErrorMessage: "secret " + rawAPIKey,
			DiffFiles:    []string{"secret-" + rawAPIKey + ".txt"},
		}},
	})
	text := fmt.Sprintf("%#v", events)
	if strings.Contains(text, rawAPIKey) {
		t.Fatalf("runner event mapping leaked secret: %#v", events)
	}
	if !strings.Contains(text, "<redacted>") {
		t.Fatalf("runner event mapping should redact secret: %#v", events)
	}
}

func TestWebGoalEventFromMetadata(t *testing.T) {
	evt := webGoalEventFromMetadata(map[string]any{
		"goal_id":      "goal-1",
		"description":  "ship feature",
		"session_id":   "session-1",
		"token_budget": 5000,
		"steps": []commands.GoalStepInfo{{
			ID:     "step-1",
			Title:  "inspect",
			Status: "running",
		}},
	}, "active")
	if evt == nil || evt["event"] != "goal_update" {
		t.Fatalf("expected goal_update event, got %#v", evt)
	}
	data := evt["data"].(map[string]any)
	if data["id"] != "goal-1" || data["description"] != "ship feature" || data["status"] != "active" {
		t.Fatalf("unexpected goal data: %#v", data)
	}
	if data["token_budget"] != 5000 {
		t.Fatalf("unexpected token budget: %#v", data["token_budget"])
	}
	steps, ok := data["steps"].([]commands.GoalStepInfo)
	if !ok || len(steps) != 1 || steps[0].ID != "step-1" {
		t.Fatalf("unexpected steps: %#v", data["steps"])
	}
}

func TestWebListenAddrFromEnvironment(t *testing.T) {
	t.Setenv("ALARIC_WEB_ADDR", "")
	if got := webListenAddr(); got != "127.0.0.1:9876" {
		t.Fatalf("default web listen addr = %q, want 127.0.0.1:9876", got)
	}

	t.Setenv("ALARIC_WEB_ADDR", "19987")
	if got := webListenAddr(); got != ":19987" {
		t.Fatalf("numeric web listen addr = %q, want :19987", got)
	}

	t.Setenv("ALARIC_WEB_ADDR", "127.0.0.1:19988")
	if got := webListenAddr(); got != "127.0.0.1:19988" {
		t.Fatalf("host web listen addr = %q", got)
	}
}

func TestWebListenAddrIsLoopback(t *testing.T) {
	tests := []struct {
		name string
		addr string
		want bool
	}{
		{name: "IPv4 loopback", addr: "127.0.0.1:9876", want: true},
		{name: "IPv4 loopback range", addr: "127.0.0.2:9876", want: true},
		{name: "localhost", addr: "localhost:9876", want: true},
		{name: "IPv6 loopback", addr: "[::1]:9876", want: true},
		{name: "IPv6 loopback with zone", addr: "[::1%lo0]:9876", want: true},
		{name: "IPv4-mapped loopback", addr: "[::ffff:127.0.0.1]:9876", want: true},
		{name: "all IPv4 interfaces", addr: "0.0.0.0:9876", want: false},
		{name: "all IPv6 interfaces", addr: "[::]:9876", want: false},
		{name: "empty host", addr: ":9876", want: false},
		{name: "LAN interface", addr: "192.168.1.20:9876", want: false},
		{name: "IPv6 link local", addr: "[fe80::1]:9876", want: false},
		{name: "IPv6 unique local", addr: "[fd00::1]:9876", want: false},
		{name: "arbitrary hostname", addr: "alaric.local:9876", want: false},
		{name: "localhost with trailing dot", addr: "localhost.:9876", want: false},
		{name: "missing port", addr: "127.0.0.1", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := webListenAddrIsLoopback(tt.addr); got != tt.want {
				t.Fatalf("webListenAddrIsLoopback(%q) = %t, want %t", tt.addr, got, tt.want)
			}
		})
	}
}

func TestValidateWebListenSecurity(t *testing.T) {
	tests := []struct {
		name    string
		addr    string
		token   string
		wantErr bool
	}{
		{name: "default loopback without token", addr: "127.0.0.1:9876"},
		{name: "uppercase localhost without token", addr: "LOCALHOST:9876"},
		{name: "wildcard with token", addr: "0.0.0.0:9876", token: "test-token"},
		{name: "numeric shorthand without token", addr: ":9876", wantErr: true},
		{name: "wildcard with blank token", addr: "[::]:9876", token: " \t ", wantErr: true},
		{name: "LAN address without token", addr: "192.168.1.20:9876", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateWebListenSecurity(tt.addr, tt.token)
			if (err != nil) != tt.wantErr {
				t.Fatalf("validateWebListenSecurity(%q, token present=%t) error = %v, wantErr %t", tt.addr, strings.TrimSpace(tt.token) != "", err, tt.wantErr)
			}
		})
	}
}

func TestRunWebRequiresTokenForNonLoopbackListenAddr(t *testing.T) {
	t.Setenv("ALARIC_WEB_ADDR", "0.0.0.0:19876")
	t.Setenv("ALARIC_API_TOKEN", "")

	err := RunWeb(t.Context(), nil, nil)
	if err == nil {
		t.Fatal("RunWeb should reject a non-loopback listen address without an API token")
	}
	if !strings.Contains(err.Error(), "ALARIC_API_TOKEN") {
		t.Fatalf("RunWeb error = %q, want ALARIC_API_TOKEN guidance", err)
	}
}

func TestWebDisplayURL(t *testing.T) {
	cases := map[string]string{
		"":               "http://localhost:9876",
		":19987":         "http://localhost:19987",
		"0.0.0.0:19987":  "http://localhost:19987",
		"[::]:19987":     "http://localhost:19987",
		"127.0.0.1:1998": "http://127.0.0.1:1998",
	}
	for input, want := range cases {
		if got := webDisplayURL(input); got != want {
			t.Fatalf("webDisplayURL(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestNewTestHandlerCoreHTTPSmoke(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()
	workingDir := t.TempDir()
	svc := &commands.ServiceContext{
		WorkingDir:      workingDir,
		DefaultModel:    types.ModelID("smoke-model"),
		DefaultProvider: types.ProviderLocal,
		MaxTurns:        5,
	}
	reg := commands.NewRegistry()
	reg.RegisterAll(commands.BuiltinCommands(svc))
	cfg := &config.Config{
		WorkingDir:      workingDir,
		DefaultModel:    types.ModelID("smoke-model"),
		DefaultProvider: types.ProviderLocal,
		MaxTurns:        5,
	}
	handler := NewTestHandler(t.Context(), &App{
		DB:              database,
		Config:          cfg,
		CommandRegistry: reg,
		CommandServices: svc,
		AgentRegistry:   agent.NewRegistry(),
	}, cfg)

	pingReq := httptest.NewRequest(http.MethodGet, "http://127.0.0.1/ping", nil)
	pingReq.RemoteAddr = "127.0.0.1:1234"
	pingRR := httptest.NewRecorder()
	handler.ServeHTTP(pingRR, pingReq)
	if pingRR.Code != http.StatusOK || strings.TrimSpace(pingRR.Body.String()) != "ok" {
		t.Fatalf("unexpected /ping response: status=%d body=%q", pingRR.Code, pingRR.Body.String())
	}
	if got := pingRR.Header().Get("X-Content-Type-Options"); got != "nosniff" {
		t.Fatalf("security header missing on /ping: %q", got)
	}

	statusReq := httptest.NewRequest(http.MethodGet, "http://127.0.0.1/api/status", nil)
	statusReq.RemoteAddr = "127.0.0.1:1234"
	statusRR := httptest.NewRecorder()
	handler.ServeHTTP(statusRR, statusReq)
	if statusRR.Code != http.StatusOK {
		t.Fatalf("unexpected /api/status response: status=%d body=%s", statusRR.Code, statusRR.Body.String())
	}
	var status struct {
		Model      string `json:"model"`
		Provider   string `json:"provider"`
		WorkingDir string `json:"working_dir"`
		MaxTurns   int    `json:"max_turns"`
	}
	if err := json.NewDecoder(statusRR.Body).Decode(&status); err != nil {
		t.Fatalf("decode status response: %v", err)
	}
	if status.Model != "smoke-model" || status.Provider != string(types.ProviderLocal) || status.WorkingDir != workingDir || status.MaxTurns != 5 {
		t.Fatalf("unexpected status payload: %#v", status)
	}

	newSessionReq := httptest.NewRequest(http.MethodPost, "http://127.0.0.1/api/session/new", strings.NewReader(`{"title":"Mux Smoke"}`))
	newSessionReq.RemoteAddr = "127.0.0.1:1234"
	newSessionRR := httptest.NewRecorder()
	handler.ServeHTTP(newSessionRR, newSessionReq)
	if newSessionRR.Code != http.StatusOK {
		t.Fatalf("unexpected /api/session/new response: status=%d body=%s", newSessionRR.Code, newSessionRR.Body.String())
	}
	var created struct {
		ID    string `json:"id"`
		Title string `json:"title"`
	}
	if err := json.NewDecoder(newSessionRR.Body).Decode(&created); err != nil {
		t.Fatalf("decode new session response: %v", err)
	}
	if created.ID == "" || created.Title != "Mux Smoke" {
		t.Fatalf("unexpected created session: %#v", created)
	}

	sessionReq := httptest.NewRequest(http.MethodGet, "http://127.0.0.1/api/session?id="+created.ID, nil)
	sessionReq.RemoteAddr = "127.0.0.1:1234"
	sessionRR := httptest.NewRecorder()
	handler.ServeHTTP(sessionRR, sessionReq)
	if sessionRR.Code != http.StatusOK {
		t.Fatalf("unexpected /api/session response: status=%d body=%s", sessionRR.Code, sessionRR.Body.String())
	}
	var session struct {
		ID    string `json:"id"`
		Title string `json:"title"`
	}
	if err := json.NewDecoder(sessionRR.Body).Decode(&session); err != nil {
		t.Fatalf("decode session response: %v", err)
	}
	if session.ID != created.ID || session.Title != "Mux Smoke" {
		t.Fatalf("unexpected session payload: %#v", session)
	}
}

func TestWebLocalCommandHTTPFlowClearsSessionAndPolls(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()

	workingDir := t.TempDir()
	srv := &webServer{app: &App{
		DB:              database,
		Config:          &config.Config{WorkingDir: workingDir},
		CommandRegistry: commands.NewRegistry(),
		CommandServices: &commands.ServiceContext{WorkingDir: workingDir},
	}}
	srv.app.CommandRegistry.RegisterAll(commands.BuiltinCommands(srv.app.CommandServices))

	newReq := httptest.NewRequest(http.MethodPost, "/api/session/new", bytes.NewReader([]byte(`{"title":"Flow Smoke"}`)))
	newRR := httptest.NewRecorder()
	srv.handleNewSession(newRR, newReq)
	if newRR.Code != http.StatusOK {
		t.Fatalf("new session status: %d body=%s", newRR.Code, newRR.Body.String())
	}
	var created struct {
		ID    string `json:"id"`
		Title string `json:"title"`
	}
	if err := json.NewDecoder(newRR.Body).Decode(&created); err != nil {
		t.Fatalf("decode new session: %v", err)
	}
	if created.ID == "" || created.Title != "Flow Smoke" {
		t.Fatalf("unexpected new session response: %#v", created)
	}

	if err := database.SaveMessage(&types.Message{
		Role:      types.RoleUser,
		SessionID: created.ID,
		Parts:     []types.ContentPart{types.TextContent{Text: "stale context"}},
	}); err != nil {
		t.Fatalf("save message: %v", err)
	}

	startBody := []byte(`{"session_id":"` + created.ID + `","message":"/clear"}`)
	startReq := httptest.NewRequest(http.MethodPost, "/api/start", bytes.NewReader(startBody))
	startRR := httptest.NewRecorder()
	srv.handleStart(startRR, startReq)
	if startRR.Code != http.StatusOK {
		t.Fatalf("start status: %d body=%s", startRR.Code, startRR.Body.String())
	}
	var started struct {
		RequestID string `json:"request_id"`
		SessionID string `json:"session_id"`
	}
	if err := json.NewDecoder(startRR.Body).Decode(&started); err != nil {
		t.Fatalf("decode start response: %v", err)
	}
	if started.RequestID == "" || started.SessionID != created.ID {
		t.Fatalf("unexpected start response: %#v", started)
	}

	pollReq := httptest.NewRequest(http.MethodGet, "/api/poll?request_id="+started.RequestID, nil)
	pollRR := httptest.NewRecorder()
	srv.handlePoll(pollRR, pollReq)
	if pollRR.Code != http.StatusOK {
		t.Fatalf("poll status: %d body=%s", pollRR.Code, pollRR.Body.String())
	}
	var polled struct {
		Events []map[string]any `json:"events"`
		Done   bool             `json:"done"`
		Next   int              `json:"next"`
	}
	if err := json.NewDecoder(pollRR.Body).Decode(&polled); err != nil {
		t.Fatalf("decode poll response: %v", err)
	}
	if len(polled.Events) == 0 || polled.Next == 0 {
		t.Fatalf("expected local command events, got %#v", polled)
	}
	hasClear := false
	hasStatus := false
	for _, evt := range polled.Events {
		switch evt["event"] {
		case "clear":
			hasClear = true
		case "status":
			hasStatus = true
		}
	}
	if !hasClear || !hasStatus {
		t.Fatalf("expected clear and status events, got %#v", polled.Events)
	}

	finalPollReq := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/api/poll?request_id=%s&after=%d", started.RequestID, polled.Next), nil)
	finalPollRR := httptest.NewRecorder()
	srv.handlePoll(finalPollRR, finalPollReq)
	var finalPoll struct {
		Done bool `json:"done"`
	}
	if err := json.NewDecoder(finalPollRR.Body).Decode(&finalPoll); err != nil {
		t.Fatalf("decode final poll response: %v", err)
	}
	if !finalPoll.Done {
		t.Fatal("request should be done after all local-command events are consumed")
	}

	sessionReq := httptest.NewRequest(http.MethodGet, "/api/session?id="+created.ID, nil)
	sessionRR := httptest.NewRecorder()
	srv.handleSession(sessionRR, sessionReq)
	if sessionRR.Code != http.StatusOK {
		t.Fatalf("session status: %d body=%s", sessionRR.Code, sessionRR.Body.String())
	}
	var session struct {
		ID       string                  `json:"id"`
		Count    int32                   `json:"count"`
		Messages []webSessionMessageInfo `json:"messages"`
	}
	if err := json.NewDecoder(sessionRR.Body).Decode(&session); err != nil {
		t.Fatalf("decode session response: %v", err)
	}
	if session.ID != created.ID || session.Count != 0 || len(session.Messages) != 0 {
		t.Fatalf("session should be cleared, got %#v", session)
	}
}
