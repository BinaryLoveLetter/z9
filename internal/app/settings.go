package app

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
)

// WebSettings holds all feature flags and user preferences.
// Stored as JSON in <workingDir>/.alaric/settings.json
// The AI can manage these with its existing edit tool.
type WebSettings struct {
	mu sync.RWMutex

	// File path
	path string

	// Feature toggles
	StorylineEnabled    bool `json:"storyline_enabled"`
	AchievementsEnabled bool `json:"achievements_enabled"`
	MCPEnabled          bool `json:"mcp_enabled"`
	HealthReportEnabled bool `json:"health_report_enabled"`
	DigestEnabled       bool `json:"digest_enabled"`
	ContextHintsEnabled bool `json:"context_hints_enabled"`
	ReviewEnabled       bool `json:"review_enabled"`
	WarRoomEnabled      bool `json:"war_room_enabled"`
	WorkshopEnabled     bool `json:"workshop_enabled"`
	MemoryEnabled       bool `json:"memory_enabled"`
	ReleaseNotesEnabled bool `json:"release_notes_enabled"`

	// Approval mode: "manual" | "review-only" | "auto"
	ApprovalMode string `json:"approval_mode"`

	// Misc
	AutoApproveSafe        bool `json:"auto_approve_safe"`
	AutoRunHeavyValidation bool `json:"auto_run_heavy_validation"`
	LocalRunnerEnabled     bool `json:"local_runner_enabled"`
}

func defaultSettings() *WebSettings {
	return &WebSettings{
		StorylineEnabled:       true,
		AchievementsEnabled:    true,
		MCPEnabled:             true,
		HealthReportEnabled:    true,
		DigestEnabled:          true,
		ContextHintsEnabled:    true,
		ReviewEnabled:          false,
		WarRoomEnabled:         false,
		WorkshopEnabled:        false,
		MemoryEnabled:          false,
		ReleaseNotesEnabled:    false,
		ApprovalMode:           "manual",
		AutoApproveSafe:        false,
		AutoRunHeavyValidation: false,
		LocalRunnerEnabled:     false,
	}
}

func loadSettings(workingDir string) *WebSettings {
	settingsDir := filepath.Join(workingDir, ".alaric")
	settingsPath := filepath.Join(settingsDir, "settings.json")

	s := defaultSettings()
	s.path = settingsPath

	// Ensure .alaric directory exists
	os.MkdirAll(settingsDir, 0755)

	data, err := os.ReadFile(settingsPath)
	if err != nil {
		// File doesn't exist — write defaults
		s.Save()
		return s
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	json.Unmarshal(data, s)
	return s
}

// Save writes current settings to disk (atomically via temp file).
func (s *WebSettings) Save() error {
	s.mu.RLock()
	data, err := json.MarshalIndent(s, "", "  ")
	s.mu.RUnlock()
	if err != nil {
		return err
	}

	tmpPath := s.path + ".tmp"
	if err := os.WriteFile(tmpPath, data, 0644); err != nil {
		return err
	}
	return os.Rename(tmpPath, s.path)
}

// Reload re-reads settings from disk (called after AI edits the file).
func (s *WebSettings) Reload() {
	data, err := os.ReadFile(s.path)
	if err != nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	json.Unmarshal(data, s)
}

// Snapshot returns a copy of current settings for API responses.
func (s *WebSettings) Snapshot() *WebSettings {
	s.mu.RLock()
	defer s.mu.RUnlock()
	// Manual copy to avoid copying sync.RWMutex
	return &WebSettings{
		StorylineEnabled:       s.StorylineEnabled,
		AchievementsEnabled:    s.AchievementsEnabled,
		MCPEnabled:             s.MCPEnabled,
		HealthReportEnabled:    s.HealthReportEnabled,
		DigestEnabled:          s.DigestEnabled,
		ContextHintsEnabled:    s.ContextHintsEnabled,
		ReviewEnabled:          s.ReviewEnabled,
		WarRoomEnabled:         s.WarRoomEnabled,
		WorkshopEnabled:        s.WorkshopEnabled,
		MemoryEnabled:          s.MemoryEnabled,
		ReleaseNotesEnabled:    s.ReleaseNotesEnabled,
		ApprovalMode:           s.ApprovalMode,
		AutoApproveSafe:        s.AutoApproveSafe,
		AutoRunHeavyValidation: s.AutoRunHeavyValidation,
		LocalRunnerEnabled:     s.LocalRunnerEnabled,
	}
}
