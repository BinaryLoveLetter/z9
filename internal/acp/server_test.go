package acp

import (
	"bytes"
	"context"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
)

func containsString(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}

func TestInitializeReturnsSkeletonCapabilities(t *testing.T) {
	srv := NewServer("test-version")
	resp, ok := srv.HandleLine([]byte(`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":1}}`))
	if !ok {
		t.Fatal("expected initialize response")
	}
	if resp.Error != nil {
		t.Fatalf("unexpected error: %#v", resp.Error)
	}
	data, err := json.Marshal(resp.Result)
	if err != nil {
		t.Fatalf("marshal result: %v", err)
	}
	var got InitializeResult
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("decode initialize result: %v", err)
	}
	if got.ProtocolVersion != ProtocolVersion {
		t.Fatalf("protocolVersion = %d, want %d", got.ProtocolVersion, ProtocolVersion)
	}
	if got.AgentInfo.Name != "alaric" || got.AgentInfo.Version != "test-version" {
		t.Fatalf("unexpected agentInfo: %#v", got.AgentInfo)
	}
	if len(got.AuthMethods) != 0 {
		t.Fatalf("authMethods = %#v, want empty", got.AuthMethods)
	}
	local := got.AgentCapabilities.Meta["alaric.local"]
	if local.CompliantAgent || local.RemoteWrite || local.DestructiveRestore || local.ExecutesPrompt || local.ExecutesTools || local.WritesFiles {
		t.Fatalf("skeleton must not expose execution capabilities: %#v", local)
	}
	if local.RemoteTransportReadinessMode != "non_executing_remote_transport_readiness" ||
		local.RemoteTransportReady ||
		!local.RemoteTransportSkeleton ||
		local.RemoteTransportEnabled ||
		local.RemoteTransportAllowed ||
		local.HTTPTransportEnabled ||
		local.WebSocketTransportEnabled ||
		local.RemoteAuthConfigured ||
		local.RemoteNoUploadPolicyReady ||
		local.RemoteMethodAllowlistReady ||
		local.RemoteMetaCapabilityBoundary ||
		local.RemoteEndpointPublished ||
		local.OpensNetworkListener ||
		local.StoresRemoteTransportPayload ||
		local.StoresConnectionToken {
		t.Fatalf("remote transport capability must stay blocked: %#v", local)
	}
	if local.RemoteAuthPolicyMode != "non_executing_remote_auth_policy" ||
		local.RemoteAuthPolicyReady ||
		!local.RemoteAuthPolicySkeleton ||
		local.RemoteAuthPolicyAllowed ||
		local.RemoteAuthPolicyMethodCallable ||
		local.RemoteAuthMethodDeclared ||
		local.RemoteInitializeAuthBoundary ||
		local.RemoteConnectionTokenBoundary ||
		local.RemoteCookiePolicyReady ||
		local.RemoteSessionHeaderBoundary ||
		local.RemoteMethodAllowlistEnforced ||
		local.AcceptsRemoteClient ||
		local.StoresRemoteAuthPayload ||
		local.StoresAuthenticationSecret {
		t.Fatalf("remote auth policy capability must stay blocked: %#v", local)
	}
	if local.RemoteAuthWireMode != "non_executing_remote_auth_challenge_response_wire" ||
		local.RemoteAuthWireReady ||
		!local.RemoteAuthWireSkeleton ||
		local.RemoteAuthWireAllowed ||
		local.RemoteAuthWireMethodCallable ||
		local.RemoteAuthMethodsDeclared ||
		local.RemoteAuthMethodIDBoundary ||
		local.RemoteAuthChallengeIDBoundary ||
		local.RemoteAuthResponseIDBoundary ||
		local.RemoteAuthConnectionScope ||
		local.RemoteAuthSessionScope ||
		local.RemoteAuthErrorClassMapping ||
		local.RemoteAuthWireRedactionBoundary ||
		local.RemoteAuthWireNoStorePolicy ||
		local.DispatchesRemoteAuthChallenge ||
		local.WaitsForRemoteAuthResponse ||
		local.AcceptsRemoteAuthResponse ||
		local.StoresRemoteAuthChallenge ||
		local.StoresRemoteAuthResponse {
		t.Fatalf("remote auth wire capability must stay blocked: %#v", local)
	}
	if local.RemoteTransportStreamRoutingMode != "non_executing_remote_transport_stream_routing" ||
		local.RemoteTransportStreamRoutingReady ||
		!local.RemoteTransportStreamRoutingSkeleton ||
		local.RemoteTransportStreamRoutingAllowed ||
		local.RemoteTransportStreamRoutingMethodCallable ||
		local.RemoteConnectionStreamBoundary ||
		local.RemoteSessionStreamBoundary ||
		local.RemoteConnectionIDHeaderBoundary ||
		local.RemoteSessionIDHeaderBoundary ||
		local.RemotePOSTAcceptedRouting ||
		local.RemoteInitializeResponseRouting ||
		local.RemoteSSEAcceptBoundary ||
		local.RemoteHTTP2MultiplexBoundary ||
		local.RemoteReconnectBoundary ||
		local.RemoteNoReplayPolicy ||
		local.RemoteStreamCloseBoundary ||
		local.OpensConnectionStream ||
		local.OpensSessionStream ||
		local.ReplaysStreamMessages ||
		local.StoresRemoteStreamPayload {
		t.Fatalf("remote transport stream routing capability must stay blocked: %#v", local)
	}
	if local.RemoteTransportEndpointPublicationMode != "non_executing_remote_transport_endpoint_publication_gate" ||
		local.RemoteTransportEndpointPublicationReady ||
		!local.RemoteTransportEndpointPublicationSkeleton ||
		local.RemoteTransportEndpointPublicationAllowed ||
		local.RemoteTransportEndpointPublicationMethodCallable ||
		local.RemoteEndpointPublicationSwitchReady ||
		local.RemoteEndpointIdentityBoundary ||
		local.RemoteEndpointLoopbackBoundary ||
		local.RemoteEndpointTLSBoundary ||
		local.RemoteEndpointListenAddressBoundary ||
		local.RemoteEndpointAuthBoundary ||
		local.RemoteEndpointStreamRoutingBoundary ||
		local.RemoteEndpointMethodAllowlistBoundary ||
		local.RemoteEndpointNoUploadBoundary ||
		local.RemoteEndpointAuditSummaryBoundary ||
		local.PublishesRemoteEndpoint ||
		local.BindsNetworkAddress ||
		local.StartsHTTPServer ||
		local.StartsWebSocketServer {
		t.Fatalf("remote transport endpoint publication capability must stay blocked: %#v", local)
	}
	if local.SessionLoadResumeReadinessMode != "non_executing_session_load_resume_readiness" ||
		local.LoadSessionCapabilityReady ||
		local.ResumeSessionCapabilityReady ||
		local.SessionLoadCapabilityDeclared ||
		local.SessionResumeCapabilityDeclared ||
		local.SessionLoadMethodCallable ||
		local.SessionResumeMethodCallable ||
		local.SessionLoadReplaysConversation ||
		!local.SessionResumeSkipsHistoryReplay ||
		local.ConnectsMCPServers ||
		local.ReadsDatabase ||
		local.RestoresRemoteState ||
		local.StoresPromptContent ||
		local.StoresMessageBody ||
		local.StoresEventData {
		t.Fatalf("session load/resume capability must stay blocked: %#v", local)
	}
	if got.AgentCapabilities.LoadSession ||
		got.AgentCapabilities.PromptCapabilities.Image ||
		got.AgentCapabilities.PromptCapabilities.Audio ||
		got.AgentCapabilities.PromptCapabilities.EmbeddedContext ||
		got.AgentCapabilities.MCPCapabilities.HTTP ||
		got.AgentCapabilities.MCPCapabilities.SSE {
		t.Fatalf("unexpected enabled capability: %#v", got.AgentCapabilities)
	}
	if _, ok := got.AgentCapabilities.SessionCapabilities["list"]; !ok {
		t.Fatalf("sessionCapabilities.list missing: %#v", got.AgentCapabilities.SessionCapabilities)
	}
	for _, forbidden := range []string{"delete", "additionalDirectories", "close", "load", "resume"} {
		if _, ok := got.AgentCapabilities.SessionCapabilities[forbidden]; ok {
			t.Fatalf("sessionCapabilities.%s must not be advertised: %#v", forbidden, got.AgentCapabilities.SessionCapabilities)
		}
	}
}

func TestSessionPromptRejectsUnknownSession(t *testing.T) {
	srv := NewServer("test")
	resp, ok := srv.HandleLine([]byte(`{"jsonrpc":"2.0","id":"prompt-1","method":"session/prompt","params":{"sessionId":"missing-session","prompt":[{"type":"text","text":"do work"}]}}`))
	if !ok {
		t.Fatal("expected response")
	}
	if resp.Error == nil || resp.Error.Code != ErrorInvalidParams {
		t.Fatalf("error = %#v, want invalid params", resp.Error)
	}
	if string(resp.ID) != `"prompt-1"` {
		t.Fatalf("id = %s, want prompt-1", string(resp.ID))
	}
	if srv.sessionCount() != 0 {
		t.Fatalf("session count = %d, want 0", srv.sessionCount())
	}
}

func TestACPNoOpPromptRunnerDefaultsDisabled(t *testing.T) {
	var runner ACPPromptRunner = NewACPNoOpPromptRunner()
	report, err := runner.RunPrompt(context.Background(), ACPPromptRunnerRequest{
		SessionID:    "alaric-acp-session-000001",
		AdapterRunID: "alaric-acp-run-000001",
		Source:       MethodSessionPrompt,
	})
	if err != nil {
		t.Fatalf("RunPrompt: %v", err)
	}
	if report.Mode != "noop_runner_disabled" ||
		report.StopReason != StopReasonRefusal ||
		report.NoOpEnabled ||
		!report.PreflightChecked ||
		report.PromptRunCreated ||
		report.RunnerInvoked ||
		report.EventConsumed ||
		report.FinalResponsePrepared ||
		report.PromptRunCompleted ||
		report.CallsModelRunner ||
		report.CallsToolRunner ||
		report.ExecutesPrompt ||
		report.ExecutesTools ||
		report.WritesFiles ||
		report.AccessesNetwork ||
		report.ReadsPrivateConfig ||
		report.RemoteEndpointPublished ||
		report.StoresPromptContent ||
		report.StoresMessageBody ||
		report.StoresEventData ||
		report.StoresRunnerInput ||
		report.StoresRunnerOutput ||
		report.StoresToolOutput ||
		report.StoresFinalResponsePayload ||
		report.StoresStdoutStderr ||
		report.StoresPermissionWirePayload ||
		report.StoresPermissionWireResponse {
		t.Fatalf("default no-op runner must stay closed and non-storing: %#v", report)
	}
}

func TestACPNoOpPromptRunnerCompletesSafeLifecycleWhenExplicitlyEnabled(t *testing.T) {
	report, err := NewACPNoOpPromptRunner().RunPrompt(context.Background(), ACPPromptRunnerRequest{
		SessionID:          "alaric-acp-session-000001",
		AdapterRunID:       "alaric-acp-run-000001",
		Source:             MethodSessionPrompt,
		NoOpEnabled:        true,
		PermissionDecision: PermissionOutcomeSelected,
	})
	if err != nil {
		t.Fatalf("RunPrompt: %v", err)
	}
	if report.Mode != "noop_runner_completed" ||
		report.StopReason != StopReasonEndTurn ||
		!report.NoOpEnabled ||
		!report.PromptRunCreated ||
		!report.PreflightChecked ||
		!report.RunnerInvoked ||
		!report.EventConsumed ||
		!report.FinalResponsePrepared ||
		!report.PromptRunCompleted ||
		report.PermissionDenied ||
		report.Cancelled ||
		report.RunnerError ||
		report.CallsModelRunner ||
		report.CallsToolRunner ||
		report.StartsModelRunner ||
		report.StartsToolRunner ||
		report.ExecutesPrompt ||
		report.ExecutesTools ||
		report.WritesFiles ||
		report.AccessesNetwork ||
		report.ReadsPrivateConfig ||
		report.RemoteEndpointPublished ||
		report.StoresPromptContent ||
		report.StoresMessageBody ||
		report.StoresEventData ||
		report.StoresRunnerInput ||
		report.StoresRunnerOutput ||
		report.StoresToolOutput ||
		report.StoresFinalResponsePayload ||
		report.StoresStdoutStderr {
		t.Fatalf("enabled no-op runner must complete only safe lifecycle state: %#v", report)
	}
	if report.EventCount != 6 || len(report.Events) != 6 {
		t.Fatalf("events = %#v count=%d, want six safe lifecycle events", report.Events, report.EventCount)
	}
	for _, event := range report.Events {
		if event.EmitsContent || event.StoresContent || event.Type == "" || event.SafeSummary == "" {
			t.Fatalf("event must not emit or store content: %#v", event)
		}
	}
	body, err := json.Marshal(report)
	if err != nil {
		t.Fatalf("marshal no-op report: %v", err)
	}
	for _, forbidden := range []string{"secret body", "runner input", "runner output", "tool output"} {
		if strings.Contains(string(body), forbidden) {
			t.Fatalf("no-op report leaked forbidden content %q: %s", forbidden, body)
		}
	}
}

func TestACPNoOpPromptRunnerMapsCancelPermissionDeniedAndError(t *testing.T) {
	cancelledContext, cancel := context.WithCancel(context.Background())
	cancel()

	tests := []struct {
		name             string
		ctx              context.Context
		request          ACPPromptRunnerRequest
		wantMode         string
		wantStopReason   string
		wantCancelled    bool
		wantDenied       bool
		wantRunnerError  bool
		wantRunnerInvoke bool
	}{
		{
			name: "context cancelled",
			ctx:  cancelledContext,
			request: ACPPromptRunnerRequest{
				SessionID:          "alaric-acp-session-000001",
				AdapterRunID:       "alaric-acp-run-000001",
				NoOpEnabled:        true,
				PermissionDecision: PermissionOutcomeSelected,
			},
			wantMode:       "noop_runner_cancelled",
			wantStopReason: StopReasonCancelled,
			wantCancelled:  true,
		},
		{
			name: "permission denied",
			ctx:  context.Background(),
			request: ACPPromptRunnerRequest{
				SessionID:          "alaric-acp-session-000001",
				AdapterRunID:       "alaric-acp-run-000001",
				NoOpEnabled:        true,
				PermissionDecision: "deny",
			},
			wantMode:       "noop_runner_permission_denied",
			wantStopReason: StopReasonRefusal,
			wantDenied:     true,
		},
		{
			name: "runner error",
			ctx:  context.Background(),
			request: ACPPromptRunnerRequest{
				SessionID:          "alaric-acp-session-000001",
				AdapterRunID:       "alaric-acp-run-000001",
				NoOpEnabled:        true,
				PermissionDecision: PermissionOutcomeSelected,
				ForceRunnerError:   true,
			},
			wantMode:         "noop_runner_error",
			wantStopReason:   StopReasonError,
			wantRunnerError:  true,
			wantRunnerInvoke: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			report, err := NewACPNoOpPromptRunner().RunPrompt(tt.ctx, tt.request)
			if err != nil {
				t.Fatalf("RunPrompt: %v", err)
			}
			if report.Mode != tt.wantMode ||
				report.StopReason != tt.wantStopReason ||
				report.Cancelled != tt.wantCancelled ||
				report.PermissionDenied != tt.wantDenied ||
				report.RunnerError != tt.wantRunnerError ||
				report.RunnerInvoked != tt.wantRunnerInvoke ||
				!report.FinalResponsePrepared ||
				!report.PromptRunCompleted ||
				report.CallsModelRunner ||
				report.CallsToolRunner ||
				report.ExecutesPrompt ||
				report.ExecutesTools ||
				report.WritesFiles ||
				report.StoresRunnerInput ||
				report.StoresRunnerOutput ||
				report.StoresFinalResponsePayload {
				t.Fatalf("unexpected no-op outcome report: %#v", report)
			}
		})
	}
}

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

func TestSessionPromptReturnsNonExecutingRefusalForActiveSession(t *testing.T) {
	srv := NewServer("test")
	sessionID := createSessionForTest(t, srv)

	resp, ok := srv.HandleLine([]byte(`{"jsonrpc":"2.0","id":"prompt-after-session","method":"session/prompt","params":{"sessionId":"` + sessionID + `","prompt":[{"type":"text","text":"do work with sk-testsecret123456789"}]}}`))
	if !ok {
		t.Fatal("expected session/prompt response")
	}
	if resp.Error != nil {
		t.Fatalf("unexpected session/prompt error: %#v", resp.Error)
	}
	got := decodePromptResponse(t, resp.Result)
	if got.StopReason != StopReasonRefusal {
		t.Fatalf("stopReason = %q, want refusal", got.StopReason)
	}
	local := got.Meta["alaric.local"]
	if local.Mode != "prompt_run_registry_non_executing_skeleton" ||
		local.RunRegistryMode != "non_executing_run_registry" ||
		!strings.HasPrefix(local.RunID, "alaric-acp-run-") ||
		local.PermissionBridgeMode != "non_executing_permission_bridge" ||
		local.ToolBoundaryMode != "non_executing_tool_boundary" ||
		local.RunnerPreflightMode != "non_executing_runner_preflight" ||
		local.RunnerConnectorMode != "non_executing_runner_connector_preflight" ||
		local.AgentMessageStreamMode != "non_executing_agent_message_redaction" ||
		local.ContentMappingMode != "non_executing_content_mapping_gate" ||
		local.CancelLifecycleMode != "non_executing_cancel_lifecycle_bridge" ||
		local.UpdateEmitterMode != "non_executing_update_emitter" ||
		local.AuditSinkMode != "non_executing_audit_sink" ||
		local.ConfirmationBrokerMode != "non_executing_confirmation_broker" ||
		local.PermissionRequestLifecycleMode != "non_executing_request_permission_lifecycle" ||
		local.PermissionWireMode != "non_executing_client_permission_wire" ||
		local.ExecutionHandoffMode != "non_executing_execution_handoff_dry_run" ||
		local.ModelRunnerContractMode != "non_executing_model_runner_contract_fixture" ||
		local.ToolRunnerContractMode != "non_executing_tool_runner_contract_fixture" ||
		local.RunnerEventStreamMode != "non_executing_runner_event_stream_fixture" ||
		local.StopReasonMappingMode != "non_executing_stop_reason_mapping_fixture" ||
		local.FinalResponseEnvelopeMode != "non_executing_final_response_envelope_fixture" ||
		local.RunnerExecutionDryRunMode != "non_executing_runner_execution_dry_run_coordinator" ||
		local.PromptRunnerActivationMode != "non_executing_prompt_runner_activation_gate" ||
		local.PromptRunnerActivationAuditMode != "non_executing_prompt_runner_activation_audit_trail" ||
		local.PromptRunnerActivationKillSwitchBindingMode != "non_executing_prompt_runner_activation_kill_switch_binding" ||
		local.PromptRunnerActivationReadinessMatrixMode != "non_executing_prompt_runner_activation_readiness_matrix" ||
		local.PromptRunnerActivationDryRunUnlockPolicyMode != "non_executing_prompt_runner_activation_dry_run_unlock_policy" ||
		local.PromptRunnerActivationImplementationEntryMode != "non_executing_prompt_runner_activation_implementation_entry" ||
		local.PromptRunnerNoOpActivationHarnessMode != "non_executing_prompt_runner_noop_activation_harness" ||
		local.PromptRunnerNoOpEventUpdateBridgeMode != "non_executing_prompt_runner_noop_event_update_bridge" ||
		!local.CancelLookupEnabled ||
		!local.PendingResponseFlushed ||
		local.PendingUpdatesFlushed != 1 ||
		local.RunCancelled ||
		local.PermissionRequestCount != 0 ||
		local.PendingPermissionRequestCount != 0 ||
		local.RunnerPreflightReady ||
		!local.RunnerPreflightBlocksExecution ||
		local.RunnerPreflightBlockedReasonCount != 56 ||
		local.RunnerPreflightEventMappingCount != 9 ||
		!local.RunnerConnectorReady ||
		!local.ModelRunnerConnectorSkeleton ||
		!local.ToolRunnerConnectorSkeleton ||
		!local.RunnerInputBoundaryReady ||
		!local.ModelRunnerDryRunReady ||
		!local.ToolRunnerDryRunReady ||
		local.RunnerDryRunBlockedReasonCount != 3 ||
		local.RunnerConnectorSummaryCount != 1 ||
		local.ModelRunnerConnected ||
		local.ToolRunnerConnected ||
		local.CallsModelRunner ||
		local.CallsToolRunner ||
		!local.AgentMessageStreamReady ||
		!local.AgentMessageChunkSkeleton ||
		!local.AgentMessageContentBlocked ||
		!local.AgentMessageForbiddenContentGate ||
		local.AgentMessageBlockedReasonCount != 3 ||
		local.AgentMessageRedactedChunkCount != 0 ||
		local.EmitsAgentMessageContent ||
		!local.DiffTerminalMappingReady ||
		!local.DiffContentMappingSkeleton ||
		!local.TerminalContentMappingSkeleton ||
		!local.DiffContentBlocked ||
		!local.TerminalContentBlocked ||
		!local.ContentMappingForbiddenContentGate ||
		local.ContentMappingBlockedReasonCount != 3 ||
		local.ContentMappingSummaryCount != 0 ||
		local.EmitsDiffContent ||
		local.EmitsTerminalContent ||
		!local.CancelLifecycleReady ||
		local.CancelRequestRecorded ||
		local.ActiveRunCancellationRecorded ||
		!local.PendingUpdateFlushReady ||
		!local.CancelledStopReasonBridge ||
		!local.CancelPendingPermissionRequests ||
		local.CancelLifecycleBlockedReasonCount != 0 ||
		local.CancelLifecycleSummaryCount != 0 ||
		local.InvokesAbortEndpoint ||
		local.SendsProcessSignal ||
		local.ExecutesRunCancellation ||
		!local.LocalPermissionEngineChecked ||
		!local.LocalDenyPriority ||
		!local.ExternalApprovalCannotBypassLocalPolicy ||
		local.ExternalApprovalBypassesLocalPolicy ||
		local.ClientPermissionRequestEnabled ||
		local.ClientPermissionRequestSent ||
		!local.PendingPermissionRequestRegistry ||
		!local.PermissionRequestAskStateRecorded ||
		!local.PermissionRequestSelectedStateRecorded ||
		!local.PermissionRequestCancelledStateRecorded ||
		!local.PermissionRequestCancelLinked ||
		!local.ClientPermissionWireReady ||
		!local.ClientPermissionRequestWireSkeleton ||
		!local.ClientPermissionResponseWireSkeleton ||
		local.PermissionWireRequestRecorded ||
		local.PermissionWireResponseMapped ||
		!local.PermissionWireSelectedOutcomeMapped ||
		!local.PermissionWireCancelledOutcomeMapped ||
		!local.PermissionWireOptionIDBoundaryReady ||
		local.PermissionWireDispatchesClientRequest ||
		local.PermissionWireWaitsForClientResponse ||
		local.ClientPermissionResponseReceived ||
		local.PermissionWireBlockedReasonCount != 3 ||
		local.PermissionWireSummaryCount != 0 ||
		!local.ExecutionHandoffReady ||
		!local.ExecutionHandoffDryRunSkeleton ||
		!local.RunnerHandoffPlanReady ||
		!local.ModelExecutionHandoffReady ||
		!local.ToolExecutionHandoffReady ||
		!local.ExecutionBudgetBoundaryReady ||
		!local.ExecutionCancelBoundaryReady ||
		!local.ExecutionPermissionBoundaryReady ||
		local.ExecutionHandoffBlockedReasonCount != 3 ||
		local.ExecutionHandoffSummaryCount != 1 ||
		local.StartsModelRunner ||
		local.StartsToolRunner ||
		local.ModelExecutionStartEnabled ||
		local.ToolExecutionStartEnabled ||
		!local.ModelRunnerContractReady ||
		!local.ModelRunnerContractFixtureSkeleton ||
		!local.ModelRunnerInputContractReady ||
		!local.ModelRunnerOutputContractReady ||
		!local.ModelRunnerEventMappingReady ||
		!local.ModelRunnerBudgetBoundaryReady ||
		!local.ModelRunnerCancelBoundaryReady ||
		local.ModelRunnerContractBlockedReasonCount != 3 ||
		local.ModelRunnerContractSummaryCount != 1 ||
		local.ModelRunnerContractInvokesModel ||
		local.EmitsModelOutputContent ||
		!local.ToolRunnerContractReady ||
		!local.ToolRunnerContractFixtureSkeleton ||
		!local.ToolRunnerInputContractReady ||
		!local.ToolRunnerOutputContractReady ||
		!local.ToolRunnerEventMappingReady ||
		!local.ToolRunnerPermissionBoundaryReady ||
		!local.ToolRunnerCancelBoundaryReady ||
		local.ToolRunnerContractBlockedReasonCount != 3 ||
		local.ToolRunnerContractSummaryCount != 1 ||
		local.ToolRunnerContractInvokesTool ||
		local.EmitsToolOutputContent ||
		!local.RunnerEventStreamReady ||
		!local.RunnerEventStreamFixtureSkeleton ||
		!local.RunnerEventSequenceBoundaryReady ||
		!local.RunnerEventCancelBoundaryReady ||
		!local.RunnerEventModelMappingReady ||
		!local.RunnerEventToolMappingReady ||
		!local.RunnerEventUpdateMappingReady ||
		local.RunnerEventStreamBlockedReasonCount != 3 ||
		local.RunnerEventStreamSummaryCount != 1 ||
		local.RunnerEventStreamConsumesEvents ||
		local.EmitsRunnerEventContent ||
		!local.StopReasonMappingReady ||
		!local.StopReasonMappingFixtureSkeleton ||
		!local.StopReasonEndTurnReady ||
		!local.StopReasonRefusalReady ||
		!local.StopReasonCancelledReady ||
		!local.StopReasonMaxTokensReady ||
		!local.StopReasonMaxTurnRequestsReady ||
		!local.StopReasonErrorMappingReady ||
		local.StopReasonMappingBlockedReasonCount != 3 ||
		local.StopReasonMappingSummaryCount != 1 ||
		local.StopReasonMappingEndsPromptTurn ||
		local.StopReasonMappingConsumesRunnerCompletion ||
		local.EmitsStopReasonContent ||
		!local.FinalResponseEnvelopeReady ||
		!local.FinalResponseEnvelopeFixtureSkeleton ||
		!local.FinalResponsePendingFlushReady ||
		!local.FinalResponseStopReasonReady ||
		!local.FinalResponseMetaEnvelopeReady ||
		!local.FinalResponseUpdateFlushReady ||
		!local.FinalResponseCancelMappingReady ||
		local.FinalResponseEnvelopeBlockedReasonCount != 3 ||
		local.FinalResponseEnvelopeSummaryCount != 1 ||
		local.FinalResponseEnvelopeConsumesRunnerResult ||
		local.FinalResponseEnvelopeCompletesPrompt ||
		local.EmitsFinalResponseContent ||
		!local.RunnerExecutionDryRunReady ||
		!local.RunnerExecutionDryRunCoordinatorSkeleton ||
		!local.RunnerExecutionConnectorReady ||
		!local.RunnerExecutionHandoffReady ||
		!local.RunnerExecutionEventStreamReady ||
		!local.RunnerExecutionStopReasonReady ||
		!local.RunnerExecutionFinalResponseReady ||
		local.RunnerExecutionBlockedReasonCount != 4 ||
		local.RunnerExecutionSummaryCount != 1 ||
		local.RunnerExecutionDryRunCallsRunner ||
		local.RunnerExecutionDryRunConsumesEvents ||
		local.RunnerExecutionDryRunCompletesPrompt ||
		local.EmitsRunnerExecutionContent ||
		!local.PromptRunnerActivationGateReady ||
		!local.PromptRunnerActivationGateSkeleton ||
		!local.PromptRunnerActivationDryRunReady ||
		local.PromptRunnerActivationSwitchEnabled ||
		local.PromptRunnerActivationModelRunnerEnabled ||
		local.PromptRunnerActivationToolRunnerEnabled ||
		local.PromptRunnerActivationAllowed ||
		local.PromptRunnerActivationBlockedReasonCount != 4 ||
		local.PromptRunnerActivationSummaryCount != 1 ||
		local.PromptRunnerActivationStartsRunner ||
		local.PromptRunnerActivationPassesControlToRunner ||
		local.EmitsPromptRunnerActivationContent ||
		!local.PromptRunnerActivationAuditTrailReady ||
		!local.PromptRunnerActivationAuditTrailSkeleton ||
		!local.PromptRunnerActivationDecisionRecorded ||
		!local.PromptRunnerActivationKillSwitchRecorded ||
		!local.PromptRunnerActivationBlockedSummaryRecorded ||
		local.PromptRunnerActivationAuditBlockedReasonCount != 3 ||
		local.PromptRunnerActivationAuditSummaryCount != 1 ||
		local.PromptRunnerActivationAuditWritesExternal ||
		local.PromptRunnerActivationAuditStartsRunner ||
		local.EmitsPromptRunnerActivationAuditContent ||
		!local.PromptRunnerActivationKillSwitchBindingReady ||
		!local.PromptRunnerActivationKillSwitchBindingSkeleton ||
		!local.PromptRunnerActivationKillSwitchStateBound ||
		!local.PromptRunnerActivationKillSwitchConfigProbeReady ||
		!local.PromptRunnerActivationKillSwitchEnvProbeReady ||
		local.PromptRunnerActivationKillSwitchConfigStateBound ||
		local.PromptRunnerActivationKillSwitchEnvStateBound ||
		!local.PromptRunnerActivationKillSwitchDefaultEngaged ||
		!local.PromptRunnerActivationKillSwitchEngaged ||
		local.PromptRunnerActivationKillSwitchEnvVarPresent ||
		!local.PromptRunnerActivationKillSwitchBindingReadOnly ||
		local.PromptRunnerActivationKillSwitchBindingBlockedReasonCount != 3 ||
		local.PromptRunnerActivationKillSwitchBindingSummaryCount != 1 ||
		!local.PromptRunnerActivationKillSwitchBindingReadsConfig ||
		!local.PromptRunnerActivationKillSwitchBindingReadsEnv ||
		local.PromptRunnerActivationKillSwitchBindingWritesConfig ||
		local.PromptRunnerActivationKillSwitchBindingStartsRunner ||
		local.EmitsPromptRunnerActivationKillSwitchBindingContent ||
		!local.PromptRunnerActivationReadinessMatrixReady ||
		!local.PromptRunnerActivationReadinessMatrixSkeleton ||
		!local.PromptRunnerActivationReadinessMatrixEvaluatesKillSwitch ||
		!local.PromptRunnerActivationReadinessMatrixEvaluatesActivation ||
		!local.PromptRunnerActivationReadinessMatrixEvaluatesModelRunner ||
		!local.PromptRunnerActivationReadinessMatrixEvaluatesToolRunner ||
		local.PromptRunnerActivationReadinessMatrixKillSwitchDisengaged ||
		local.PromptRunnerActivationReadinessMatrixActivationGateOpen ||
		local.PromptRunnerActivationReadinessMatrixModelRunnerEnabled ||
		local.PromptRunnerActivationReadinessMatrixToolRunnerEnabled ||
		local.PromptRunnerActivationReadinessMatrixAllowsActivation ||
		!local.PromptRunnerActivationReadinessMatrixBlocksActivation ||
		local.PromptRunnerActivationReadinessMatrixBlockedReasonCount != 4 ||
		local.PromptRunnerActivationReadinessMatrixRowCount != 4 ||
		local.PromptRunnerActivationReadinessMatrixSummaryCount != 1 ||
		local.PromptRunnerActivationReadinessMatrixStartsRunner ||
		local.PromptRunnerActivationReadinessMatrixPassesControl ||
		local.EmitsPromptRunnerActivationReadinessMatrixContent ||
		!local.PromptRunnerActivationDryRunUnlockPolicyReady ||
		!local.PromptRunnerActivationDryRunUnlockPolicySkeleton ||
		!local.PromptRunnerActivationDryRunUnlockPolicyEvaluatesReadinessMatrix ||
		!local.PromptRunnerActivationDryRunUnlockPolicyEvaluatesUnlockSwitch ||
		!local.PromptRunnerActivationDryRunUnlockPolicyEvaluatesRollbackSwitch ||
		local.PromptRunnerActivationDryRunUnlockPolicyMatrixAllowsActivation ||
		local.PromptRunnerActivationDryRunUnlockPolicyDryRunUnlockSwitchEnabled ||
		local.PromptRunnerActivationDryRunUnlockPolicyRollbackSwitchEnabled ||
		local.PromptRunnerActivationDryRunUnlockPolicyAllowsDryRunUnlock ||
		!local.PromptRunnerActivationDryRunUnlockPolicyBlocksDryRunUnlock ||
		local.PromptRunnerActivationDryRunUnlockPolicyBlockedReasonCount != 3 ||
		local.PromptRunnerActivationDryRunUnlockPolicyCheckCount != 3 ||
		local.PromptRunnerActivationDryRunUnlockPolicySummaryCount != 1 ||
		local.PromptRunnerActivationDryRunUnlockPolicyStartsRunner ||
		local.PromptRunnerActivationDryRunUnlockPolicyPassesControl ||
		local.EmitsPromptRunnerActivationDryRunUnlockPolicyContent ||
		local.PromptRunnerNoOpActivationHarnessReady ||
		!local.PromptRunnerNoOpActivationHarnessSkeleton ||
		local.PromptRunnerNoOpActivationHarnessAllowed ||
		local.PromptRunnerNoOpActivationHarnessMethodCallable ||
		!local.PromptRunnerNoOpActivationHarnessEvaluatesImplementationEntry ||
		local.PromptRunnerNoOpActivationHarnessImplementationEntryReady ||
		local.PromptRunnerNoOpActivationHarnessSwitchEnabled ||
		local.PromptRunnerNoOpActivationHarnessAdapterWiringReady ||
		local.PromptRunnerNoOpActivationHarnessRollbackBindingReady ||
		local.PromptRunnerNoOpActivationHarnessAuditBindingReady ||
		local.PromptRunnerNoOpActivationHarnessUpdateBindingReady ||
		local.PromptRunnerNoOpActivationHarnessCancelBindingReady ||
		local.PromptRunnerNoOpActivationHarnessPermissionBoundaryReady ||
		local.PromptRunnerNoOpActivationHarnessResultEnvelopeReady ||
		local.PromptRunnerNoOpActivationHarnessCompletionPolicyReady ||
		!local.PromptRunnerNoOpActivationHarnessNoStorePolicyReady ||
		local.PromptRunnerNoOpActivationHarnessBlockedReasonCount != 10 ||
		local.PromptRunnerNoOpActivationHarnessCheckCount != 23 ||
		local.PromptRunnerNoOpActivationHarnessSummaryCount != 1 ||
		local.PromptRunnerNoOpActivationHarnessStartsRunner ||
		local.PromptRunnerNoOpActivationHarnessPassesControl ||
		local.PromptRunnerNoOpActivationHarnessCallsModelRunner ||
		local.PromptRunnerNoOpActivationHarnessCallsToolRunner ||
		local.PromptRunnerNoOpActivationHarnessStartsModelRunner ||
		local.PromptRunnerNoOpActivationHarnessStartsToolRunner ||
		local.EmitsPromptRunnerNoOpActivationHarnessContent ||
		local.ToolKindClassificationCount != len(KnownACPToolKinds()) ||
		!local.DangerousCommandDenied ||
		!local.SensitivePathDenied ||
		!local.UnknownToolDenied ||
		!local.ToolStatusUpdateSkeleton ||
		!local.UsageUpdateSkeleton ||
		!local.SessionInfoUpdateSkeleton ||
		!local.ToolResultSummarySkeleton ||
		!local.RawInputOutputBlocked ||
		!local.ToolContentBlocked ||
		!local.AuditSummarySkeleton ||
		!local.AuditMethodRecorded ||
		!local.AuditRunIDRecorded ||
		!local.AuditToolKindRecorded ||
		!local.AuditDecisionRecorded ||
		!local.AuditStopReasonRecorded ||
		!local.AuditCountsRecorded ||
		!local.AuditErrorClassRecorded ||
		!local.ConfirmationAskStateRecorded ||
		!local.ConfirmationSelectedStateRecorded ||
		!local.ConfirmationCancelledStateRecorded ||
		!local.LocalPolicyAuthoritative ||
		!local.ExternalSelectedRequiresLocalConfirm ||
		!local.ConfirmationAuditLinked ||
		!local.PermissionEngineRequired ||
		!local.LocalConfirmationRequired {
		t.Fatalf("unexpected prompt meta: %#v", local)
	}
	if local.ExecutesPrompt || local.ExecutesTools || local.WritesFiles ||
		local.StoresPromptContent || local.StoresMessageBody || local.StoresToolOutput ||
		local.StoresRunnerInput || local.StoresModelInput || local.StoresToolInput ||
		local.StoresEventMappingContent ||
		local.StoresAgentMessageContent ||
		local.StoresPermissionRequestPayload || local.StoresPermissionOptionNames ||
		local.StoresPermissionWirePayload || local.StoresPermissionWireResponse ||
		local.StoresExecutionHandoffPayload || local.StoresExecutionBudget ||
		local.StoresModelRunnerRequest || local.StoresModelRunnerResponse ||
		local.StoresModelRunnerEventPayload ||
		local.StoresToolRunnerRequest || local.StoresToolRunnerResponse ||
		local.StoresToolRunnerEventPayload ||
		local.StoresRunnerEventPayload ||
		local.StoresStopReasonPayload ||
		local.StoresFinalResponsePayload ||
		local.StoresRunnerExecutionPayload ||
		local.StoresPromptRunnerActivationPayload ||
		local.StoresPromptRunnerActivationAuditPayload ||
		local.StoresPromptRunnerActivationKillSwitchBindingPayload ||
		local.StoresPromptRunnerActivationReadinessMatrixPayload ||
		local.StoresPromptRunnerActivationDryRunUnlockPolicyPayload ||
		local.StoresPromptRunnerActivationImplementationEntryPayload ||
		local.StoresPromptRunnerNoOpActivationHarnessPayload ||
		local.StoresPromptRunnerNoOpEventUpdateBridgePayload ||
		local.StoresPromptRunnerNoOpResponseFlushBridgePayload ||
		local.StoresPromptRunnerRealRunReadinessReviewPayload ||
		local.StoresPromptRunnerRealRunActivationRehearsalGatePayload ||
		local.StoresPromptRunnerOperatorEnablementChecklistPayload ||
		local.StoresPromptRunnerControlledActivationEntryPayload ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportPayload ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportReviewPayload ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportPublishPayload ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePayload ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewPayload ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishPayload ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewPayload ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizePayload ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalPayload ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewPayload ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalPayload ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpPayload ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationPayload ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpPayload ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalPayload ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewPayload ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpPayload ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalPayload ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpPayload ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalPayload ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpPayload ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalPayload ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpPayload ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalPayload ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpPayload ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalPayload ||
		local.StoresCancelRequestPayload ||
		local.StoresRawInput || local.StoresRawOutput || local.StoresUsageCost ||
		local.StoresEventData || local.StoresAuditInput ||
		local.StoresDiffContent || local.StoresFileContent || local.StoresStdoutStderr {
		t.Fatalf("session/prompt must stay non-executing and non-storing: %#v", local)
	}
	assertPromptLocalNoOpEventUpdateBridgeBlocked(t, local)
	assertPromptLocalNoOpResponseFlushBridgeBlocked(t, local)
	assertPromptLocalRealRunReadinessReviewBlocked(t, local)
	assertPromptLocalRealRunActivationRehearsalGateBlocked(t, local)
	assertPromptLocalOperatorEnablementChecklistBlocked(t, local)
	assertPromptLocalControlledActivationEntryBlocked(t, local)
	assertPromptLocalAdapterWiringProofBlocked(t, local)
	assertPromptLocalAdapterInvocationQuarantineBlocked(t, local)
	assertPromptLocalAdapterResultQuarantineBlocked(t, local)
	assertPromptLocalResponseDispatchQuarantineBlocked(t, local)
	assertPromptLocalPromptTurnCompletionQuarantineBlocked(t, local)
	assertPromptLocalPromptTurnFinalResponseHandoffBlocked(t, local)
	assertPromptLocalPromptTurnResponseCommitQuarantineBlocked(t, local)
	assertPromptLocalPromptTurnTerminalResponseDeliveryBlocked(t, local)
	assertPromptLocalPromptTurnCompletionStateCommitBlocked(t, local)
	assertPromptLocalPromptTurnLifecycleCloseBlocked(t, local)
	assertPromptLocalPromptTurnRunRegistryFinalizerBlocked(t, local)
	assertPromptLocalPromptTurnRunRegistryCloseCommitBlocked(t, local)
	assertPromptLocalPromptTurnRunRegistryCleanupAuditBlocked(t, local)
	assertPromptLocalPromptTurnRunRegistryRetentionPolicyBlocked(t, local)
	assertPromptLocalPromptTurnRunRegistryRetentionExpiryReviewBlocked(t, local)
	assertPromptLocalPromptTurnRunRegistryRetentionPurgeRehearsalBlocked(t, local)
	assertPromptLocalPromptTurnRunRegistryRetentionPurgeCommitBlocked(t, local)
	assertPromptLocalPromptTurnRunRegistryRetentionPurgeAuditTrailBlocked(t, local)
	assertPromptLocalPromptTurnRunRegistryRetentionPurgeAuditExportBlocked(t, local)
	assertPromptLocalPromptTurnRunRegistryRetentionPurgeAuditExportReviewBlocked(t, local)
	assertPromptLocalPromptTurnRunRegistryRetentionPurgeAuditExportPublishBlocked(t, local)
	assertPromptLocalPromptTurnRunRegistryRetentionPurgeAuditExportArchiveBlocked(t, local)
	assertPromptLocalPromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewBlocked(t, local)
	assertPromptLocalPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishBlocked(t, local)
	assertPromptLocalPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewBlocked(t, local)
	assertPromptLocalPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeBlocked(t, local)
	assertPromptLocalPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalBlocked(t, local)
	assertPromptLocalPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewBlocked(t, local)
	assertPromptLocalPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalBlocked(t, local)
	assertPromptLocalPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpBlocked(t, local)
	assertPromptLocalPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationBlocked(t, local)
	assertPromptLocalPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpBlocked(t, local)
	assertPromptLocalPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalBlocked(t, local)
	assertPromptLocalPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewBlocked(t, local)
	assertPromptLocalPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpBlocked(t, local)
	assertPromptLocalPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalBlocked(t, local)
	assertPromptLocalPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpBlocked(t, local)
	assertPromptLocalPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalBlocked(t, local)
	assertPromptLocalPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpBlocked(t, local)
	assertPromptLocalPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalBlocked(t, local)
	assertPromptLocalPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpBlocked(t, local)
	assertPromptLocalPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalBlocked(t, local)
	assertPromptLocalPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpBlocked(t, local)
	assertPromptLocalPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalBlocked(t, local)
	assertPromptLocalPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpBlocked(t, local)
	data, err := json.Marshal(resp)
	if err != nil {
		t.Fatalf("marshal response: %v", err)
	}
	if strings.Contains(string(data), "sk-testsecret") {
		t.Fatalf("session/prompt response leaked prompt text: %s", string(data))
	}
	if srv.sessionCount() != 1 {
		t.Fatalf("session count = %d, want 1", srv.sessionCount())
	}
}

func TestSessionPromptRunnerActivationRequiresExplicitOperatorConfirmation(t *testing.T) {
	srv := NewServer("test", WithACPPromptRunnerActivation(ACPPromptRunnerActivationConfig{
		Runner:      NewACPNoOpPromptRunner(),
		NoOpEnabled: true,
	}))
	sessionID := createSessionForTest(t, srv)

	resp, ok := srv.HandleLine([]byte(`{"jsonrpc":"2.0","id":"prompt-no-confirmation","method":"session/prompt","params":{"sessionId":"` + sessionID + `","prompt":[{"type":"text","text":"do work"}]}}`))
	if !ok {
		t.Fatal("expected session/prompt response")
	}
	if resp.Error != nil {
		t.Fatalf("unexpected session/prompt error: %#v", resp.Error)
	}
	got := decodePromptResponse(t, resp.Result)
	local := got.Meta["alaric.local"]
	if got.StopReason != StopReasonRefusal ||
		local.Mode != "prompt_run_registry_non_executing_skeleton" ||
		local.ExecutesPrompt ||
		local.ExecutesTools ||
		local.WritesFiles ||
		local.CallsModelRunner ||
		local.CallsToolRunner ||
		local.StoresRunnerInput ||
		local.StoresFinalResponsePayload {
		t.Fatalf("prompt runner activation must stay closed without operator confirmation: %#v", got)
	}
}

func TestSessionPromptUsesExplicitNoOpRunnerActivationEntry(t *testing.T) {
	srv := NewServer("test", WithACPPromptRunnerActivation(ACPPromptRunnerActivationConfig{
		Runner:             NewACPNoOpPromptRunner(),
		NoOpEnabled:        true,
		OperatorConfirmed:  true,
		PermissionDecision: PermissionOutcomeSelected,
	}))
	sessionID := createSessionForTest(t, srv)

	messages, ok := srv.HandleLineMessages([]byte(`{"jsonrpc":"2.0","id":"prompt-noop","method":"session/prompt","params":{"sessionId":"` + sessionID + `","prompt":[{"type":"text","text":"safe prompt with sk-testsecret123456789"}]}}`))
	if !ok {
		t.Fatal("expected session/prompt messages")
	}
	if len(messages) != 3 {
		t.Fatalf("messages = %#v, want pending update, lifecycle update, and prompt response", messages)
	}
	update, ok := messages[0].(SessionUpdateNotification)
	if !ok {
		t.Fatalf("first message = %#v, want session/update notification", messages[0])
	}
	if update.Params.SessionID != sessionID || update.Params.Update.SessionUpdate != SessionUpdatePlan {
		t.Fatalf("unexpected no-op pending update: %#v", update)
	}
	lifecycleUpdate, ok := messages[1].(SessionUpdateNotification)
	if !ok {
		t.Fatalf("second message = %#v, want no-op lifecycle update", messages[1])
	}
	lifecycleMeta := lifecycleUpdate.Params.Meta["alaric.local"]
	if lifecycleUpdate.Params.SessionID != sessionID ||
		lifecycleUpdate.Params.Update.SessionUpdate != SessionUpdatePlan ||
		lifecycleMeta.Mode != "prompt_runner_noop_lifecycle_update" ||
		len(lifecycleUpdate.Params.Update.Entries) != 7 {
		t.Fatalf("unexpected no-op lifecycle update: %#v", lifecycleUpdate)
	}
	for _, entry := range lifecycleUpdate.Params.Update.Entries {
		if entry.Status != PlanEntryStatusCompleted ||
			entry.Content == "" ||
			strings.Contains(entry.Content, "sk-testsecret") ||
			strings.Contains(entry.Content, "safe prompt with") {
			t.Fatalf("lifecycle entry must be completed and safe: %#v", entry)
		}
	}
	resp, ok := messages[2].(Response)
	if !ok {
		t.Fatalf("third message = %#v, want response", messages[2])
	}
	if resp.Error != nil {
		t.Fatalf("unexpected session/prompt error: %#v", resp.Error)
	}
	got := decodePromptResponse(t, resp.Result)
	local := got.Meta["alaric.local"]
	if got.StopReason != StopReasonEndTurn ||
		local.Mode != "noop_runner_completed" ||
		!local.PendingResponseFlushed ||
		local.PendingUpdatesFlushed != 2 ||
		local.RunCancelled ||
		local.ExecutesPrompt ||
		local.ExecutesTools ||
		local.WritesFiles ||
		local.CallsModelRunner ||
		local.CallsToolRunner ||
		local.StartsModelRunner ||
		local.StartsToolRunner ||
		local.StoresPromptContent ||
		local.StoresMessageBody ||
		local.StoresEventData ||
		local.StoresRunnerInput ||
		local.StoresToolOutput ||
		local.StoresFinalResponsePayload ||
		local.StoresStdoutStderr {
		t.Fatalf("explicit no-op runner should complete only safe prompt lifecycle: %#v", local)
	}
	body, err := json.Marshal(messages)
	if err != nil {
		t.Fatalf("marshal no-op prompt messages: %v", err)
	}
	for _, forbidden := range []string{"sk-testsecret", "safe prompt with", "runner input", "runner output", "tool output"} {
		if strings.Contains(string(body), forbidden) {
			t.Fatalf("explicit no-op prompt leaked forbidden content %q: %s", forbidden, body)
		}
	}
}

type recordingPromptRunner struct {
	delegate    ACPPromptRunner
	calls       int
	lastRequest ACPPromptRunnerRequest
}

func (r *recordingPromptRunner) RunPrompt(ctx context.Context, request ACPPromptRunnerRequest) (ACPPromptRunnerResult, error) {
	r.calls++
	r.lastRequest = request
	return r.delegate.RunPrompt(ctx, request)
}

func TestSessionPromptNoOpRunnerRequiresExplicitPermissionDecision(t *testing.T) {
	runner := &recordingPromptRunner{delegate: NewACPNoOpPromptRunner()}
	srv := NewServer("test", WithACPPromptRunnerActivation(ACPPromptRunnerActivationConfig{
		Runner:            runner,
		NoOpEnabled:       true,
		OperatorConfirmed: true,
	}))
	sessionID := createSessionForTest(t, srv)

	resp, ok := srv.HandleLine([]byte(`{"jsonrpc":"2.0","id":"prompt-missing-permission","method":"session/prompt","params":{"sessionId":"` + sessionID + `","prompt":[{"type":"text","text":"do work"}]}}`))
	if !ok {
		t.Fatal("expected session/prompt response")
	}
	if resp.Error != nil {
		t.Fatalf("unexpected session/prompt error: %#v", resp.Error)
	}
	if runner.calls != 0 {
		t.Fatalf("runner calls = %d, want 0 without explicit permission decision", runner.calls)
	}
	got := decodePromptResponse(t, resp.Result)
	local := got.Meta["alaric.local"]
	if got.StopReason != StopReasonRefusal ||
		local.Mode != "prompt_run_registry_non_executing_skeleton" ||
		local.ExecutesPrompt ||
		local.ExecutesTools ||
		local.WritesFiles ||
		local.CallsModelRunner ||
		local.CallsToolRunner ||
		local.StoresRunnerInput ||
		local.StoresFinalResponsePayload {
		t.Fatalf("prompt runner activation must stay closed without explicit permission decision: %#v", got)
	}
}

func TestSessionPromptNoOpRunnerPermissionWaitBlocksUntilResumeConfirmed(t *testing.T) {
	runner := &recordingPromptRunner{delegate: NewACPNoOpPromptRunner()}
	srv := NewServer("test", WithACPPromptRunnerActivation(ACPPromptRunnerActivationConfig{
		Runner:                  runner,
		NoOpEnabled:             true,
		OperatorConfirmed:       true,
		RequirePermissionResume: true,
		PermissionDecision:      PermissionOutcomeSelected,
	}))
	sessionID := createSessionForTest(t, srv)

	messages, ok := srv.HandleLineMessages([]byte(`{"jsonrpc":"2.0","id":"prompt-wait","method":"session/prompt","params":{"sessionId":"` + sessionID + `","prompt":[{"type":"text","text":"safe prompt with sk-testsecret123456789"}]}}`))
	if !ok {
		t.Fatal("expected session/prompt messages")
	}
	if runner.calls != 0 {
		t.Fatalf("runner calls = %d, want 0 before permission resume confirmation", runner.calls)
	}
	if len(messages) != 3 {
		t.Fatalf("messages = %#v, want pending update, permission wait update, and prompt response", messages)
	}
	waitUpdate, ok := messages[1].(SessionUpdateNotification)
	if !ok {
		t.Fatalf("second message = %#v, want permission wait update", messages[1])
	}
	waitMeta := waitUpdate.Params.Meta["alaric.local"]
	if waitUpdate.Params.SessionID != sessionID ||
		waitUpdate.Params.Update.SessionUpdate != SessionUpdatePlan ||
		waitMeta.Mode != "prompt_runner_permission_wait_update" ||
		len(waitUpdate.Params.Update.Entries) != 2 {
		t.Fatalf("unexpected permission wait update: %#v", waitUpdate)
	}
	for _, entry := range waitUpdate.Params.Update.Entries {
		if entry.Status != PlanEntryStatusCompleted ||
			entry.Content == "" ||
			strings.Contains(entry.Content, "sk-testsecret") ||
			strings.Contains(entry.Content, "safe prompt with") {
			t.Fatalf("permission wait entry must be completed and safe: %#v", entry)
		}
	}
	resp, ok := messages[2].(Response)
	if !ok {
		t.Fatalf("third message = %#v, want response", messages[2])
	}
	if resp.Error != nil {
		t.Fatalf("unexpected session/prompt error: %#v", resp.Error)
	}
	got := decodePromptResponse(t, resp.Result)
	local := got.Meta["alaric.local"]
	if got.StopReason != StopReasonRefusal ||
		local.Mode != "prompt_runner_permission_wait_required" ||
		!local.LocalConfirmationRequired ||
		!local.PendingResponseFlushed ||
		local.PendingUpdatesFlushed != 2 ||
		local.ExecutesPrompt ||
		local.ExecutesTools ||
		local.WritesFiles ||
		local.CallsModelRunner ||
		local.CallsToolRunner ||
		local.StartsModelRunner ||
		local.StartsToolRunner ||
		local.ClientPermissionRequestSent ||
		local.PermissionWireWaitsForClientResponse ||
		local.StoresRunnerInput ||
		local.StoresPermissionWirePayload ||
		local.StoresFinalResponsePayload {
		t.Fatalf("permission wait must stay local and non-executing: %#v", local)
	}
	body, err := json.Marshal(messages)
	if err != nil {
		t.Fatalf("marshal permission wait messages: %v", err)
	}
	for _, forbidden := range []string{"sk-testsecret", "safe prompt with", "runner input", "runner output", "tool output"} {
		if strings.Contains(string(body), forbidden) {
			t.Fatalf("permission wait leaked forbidden content %q: %s", forbidden, body)
		}
	}
}

func TestSessionPromptNoOpRunnerPermissionResumeContinuesToRunner(t *testing.T) {
	runner := &recordingPromptRunner{delegate: NewACPNoOpPromptRunner()}
	srv := NewServer("test", WithACPPromptRunnerActivation(ACPPromptRunnerActivationConfig{
		Runner:                    runner,
		NoOpEnabled:               true,
		OperatorConfirmed:         true,
		RequirePermissionResume:   true,
		PermissionResumeConfirmed: true,
		PermissionDecision:        PermissionOutcomeSelected,
	}))
	sessionID := createSessionForTest(t, srv)

	messages, ok := srv.HandleLineMessages([]byte(`{"jsonrpc":"2.0","id":"prompt-resume","method":"session/prompt","params":{"sessionId":"` + sessionID + `","prompt":[{"type":"text","text":"do work"}]}}`))
	if !ok {
		t.Fatal("expected session/prompt messages")
	}
	if runner.calls != 1 {
		t.Fatalf("runner calls = %d, want 1 after permission resume confirmation", runner.calls)
	}
	if !runner.lastRequest.PermissionResumeRequired ||
		!runner.lastRequest.PermissionResumeConfirmed ||
		runner.lastRequest.PermissionDecision != PermissionOutcomeSelected ||
		runner.lastRequest.SessionID != sessionID {
		t.Fatalf("runner request did not preserve permission resume gate: %#v", runner.lastRequest)
	}
	if len(messages) != 3 {
		t.Fatalf("messages = %#v, want pending update, lifecycle update, and prompt response", messages)
	}
	lifecycleUpdate, ok := messages[1].(SessionUpdateNotification)
	if !ok {
		t.Fatalf("second message = %#v, want no-op lifecycle update", messages[1])
	}
	lifecycleMeta := lifecycleUpdate.Params.Meta["alaric.local"]
	if lifecycleMeta.Mode != "prompt_runner_noop_lifecycle_update" {
		t.Fatalf("unexpected lifecycle update: %#v", lifecycleUpdate)
	}
	resp, ok := messages[2].(Response)
	if !ok {
		t.Fatalf("third message = %#v, want response", messages[2])
	}
	if resp.Error != nil {
		t.Fatalf("unexpected session/prompt error: %#v", resp.Error)
	}
	got := decodePromptResponse(t, resp.Result)
	local := got.Meta["alaric.local"]
	if got.StopReason != StopReasonEndTurn ||
		local.Mode != "noop_runner_completed" ||
		!local.PendingResponseFlushed ||
		local.PendingUpdatesFlushed != 2 ||
		local.ExecutesPrompt ||
		local.ExecutesTools ||
		local.WritesFiles ||
		local.CallsModelRunner ||
		local.CallsToolRunner ||
		local.StoresRunnerInput ||
		local.StoresFinalResponsePayload {
		t.Fatalf("permission resume should continue only to safe no-op runner: %#v", got)
	}
}

func TestSessionPromptExplicitNoOpRunnerMapsDeniedAndErrorOutcomes(t *testing.T) {
	tests := []struct {
		name             string
		config           ACPPromptRunnerActivationConfig
		wantStopReason   string
		wantMode         string
		wantPromptClosed bool
	}{
		{
			name: "permission denied",
			config: ACPPromptRunnerActivationConfig{
				Runner:             NewACPNoOpPromptRunner(),
				NoOpEnabled:        true,
				OperatorConfirmed:  true,
				PermissionDecision: "deny",
			},
			wantStopReason: StopReasonRefusal,
			wantMode:       "noop_runner_permission_denied",
		},
		{
			name: "runner error",
			config: ACPPromptRunnerActivationConfig{
				Runner:             NewACPNoOpPromptRunner(),
				NoOpEnabled:        true,
				OperatorConfirmed:  true,
				PermissionDecision: PermissionOutcomeSelected,
				ForceRunnerError:   true,
			},
			wantStopReason: StopReasonError,
			wantMode:       "noop_runner_error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := NewServer("test", WithACPPromptRunnerActivation(tt.config))
			sessionID := createSessionForTest(t, srv)
			resp, ok := srv.HandleLine([]byte(`{"jsonrpc":"2.0","id":"prompt-outcome","method":"session/prompt","params":{"sessionId":"` + sessionID + `","prompt":[{"type":"text","text":"do work"}]}}`))
			if !ok {
				t.Fatal("expected session/prompt response")
			}
			if resp.Error != nil {
				t.Fatalf("unexpected session/prompt error: %#v", resp.Error)
			}
			got := decodePromptResponse(t, resp.Result)
			local := got.Meta["alaric.local"]
			if got.StopReason != tt.wantStopReason ||
				local.Mode != tt.wantMode ||
				!local.PendingResponseFlushed ||
				local.PendingUpdatesFlushed != 2 ||
				local.ExecutesPrompt ||
				local.ExecutesTools ||
				local.WritesFiles ||
				local.CallsModelRunner ||
				local.CallsToolRunner ||
				local.StoresRunnerInput ||
				local.StoresFinalResponsePayload {
				t.Fatalf("unexpected explicit no-op outcome: %#v", got)
			}
		})
	}
}

func TestSessionPromptReturnsCancelledForCancelledSession(t *testing.T) {
	srv := NewServer("test")
	sessionID := createSessionForTest(t, srv)
	_, ok := srv.HandleLine(sessionCancelNotificationLine(t, sessionID))
	if ok {
		t.Fatal("session/cancel notification should not produce a response")
	}

	resp, ok := srv.HandleLine([]byte(`{"jsonrpc":"2.0","id":"prompt-cancelled","method":"session/prompt","params":{"sessionId":"` + sessionID + `","prompt":[]}}`))
	if !ok {
		t.Fatal("expected session/prompt response")
	}
	if resp.Error != nil {
		t.Fatalf("unexpected session/prompt error: %#v", resp.Error)
	}
	got := decodePromptResponse(t, resp.Result)
	if got.StopReason != StopReasonCancelled {
		t.Fatalf("stopReason = %q, want cancelled", got.StopReason)
	}
	local := got.Meta["alaric.local"]
	if local.Mode != "prompt_cancelled_before_execution" || local.ExecutesPrompt || local.ExecutesTools || local.WritesFiles {
		t.Fatalf("unexpected cancelled prompt meta: %#v", local)
	}
	if !local.RunCancelled || local.PendingUpdatesFlushed != 2 || !local.PendingResponseFlushed ||
		local.CancelLifecycleMode != "non_executing_cancel_lifecycle_bridge" ||
		!local.CancelLifecycleReady ||
		!local.CancelRequestRecorded ||
		!local.ActiveRunCancellationRecorded ||
		!local.PendingUpdateFlushReady ||
		!local.CancelledStopReasonBridge ||
		local.InvokesAbortEndpoint ||
		local.SendsProcessSignal ||
		local.ExecutesRunCancellation ||
		local.StoresCancelRequestPayload {
		t.Fatalf("cancelled prompt should flush registry and cancel updates: %#v", local)
	}
}

func TestSessionPromptRejectsMissingPromptArray(t *testing.T) {
	srv := NewServer("test")
	sessionID := createSessionForTest(t, srv)
	for _, line := range []string{
		`{"jsonrpc":"2.0","id":"prompt-missing","method":"session/prompt","params":{"sessionId":"` + sessionID + `"}}`,
		`{"jsonrpc":"2.0","id":"prompt-object","method":"session/prompt","params":{"sessionId":"` + sessionID + `","prompt":{"type":"text","text":"not an array"}}}`,
		`{"jsonrpc":"2.0","id":"prompt-null","method":"session/prompt","params":{"sessionId":"` + sessionID + `","prompt":null}}`,
	} {
		resp, ok := srv.HandleLine([]byte(line))
		if !ok {
			t.Fatalf("expected response for %s", line)
		}
		if resp.Error == nil || resp.Error.Code != ErrorInvalidParams {
			t.Fatalf("error = %#v, want invalid params for %s", resp.Error, line)
		}
	}
	if srv.sessionCount() != 1 {
		t.Fatalf("session count = %d, want 1", srv.sessionCount())
	}
}

func TestSessionPromptServeFlushesRunUpdateBeforeRefusal(t *testing.T) {
	srv := NewServer("test")
	cwd := t.TempDir()
	var out bytes.Buffer
	input := strings.NewReader(
		string(sessionNewRequestLine(t, "session-1", map[string]any{"cwd": cwd, "mcpServers": []any{}})) + "\n" +
			`{"jsonrpc":"2.0","id":"prompt-after-session","method":"session/prompt","params":{"sessionId":"alaric-acp-session-000001","prompt":[{"type":"text","text":"do work with sk-testsecret123456789"}]}}` + "\n",
	)
	if err := srv.Serve(input, &out); err != nil {
		t.Fatalf("Serve: %v", err)
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 3 {
		t.Fatalf("stdout lines = %#v, want session/new response, session/update notification, and prompt response", lines)
	}
	update := decodeSessionUpdateNotification(t, []byte(lines[1]))
	if update.Method != MethodSessionUpdate || update.Params.SessionID != "alaric-acp-session-000001" {
		t.Fatalf("unexpected update notification: %#v", update)
	}
	if update.Params.Update.SessionUpdate != SessionUpdatePlan || len(update.Params.Update.Entries) != 2 {
		t.Fatalf("unexpected update payload: %#v", update.Params.Update)
	}
	entry := update.Params.Update.Entries[0]
	if entry.Status != PlanEntryStatusInProgress || strings.Contains(entry.Content, "sk-testsecret") {
		t.Fatalf("unsafe prompt run update entry: %#v", entry)
	}
	boundaryEntry := update.Params.Update.Entries[1]
	if boundaryEntry.Status != PlanEntryStatusInProgress || !strings.Contains(boundaryEntry.Content, "permission bridge") {
		t.Fatalf("missing permission boundary update entry: %#v", boundaryEntry)
	}
	local := update.Params.Meta["alaric.local"]
	if local.Mode != "prompt_run_registry_pending_update" ||
		local.RunRegistryMode != "non_executing_run_registry" ||
		!strings.HasPrefix(local.RunID, "alaric-acp-run-") ||
		local.PermissionBridgeMode != "non_executing_permission_bridge" ||
		local.ToolBoundaryMode != "non_executing_tool_boundary" ||
		local.RunnerPreflightMode != "non_executing_runner_preflight" ||
		local.RunnerConnectorMode != "non_executing_runner_connector_preflight" ||
		local.AgentMessageStreamMode != "non_executing_agent_message_redaction" ||
		local.ContentMappingMode != "non_executing_content_mapping_gate" ||
		local.CancelLifecycleMode != "non_executing_cancel_lifecycle_bridge" ||
		local.UpdateEmitterMode != "non_executing_update_emitter" ||
		local.AuditSinkMode != "non_executing_audit_sink" ||
		local.ConfirmationBrokerMode != "non_executing_confirmation_broker" ||
		local.PermissionRequestLifecycleMode != "non_executing_request_permission_lifecycle" ||
		local.PermissionWireMode != "non_executing_client_permission_wire" ||
		local.ExecutionHandoffMode != "non_executing_execution_handoff_dry_run" ||
		local.ModelRunnerContractMode != "non_executing_model_runner_contract_fixture" ||
		local.ToolRunnerContractMode != "non_executing_tool_runner_contract_fixture" ||
		local.RunnerEventStreamMode != "non_executing_runner_event_stream_fixture" ||
		local.StopReasonMappingMode != "non_executing_stop_reason_mapping_fixture" ||
		local.FinalResponseEnvelopeMode != "non_executing_final_response_envelope_fixture" ||
		local.RunnerExecutionDryRunMode != "non_executing_runner_execution_dry_run_coordinator" ||
		local.PromptRunnerActivationMode != "non_executing_prompt_runner_activation_gate" ||
		local.PromptRunnerActivationAuditMode != "non_executing_prompt_runner_activation_audit_trail" ||
		local.PromptRunnerActivationKillSwitchBindingMode != "non_executing_prompt_runner_activation_kill_switch_binding" ||
		local.PromptRunnerActivationReadinessMatrixMode != "non_executing_prompt_runner_activation_readiness_matrix" ||
		local.PromptRunnerActivationDryRunUnlockPolicyMode != "non_executing_prompt_runner_activation_dry_run_unlock_policy" ||
		local.PromptRunnerActivationImplementationEntryMode != "non_executing_prompt_runner_activation_implementation_entry" ||
		local.PromptRunnerNoOpActivationHarnessMode != "non_executing_prompt_runner_noop_activation_harness" ||
		local.PromptRunnerNoOpEventUpdateBridgeMode != "non_executing_prompt_runner_noop_event_update_bridge" ||
		!local.PendingResponse ||
		local.PermissionRequestCount != 0 ||
		local.PendingPermissionRequestCount != 0 ||
		local.RunnerPreflightReady ||
		!local.RunnerPreflightBlocksExecution ||
		local.RunnerPreflightBlockedReasonCount != 56 ||
		local.RunnerPreflightEventMappingCount != 9 ||
		!local.RunnerConnectorReady ||
		!local.ModelRunnerConnectorSkeleton ||
		!local.ToolRunnerConnectorSkeleton ||
		!local.RunnerInputBoundaryReady ||
		!local.ModelRunnerDryRunReady ||
		!local.ToolRunnerDryRunReady ||
		local.RunnerDryRunBlockedReasonCount != 3 ||
		local.RunnerConnectorSummaryCount != 1 ||
		local.ModelRunnerConnected ||
		local.ToolRunnerConnected ||
		local.CallsModelRunner ||
		local.CallsToolRunner ||
		!local.AgentMessageStreamReady ||
		!local.AgentMessageChunkSkeleton ||
		!local.AgentMessageContentBlocked ||
		!local.AgentMessageForbiddenContentGate ||
		local.AgentMessageBlockedReasonCount != 3 ||
		local.AgentMessageRedactedChunkCount != 0 ||
		local.EmitsAgentMessageContent ||
		!local.DiffTerminalMappingReady ||
		!local.DiffContentMappingSkeleton ||
		!local.TerminalContentMappingSkeleton ||
		!local.DiffContentBlocked ||
		!local.TerminalContentBlocked ||
		!local.ContentMappingForbiddenContentGate ||
		local.ContentMappingBlockedReasonCount != 3 ||
		local.ContentMappingSummaryCount != 0 ||
		local.EmitsDiffContent ||
		local.EmitsTerminalContent ||
		!local.CancelLifecycleReady ||
		local.CancelRequestRecorded ||
		local.ActiveRunCancellationRecorded ||
		!local.PendingUpdateFlushReady ||
		!local.CancelledStopReasonBridge ||
		!local.CancelPendingPermissionRequests ||
		local.CancelLifecycleBlockedReasonCount != 0 ||
		local.CancelLifecycleSummaryCount != 0 ||
		local.InvokesAbortEndpoint ||
		local.SendsProcessSignal ||
		local.ExecutesRunCancellation ||
		!local.LocalDenyPriority ||
		!local.ExternalApprovalCannotBypassLocalPolicy ||
		local.ClientPermissionRequestEnabled ||
		local.ClientPermissionRequestSent ||
		!local.PendingPermissionRequestRegistry ||
		!local.PermissionRequestAskStateRecorded ||
		!local.PermissionRequestSelectedStateRecorded ||
		!local.PermissionRequestCancelledStateRecorded ||
		!local.PermissionRequestCancelLinked ||
		!local.ClientPermissionWireReady ||
		!local.ClientPermissionRequestWireSkeleton ||
		!local.ClientPermissionResponseWireSkeleton ||
		local.PermissionWireRequestRecorded ||
		local.PermissionWireResponseMapped ||
		!local.PermissionWireSelectedOutcomeMapped ||
		!local.PermissionWireCancelledOutcomeMapped ||
		!local.PermissionWireOptionIDBoundaryReady ||
		local.PermissionWireDispatchesClientRequest ||
		local.PermissionWireWaitsForClientResponse ||
		local.ClientPermissionResponseReceived ||
		local.PermissionWireBlockedReasonCount != 3 ||
		local.PermissionWireSummaryCount != 0 ||
		!local.ExecutionHandoffReady ||
		!local.ExecutionHandoffDryRunSkeleton ||
		!local.RunnerHandoffPlanReady ||
		!local.ModelExecutionHandoffReady ||
		!local.ToolExecutionHandoffReady ||
		!local.ExecutionBudgetBoundaryReady ||
		!local.ExecutionCancelBoundaryReady ||
		!local.ExecutionPermissionBoundaryReady ||
		local.ExecutionHandoffBlockedReasonCount != 3 ||
		local.ExecutionHandoffSummaryCount != 1 ||
		local.StartsModelRunner ||
		local.StartsToolRunner ||
		local.ModelExecutionStartEnabled ||
		local.ToolExecutionStartEnabled ||
		!local.ModelRunnerContractReady ||
		!local.ModelRunnerContractFixtureSkeleton ||
		!local.ModelRunnerInputContractReady ||
		!local.ModelRunnerOutputContractReady ||
		!local.ModelRunnerEventMappingReady ||
		!local.ModelRunnerBudgetBoundaryReady ||
		!local.ModelRunnerCancelBoundaryReady ||
		local.ModelRunnerContractBlockedReasonCount != 3 ||
		local.ModelRunnerContractSummaryCount != 1 ||
		local.ModelRunnerContractInvokesModel ||
		local.EmitsModelOutputContent ||
		!local.ToolRunnerContractReady ||
		!local.ToolRunnerContractFixtureSkeleton ||
		!local.ToolRunnerInputContractReady ||
		!local.ToolRunnerOutputContractReady ||
		!local.ToolRunnerEventMappingReady ||
		!local.ToolRunnerPermissionBoundaryReady ||
		!local.ToolRunnerCancelBoundaryReady ||
		local.ToolRunnerContractBlockedReasonCount != 3 ||
		local.ToolRunnerContractSummaryCount != 1 ||
		local.ToolRunnerContractInvokesTool ||
		local.EmitsToolOutputContent ||
		!local.RunnerEventStreamReady ||
		!local.RunnerEventStreamFixtureSkeleton ||
		!local.RunnerEventSequenceBoundaryReady ||
		!local.RunnerEventCancelBoundaryReady ||
		!local.RunnerEventModelMappingReady ||
		!local.RunnerEventToolMappingReady ||
		!local.RunnerEventUpdateMappingReady ||
		local.RunnerEventStreamBlockedReasonCount != 3 ||
		local.RunnerEventStreamSummaryCount != 1 ||
		local.RunnerEventStreamConsumesEvents ||
		local.EmitsRunnerEventContent ||
		!local.StopReasonMappingReady ||
		!local.StopReasonMappingFixtureSkeleton ||
		!local.StopReasonEndTurnReady ||
		!local.StopReasonRefusalReady ||
		!local.StopReasonCancelledReady ||
		!local.StopReasonMaxTokensReady ||
		!local.StopReasonMaxTurnRequestsReady ||
		!local.StopReasonErrorMappingReady ||
		local.StopReasonMappingBlockedReasonCount != 3 ||
		local.StopReasonMappingSummaryCount != 1 ||
		local.StopReasonMappingEndsPromptTurn ||
		local.StopReasonMappingConsumesRunnerCompletion ||
		local.EmitsStopReasonContent ||
		!local.FinalResponseEnvelopeReady ||
		!local.FinalResponseEnvelopeFixtureSkeleton ||
		!local.FinalResponsePendingFlushReady ||
		!local.FinalResponseStopReasonReady ||
		!local.FinalResponseMetaEnvelopeReady ||
		!local.FinalResponseUpdateFlushReady ||
		!local.FinalResponseCancelMappingReady ||
		local.FinalResponseEnvelopeBlockedReasonCount != 3 ||
		local.FinalResponseEnvelopeSummaryCount != 1 ||
		local.FinalResponseEnvelopeConsumesRunnerResult ||
		local.FinalResponseEnvelopeCompletesPrompt ||
		local.EmitsFinalResponseContent ||
		!local.RunnerExecutionDryRunReady ||
		!local.RunnerExecutionDryRunCoordinatorSkeleton ||
		!local.RunnerExecutionConnectorReady ||
		!local.RunnerExecutionHandoffReady ||
		!local.RunnerExecutionEventStreamReady ||
		!local.RunnerExecutionStopReasonReady ||
		!local.RunnerExecutionFinalResponseReady ||
		local.RunnerExecutionBlockedReasonCount != 4 ||
		local.RunnerExecutionSummaryCount != 1 ||
		local.RunnerExecutionDryRunCallsRunner ||
		local.RunnerExecutionDryRunConsumesEvents ||
		local.RunnerExecutionDryRunCompletesPrompt ||
		local.EmitsRunnerExecutionContent ||
		!local.PromptRunnerActivationGateReady ||
		!local.PromptRunnerActivationGateSkeleton ||
		!local.PromptRunnerActivationDryRunReady ||
		local.PromptRunnerActivationSwitchEnabled ||
		local.PromptRunnerActivationModelRunnerEnabled ||
		local.PromptRunnerActivationToolRunnerEnabled ||
		local.PromptRunnerActivationAllowed ||
		local.PromptRunnerActivationBlockedReasonCount != 4 ||
		local.PromptRunnerActivationSummaryCount != 1 ||
		local.PromptRunnerActivationStartsRunner ||
		local.PromptRunnerActivationPassesControlToRunner ||
		local.EmitsPromptRunnerActivationContent ||
		!local.PromptRunnerActivationAuditTrailReady ||
		!local.PromptRunnerActivationAuditTrailSkeleton ||
		!local.PromptRunnerActivationDecisionRecorded ||
		!local.PromptRunnerActivationKillSwitchRecorded ||
		!local.PromptRunnerActivationBlockedSummaryRecorded ||
		local.PromptRunnerActivationAuditBlockedReasonCount != 3 ||
		local.PromptRunnerActivationAuditSummaryCount != 1 ||
		local.PromptRunnerActivationAuditWritesExternal ||
		local.PromptRunnerActivationAuditStartsRunner ||
		local.EmitsPromptRunnerActivationAuditContent ||
		!local.PromptRunnerActivationReadinessMatrixReady ||
		!local.PromptRunnerActivationReadinessMatrixSkeleton ||
		!local.PromptRunnerActivationReadinessMatrixEvaluatesKillSwitch ||
		!local.PromptRunnerActivationReadinessMatrixEvaluatesActivation ||
		!local.PromptRunnerActivationReadinessMatrixEvaluatesModelRunner ||
		!local.PromptRunnerActivationReadinessMatrixEvaluatesToolRunner ||
		local.PromptRunnerActivationReadinessMatrixKillSwitchDisengaged ||
		local.PromptRunnerActivationReadinessMatrixActivationGateOpen ||
		local.PromptRunnerActivationReadinessMatrixModelRunnerEnabled ||
		local.PromptRunnerActivationReadinessMatrixToolRunnerEnabled ||
		local.PromptRunnerActivationReadinessMatrixAllowsActivation ||
		!local.PromptRunnerActivationReadinessMatrixBlocksActivation ||
		local.PromptRunnerActivationReadinessMatrixBlockedReasonCount != 4 ||
		local.PromptRunnerActivationReadinessMatrixRowCount != 4 ||
		local.PromptRunnerActivationReadinessMatrixSummaryCount != 1 ||
		local.PromptRunnerActivationReadinessMatrixStartsRunner ||
		local.PromptRunnerActivationReadinessMatrixPassesControl ||
		local.EmitsPromptRunnerActivationReadinessMatrixContent ||
		!local.PromptRunnerActivationDryRunUnlockPolicyReady ||
		!local.PromptRunnerActivationDryRunUnlockPolicySkeleton ||
		!local.PromptRunnerActivationDryRunUnlockPolicyEvaluatesReadinessMatrix ||
		!local.PromptRunnerActivationDryRunUnlockPolicyEvaluatesUnlockSwitch ||
		!local.PromptRunnerActivationDryRunUnlockPolicyEvaluatesRollbackSwitch ||
		local.PromptRunnerActivationDryRunUnlockPolicyMatrixAllowsActivation ||
		local.PromptRunnerActivationDryRunUnlockPolicyDryRunUnlockSwitchEnabled ||
		local.PromptRunnerActivationDryRunUnlockPolicyRollbackSwitchEnabled ||
		local.PromptRunnerActivationDryRunUnlockPolicyAllowsDryRunUnlock ||
		!local.PromptRunnerActivationDryRunUnlockPolicyBlocksDryRunUnlock ||
		local.PromptRunnerActivationDryRunUnlockPolicyBlockedReasonCount != 3 ||
		local.PromptRunnerActivationDryRunUnlockPolicyCheckCount != 3 ||
		local.PromptRunnerActivationDryRunUnlockPolicySummaryCount != 1 ||
		local.PromptRunnerActivationDryRunUnlockPolicyStartsRunner ||
		local.PromptRunnerActivationDryRunUnlockPolicyPassesControl ||
		local.EmitsPromptRunnerActivationDryRunUnlockPolicyContent ||
		local.PromptRunnerNoOpActivationHarnessReady ||
		!local.PromptRunnerNoOpActivationHarnessSkeleton ||
		local.PromptRunnerNoOpActivationHarnessAllowed ||
		local.PromptRunnerNoOpActivationHarnessMethodCallable ||
		!local.PromptRunnerNoOpActivationHarnessEvaluatesImplementationEntry ||
		local.PromptRunnerNoOpActivationHarnessImplementationEntryReady ||
		local.PromptRunnerNoOpActivationHarnessSwitchEnabled ||
		local.PromptRunnerNoOpActivationHarnessAdapterWiringReady ||
		local.PromptRunnerNoOpActivationHarnessRollbackBindingReady ||
		local.PromptRunnerNoOpActivationHarnessAuditBindingReady ||
		local.PromptRunnerNoOpActivationHarnessUpdateBindingReady ||
		local.PromptRunnerNoOpActivationHarnessCancelBindingReady ||
		local.PromptRunnerNoOpActivationHarnessPermissionBoundaryReady ||
		local.PromptRunnerNoOpActivationHarnessResultEnvelopeReady ||
		local.PromptRunnerNoOpActivationHarnessCompletionPolicyReady ||
		!local.PromptRunnerNoOpActivationHarnessNoStorePolicyReady ||
		local.PromptRunnerNoOpActivationHarnessBlockedReasonCount != 10 ||
		local.PromptRunnerNoOpActivationHarnessCheckCount != 23 ||
		local.PromptRunnerNoOpActivationHarnessSummaryCount != 1 ||
		local.PromptRunnerNoOpActivationHarnessStartsRunner ||
		local.PromptRunnerNoOpActivationHarnessPassesControl ||
		local.PromptRunnerNoOpActivationHarnessCallsModelRunner ||
		local.PromptRunnerNoOpActivationHarnessCallsToolRunner ||
		local.PromptRunnerNoOpActivationHarnessStartsModelRunner ||
		local.PromptRunnerNoOpActivationHarnessStartsToolRunner ||
		local.EmitsPromptRunnerNoOpActivationHarnessContent ||
		local.ToolKindClassificationCount != len(KnownACPToolKinds()) ||
		!local.ToolStatusUpdateSkeleton ||
		!local.UsageUpdateSkeleton ||
		!local.SessionInfoUpdateSkeleton ||
		!local.ToolResultSummarySkeleton ||
		!local.RawInputOutputBlocked ||
		!local.ToolContentBlocked ||
		!local.AuditSummarySkeleton ||
		!local.AuditMethodRecorded ||
		!local.AuditRunIDRecorded ||
		!local.AuditToolKindRecorded ||
		!local.AuditDecisionRecorded ||
		!local.AuditStopReasonRecorded ||
		!local.AuditCountsRecorded ||
		!local.AuditErrorClassRecorded ||
		!local.ConfirmationAskStateRecorded ||
		!local.ConfirmationSelectedStateRecorded ||
		!local.ConfirmationCancelledStateRecorded ||
		!local.LocalPolicyAuthoritative ||
		!local.ExternalSelectedRequiresLocalConfirm ||
		!local.ConfirmationAuditLinked ||
		local.ClientCallable ||
		local.ExecutesTools ||
		local.WritesFiles ||
		local.StoresPromptContent ||
		local.StoresMessageBody ||
		local.StoresEventData ||
		local.StoresAuditInput ||
		local.StoresRunnerInput ||
		local.StoresModelInput ||
		local.StoresToolInput ||
		local.StoresAgentMessageContent ||
		local.StoresEventMappingContent ||
		local.StoresPermissionRequestPayload ||
		local.StoresPermissionOptionNames ||
		local.StoresPermissionWirePayload ||
		local.StoresPermissionWireResponse ||
		local.StoresExecutionHandoffPayload ||
		local.StoresExecutionBudget ||
		local.StoresModelRunnerRequest ||
		local.StoresModelRunnerResponse ||
		local.StoresModelRunnerEventPayload ||
		local.StoresToolRunnerRequest ||
		local.StoresToolRunnerResponse ||
		local.StoresToolRunnerEventPayload ||
		local.StoresRunnerEventPayload ||
		local.StoresStopReasonPayload ||
		local.StoresFinalResponsePayload ||
		local.StoresRunnerExecutionPayload ||
		local.StoresPromptRunnerActivationPayload ||
		local.StoresPromptRunnerActivationAuditPayload ||
		local.StoresPromptRunnerActivationKillSwitchBindingPayload ||
		local.StoresPromptRunnerActivationReadinessMatrixPayload ||
		local.StoresPromptRunnerActivationDryRunUnlockPolicyPayload ||
		local.StoresPromptRunnerActivationImplementationEntryPayload ||
		local.StoresPromptRunnerNoOpActivationHarnessPayload ||
		local.StoresPromptRunnerNoOpEventUpdateBridgePayload ||
		local.StoresPromptRunnerNoOpResponseFlushBridgePayload ||
		local.StoresPromptRunnerRealRunReadinessReviewPayload ||
		local.StoresPromptRunnerRealRunActivationRehearsalGatePayload ||
		local.StoresPromptRunnerOperatorEnablementChecklistPayload ||
		local.StoresPromptRunnerControlledActivationEntryPayload ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportPayload ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportReviewPayload ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportPublishPayload ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePayload ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewPayload ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishPayload ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewPayload ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizePayload ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalPayload ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewPayload ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalPayload ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpPayload ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationPayload ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpPayload ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalPayload ||
		local.StoresCancelRequestPayload ||
		local.StoresToolOutput ||
		local.StoresRawInput ||
		local.StoresRawOutput ||
		local.StoresUsageCost ||
		local.StoresDiffContent ||
		local.StoresFileContent ||
		local.StoresStdoutStderr {
		t.Fatalf("unexpected update meta: %#v", local)
	}
	assertSessionUpdateNoOpEventUpdateBridgeBlocked(t, local)
	assertSessionUpdateNoOpResponseFlushBridgeBlocked(t, local)
	assertSessionUpdateRealRunReadinessReviewBlocked(t, local)
	assertSessionUpdateRealRunActivationRehearsalGateBlocked(t, local)
	assertSessionUpdateOperatorEnablementChecklistBlocked(t, local)
	assertSessionUpdateControlledActivationEntryBlocked(t, local)
	assertSessionUpdateAdapterWiringProofBlocked(t, local)
	assertSessionUpdateAdapterInvocationQuarantineBlocked(t, local)
	assertSessionUpdateAdapterResultQuarantineBlocked(t, local)
	assertSessionUpdateResponseDispatchQuarantineBlocked(t, local)
	assertSessionUpdatePromptTurnCompletionQuarantineBlocked(t, local)
	assertSessionUpdatePromptTurnFinalResponseHandoffBlocked(t, local)
	assertSessionUpdatePromptTurnResponseCommitQuarantineBlocked(t, local)
	assertSessionUpdatePromptTurnTerminalResponseDeliveryBlocked(t, local)
	assertSessionUpdatePromptTurnCompletionStateCommitBlocked(t, local)
	assertSessionUpdatePromptTurnLifecycleCloseBlocked(t, local)
	assertSessionUpdatePromptTurnRunRegistryFinalizerBlocked(t, local)
	assertSessionUpdatePromptTurnRunRegistryCloseCommitBlocked(t, local)
	assertSessionUpdatePromptTurnRunRegistryCleanupAuditBlocked(t, local)
	assertSessionUpdatePromptTurnRunRegistryRetentionPolicyBlocked(t, local)
	assertSessionUpdatePromptTurnRunRegistryRetentionExpiryReviewBlocked(t, local)
	assertSessionUpdatePromptTurnRunRegistryRetentionPurgeRehearsalBlocked(t, local)
	assertSessionUpdatePromptTurnRunRegistryRetentionPurgeCommitBlocked(t, local)
	assertSessionUpdatePromptTurnRunRegistryRetentionPurgeAuditTrailBlocked(t, local)
	assertSessionUpdatePromptTurnRunRegistryRetentionPurgeAuditExportBlocked(t, local)
	assertSessionUpdatePromptTurnRunRegistryRetentionPurgeAuditExportReviewBlocked(t, local)
	assertSessionUpdatePromptTurnRunRegistryRetentionPurgeAuditExportPublishBlocked(t, local)
	assertSessionUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchiveBlocked(t, local)
	assertSessionUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewBlocked(t, local)
	assertSessionUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishBlocked(t, local)
	assertSessionUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewBlocked(t, local)
	assertSessionUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeBlocked(t, local)
	assertSessionUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalBlocked(t, local)
	assertSessionUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewBlocked(t, local)
	assertSessionUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalBlocked(t, local)
	assertSessionUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpBlocked(t, local)
	assertSessionUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationBlocked(t, local)
	assertSessionUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpBlocked(t, local)
	assertSessionUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalBlocked(t, local)
	assertSessionUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewBlocked(t, local)
	assertSessionUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpBlocked(t, local)
	assertSessionUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalBlocked(t, local)
	assertSessionUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpBlocked(t, local)
	assertSessionUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalBlocked(t, local)
	assertSessionUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpBlocked(t, local)
	assertSessionUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalBlocked(t, local)
	assertSessionUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpBlocked(t, local)
	assertSessionUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalBlocked(t, local)
	assertSessionUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpBlocked(t, local)
	assertSessionUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalBlocked(t, local)
	assertSessionUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpBlocked(t, local)
	var promptResp Response
	if err := json.Unmarshal([]byte(lines[2]), &promptResp); err != nil {
		t.Fatalf("decode prompt response: %v\n%s", err, lines[2])
	}
	if promptResp.Error != nil {
		t.Fatalf("unexpected prompt error: %#v", promptResp.Error)
	}
	got := decodePromptResponse(t, promptResp.Result)
	if got.StopReason != StopReasonRefusal {
		t.Fatalf("stopReason = %q, want refusal", got.StopReason)
	}
	if strings.Contains(out.String(), "sk-testsecret") {
		t.Fatalf("stdout leaked prompt text: %s", out.String())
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

func TestSessionPromptRejectsConcurrentActiveRun(t *testing.T) {
	srv := NewServer("test")
	sessionID := createSessionForTest(t, srv)
	run, err := srv.beginPromptRun(sessionID, json.RawMessage(`"prompt-1"`))
	if err != nil {
		t.Fatalf("beginPromptRun: %v", err)
	}
	defer func() {
		_, _, _ = srv.finishPromptRun(sessionID, run.ID, StopReasonRefusal, "prompt_run_registry_non_executing_skeleton")
	}()

	resp, ok := srv.HandleLine([]byte(`{"jsonrpc":"2.0","id":"prompt-2","method":"session/prompt","params":{"sessionId":"` + sessionID + `","prompt":[]}}`))
	if !ok {
		t.Fatal("expected concurrent prompt response")
	}
	if resp.Error == nil || resp.Error.Code != ErrorInvalidParams || !strings.Contains(resp.Error.Message, "active prompt run") {
		t.Fatalf("error = %#v, want active prompt run invalid params", resp.Error)
	}
}

func TestACPCancelLifecycleBridgeBuildsSafeCancellationReport(t *testing.T) {
	report, err := NewACPCancelLifecycleBridge().Evaluate(ACPCancelLifecycleRequest{
		SessionID:                     "session-1",
		AdapterRunID:                  "run-1",
		Source:                        "session/cancel demo-secret sk-testsecret123456789",
		Cancelled:                     true,
		ActiveRun:                     true,
		PendingResponse:               true,
		PendingUpdateCount:            2,
		PendingPermissionRequestCount: 1,
	})
	if err != nil {
		t.Fatalf("Evaluate: %v", err)
	}
	if report.Mode != "non_executing_cancel_lifecycle_bridge" ||
		report.SessionID != "session-1" ||
		report.AdapterRunID != "run-1" ||
		report.Readiness != "skeleton_ready" ||
		!report.Ready ||
		!report.CancelLifecycleReady ||
		!report.CancelRequestRecorded ||
		!report.ActiveRunCancellationRecorded ||
		!report.PendingResponseBridge ||
		!report.PendingUpdateFlushReady ||
		!report.CancelledStopReasonBridge ||
		!report.CancelPendingPermissionRequests ||
		report.PendingUpdateCount != 2 ||
		report.PendingPermissionRequestCount != 1 ||
		report.CancelLifecycleSummaryCount != 1 ||
		len(report.BlockedReasons) != 0 ||
		report.InvokesAbortEndpoint ||
		report.SendsProcessSignal ||
		report.ExecutesRunCancellation ||
		!report.Redacted {
		t.Fatalf("unexpected cancel lifecycle report: %#v", report)
	}
	if report.ExecutesPrompt || report.ExecutesTools || report.WritesFiles ||
		report.StoresPromptContent || report.StoresMessageBody || report.StoresEventData ||
		report.StoresAuditInput || report.StoresRunnerInput || report.StoresPermissionRequestPayload ||
		report.StoresPermissionOptionNames || report.StoresCancelRequestPayload ||
		report.StoresToolOutput || report.StoresRawInput || report.StoresRawOutput ||
		report.StoresUsageCost || report.StoresDiffContent || report.StoresFileContent ||
		report.StoresStdoutStderr {
		t.Fatalf("cancel lifecycle report must stay non-executing and non-storing: %#v", report)
	}
	if !strings.Contains(report.SafeSummary, "cancel lifecycle skeleton ready") ||
		strings.Contains(report.SafeSummary, "demo-secret") ||
		strings.Contains(report.SafeSummary, "sk-testsecret") {
		t.Fatalf("unsafe cancel lifecycle summary: %q", report.SafeSummary)
	}

	srv := NewServer("test")
	sessionID := createSessionForTest(t, srv)
	run, err := srv.beginPromptRun(sessionID, json.RawMessage(`"prompt-1"`))
	if err != nil {
		t.Fatalf("beginPromptRun: %v", err)
	}
	report, err = srv.NewCancelLifecycleReport(ACPCancelLifecycleRequest{
		SessionID:    sessionID,
		AdapterRunID: run.ID,
	})
	if err != nil {
		t.Fatalf("NewCancelLifecycleReport: %v", err)
	}
	if !report.CancelLifecycleReady ||
		report.CancelRequestRecorded ||
		report.ActiveRunCancellationRecorded ||
		report.PendingUpdateCount != 1 ||
		report.CancelLifecycleSummaryCount != 0 ||
		report.InvokesAbortEndpoint ||
		report.SendsProcessSignal ||
		report.ExecutesRunCancellation {
		t.Fatalf("unexpected active non-cancelled report: %#v", report)
	}
	_, ok := srv.HandleLine(sessionCancelNotificationLine(t, sessionID))
	if ok {
		t.Fatal("session/cancel notification should not produce a response")
	}
	report, err = srv.NewCancelLifecycleReport(ACPCancelLifecycleRequest{
		SessionID:    sessionID,
		AdapterRunID: run.ID,
	})
	if err != nil {
		t.Fatalf("NewCancelLifecycleReport after cancel: %v", err)
	}
	if !report.CancelRequestRecorded ||
		!report.ActiveRunCancellationRecorded ||
		report.PendingUpdateCount != 2 ||
		report.CancelLifecycleSummaryCount != 1 ||
		report.InvokesAbortEndpoint ||
		report.SendsProcessSignal ||
		report.ExecutesRunCancellation {
		t.Fatalf("unexpected active cancelled report: %#v", report)
	}
	bodyBytes, err := json.Marshal(report)
	if err != nil {
		t.Fatalf("marshal cancel lifecycle report: %v", err)
	}
	body := string(bodyBytes)
	for _, forbidden := range []string{"demo-secret", "sk-testsecret", "rawInput", "rawOutput", "toolOutput", "stdout", "stderr"} {
		if strings.Contains(body, forbidden) {
			t.Fatalf("cancel lifecycle report leaked forbidden field/value %q: %s", forbidden, body)
		}
	}
	if _, err := srv.NewCancelLifecycleReport(ACPCancelLifecycleRequest{SessionID: "missing-session"}); err == nil {
		t.Fatal("expected unknown session error")
	}
	if _, err := srv.NewCancelLifecycleReport(ACPCancelLifecycleRequest{SessionID: sessionID, AdapterRunID: "other-run"}); err == nil {
		t.Fatal("expected adapter run mismatch error")
	}
	if _, err := NewACPCancelLifecycleBridge().Evaluate(ACPCancelLifecycleRequest{SessionID: "session-1", PendingUpdateCount: -1}); err == nil {
		t.Fatal("expected negative pending update count error")
	}
	if _, err := NewACPCancelLifecycleBridge().Evaluate(ACPCancelLifecycleRequest{SessionID: "session-1", PendingPermissionRequestCount: -1}); err == nil {
		t.Fatal("expected negative pending permission count error")
	}
	_, _, _ = srv.finishPromptRun(sessionID, run.ID, StopReasonRefusal, "prompt_run_registry_non_executing_skeleton")
}

func TestACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpReportsBlockedChecks(t *testing.T) {
	request := newPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpRequestForSession("session-secret", "run-secret")
	request.Source = MethodSessionPrompt
	request.StopReason = StopReasonRefusal
	request.ToolCallBudget = 1
	report, err := NewACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUp().Evaluate(request)
	if err != nil {
		t.Fatalf("Evaluate prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up: %v", err)
	}
	if report.Mode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up" ||
		report.Readiness != "prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_blocked" ||
		report.SafeSummary != "prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up fixture blocked" ||
		len(report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpChecks) != 65 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpMode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up" ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpReady ||
		!report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpSkeleton ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpAllowed ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpMethodCallable ||
		!report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpEvaluatesPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuation ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationReady ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpBlockedReasonCount != 7 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpCheckCount != 65 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpCallsAdapter ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpConsumesAdapterResult ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpStartsRunner ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFlushesPendingResponse ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpCompletesPrompt ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpDispatchesClientResponse ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpClosesRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpCleansRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpAppliesRetention ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpDeletesExpiredEntries ||
		report.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpContent ||
		report.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpPayload ||
		report.RunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationBlockedReasonCount != 7 ||
		report.RunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationCheckCount != 64 ||
		report.SessionID != "session-secret" ||
		report.AdapterRunID != "run-secret" ||
		report.ToolCallBudget != 1 {
		t.Fatalf("unexpected prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up report: %#v", report)
	}
	for _, reason := range []string{
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_continuation_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_switch_disabled",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_envelope_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_boundary_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_record_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_redaction_not_ready",
	} {
		if !containsString(report.BlockedReasons, reason) {
			t.Fatalf("prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up missing blocked reason %q: %#v", reason, report.BlockedReasons)
		}
	}

	readyReport, err := NewACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUp().Evaluate(newReadyPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpRequest())
	if err != nil {
		t.Fatalf("Evaluate prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up ready case: %v", err)
	}
	if readyReport.Readiness != "prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_ready" ||
		readyReport.SafeSummary != "prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up fixture ready" ||
		len(readyReport.BlockedReasons) != 0 ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpReady ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpAllowed ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationReady ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpNoStorePolicyReady ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpCallsAdapter ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpConsumesAdapterResult ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpStartsRunner ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpClosesRunRegistry ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpCleansRunRegistry ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpAppliesRetention ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpDeletesExpiredEntries ||
		readyReport.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpContent ||
		readyReport.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpPayload {
		t.Fatalf("unexpected ready prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up report: %#v", readyReport)
	}

	blockedRequest := newReadyPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpRequest()
	blockedRequest.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpPayloadStorageEnabled = true
	blockedReport, err := NewACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUp().Evaluate(blockedRequest)
	if err != nil {
		t.Fatalf("Evaluate prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up blocked case: %v", err)
	}
	blockedReasons := strings.Join(blockedReport.BlockedReasons, ",")
	if !strings.Contains(blockedReasons, "prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_no_store_policy_not_ready") ||
		!strings.Contains(blockedReasons, "prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_payload_storage_enabled") ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpAllowed ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpCallsAdapter ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpStartsRunner ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpClosesRunRegistry ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpCleansRunRegistry ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpAppliesRetention ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpDeletesExpiredEntries ||
		blockedReport.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpContent ||
		blockedReport.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpPayload {
		t.Fatalf("unexpected blocked prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up report: %#v", blockedReport)
	}

	negativeRequest := ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpRequest{}
	negativeRequest.ToolCallBudget = -1
	if _, err := NewACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUp().Evaluate(negativeRequest); err == nil || !strings.Contains(err.Error(), "counts must be non-negative") {
		t.Fatalf("expected negative tool call budget error, got %v", err)
	}

	srv := NewServer("test")
	sessionID := createSessionForTest(t, srv)
	if _, err := srv.NewPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpReport(newPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpRequestForSession("missing-session", "")); err == nil {
		t.Fatal("expected unknown session error")
	}
	if _, err := srv.NewPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpReport(newPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpRequestForSession(sessionID, "missing-run")); err == nil {
		t.Fatal("expected adapter run mismatch error")
	}
	run, err := srv.beginPromptRun(sessionID, json.RawMessage(`"prompt-1"`))
	if err != nil {
		t.Fatalf("beginPromptRun: %v", err)
	}
	defer func() {
		_, _, _ = srv.finishPromptRun(sessionID, run.ID, StopReasonRefusal, "prompt_run_registry_non_executing_skeleton")
	}()
	report, err = srv.NewPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpReport(newPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpRequestForSession(sessionID, run.ID))
	if err != nil {
		t.Fatalf("NewPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpReport: %v", err)
	}
	if !report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpSkeleton ||
		report.SessionID != sessionID ||
		report.AdapterRunID != run.ID ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpBlockedReasonCount != 7 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpCheckCount != 65 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpCallsAdapter ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpStartsRunner ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpClosesRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpCleansRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpAppliesRetention ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpDeletesExpiredEntries ||
		report.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpContent ||
		report.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpPayload {
		t.Fatalf("unexpected server prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up report: %#v", report)
	}
}

func TestACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReportsBlockedChecks(t *testing.T) {
	request := newPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalRequestForSession("session-secret", "run-secret")
	request.Source = MethodSessionPrompt
	request.StopReason = StopReasonRefusal
	request.ToolCallBudget = 1
	report, err := NewACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinal().Evaluate(request)
	if err != nil {
		t.Fatalf("Evaluate prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final: %v", err)
	}
	if report.Mode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final" ||
		report.Readiness != "prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_blocked" ||
		report.SafeSummary != "prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final fixture blocked" ||
		len(report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalChecks) != 66 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalMode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final" ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReady ||
		!report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalSkeleton ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalAllowed ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalMethodCallable ||
		!report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalEvaluatesPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUp ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpReady ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalBlockedReasonCount != 7 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalCheckCount != 66 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalCallsAdapter ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalConsumesAdapterResult ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalStartsRunner ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalFlushesPendingResponse ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalCompletesPrompt ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalDispatchesClientResponse ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalClosesRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalCleansRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalAppliesRetention ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalDeletesExpiredEntries ||
		report.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalContent ||
		report.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalPayload ||
		report.RunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpBlockedReasonCount != 7 ||
		report.RunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpCheckCount != 65 ||
		report.SessionID != "session-secret" ||
		report.AdapterRunID != "run-secret" ||
		report.ToolCallBudget != 1 {
		t.Fatalf("unexpected prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final report: %#v", report)
	}
	for _, reason := range []string{
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_continuation_follow_up_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_switch_disabled",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_envelope_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_boundary_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_record_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_redaction_not_ready",
	} {
		if !containsString(report.BlockedReasons, reason) {
			t.Fatalf("prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final missing blocked reason %q: %#v", reason, report.BlockedReasons)
		}
	}

	readyReport, err := NewACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinal().Evaluate(newReadyPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalRequest())
	if err != nil {
		t.Fatalf("Evaluate prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final ready case: %v", err)
	}
	if readyReport.Readiness != "prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_ready" ||
		readyReport.SafeSummary != "prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final fixture ready" ||
		len(readyReport.BlockedReasons) != 0 ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReady ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalAllowed ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpReady ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalNoStorePolicyReady ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalCallsAdapter ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalConsumesAdapterResult ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalStartsRunner ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalClosesRunRegistry ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalCleansRunRegistry ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalAppliesRetention ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalDeletesExpiredEntries ||
		readyReport.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalContent ||
		readyReport.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalPayload {
		t.Fatalf("unexpected ready prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final report: %#v", readyReport)
	}

	blockedRequest := newReadyPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalRequest()
	blockedRequest.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalPayloadStorageEnabled = true
	blockedReport, err := NewACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinal().Evaluate(blockedRequest)
	if err != nil {
		t.Fatalf("Evaluate prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final blocked case: %v", err)
	}
	blockedReasons := strings.Join(blockedReport.BlockedReasons, ",")
	if !strings.Contains(blockedReasons, "prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_no_store_policy_not_ready") ||
		!strings.Contains(blockedReasons, "prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_payload_storage_enabled") ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalAllowed ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalCallsAdapter ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalStartsRunner ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalClosesRunRegistry ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalCleansRunRegistry ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalAppliesRetention ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalDeletesExpiredEntries ||
		blockedReport.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalContent ||
		blockedReport.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalPayload {
		t.Fatalf("unexpected blocked prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final report: %#v", blockedReport)
	}

	negativeRequest := ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalRequest{}
	negativeRequest.ToolCallBudget = -1
	if _, err := NewACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinal().Evaluate(negativeRequest); err == nil || !strings.Contains(err.Error(), "counts must be non-negative") {
		t.Fatalf("expected negative tool call budget error, got %v", err)
	}

	srv := NewServer("test")
	sessionID := createSessionForTest(t, srv)
	if _, err := srv.NewPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReport(newPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalRequestForSession("missing-session", "")); err == nil {
		t.Fatal("expected unknown session error")
	}
	if _, err := srv.NewPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReport(newPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalRequestForSession(sessionID, "missing-run")); err == nil {
		t.Fatal("expected adapter run mismatch error")
	}
	run, err := srv.beginPromptRun(sessionID, json.RawMessage(`"prompt-1"`))
	if err != nil {
		t.Fatalf("beginPromptRun: %v", err)
	}
	defer func() {
		_, _, _ = srv.finishPromptRun(sessionID, run.ID, StopReasonRefusal, "prompt_run_registry_non_executing_skeleton")
	}()
	report, err = srv.NewPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReport(newPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalRequestForSession(sessionID, run.ID))
	if err != nil {
		t.Fatalf("NewPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReport: %v", err)
	}
	if !report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalSkeleton ||
		report.SessionID != sessionID ||
		report.AdapterRunID != run.ID ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalBlockedReasonCount != 7 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalCheckCount != 66 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalCallsAdapter ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalStartsRunner ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalClosesRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalCleansRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalAppliesRetention ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalDeletesExpiredEntries ||
		report.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalContent ||
		report.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalPayload {
		t.Fatalf("unexpected server prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final report: %#v", report)
	}
}

func TestACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewReportsBlockedChecks(t *testing.T) {
	request := newPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewRequestForSession("session-secret", "run-secret")
	request.Source = MethodSessionPrompt
	request.StopReason = StopReasonRefusal
	request.ToolCallBudget = 1
	report, err := NewACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReview().Evaluate(request)
	if err != nil {
		t.Fatalf("Evaluate prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review: %v", err)
	}
	if report.Mode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review" ||
		report.Readiness != "prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_blocked" ||
		report.SafeSummary != "prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review fixture blocked" ||
		len(report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewChecks) != 67 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewMode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review" ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewReady ||
		!report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewSkeleton ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewAllowed ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewMethodCallable ||
		!report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewEvaluatesPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinal ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReady ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewBlockedReasonCount != 7 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewCheckCount != 67 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewCallsAdapter ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewConsumesAdapterResult ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewStartsRunner ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFlushesPendingResponse ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewCompletesPrompt ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewDispatchesClientResponse ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewClosesRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewCleansRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewAppliesRetention ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewDeletesExpiredEntries ||
		report.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewContent ||
		report.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewPayload ||
		report.RunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalBlockedReasonCount != 7 ||
		report.RunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalCheckCount != 66 ||
		report.SessionID != "session-secret" ||
		report.AdapterRunID != "run-secret" ||
		report.ToolCallBudget != 1 {
		t.Fatalf("unexpected prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review report: %#v", report)
	}
	for _, reason := range []string{
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_continuation_follow_up_final_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_switch_disabled",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_envelope_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_boundary_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_record_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_redaction_not_ready",
	} {
		if !containsString(report.BlockedReasons, reason) {
			t.Fatalf("prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review missing blocked reason %q: %#v", reason, report.BlockedReasons)
		}
	}

	readyReport, err := NewACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReview().Evaluate(newReadyPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewRequest())
	if err != nil {
		t.Fatalf("Evaluate prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review ready case: %v", err)
	}
	if readyReport.Readiness != "prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_ready" ||
		readyReport.SafeSummary != "prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review fixture ready" ||
		len(readyReport.BlockedReasons) != 0 ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewReady ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewAllowed ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReady ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewNoStorePolicyReady ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewCallsAdapter ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewConsumesAdapterResult ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewStartsRunner ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewClosesRunRegistry ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewCleansRunRegistry ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewAppliesRetention ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewDeletesExpiredEntries ||
		readyReport.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewContent ||
		readyReport.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewPayload {
		t.Fatalf("unexpected ready prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review report: %#v", readyReport)
	}

	blockedRequest := newReadyPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewRequest()
	blockedRequest.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewPayloadStorageEnabled = true
	blockedReport, err := NewACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReview().Evaluate(blockedRequest)
	if err != nil {
		t.Fatalf("Evaluate prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review blocked case: %v", err)
	}
	blockedReasons := strings.Join(blockedReport.BlockedReasons, ",")
	if !strings.Contains(blockedReasons, "prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_no_store_policy_not_ready") ||
		!strings.Contains(blockedReasons, "prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_payload_storage_enabled") ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewAllowed ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewCallsAdapter ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewStartsRunner ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewClosesRunRegistry ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewCleansRunRegistry ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewAppliesRetention ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewDeletesExpiredEntries ||
		blockedReport.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewContent ||
		blockedReport.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewPayload {
		t.Fatalf("unexpected blocked prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review report: %#v", blockedReport)
	}

	negativeRequest := ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewRequest{}
	negativeRequest.ToolCallBudget = -1
	if _, err := NewACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReview().Evaluate(negativeRequest); err == nil || !strings.Contains(err.Error(), "counts must be non-negative") {
		t.Fatalf("expected negative tool call budget error, got %v", err)
	}

	srv := NewServer("test")
	sessionID := createSessionForTest(t, srv)
	if _, err := srv.NewPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewReport(newPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewRequestForSession("missing-session", "")); err == nil {
		t.Fatal("expected unknown session error")
	}
	if _, err := srv.NewPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewReport(newPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewRequestForSession(sessionID, "missing-run")); err == nil {
		t.Fatal("expected adapter run mismatch error")
	}
	run, err := srv.beginPromptRun(sessionID, json.RawMessage(`"prompt-1"`))
	if err != nil {
		t.Fatalf("beginPromptRun: %v", err)
	}
	defer func() {
		_, _, _ = srv.finishPromptRun(sessionID, run.ID, StopReasonRefusal, "prompt_run_registry_non_executing_skeleton")
	}()
	report, err = srv.NewPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewReport(newPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewRequestForSession(sessionID, run.ID))
	if err != nil {
		t.Fatalf("NewPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewReport: %v", err)
	}
	if !report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewSkeleton ||
		report.SessionID != sessionID ||
		report.AdapterRunID != run.ID ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewBlockedReasonCount != 7 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewCheckCount != 67 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewCallsAdapter ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewStartsRunner ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewClosesRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewCleansRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewAppliesRetention ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewDeletesExpiredEntries ||
		report.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewContent ||
		report.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewPayload {
		t.Fatalf("unexpected server prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review report: %#v", report)
	}
}

func TestACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpReportsBlockedChecks(t *testing.T) {
	request := newPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpRequestForSession("session-secret", "run-secret")
	request.Source = MethodSessionPrompt
	request.StopReason = StopReasonRefusal
	request.ToolCallBudget = 1
	report, err := NewACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUp().Evaluate(request)
	if err != nil {
		t.Fatalf("Evaluate prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up: %v", err)
	}
	if report.Mode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up" ||
		report.Readiness != "prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_blocked" ||
		report.SafeSummary != "prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up fixture blocked" ||
		len(report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpChecks) != 68 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpMode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up" ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpReady ||
		!report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpSkeleton ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpAllowed ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpMethodCallable ||
		!report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpEvaluatesPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReview ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewReady ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpBlockedReasonCount != 7 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpCheckCount != 68 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpCallsAdapter ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpConsumesAdapterResult ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpStartsRunner ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFlushesPendingResponse ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpCompletesPrompt ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpDispatchesClientResponse ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpClosesRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpCleansRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpAppliesRetention ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpDeletesExpiredEntries ||
		report.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpContent ||
		report.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpPayload ||
		report.RunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewBlockedReasonCount != 7 ||
		report.RunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewCheckCount != 67 ||
		report.SessionID != "session-secret" ||
		report.AdapterRunID != "run-secret" ||
		report.ToolCallBudget != 1 {
		t.Fatalf("unexpected prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up report: %#v", report)
	}
	for _, reason := range []string{
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_continuation_follow_up_final_review_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_switch_disabled",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_envelope_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_boundary_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_record_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_redaction_not_ready",
	} {
		if !containsString(report.BlockedReasons, reason) {
			t.Fatalf("prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up missing blocked reason %q: %#v", reason, report.BlockedReasons)
		}
	}

	readyReport, err := NewACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUp().Evaluate(newReadyPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpRequest())
	if err != nil {
		t.Fatalf("Evaluate prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up ready case: %v", err)
	}
	if readyReport.Readiness != "prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_ready" ||
		readyReport.SafeSummary != "prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up fixture ready" ||
		len(readyReport.BlockedReasons) != 0 ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpReady ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpAllowed ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewReady ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpNoStorePolicyReady ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpCallsAdapter ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpConsumesAdapterResult ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpStartsRunner ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpClosesRunRegistry ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpCleansRunRegistry ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpAppliesRetention ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpDeletesExpiredEntries ||
		readyReport.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpContent ||
		readyReport.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpPayload {
		t.Fatalf("unexpected ready prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up report: %#v", readyReport)
	}

	blockedRequest := newReadyPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpRequest()
	blockedRequest.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpPayloadStorageEnabled = true
	blockedReport, err := NewACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUp().Evaluate(blockedRequest)
	if err != nil {
		t.Fatalf("Evaluate prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up blocked case: %v", err)
	}
	blockedReasons := strings.Join(blockedReport.BlockedReasons, ",")
	if !strings.Contains(blockedReasons, "prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_no_store_policy_not_ready") ||
		!strings.Contains(blockedReasons, "prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_payload_storage_enabled") ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpAllowed ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpCallsAdapter ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpStartsRunner ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpClosesRunRegistry ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpCleansRunRegistry ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpAppliesRetention ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpDeletesExpiredEntries ||
		blockedReport.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpContent ||
		blockedReport.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpPayload {
		t.Fatalf("unexpected blocked prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up report: %#v", blockedReport)
	}

	negativeRequest := ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpRequest{}
	negativeRequest.ToolCallBudget = -1
	if _, err := NewACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUp().Evaluate(negativeRequest); err == nil || !strings.Contains(err.Error(), "counts must be non-negative") {
		t.Fatalf("expected negative tool call budget error, got %v", err)
	}

	srv := NewServer("test")
	sessionID := createSessionForTest(t, srv)
	if _, err := srv.NewPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpReport(newPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpRequestForSession("missing-session", "")); err == nil {
		t.Fatal("expected unknown session error")
	}
	if _, err := srv.NewPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpReport(newPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpRequestForSession(sessionID, "missing-run")); err == nil {
		t.Fatal("expected adapter run mismatch error")
	}
	run, err := srv.beginPromptRun(sessionID, json.RawMessage(`"prompt-1"`))
	if err != nil {
		t.Fatalf("beginPromptRun: %v", err)
	}
	defer func() {
		_, _, _ = srv.finishPromptRun(sessionID, run.ID, StopReasonRefusal, "prompt_run_registry_non_executing_skeleton")
	}()
	report, err = srv.NewPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpReport(newPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpRequestForSession(sessionID, run.ID))
	if err != nil {
		t.Fatalf("NewPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpReport: %v", err)
	}
	if !report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpSkeleton ||
		report.SessionID != sessionID ||
		report.AdapterRunID != run.ID ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpBlockedReasonCount != 7 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpCheckCount != 68 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpCallsAdapter ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpStartsRunner ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpClosesRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpCleansRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpAppliesRetention ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpDeletesExpiredEntries ||
		report.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpContent ||
		report.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpPayload {
		t.Fatalf("unexpected server prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up report: %#v", report)
	}
}

func TestACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalReportsBlockedChecks(t *testing.T) {
	request := newPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalRequestForSession("session-secret", "run-secret")
	request.Source = MethodSessionPrompt
	request.StopReason = StopReasonRefusal
	request.ToolCallBudget = 1
	report, err := NewACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinal().Evaluate(request)
	if err != nil {
		t.Fatalf("Evaluate prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final: %v", err)
	}
	if report.Mode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final" ||
		report.Readiness != "prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_blocked" ||
		report.SafeSummary != "prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final fixture blocked" ||
		len(report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalChecks) != 69 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalMode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final" ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalReady ||
		!report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalSkeleton ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalAllowed ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalMethodCallable ||
		!report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalEvaluatesPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUp ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpReady ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalBlockedReasonCount != 7 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalCheckCount != 69 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalCallsAdapter ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalConsumesAdapterResult ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalStartsRunner ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFlushesPendingResponse ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalCompletesPrompt ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalDispatchesClientResponse ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalClosesRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalCleansRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalAppliesRetention ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalDeletesExpiredEntries ||
		report.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalContent ||
		report.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalPayload ||
		report.RunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpBlockedReasonCount != 7 ||
		report.RunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpCheckCount != 68 ||
		report.SessionID != "session-secret" ||
		report.AdapterRunID != "run-secret" ||
		report.ToolCallBudget != 1 {
		t.Fatalf("unexpected prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final report: %#v", report)
	}
	for _, reason := range []string{
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_continuation_follow_up_final_review_follow_up_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_switch_disabled",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_envelope_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_boundary_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_record_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_redaction_not_ready",
	} {
		if !containsString(report.BlockedReasons, reason) {
			t.Fatalf("prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final missing blocked reason %q: %#v", reason, report.BlockedReasons)
		}
	}

	readyReport, err := NewACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinal().Evaluate(newReadyPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalRequest())
	if err != nil {
		t.Fatalf("Evaluate prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final ready case: %v", err)
	}
	if readyReport.Readiness != "prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_ready" ||
		readyReport.SafeSummary != "prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final fixture ready" ||
		len(readyReport.BlockedReasons) != 0 ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalReady ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalAllowed ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpReady ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalNoStorePolicyReady ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalCallsAdapter ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalConsumesAdapterResult ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalStartsRunner ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalClosesRunRegistry ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalCleansRunRegistry ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalAppliesRetention ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalDeletesExpiredEntries ||
		readyReport.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalContent ||
		readyReport.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalPayload {
		t.Fatalf("unexpected ready prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final report: %#v", readyReport)
	}

	blockedRequest := newReadyPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalRequest()
	blockedRequest.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalPayloadStorageEnabled = true
	blockedReport, err := NewACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinal().Evaluate(blockedRequest)
	if err != nil {
		t.Fatalf("Evaluate prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final blocked case: %v", err)
	}
	blockedReasons := strings.Join(blockedReport.BlockedReasons, ",")
	if !strings.Contains(blockedReasons, "prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_no_store_policy_not_ready") ||
		!strings.Contains(blockedReasons, "prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_payload_storage_enabled") ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalAllowed ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalCallsAdapter ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalStartsRunner ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalClosesRunRegistry ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalCleansRunRegistry ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalAppliesRetention ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalDeletesExpiredEntries ||
		blockedReport.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalContent ||
		blockedReport.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalPayload {
		t.Fatalf("unexpected blocked prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final report: %#v", blockedReport)
	}

	negativeRequest := ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalRequest{}
	negativeRequest.ToolCallBudget = -1
	if _, err := NewACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinal().Evaluate(negativeRequest); err == nil || !strings.Contains(err.Error(), "counts must be non-negative") {
		t.Fatalf("expected negative tool call budget error, got %v", err)
	}

	srv := NewServer("test")
	sessionID := createSessionForTest(t, srv)
	if _, err := srv.NewPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalReport(newPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalRequestForSession("missing-session", "")); err == nil {
		t.Fatal("expected unknown session error")
	}
	if _, err := srv.NewPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalReport(newPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalRequestForSession(sessionID, "missing-run")); err == nil {
		t.Fatal("expected adapter run mismatch error")
	}
	run, err := srv.beginPromptRun(sessionID, json.RawMessage(`"prompt-1"`))
	if err != nil {
		t.Fatalf("beginPromptRun: %v", err)
	}
	defer func() {
		_, _, _ = srv.finishPromptRun(sessionID, run.ID, StopReasonRefusal, "prompt_run_registry_non_executing_skeleton")
	}()
	report, err = srv.NewPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalReport(newPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalRequestForSession(sessionID, run.ID))
	if err != nil {
		t.Fatalf("NewPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalReport: %v", err)
	}
	if !report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalSkeleton ||
		report.SessionID != sessionID ||
		report.AdapterRunID != run.ID ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalBlockedReasonCount != 7 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalCheckCount != 69 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalCallsAdapter ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalStartsRunner ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalClosesRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalCleansRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalAppliesRetention ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalDeletesExpiredEntries ||
		report.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalContent ||
		report.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalPayload {
		t.Fatalf("unexpected server prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final report: %#v", report)
	}
}

func TestACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpReportsBlockedChecks(t *testing.T) {
	request := newPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpRequestForSession("session-secret", "run-secret")
	request.Source = MethodSessionPrompt
	request.StopReason = StopReasonRefusal
	request.ToolCallBudget = 1
	report, err := NewACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUp().Evaluate(request)
	if err != nil {
		t.Fatalf("Evaluate prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up: %v", err)
	}
	if report.Mode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up" ||
		report.Readiness != "prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_blocked" ||
		report.SafeSummary != "prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up fixture blocked" ||
		len(report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpChecks) != 70 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpMode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up" ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpReady ||
		!report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpSkeleton ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpAllowed ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpMethodCallable ||
		!report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpEvaluatesPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinal ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalReady ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpBlockedReasonCount != 7 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpCheckCount != 70 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpCallsAdapter ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpConsumesAdapterResult ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpStartsRunner ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFlushesPendingResponse ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpCompletesPrompt ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpDispatchesClientResponse ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpClosesRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpCleansRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpAppliesRetention ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpDeletesExpiredEntries ||
		report.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpContent ||
		report.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpPayload ||
		report.RunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalBlockedReasonCount != 7 ||
		report.RunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalCheckCount != 69 ||
		report.SessionID != "session-secret" ||
		report.AdapterRunID != "run-secret" ||
		report.ToolCallBudget != 1 {
		t.Fatalf("unexpected prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up report: %#v", report)
	}
	for _, reason := range []string{
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_continuation_follow_up_final_review_follow_up_final_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_switch_disabled",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_envelope_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_boundary_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_record_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_redaction_not_ready",
	} {
		if !containsString(report.BlockedReasons, reason) {
			t.Fatalf("prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up missing blocked reason %q: %#v", reason, report.BlockedReasons)
		}
	}

	readyReport, err := NewACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUp().Evaluate(newReadyPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpRequest())
	if err != nil {
		t.Fatalf("Evaluate prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up ready case: %v", err)
	}
	if readyReport.Readiness != "prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_ready" ||
		readyReport.SafeSummary != "prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up fixture ready" ||
		len(readyReport.BlockedReasons) != 0 ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpReady ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpAllowed ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalReady ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpNoStorePolicyReady ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpCallsAdapter ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpConsumesAdapterResult ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpStartsRunner ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpClosesRunRegistry ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpCleansRunRegistry ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpAppliesRetention ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpDeletesExpiredEntries ||
		readyReport.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpContent ||
		readyReport.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpPayload {
		t.Fatalf("unexpected ready prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up report: %#v", readyReport)
	}

	blockedRequest := newReadyPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpRequest()
	blockedRequest.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpPayloadStorageEnabled = true
	blockedReport, err := NewACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUp().Evaluate(blockedRequest)
	if err != nil {
		t.Fatalf("Evaluate prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up blocked case: %v", err)
	}
	blockedReasons := strings.Join(blockedReport.BlockedReasons, ",")
	if !strings.Contains(blockedReasons, "prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_no_store_policy_not_ready") ||
		!strings.Contains(blockedReasons, "prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_payload_storage_enabled") ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpAllowed ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpCallsAdapter ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpStartsRunner ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpClosesRunRegistry ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpCleansRunRegistry ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpAppliesRetention ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpDeletesExpiredEntries ||
		blockedReport.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpContent ||
		blockedReport.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpPayload {
		t.Fatalf("unexpected blocked prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up report: %#v", blockedReport)
	}

	negativeRequest := ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpRequest{}
	negativeRequest.ToolCallBudget = -1
	if _, err := NewACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUp().Evaluate(negativeRequest); err == nil || !strings.Contains(err.Error(), "counts must be non-negative") {
		t.Fatalf("expected negative tool call budget error, got %v", err)
	}

	srv := NewServer("test")
	sessionID := createSessionForTest(t, srv)
	if _, err := srv.NewPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpReport(newPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpRequestForSession("missing-session", "")); err == nil {
		t.Fatal("expected unknown session error")
	}
	if _, err := srv.NewPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpReport(newPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpRequestForSession(sessionID, "missing-run")); err == nil {
		t.Fatal("expected adapter run mismatch error")
	}
	run, err := srv.beginPromptRun(sessionID, json.RawMessage(`"prompt-1"`))
	if err != nil {
		t.Fatalf("beginPromptRun: %v", err)
	}
	defer func() {
		_, _, _ = srv.finishPromptRun(sessionID, run.ID, StopReasonRefusal, "prompt_run_registry_non_executing_skeleton")
	}()
	report, err = srv.NewPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpReport(newPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpRequestForSession(sessionID, run.ID))
	if err != nil {
		t.Fatalf("NewPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpReport: %v", err)
	}
	if !report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpSkeleton ||
		report.SessionID != sessionID ||
		report.AdapterRunID != run.ID ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpBlockedReasonCount != 7 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpCheckCount != 70 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpCallsAdapter ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpStartsRunner ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpClosesRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpCleansRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpAppliesRetention ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpDeletesExpiredEntries ||
		report.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpContent ||
		report.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpPayload {
		t.Fatalf("unexpected server prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up report: %#v", report)
	}
}
func TestACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalReportsBlockedChecks(t *testing.T) {
	request := newPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalRequestForSession("session-secret", "run-secret")
	request.Source = MethodSessionPrompt
	request.StopReason = StopReasonRefusal
	request.ToolCallBudget = 1
	report, err := NewACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinal().Evaluate(request)
	if err != nil {
		t.Fatalf("Evaluate prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final: %v", err)
	}
	if report.Mode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final" ||
		report.Readiness != "prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_blocked" ||
		report.SafeSummary != "prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final fixture blocked" ||
		len(report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalChecks) != 71 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalMode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final" ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalReady ||
		!report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalSkeleton ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalAllowed ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalMethodCallable ||
		!report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalEvaluatesPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUp ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpReady ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalBlockedReasonCount != 7 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalCheckCount != 71 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalCallsAdapter ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalConsumesAdapterResult ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalStartsRunner ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFlushesPendingResponse ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalCompletesPrompt ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalDispatchesClientResponse ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalClosesRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalCleansRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalAppliesRetention ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalDeletesExpiredEntries ||
		report.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalContent ||
		report.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalPayload ||
		report.SessionID != "session-secret" ||
		report.AdapterRunID != "run-secret" ||
		report.ToolCallBudget != 1 {
		t.Fatalf("unexpected prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final report: %#v", report)
	}
	for _, reason := range []string{
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_continuation_follow_up_final_review_follow_up_final_follow_up_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_switch_disabled",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_envelope_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_boundary_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_record_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_redaction_not_ready",
	} {
		if !containsString(report.BlockedReasons, reason) {
			t.Fatalf("prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final missing blocked reason %q: %#v", reason, report.BlockedReasons)
		}
	}

	readyReport, err := NewACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinal().Evaluate(newReadyPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalRequest())
	if err != nil {
		t.Fatalf("Evaluate prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final ready case: %v", err)
	}
	if readyReport.Readiness != "prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_ready" ||
		readyReport.SafeSummary != "prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final fixture ready" ||
		len(readyReport.BlockedReasons) != 0 ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalReady ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalAllowed ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpReady ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalNoStorePolicyReady ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalCallsAdapter ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalConsumesAdapterResult ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalStartsRunner ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalClosesRunRegistry ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalCleansRunRegistry ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalAppliesRetention ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalDeletesExpiredEntries ||
		readyReport.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalContent ||
		readyReport.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalPayload {
		t.Fatalf("unexpected ready prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final report: %#v", readyReport)
	}

	blockedRequest := newReadyPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalRequest()
	blockedRequest.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalPayloadStorageEnabled = true
	blockedReport, err := NewACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinal().Evaluate(blockedRequest)
	if err != nil {
		t.Fatalf("Evaluate prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final blocked case: %v", err)
	}
	blockedReasons := strings.Join(blockedReport.BlockedReasons, ",")
	if !strings.Contains(blockedReasons, "prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_no_store_policy_not_ready") ||
		!strings.Contains(blockedReasons, "prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_payload_storage_enabled") ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalAllowed ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalCallsAdapter ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalStartsRunner ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalClosesRunRegistry ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalCleansRunRegistry ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalAppliesRetention ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalDeletesExpiredEntries ||
		blockedReport.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalContent ||
		blockedReport.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalPayload {
		t.Fatalf("unexpected blocked prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final report: %#v", blockedReport)
	}

	negativeRequest := ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalRequest{}
	negativeRequest.ToolCallBudget = -1
	if _, err := NewACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinal().Evaluate(negativeRequest); err == nil || !strings.Contains(err.Error(), "counts must be non-negative") {
		t.Fatalf("expected negative tool call budget error, got %v", err)
	}

	srv := NewServer("test")
	sessionID := createSessionForTest(t, srv)
	if _, err := srv.NewPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalReport(newPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalRequestForSession("missing-session", "")); err == nil {
		t.Fatal("expected unknown session error")
	}
	if _, err := srv.NewPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalReport(newPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalRequestForSession(sessionID, "missing-run")); err == nil {
		t.Fatal("expected adapter run mismatch error")
	}
	run, err := srv.beginPromptRun(sessionID, json.RawMessage(`"prompt-1"`))
	if err != nil {
		t.Fatalf("beginPromptRun: %v", err)
	}
	defer func() {
		_, _, _ = srv.finishPromptRun(sessionID, run.ID, StopReasonRefusal, "prompt_run_registry_non_executing_skeleton")
	}()
	report, err = srv.NewPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalReport(newPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalRequestForSession(sessionID, run.ID))
	if err != nil {
		t.Fatalf("NewPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalReport: %v", err)
	}
	if !report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalSkeleton ||
		report.SessionID != sessionID ||
		report.AdapterRunID != run.ID ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalBlockedReasonCount != 7 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalCheckCount != 71 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalCallsAdapter ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalStartsRunner ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalClosesRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalCleansRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalAppliesRetention ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalDeletesExpiredEntries ||
		report.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalContent ||
		report.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalPayload {
		t.Fatalf("unexpected server prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final report: %#v", report)
	}
}

func TestACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpReportsBlockedChecks(t *testing.T) {
	request := newPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpRequestForSession("session-secret", "run-secret")
	request.Source = MethodSessionPrompt
	request.StopReason = StopReasonRefusal
	request.ToolCallBudget = 1
	report, err := NewACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUp().Evaluate(request)
	if err != nil {
		t.Fatalf("Evaluate prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final follow-up: %v", err)
	}
	if report.Mode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up" ||
		report.Readiness != "prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_blocked" ||
		report.SafeSummary != "prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final follow-up fixture blocked" ||
		len(report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpChecks) != 72 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpMode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up" ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpReady ||
		!report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpSkeleton ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpAllowed ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpMethodCallable ||
		!report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpEvaluatesPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinal ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalReady ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpBlockedReasonCount != 7 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpCheckCount != 72 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpCallsAdapter ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpConsumesAdapterResult ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpStartsRunner ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFlushesPendingResponse ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpCompletesPrompt ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpDispatchesClientResponse ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpClosesRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpCleansRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpAppliesRetention ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpDeletesExpiredEntries ||
		report.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpContent ||
		report.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpPayload ||
		report.SessionID != "session-secret" ||
		report.AdapterRunID != "run-secret" ||
		report.ToolCallBudget != 1 {
		t.Fatalf("unexpected prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final follow-up report: %#v", report)
	}
	for _, reason := range []string{
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_switch_disabled",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_envelope_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_boundary_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_record_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_redaction_not_ready",
	} {
		if !containsString(report.BlockedReasons, reason) {
			t.Fatalf("prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final follow-up missing blocked reason %q: %#v", reason, report.BlockedReasons)
		}
	}

	readyReport, err := NewACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUp().Evaluate(newReadyPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpRequest())
	if err != nil {
		t.Fatalf("Evaluate prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final follow-up ready case: %v", err)
	}
	if readyReport.Readiness != "prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_ready" ||
		readyReport.SafeSummary != "prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final follow-up fixture ready" ||
		len(readyReport.BlockedReasons) != 0 ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpReady ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpAllowed ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalReady ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpNoStorePolicyReady ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpCallsAdapter ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpConsumesAdapterResult ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpStartsRunner ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpClosesRunRegistry ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpCleansRunRegistry ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpAppliesRetention ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpDeletesExpiredEntries ||
		readyReport.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpContent ||
		readyReport.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpPayload {
		t.Fatalf("unexpected ready prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final follow-up report: %#v", readyReport)
	}

	blockedRequest := newReadyPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpRequest()
	blockedRequest.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpPayloadStorageEnabled = true
	blockedReport, err := NewACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUp().Evaluate(blockedRequest)
	if err != nil {
		t.Fatalf("Evaluate prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final follow-up blocked case: %v", err)
	}
	blockedReasons := strings.Join(blockedReport.BlockedReasons, ",")
	if !strings.Contains(blockedReasons, "prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_no_store_policy_not_ready") ||
		!strings.Contains(blockedReasons, "prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_payload_storage_enabled") ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpAllowed ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpCallsAdapter ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpStartsRunner ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpClosesRunRegistry ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpCleansRunRegistry ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpAppliesRetention ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpDeletesExpiredEntries ||
		blockedReport.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpContent ||
		blockedReport.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpPayload {
		t.Fatalf("unexpected blocked prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final follow-up report: %#v", blockedReport)
	}

	negativeRequest := ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpRequest{}
	negativeRequest.ToolCallBudget = -1
	if _, err := NewACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUp().Evaluate(negativeRequest); err == nil || !strings.Contains(err.Error(), "counts must be non-negative") {
		t.Fatalf("expected negative tool call budget error, got %v", err)
	}

	srv := NewServer("test")
	sessionID := createSessionForTest(t, srv)
	if _, err := srv.NewPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpReport(newPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpRequestForSession("missing-session", "")); err == nil {
		t.Fatal("expected unknown session error")
	}
	if _, err := srv.NewPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpReport(newPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpRequestForSession(sessionID, "missing-run")); err == nil {
		t.Fatal("expected adapter run mismatch error")
	}
	run, err := srv.beginPromptRun(sessionID, json.RawMessage(`"prompt-1"`))
	if err != nil {
		t.Fatalf("beginPromptRun: %v", err)
	}
	defer func() {
		_, _, _ = srv.finishPromptRun(sessionID, run.ID, StopReasonRefusal, "prompt_run_registry_non_executing_skeleton")
	}()
	report, err = srv.NewPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpReport(newPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpRequestForSession(sessionID, run.ID))
	if err != nil {
		t.Fatalf("NewPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpReport: %v", err)
	}
	if !report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpSkeleton ||
		report.SessionID != sessionID ||
		report.AdapterRunID != run.ID ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpBlockedReasonCount != 7 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpCheckCount != 72 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpCallsAdapter ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpStartsRunner ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpClosesRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpCleansRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpAppliesRetention ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpDeletesExpiredEntries ||
		report.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpContent ||
		report.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpPayload {
		t.Fatalf("unexpected server prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final follow-up report: %#v", report)
	}
}

func TestACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalReportsBlockedChecks(t *testing.T) {
	request := newPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalRequestForSession("session-secret", "run-secret")
	request.Source = MethodSessionPrompt
	request.StopReason = StopReasonRefusal
	request.ToolCallBudget = 1
	report, err := NewACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinal().Evaluate(request)
	if err != nil {
		t.Fatalf("Evaluate prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final follow-up final: %v", err)
	}
	if report.Mode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final" ||
		report.Readiness != "prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_blocked" ||
		report.SafeSummary != "prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final follow-up final fixture blocked" ||
		len(report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalChecks) != 73 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalMode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final" ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalReady ||
		!report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalSkeleton ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalAllowed ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalMethodCallable ||
		!report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalEvaluatesPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinal ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalReady ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalBlockedReasonCount != 7 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalCheckCount != 73 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalCallsAdapter ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalConsumesAdapterResult ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalStartsRunner ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFlushesPendingResponse ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalCompletesPrompt ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalDispatchesClientResponse ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalClosesRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalCleansRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalAppliesRetention ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalDeletesExpiredEntries ||
		report.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalContent ||
		report.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalPayload ||
		report.SessionID != "session-secret" ||
		report.AdapterRunID != "run-secret" ||
		report.ToolCallBudget != 1 {
		t.Fatalf("unexpected prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final follow-up final report: %#v", report)
	}
	for _, reason := range []string{
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_switch_disabled",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_envelope_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_boundary_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_record_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_redaction_not_ready",
	} {
		if !containsString(report.BlockedReasons, reason) {
			t.Fatalf("prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final follow-up final missing blocked reason %q: %#v", reason, report.BlockedReasons)
		}
	}

	readyReport, err := NewACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinal().Evaluate(newReadyPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalRequest())
	if err != nil {
		t.Fatalf("Evaluate prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final follow-up final ready case: %v", err)
	}
	if readyReport.Readiness != "prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_ready" ||
		readyReport.SafeSummary != "prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final follow-up final fixture ready" ||
		len(readyReport.BlockedReasons) != 0 ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalReady ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalAllowed ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalReady ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalNoStorePolicyReady ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalCallsAdapter ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalConsumesAdapterResult ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalStartsRunner ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalClosesRunRegistry ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalCleansRunRegistry ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalAppliesRetention ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalDeletesExpiredEntries ||
		readyReport.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalContent ||
		readyReport.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalPayload {
		t.Fatalf("unexpected ready prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final follow-up final report: %#v", readyReport)
	}

	blockedRequest := newReadyPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalRequest()
	blockedRequest.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalPayloadStorageEnabled = true
	blockedReport, err := NewACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinal().Evaluate(blockedRequest)
	if err != nil {
		t.Fatalf("Evaluate prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final follow-up final blocked case: %v", err)
	}
	blockedReasons := strings.Join(blockedReport.BlockedReasons, ",")
	if !strings.Contains(blockedReasons, "prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_no_store_policy_not_ready") ||
		!strings.Contains(blockedReasons, "prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_payload_storage_enabled") ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalAllowed ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalCallsAdapter ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalStartsRunner ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalClosesRunRegistry ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalCleansRunRegistry ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalAppliesRetention ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalDeletesExpiredEntries ||
		blockedReport.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalContent ||
		blockedReport.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalPayload {
		t.Fatalf("unexpected blocked prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final follow-up final report: %#v", blockedReport)
	}

	negativeRequest := ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalRequest{}
	negativeRequest.ToolCallBudget = -1
	if _, err := NewACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinal().Evaluate(negativeRequest); err == nil || !strings.Contains(err.Error(), "counts must be non-negative") {
		t.Fatalf("expected negative tool call budget error, got %v", err)
	}

	srv := NewServer("test")
	sessionID := createSessionForTest(t, srv)
	if _, err := srv.NewPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalReport(newPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalRequestForSession("missing-session", "")); err == nil {
		t.Fatal("expected unknown session error")
	}
	if _, err := srv.NewPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalReport(newPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalRequestForSession(sessionID, "missing-run")); err == nil {
		t.Fatal("expected adapter run mismatch error")
	}
	run, err := srv.beginPromptRun(sessionID, json.RawMessage(`"prompt-1"`))
	if err != nil {
		t.Fatalf("beginPromptRun: %v", err)
	}
	defer func() {
		_, _, _ = srv.finishPromptRun(sessionID, run.ID, StopReasonRefusal, "prompt_run_registry_non_executing_skeleton")
	}()
	report, err = srv.NewPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalReport(newPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalRequestForSession(sessionID, run.ID))
	if err != nil {
		t.Fatalf("NewPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalReport: %v", err)
	}
	if !report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalSkeleton ||
		report.SessionID != sessionID ||
		report.AdapterRunID != run.ID ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalBlockedReasonCount != 7 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalCheckCount != 73 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalCallsAdapter ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalStartsRunner ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalClosesRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalCleansRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalAppliesRetention ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalDeletesExpiredEntries ||
		report.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalContent ||
		report.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalPayload {
		t.Fatalf("unexpected server prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final follow-up final report: %#v", report)
	}
}

func TestACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpReportsBlockedChecks(t *testing.T) {
	request := newPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpRequestForSession("session-secret", "run-secret")
	request.Source = MethodSessionPrompt
	request.StopReason = StopReasonRefusal
	request.ToolCallBudget = 1
	report, err := NewACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUp().Evaluate(request)
	if err != nil {
		t.Fatalf("Evaluate prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final follow-up final follow-up: %v", err)
	}
	if report.Mode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_follow_up" ||
		report.Readiness != "prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_follow_up_blocked" ||
		report.SafeSummary != "prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final follow-up final follow-up fixture blocked" ||
		len(report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpChecks) != 74 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpMode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_follow_up" ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpReady ||
		!report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpSkeleton ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpAllowed ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpMethodCallable ||
		!report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpEvaluatesPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinal ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalReady ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpBlockedReasonCount != 7 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpCheckCount != 74 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpCallsAdapter ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpConsumesAdapterResult ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpStartsRunner ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFlushesPendingResponse ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpCompletesPrompt ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpDispatchesClientResponse ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpClosesRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpCleansRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpAppliesRetention ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpDeletesExpiredEntries ||
		report.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpContent ||
		report.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpPayload ||
		report.SessionID != "session-secret" ||
		report.AdapterRunID != "run-secret" ||
		report.ToolCallBudget != 1 {
		t.Fatalf("unexpected prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final follow-up final follow-up report: %#v", report)
	}
	for _, reason := range []string{
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_follow_up_switch_disabled",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_follow_up_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_follow_up_envelope_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_follow_up_boundary_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_follow_up_record_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_follow_up_redaction_not_ready",
	} {
		if !containsString(report.BlockedReasons, reason) {
			t.Fatalf("prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final follow-up final follow-up missing blocked reason %q: %#v", reason, report.BlockedReasons)
		}
	}

	readyReport, err := NewACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUp().Evaluate(newReadyPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpRequest())
	if err != nil {
		t.Fatalf("Evaluate prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final follow-up final follow-up ready case: %v", err)
	}
	if readyReport.Readiness != "prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_follow_up_ready" ||
		readyReport.SafeSummary != "prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final follow-up final follow-up fixture ready" ||
		len(readyReport.BlockedReasons) != 0 ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpReady ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpAllowed ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalReady ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpNoStorePolicyReady ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpCallsAdapter ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpConsumesAdapterResult ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpStartsRunner ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpClosesRunRegistry ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpCleansRunRegistry ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpAppliesRetention ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpDeletesExpiredEntries ||
		readyReport.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpContent ||
		readyReport.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpPayload {
		t.Fatalf("unexpected ready prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final follow-up final follow-up report: %#v", readyReport)
	}

	blockedRequest := newReadyPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpRequest()
	blockedRequest.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpPayloadStorageEnabled = true
	blockedReport, err := NewACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUp().Evaluate(blockedRequest)
	if err != nil {
		t.Fatalf("Evaluate prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final follow-up final follow-up blocked case: %v", err)
	}
	blockedReasons := strings.Join(blockedReport.BlockedReasons, ",")
	if !strings.Contains(blockedReasons, "prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_follow_up_no_store_policy_not_ready") ||
		!strings.Contains(blockedReasons, "prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_follow_up_payload_storage_enabled") ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpAllowed ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpCallsAdapter ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpStartsRunner ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpClosesRunRegistry ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpCleansRunRegistry ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpAppliesRetention ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpDeletesExpiredEntries ||
		blockedReport.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpContent ||
		blockedReport.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpPayload {
		t.Fatalf("unexpected blocked prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final follow-up final follow-up report: %#v", blockedReport)
	}

	negativeRequest := ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpRequest{}
	negativeRequest.ToolCallBudget = -1
	if _, err := NewACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUp().Evaluate(negativeRequest); err == nil || !strings.Contains(err.Error(), "counts must be non-negative") {
		t.Fatalf("expected negative tool call budget error, got %v", err)
	}

	srv := NewServer("test")
	sessionID := createSessionForTest(t, srv)
	if _, err := srv.NewPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpReport(newPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpRequestForSession("missing-session", "")); err == nil {
		t.Fatal("expected unknown session error")
	}
	if _, err := srv.NewPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpReport(newPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpRequestForSession(sessionID, "missing-run")); err == nil {
		t.Fatal("expected adapter run mismatch error")
	}
	run, err := srv.beginPromptRun(sessionID, json.RawMessage(`"prompt-1"`))
	if err != nil {
		t.Fatalf("beginPromptRun: %v", err)
	}
	defer func() {
		_, _, _ = srv.finishPromptRun(sessionID, run.ID, StopReasonRefusal, "prompt_run_registry_non_executing_skeleton")
	}()
	report, err = srv.NewPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpReport(newPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpRequestForSession(sessionID, run.ID))
	if err != nil {
		t.Fatalf("NewPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpReport: %v", err)
	}
	if !report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpSkeleton ||
		report.SessionID != sessionID ||
		report.AdapterRunID != run.ID ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpBlockedReasonCount != 7 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpCheckCount != 74 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpCallsAdapter ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpStartsRunner ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpClosesRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpCleansRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpAppliesRetention ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpDeletesExpiredEntries ||
		report.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpContent ||
		report.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpPayload {
		t.Fatalf("unexpected server prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final follow-up final follow-up report: %#v", report)
	}
}

func newReadyPromptRunnerResponseDispatchQuarantineRequest() ACPPromptRunnerResponseDispatchQuarantineRequest {
	return ACPPromptRunnerResponseDispatchQuarantineRequest{
		ACPPromptRunnerAdapterResultQuarantineRequest: ACPPromptRunnerAdapterResultQuarantineRequest{
			ACPPromptRunnerAdapterInvocationQuarantineRequest: ACPPromptRunnerAdapterInvocationQuarantineRequest{
				ACPPromptRunnerAdapterWiringProofRequest: ACPPromptRunnerAdapterWiringProofRequest{
					ACPPromptRunnerControlledActivationEntryRequest: ACPPromptRunnerControlledActivationEntryRequest{
						ACPPromptRunnerOperatorEnablementChecklistRequest: ACPPromptRunnerOperatorEnablementChecklistRequest{
							ACPPromptRunnerRealRunActivationRehearsalGateRequest: ACPPromptRunnerRealRunActivationRehearsalGateRequest{
								ACPPromptRunnerRealRunReadinessReviewRequest: ACPPromptRunnerRealRunReadinessReviewRequest{
									KillSwitchConfigState:               "off",
									ActivationSwitchEnabled:             true,
									ModelRunnerSwitchEnabled:            true,
									ToolRunnerSwitchEnabled:             true,
									RollbackSwitchEnabled:               true,
									ImplementationSwitchEnabled:         true,
									RollbackPlanReady:                   true,
									LocalOnlyBoundaryReady:              true,
									OperatorConfirmationBoundaryReady:   true,
									TestGateReady:                       true,
									NoOpHarnessSwitchEnabled:            true,
									NoOpAdapterWiringReady:              true,
									NoOpRollbackBindingReady:            true,
									NoOpAuditBindingReady:               true,
									NoOpUpdateBindingReady:              true,
									NoOpCancelBindingReady:              true,
									NoOpPermissionBoundaryReady:         true,
									NoOpResultEnvelopeReady:             true,
									NoOpCompletionPolicyReady:           true,
									NoOpEventBridgeSwitchEnabled:        true,
									NoOpEventSequenceReady:              true,
									NoOpUpdateEnvelopeReady:             true,
									NoOpCompletionEnvelopeReady:         true,
									NoOpCancelEnvelopeReady:             true,
									NoOpUpdateRedactionReady:            true,
									NoOpCompletionStopReasonReady:       true,
									NoOpCancelStopReasonReady:           true,
									NoOpResponseFlushSwitchEnabled:      true,
									PendingResponseFlushReady:           true,
									CompletionFlushReady:                true,
									CancelledFlushReady:                 true,
									ResponseFlushRedactionReady:         true,
									ResponseFlushStopReasonReady:        true,
									ResponseFlushMetaEnvelopeReady:      true,
									RealRunReadinessReviewSwitchEnabled: true,
									RegressionGateReady:                 true,
								},
								RealRunActivationRehearsalSwitchEnabled: true,
							},
							OperatorEnablementChecklistSwitchEnabled: true,
							OperatorRunbookReady:                     true,
							OperatorRollbackConfirmationReady:        true,
							ReleaseReadinessReady:                    true,
						},
						ControlledActivationEntrySwitchEnabled: true,
						ControlledActivationAllowlistReady:     true,
						ControlledActivationRollbackReady:      true,
						ControlledActivationGateChainReady:     true,
					},
					RunnerAdapterWiringProofSwitchEnabled: true,
					RunnerAdapterWiringReady:              true,
					RunnerAdapterRollbackDrillReady:       true,
					RunnerAdapterFailureEnvelopeReady:     true,
					RunnerAdapterBoundaryReady:            true,
				},
				RunnerAdapterInvocationQuarantineSwitchEnabled: true,
				RunnerAdapterInvocationQuarantinePolicyReady:   true,
				RunnerAdapterInvocationAllowlistReady:          true,
				RunnerAdapterInvocationDryRunEnvelopeReady:     true,
				RunnerAdapterInvocationResponseBoundaryReady:   true,
				RunnerAdapterInvocationSideEffectBoundaryReady: true,
			},
			RunnerAdapterResultQuarantineSwitchEnabled:  true,
			RunnerAdapterResultQuarantinePolicyReady:    true,
			RunnerAdapterResultEnvelopeReady:            true,
			RunnerAdapterResponseCaptureQuarantineReady: true,
			RunnerAdapterResultFailureEnvelopeReady:     true,
			RunnerAdapterResultRedactionReady:           true,
		},
		RunnerResponseDispatchQuarantineSwitchEnabled: true,
		RunnerResponseDispatchQuarantinePolicyReady:   true,
		RunnerResponseDispatchEnvelopeReady:           true,
		RunnerClientResponseQuarantineReady:           true,
		RunnerCompletionHandoffReady:                  true,
		RunnerResponseDispatchRedactionReady:          true,
	}
}

func newResponseDispatchQuarantineRequestForSession(sessionID, runID string) ACPPromptRunnerResponseDispatchQuarantineRequest {
	return ACPPromptRunnerResponseDispatchQuarantineRequest{
		ACPPromptRunnerAdapterResultQuarantineRequest: ACPPromptRunnerAdapterResultQuarantineRequest{
			ACPPromptRunnerAdapterInvocationQuarantineRequest: ACPPromptRunnerAdapterInvocationQuarantineRequest{
				ACPPromptRunnerAdapterWiringProofRequest: ACPPromptRunnerAdapterWiringProofRequest{
					ACPPromptRunnerControlledActivationEntryRequest: ACPPromptRunnerControlledActivationEntryRequest{
						ACPPromptRunnerOperatorEnablementChecklistRequest: ACPPromptRunnerOperatorEnablementChecklistRequest{
							ACPPromptRunnerRealRunActivationRehearsalGateRequest: ACPPromptRunnerRealRunActivationRehearsalGateRequest{
								ACPPromptRunnerRealRunReadinessReviewRequest: ACPPromptRunnerRealRunReadinessReviewRequest{
									SessionID:    sessionID,
									AdapterRunID: runID,
								},
							},
						},
					},
				},
			},
		},
	}
}

func newReadyPromptTurnCompletionQuarantineRequest() ACPPromptTurnCompletionQuarantineRequest {
	return ACPPromptTurnCompletionQuarantineRequest{
		ACPPromptRunnerResponseDispatchQuarantineRequest: newReadyPromptRunnerResponseDispatchQuarantineRequest(),
		PromptTurnCompletionQuarantineSwitchEnabled:      true,
		PromptTurnCompletionQuarantinePolicyReady:        true,
		PromptTurnCompletionEnvelopeReady:                true,
		PromptTurnTerminalStopReasonQuarantineReady:      true,
		PromptTurnCompletionAuditHandoffReady:            true,
		PromptTurnCompletionRedactionReady:               true,
	}
}

func newReadyPromptTurnFinalResponseHandoffRequest() ACPPromptTurnFinalResponseHandoffRequest {
	return ACPPromptTurnFinalResponseHandoffRequest{
		ACPPromptTurnCompletionQuarantineRequest:            newReadyPromptTurnCompletionQuarantineRequest(),
		PromptTurnFinalResponseHandoffSwitchEnabled:         true,
		PromptTurnFinalResponseHandoffPolicyReady:           true,
		PromptTurnFinalResponseHandoffEnvelopeReady:         true,
		PromptTurnFinalResponseSingleResponseGuaranteeReady: true,
		PromptTurnFinalResponseStopReasonHandoffReady:       true,
		PromptTurnFinalResponseHandoffRedactionReady:        true,
	}
}

func newReadyPromptTurnResponseCommitQuarantineRequest() ACPPromptTurnResponseCommitQuarantineRequest {
	return ACPPromptTurnResponseCommitQuarantineRequest{
		ACPPromptTurnFinalResponseHandoffRequest:        newReadyPromptTurnFinalResponseHandoffRequest(),
		PromptTurnResponseCommitQuarantineSwitchEnabled: true,
		PromptTurnResponseCommitQuarantinePolicyReady:   true,
		PromptTurnResponseCommitEnvelopeReady:           true,
		PromptTurnSingleResponseCommitReady:             true,
		PromptTurnClientResponseWriteBarrierReady:       true,
		PromptTurnResponseCommitRedactionReady:          true,
	}
}

func newReadyPromptTurnTerminalResponseDeliveryRequest() ACPPromptTurnTerminalResponseDeliveryRequest {
	return ACPPromptTurnTerminalResponseDeliveryRequest{
		ACPPromptTurnResponseCommitQuarantineRequest:            newReadyPromptTurnResponseCommitQuarantineRequest(),
		PromptTurnTerminalResponseDeliverySwitchEnabled:         true,
		PromptTurnTerminalResponseDeliveryPolicyReady:           true,
		PromptTurnTerminalResponseEnvelopeReady:                 true,
		PromptTurnSingleTerminalResponseReady:                   true,
		PromptTurnClientDeliveryBarrierReady:                    true,
		PromptTurnTerminalResponseDeliveryRedactionReady:        true,
		PromptTurnTerminalResponseDeliveryPayloadStorageEnabled: false,
	}
}

func newReadyPromptTurnCompletionStateCommitRequest() ACPPromptTurnCompletionStateCommitRequest {
	return ACPPromptTurnCompletionStateCommitRequest{
		ACPPromptTurnTerminalResponseDeliveryRequest:         newReadyPromptTurnTerminalResponseDeliveryRequest(),
		PromptTurnCompletionStateCommitSwitchEnabled:         true,
		PromptTurnCompletionStateCommitPolicyReady:           true,
		PromptTurnCompletionStateEnvelopeReady:               true,
		PromptTurnSingleTerminalCompletionReady:              true,
		PromptTurnCompletionStatePersistenceBarrierReady:     true,
		PromptTurnCompletionStateCommitRedactionReady:        true,
		PromptTurnCompletionStateCommitPayloadStorageEnabled: false,
	}
}

func newReadyPromptTurnLifecycleCloseRequest() ACPPromptTurnLifecycleCloseRequest {
	return ACPPromptTurnLifecycleCloseRequest{
		ACPPromptTurnCompletionStateCommitRequest:     newReadyPromptTurnCompletionStateCommitRequest(),
		PromptTurnLifecycleCloseSwitchEnabled:         true,
		PromptTurnLifecycleClosePolicyReady:           true,
		PromptTurnLifecycleCloseEnvelopeReady:         true,
		PromptTurnRunRegistryCloseReady:               true,
		PromptTurnLifecycleCloseAuditReady:            true,
		PromptTurnLifecycleCloseRedactionReady:        true,
		PromptTurnLifecycleClosePayloadStorageEnabled: false,
	}
}

func newReadyPromptTurnRunRegistryFinalizerRequest() ACPPromptTurnRunRegistryFinalizerRequest {
	return ACPPromptTurnRunRegistryFinalizerRequest{
		ACPPromptTurnLifecycleCloseRequest:                    newReadyPromptTurnLifecycleCloseRequest(),
		PromptTurnRunRegistryFinalizerSwitchEnabled:           true,
		PromptTurnRunRegistryFinalizerPolicyReady:             true,
		PromptTurnRunRegistryFinalizerEnvelopeReady:           true,
		PromptTurnRunRegistryFinalizerSingleCloseBarrierReady: true,
		PromptTurnRunRegistryFinalizerAuditReady:              true,
		PromptTurnRunRegistryFinalizerRedactionReady:          true,
		PromptTurnRunRegistryFinalizerPayloadStorageEnabled:   false,
	}
}

func newReadyPromptTurnRunRegistryCloseCommitRequest() ACPPromptTurnRunRegistryCloseCommitRequest {
	return ACPPromptTurnRunRegistryCloseCommitRequest{
		ACPPromptTurnRunRegistryFinalizerRequest:              newReadyPromptTurnRunRegistryFinalizerRequest(),
		PromptTurnRunRegistryCloseCommitSwitchEnabled:         true,
		PromptTurnRunRegistryCloseCommitPolicyReady:           true,
		PromptTurnRunRegistryCloseCommitEnvelopeReady:         true,
		PromptTurnRunRegistrySingleCloseCommitReady:           true,
		PromptTurnRunRegistryCloseCommitAuditReady:            true,
		PromptTurnRunRegistryCloseCommitRedactionReady:        true,
		PromptTurnRunRegistryCloseCommitPayloadStorageEnabled: false,
	}
}

func newReadyPromptTurnRunRegistryCleanupAuditRequest() ACPPromptTurnRunRegistryCleanupAuditRequest {
	return ACPPromptTurnRunRegistryCleanupAuditRequest{
		ACPPromptTurnRunRegistryCloseCommitRequest:             newReadyPromptTurnRunRegistryCloseCommitRequest(),
		PromptTurnRunRegistryCleanupAuditSwitchEnabled:         true,
		PromptTurnRunRegistryCleanupAuditPolicyReady:           true,
		PromptTurnRunRegistryCleanupAuditEnvelopeReady:         true,
		PromptTurnRunRegistrySingleCleanupAuditReady:           true,
		PromptTurnRunRegistryCleanupAuditRecordReady:           true,
		PromptTurnRunRegistryCleanupAuditRedactionReady:        true,
		PromptTurnRunRegistryCleanupAuditPayloadStorageEnabled: false,
	}
}

func newReadyPromptTurnRunRegistryRetentionPolicyRequest() ACPPromptTurnRunRegistryRetentionPolicyRequest {
	return ACPPromptTurnRunRegistryRetentionPolicyRequest{
		ACPPromptTurnRunRegistryCleanupAuditRequest:               newReadyPromptTurnRunRegistryCleanupAuditRequest(),
		PromptTurnRunRegistryRetentionPolicySwitchEnabled:         true,
		PromptTurnRunRegistryRetentionPolicyReady:                 true,
		PromptTurnRunRegistryRetentionEnvelopeReady:               true,
		PromptTurnRunRegistryLocalRetentionBoundaryReady:          true,
		PromptTurnRunRegistryRetentionAuditSummaryReady:           true,
		PromptTurnRunRegistryRetentionRedactionReady:              true,
		PromptTurnRunRegistryRetentionPolicyPayloadStorageEnabled: false,
	}
}

func newReadyPromptTurnRunRegistryRetentionExpiryReviewRequest() ACPPromptTurnRunRegistryRetentionExpiryReviewRequest {
	return ACPPromptTurnRunRegistryRetentionExpiryReviewRequest{
		ACPPromptTurnRunRegistryRetentionPolicyRequest:                  newReadyPromptTurnRunRegistryRetentionPolicyRequest(),
		PromptTurnRunRegistryRetentionExpiryReviewSwitchEnabled:         true,
		PromptTurnRunRegistryRetentionExpiryReviewReady:                 true,
		PromptTurnRunRegistryRetentionExpiryEnvelopeReady:               true,
		PromptTurnRunRegistryRetentionExpiryBoundaryReady:               true,
		PromptTurnRunRegistryRetentionExpiryAuditReady:                  true,
		PromptTurnRunRegistryRetentionExpiryRedactionReady:              true,
		PromptTurnRunRegistryRetentionExpiryReviewPayloadStorageEnabled: false,
	}
}

func newReadyPromptTurnRunRegistryRetentionPurgeRehearsalRequest() ACPPromptTurnRunRegistryRetentionPurgeRehearsalRequest {
	return ACPPromptTurnRunRegistryRetentionPurgeRehearsalRequest{
		ACPPromptTurnRunRegistryRetentionExpiryReviewRequest:              newReadyPromptTurnRunRegistryRetentionExpiryReviewRequest(),
		PromptTurnRunRegistryRetentionPurgeRehearsalSwitchEnabled:         true,
		PromptTurnRunRegistryRetentionPurgeRehearsalReady:                 true,
		PromptTurnRunRegistryRetentionPurgeDryRunPlanReady:                true,
		PromptTurnRunRegistryRetentionPurgeBoundaryReady:                  true,
		PromptTurnRunRegistryRetentionPurgeAuditReady:                     true,
		PromptTurnRunRegistryRetentionPurgeRedactionReady:                 true,
		PromptTurnRunRegistryRetentionPurgeRehearsalPayloadStorageEnabled: false,
	}
}

func newReadyPromptTurnRunRegistryRetentionPurgeCommitRequest() ACPPromptTurnRunRegistryRetentionPurgeCommitRequest {
	return ACPPromptTurnRunRegistryRetentionPurgeCommitRequest{
		ACPPromptTurnRunRegistryRetentionPurgeRehearsalRequest:         newReadyPromptTurnRunRegistryRetentionPurgeRehearsalRequest(),
		PromptTurnRunRegistryRetentionPurgeCommitSwitchEnabled:         true,
		PromptTurnRunRegistryRetentionPurgeCommitReady:                 true,
		PromptTurnRunRegistryRetentionPurgeCommitEnvelopeReady:         true,
		PromptTurnRunRegistryRetentionPurgeCommitBoundaryReady:         true,
		PromptTurnRunRegistryRetentionPurgeCommitAuditReady:            true,
		PromptTurnRunRegistryRetentionPurgeCommitRedactionReady:        true,
		PromptTurnRunRegistryRetentionPurgeCommitPayloadStorageEnabled: false,
	}
}

func newReadyPromptTurnRunRegistryRetentionPurgeAuditTrailRequest() ACPPromptTurnRunRegistryRetentionPurgeAuditTrailRequest {
	return ACPPromptTurnRunRegistryRetentionPurgeAuditTrailRequest{
		ACPPromptTurnRunRegistryRetentionPurgeCommitRequest:                newReadyPromptTurnRunRegistryRetentionPurgeCommitRequest(),
		PromptTurnRunRegistryRetentionPurgeAuditTrailSwitchEnabled:         true,
		PromptTurnRunRegistryRetentionPurgeAuditTrailReady:                 true,
		PromptTurnRunRegistryRetentionPurgeAuditTrailEnvelopeReady:         true,
		PromptTurnRunRegistryRetentionPurgeAuditTrailBoundaryReady:         true,
		PromptTurnRunRegistryRetentionPurgeAuditTrailRecordReady:           true,
		PromptTurnRunRegistryRetentionPurgeAuditTrailRedactionReady:        true,
		PromptTurnRunRegistryRetentionPurgeAuditTrailPayloadStorageEnabled: false,
	}
}

func newReadyPromptTurnRunRegistryRetentionPurgeAuditExportRequest() ACPPromptTurnRunRegistryRetentionPurgeAuditExportRequest {
	return ACPPromptTurnRunRegistryRetentionPurgeAuditExportRequest{
		ACPPromptTurnRunRegistryRetentionPurgeAuditTrailRequest:             newReadyPromptTurnRunRegistryRetentionPurgeAuditTrailRequest(),
		PromptTurnRunRegistryRetentionPurgeAuditExportSwitchEnabled:         true,
		PromptTurnRunRegistryRetentionPurgeAuditExportReady:                 true,
		PromptTurnRunRegistryRetentionPurgeAuditExportEnvelopeReady:         true,
		PromptTurnRunRegistryRetentionPurgeAuditExportBoundaryReady:         true,
		PromptTurnRunRegistryRetentionPurgeAuditExportRecordReady:           true,
		PromptTurnRunRegistryRetentionPurgeAuditExportRedactionReady:        true,
		PromptTurnRunRegistryRetentionPurgeAuditExportPayloadStorageEnabled: false,
	}
}

func newReadyPromptTurnRunRegistryRetentionPurgeAuditExportReviewRequest() ACPPromptTurnRunRegistryRetentionPurgeAuditExportReviewRequest {
	return ACPPromptTurnRunRegistryRetentionPurgeAuditExportReviewRequest{
		ACPPromptTurnRunRegistryRetentionPurgeAuditExportRequest:                  newReadyPromptTurnRunRegistryRetentionPurgeAuditExportRequest(),
		PromptTurnRunRegistryRetentionPurgeAuditExportReviewSwitchEnabled:         true,
		PromptTurnRunRegistryRetentionPurgeAuditExportReviewReady:                 true,
		PromptTurnRunRegistryRetentionPurgeAuditExportReviewEnvelopeReady:         true,
		PromptTurnRunRegistryRetentionPurgeAuditExportReviewBoundaryReady:         true,
		PromptTurnRunRegistryRetentionPurgeAuditExportReviewRecordReady:           true,
		PromptTurnRunRegistryRetentionPurgeAuditExportReviewRedactionReady:        true,
		PromptTurnRunRegistryRetentionPurgeAuditExportReviewPayloadStorageEnabled: false,
	}
}

func newReadyPromptTurnRunRegistryRetentionPurgeAuditExportPublishRequest() ACPPromptTurnRunRegistryRetentionPurgeAuditExportPublishRequest {
	return ACPPromptTurnRunRegistryRetentionPurgeAuditExportPublishRequest{
		ACPPromptTurnRunRegistryRetentionPurgeAuditExportReviewRequest:             newReadyPromptTurnRunRegistryRetentionPurgeAuditExportReviewRequest(),
		PromptTurnRunRegistryRetentionPurgeAuditExportPublishSwitchEnabled:         true,
		PromptTurnRunRegistryRetentionPurgeAuditExportPublishReady:                 true,
		PromptTurnRunRegistryRetentionPurgeAuditExportPublishEnvelopeReady:         true,
		PromptTurnRunRegistryRetentionPurgeAuditExportPublishBoundaryReady:         true,
		PromptTurnRunRegistryRetentionPurgeAuditExportPublishRecordReady:           true,
		PromptTurnRunRegistryRetentionPurgeAuditExportPublishRedactionReady:        true,
		PromptTurnRunRegistryRetentionPurgeAuditExportPublishPayloadStorageEnabled: false,
	}
}

func newReadyPromptTurnRunRegistryRetentionPurgeAuditExportArchiveRequest() ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchiveRequest {
	return ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchiveRequest{
		ACPPromptTurnRunRegistryRetentionPurgeAuditExportPublishRequest:            newReadyPromptTurnRunRegistryRetentionPurgeAuditExportPublishRequest(),
		PromptTurnRunRegistryRetentionPurgeAuditExportArchiveSwitchEnabled:         true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReady:                 true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchiveEnvelopeReady:         true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchiveBoundaryReady:         true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchiveRecordReady:           true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchiveRedactionReady:        true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePayloadStorageEnabled: false,
	}
}

func newReadyPromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewRequest() ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewRequest {
	return ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewRequest{
		ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchiveRequest:                  newReadyPromptTurnRunRegistryRetentionPurgeAuditExportArchiveRequest(),
		PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewSwitchEnabled:         true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewReady:                 true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewEnvelopeReady:         true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewBoundaryReady:         true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewRecordReady:           true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewRedactionReady:        true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewPayloadStorageEnabled: false,
	}
}

func newReadyPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishRequest() ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishRequest {
	return ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishRequest{
		ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewRequest:             newReadyPromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewRequest(),
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishSwitchEnabled:         true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReady:                 true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishEnvelopeReady:         true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishBoundaryReady:         true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishRecordReady:           true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishRedactionReady:        true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishPayloadStorageEnabled: false,
	}
}

func newReadyPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewRequest() ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewRequest {
	return ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewRequest{
		ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishRequest:                  newReadyPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishRequest(),
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewSwitchEnabled:         true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewReady:                 true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewEnvelopeReady:         true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewBoundaryReady:         true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewRecordReady:           true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewRedactionReady:        true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewPayloadStorageEnabled: false,
	}
}

func newReadyPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeRequest() ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeRequest {
	return ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeRequest{
		ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewRequest:                    newReadyPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewRequest(),
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeSwitchEnabled:         true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeReady:                 true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeEnvelopeReady:         true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeBoundaryReady:         true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeRecordReady:           true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeRedactionReady:        true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizePayloadStorageEnabled: false,
	}
}

func newReadyPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalRequest() ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalRequest {
	return ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalRequest{
		ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeRequest:                    newReadyPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeRequest(),
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalSwitchEnabled:         true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReady:                 true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalEnvelopeReady:         true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalBoundaryReady:         true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalRecordReady:           true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalRedactionReady:        true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalPayloadStorageEnabled: false,
	}
}

func newReadyPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpRequest() ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpRequest {
	return ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpRequest{
		ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationRequest:                    newReadyPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationRequest(),
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpSwitchEnabled:         true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpReady:                 true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpEnvelopeReady:         true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpBoundaryReady:         true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpRecordReady:           true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpRedactionReady:        true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpPayloadStorageEnabled: false,
	}
}

func newReadyPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalRequest() ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalRequest {
	return ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalRequest{
		ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpRequest:                 newReadyPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpRequest(),
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalSwitchEnabled:         true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReady:                 true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalEnvelopeReady:         true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalBoundaryReady:         true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalRecordReady:           true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalRedactionReady:        true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalPayloadStorageEnabled: false,
	}
}

func newReadyPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewRequest() ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewRequest {
	return ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewRequest{
		ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalRequest:                  newReadyPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalRequest(),
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewSwitchEnabled:         true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewReady:                 true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewEnvelopeReady:         true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewBoundaryReady:         true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewRecordReady:           true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewRedactionReady:        true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewPayloadStorageEnabled: false,
	}
}

func newReadyPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpRequest() ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpRequest {
	return ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpRequest{
		ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewRequest:                    newReadyPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewRequest(),
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpSwitchEnabled:         true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpReady:                 true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpEnvelopeReady:         true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpBoundaryReady:         true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpRecordReady:           true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpRedactionReady:        true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpPayloadStorageEnabled: false,
	}
}

func newReadyPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalRequest() ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalRequest {
	return ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalRequest{
		ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpRequest:                 newReadyPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpRequest(),
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalSwitchEnabled:         true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalReady:                 true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalEnvelopeReady:         true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalBoundaryReady:         true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalRecordReady:           true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalRedactionReady:        true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalPayloadStorageEnabled: false,
	}
}
func newReadyPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpRequest() ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpRequest {
	return ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpRequest{
		ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalRequest:                    newReadyPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalRequest(),
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpSwitchEnabled:         true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpReady:                 true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpEnvelopeReady:         true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpBoundaryReady:         true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpRecordReady:           true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpRedactionReady:        true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpPayloadStorageEnabled: false,
	}
}
func newReadyPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalRequest() ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalRequest {
	return ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalRequest{
		ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpRequest:                 newReadyPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpRequest(),
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalSwitchEnabled:         true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalReady:                 true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalEnvelopeReady:         true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalBoundaryReady:         true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalRecordReady:           true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalRedactionReady:        true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalPayloadStorageEnabled: false,
	}
}

func newReadyPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpRequest() ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpRequest {
	return ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpRequest{
		ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalRequest:                    newReadyPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalRequest(),
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpSwitchEnabled:         true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpReady:                 true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpEnvelopeReady:         true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpBoundaryReady:         true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpRecordReady:           true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpRedactionReady:        true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpPayloadStorageEnabled: false,
	}
}

func newReadyPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalRequest() ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalRequest {
	return ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalRequest{
		ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpRequest:                 newReadyPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpRequest(),
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalSwitchEnabled:         true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalReady:                 true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalEnvelopeReady:         true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalBoundaryReady:         true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalRecordReady:           true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalRedactionReady:        true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalPayloadStorageEnabled: false,
	}
}

func TestACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalReportsBlockedChecks(t *testing.T) {
	request := newPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalRequestForSession("session-secret", "run-secret")
	request.Source = MethodSessionPrompt
	request.StopReason = StopReasonRefusal
	request.ToolCallBudget = 1
	report, err := NewACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinal().Evaluate(request)
	if err != nil {
		t.Fatalf("Evaluate prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final follow-up final follow-up final: %v", err)
	}
	if report.Mode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_follow_up_final" ||
		report.Readiness != "prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_follow_up_final_blocked" ||
		report.SafeSummary != "prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final follow-up final follow-up final fixture blocked" ||
		len(report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalChecks) != 75 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalMode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_follow_up_final" ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalReady ||
		!report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalSkeleton ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalAllowed ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalMethodCallable ||
		!report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalEvaluatesPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUp ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpReady ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalBlockedReasonCount != 7 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalCheckCount != 75 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalCallsAdapter ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalConsumesAdapterResult ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalStartsRunner ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFlushesPendingResponse ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalCompletesPrompt ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalDispatchesClientResponse ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalClosesRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalCleansRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalAppliesRetention ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalDeletesExpiredEntries ||
		report.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalContent ||
		report.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalPayload ||
		report.SessionID != "session-secret" ||
		report.AdapterRunID != "run-secret" ||
		report.ToolCallBudget != 1 {
		t.Fatalf("unexpected prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final follow-up final follow-up final report: %#v", report)
	}
	for _, reason := range []string{
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_follow_up_final_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_follow_up_final_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_follow_up_final_switch_disabled",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_follow_up_final_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_follow_up_final_envelope_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_follow_up_final_boundary_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_follow_up_final_record_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_follow_up_final_redaction_not_ready",
	} {
		if !containsString(report.BlockedReasons, reason) {
			t.Fatalf("prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final follow-up final follow-up final missing blocked reason %q: %#v", reason, report.BlockedReasons)
		}
	}

	readyReport, err := NewACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinal().Evaluate(newReadyPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalRequest())
	if err != nil {
		t.Fatalf("Evaluate prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final follow-up final follow-up final ready case: %v", err)
	}
	if readyReport.Readiness != "prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_follow_up_final_ready" ||
		readyReport.SafeSummary != "prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final follow-up final follow-up final fixture ready" ||
		len(readyReport.BlockedReasons) != 0 ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalReady ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalAllowed ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpReady ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalNoStorePolicyReady ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalCallsAdapter ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalConsumesAdapterResult ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalStartsRunner ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalClosesRunRegistry ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalCleansRunRegistry ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalAppliesRetention ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalDeletesExpiredEntries ||
		readyReport.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalContent ||
		readyReport.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalPayload {
		t.Fatalf("unexpected ready prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final follow-up final follow-up final report: %#v", readyReport)
	}

	blockedRequest := newReadyPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalRequest()
	blockedRequest.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalPayloadStorageEnabled = true
	blockedReport, err := NewACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinal().Evaluate(blockedRequest)
	if err != nil {
		t.Fatalf("Evaluate prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final follow-up final follow-up final blocked case: %v", err)
	}
	blockedReasons := strings.Join(blockedReport.BlockedReasons, ",")
	if !strings.Contains(blockedReasons, "prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_follow_up_final_no_store_policy_not_ready") ||
		!strings.Contains(blockedReasons, "prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_follow_up_final_payload_storage_enabled") ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalAllowed ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalCallsAdapter ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalStartsRunner ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalClosesRunRegistry ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalCleansRunRegistry ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalAppliesRetention ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalDeletesExpiredEntries ||
		blockedReport.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalContent ||
		blockedReport.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalPayload {
		t.Fatalf("unexpected blocked prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final follow-up final follow-up final report: %#v", blockedReport)
	}

	negativeRequest := ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalRequest{}
	negativeRequest.ToolCallBudget = -1
	if _, err := NewACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinal().Evaluate(negativeRequest); err == nil || !strings.Contains(err.Error(), "counts must be non-negative") {
		t.Fatalf("expected negative tool call budget error, got %v", err)
	}

	srv := NewServer("test")
	sessionID := createSessionForTest(t, srv)
	if _, err := srv.NewPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalReport(newPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalRequestForSession("missing-session", "")); err == nil {
		t.Fatal("expected unknown session error")
	}
	if _, err := srv.NewPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalReport(newPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalRequestForSession(sessionID, "missing-run")); err == nil {
		t.Fatal("expected adapter run mismatch error")
	}
	run, err := srv.beginPromptRun(sessionID, json.RawMessage(`"prompt-1"`))
	if err != nil {
		t.Fatalf("beginPromptRun: %v", err)
	}
	defer func() {
		_, _, _ = srv.finishPromptRun(sessionID, run.ID, StopReasonRefusal, "prompt_run_registry_non_executing_skeleton")
	}()
	report, err = srv.NewPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalReport(newPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalRequestForSession(sessionID, run.ID))
	if err != nil {
		t.Fatalf("NewPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalReport: %v", err)
	}
	if !report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalSkeleton ||
		report.SessionID != sessionID ||
		report.AdapterRunID != run.ID ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalBlockedReasonCount != 7 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalCheckCount != 75 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalCallsAdapter ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalStartsRunner ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalClosesRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalCleansRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalAppliesRetention ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalDeletesExpiredEntries ||
		report.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalContent ||
		report.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalPayload {
		t.Fatalf("unexpected server prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final follow-up final follow-up final report: %#v", report)
	}
}

func TestACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpReportsBlockedChecks(t *testing.T) {
	request := newPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpRequestForSession("session-secret", "run-secret")
	request.Source = MethodSessionPrompt
	request.StopReason = StopReasonRefusal
	request.ToolCallBudget = 1
	report, err := NewACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUp().Evaluate(request)
	if err != nil {
		t.Fatalf("Evaluate prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final follow-up final follow-up final follow-up: %v", err)
	}
	if report.Mode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_follow_up_final_follow_up" ||
		report.Readiness != "prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_follow_up_final_follow_up_blocked" ||
		report.SafeSummary != "prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final follow-up final follow-up final follow-up fixture blocked" ||
		len(report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpChecks) != 76 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpMode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_follow_up_final_follow_up" ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpReady ||
		!report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpSkeleton ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpAllowed ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpMethodCallable ||
		!report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpEvaluatesPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinal ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalReady ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpBlockedReasonCount != 7 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpCheckCount != 76 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpCallsAdapter ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpConsumesAdapterResult ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpStartsRunner ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFlushesPendingResponse ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpCompletesPrompt ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpDispatchesClientResponse ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpClosesRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpCleansRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpAppliesRetention ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpDeletesExpiredEntries ||
		report.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpContent ||
		report.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpPayload ||
		report.SessionID != "session-secret" ||
		report.AdapterRunID != "run-secret" ||
		report.ToolCallBudget != 1 {
		t.Fatalf("unexpected prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final follow-up final follow-up final follow-up report: %#v", report)
	}
	for _, reason := range []string{
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_follow_up_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_follow_up_final_follow_up_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_follow_up_final_follow_up_switch_disabled",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_follow_up_final_follow_up_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_follow_up_final_follow_up_envelope_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_follow_up_final_follow_up_boundary_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_follow_up_final_follow_up_record_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_follow_up_final_follow_up_redaction_not_ready",
	} {
		if !containsString(report.BlockedReasons, reason) {
			t.Fatalf("prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final follow-up final follow-up final follow-up missing blocked reason %q: %#v", reason, report.BlockedReasons)
		}
	}

	readyReport, err := NewACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUp().Evaluate(newReadyPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpRequest())
	if err != nil {
		t.Fatalf("Evaluate prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final follow-up final follow-up final follow-up ready case: %v", err)
	}
	if readyReport.Readiness != "prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_follow_up_final_follow_up_ready" ||
		readyReport.SafeSummary != "prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final follow-up final follow-up final follow-up fixture ready" ||
		len(readyReport.BlockedReasons) != 0 ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpReady ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpAllowed ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalReady ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpNoStorePolicyReady ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpCallsAdapter ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpConsumesAdapterResult ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpStartsRunner ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpClosesRunRegistry ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpCleansRunRegistry ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpAppliesRetention ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpDeletesExpiredEntries ||
		readyReport.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpContent ||
		readyReport.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpPayload {
		t.Fatalf("unexpected ready prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final follow-up final follow-up final follow-up report: %#v", readyReport)
	}

	blockedRequest := newReadyPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpRequest()
	blockedRequest.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpPayloadStorageEnabled = true
	blockedReport, err := NewACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUp().Evaluate(blockedRequest)
	if err != nil {
		t.Fatalf("Evaluate prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final follow-up final follow-up final follow-up blocked case: %v", err)
	}
	blockedReasons := strings.Join(blockedReport.BlockedReasons, ",")
	if !strings.Contains(blockedReasons, "prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_follow_up_final_follow_up_no_store_policy_not_ready") ||
		!strings.Contains(blockedReasons, "prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_follow_up_final_follow_up_payload_storage_enabled") ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpAllowed ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpCallsAdapter ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpStartsRunner ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpClosesRunRegistry ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpCleansRunRegistry ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpAppliesRetention ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpDeletesExpiredEntries ||
		blockedReport.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpContent ||
		blockedReport.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpPayload {
		t.Fatalf("unexpected blocked prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final follow-up final follow-up final follow-up report: %#v", blockedReport)
	}

	negativeRequest := ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpRequest{}
	negativeRequest.ToolCallBudget = -1
	if _, err := NewACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUp().Evaluate(negativeRequest); err == nil || !strings.Contains(err.Error(), "counts must be non-negative") {
		t.Fatalf("expected negative tool call budget error, got %v", err)
	}

	srv := NewServer("test")
	sessionID := createSessionForTest(t, srv)
	if _, err := srv.NewPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpReport(newPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpRequestForSession("missing-session", "")); err == nil {
		t.Fatal("expected unknown session error")
	}
	if _, err := srv.NewPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpReport(newPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpRequestForSession(sessionID, "missing-run")); err == nil {
		t.Fatal("expected adapter run mismatch error")
	}
	run, err := srv.beginPromptRun(sessionID, json.RawMessage(`"prompt-1"`))
	if err != nil {
		t.Fatalf("beginPromptRun: %v", err)
	}
	defer func() {
		_, _, _ = srv.finishPromptRun(sessionID, run.ID, StopReasonRefusal, "prompt_run_registry_non_executing_skeleton")
	}()
	report, err = srv.NewPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpReport(newPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpRequestForSession(sessionID, run.ID))
	if err != nil {
		t.Fatalf("NewPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpReport: %v", err)
	}
	if !report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpSkeleton ||
		report.SessionID != sessionID ||
		report.AdapterRunID != run.ID ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpBlockedReasonCount != 7 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpCheckCount != 76 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpCallsAdapter ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpStartsRunner ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpClosesRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpCleansRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpAppliesRetention ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpDeletesExpiredEntries ||
		report.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpContent ||
		report.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpPayload {
		t.Fatalf("unexpected server prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final follow-up final follow-up final follow-up report: %#v", report)
	}
}
func TestACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalReportsBlockedChecks(t *testing.T) {
	request := newPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalRequestForSession("session-secret", "run-secret")
	request.Source = MethodSessionPrompt
	request.StopReason = StopReasonRefusal
	request.ToolCallBudget = 1
	report, err := NewACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinal().Evaluate(request)
	if err != nil {
		t.Fatalf("Evaluate prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final follow-up final follow-up final follow-up final: %v", err)
	}
	if report.Mode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_follow_up_final_follow_up_final" ||
		report.Readiness != "prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_follow_up_final_follow_up_final_blocked" ||
		report.SafeSummary != "prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final follow-up final follow-up final follow-up final fixture blocked" ||
		len(report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalChecks) != 77 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalMode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_follow_up_final_follow_up_final" ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalReady ||
		!report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalSkeleton ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalAllowed ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalMethodCallable ||
		!report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalEvaluatesPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinal ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpReady ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalBlockedReasonCount != 7 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalCheckCount != 77 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalCallsAdapter ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalConsumesAdapterResult ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalStartsRunner ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFlushesPendingResponse ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalCompletesPrompt ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalDispatchesClientResponse ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalClosesRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalCleansRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalAppliesRetention ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalDeletesExpiredEntries ||
		report.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalContent ||
		report.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalPayload ||
		report.SessionID != "session-secret" ||
		report.AdapterRunID != "run-secret" ||
		report.ToolCallBudget != 1 {
		t.Fatalf("unexpected prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final follow-up final follow-up final follow-up final report: %#v", report)
	}
	for _, reason := range []string{
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_follow_up_final_follow_up_final_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_follow_up_final_follow_up_final_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_follow_up_final_follow_up_final_switch_disabled",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_follow_up_final_follow_up_final_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_follow_up_final_follow_up_final_envelope_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_follow_up_final_follow_up_final_boundary_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_follow_up_final_follow_up_final_record_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_follow_up_final_follow_up_final_redaction_not_ready",
	} {
		if !containsString(report.BlockedReasons, reason) {
			t.Fatalf("prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final follow-up final follow-up final follow-up final missing blocked reason %q: %#v", reason, report.BlockedReasons)
		}
	}

	readyReport, err := NewACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinal().Evaluate(newReadyPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalRequest())
	if err != nil {
		t.Fatalf("Evaluate prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final follow-up final follow-up final follow-up final ready case: %v", err)
	}
	if readyReport.Readiness != "prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_follow_up_final_follow_up_final_ready" ||
		readyReport.SafeSummary != "prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final follow-up final follow-up final follow-up final fixture ready" ||
		len(readyReport.BlockedReasons) != 0 ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalReady ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalAllowed ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpReady ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalNoStorePolicyReady ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalCallsAdapter ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalConsumesAdapterResult ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalStartsRunner ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalClosesRunRegistry ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalCleansRunRegistry ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalAppliesRetention ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalDeletesExpiredEntries ||
		readyReport.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalContent ||
		readyReport.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalPayload {
		t.Fatalf("unexpected ready prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final follow-up final follow-up final follow-up final report: %#v", readyReport)
	}

	blockedRequest := newReadyPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalRequest()
	blockedRequest.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalPayloadStorageEnabled = true
	blockedReport, err := NewACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinal().Evaluate(blockedRequest)
	if err != nil {
		t.Fatalf("Evaluate prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final follow-up final follow-up final follow-up final blocked case: %v", err)
	}
	blockedReasons := strings.Join(blockedReport.BlockedReasons, ",")
	if !strings.Contains(blockedReasons, "prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_follow_up_final_follow_up_final_no_store_policy_not_ready") ||
		!strings.Contains(blockedReasons, "prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_follow_up_final_follow_up_final_payload_storage_enabled") ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalAllowed ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalCallsAdapter ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalStartsRunner ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalClosesRunRegistry ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalCleansRunRegistry ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalAppliesRetention ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalDeletesExpiredEntries ||
		blockedReport.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalContent ||
		blockedReport.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalPayload {
		t.Fatalf("unexpected blocked prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final follow-up final follow-up final follow-up final report: %#v", blockedReport)
	}

	negativeRequest := ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalRequest{}
	negativeRequest.ToolCallBudget = -1
	if _, err := NewACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinal().Evaluate(negativeRequest); err == nil || !strings.Contains(err.Error(), "counts must be non-negative") {
		t.Fatalf("expected negative tool call budget error, got %v", err)
	}

	srv := NewServer("test")
	sessionID := createSessionForTest(t, srv)
	if _, err := srv.NewPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalReport(newPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalRequestForSession("missing-session", "")); err == nil {
		t.Fatal("expected unknown session error")
	}
	if _, err := srv.NewPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalReport(newPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalRequestForSession(sessionID, "missing-run")); err == nil {
		t.Fatal("expected adapter run mismatch error")
	}
	run, err := srv.beginPromptRun(sessionID, json.RawMessage(`"prompt-1"`))
	if err != nil {
		t.Fatalf("beginPromptRun: %v", err)
	}
	defer func() {
		_, _, _ = srv.finishPromptRun(sessionID, run.ID, StopReasonRefusal, "prompt_run_registry_non_executing_skeleton")
	}()
	report, err = srv.NewPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalReport(newPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalRequestForSession(sessionID, run.ID))
	if err != nil {
		t.Fatalf("NewPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalReport: %v", err)
	}
	if !report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalSkeleton ||
		report.SessionID != sessionID ||
		report.AdapterRunID != run.ID ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalBlockedReasonCount != 7 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalCheckCount != 77 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalCallsAdapter ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalStartsRunner ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalClosesRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalCleansRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalAppliesRetention ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalDeletesExpiredEntries ||
		report.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalContent ||
		report.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalPayload {
		t.Fatalf("unexpected server prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final follow-up final follow-up final follow-up final report: %#v", report)
	}
}
func TestACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpReportsBlockedChecks(t *testing.T) {
	request := newPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpRequestForSession("session-secret", "run-secret")
	request.Source = MethodSessionPrompt
	request.StopReason = StopReasonRefusal
	request.ToolCallBudget = 1
	report, err := NewACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUp().Evaluate(request)
	if err != nil {
		t.Fatalf("Evaluate prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final follow-up final follow-up final follow-up final follow-up: %v", err)
	}
	if report.Mode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_follow_up_final_follow_up_final_follow_up" ||
		report.Readiness != "prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_follow_up_final_follow_up_final_follow_up_blocked" ||
		report.SafeSummary != "prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final follow-up final follow-up final follow-up final follow-up fixture blocked" ||
		len(report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpChecks) != 78 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpMode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_follow_up_final_follow_up_final_follow_up" ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpReady ||
		!report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpSkeleton ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpAllowed ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpMethodCallable ||
		!report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpEvaluatesPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUp ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalReady ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpBlockedReasonCount != 7 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpCheckCount != 78 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpCallsAdapter ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpConsumesAdapterResult ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpStartsRunner ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFlushesPendingResponse ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpCompletesPrompt ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpDispatchesClientResponse ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpClosesRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpCleansRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpAppliesRetention ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpDeletesExpiredEntries ||
		report.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpContent ||
		report.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpPayload ||
		report.SessionID != "session-secret" ||
		report.AdapterRunID != "run-secret" ||
		report.ToolCallBudget != 1 {
		t.Fatalf("unexpected prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final follow-up final follow-up final follow-up final follow-up report: %#v", report)
	}
	for _, reason := range []string{
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_follow_up_final_follow_up_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_follow_up_final_follow_up_final_follow_up_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_follow_up_final_follow_up_final_follow_up_switch_disabled",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_follow_up_final_follow_up_final_follow_up_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_follow_up_final_follow_up_final_follow_up_envelope_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_follow_up_final_follow_up_final_follow_up_boundary_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_follow_up_final_follow_up_final_follow_up_record_not_ready",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_follow_up_final_follow_up_final_follow_up_redaction_not_ready",
	} {
		if !containsString(report.BlockedReasons, reason) {
			t.Fatalf("prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final follow-up final follow-up final follow-up final follow-up missing blocked reason %q: %#v", reason, report.BlockedReasons)
		}
	}

	readyReport, err := NewACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUp().Evaluate(newReadyPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpRequest())
	if err != nil {
		t.Fatalf("Evaluate prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final follow-up final follow-up final follow-up final follow-up ready case: %v", err)
	}
	if readyReport.Readiness != "prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_follow_up_final_follow_up_final_follow_up_ready" ||
		readyReport.SafeSummary != "prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final follow-up final follow-up final follow-up final follow-up fixture ready" ||
		len(readyReport.BlockedReasons) != 0 ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpReady ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpAllowed ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalReady ||
		!readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpNoStorePolicyReady ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpCallsAdapter ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpConsumesAdapterResult ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpStartsRunner ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpClosesRunRegistry ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpCleansRunRegistry ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpAppliesRetention ||
		readyReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpDeletesExpiredEntries ||
		readyReport.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpContent ||
		readyReport.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpPayload {
		t.Fatalf("unexpected ready prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final follow-up final follow-up final follow-up final follow-up report: %#v", readyReport)
	}

	blockedRequest := newReadyPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpRequest()
	blockedRequest.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpPayloadStorageEnabled = true
	blockedReport, err := NewACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUp().Evaluate(blockedRequest)
	if err != nil {
		t.Fatalf("Evaluate prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final follow-up final follow-up final follow-up final follow-up blocked case: %v", err)
	}
	blockedReasons := strings.Join(blockedReport.BlockedReasons, ",")
	if !strings.Contains(blockedReasons, "prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_follow_up_final_follow_up_final_follow_up_no_store_policy_not_ready") ||
		!strings.Contains(blockedReasons, "prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_follow_up_final_follow_up_final_follow_up_payload_storage_enabled") ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpAllowed ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpCallsAdapter ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpStartsRunner ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpClosesRunRegistry ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpCleansRunRegistry ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpAppliesRetention ||
		blockedReport.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpDeletesExpiredEntries ||
		blockedReport.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpContent ||
		blockedReport.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpPayload {
		t.Fatalf("unexpected blocked prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final follow-up final follow-up final follow-up final follow-up report: %#v", blockedReport)
	}

	negativeRequest := ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpRequest{}
	negativeRequest.ToolCallBudget = -1
	if _, err := NewACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUp().Evaluate(negativeRequest); err == nil || !strings.Contains(err.Error(), "counts must be non-negative") {
		t.Fatalf("expected negative tool call budget error, got %v", err)
	}

	srv := NewServer("test")
	sessionID := createSessionForTest(t, srv)
	if _, err := srv.NewPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpReport(newPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpRequestForSession("missing-session", "")); err == nil {
		t.Fatal("expected unknown session error")
	}
	if _, err := srv.NewPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpReport(newPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpRequestForSession(sessionID, "missing-run")); err == nil {
		t.Fatal("expected adapter run mismatch error")
	}
	run, err := srv.beginPromptRun(sessionID, json.RawMessage(`"prompt-1"`))
	if err != nil {
		t.Fatalf("beginPromptRun: %v", err)
	}
	defer func() {
		_, _, _ = srv.finishPromptRun(sessionID, run.ID, StopReasonRefusal, "prompt_run_registry_non_executing_skeleton")
	}()
	report, err = srv.NewPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpReport(newPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpRequestForSession(sessionID, run.ID))
	if err != nil {
		t.Fatalf("NewPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpReport: %v", err)
	}
	if !report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpSkeleton ||
		report.SessionID != sessionID ||
		report.AdapterRunID != run.ID ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpBlockedReasonCount != 7 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpCheckCount != 78 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpCallsAdapter ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpStartsRunner ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpClosesRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpCleansRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpAppliesRetention ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpDeletesExpiredEntries ||
		report.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpContent ||
		report.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpPayload {
		t.Fatalf("unexpected server prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final follow-up final follow-up final follow-up final follow-up report: %#v", report)
	}
}

func newReadyPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpRequest() ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpRequest {
	return ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpRequest{
		ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalRequest:                    newReadyPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalRequest(),
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpSwitchEnabled:         true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpReady:                 true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpEnvelopeReady:         true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpBoundaryReady:         true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpRecordReady:           true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpRedactionReady:        true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpPayloadStorageEnabled: false,
	}
}
func newReadyPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalRequest() ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalRequest {
	return ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalRequest{
		ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpRequest:                 newReadyPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpRequest(),
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalSwitchEnabled:         true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalReady:                 true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalEnvelopeReady:         true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalBoundaryReady:         true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalRecordReady:           true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalRedactionReady:        true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalPayloadStorageEnabled: false,
	}
}

func newReadyPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpRequest() ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpRequest {
	return ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpRequest{
		ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalRequest:                    newReadyPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalRequest(),
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpSwitchEnabled:         true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpReady:                 true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpEnvelopeReady:         true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpBoundaryReady:         true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpRecordReady:           true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpRedactionReady:        true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpPayloadStorageEnabled: false,
	}
}
func newReadyPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalRequest() ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalRequest {
	return ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalRequest{
		ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpRequest:                 newReadyPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpRequest(),
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalSwitchEnabled:         true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalReady:                 true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalEnvelopeReady:         true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalBoundaryReady:         true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalRecordReady:           true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalRedactionReady:        true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalPayloadStorageEnabled: false,
	}
}
func newReadyPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpRequest() ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpRequest {
	return ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpRequest{
		ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalRequest:                    newReadyPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalRequest(),
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpSwitchEnabled:         true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpReady:                 true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpEnvelopeReady:         true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpBoundaryReady:         true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpRecordReady:           true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpRedactionReady:        true,
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpPayloadStorageEnabled: false,
	}
}

func newPromptTurnCompletionQuarantineRequestForSession(sessionID, runID string) ACPPromptTurnCompletionQuarantineRequest {
	return ACPPromptTurnCompletionQuarantineRequest{
		ACPPromptRunnerResponseDispatchQuarantineRequest: newResponseDispatchQuarantineRequestForSession(sessionID, runID),
	}
}

func newPromptTurnFinalResponseHandoffRequestForSession(sessionID, runID string) ACPPromptTurnFinalResponseHandoffRequest {
	return ACPPromptTurnFinalResponseHandoffRequest{
		ACPPromptTurnCompletionQuarantineRequest: newPromptTurnCompletionQuarantineRequestForSession(sessionID, runID),
	}
}

func newPromptTurnResponseCommitQuarantineRequestForSession(sessionID, runID string) ACPPromptTurnResponseCommitQuarantineRequest {
	return ACPPromptTurnResponseCommitQuarantineRequest{
		ACPPromptTurnFinalResponseHandoffRequest: newPromptTurnFinalResponseHandoffRequestForSession(sessionID, runID),
	}
}

func newPromptTurnTerminalResponseDeliveryRequestForSession(sessionID, runID string) ACPPromptTurnTerminalResponseDeliveryRequest {
	return ACPPromptTurnTerminalResponseDeliveryRequest{
		ACPPromptTurnResponseCommitQuarantineRequest: newPromptTurnResponseCommitQuarantineRequestForSession(sessionID, runID),
	}
}

func newPromptTurnCompletionStateCommitRequestForSession(sessionID, runID string) ACPPromptTurnCompletionStateCommitRequest {
	return ACPPromptTurnCompletionStateCommitRequest{
		ACPPromptTurnTerminalResponseDeliveryRequest: newPromptTurnTerminalResponseDeliveryRequestForSession(sessionID, runID),
	}
}

func newPromptTurnLifecycleCloseRequestForSession(sessionID, runID string) ACPPromptTurnLifecycleCloseRequest {
	return ACPPromptTurnLifecycleCloseRequest{
		ACPPromptTurnCompletionStateCommitRequest: newPromptTurnCompletionStateCommitRequestForSession(sessionID, runID),
	}
}

func newPromptTurnRunRegistryFinalizerRequestForSession(sessionID, runID string) ACPPromptTurnRunRegistryFinalizerRequest {
	return ACPPromptTurnRunRegistryFinalizerRequest{
		ACPPromptTurnLifecycleCloseRequest: newPromptTurnLifecycleCloseRequestForSession(sessionID, runID),
	}
}

func newPromptTurnRunRegistryCloseCommitRequestForSession(sessionID, runID string) ACPPromptTurnRunRegistryCloseCommitRequest {
	return ACPPromptTurnRunRegistryCloseCommitRequest{
		ACPPromptTurnRunRegistryFinalizerRequest: newPromptTurnRunRegistryFinalizerRequestForSession(sessionID, runID),
	}
}

func newPromptTurnRunRegistryCleanupAuditRequestForSession(sessionID, runID string) ACPPromptTurnRunRegistryCleanupAuditRequest {
	return ACPPromptTurnRunRegistryCleanupAuditRequest{
		ACPPromptTurnRunRegistryCloseCommitRequest: newPromptTurnRunRegistryCloseCommitRequestForSession(sessionID, runID),
	}
}

func newPromptTurnRunRegistryRetentionPolicyRequestForSession(sessionID, runID string) ACPPromptTurnRunRegistryRetentionPolicyRequest {
	return ACPPromptTurnRunRegistryRetentionPolicyRequest{
		ACPPromptTurnRunRegistryCleanupAuditRequest: newPromptTurnRunRegistryCleanupAuditRequestForSession(sessionID, runID),
	}
}

func newPromptTurnRunRegistryRetentionExpiryReviewRequestForSession(sessionID, runID string) ACPPromptTurnRunRegistryRetentionExpiryReviewRequest {
	return ACPPromptTurnRunRegistryRetentionExpiryReviewRequest{
		ACPPromptTurnRunRegistryRetentionPolicyRequest: newPromptTurnRunRegistryRetentionPolicyRequestForSession(sessionID, runID),
	}
}

func newPromptTurnRunRegistryRetentionPurgeRehearsalRequestForSession(sessionID, runID string) ACPPromptTurnRunRegistryRetentionPurgeRehearsalRequest {
	return ACPPromptTurnRunRegistryRetentionPurgeRehearsalRequest{
		ACPPromptTurnRunRegistryRetentionExpiryReviewRequest: newPromptTurnRunRegistryRetentionExpiryReviewRequestForSession(sessionID, runID),
	}
}

func newPromptTurnRunRegistryRetentionPurgeCommitRequestForSession(sessionID, runID string) ACPPromptTurnRunRegistryRetentionPurgeCommitRequest {
	return ACPPromptTurnRunRegistryRetentionPurgeCommitRequest{
		ACPPromptTurnRunRegistryRetentionPurgeRehearsalRequest: newPromptTurnRunRegistryRetentionPurgeRehearsalRequestForSession(sessionID, runID),
	}
}

func newPromptTurnRunRegistryRetentionPurgeAuditTrailRequestForSession(sessionID, runID string) ACPPromptTurnRunRegistryRetentionPurgeAuditTrailRequest {
	return ACPPromptTurnRunRegistryRetentionPurgeAuditTrailRequest{
		ACPPromptTurnRunRegistryRetentionPurgeCommitRequest: newPromptTurnRunRegistryRetentionPurgeCommitRequestForSession(sessionID, runID),
	}
}

func newPromptTurnRunRegistryRetentionPurgeAuditExportRequestForSession(sessionID, runID string) ACPPromptTurnRunRegistryRetentionPurgeAuditExportRequest {
	return ACPPromptTurnRunRegistryRetentionPurgeAuditExportRequest{
		ACPPromptTurnRunRegistryRetentionPurgeAuditTrailRequest: newPromptTurnRunRegistryRetentionPurgeAuditTrailRequestForSession(sessionID, runID),
	}
}

func newPromptTurnRunRegistryRetentionPurgeAuditExportReviewRequestForSession(sessionID, runID string) ACPPromptTurnRunRegistryRetentionPurgeAuditExportReviewRequest {
	return ACPPromptTurnRunRegistryRetentionPurgeAuditExportReviewRequest{
		ACPPromptTurnRunRegistryRetentionPurgeAuditExportRequest:                  newPromptTurnRunRegistryRetentionPurgeAuditExportRequestForSession(sessionID, runID),
		PromptTurnRunRegistryRetentionPurgeAuditExportReviewPayloadStorageEnabled: false,
	}
}

func newPromptTurnRunRegistryRetentionPurgeAuditExportPublishRequestForSession(sessionID, runID string) ACPPromptTurnRunRegistryRetentionPurgeAuditExportPublishRequest {
	return ACPPromptTurnRunRegistryRetentionPurgeAuditExportPublishRequest{
		ACPPromptTurnRunRegistryRetentionPurgeAuditExportReviewRequest:             newPromptTurnRunRegistryRetentionPurgeAuditExportReviewRequestForSession(sessionID, runID),
		PromptTurnRunRegistryRetentionPurgeAuditExportPublishPayloadStorageEnabled: false,
	}
}

func newPromptTurnRunRegistryRetentionPurgeAuditExportArchiveRequestForSession(sessionID, runID string) ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchiveRequest {
	return ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchiveRequest{
		ACPPromptTurnRunRegistryRetentionPurgeAuditExportPublishRequest:            newPromptTurnRunRegistryRetentionPurgeAuditExportPublishRequestForSession(sessionID, runID),
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePayloadStorageEnabled: false,
	}
}

func newPromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewRequestForSession(sessionID, runID string) ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewRequest {
	return ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewRequest{
		ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchiveRequest:                  newPromptTurnRunRegistryRetentionPurgeAuditExportArchiveRequestForSession(sessionID, runID),
		PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewPayloadStorageEnabled: false,
	}
}

func newPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishRequestForSession(sessionID, runID string) ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishRequest {
	return ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishRequest{
		ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewRequest:             newPromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewRequestForSession(sessionID, runID),
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishPayloadStorageEnabled: false,
	}
}

func newPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewRequestForSession(sessionID, runID string) ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewRequest {
	return ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewRequest{
		ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishRequest:                  newPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishRequestForSession(sessionID, runID),
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewPayloadStorageEnabled: false,
	}
}

func newPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeRequestForSession(sessionID, runID string) ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeRequest {
	return ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeRequest{
		ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewRequest:                    newPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewRequestForSession(sessionID, runID),
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizePayloadStorageEnabled: false,
	}
}

func newPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalRequestForSession(sessionID, runID string) ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalRequest {
	return ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalRequest{
		ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeRequest:                    newPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeRequestForSession(sessionID, runID),
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalPayloadStorageEnabled: false,
	}
}

func newPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpRequestForSession(sessionID, runID string) ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpRequest {
	return ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpRequest{
		ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationRequest:                    newPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationRequestForSession(sessionID, runID),
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpPayloadStorageEnabled: false,
	}
}

func newPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalRequestForSession(sessionID, runID string) ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalRequest {
	return ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalRequest{
		ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpRequest:                 newPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpRequestForSession(sessionID, runID),
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalPayloadStorageEnabled: false,
	}
}

func newPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewRequestForSession(sessionID, runID string) ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewRequest {
	return ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewRequest{
		ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalRequest:                  newPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalRequestForSession(sessionID, runID),
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewPayloadStorageEnabled: false,
	}
}

func newPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpRequestForSession(sessionID, runID string) ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpRequest {
	return ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpRequest{
		ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewRequest:                    newPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewRequestForSession(sessionID, runID),
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpPayloadStorageEnabled: false,
	}
}

func newPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalRequestForSession(sessionID, runID string) ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalRequest {
	return ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalRequest{
		ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpRequest:                 newPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpRequestForSession(sessionID, runID),
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalPayloadStorageEnabled: false,
	}
}
func newPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpRequestForSession(sessionID, runID string) ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpRequest {
	return ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpRequest{
		ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalRequest:                    newPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalRequestForSession(sessionID, runID),
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpPayloadStorageEnabled: false,
	}
}
func newPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalRequestForSession(sessionID, runID string) ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalRequest {
	return ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalRequest{
		ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpRequest:                 newPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpRequestForSession(sessionID, runID),
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalPayloadStorageEnabled: false,
	}
}

func newPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpRequestForSession(sessionID, runID string) ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpRequest {
	return ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpRequest{
		ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalRequest:                    newPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalRequestForSession(sessionID, runID),
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpPayloadStorageEnabled: false,
	}
}

func newPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalRequestForSession(sessionID, runID string) ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalRequest {
	return ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalRequest{
		ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpRequest:                 newPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpRequestForSession(sessionID, runID),
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalPayloadStorageEnabled: false,
	}
}

func newPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpRequestForSession(sessionID, runID string) ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpRequest {
	return ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpRequest{
		ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalRequest:                    newPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalRequestForSession(sessionID, runID),
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpPayloadStorageEnabled: false,
	}
}
func newPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalRequestForSession(sessionID, runID string) ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalRequest {
	return ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalRequest{
		ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpRequest:                 newPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpRequestForSession(sessionID, runID),
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalPayloadStorageEnabled: false,
	}
}

func newPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpRequestForSession(sessionID, runID string) ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpRequest {
	return ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpRequest{
		ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalRequest:                    newPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalRequestForSession(sessionID, runID),
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpPayloadStorageEnabled: false,
	}
}
func newPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalRequestForSession(sessionID, runID string) ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalRequest {
	return ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalRequest{
		ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpRequest:                 newPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpRequestForSession(sessionID, runID),
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalPayloadStorageEnabled: false,
	}
}
func newPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpRequestForSession(sessionID, runID string) ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpRequest {
	return ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpRequest{
		ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalRequest:                    newPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalRequestForSession(sessionID, runID),
		PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpPayloadStorageEnabled: false,
	}
}

func TestACPRunnerPreflightGateReportsBlockedReadiness(t *testing.T) {
	srv := NewServer("test")
	sessionID := createSessionForTest(t, srv)
	run, err := srv.beginPromptRun(sessionID, json.RawMessage(`"prompt-1"`))
	if err != nil {
		t.Fatalf("beginPromptRun: %v", err)
	}
	defer func() {
		_, _, _ = srv.finishPromptRun(sessionID, run.ID, StopReasonRefusal, "prompt_run_registry_non_executing_skeleton")
	}()

	report, err := srv.NewRunnerPreflightReport(ACPRunnerPreflightRequest{
		SessionID:    sessionID,
		AdapterRunID: run.ID,
	})
	if err != nil {
		t.Fatalf("NewRunnerPreflightReport: %v", err)
	}
	if report.Mode != "non_executing_runner_preflight" ||
		report.SessionID != sessionID ||
		report.AdapterRunID != run.ID ||
		report.Readiness != "blocked" ||
		report.Ready ||
		len(report.BlockedReasons) != 56 ||
		len(report.EventMappings) != 9 ||
		report.RequiredGateCount != 79 ||
		report.PassedGateCount != 23 ||
		report.BlockedGateCount != 56 ||
		!report.RunRegistryReady ||
		!report.PermissionBridgeReady ||
		!report.ToolBoundaryReady ||
		!report.UpdateEmitterReady ||
		!report.AuditSinkReady ||
		!report.ConfirmationBrokerReady ||
		!report.PermissionRequestLifecycleReady ||
		!report.CancelLifecycleReady ||
		!report.ClientPermissionWireReady ||
		!report.ClientPermissionRequestWireSkeleton ||
		!report.ClientPermissionResponseWireSkeleton ||
		!report.PermissionWireOptionIDBoundaryReady ||
		!report.PermissionWireSelectedOutcomeMapped ||
		!report.PermissionWireCancelledOutcomeMapped ||
		!report.EventMappingSkeleton ||
		!report.AgentMessageStreamReady ||
		!report.DiffTerminalMappingReady ||
		!report.RunnerConnectorReady ||
		!report.ModelRunnerConnectorSkeleton ||
		!report.ToolRunnerConnectorSkeleton ||
		!report.RunnerInputBoundaryReady ||
		!report.ModelRunnerDryRunReady ||
		!report.ToolRunnerDryRunReady ||
		!report.ExecutionHandoffReady ||
		!report.ExecutionHandoffDryRunSkeleton ||
		!report.RunnerHandoffPlanReady ||
		!report.ModelExecutionHandoffReady ||
		!report.ToolExecutionHandoffReady ||
		!report.ExecutionBudgetBoundaryReady ||
		!report.ExecutionCancelBoundaryReady ||
		!report.ExecutionPermissionBoundaryReady ||
		!report.ModelRunnerContractReady ||
		!report.ModelRunnerContractFixtureSkeleton ||
		!report.ModelRunnerInputContractReady ||
		!report.ModelRunnerOutputContractReady ||
		!report.ModelRunnerEventMappingReady ||
		!report.ModelRunnerBudgetBoundaryReady ||
		!report.ModelRunnerCancelBoundaryReady ||
		!report.ToolRunnerContractReady ||
		!report.ToolRunnerContractFixtureSkeleton ||
		!report.ToolRunnerInputContractReady ||
		!report.ToolRunnerOutputContractReady ||
		!report.ToolRunnerEventMappingReady ||
		!report.ToolRunnerPermissionBoundaryReady ||
		!report.ToolRunnerCancelBoundaryReady ||
		!report.RunnerEventStreamReady ||
		!report.RunnerEventStreamFixtureSkeleton ||
		!report.RunnerEventSequenceBoundaryReady ||
		!report.RunnerEventCancelBoundaryReady ||
		!report.RunnerEventModelMappingReady ||
		!report.RunnerEventToolMappingReady ||
		!report.RunnerEventUpdateMappingReady ||
		!report.StopReasonMappingReady ||
		!report.StopReasonMappingFixtureSkeleton ||
		!report.StopReasonEndTurnReady ||
		!report.StopReasonRefusalReady ||
		!report.StopReasonCancelledReady ||
		!report.StopReasonMaxTokensReady ||
		!report.StopReasonMaxTurnRequestsReady ||
		!report.StopReasonErrorMappingReady ||
		!report.FinalResponseEnvelopeReady ||
		!report.FinalResponseEnvelopeFixtureSkeleton ||
		!report.FinalResponsePendingFlushReady ||
		!report.FinalResponseStopReasonReady ||
		!report.FinalResponseMetaEnvelopeReady ||
		!report.FinalResponseUpdateFlushReady ||
		!report.FinalResponseCancelMappingReady ||
		report.FinalResponseEnvelopeBlockedReasonCount != 3 ||
		report.FinalResponseEnvelopeSummaryCount != 1 ||
		!report.RunnerExecutionDryRunReady ||
		!report.RunnerExecutionDryRunCoordinatorSkeleton ||
		!report.RunnerExecutionConnectorReady ||
		!report.RunnerExecutionHandoffReady ||
		!report.RunnerExecutionEventStreamReady ||
		!report.RunnerExecutionStopReasonReady ||
		!report.RunnerExecutionFinalResponseReady ||
		report.RunnerExecutionBlockedReasonCount != 4 ||
		report.RunnerExecutionSummaryCount != 1 ||
		report.ModelRunnerConnected ||
		report.ToolRunnerConnected ||
		!report.ClientPermissionRequestWireReady ||
		!report.RunnerPreflightBlocksExecution ||
		report.CallsModelRunner ||
		report.CallsToolRunner ||
		report.StartsModelRunner ||
		report.StartsToolRunner ||
		report.ModelExecutionStartEnabled ||
		report.ToolExecutionStartEnabled ||
		report.ModelRunnerContractInvokesModel ||
		report.EmitsModelOutputContent ||
		report.ToolRunnerContractInvokesTool ||
		report.EmitsToolOutputContent ||
		report.RunnerEventStreamConsumesEvents ||
		report.EmitsRunnerEventContent ||
		report.StopReasonMappingConsumesRunnerCompletion ||
		report.StopReasonMappingEndsPromptTurn ||
		report.EmitsStopReasonContent ||
		report.FinalResponseEnvelopeConsumesRunnerResult ||
		report.FinalResponseEnvelopeCompletesPrompt ||
		report.EmitsFinalResponseContent ||
		report.RunnerExecutionDryRunCallsRunner ||
		report.RunnerExecutionDryRunConsumesEvents ||
		report.RunnerExecutionDryRunCompletesPrompt ||
		report.EmitsRunnerExecutionContent ||
		!report.PromptRunnerActivationGateReady ||
		!report.PromptRunnerActivationGateSkeleton ||
		!report.PromptRunnerActivationDryRunReady ||
		report.PromptRunnerActivationSwitchEnabled ||
		report.PromptRunnerActivationModelRunnerEnabled ||
		report.PromptRunnerActivationToolRunnerEnabled ||
		report.PromptRunnerActivationAllowed ||
		report.PromptRunnerActivationBlockedReasonCount != 4 ||
		report.PromptRunnerActivationSummaryCount != 1 ||
		report.PromptRunnerActivationStartsRunner ||
		report.PromptRunnerActivationPassesControlToRunner ||
		report.EmitsPromptRunnerActivationContent ||
		!report.PromptRunnerActivationAuditTrailReady ||
		!report.PromptRunnerActivationAuditTrailSkeleton ||
		!report.PromptRunnerActivationDecisionRecorded ||
		!report.PromptRunnerActivationKillSwitchRecorded ||
		!report.PromptRunnerActivationBlockedSummaryRecorded ||
		report.PromptRunnerActivationAuditBlockedReasonCount != 3 ||
		report.PromptRunnerActivationAuditSummaryCount != 1 ||
		report.PromptRunnerActivationAuditWritesExternal ||
		report.PromptRunnerActivationAuditStartsRunner ||
		report.EmitsPromptRunnerActivationAuditContent ||
		!report.PromptRunnerActivationKillSwitchBindingReady ||
		!report.PromptRunnerActivationKillSwitchBindingSkeleton ||
		!report.PromptRunnerActivationKillSwitchStateBound ||
		!report.PromptRunnerActivationKillSwitchConfigProbeReady ||
		!report.PromptRunnerActivationKillSwitchEnvProbeReady ||
		report.PromptRunnerActivationKillSwitchConfigStateBound ||
		report.PromptRunnerActivationKillSwitchEnvStateBound ||
		!report.PromptRunnerActivationKillSwitchDefaultEngaged ||
		!report.PromptRunnerActivationKillSwitchEngaged ||
		report.PromptRunnerActivationKillSwitchEnvVarPresent ||
		!report.PromptRunnerActivationKillSwitchBindingReadOnly ||
		report.PromptRunnerActivationKillSwitchBindingBlockedReasonCount != 3 ||
		report.PromptRunnerActivationKillSwitchBindingSummaryCount != 1 ||
		!report.PromptRunnerActivationKillSwitchBindingReadsConfig ||
		!report.PromptRunnerActivationKillSwitchBindingReadsEnv ||
		report.PromptRunnerActivationKillSwitchBindingWritesConfig ||
		report.PromptRunnerActivationKillSwitchBindingStartsRunner ||
		report.EmitsPromptRunnerActivationKillSwitchBindingContent ||
		!report.PromptRunnerActivationReadinessMatrixReady ||
		!report.PromptRunnerActivationReadinessMatrixSkeleton ||
		!report.PromptRunnerActivationReadinessMatrixEvaluatesKillSwitch ||
		!report.PromptRunnerActivationReadinessMatrixEvaluatesActivation ||
		!report.PromptRunnerActivationReadinessMatrixEvaluatesModelRunner ||
		!report.PromptRunnerActivationReadinessMatrixEvaluatesToolRunner ||
		report.PromptRunnerActivationReadinessMatrixKillSwitchDisengaged ||
		report.PromptRunnerActivationReadinessMatrixActivationGateOpen ||
		report.PromptRunnerActivationReadinessMatrixModelRunnerEnabled ||
		report.PromptRunnerActivationReadinessMatrixToolRunnerEnabled ||
		report.PromptRunnerActivationReadinessMatrixAllowsActivation ||
		!report.PromptRunnerActivationReadinessMatrixBlocksActivation ||
		report.PromptRunnerActivationReadinessMatrixBlockedReasonCount != 4 ||
		report.PromptRunnerActivationReadinessMatrixRowCount != 4 ||
		report.PromptRunnerActivationReadinessMatrixSummaryCount != 1 ||
		report.PromptRunnerActivationReadinessMatrixStartsRunner ||
		report.PromptRunnerActivationReadinessMatrixPassesControl ||
		report.EmitsPromptRunnerActivationReadinessMatrixContent ||
		!report.PromptRunnerActivationDryRunUnlockPolicyReady ||
		!report.PromptRunnerActivationDryRunUnlockPolicySkeleton ||
		!report.PromptRunnerActivationDryRunUnlockPolicyEvaluatesReadinessMatrix ||
		!report.PromptRunnerActivationDryRunUnlockPolicyEvaluatesUnlockSwitch ||
		!report.PromptRunnerActivationDryRunUnlockPolicyEvaluatesRollbackSwitch ||
		report.PromptRunnerActivationDryRunUnlockPolicyMatrixAllowsActivation ||
		report.PromptRunnerActivationDryRunUnlockPolicyDryRunUnlockSwitchEnabled ||
		report.PromptRunnerActivationDryRunUnlockPolicyRollbackSwitchEnabled ||
		report.PromptRunnerActivationDryRunUnlockPolicyAllowsDryRunUnlock ||
		!report.PromptRunnerActivationDryRunUnlockPolicyBlocksDryRunUnlock ||
		report.PromptRunnerActivationDryRunUnlockPolicyBlockedReasonCount != 3 ||
		report.PromptRunnerActivationDryRunUnlockPolicyCheckCount != 3 ||
		report.PromptRunnerActivationDryRunUnlockPolicySummaryCount != 1 ||
		report.PromptRunnerActivationDryRunUnlockPolicyStartsRunner ||
		report.PromptRunnerActivationDryRunUnlockPolicyPassesControl ||
		report.EmitsPromptRunnerActivationDryRunUnlockPolicyContent ||
		report.PromptRunnerActivationImplementationEntryReady ||
		!report.PromptRunnerActivationImplementationEntrySkeleton ||
		report.PromptRunnerActivationImplementationEntryAllowed ||
		report.PromptRunnerActivationImplementationEntryMethodCallable ||
		!report.PromptRunnerActivationImplementationEntryEvaluatesActivationGate ||
		!report.PromptRunnerActivationImplementationEntryEvaluatesKillSwitch ||
		!report.PromptRunnerActivationImplementationEntryEvaluatesDryRunUnlock ||
		!report.PromptRunnerActivationImplementationEntryEvaluatesImplementation ||
		!report.PromptRunnerActivationImplementationEntryEvaluatesRollbackPlan ||
		!report.PromptRunnerActivationImplementationEntryEvaluatesRemoteEndpoint ||
		!report.PromptRunnerActivationImplementationEntryActivationGateFailClosed ||
		report.PromptRunnerActivationImplementationEntryKillSwitchDisengaged ||
		!report.PromptRunnerActivationImplementationEntryDryRunUnlockReady ||
		report.PromptRunnerActivationImplementationEntryImplementationEnabled ||
		report.PromptRunnerActivationImplementationEntryRollbackSwitchEnabled ||
		report.PromptRunnerActivationImplementationEntryRollbackPlanReady ||
		report.PromptRunnerActivationImplementationEntryLocalOnlyBoundaryReady ||
		report.PromptRunnerActivationImplementationEntryOperatorConfirmation ||
		!report.PromptRunnerActivationImplementationEntryRemoteEndpointClosed ||
		!report.PromptRunnerActivationImplementationEntryNoStorePolicyReady ||
		report.PromptRunnerActivationImplementationEntryTestGateReady ||
		report.PromptRunnerActivationImplementationEntryBlockedReasonCount != 7 ||
		report.PromptRunnerActivationImplementationEntryCheckCount != 27 ||
		report.PromptRunnerActivationImplementationEntrySummaryCount != 1 ||
		report.PromptRunnerActivationImplementationEntryStartsRunner ||
		report.PromptRunnerActivationImplementationEntryPassesControl ||
		report.EmitsPromptRunnerActivationImplementationEntryContent ||
		report.PromptRunnerNoOpActivationHarnessReady ||
		!report.PromptRunnerNoOpActivationHarnessSkeleton ||
		report.PromptRunnerNoOpActivationHarnessAllowed ||
		report.PromptRunnerNoOpActivationHarnessMethodCallable ||
		!report.PromptRunnerNoOpActivationHarnessEvaluatesImplementationEntry ||
		report.PromptRunnerNoOpActivationHarnessImplementationEntryReady ||
		report.PromptRunnerNoOpActivationHarnessSwitchEnabled ||
		report.PromptRunnerNoOpActivationHarnessAdapterWiringReady ||
		report.PromptRunnerNoOpActivationHarnessRollbackBindingReady ||
		report.PromptRunnerNoOpActivationHarnessAuditBindingReady ||
		report.PromptRunnerNoOpActivationHarnessUpdateBindingReady ||
		report.PromptRunnerNoOpActivationHarnessCancelBindingReady ||
		report.PromptRunnerNoOpActivationHarnessPermissionBoundaryReady ||
		report.PromptRunnerNoOpActivationHarnessResultEnvelopeReady ||
		report.PromptRunnerNoOpActivationHarnessCompletionPolicyReady ||
		!report.PromptRunnerNoOpActivationHarnessNoStorePolicyReady ||
		report.PromptRunnerNoOpActivationHarnessBlockedReasonCount != 10 ||
		report.PromptRunnerNoOpActivationHarnessCheckCount != 23 ||
		report.PromptRunnerNoOpActivationHarnessSummaryCount != 1 ||
		report.PromptRunnerNoOpActivationHarnessStartsRunner ||
		report.PromptRunnerNoOpActivationHarnessPassesControl ||
		report.PromptRunnerNoOpActivationHarnessCallsModelRunner ||
		report.PromptRunnerNoOpActivationHarnessCallsToolRunner ||
		report.PromptRunnerNoOpActivationHarnessStartsModelRunner ||
		report.PromptRunnerNoOpActivationHarnessStartsToolRunner ||
		report.EmitsPromptRunnerNoOpActivationHarnessContent ||
		report.PromptRunnerNoOpEventUpdateBridgeReady ||
		!report.PromptRunnerNoOpEventUpdateBridgeSkeleton ||
		report.PromptRunnerNoOpEventUpdateBridgeAllowed ||
		report.PromptRunnerNoOpEventUpdateBridgeMethodCallable ||
		!report.PromptRunnerNoOpEventUpdateBridgeEvaluatesNoOpHarness ||
		report.PromptRunnerNoOpEventUpdateBridgeNoOpHarnessReady ||
		report.PromptRunnerNoOpEventUpdateBridgeSwitchEnabled ||
		report.PromptRunnerNoOpEventUpdateBridgeEventSequenceReady ||
		report.PromptRunnerNoOpEventUpdateBridgeUpdateEnvelopeReady ||
		report.PromptRunnerNoOpEventUpdateBridgeCompletionEnvelopeReady ||
		report.PromptRunnerNoOpEventUpdateBridgeCancelEnvelopeReady ||
		report.PromptRunnerNoOpEventUpdateBridgeUpdateRedactionReady ||
		report.PromptRunnerNoOpEventUpdateBridgeCompletionStopReasonReady ||
		report.PromptRunnerNoOpEventUpdateBridgeCancelStopReasonReady ||
		!report.PromptRunnerNoOpEventUpdateBridgeNoStorePolicyReady ||
		report.PromptRunnerNoOpEventUpdateBridgeBlockedReasonCount != 9 ||
		report.PromptRunnerNoOpEventUpdateBridgeCheckCount != 26 ||
		report.PromptRunnerNoOpEventUpdateBridgeSummaryCount != 1 ||
		report.PromptRunnerNoOpEventUpdateBridgeConsumesRunnerEvents ||
		report.PromptRunnerNoOpEventUpdateBridgeConsumesRunnerCompletion ||
		report.PromptRunnerNoOpEventUpdateBridgeConsumesRunnerResult ||
		report.PromptRunnerNoOpEventUpdateBridgeDispatchesClientUpdate ||
		report.PromptRunnerNoOpEventUpdateBridgeStartsRunner ||
		report.PromptRunnerNoOpEventUpdateBridgePassesControl ||
		report.PromptRunnerNoOpEventUpdateBridgeCallsModelRunner ||
		report.PromptRunnerNoOpEventUpdateBridgeCallsToolRunner ||
		report.PromptRunnerNoOpEventUpdateBridgeStartsModelRunner ||
		report.PromptRunnerNoOpEventUpdateBridgeStartsToolRunner ||
		report.EmitsPromptRunnerNoOpEventUpdateBridgeContent ||
		report.PromptRunnerNoOpResponseFlushBridgeReady ||
		!report.PromptRunnerNoOpResponseFlushBridgeSkeleton ||
		report.PromptRunnerNoOpResponseFlushBridgeAllowed ||
		report.PromptRunnerNoOpResponseFlushBridgeMethodCallable ||
		!report.PromptRunnerNoOpResponseFlushBridgeEvaluatesEventBridge ||
		report.PromptRunnerNoOpResponseFlushBridgeEventBridgeReady ||
		report.PromptRunnerNoOpResponseFlushBridgeSwitchEnabled ||
		report.PromptRunnerNoOpResponseFlushBridgePendingFlushReady ||
		report.PromptRunnerNoOpResponseFlushBridgeCompletionFlushReady ||
		report.PromptRunnerNoOpResponseFlushBridgeCancelledFlushReady ||
		report.PromptRunnerNoOpResponseFlushBridgeRedactionReady ||
		report.PromptRunnerNoOpResponseFlushBridgeStopReasonReady ||
		report.PromptRunnerNoOpResponseFlushBridgeMetaEnvelopeReady ||
		!report.PromptRunnerNoOpResponseFlushBridgeNoStorePolicyReady ||
		report.PromptRunnerNoOpResponseFlushBridgeBlockedReasonCount != 8 ||
		report.PromptRunnerNoOpResponseFlushBridgeCheckCount != 30 ||
		report.PromptRunnerNoOpResponseFlushBridgeSummaryCount != 1 ||
		report.PromptRunnerNoOpResponseFlushBridgeFlushesPendingResponse ||
		report.PromptRunnerNoOpResponseFlushBridgeCompletesPrompt ||
		report.PromptRunnerNoOpResponseFlushBridgeDispatchesClientResponse ||
		report.PromptRunnerNoOpResponseFlushBridgeStartsRunner ||
		report.PromptRunnerNoOpResponseFlushBridgePassesControl ||
		report.PromptRunnerNoOpResponseFlushBridgeCallsModelRunner ||
		report.PromptRunnerNoOpResponseFlushBridgeCallsToolRunner ||
		report.PromptRunnerNoOpResponseFlushBridgeStartsModelRunner ||
		report.PromptRunnerNoOpResponseFlushBridgeStartsToolRunner ||
		report.EmitsPromptRunnerNoOpResponseFlushBridgeContent ||
		report.PromptRunnerRealRunReadinessReviewReady ||
		!report.PromptRunnerRealRunReadinessReviewSkeleton ||
		report.PromptRunnerRealRunReadinessReviewAllowed ||
		report.PromptRunnerRealRunReadinessReviewMethodCallable ||
		!report.PromptRunnerRealRunReadinessReviewEvaluatesResponseFlushBridge ||
		report.PromptRunnerRealRunReadinessReviewResponseFlushBridgeReady ||
		report.PromptRunnerRealRunReadinessReviewSwitchEnabled ||
		report.PromptRunnerRealRunReadinessReviewKillSwitchDisengaged ||
		report.PromptRunnerRealRunReadinessReviewActivationSwitchEnabled ||
		report.PromptRunnerRealRunReadinessReviewImplementationSwitchEnabled ||
		report.PromptRunnerRealRunReadinessReviewRollbackSwitchEnabled ||
		report.PromptRunnerRealRunReadinessReviewRollbackPlanReady ||
		report.PromptRunnerRealRunReadinessReviewLocalOnlyBoundaryReady ||
		report.PromptRunnerRealRunReadinessReviewOperatorConfirmation ||
		report.PromptRunnerRealRunReadinessReviewTestGateReady ||
		report.PromptRunnerRealRunReadinessReviewRegressionGateReady ||
		!report.PromptRunnerRealRunReadinessReviewRemoteEndpointClosed ||
		!report.PromptRunnerRealRunReadinessReviewNoStorePolicyReady ||
		report.PromptRunnerRealRunReadinessReviewBlockedReasonCount != 11 ||
		report.PromptRunnerRealRunReadinessReviewCheckCount != 34 ||
		report.PromptRunnerRealRunReadinessReviewSummaryCount != 1 ||
		report.PromptRunnerRealRunReadinessReviewStartsRunner ||
		report.PromptRunnerRealRunReadinessReviewPassesControl ||
		report.PromptRunnerRealRunReadinessReviewCallsModelRunner ||
		report.PromptRunnerRealRunReadinessReviewCallsToolRunner ||
		report.PromptRunnerRealRunReadinessReviewStartsModelRunner ||
		report.PromptRunnerRealRunReadinessReviewStartsToolRunner ||
		report.PromptRunnerRealRunReadinessReviewFlushesPendingResponse ||
		report.PromptRunnerRealRunReadinessReviewCompletesPrompt ||
		report.PromptRunnerRealRunReadinessReviewDispatchesClientResponse ||
		report.EmitsPromptRunnerRealRunReadinessReviewContent ||
		report.PromptRunnerRealRunActivationRehearsalGateReady ||
		!report.PromptRunnerRealRunActivationRehearsalGateSkeleton ||
		report.PromptRunnerRealRunActivationRehearsalGateAllowed ||
		report.PromptRunnerRealRunActivationRehearsalGateMethodCallable ||
		!report.PromptRunnerRealRunActivationRehearsalGateEvaluatesReadinessReview ||
		report.PromptRunnerRealRunActivationRehearsalGateReadinessReviewReady ||
		report.PromptRunnerRealRunActivationRehearsalGateSwitchEnabled ||
		report.PromptRunnerRealRunActivationRehearsalGateKillSwitchDisengaged ||
		report.PromptRunnerRealRunActivationRehearsalGateRollbackPlanReady ||
		report.PromptRunnerRealRunActivationRehearsalGateOperatorConfirmation ||
		report.PromptRunnerRealRunActivationRehearsalGateTestGateReady ||
		report.PromptRunnerRealRunActivationRehearsalGateRegressionGateReady ||
		!report.PromptRunnerRealRunActivationRehearsalGateRemoteEndpointClosed ||
		!report.PromptRunnerRealRunActivationRehearsalGateNoStorePolicyReady ||
		report.PromptRunnerRealRunActivationRehearsalGateBlockedReasonCount != 7 ||
		report.PromptRunnerRealRunActivationRehearsalGateCheckCount != 31 ||
		report.PromptRunnerRealRunActivationRehearsalGateSummaryCount != 1 ||
		report.PromptRunnerRealRunActivationRehearsalGateStartsRunner ||
		report.PromptRunnerRealRunActivationRehearsalGatePassesControl ||
		report.PromptRunnerRealRunActivationRehearsalGateCallsModelRunner ||
		report.PromptRunnerRealRunActivationRehearsalGateCallsToolRunner ||
		report.PromptRunnerRealRunActivationRehearsalGateStartsModelRunner ||
		report.PromptRunnerRealRunActivationRehearsalGateStartsToolRunner ||
		report.PromptRunnerRealRunActivationRehearsalGateFlushesPendingResponse ||
		report.PromptRunnerRealRunActivationRehearsalGateCompletesPrompt ||
		report.PromptRunnerRealRunActivationRehearsalGateDispatchesClientResponse ||
		report.EmitsPromptRunnerRealRunActivationRehearsalGateContent ||
		report.PromptRunnerOperatorEnablementChecklistReady ||
		!report.PromptRunnerOperatorEnablementChecklistSkeleton ||
		report.PromptRunnerOperatorEnablementChecklistAllowed ||
		report.PromptRunnerOperatorEnablementChecklistMethodCallable ||
		!report.PromptRunnerOperatorEnablementChecklistEvaluatesActivationRehearsalGate ||
		report.PromptRunnerOperatorEnablementChecklistActivationRehearsalGateReady ||
		report.PromptRunnerOperatorEnablementChecklistSwitchEnabled ||
		report.PromptRunnerOperatorEnablementChecklistKillSwitchDisengaged ||
		report.PromptRunnerOperatorEnablementChecklistOperatorConfirmation ||
		report.PromptRunnerOperatorEnablementChecklistRunbookReady ||
		report.PromptRunnerOperatorEnablementChecklistRollbackConfirmationReady ||
		report.PromptRunnerOperatorEnablementChecklistTestGateReady ||
		report.PromptRunnerOperatorEnablementChecklistRegressionGateReady ||
		report.PromptRunnerOperatorEnablementChecklistReleaseReadinessReady ||
		!report.PromptRunnerOperatorEnablementChecklistRemoteEndpointClosed ||
		!report.PromptRunnerOperatorEnablementChecklistNoStorePolicyReady ||
		report.PromptRunnerOperatorEnablementChecklistBlockedReasonCount != 9 ||
		report.PromptRunnerOperatorEnablementChecklistCheckCount != 34 ||
		report.PromptRunnerOperatorEnablementChecklistSummaryCount != 1 ||
		report.PromptRunnerOperatorEnablementChecklistStartsRunner ||
		report.PromptRunnerOperatorEnablementChecklistPassesControl ||
		report.PromptRunnerOperatorEnablementChecklistCallsModelRunner ||
		report.PromptRunnerOperatorEnablementChecklistCallsToolRunner ||
		report.PromptRunnerOperatorEnablementChecklistStartsModelRunner ||
		report.PromptRunnerOperatorEnablementChecklistStartsToolRunner ||
		report.PromptRunnerOperatorEnablementChecklistFlushesPendingResponse ||
		report.PromptRunnerOperatorEnablementChecklistCompletesPrompt ||
		report.PromptRunnerOperatorEnablementChecklistDispatchesClientResponse ||
		report.EmitsPromptRunnerOperatorEnablementChecklistContent ||
		report.PromptRunnerControlledActivationEntryReady ||
		!report.PromptRunnerControlledActivationEntrySkeleton ||
		report.PromptRunnerControlledActivationEntryAllowed ||
		report.PromptRunnerControlledActivationEntryMethodCallable ||
		!report.PromptRunnerControlledActivationEntryEvaluatesOperatorChecklist ||
		report.PromptRunnerControlledActivationEntryOperatorChecklistReady ||
		report.PromptRunnerControlledActivationEntrySwitchEnabled ||
		report.PromptRunnerControlledActivationEntryKillSwitchDisengaged ||
		report.PromptRunnerControlledActivationEntryAllowlistReady ||
		report.PromptRunnerControlledActivationEntryRollbackReady ||
		report.PromptRunnerControlledActivationEntryGateChainReady ||
		report.PromptRunnerControlledActivationEntryOperatorConfirmation ||
		report.PromptRunnerControlledActivationEntryTestGateReady ||
		report.PromptRunnerControlledActivationEntryRegressionGateReady ||
		report.PromptRunnerControlledActivationEntryReleaseReadinessReady ||
		!report.PromptRunnerControlledActivationEntryRemoteEndpointClosed ||
		!report.PromptRunnerControlledActivationEntryNoStorePolicyReady ||
		report.PromptRunnerControlledActivationEntryBlockedReasonCount != 10 ||
		report.PromptRunnerControlledActivationEntryCheckCount != 36 ||
		report.PromptRunnerControlledActivationEntrySummaryCount != 1 ||
		report.PromptRunnerControlledActivationEntryStartsRunner ||
		report.PromptRunnerControlledActivationEntryPassesControl ||
		report.PromptRunnerControlledActivationEntryCallsModelRunner ||
		report.PromptRunnerControlledActivationEntryCallsToolRunner ||
		report.PromptRunnerControlledActivationEntryStartsModelRunner ||
		report.PromptRunnerControlledActivationEntryStartsToolRunner ||
		report.PromptRunnerControlledActivationEntryFlushesPendingResponse ||
		report.PromptRunnerControlledActivationEntryCompletesPrompt ||
		report.PromptRunnerControlledActivationEntryDispatchesClientResponse ||
		report.EmitsPromptRunnerControlledActivationEntryContent ||
		report.PromptTurnCompletionQuarantineMode != "non_executing_prompt_turn_completion_quarantine" ||
		report.PromptTurnCompletionQuarantineReady ||
		!report.PromptTurnCompletionQuarantineSkeleton ||
		report.PromptTurnCompletionQuarantineAllowed ||
		report.PromptTurnCompletionQuarantineMethodCallable ||
		!report.PromptTurnCompletionQuarantineEvaluatesResponseDispatch ||
		report.PromptTurnCompletionQuarantineResponseDispatchReady ||
		report.PromptTurnCompletionQuarantineBlockedReasonCount != 7 ||
		report.PromptTurnCompletionQuarantineCheckCount != 38 ||
		report.PromptTurnCompletionQuarantineCallsAdapter ||
		report.PromptTurnCompletionQuarantineConsumesAdapterResult ||
		report.PromptTurnCompletionQuarantineStartsRunner ||
		report.PromptTurnCompletionQuarantineFlushesPendingResponse ||
		report.PromptTurnCompletionQuarantineCompletesPrompt ||
		report.PromptTurnCompletionQuarantineDispatchesClientResponse ||
		report.EmitsPromptTurnCompletionQuarantineContent ||
		report.StoresPromptTurnCompletionQuarantinePayload ||
		report.PromptTurnFinalResponseHandoffMode != "non_executing_prompt_turn_final_response_handoff" ||
		report.PromptTurnFinalResponseHandoffReady ||
		!report.PromptTurnFinalResponseHandoffSkeleton ||
		report.PromptTurnFinalResponseHandoffAllowed ||
		report.PromptTurnFinalResponseHandoffMethodCallable ||
		!report.PromptTurnFinalResponseHandoffEvaluatesCompletionQuarantine ||
		report.PromptTurnFinalResponseHandoffCompletionQuarantineReady ||
		report.PromptTurnFinalResponseHandoffBlockedReasonCount != 7 ||
		report.PromptTurnFinalResponseHandoffCheckCount != 39 ||
		report.PromptTurnFinalResponseHandoffCallsAdapter ||
		report.PromptTurnFinalResponseHandoffConsumesAdapterResult ||
		report.PromptTurnFinalResponseHandoffStartsRunner ||
		report.PromptTurnFinalResponseHandoffFlushesPendingResponse ||
		report.PromptTurnFinalResponseHandoffCompletesPrompt ||
		report.PromptTurnFinalResponseHandoffDispatchesClientResponse ||
		report.EmitsPromptTurnFinalResponseHandoffContent ||
		report.StoresPromptTurnFinalResponseHandoffPayload ||
		report.PromptTurnResponseCommitQuarantineMode != "non_executing_prompt_turn_response_commit_quarantine" ||
		report.PromptTurnResponseCommitQuarantineReady ||
		!report.PromptTurnResponseCommitQuarantineSkeleton ||
		report.PromptTurnResponseCommitQuarantineAllowed ||
		report.PromptTurnResponseCommitQuarantineMethodCallable ||
		!report.PromptTurnResponseCommitQuarantineEvaluatesFinalResponseHandoff ||
		report.PromptTurnResponseCommitQuarantineFinalResponseHandoffReady ||
		report.PromptTurnResponseCommitQuarantineBlockedReasonCount != 7 ||
		report.PromptTurnResponseCommitQuarantineCheckCount != 40 ||
		report.PromptTurnResponseCommitQuarantineCallsAdapter ||
		report.PromptTurnResponseCommitQuarantineConsumesAdapterResult ||
		report.PromptTurnResponseCommitQuarantineStartsRunner ||
		report.PromptTurnResponseCommitQuarantineFlushesPendingResponse ||
		report.PromptTurnResponseCommitQuarantineCompletesPrompt ||
		report.PromptTurnResponseCommitQuarantineDispatchesClientResponse ||
		report.EmitsPromptTurnResponseCommitQuarantineContent ||
		report.StoresPromptTurnResponseCommitQuarantinePayload ||
		report.PromptTurnTerminalResponseDeliveryMode != "non_executing_prompt_turn_terminal_response_delivery" ||
		report.PromptTurnTerminalResponseDeliveryReady ||
		!report.PromptTurnTerminalResponseDeliverySkeleton ||
		report.PromptTurnTerminalResponseDeliveryAllowed ||
		report.PromptTurnTerminalResponseDeliveryMethodCallable ||
		!report.PromptTurnTerminalResponseDeliveryEvaluatesResponseCommitQuarantine ||
		report.PromptTurnTerminalResponseDeliveryResponseCommitQuarantineReady ||
		report.PromptTurnTerminalResponseDeliveryBlockedReasonCount != 7 ||
		report.PromptTurnTerminalResponseDeliveryCheckCount != 41 ||
		report.PromptTurnTerminalResponseDeliveryCallsAdapter ||
		report.PromptTurnTerminalResponseDeliveryConsumesAdapterResult ||
		report.PromptTurnTerminalResponseDeliveryStartsRunner ||
		report.PromptTurnTerminalResponseDeliveryFlushesPendingResponse ||
		report.PromptTurnTerminalResponseDeliveryCompletesPrompt ||
		report.PromptTurnTerminalResponseDeliveryDispatchesClientResponse ||
		report.EmitsPromptTurnTerminalResponseDeliveryContent ||
		report.StoresPromptTurnTerminalResponseDeliveryPayload ||
		report.PromptTurnCompletionStateCommitMode != "non_executing_prompt_turn_completion_state_commit" ||
		report.PromptTurnCompletionStateCommitReady ||
		!report.PromptTurnCompletionStateCommitSkeleton ||
		report.PromptTurnCompletionStateCommitAllowed ||
		report.PromptTurnCompletionStateCommitMethodCallable ||
		!report.PromptTurnCompletionStateCommitEvaluatesTerminalResponseDelivery ||
		report.PromptTurnCompletionStateCommitTerminalResponseDeliveryReady ||
		report.PromptTurnCompletionStateCommitBlockedReasonCount != 7 ||
		report.PromptTurnCompletionStateCommitCheckCount != 42 ||
		report.PromptTurnCompletionStateCommitCallsAdapter ||
		report.PromptTurnCompletionStateCommitConsumesAdapterResult ||
		report.PromptTurnCompletionStateCommitStartsRunner ||
		report.PromptTurnCompletionStateCommitFlushesPendingResponse ||
		report.PromptTurnCompletionStateCommitCompletesPrompt ||
		report.PromptTurnCompletionStateCommitDispatchesClientResponse ||
		report.EmitsPromptTurnCompletionStateCommitContent ||
		report.StoresPromptTurnCompletionStateCommitPayload ||
		report.PromptTurnLifecycleCloseMode != "non_executing_prompt_turn_lifecycle_close" ||
		report.PromptTurnLifecycleCloseReady ||
		!report.PromptTurnLifecycleCloseSkeleton ||
		report.PromptTurnLifecycleCloseAllowed ||
		report.PromptTurnLifecycleCloseMethodCallable ||
		!report.PromptTurnLifecycleCloseEvaluatesCompletionStateCommit ||
		report.PromptTurnLifecycleCloseCompletionStateCommitReady ||
		report.PromptTurnLifecycleCloseBlockedReasonCount != 7 ||
		report.PromptTurnLifecycleCloseCheckCount != 43 ||
		report.PromptTurnLifecycleCloseCallsAdapter ||
		report.PromptTurnLifecycleCloseConsumesAdapterResult ||
		report.PromptTurnLifecycleCloseStartsRunner ||
		report.PromptTurnLifecycleCloseFlushesPendingResponse ||
		report.PromptTurnLifecycleCloseCompletesPrompt ||
		report.PromptTurnLifecycleCloseDispatchesClientResponse ||
		report.PromptTurnLifecycleCloseClosesRunRegistry ||
		report.EmitsPromptTurnLifecycleCloseContent ||
		report.StoresPromptTurnLifecycleClosePayload ||
		report.PromptTurnRunRegistryFinalizerMode != "non_executing_prompt_turn_run_registry_finalizer" ||
		report.PromptTurnRunRegistryFinalizerReady ||
		!report.PromptTurnRunRegistryFinalizerSkeleton ||
		report.PromptTurnRunRegistryFinalizerAllowed ||
		report.PromptTurnRunRegistryFinalizerMethodCallable ||
		!report.PromptTurnRunRegistryFinalizerEvaluatesLifecycleClose ||
		report.PromptTurnRunRegistryFinalizerLifecycleCloseReady ||
		report.PromptTurnRunRegistryFinalizerBlockedReasonCount != 7 ||
		report.PromptTurnRunRegistryFinalizerCheckCount != 44 ||
		report.PromptTurnRunRegistryFinalizerCallsAdapter ||
		report.PromptTurnRunRegistryFinalizerConsumesAdapterResult ||
		report.PromptTurnRunRegistryFinalizerStartsRunner ||
		report.PromptTurnRunRegistryFinalizerFlushesPendingResponse ||
		report.PromptTurnRunRegistryFinalizerCompletesPrompt ||
		report.PromptTurnRunRegistryFinalizerDispatchesClientResponse ||
		report.PromptTurnRunRegistryFinalizerClosesRunRegistry ||
		report.EmitsPromptTurnRunRegistryFinalizerContent ||
		report.StoresPromptTurnRunRegistryFinalizerPayload ||
		report.PromptTurnRunRegistryCloseCommitMode != "non_executing_prompt_turn_run_registry_close_commit" ||
		report.PromptTurnRunRegistryCloseCommitReady ||
		!report.PromptTurnRunRegistryCloseCommitSkeleton ||
		report.PromptTurnRunRegistryCloseCommitAllowed ||
		report.PromptTurnRunRegistryCloseCommitMethodCallable ||
		!report.PromptTurnRunRegistryCloseCommitEvaluatesRunRegistryFinalizer ||
		report.PromptTurnRunRegistryCloseCommitRunRegistryFinalizerReady ||
		report.PromptTurnRunRegistryCloseCommitBlockedReasonCount != 7 ||
		report.PromptTurnRunRegistryCloseCommitCheckCount != 45 ||
		report.PromptTurnRunRegistryCloseCommitCallsAdapter ||
		report.PromptTurnRunRegistryCloseCommitConsumesAdapterResult ||
		report.PromptTurnRunRegistryCloseCommitStartsRunner ||
		report.PromptTurnRunRegistryCloseCommitFlushesPendingResponse ||
		report.PromptTurnRunRegistryCloseCommitCompletesPrompt ||
		report.PromptTurnRunRegistryCloseCommitDispatchesClientResponse ||
		report.PromptTurnRunRegistryCloseCommitClosesRunRegistry ||
		report.EmitsPromptTurnRunRegistryCloseCommitContent ||
		report.StoresPromptTurnRunRegistryCloseCommitPayload ||
		report.PromptTurnRunRegistryCleanupAuditMode != "non_executing_prompt_turn_run_registry_cleanup_audit" ||
		report.PromptTurnRunRegistryCleanupAuditReady ||
		!report.PromptTurnRunRegistryCleanupAuditSkeleton ||
		report.PromptTurnRunRegistryCleanupAuditAllowed ||
		report.PromptTurnRunRegistryCleanupAuditMethodCallable ||
		!report.PromptTurnRunRegistryCleanupAuditEvaluatesCloseCommit ||
		report.PromptTurnRunRegistryCleanupAuditCloseCommitReady ||
		report.PromptTurnRunRegistryCleanupAuditBlockedReasonCount != 7 ||
		report.PromptTurnRunRegistryCleanupAuditCheckCount != 46 ||
		report.PromptTurnRunRegistryCleanupAuditCallsAdapter ||
		report.PromptTurnRunRegistryCleanupAuditConsumesAdapterResult ||
		report.PromptTurnRunRegistryCleanupAuditStartsRunner ||
		report.PromptTurnRunRegistryCleanupAuditFlushesPendingResponse ||
		report.PromptTurnRunRegistryCleanupAuditCompletesPrompt ||
		report.PromptTurnRunRegistryCleanupAuditDispatchesClientResponse ||
		report.PromptTurnRunRegistryCleanupAuditClosesRunRegistry ||
		report.PromptTurnRunRegistryCleanupAuditCleansRunRegistry ||
		report.EmitsPromptTurnRunRegistryCleanupAuditContent ||
		report.StoresPromptTurnRunRegistryCleanupAuditPayload ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportMode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export" ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportReady ||
		!report.PromptTurnRunRegistryRetentionPurgeAuditExportSkeleton ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportAllowed ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportMethodCallable ||
		!report.PromptTurnRunRegistryRetentionPurgeAuditExportEvaluatesPurgeAuditTrail ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportPurgeAuditTrailReady ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportBlockedReasonCount != 7 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportCheckCount != 52 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportCallsAdapter ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportConsumesAdapterResult ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportStartsRunner ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportFlushesPendingResponse ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportCompletesPrompt ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportDispatchesClientResponse ||
		report.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportContent ||
		report.StoresPromptTurnRunRegistryRetentionPurgeAuditExportPayload ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportReviewMode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export_review" ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportReviewReady ||
		!report.PromptTurnRunRegistryRetentionPurgeAuditExportReviewSkeleton ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportReviewAllowed ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportReviewMethodCallable ||
		!report.PromptTurnRunRegistryRetentionPurgeAuditExportReviewEvaluatesPurgeAuditExport ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportReviewPurgeAuditExportReady ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportReviewBlockedReasonCount != 7 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportReviewCheckCount != 53 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportReviewCallsAdapter ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportReviewConsumesAdapterResult ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportReviewStartsRunner ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportReviewFlushesPendingResponse ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportReviewCompletesPrompt ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportReviewDispatchesClientResponse ||
		report.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportReviewContent ||
		report.StoresPromptTurnRunRegistryRetentionPurgeAuditExportReviewPayload ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportPublishMode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export_publish" ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportPublishReady ||
		!report.PromptTurnRunRegistryRetentionPurgeAuditExportPublishSkeleton ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportPublishAllowed ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportPublishMethodCallable ||
		!report.PromptTurnRunRegistryRetentionPurgeAuditExportPublishEvaluatesPurgeAuditExportReview ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportPublishPurgeAuditExportReviewReady ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportPublishBlockedReasonCount != 7 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportPublishCheckCount != 54 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportPublishCallsAdapter ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportPublishConsumesAdapterResult ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportPublishStartsRunner ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportPublishFlushesPendingResponse ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportPublishCompletesPrompt ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportPublishDispatchesClientResponse ||
		report.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportPublishContent ||
		report.StoresPromptTurnRunRegistryRetentionPurgeAuditExportPublishPayload ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveMode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export_archive" ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReady ||
		!report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveSkeleton ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveAllowed ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveMethodCallable ||
		!report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveEvaluatesPurgeAuditExportPublish ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePurgeAuditExportPublishReady ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveBlockedReasonCount != 7 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveCheckCount != 55 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveCallsAdapter ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveConsumesAdapterResult ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveStartsRunner ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveFlushesPendingResponse ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveCompletesPrompt ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveDispatchesClientResponse ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveClosesRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveCleansRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveAppliesRetention ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveDeletesExpiredEntries ||
		report.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchiveContent ||
		report.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePayload ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewMode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export_archive_review" ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewReady ||
		!report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewSkeleton ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewAllowed ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewMethodCallable ||
		!report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewEvaluatesPurgeAuditExportArchive ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewPurgeAuditExportArchiveReady ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewBlockedReasonCount != 7 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewCheckCount != 56 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewCallsAdapter ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewConsumesAdapterResult ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewStartsRunner ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewFlushesPendingResponse ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewCompletesPrompt ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewDispatchesClientResponse ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewClosesRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewCleansRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewAppliesRetention ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewDeletesExpiredEntries ||
		report.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewContent ||
		report.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewPayload ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishMode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export_archive_publish" ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReady ||
		!report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishSkeleton ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishAllowed ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishMethodCallable ||
		!report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishEvaluatesPurgeAuditExportArchiveReview ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishPurgeAuditExportArchiveReviewReady ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishBlockedReasonCount != 7 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishCheckCount != 57 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishCallsAdapter ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishConsumesAdapterResult ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishStartsRunner ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishFlushesPendingResponse ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishCompletesPrompt ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishDispatchesClientResponse ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishClosesRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishCleansRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishAppliesRetention ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishDeletesExpiredEntries ||
		report.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishContent ||
		report.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishPayload ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewMode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review" ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewReady ||
		!report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewSkeleton ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewAllowed ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewMethodCallable ||
		!report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewEvaluatesPurgeAuditExportArchivePublish ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewPurgeAuditExportArchivePublishReady ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewBlockedReasonCount != 7 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewCheckCount != 58 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewCallsAdapter ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewConsumesAdapterResult ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewStartsRunner ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFlushesPendingResponse ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewCompletesPrompt ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewDispatchesClientResponse ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewClosesRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewCleansRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewAppliesRetention ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewDeletesExpiredEntries ||
		report.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewContent ||
		report.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewPayload ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeMode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize" ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeReady ||
		!report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeSkeleton ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeAllowed ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeMethodCallable ||
		!report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeEvaluatesPurgeAuditExportArchivePublishReview ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizePurgeAuditExportArchivePublishReviewReady ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeBlockedReasonCount != 7 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeCheckCount != 59 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeCallsAdapter ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeConsumesAdapterResult ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeStartsRunner ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeFlushesPendingResponse ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeCompletesPrompt ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeDispatchesClientResponse ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeClosesRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeCleansRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeAppliesRetention ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeDeletesExpiredEntries ||
		report.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeContent ||
		report.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizePayload ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalMode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval" ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReady ||
		!report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalSkeleton ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalAllowed ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalMethodCallable ||
		!report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalEvaluatesPurgeAuditExportArchivePublishReviewFinalize ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalPurgeAuditExportArchivePublishReviewFinalizeReady ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalBlockedReasonCount != 7 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalCheckCount != 60 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalCallsAdapter ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalConsumesAdapterResult ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalStartsRunner ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalFlushesPendingResponse ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalCompletesPrompt ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalDispatchesClientResponse ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalClosesRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalCleansRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalAppliesRetention ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalDeletesExpiredEntries ||
		report.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalContent ||
		report.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalPayload ||
		report.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewPayload ||
		report.PermissionWireDispatchesClientRequest ||
		report.PermissionWireWaitsForClientResponse ||
		report.ClientPermissionRequestEnabled ||
		report.ClientPermissionRequestSent ||
		report.ClientPermissionResponseReceived ||
		!report.Redacted {
		t.Fatalf("unexpected runner preflight report: %#v", report)
	}
	if report.EventMappings[0].Source != "prompt_envelope" ||
		report.EventMappings[0].Target != "run_registry" ||
		report.EventMappings[0].Status != "ready" ||
		report.EventMappings[0].EmitsContent ||
		report.EventMappings[0].StoresContent {
		t.Fatalf("unexpected first event mapping: %#v", report.EventMappings[0])
	}
	blockedReasons := strings.Join(report.BlockedReasons, ",")
	for _, reason := range []string{
		"prompt_runner_activation_disabled",
		"prompt_runner_activation_implementation_entry_blocked",
		"prompt_runner_noop_activation_harness_blocked",
		"prompt_runner_noop_event_update_bridge_blocked",
		"prompt_runner_noop_response_flush_bridge_blocked",
		"prompt_runner_real_run_readiness_review_blocked",
		"prompt_runner_real_run_activation_rehearsal_gate_blocked",
		"prompt_runner_operator_enablement_checklist_blocked",
		"prompt_runner_controlled_activation_entry_blocked",
		"prompt_runner_adapter_wiring_proof_blocked",
		"prompt_runner_adapter_invocation_quarantine_blocked",
		"prompt_runner_adapter_result_quarantine_blocked",
		"prompt_runner_response_dispatch_quarantine_blocked",
		"prompt_turn_completion_quarantine_blocked",
		"prompt_turn_final_response_handoff_blocked",
		"prompt_turn_response_commit_quarantine_blocked",
		"prompt_turn_terminal_response_delivery_blocked",
		"prompt_turn_completion_state_commit_blocked",
		"prompt_turn_lifecycle_close_blocked",
		"prompt_turn_run_registry_finalizer_blocked",
		"prompt_turn_run_registry_close_commit_blocked",
		"prompt_turn_run_registry_cleanup_audit_blocked",
		"prompt_turn_run_registry_retention_policy_blocked",
		"prompt_turn_run_registry_retention_expiry_review_blocked",
		"prompt_turn_run_registry_retention_purge_rehearsal_blocked",
		"prompt_turn_run_registry_retention_purge_commit_blocked",
		"prompt_turn_run_registry_retention_purge_audit_trail_blocked",
		"prompt_turn_run_registry_retention_purge_audit_export_blocked",
		"prompt_turn_run_registry_retention_purge_audit_export_review_blocked",
		"prompt_turn_run_registry_retention_purge_audit_export_publish_blocked",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_blocked",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_review_blocked",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_blocked",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_blocked",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_blocked",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_blocked",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_blocked",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_blocked",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_blocked",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_blocked",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_blocked",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_blocked",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_blocked",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_blocked",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_blocked",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_blocked",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_blocked",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_blocked",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_blocked",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_follow_up_blocked",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_follow_up_final_blocked",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_follow_up_final_follow_up_blocked",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_follow_up_final_follow_up_final_blocked",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_follow_up_final_follow_up_final_follow_up_blocked",
		"model_runner_execution_disabled",
		"tool_runner_execution_disabled",
	} {
		if !strings.Contains(blockedReasons, reason) {
			t.Fatalf("runner preflight report missing blocked reason %q: %#v", reason, report.BlockedReasons)
		}
	}
	if strings.Contains(blockedReasons, "agent_message_stream_redaction_unimplemented") {
		t.Fatalf("runner preflight should no longer block on message stream redaction: %#v", report.BlockedReasons)
	}
	if strings.Contains(blockedReasons, "diff_terminal_content_mapping_blocked") {
		t.Fatalf("runner preflight should no longer block on diff/terminal content mapping: %#v", report.BlockedReasons)
	}
	if strings.Contains(blockedReasons, "client_permission_request_wire_disabled") {
		t.Fatalf("runner preflight should no longer block on client permission wire skeleton: %#v", report.BlockedReasons)
	}
	if report.EventMappings[6].Source != "agent_message" ||
		report.EventMappings[6].Target != "session_update_agent_message_chunk_redacted" ||
		report.EventMappings[6].Status != "skeleton" ||
		report.EventMappings[6].EmitsContent ||
		report.EventMappings[6].StoresContent {
		t.Fatalf("unexpected agent message event mapping: %#v", report.EventMappings[6])
	}
	if report.EventMappings[7].Source != "diff_or_terminal" ||
		report.EventMappings[7].Target != "session_update_tool_call_update_content_redacted" ||
		report.EventMappings[7].Status != "skeleton" ||
		report.EventMappings[7].EmitsContent ||
		report.EventMappings[7].StoresContent {
		t.Fatalf("unexpected diff/terminal event mapping: %#v", report.EventMappings[7])
	}
	if report.ExecutesPrompt || report.ExecutesTools || report.WritesFiles ||
		report.StoresPromptContent || report.StoresMessageBody || report.StoresEventData ||
		report.StoresAuditInput || report.StoresRunnerInput || report.StoresModelInput ||
		report.StoresToolInput || report.StoresEventMappingContent ||
		report.StoresPermissionRequestPayload || report.StoresPermissionOptionNames ||
		report.StoresPermissionWirePayload || report.StoresPermissionWireResponse ||
		report.StoresExecutionHandoffPayload || report.StoresExecutionBudget ||
		report.StoresModelRunnerRequest || report.StoresModelRunnerResponse ||
		report.StoresModelRunnerEventPayload ||
		report.StoresToolRunnerRequest || report.StoresToolRunnerResponse ||
		report.StoresToolRunnerEventPayload ||
		report.StoresRunnerEventPayload ||
		report.StoresStopReasonPayload ||
		report.StoresFinalResponsePayload ||
		report.StoresRunnerExecutionPayload ||
		report.StoresPromptRunnerActivationPayload ||
		report.StoresPromptRunnerActivationAuditPayload ||
		report.StoresPromptRunnerActivationKillSwitchBindingPayload ||
		report.StoresPromptRunnerActivationReadinessMatrixPayload ||
		report.StoresPromptRunnerActivationDryRunUnlockPolicyPayload ||
		report.StoresPromptRunnerActivationImplementationEntryPayload ||
		report.StoresPromptRunnerNoOpActivationHarnessPayload ||
		report.StoresPromptRunnerNoOpEventUpdateBridgePayload ||
		report.StoresPromptRunnerNoOpResponseFlushBridgePayload ||
		report.StoresPromptRunnerRealRunReadinessReviewPayload ||
		report.StoresPromptRunnerRealRunActivationRehearsalGatePayload ||
		report.StoresPromptRunnerOperatorEnablementChecklistPayload ||
		report.StoresPromptRunnerControlledActivationEntryPayload ||
		report.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalPayload ||
		report.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpPayload ||
		report.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationPayload ||
		report.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpPayload ||
		report.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalPayload ||
		report.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewPayload ||
		report.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpPayload ||
		report.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalPayload ||
		report.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpPayload ||
		report.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalPayload ||
		report.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpPayload ||
		report.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalPayload ||
		report.StoresToolOutput || report.StoresRawInput || report.StoresRawOutput ||
		report.StoresUsageCost || report.StoresDiffContent || report.StoresFileContent ||
		report.StoresStdoutStderr {
		t.Fatalf("runner preflight report must stay non-executing and non-storing: %#v", report)
	}
	data, err := json.Marshal(report)
	if err != nil {
		t.Fatalf("marshal runner preflight report: %v", err)
	}
	body := string(data)
	for _, forbidden := range []string{"demo-secret", "sk-testsecret", `"rawInput"`, `"rawOutput"`, `"toolOutput"`, `"content"`, `"cost"`} {
		if strings.Contains(body, forbidden) {
			t.Fatalf("runner preflight report leaked forbidden field/value %q: %s", forbidden, body)
		}
	}
}

func TestACPRunnerPreflightGateRejectsUnknownOrMismatchedRun(t *testing.T) {
	srv := NewServer("test")
	sessionID := createSessionForTest(t, srv)
	if _, err := srv.NewRunnerPreflightReport(ACPRunnerPreflightRequest{
		SessionID: "missing-session",
	}); err == nil {
		t.Fatal("expected unknown session error")
	}
	if _, err := srv.NewRunnerPreflightReport(ACPRunnerPreflightRequest{
		SessionID:    sessionID,
		AdapterRunID: "missing-run",
	}); err == nil {
		t.Fatal("expected adapter run mismatch error")
	}
	run, err := srv.beginPromptRun(sessionID, json.RawMessage(`"prompt-1"`))
	if err != nil {
		t.Fatalf("beginPromptRun: %v", err)
	}
	defer func() {
		_, _, _ = srv.finishPromptRun(sessionID, run.ID, StopReasonRefusal, "prompt_run_registry_non_executing_skeleton")
	}()
	if _, err := srv.NewRunnerPreflightReport(ACPRunnerPreflightRequest{
		SessionID:    sessionID,
		AdapterRunID: "missing-run",
	}); err == nil {
		t.Fatal("expected active adapter run mismatch error")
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

func assertPromptLocalNoOpEventUpdateBridgeBlocked(t *testing.T, local PromptLocalMeta) {
	t.Helper()
	if local.PromptRunnerNoOpEventUpdateBridgeMode != "non_executing_prompt_runner_noop_event_update_bridge" ||
		local.PromptRunnerNoOpEventUpdateBridgeReady ||
		!local.PromptRunnerNoOpEventUpdateBridgeSkeleton ||
		local.PromptRunnerNoOpEventUpdateBridgeAllowed ||
		local.PromptRunnerNoOpEventUpdateBridgeMethodCallable ||
		!local.PromptRunnerNoOpEventUpdateBridgeEvaluatesNoOpHarness ||
		local.PromptRunnerNoOpEventUpdateBridgeNoOpHarnessReady ||
		local.PromptRunnerNoOpEventUpdateBridgeSwitchEnabled ||
		local.PromptRunnerNoOpEventUpdateBridgeEventSequenceReady ||
		local.PromptRunnerNoOpEventUpdateBridgeUpdateEnvelopeReady ||
		local.PromptRunnerNoOpEventUpdateBridgeCompletionEnvelopeReady ||
		local.PromptRunnerNoOpEventUpdateBridgeCancelEnvelopeReady ||
		local.PromptRunnerNoOpEventUpdateBridgeUpdateRedactionReady ||
		local.PromptRunnerNoOpEventUpdateBridgeCompletionStopReasonReady ||
		local.PromptRunnerNoOpEventUpdateBridgeCancelStopReasonReady ||
		!local.PromptRunnerNoOpEventUpdateBridgeNoStorePolicyReady ||
		local.PromptRunnerNoOpEventUpdateBridgeBlockedReasonCount != 9 ||
		local.PromptRunnerNoOpEventUpdateBridgeCheckCount != 26 ||
		local.PromptRunnerNoOpEventUpdateBridgeSummaryCount != 1 ||
		local.PromptRunnerNoOpEventUpdateBridgeConsumesRunnerEvents ||
		local.PromptRunnerNoOpEventUpdateBridgeConsumesRunnerCompletion ||
		local.PromptRunnerNoOpEventUpdateBridgeConsumesRunnerResult ||
		local.PromptRunnerNoOpEventUpdateBridgeDispatchesClientUpdate ||
		local.PromptRunnerNoOpEventUpdateBridgeStartsRunner ||
		local.PromptRunnerNoOpEventUpdateBridgePassesControl ||
		local.PromptRunnerNoOpEventUpdateBridgeCallsModelRunner ||
		local.PromptRunnerNoOpEventUpdateBridgeCallsToolRunner ||
		local.PromptRunnerNoOpEventUpdateBridgeStartsModelRunner ||
		local.PromptRunnerNoOpEventUpdateBridgeStartsToolRunner ||
		local.EmitsPromptRunnerNoOpEventUpdateBridgeContent ||
		local.StoresPromptRunnerNoOpEventUpdateBridgePayload {
		t.Fatalf("unexpected prompt no-op event/update bridge meta: %#v", local)
	}
}

func assertPromptLocalNoOpResponseFlushBridgeBlocked(t *testing.T, local PromptLocalMeta) {
	t.Helper()
	if local.PromptRunnerNoOpResponseFlushBridgeMode != "non_executing_prompt_runner_noop_response_flush_bridge" ||
		local.PromptRunnerNoOpResponseFlushBridgeReady ||
		!local.PromptRunnerNoOpResponseFlushBridgeSkeleton ||
		local.PromptRunnerNoOpResponseFlushBridgeAllowed ||
		local.PromptRunnerNoOpResponseFlushBridgeMethodCallable ||
		!local.PromptRunnerNoOpResponseFlushBridgeEvaluatesEventBridge ||
		local.PromptRunnerNoOpResponseFlushBridgeEventBridgeReady ||
		local.PromptRunnerNoOpResponseFlushBridgeSwitchEnabled ||
		local.PromptRunnerNoOpResponseFlushBridgePendingFlushReady ||
		local.PromptRunnerNoOpResponseFlushBridgeCompletionFlushReady ||
		local.PromptRunnerNoOpResponseFlushBridgeCancelledFlushReady ||
		local.PromptRunnerNoOpResponseFlushBridgeRedactionReady ||
		local.PromptRunnerNoOpResponseFlushBridgeStopReasonReady ||
		local.PromptRunnerNoOpResponseFlushBridgeMetaEnvelopeReady ||
		!local.PromptRunnerNoOpResponseFlushBridgeNoStorePolicyReady ||
		local.PromptRunnerNoOpResponseFlushBridgeBlockedReasonCount != 8 ||
		local.PromptRunnerNoOpResponseFlushBridgeCheckCount != 30 ||
		local.PromptRunnerNoOpResponseFlushBridgeSummaryCount != 1 ||
		local.PromptRunnerNoOpResponseFlushBridgeFlushesPendingResponse ||
		local.PromptRunnerNoOpResponseFlushBridgeCompletesPrompt ||
		local.PromptRunnerNoOpResponseFlushBridgeDispatchesClientResponse ||
		local.PromptRunnerNoOpResponseFlushBridgeStartsRunner ||
		local.PromptRunnerNoOpResponseFlushBridgePassesControl ||
		local.PromptRunnerNoOpResponseFlushBridgeCallsModelRunner ||
		local.PromptRunnerNoOpResponseFlushBridgeCallsToolRunner ||
		local.PromptRunnerNoOpResponseFlushBridgeStartsModelRunner ||
		local.PromptRunnerNoOpResponseFlushBridgeStartsToolRunner ||
		local.EmitsPromptRunnerNoOpResponseFlushBridgeContent ||
		local.StoresPromptRunnerNoOpResponseFlushBridgePayload {
		t.Fatalf("unexpected prompt no-op response flush bridge meta: %#v", local)
	}
}

func assertPromptLocalRealRunReadinessReviewBlocked(t *testing.T, local PromptLocalMeta) {
	t.Helper()
	if local.PromptRunnerRealRunReadinessReviewMode != "non_executing_prompt_runner_real_run_readiness_review" ||
		local.PromptRunnerRealRunReadinessReviewReady ||
		!local.PromptRunnerRealRunReadinessReviewSkeleton ||
		local.PromptRunnerRealRunReadinessReviewAllowed ||
		local.PromptRunnerRealRunReadinessReviewMethodCallable ||
		!local.PromptRunnerRealRunReadinessReviewEvaluatesResponseFlushBridge ||
		local.PromptRunnerRealRunReadinessReviewResponseFlushBridgeReady ||
		local.PromptRunnerRealRunReadinessReviewSwitchEnabled ||
		local.PromptRunnerRealRunReadinessReviewKillSwitchDisengaged ||
		local.PromptRunnerRealRunReadinessReviewActivationSwitchEnabled ||
		local.PromptRunnerRealRunReadinessReviewImplementationSwitchEnabled ||
		local.PromptRunnerRealRunReadinessReviewRollbackSwitchEnabled ||
		local.PromptRunnerRealRunReadinessReviewRollbackPlanReady ||
		local.PromptRunnerRealRunReadinessReviewLocalOnlyBoundaryReady ||
		local.PromptRunnerRealRunReadinessReviewOperatorConfirmation ||
		local.PromptRunnerRealRunReadinessReviewTestGateReady ||
		local.PromptRunnerRealRunReadinessReviewRegressionGateReady ||
		!local.PromptRunnerRealRunReadinessReviewRemoteEndpointClosed ||
		!local.PromptRunnerRealRunReadinessReviewNoStorePolicyReady ||
		local.PromptRunnerRealRunReadinessReviewBlockedReasonCount != 11 ||
		local.PromptRunnerRealRunReadinessReviewCheckCount != 34 ||
		local.PromptRunnerRealRunReadinessReviewSummaryCount != 1 ||
		local.PromptRunnerRealRunReadinessReviewStartsRunner ||
		local.PromptRunnerRealRunReadinessReviewPassesControl ||
		local.PromptRunnerRealRunReadinessReviewCallsModelRunner ||
		local.PromptRunnerRealRunReadinessReviewCallsToolRunner ||
		local.PromptRunnerRealRunReadinessReviewStartsModelRunner ||
		local.PromptRunnerRealRunReadinessReviewStartsToolRunner ||
		local.PromptRunnerRealRunReadinessReviewFlushesPendingResponse ||
		local.PromptRunnerRealRunReadinessReviewCompletesPrompt ||
		local.PromptRunnerRealRunReadinessReviewDispatchesClientResponse ||
		local.EmitsPromptRunnerRealRunReadinessReviewContent ||
		local.StoresPromptRunnerRealRunReadinessReviewPayload {
		t.Fatalf("unexpected prompt real-run readiness review meta: %#v", local)
	}
}

func assertPromptLocalRealRunActivationRehearsalGateBlocked(t *testing.T, local PromptLocalMeta) {
	t.Helper()
	if local.PromptRunnerRealRunActivationRehearsalGateMode != "non_executing_prompt_runner_real_run_activation_rehearsal_gate" ||
		local.PromptRunnerRealRunActivationRehearsalGateReady ||
		!local.PromptRunnerRealRunActivationRehearsalGateSkeleton ||
		local.PromptRunnerRealRunActivationRehearsalGateAllowed ||
		local.PromptRunnerRealRunActivationRehearsalGateMethodCallable ||
		!local.PromptRunnerRealRunActivationRehearsalGateEvaluatesReadinessReview ||
		local.PromptRunnerRealRunActivationRehearsalGateReadinessReviewReady ||
		local.PromptRunnerRealRunActivationRehearsalGateSwitchEnabled ||
		local.PromptRunnerRealRunActivationRehearsalGateKillSwitchDisengaged ||
		local.PromptRunnerRealRunActivationRehearsalGateRollbackPlanReady ||
		local.PromptRunnerRealRunActivationRehearsalGateOperatorConfirmation ||
		local.PromptRunnerRealRunActivationRehearsalGateTestGateReady ||
		local.PromptRunnerRealRunActivationRehearsalGateRegressionGateReady ||
		!local.PromptRunnerRealRunActivationRehearsalGateRemoteEndpointClosed ||
		!local.PromptRunnerRealRunActivationRehearsalGateNoStorePolicyReady ||
		local.PromptRunnerRealRunActivationRehearsalGateBlockedReasonCount != 7 ||
		local.PromptRunnerRealRunActivationRehearsalGateCheckCount != 31 ||
		local.PromptRunnerRealRunActivationRehearsalGateSummaryCount != 1 ||
		local.PromptRunnerRealRunActivationRehearsalGateStartsRunner ||
		local.PromptRunnerRealRunActivationRehearsalGatePassesControl ||
		local.PromptRunnerRealRunActivationRehearsalGateCallsModelRunner ||
		local.PromptRunnerRealRunActivationRehearsalGateCallsToolRunner ||
		local.PromptRunnerRealRunActivationRehearsalGateStartsModelRunner ||
		local.PromptRunnerRealRunActivationRehearsalGateStartsToolRunner ||
		local.PromptRunnerRealRunActivationRehearsalGateFlushesPendingResponse ||
		local.PromptRunnerRealRunActivationRehearsalGateCompletesPrompt ||
		local.PromptRunnerRealRunActivationRehearsalGateDispatchesClientResponse ||
		local.EmitsPromptRunnerRealRunActivationRehearsalGateContent ||
		local.StoresPromptRunnerRealRunActivationRehearsalGatePayload {
		t.Fatalf("unexpected prompt real-run activation rehearsal gate meta: %#v", local)
	}
}

func assertPromptLocalOperatorEnablementChecklistBlocked(t *testing.T, local PromptLocalMeta) {
	t.Helper()
	if local.PromptRunnerOperatorEnablementChecklistMode != "non_executing_prompt_runner_operator_enablement_checklist" ||
		local.PromptRunnerOperatorEnablementChecklistReady ||
		!local.PromptRunnerOperatorEnablementChecklistSkeleton ||
		local.PromptRunnerOperatorEnablementChecklistAllowed ||
		local.PromptRunnerOperatorEnablementChecklistMethodCallable ||
		!local.PromptRunnerOperatorEnablementChecklistEvaluatesActivationRehearsalGate ||
		local.PromptRunnerOperatorEnablementChecklistActivationRehearsalGateReady ||
		local.PromptRunnerOperatorEnablementChecklistSwitchEnabled ||
		local.PromptRunnerOperatorEnablementChecklistKillSwitchDisengaged ||
		local.PromptRunnerOperatorEnablementChecklistOperatorConfirmation ||
		local.PromptRunnerOperatorEnablementChecklistRunbookReady ||
		local.PromptRunnerOperatorEnablementChecklistRollbackConfirmationReady ||
		local.PromptRunnerOperatorEnablementChecklistTestGateReady ||
		local.PromptRunnerOperatorEnablementChecklistRegressionGateReady ||
		local.PromptRunnerOperatorEnablementChecklistReleaseReadinessReady ||
		!local.PromptRunnerOperatorEnablementChecklistRemoteEndpointClosed ||
		!local.PromptRunnerOperatorEnablementChecklistNoStorePolicyReady ||
		local.PromptRunnerOperatorEnablementChecklistBlockedReasonCount != 9 ||
		local.PromptRunnerOperatorEnablementChecklistCheckCount != 34 ||
		local.PromptRunnerOperatorEnablementChecklistSummaryCount != 1 ||
		local.PromptRunnerOperatorEnablementChecklistStartsRunner ||
		local.PromptRunnerOperatorEnablementChecklistPassesControl ||
		local.PromptRunnerOperatorEnablementChecklistCallsModelRunner ||
		local.PromptRunnerOperatorEnablementChecklistCallsToolRunner ||
		local.PromptRunnerOperatorEnablementChecklistStartsModelRunner ||
		local.PromptRunnerOperatorEnablementChecklistStartsToolRunner ||
		local.PromptRunnerOperatorEnablementChecklistFlushesPendingResponse ||
		local.PromptRunnerOperatorEnablementChecklistCompletesPrompt ||
		local.PromptRunnerOperatorEnablementChecklistDispatchesClientResponse ||
		local.EmitsPromptRunnerOperatorEnablementChecklistContent ||
		local.StoresPromptRunnerOperatorEnablementChecklistPayload ||
		local.StoresPromptRunnerControlledActivationEntryPayload {
		t.Fatalf("unexpected prompt operator enablement checklist meta: %#v", local)
	}
}

func assertPromptLocalControlledActivationEntryBlocked(t *testing.T, local PromptLocalMeta) {
	t.Helper()
	if local.PromptRunnerControlledActivationEntryMode != "non_executing_prompt_runner_controlled_activation_entry" ||
		local.PromptRunnerControlledActivationEntryReady ||
		!local.PromptRunnerControlledActivationEntrySkeleton ||
		local.PromptRunnerControlledActivationEntryAllowed ||
		local.PromptRunnerControlledActivationEntryMethodCallable ||
		!local.PromptRunnerControlledActivationEntryEvaluatesOperatorChecklist ||
		local.PromptRunnerControlledActivationEntryOperatorChecklistReady ||
		local.PromptRunnerControlledActivationEntrySwitchEnabled ||
		local.PromptRunnerControlledActivationEntryKillSwitchDisengaged ||
		local.PromptRunnerControlledActivationEntryAllowlistReady ||
		local.PromptRunnerControlledActivationEntryRollbackReady ||
		local.PromptRunnerControlledActivationEntryGateChainReady ||
		local.PromptRunnerControlledActivationEntryOperatorConfirmation ||
		local.PromptRunnerControlledActivationEntryTestGateReady ||
		local.PromptRunnerControlledActivationEntryRegressionGateReady ||
		local.PromptRunnerControlledActivationEntryReleaseReadinessReady ||
		!local.PromptRunnerControlledActivationEntryRemoteEndpointClosed ||
		!local.PromptRunnerControlledActivationEntryNoStorePolicyReady ||
		local.PromptRunnerControlledActivationEntryBlockedReasonCount != 10 ||
		local.PromptRunnerControlledActivationEntryCheckCount != 36 ||
		local.PromptRunnerControlledActivationEntrySummaryCount != 1 ||
		local.PromptRunnerControlledActivationEntryStartsRunner ||
		local.PromptRunnerControlledActivationEntryPassesControl ||
		local.PromptRunnerControlledActivationEntryCallsModelRunner ||
		local.PromptRunnerControlledActivationEntryCallsToolRunner ||
		local.PromptRunnerControlledActivationEntryStartsModelRunner ||
		local.PromptRunnerControlledActivationEntryStartsToolRunner ||
		local.PromptRunnerControlledActivationEntryFlushesPendingResponse ||
		local.PromptRunnerControlledActivationEntryCompletesPrompt ||
		local.PromptRunnerControlledActivationEntryDispatchesClientResponse ||
		local.EmitsPromptRunnerControlledActivationEntryContent ||
		local.StoresPromptRunnerControlledActivationEntryPayload {
		t.Fatalf("unexpected prompt controlled activation entry meta: %#v", local)
	}
}

func assertPromptLocalAdapterWiringProofBlocked(t *testing.T, local PromptLocalMeta) {
	t.Helper()
	if local.PromptRunnerAdapterWiringProofMode != "non_executing_prompt_runner_adapter_wiring_proof" ||
		local.PromptRunnerAdapterWiringProofReady ||
		!local.PromptRunnerAdapterWiringProofSkeleton ||
		local.PromptRunnerAdapterWiringProofAllowed ||
		local.PromptRunnerAdapterWiringProofMethodCallable ||
		!local.PromptRunnerAdapterWiringProofEvaluatesControlledActivationEntry ||
		local.PromptRunnerAdapterWiringProofControlledActivationEntryReady ||
		local.PromptRunnerAdapterWiringProofSwitchEnabled ||
		local.PromptRunnerAdapterWiringProofKillSwitchDisengaged ||
		local.PromptRunnerAdapterWiringProofAdapterWiringReady ||
		local.PromptRunnerAdapterWiringProofRollbackDrillReady ||
		local.PromptRunnerAdapterWiringProofFailureEnvelopeReady ||
		local.PromptRunnerAdapterWiringProofAdapterBoundaryReady ||
		!local.PromptRunnerAdapterWiringProofRemoteEndpointClosed ||
		!local.PromptRunnerAdapterWiringProofNoStorePolicyReady ||
		local.PromptRunnerAdapterWiringProofBlockedReasonCount != 6 ||
		local.PromptRunnerAdapterWiringProofCheckCount != 33 ||
		local.PromptRunnerAdapterWiringProofSummaryCount != 1 ||
		local.PromptRunnerAdapterWiringProofStartsRunner ||
		local.PromptRunnerAdapterWiringProofPassesControl ||
		local.PromptRunnerAdapterWiringProofCallsModelRunner ||
		local.PromptRunnerAdapterWiringProofCallsToolRunner ||
		local.PromptRunnerAdapterWiringProofStartsModelRunner ||
		local.PromptRunnerAdapterWiringProofStartsToolRunner ||
		local.PromptRunnerAdapterWiringProofFlushesPendingResponse ||
		local.PromptRunnerAdapterWiringProofCompletesPrompt ||
		local.PromptRunnerAdapterWiringProofDispatchesClientResponse ||
		local.EmitsPromptRunnerAdapterWiringProofContent ||
		local.StoresPromptRunnerAdapterWiringProofPayload {
		t.Fatalf("unexpected prompt adapter wiring proof meta: %#v", local)
	}
}

func assertPromptLocalAdapterInvocationQuarantineBlocked(t *testing.T, local PromptLocalMeta) {
	t.Helper()
	if local.PromptRunnerAdapterInvocationQuarantineMode != "non_executing_prompt_runner_adapter_invocation_quarantine" ||
		local.PromptRunnerAdapterInvocationQuarantineReady ||
		!local.PromptRunnerAdapterInvocationQuarantineSkeleton ||
		local.PromptRunnerAdapterInvocationQuarantineAllowed ||
		local.PromptRunnerAdapterInvocationQuarantineMethodCallable ||
		!local.PromptRunnerAdapterInvocationQuarantineEvaluatesAdapterWiringProof ||
		local.PromptRunnerAdapterInvocationQuarantineAdapterWiringProofReady ||
		local.PromptRunnerAdapterInvocationQuarantineSwitchEnabled ||
		local.PromptRunnerAdapterInvocationQuarantineKillSwitchDisengaged ||
		local.PromptRunnerAdapterInvocationQuarantinePolicyReady ||
		local.PromptRunnerAdapterInvocationQuarantineAllowlistReady ||
		local.PromptRunnerAdapterInvocationQuarantineDryRunEnvelopeReady ||
		local.PromptRunnerAdapterInvocationQuarantineResponseBoundaryReady ||
		local.PromptRunnerAdapterInvocationQuarantineSideEffectBoundaryReady ||
		!local.PromptRunnerAdapterInvocationQuarantineRemoteEndpointClosed ||
		!local.PromptRunnerAdapterInvocationQuarantineNoStorePolicyReady ||
		local.PromptRunnerAdapterInvocationQuarantineBlockedReasonCount != 7 ||
		local.PromptRunnerAdapterInvocationQuarantineCheckCount != 35 ||
		local.PromptRunnerAdapterInvocationQuarantineSummaryCount != 1 ||
		local.PromptRunnerAdapterInvocationQuarantineCallsAdapter ||
		local.PromptRunnerAdapterInvocationQuarantineStartsRunner ||
		local.PromptRunnerAdapterInvocationQuarantinePassesControl ||
		local.PromptRunnerAdapterInvocationQuarantineCallsModelRunner ||
		local.PromptRunnerAdapterInvocationQuarantineCallsToolRunner ||
		local.PromptRunnerAdapterInvocationQuarantineStartsModelRunner ||
		local.PromptRunnerAdapterInvocationQuarantineStartsToolRunner ||
		local.PromptRunnerAdapterInvocationQuarantineFlushesPendingResponse ||
		local.PromptRunnerAdapterInvocationQuarantineCompletesPrompt ||
		local.PromptRunnerAdapterInvocationQuarantineDispatchesClientResponse ||
		local.EmitsPromptRunnerAdapterInvocationQuarantineContent ||
		local.StoresPromptRunnerAdapterInvocationQuarantinePayload {
		t.Fatalf("unexpected prompt adapter invocation quarantine meta: %#v", local)
	}
}

func assertPromptLocalAdapterResultQuarantineBlocked(t *testing.T, local PromptLocalMeta) {
	t.Helper()
	if local.PromptRunnerAdapterResultQuarantineMode != "non_executing_prompt_runner_adapter_result_quarantine" ||
		local.PromptRunnerAdapterResultQuarantineReady ||
		!local.PromptRunnerAdapterResultQuarantineSkeleton ||
		local.PromptRunnerAdapterResultQuarantineAllowed ||
		local.PromptRunnerAdapterResultQuarantineMethodCallable ||
		!local.PromptRunnerAdapterResultQuarantineEvaluatesAdapterInvocationQuarantine ||
		local.PromptRunnerAdapterResultQuarantineAdapterInvocationQuarantineReady ||
		local.PromptRunnerAdapterResultQuarantineSwitchEnabled ||
		local.PromptRunnerAdapterResultQuarantineKillSwitchDisengaged ||
		local.PromptRunnerAdapterResultQuarantinePolicyReady ||
		local.PromptRunnerAdapterResultQuarantineEnvelopeReady ||
		local.PromptRunnerAdapterResultQuarantineResponseCaptureReady ||
		local.PromptRunnerAdapterResultQuarantineFailureEnvelopeReady ||
		local.PromptRunnerAdapterResultQuarantineRedactionReady ||
		!local.PromptRunnerAdapterResultQuarantineRemoteEndpointClosed ||
		!local.PromptRunnerAdapterResultQuarantineNoStorePolicyReady ||
		local.PromptRunnerAdapterResultQuarantineBlockedReasonCount != 7 ||
		local.PromptRunnerAdapterResultQuarantineCheckCount != 36 ||
		local.PromptRunnerAdapterResultQuarantineSummaryCount != 1 ||
		local.PromptRunnerAdapterResultQuarantineCallsAdapter ||
		local.PromptRunnerAdapterResultQuarantineConsumesAdapterResult ||
		local.PromptRunnerAdapterResultQuarantineStartsRunner ||
		local.PromptRunnerAdapterResultQuarantinePassesControl ||
		local.PromptRunnerAdapterResultQuarantineCallsModelRunner ||
		local.PromptRunnerAdapterResultQuarantineCallsToolRunner ||
		local.PromptRunnerAdapterResultQuarantineStartsModelRunner ||
		local.PromptRunnerAdapterResultQuarantineStartsToolRunner ||
		local.PromptRunnerAdapterResultQuarantineFlushesPendingResponse ||
		local.PromptRunnerAdapterResultQuarantineCompletesPrompt ||
		local.PromptRunnerAdapterResultQuarantineDispatchesClientResponse ||
		local.EmitsPromptRunnerAdapterResultQuarantineContent ||
		local.StoresPromptRunnerAdapterResultQuarantinePayload {
		t.Fatalf("unexpected prompt adapter result quarantine meta: %#v", local)
	}
}

func assertPromptLocalResponseDispatchQuarantineBlocked(t *testing.T, local PromptLocalMeta) {
	t.Helper()
	if local.PromptRunnerResponseDispatchQuarantineMode != "non_executing_prompt_runner_response_dispatch_quarantine" ||
		local.PromptRunnerResponseDispatchQuarantineReady ||
		!local.PromptRunnerResponseDispatchQuarantineSkeleton ||
		local.PromptRunnerResponseDispatchQuarantineAllowed ||
		local.PromptRunnerResponseDispatchQuarantineMethodCallable ||
		!local.PromptRunnerResponseDispatchQuarantineEvaluatesAdapterResult ||
		local.PromptRunnerResponseDispatchQuarantineAdapterResultReady ||
		local.PromptRunnerResponseDispatchQuarantineSwitchEnabled ||
		local.PromptRunnerResponseDispatchQuarantineKillSwitchDisengaged ||
		local.PromptRunnerResponseDispatchQuarantinePolicyReady ||
		local.PromptRunnerResponseDispatchQuarantineEnvelopeReady ||
		local.PromptRunnerResponseDispatchQuarantineClientResponseReady ||
		local.PromptRunnerResponseDispatchQuarantineCompletionHandoffReady ||
		local.PromptRunnerResponseDispatchQuarantineRedactionReady ||
		!local.PromptRunnerResponseDispatchQuarantineRemoteEndpointClosed ||
		!local.PromptRunnerResponseDispatchQuarantineNoStorePolicyReady ||
		local.PromptRunnerResponseDispatchQuarantineBlockedReasonCount != 7 ||
		local.PromptRunnerResponseDispatchQuarantineCheckCount != 37 ||
		local.PromptRunnerResponseDispatchQuarantineSummaryCount != 1 ||
		local.PromptRunnerResponseDispatchQuarantineCallsAdapter ||
		local.PromptRunnerResponseDispatchQuarantineConsumesAdapterResult ||
		local.PromptRunnerResponseDispatchQuarantineStartsRunner ||
		local.PromptRunnerResponseDispatchQuarantinePassesControl ||
		local.PromptRunnerResponseDispatchQuarantineCallsModelRunner ||
		local.PromptRunnerResponseDispatchQuarantineCallsToolRunner ||
		local.PromptRunnerResponseDispatchQuarantineStartsModelRunner ||
		local.PromptRunnerResponseDispatchQuarantineStartsToolRunner ||
		local.PromptRunnerResponseDispatchQuarantineFlushesPendingResponse ||
		local.PromptRunnerResponseDispatchQuarantineCompletesPrompt ||
		local.PromptRunnerResponseDispatchQuarantineDispatchesClientResponse ||
		local.EmitsPromptRunnerResponseDispatchQuarantineContent ||
		local.StoresPromptRunnerResponseDispatchQuarantinePayload {
		t.Fatalf("unexpected prompt response dispatch quarantine meta: %#v", local)
	}
}

func assertPromptLocalPromptTurnCompletionQuarantineBlocked(t *testing.T, local PromptLocalMeta) {
	t.Helper()
	if local.PromptTurnCompletionQuarantineMode != "non_executing_prompt_turn_completion_quarantine" ||
		local.PromptTurnCompletionQuarantineReady ||
		!local.PromptTurnCompletionQuarantineSkeleton ||
		local.PromptTurnCompletionQuarantineAllowed ||
		local.PromptTurnCompletionQuarantineMethodCallable ||
		!local.PromptTurnCompletionQuarantineEvaluatesResponseDispatch ||
		local.PromptTurnCompletionQuarantineResponseDispatchReady ||
		local.PromptTurnCompletionQuarantineSwitchEnabled ||
		local.PromptTurnCompletionQuarantineKillSwitchDisengaged ||
		local.PromptTurnCompletionQuarantinePolicyReady ||
		local.PromptTurnCompletionQuarantineEnvelopeReady ||
		local.PromptTurnTerminalStopReasonQuarantineReady ||
		local.PromptTurnCompletionAuditHandoffReady ||
		local.PromptTurnCompletionRedactionReady ||
		!local.PromptTurnCompletionQuarantineRemoteEndpointClosed ||
		!local.PromptTurnCompletionQuarantineNoStorePolicyReady ||
		local.PromptTurnCompletionQuarantineBlockedReasonCount != 7 ||
		local.PromptTurnCompletionQuarantineCheckCount != 38 ||
		local.PromptTurnCompletionQuarantineSummaryCount != 1 ||
		local.PromptTurnCompletionQuarantineCallsAdapter ||
		local.PromptTurnCompletionQuarantineConsumesAdapterResult ||
		local.PromptTurnCompletionQuarantineStartsRunner ||
		local.PromptTurnCompletionQuarantinePassesControl ||
		local.PromptTurnCompletionQuarantineCallsModelRunner ||
		local.PromptTurnCompletionQuarantineCallsToolRunner ||
		local.PromptTurnCompletionQuarantineStartsModelRunner ||
		local.PromptTurnCompletionQuarantineStartsToolRunner ||
		local.PromptTurnCompletionQuarantineFlushesPendingResponse ||
		local.PromptTurnCompletionQuarantineCompletesPrompt ||
		local.PromptTurnCompletionQuarantineDispatchesClientResponse ||
		local.EmitsPromptTurnCompletionQuarantineContent ||
		local.StoresPromptTurnCompletionQuarantinePayload {
		t.Fatalf("unexpected prompt turn completion quarantine meta: %#v", local)
	}
}

func assertPromptLocalPromptTurnFinalResponseHandoffBlocked(t *testing.T, local PromptLocalMeta) {
	t.Helper()
	if local.PromptTurnFinalResponseHandoffMode != "non_executing_prompt_turn_final_response_handoff" ||
		local.PromptTurnFinalResponseHandoffReady ||
		!local.PromptTurnFinalResponseHandoffSkeleton ||
		local.PromptTurnFinalResponseHandoffAllowed ||
		local.PromptTurnFinalResponseHandoffMethodCallable ||
		!local.PromptTurnFinalResponseHandoffEvaluatesCompletionQuarantine ||
		local.PromptTurnFinalResponseHandoffCompletionQuarantineReady ||
		local.PromptTurnFinalResponseHandoffSwitchEnabled ||
		local.PromptTurnFinalResponseHandoffKillSwitchDisengaged ||
		local.PromptTurnFinalResponseHandoffPolicyReady ||
		local.PromptTurnFinalResponseHandoffEnvelopeReady ||
		local.PromptTurnFinalResponseSingleResponseGuaranteeReady ||
		local.PromptTurnFinalResponseStopReasonHandoffReady ||
		local.PromptTurnFinalResponseHandoffRedactionReady ||
		!local.PromptTurnFinalResponseHandoffRemoteEndpointClosed ||
		!local.PromptTurnFinalResponseHandoffNoStorePolicyReady ||
		local.PromptTurnFinalResponseHandoffBlockedReasonCount != 7 ||
		local.PromptTurnFinalResponseHandoffCheckCount != 39 ||
		local.PromptTurnFinalResponseHandoffSummaryCount != 1 ||
		local.PromptTurnFinalResponseHandoffCallsAdapter ||
		local.PromptTurnFinalResponseHandoffConsumesAdapterResult ||
		local.PromptTurnFinalResponseHandoffStartsRunner ||
		local.PromptTurnFinalResponseHandoffPassesControl ||
		local.PromptTurnFinalResponseHandoffCallsModelRunner ||
		local.PromptTurnFinalResponseHandoffCallsToolRunner ||
		local.PromptTurnFinalResponseHandoffStartsModelRunner ||
		local.PromptTurnFinalResponseHandoffStartsToolRunner ||
		local.PromptTurnFinalResponseHandoffFlushesPendingResponse ||
		local.PromptTurnFinalResponseHandoffCompletesPrompt ||
		local.PromptTurnFinalResponseHandoffDispatchesClientResponse ||
		local.EmitsPromptTurnFinalResponseHandoffContent ||
		local.StoresPromptTurnFinalResponseHandoffPayload {
		t.Fatalf("unexpected prompt turn final response handoff meta: %#v", local)
	}
}

func assertPromptLocalPromptTurnResponseCommitQuarantineBlocked(t *testing.T, local PromptLocalMeta) {
	t.Helper()
	if local.PromptTurnResponseCommitQuarantineMode != "non_executing_prompt_turn_response_commit_quarantine" ||
		local.PromptTurnResponseCommitQuarantineReady ||
		!local.PromptTurnResponseCommitQuarantineSkeleton ||
		local.PromptTurnResponseCommitQuarantineAllowed ||
		local.PromptTurnResponseCommitQuarantineMethodCallable ||
		!local.PromptTurnResponseCommitQuarantineEvaluatesFinalResponseHandoff ||
		local.PromptTurnResponseCommitQuarantineFinalResponseHandoffReady ||
		local.PromptTurnResponseCommitQuarantineSwitchEnabled ||
		local.PromptTurnResponseCommitQuarantineKillSwitchDisengaged ||
		local.PromptTurnResponseCommitQuarantinePolicyReady ||
		local.PromptTurnResponseCommitEnvelopeReady ||
		local.PromptTurnSingleResponseCommitReady ||
		local.PromptTurnClientResponseWriteBarrierReady ||
		local.PromptTurnResponseCommitRedactionReady ||
		!local.PromptTurnResponseCommitQuarantineRemoteEndpointClosed ||
		!local.PromptTurnResponseCommitQuarantineNoStorePolicyReady ||
		local.PromptTurnResponseCommitQuarantineBlockedReasonCount != 7 ||
		local.PromptTurnResponseCommitQuarantineCheckCount != 40 ||
		local.PromptTurnResponseCommitQuarantineSummaryCount != 1 ||
		local.PromptTurnResponseCommitQuarantineCallsAdapter ||
		local.PromptTurnResponseCommitQuarantineConsumesAdapterResult ||
		local.PromptTurnResponseCommitQuarantineStartsRunner ||
		local.PromptTurnResponseCommitQuarantinePassesControl ||
		local.PromptTurnResponseCommitQuarantineCallsModelRunner ||
		local.PromptTurnResponseCommitQuarantineCallsToolRunner ||
		local.PromptTurnResponseCommitQuarantineStartsModelRunner ||
		local.PromptTurnResponseCommitQuarantineStartsToolRunner ||
		local.PromptTurnResponseCommitQuarantineFlushesPendingResponse ||
		local.PromptTurnResponseCommitQuarantineCompletesPrompt ||
		local.PromptTurnResponseCommitQuarantineDispatchesClientResponse ||
		local.EmitsPromptTurnResponseCommitQuarantineContent ||
		local.StoresPromptTurnResponseCommitQuarantinePayload {
		t.Fatalf("unexpected prompt turn response commit quarantine meta: %#v", local)
	}
}

func assertPromptLocalPromptTurnTerminalResponseDeliveryBlocked(t *testing.T, local PromptLocalMeta) {
	t.Helper()
	if local.PromptTurnTerminalResponseDeliveryMode != "non_executing_prompt_turn_terminal_response_delivery" ||
		local.PromptTurnTerminalResponseDeliveryReady ||
		!local.PromptTurnTerminalResponseDeliverySkeleton ||
		local.PromptTurnTerminalResponseDeliveryAllowed ||
		local.PromptTurnTerminalResponseDeliveryMethodCallable ||
		!local.PromptTurnTerminalResponseDeliveryEvaluatesResponseCommitQuarantine ||
		local.PromptTurnTerminalResponseDeliveryResponseCommitQuarantineReady ||
		local.PromptTurnTerminalResponseDeliverySwitchEnabled ||
		local.PromptTurnTerminalResponseDeliveryKillSwitchDisengaged ||
		local.PromptTurnTerminalResponseDeliveryPolicyReady ||
		local.PromptTurnTerminalResponseEnvelopeReady ||
		local.PromptTurnSingleTerminalResponseReady ||
		local.PromptTurnClientDeliveryBarrierReady ||
		local.PromptTurnTerminalResponseDeliveryRedactionReady ||
		!local.PromptTurnTerminalResponseDeliveryRemoteEndpointClosed ||
		!local.PromptTurnTerminalResponseDeliveryNoStorePolicyReady ||
		local.PromptTurnTerminalResponseDeliveryBlockedReasonCount != 7 ||
		local.PromptTurnTerminalResponseDeliveryCheckCount != 41 ||
		local.PromptTurnTerminalResponseDeliverySummaryCount != 1 ||
		local.PromptTurnTerminalResponseDeliveryCallsAdapter ||
		local.PromptTurnTerminalResponseDeliveryConsumesAdapterResult ||
		local.PromptTurnTerminalResponseDeliveryStartsRunner ||
		local.PromptTurnTerminalResponseDeliveryPassesControl ||
		local.PromptTurnTerminalResponseDeliveryCallsModelRunner ||
		local.PromptTurnTerminalResponseDeliveryCallsToolRunner ||
		local.PromptTurnTerminalResponseDeliveryStartsModelRunner ||
		local.PromptTurnTerminalResponseDeliveryStartsToolRunner ||
		local.PromptTurnTerminalResponseDeliveryFlushesPendingResponse ||
		local.PromptTurnTerminalResponseDeliveryCompletesPrompt ||
		local.PromptTurnTerminalResponseDeliveryDispatchesClientResponse ||
		local.EmitsPromptTurnTerminalResponseDeliveryContent ||
		local.StoresPromptTurnTerminalResponseDeliveryPayload {
		t.Fatalf("unexpected prompt turn terminal response delivery meta: %#v", local)
	}
}

func assertPromptLocalPromptTurnCompletionStateCommitBlocked(t *testing.T, local PromptLocalMeta) {
	t.Helper()
	if local.PromptTurnCompletionStateCommitMode != "non_executing_prompt_turn_completion_state_commit" ||
		local.PromptTurnCompletionStateCommitReady ||
		!local.PromptTurnCompletionStateCommitSkeleton ||
		local.PromptTurnCompletionStateCommitAllowed ||
		local.PromptTurnCompletionStateCommitMethodCallable ||
		!local.PromptTurnCompletionStateCommitEvaluatesTerminalResponseDelivery ||
		local.PromptTurnCompletionStateCommitTerminalResponseDeliveryReady ||
		local.PromptTurnCompletionStateCommitSwitchEnabled ||
		local.PromptTurnCompletionStateCommitKillSwitchDisengaged ||
		local.PromptTurnCompletionStateCommitPolicyReady ||
		local.PromptTurnCompletionStateEnvelopeReady ||
		local.PromptTurnSingleTerminalCompletionReady ||
		local.PromptTurnCompletionStatePersistenceBarrierReady ||
		local.PromptTurnCompletionStateCommitRedactionReady ||
		!local.PromptTurnCompletionStateCommitRemoteEndpointClosed ||
		!local.PromptTurnCompletionStateCommitNoStorePolicyReady ||
		local.PromptTurnCompletionStateCommitBlockedReasonCount != 7 ||
		local.PromptTurnCompletionStateCommitCheckCount != 42 ||
		local.PromptTurnCompletionStateCommitSummaryCount != 1 ||
		local.PromptTurnCompletionStateCommitCallsAdapter ||
		local.PromptTurnCompletionStateCommitConsumesAdapterResult ||
		local.PromptTurnCompletionStateCommitStartsRunner ||
		local.PromptTurnCompletionStateCommitPassesControl ||
		local.PromptTurnCompletionStateCommitCallsModelRunner ||
		local.PromptTurnCompletionStateCommitCallsToolRunner ||
		local.PromptTurnCompletionStateCommitStartsModelRunner ||
		local.PromptTurnCompletionStateCommitStartsToolRunner ||
		local.PromptTurnCompletionStateCommitFlushesPendingResponse ||
		local.PromptTurnCompletionStateCommitCompletesPrompt ||
		local.PromptTurnCompletionStateCommitDispatchesClientResponse ||
		local.EmitsPromptTurnCompletionStateCommitContent ||
		local.StoresPromptTurnCompletionStateCommitPayload {
		t.Fatalf("unexpected prompt turn completion state commit meta: %#v", local)
	}
}

func assertPromptLocalPromptTurnLifecycleCloseBlocked(t *testing.T, local PromptLocalMeta) {
	t.Helper()
	if local.PromptTurnLifecycleCloseMode != "non_executing_prompt_turn_lifecycle_close" ||
		local.PromptTurnLifecycleCloseReady ||
		!local.PromptTurnLifecycleCloseSkeleton ||
		local.PromptTurnLifecycleCloseAllowed ||
		local.PromptTurnLifecycleCloseMethodCallable ||
		!local.PromptTurnLifecycleCloseEvaluatesCompletionStateCommit ||
		local.PromptTurnLifecycleCloseCompletionStateCommitReady ||
		local.PromptTurnLifecycleCloseSwitchEnabled ||
		local.PromptTurnLifecycleCloseKillSwitchDisengaged ||
		local.PromptTurnLifecycleClosePolicyReady ||
		local.PromptTurnLifecycleCloseEnvelopeReady ||
		local.PromptTurnRunRegistryCloseReady ||
		local.PromptTurnLifecycleCloseAuditReady ||
		local.PromptTurnLifecycleCloseRedactionReady ||
		!local.PromptTurnLifecycleCloseRemoteEndpointClosed ||
		!local.PromptTurnLifecycleCloseNoStorePolicyReady ||
		local.PromptTurnLifecycleCloseBlockedReasonCount != 7 ||
		local.PromptTurnLifecycleCloseCheckCount != 43 ||
		local.PromptTurnLifecycleCloseSummaryCount != 1 ||
		local.PromptTurnLifecycleCloseCallsAdapter ||
		local.PromptTurnLifecycleCloseConsumesAdapterResult ||
		local.PromptTurnLifecycleCloseStartsRunner ||
		local.PromptTurnLifecycleClosePassesControl ||
		local.PromptTurnLifecycleCloseCallsModelRunner ||
		local.PromptTurnLifecycleCloseCallsToolRunner ||
		local.PromptTurnLifecycleCloseStartsModelRunner ||
		local.PromptTurnLifecycleCloseStartsToolRunner ||
		local.PromptTurnLifecycleCloseFlushesPendingResponse ||
		local.PromptTurnLifecycleCloseCompletesPrompt ||
		local.PromptTurnLifecycleCloseDispatchesClientResponse ||
		local.PromptTurnLifecycleCloseClosesRunRegistry ||
		local.EmitsPromptTurnLifecycleCloseContent ||
		local.StoresPromptTurnLifecycleClosePayload {
		t.Fatalf("unexpected prompt turn lifecycle close meta: %#v", local)
	}
}

func assertPromptLocalPromptTurnRunRegistryFinalizerBlocked(t *testing.T, local PromptLocalMeta) {
	t.Helper()
	if local.PromptTurnRunRegistryFinalizerMode != "non_executing_prompt_turn_run_registry_finalizer" ||
		local.PromptTurnRunRegistryFinalizerReady ||
		!local.PromptTurnRunRegistryFinalizerSkeleton ||
		local.PromptTurnRunRegistryFinalizerAllowed ||
		local.PromptTurnRunRegistryFinalizerMethodCallable ||
		!local.PromptTurnRunRegistryFinalizerEvaluatesLifecycleClose ||
		local.PromptTurnRunRegistryFinalizerLifecycleCloseReady ||
		local.PromptTurnRunRegistryFinalizerSwitchEnabled ||
		local.PromptTurnRunRegistryFinalizerKillSwitchDisengaged ||
		local.PromptTurnRunRegistryFinalizerPolicyReady ||
		local.PromptTurnRunRegistryFinalizerEnvelopeReady ||
		local.PromptTurnRunRegistryFinalizerSingleCloseBarrierReady ||
		local.PromptTurnRunRegistryFinalizerAuditReady ||
		local.PromptTurnRunRegistryFinalizerRedactionReady ||
		!local.PromptTurnRunRegistryFinalizerRemoteEndpointClosed ||
		!local.PromptTurnRunRegistryFinalizerNoStorePolicyReady ||
		local.PromptTurnRunRegistryFinalizerBlockedReasonCount != 7 ||
		local.PromptTurnRunRegistryFinalizerCheckCount != 44 ||
		local.PromptTurnRunRegistryFinalizerSummaryCount != 1 ||
		local.PromptTurnRunRegistryFinalizerCallsAdapter ||
		local.PromptTurnRunRegistryFinalizerConsumesAdapterResult ||
		local.PromptTurnRunRegistryFinalizerStartsRunner ||
		local.PromptTurnRunRegistryFinalizerPassesControl ||
		local.PromptTurnRunRegistryFinalizerCallsModelRunner ||
		local.PromptTurnRunRegistryFinalizerCallsToolRunner ||
		local.PromptTurnRunRegistryFinalizerStartsModelRunner ||
		local.PromptTurnRunRegistryFinalizerStartsToolRunner ||
		local.PromptTurnRunRegistryFinalizerFlushesPendingResponse ||
		local.PromptTurnRunRegistryFinalizerCompletesPrompt ||
		local.PromptTurnRunRegistryFinalizerDispatchesClientResponse ||
		local.PromptTurnRunRegistryFinalizerClosesRunRegistry ||
		local.EmitsPromptTurnRunRegistryFinalizerContent ||
		local.StoresPromptTurnRunRegistryFinalizerPayload {
		t.Fatalf("unexpected prompt turn run registry finalizer meta: %#v", local)
	}
}

func assertPromptLocalPromptTurnRunRegistryCloseCommitBlocked(t *testing.T, local PromptLocalMeta) {
	t.Helper()
	if local.PromptTurnRunRegistryCloseCommitMode != "non_executing_prompt_turn_run_registry_close_commit" ||
		local.PromptTurnRunRegistryCloseCommitReady ||
		!local.PromptTurnRunRegistryCloseCommitSkeleton ||
		local.PromptTurnRunRegistryCloseCommitAllowed ||
		local.PromptTurnRunRegistryCloseCommitMethodCallable ||
		!local.PromptTurnRunRegistryCloseCommitEvaluatesRunRegistryFinalizer ||
		local.PromptTurnRunRegistryCloseCommitRunRegistryFinalizerReady ||
		local.PromptTurnRunRegistryCloseCommitSwitchEnabled ||
		local.PromptTurnRunRegistryCloseCommitKillSwitchDisengaged ||
		local.PromptTurnRunRegistryCloseCommitPolicyReady ||
		local.PromptTurnRunRegistryCloseCommitEnvelopeReady ||
		local.PromptTurnRunRegistrySingleCloseCommitReady ||
		local.PromptTurnRunRegistryCloseCommitAuditReady ||
		local.PromptTurnRunRegistryCloseCommitRedactionReady ||
		!local.PromptTurnRunRegistryCloseCommitRemoteEndpointClosed ||
		!local.PromptTurnRunRegistryCloseCommitNoStorePolicyReady ||
		local.PromptTurnRunRegistryCloseCommitBlockedReasonCount != 7 ||
		local.PromptTurnRunRegistryCloseCommitCheckCount != 45 ||
		local.PromptTurnRunRegistryCloseCommitSummaryCount != 1 ||
		local.PromptTurnRunRegistryCloseCommitCallsAdapter ||
		local.PromptTurnRunRegistryCloseCommitConsumesAdapterResult ||
		local.PromptTurnRunRegistryCloseCommitStartsRunner ||
		local.PromptTurnRunRegistryCloseCommitPassesControl ||
		local.PromptTurnRunRegistryCloseCommitCallsModelRunner ||
		local.PromptTurnRunRegistryCloseCommitCallsToolRunner ||
		local.PromptTurnRunRegistryCloseCommitStartsModelRunner ||
		local.PromptTurnRunRegistryCloseCommitStartsToolRunner ||
		local.PromptTurnRunRegistryCloseCommitFlushesPendingResponse ||
		local.PromptTurnRunRegistryCloseCommitCompletesPrompt ||
		local.PromptTurnRunRegistryCloseCommitDispatchesClientResponse ||
		local.PromptTurnRunRegistryCloseCommitClosesRunRegistry ||
		local.EmitsPromptTurnRunRegistryCloseCommitContent ||
		local.StoresPromptTurnRunRegistryCloseCommitPayload {
		t.Fatalf("unexpected prompt turn run registry close commit meta: %#v", local)
	}
}

func assertPromptLocalPromptTurnRunRegistryCleanupAuditBlocked(t *testing.T, local PromptLocalMeta) {
	t.Helper()
	if local.PromptTurnRunRegistryCleanupAuditMode != "non_executing_prompt_turn_run_registry_cleanup_audit" ||
		local.PromptTurnRunRegistryCleanupAuditReady ||
		!local.PromptTurnRunRegistryCleanupAuditSkeleton ||
		local.PromptTurnRunRegistryCleanupAuditAllowed ||
		local.PromptTurnRunRegistryCleanupAuditMethodCallable ||
		!local.PromptTurnRunRegistryCleanupAuditEvaluatesCloseCommit ||
		local.PromptTurnRunRegistryCleanupAuditCloseCommitReady ||
		local.PromptTurnRunRegistryCleanupAuditSwitchEnabled ||
		local.PromptTurnRunRegistryCleanupAuditKillSwitchDisengaged ||
		local.PromptTurnRunRegistryCleanupAuditPolicyReady ||
		local.PromptTurnRunRegistryCleanupAuditEnvelopeReady ||
		local.PromptTurnRunRegistrySingleCleanupAuditReady ||
		local.PromptTurnRunRegistryCleanupAuditRecordReady ||
		local.PromptTurnRunRegistryCleanupAuditRedactionReady ||
		!local.PromptTurnRunRegistryCleanupAuditRemoteEndpointClosed ||
		!local.PromptTurnRunRegistryCleanupAuditNoStorePolicyReady ||
		local.PromptTurnRunRegistryCleanupAuditBlockedReasonCount != 7 ||
		local.PromptTurnRunRegistryCleanupAuditCheckCount != 46 ||
		local.PromptTurnRunRegistryCleanupAuditSummaryCount != 1 ||
		local.PromptTurnRunRegistryCleanupAuditCallsAdapter ||
		local.PromptTurnRunRegistryCleanupAuditConsumesAdapterResult ||
		local.PromptTurnRunRegistryCleanupAuditStartsRunner ||
		local.PromptTurnRunRegistryCleanupAuditPassesControl ||
		local.PromptTurnRunRegistryCleanupAuditCallsModelRunner ||
		local.PromptTurnRunRegistryCleanupAuditCallsToolRunner ||
		local.PromptTurnRunRegistryCleanupAuditStartsModelRunner ||
		local.PromptTurnRunRegistryCleanupAuditStartsToolRunner ||
		local.PromptTurnRunRegistryCleanupAuditFlushesPendingResponse ||
		local.PromptTurnRunRegistryCleanupAuditCompletesPrompt ||
		local.PromptTurnRunRegistryCleanupAuditDispatchesClientResponse ||
		local.PromptTurnRunRegistryCleanupAuditClosesRunRegistry ||
		local.PromptTurnRunRegistryCleanupAuditCleansRunRegistry ||
		local.EmitsPromptTurnRunRegistryCleanupAuditContent ||
		local.StoresPromptTurnRunRegistryCleanupAuditPayload {
		t.Fatalf("unexpected prompt turn run registry cleanup audit meta: %#v", local)
	}
}

func assertPromptLocalPromptTurnRunRegistryRetentionPolicyBlocked(t *testing.T, local PromptLocalMeta) {
	t.Helper()
	if local.PromptTurnRunRegistryRetentionPolicyMode != "non_executing_prompt_turn_run_registry_retention_policy" ||
		local.PromptTurnRunRegistryRetentionPolicyReady ||
		!local.PromptTurnRunRegistryRetentionPolicySkeleton ||
		local.PromptTurnRunRegistryRetentionPolicyAllowed ||
		local.PromptTurnRunRegistryRetentionPolicyMethodCallable ||
		!local.PromptTurnRunRegistryRetentionPolicyEvaluatesCleanupAudit ||
		local.PromptTurnRunRegistryRetentionPolicyCleanupAuditReady ||
		local.PromptTurnRunRegistryRetentionPolicySwitchEnabled ||
		local.PromptTurnRunRegistryRetentionPolicyKillSwitchDisengaged ||
		local.PromptTurnRunRegistryRetentionPolicyPolicyReady ||
		local.PromptTurnRunRegistryRetentionPolicyEnvelopeReady ||
		local.PromptTurnRunRegistryLocalRetentionBoundaryReady ||
		local.PromptTurnRunRegistryRetentionAuditSummaryReady ||
		local.PromptTurnRunRegistryRetentionRedactionReady ||
		!local.PromptTurnRunRegistryRetentionPolicyRemoteEndpointClosed ||
		!local.PromptTurnRunRegistryRetentionPolicyNoStorePolicyReady ||
		local.PromptTurnRunRegistryRetentionPolicyBlockedReasonCount != 7 ||
		local.PromptTurnRunRegistryRetentionPolicyCheckCount != 47 ||
		local.PromptTurnRunRegistryRetentionPolicySummaryCount != 1 ||
		local.PromptTurnRunRegistryRetentionPolicyCallsAdapter ||
		local.PromptTurnRunRegistryRetentionPolicyConsumesAdapterResult ||
		local.PromptTurnRunRegistryRetentionPolicyStartsRunner ||
		local.PromptTurnRunRegistryRetentionPolicyPassesControl ||
		local.PromptTurnRunRegistryRetentionPolicyCallsModelRunner ||
		local.PromptTurnRunRegistryRetentionPolicyCallsToolRunner ||
		local.PromptTurnRunRegistryRetentionPolicyStartsModelRunner ||
		local.PromptTurnRunRegistryRetentionPolicyStartsToolRunner ||
		local.PromptTurnRunRegistryRetentionPolicyFlushesPendingResponse ||
		local.PromptTurnRunRegistryRetentionPolicyCompletesPrompt ||
		local.PromptTurnRunRegistryRetentionPolicyDispatchesClientResponse ||
		local.PromptTurnRunRegistryRetentionPolicyClosesRunRegistry ||
		local.PromptTurnRunRegistryRetentionPolicyCleansRunRegistry ||
		local.PromptTurnRunRegistryRetentionPolicyAppliesRetention ||
		local.EmitsPromptTurnRunRegistryRetentionPolicyContent ||
		local.StoresPromptTurnRunRegistryRetentionPolicyPayload {
		t.Fatalf("unexpected prompt turn run registry retention policy meta: %#v", local)
	}
}

func assertPromptLocalPromptTurnRunRegistryRetentionExpiryReviewBlocked(t *testing.T, local PromptLocalMeta) {
	t.Helper()
	if local.PromptTurnRunRegistryRetentionExpiryReviewMode != "non_executing_prompt_turn_run_registry_retention_expiry_review" ||
		local.PromptTurnRunRegistryRetentionExpiryReviewReady ||
		!local.PromptTurnRunRegistryRetentionExpiryReviewSkeleton ||
		local.PromptTurnRunRegistryRetentionExpiryReviewAllowed ||
		local.PromptTurnRunRegistryRetentionExpiryReviewMethodCallable ||
		!local.PromptTurnRunRegistryRetentionExpiryReviewEvaluatesRetentionPolicy ||
		local.PromptTurnRunRegistryRetentionExpiryReviewRetentionPolicyReady ||
		local.PromptTurnRunRegistryRetentionExpiryReviewSwitchEnabled ||
		local.PromptTurnRunRegistryRetentionExpiryReviewKillSwitchDisengaged ||
		local.PromptTurnRunRegistryRetentionExpiryReviewPolicyReady ||
		local.PromptTurnRunRegistryRetentionExpiryEnvelopeReady ||
		local.PromptTurnRunRegistryRetentionExpiryBoundaryReady ||
		local.PromptTurnRunRegistryRetentionExpiryAuditReady ||
		local.PromptTurnRunRegistryRetentionExpiryRedactionReady ||
		!local.PromptTurnRunRegistryRetentionExpiryReviewRemoteEndpointClosed ||
		!local.PromptTurnRunRegistryRetentionExpiryReviewNoStorePolicyReady ||
		local.PromptTurnRunRegistryRetentionExpiryReviewBlockedReasonCount != 7 ||
		local.PromptTurnRunRegistryRetentionExpiryReviewCheckCount != 48 ||
		local.PromptTurnRunRegistryRetentionExpiryReviewSummaryCount != 1 ||
		local.PromptTurnRunRegistryRetentionExpiryReviewCallsAdapter ||
		local.PromptTurnRunRegistryRetentionExpiryReviewConsumesAdapterResult ||
		local.PromptTurnRunRegistryRetentionExpiryReviewStartsRunner ||
		local.PromptTurnRunRegistryRetentionExpiryReviewPassesControl ||
		local.PromptTurnRunRegistryRetentionExpiryReviewCallsModelRunner ||
		local.PromptTurnRunRegistryRetentionExpiryReviewCallsToolRunner ||
		local.PromptTurnRunRegistryRetentionExpiryReviewStartsModelRunner ||
		local.PromptTurnRunRegistryRetentionExpiryReviewStartsToolRunner ||
		local.PromptTurnRunRegistryRetentionExpiryReviewFlushesPendingResponse ||
		local.PromptTurnRunRegistryRetentionExpiryReviewCompletesPrompt ||
		local.PromptTurnRunRegistryRetentionExpiryReviewDispatchesClientResponse ||
		local.PromptTurnRunRegistryRetentionExpiryReviewClosesRunRegistry ||
		local.PromptTurnRunRegistryRetentionExpiryReviewCleansRunRegistry ||
		local.PromptTurnRunRegistryRetentionExpiryReviewAppliesRetention ||
		local.PromptTurnRunRegistryRetentionExpiryReviewDeletesExpiredEntries ||
		local.EmitsPromptTurnRunRegistryRetentionExpiryReviewContent ||
		local.StoresPromptTurnRunRegistryRetentionExpiryReviewPayload {
		t.Fatalf("unexpected prompt turn run registry retention expiry review meta: %#v", local)
	}
}

func assertPromptLocalPromptTurnRunRegistryRetentionPurgeRehearsalBlocked(t *testing.T, local PromptLocalMeta) {
	t.Helper()
	if local.PromptTurnRunRegistryRetentionPurgeRehearsalMode != "non_executing_prompt_turn_run_registry_retention_purge_rehearsal" ||
		local.PromptTurnRunRegistryRetentionPurgeRehearsalReady ||
		!local.PromptTurnRunRegistryRetentionPurgeRehearsalSkeleton ||
		local.PromptTurnRunRegistryRetentionPurgeRehearsalAllowed ||
		local.PromptTurnRunRegistryRetentionPurgeRehearsalMethodCallable ||
		!local.PromptTurnRunRegistryRetentionPurgeRehearsalEvaluatesExpiryReview ||
		local.PromptTurnRunRegistryRetentionPurgeRehearsalExpiryReviewReady ||
		local.PromptTurnRunRegistryRetentionPurgeRehearsalSwitchEnabled ||
		local.PromptTurnRunRegistryRetentionPurgeRehearsalKillSwitchDisengaged ||
		local.PromptTurnRunRegistryRetentionPurgeRehearsalPolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeDryRunPlanReady ||
		local.PromptTurnRunRegistryRetentionPurgeBoundaryReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditReady ||
		local.PromptTurnRunRegistryRetentionPurgeRedactionReady ||
		!local.PromptTurnRunRegistryRetentionPurgeRehearsalRemoteEndpointClosed ||
		!local.PromptTurnRunRegistryRetentionPurgeRehearsalNoStorePolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeRehearsalBlockedReasonCount != 7 ||
		local.PromptTurnRunRegistryRetentionPurgeRehearsalCheckCount != 49 ||
		local.PromptTurnRunRegistryRetentionPurgeRehearsalSummaryCount != 1 ||
		local.PromptTurnRunRegistryRetentionPurgeRehearsalCallsAdapter ||
		local.PromptTurnRunRegistryRetentionPurgeRehearsalConsumesAdapterResult ||
		local.PromptTurnRunRegistryRetentionPurgeRehearsalStartsRunner ||
		local.PromptTurnRunRegistryRetentionPurgeRehearsalPassesControl ||
		local.PromptTurnRunRegistryRetentionPurgeRehearsalCallsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeRehearsalCallsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeRehearsalStartsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeRehearsalStartsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeRehearsalFlushesPendingResponse ||
		local.PromptTurnRunRegistryRetentionPurgeRehearsalCompletesPrompt ||
		local.PromptTurnRunRegistryRetentionPurgeRehearsalDispatchesClientResponse ||
		local.PromptTurnRunRegistryRetentionPurgeRehearsalClosesRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeRehearsalCleansRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeRehearsalAppliesRetention ||
		local.PromptTurnRunRegistryRetentionPurgeRehearsalDeletesExpiredEntries ||
		local.EmitsPromptTurnRunRegistryRetentionPurgeRehearsalContent ||
		local.StoresPromptTurnRunRegistryRetentionPurgeRehearsalPayload {
		t.Fatalf("unexpected prompt turn run registry retention purge rehearsal meta: %#v", local)
	}
}

func assertPromptLocalPromptTurnRunRegistryRetentionPurgeCommitBlocked(t *testing.T, local PromptLocalMeta) {
	t.Helper()
	if local.PromptTurnRunRegistryRetentionPurgeCommitMode != "non_executing_prompt_turn_run_registry_retention_purge_commit" ||
		local.PromptTurnRunRegistryRetentionPurgeCommitReady ||
		!local.PromptTurnRunRegistryRetentionPurgeCommitSkeleton ||
		local.PromptTurnRunRegistryRetentionPurgeCommitAllowed ||
		local.PromptTurnRunRegistryRetentionPurgeCommitMethodCallable ||
		!local.PromptTurnRunRegistryRetentionPurgeCommitEvaluatesPurgeRehearsal ||
		local.PromptTurnRunRegistryRetentionPurgeCommitPurgeRehearsalReady ||
		local.PromptTurnRunRegistryRetentionPurgeCommitSwitchEnabled ||
		local.PromptTurnRunRegistryRetentionPurgeCommitKillSwitchDisengaged ||
		local.PromptTurnRunRegistryRetentionPurgeCommitPolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeCommitEnvelopeReady ||
		local.PromptTurnRunRegistryRetentionPurgeCommitBoundaryReady ||
		local.PromptTurnRunRegistryRetentionPurgeCommitAuditReady ||
		local.PromptTurnRunRegistryRetentionPurgeCommitRedactionReady ||
		!local.PromptTurnRunRegistryRetentionPurgeCommitRemoteEndpointClosed ||
		!local.PromptTurnRunRegistryRetentionPurgeCommitNoStorePolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeCommitBlockedReasonCount != 7 ||
		local.PromptTurnRunRegistryRetentionPurgeCommitCheckCount != 50 ||
		local.PromptTurnRunRegistryRetentionPurgeCommitSummaryCount != 1 ||
		local.PromptTurnRunRegistryRetentionPurgeCommitCallsAdapter ||
		local.PromptTurnRunRegistryRetentionPurgeCommitConsumesAdapterResult ||
		local.PromptTurnRunRegistryRetentionPurgeCommitStartsRunner ||
		local.PromptTurnRunRegistryRetentionPurgeCommitPassesControl ||
		local.PromptTurnRunRegistryRetentionPurgeCommitCallsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeCommitCallsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeCommitStartsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeCommitStartsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeCommitFlushesPendingResponse ||
		local.PromptTurnRunRegistryRetentionPurgeCommitCompletesPrompt ||
		local.PromptTurnRunRegistryRetentionPurgeCommitDispatchesClientResponse ||
		local.PromptTurnRunRegistryRetentionPurgeCommitClosesRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeCommitCleansRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeCommitAppliesRetention ||
		local.PromptTurnRunRegistryRetentionPurgeCommitDeletesExpiredEntries ||
		local.EmitsPromptTurnRunRegistryRetentionPurgeCommitContent ||
		local.StoresPromptTurnRunRegistryRetentionPurgeCommitPayload {
		t.Fatalf("unexpected prompt turn run registry retention purge commit meta: %#v", local)
	}
}

func assertPromptLocalPromptTurnRunRegistryRetentionPurgeAuditTrailBlocked(t *testing.T, local PromptLocalMeta) {
	t.Helper()
	if local.PromptTurnRunRegistryRetentionPurgeAuditTrailMode != "non_executing_prompt_turn_run_registry_retention_purge_audit_trail" ||
		local.PromptTurnRunRegistryRetentionPurgeAuditTrailReady ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditTrailSkeleton ||
		local.PromptTurnRunRegistryRetentionPurgeAuditTrailAllowed ||
		local.PromptTurnRunRegistryRetentionPurgeAuditTrailMethodCallable ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditTrailEvaluatesPurgeCommit ||
		local.PromptTurnRunRegistryRetentionPurgeAuditTrailPurgeCommitReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditTrailSwitchEnabled ||
		local.PromptTurnRunRegistryRetentionPurgeAuditTrailKillSwitchDisengaged ||
		local.PromptTurnRunRegistryRetentionPurgeAuditTrailPolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditTrailEnvelopeReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditTrailBoundaryReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditTrailRecordReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditTrailRedactionReady ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditTrailRemoteEndpointClosed ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditTrailNoStorePolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditTrailBlockedReasonCount != 7 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditTrailCheckCount != 51 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditTrailSummaryCount != 1 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditTrailCallsAdapter ||
		local.PromptTurnRunRegistryRetentionPurgeAuditTrailConsumesAdapterResult ||
		local.PromptTurnRunRegistryRetentionPurgeAuditTrailStartsRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditTrailPassesControl ||
		local.PromptTurnRunRegistryRetentionPurgeAuditTrailCallsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditTrailCallsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditTrailStartsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditTrailStartsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditTrailFlushesPendingResponse ||
		local.PromptTurnRunRegistryRetentionPurgeAuditTrailCompletesPrompt ||
		local.PromptTurnRunRegistryRetentionPurgeAuditTrailDispatchesClientResponse ||
		local.PromptTurnRunRegistryRetentionPurgeAuditTrailClosesRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeAuditTrailCleansRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeAuditTrailAppliesRetention ||
		local.PromptTurnRunRegistryRetentionPurgeAuditTrailDeletesExpiredEntries ||
		local.EmitsPromptTurnRunRegistryRetentionPurgeAuditTrailContent ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditTrailPayload {
		t.Fatalf("unexpected prompt turn run registry retention purge audit trail meta: %#v", local)
	}
}

func assertPromptLocalPromptTurnRunRegistryRetentionPurgeAuditExportBlocked(t *testing.T, local PromptLocalMeta) {
	t.Helper()
	if local.PromptTurnRunRegistryRetentionPurgeAuditExportMode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export" ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportReady ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportSkeleton ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportAllowed ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportMethodCallable ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportEvaluatesPurgeAuditTrail ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportPurgeAuditTrailReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportSwitchEnabled ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportKillSwitchDisengaged ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportPolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportEnvelopeReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportBoundaryReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportRecordReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportRedactionReady ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportRemoteEndpointClosed ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportNoStorePolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportBlockedReasonCount != 7 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportCheckCount != 52 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportSummaryCount != 1 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportCallsAdapter ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportConsumesAdapterResult ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportStartsRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportPassesControl ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportCallsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportCallsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportStartsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportStartsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportFlushesPendingResponse ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportCompletesPrompt ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportDispatchesClientResponse ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportClosesRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportCleansRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportAppliesRetention ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportDeletesExpiredEntries ||
		local.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportContent ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportPayload {
		t.Fatalf("unexpected prompt turn run registry retention purge audit export meta: %#v", local)
	}
}

func assertPromptLocalPromptTurnRunRegistryRetentionPurgeAuditExportReviewBlocked(t *testing.T, local PromptLocalMeta) {
	t.Helper()
	if local.PromptTurnRunRegistryRetentionPurgeAuditExportReviewMode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export_review" ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportReviewReady ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportReviewSkeleton ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportReviewAllowed ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportReviewMethodCallable ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportReviewEvaluatesPurgeAuditExport ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportReviewPurgeAuditExportReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportReviewSwitchEnabled ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportReviewKillSwitchDisengaged ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportReviewPolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportReviewEnvelopeReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportReviewBoundaryReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportReviewRecordReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportReviewRedactionReady ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportReviewRemoteEndpointClosed ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportReviewNoStorePolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportReviewBlockedReasonCount != 7 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportReviewCheckCount != 53 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportReviewSummaryCount != 1 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportReviewCallsAdapter ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportReviewConsumesAdapterResult ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportReviewStartsRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportReviewPassesControl ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportReviewCallsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportReviewCallsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportReviewStartsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportReviewStartsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportReviewFlushesPendingResponse ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportReviewCompletesPrompt ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportReviewDispatchesClientResponse ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportReviewClosesRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportReviewCleansRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportReviewAppliesRetention ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportReviewDeletesExpiredEntries ||
		local.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportReviewContent ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportReviewPayload {
		t.Fatalf("unexpected prompt turn run registry retention purge audit export review meta: %#v", local)
	}
}

func assertPromptLocalPromptTurnRunRegistryRetentionPurgeAuditExportPublishBlocked(t *testing.T, local PromptLocalMeta) {
	t.Helper()
	if local.PromptTurnRunRegistryRetentionPurgeAuditExportPublishMode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export_publish" ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportPublishReady ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportPublishSkeleton ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportPublishAllowed ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportPublishMethodCallable ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportPublishEvaluatesPurgeAuditExportReview ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportPublishPurgeAuditExportReviewReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportPublishSwitchEnabled ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportPublishKillSwitchDisengaged ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportPublishPolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportPublishEnvelopeReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportPublishBoundaryReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportPublishRecordReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportPublishRedactionReady ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportPublishRemoteEndpointClosed ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportPublishNoStorePolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportPublishBlockedReasonCount != 7 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportPublishCheckCount != 54 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportPublishSummaryCount != 1 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportPublishCallsAdapter ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportPublishConsumesAdapterResult ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportPublishStartsRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportPublishPassesControl ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportPublishCallsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportPublishCallsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportPublishStartsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportPublishStartsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportPublishFlushesPendingResponse ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportPublishCompletesPrompt ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportPublishDispatchesClientResponse ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportPublishClosesRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportPublishCleansRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportPublishAppliesRetention ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportPublishDeletesExpiredEntries ||
		local.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportPublishContent ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportPublishPayload {
		t.Fatalf("unexpected prompt turn run registry retention purge audit export publish meta: %#v", local)
	}
}

func assertPromptLocalPromptTurnRunRegistryRetentionPurgeAuditExportArchiveBlocked(t *testing.T, local PromptLocalMeta) {
	t.Helper()
	if local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveMode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export_archive" ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReady ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveSkeleton ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveAllowed ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveMethodCallable ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveEvaluatesPurgeAuditExportPublish ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePurgeAuditExportPublishReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveSwitchEnabled ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveKillSwitchDisengaged ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveEnvelopeReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveBoundaryReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveRecordReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveRedactionReady ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveRemoteEndpointClosed ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveNoStorePolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveBlockedReasonCount != 7 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveCheckCount != 55 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveSummaryCount != 1 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveCallsAdapter ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveConsumesAdapterResult ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveStartsRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePassesControl ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveCallsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveCallsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveStartsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveStartsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveFlushesPendingResponse ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveCompletesPrompt ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveDispatchesClientResponse ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveClosesRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveCleansRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveAppliesRetention ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveDeletesExpiredEntries ||
		local.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchiveContent ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePayload {
		t.Fatalf("unexpected prompt turn run registry retention purge audit export archive meta: %#v", local)
	}
}

func assertPromptLocalPromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewBlocked(t *testing.T, local PromptLocalMeta) {
	t.Helper()
	if local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewMode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export_archive_review" ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewReady ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewSkeleton ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewAllowed ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewMethodCallable ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewEvaluatesPurgeAuditExportArchive ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewPurgeAuditExportArchiveReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewSwitchEnabled ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewKillSwitchDisengaged ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewPolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewEnvelopeReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewBoundaryReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewRecordReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewRedactionReady ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewRemoteEndpointClosed ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewNoStorePolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewBlockedReasonCount != 7 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewCheckCount != 56 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewSummaryCount != 1 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewCallsAdapter ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewConsumesAdapterResult ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewStartsRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewPassesControl ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewCallsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewCallsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewStartsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewStartsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewFlushesPendingResponse ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewCompletesPrompt ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewDispatchesClientResponse ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewClosesRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewCleansRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewAppliesRetention ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewDeletesExpiredEntries ||
		local.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewContent ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewPayload {
		t.Fatalf("unexpected prompt turn run registry retention purge audit export archive review meta: %#v", local)
	}
}

func assertPromptLocalPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishBlocked(t *testing.T, local PromptLocalMeta) {
	t.Helper()
	if local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishMode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export_archive_publish" ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReady ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishSkeleton ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishAllowed ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishMethodCallable ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishEvaluatesPurgeAuditExportArchiveReview ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishPurgeAuditExportArchiveReviewReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishSwitchEnabled ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishKillSwitchDisengaged ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishPolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishEnvelopeReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishBoundaryReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishRecordReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishRedactionReady ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishRemoteEndpointClosed ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishNoStorePolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishBlockedReasonCount != 7 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishCheckCount != 57 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishSummaryCount != 1 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishCallsAdapter ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishConsumesAdapterResult ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishStartsRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishPassesControl ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishCallsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishCallsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishStartsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishStartsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishFlushesPendingResponse ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishCompletesPrompt ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishDispatchesClientResponse ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishClosesRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishCleansRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishAppliesRetention ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishDeletesExpiredEntries ||
		local.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishContent ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishPayload {
		t.Fatalf("unexpected prompt turn run registry retention purge audit export archive publish meta: %#v", local)
	}
}

func assertPromptLocalPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewBlocked(t *testing.T, local PromptLocalMeta) {
	t.Helper()
	if local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewMode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review" ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewReady ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewSkeleton ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewAllowed ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewMethodCallable ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewEvaluatesPurgeAuditExportArchivePublish ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewPurgeAuditExportArchivePublishReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewSwitchEnabled ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewKillSwitchDisengaged ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewPolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewEnvelopeReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewBoundaryReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewRecordReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewRedactionReady ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewRemoteEndpointClosed ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewNoStorePolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewBlockedReasonCount != 7 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewCheckCount != 58 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewSummaryCount != 1 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewCallsAdapter ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewConsumesAdapterResult ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewStartsRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewPassesControl ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewCallsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewCallsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewStartsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewStartsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFlushesPendingResponse ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewCompletesPrompt ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewDispatchesClientResponse ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewClosesRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewCleansRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewAppliesRetention ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewDeletesExpiredEntries ||
		local.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewContent ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewPayload {
		t.Fatalf("unexpected prompt turn run registry retention purge audit export archive publish review meta: %#v", local)
	}
}

func assertPromptLocalPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeBlocked(t *testing.T, local PromptLocalMeta) {
	t.Helper()
	if local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeMode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize" ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeReady ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeSkeleton ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeAllowed ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeMethodCallable ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeEvaluatesPurgeAuditExportArchivePublishReview ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizePurgeAuditExportArchivePublishReviewReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeSwitchEnabled ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeKillSwitchDisengaged ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizePolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeEnvelopeReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeBoundaryReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeRecordReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeRedactionReady ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeRemoteEndpointClosed ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeNoStorePolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeBlockedReasonCount != 7 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeCheckCount != 59 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeSummaryCount != 1 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeCallsAdapter ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeConsumesAdapterResult ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeStartsRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizePassesControl ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeCallsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeCallsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeStartsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeStartsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeFlushesPendingResponse ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeCompletesPrompt ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeDispatchesClientResponse ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeClosesRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeCleansRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeAppliesRetention ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeDeletesExpiredEntries ||
		local.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeContent ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizePayload {
		t.Fatalf("unexpected prompt turn run registry retention purge audit export archive publish review finalize meta: %#v", local)
	}
}

func assertPromptLocalPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalBlocked(t *testing.T, local PromptLocalMeta) {
	t.Helper()
	if local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalMode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval" ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReady ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalSkeleton ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalAllowed ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalMethodCallable ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalEvaluatesPurgeAuditExportArchivePublishReviewFinalize ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalPurgeAuditExportArchivePublishReviewFinalizeReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalSwitchEnabled ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalKillSwitchDisengaged ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalPolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalEnvelopeReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalBoundaryReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalRecordReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalRedactionReady ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalRemoteEndpointClosed ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalNoStorePolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalBlockedReasonCount != 7 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalCheckCount != 60 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalSummaryCount != 1 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalCallsAdapter ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalConsumesAdapterResult ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalStartsRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalPassesControl ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalCallsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalCallsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalStartsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalStartsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalFlushesPendingResponse ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalCompletesPrompt ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalDispatchesClientResponse ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalClosesRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalCleansRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalAppliesRetention ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalDeletesExpiredEntries ||
		local.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalContent ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalPayload {
		t.Fatalf("unexpected prompt turn run registry retention purge audit export archive publish review finalize approval meta: %#v", local)
	}
}

func assertPromptLocalPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewBlocked(t *testing.T, local PromptLocalMeta) {
	t.Helper()
	if local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewMode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review" ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewReady ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewSkeleton ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewAllowed ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewMethodCallable ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewEvaluatesPurgeAuditExportArchivePublishReviewFinalizeApproval ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewPurgeAuditExportArchivePublishReviewFinalizeApprovalReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewSwitchEnabled ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewKillSwitchDisengaged ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewPolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewEnvelopeReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewBoundaryReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewRecordReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewRedactionReady ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewRemoteEndpointClosed ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewNoStorePolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewBlockedReasonCount != 7 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewCheckCount != 61 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewSummaryCount != 1 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewCallsAdapter ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewConsumesAdapterResult ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewStartsRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewPassesControl ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewCallsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewCallsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewStartsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewStartsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFlushesPendingResponse ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewCompletesPrompt ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewDispatchesClientResponse ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewClosesRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewCleansRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewAppliesRetention ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewDeletesExpiredEntries ||
		local.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewContent ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewPayload {
		t.Fatalf("unexpected prompt turn run registry retention purge audit export archive publish review finalize approval review meta: %#v", local)
	}
}

func assertPromptLocalPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalBlocked(t *testing.T, local PromptLocalMeta) {
	t.Helper()
	if local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalMode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final" ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalReady ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalSkeleton ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalAllowed ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalMethodCallable ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalEvaluatesPurgeAuditExportArchivePublishReviewFinalizeApprovalReview ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalSwitchEnabled ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalKillSwitchDisengaged ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalPolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalEnvelopeReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalBoundaryReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalRecordReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalRedactionReady ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalRemoteEndpointClosed ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalNoStorePolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalBlockedReasonCount != 7 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalCheckCount != 62 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalSummaryCount != 1 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalCallsAdapter ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalConsumesAdapterResult ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalStartsRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalPassesControl ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalCallsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalCallsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalStartsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalStartsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFlushesPendingResponse ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalCompletesPrompt ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalDispatchesClientResponse ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalClosesRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalCleansRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalAppliesRetention ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalDeletesExpiredEntries ||
		local.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalContent ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalPayload {
		t.Fatalf("unexpected prompt turn run registry retention purge audit export archive publish review finalize approval review final meta: %#v", local)
	}
}

func assertPromptLocalPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpBlocked(t *testing.T, local PromptLocalMeta) {
	t.Helper()
	if local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpMode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up" ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpReady ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpSkeleton ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpAllowed ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpMethodCallable ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpEvaluatesPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinal ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpSwitchEnabled ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpKillSwitchDisengaged ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpPolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpEnvelopeReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpBoundaryReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpRecordReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpRedactionReady ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpRemoteEndpointClosed ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpNoStorePolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpBlockedReasonCount != 7 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpCheckCount != 63 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpSummaryCount != 1 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpCallsAdapter ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpConsumesAdapterResult ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpStartsRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpPassesControl ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpCallsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpCallsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpStartsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpStartsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpFlushesPendingResponse ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpCompletesPrompt ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpDispatchesClientResponse ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpClosesRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpCleansRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpAppliesRetention ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpDeletesExpiredEntries ||
		local.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContent ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpPayload {
		t.Fatalf("unexpected prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up meta: %#v", local)
	}
}

func assertPromptLocalPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationBlocked(t *testing.T, local PromptLocalMeta) {
	t.Helper()
	if local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationMode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation" ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationReady ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationSkeleton ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationAllowed ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationMethodCallable ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationEvaluatesPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUp ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationSwitchEnabled ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationKillSwitchDisengaged ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationPolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationEnvelopeReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationBoundaryReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationRecordReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationRedactionReady ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationRemoteEndpointClosed ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationNoStorePolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationBlockedReasonCount != 7 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationCheckCount != 64 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationSummaryCount != 1 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationCallsAdapter ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationConsumesAdapterResult ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationStartsRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationPassesControl ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationCallsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationCallsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationStartsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationStartsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFlushesPendingResponse ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationCompletesPrompt ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationDispatchesClientResponse ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationClosesRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationCleansRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationAppliesRetention ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationDeletesExpiredEntries ||
		local.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationContent ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationPayload {
		t.Fatalf("unexpected prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation meta: %#v", local)
	}
}

func assertPromptLocalPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpBlocked(t *testing.T, local PromptLocalMeta) {
	t.Helper()
	if local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpMode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up" ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpReady ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpSkeleton ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpAllowed ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpMethodCallable ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpEvaluatesPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuation ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpSwitchEnabled ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpKillSwitchDisengaged ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpPolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpEnvelopeReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpBoundaryReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpRecordReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpRedactionReady ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpRemoteEndpointClosed ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpNoStorePolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpBlockedReasonCount != 7 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpCheckCount != 65 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpSummaryCount != 1 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpCallsAdapter ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpConsumesAdapterResult ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpStartsRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpPassesControl ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpCallsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpCallsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpStartsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpStartsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFlushesPendingResponse ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpCompletesPrompt ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpDispatchesClientResponse ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpClosesRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpCleansRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpAppliesRetention ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpDeletesExpiredEntries ||
		local.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpContent ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpPayload {
		t.Fatalf("unexpected prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up meta: %#v", local)
	}
}

func assertPromptLocalPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalBlocked(t *testing.T, local PromptLocalMeta) {
	t.Helper()
	if local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalMode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final" ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReady ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalSkeleton ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalAllowed ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalMethodCallable ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalEvaluatesPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUp ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalSwitchEnabled ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalKillSwitchDisengaged ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalPolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalEnvelopeReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalBoundaryReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalRecordReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalRedactionReady ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalRemoteEndpointClosed ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalNoStorePolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalBlockedReasonCount != 7 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalCheckCount != 66 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalSummaryCount != 1 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalCallsAdapter ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalConsumesAdapterResult ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalStartsRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalPassesControl ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalCallsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalCallsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalStartsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalStartsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalFlushesPendingResponse ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalCompletesPrompt ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalDispatchesClientResponse ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalClosesRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalCleansRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalAppliesRetention ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalDeletesExpiredEntries ||
		local.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalContent ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalPayload {
		t.Fatalf("unexpected prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final meta: %#v", local)
	}
}

func assertPromptLocalPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewBlocked(t *testing.T, local PromptLocalMeta) {
	t.Helper()
	if local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewMode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review" ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewReady ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewSkeleton ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewAllowed ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewMethodCallable ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewEvaluatesPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinal ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewSwitchEnabled ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewKillSwitchDisengaged ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewPolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewEnvelopeReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewBoundaryReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewRecordReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewRedactionReady ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewRemoteEndpointClosed ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewNoStorePolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewBlockedReasonCount != 7 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewCheckCount != 67 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewSummaryCount != 1 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewCallsAdapter ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewConsumesAdapterResult ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewStartsRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewPassesControl ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewCallsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewCallsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewStartsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewStartsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFlushesPendingResponse ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewCompletesPrompt ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewDispatchesClientResponse ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewClosesRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewCleansRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewAppliesRetention ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewDeletesExpiredEntries ||
		local.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewContent ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewPayload {
		t.Fatalf("unexpected prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review meta: %#v", local)
	}
}

func assertPromptLocalPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpBlocked(t *testing.T, local PromptLocalMeta) {
	t.Helper()
	if local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpMode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up" ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpReady ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpSkeleton ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpAllowed ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpMethodCallable ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpEvaluatesPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReview ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpSwitchEnabled ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpKillSwitchDisengaged ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpPolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpEnvelopeReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpBoundaryReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpRecordReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpRedactionReady ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpRemoteEndpointClosed ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpNoStorePolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpBlockedReasonCount != 7 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpCheckCount != 68 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpSummaryCount != 1 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpCallsAdapter ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpConsumesAdapterResult ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpStartsRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpPassesControl ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpCallsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpCallsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpStartsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpStartsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFlushesPendingResponse ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpCompletesPrompt ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpDispatchesClientResponse ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpClosesRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpCleansRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpAppliesRetention ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpDeletesExpiredEntries ||
		local.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpContent ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpPayload {
		t.Fatalf("unexpected prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up meta: %#v", local)
	}
}

func assertPromptLocalPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalBlocked(t *testing.T, local PromptLocalMeta) {
	t.Helper()
	if local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalMode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final" ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalReady ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalSkeleton ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalAllowed ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalMethodCallable ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalEvaluatesPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUp ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalSwitchEnabled ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalKillSwitchDisengaged ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalPolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalEnvelopeReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalBoundaryReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalRecordReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalRedactionReady ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalRemoteEndpointClosed ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalNoStorePolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalBlockedReasonCount != 7 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalCheckCount != 69 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalSummaryCount != 1 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalCallsAdapter ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalConsumesAdapterResult ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalStartsRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalPassesControl ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalCallsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalCallsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalStartsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalStartsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFlushesPendingResponse ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalCompletesPrompt ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalDispatchesClientResponse ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalClosesRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalCleansRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalAppliesRetention ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalDeletesExpiredEntries ||
		local.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalContent ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalPayload {
		t.Fatalf("unexpected prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final meta: %#v", local)
	}
}
func assertPromptLocalPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpBlocked(t *testing.T, local PromptLocalMeta) {
	t.Helper()
	if local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpMode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up" ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpReady ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpSkeleton ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpAllowed ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpMethodCallable ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpEvaluatesPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinal ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpSwitchEnabled ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpKillSwitchDisengaged ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpPolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpEnvelopeReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpBoundaryReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpRecordReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpRedactionReady ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpRemoteEndpointClosed ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpNoStorePolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpBlockedReasonCount != 7 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpCheckCount != 70 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpSummaryCount != 1 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpCallsAdapter ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpConsumesAdapterResult ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpStartsRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpPassesControl ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpCallsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpCallsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpStartsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpStartsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFlushesPendingResponse ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpCompletesPrompt ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpDispatchesClientResponse ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpClosesRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpCleansRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpAppliesRetention ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpDeletesExpiredEntries ||
		local.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpContent ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpPayload {
		t.Fatalf("unexpected prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up meta: %#v", local)
	}
}
func assertPromptLocalPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalBlocked(t *testing.T, local PromptLocalMeta) {
	t.Helper()
	if local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalMode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final" ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalReady ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalSkeleton ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalAllowed ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalMethodCallable ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalEvaluatesPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUp ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalSwitchEnabled ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalKillSwitchDisengaged ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalPolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalEnvelopeReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalBoundaryReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalRecordReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalRedactionReady ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalRemoteEndpointClosed ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalNoStorePolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalBlockedReasonCount != 7 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalCheckCount != 71 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalSummaryCount != 1 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalCallsAdapter ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalConsumesAdapterResult ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalStartsRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalPassesControl ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalCallsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalCallsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalStartsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalStartsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFlushesPendingResponse ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalCompletesPrompt ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalDispatchesClientResponse ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalClosesRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalCleansRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalAppliesRetention ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalDeletesExpiredEntries ||
		local.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalContent ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalPayload {
		t.Fatalf("unexpected prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final meta: %#v", local)
	}
}

func assertPromptLocalPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpBlocked(t *testing.T, local PromptLocalMeta) {
	t.Helper()
	if local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpMode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up" ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpReady ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpSkeleton ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpAllowed ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpMethodCallable ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpEvaluatesPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinal ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpSwitchEnabled ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpKillSwitchDisengaged ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpPolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpEnvelopeReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpBoundaryReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpRecordReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpRedactionReady ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpRemoteEndpointClosed ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpNoStorePolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpBlockedReasonCount != 7 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpCheckCount != 72 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpSummaryCount != 1 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpCallsAdapter ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpConsumesAdapterResult ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpStartsRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpPassesControl ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpCallsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpCallsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpStartsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpStartsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFlushesPendingResponse ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpCompletesPrompt ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpDispatchesClientResponse ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpClosesRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpCleansRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpAppliesRetention ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpDeletesExpiredEntries ||
		local.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpContent ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpPayload {
		t.Fatalf("unexpected prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final meta: %#v", local)
	}
}

func assertPromptLocalPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalBlocked(t *testing.T, local PromptLocalMeta) {
	t.Helper()
	if local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalMode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final" ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalReady ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalSkeleton ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalAllowed ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalMethodCallable ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalEvaluatesPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinal ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalSwitchEnabled ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalKillSwitchDisengaged ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalPolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalEnvelopeReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalBoundaryReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalRecordReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalRedactionReady ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalRemoteEndpointClosed ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalNoStorePolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalBlockedReasonCount != 7 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalCheckCount != 73 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalSummaryCount != 1 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalCallsAdapter ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalConsumesAdapterResult ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalStartsRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalPassesControl ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalCallsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalCallsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalStartsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalStartsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFlushesPendingResponse ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalCompletesPrompt ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalDispatchesClientResponse ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalClosesRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalCleansRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalAppliesRetention ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalDeletesExpiredEntries ||
		local.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalContent ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalPayload {
		t.Fatalf("unexpected prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final follow-up meta: %#v", local)
	}
}

func assertPromptLocalPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpBlocked(t *testing.T, local PromptLocalMeta) {
	t.Helper()
	if local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpMode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_follow_up" ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpReady ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpSkeleton ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpAllowed ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpMethodCallable ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpEvaluatesPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinal ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpSwitchEnabled ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpKillSwitchDisengaged ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpPolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpEnvelopeReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpBoundaryReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpRecordReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpRedactionReady ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpRemoteEndpointClosed ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpNoStorePolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpBlockedReasonCount != 7 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpCheckCount != 74 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpSummaryCount != 1 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpCallsAdapter ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpConsumesAdapterResult ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpStartsRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpPassesControl ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpCallsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpCallsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpStartsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpStartsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFlushesPendingResponse ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpCompletesPrompt ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpDispatchesClientResponse ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpClosesRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpCleansRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpAppliesRetention ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpDeletesExpiredEntries ||
		local.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpContent ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpPayload {
		t.Fatalf("unexpected prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final follow-up final meta: %#v", local)
	}
}
func assertPromptLocalPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalBlocked(t *testing.T, local PromptLocalMeta) {
	t.Helper()
	if local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalMode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_follow_up_final" ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalReady ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalSkeleton ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalAllowed ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalMethodCallable ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalEvaluatesPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUp ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalSwitchEnabled ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalKillSwitchDisengaged ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalPolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalEnvelopeReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalBoundaryReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalRecordReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalRedactionReady ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalRemoteEndpointClosed ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalNoStorePolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalBlockedReasonCount != 7 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalCheckCount != 75 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalSummaryCount != 1 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalCallsAdapter ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalConsumesAdapterResult ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalStartsRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalPassesControl ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalCallsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalCallsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalStartsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalStartsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFlushesPendingResponse ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalCompletesPrompt ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalDispatchesClientResponse ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalClosesRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalCleansRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalAppliesRetention ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalDeletesExpiredEntries ||
		local.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalContent ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalPayload {
		t.Fatalf("unexpected prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final follow-up final meta: %#v", local)
	}
}

func assertPromptLocalPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpBlocked(t *testing.T, local PromptLocalMeta) {
	t.Helper()
	if local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpMode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_follow_up_final_follow_up" ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpReady ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpSkeleton ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpAllowed ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpMethodCallable ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpEvaluatesPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinal ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpSwitchEnabled ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpKillSwitchDisengaged ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpPolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpEnvelopeReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpBoundaryReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpRecordReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpRedactionReady ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpRemoteEndpointClosed ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpNoStorePolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpBlockedReasonCount != 7 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpCheckCount != 76 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpSummaryCount != 1 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpCallsAdapter ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpConsumesAdapterResult ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpStartsRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpPassesControl ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpCallsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpCallsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpStartsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpStartsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFlushesPendingResponse ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpCompletesPrompt ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpDispatchesClientResponse ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpClosesRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpCleansRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpAppliesRetention ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpDeletesExpiredEntries ||
		local.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpContent ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpPayload {
		t.Fatalf("unexpected prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final follow-up final meta: %#v", local)
	}
}
func assertPromptLocalPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalBlocked(t *testing.T, local PromptLocalMeta) {
	t.Helper()
	if local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalMode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_follow_up_final_follow_up_final" ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalReady ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalSkeleton ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalAllowed ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalMethodCallable ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalEvaluatesPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinal ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalSwitchEnabled ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalKillSwitchDisengaged ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalPolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalEnvelopeReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalBoundaryReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalRecordReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalRedactionReady ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalRemoteEndpointClosed ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalNoStorePolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalBlockedReasonCount != 7 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalCheckCount != 77 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalSummaryCount != 1 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalCallsAdapter ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalConsumesAdapterResult ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalStartsRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalPassesControl ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalCallsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalCallsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalStartsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalStartsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFlushesPendingResponse ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalCompletesPrompt ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalDispatchesClientResponse ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalClosesRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalCleansRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalAppliesRetention ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalDeletesExpiredEntries ||
		local.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalContent ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalPayload {
		t.Fatalf("unexpected prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final follow-up final meta: %#v", local)
	}
}
func assertPromptLocalPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpBlocked(t *testing.T, local PromptLocalMeta) {
	t.Helper()
	if local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpMode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_follow_up_final_follow_up_final_follow_up" ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpReady ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpSkeleton ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpAllowed ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpMethodCallable ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpEvaluatesPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUp ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpSwitchEnabled ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpKillSwitchDisengaged ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpPolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpEnvelopeReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpBoundaryReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpRecordReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpRedactionReady ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpRemoteEndpointClosed ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpNoStorePolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpBlockedReasonCount != 7 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpCheckCount != 78 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpSummaryCount != 1 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpCallsAdapter ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpConsumesAdapterResult ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpStartsRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpPassesControl ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpCallsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpCallsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpStartsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpStartsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFlushesPendingResponse ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpCompletesPrompt ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpDispatchesClientResponse ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpClosesRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpCleansRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpAppliesRetention ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpDeletesExpiredEntries ||
		local.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpContent ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpPayload {
		t.Fatalf("unexpected prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final follow-up final meta: %#v", local)
	}
}

func assertSessionUpdateNoOpEventUpdateBridgeBlocked(t *testing.T, local SessionUpdateLocalMeta) {
	t.Helper()
	if local.PromptRunnerNoOpEventUpdateBridgeMode != "non_executing_prompt_runner_noop_event_update_bridge" ||
		local.PromptRunnerNoOpEventUpdateBridgeReady ||
		!local.PromptRunnerNoOpEventUpdateBridgeSkeleton ||
		local.PromptRunnerNoOpEventUpdateBridgeAllowed ||
		local.PromptRunnerNoOpEventUpdateBridgeMethodCallable ||
		!local.PromptRunnerNoOpEventUpdateBridgeEvaluatesNoOpHarness ||
		local.PromptRunnerNoOpEventUpdateBridgeNoOpHarnessReady ||
		local.PromptRunnerNoOpEventUpdateBridgeSwitchEnabled ||
		local.PromptRunnerNoOpEventUpdateBridgeEventSequenceReady ||
		local.PromptRunnerNoOpEventUpdateBridgeUpdateEnvelopeReady ||
		local.PromptRunnerNoOpEventUpdateBridgeCompletionEnvelopeReady ||
		local.PromptRunnerNoOpEventUpdateBridgeCancelEnvelopeReady ||
		local.PromptRunnerNoOpEventUpdateBridgeUpdateRedactionReady ||
		local.PromptRunnerNoOpEventUpdateBridgeCompletionStopReasonReady ||
		local.PromptRunnerNoOpEventUpdateBridgeCancelStopReasonReady ||
		!local.PromptRunnerNoOpEventUpdateBridgeNoStorePolicyReady ||
		local.PromptRunnerNoOpEventUpdateBridgeBlockedReasonCount != 9 ||
		local.PromptRunnerNoOpEventUpdateBridgeCheckCount != 26 ||
		local.PromptRunnerNoOpEventUpdateBridgeSummaryCount != 1 ||
		local.PromptRunnerNoOpEventUpdateBridgeConsumesRunnerEvents ||
		local.PromptRunnerNoOpEventUpdateBridgeConsumesRunnerCompletion ||
		local.PromptRunnerNoOpEventUpdateBridgeConsumesRunnerResult ||
		local.PromptRunnerNoOpEventUpdateBridgeDispatchesClientUpdate ||
		local.PromptRunnerNoOpEventUpdateBridgeStartsRunner ||
		local.PromptRunnerNoOpEventUpdateBridgePassesControl ||
		local.PromptRunnerNoOpEventUpdateBridgeCallsModelRunner ||
		local.PromptRunnerNoOpEventUpdateBridgeCallsToolRunner ||
		local.PromptRunnerNoOpEventUpdateBridgeStartsModelRunner ||
		local.PromptRunnerNoOpEventUpdateBridgeStartsToolRunner ||
		local.EmitsPromptRunnerNoOpEventUpdateBridgeContent ||
		local.StoresPromptRunnerNoOpEventUpdateBridgePayload {
		t.Fatalf("unexpected session update no-op event/update bridge meta: %#v", local)
	}
}

func assertSessionUpdateNoOpResponseFlushBridgeBlocked(t *testing.T, local SessionUpdateLocalMeta) {
	t.Helper()
	if local.PromptRunnerNoOpResponseFlushBridgeMode != "non_executing_prompt_runner_noop_response_flush_bridge" ||
		local.PromptRunnerNoOpResponseFlushBridgeReady ||
		!local.PromptRunnerNoOpResponseFlushBridgeSkeleton ||
		local.PromptRunnerNoOpResponseFlushBridgeAllowed ||
		local.PromptRunnerNoOpResponseFlushBridgeMethodCallable ||
		!local.PromptRunnerNoOpResponseFlushBridgeEvaluatesEventBridge ||
		local.PromptRunnerNoOpResponseFlushBridgeEventBridgeReady ||
		local.PromptRunnerNoOpResponseFlushBridgeSwitchEnabled ||
		local.PromptRunnerNoOpResponseFlushBridgePendingFlushReady ||
		local.PromptRunnerNoOpResponseFlushBridgeCompletionFlushReady ||
		local.PromptRunnerNoOpResponseFlushBridgeCancelledFlushReady ||
		local.PromptRunnerNoOpResponseFlushBridgeRedactionReady ||
		local.PromptRunnerNoOpResponseFlushBridgeStopReasonReady ||
		local.PromptRunnerNoOpResponseFlushBridgeMetaEnvelopeReady ||
		!local.PromptRunnerNoOpResponseFlushBridgeNoStorePolicyReady ||
		local.PromptRunnerNoOpResponseFlushBridgeBlockedReasonCount != 8 ||
		local.PromptRunnerNoOpResponseFlushBridgeCheckCount != 30 ||
		local.PromptRunnerNoOpResponseFlushBridgeSummaryCount != 1 ||
		local.PromptRunnerNoOpResponseFlushBridgeFlushesPendingResponse ||
		local.PromptRunnerNoOpResponseFlushBridgeCompletesPrompt ||
		local.PromptRunnerNoOpResponseFlushBridgeDispatchesClientResponse ||
		local.PromptRunnerNoOpResponseFlushBridgeStartsRunner ||
		local.PromptRunnerNoOpResponseFlushBridgePassesControl ||
		local.PromptRunnerNoOpResponseFlushBridgeCallsModelRunner ||
		local.PromptRunnerNoOpResponseFlushBridgeCallsToolRunner ||
		local.PromptRunnerNoOpResponseFlushBridgeStartsModelRunner ||
		local.PromptRunnerNoOpResponseFlushBridgeStartsToolRunner ||
		local.EmitsPromptRunnerNoOpResponseFlushBridgeContent ||
		local.StoresPromptRunnerNoOpResponseFlushBridgePayload {
		t.Fatalf("unexpected session update no-op response flush bridge meta: %#v", local)
	}
}

func assertSessionUpdateRealRunReadinessReviewBlocked(t *testing.T, local SessionUpdateLocalMeta) {
	t.Helper()
	if local.PromptRunnerRealRunReadinessReviewMode != "non_executing_prompt_runner_real_run_readiness_review" ||
		local.PromptRunnerRealRunReadinessReviewReady ||
		!local.PromptRunnerRealRunReadinessReviewSkeleton ||
		local.PromptRunnerRealRunReadinessReviewAllowed ||
		local.PromptRunnerRealRunReadinessReviewMethodCallable ||
		!local.PromptRunnerRealRunReadinessReviewEvaluatesResponseFlushBridge ||
		local.PromptRunnerRealRunReadinessReviewResponseFlushBridgeReady ||
		local.PromptRunnerRealRunReadinessReviewSwitchEnabled ||
		local.PromptRunnerRealRunReadinessReviewKillSwitchDisengaged ||
		local.PromptRunnerRealRunReadinessReviewActivationSwitchEnabled ||
		local.PromptRunnerRealRunReadinessReviewImplementationSwitchEnabled ||
		local.PromptRunnerRealRunReadinessReviewRollbackSwitchEnabled ||
		local.PromptRunnerRealRunReadinessReviewRollbackPlanReady ||
		local.PromptRunnerRealRunReadinessReviewLocalOnlyBoundaryReady ||
		local.PromptRunnerRealRunReadinessReviewOperatorConfirmation ||
		local.PromptRunnerRealRunReadinessReviewTestGateReady ||
		local.PromptRunnerRealRunReadinessReviewRegressionGateReady ||
		!local.PromptRunnerRealRunReadinessReviewRemoteEndpointClosed ||
		!local.PromptRunnerRealRunReadinessReviewNoStorePolicyReady ||
		local.PromptRunnerRealRunReadinessReviewBlockedReasonCount != 11 ||
		local.PromptRunnerRealRunReadinessReviewCheckCount != 34 ||
		local.PromptRunnerRealRunReadinessReviewSummaryCount != 1 ||
		local.PromptRunnerRealRunReadinessReviewStartsRunner ||
		local.PromptRunnerRealRunReadinessReviewPassesControl ||
		local.PromptRunnerRealRunReadinessReviewCallsModelRunner ||
		local.PromptRunnerRealRunReadinessReviewCallsToolRunner ||
		local.PromptRunnerRealRunReadinessReviewStartsModelRunner ||
		local.PromptRunnerRealRunReadinessReviewStartsToolRunner ||
		local.PromptRunnerRealRunReadinessReviewFlushesPendingResponse ||
		local.PromptRunnerRealRunReadinessReviewCompletesPrompt ||
		local.PromptRunnerRealRunReadinessReviewDispatchesClientResponse ||
		local.EmitsPromptRunnerRealRunReadinessReviewContent ||
		local.StoresPromptRunnerRealRunReadinessReviewPayload {
		t.Fatalf("unexpected session update real-run readiness review meta: %#v", local)
	}
}

func assertSessionUpdateRealRunActivationRehearsalGateBlocked(t *testing.T, local SessionUpdateLocalMeta) {
	t.Helper()
	failures := make([]string, 0)
	if local.PromptRunnerRealRunActivationRehearsalGateMode != "non_executing_prompt_runner_real_run_activation_rehearsal_gate" {
		failures = append(failures, "mode")
	}
	if local.PromptRunnerRealRunActivationRehearsalGateReady {
		failures = append(failures, "ready")
	}
	if !local.PromptRunnerRealRunActivationRehearsalGateSkeleton {
		failures = append(failures, "skeleton")
	}
	if local.PromptRunnerRealRunActivationRehearsalGateAllowed {
		failures = append(failures, "allowed")
	}
	if local.PromptRunnerRealRunActivationRehearsalGateMethodCallable {
		failures = append(failures, "method_callable")
	}
	if !local.PromptRunnerRealRunActivationRehearsalGateEvaluatesReadinessReview {
		failures = append(failures, "evaluates_readiness_review")
	}
	if local.PromptRunnerRealRunActivationRehearsalGateReadinessReviewReady {
		failures = append(failures, "readiness_review_ready")
	}
	if local.PromptRunnerRealRunActivationRehearsalGateSwitchEnabled {
		failures = append(failures, "switch_enabled")
	}
	if local.PromptRunnerRealRunActivationRehearsalGateKillSwitchDisengaged {
		failures = append(failures, "kill_switch_disengaged")
	}
	if local.PromptRunnerRealRunActivationRehearsalGateRollbackPlanReady {
		failures = append(failures, "rollback_plan_ready")
	}
	if local.PromptRunnerRealRunActivationRehearsalGateOperatorConfirmation {
		failures = append(failures, "operator_confirmation")
	}
	if local.PromptRunnerRealRunActivationRehearsalGateTestGateReady {
		failures = append(failures, "test_gate_ready")
	}
	if local.PromptRunnerRealRunActivationRehearsalGateRegressionGateReady {
		failures = append(failures, "regression_gate_ready")
	}
	if !local.PromptRunnerRealRunActivationRehearsalGateRemoteEndpointClosed {
		failures = append(failures, "remote_endpoint_closed")
	}
	if !local.PromptRunnerRealRunActivationRehearsalGateNoStorePolicyReady {
		failures = append(failures, "no_store_policy_ready")
	}
	if local.PromptRunnerRealRunActivationRehearsalGateBlockedReasonCount != 7 {
		failures = append(failures, "blocked_reason_count")
	}
	if local.PromptRunnerRealRunActivationRehearsalGateCheckCount != 31 {
		failures = append(failures, "check_count")
	}
	if local.PromptRunnerRealRunActivationRehearsalGateSummaryCount != 1 {
		failures = append(failures, "summary_count")
	}
	if local.PromptRunnerRealRunActivationRehearsalGateStartsRunner {
		failures = append(failures, "starts_runner")
	}
	if local.PromptRunnerRealRunActivationRehearsalGatePassesControl {
		failures = append(failures, "passes_control")
	}
	if local.PromptRunnerRealRunActivationRehearsalGateCallsModelRunner {
		failures = append(failures, "calls_model_runner")
	}
	if local.PromptRunnerRealRunActivationRehearsalGateCallsToolRunner {
		failures = append(failures, "calls_tool_runner")
	}
	if local.PromptRunnerRealRunActivationRehearsalGateStartsModelRunner {
		failures = append(failures, "starts_model_runner")
	}
	if local.PromptRunnerRealRunActivationRehearsalGateStartsToolRunner {
		failures = append(failures, "starts_tool_runner")
	}
	if local.PromptRunnerRealRunActivationRehearsalGateFlushesPendingResponse {
		failures = append(failures, "flushes_pending_response")
	}
	if local.PromptRunnerRealRunActivationRehearsalGateCompletesPrompt {
		failures = append(failures, "completes_prompt")
	}
	if local.PromptRunnerRealRunActivationRehearsalGateDispatchesClientResponse {
		failures = append(failures, "dispatches_client_response")
	}
	if local.EmitsPromptRunnerRealRunActivationRehearsalGateContent {
		failures = append(failures, "emits_content")
	}
	if local.StoresPromptRunnerRealRunActivationRehearsalGatePayload {
		failures = append(failures, "stores_payload")
	}
	if len(failures) > 0 {
		t.Fatalf("unexpected session update real-run activation rehearsal gate meta fields %s: %#v", strings.Join(failures, ", "), local)
	}
}

func assertSessionUpdateOperatorEnablementChecklistBlocked(t *testing.T, local SessionUpdateLocalMeta) {
	t.Helper()
	if local.PromptRunnerOperatorEnablementChecklistMode != "non_executing_prompt_runner_operator_enablement_checklist" ||
		local.PromptRunnerOperatorEnablementChecklistReady ||
		!local.PromptRunnerOperatorEnablementChecklistSkeleton ||
		local.PromptRunnerOperatorEnablementChecklistAllowed ||
		local.PromptRunnerOperatorEnablementChecklistMethodCallable ||
		!local.PromptRunnerOperatorEnablementChecklistEvaluatesActivationRehearsalGate ||
		local.PromptRunnerOperatorEnablementChecklistActivationRehearsalGateReady ||
		local.PromptRunnerOperatorEnablementChecklistSwitchEnabled ||
		local.PromptRunnerOperatorEnablementChecklistKillSwitchDisengaged ||
		local.PromptRunnerOperatorEnablementChecklistOperatorConfirmation ||
		local.PromptRunnerOperatorEnablementChecklistRunbookReady ||
		local.PromptRunnerOperatorEnablementChecklistRollbackConfirmationReady ||
		local.PromptRunnerOperatorEnablementChecklistTestGateReady ||
		local.PromptRunnerOperatorEnablementChecklistRegressionGateReady ||
		local.PromptRunnerOperatorEnablementChecklistReleaseReadinessReady ||
		!local.PromptRunnerOperatorEnablementChecklistRemoteEndpointClosed ||
		!local.PromptRunnerOperatorEnablementChecklistNoStorePolicyReady ||
		local.PromptRunnerOperatorEnablementChecklistBlockedReasonCount != 9 ||
		local.PromptRunnerOperatorEnablementChecklistCheckCount != 34 ||
		local.PromptRunnerOperatorEnablementChecklistSummaryCount != 1 ||
		local.PromptRunnerOperatorEnablementChecklistStartsRunner ||
		local.PromptRunnerOperatorEnablementChecklistPassesControl ||
		local.PromptRunnerOperatorEnablementChecklistCallsModelRunner ||
		local.PromptRunnerOperatorEnablementChecklistCallsToolRunner ||
		local.PromptRunnerOperatorEnablementChecklistStartsModelRunner ||
		local.PromptRunnerOperatorEnablementChecklistStartsToolRunner ||
		local.PromptRunnerOperatorEnablementChecklistFlushesPendingResponse ||
		local.PromptRunnerOperatorEnablementChecklistCompletesPrompt ||
		local.PromptRunnerOperatorEnablementChecklistDispatchesClientResponse ||
		local.EmitsPromptRunnerOperatorEnablementChecklistContent ||
		local.StoresPromptRunnerOperatorEnablementChecklistPayload ||
		local.StoresPromptRunnerControlledActivationEntryPayload {
		t.Fatalf("unexpected session update operator enablement checklist meta: %#v", local)
	}
}

func assertSessionUpdateControlledActivationEntryBlocked(t *testing.T, local SessionUpdateLocalMeta) {
	t.Helper()
	if local.PromptRunnerControlledActivationEntryMode != "non_executing_prompt_runner_controlled_activation_entry" ||
		local.PromptRunnerControlledActivationEntryReady ||
		!local.PromptRunnerControlledActivationEntrySkeleton ||
		local.PromptRunnerControlledActivationEntryAllowed ||
		local.PromptRunnerControlledActivationEntryMethodCallable ||
		!local.PromptRunnerControlledActivationEntryEvaluatesOperatorChecklist ||
		local.PromptRunnerControlledActivationEntryOperatorChecklistReady ||
		local.PromptRunnerControlledActivationEntrySwitchEnabled ||
		local.PromptRunnerControlledActivationEntryKillSwitchDisengaged ||
		local.PromptRunnerControlledActivationEntryAllowlistReady ||
		local.PromptRunnerControlledActivationEntryRollbackReady ||
		local.PromptRunnerControlledActivationEntryGateChainReady ||
		local.PromptRunnerControlledActivationEntryOperatorConfirmation ||
		local.PromptRunnerControlledActivationEntryTestGateReady ||
		local.PromptRunnerControlledActivationEntryRegressionGateReady ||
		local.PromptRunnerControlledActivationEntryReleaseReadinessReady ||
		!local.PromptRunnerControlledActivationEntryRemoteEndpointClosed ||
		!local.PromptRunnerControlledActivationEntryNoStorePolicyReady ||
		local.PromptRunnerControlledActivationEntryBlockedReasonCount != 10 ||
		local.PromptRunnerControlledActivationEntryCheckCount != 36 ||
		local.PromptRunnerControlledActivationEntrySummaryCount != 1 ||
		local.PromptRunnerControlledActivationEntryStartsRunner ||
		local.PromptRunnerControlledActivationEntryPassesControl ||
		local.PromptRunnerControlledActivationEntryCallsModelRunner ||
		local.PromptRunnerControlledActivationEntryCallsToolRunner ||
		local.PromptRunnerControlledActivationEntryStartsModelRunner ||
		local.PromptRunnerControlledActivationEntryStartsToolRunner ||
		local.PromptRunnerControlledActivationEntryFlushesPendingResponse ||
		local.PromptRunnerControlledActivationEntryCompletesPrompt ||
		local.PromptRunnerControlledActivationEntryDispatchesClientResponse ||
		local.EmitsPromptRunnerControlledActivationEntryContent ||
		local.StoresPromptRunnerControlledActivationEntryPayload {
		t.Fatalf("unexpected session update controlled activation entry meta: %#v", local)
	}
}

func assertSessionUpdateAdapterWiringProofBlocked(t *testing.T, local SessionUpdateLocalMeta) {
	t.Helper()
	if local.PromptRunnerAdapterWiringProofMode != "non_executing_prompt_runner_adapter_wiring_proof" ||
		local.PromptRunnerAdapterWiringProofReady ||
		!local.PromptRunnerAdapterWiringProofSkeleton ||
		local.PromptRunnerAdapterWiringProofAllowed ||
		local.PromptRunnerAdapterWiringProofMethodCallable ||
		!local.PromptRunnerAdapterWiringProofEvaluatesControlledActivationEntry ||
		local.PromptRunnerAdapterWiringProofControlledActivationEntryReady ||
		local.PromptRunnerAdapterWiringProofSwitchEnabled ||
		local.PromptRunnerAdapterWiringProofKillSwitchDisengaged ||
		local.PromptRunnerAdapterWiringProofAdapterWiringReady ||
		local.PromptRunnerAdapterWiringProofRollbackDrillReady ||
		local.PromptRunnerAdapterWiringProofFailureEnvelopeReady ||
		local.PromptRunnerAdapterWiringProofAdapterBoundaryReady ||
		!local.PromptRunnerAdapterWiringProofRemoteEndpointClosed ||
		!local.PromptRunnerAdapterWiringProofNoStorePolicyReady ||
		local.PromptRunnerAdapterWiringProofBlockedReasonCount != 6 ||
		local.PromptRunnerAdapterWiringProofCheckCount != 33 ||
		local.PromptRunnerAdapterWiringProofSummaryCount != 1 ||
		local.PromptRunnerAdapterWiringProofStartsRunner ||
		local.PromptRunnerAdapterWiringProofPassesControl ||
		local.PromptRunnerAdapterWiringProofCallsModelRunner ||
		local.PromptRunnerAdapterWiringProofCallsToolRunner ||
		local.PromptRunnerAdapterWiringProofStartsModelRunner ||
		local.PromptRunnerAdapterWiringProofStartsToolRunner ||
		local.PromptRunnerAdapterWiringProofFlushesPendingResponse ||
		local.PromptRunnerAdapterWiringProofCompletesPrompt ||
		local.PromptRunnerAdapterWiringProofDispatchesClientResponse ||
		local.EmitsPromptRunnerAdapterWiringProofContent ||
		local.StoresPromptRunnerAdapterWiringProofPayload {
		t.Fatalf("unexpected session update adapter wiring proof meta: %#v", local)
	}
}

func assertSessionUpdateAdapterInvocationQuarantineBlocked(t *testing.T, local SessionUpdateLocalMeta) {
	t.Helper()
	if local.PromptRunnerAdapterInvocationQuarantineMode != "non_executing_prompt_runner_adapter_invocation_quarantine" ||
		local.PromptRunnerAdapterInvocationQuarantineReady ||
		!local.PromptRunnerAdapterInvocationQuarantineSkeleton ||
		local.PromptRunnerAdapterInvocationQuarantineAllowed ||
		local.PromptRunnerAdapterInvocationQuarantineMethodCallable ||
		!local.PromptRunnerAdapterInvocationQuarantineEvaluatesAdapterWiringProof ||
		local.PromptRunnerAdapterInvocationQuarantineAdapterWiringProofReady ||
		local.PromptRunnerAdapterInvocationQuarantineSwitchEnabled ||
		local.PromptRunnerAdapterInvocationQuarantineKillSwitchDisengaged ||
		local.PromptRunnerAdapterInvocationQuarantinePolicyReady ||
		local.PromptRunnerAdapterInvocationQuarantineAllowlistReady ||
		local.PromptRunnerAdapterInvocationQuarantineDryRunEnvelopeReady ||
		local.PromptRunnerAdapterInvocationQuarantineResponseBoundaryReady ||
		local.PromptRunnerAdapterInvocationQuarantineSideEffectBoundaryReady ||
		!local.PromptRunnerAdapterInvocationQuarantineRemoteEndpointClosed ||
		!local.PromptRunnerAdapterInvocationQuarantineNoStorePolicyReady ||
		local.PromptRunnerAdapterInvocationQuarantineBlockedReasonCount != 7 ||
		local.PromptRunnerAdapterInvocationQuarantineCheckCount != 35 ||
		local.PromptRunnerAdapterInvocationQuarantineSummaryCount != 1 ||
		local.PromptRunnerAdapterInvocationQuarantineCallsAdapter ||
		local.PromptRunnerAdapterInvocationQuarantineStartsRunner ||
		local.PromptRunnerAdapterInvocationQuarantinePassesControl ||
		local.PromptRunnerAdapterInvocationQuarantineCallsModelRunner ||
		local.PromptRunnerAdapterInvocationQuarantineCallsToolRunner ||
		local.PromptRunnerAdapterInvocationQuarantineStartsModelRunner ||
		local.PromptRunnerAdapterInvocationQuarantineStartsToolRunner ||
		local.PromptRunnerAdapterInvocationQuarantineFlushesPendingResponse ||
		local.PromptRunnerAdapterInvocationQuarantineCompletesPrompt ||
		local.PromptRunnerAdapterInvocationQuarantineDispatchesClientResponse ||
		local.EmitsPromptRunnerAdapterInvocationQuarantineContent ||
		local.StoresPromptRunnerAdapterInvocationQuarantinePayload {
		t.Fatalf("unexpected session update adapter invocation quarantine meta: %#v", local)
	}
}

func assertSessionUpdateAdapterResultQuarantineBlocked(t *testing.T, local SessionUpdateLocalMeta) {
	t.Helper()
	if local.PromptRunnerAdapterResultQuarantineMode != "non_executing_prompt_runner_adapter_result_quarantine" ||
		local.PromptRunnerAdapterResultQuarantineReady ||
		!local.PromptRunnerAdapterResultQuarantineSkeleton ||
		local.PromptRunnerAdapterResultQuarantineAllowed ||
		local.PromptRunnerAdapterResultQuarantineMethodCallable ||
		!local.PromptRunnerAdapterResultQuarantineEvaluatesAdapterInvocationQuarantine ||
		local.PromptRunnerAdapterResultQuarantineAdapterInvocationQuarantineReady ||
		local.PromptRunnerAdapterResultQuarantineSwitchEnabled ||
		local.PromptRunnerAdapterResultQuarantineKillSwitchDisengaged ||
		local.PromptRunnerAdapterResultQuarantinePolicyReady ||
		local.PromptRunnerAdapterResultQuarantineEnvelopeReady ||
		local.PromptRunnerAdapterResultQuarantineResponseCaptureReady ||
		local.PromptRunnerAdapterResultQuarantineFailureEnvelopeReady ||
		local.PromptRunnerAdapterResultQuarantineRedactionReady ||
		!local.PromptRunnerAdapterResultQuarantineRemoteEndpointClosed ||
		!local.PromptRunnerAdapterResultQuarantineNoStorePolicyReady ||
		local.PromptRunnerAdapterResultQuarantineBlockedReasonCount != 7 ||
		local.PromptRunnerAdapterResultQuarantineCheckCount != 36 ||
		local.PromptRunnerAdapterResultQuarantineSummaryCount != 1 ||
		local.PromptRunnerAdapterResultQuarantineCallsAdapter ||
		local.PromptRunnerAdapterResultQuarantineConsumesAdapterResult ||
		local.PromptRunnerAdapterResultQuarantineStartsRunner ||
		local.PromptRunnerAdapterResultQuarantinePassesControl ||
		local.PromptRunnerAdapterResultQuarantineCallsModelRunner ||
		local.PromptRunnerAdapterResultQuarantineCallsToolRunner ||
		local.PromptRunnerAdapterResultQuarantineStartsModelRunner ||
		local.PromptRunnerAdapterResultQuarantineStartsToolRunner ||
		local.PromptRunnerAdapterResultQuarantineFlushesPendingResponse ||
		local.PromptRunnerAdapterResultQuarantineCompletesPrompt ||
		local.PromptRunnerAdapterResultQuarantineDispatchesClientResponse ||
		local.EmitsPromptRunnerAdapterResultQuarantineContent ||
		local.StoresPromptRunnerAdapterResultQuarantinePayload {
		t.Fatalf("unexpected session update adapter result quarantine meta: %#v", local)
	}
}

func assertSessionUpdateResponseDispatchQuarantineBlocked(t *testing.T, local SessionUpdateLocalMeta) {
	t.Helper()
	if local.PromptRunnerResponseDispatchQuarantineMode != "non_executing_prompt_runner_response_dispatch_quarantine" ||
		local.PromptRunnerResponseDispatchQuarantineReady ||
		!local.PromptRunnerResponseDispatchQuarantineSkeleton ||
		local.PromptRunnerResponseDispatchQuarantineAllowed ||
		local.PromptRunnerResponseDispatchQuarantineMethodCallable ||
		!local.PromptRunnerResponseDispatchQuarantineEvaluatesAdapterResult ||
		local.PromptRunnerResponseDispatchQuarantineAdapterResultReady ||
		local.PromptRunnerResponseDispatchQuarantineSwitchEnabled ||
		local.PromptRunnerResponseDispatchQuarantineKillSwitchDisengaged ||
		local.PromptRunnerResponseDispatchQuarantinePolicyReady ||
		local.PromptRunnerResponseDispatchQuarantineEnvelopeReady ||
		local.PromptRunnerResponseDispatchQuarantineClientResponseReady ||
		local.PromptRunnerResponseDispatchQuarantineCompletionHandoffReady ||
		local.PromptRunnerResponseDispatchQuarantineRedactionReady ||
		!local.PromptRunnerResponseDispatchQuarantineRemoteEndpointClosed ||
		!local.PromptRunnerResponseDispatchQuarantineNoStorePolicyReady ||
		local.PromptRunnerResponseDispatchQuarantineBlockedReasonCount != 7 ||
		local.PromptRunnerResponseDispatchQuarantineCheckCount != 37 ||
		local.PromptRunnerResponseDispatchQuarantineSummaryCount != 1 ||
		local.PromptRunnerResponseDispatchQuarantineCallsAdapter ||
		local.PromptRunnerResponseDispatchQuarantineConsumesAdapterResult ||
		local.PromptRunnerResponseDispatchQuarantineStartsRunner ||
		local.PromptRunnerResponseDispatchQuarantinePassesControl ||
		local.PromptRunnerResponseDispatchQuarantineCallsModelRunner ||
		local.PromptRunnerResponseDispatchQuarantineCallsToolRunner ||
		local.PromptRunnerResponseDispatchQuarantineStartsModelRunner ||
		local.PromptRunnerResponseDispatchQuarantineStartsToolRunner ||
		local.PromptRunnerResponseDispatchQuarantineFlushesPendingResponse ||
		local.PromptRunnerResponseDispatchQuarantineCompletesPrompt ||
		local.PromptRunnerResponseDispatchQuarantineDispatchesClientResponse ||
		local.EmitsPromptRunnerResponseDispatchQuarantineContent ||
		local.StoresPromptRunnerResponseDispatchQuarantinePayload {
		t.Fatalf("unexpected session update response dispatch quarantine meta: %#v", local)
	}
}

func assertSessionUpdatePromptTurnCompletionQuarantineBlocked(t *testing.T, local SessionUpdateLocalMeta) {
	t.Helper()
	if local.PromptTurnCompletionQuarantineMode != "non_executing_prompt_turn_completion_quarantine" ||
		local.PromptTurnCompletionQuarantineReady ||
		!local.PromptTurnCompletionQuarantineSkeleton ||
		local.PromptTurnCompletionQuarantineAllowed ||
		local.PromptTurnCompletionQuarantineMethodCallable ||
		!local.PromptTurnCompletionQuarantineEvaluatesResponseDispatch ||
		local.PromptTurnCompletionQuarantineResponseDispatchReady ||
		local.PromptTurnCompletionQuarantineSwitchEnabled ||
		local.PromptTurnCompletionQuarantineKillSwitchDisengaged ||
		local.PromptTurnCompletionQuarantinePolicyReady ||
		local.PromptTurnCompletionQuarantineEnvelopeReady ||
		local.PromptTurnTerminalStopReasonQuarantineReady ||
		local.PromptTurnCompletionAuditHandoffReady ||
		local.PromptTurnCompletionRedactionReady ||
		!local.PromptTurnCompletionQuarantineRemoteEndpointClosed ||
		!local.PromptTurnCompletionQuarantineNoStorePolicyReady ||
		local.PromptTurnCompletionQuarantineBlockedReasonCount != 7 ||
		local.PromptTurnCompletionQuarantineCheckCount != 38 ||
		local.PromptTurnCompletionQuarantineSummaryCount != 1 ||
		local.PromptTurnCompletionQuarantineCallsAdapter ||
		local.PromptTurnCompletionQuarantineConsumesAdapterResult ||
		local.PromptTurnCompletionQuarantineStartsRunner ||
		local.PromptTurnCompletionQuarantinePassesControl ||
		local.PromptTurnCompletionQuarantineCallsModelRunner ||
		local.PromptTurnCompletionQuarantineCallsToolRunner ||
		local.PromptTurnCompletionQuarantineStartsModelRunner ||
		local.PromptTurnCompletionQuarantineStartsToolRunner ||
		local.PromptTurnCompletionQuarantineFlushesPendingResponse ||
		local.PromptTurnCompletionQuarantineCompletesPrompt ||
		local.PromptTurnCompletionQuarantineDispatchesClientResponse ||
		local.EmitsPromptTurnCompletionQuarantineContent ||
		local.StoresPromptTurnCompletionQuarantinePayload {
		t.Fatalf("unexpected session update prompt turn completion quarantine meta: %#v", local)
	}
}

func assertSessionUpdatePromptTurnFinalResponseHandoffBlocked(t *testing.T, local SessionUpdateLocalMeta) {
	t.Helper()
	if local.PromptTurnFinalResponseHandoffMode != "non_executing_prompt_turn_final_response_handoff" ||
		local.PromptTurnFinalResponseHandoffReady ||
		!local.PromptTurnFinalResponseHandoffSkeleton ||
		local.PromptTurnFinalResponseHandoffAllowed ||
		local.PromptTurnFinalResponseHandoffMethodCallable ||
		!local.PromptTurnFinalResponseHandoffEvaluatesCompletionQuarantine ||
		local.PromptTurnFinalResponseHandoffCompletionQuarantineReady ||
		local.PromptTurnFinalResponseHandoffSwitchEnabled ||
		local.PromptTurnFinalResponseHandoffKillSwitchDisengaged ||
		local.PromptTurnFinalResponseHandoffPolicyReady ||
		local.PromptTurnFinalResponseHandoffEnvelopeReady ||
		local.PromptTurnFinalResponseSingleResponseGuaranteeReady ||
		local.PromptTurnFinalResponseStopReasonHandoffReady ||
		local.PromptTurnFinalResponseHandoffRedactionReady ||
		!local.PromptTurnFinalResponseHandoffRemoteEndpointClosed ||
		!local.PromptTurnFinalResponseHandoffNoStorePolicyReady ||
		local.PromptTurnFinalResponseHandoffBlockedReasonCount != 7 ||
		local.PromptTurnFinalResponseHandoffCheckCount != 39 ||
		local.PromptTurnFinalResponseHandoffSummaryCount != 1 ||
		local.PromptTurnFinalResponseHandoffCallsAdapter ||
		local.PromptTurnFinalResponseHandoffConsumesAdapterResult ||
		local.PromptTurnFinalResponseHandoffStartsRunner ||
		local.PromptTurnFinalResponseHandoffPassesControl ||
		local.PromptTurnFinalResponseHandoffCallsModelRunner ||
		local.PromptTurnFinalResponseHandoffCallsToolRunner ||
		local.PromptTurnFinalResponseHandoffStartsModelRunner ||
		local.PromptTurnFinalResponseHandoffStartsToolRunner ||
		local.PromptTurnFinalResponseHandoffFlushesPendingResponse ||
		local.PromptTurnFinalResponseHandoffCompletesPrompt ||
		local.PromptTurnFinalResponseHandoffDispatchesClientResponse ||
		local.EmitsPromptTurnFinalResponseHandoffContent ||
		local.StoresPromptTurnFinalResponseHandoffPayload {
		t.Fatalf("unexpected session update prompt turn final response handoff meta: %#v", local)
	}
}

func assertSessionUpdatePromptTurnResponseCommitQuarantineBlocked(t *testing.T, local SessionUpdateLocalMeta) {
	t.Helper()
	if local.PromptTurnResponseCommitQuarantineMode != "non_executing_prompt_turn_response_commit_quarantine" ||
		local.PromptTurnResponseCommitQuarantineReady ||
		!local.PromptTurnResponseCommitQuarantineSkeleton ||
		local.PromptTurnResponseCommitQuarantineAllowed ||
		local.PromptTurnResponseCommitQuarantineMethodCallable ||
		!local.PromptTurnResponseCommitQuarantineEvaluatesFinalResponseHandoff ||
		local.PromptTurnResponseCommitQuarantineFinalResponseHandoffReady ||
		local.PromptTurnResponseCommitQuarantineSwitchEnabled ||
		local.PromptTurnResponseCommitQuarantineKillSwitchDisengaged ||
		local.PromptTurnResponseCommitQuarantinePolicyReady ||
		local.PromptTurnResponseCommitEnvelopeReady ||
		local.PromptTurnSingleResponseCommitReady ||
		local.PromptTurnClientResponseWriteBarrierReady ||
		local.PromptTurnResponseCommitRedactionReady ||
		!local.PromptTurnResponseCommitQuarantineRemoteEndpointClosed ||
		!local.PromptTurnResponseCommitQuarantineNoStorePolicyReady ||
		local.PromptTurnResponseCommitQuarantineBlockedReasonCount != 7 ||
		local.PromptTurnResponseCommitQuarantineCheckCount != 40 ||
		local.PromptTurnResponseCommitQuarantineSummaryCount != 1 ||
		local.PromptTurnResponseCommitQuarantineCallsAdapter ||
		local.PromptTurnResponseCommitQuarantineConsumesAdapterResult ||
		local.PromptTurnResponseCommitQuarantineStartsRunner ||
		local.PromptTurnResponseCommitQuarantinePassesControl ||
		local.PromptTurnResponseCommitQuarantineCallsModelRunner ||
		local.PromptTurnResponseCommitQuarantineCallsToolRunner ||
		local.PromptTurnResponseCommitQuarantineStartsModelRunner ||
		local.PromptTurnResponseCommitQuarantineStartsToolRunner ||
		local.PromptTurnResponseCommitQuarantineFlushesPendingResponse ||
		local.PromptTurnResponseCommitQuarantineCompletesPrompt ||
		local.PromptTurnResponseCommitQuarantineDispatchesClientResponse ||
		local.EmitsPromptTurnResponseCommitQuarantineContent ||
		local.StoresPromptTurnResponseCommitQuarantinePayload {
		t.Fatalf("unexpected session update prompt turn response commit quarantine meta: %#v", local)
	}
}

func assertSessionUpdatePromptTurnTerminalResponseDeliveryBlocked(t *testing.T, local SessionUpdateLocalMeta) {
	t.Helper()
	if local.PromptTurnTerminalResponseDeliveryMode != "non_executing_prompt_turn_terminal_response_delivery" ||
		local.PromptTurnTerminalResponseDeliveryReady ||
		!local.PromptTurnTerminalResponseDeliverySkeleton ||
		local.PromptTurnTerminalResponseDeliveryAllowed ||
		local.PromptTurnTerminalResponseDeliveryMethodCallable ||
		!local.PromptTurnTerminalResponseDeliveryEvaluatesResponseCommitQuarantine ||
		local.PromptTurnTerminalResponseDeliveryResponseCommitQuarantineReady ||
		local.PromptTurnTerminalResponseDeliverySwitchEnabled ||
		local.PromptTurnTerminalResponseDeliveryKillSwitchDisengaged ||
		local.PromptTurnTerminalResponseDeliveryPolicyReady ||
		local.PromptTurnTerminalResponseEnvelopeReady ||
		local.PromptTurnSingleTerminalResponseReady ||
		local.PromptTurnClientDeliveryBarrierReady ||
		local.PromptTurnTerminalResponseDeliveryRedactionReady ||
		!local.PromptTurnTerminalResponseDeliveryRemoteEndpointClosed ||
		!local.PromptTurnTerminalResponseDeliveryNoStorePolicyReady ||
		local.PromptTurnTerminalResponseDeliveryBlockedReasonCount != 7 ||
		local.PromptTurnTerminalResponseDeliveryCheckCount != 41 ||
		local.PromptTurnTerminalResponseDeliverySummaryCount != 1 ||
		local.PromptTurnTerminalResponseDeliveryCallsAdapter ||
		local.PromptTurnTerminalResponseDeliveryConsumesAdapterResult ||
		local.PromptTurnTerminalResponseDeliveryStartsRunner ||
		local.PromptTurnTerminalResponseDeliveryPassesControl ||
		local.PromptTurnTerminalResponseDeliveryCallsModelRunner ||
		local.PromptTurnTerminalResponseDeliveryCallsToolRunner ||
		local.PromptTurnTerminalResponseDeliveryStartsModelRunner ||
		local.PromptTurnTerminalResponseDeliveryStartsToolRunner ||
		local.PromptTurnTerminalResponseDeliveryFlushesPendingResponse ||
		local.PromptTurnTerminalResponseDeliveryCompletesPrompt ||
		local.PromptTurnTerminalResponseDeliveryDispatchesClientResponse ||
		local.EmitsPromptTurnTerminalResponseDeliveryContent ||
		local.StoresPromptTurnTerminalResponseDeliveryPayload {
		t.Fatalf("unexpected session update prompt turn terminal response delivery meta: %#v", local)
	}
}

func assertSessionUpdatePromptTurnCompletionStateCommitBlocked(t *testing.T, local SessionUpdateLocalMeta) {
	t.Helper()
	if local.PromptTurnCompletionStateCommitMode != "non_executing_prompt_turn_completion_state_commit" ||
		local.PromptTurnCompletionStateCommitReady ||
		!local.PromptTurnCompletionStateCommitSkeleton ||
		local.PromptTurnCompletionStateCommitAllowed ||
		local.PromptTurnCompletionStateCommitMethodCallable ||
		!local.PromptTurnCompletionStateCommitEvaluatesTerminalResponseDelivery ||
		local.PromptTurnCompletionStateCommitTerminalResponseDeliveryReady ||
		local.PromptTurnCompletionStateCommitSwitchEnabled ||
		local.PromptTurnCompletionStateCommitKillSwitchDisengaged ||
		local.PromptTurnCompletionStateCommitPolicyReady ||
		local.PromptTurnCompletionStateEnvelopeReady ||
		local.PromptTurnSingleTerminalCompletionReady ||
		local.PromptTurnCompletionStatePersistenceBarrierReady ||
		local.PromptTurnCompletionStateCommitRedactionReady ||
		!local.PromptTurnCompletionStateCommitRemoteEndpointClosed ||
		!local.PromptTurnCompletionStateCommitNoStorePolicyReady ||
		local.PromptTurnCompletionStateCommitBlockedReasonCount != 7 ||
		local.PromptTurnCompletionStateCommitCheckCount != 42 ||
		local.PromptTurnCompletionStateCommitSummaryCount != 1 ||
		local.PromptTurnCompletionStateCommitCallsAdapter ||
		local.PromptTurnCompletionStateCommitConsumesAdapterResult ||
		local.PromptTurnCompletionStateCommitStartsRunner ||
		local.PromptTurnCompletionStateCommitPassesControl ||
		local.PromptTurnCompletionStateCommitCallsModelRunner ||
		local.PromptTurnCompletionStateCommitCallsToolRunner ||
		local.PromptTurnCompletionStateCommitStartsModelRunner ||
		local.PromptTurnCompletionStateCommitStartsToolRunner ||
		local.PromptTurnCompletionStateCommitFlushesPendingResponse ||
		local.PromptTurnCompletionStateCommitCompletesPrompt ||
		local.PromptTurnCompletionStateCommitDispatchesClientResponse ||
		local.EmitsPromptTurnCompletionStateCommitContent ||
		local.StoresPromptTurnCompletionStateCommitPayload {
		t.Fatalf("unexpected session update prompt turn completion state commit meta: %#v", local)
	}
}

func assertSessionUpdatePromptTurnLifecycleCloseBlocked(t *testing.T, local SessionUpdateLocalMeta) {
	t.Helper()
	if local.PromptTurnLifecycleCloseMode != "non_executing_prompt_turn_lifecycle_close" ||
		local.PromptTurnLifecycleCloseReady ||
		!local.PromptTurnLifecycleCloseSkeleton ||
		local.PromptTurnLifecycleCloseAllowed ||
		local.PromptTurnLifecycleCloseMethodCallable ||
		!local.PromptTurnLifecycleCloseEvaluatesCompletionStateCommit ||
		local.PromptTurnLifecycleCloseCompletionStateCommitReady ||
		local.PromptTurnLifecycleCloseSwitchEnabled ||
		local.PromptTurnLifecycleCloseKillSwitchDisengaged ||
		local.PromptTurnLifecycleClosePolicyReady ||
		local.PromptTurnLifecycleCloseEnvelopeReady ||
		local.PromptTurnRunRegistryCloseReady ||
		local.PromptTurnLifecycleCloseAuditReady ||
		local.PromptTurnLifecycleCloseRedactionReady ||
		!local.PromptTurnLifecycleCloseRemoteEndpointClosed ||
		!local.PromptTurnLifecycleCloseNoStorePolicyReady ||
		local.PromptTurnLifecycleCloseBlockedReasonCount != 7 ||
		local.PromptTurnLifecycleCloseCheckCount != 43 ||
		local.PromptTurnLifecycleCloseSummaryCount != 1 ||
		local.PromptTurnLifecycleCloseCallsAdapter ||
		local.PromptTurnLifecycleCloseConsumesAdapterResult ||
		local.PromptTurnLifecycleCloseStartsRunner ||
		local.PromptTurnLifecycleClosePassesControl ||
		local.PromptTurnLifecycleCloseCallsModelRunner ||
		local.PromptTurnLifecycleCloseCallsToolRunner ||
		local.PromptTurnLifecycleCloseStartsModelRunner ||
		local.PromptTurnLifecycleCloseStartsToolRunner ||
		local.PromptTurnLifecycleCloseFlushesPendingResponse ||
		local.PromptTurnLifecycleCloseCompletesPrompt ||
		local.PromptTurnLifecycleCloseDispatchesClientResponse ||
		local.PromptTurnLifecycleCloseClosesRunRegistry ||
		local.EmitsPromptTurnLifecycleCloseContent ||
		local.StoresPromptTurnLifecycleClosePayload {
		t.Fatalf("unexpected session update prompt turn lifecycle close meta: %#v", local)
	}
}

func assertSessionUpdatePromptTurnRunRegistryFinalizerBlocked(t *testing.T, local SessionUpdateLocalMeta) {
	t.Helper()
	if local.PromptTurnRunRegistryFinalizerMode != "non_executing_prompt_turn_run_registry_finalizer" ||
		local.PromptTurnRunRegistryFinalizerReady ||
		!local.PromptTurnRunRegistryFinalizerSkeleton ||
		local.PromptTurnRunRegistryFinalizerAllowed ||
		local.PromptTurnRunRegistryFinalizerMethodCallable ||
		!local.PromptTurnRunRegistryFinalizerEvaluatesLifecycleClose ||
		local.PromptTurnRunRegistryFinalizerLifecycleCloseReady ||
		local.PromptTurnRunRegistryFinalizerSwitchEnabled ||
		local.PromptTurnRunRegistryFinalizerKillSwitchDisengaged ||
		local.PromptTurnRunRegistryFinalizerPolicyReady ||
		local.PromptTurnRunRegistryFinalizerEnvelopeReady ||
		local.PromptTurnRunRegistryFinalizerSingleCloseBarrierReady ||
		local.PromptTurnRunRegistryFinalizerAuditReady ||
		local.PromptTurnRunRegistryFinalizerRedactionReady ||
		!local.PromptTurnRunRegistryFinalizerRemoteEndpointClosed ||
		!local.PromptTurnRunRegistryFinalizerNoStorePolicyReady ||
		local.PromptTurnRunRegistryFinalizerBlockedReasonCount != 7 ||
		local.PromptTurnRunRegistryFinalizerCheckCount != 44 ||
		local.PromptTurnRunRegistryFinalizerSummaryCount != 1 ||
		local.PromptTurnRunRegistryFinalizerCallsAdapter ||
		local.PromptTurnRunRegistryFinalizerConsumesAdapterResult ||
		local.PromptTurnRunRegistryFinalizerStartsRunner ||
		local.PromptTurnRunRegistryFinalizerPassesControl ||
		local.PromptTurnRunRegistryFinalizerCallsModelRunner ||
		local.PromptTurnRunRegistryFinalizerCallsToolRunner ||
		local.PromptTurnRunRegistryFinalizerStartsModelRunner ||
		local.PromptTurnRunRegistryFinalizerStartsToolRunner ||
		local.PromptTurnRunRegistryFinalizerFlushesPendingResponse ||
		local.PromptTurnRunRegistryFinalizerCompletesPrompt ||
		local.PromptTurnRunRegistryFinalizerDispatchesClientResponse ||
		local.PromptTurnRunRegistryFinalizerClosesRunRegistry ||
		local.EmitsPromptTurnRunRegistryFinalizerContent ||
		local.StoresPromptTurnRunRegistryFinalizerPayload {
		t.Fatalf("unexpected session update prompt turn run registry finalizer meta: %#v", local)
	}
}

func assertSessionUpdatePromptTurnRunRegistryCloseCommitBlocked(t *testing.T, local SessionUpdateLocalMeta) {
	t.Helper()
	if local.PromptTurnRunRegistryCloseCommitMode != "non_executing_prompt_turn_run_registry_close_commit" ||
		local.PromptTurnRunRegistryCloseCommitReady ||
		!local.PromptTurnRunRegistryCloseCommitSkeleton ||
		local.PromptTurnRunRegistryCloseCommitAllowed ||
		local.PromptTurnRunRegistryCloseCommitMethodCallable ||
		!local.PromptTurnRunRegistryCloseCommitEvaluatesRunRegistryFinalizer ||
		local.PromptTurnRunRegistryCloseCommitRunRegistryFinalizerReady ||
		local.PromptTurnRunRegistryCloseCommitSwitchEnabled ||
		local.PromptTurnRunRegistryCloseCommitKillSwitchDisengaged ||
		local.PromptTurnRunRegistryCloseCommitPolicyReady ||
		local.PromptTurnRunRegistryCloseCommitEnvelopeReady ||
		local.PromptTurnRunRegistrySingleCloseCommitReady ||
		local.PromptTurnRunRegistryCloseCommitAuditReady ||
		local.PromptTurnRunRegistryCloseCommitRedactionReady ||
		!local.PromptTurnRunRegistryCloseCommitRemoteEndpointClosed ||
		!local.PromptTurnRunRegistryCloseCommitNoStorePolicyReady ||
		local.PromptTurnRunRegistryCloseCommitBlockedReasonCount != 7 ||
		local.PromptTurnRunRegistryCloseCommitCheckCount != 45 ||
		local.PromptTurnRunRegistryCloseCommitSummaryCount != 1 ||
		local.PromptTurnRunRegistryCloseCommitCallsAdapter ||
		local.PromptTurnRunRegistryCloseCommitConsumesAdapterResult ||
		local.PromptTurnRunRegistryCloseCommitStartsRunner ||
		local.PromptTurnRunRegistryCloseCommitPassesControl ||
		local.PromptTurnRunRegistryCloseCommitCallsModelRunner ||
		local.PromptTurnRunRegistryCloseCommitCallsToolRunner ||
		local.PromptTurnRunRegistryCloseCommitStartsModelRunner ||
		local.PromptTurnRunRegistryCloseCommitStartsToolRunner ||
		local.PromptTurnRunRegistryCloseCommitFlushesPendingResponse ||
		local.PromptTurnRunRegistryCloseCommitCompletesPrompt ||
		local.PromptTurnRunRegistryCloseCommitDispatchesClientResponse ||
		local.PromptTurnRunRegistryCloseCommitClosesRunRegistry ||
		local.EmitsPromptTurnRunRegistryCloseCommitContent ||
		local.StoresPromptTurnRunRegistryCloseCommitPayload {
		t.Fatalf("unexpected session update prompt turn run registry close commit meta: %#v", local)
	}
}

func assertSessionUpdatePromptTurnRunRegistryCleanupAuditBlocked(t *testing.T, local SessionUpdateLocalMeta) {
	t.Helper()
	if local.PromptTurnRunRegistryCleanupAuditMode != "non_executing_prompt_turn_run_registry_cleanup_audit" ||
		local.PromptTurnRunRegistryCleanupAuditReady ||
		!local.PromptTurnRunRegistryCleanupAuditSkeleton ||
		local.PromptTurnRunRegistryCleanupAuditAllowed ||
		local.PromptTurnRunRegistryCleanupAuditMethodCallable ||
		!local.PromptTurnRunRegistryCleanupAuditEvaluatesCloseCommit ||
		local.PromptTurnRunRegistryCleanupAuditCloseCommitReady ||
		local.PromptTurnRunRegistryCleanupAuditSwitchEnabled ||
		local.PromptTurnRunRegistryCleanupAuditKillSwitchDisengaged ||
		local.PromptTurnRunRegistryCleanupAuditPolicyReady ||
		local.PromptTurnRunRegistryCleanupAuditEnvelopeReady ||
		local.PromptTurnRunRegistrySingleCleanupAuditReady ||
		local.PromptTurnRunRegistryCleanupAuditRecordReady ||
		local.PromptTurnRunRegistryCleanupAuditRedactionReady ||
		!local.PromptTurnRunRegistryCleanupAuditRemoteEndpointClosed ||
		!local.PromptTurnRunRegistryCleanupAuditNoStorePolicyReady ||
		local.PromptTurnRunRegistryCleanupAuditBlockedReasonCount != 7 ||
		local.PromptTurnRunRegistryCleanupAuditCheckCount != 46 ||
		local.PromptTurnRunRegistryCleanupAuditSummaryCount != 1 ||
		local.PromptTurnRunRegistryCleanupAuditCallsAdapter ||
		local.PromptTurnRunRegistryCleanupAuditConsumesAdapterResult ||
		local.PromptTurnRunRegistryCleanupAuditStartsRunner ||
		local.PromptTurnRunRegistryCleanupAuditPassesControl ||
		local.PromptTurnRunRegistryCleanupAuditCallsModelRunner ||
		local.PromptTurnRunRegistryCleanupAuditCallsToolRunner ||
		local.PromptTurnRunRegistryCleanupAuditStartsModelRunner ||
		local.PromptTurnRunRegistryCleanupAuditStartsToolRunner ||
		local.PromptTurnRunRegistryCleanupAuditFlushesPendingResponse ||
		local.PromptTurnRunRegistryCleanupAuditCompletesPrompt ||
		local.PromptTurnRunRegistryCleanupAuditDispatchesClientResponse ||
		local.PromptTurnRunRegistryCleanupAuditClosesRunRegistry ||
		local.PromptTurnRunRegistryCleanupAuditCleansRunRegistry ||
		local.EmitsPromptTurnRunRegistryCleanupAuditContent ||
		local.StoresPromptTurnRunRegistryCleanupAuditPayload {
		t.Fatalf("unexpected session update prompt turn run registry cleanup audit meta: %#v", local)
	}
}

func assertSessionUpdatePromptTurnRunRegistryRetentionPolicyBlocked(t *testing.T, local SessionUpdateLocalMeta) {
	t.Helper()
	if local.PromptTurnRunRegistryRetentionPolicyMode != "non_executing_prompt_turn_run_registry_retention_policy" ||
		local.PromptTurnRunRegistryRetentionPolicyReady ||
		!local.PromptTurnRunRegistryRetentionPolicySkeleton ||
		local.PromptTurnRunRegistryRetentionPolicyAllowed ||
		local.PromptTurnRunRegistryRetentionPolicyMethodCallable ||
		!local.PromptTurnRunRegistryRetentionPolicyEvaluatesCleanupAudit ||
		local.PromptTurnRunRegistryRetentionPolicyCleanupAuditReady ||
		local.PromptTurnRunRegistryRetentionPolicySwitchEnabled ||
		local.PromptTurnRunRegistryRetentionPolicyKillSwitchDisengaged ||
		local.PromptTurnRunRegistryRetentionPolicyPolicyReady ||
		local.PromptTurnRunRegistryRetentionPolicyEnvelopeReady ||
		local.PromptTurnRunRegistryLocalRetentionBoundaryReady ||
		local.PromptTurnRunRegistryRetentionAuditSummaryReady ||
		local.PromptTurnRunRegistryRetentionRedactionReady ||
		!local.PromptTurnRunRegistryRetentionPolicyRemoteEndpointClosed ||
		!local.PromptTurnRunRegistryRetentionPolicyNoStorePolicyReady ||
		local.PromptTurnRunRegistryRetentionPolicyBlockedReasonCount != 7 ||
		local.PromptTurnRunRegistryRetentionPolicyCheckCount != 47 ||
		local.PromptTurnRunRegistryRetentionPolicySummaryCount != 1 ||
		local.PromptTurnRunRegistryRetentionPolicyCallsAdapter ||
		local.PromptTurnRunRegistryRetentionPolicyConsumesAdapterResult ||
		local.PromptTurnRunRegistryRetentionPolicyStartsRunner ||
		local.PromptTurnRunRegistryRetentionPolicyPassesControl ||
		local.PromptTurnRunRegistryRetentionPolicyCallsModelRunner ||
		local.PromptTurnRunRegistryRetentionPolicyCallsToolRunner ||
		local.PromptTurnRunRegistryRetentionPolicyStartsModelRunner ||
		local.PromptTurnRunRegistryRetentionPolicyStartsToolRunner ||
		local.PromptTurnRunRegistryRetentionPolicyFlushesPendingResponse ||
		local.PromptTurnRunRegistryRetentionPolicyCompletesPrompt ||
		local.PromptTurnRunRegistryRetentionPolicyDispatchesClientResponse ||
		local.PromptTurnRunRegistryRetentionPolicyClosesRunRegistry ||
		local.PromptTurnRunRegistryRetentionPolicyCleansRunRegistry ||
		local.PromptTurnRunRegistryRetentionPolicyAppliesRetention ||
		local.EmitsPromptTurnRunRegistryRetentionPolicyContent ||
		local.StoresPromptTurnRunRegistryRetentionPolicyPayload {
		t.Fatalf("unexpected session update prompt turn run registry retention policy meta: %#v", local)
	}
}

func assertSessionUpdatePromptTurnRunRegistryRetentionExpiryReviewBlocked(t *testing.T, local SessionUpdateLocalMeta) {
	t.Helper()
	if local.PromptTurnRunRegistryRetentionExpiryReviewMode != "non_executing_prompt_turn_run_registry_retention_expiry_review" ||
		local.PromptTurnRunRegistryRetentionExpiryReviewReady ||
		!local.PromptTurnRunRegistryRetentionExpiryReviewSkeleton ||
		local.PromptTurnRunRegistryRetentionExpiryReviewAllowed ||
		local.PromptTurnRunRegistryRetentionExpiryReviewMethodCallable ||
		!local.PromptTurnRunRegistryRetentionExpiryReviewEvaluatesRetentionPolicy ||
		local.PromptTurnRunRegistryRetentionExpiryReviewRetentionPolicyReady ||
		local.PromptTurnRunRegistryRetentionExpiryReviewSwitchEnabled ||
		local.PromptTurnRunRegistryRetentionExpiryReviewKillSwitchDisengaged ||
		local.PromptTurnRunRegistryRetentionExpiryReviewPolicyReady ||
		local.PromptTurnRunRegistryRetentionExpiryEnvelopeReady ||
		local.PromptTurnRunRegistryRetentionExpiryBoundaryReady ||
		local.PromptTurnRunRegistryRetentionExpiryAuditReady ||
		local.PromptTurnRunRegistryRetentionExpiryRedactionReady ||
		!local.PromptTurnRunRegistryRetentionExpiryReviewRemoteEndpointClosed ||
		!local.PromptTurnRunRegistryRetentionExpiryReviewNoStorePolicyReady ||
		local.PromptTurnRunRegistryRetentionExpiryReviewBlockedReasonCount != 7 ||
		local.PromptTurnRunRegistryRetentionExpiryReviewCheckCount != 48 ||
		local.PromptTurnRunRegistryRetentionExpiryReviewSummaryCount != 1 ||
		local.PromptTurnRunRegistryRetentionExpiryReviewCallsAdapter ||
		local.PromptTurnRunRegistryRetentionExpiryReviewConsumesAdapterResult ||
		local.PromptTurnRunRegistryRetentionExpiryReviewStartsRunner ||
		local.PromptTurnRunRegistryRetentionExpiryReviewPassesControl ||
		local.PromptTurnRunRegistryRetentionExpiryReviewCallsModelRunner ||
		local.PromptTurnRunRegistryRetentionExpiryReviewCallsToolRunner ||
		local.PromptTurnRunRegistryRetentionExpiryReviewStartsModelRunner ||
		local.PromptTurnRunRegistryRetentionExpiryReviewStartsToolRunner ||
		local.PromptTurnRunRegistryRetentionExpiryReviewFlushesPendingResponse ||
		local.PromptTurnRunRegistryRetentionExpiryReviewCompletesPrompt ||
		local.PromptTurnRunRegistryRetentionExpiryReviewDispatchesClientResponse ||
		local.PromptTurnRunRegistryRetentionExpiryReviewClosesRunRegistry ||
		local.PromptTurnRunRegistryRetentionExpiryReviewCleansRunRegistry ||
		local.PromptTurnRunRegistryRetentionExpiryReviewAppliesRetention ||
		local.PromptTurnRunRegistryRetentionExpiryReviewDeletesExpiredEntries ||
		local.EmitsPromptTurnRunRegistryRetentionExpiryReviewContent ||
		local.StoresPromptTurnRunRegistryRetentionExpiryReviewPayload {
		t.Fatalf("unexpected session update prompt turn run registry retention expiry review meta: %#v", local)
	}
}

func assertSessionUpdatePromptTurnRunRegistryRetentionPurgeRehearsalBlocked(t *testing.T, local SessionUpdateLocalMeta) {
	t.Helper()
	if local.PromptTurnRunRegistryRetentionPurgeRehearsalMode != "non_executing_prompt_turn_run_registry_retention_purge_rehearsal" ||
		local.PromptTurnRunRegistryRetentionPurgeRehearsalReady ||
		!local.PromptTurnRunRegistryRetentionPurgeRehearsalSkeleton ||
		local.PromptTurnRunRegistryRetentionPurgeRehearsalAllowed ||
		local.PromptTurnRunRegistryRetentionPurgeRehearsalMethodCallable ||
		!local.PromptTurnRunRegistryRetentionPurgeRehearsalEvaluatesExpiryReview ||
		local.PromptTurnRunRegistryRetentionPurgeRehearsalExpiryReviewReady ||
		local.PromptTurnRunRegistryRetentionPurgeRehearsalSwitchEnabled ||
		local.PromptTurnRunRegistryRetentionPurgeRehearsalKillSwitchDisengaged ||
		local.PromptTurnRunRegistryRetentionPurgeRehearsalPolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeDryRunPlanReady ||
		local.PromptTurnRunRegistryRetentionPurgeBoundaryReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditReady ||
		local.PromptTurnRunRegistryRetentionPurgeRedactionReady ||
		!local.PromptTurnRunRegistryRetentionPurgeRehearsalRemoteEndpointClosed ||
		!local.PromptTurnRunRegistryRetentionPurgeRehearsalNoStorePolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeRehearsalBlockedReasonCount != 7 ||
		local.PromptTurnRunRegistryRetentionPurgeRehearsalCheckCount != 49 ||
		local.PromptTurnRunRegistryRetentionPurgeRehearsalSummaryCount != 1 ||
		local.PromptTurnRunRegistryRetentionPurgeRehearsalCallsAdapter ||
		local.PromptTurnRunRegistryRetentionPurgeRehearsalConsumesAdapterResult ||
		local.PromptTurnRunRegistryRetentionPurgeRehearsalStartsRunner ||
		local.PromptTurnRunRegistryRetentionPurgeRehearsalPassesControl ||
		local.PromptTurnRunRegistryRetentionPurgeRehearsalCallsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeRehearsalCallsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeRehearsalStartsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeRehearsalStartsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeRehearsalFlushesPendingResponse ||
		local.PromptTurnRunRegistryRetentionPurgeRehearsalCompletesPrompt ||
		local.PromptTurnRunRegistryRetentionPurgeRehearsalDispatchesClientResponse ||
		local.PromptTurnRunRegistryRetentionPurgeRehearsalClosesRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeRehearsalCleansRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeRehearsalAppliesRetention ||
		local.PromptTurnRunRegistryRetentionPurgeRehearsalDeletesExpiredEntries ||
		local.EmitsPromptTurnRunRegistryRetentionPurgeRehearsalContent ||
		local.StoresPromptTurnRunRegistryRetentionPurgeRehearsalPayload {
		t.Fatalf("unexpected session update prompt turn run registry retention purge rehearsal meta: %#v", local)
	}
}

func assertSessionUpdatePromptTurnRunRegistryRetentionPurgeCommitBlocked(t *testing.T, local SessionUpdateLocalMeta) {
	t.Helper()
	if local.PromptTurnRunRegistryRetentionPurgeCommitMode != "non_executing_prompt_turn_run_registry_retention_purge_commit" ||
		local.PromptTurnRunRegistryRetentionPurgeCommitReady ||
		!local.PromptTurnRunRegistryRetentionPurgeCommitSkeleton ||
		local.PromptTurnRunRegistryRetentionPurgeCommitAllowed ||
		local.PromptTurnRunRegistryRetentionPurgeCommitMethodCallable ||
		!local.PromptTurnRunRegistryRetentionPurgeCommitEvaluatesPurgeRehearsal ||
		local.PromptTurnRunRegistryRetentionPurgeCommitPurgeRehearsalReady ||
		local.PromptTurnRunRegistryRetentionPurgeCommitSwitchEnabled ||
		local.PromptTurnRunRegistryRetentionPurgeCommitKillSwitchDisengaged ||
		local.PromptTurnRunRegistryRetentionPurgeCommitPolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeCommitEnvelopeReady ||
		local.PromptTurnRunRegistryRetentionPurgeCommitBoundaryReady ||
		local.PromptTurnRunRegistryRetentionPurgeCommitAuditReady ||
		local.PromptTurnRunRegistryRetentionPurgeCommitRedactionReady ||
		!local.PromptTurnRunRegistryRetentionPurgeCommitRemoteEndpointClosed ||
		!local.PromptTurnRunRegistryRetentionPurgeCommitNoStorePolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeCommitBlockedReasonCount != 7 ||
		local.PromptTurnRunRegistryRetentionPurgeCommitCheckCount != 50 ||
		local.PromptTurnRunRegistryRetentionPurgeCommitSummaryCount != 1 ||
		local.PromptTurnRunRegistryRetentionPurgeCommitCallsAdapter ||
		local.PromptTurnRunRegistryRetentionPurgeCommitConsumesAdapterResult ||
		local.PromptTurnRunRegistryRetentionPurgeCommitStartsRunner ||
		local.PromptTurnRunRegistryRetentionPurgeCommitPassesControl ||
		local.PromptTurnRunRegistryRetentionPurgeCommitCallsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeCommitCallsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeCommitStartsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeCommitStartsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeCommitFlushesPendingResponse ||
		local.PromptTurnRunRegistryRetentionPurgeCommitCompletesPrompt ||
		local.PromptTurnRunRegistryRetentionPurgeCommitDispatchesClientResponse ||
		local.PromptTurnRunRegistryRetentionPurgeCommitClosesRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeCommitCleansRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeCommitAppliesRetention ||
		local.PromptTurnRunRegistryRetentionPurgeCommitDeletesExpiredEntries ||
		local.EmitsPromptTurnRunRegistryRetentionPurgeCommitContent ||
		local.StoresPromptTurnRunRegistryRetentionPurgeCommitPayload {
		t.Fatalf("unexpected session update prompt turn run registry retention purge commit meta: %#v", local)
	}
}

func assertSessionUpdatePromptTurnRunRegistryRetentionPurgeAuditTrailBlocked(t *testing.T, local SessionUpdateLocalMeta) {
	t.Helper()
	if local.PromptTurnRunRegistryRetentionPurgeAuditTrailMode != "non_executing_prompt_turn_run_registry_retention_purge_audit_trail" ||
		local.PromptTurnRunRegistryRetentionPurgeAuditTrailReady ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditTrailSkeleton ||
		local.PromptTurnRunRegistryRetentionPurgeAuditTrailAllowed ||
		local.PromptTurnRunRegistryRetentionPurgeAuditTrailMethodCallable ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditTrailEvaluatesPurgeCommit ||
		local.PromptTurnRunRegistryRetentionPurgeAuditTrailPurgeCommitReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditTrailSwitchEnabled ||
		local.PromptTurnRunRegistryRetentionPurgeAuditTrailKillSwitchDisengaged ||
		local.PromptTurnRunRegistryRetentionPurgeAuditTrailPolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditTrailEnvelopeReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditTrailBoundaryReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditTrailRecordReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditTrailRedactionReady ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditTrailRemoteEndpointClosed ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditTrailNoStorePolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditTrailBlockedReasonCount != 7 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditTrailCheckCount != 51 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditTrailSummaryCount != 1 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditTrailCallsAdapter ||
		local.PromptTurnRunRegistryRetentionPurgeAuditTrailConsumesAdapterResult ||
		local.PromptTurnRunRegistryRetentionPurgeAuditTrailStartsRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditTrailPassesControl ||
		local.PromptTurnRunRegistryRetentionPurgeAuditTrailCallsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditTrailCallsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditTrailStartsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditTrailStartsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditTrailFlushesPendingResponse ||
		local.PromptTurnRunRegistryRetentionPurgeAuditTrailCompletesPrompt ||
		local.PromptTurnRunRegistryRetentionPurgeAuditTrailDispatchesClientResponse ||
		local.PromptTurnRunRegistryRetentionPurgeAuditTrailClosesRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeAuditTrailCleansRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeAuditTrailAppliesRetention ||
		local.PromptTurnRunRegistryRetentionPurgeAuditTrailDeletesExpiredEntries ||
		local.EmitsPromptTurnRunRegistryRetentionPurgeAuditTrailContent ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditTrailPayload {
		t.Fatalf("unexpected session update prompt turn run registry retention purge audit trail meta: %#v", local)
	}
}

func assertSessionUpdatePromptTurnRunRegistryRetentionPurgeAuditExportBlocked(t *testing.T, local SessionUpdateLocalMeta) {
	t.Helper()
	if local.PromptTurnRunRegistryRetentionPurgeAuditExportMode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export" ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportReady ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportSkeleton ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportAllowed ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportMethodCallable ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportEvaluatesPurgeAuditTrail ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportPurgeAuditTrailReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportSwitchEnabled ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportKillSwitchDisengaged ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportPolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportEnvelopeReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportBoundaryReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportRecordReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportRedactionReady ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportRemoteEndpointClosed ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportNoStorePolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportBlockedReasonCount != 7 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportCheckCount != 52 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportSummaryCount != 1 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportCallsAdapter ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportConsumesAdapterResult ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportStartsRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportPassesControl ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportCallsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportCallsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportStartsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportStartsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportFlushesPendingResponse ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportCompletesPrompt ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportDispatchesClientResponse ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportClosesRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportCleansRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportAppliesRetention ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportDeletesExpiredEntries ||
		local.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportContent ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportPayload {
		t.Fatalf("unexpected session update prompt turn run registry retention purge audit export meta: %#v", local)
	}
}

func assertSessionUpdatePromptTurnRunRegistryRetentionPurgeAuditExportReviewBlocked(t *testing.T, local SessionUpdateLocalMeta) {
	t.Helper()
	if local.PromptTurnRunRegistryRetentionPurgeAuditExportReviewMode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export_review" ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportReviewReady ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportReviewSkeleton ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportReviewAllowed ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportReviewMethodCallable ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportReviewEvaluatesPurgeAuditExport ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportReviewPurgeAuditExportReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportReviewSwitchEnabled ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportReviewKillSwitchDisengaged ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportReviewPolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportReviewEnvelopeReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportReviewBoundaryReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportReviewRecordReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportReviewRedactionReady ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportReviewRemoteEndpointClosed ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportReviewNoStorePolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportReviewBlockedReasonCount != 7 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportReviewCheckCount != 53 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportReviewSummaryCount != 1 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportReviewCallsAdapter ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportReviewConsumesAdapterResult ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportReviewStartsRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportReviewPassesControl ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportReviewCallsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportReviewCallsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportReviewStartsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportReviewStartsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportReviewFlushesPendingResponse ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportReviewCompletesPrompt ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportReviewDispatchesClientResponse ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportReviewClosesRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportReviewCleansRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportReviewAppliesRetention ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportReviewDeletesExpiredEntries ||
		local.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportReviewContent ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportReviewPayload {
		t.Fatalf("unexpected session update prompt turn run registry retention purge audit export review meta: %#v", local)
	}
}

func assertSessionUpdatePromptTurnRunRegistryRetentionPurgeAuditExportPublishBlocked(t *testing.T, local SessionUpdateLocalMeta) {
	t.Helper()
	if local.PromptTurnRunRegistryRetentionPurgeAuditExportPublishMode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export_publish" ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportPublishReady ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportPublishSkeleton ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportPublishAllowed ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportPublishMethodCallable ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportPublishEvaluatesPurgeAuditExportReview ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportPublishPurgeAuditExportReviewReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportPublishSwitchEnabled ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportPublishKillSwitchDisengaged ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportPublishPolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportPublishEnvelopeReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportPublishBoundaryReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportPublishRecordReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportPublishRedactionReady ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportPublishRemoteEndpointClosed ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportPublishNoStorePolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportPublishBlockedReasonCount != 7 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportPublishCheckCount != 54 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportPublishSummaryCount != 1 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportPublishCallsAdapter ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportPublishConsumesAdapterResult ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportPublishStartsRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportPublishPassesControl ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportPublishCallsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportPublishCallsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportPublishStartsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportPublishStartsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportPublishFlushesPendingResponse ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportPublishCompletesPrompt ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportPublishDispatchesClientResponse ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportPublishClosesRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportPublishCleansRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportPublishAppliesRetention ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportPublishDeletesExpiredEntries ||
		local.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportPublishContent ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportPublishPayload {
		t.Fatalf("unexpected session update prompt turn run registry retention purge audit export publish meta: %#v", local)
	}
}

func assertSessionUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchiveBlocked(t *testing.T, local SessionUpdateLocalMeta) {
	t.Helper()
	if local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveMode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export_archive" ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReady ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveSkeleton ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveAllowed ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveMethodCallable ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveEvaluatesPurgeAuditExportPublish ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePurgeAuditExportPublishReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveSwitchEnabled ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveKillSwitchDisengaged ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveEnvelopeReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveBoundaryReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveRecordReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveRedactionReady ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveRemoteEndpointClosed ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveNoStorePolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveBlockedReasonCount != 7 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveCheckCount != 55 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveSummaryCount != 1 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveCallsAdapter ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveConsumesAdapterResult ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveStartsRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePassesControl ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveCallsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveCallsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveStartsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveStartsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveFlushesPendingResponse ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveCompletesPrompt ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveDispatchesClientResponse ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveClosesRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveCleansRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveAppliesRetention ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveDeletesExpiredEntries ||
		local.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchiveContent ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePayload {
		t.Fatalf("unexpected session update prompt turn run registry retention purge audit export archive meta: %#v", local)
	}
}

func assertSessionUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewBlocked(t *testing.T, local SessionUpdateLocalMeta) {
	t.Helper()
	if local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewMode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export_archive_review" ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewReady ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewSkeleton ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewAllowed ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewMethodCallable ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewEvaluatesPurgeAuditExportArchive ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewPurgeAuditExportArchiveReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewSwitchEnabled ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewKillSwitchDisengaged ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewPolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewEnvelopeReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewBoundaryReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewRecordReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewRedactionReady ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewRemoteEndpointClosed ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewNoStorePolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewBlockedReasonCount != 7 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewCheckCount != 56 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewSummaryCount != 1 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewCallsAdapter ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewConsumesAdapterResult ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewStartsRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewPassesControl ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewCallsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewCallsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewStartsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewStartsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewFlushesPendingResponse ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewCompletesPrompt ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewDispatchesClientResponse ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewClosesRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewCleansRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewAppliesRetention ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewDeletesExpiredEntries ||
		local.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewContent ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewPayload {
		t.Fatalf("unexpected session update prompt turn run registry retention purge audit export archive review meta: %#v", local)
	}
}

func assertSessionUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishBlocked(t *testing.T, local SessionUpdateLocalMeta) {
	t.Helper()
	if local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishMode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export_archive_publish" ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReady ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishSkeleton ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishAllowed ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishMethodCallable ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishEvaluatesPurgeAuditExportArchiveReview ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishPurgeAuditExportArchiveReviewReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishSwitchEnabled ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishKillSwitchDisengaged ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishPolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishEnvelopeReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishBoundaryReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishRecordReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishRedactionReady ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishRemoteEndpointClosed ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishNoStorePolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishBlockedReasonCount != 7 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishCheckCount != 57 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishSummaryCount != 1 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishCallsAdapter ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishConsumesAdapterResult ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishStartsRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishPassesControl ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishCallsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishCallsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishStartsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishStartsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishFlushesPendingResponse ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishCompletesPrompt ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishDispatchesClientResponse ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishClosesRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishCleansRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishAppliesRetention ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishDeletesExpiredEntries ||
		local.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishContent ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishPayload {
		t.Fatalf("unexpected session update prompt turn run registry retention purge audit export archive publish meta: %#v", local)
	}
}

func assertSessionUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewBlocked(t *testing.T, local SessionUpdateLocalMeta) {
	t.Helper()
	if local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewMode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review" ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewReady ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewSkeleton ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewAllowed ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewMethodCallable ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewEvaluatesPurgeAuditExportArchivePublish ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewPurgeAuditExportArchivePublishReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewSwitchEnabled ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewKillSwitchDisengaged ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewPolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewEnvelopeReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewBoundaryReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewRecordReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewRedactionReady ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewRemoteEndpointClosed ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewNoStorePolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewBlockedReasonCount != 7 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewCheckCount != 58 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewSummaryCount != 1 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewCallsAdapter ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewConsumesAdapterResult ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewStartsRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewPassesControl ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewCallsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewCallsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewStartsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewStartsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFlushesPendingResponse ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewCompletesPrompt ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewDispatchesClientResponse ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewClosesRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewCleansRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewAppliesRetention ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewDeletesExpiredEntries ||
		local.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewContent ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewPayload {
		t.Fatalf("unexpected session update prompt turn run registry retention purge audit export archive publish review meta: %#v", local)
	}
}

func assertSessionUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeBlocked(t *testing.T, local SessionUpdateLocalMeta) {
	t.Helper()
	if local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeMode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize" ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeReady ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeSkeleton ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeAllowed ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeMethodCallable ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeEvaluatesPurgeAuditExportArchivePublishReview ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizePurgeAuditExportArchivePublishReviewReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeSwitchEnabled ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeKillSwitchDisengaged ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizePolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeEnvelopeReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeBoundaryReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeRecordReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeRedactionReady ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeRemoteEndpointClosed ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeNoStorePolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeBlockedReasonCount != 7 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeCheckCount != 59 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeSummaryCount != 1 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeCallsAdapter ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeConsumesAdapterResult ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeStartsRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizePassesControl ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeCallsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeCallsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeStartsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeStartsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeFlushesPendingResponse ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeCompletesPrompt ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeDispatchesClientResponse ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeClosesRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeCleansRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeAppliesRetention ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeDeletesExpiredEntries ||
		local.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeContent ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizePayload {
		t.Fatalf("unexpected session update prompt turn run registry retention purge audit export archive publish review finalize meta: %#v", local)
	}
}

func assertSessionUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalBlocked(t *testing.T, local SessionUpdateLocalMeta) {
	t.Helper()
	if local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalMode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval" ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReady ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalSkeleton ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalAllowed ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalMethodCallable ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalEvaluatesPurgeAuditExportArchivePublishReviewFinalize ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalPurgeAuditExportArchivePublishReviewFinalizeReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalSwitchEnabled ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalKillSwitchDisengaged ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalPolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalEnvelopeReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalBoundaryReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalRecordReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalRedactionReady ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalRemoteEndpointClosed ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalNoStorePolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalBlockedReasonCount != 7 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalCheckCount != 60 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalSummaryCount != 1 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalCallsAdapter ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalConsumesAdapterResult ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalStartsRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalPassesControl ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalCallsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalCallsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalStartsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalStartsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalFlushesPendingResponse ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalCompletesPrompt ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalDispatchesClientResponse ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalClosesRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalCleansRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalAppliesRetention ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalDeletesExpiredEntries ||
		local.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalContent ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalPayload {
		t.Fatalf("unexpected session update prompt turn run registry retention purge audit export archive publish review finalize approval meta: %#v", local)
	}
}

func assertSessionUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewBlocked(t *testing.T, local SessionUpdateLocalMeta) {
	t.Helper()
	if local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewMode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review" ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewReady ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewSkeleton ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewAllowed ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewMethodCallable ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewEvaluatesPurgeAuditExportArchivePublishReviewFinalizeApproval ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewPurgeAuditExportArchivePublishReviewFinalizeApprovalReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewSwitchEnabled ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewKillSwitchDisengaged ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewPolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewEnvelopeReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewBoundaryReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewRecordReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewRedactionReady ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewRemoteEndpointClosed ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewNoStorePolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewBlockedReasonCount != 7 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewCheckCount != 61 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewSummaryCount != 1 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewCallsAdapter ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewConsumesAdapterResult ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewStartsRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewPassesControl ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewCallsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewCallsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewStartsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewStartsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFlushesPendingResponse ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewCompletesPrompt ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewDispatchesClientResponse ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewClosesRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewCleansRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewAppliesRetention ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewDeletesExpiredEntries ||
		local.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewContent ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewPayload {
		t.Fatalf("unexpected session update prompt turn run registry retention purge audit export archive publish review finalize approval review meta: %#v", local)
	}
}

func assertSessionUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalBlocked(t *testing.T, local SessionUpdateLocalMeta) {
	t.Helper()
	if local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalMode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final" ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalReady ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalSkeleton ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalAllowed ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalMethodCallable ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalEvaluatesPurgeAuditExportArchivePublishReviewFinalizeApprovalReview ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalSwitchEnabled ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalKillSwitchDisengaged ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalPolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalEnvelopeReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalBoundaryReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalRecordReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalRedactionReady ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalRemoteEndpointClosed ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalNoStorePolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalBlockedReasonCount != 7 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalCheckCount != 62 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalSummaryCount != 1 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalCallsAdapter ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalConsumesAdapterResult ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalStartsRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalPassesControl ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalCallsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalCallsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalStartsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalStartsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFlushesPendingResponse ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalCompletesPrompt ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalDispatchesClientResponse ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalClosesRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalCleansRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalAppliesRetention ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalDeletesExpiredEntries ||
		local.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalContent ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalPayload {
		t.Fatalf("unexpected session update prompt turn run registry retention purge audit export archive publish review finalize approval review final meta: %#v", local)
	}
}

func assertSessionUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpBlocked(t *testing.T, local SessionUpdateLocalMeta) {
	t.Helper()
	if local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpMode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up" ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpReady ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpSkeleton ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpAllowed ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpMethodCallable ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpEvaluatesPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinal ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpSwitchEnabled ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpKillSwitchDisengaged ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpPolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpEnvelopeReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpBoundaryReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpRecordReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpRedactionReady ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpRemoteEndpointClosed ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpNoStorePolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpBlockedReasonCount != 7 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpCheckCount != 63 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpSummaryCount != 1 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpCallsAdapter ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpConsumesAdapterResult ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpStartsRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpPassesControl ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpCallsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpCallsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpStartsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpStartsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpFlushesPendingResponse ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpCompletesPrompt ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpDispatchesClientResponse ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpClosesRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpCleansRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpAppliesRetention ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpDeletesExpiredEntries ||
		local.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContent ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpPayload {
		t.Fatalf("unexpected session update prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up meta: %#v", local)
	}
}

func assertSessionUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationBlocked(t *testing.T, local SessionUpdateLocalMeta) {
	t.Helper()
	if local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationMode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation" ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationReady ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationSkeleton ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationAllowed ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationMethodCallable ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationEvaluatesPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUp ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationSwitchEnabled ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationKillSwitchDisengaged ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationPolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationEnvelopeReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationBoundaryReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationRecordReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationRedactionReady ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationRemoteEndpointClosed ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationNoStorePolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationBlockedReasonCount != 7 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationCheckCount != 64 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationSummaryCount != 1 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationCallsAdapter ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationConsumesAdapterResult ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationStartsRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationPassesControl ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationCallsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationCallsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationStartsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationStartsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFlushesPendingResponse ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationCompletesPrompt ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationDispatchesClientResponse ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationClosesRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationCleansRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationAppliesRetention ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationDeletesExpiredEntries ||
		local.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationContent ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationPayload {
		t.Fatalf("unexpected session update prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation meta: %#v", local)
	}
}

func assertSessionUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpBlocked(t *testing.T, local SessionUpdateLocalMeta) {
	t.Helper()
	if local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpMode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up" ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpReady ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpSkeleton ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpAllowed ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpMethodCallable ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpEvaluatesPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuation ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpSwitchEnabled ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpKillSwitchDisengaged ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpPolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpEnvelopeReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpBoundaryReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpRecordReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpRedactionReady ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpRemoteEndpointClosed ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpNoStorePolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpBlockedReasonCount != 7 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpCheckCount != 65 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpSummaryCount != 1 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpCallsAdapter ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpConsumesAdapterResult ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpStartsRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpPassesControl ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpCallsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpCallsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpStartsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpStartsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFlushesPendingResponse ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpCompletesPrompt ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpDispatchesClientResponse ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpClosesRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpCleansRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpAppliesRetention ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpDeletesExpiredEntries ||
		local.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpContent ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpPayload {
		t.Fatalf("unexpected session update prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up meta: %#v", local)
	}
}

func assertSessionUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalBlocked(t *testing.T, local SessionUpdateLocalMeta) {
	t.Helper()
	if local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalMode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final" ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReady ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalSkeleton ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalAllowed ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalMethodCallable ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalEvaluatesPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUp ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalSwitchEnabled ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalKillSwitchDisengaged ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalPolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalEnvelopeReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalBoundaryReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalRecordReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalRedactionReady ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalRemoteEndpointClosed ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalNoStorePolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalBlockedReasonCount != 7 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalCheckCount != 66 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalSummaryCount != 1 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalCallsAdapter ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalConsumesAdapterResult ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalStartsRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalPassesControl ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalCallsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalCallsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalStartsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalStartsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalFlushesPendingResponse ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalCompletesPrompt ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalDispatchesClientResponse ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalClosesRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalCleansRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalAppliesRetention ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalDeletesExpiredEntries ||
		local.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalContent ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalPayload {
		t.Fatalf("unexpected session update prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final meta: %#v", local)
	}
}

func assertSessionUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewBlocked(t *testing.T, local SessionUpdateLocalMeta) {
	t.Helper()
	if local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewMode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review" ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewReady ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewSkeleton ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewAllowed ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewMethodCallable ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewEvaluatesPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinal ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewSwitchEnabled ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewKillSwitchDisengaged ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewPolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewEnvelopeReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewBoundaryReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewRecordReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewRedactionReady ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewRemoteEndpointClosed ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewNoStorePolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewBlockedReasonCount != 7 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewCheckCount != 67 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewSummaryCount != 1 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewCallsAdapter ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewConsumesAdapterResult ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewStartsRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewPassesControl ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewCallsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewCallsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewStartsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewStartsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFlushesPendingResponse ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewCompletesPrompt ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewDispatchesClientResponse ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewClosesRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewCleansRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewAppliesRetention ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewDeletesExpiredEntries ||
		local.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewContent ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewPayload {
		t.Fatalf("unexpected session update prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review meta: %#v", local)
	}
}

func assertSessionUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpBlocked(t *testing.T, local SessionUpdateLocalMeta) {
	t.Helper()
	if local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpMode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up" ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpReady ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpSkeleton ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpAllowed ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpMethodCallable ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpEvaluatesPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReview ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpSwitchEnabled ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpKillSwitchDisengaged ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpPolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpEnvelopeReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpBoundaryReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpRecordReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpRedactionReady ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpRemoteEndpointClosed ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpNoStorePolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpBlockedReasonCount != 7 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpCheckCount != 68 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpSummaryCount != 1 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpCallsAdapter ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpConsumesAdapterResult ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpStartsRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpPassesControl ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpCallsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpCallsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpStartsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpStartsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFlushesPendingResponse ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpCompletesPrompt ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpDispatchesClientResponse ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpClosesRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpCleansRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpAppliesRetention ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpDeletesExpiredEntries ||
		local.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpContent ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpPayload {
		t.Fatalf("unexpected session update prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up meta: %#v", local)
	}
}

func assertSessionUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalBlocked(t *testing.T, local SessionUpdateLocalMeta) {
	t.Helper()
	if local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalMode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final" ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalReady ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalSkeleton ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalAllowed ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalMethodCallable ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalEvaluatesPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUp ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalSwitchEnabled ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalKillSwitchDisengaged ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalPolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalEnvelopeReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalBoundaryReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalRecordReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalRedactionReady ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalRemoteEndpointClosed ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalNoStorePolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalBlockedReasonCount != 7 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalCheckCount != 69 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalSummaryCount != 1 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalCallsAdapter ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalConsumesAdapterResult ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalStartsRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalPassesControl ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalCallsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalCallsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalStartsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalStartsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFlushesPendingResponse ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalCompletesPrompt ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalDispatchesClientResponse ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalClosesRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalCleansRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalAppliesRetention ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalDeletesExpiredEntries ||
		local.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalContent ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalPayload {
		t.Fatalf("unexpected session update prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final meta: %#v", local)
	}
}
func assertSessionUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpBlocked(t *testing.T, local SessionUpdateLocalMeta) {
	t.Helper()
	if local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpMode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up" ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpReady ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpSkeleton ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpAllowed ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpMethodCallable ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpEvaluatesPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinal ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpSwitchEnabled ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpKillSwitchDisengaged ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpPolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpEnvelopeReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpBoundaryReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpRecordReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpRedactionReady ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpRemoteEndpointClosed ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpNoStorePolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpBlockedReasonCount != 7 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpCheckCount != 70 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpSummaryCount != 1 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpCallsAdapter ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpConsumesAdapterResult ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpStartsRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpPassesControl ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpCallsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpCallsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpStartsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpStartsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFlushesPendingResponse ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpCompletesPrompt ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpDispatchesClientResponse ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpClosesRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpCleansRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpAppliesRetention ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpDeletesExpiredEntries ||
		local.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpContent ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpPayload {
		t.Fatalf("unexpected session update prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up meta: %#v", local)
	}
}
func assertSessionUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalBlocked(t *testing.T, local SessionUpdateLocalMeta) {
	t.Helper()
	if local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalMode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final" ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalReady ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalSkeleton ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalAllowed ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalMethodCallable ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalEvaluatesPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUp ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalSwitchEnabled ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalKillSwitchDisengaged ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalPolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalEnvelopeReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalBoundaryReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalRecordReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalRedactionReady ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalRemoteEndpointClosed ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalNoStorePolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalBlockedReasonCount != 7 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalCheckCount != 71 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalSummaryCount != 1 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalCallsAdapter ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalConsumesAdapterResult ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalStartsRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalPassesControl ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalCallsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalCallsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalStartsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalStartsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFlushesPendingResponse ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalCompletesPrompt ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalDispatchesClientResponse ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalClosesRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalCleansRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalAppliesRetention ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalDeletesExpiredEntries ||
		local.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalContent ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalPayload {
		t.Fatalf("unexpected session update prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final meta: %#v", local)
	}
}

func assertSessionUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpBlocked(t *testing.T, local SessionUpdateLocalMeta) {
	t.Helper()
	if local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpMode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up" ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpReady ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpSkeleton ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpAllowed ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpMethodCallable ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpEvaluatesPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinal ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpSwitchEnabled ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpKillSwitchDisengaged ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpPolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpEnvelopeReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpBoundaryReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpRecordReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpRedactionReady ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpRemoteEndpointClosed ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpNoStorePolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpBlockedReasonCount != 7 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpCheckCount != 72 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpSummaryCount != 1 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpCallsAdapter ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpConsumesAdapterResult ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpStartsRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpPassesControl ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpCallsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpCallsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpStartsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpStartsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFlushesPendingResponse ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpCompletesPrompt ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpDispatchesClientResponse ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpClosesRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpCleansRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpAppliesRetention ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpDeletesExpiredEntries ||
		local.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpContent ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpPayload {
		t.Fatalf("unexpected session update prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final meta: %#v", local)
	}
}

func assertSessionUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalBlocked(t *testing.T, local SessionUpdateLocalMeta) {
	t.Helper()
	if local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalMode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final" ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalReady ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalSkeleton ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalAllowed ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalMethodCallable ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalEvaluatesPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinal ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalSwitchEnabled ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalKillSwitchDisengaged ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalPolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalEnvelopeReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalBoundaryReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalRecordReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalRedactionReady ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalRemoteEndpointClosed ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalNoStorePolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalBlockedReasonCount != 7 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalCheckCount != 73 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalSummaryCount != 1 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalCallsAdapter ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalConsumesAdapterResult ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalStartsRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalPassesControl ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalCallsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalCallsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalStartsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalStartsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFlushesPendingResponse ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalCompletesPrompt ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalDispatchesClientResponse ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalClosesRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalCleansRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalAppliesRetention ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalDeletesExpiredEntries ||
		local.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalContent ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalPayload {
		t.Fatalf("unexpected session update prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final follow-up meta: %#v", local)
	}
}

func assertSessionUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpBlocked(t *testing.T, local SessionUpdateLocalMeta) {
	t.Helper()
	if local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpMode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_follow_up" ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpReady ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpSkeleton ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpAllowed ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpMethodCallable ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpEvaluatesPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinal ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpSwitchEnabled ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpKillSwitchDisengaged ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpPolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpEnvelopeReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpBoundaryReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpRecordReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpRedactionReady ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpRemoteEndpointClosed ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpNoStorePolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpBlockedReasonCount != 7 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpCheckCount != 74 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpSummaryCount != 1 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpCallsAdapter ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpConsumesAdapterResult ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpStartsRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpPassesControl ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpCallsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpCallsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpStartsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpStartsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFlushesPendingResponse ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpCompletesPrompt ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpDispatchesClientResponse ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpClosesRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpCleansRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpAppliesRetention ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpDeletesExpiredEntries ||
		local.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpContent ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpPayload {
		t.Fatalf("unexpected session update prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final follow-up final meta: %#v", local)
	}
}
func assertSessionUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalBlocked(t *testing.T, local SessionUpdateLocalMeta) {
	t.Helper()
	if local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalMode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_follow_up_final" ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalReady ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalSkeleton ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalAllowed ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalMethodCallable ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalEvaluatesPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUp ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalSwitchEnabled ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalKillSwitchDisengaged ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalPolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalEnvelopeReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalBoundaryReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalRecordReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalRedactionReady ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalRemoteEndpointClosed ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalNoStorePolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalBlockedReasonCount != 7 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalCheckCount != 75 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalSummaryCount != 1 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalCallsAdapter ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalConsumesAdapterResult ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalStartsRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalPassesControl ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalCallsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalCallsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalStartsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalStartsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFlushesPendingResponse ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalCompletesPrompt ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalDispatchesClientResponse ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalClosesRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalCleansRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalAppliesRetention ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalDeletesExpiredEntries ||
		local.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalContent ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalPayload {
		t.Fatalf("unexpected session update prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final follow-up final meta: %#v", local)
	}
}

func assertSessionUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpBlocked(t *testing.T, local SessionUpdateLocalMeta) {
	t.Helper()
	if local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpMode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_follow_up_final_follow_up" ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpReady ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpSkeleton ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpAllowed ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpMethodCallable ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpEvaluatesPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinal ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpSwitchEnabled ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpKillSwitchDisengaged ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpPolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpEnvelopeReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpBoundaryReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpRecordReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpRedactionReady ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpRemoteEndpointClosed ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpNoStorePolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpBlockedReasonCount != 7 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpCheckCount != 76 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpSummaryCount != 1 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpCallsAdapter ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpConsumesAdapterResult ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpStartsRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpPassesControl ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpCallsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpCallsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpStartsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpStartsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFlushesPendingResponse ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpCompletesPrompt ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpDispatchesClientResponse ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpClosesRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpCleansRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpAppliesRetention ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpDeletesExpiredEntries ||
		local.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpContent ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpPayload {
		t.Fatalf("unexpected session update prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final follow-up final meta: %#v", local)
	}
}
func assertSessionUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalBlocked(t *testing.T, local SessionUpdateLocalMeta) {
	t.Helper()
	if local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalMode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_follow_up_final_follow_up_final" ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalReady ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalSkeleton ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalAllowed ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalMethodCallable ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalEvaluatesPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinal ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalSwitchEnabled ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalKillSwitchDisengaged ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalPolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalEnvelopeReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalBoundaryReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalRecordReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalRedactionReady ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalRemoteEndpointClosed ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalNoStorePolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalBlockedReasonCount != 7 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalCheckCount != 77 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalSummaryCount != 1 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalCallsAdapter ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalConsumesAdapterResult ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalStartsRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalPassesControl ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalCallsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalCallsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalStartsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalStartsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFlushesPendingResponse ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalCompletesPrompt ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalDispatchesClientResponse ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalClosesRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalCleansRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalAppliesRetention ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalDeletesExpiredEntries ||
		local.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalContent ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalPayload {
		t.Fatalf("unexpected session update prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final follow-up final meta: %#v", local)
	}
}
func assertSessionUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpBlocked(t *testing.T, local SessionUpdateLocalMeta) {
	t.Helper()
	if local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpMode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_follow_up_final_follow_up_final_follow_up" ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpReady ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpSkeleton ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpAllowed ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpMethodCallable ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpEvaluatesPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUp ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpSwitchEnabled ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpKillSwitchDisengaged ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpPolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpEnvelopeReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpBoundaryReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpRecordReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpRedactionReady ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpRemoteEndpointClosed ||
		!local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpNoStorePolicyReady ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpBlockedReasonCount != 7 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpCheckCount != 78 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpSummaryCount != 1 ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpCallsAdapter ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpConsumesAdapterResult ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpStartsRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpPassesControl ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpCallsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpCallsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpStartsModelRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpStartsToolRunner ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFlushesPendingResponse ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpCompletesPrompt ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpDispatchesClientResponse ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpClosesRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpCleansRunRegistry ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpAppliesRetention ||
		local.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpDeletesExpiredEntries ||
		local.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpContent ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpPayload {
		t.Fatalf("unexpected session update prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final follow-up final meta: %#v", local)
	}
}

func decodePromptResponse(t *testing.T, result any) PromptResponse {
	t.Helper()
	data, err := json.Marshal(result)
	if err != nil {
		t.Fatalf("marshal prompt response: %v", err)
	}
	var got PromptResponse
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("decode prompt response: %v", err)
	}
	return got
}

func decodeSessionUpdateNotification(t *testing.T, data []byte) SessionUpdateNotification {
	t.Helper()
	var got SessionUpdateNotification
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("decode session/update notification: %v\n%s", err, string(data))
	}
	return got
}
