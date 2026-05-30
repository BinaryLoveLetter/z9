package app

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/alaric-ai/alaric/internal/commands"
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
