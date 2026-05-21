package app

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/alaric-ai/alaric/internal/config"
	"github.com/alaric-ai/alaric/internal/release"
)

type fakeReleaseRunner struct {
	run func(context.Context, []release.Definition, ...string) release.Checklist
}

func (f fakeReleaseRunner) Run(ctx context.Context, defs []release.Definition, ids ...string) release.Checklist {
	if f.run != nil {
		return f.run(ctx, defs, ids...)
	}
	return release.NewChecklist(defs)
}

func TestHandleReleaseChecklistGet(t *testing.T) {
	srv := &webServer{app: &App{Config: &config.Config{WorkingDir: t.TempDir()}}}
	req := httptest.NewRequest(http.MethodGet, "/api/release/checklist", nil)
	rr := httptest.NewRecorder()

	srv.handleReleaseChecklist(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d body=%s", rr.Code, rr.Body.String())
	}
	var got struct {
		Checklist struct {
			Runs []struct {
				Status string `json:"status"`
			} `json:"runs"`
		} `json:"checklist"`
	}
	if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if len(got.Checklist.Runs) == 0 {
		t.Fatal("expected default release checks")
	}
	for _, run := range got.Checklist.Runs {
		if run.Status != "pending" {
			t.Fatalf("GET should not execute checks, got status %q", run.Status)
		}
	}
}

func TestHandleReleaseChecklistPostSelectedWebSmoke(t *testing.T) {
	srv := &webServer{app: &App{Config: &config.Config{WorkingDir: t.TempDir()}}}
	mux := http.NewServeMux()
	mux.HandleFunc("/api/release/checklist", srv.handleReleaseChecklist)
	mux.HandleFunc("/api/status", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"ok":true}`))
	})
	mux.HandleFunc("/ping", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("ok"))
	})
	server := httptest.NewServer(mux)
	defer server.Close()

	body := bytes.NewBufferString(`{"ids":["web-http-smoke"]}`)
	req := httptest.NewRequest(http.MethodPost, server.URL+"/api/release/checklist", body)
	req.Host = server.Listener.Addr().String()
	rr := httptest.NewRecorder()

	srv.handleReleaseChecklist(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d body=%s", rr.Code, rr.Body.String())
	}
	var got struct {
		Checklist struct {
			Runs []struct {
				Definition struct {
					ID string `json:"id"`
				} `json:"definition"`
				Status  string `json:"status"`
				Summary string `json:"summary"`
			} `json:"runs"`
		} `json:"checklist"`
	}
	if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	var smokeStatus, smokeSummary string
	for _, run := range got.Checklist.Runs {
		if run.Definition.ID == "web-http-smoke" {
			smokeStatus = run.Status
			smokeSummary = run.Summary
		}
	}
	if smokeStatus != "passed" {
		t.Fatalf("expected web smoke passed, got %q summary=%q", smokeStatus, smokeSummary)
	}
}

func TestHandleReleaseChecklistPostRunsAllWhenIDsEmpty(t *testing.T) {
	var gotIDs []string
	srv := &webServer{
		app: &App{Config: &config.Config{WorkingDir: t.TempDir()}},
		runRelease: func(workingDir, smokeBaseURL string, timeout time.Duration) webReleaseRunner {
			if workingDir == "" || timeout <= 0 {
				t.Fatalf("unexpected runner config: dir=%q timeout=%v", workingDir, timeout)
			}
			return fakeReleaseRunner{
				run: func(ctx context.Context, defs []release.Definition, ids ...string) release.Checklist {
					gotIDs = append([]string(nil), ids...)
					return release.NewChecklist(defs)
				},
			}
		},
	}
	body := bytes.NewBufferString(`{"ids":[]}`)
	req := httptest.NewRequest(http.MethodPost, "/api/release/checklist", body)
	rr := httptest.NewRecorder()

	srv.handleReleaseChecklist(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d body=%s", rr.Code, rr.Body.String())
	}
	if len(gotIDs) != 0 {
		t.Fatalf("expected run-all call with no ids, got %#v", gotIDs)
	}
	var got struct {
		Counts map[string]int `json:"counts"`
	}
	if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if got.Counts["pending"] == 0 {
		t.Fatalf("expected pending checks in response, got %#v", got.Counts)
	}
}

func TestHandleReleaseChecklistPostRejectsUnknownID(t *testing.T) {
	srv := &webServer{app: &App{Config: &config.Config{WorkingDir: t.TempDir()}}}
	body := bytes.NewBufferString(`{"ids":["missing-check"]}`)
	req := httptest.NewRequest(http.MethodPost, "/api/release/checklist", body)
	rr := httptest.NewRecorder()

	srv.handleReleaseChecklist(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected bad request, got %d body=%s", rr.Code, rr.Body.String())
	}
	if !bytes.Contains(rr.Body.Bytes(), []byte("missing-check")) {
		t.Fatalf("error should name unknown check id, got %q", rr.Body.String())
	}
}

func TestRequestBaseURL(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "http://example.test/api/release/checklist", nil)
	req.Host = "example.test"
	if got := requestBaseURL(req); got != "http://example.test" {
		t.Fatalf("requestBaseURL = %q", got)
	}
	req.Header.Set("X-Forwarded-Proto", "https")
	if got := requestBaseURL(req); got != "https://example.test" {
		t.Fatalf("requestBaseURL forwarded = %q", got)
	}
}
