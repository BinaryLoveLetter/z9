package acp

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
)

func TestSessionNewCreatesAdapterLocalSession(t *testing.T) {
	srv := NewServer("test")
	cwd := t.TempDir()
	resp, ok := srv.HandleLine(sessionNewRequestLine(t, "session-1", map[string]any{
		"cwd":        cwd,
		"mcpServers": []any{},
	}))
	if !ok {
		t.Fatal("expected session/new response")
	}
	if resp.Error != nil {
		t.Fatalf("unexpected error: %#v", resp.Error)
	}

	got := decodeNewSessionResult(t, resp.Result)
	if !strings.HasPrefix(got.SessionID, "alaric-acp-session-") {
		t.Fatalf("sessionId = %q, want alaric-acp-session prefix", got.SessionID)
	}
	local := got.Meta["alaric.local"]
	if local.Mode != "adapter_local_session" || !local.CWDBound {
		t.Fatalf("unexpected local session meta: %#v", local)
	}
	if local.MCPServersConnected || local.MCPServersIgnored || local.ExecutesPrompt || local.ExecutesTools || local.WritesFiles {
		t.Fatalf("session/new must stay non-executing: %#v", local)
	}
	if srv.sessionCount() != 1 {
		t.Fatalf("session count = %d, want 1", srv.sessionCount())
	}

	srv.mu.Lock()
	session, exists := srv.sessions[got.SessionID]
	srv.mu.Unlock()
	if !exists {
		t.Fatalf("session %q was not recorded", got.SessionID)
	}
	if session.CWD != filepath.Clean(cwd) {
		t.Fatalf("session CWD = %q, want %q", session.CWD, filepath.Clean(cwd))
	}
	if session.MCPServerCount != 0 || session.CreatedAt.IsZero() {
		t.Fatalf("unexpected session record: %#v", session)
	}
}

func TestSessionNewRejectsRelativeCWD(t *testing.T) {
	srv := NewServer("test")
	resp, ok := srv.HandleLine(sessionNewRequestLine(t, "session-relative", map[string]any{
		"cwd":        "relative/path",
		"mcpServers": []any{},
	}))
	if !ok {
		t.Fatal("expected session/new response")
	}
	if resp.Error == nil || resp.Error.Code != ErrorInvalidParams {
		t.Fatalf("error = %#v, want invalid params", resp.Error)
	}
	if srv.sessionCount() != 0 {
		t.Fatalf("session count = %d, want 0", srv.sessionCount())
	}
}

func TestSessionNewRejectsNonEmptyMCPServers(t *testing.T) {
	srv := NewServer("test")
	resp, ok := srv.HandleLine(sessionNewRequestLine(t, "session-mcp", map[string]any{
		"cwd": t.TempDir(),
		"mcpServers": []any{
			map[string]any{"name": "unsafe", "command": "node"},
		},
	}))
	if !ok {
		t.Fatal("expected session/new response")
	}
	if resp.Error == nil || resp.Error.Code != ErrorInvalidParams {
		t.Fatalf("error = %#v, want invalid params", resp.Error)
	}
	if srv.sessionCount() != 0 {
		t.Fatalf("session count = %d, want 0", srv.sessionCount())
	}
}

func TestSessionNewRejectsAdditionalDirectories(t *testing.T) {
	srv := NewServer("test")
	resp, ok := srv.HandleLine(sessionNewRequestLine(t, "session-additional", map[string]any{
		"cwd":                   t.TempDir(),
		"mcpServers":            []any{},
		"additionalDirectories": []string{t.TempDir()},
	}))
	if !ok {
		t.Fatal("expected session/new response")
	}
	if resp.Error == nil || resp.Error.Code != ErrorInvalidParams {
		t.Fatalf("error = %#v, want invalid params", resp.Error)
	}
	if srv.sessionCount() != 0 {
		t.Fatalf("session count = %d, want 0", srv.sessionCount())
	}
}

func TestSessionListReturnsAdapterLocalSessionMetadata(t *testing.T) {
	srv := NewServer("test")
	cwdA := t.TempDir()
	cwdB := t.TempDir()
	sessionA := createSessionForCWD(t, srv, cwdA)
	sessionB := createSessionForCWD(t, srv, cwdB)
	_, ok := srv.HandleLine(sessionCancelNotificationLine(t, sessionA))
	if ok {
		t.Fatal("session/cancel notification should not produce a response")
	}

	resp, ok := srv.HandleLine([]byte(`{"jsonrpc":"2.0","id":"list-1","method":"session/list","params":{}}`))
	if !ok {
		t.Fatal("expected session/list response")
	}
	if resp.Error != nil {
		t.Fatalf("unexpected session/list error: %#v", resp.Error)
	}
	got := decodeListSessionsResult(t, resp.Result)
	if len(got.Sessions) != 2 {
		t.Fatalf("sessions = %#v, want two", got.Sessions)
	}
	if got.NextCursor != "" {
		t.Fatalf("nextCursor = %q, want empty for two sessions", got.NextCursor)
	}
	local := got.Meta["alaric.local"]
	if local.Mode != "adapter_local_session_list" || !local.AdapterLocalOnly || local.PageSize != maxSessionListPageSize {
		t.Fatalf("unexpected session/list meta: %#v", local)
	}
	if local.StoresMessageBody || local.StoresPromptContent || local.StoresEventData || local.StoresAuditInput ||
		local.StoresDiffContent || local.StoresFileContent || local.StoresStdoutStderr ||
		local.ExecutesPrompt || local.ExecutesTools || local.WritesFiles {
		t.Fatalf("session/list must stay read-only and non-storing: %#v", local)
	}

	byID := map[string]SessionInfo{}
	for _, info := range got.Sessions {
		byID[info.SessionID] = info
		if info.UpdatedAt == "" {
			t.Fatalf("session %s missing updatedAt", info.SessionID)
		}
		if len(info.AdditionalDirectories) != 0 {
			t.Fatalf("session/list must not report additional directories: %#v", info)
		}
		if info.Title != nil {
			t.Fatalf("session/list must not synthesize titles from prompt content: %#v", info)
		}
		meta := info.Meta["alaric.local"]
		if meta.Mode != "adapter_local_session_info" || !meta.AdapterLocal || !meta.CWDBound {
			t.Fatalf("unexpected session info meta: %#v", meta)
		}
		if meta.StoresMessageBody || meta.StoresPromptContent || meta.StoresEventData || meta.StoresAuditInput ||
			meta.StoresDiffContent || meta.StoresFileContent || meta.StoresStdoutStderr ||
			meta.ExecutesPrompt || meta.ExecutesTools || meta.WritesFiles {
			t.Fatalf("session info must stay read-only and non-storing: %#v", meta)
		}
	}
	if byID[sessionA].CWD != filepath.Clean(cwdA) || !byID[sessionA].Meta["alaric.local"].Cancelled {
		t.Fatalf("sessionA info = %#v, want cleaned cwd and cancelled=true", byID[sessionA])
	}
	if byID[sessionB].CWD != filepath.Clean(cwdB) || byID[sessionB].Meta["alaric.local"].Cancelled {
		t.Fatalf("sessionB info = %#v, want cleaned cwd and cancelled=false", byID[sessionB])
	}
}

func TestSessionListFiltersByCWDAndRejectsRelativeCWD(t *testing.T) {
	srv := NewServer("test")
	cwdA := t.TempDir()
	cwdB := t.TempDir()
	sessionA := createSessionForCWD(t, srv, cwdA)
	_ = createSessionForCWD(t, srv, cwdB)

	resp, ok := srv.HandleLine(sessionListRequestLine(t, "list-filter", map[string]any{
		"cwd": cwdA,
	}))
	if !ok {
		t.Fatal("expected session/list response")
	}
	if resp.Error != nil {
		t.Fatalf("unexpected session/list error: %#v", resp.Error)
	}
	got := decodeListSessionsResult(t, resp.Result)
	if len(got.Sessions) != 1 || got.Sessions[0].SessionID != sessionA {
		t.Fatalf("filtered sessions = %#v, want only %q", got.Sessions, sessionA)
	}

	resp, ok = srv.HandleLine(sessionListRequestLine(t, "list-relative", map[string]any{
		"cwd": "relative/path",
	}))
	if !ok {
		t.Fatal("expected invalid cwd response")
	}
	if resp.Error == nil || resp.Error.Code != ErrorInvalidParams {
		t.Fatalf("error = %#v, want invalid params", resp.Error)
	}
	if srv.sessionCount() != 2 {
		t.Fatalf("session count = %d, want 2", srv.sessionCount())
	}
}

func TestSessionListPaginatesWithOpaqueCursor(t *testing.T) {
	srv := NewServer("test")
	cwd := t.TempDir()
	for i := 0; i < maxSessionListPageSize+1; i++ {
		createSessionForCWD(t, srv, cwd)
	}

	resp, ok := srv.HandleLine(sessionListRequestLine(t, "list-page-1", map[string]any{
		"cwd": cwd,
	}))
	if !ok {
		t.Fatal("expected first page response")
	}
	if resp.Error != nil {
		t.Fatalf("unexpected first page error: %#v", resp.Error)
	}
	firstPage := decodeListSessionsResult(t, resp.Result)
	if len(firstPage.Sessions) != maxSessionListPageSize || firstPage.NextCursor == "" {
		t.Fatalf("first page = %#v next=%q, want full page and cursor", firstPage.Sessions, firstPage.NextCursor)
	}

	resp, ok = srv.HandleLine(sessionListRequestLine(t, "list-page-2", map[string]any{
		"cwd":    cwd,
		"cursor": firstPage.NextCursor,
	}))
	if !ok {
		t.Fatal("expected second page response")
	}
	if resp.Error != nil {
		t.Fatalf("unexpected second page error: %#v", resp.Error)
	}
	secondPage := decodeListSessionsResult(t, resp.Result)
	if len(secondPage.Sessions) != 1 || secondPage.NextCursor != "" {
		t.Fatalf("second page = %#v next=%q, want final single session", secondPage.Sessions, secondPage.NextCursor)
	}
}

func TestSessionListRejectsInvalidCursor(t *testing.T) {
	srv := NewServer("test")
	createSessionForTest(t, srv)

	resp, ok := srv.HandleLine(sessionListRequestLine(t, "list-bad-cursor", map[string]any{
		"cursor": "not-a-valid-cursor",
	}))
	if !ok {
		t.Fatal("expected invalid cursor response")
	}
	if resp.Error == nil || resp.Error.Code != ErrorInvalidParams {
		t.Fatalf("error = %#v, want invalid params", resp.Error)
	}
}

func TestSessionListNotificationDoesNotRespondOrCreateSession(t *testing.T) {
	srv := NewServer("test")
	_, ok := srv.HandleLine([]byte(`{"jsonrpc":"2.0","method":"session/list","params":{}}`))
	if ok {
		t.Fatal("session/list notification should not produce a response")
	}
	if srv.sessionCount() != 0 {
		t.Fatalf("session count = %d, want 0", srv.sessionCount())
	}
}

func TestSessionCancelMarksActivePromptRunAndFlushesPendingResponse(t *testing.T) {
	srv := NewServer("test")
	sessionID := createSessionForTest(t, srv)
	run, err := srv.beginPromptRun(sessionID, json.RawMessage(`"prompt-1"`))
	if err != nil {
		t.Fatalf("beginPromptRun: %v", err)
	}
	if srv.activeRunCount() != 1 {
		t.Fatalf("activeRunCount = %d, want 1", srv.activeRunCount())
	}

	_, ok := srv.HandleLine(sessionCancelNotificationLine(t, sessionID))
	if ok {
		t.Fatal("session/cancel notification should not produce a response")
	}
	result, updates, err := srv.finishPromptRun(sessionID, run.ID, StopReasonRefusal, "prompt_run_registry_non_executing_skeleton")
	if err != nil {
		t.Fatalf("finishPromptRun: %v", err)
	}
	if result.StopReason != StopReasonCancelled {
		t.Fatalf("stopReason = %q, want cancelled", result.StopReason)
	}
	local := result.Meta["alaric.local"]
	if local.Mode != "prompt_cancelled_pending_response" ||
		!local.RunCancelled ||
		!local.PendingResponseFlushed ||
		local.PendingUpdatesFlushed != 2 ||
		!local.CancelLookupEnabled ||
		local.CancelLifecycleMode != "non_executing_cancel_lifecycle_bridge" ||
		!local.CancelLifecycleReady ||
		!local.CancelRequestRecorded ||
		!local.ActiveRunCancellationRecorded ||
		!local.PendingUpdateFlushReady ||
		!local.CancelledStopReasonBridge ||
		!local.CancelPendingPermissionRequests ||
		local.CancelLifecycleBlockedReasonCount != 0 ||
		local.CancelLifecycleSummaryCount != 1 ||
		local.InvokesAbortEndpoint ||
		local.SendsProcessSignal ||
		local.ExecutesRunCancellation ||
		local.StoresCancelRequestPayload {
		t.Fatalf("unexpected cancelled run meta: %#v", local)
	}
	if len(updates) != 2 {
		t.Fatalf("updates = %#v, want registry and cancel updates", updates)
	}
	if updates[1].Params.Meta["alaric.local"].Mode != "prompt_cancel_pending_update" ||
		updates[1].Params.Update.Entries[0].Status != PlanEntryStatusCompleted ||
		!updates[1].Params.Meta["alaric.local"].CancelRequestRecorded ||
		!updates[1].Params.Meta["alaric.local"].ActiveRunCancellationRecorded ||
		updates[1].Params.Meta["alaric.local"].InvokesAbortEndpoint ||
		updates[1].Params.Meta["alaric.local"].SendsProcessSignal ||
		updates[1].Params.Meta["alaric.local"].ExecutesRunCancellation {
		t.Fatalf("cancel update was not queued safely: %#v", updates[1])
	}
	if srv.activeRunCount() != 0 {
		t.Fatalf("activeRunCount = %d, want 0 after finish", srv.activeRunCount())
	}
}

func TestSessionCancelNotificationMarksAdapterLocalSessionCancelled(t *testing.T) {
	srv := NewServer("test")
	sessionID := createSessionForTest(t, srv)
	_, ok := srv.HandleLine(sessionCancelNotificationLine(t, sessionID))
	if ok {
		t.Fatal("session/cancel notification should not produce a response")
	}

	session, exists := srv.sessionRecord(sessionID)
	if !exists {
		t.Fatalf("session %q was not recorded", sessionID)
	}
	if !session.Cancelled || session.CancelledAt.IsZero() {
		t.Fatalf("session was not marked cancelled: %#v", session)
	}
	if session.MCPServerCount != 0 {
		t.Fatalf("session/cancel must not connect MCP servers: %#v", session)
	}
}

func TestSessionCancelNotificationIsIdempotent(t *testing.T) {
	srv := NewServer("test")
	sessionID := createSessionForTest(t, srv)
	_, ok := srv.HandleLine(sessionCancelNotificationLine(t, sessionID))
	if ok {
		t.Fatal("first session/cancel notification should not produce a response")
	}
	first, exists := srv.sessionRecord(sessionID)
	if !exists || first.CancelledAt.IsZero() {
		t.Fatalf("session was not cancelled: %#v exists=%v", first, exists)
	}

	_, ok = srv.HandleLine(sessionCancelNotificationLine(t, sessionID))
	if ok {
		t.Fatal("second session/cancel notification should not produce a response")
	}
	second, exists := srv.sessionRecord(sessionID)
	if !exists {
		t.Fatalf("session %q missing after repeat cancel", sessionID)
	}
	if !second.Cancelled || !second.CancelledAt.Equal(first.CancelledAt) {
		t.Fatalf("repeat cancel should preserve first cancellation time: first=%#v second=%#v", first, second)
	}
}

func TestSessionCancelRequestReturnsInvalidRequest(t *testing.T) {
	srv := NewServer("test")
	sessionID := createSessionForTest(t, srv)
	resp, ok := srv.HandleLine(sessionCancelRequestLine(t, "cancel-1", sessionID))
	if !ok {
		t.Fatal("expected response")
	}
	if resp.Error == nil || resp.Error.Code != ErrorInvalidRequest {
		t.Fatalf("error = %#v, want invalid request", resp.Error)
	}
	session, exists := srv.sessionRecord(sessionID)
	if !exists {
		t.Fatalf("session %q missing", sessionID)
	}
	if session.Cancelled {
		t.Fatalf("request-form session/cancel must not mutate session: %#v", session)
	}
}

func TestSessionCancelUnknownOrMalformedNotificationDoesNotRespondOrCreateSession(t *testing.T) {
	srv := NewServer("test")
	_, ok := srv.HandleLine(sessionCancelNotificationLine(t, "missing-session"))
	if ok {
		t.Fatal("unknown session/cancel notification should not produce a response")
	}
	_, ok = srv.HandleLine([]byte(`{"jsonrpc":"2.0","method":"session/cancel","params":{}}`))
	if ok {
		t.Fatal("malformed session/cancel notification should not produce a response")
	}
	if srv.sessionCount() != 0 {
		t.Fatalf("session count = %d, want 0", srv.sessionCount())
	}
}

func TestSessionUpdateRequestReturnsMethodNotFound(t *testing.T) {
	srv := NewServer("test")
	resp, ok := srv.HandleLine([]byte(`{"jsonrpc":"2.0","id":"update-1","method":"session/update","params":{"sessionId":"local","update":{"sessionUpdate":"plan","entries":[]}}}`))
	if !ok {
		t.Fatal("expected response")
	}
	if resp.Error == nil || resp.Error.Code != ErrorMethodNotFound {
		t.Fatalf("error = %#v, want method not found", resp.Error)
	}
	if srv.sessionCount() != 0 {
		t.Fatalf("session count = %d, want 0", srv.sessionCount())
	}
}

func TestSessionUpdateNotificationFromClientDoesNotRespond(t *testing.T) {
	srv := NewServer("test")
	_, ok := srv.HandleLine([]byte(`{"jsonrpc":"2.0","method":"session/update","params":{"sessionId":"local","update":{"sessionUpdate":"plan","entries":[]}}}`))
	if ok {
		t.Fatal("client-sent session/update notification should not produce a response")
	}
	if srv.sessionCount() != 0 {
		t.Fatalf("session count = %d, want 0", srv.sessionCount())
	}
}

func TestMalformedJSONReturnsParseError(t *testing.T) {
	srv := NewServer("test")
	resp, ok := srv.HandleLine([]byte(`{"jsonrpc":"2.0","id":`))
	if !ok {
		t.Fatal("expected parse error response")
	}
	if resp.Error == nil || resp.Error.Code != ErrorParseError {
		t.Fatalf("error = %#v, want parse error", resp.Error)
	}
	if string(resp.ID) != "null" {
		t.Fatalf("id = %s, want null", string(resp.ID))
	}
}

func TestSessionPromptNotificationDoesNotRespondOrCreateSession(t *testing.T) {
	srv := NewServer("test")
	_, ok := srv.HandleLine([]byte(`{"jsonrpc":"2.0","method":"session/prompt","params":{"sessionId":"missing-session","prompt":[{"type":"text","text":"ignored"}]}}`))
	if ok {
		t.Fatal("session/prompt notification should not produce a response")
	}
	if srv.sessionCount() != 0 {
		t.Fatalf("session count = %d, want 0", srv.sessionCount())
	}
}

func TestInitializeNotificationDoesNotRespond(t *testing.T) {
	srv := NewServer("test")
	_, ok := srv.HandleLine([]byte(`{"jsonrpc":"2.0","method":"initialize","params":{"protocolVersion":1}}`))
	if ok {
		t.Fatal("initialize notification should not produce a response")
	}
}

func TestServeWritesLineDelimitedJSONRPCOnly(t *testing.T) {
	srv := NewServer("test")
	var out bytes.Buffer
	input := strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"initialize"}` + "\n")
	if err := srv.Serve(input, &out); err != nil {
		t.Fatalf("Serve: %v", err)
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 1 {
		t.Fatalf("stdout lines = %#v, want one JSON-RPC response", lines)
	}
	var resp Response
	if err := json.Unmarshal([]byte(lines[0]), &resp); err != nil {
		t.Fatalf("stdout is not JSON-RPC JSON: %v\n%s", err, out.String())
	}
	if resp.JSONRPC != "2.0" || resp.Error != nil {
		t.Fatalf("unexpected response: %#v", resp)
	}
}

func sessionNewRequestLine(t *testing.T, id string, params map[string]any) []byte {
	t.Helper()
	data, err := json.Marshal(map[string]any{
		"jsonrpc": "2.0",
		"id":      id,
		"method":  MethodSessionNew,
		"params":  params,
	})
	if err != nil {
		t.Fatalf("marshal request: %v", err)
	}
	return data
}

func sessionListRequestLine(t *testing.T, id string, params map[string]any) []byte {
	t.Helper()
	data, err := json.Marshal(map[string]any{
		"jsonrpc": "2.0",
		"id":      id,
		"method":  MethodSessionList,
		"params":  params,
	})
	if err != nil {
		t.Fatalf("marshal request: %v", err)
	}
	return data
}

func sessionCancelNotificationLine(t *testing.T, sessionID string) []byte {
	t.Helper()
	data, err := json.Marshal(map[string]any{
		"jsonrpc": "2.0",
		"method":  MethodSessionCancel,
		"params": map[string]any{
			"sessionId": sessionID,
		},
	})
	if err != nil {
		t.Fatalf("marshal cancel notification: %v", err)
	}
	return data
}

func sessionCancelRequestLine(t *testing.T, id string, sessionID string) []byte {
	t.Helper()
	data, err := json.Marshal(map[string]any{
		"jsonrpc": "2.0",
		"id":      id,
		"method":  MethodSessionCancel,
		"params": map[string]any{
			"sessionId": sessionID,
		},
	})
	if err != nil {
		t.Fatalf("marshal cancel request: %v", err)
	}
	return data
}

func createSessionForTest(t *testing.T, srv *Server) string {
	t.Helper()
	return createSessionForCWD(t, srv, t.TempDir())
}

func createSessionForCWD(t *testing.T, srv *Server, cwd string) string {
	t.Helper()
	resp, ok := srv.HandleLine(sessionNewRequestLine(t, "session-setup", map[string]any{
		"cwd":        cwd,
		"mcpServers": []any{},
	}))
	if !ok {
		t.Fatal("expected session/new response")
	}
	if resp.Error != nil {
		t.Fatalf("unexpected session/new error: %#v", resp.Error)
	}
	got := decodeNewSessionResult(t, resp.Result)
	if got.SessionID == "" {
		t.Fatal("empty session id")
	}
	return got.SessionID
}

func decodeListSessionsResult(t *testing.T, result any) ListSessionsResult {
	t.Helper()
	data, err := json.Marshal(result)
	if err != nil {
		t.Fatalf("marshal session/list result: %v", err)
	}
	var got ListSessionsResult
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("decode session/list result: %v", err)
	}
	return got
}

func decodeNewSessionResult(t *testing.T, result any) NewSessionResult {
	t.Helper()
	data, err := json.Marshal(result)
	if err != nil {
		t.Fatalf("marshal result: %v", err)
	}
	var got NewSessionResult
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("decode session/new result: %v", err)
	}
	return got
}
