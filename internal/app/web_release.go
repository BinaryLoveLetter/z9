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
		runner := release.Runner{
			WorkingDir:   s.app.Config.WorkingDir,
			Timeout:      10 * time.Minute,
			SmokeBaseURL: requestBaseURL(r),
		}
		checklist := runner.Run(context.Background(), release.DefaultDefinitions(), req.IDs...)
		json.NewEncoder(w).Encode(map[string]any{
			"checklist": checklist,
			"counts":    checklist.Counts(),
		})
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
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
