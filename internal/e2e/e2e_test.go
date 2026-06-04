package e2e

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/alaric-ai/alaric/internal/app"
	"github.com/alaric-ai/alaric/internal/config"
	"github.com/alaric-ai/alaric/internal/db"
	"github.com/alaric-ai/alaric/internal/types"
)

// e2eEnv holds a running test server + database.
type e2eEnv struct {
	Server  *httptest.Server
	DB      *db.DB
	Session *types.Session
	Cfg     *config.Config
}

// newE2EEnv creates an E2E environment. Caller must call env.Close().
func newE2EEnv(t *testing.T) *e2eEnv {
	t.Helper()
	dir, err := os.MkdirTemp("", "alaric-e2e-*")
	if err != nil {
		t.Fatalf("MkdirTemp: %v", err)
	}
	database, err := db.Connect(dir)
	if err != nil {
		os.RemoveAll(dir)
		t.Fatalf("db.Connect: %v", err)
	}

	cfg := &config.Config{
		WorkingDir:     dir,
		DataDir:        dir,
		MaxTurns:       10,
		PermissionMode: types.ModeBypass,
		AutoCompact:    false,
	}

	application, _ := app.New(cfg)
	if application == nil {
		application = &app.App{}
	}
	application.DB = database

	handler := app.NewTestHandler(t.Context(), application, cfg)
	server := httptest.NewUnstartedServer(handler)
	server.EnableHTTP2 = true

	session, err := database.CreateSession(nil, "e2e-test", "")
	if err != nil {
		database.Close()
		t.Fatalf("CreateSession: %v", err)
	}

	// Start server AFTER session creation to avoid nil DB
	server.Start()

	return &e2eEnv{Server: server, DB: database, Session: session, Cfg: cfg}
}

// Close shuts down the server and closes the database.
func (e *e2eEnv) Close() {
	e.Server.CloseClientConnections()
	e.Server.Close()
	time.Sleep(100 * time.Millisecond)
	e.DB.Close()
	os.RemoveAll(e.Cfg.WorkingDir)
}

func (e *e2eEnv) sessionID() string {
	if e.Session != nil {
		return e.Session.ID
	}
	return "e2e-session"
}

func (e *e2eEnv) post(t *testing.T, path string, body string) *http.Response {
	t.Helper()
	req, _ := http.NewRequest("POST", e.Server.URL+path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("POST %s: %v", path, err)
	}
	return resp
}

func (e *e2eEnv) get(t *testing.T, path string) *http.Response {
	t.Helper()
	resp, err := http.Get(e.Server.URL + path)
	if err != nil {
		t.Fatalf("GET %s: %v", path, err)
	}
	return resp
}

func (e *e2eEnv) getJSON(t *testing.T, path string, v any) {
	t.Helper()
	resp := e.get(t, path)
	defer resp.Body.Close()
	if err := json.NewDecoder(resp.Body).Decode(v); err != nil {
		t.Fatalf("decode GET %s response: %v", path, err)
	}
}
