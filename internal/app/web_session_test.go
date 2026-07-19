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

	"github.com/alaric-ai/alaric/internal/commands"
	"github.com/alaric-ai/alaric/internal/config"
	"github.com/alaric-ai/alaric/internal/db"
	"github.com/alaric-ai/alaric/internal/types"
)

func TestHandleNewSessionAndSessionUseDB(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()

	srv := &webServer{app: &App{DB: database}}
	req := httptest.NewRequest(http.MethodPost, "/api/session/new", bytes.NewReader([]byte(`{"title":"Web Test"}`)))
	rr := httptest.NewRecorder()

	srv.handleNewSession(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d", rr.Code)
	}
	var created struct {
		ID    string `json:"id"`
		Title string `json:"title"`
	}
	if err := json.NewDecoder(rr.Body).Decode(&created); err != nil {
		t.Fatalf("decode created session: %v", err)
	}
	if created.ID == "" || created.Title != "Web Test" {
		t.Fatalf("unexpected created session: %#v", created)
	}

	if err := database.SaveMessage(&types.Message{
		Role:      types.RoleUser,
		SessionID: created.ID,
		Parts:     []types.ContentPart{types.TextContent{Text: "hello db"}},
	}); err != nil {
		t.Fatalf("save message: %v", err)
	}

	req = httptest.NewRequest(http.MethodGet, "/api/session?id="+created.ID, nil)
	rr = httptest.NewRecorder()
	srv.handleSession(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d", rr.Code)
	}
	var got struct {
		ID       string `json:"id"`
		Title    string `json:"title"`
		Messages []struct {
			Role    string `json:"role"`
			Content string `json:"content"`
		} `json:"messages"`
	}
	if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
		t.Fatalf("decode session: %v", err)
	}
	if got.ID != created.ID || got.Title != "Web Test" {
		t.Fatalf("unexpected session payload: %#v", got)
	}
	if len(got.Messages) != 1 || got.Messages[0].Role != "user" || got.Messages[0].Content != "hello db" {
		t.Fatalf("unexpected messages: %#v", got.Messages)
	}
}

func TestHandleSessionsPageUsesWorkspaceAndMetadata(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()

	workingDir := t.TempDir()
	otherDir := t.TempDir()
	alpha, err := database.CreateSessionInWorkingDir(nil, "alpha pinned", "demo-model", workingDir)
	if err != nil {
		t.Fatalf("create alpha: %v", err)
	}
	recent, err := database.CreateSessionInWorkingDir(nil, "alpha recent", "demo-model", workingDir)
	if err != nil {
		t.Fatalf("create recent: %v", err)
	}
	if _, err := database.CreateSessionInWorkingDir(nil, "other workspace", "", otherDir); err != nil {
		t.Fatalf("create other: %v", err)
	}
	if err := database.UpdateSessionMeta(alpha.ID, db.SessionUpdatePatch{Pinned: boolPtrApp(true)}); err != nil {
		t.Fatalf("pin alpha: %v", err)
	}
	if err := database.UpdateSessionMeta(recent.ID, db.SessionUpdatePatch{LastOpenedAt: timePtrApp(time.Now().Add(time.Hour))}); err != nil {
		t.Fatalf("mark recent opened: %v", err)
	}

	srv := &webServer{app: &App{DB: database}, cfg: &config.Config{WorkingDir: workingDir}}
	req := httptest.NewRequest(http.MethodGet, "/api/sessions?format=page&limit=10", nil)
	rr := httptest.NewRecorder()

	srv.handleSessions(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d body=%s", rr.Code, rr.Body.String())
	}
	var got struct {
		Sessions []struct {
			ID           string `json:"id"`
			ModelID      string `json:"model_id"`
			WorkingDir   string `json:"working_dir"`
			Pinned       bool   `json:"pinned"`
			MessageCount int32  `json:"message_count"`
		} `json:"sessions"`
		CurrentSession struct {
			ID string `json:"id"`
		} `json:"current_session"`
		HasMore bool   `json:"has_more"`
		WorkDir string `json:"working_dir"`
	}
	if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
		t.Fatalf("decode sessions page: %v", err)
	}
	if got.WorkDir != workingDir || got.HasMore {
		t.Fatalf("unexpected page metadata: %#v", got)
	}
	if len(got.Sessions) != 2 || got.Sessions[0].ID != alpha.ID || !got.Sessions[0].Pinned || got.Sessions[0].ModelID != "demo-model" || got.Sessions[0].WorkingDir != workingDir {
		t.Fatalf("unexpected sessions page: %#v", got.Sessions)
	}
	if got.CurrentSession.ID != recent.ID {
		t.Fatalf("current_session = %#v, want recent unpinned session", got.CurrentSession)
	}
}

func TestHandleSessionPutUpdatesDurableMetadata(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()

	workingDir := t.TempDir()
	session, err := database.CreateSession(nil, "metadata", "")
	if err != nil {
		t.Fatalf("create session: %v", err)
	}
	srv := &webServer{app: &App{DB: database}, cfg: &config.Config{WorkingDir: workingDir}}
	req := httptest.NewRequest(http.MethodPut, "/api/session?id="+session.ID, strings.NewReader(`{"pinned":true,"archived":true,"last_opened":true}`))
	rr := httptest.NewRecorder()

	srv.handleSession(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d body=%s", rr.Code, rr.Body.String())
	}
	updated, err := database.GetSession(session.ID)
	if err != nil {
		t.Fatalf("GetSession failed: %v", err)
	}
	if !updated.Pinned || !updated.Archived || updated.WorkingDir != workingDir || updated.LastOpenedAt.IsZero() {
		t.Fatalf("metadata was not persisted: %#v", updated)
	}
}

func boolPtrApp(v bool) *bool {
	return &v
}

func timePtrApp(v time.Time) *time.Time {
	return &v
}

func TestHandleSessionEventsReadsIncrementalEvents(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()

	session, err := database.CreateSession(nil, "events api", "")
	if err != nil {
		t.Fatalf("create session: %v", err)
	}
	for i := 0; i < 3; i++ {
		if _, err := database.AppendSessionEvent(&types.SessionEvent{
			SessionID: session.ID,
			ThreadID:  "main",
			Type:      types.SessionEventAgentMessage,
			Data:      map[string]any{"summary": fmt.Sprintf("event-%d", i)},
		}); err != nil {
			t.Fatalf("append event %d: %v", i, err)
		}
	}

	srv := &webServer{app: &App{DB: database}}
	req := httptest.NewRequest(http.MethodGet, "/api/session/events?session_id="+session.ID+"&after=1&limit=2", nil)
	rr := httptest.NewRecorder()

	srv.handleSessionEvents(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d", rr.Code)
	}
	var got struct {
		OK     bool                 `json:"ok"`
		Events []types.SessionEvent `json:"events"`
		Latest int64                `json:"latest_position"`
	}
	if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
		t.Fatalf("decode session events: %v", err)
	}
	if len(got.Events) != 2 {
		t.Fatalf("expected 2 incremental events, got %d", len(got.Events))
	}
	if !got.OK {
		t.Fatal("expected ok response")
	}
	if got.Events[0].Position != 2 || got.Events[1].Position != 3 || got.Latest != 3 {
		t.Fatalf("unexpected event positions: latest=%d events=%#v", got.Latest, got.Events)
	}
}

func TestHandleSessionEventsCachesRepeatedReadsAndClearsOnRunEvent(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()
	session, err := database.CreateSession(nil, "events cache", "")
	if err != nil {
		t.Fatalf("create session: %v", err)
	}
	if _, err := database.AppendSessionEvent(&types.SessionEvent{
		SessionID: session.ID,
		ThreadID:  "run-1",
		Type:      types.SessionEventTaskRun,
		Data:      map[string]any{"run_id": "run-1", "status": "started"},
	}); err != nil {
		t.Fatalf("append initial event: %v", err)
	}
	srv := &webServer{app: &App{DB: database}}

	readEvents := func() []types.SessionEvent {
		req := httptest.NewRequest(http.MethodGet, "/api/session/events?session_id="+session.ID+"&limit=80", nil)
		rr := httptest.NewRecorder()
		srv.handleSessionEvents(rr, req)
		if rr.Code != http.StatusOK {
			t.Fatalf("unexpected status: %d body=%s", rr.Code, rr.Body.String())
		}
		var got struct {
			Events []types.SessionEvent `json:"events"`
		}
		if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
			t.Fatalf("decode events: %v", err)
		}
		return got.Events
	}

	if got := readEvents(); len(got) != 1 {
		t.Fatalf("expected initial event, got %#v", got)
	}
	if len(srv.sessionEventsCache.Body) == 0 {
		t.Fatal("expected session events cache to be populated")
	}
	srv.recordRunSessionEvent(map[string]any{
		"event": "task_run",
		"data": map[string]any{
			"session_id": session.ID,
			"run_id":     "run-1",
			"status":     "done",
		},
	})
	if len(srv.sessionEventsCache.Body) != 0 {
		t.Fatal("expected run event append to clear session events cache")
	}
	got := readEvents()
	lastData, _ := got[1].Data.(map[string]any)
	if len(got) != 2 || lastData["status"] != "done" {
		t.Fatalf("expected refreshed events after cache clear, got %#v", got)
	}
}

func BenchmarkHandleSessionEvents(b *testing.B) {
	srv, sessionID := newBenchmarkSessionEventsServer(b)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		srv.clearSessionEventsCache(sessionID)
		req := httptest.NewRequest(http.MethodGet, "/api/session/events?session_id="+sessionID+"&limit=80", nil)
		rr := httptest.NewRecorder()
		srv.handleSessionEvents(rr, req)
		if rr.Code != http.StatusOK {
			b.Fatalf("unexpected status: %d", rr.Code)
		}
	}
}

func BenchmarkHandleSessionEventsCached(b *testing.B) {
	srv, sessionID := newBenchmarkSessionEventsServer(b)
	warmReq := httptest.NewRequest(http.MethodGet, "/api/session/events?session_id="+sessionID+"&limit=80", nil)
	warmRR := httptest.NewRecorder()
	srv.handleSessionEvents(warmRR, warmReq)
	if warmRR.Code != http.StatusOK {
		b.Fatalf("warm events status: %d", warmRR.Code)
	}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		req := httptest.NewRequest(http.MethodGet, "/api/session/events?session_id="+sessionID+"&limit=80", nil)
		rr := httptest.NewRecorder()
		srv.handleSessionEvents(rr, req)
		if rr.Code != http.StatusOK {
			b.Fatalf("unexpected status: %d", rr.Code)
		}
	}
}

func newBenchmarkSessionEventsServer(tb testing.TB) (*webServer, string) {
	tb.Helper()
	database, err := db.Connect(tb.TempDir())
	if err != nil {
		tb.Fatalf("connect db: %v", err)
	}
	tb.Cleanup(func() { database.Close() })
	session, err := database.CreateSession(nil, "events benchmark", "")
	if err != nil {
		tb.Fatalf("create session: %v", err)
	}
	for i := 0; i < 160; i++ {
		eventType := types.SessionEventTaskRun
		switch i % 3 {
		case 1:
			eventType = types.SessionEventRunArtifact
		case 2:
			eventType = types.SessionEventRunReport
		}
		if _, err := database.AppendSessionEvent(&types.SessionEvent{
			SessionID: session.ID,
			ThreadID:  "run-bench",
			Type:      eventType,
			Data: map[string]any{
				"run_id":  "run-bench",
				"status":  "executing",
				"summary": fmt.Sprintf("event %d", i),
			},
		}); err != nil {
			tb.Fatalf("append event %d: %v", i, err)
		}
	}
	return &webServer{app: &App{DB: database}}, session.ID
}

func TestHandleSessionRecommendUsesService(t *testing.T) {
	now := time.Now()
	svc := &commands.ServiceContext{
		SessionRecommend: func(query string, currentSessionID string, limit int) ([]commands.SessionRecommendation, error) {
			if query != "retry" || currentSessionID != "current" || limit != 3 {
				t.Fatalf("unexpected recommend args: query=%q current=%q limit=%d", query, currentSessionID, limit)
			}
			return []commands.SessionRecommendation{{
				Session: types.Session{
					ID:           "session-related",
					Title:        "retry workflow",
					MessageCount: 4,
					CreatedAt:    now,
					UpdatedAt:    now,
				},
				Score:  9.5,
				Reason: "关键词匹配",
			}}, nil
		},
	}
	srv := &webServer{app: &App{CommandServices: svc}}
	req := httptest.NewRequest(http.MethodGet, "/api/session/recommend?q=retry&current_session_id=current&limit=3", nil)
	rr := httptest.NewRecorder()

	srv.handleSessionRecommend(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d", rr.Code)
	}
	var got []webSessionRecommendationInfo
	if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
		t.Fatalf("decode recommendations: %v", err)
	}
	if len(got) != 1 || got[0].ID != "session-related" || got[0].Score != 9.5 {
		t.Fatalf("unexpected recommendations: %#v", got)
	}
	if got[0].Count != 4 || got[0].MessageCount != 4 {
		t.Fatalf("recommendation should expose count and message_count: %#v", got[0])
	}
}

func TestWebMessageInfosIncludesImageAttachments(t *testing.T) {
	infos := webMessageInfos([]types.Message{{
		ID:   "msg-1",
		Role: types.RoleUser,
		Parts: []types.ContentPart{
			types.TextContent{Text: "inspect"},
			types.ImageURLContent{URL: "data:image/png;base64,QUJD", Detail: "high"},
		},
	}})
	if len(infos) != 1 {
		t.Fatalf("infos = %#v", infos)
	}
	if infos[0].Content != "inspect" || len(infos[0].Images) != 1 {
		t.Fatalf("message info missing content/images: %#v", infos[0])
	}
	if infos[0].Images[0].URL != "data:image/png;base64,QUJD" || infos[0].Images[0].Detail != "high" {
		t.Fatalf("image info = %#v", infos[0].Images[0])
	}
}

func TestWebMessageInfosIncludesToolResultImageEvidence(t *testing.T) {
	infos := webMessageInfos([]types.Message{{
		ID:   "result-1",
		Role: types.RoleTool,
		Parts: []types.ContentPart{types.ToolResult{
			ToolCallID: "call-1",
			Content:    "captured",
			Images: []types.ImageArtifact{{
				ID:       "image-1",
				MimeType: "image/png",
				DataURL:  "data:image/png;base64,QUJD",
			}},
		}},
	}})
	if len(infos) != 1 || len(infos[0].Images) != 1 {
		t.Fatalf("tool result image evidence missing: %#v", infos)
	}
	if infos[0].Images[0].URL != "data:image/png;base64,QUJD" || infos[0].Images[0].Detail != "auto" {
		t.Fatalf("tool result image info = %#v", infos[0].Images[0])
	}
}

func TestHandleSessionReturnsEachToolCallPart(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()

	session, err := database.CreateSession(nil, "multiple tool calls", "")
	if err != nil {
		t.Fatalf("create session: %v", err)
	}
	message := types.Message{
		ID:        "assistant-tools",
		SessionID: session.ID,
		Role:      types.RoleAssistant,
		Parts: []types.ContentPart{
			types.ToolCall{ID: "call-read", Name: "read", Input: json.RawMessage(`{"path":"README.md"}`)},
			types.ToolCall{ID: "call-search", Name: "web_search", Input: json.RawMessage(`{"query":"Alaric"}`)},
		},
	}
	if err := database.SaveMessage(&message); err != nil {
		t.Fatalf("save message: %v", err)
	}
	for _, event := range []types.SessionEvent{
		{
			SessionID: session.ID,
			ThreadID:  "run-tools",
			Type:      types.SessionEventTaskRun,
			Data:      map[string]any{"run_id": "run-tools", "request_id": "request-tools", "status": "executing"},
		},
		{
			SessionID: session.ID,
			ThreadID:  "run-tools",
			Type:      types.SessionEventAgentToolUse,
			Data:      map[string]any{"call_id": "call-read", "name": "read", "input": map[string]any{"path": "README.md"}},
		},
		{
			SessionID: session.ID,
			ThreadID:  "run-tools",
			Type:      types.SessionEventAgentToolUse,
			Data:      map[string]any{"call_id": "call-search", "name": "web_search", "input": map[string]any{"query": "Alaric"}},
		},
	} {
		if _, err := database.AppendSessionEvent(&event); err != nil {
			t.Fatalf("append %s event: %v", event.Type, err)
		}
	}

	srv := &webServer{app: &App{DB: database}}
	req := httptest.NewRequest(http.MethodGet, "/api/session?id="+session.ID, nil)
	rr := httptest.NewRecorder()
	srv.handleSession(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d", rr.Code)
	}
	var got struct {
		Messages []struct {
			ID         string `json:"id"`
			Role       string `json:"role"`
			ToolName   string `json:"tool_name"`
			ToolInput  string `json:"tool_input"`
			ToolCallID string `json:"tool_call_id"`
			RunID      string `json:"run_id"`
			RequestID  string `json:"request_id"`
		} `json:"messages"`
	}
	if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
		t.Fatalf("decode session: %v", err)
	}
	if len(got.Messages) != 2 {
		t.Fatalf("tool call messages = %#v, want both tool call parts", got.Messages)
	}
	if got.Messages[0].ID == got.Messages[1].ID {
		t.Fatalf("tool call message IDs must be unique: %#v", got.Messages)
	}
	for i, want := range []struct {
		name, callID, input string
	}{
		{"read", "call-read", `{"path":"README.md"}`},
		{"web_search", "call-search", `{"query":"Alaric"}`},
	} {
		message := got.Messages[i]
		if message.Role != "tool" || message.ToolName != want.name || message.ToolCallID != want.callID || message.ToolInput != want.input {
			t.Fatalf("tool call %d = %#v", i, message)
		}
		if message.RunID != "run-tools" || message.RequestID != "request-tools" {
			t.Fatalf("tool call %d lost run metadata: %#v", i, message)
		}
	}
}

func TestHandleSessionPreservesRunCardMetadata(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()

	session, err := database.CreateSession(nil, "run metadata", "")
	if err != nil {
		t.Fatalf("create session: %v", err)
	}
	messages := []types.Message{
		{
			ID:        "tool-call-message",
			SessionID: session.ID,
			Role:      types.RoleAssistant,
			Parts: []types.ContentPart{types.ToolCall{
				ID:     "call-1",
				Name:   "web_search",
				Input:  json.RawMessage(`{"query":"alaric"}`),
				Status: "running",
			}},
		},
		{
			ID:        "tool-result-message",
			SessionID: session.ID,
			Role:      types.RoleTool,
			Parts: []types.ContentPart{types.ToolResult{
				ToolCallID: "call-1",
				Content:    "search failed",
				Error:      "permission denied",
				IsError:    true,
			}},
		},
	}
	for i := range messages {
		if err := database.SaveMessage(&messages[i]); err != nil {
			t.Fatalf("save message %d: %v", i, err)
		}
	}
	for _, event := range []types.SessionEvent{
		{
			SessionID: session.ID,
			ThreadID:  "run-1",
			Type:      types.SessionEventTaskRun,
			Data: map[string]any{
				"run_id": "run-1", "request_id": "request-1", "status": "planning", "message": "task created",
			},
		},
		{
			SessionID: session.ID,
			ThreadID:  "main",
			Type:      types.SessionEventAgentToolUse,
			Data: map[string]any{
				"call_id": "call-1", "name": "web_search", "input": map[string]any{"query": "alaric"}, "status": "running",
			},
		},
		{
			SessionID: session.ID,
			ThreadID:  "main",
			Type:      types.SessionEventAgentToolResult,
			Data: map[string]any{
				"call_id": "call-1", "name": "web_search", "content": "search failed", "is_error": true, "error": "permission denied",
			},
		},
		{
			SessionID: session.ID,
			ThreadID:  "run-1",
			Type:      types.SessionEventTaskRun,
			Data: map[string]any{
				"run_id": "run-1", "request_id": "request-1", "status": "failed", "message": "task failed",
			},
		},
	} {
		if _, err := database.AppendSessionEvent(&event); err != nil {
			t.Fatalf("append %s event: %v", event.Type, err)
		}
	}

	srv := &webServer{app: &App{DB: database}}
	req := httptest.NewRequest(http.MethodGet, "/api/session?id="+session.ID, nil)
	rr := httptest.NewRecorder()
	srv.handleSession(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d", rr.Code)
	}
	var got struct {
		Messages []struct {
			Role          string `json:"role"`
			ToolName      string `json:"tool_name"`
			ToolInput     string `json:"tool_input"`
			ToolCallID    string `json:"tool_call_id"`
			ToolError     string `json:"tool_error"`
			IsError       bool   `json:"is_error"`
			RunID         string `json:"run_id"`
			RequestID     string `json:"request_id"`
			RunStatus     string `json:"run_status"`
			StatusMessage string `json:"status_message"`
		} `json:"messages"`
		RunEvents []struct {
			Event     string `json:"event"`
			RunID     string `json:"run_id"`
			RequestID string `json:"request_id"`
			Status    string `json:"status"`
			Message   string `json:"message"`
		} `json:"run_events"`
	}
	if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
		t.Fatalf("decode session: %v", err)
	}
	if len(got.Messages) != 2 {
		t.Fatalf("messages = %#v", got.Messages)
	}
	call, result := got.Messages[0], got.Messages[1]
	if call.Role != "tool" || call.ToolName != "web_search" || call.ToolCallID != "call-1" || call.ToolInput != `{"query":"alaric"}` {
		t.Fatalf("tool call metadata lost: %#v", call)
	}
	if result.Role != "tool_result" || result.ToolName != "web_search" || result.ToolCallID != "call-1" || !result.IsError || result.ToolError != "permission denied" {
		t.Fatalf("tool result metadata lost: %#v", result)
	}
	for _, message := range got.Messages {
		if message.RunID != "run-1" || message.RequestID != "request-1" || message.RunStatus != "failed" || message.StatusMessage != "task failed" {
			t.Fatalf("run metadata lost: %#v", message)
		}
	}
	if len(got.RunEvents) != 2 || got.RunEvents[0].Event != "task_run" || got.RunEvents[1].Status != "failed" || got.RunEvents[1].Message != "task failed" {
		t.Fatalf("run events lost: %#v", got.RunEvents)
	}
}

func TestHandleSessionAssociatesOrdinaryMessagesWithTheirRuns(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()

	session, err := database.CreateSession(nil, "ordinary run metadata", "")
	if err != nil {
		t.Fatalf("create session: %v", err)
	}
	messages := []types.Message{
		{ID: "user-1", SessionID: session.ID, Role: types.RoleUser, Parts: []types.ContentPart{types.TextContent{Text: "first task"}}},
		{ID: "assistant-1", SessionID: session.ID, Role: types.RoleAssistant, Parts: []types.ContentPart{types.TextContent{Text: "first answer"}}},
		{ID: "user-2", SessionID: session.ID, Role: types.RoleUser, Parts: []types.ContentPart{types.TextContent{Text: "second task"}}},
		{ID: "assistant-2", SessionID: session.ID, Role: types.RoleAssistant, Parts: []types.ContentPart{types.TextContent{Text: "second answer"}}},
	}
	for i := range messages {
		if err := database.SaveMessage(&messages[i]); err != nil {
			t.Fatalf("save message %d: %v", i, err)
		}
	}
	events := []types.SessionEvent{
		{SessionID: session.ID, ThreadID: "run-1", Type: types.SessionEventTaskRun, Data: map[string]any{"run_id": "run-1", "request_id": "request-1", "status": "planning"}},
		{SessionID: session.ID, ThreadID: "run-1", Type: types.SessionEventUserMessage, Data: map[string]any{"message_id": "user-1"}},
		{SessionID: session.ID, ThreadID: "run-1", Type: types.SessionEventAgentMessage, Data: map[string]any{"message_id": "assistant-1"}},
		{SessionID: session.ID, ThreadID: "run-1", Type: types.SessionEventTaskRun, Data: map[string]any{"run_id": "run-1", "request_id": "request-1", "status": "done", "message": "first completed"}},
		{SessionID: session.ID, ThreadID: "run-2", Type: types.SessionEventTaskRun, Data: map[string]any{"run_id": "run-2", "request_id": "request-2", "status": "planning"}},
		{SessionID: session.ID, ThreadID: "run-2", Type: types.SessionEventUserMessage, Data: map[string]any{"message_id": "user-2"}},
		{SessionID: session.ID, ThreadID: "run-2", Type: types.SessionEventAgentMessage, Data: map[string]any{"message_id": "assistant-2"}},
		{SessionID: session.ID, ThreadID: "run-2", Type: types.SessionEventTaskRun, Data: map[string]any{"run_id": "run-2", "request_id": "request-2", "status": "done", "message": "second completed"}},
	}
	for i := range events {
		if _, err := database.AppendSessionEvent(&events[i]); err != nil {
			t.Fatalf("append event %d: %v", i, err)
		}
	}

	srv := &webServer{app: &App{DB: database}}
	req := httptest.NewRequest(http.MethodGet, "/api/session?id="+session.ID, nil)
	rr := httptest.NewRecorder()
	srv.handleSession(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d", rr.Code)
	}
	var got struct {
		Messages []struct {
			ID            string `json:"id"`
			RunID         string `json:"run_id"`
			RequestID     string `json:"request_id"`
			RunStatus     string `json:"run_status"`
			StatusMessage string `json:"status_message"`
		} `json:"messages"`
	}
	if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
		t.Fatalf("decode session: %v", err)
	}
	if len(got.Messages) != 4 {
		t.Fatalf("messages = %#v", got.Messages)
	}
	for i, want := range []struct {
		runID, requestID, statusMessage string
	}{
		{"run-1", "request-1", "first completed"},
		{"run-1", "request-1", "first completed"},
		{"run-2", "request-2", "second completed"},
		{"run-2", "request-2", "second completed"},
	} {
		message := got.Messages[i]
		if message.RunID != want.runID || message.RequestID != want.requestID || message.RunStatus != "done" || message.StatusMessage != want.statusMessage {
			t.Fatalf("message %s run metadata = %#v", message.ID, message)
		}
	}
}

func TestWebMessageInfosWithEventsKeepsInterleavedRunsSeparate(t *testing.T) {
	messages := []types.Message{
		{ID: "assistant-run-1", Role: types.RoleAssistant, Parts: []types.ContentPart{types.TextContent{Text: "first"}}},
		{ID: "assistant-run-2", Role: types.RoleAssistant, Parts: []types.ContentPart{types.TextContent{Text: "second"}}},
	}
	events := []types.SessionEvent{
		{ThreadID: "run-1", Type: types.SessionEventTaskRun, Data: map[string]any{"run_id": "run-1", "request_id": "request-1", "status": "executing"}},
		{ThreadID: "run-2", Type: types.SessionEventTaskRun, Data: map[string]any{"run_id": "run-2", "request_id": "request-2", "status": "executing"}},
		{ThreadID: "run-1", Type: types.SessionEventAgentMessage, Data: map[string]any{"message_id": "assistant-run-1"}},
		{ThreadID: "run-2", Type: types.SessionEventAgentMessage, Data: map[string]any{"message_id": "assistant-run-2"}},
	}

	infos := webMessageInfosWithEvents(messages, events)
	if len(infos) != 2 {
		t.Fatalf("message infos = %#v", infos)
	}
	if infos[0].RunID != "run-1" || infos[0].RequestID != "request-1" {
		t.Fatalf("first interleaved run metadata = %#v", infos[0])
	}
	if infos[1].RunID != "run-2" || infos[1].RequestID != "request-2" {
		t.Fatalf("second interleaved run metadata = %#v", infos[1])
	}
}

func TestHandleSessionRestoresRunMetadataAfterLargeEventHistory(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()

	session, err := database.CreateSession(nil, "large event history", "")
	if err != nil {
		t.Fatalf("create session: %v", err)
	}
	message := types.Message{
		ID:        "late-tool-call",
		SessionID: session.ID,
		Role:      types.RoleAssistant,
		Parts: []types.ContentPart{types.ToolCall{
			ID: "late-call", Name: "read", Input: json.RawMessage(`{"path":"README.md"}`), Status: "running",
		}},
	}
	if err := database.SaveMessage(&message); err != nil {
		t.Fatalf("save message: %v", err)
	}
	for i := 0; i < 500; i++ {
		if _, err := database.AppendSessionEvent(&types.SessionEvent{
			SessionID: session.ID,
			ThreadID:  "main",
			Type:      types.SessionEventAgentMessage,
			Data:      map[string]any{"summary": fmt.Sprintf("history-%d", i)},
		}); err != nil {
			t.Fatalf("append history event %d: %v", i, err)
		}
	}
	for _, event := range []types.SessionEvent{
		{
			SessionID: session.ID,
			ThreadID:  "late-run",
			Type:      types.SessionEventTaskRun,
			Data:      map[string]any{"run_id": "late-run", "request_id": "late-request", "status": "done", "message": "completed"},
		},
		{
			SessionID: session.ID,
			ThreadID:  "late-run",
			Type:      types.SessionEventAgentToolUse,
			Data:      map[string]any{"call_id": "late-call", "name": "read"},
		},
	} {
		if _, err := database.AppendSessionEvent(&event); err != nil {
			t.Fatalf("append late event: %v", err)
		}
	}

	srv := &webServer{app: &App{DB: database}}
	req := httptest.NewRequest(http.MethodGet, "/api/session?id="+session.ID, nil)
	rr := httptest.NewRecorder()
	srv.handleSession(rr, req)
	var got struct {
		Messages []struct {
			RunID     string `json:"run_id"`
			RequestID string `json:"request_id"`
			RunStatus string `json:"run_status"`
		} `json:"messages"`
	}
	if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
		t.Fatalf("decode session: %v", err)
	}
	if len(got.Messages) != 1 || got.Messages[0].RunID != "late-run" || got.Messages[0].RequestID != "late-request" || got.Messages[0].RunStatus != "done" {
		t.Fatalf("late run metadata lost: %#v", got.Messages)
	}
}
