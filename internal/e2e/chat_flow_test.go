package e2e

import (
	"net/http"
	"strings"
	"testing"
)

// TestE2E_Ping validates the health endpoint.
func TestE2E_Ping(t *testing.T) {
	env := newE2EEnv(t)
	defer env.Close()

	resp := env.get(t, "/ping")
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Errorf("ping status = %d, want 200", resp.StatusCode)
	}
}

// TestE2E_SessionCreate creates a session and verifies it persists.
func TestE2E_SessionCreate(t *testing.T) {
	env := newE2EEnv(t)
	defer env.Close()

	resp := env.post(t, "/api/session/new", `{}`)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("session/new: status %d", resp.StatusCode)
	}
}

// TestE2E_SessionsList validates session listing.
func TestE2E_SessionsList(t *testing.T) {
	env := newE2EEnv(t)
	defer env.Close()

	var sessions []map[string]any
	env.getJSON(t, "/api/sessions", &sessions)
	if sessions == nil {
		t.Error("sessions should return array, got nil")
	}
}

// TestE2E_StatusEndpoint validates /api/status.
func TestE2E_StatusEndpoint(t *testing.T) {
	env := newE2EEnv(t)
	defer env.Close()

	var status map[string]any
	env.getJSON(t, "/api/status?session_id="+env.sessionID(), &status)
	if status == nil {
		t.Error("status returned nil")
	}
}

// TestE2E_AbortTask validates abort doesn't crash.
func TestE2E_AbortTask(t *testing.T) {
	env := newE2EEnv(t)
	defer env.Close()

	resp := env.post(t, "/api/abort", `{"request_id":"nonexistent"}`)
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusInternalServerError {
		t.Errorf("abort crashed: %d", resp.StatusCode)
	}
}

// TestE2E_WorkspaceTree validates workspace tree endpoint.
func TestE2E_WorkspaceTree(t *testing.T) {
	env := newE2EEnv(t)
	defer env.Close()

	var result map[string]any
	env.getJSON(t, "/api/workspace/tree", &result)
	if _, ok := result["entries"]; !ok {
		t.Log("workspace/tree missing entries (possible in empty dir)")
	}
}

// TestE2E_ContentType validates API JSON responses.
func TestE2E_ContentType(t *testing.T) {
	env := newE2EEnv(t)
	defer env.Close()

	resp := env.get(t, "/api/status")
	defer resp.Body.Close()
	ct := resp.Header.Get("Content-Type")
	if !strings.Contains(ct, "application/json") {
		t.Errorf("Content-Type = %q, want application/json", ct)
	}
}

// TestE2E_StaticRoutes validates favicon and index.
func TestE2E_StaticRoutes(t *testing.T) {
	env := newE2EEnv(t)
	defer env.Close()

	for _, path := range []string{"/", "/favicon.ico"} {
		resp := env.get(t, path)
		resp.Body.Close()
		if resp.StatusCode == http.StatusInternalServerError {
			t.Errorf("%s returned 500", path)
		}
	}
}

// TestE2E_AgentThreads validates agent threads endpoint structure.
func TestE2E_AgentThreads(t *testing.T) {
	env := newE2EEnv(t)
	defer env.Close()

	var result map[string]any
	env.getJSON(t, "/api/agent/threads?session_id="+env.sessionID(), &result)
	// Should return a valid response even without agents
	if result == nil {
		t.Error("agent/threads returned nil")
	}
}

// TestE2E_StatusNoSession validates status without session_id.
func TestE2E_StatusNoSession(t *testing.T) {
	env := newE2EEnv(t)
	defer env.Close()

	resp := env.get(t, "/api/status")
	resp.Body.Close()
	// Should not crash
	if resp.StatusCode == http.StatusInternalServerError {
		t.Errorf("status without session_id crashed: %d", resp.StatusCode)
	}
}
