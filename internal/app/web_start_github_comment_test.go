package app

import (
	"encoding/json"
	"fmt"
	"github.com/alaric-ai/alaric/internal/config"
	"github.com/alaric-ai/alaric/internal/db"
	"github.com/alaric-ai/alaric/internal/types"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestHandleGitHubCommentStartDryRunBuildsLocalPrompt(t *testing.T) {
	srv := &webServer{app: &App{Config: &config.Config{WorkingDir: t.TempDir()}}}
	body := `{
		"dry_run": true,
		"task": {
			"id": "discussion-1",
			"path": "internal/app/web_start.go",
			"line": 42,
			"comment": "Please handle nil input.",
			"author": "reviewer",
			"url": "https://github.com/owner/repo/pull/1#discussion_r1",
			"source": "review_comment"
		}
	}`
	req := httptest.NewRequest(http.MethodPost, "/api/github/comment/start", strings.NewReader(body))
	rr := httptest.NewRecorder()

	srv.handleGitHubCommentStart(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d body=%s", rr.Code, rr.Body.String())
	}
	var got struct {
		OK          bool `json:"ok"`
		DryRun      bool `json:"dry_run"`
		RemoteWrite bool `json:"remote_write"`
		Task        struct {
			Path    string `json:"path"`
			Prompt  string `json:"prompt"`
			Comment string `json:"comment"`
		} `json:"task"`
	}
	if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if !got.OK || !got.DryRun || got.RemoteWrite {
		t.Fatalf("unexpected dry-run response: %#v", got)
	}
	if got.Task.Path != "internal/app/web_start.go" {
		t.Fatalf("expected normalized path, got %q", got.Task.Path)
	}
	for _, want := range []string{"Please handle nil input.", "不要推送", "不要回复远端评论", "运行相关验证"} {
		if !strings.Contains(got.Task.Prompt, want) {
			t.Fatalf("prompt missing %q: %s", want, got.Task.Prompt)
		}
	}
}

func TestHandleGitHubCommentStartRejectsUnsafePath(t *testing.T) {
	srv := &webServer{app: &App{Config: &config.Config{WorkingDir: t.TempDir()}}}
	req := httptest.NewRequest(http.MethodPost, "/api/github/comment/start", strings.NewReader(`{
		"task": {"path": "../secret.txt", "comment": "fix this"}
	}`))
	rr := httptest.NewRecorder()

	srv.handleGitHubCommentStart(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected bad request, got %d body=%s", rr.Code, rr.Body.String())
	}
}

func TestHandleGitHubCommentStartDelegatesToStartFlow(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()
	session, err := database.CreateSession(nil, "github comment", "")
	if err != nil {
		t.Fatalf("create session: %v", err)
	}
	fakeHarness := newFakeWebHarness()
	fakeHarness.database = database
	fakeHarness.sessionID = session.ID
	called := make(chan struct{}, 1)
	runner := fakeValidationRunner{ids: make(chan []string, 1)}
	workingDir := t.TempDir()
	srv := &webServer{
		app: &App{
			DB:     database,
			Config: &config.Config{WorkingDir: workingDir, MaxTurns: 3},
		},
		newHarness: func(sessionID *string, maxTurns int) (webHarnessRunner, *types.Session, error) {
			select {
			case called <- struct{}{}:
			default:
			}
			return fakeHarness, session, nil
		},
		runValidation: func(workingDir string, timeout time.Duration) webValidationRunner {
			return runner
		},
	}
	req := httptest.NewRequest(http.MethodPost, "/api/github/comment/start", strings.NewReader(`{
		"session_id": "`+session.ID+`",
		"task": {
			"id": "discussion-2",
			"path": "internal/app/web_phase_handlers.go",
			"line": 12,
			"comment": "Please add a regression test.",
			"author": "reviewer"
		}
	}`))
	rr := httptest.NewRecorder()

	srv.handleGitHubCommentStart(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d body=%s", rr.Code, rr.Body.String())
	}
	select {
	case <-called:
	case <-time.After(time.Second):
		t.Fatal("expected github comment task to create the normal web harness")
	}
	var got struct {
		OK          bool   `json:"ok"`
		RequestID   string `json:"request_id"`
		RunID       string `json:"run_id"`
		SessionID   string `json:"session_id"`
		RemoteWrite bool   `json:"remote_write"`
	}
	if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if !got.OK || got.RequestID == "" || got.RunID == "" || got.SessionID != session.ID || got.RemoteWrite {
		t.Fatalf("unexpected start response: %#v", got)
	}

	var polled struct {
		Events []map[string]any `json:"events"`
		Done   bool             `json:"done"`
		Next   int              `json:"next"`
	}
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		pollReq := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/api/poll?request_id=%s&after=%d", got.RequestID, polled.Next), nil)
		pollRR := httptest.NewRecorder()
		srv.handlePoll(pollRR, pollReq)
		if err := json.NewDecoder(pollRR.Body).Decode(&polled); err != nil {
			t.Fatalf("decode poll response: %v", err)
		}
		for _, evt := range polled.Events {
			if evt["event"] == "final_report" {
				return
			}
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("expected final_report event for delegated start flow, last poll=%#v", polled)
}
