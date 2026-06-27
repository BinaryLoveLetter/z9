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
	"github.com/alaric-ai/alaric/internal/db"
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
		Preflight struct {
			OverallStatus   string `json:"overall_status"`
			ChecklistStatus string `json:"checklist_status"`
			RequiredStatus  string `json:"required_status"`
			RerunPlan       struct {
				Status string `json:"status"`
				Items  []struct {
					ID     string `json:"id"`
					Action string `json:"action"`
				} `json:"items"`
			} `json:"rerun_plan"`
			CloudRunner struct {
				Status      string `json:"status"`
				RemoteWrite bool   `json:"remote_write"`
			} `json:"cloud_runner"`
		} `json:"preflight"`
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
	if got.Preflight.OverallStatus != "review" || got.Preflight.RequiredStatus != "pending" || got.Preflight.ChecklistStatus != "pending" {
		t.Fatalf("unexpected GET preflight summary: %#v", got.Preflight)
	}
	if got.Preflight.RerunPlan.Status != "blocked" || len(got.Preflight.RerunPlan.Items) == 0 {
		t.Fatalf("GET preflight missing rerun plan: %#v", got.Preflight.RerunPlan)
	}
	if got.Preflight.CloudRunner.Status != "not_configured" || got.Preflight.CloudRunner.RemoteWrite {
		t.Fatalf("unexpected GET cloud runner summary: %#v", got.Preflight.CloudRunner)
	}
}

func TestHandleReleaseChecklistGetPreflightCloudBlocked(t *testing.T) {
	cfg := &config.Config{
		WorkingDir: t.TempDir(),
		CloudRunner: config.CloudRunnerConfig{
			Enabled: true,
			Timeout: "20m",
		},
	}
	srv := &webServer{app: &App{Config: cfg}}
	req := httptest.NewRequest(http.MethodGet, "/api/release/checklist", nil)
	rr := httptest.NewRecorder()

	srv.handleReleaseChecklist(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d body=%s", rr.Code, rr.Body.String())
	}
	var got struct {
		Preflight struct {
			OverallStatus string `json:"overall_status"`
			CloudRunner   struct {
				Status  string   `json:"status"`
				Missing []string `json:"missing"`
			} `json:"cloud_runner"`
		} `json:"preflight"`
	}
	if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if got.Preflight.OverallStatus != "review" || got.Preflight.CloudRunner.Status != "blocked" {
		t.Fatalf("expected review summary with blocked cloud runner: %#v", got.Preflight)
	}
	if !containsString(got.Preflight.CloudRunner.Missing, "missing_provider") {
		t.Fatalf("cloud missing reasons not preserved: %#v", got.Preflight.CloudRunner)
	}
}

func TestReleaseCloudRunnerConfigUsesEffectiveConfig(t *testing.T) {
	srv := &webServer{app: &App{Config: &config.Config{
		CloudRunner: config.CloudRunnerConfig{
			Enabled:  true,
			Provider: "local-runner",
			Timeout:  "20m",
		},
	}}}

	got := srv.releaseCloudRunnerConfig()

	if !got.Enabled || got.Provider != "local-runner" || got.Timeout != "20m" {
		t.Fatalf("cloud runner config = %#v, want app config values", got)
	}
}

func TestHandleReleaseChecklistGetPreflightCloudHandshakeReady(t *testing.T) {
	t.Setenv("ALARIC_CLOUD_TOKEN", "placeholder")
	var gotHandshake config.CloudRunnerHandshakeRequest
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&gotHandshake); err != nil {
			t.Fatalf("decode handshake request: %v", err)
		}
		_ = json.NewEncoder(w).Encode(config.CloudRunnerHandshakeResponse{
			Status:       "ready",
			Reason:       "ok",
			Capabilities: []string{"prepare_supported", "artifact_summary_supported"},
			Message:      "metadata accepted",
			NextAction:   "continue dry-run review",
		})
	}))
	defer provider.Close()
	srv := &webServer{app: &App{Config: &config.Config{
		WorkingDir: t.TempDir(),
		CloudRunner: config.CloudRunnerConfig{
			Enabled:           true,
			Provider:          "alaric-cloud",
			Endpoint:          provider.URL,
			WorkspaceTemplate: "go-ci",
			Timeout:           "1s",
			NetworkPolicy:     config.CloudNetworkPolicyRestricted,
			RequiredEnv:       []string{"ALARIC_CLOUD_TOKEN"},
		},
	}}}
	req := httptest.NewRequest(http.MethodGet, "/api/release/checklist", nil)
	rr := httptest.NewRecorder()

	srv.handleReleaseChecklist(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d body=%s", rr.Code, rr.Body.String())
	}
	var got struct {
		Preflight struct {
			CloudRunner map[string]any `json:"cloud_runner"`
		} `json:"preflight"`
	}
	if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if gotHandshake.RemoteWrite || gotHandshake.RequiredEnvPresent["ALARIC_CLOUD_TOKEN"] != true {
		t.Fatalf("handshake request should be no-upload boolean metadata only: %#v", gotHandshake)
	}
	if got.Preflight.CloudRunner["handshake_status"] != "ready" || got.Preflight.CloudRunner["handshake_reason"] != "ok" {
		t.Fatalf("handshake audit missing from preflight: %#v", got.Preflight.CloudRunner)
	}
	if !containsAnyString(got.Preflight.CloudRunner["handshake_capabilities"], "prepare_supported") {
		t.Fatalf("handshake capabilities missing: %#v", got.Preflight.CloudRunner)
	}
	if got.Preflight.CloudRunner["remote_write"] != false {
		t.Fatalf("cloud runner preflight must remain no-upload: %#v", got.Preflight.CloudRunner)
	}
}

func TestHandleReleaseChecklistGetPreflightCloudHandshakeSkipsWhenEnvMissing(t *testing.T) {
	called := false
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
	}))
	defer provider.Close()
	srv := &webServer{app: &App{Config: &config.Config{
		WorkingDir: t.TempDir(),
		CloudRunner: config.CloudRunnerConfig{
			Enabled:           true,
			Provider:          "alaric-cloud",
			Endpoint:          provider.URL,
			WorkspaceTemplate: "go-ci",
			Timeout:           "1s",
			NetworkPolicy:     config.CloudNetworkPolicyRestricted,
			RequiredEnv:       []string{"MISSING_ALARIC_CLOUD_TOKEN"},
		},
	}}}
	req := httptest.NewRequest(http.MethodGet, "/api/release/checklist", nil)
	rr := httptest.NewRecorder()

	srv.handleReleaseChecklist(rr, req)

	if called {
		t.Fatal("missing required env should not call cloud provider")
	}
	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d body=%s", rr.Code, rr.Body.String())
	}
	var got struct {
		Preflight struct {
			CloudRunner map[string]any `json:"cloud_runner"`
		} `json:"preflight"`
	}
	if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if got.Preflight.CloudRunner["handshake_status"] != nil {
		t.Fatalf("blocked env gate should not attach live handshake: %#v", got.Preflight.CloudRunner)
	}
	present, _ := got.Preflight.CloudRunner["required_env_present"].(map[string]any)
	if present["MISSING_ALARIC_CLOUD_TOKEN"] != false {
		t.Fatalf("required env presence should remain boolean metadata: %#v", got.Preflight.CloudRunner)
	}
}

func TestHandleReleaseChecklistGetPreflightCloudHandshakeFailureReasons(t *testing.T) {
	tests := []struct {
		name       string
		handler    http.HandlerFunc
		wantReason string
	}{
		{
			name: "auth missing",
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusUnauthorized)
				_, _ = w.Write([]byte("credential rejected"))
			},
			wantReason: "auth_missing",
		},
		{
			name: "capacity unavailable",
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusServiceUnavailable)
				_, _ = w.Write([]byte("try later"))
			},
			wantReason: "capacity_unavailable",
		},
		{
			name: "invalid response",
			handler: func(w http.ResponseWriter, r *http.Request) {
				_, _ = w.Write([]byte("not-json"))
			},
			wantReason: "invalid_response",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("ALARIC_CLOUD_TOKEN", "placeholder")
			provider := httptest.NewServer(tt.handler)
			defer provider.Close()
			srv := &webServer{app: &App{Config: &config.Config{
				WorkingDir: t.TempDir(),
				CloudRunner: config.CloudRunnerConfig{
					Enabled:           true,
					Provider:          "alaric-cloud",
					Endpoint:          provider.URL,
					WorkspaceTemplate: "go-ci",
					Timeout:           "1s",
					NetworkPolicy:     config.CloudNetworkPolicyRestricted,
					RequiredEnv:       []string{"ALARIC_CLOUD_TOKEN"},
				},
			}}}
			req := httptest.NewRequest(http.MethodGet, "/api/release/checklist", nil)
			rr := httptest.NewRecorder()

			srv.handleReleaseChecklist(rr, req)

			if rr.Code != http.StatusOK {
				t.Fatalf("unexpected status: %d body=%s", rr.Code, rr.Body.String())
			}
			var got struct {
				Preflight struct {
					CloudRunner map[string]any `json:"cloud_runner"`
				} `json:"preflight"`
			}
			if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
				t.Fatalf("decode response: %v", err)
			}
			if got.Preflight.CloudRunner["handshake_status"] != "unavailable" || got.Preflight.CloudRunner["handshake_reason"] != tt.wantReason {
				t.Fatalf("handshake reason mismatch: %#v", got.Preflight.CloudRunner)
			}
		})
	}
}

func TestHandleReleaseChecklistGetCoversCurrentPreflight(t *testing.T) {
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
				Definition struct {
					ID       string `json:"id"`
					Required bool   `json:"required"`
				} `json:"definition"`
			} `json:"runs"`
		} `json:"checklist"`
	}
	if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	byID := map[string]bool{}
	for _, run := range got.Checklist.Runs {
		byID[run.Definition.ID] = run.Definition.Required
	}
	for _, id := range []string{
		"go-test-short",
		"go-vet",
		"go-build",
		"binary-build",
		"frontend-build",
		"frontend-lint",
		"git-diff-check",
		"secret-scan",
		"web-http-smoke",
		"local-runner-preflight",
		"local-runner-smoke",
		"web-vision-smoke",
		"frontend-ui-smoke",
	} {
		if _, ok := byID[id]; !ok {
			t.Fatalf("release checklist API missing current preflight check %q", id)
		}
	}
	if byID["local-runner-preflight"] {
		t.Fatalf("local-runner-preflight should remain optional in API response")
	}
	if byID["local-runner-smoke"] {
		t.Fatalf("local-runner-smoke should remain optional in API response")
	}
	if byID["web-vision-smoke"] {
		t.Fatalf("web-vision-smoke should remain optional in API response")
	}
	if byID["frontend-ui-smoke"] {
		t.Fatalf("frontend-ui-smoke should remain optional in API response")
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
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/":
			w.Write([]byte(`<html><head><link rel="stylesheet" href="/assets/app.css"></head><body><script src="/assets/app.js"></script></body></html>`))
		case "/assets/app.css":
			w.Write([]byte(`body{}`))
		case "/assets/app.js":
			w.Write([]byte(`console.log("ok")`))
		default:
			http.NotFound(w, r)
		}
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
		Preflight struct {
			OverallStatus   string `json:"overall_status"`
			ChecklistStatus string `json:"checklist_status"`
			RequiredStatus  string `json:"required_status"`
			RerunPlan       struct {
				Status      string `json:"status"`
				ReviewItems []struct {
					ID       string `json:"id"`
					Required bool   `json:"required"`
					Action   string `json:"action"`
				} `json:"review_items"`
			} `json:"rerun_plan"`
		} `json:"preflight"`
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
	if got.Preflight.OverallStatus != "blocked" || got.Preflight.RequiredStatus != "failed" {
		t.Fatalf("selected single smoke should keep unselected required checks blocked: %#v", got.Preflight)
	}
}

func TestHandleReleaseChecklistPostSelectedFrontendUISmokeStaysOptional(t *testing.T) {
	var gotIDs []string
	srv := &webServer{
		app: &App{Config: &config.Config{WorkingDir: t.TempDir()}},
		runRelease: func(workingDir, smokeBaseURL string, timeout time.Duration) webReleaseRunner {
			return fakeReleaseRunner{
				run: func(ctx context.Context, defs []release.Definition, ids ...string) release.Checklist {
					gotIDs = append([]string(nil), ids...)
					checklist := release.NewChecklist(defs)
					for i := range checklist.Runs {
						run := &checklist.Runs[i]
						if run.Definition.Required {
							run.Status = release.StatusPassed
							run.Summary = "ok"
							continue
						}
						run.Status = release.StatusSkipped
						run.Summary = "not selected"
					}
					checklist.SetResult("frontend-ui-smoke", release.StatusFailed, "smoke failed", time.Millisecond, time.Now(), time.Now())
					return checklist
				},
			}
		},
	}
	body := bytes.NewBufferString(`{"ids":["frontend-ui-smoke"]}`)
	req := httptest.NewRequest(http.MethodPost, "/api/release/checklist", body)
	rr := httptest.NewRecorder()

	srv.handleReleaseChecklist(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d body=%s", rr.Code, rr.Body.String())
	}
	if len(gotIDs) != 1 || gotIDs[0] != "frontend-ui-smoke" {
		t.Fatalf("frontend smoke id not passed to runner: %#v", gotIDs)
	}
	var got struct {
		Checklist struct {
			Runs []struct {
				Definition struct {
					ID       string `json:"id"`
					Required bool   `json:"required"`
				} `json:"definition"`
				Status string `json:"status"`
			} `json:"runs"`
		} `json:"checklist"`
		Preflight struct {
			OverallStatus   string `json:"overall_status"`
			ChecklistStatus string `json:"checklist_status"`
			RequiredStatus  string `json:"required_status"`
			RerunPlan       struct {
				Status      string `json:"status"`
				ReviewItems []struct {
					ID       string `json:"id"`
					Required bool   `json:"required"`
					Action   string `json:"action"`
				} `json:"review_items"`
			} `json:"rerun_plan"`
		} `json:"preflight"`
	}
	if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	var smokeStatus string
	var smokeRequired bool
	for _, run := range got.Checklist.Runs {
		if run.Definition.ID == "frontend-ui-smoke" {
			smokeStatus = run.Status
			smokeRequired = run.Definition.Required
		}
	}
	if smokeStatus != string(release.StatusFailed) || smokeRequired {
		t.Fatalf("expected optional frontend smoke failure, status=%q required=%t", smokeStatus, smokeRequired)
	}
	if got.Preflight.OverallStatus != "ready" || got.Preflight.RequiredStatus != "passed" || got.Preflight.ChecklistStatus != "failed" {
		t.Fatalf("optional frontend smoke failure should not block required preflight: %#v", got.Preflight)
	}
	if got.Preflight.RerunPlan.Status != "review" || len(got.Preflight.RerunPlan.ReviewItems) == 0 || got.Preflight.RerunPlan.ReviewItems[0].Required {
		t.Fatalf("optional frontend smoke should produce review rerun plan: %#v", got.Preflight.RerunPlan)
	}
}

func TestHandleReleaseChecklistPostSelectedLocalRunnerSmokeStaysOptional(t *testing.T) {
	var gotIDs []string
	srv := &webServer{
		app: &App{Config: &config.Config{WorkingDir: t.TempDir()}},
		runRelease: func(workingDir, smokeBaseURL string, timeout time.Duration) webReleaseRunner {
			return fakeReleaseRunner{
				run: func(ctx context.Context, defs []release.Definition, ids ...string) release.Checklist {
					gotIDs = append([]string(nil), ids...)
					checklist := release.NewChecklist(defs)
					for i := range checklist.Runs {
						run := &checklist.Runs[i]
						if run.Definition.Required {
							run.Status = release.StatusPassed
							run.Summary = "ok"
							continue
						}
						run.Status = release.StatusSkipped
						run.Summary = "not selected"
					}
					checklist.SetResult("local-runner-smoke", release.StatusFailed, "local runner smoke failed", time.Millisecond, time.Now(), time.Now())
					return checklist
				},
			}
		},
	}
	body := bytes.NewBufferString(`{"ids":["local-runner-smoke"]}`)
	req := httptest.NewRequest(http.MethodPost, "/api/release/checklist", body)
	rr := httptest.NewRecorder()

	srv.handleReleaseChecklist(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d body=%s", rr.Code, rr.Body.String())
	}
	if len(gotIDs) != 1 || gotIDs[0] != "local-runner-smoke" {
		t.Fatalf("local runner smoke id not passed to runner: %#v", gotIDs)
	}
	var got struct {
		Checklist struct {
			Runs []struct {
				Definition struct {
					ID       string `json:"id"`
					Required bool   `json:"required"`
				} `json:"definition"`
				Status string `json:"status"`
			} `json:"runs"`
		} `json:"checklist"`
		Preflight struct {
			OverallStatus   string `json:"overall_status"`
			ChecklistStatus string `json:"checklist_status"`
			RequiredStatus  string `json:"required_status"`
		} `json:"preflight"`
	}
	if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	var smokeStatus string
	var smokeRequired bool
	for _, run := range got.Checklist.Runs {
		if run.Definition.ID == "local-runner-smoke" {
			smokeStatus = run.Status
			smokeRequired = run.Definition.Required
		}
	}
	if smokeStatus != string(release.StatusFailed) || smokeRequired {
		t.Fatalf("expected optional local runner smoke failure, status=%q required=%t", smokeStatus, smokeRequired)
	}
	if got.Preflight.OverallStatus != "ready" || got.Preflight.RequiredStatus != "passed" || got.Preflight.ChecklistStatus != "failed" {
		t.Fatalf("optional local runner smoke failure should not block required preflight: %#v", got.Preflight)
	}
}

func TestNewTestHandlerLiveHTTPSmoke(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()
	workingDir := t.TempDir()
	srv := &App{
		DB:     database,
		Config: &config.Config{WorkingDir: workingDir},
	}
	server := httptest.NewServer(NewTestHandler(t.Context(), srv, srv.Config))
	defer server.Close()

	pingResp, err := http.Get(server.URL + "/ping")
	if err != nil {
		t.Fatalf("ping request: %v", err)
	}
	defer pingResp.Body.Close()
	if pingResp.StatusCode != http.StatusOK {
		t.Fatalf("unexpected ping status: %d", pingResp.StatusCode)
	}

	statusResp, err := http.Get(server.URL + "/api/status")
	if err != nil {
		t.Fatalf("status request: %v", err)
	}
	defer statusResp.Body.Close()
	if statusResp.StatusCode != http.StatusOK {
		t.Fatalf("unexpected status code: %d", statusResp.StatusCode)
	}

	newSessionResp, err := http.Post(server.URL+"/api/session/new", "application/json", bytes.NewBufferString(`{"title":"Live Smoke"}`))
	if err != nil {
		t.Fatalf("new session request: %v", err)
	}
	defer newSessionResp.Body.Close()
	if newSessionResp.StatusCode != http.StatusOK {
		t.Fatalf("unexpected new session status: %d", newSessionResp.StatusCode)
	}
	var created struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(newSessionResp.Body).Decode(&created); err != nil {
		t.Fatalf("decode new session: %v", err)
	}
	if created.ID == "" {
		t.Fatal("expected created session id")
	}

	relResp, err := http.Post(server.URL+"/api/release/checklist", "application/json", bytes.NewBufferString(`{"ids":["web-http-smoke"]}`))
	if err != nil {
		t.Fatalf("release checklist request: %v", err)
	}
	defer relResp.Body.Close()
	if relResp.StatusCode != http.StatusOK {
		t.Fatalf("unexpected release checklist status: %d", relResp.StatusCode)
	}
	var rel struct {
		Checklist struct {
			Runs []struct {
				Definition struct {
					ID string `json:"id"`
				} `json:"definition"`
				Status string `json:"status"`
			} `json:"runs"`
		} `json:"checklist"`
	}
	if err := json.NewDecoder(relResp.Body).Decode(&rel); err != nil {
		t.Fatalf("decode release checklist: %v", err)
	}
	var smokeStatus string
	for _, run := range rel.Checklist.Runs {
		if run.Definition.ID == "web-http-smoke" {
			smokeStatus = run.Status
		}
	}
	if smokeStatus != "passed" {
		t.Fatalf("expected web smoke passed, got %q", smokeStatus)
	}
}

func TestNewTestHandlerLiveHTTPSmokeUsesAuthCookie(t *testing.T) {
	t.Setenv("ALARIC_API_TOKEN", "test")
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()
	workingDir := t.TempDir()
	srv := &App{
		DB:     database,
		Config: &config.Config{WorkingDir: workingDir},
	}
	server := httptest.NewServer(NewTestHandler(t.Context(), srv, srv.Config))
	defer server.Close()
	client := server.Client()

	loginReq, err := http.NewRequest(http.MethodPost, server.URL+"/api/auth/session", nil)
	if err != nil {
		t.Fatalf("new login request: %v", err)
	}
	loginReq.Header.Set("Authorization", "Bearer test")
	loginResp, err := client.Do(loginReq)
	if err != nil {
		t.Fatalf("login request: %v", err)
	}
	defer loginResp.Body.Close()
	if loginResp.StatusCode != http.StatusOK {
		t.Fatalf("unexpected login status: %d", loginResp.StatusCode)
	}
	cookies := loginResp.Cookies()
	if len(cookies) == 0 {
		t.Fatal("expected auth cookie")
	}

	relReq, err := http.NewRequest(http.MethodPost, server.URL+"/api/release/checklist", bytes.NewBufferString(`{"ids":["web-http-smoke"]}`))
	if err != nil {
		t.Fatalf("new release request: %v", err)
	}
	relReq.Header.Set("Content-Type", "application/json")
	for _, cookie := range cookies {
		relReq.AddCookie(cookie)
	}
	relResp, err := client.Do(relReq)
	if err != nil {
		t.Fatalf("release checklist request: %v", err)
	}
	defer relResp.Body.Close()
	if relResp.StatusCode != http.StatusOK {
		t.Fatalf("unexpected release checklist status: %d", relResp.StatusCode)
	}
	var rel struct {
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
	if err := json.NewDecoder(relResp.Body).Decode(&rel); err != nil {
		t.Fatalf("decode release checklist: %v", err)
	}
	var smokeStatus, smokeSummary string
	for _, run := range rel.Checklist.Runs {
		if run.Definition.ID == "web-http-smoke" {
			smokeStatus = run.Status
			smokeSummary = run.Summary
		}
	}
	if smokeStatus != "passed" {
		t.Fatalf("expected authenticated web smoke passed, got %q summary=%q", smokeStatus, smokeSummary)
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

func TestHandleReleaseChecklistPostAsyncRunAndPoll(t *testing.T) {
	srv := &webServer{
		app: &App{Config: &config.Config{WorkingDir: t.TempDir()}},
		runRelease: func(workingDir, smokeBaseURL string, timeout time.Duration) webReleaseRunner {
			return fakeReleaseRunner{
				run: func(ctx context.Context, defs []release.Definition, ids ...string) release.Checklist {
					checklist := release.NewChecklist(defs)
					checklist.SetResult("go-build", release.StatusPassed, "ok", time.Millisecond, time.Now(), time.Now())
					for i := range checklist.Runs {
						if checklist.Runs[i].Definition.ID != "go-build" {
							checklist.Runs[i].Status = release.StatusSkipped
							checklist.Runs[i].Summary = "not selected"
						}
					}
					return checklist
				},
			}
		},
	}
	body := bytes.NewBufferString(`{"ids":["go-build"],"async":true}`)
	req := httptest.NewRequest(http.MethodPost, "/api/release/checklist", body)
	rr := httptest.NewRecorder()

	srv.handleReleaseChecklist(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d body=%s", rr.Code, rr.Body.String())
	}
	var started struct {
		JobID  string `json:"job_id"`
		Status string `json:"status"`
	}
	if err := json.NewDecoder(rr.Body).Decode(&started); err != nil {
		t.Fatalf("decode start response: %v", err)
	}
	if started.JobID == "" {
		t.Fatal("expected async job id")
	}
	if started.Status != string(release.StatusRunning) {
		t.Fatalf("expected running job, got %q", started.Status)
	}

	var polled struct {
		Status    string `json:"status"`
		Checklist struct {
			Runs []struct {
				Definition struct {
					ID string `json:"id"`
				} `json:"definition"`
				Status string `json:"status"`
			} `json:"runs"`
		} `json:"checklist"`
		Preflight struct {
			OverallStatus  string `json:"overall_status"`
			RequiredStatus string `json:"required_status"`
		} `json:"preflight"`
	}
	for i := 0; i < 20; i++ {
		pollReq := httptest.NewRequest(http.MethodGet, "/api/release/checklist?job_id="+started.JobID, nil)
		pollRR := httptest.NewRecorder()
		srv.handleReleaseChecklist(pollRR, pollReq)
		if pollRR.Code != http.StatusOK {
			t.Fatalf("unexpected poll status: %d body=%s", pollRR.Code, pollRR.Body.String())
		}
		if err := json.NewDecoder(pollRR.Body).Decode(&polled); err != nil {
			t.Fatalf("decode poll response: %v", err)
		}
		if polled.Status != string(release.StatusRunning) {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if polled.Status != string(release.StatusPassed) {
		t.Fatalf("expected passed async job, got %q", polled.Status)
	}
	var buildStatus string
	for _, run := range polled.Checklist.Runs {
		if run.Definition.ID == "go-build" {
			buildStatus = run.Status
		}
	}
	if buildStatus != string(release.StatusPassed) {
		t.Fatalf("expected go-build passed, got %q", buildStatus)
	}
	if polled.Preflight.OverallStatus != "blocked" || polled.Preflight.RequiredStatus != "failed" {
		t.Fatalf("async poll preflight summary missing blocked required status: %#v", polled.Preflight)
	}
}

func TestHandleReleaseChecklistGetUnknownJob(t *testing.T) {
	srv := &webServer{app: &App{Config: &config.Config{WorkingDir: t.TempDir()}}}
	req := httptest.NewRequest(http.MethodGet, "/api/release/checklist?job_id=missing", nil)
	rr := httptest.NewRecorder()

	srv.handleReleaseChecklist(rr, req)

	if rr.Code != http.StatusNotFound {
		t.Fatalf("expected not found, got %d body=%s", rr.Code, rr.Body.String())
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
