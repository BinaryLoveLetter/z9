package app

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/alaric-ai/alaric/internal/release"
	"github.com/alaric-ai/alaric/internal/sandbox"
	"github.com/alaric-ai/alaric/internal/types"
)

func (s *webServer) handleEnvInferred(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	switch r.Method {
	case http.MethodGet:
		profile := release.InferEnvironmentProfile(s.environmentProfileWorkingDir())
		json.NewEncoder(w).Encode(map[string]any{"ok": true, "profile": profile})
	case http.MethodPost:
		s.handleEnvInferredSave(w, r)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (s *webServer) environmentProfileWorkingDir() string {
	if s != nil && s.cfg != nil && strings.TrimSpace(s.cfg.WorkingDir) != "" {
		return s.cfg.WorkingDir
	}
	if s != nil && s.app != nil && s.app.Config != nil && strings.TrimSpace(s.app.Config.WorkingDir) != "" {
		return s.app.Config.WorkingDir
	}
	return "."
}

func (s *webServer) handleEnvInferredSave(w http.ResponseWriter, r *http.Request) {
	type req struct {
		Confirm  bool   `json:"confirm"`
		Name     string `json:"name"`
		Activate bool   `json:"activate"`
	}
	var body req
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": "invalid json"})
		return
	}
	if !body.Confirm {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": "confirm required"})
		return
	}
	if s == nil || s.app == nil || s.app.DB == nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": "db not available"})
		return
	}
	workingDir := s.environmentProfileWorkingDir()
	inferred := release.InferEnvironmentProfile(workingDir)
	profile := inferred.ToConfirmedEnvironmentProfile(workingDir, body.Name)
	profile.IsActive = body.Activate
	if err := s.app.DB.SaveEnvironmentProfile(&profile); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": webFriendlyError(err)})
		return
	}
	if body.Activate {
		if err := s.app.ApplyEnvironmentProfile(profile.ID); err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": webFriendlyError(err)})
			return
		}
	}
	json.NewEncoder(w).Encode(map[string]any{"ok": true, "id": profile.ID, "profile": profile, "inferred": inferred})
}

func (s *webServer) handleEnvProfiles(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if s == nil || s.app == nil || s.app.DB == nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": "db not available"})
		return
	}
	profiles, err := s.app.DB.ListEnvironmentProfiles()
	if err != nil {
		json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": webFriendlyError(err)})
		return
	}
	if profiles == nil {
		profiles = []types.EnvironmentProfile{}
	}
	json.NewEncoder(w).Encode(map[string]any{"ok": true, "profiles": profiles})
}

func (s *webServer) handleEnvProfileSave(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var p types.EnvironmentProfile
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": "invalid json"})
		return
	}
	if p.Name == "" {
		json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": "name required"})
		return
	}
	if p.WorkingDir == "" {
		p.WorkingDir = "."
	}
	if p.SandboxLevel == "" {
		p.SandboxLevel = types.SandboxLevelPlatform
	}
	if s == nil || s.app == nil || s.app.DB == nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": "db not available"})
		return
	}
	if err := s.app.DB.SaveEnvironmentProfile(&p); err != nil {
		json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": webFriendlyError(err)})
		return
	}
	json.NewEncoder(w).Encode(map[string]any{"ok": true, "id": p.ID})
}

func (s *webServer) handleEnvActive(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if s == nil || s.app == nil || s.app.DB == nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": "db not available"})
		return
	}
	profile, err := s.app.DB.GetActiveEnvironmentProfile()
	if err != nil || profile == nil {
		defaultP := sandbox.DefaultEnvironmentProfile(".")
		json.NewEncoder(w).Encode(map[string]any{"ok": true, "profile": defaultP, "default": true})
		return
	}
	json.NewEncoder(w).Encode(map[string]any{"ok": true, "profile": profile})
}

func (s *webServer) handleEnvActivate(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	type req struct {
		ProfileID string `json:"profile_id"`
	}
	var body req
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": "invalid json"})
		return
	}
	if body.ProfileID == "" {
		json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": "profile_id required"})
		return
	}
	if s == nil || s.app == nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": "app not available"})
		return
	}
	if err := s.app.ApplyEnvironmentProfile(body.ProfileID); err != nil {
		json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": webFriendlyError(err)})
		return
	}
	json.NewEncoder(w).Encode(map[string]any{"ok": true, "profile_id": body.ProfileID})
}

func (s *webServer) handleVaultEntries(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if s.app == nil || s.app.Vault == nil {
		json.NewEncoder(w).Encode(map[string]any{"entries": []any{}})
		return
	}
	entries := s.app.Vault.ResolveAll()
	json.NewEncoder(w).Encode(map[string]any{"entries": entries})
}

func (s *webServer) handleVaultHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if s.app == nil || s.app.Vault == nil {
		json.NewEncoder(w).Encode(map[string]any{
			"total": 0, "loaded": 0, "missing": 0, "not_needed": 0,
		})
		return
	}
	health := s.app.Vault.Health()
	json.NewEncoder(w).Encode(health)
}
