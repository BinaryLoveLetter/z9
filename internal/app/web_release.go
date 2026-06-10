package app

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"sync/atomic"
	"time"

	"github.com/alaric-ai/alaric/internal/config"
	"github.com/alaric-ai/alaric/internal/release"
	"github.com/alaric-ai/alaric/internal/safego"
)

type webReleaseRunRequest struct {
	IDs   []string `json:"ids"`
	Async bool     `json:"async,omitempty"`
}

type webReleaseJob struct {
	ID         string                 `json:"id"`
	Status     release.Status         `json:"status"`
	Checklist  release.Checklist      `json:"checklist"`
	Counts     map[release.Status]int `json:"counts"`
	Error      string                 `json:"error,omitempty"`
	StartedAt  time.Time              `json:"started_at"`
	FinishedAt time.Time              `json:"finished_at,omitempty"`
}

type webReleaseRunner interface {
	Run(context.Context, []release.Definition, ...string) release.Checklist
}

type webReleaseRunnerFactory func(workingDir string, smokeBaseURL string, timeout time.Duration) webReleaseRunner

var webReleaseJobCounter atomic.Int64

func (s *webServer) handleReleaseChecklist(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		if jobID := strings.TrimSpace(r.URL.Query().Get("job_id")); jobID != "" {
			job := s.releaseJobSnapshot(jobID)
			if job == nil {
				webJSONError(w, http.StatusNotFound, "release job not found")
				return
			}
			webJSON(w, http.StatusOK, map[string]any{
				"job":       job,
				"job_id":    job.ID,
				"status":    job.Status,
				"checklist": job.Checklist,
				"counts":    job.Counts,
				"error":     job.Error,
				"preflight": s.releasePreflightSummary(r.Context(), job.Checklist),
			})
			return
		}
		checklist := release.DefaultChecklist()
		webJSON(w, http.StatusOK, map[string]any{
			"checklist": checklist,
			"preflight": s.releasePreflightSummary(r.Context(), checklist),
		})
	case http.MethodPost:
		var req webReleaseRunRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil && r.Body != nil {
			webHTTPError(w, err, http.StatusBadRequest)
			return
		}
		defs := release.DefaultDefinitions()
		if unknown := unknownReleaseCheckIDs(defs, req.IDs); len(unknown) > 0 {
			webJSONError(w, http.StatusBadRequest, "unknown release check id: "+unknown[0])
			return
		}
		workingDir, err := s.releaseWorkingDir()
		if err != nil {
			webHTTPError(w, err, http.StatusServiceUnavailable)
			return
		}
		runner := s.createReleaseRunner(r, workingDir, requestBaseURL(r), 10*time.Minute)
		if req.Async {
			job := s.startReleaseJob(runner, defs, req.IDs)
			webJSON(w, http.StatusOK, map[string]any{
				"job":       job,
				"job_id":    job.ID,
				"status":    job.Status,
				"checklist": job.Checklist,
				"counts":    job.Counts,
				"preflight": s.releasePreflightSummary(r.Context(), job.Checklist),
			})
			return
		}
		checklist := runner.Run(r.Context(), defs, req.IDs...)
		webJSON(w, http.StatusOK, map[string]any{
			"checklist": checklist,
			"counts":    checklist.Counts(),
			"preflight": s.releasePreflightSummary(r.Context(), checklist),
		})
	default:
		webJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func (s *webServer) releasePreflightSummary(ctx context.Context, checklist release.Checklist) webReleasePreflightSummary {
	return webReleasePreflightSummaryFromChecklist(checklist, webCloudRunnerPlanWithHandshake(ctx, s.releaseCloudRunnerConfig()))
}

func (s *webServer) releaseCloudRunnerConfig() config.CloudRunnerConfig {
	if s == nil {
		return config.CloudRunnerConfig{}
	}
	if s.cfg != nil {
		return s.cfg.CloudRunner
	}
	if s.app != nil && s.app.Config != nil {
		return s.app.Config.CloudRunner
	}
	return config.CloudRunnerConfig{}
}

func webCloudRunnerPlanWithHandshake(ctx context.Context, raw config.CloudRunnerConfig) webCloudRunnerPlan {
	cfg := config.NormalizeCloudRunnerConfig(raw)
	plan := webCloudRunnerPlanForConfig(cfg)
	if !webCloudRunnerShouldProbeHandshake(cfg, plan) {
		return plan
	}
	result := config.ProbeCloudRunnerHandshake(ctx, cfg, func(name string) bool {
		_, ok := os.LookupEnv(name)
		return ok
	}, nil)
	plan.Handshake = &result
	return plan
}

func webCloudRunnerShouldProbeHandshake(cfg config.CloudRunnerConfig, plan webCloudRunnerPlan) bool {
	if !cfg.Enabled || plan.RemoteWrite || plan.Status != "dry_run_ready" {
		return false
	}
	if strings.TrimSpace(cfg.NetworkPolicy) == config.CloudNetworkPolicyDisabled {
		return false
	}
	for _, name := range cfg.RequiredEnv {
		name = strings.TrimSpace(name)
		if name == "" {
			continue
		}
		if present, ok := plan.RequiredEnvPresent[name]; !ok || !present {
			return false
		}
	}
	return true
}

func (s *webServer) releaseWorkingDir() (string, error) {
	if s == nil || s.app == nil || s.app.Config == nil || strings.TrimSpace(s.app.Config.WorkingDir) == "" {
		return "", fmt.Errorf("release checklist working directory is not configured")
	}
	return s.app.Config.WorkingDir, nil
}

func (s *webServer) startReleaseJob(runner webReleaseRunner, defs []release.Definition, ids []string) webReleaseJob {
	job := webReleaseJob{
		ID:        fmt.Sprintf("rel-%d", webReleaseJobCounter.Add(1)),
		Status:    release.StatusRunning,
		Checklist: markReleaseChecklistRunning(release.NewChecklist(defs), ids),
		StartedAt: time.Now(),
	}
	job.Counts = job.Checklist.Counts()
	s.storeReleaseJob(job)

	jobID := job.ID
	selected := append([]string(nil), ids...)
	safego.Go("web.release_job", func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
		defer cancel()
		checklist := runner.Run(ctx, defs, selected...)
		done := webReleaseJob{
			ID:         jobID,
			Status:     release.StatusPassed,
			Checklist:  checklist,
			Counts:     checklist.Counts(),
			StartedAt:  job.StartedAt,
			FinishedAt: time.Now(),
		}
		if done.Counts[release.StatusFailed] > 0 {
			done.Status = release.StatusFailed
		}
		if ctx.Err() != nil {
			done.Status = release.StatusFailed
			done.Error = ctx.Err().Error()
		}
		s.storeReleaseJob(done)
	})

	return job
}

func markReleaseChecklistRunning(checklist release.Checklist, ids []string) release.Checklist {
	selected := map[string]struct{}{}
	for _, id := range ids {
		if strings.TrimSpace(id) != "" {
			selected[id] = struct{}{}
		}
	}
	for i := range checklist.Runs {
		if len(selected) > 0 {
			if _, ok := selected[checklist.Runs[i].Definition.ID]; !ok {
				checklist.Runs[i].Status = release.StatusSkipped
				checklist.Runs[i].Summary = "not selected"
				continue
			}
		}
		checklist.Runs[i].Status = release.StatusRunning
		checklist.Runs[i].StartedAt = time.Now()
	}
	return checklist
}

func (s *webServer) storeReleaseJob(job webReleaseJob) {
	if s == nil {
		return
	}
	s.releaseJobsMu.Lock()
	defer s.releaseJobsMu.Unlock()
	if s.releaseJobs == nil {
		s.releaseJobs = map[string]*webReleaseJob{}
	}
	cp := job
	s.releaseJobs[job.ID] = &cp
}

func (s *webServer) releaseJobSnapshot(id string) *webReleaseJob {
	if s == nil {
		return nil
	}
	s.releaseJobsMu.Lock()
	defer s.releaseJobsMu.Unlock()
	job := s.releaseJobs[id]
	if job == nil {
		return nil
	}
	cp := *job
	return &cp
}

func (s *webServer) createReleaseRunner(r *http.Request, workingDir, smokeBaseURL string, timeout time.Duration) webReleaseRunner {
	if s != nil && s.runRelease != nil {
		return s.runRelease(workingDir, smokeBaseURL, timeout)
	}
	return release.Runner{
		WorkingDir:   workingDir,
		Timeout:      timeout,
		SmokeBaseURL: smokeBaseURL,
		SmokeCookies: releaseSmokeCookies(r),
	}
}

func releaseSmokeCookies(r *http.Request) []*http.Cookie {
	if r == nil {
		return nil
	}
	cookie, err := r.Cookie(webAuthCookieName)
	if err != nil {
		return nil
	}
	return []*http.Cookie{{ // #nosec G124 -- copied only for local release smoke requests; attributes are set below.
		Name:     cookie.Name,
		Value:    cookie.Value,
		Path:     "/api",
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
		Secure:   shouldSetSecureCookie(r),
	}}
}

func unknownReleaseCheckIDs(defs []release.Definition, ids []string) []string {
	if len(ids) == 0 {
		return nil
	}
	known := make(map[string]struct{}, len(defs))
	for _, def := range defs {
		known[def.ID] = struct{}{}
	}
	var unknown []string
	for _, id := range ids {
		if id == "" {
			continue
		}
		if _, ok := known[id]; !ok {
			unknown = append(unknown, id)
		}
	}
	return unknown
}

func requestBaseURL(r *http.Request) string {
	scheme := "http"
	if r.TLS != nil {
		scheme = "https"
	}
	if forwarded := r.Header.Get("X-Forwarded-Proto"); forwarded == "http" || forwarded == "https" {
		scheme = forwarded
	}
	return scheme + "://" + r.Host
}
