package app

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/alaric-ai/alaric/internal/agent"
	"github.com/alaric-ai/alaric/internal/config"
	"github.com/alaric-ai/alaric/internal/db"
	"github.com/alaric-ai/alaric/internal/release"
	"github.com/alaric-ai/alaric/internal/types"
	"github.com/alaric-ai/alaric/internal/worktree"
)

func TestHandleUsageNoDB(t *testing.T) {
	srv := &webServer{app: &App{}}
	req := httptest.NewRequest(http.MethodGet, "/api/usage?session_id=s1", nil)
	rr := httptest.NewRecorder()

	srv.handleUsage(rr, req)

	if rr.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected service unavailable, got %d body=%s", rr.Code, rr.Body.String())
	}
}

func TestHandleUsageReportsCacheHitRate(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()
	session, err := database.CreateSession(nil, "S1", "")
	if err != nil {
		t.Fatalf("CreateSession failed: %v", err)
	}
	if err := database.RecordUsage(session.ID, "m1", 100, 20, 40, 10, 0.12); err != nil {
		t.Fatalf("RecordUsage failed: %v", err)
	}
	srv := &webServer{app: &App{DB: database}}
	req := httptest.NewRequest(http.MethodGet, "/api/usage?session_id="+session.ID, nil)
	rr := httptest.NewRecorder()

	srv.handleUsage(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected ok, got %d body=%s", rr.Code, rr.Body.String())
	}
	var got struct {
		SessionCost       float64 `json:"session_cost"`
		CacheHitRate      float64 `json:"cache_hit_rate"`
		CacheReusableRate float64 `json:"cache_reusable_rate"`
		CacheReadTokens   int64   `json:"cache_read_tokens"`
		CacheCreateTokens int64   `json:"cache_creation_tokens"`
		MonthUsage        struct {
			InputTokens     int64   `json:"input_tokens"`
			CacheHitRate    float64 `json:"cache_hit_rate"`
			CacheReadTokens int64   `json:"cache_read_tokens"`
		} `json:"month_usage"`
	}
	if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if got.SessionCost != 0.12 || got.CacheHitRate != 0.4 || got.CacheReusableRate != 0.5 {
		t.Fatalf("unexpected usage response: %#v", got)
	}
	if got.CacheReadTokens != 40 || got.CacheCreateTokens != 10 || got.MonthUsage.InputTokens != 100 || got.MonthUsage.CacheReadTokens != 40 {
		t.Fatalf("unexpected cache token response: %#v", got)
	}
}

func TestHandleSessionTitleNoDB(t *testing.T) {
	srv := &webServer{app: &App{}}
	body := bytes.NewBufferString(`{"session_id":"s1","title":"T"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/session/title", body)
	rr := httptest.NewRecorder()

	srv.handleSessionTitle(rr, req)

	if rr.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected service unavailable, got %d body=%s", rr.Code, rr.Body.String())
	}
}

func TestHandleSettingsNoSettings(t *testing.T) {
	srv := &webServer{}
	req := httptest.NewRequest(http.MethodGet, "/api/settings", nil)
	rr := httptest.NewRecorder()

	srv.handleSettings(rr, req)

	if rr.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected service unavailable, got %d body=%s", rr.Code, rr.Body.String())
	}
}

func TestHandleSettingsReportsSaveFailure(t *testing.T) {
	settings := defaultSettings()
	settings.path = filepath.Join(t.TempDir(), "missing", "settings.json")
	srv := &webServer{settings: settings}
	req := httptest.NewRequest(http.MethodPost, "/api/settings", strings.NewReader(`{"digest_enabled":false}`))
	rr := httptest.NewRecorder()

	srv.handleSettings(rr, req)

	if rr.Code != http.StatusInternalServerError {
		t.Fatalf("expected internal server error, got %d body=%s", rr.Code, rr.Body.String())
	}
	if !bytes.Contains(rr.Body.Bytes(), []byte(`"ok":false`)) {
		t.Fatalf("expected application error body, got %q", rr.Body.String())
	}
}

func TestHandleSettingsUpdatesHeavyValidationFlag(t *testing.T) {
	dir := t.TempDir()
	settings := defaultSettings()
	settings.path = filepath.Join(dir, "settings.json")
	srv := &webServer{settings: settings}
	req := httptest.NewRequest(http.MethodPost, "/api/settings", strings.NewReader(`{"auto_run_heavy_validation":true}`))
	rr := httptest.NewRecorder()

	srv.handleSettings(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d body=%s", rr.Code, rr.Body.String())
	}
	if !settings.AutoRunHeavyValidation {
		t.Fatal("expected heavy validation setting to be enabled")
	}
	saved := defaultSettings()
	data, err := os.ReadFile(settings.path)
	if err != nil {
		t.Fatalf("read settings: %v", err)
	}
	if err := json.Unmarshal(data, saved); err != nil {
		t.Fatalf("decode settings: %v", err)
	}
	if !saved.AutoRunHeavyValidation {
		t.Fatal("expected heavy validation setting to be saved")
	}
}

func TestHandleSettingsUpdatesLocalRunnerFlag(t *testing.T) {
	dir := t.TempDir()
	settings := defaultSettings()
	settings.path = filepath.Join(dir, "settings.json")
	if !settings.LocalRunnerEnabled {
		t.Fatal("local runner should be enabled by default")
	}
	srv := &webServer{settings: settings}

	getReq := httptest.NewRequest(http.MethodGet, "/api/settings", nil)
	getRR := httptest.NewRecorder()
	srv.handleSettings(getRR, getReq)
	if getRR.Code != http.StatusOK {
		t.Fatalf("unexpected get status: %d body=%s", getRR.Code, getRR.Body.String())
	}
	var got WebSettings
	if err := json.Unmarshal(getRR.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode get settings: %v", err)
	}
	if !got.LocalRunnerEnabled {
		t.Fatalf("expected local runner enabled by default, got local_runner_enabled=%v", got.LocalRunnerEnabled)
	}

	postReq := httptest.NewRequest(http.MethodPost, "/api/settings", strings.NewReader(`{"local_runner_enabled":false}`))
	postRR := httptest.NewRecorder()
	srv.handleSettings(postRR, postReq)
	if postRR.Code != http.StatusOK {
		t.Fatalf("unexpected post status: %d body=%s", postRR.Code, postRR.Body.String())
	}
	if settings.LocalRunnerEnabled {
		t.Fatal("expected local runner setting to be disabled after toggle")
	}
	saved := defaultSettings()
	data, err := os.ReadFile(settings.path)
	if err != nil {
		t.Fatalf("read settings: %v", err)
	}
	if err := json.Unmarshal(data, saved); err != nil {
		t.Fatalf("decode settings: %v", err)
	}
	if saved.LocalRunnerEnabled {
		t.Fatal("expected local runner setting to be saved as disabled")
	}
	settings.LocalRunnerEnabled = true
	settings.Reload()
	if settings.LocalRunnerEnabled {
		t.Fatal("expected local runner setting to reload disabled from disk")
	}
}

func TestHandleEnvProfilesNoDB(t *testing.T) {
	srv := &webServer{app: &App{}}
	req := httptest.NewRequest(http.MethodGet, "/api/environment/profiles", nil)
	rr := httptest.NewRecorder()

	srv.handleEnvProfiles(rr, req)

	if rr.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected service unavailable, got %d body=%s", rr.Code, rr.Body.String())
	}
}

func TestHandleEnvInferredUsesConfiguredWorkingDir(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.test/app\n\ngo 1.23\n"), 0600); err != nil {
		t.Fatal(err)
	}
	srv := &webServer{cfg: &config.Config{WorkingDir: dir}}
	req := httptest.NewRequest(http.MethodGet, "/api/environment/inferred", nil)
	rr := httptest.NewRecorder()

	srv.handleEnvInferred(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d body=%s", rr.Code, rr.Body.String())
	}
	var got struct {
		OK      bool                       `json:"ok"`
		Profile release.EnvironmentProfile `json:"profile"`
	}
	if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if !got.OK {
		t.Fatalf("expected ok response: %#v", got)
	}
	if !releaseProfileHasCommand(got.Profile, release.EnvironmentCommandTest, "go test -count=1 ./...") {
		t.Fatalf("expected inferred go test command, got %#v", got.Profile.Commands)
	}
	if got.Profile.WorkingDirName == "" || strings.Contains(got.Profile.WorkingDirName, string(os.PathSeparator)) {
		t.Fatalf("working dir name should be bounded, got %q", got.Profile.WorkingDirName)
	}
}

func TestHandleEnvInferredRequiresConfirmBeforeSave(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.test/app\n\ngo 1.23\n"), 0600); err != nil {
		t.Fatal(err)
	}
	srv := &webServer{app: &App{DB: database}, cfg: &config.Config{WorkingDir: dir}}
	req := httptest.NewRequest(http.MethodPost, "/api/environment/inferred", strings.NewReader(`{"name":"未确认"}`))
	rr := httptest.NewRecorder()

	srv.handleEnvInferred(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected bad request, got %d body=%s", rr.Code, rr.Body.String())
	}
	profiles, err := database.ListEnvironmentProfiles()
	if err != nil {
		t.Fatalf("list profiles: %v", err)
	}
	if len(profiles) != 0 {
		t.Fatalf("expected no profile to be saved without confirm, got %#v", profiles)
	}
}

func TestHandleEnvInferredSaveCreatesConfirmedProfile(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.test/app\n\ngo 1.23\n"), 0600); err != nil {
		t.Fatal(err)
	}
	srv := &webServer{app: &App{DB: database}, cfg: &config.Config{WorkingDir: dir}}
	req := httptest.NewRequest(http.MethodPost, "/api/environment/inferred", strings.NewReader(`{"confirm":true,"name":"确认环境"}`))
	rr := httptest.NewRecorder()

	srv.handleEnvInferred(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d body=%s", rr.Code, rr.Body.String())
	}
	var got struct {
		OK      bool                     `json:"ok"`
		ID      string                   `json:"id"`
		Profile types.EnvironmentProfile `json:"profile"`
	}
	if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if !got.OK || got.ID == "" {
		t.Fatalf("unexpected response: %#v", got)
	}
	saved, err := database.GetEnvironmentProfile(got.ID)
	if err != nil {
		t.Fatalf("get saved profile: %v", err)
	}
	if saved.Name != "确认环境" || saved.WorkingDir != dir {
		t.Fatalf("saved profile mismatch: %#v", saved)
	}
	if len(saved.Commands) == 0 || saved.Commands[0].Command == "" {
		t.Fatalf("expected confirmed commands to be saved: %#v", saved.Commands)
	}
	if !stringSliceContains(saved.AllowedCommands, "go") {
		t.Fatalf("expected allowed command executable to be persisted, got %#v", saved.AllowedCommands)
	}
}

func TestHandleEnvInferredSaveCanActivateProfile(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.test/app\n\ngo 1.23\n"), 0600); err != nil {
		t.Fatal(err)
	}
	app := &App{DB: database}
	srv := &webServer{app: app, cfg: &config.Config{WorkingDir: dir}}
	req := httptest.NewRequest(http.MethodPost, "/api/environment/inferred", strings.NewReader(`{"confirm":true,"name":"启用环境","activate":true}`))
	rr := httptest.NewRecorder()

	srv.handleEnvInferred(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d body=%s", rr.Code, rr.Body.String())
	}
	var got struct {
		OK      bool                     `json:"ok"`
		ID      string                   `json:"id"`
		Profile types.EnvironmentProfile `json:"profile"`
	}
	if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if !got.OK || got.ID == "" || !got.Profile.IsActive {
		t.Fatalf("expected active saved profile response, got %#v", got)
	}
	active, err := database.GetActiveEnvironmentProfile()
	if err != nil {
		t.Fatalf("get active profile: %v", err)
	}
	if active == nil || active.ID != got.ID {
		t.Fatalf("expected saved profile to become active, got %#v want %s", active, got.ID)
	}
}

func TestHandleChronicleNoDB(t *testing.T) {
	srv := &webServer{app: &App{}}
	req := httptest.NewRequest(http.MethodGet, "/api/chronicle", nil)
	rr := httptest.NewRecorder()

	srv.handleChronicle(rr, req)

	if rr.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected service unavailable, got %d body=%s", rr.Code, rr.Body.String())
	}
}

func releaseProfileHasCommand(profile release.EnvironmentProfile, category, command string) bool {
	for _, got := range profile.Commands {
		if got.Category == category && got.Command == command {
			return true
		}
	}
	return false
}

func stringSliceContains(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}

func TestHandleChronicleGenerateNoDB(t *testing.T) {
	srv := &webServer{app: &App{}}
	req := httptest.NewRequest(http.MethodPost, "/api/chronicle/generate", nil)
	rr := httptest.NewRecorder()

	srv.handleChronicleGenerate(rr, req)

	if rr.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected service unavailable, got %d body=%s", rr.Code, rr.Body.String())
	}
}

func TestHandleChronicleGenerateWritesGroupedMemory(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()
	srv := &webServer{app: &App{DB: database}}
	srv.sessions.Store("session-1", &webSession{messages: []types.Message{{
		Role:  types.RoleUser,
		Parts: []types.ContentPart{types.TextContent{Text: "验证结论：frontend build passed"}},
	}}})

	req := httptest.NewRequest(http.MethodPost, "/api/chronicle/generate", nil)
	rr := httptest.NewRecorder()
	srv.handleChronicleGenerate(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d body=%s", rr.Code, rr.Body.String())
	}
	var got struct {
		OK      bool   `json:"ok"`
		Written bool   `json:"written"`
		Group   string `json:"group"`
		Key     string `json:"key"`
		Summary string `json:"summary"`
	}
	if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if !got.OK || !got.Written || got.Group != "validation" || got.Key != "recent" {
		t.Fatalf("unexpected response: %#v", got)
	}
	if got.Summary == "" {
		t.Fatalf("expected generated summary: %#v", got)
	}
	entries, err := database.GetChronicle("memory", 10)
	if err != nil {
		t.Fatalf("GetChronicle failed: %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("expected one memory entry, got %#v", entries)
	}
	content, _ := entries[0]["content"].(string)
	if !strings.Contains(content, "validation.recent:") || !strings.Contains(content, "frontend build passed") {
		t.Fatalf("generated memory should be grouped: %q", content)
	}
}

func TestHandleMaintenanceNoDB(t *testing.T) {
	srv := &webServer{app: &App{}}
	req := httptest.NewRequest(http.MethodGet, "/api/maintenance", nil)
	rr := httptest.NewRecorder()

	srv.handleMaintenance(rr, req)

	if rr.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected service unavailable, got %d body=%s", rr.Code, rr.Body.String())
	}
}

func TestHandleMaintenancePreviewsAndRequiresConfirm(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()
	session, err := database.CreateSession(nil, "maintenance", "")
	if err != nil {
		t.Fatalf("create session: %v", err)
	}
	if _, err := database.AppendSessionEvent(&types.SessionEvent{
		SessionID: session.ID,
		Type:      types.SessionEventAgentToolResult,
		Data:      map[string]any{"summary": "old tool result"},
		CreatedAt: time.Now().Add(-40 * 24 * time.Hour),
	}); err != nil {
		t.Fatalf("append old event: %v", err)
	}
	srv := &webServer{app: &App{DB: database}}

	req := httptest.NewRequest(http.MethodPost, "/api/maintenance", strings.NewReader(`{"retention_days":30}`))
	rr := httptest.NewRecorder()
	srv.handleMaintenance(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d body=%s", rr.Code, rr.Body.String())
	}
	var got struct {
		OK              bool   `json:"ok"`
		Mode            string `json:"mode"`
		RequiresConfirm bool   `json:"requires_confirm"`
		Summary         struct {
			OldLowValueEvents int64 `json:"old_low_value_events"`
			DeletedEvents     int64 `json:"deleted_events"`
		} `json:"summary"`
	}
	if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if !got.OK || got.Mode != "preview" || !got.RequiresConfirm || got.Summary.OldLowValueEvents != 1 || got.Summary.DeletedEvents != 0 {
		t.Fatalf("unexpected preview response: %#v", got)
	}
	events, err := database.ListSessionEvents(session.ID, types.SessionEventFilter{Limit: 10})
	if err != nil || len(events) != 1 {
		t.Fatalf("preview should not delete events, events=%#v err=%v", events, err)
	}
}

func TestHandleMaintenanceRunsConfirmedCleanup(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()
	session, err := database.CreateSession(nil, "maintenance-run", "")
	if err != nil {
		t.Fatalf("create session: %v", err)
	}
	if _, err := database.AppendSessionEvent(&types.SessionEvent{
		SessionID: session.ID,
		Type:      types.SessionEventUsage,
		Data:      map[string]any{"summary": "old usage"},
		CreatedAt: time.Now().Add(-40 * 24 * time.Hour),
	}); err != nil {
		t.Fatalf("append old event: %v", err)
	}
	srv := &webServer{app: &App{DB: database}}

	req := httptest.NewRequest(http.MethodPost, "/api/maintenance", strings.NewReader(`{"retention_days":30,"confirm":true}`))
	rr := httptest.NewRecorder()
	srv.handleMaintenance(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d body=%s", rr.Code, rr.Body.String())
	}
	var got struct {
		OK      bool   `json:"ok"`
		Mode    string `json:"mode"`
		Summary struct {
			DeletedEvents int64 `json:"deleted_events"`
		} `json:"summary"`
	}
	if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if !got.OK || got.Mode != "run" || got.Summary.DeletedEvents != 1 {
		t.Fatalf("unexpected run response: %#v", got)
	}
	events, err := database.ListSessionEvents(session.ID, types.SessionEventFilter{Limit: 10})
	if err != nil {
		t.Fatalf("ListSessionEvents failed: %v", err)
	}
	if len(events) != 0 {
		t.Fatalf("confirmed cleanup should delete old low-value event: %#v", events)
	}
}

func TestHandleSearchNoDB(t *testing.T) {
	srv := &webServer{app: &App{}}
	req := httptest.NewRequest(http.MethodGet, "/api/search?q=test", nil)
	rr := httptest.NewRecorder()

	srv.handleSearch(rr, req)

	if rr.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected service unavailable, got %d body=%s", rr.Code, rr.Body.String())
	}
}

func TestHandleReviewDiffNoConfig(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()
	srv := &webServer{app: &App{DB: database}}
	req := httptest.NewRequest(http.MethodGet, "/api/review/diff?session_id=s1&thread_id=t1&file=a.txt", nil)
	rr := httptest.NewRecorder()

	srv.handleReviewDiff(rr, req)

	if rr.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected service unavailable, got %d body=%s", rr.Code, rr.Body.String())
	}
	if !bytes.Contains(rr.Body.Bytes(), []byte("working directory not configured")) {
		t.Fatalf("expected missing working dir error, got %q", rr.Body.String())
	}
}

func TestHandleReviewApplyNoConfig(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()
	manager, err := worktree.NewManager(t.TempDir())
	if err != nil {
		t.Fatalf("new worktree manager: %v", err)
	}
	srv := &webServer{app: &App{DB: database, WorktreeManager: manager}}
	body := bytes.NewBufferString(`{"session_id":"s1","thread_id":"t1"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/review/apply", body)
	rr := httptest.NewRecorder()

	srv.handleReviewApply(rr, req)

	if rr.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected service unavailable, got %d body=%s", rr.Code, rr.Body.String())
	}
}

func TestHandleReviewDiffMissingFileReturnsError(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()
	session, err := database.CreateSession(nil, "review-diff-missing", "")
	if err != nil {
		t.Fatalf("create session: %v", err)
	}
	srv := &webServer{app: &App{DB: database, Config: &config.Config{WorkingDir: t.TempDir()}}}
	art := &agent.RunArtifact{ThreadID: "thread-1", Worktree: t.TempDir()}
	if _, err := database.AppendSessionEvent(&types.SessionEvent{
		SessionID: session.ID,
		ThreadID:  "thread-1",
		Type:      types.SessionEventRunArtifact,
		Data:      art,
	}); err != nil {
		t.Fatalf("append event: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/api/review/diff?session_id="+session.ID+"&thread_id=thread-1&file=missing.txt", nil)
	rr := httptest.NewRecorder()
	srv.handleReviewDiff(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected ok response, got %d body=%s", rr.Code, rr.Body.String())
	}
	if !strings.Contains(rr.Body.String(), "file not found in workspace or worktree") {
		t.Fatalf("expected missing file error, got %s", rr.Body.String())
	}
}

func TestHandleReviewApplyReturnsErrorWhenWorktreeRemovalFails(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()
	session, err := database.CreateSession(nil, "review-apply-remove", "")
	if err != nil {
		t.Fatalf("create session: %v", err)
	}

	repoRoot := t.TempDir()
	runGit := func(dir string, args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v failed: %v\n%s", args, err, string(out))
		}
	}
	runGit(repoRoot, "init")
	runGit(repoRoot, "config", "user.email", "test@example.com")
	runGit(repoRoot, "config", "user.name", "Test")
	if err := os.WriteFile(filepath.Join(repoRoot, "a.txt"), []byte("hello\n"), 0600); err != nil {
		t.Fatalf("write repo file: %v", err)
	}
	runGit(repoRoot, "add", "a.txt")
	runGit(repoRoot, "commit", "-m", "init")

	worktreePath := filepath.Join(t.TempDir(), "agent-worktree")
	runGit(repoRoot, "worktree", "add", "--detach", worktreePath, "HEAD")
	if err := os.WriteFile(filepath.Join(worktreePath, "a.txt"), []byte("hello world\n"), 0600); err != nil {
		t.Fatalf("write worktree file: %v", err)
	}

	art := &agent.RunArtifact{ThreadID: "thread-1", Worktree: worktreePath, DiffFiles: []string{"a.txt"}}
	if _, err := database.AppendSessionEvent(&types.SessionEvent{
		SessionID: session.ID,
		ThreadID:  "thread-1",
		Type:      types.SessionEventRunArtifact,
		Data:      art,
	}); err != nil {
		t.Fatalf("append event: %v", err)
	}

	srv := &webServer{app: &App{DB: database, Config: &config.Config{WorkingDir: repoRoot}, WorktreeManager: &worktree.Manager{}}}
	req := httptest.NewRequest(http.MethodPost, "/api/review/apply", bytes.NewBufferString(`{"session_id":"`+session.ID+`","thread_id":"thread-1"}`))
	rr := httptest.NewRecorder()

	srv.handleReviewApply(rr, req)

	if rr.Code != http.StatusOK && rr.Code != http.StatusServiceUnavailable {
		t.Fatalf("unexpected status: %d body=%s", rr.Code, rr.Body.String())
	}
	if !strings.Contains(rr.Body.String(), "remove worktree failed") {
		t.Fatalf("expected remove failure, got %s", rr.Body.String())
	}
}

func TestHandleReviewApplyRejectsEscapingFiles(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()
	session, err := database.CreateSession(nil, "review-apply-escape", "")
	if err != nil {
		t.Fatalf("create session: %v", err)
	}

	repoRoot := t.TempDir()
	runWebGitTestCommand(t, repoRoot, "init")
	runWebGitTestCommand(t, repoRoot, "config", "user.email", "test@example.invalid")
	runWebGitTestCommand(t, repoRoot, "config", "user.name", "Test User")
	if err := os.WriteFile(filepath.Join(repoRoot, "a.txt"), []byte("hello\n"), 0600); err != nil {
		t.Fatalf("write repo file: %v", err)
	}
	runWebGitTestCommand(t, repoRoot, "add", "a.txt")
	runWebGitTestCommand(t, repoRoot, "commit", "-m", "init")

	worktreePath := filepath.Join(t.TempDir(), "agent-worktree")
	runWebGitTestCommand(t, repoRoot, "worktree", "add", "--detach", worktreePath, "HEAD")
	if err := os.WriteFile(filepath.Join(worktreePath, "a.txt"), []byte("hello world\n"), 0600); err != nil {
		t.Fatalf("write worktree file: %v", err)
	}

	art := &agent.RunArtifact{ThreadID: "thread-1", Worktree: worktreePath, DiffFiles: []string{"../outside.txt"}}
	if _, err := database.AppendSessionEvent(&types.SessionEvent{
		SessionID: session.ID,
		ThreadID:  "thread-1",
		Type:      types.SessionEventRunArtifact,
		Data:      art,
	}); err != nil {
		t.Fatalf("append event: %v", err)
	}

	manager, err := worktree.NewManager(t.TempDir())
	if err != nil {
		t.Fatalf("new worktree manager: %v", err)
	}
	srv := &webServer{app: &App{DB: database, Config: &config.Config{WorkingDir: repoRoot}, WorktreeManager: manager}}
	req := httptest.NewRequest(http.MethodPost, "/api/review/apply", bytes.NewBufferString(`{"session_id":"`+session.ID+`","thread_id":"thread-1"}`))
	rr := httptest.NewRecorder()

	srv.handleReviewApply(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected bad request, got %d body=%s", rr.Code, rr.Body.String())
	}
	if !strings.Contains(rr.Body.String(), "invalid file path") {
		t.Fatalf("expected invalid path error, got %s", rr.Body.String())
	}
}

func TestHandleReviewDiffBlocksBinaryFiles(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()
	session, err := database.CreateSession(nil, "review-diff-binary", "")
	if err != nil {
		t.Fatalf("create session: %v", err)
	}

	repoRoot := t.TempDir()
	runWebGitTestCommand(t, repoRoot, "init")
	runWebGitTestCommand(t, repoRoot, "config", "user.email", "test@example.invalid")
	runWebGitTestCommand(t, repoRoot, "config", "user.name", "Test User")
	if err := os.WriteFile(filepath.Join(repoRoot, "asset.bin"), []byte{0, 1, 2, 3}, 0600); err != nil {
		t.Fatalf("write binary file: %v", err)
	}
	runWebGitTestCommand(t, repoRoot, "add", "asset.bin")
	runWebGitTestCommand(t, repoRoot, "commit", "-m", "base")

	worktreePath := filepath.Join(t.TempDir(), "agent-worktree")
	runWebGitTestCommand(t, repoRoot, "worktree", "add", "--detach", worktreePath, "HEAD")
	if err := os.WriteFile(filepath.Join(worktreePath, "asset.bin"), []byte{0, 1, 2, 9}, 0600); err != nil {
		t.Fatalf("write worktree binary file: %v", err)
	}
	appendReviewArtifactForTest(t, database, session.ID, "thread-1", worktreePath, []string{"asset.bin"})

	srv := &webServer{app: &App{DB: database, Config: &config.Config{WorkingDir: repoRoot}}}
	req := httptest.NewRequest(http.MethodGet, "/api/review/diff?session_id="+session.ID+"&thread_id=thread-1&file=asset.bin", nil)
	rr := httptest.NewRecorder()
	srv.handleReviewDiff(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d body=%s", rr.Code, rr.Body.String())
	}
	var got struct {
		OK            bool   `json:"ok"`
		Previewable   bool   `json:"previewable"`
		CanApply      bool   `json:"can_apply"`
		BlockedReason string `json:"blocked_reason"`
	}
	if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if !got.OK || got.Previewable || got.CanApply || !strings.Contains(got.BlockedReason, "二进制") {
		t.Fatalf("expected binary block response, got %#v", got)
	}
}

func TestHandleReviewDiffBlocksLargeFiles(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()
	session, err := database.CreateSession(nil, "review-diff-large", "")
	if err != nil {
		t.Fatalf("create session: %v", err)
	}

	repoRoot := t.TempDir()
	runWebGitTestCommand(t, repoRoot, "init")
	runWebGitTestCommand(t, repoRoot, "config", "user.email", "test@example.invalid")
	runWebGitTestCommand(t, repoRoot, "config", "user.name", "Test User")
	largeContent := bytes.Repeat([]byte("a"), webReviewFileSizeLimit+1)
	if err := os.WriteFile(filepath.Join(repoRoot, "large.txt"), largeContent, 0600); err != nil {
		t.Fatalf("write large file: %v", err)
	}
	runWebGitTestCommand(t, repoRoot, "add", "large.txt")
	runWebGitTestCommand(t, repoRoot, "commit", "-m", "base")

	worktreePath := filepath.Join(t.TempDir(), "agent-worktree")
	runWebGitTestCommand(t, repoRoot, "worktree", "add", "--detach", worktreePath, "HEAD")
	largeContent[len(largeContent)-1] = 'b'
	if err := os.WriteFile(filepath.Join(worktreePath, "large.txt"), largeContent, 0600); err != nil {
		t.Fatalf("write worktree large file: %v", err)
	}
	appendReviewArtifactForTest(t, database, session.ID, "thread-1", worktreePath, []string{"large.txt"})

	srv := &webServer{app: &App{DB: database, Config: &config.Config{WorkingDir: repoRoot}}}
	req := httptest.NewRequest(http.MethodGet, "/api/review/diff?session_id="+session.ID+"&thread_id=thread-1&file=large.txt", nil)
	rr := httptest.NewRecorder()
	srv.handleReviewDiff(rr, req)

	var got struct {
		OK            bool   `json:"ok"`
		Previewable   bool   `json:"previewable"`
		BlockedReason string `json:"blocked_reason"`
	}
	if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if !got.OK || got.Previewable || !strings.Contains(got.BlockedReason, "超过") {
		t.Fatalf("expected large file block response, got %#v", got)
	}
}

func TestHandleReviewApplyRejectsUnsafeFilesBeforeApplying(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()
	session, err := database.CreateSession(nil, "review-apply-unsafe", "")
	if err != nil {
		t.Fatalf("create session: %v", err)
	}

	repoRoot := t.TempDir()
	runWebGitTestCommand(t, repoRoot, "init")
	runWebGitTestCommand(t, repoRoot, "config", "user.email", "test@example.invalid")
	runWebGitTestCommand(t, repoRoot, "config", "user.name", "Test User")
	if err := os.WriteFile(filepath.Join(repoRoot, "a.txt"), []byte("hello\n"), 0600); err != nil {
		t.Fatalf("write text file: %v", err)
	}
	if err := os.WriteFile(filepath.Join(repoRoot, "asset.bin"), []byte{0, 1, 2, 3}, 0600); err != nil {
		t.Fatalf("write binary file: %v", err)
	}
	runWebGitTestCommand(t, repoRoot, "add", "a.txt", "asset.bin")
	runWebGitTestCommand(t, repoRoot, "commit", "-m", "base")

	worktreePath := filepath.Join(t.TempDir(), "agent-worktree")
	runWebGitTestCommand(t, repoRoot, "worktree", "add", "--detach", worktreePath, "HEAD")
	if err := os.WriteFile(filepath.Join(worktreePath, "a.txt"), []byte("hello world\n"), 0600); err != nil {
		t.Fatalf("write worktree text file: %v", err)
	}
	if err := os.WriteFile(filepath.Join(worktreePath, "asset.bin"), []byte{0, 1, 2, 9}, 0600); err != nil {
		t.Fatalf("write worktree binary file: %v", err)
	}
	appendReviewArtifactForTest(t, database, session.ID, "thread-1", worktreePath, []string{"a.txt", "asset.bin"})

	manager, err := worktree.NewManager(repoRoot)
	if err != nil {
		t.Fatalf("new worktree manager: %v", err)
	}
	srv := &webServer{app: &App{DB: database, Config: &config.Config{WorkingDir: repoRoot}, WorktreeManager: manager}}
	req := httptest.NewRequest(http.MethodPost, "/api/review/apply", bytes.NewBufferString(`{"session_id":"`+session.ID+`","thread_id":"thread-1"}`))
	rr := httptest.NewRecorder()
	srv.handleReviewApply(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d body=%s", rr.Code, rr.Body.String())
	}
	var got struct {
		OK           bool                   `json:"ok"`
		Error        string                 `json:"error"`
		SkippedFiles []webReviewSkippedFile `json:"skipped_files"`
	}
	if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if got.OK || len(got.SkippedFiles) != 1 || got.SkippedFiles[0].Path != "asset.bin" {
		t.Fatalf("expected unsafe file rejection, got %#v", got)
	}
	rootText, err := os.ReadFile(filepath.Join(repoRoot, "a.txt"))
	if err != nil {
		t.Fatalf("read root text: %v", err)
	}
	if string(rootText) != "hello\n" {
		t.Fatalf("safe file should not be applied when unsafe files are present, got %q", string(rootText))
	}
	if _, err := os.Stat(worktreePath); err != nil {
		t.Fatalf("worktree should remain for manual handling: %v", err)
	}
}

func appendReviewArtifactForTest(t *testing.T, database *db.DB, sessionID, threadID, worktreePath string, diffFiles []string) {
	t.Helper()
	art := &agent.RunArtifact{ThreadID: threadID, Worktree: worktreePath, DiffFiles: diffFiles, DiffCount: len(diffFiles)}
	if _, err := database.AppendSessionEvent(&types.SessionEvent{
		SessionID: sessionID,
		ThreadID:  threadID,
		Type:      types.SessionEventRunArtifact,
		Data:      art,
	}); err != nil {
		t.Fatalf("append event: %v", err)
	}
}

func TestHandleGitOperationsNoConfig(t *testing.T) {
	for _, tc := range []struct {
		name    string
		path    string
		body    string
		handler func(http.ResponseWriter, *http.Request)
	}{
		{name: "branch", path: "/api/git/branch", body: `{"name":"feature"}`, handler: (&webServer{app: &App{}}).handleGitBranch},
		{name: "commit", path: "/api/git/commit", body: `{"message":"msg"}`, handler: (&webServer{app: &App{}}).handleGitCommit},
		{name: "pr", path: "/api/git/pr", body: `{"title":"Title"}`, handler: (&webServer{app: &App{}}).handleGitPR},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, tc.path, bytes.NewBufferString(tc.body))
			rr := httptest.NewRecorder()

			tc.handler(rr, req)

			if rr.Code != http.StatusServiceUnavailable {
				t.Fatalf("expected service unavailable, got %d body=%s", rr.Code, rr.Body.String())
			}
		})
	}
}

func TestHandleGitHubStatusNoConfig(t *testing.T) {
	srv := &webServer{app: &App{}}
	req := httptest.NewRequest(http.MethodGet, "/api/github/status", nil)
	rr := httptest.NewRecorder()

	srv.handleGitHubStatus(rr, req)

	if rr.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected service unavailable, got %d body=%s", rr.Code, rr.Body.String())
	}
}

func TestHandleGitHubStatusReportsGitHubRemote(t *testing.T) {
	repoRoot := initGitHubRepoForPRTest(t)
	srv := &webServer{app: &App{Config: &config.Config{WorkingDir: repoRoot}}}
	req := httptest.NewRequest(http.MethodGet, "/api/github/status", nil)
	rr := httptest.NewRecorder()

	srv.handleGitHubStatus(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected ok, got %d body=%s", rr.Code, rr.Body.String())
	}
	var got struct {
		OK     bool `json:"ok"`
		GitHub struct {
			State     string `json:"state"`
			OwnerRepo string `json:"owner_repo"`
			RemoteURL string `json:"remote_url"`
		} `json:"github"`
	}
	if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if !got.OK || got.GitHub.OwnerRepo != "owner/repo" {
		t.Fatalf("unexpected GitHub status response: %#v", got)
	}
	if got.GitHub.State == "" {
		t.Fatalf("expected non-empty status state: %#v", got)
	}
	if got.GitHub.RemoteURL != "https://github.com/owner/repo.git" {
		t.Fatalf("expected sanitized GitHub remote URL, got %#v", got)
	}
}

func TestHandleGitHubChecksNoConfig(t *testing.T) {
	srv := &webServer{app: &App{}}
	req := httptest.NewRequest(http.MethodGet, "/api/github/checks", nil)
	rr := httptest.NewRecorder()

	srv.handleGitHubChecks(rr, req)

	if rr.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected service unavailable, got %d body=%s", rr.Code, rr.Body.String())
	}
}

func TestHandleGitHubChecksReportsUnavailableState(t *testing.T) {
	srv := &webServer{app: &App{Config: &config.Config{WorkingDir: t.TempDir()}}}
	req := httptest.NewRequest(http.MethodGet, "/api/github/checks", nil)
	rr := httptest.NewRecorder()

	srv.handleGitHubChecks(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected ok, got %d body=%s", rr.Code, rr.Body.String())
	}
	var got struct {
		OK bool `json:"ok"`
		CI struct {
			State  string `json:"state"`
			Status struct {
				State string `json:"state"`
			} `json:"status"`
		} `json:"ci"`
	}
	if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if !got.OK || got.CI.State != "unavailable" || got.CI.Status.State != "not_git" {
		t.Fatalf("unexpected checks response: %#v", got)
	}
}

func TestHandleGitHubCommentsNoConfig(t *testing.T) {
	srv := &webServer{app: &App{}}
	req := httptest.NewRequest(http.MethodGet, "/api/github/comments", nil)
	rr := httptest.NewRecorder()

	srv.handleGitHubComments(rr, req)

	if rr.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected service unavailable, got %d body=%s", rr.Code, rr.Body.String())
	}
}

func TestHandleGitHubCommentsReportsUnavailableState(t *testing.T) {
	srv := &webServer{app: &App{Config: &config.Config{WorkingDir: t.TempDir()}}}
	req := httptest.NewRequest(http.MethodGet, "/api/github/comments", nil)
	rr := httptest.NewRecorder()

	srv.handleGitHubComments(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected ok, got %d body=%s", rr.Code, rr.Body.String())
	}
	var got struct {
		OK             bool `json:"ok"`
		ReviewComments struct {
			State  string `json:"state"`
			Total  int    `json:"total"`
			Status struct {
				State string `json:"state"`
			} `json:"status"`
		} `json:"review_comments"`
	}
	if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if !got.OK || got.ReviewComments.State != "unavailable" || got.ReviewComments.Total != 0 || got.ReviewComments.Status.State != "not_git" {
		t.Fatalf("unexpected comments response: %#v", got)
	}
}

func TestHandleGitHubPRWriteNoConfig(t *testing.T) {
	srv := &webServer{app: &App{}}
	for _, tc := range []struct {
		name    string
		path    string
		body    string
		handler func(http.ResponseWriter, *http.Request)
	}{
		{
			name:    "update",
			path:    "/api/github/pr/update",
			body:    `{"title":"Updated title","body":"Updated body","dry_run":true}`,
			handler: srv.handleGitHubPRUpdate,
		},
		{
			name:    "comment",
			path:    "/api/github/pr/comment",
			body:    `{"body":"Looks good","dry_run":true}`,
			handler: srv.handleGitHubPRComment,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, tc.path, bytes.NewBufferString(tc.body))
			rr := httptest.NewRecorder()

			tc.handler(rr, req)

			if rr.Code != http.StatusServiceUnavailable {
				t.Fatalf("expected service unavailable, got %d body=%s", rr.Code, rr.Body.String())
			}
		})
	}
}

func TestHandleGitPRDryRunDoesNotCommitOrPush(t *testing.T) {
	repoRoot := initGitHubRepoForPRTest(t)
	runAppGit(t, repoRoot, "checkout", "-b", "feature/test")
	if err := os.WriteFile(filepath.Join(repoRoot, "a.txt"), []byte("changed\n"), 0600); err != nil {
		t.Fatalf("write changed file: %v", err)
	}
	beforeCommit := gitOutputForAppTest(t, repoRoot, "rev-parse", "HEAD")
	srv := &webServer{app: &App{Config: &config.Config{WorkingDir: repoRoot}}}
	req := httptest.NewRequest(http.MethodPost, "/api/git/pr", bytes.NewBufferString(`{
		"title":"Add thing",
		"body":"Body text",
		"dry_run":true,
		"commit":true,
		"push":true,
		"draft":true
	}`))
	rr := httptest.NewRecorder()

	srv.handleGitPR(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected ok, got %d body=%s", rr.Code, rr.Body.String())
	}
	var got struct {
		OK        bool   `json:"ok"`
		DryRun    bool   `json:"dry_run"`
		URL       string `json:"url"`
		Automated bool   `json:"automated"`
		Preflight struct {
			Base      string `json:"base"`
			Head      string `json:"head"`
			Draft     bool   `json:"draft"`
			Automated bool   `json:"automated"`
			Status    struct {
				OwnerRepo string `json:"owner_repo"`
			} `json:"status"`
		} `json:"preflight"`
	}
	if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if !got.OK || !got.DryRun || got.Automated {
		t.Fatalf("unexpected dry-run response: %#v", got)
	}
	if got.Preflight.Base != "main" || got.Preflight.Head != "feature/test" || !got.Preflight.Draft || got.Preflight.Automated {
		t.Fatalf("unexpected preflight metadata: %#v", got.Preflight)
	}
	if got.Preflight.Status.OwnerRepo != "owner/repo" {
		t.Fatalf("unexpected preflight status: %#v", got.Preflight.Status)
	}
	if !strings.Contains(got.URL, "https://github.com/owner/repo/compare/main...feature/test") {
		t.Fatalf("unexpected manual PR URL: %s", got.URL)
	}
	afterCommit := gitOutputForAppTest(t, repoRoot, "rev-parse", "HEAD")
	if afterCommit != beforeCommit {
		t.Fatalf("dry-run should not commit, before=%s after=%s", beforeCommit, afterCommit)
	}
	status := gitOutputForAppTest(t, repoRoot, "status", "--porcelain")
	if !strings.Contains(status, "M a.txt") {
		t.Fatalf("dry-run should leave worktree change unstaged/uncommitted, status=%q", status)
	}
}

func initGitHubRepoForPRTest(t *testing.T) string {
	t.Helper()
	repoRoot := t.TempDir()
	runAppGit(t, repoRoot, "init")
	runAppGit(t, repoRoot, "config", "user.email", "test@example.com")
	runAppGit(t, repoRoot, "config", "user.name", "Test")
	if err := os.WriteFile(filepath.Join(repoRoot, "a.txt"), []byte("hello\n"), 0600); err != nil {
		t.Fatalf("write repo file: %v", err)
	}
	runAppGit(t, repoRoot, "add", "a.txt")
	runAppGit(t, repoRoot, "commit", "-m", "init")
	runAppGit(t, repoRoot, "branch", "-M", "main")
	runAppGit(t, repoRoot, "remote", "add", "origin", "https://github.com/owner/repo.git")
	return repoRoot
}

func runAppGit(t *testing.T, dir string, args ...string) {
	t.Helper()
	_ = gitOutputForAppTest(t, dir, args...)
}

func gitOutputForAppTest(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %s failed: %v\n%s", strings.Join(args, " "), err, string(out))
	}
	return strings.TrimSpace(string(out))
}

func TestHandleAutomationNoStore(t *testing.T) {
	srv := &webServer{app: &App{}}
	for _, tc := range []struct {
		name    string
		method  string
		path    string
		body    string
		handler func(http.ResponseWriter, *http.Request)
	}{
		{name: "list", method: http.MethodGet, path: "/api/automations", handler: srv.handleAutomations},
		{name: "upsert", method: http.MethodPost, path: "/api/automation", body: `{}`, handler: srv.handleAutomation},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
			rr := httptest.NewRecorder()

			tc.handler(rr, req)

			if rr.Code != http.StatusServiceUnavailable {
				t.Fatalf("expected service unavailable, got %d body=%s", rr.Code, rr.Body.String())
			}
		})
	}
}
