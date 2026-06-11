package app

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/alaric-ai/alaric/internal/commands"
	"github.com/alaric-ai/alaric/internal/config"
	"github.com/alaric-ai/alaric/internal/db"
	"github.com/alaric-ai/alaric/internal/types"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestPlanWebStart_AttachesImagesToNormalChatMessage(t *testing.T) {
	srv := &webServer{app: &App{
		Config:          &config.Config{WorkingDir: t.TempDir()},
		CommandRegistry: commands.NewRegistry(),
		CommandServices: &commands.ServiceContext{WorkingDir: t.TempDir()},
	}}
	srv.app.CommandRegistry.RegisterAll(commands.BuiltinCommands(srv.app.CommandServices))

	plan := srv.planWebStart(context.Background(), "session-1", &webSession{}, webStartRequest{
		Message: "inspect this",
		Images:  []webStartImage{{URL: "data:image/png;base64,QUJD", Detail: "high"}},
	})
	if !plan.runHarness {
		t.Fatal("normal message with image should invoke harness")
	}
	if len(plan.messages) != 1 {
		t.Fatalf("expected one message, got %d", len(plan.messages))
	}
	if got := textFromMessage(plan.messages[0]); got != "inspect this" {
		t.Fatalf("text part = %q", got)
	}
	image, ok := imageFromMessage(plan.messages[0])
	if !ok || image.URL != "data:image/png;base64,QUJD" || image.Detail != "high" {
		t.Fatalf("image part missing: %#v", plan.messages[0].Parts)
	}
}

func TestPlanWebStart_RejectsImageSlashCommand(t *testing.T) {
	srv := &webServer{app: &App{
		Config:          &config.Config{WorkingDir: t.TempDir()},
		CommandRegistry: commands.NewRegistry(),
		CommandServices: &commands.ServiceContext{WorkingDir: t.TempDir()},
	}}
	srv.app.CommandRegistry.RegisterAll(commands.BuiltinCommands(srv.app.CommandServices))

	plan := srv.planWebStart(context.Background(), "session-1", &webSession{}, webStartRequest{
		Message: "/clear",
		Images:  []webStartImage{{URL: "data:image/png;base64,QUJD"}},
	})
	if plan.runHarness {
		t.Fatal("image slash command should not invoke harness")
	}
	if len(plan.events) != 1 || plan.events[0]["event"] != "error" {
		t.Fatalf("expected error event, got %#v", plan.events)
	}
}

func TestPlanWebStart_GoalResumeRestoresSessionMessages(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()

	session, err := database.CreateSession(nil, "goal resume", "")
	if err != nil {
		t.Fatalf("create session: %v", err)
	}
	if err := database.SaveMessage(&types.Message{
		Role:      types.RoleUser,
		SessionID: session.ID,
		Parts:     []types.ContentPart{types.TextContent{Text: "previous context"}},
	}); err != nil {
		t.Fatalf("save message: %v", err)
	}

	svc := &commands.ServiceContext{
		WorkingDir: t.TempDir(),
		GoalList: func() []commands.GoalInfo {
			return []commands.GoalInfo{{
				ID:          "goal-1",
				SessionID:   session.ID,
				Description: "resume web goal",
				Status:      "paused",
			}}
		},
		GoalResume: func(id string) (commands.GoalInfo, error) {
			return commands.GoalInfo{
				ID:          id,
				SessionID:   session.ID,
				Description: "resume web goal",
				Status:      "active",
			}, nil
		},
	}
	srv := &webServer{app: &App{
		DB:              database,
		Config:          &config.Config{WorkingDir: t.TempDir()},
		CommandRegistry: commands.NewRegistry(),
		CommandServices: svc,
	}}
	srv.app.CommandRegistry.RegisterAll(commands.BuiltinCommands(srv.app.CommandServices))

	plan := srv.planWebStart(context.Background(), "current-session", &webSession{}, webStartRequest{Message: "/goal resume 1"})
	if !plan.runHarness {
		t.Fatal("/goal resume should continue to harness")
	}
	if plan.sessionID != session.ID {
		t.Fatalf("plan sessionID = %q, want %q", plan.sessionID, session.ID)
	}
	if len(plan.messages) != 2 {
		t.Fatalf("expected restored history plus resume prompt, got %d", len(plan.messages))
	}
	if got := textFromMessage(plan.messages[0]); got != "previous context" {
		t.Fatalf("first message = %q", got)
	}
	if got := textFromMessage(plan.messages[1]); !strings.Contains(got, "resume web goal") {
		t.Fatalf("resume prompt missing goal description: %q", got)
	}
}

func TestPlanWebStart_CompactCommandCompactsSession(t *testing.T) {
	ws := &webSession{
		messages: []types.Message{
			{Role: types.RoleUser, Parts: []types.ContentPart{types.TextContent{Text: "u1"}}},
			{Role: types.RoleAssistant, Parts: []types.ContentPart{types.TextContent{Text: "a1"}}},
			{Role: types.RoleUser, Parts: []types.ContentPart{types.TextContent{Text: "u2"}}},
			{Role: types.RoleAssistant, Parts: []types.ContentPart{types.TextContent{Text: "a2"}}},
			{Role: types.RoleUser, Parts: []types.ContentPart{types.TextContent{Text: "u3"}}},
			{Role: types.RoleAssistant, Parts: []types.ContentPart{types.TextContent{Text: "a3"}}},
		},
	}
	srv := &webServer{app: &App{
		Config:          &config.Config{WorkingDir: t.TempDir()},
		CommandRegistry: commands.NewRegistry(),
		CommandServices: &commands.ServiceContext{WorkingDir: t.TempDir()},
	}}
	srv.app.CommandRegistry.RegisterAll(commands.BuiltinCommands(srv.app.CommandServices))

	plan := srv.planWebStart(context.Background(), "session-1", ws, webStartRequest{Message: "/compact"})
	if plan.runHarness {
		t.Fatal("/compact should not invoke harness")
	}
	if len(ws.messages) >= 6 {
		t.Fatalf("/compact should compact session messages, got %d", len(ws.messages))
	}
	if len(plan.events) == 0 || plan.events[0]["event"] != "compact" {
		t.Fatalf("/compact should emit compact event, got %#v", plan.events)
	}
}

func TestPlanWebStart_ExitCommandEmitsExitEvent(t *testing.T) {
	srv := &webServer{app: &App{
		Config:          &config.Config{WorkingDir: t.TempDir()},
		CommandRegistry: commands.NewRegistry(),
		CommandServices: &commands.ServiceContext{WorkingDir: t.TempDir()},
	}}
	srv.app.CommandRegistry.RegisterAll(commands.BuiltinCommands(srv.app.CommandServices))

	plan := srv.planWebStart(context.Background(), "session-1", &webSession{}, webStartRequest{Message: "/exit"})
	if plan.runHarness {
		t.Fatal("/exit should not invoke harness")
	}
	if len(plan.events) != 1 {
		t.Fatalf("expected one exit event, got %#v", plan.events)
	}
	if plan.events[0]["event"] != "exit" {
		t.Fatalf("/exit should emit exit event, got %#v", plan.events)
	}
	if _, ok := plan.events[0]["data"].(string); !ok {
		t.Fatalf("exit event should include message text, got %#v", plan.events[0]["data"])
	}
}

func TestHandleStartEmitsStatusForLocalCommand(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()

	session, err := database.CreateSession(nil, "status local", "")
	if err != nil {
		t.Fatalf("create session: %v", err)
	}
	srv := &webServer{app: &App{
		DB:              database,
		Config:          &config.Config{WorkingDir: t.TempDir()},
		CommandRegistry: commands.NewRegistry(),
		CommandServices: &commands.ServiceContext{WorkingDir: t.TempDir()},
	}}
	srv.app.CommandRegistry.RegisterAll(commands.BuiltinCommands(srv.app.CommandServices))

	req := httptest.NewRequest(http.MethodPost, "/api/start", bytes.NewReader([]byte(`{"session_id":"`+session.ID+`","message":"/clear"}`)))
	rr := httptest.NewRecorder()
	srv.handleStart(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d", rr.Code)
	}
	var started struct {
		RequestID string `json:"request_id"`
		RunID     string `json:"run_id"`
	}
	if err := json.NewDecoder(rr.Body).Decode(&started); err != nil {
		t.Fatalf("decode start response: %v", err)
	}
	if started.RequestID == "" || started.RunID == "" {
		t.Fatalf("start response should include request and run ids: %#v", started)
	}

	pollReq := httptest.NewRequest(http.MethodGet, "/api/poll?request_id="+started.RequestID, nil)
	pollRR := httptest.NewRecorder()
	srv.handlePoll(pollRR, pollReq)

	var got struct {
		Events []map[string]any `json:"events"`
		Done   bool             `json:"done"`
		Next   int              `json:"next"`
	}
	if err := json.NewDecoder(pollRR.Body).Decode(&got); err != nil {
		t.Fatalf("decode poll response: %v", err)
	}
	assertEventsRunMetadata(t, got.Events, started.RunID, started.RequestID)
	statusCount := 0
	for _, evt := range got.Events {
		if evt["event"] == "status" {
			statusCount++
		}
	}
	if statusCount < 2 {
		t.Fatalf("expected start and final status events, got %#v", got.Events)
	}
	statuses := taskRunStatuses(got.Events)
	if indexOf(statuses, "planning") < 0 || indexOf(statuses, "done") < 0 {
		t.Fatalf("expected planning and done task_run statuses, got %#v", statuses)
	}
	report := finalReportData(got.Events)
	if len(report) == 0 {
		t.Fatalf("expected final_report event, got %#v", eventNames(got.Events))
	}
	if report["status"] != "done" {
		t.Fatalf("local command final report status = %#v, want done: %#v", report["status"], report)
	}
	runnerPlan, _ := report["runner_plan"].(map[string]any)
	if len(runnerPlan) == 0 {
		t.Fatalf("local command final report missing runner plan: %#v", report)
	}
	if runnerPlan["target_kind"] != "local" || runnerPlan["execution_mode"] != webRunnerPlanModeLocalCommand {
		t.Fatalf("local command runner plan mismatch: %#v", runnerPlan)
	}
	if runnerPlan["fallback_reason"] != "handled_by_local_slash_command" {
		t.Fatalf("local command runner plan fallback reason mismatch: %#v", runnerPlan)
	}
	validation, _ := report["validation"].(map[string]any)
	if validation["status"] != "not_run" {
		t.Fatalf("local command validation status = %#v, want not_run: %#v", validation["status"], report)
	}
	storedEvents, err := database.ListSessionEvents(session.ID, types.SessionEventFilter{
		ThreadID: started.RunID,
		Type:     types.SessionEventTaskRun,
		Limit:    10,
	})
	if err != nil {
		t.Fatalf("list task run events: %v", err)
	}
	storedStatuses := taskRunStatusesFromSessionEvents(storedEvents)
	if indexOf(storedStatuses, "planning") < 0 || indexOf(storedStatuses, "done") < 0 {
		t.Fatalf("persisted task_run statuses missing planning/done: %#v", storedStatuses)
	}
	reportEvents, err := database.ListSessionEvents(session.ID, types.SessionEventFilter{
		ThreadID: started.RunID,
		Type:     types.SessionEventRunReport,
		Limit:    5,
	})
	if err != nil {
		t.Fatalf("list run report events: %v", err)
	}
	storedReport := finalReportDataFromSessionEvents(reportEvents)
	if len(storedReport) == 0 || storedReport["status"] != "done" {
		t.Fatalf("persisted run report missing done status: %#v", reportEvents)
	}

	pollReq = httptest.NewRequest(http.MethodGet, fmt.Sprintf("/api/poll?request_id=%s&after=%d", started.RequestID, got.Next), nil)
	pollRR = httptest.NewRecorder()
	srv.handlePoll(pollRR, pollReq)
	got = struct {
		Events []map[string]any `json:"events"`
		Done   bool             `json:"done"`
		Next   int              `json:"next"`
	}{}
	if err := json.NewDecoder(pollRR.Body).Decode(&got); err != nil {
		t.Fatalf("decode final poll response: %v", err)
	}
	if !got.Done {
		t.Fatal("local command request should be done after events are consumed")
	}
}

func TestHandleStartFinalReportIncludesGitSnapshotFiles(t *testing.T) {
	skipRealGitIntegrationInShort(t)

	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()

	session, err := database.CreateSession(nil, "git snapshot", "")
	if err != nil {
		t.Fatalf("create session: %v", err)
	}
	workingDir := t.TempDir()
	runWebGitTestCommand(t, workingDir, "init")
	runWebGitTestCommand(t, workingDir, "config", "user.email", "test@example.invalid")
	runWebGitTestCommand(t, workingDir, "config", "user.name", "Alaric Test")
	if err := os.WriteFile(filepath.Join(workingDir, "tracked.txt"), []byte("before\n"), 0o644); err != nil {
		t.Fatalf("write tracked file: %v", err)
	}
	runWebGitTestCommand(t, workingDir, "add", "tracked.txt")
	runWebGitTestCommand(t, workingDir, "commit", "-m", "initial")
	if err := os.WriteFile(filepath.Join(workingDir, "tracked.txt"), []byte("before\nafter\n"), 0o644); err != nil {
		t.Fatalf("modify tracked file: %v", err)
	}

	srv := &webServer{app: &App{
		DB:              database,
		Config:          &config.Config{WorkingDir: workingDir},
		CommandRegistry: commands.NewRegistry(),
		CommandServices: &commands.ServiceContext{WorkingDir: workingDir},
	}}
	srv.app.CommandRegistry.RegisterAll(commands.BuiltinCommands(srv.app.CommandServices))

	req := httptest.NewRequest(http.MethodPost, "/api/start", bytes.NewReader([]byte(`{"session_id":"`+session.ID+`","message":"/clear"}`)))
	rr := httptest.NewRecorder()
	srv.handleStart(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d body=%s", rr.Code, rr.Body.String())
	}
	var started struct {
		RequestID string `json:"request_id"`
		RunID     string `json:"run_id"`
	}
	if err := json.NewDecoder(rr.Body).Decode(&started); err != nil {
		t.Fatalf("decode start response: %v", err)
	}
	pollReq := httptest.NewRequest(http.MethodGet, "/api/poll?request_id="+started.RequestID, nil)
	pollRR := httptest.NewRecorder()
	srv.handlePoll(pollRR, pollReq)
	var got struct {
		Events []map[string]any `json:"events"`
	}
	if err := json.NewDecoder(pollRR.Body).Decode(&got); err != nil {
		t.Fatalf("decode poll response: %v", err)
	}
	report := finalReportData(got.Events)
	files, _ := report["changed_files"].([]any)
	if len(files) == 0 {
		t.Fatalf("final report missing git snapshot files: %#v", report)
	}
	found := false
	for _, raw := range files {
		item, _ := raw.(map[string]any)
		if item["path"] == "tracked.txt" && item["source"] == "git_snapshot" {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("changed_files should include git snapshot for tracked.txt: %#v", files)
	}

	reportEvents, err := database.ListSessionEvents(session.ID, types.SessionEventFilter{
		ThreadID: started.RunID,
		Type:     types.SessionEventRunReport,
		Limit:    5,
	})
	if err != nil {
		t.Fatalf("list run report events: %v", err)
	}
	storedReport := finalReportDataFromSessionEvents(reportEvents)
	storedFiles, _ := storedReport["changed_files"].([]any)
	if len(storedFiles) == 0 {
		t.Fatalf("persisted run report missing changed_files: %#v", storedReport)
	}

	artifactEvents, err := database.ListSessionEvents(session.ID, types.SessionEventFilter{
		ThreadID: started.RunID,
		Type:     types.SessionEventRunArtifact,
		Limit:    10,
	})
	if err != nil {
		t.Fatalf("list run artifacts: %v", err)
	}
	var diffArtifact map[string]any
	var unifiedDiffArtifact map[string]any
	for _, evt := range artifactEvents {
		data, _ := evt.Data.(map[string]any)
		if data["artifact_type"] == "diff_summary" {
			diffArtifact = data
		}
		if data["artifact_type"] == "unified_diff" {
			unifiedDiffArtifact = data
		}
	}
	if len(diffArtifact) == 0 {
		t.Fatalf("expected persisted diff_summary artifact: %#v", artifactEvents)
	}
	diffFiles, _ := diffArtifact["files"].([]any)
	if len(diffFiles) == 0 {
		t.Fatalf("diff_summary artifact missing files: %#v", diffArtifact)
	}
	if len(unifiedDiffArtifact) == 0 {
		t.Fatalf("expected persisted unified_diff artifact: %#v", artifactEvents)
	}
	unifiedFiles, _ := unifiedDiffArtifact["files"].([]any)
	if len(unifiedFiles) == 0 {
		t.Fatalf("unified_diff artifact missing files: %#v", unifiedDiffArtifact)
	}
	firstFile, _ := unifiedFiles[0].(map[string]any)
	if firstFile["path"] != "tracked.txt" {
		t.Fatalf("unified_diff artifact should include tracked.txt: %#v", unifiedDiffArtifact)
	}
	unifiedLines, _ := firstFile["lines"].([]any)
	if len(unifiedLines) == 0 {
		t.Fatalf("unified_diff artifact missing sanitized lines: %#v", firstFile)
	}
}
