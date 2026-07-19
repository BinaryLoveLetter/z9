package app

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/alaric-ai/alaric/internal/config"
	"github.com/alaric-ai/alaric/internal/provider"
	"github.com/alaric-ai/alaric/internal/types"
)

func TestHandleStatusOpenProjectSwitchesWorkingDir(t *testing.T) {
	originalDir := t.TempDir()
	nextDir := t.TempDir()
	cfg := &config.Config{
		WorkingDir:      originalDir,
		DataDir:         t.TempDir(),
		DefaultModel:    types.ModelID("test-model"),
		DefaultProvider: types.ModelProvider("test-provider"),
		PermissionMode:  types.ModeDefault,
		MaxTurns:        3,
	}
	application := &App{
		Config:        cfg,
		MultiProvider: provider.NewMultiProvider(),
		ToolRuntime:   &ToolRuntime{},
	}
	srv := &webServer{app: application, cfg: cfg, settings: defaultSettings()}

	body, _ := json.Marshal(map[string]string{
		"action": "open_project",
		"path":   nextDir,
	})
	req := httptest.NewRequest(http.MethodPost, "/api/status", bytes.NewReader(body))
	rr := httptest.NewRecorder()
	srv.handleStatus(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("open_project status = %d body=%s", rr.Code, rr.Body.String())
	}
	var got struct {
		Path     string `json:"path"`
		Canceled bool   `json:"canceled"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode open_project response: %v", err)
	}
	wantPath, _ := filepath.Abs(nextDir)
	wantPath = filepath.Clean(wantPath)
	if got.Canceled || got.Path != wantPath {
		t.Fatalf("open_project response = %#v, want path %q and not canceled", got, wantPath)
	}
	if cfg.WorkingDir != wantPath {
		t.Fatalf("config working dir = %q, want %q", cfg.WorkingDir, wantPath)
	}
	if application.CommandServices == nil || application.CommandServices.WorkingDir != wantPath {
		t.Fatalf("command services working dir = %#v, want %q", application.CommandServices, wantPath)
	}

	statusReq := httptest.NewRequest(http.MethodGet, "/api/status", nil)
	statusRR := httptest.NewRecorder()
	srv.handleStatus(statusRR, statusReq)
	if statusRR.Code != http.StatusOK {
		t.Fatalf("status after switch = %d body=%s", statusRR.Code, statusRR.Body.String())
	}
	var status struct {
		WorkingDir string `json:"working_dir"`
	}
	if err := json.Unmarshal(statusRR.Body.Bytes(), &status); err != nil {
		t.Fatalf("decode status response: %v", err)
	}
	if status.WorkingDir != wantPath {
		t.Fatalf("status working dir = %q, want %q", status.WorkingDir, wantPath)
	}
}

func TestOpenProjectFolderReportsCanceledWhenPickerReturnsEmptyPath(t *testing.T) {
	originalPicker := nativeFolderPicker
	nativeFolderPicker = func() (string, error) { return "", nil }
	t.Cleanup(func() { nativeFolderPicker = originalPicker })

	cfg := &config.Config{WorkingDir: t.TempDir(), DataDir: t.TempDir()}
	srv := &webServer{
		app:      &App{Config: cfg, MultiProvider: provider.NewMultiProvider()},
		cfg:      cfg,
		settings: defaultSettings(),
	}

	path, canceled, err := srv.openProjectFolder("")
	if err != nil {
		t.Fatalf("openProjectFolder returned error: %v", err)
	}
	if !canceled || path != "" {
		t.Fatalf("openProjectFolder = path %q canceled %v, want canceled empty path", path, canceled)
	}
}
