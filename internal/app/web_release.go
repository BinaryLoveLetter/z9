package app

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/alaric-ai/alaric/internal/release"
)

type webReleaseRunRequest struct {
	IDs []string `json:"ids"`
}

type webReleaseRunner interface {
	Run(context.Context, []release.Definition, ...string) release.Checklist
}

type webReleaseRunnerFactory func(workingDir string, smokeBaseURL string, timeout time.Duration) webReleaseRunner

func (s *webServer) handleReleaseChecklist(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	switch r.Method {
	case http.MethodGet:
		json.NewEncoder(w).Encode(map[string]any{
			"checklist": release.DefaultChecklist(),
		})
	case http.MethodPost:
		var req webReleaseRunRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil && r.Body != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		defs := release.DefaultDefinitions()
		if unknown := unknownReleaseCheckIDs(defs, req.IDs); len(unknown) > 0 {
			http.Error(w, "unknown release check id: "+unknown[0], http.StatusBadRequest)
			return
		}
		runner := s.createReleaseRunner(s.app.Config.WorkingDir, requestBaseURL(r), 10*time.Minute)
		checklist := runner.Run(r.Context(), defs, req.IDs...)
		json.NewEncoder(w).Encode(map[string]any{
			"checklist": checklist,
			"counts":    checklist.Counts(),
		})
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (s *webServer) createReleaseRunner(workingDir, smokeBaseURL string, timeout time.Duration) webReleaseRunner {
	if s != nil && s.runRelease != nil {
		return s.runRelease(workingDir, smokeBaseURL, timeout)
	}
	return release.Runner{
		WorkingDir:   workingDir,
		Timeout:      timeout,
		SmokeBaseURL: smokeBaseURL,
	}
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
