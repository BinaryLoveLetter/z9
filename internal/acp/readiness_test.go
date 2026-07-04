package acp

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
)

func TestSessionLoadResumeStayUnadvertisedAndMethodNotFound(t *testing.T) {
	srv := NewServer("test")
	sessionID := createSessionForTest(t, srv)
	for _, method := range []string{MethodSessionLoad, MethodSessionResume} {
		request, err := json.Marshal(map[string]any{
			"jsonrpc": "2.0",
			"id":      method + "-request",
			"method":  method,
			"params": map[string]any{
				"sessionId": sessionID,
				"message":   "do not echo sk-testsecret123456789",
			},
		})
		if err != nil {
			t.Fatalf("marshal %s request: %v", method, err)
		}
		resp, ok := srv.HandleLine(request)
		if !ok {
			t.Fatalf("expected %s method-not-found response", method)
		}
		if resp.Error == nil || resp.Error.Code != ErrorMethodNotFound {
			t.Fatalf("%s error = %#v, want method not found", method, resp.Error)
		}
		data, err := json.Marshal(resp)
		if err != nil {
			t.Fatalf("marshal %s response: %v", method, err)
		}
		if strings.Contains(string(data), "sk-testsecret123456789") {
			t.Fatalf("%s response leaked request payload: %s", method, string(data))
		}
		if srv.sessionCount() != 1 {
			t.Fatalf("session count after %s = %d, want 1", method, srv.sessionCount())
		}

		notification, err := json.Marshal(map[string]any{
			"jsonrpc": "2.0",
			"method":  method,
			"params": map[string]any{
				"sessionId": "missing-session",
			},
		})
		if err != nil {
			t.Fatalf("marshal %s notification: %v", method, err)
		}
		if _, ok := srv.HandleLine(notification); ok {
			t.Fatalf("%s notification should not produce a response", method)
		}
		if srv.sessionCount() != 1 {
			t.Fatalf("session count after %s notification = %d, want 1", method, srv.sessionCount())
		}
	}
}

func TestACPSessionLoadResumeReadinessReportsBlockedBoundary(t *testing.T) {
	report := NewACPSessionLoadResumeReadiness().Evaluate(ACPSessionLoadResumeReadinessRequest{
		SessionID: "session-sk-testsecret123456789",
		CWD:       filepath.Join(t.TempDir(), "workspace"),
		Source:    MethodSessionLoad,
	})
	if report.Mode != "non_executing_session_load_resume_readiness" ||
		report.Readiness != "load_resume_blocked" ||
		!report.Ready ||
		report.SafeSummary != "session load/resume readiness fixture blocked" ||
		!report.SessionLoadResumeReadinessReady ||
		!report.SessionLoadResumeReadinessSkeleton ||
		!report.SessionLoadEvaluatesReplayUpdate ||
		!report.SessionLoadEvaluatesMetadataRestore ||
		!report.SessionLoadEvaluatesMessageBodyLeakCheck ||
		!report.SessionResumeEvaluatesStateMachine ||
		report.SessionLoadCapabilityReady ||
		report.SessionResumeCapabilityReady ||
		report.LoadSessionCapabilityDeclared ||
		report.ResumeSessionCapabilityDeclared ||
		report.SessionLoadMethodCallable ||
		report.SessionResumeMethodCallable ||
		report.SessionLoadAllowed ||
		report.SessionResumeAllowed ||
		report.RevertPlanReady ||
		report.ReplayConversationUpdateReady ||
		report.SessionMetadataRestoreReady ||
		report.MessageBodyLeakCheckReady ||
		report.ResumeStateMachineReady ||
		report.SessionLoadReplaysConversation ||
		!report.SessionResumeSkipsHistoryReplay ||
		report.SessionLoadResumeBlockedReasonCount != 7 ||
		report.SessionLoadResumeCheckCount != 10 ||
		report.SessionLoadResumeSummaryCount != 1 {
		t.Fatalf("unexpected blocked session load/resume readiness report: %#v", report)
	}
	if report.ReadsDatabase ||
		report.ConnectsMCPServers ||
		report.AdditionalDirectoriesSupported ||
		report.RestoresRemoteState ||
		report.ReplaysConversationHistory ||
		report.ResumesSessionContext ||
		report.EmitsSessionLoadContent ||
		report.EmitsSessionResumeContent ||
		report.ExecutesPrompt ||
		report.ExecutesTools ||
		report.WritesFiles ||
		report.StoresPromptContent ||
		report.StoresMessageBody ||
		report.StoresEventData ||
		report.StoresAuditInput ||
		report.StoresSessionLoadPayload ||
		report.StoresSessionResumePayload ||
		report.StoresConversationReplayPayload ||
		report.StoresSessionMetadataPayload ||
		report.StoresRawInput ||
		report.StoresRawOutput ||
		report.StoresToolOutput ||
		report.StoresUsageCost ||
		report.StoresDiffContent ||
		report.StoresFileContent ||
		report.StoresStdoutStderr {
		t.Fatalf("session load/resume readiness must stay no-read/no-store/no-execute: %#v", report)
	}
	blockedReasons := strings.Join(report.BlockedReasons, ",")
	for _, reason := range []string{
		"session_load_capability_not_declared",
		"session_resume_capability_not_declared",
		"session_load_revert_plan_not_ready",
		"session_load_replay_update_not_ready",
		"session_load_metadata_restore_not_ready",
		"session_load_message_body_leak_check_not_ready",
		"session_resume_state_machine_not_ready",
	} {
		if !strings.Contains(blockedReasons, reason) {
			t.Fatalf("session load/resume report missing blocked reason %q: %#v", reason, report.BlockedReasons)
		}
	}
	checks := map[string]ACPSessionLoadResumeReadinessCheck{}
	for _, check := range report.ReadinessChecks {
		checks[check.Condition] = check
	}
	for _, condition := range []string{"load_session_capability", "resume_session_capability", "revert_plan", "replay_conversation_update", "session_metadata_restore", "message_body_leak_check", "resume_state_machine", "remote_restore_switch", "mcp_reconnect_switch", "additional_directories_switch"} {
		if _, ok := checks[condition]; !ok {
			t.Fatalf("missing readiness check %q: %#v", condition, report.ReadinessChecks)
		}
	}
	if !checks["load_session_capability"].BlocksLoad || checks["load_session_capability"].BlocksResume {
		t.Fatalf("load capability check should only block load: %#v", checks["load_session_capability"])
	}
	if checks["resume_session_capability"].BlocksLoad || !checks["resume_session_capability"].BlocksResume {
		t.Fatalf("resume capability check should only block resume: %#v", checks["resume_session_capability"])
	}
	data, err := json.Marshal(report)
	if err != nil {
		t.Fatalf("marshal session load/resume report: %v", err)
	}
	for _, forbidden := range []string{"sk-testsecret123456789", "rawInput", "rawOutput", "toolOutput"} {
		if strings.Contains(string(data), forbidden) {
			t.Fatalf("session load/resume report leaked forbidden content %q: %s", forbidden, string(data))
		}
	}

	readyReport := NewACPSessionLoadResumeReadiness().Evaluate(ACPSessionLoadResumeReadinessRequest{
		SessionID:                       "safe-session",
		Source:                          MethodSessionResume,
		LoadSessionCapabilityDeclared:   true,
		ResumeSessionCapabilityDeclared: true,
		RevertPlanReady:                 true,
		ReplayConversationUpdateReady:   true,
		SessionMetadataRestoreReady:     true,
		MessageBodyLeakCheckReady:       true,
		ResumeStateMachineReady:         true,
		RemoteRestoreEnabled:            false,
		MCPReconnectEnabled:             false,
		AdditionalDirectoriesEnabled:    false,
	})
	if readyReport.Readiness != "load_resume_ready" ||
		readyReport.SessionLoadResumeBlockedReasonCount != 0 ||
		len(readyReport.BlockedReasons) != 0 ||
		!readyReport.SessionLoadCapabilityReady ||
		!readyReport.SessionResumeCapabilityReady ||
		!readyReport.SessionLoadAllowed ||
		!readyReport.SessionResumeAllowed ||
		readyReport.SessionLoadMethodCallable ||
		readyReport.SessionResumeMethodCallable ||
		!readyReport.SessionLoadReplaysConversation ||
		!readyReport.SessionResumeSkipsHistoryReplay ||
		!readyReport.ReplaysConversationHistory ||
		!readyReport.ResumesSessionContext ||
		readyReport.ReadsDatabase ||
		readyReport.ConnectsMCPServers ||
		readyReport.RestoresRemoteState ||
		readyReport.StoresMessageBody {
		t.Fatalf("unexpected ready session load/resume readiness report: %#v", readyReport)
	}

	remoteBlocked := NewACPSessionLoadResumeReadiness().Evaluate(ACPSessionLoadResumeReadinessRequest{
		LoadSessionCapabilityDeclared:   true,
		ResumeSessionCapabilityDeclared: true,
		RevertPlanReady:                 true,
		ReplayConversationUpdateReady:   true,
		SessionMetadataRestoreReady:     true,
		MessageBodyLeakCheckReady:       true,
		ResumeStateMachineReady:         true,
		RemoteRestoreEnabled:            true,
	})
	if remoteBlocked.Readiness != "load_resume_blocked" ||
		!strings.Contains(strings.Join(remoteBlocked.BlockedReasons, ","), "session_load_remote_restore_enabled") ||
		remoteBlocked.RestoresRemoteState ||
		remoteBlocked.SessionLoadAllowed ||
		remoteBlocked.SessionResumeAllowed {
		t.Fatalf("remote restore must keep load/resume blocked: %#v", remoteBlocked)
	}

	srv := NewServer("test")
	if _, err := srv.NewSessionLoadResumeReadinessReport(ACPSessionLoadResumeReadinessRequest{SessionID: "missing-session"}); err == nil {
		t.Fatal("expected unknown session error")
	}
	sessionID := createSessionForTest(t, srv)
	serverReport, err := srv.NewSessionLoadResumeReadinessReport(ACPSessionLoadResumeReadinessRequest{SessionID: sessionID})
	if err != nil {
		t.Fatalf("NewSessionLoadResumeReadinessReport: %v", err)
	}
	if !serverReport.AdapterLocalSessionKnown || serverReport.SessionID != sessionID || serverReport.CWD == "" ||
		serverReport.SessionLoadCapabilityReady || serverReport.SessionResumeCapabilityReady ||
		serverReport.ReadsDatabase || serverReport.StoresMessageBody {
		t.Fatalf("unexpected server session load/resume readiness report: %#v", serverReport)
	}
}

func TestACPRemoteTransportReadinessReportsBlockedBoundary(t *testing.T) {
	report := NewACPRemoteTransportReadiness().Evaluate(ACPRemoteTransportReadinessRequest{
		Source: "remote-http-sk-testsecret123456789",
	})
	if report.Mode != "non_executing_remote_transport_readiness" ||
		report.Readiness != "remote_transport_blocked" ||
		!report.Ready ||
		report.SafeSummary != "remote transport readiness fixture blocked" ||
		!report.RemoteTransportReadinessReady ||
		!report.RemoteTransportReadinessSkeleton ||
		report.RemoteTransportRFDStable ||
		report.RemoteTransportAllowed ||
		report.RemoteTransportMethodCallable ||
		report.RemoteTransportEnabled ||
		report.HTTPTransportEnabled ||
		report.WebSocketTransportEnabled ||
		report.HTTPTransportReady ||
		report.WebSocketTransportReady ||
		report.RemoteAuthConfigured ||
		!report.RemoteAuthRequired ||
		report.RemoteNoUploadPolicyReady ||
		report.RemoteMethodAllowlistReady ||
		report.RemoteMetaCapabilityBoundaryReady ||
		report.RemoteConnectionHeaderBoundaryReady ||
		report.RemoteSessionHeaderBoundaryReady ||
		report.RemoteCookieAffinityBoundaryReady ||
		report.RemoteExternalAccountBoundaryReady ||
		report.RemoteTransportBlockedReasonCount != 10 ||
		report.RemoteTransportCheckCount != 13 ||
		report.RemoteTransportSummaryCount != 1 {
		t.Fatalf("unexpected blocked remote transport readiness report: %#v", report)
	}
	if report.RemoteEndpointPublished ||
		report.RemoteEndpointURLPublished ||
		report.OpensNetworkListener ||
		report.BindsNetworkAddress ||
		report.StartsHTTPServer ||
		report.StartsWebSocketServer ||
		report.UpgradesWebSocketConnections ||
		report.ServesSSEStreams ||
		report.AcceptsRemoteClient ||
		report.AcceptsUnauthenticatedRemoteClient ||
		report.AcceptsRemoteInitializeBeforeAuth ||
		report.RemoteWriteEnabled ||
		report.RemoteWrite ||
		report.RemoteUploadsEnabled ||
		report.ReadsDatabase ||
		report.ConnectsMCPServers ||
		report.RestoresRemoteState ||
		report.ExecutesPrompt ||
		report.ExecutesTools ||
		report.WritesFiles ||
		report.StoresPromptContent ||
		report.StoresMessageBody ||
		report.StoresEventData ||
		report.StoresAuditInput ||
		report.StoresRemoteTransportPayload ||
		report.StoresRemoteRequestPayload ||
		report.StoresRemoteResponsePayload ||
		report.StoresConnectionToken ||
		report.StoresAuthenticationSecret ||
		report.StoresRawInput ||
		report.StoresRawOutput ||
		report.StoresToolOutput ||
		report.StoresUsageCost ||
		report.StoresDiffContent ||
		report.StoresFileContent ||
		report.StoresStdoutStderr {
		t.Fatalf("remote transport readiness must stay no-network/no-store/no-execute: %#v", report)
	}
	blockedReasons := strings.Join(report.BlockedReasons, ",")
	for _, reason := range []string{
		"remote_transport_rfd_not_stable",
		"remote_transport_switch_disabled",
		"remote_transport_auth_not_configured",
		"remote_transport_no_upload_policy_not_ready",
		"remote_transport_method_allowlist_not_ready",
		"remote_transport_meta_capability_boundary_not_ready",
		"remote_transport_connection_header_boundary_not_ready",
		"remote_transport_session_header_boundary_not_ready",
		"remote_transport_cookie_affinity_not_ready",
		"remote_transport_external_account_boundary_not_ready",
	} {
		if !strings.Contains(blockedReasons, reason) {
			t.Fatalf("remote transport report missing blocked reason %q: %#v", reason, report.BlockedReasons)
		}
	}
	checks := map[string]ACPRemoteTransportReadinessCheck{}
	for _, check := range report.ReadinessChecks {
		checks[check.Condition] = check
	}
	for _, condition := range []string{"streamable_http_websocket_rfd", "http_websocket_transport_switch", "remote_auth", "no_upload_policy", "method_allowlist", "meta_capability_boundary", "connection_header_boundary", "session_header_boundary", "cookie_affinity_boundary", "external_account_boundary", "remote_endpoint_publication", "remote_write_switch", "remote_payload_storage"} {
		if _, ok := checks[condition]; !ok {
			t.Fatalf("missing remote transport readiness check %q: %#v", condition, report.ReadinessChecks)
		}
	}
	if !checks["remote_auth"].BlocksRemote || checks["remote_endpoint_publication"].BlocksRemote {
		t.Fatalf("unexpected remote transport check blocking state: %#v", checks)
	}
	data, err := json.Marshal(report)
	if err != nil {
		t.Fatalf("marshal remote transport report: %v", err)
	}
	for _, forbidden := range []string{"sk-testsecret123456789", "rawInput", "rawOutput", "toolOutput", "Bearer"} {
		if strings.Contains(string(data), forbidden) {
			t.Fatalf("remote transport report leaked forbidden content %q: %s", forbidden, string(data))
		}
	}

	readyReport := NewACPRemoteTransportReadiness().Evaluate(ACPRemoteTransportReadinessRequest{
		Source:                        "remote_transport_ready_probe",
		RemoteTransportRFDStable:      true,
		HTTPTransportEnabled:          true,
		WebSocketTransportEnabled:     true,
		RemoteAuthConfigured:          true,
		NoUploadPolicyReady:           true,
		MethodAllowlistReady:          true,
		MetaCapabilityBoundaryReady:   true,
		ConnectionHeaderBoundaryReady: true,
		SessionHeaderBoundaryReady:    true,
		CookieAffinityBoundaryReady:   true,
		ExternalAccountBoundaryReady:  true,
	})
	if readyReport.Readiness != "remote_transport_ready" ||
		readyReport.RemoteTransportBlockedReasonCount != 0 ||
		len(readyReport.BlockedReasons) != 0 ||
		!readyReport.RemoteTransportAllowed ||
		!readyReport.RemoteTransportEnabled ||
		!readyReport.HTTPTransportReady ||
		!readyReport.WebSocketTransportReady ||
		readyReport.RemoteTransportMethodCallable ||
		readyReport.OpensNetworkListener ||
		readyReport.StartsHTTPServer ||
		readyReport.StartsWebSocketServer ||
		readyReport.AcceptsRemoteClient ||
		readyReport.RemoteEndpointPublished ||
		readyReport.StoresRemoteTransportPayload {
		t.Fatalf("unexpected ready remote transport readiness report: %#v", readyReport)
	}

	endpointBlocked := NewACPRemoteTransportReadiness().Evaluate(ACPRemoteTransportReadinessRequest{
		RemoteTransportRFDStable:      true,
		HTTPTransportEnabled:          true,
		RemoteAuthConfigured:          true,
		NoUploadPolicyReady:           true,
		MethodAllowlistReady:          true,
		MetaCapabilityBoundaryReady:   true,
		ConnectionHeaderBoundaryReady: true,
		SessionHeaderBoundaryReady:    true,
		CookieAffinityBoundaryReady:   true,
		ExternalAccountBoundaryReady:  true,
		RemoteEndpointPublished:       true,
		RemoteWriteEnabled:            true,
		RemoteTransportPayloadStorage: true,
	})
	if endpointBlocked.Readiness != "remote_transport_blocked" ||
		!strings.Contains(strings.Join(endpointBlocked.BlockedReasons, ","), "remote_transport_endpoint_published") ||
		!strings.Contains(strings.Join(endpointBlocked.BlockedReasons, ","), "remote_transport_remote_write_enabled") ||
		!strings.Contains(strings.Join(endpointBlocked.BlockedReasons, ","), "remote_transport_payload_storage_enabled") ||
		endpointBlocked.RemoteEndpointPublished ||
		endpointBlocked.RemoteWrite ||
		endpointBlocked.StoresRemoteTransportPayload ||
		endpointBlocked.RemoteTransportAllowed {
		t.Fatalf("published remote endpoint must stay blocked and non-executing: %#v", endpointBlocked)
	}

	srv := NewServer("test")
	serverReport, err := srv.NewRemoteTransportReadinessReport(ACPRemoteTransportReadinessRequest{HTTPTransportEnabled: true})
	if err != nil {
		t.Fatalf("NewRemoteTransportReadinessReport: %v", err)
	}
	if serverReport.Readiness != "remote_transport_blocked" || serverReport.OpensNetworkListener || serverReport.AcceptsRemoteClient {
		t.Fatalf("server remote transport readiness must not open network listener: %#v", serverReport)
	}
}

func TestACPRemoteAuthPolicyReportsBlockedBoundary(t *testing.T) {
	report := NewACPRemoteAuthPolicy().Evaluate(ACPRemoteAuthPolicyRequest{
		Source: "remote-auth-sk-testsecret123456789",
	})
	if report.Mode != "non_executing_remote_auth_policy" ||
		report.Readiness != "remote_auth_policy_blocked" ||
		!report.Ready ||
		report.SafeSummary != "remote auth policy fixture blocked" ||
		report.RemoteAuthPolicyReady ||
		!report.RemoteAuthPolicySkeleton ||
		report.RemoteAuthPolicyAllowed ||
		report.RemoteAuthPolicyMethodCallable ||
		report.RemoteAuthMethodDeclared ||
		report.RemoteAuthConfigured ||
		!report.RemoteAuthRequired ||
		report.RemoteInitializeAuthBoundaryReady ||
		report.RemoteConnectionTokenBoundaryReady ||
		report.RemoteCookiePolicyReady ||
		report.RemoteSessionHeaderBoundaryReady ||
		report.RemoteExternalAccountBoundaryReady ||
		report.RemoteNoUploadPolicyReady ||
		report.RemoteMethodAllowlistReady ||
		report.RemoteMethodAllowlistEnforced ||
		report.RemoteMethodAllowlistBlocksWrites ||
		report.RemoteAuthPolicyBlockedReasonCount != 10 ||
		report.RemoteAuthPolicyCheckCount != 15 ||
		report.RemoteAuthPolicySummaryCount != 1 {
		t.Fatalf("unexpected blocked remote auth policy report: %#v", report)
	}
	if report.RemoteEndpointPublished ||
		report.OpensNetworkListener ||
		report.AcceptsRemoteClient ||
		report.AcceptsUnauthenticatedRemoteClient ||
		report.AcceptsRemoteInitializeBeforeAuth ||
		report.RemoteWrite ||
		report.RemoteUploadsEnabled ||
		report.ReadsDatabase ||
		report.ConnectsMCPServers ||
		report.RestoresRemoteState ||
		report.ExecutesPrompt ||
		report.ExecutesTools ||
		report.WritesFiles ||
		report.StoresPromptContent ||
		report.StoresMessageBody ||
		report.StoresEventData ||
		report.StoresAuditInput ||
		report.StoresRemoteAuthPayload ||
		report.StoresRemoteTransportPayload ||
		report.StoresRemoteRequestPayload ||
		report.StoresRemoteResponsePayload ||
		report.StoresConnectionToken ||
		report.StoresAuthenticationSecret ||
		report.StoresCookie ||
		report.StoresRawInput ||
		report.StoresRawOutput ||
		report.StoresToolOutput ||
		report.StoresUsageCost ||
		report.StoresDiffContent ||
		report.StoresFileContent ||
		report.StoresStdoutStderr {
		t.Fatalf("remote auth policy must stay no-network/no-store/no-execute: %#v", report)
	}
	blockedReasons := strings.Join(report.BlockedReasons, ",")
	for _, reason := range []string{
		"remote_auth_method_not_declared",
		"remote_auth_not_configured",
		"remote_auth_initialize_boundary_not_ready",
		"remote_auth_connection_token_boundary_not_ready",
		"remote_auth_session_header_boundary_not_ready",
		"remote_auth_cookie_persistence_not_disabled",
		"remote_auth_external_account_boundary_not_ready",
		"remote_auth_no_upload_policy_not_ready",
		"remote_auth_method_allowlist_not_ready",
		"remote_auth_write_methods_not_blocked",
	} {
		if !strings.Contains(blockedReasons, reason) {
			t.Fatalf("remote auth policy report missing blocked reason %q: %#v", reason, report.BlockedReasons)
		}
	}
	checks := map[string]ACPRemoteAuthPolicyCheck{}
	for _, check := range report.ReadinessChecks {
		checks[check.Condition] = check
	}
	for _, condition := range []string{"remote_auth_method_declaration", "remote_auth_configuration", "initialize_auth_boundary", "connection_token_boundary", "session_header_boundary", "cookie_persistence_policy", "external_account_boundary", "no_upload_policy", "method_allowlist", "write_method_blocklist", "remote_endpoint_publication", "remote_client_acceptance", "auth_secret_storage", "connection_token_storage", "remote_auth_payload_storage"} {
		if _, ok := checks[condition]; !ok {
			t.Fatalf("missing remote auth policy check %q: %#v", condition, report.ReadinessChecks)
		}
	}
	if !checks["remote_auth_configuration"].BlocksAuth || checks["remote_endpoint_publication"].BlocksAuth {
		t.Fatalf("unexpected remote auth policy check blocking state: %#v", checks)
	}
	data, err := json.Marshal(report)
	if err != nil {
		t.Fatalf("marshal remote auth policy report: %v", err)
	}
	for _, forbidden := range []string{"sk-testsecret123456789", "rawInput", "rawOutput", "toolOutput", "Bearer"} {
		if strings.Contains(string(data), forbidden) {
			t.Fatalf("remote auth policy report leaked forbidden content %q: %s", forbidden, string(data))
		}
	}

	readyReport := NewACPRemoteAuthPolicy().Evaluate(ACPRemoteAuthPolicyRequest{
		Source:                       "remote_auth_policy_ready_probe",
		RemoteAuthMethodDeclared:     true,
		RemoteAuthConfigured:         true,
		InitializeAuthBoundaryReady:  true,
		ConnectionTokenBoundaryReady: true,
		CookiePersistenceDisabled:    true,
		SessionHeaderBoundaryReady:   true,
		ExternalAccountBoundaryReady: true,
		NoUploadPolicyReady:          true,
		MethodAllowlistReady:         true,
		MethodAllowlistBlocksWrites:  true,
	})
	if readyReport.Readiness != "remote_auth_policy_ready" ||
		readyReport.RemoteAuthPolicyBlockedReasonCount != 0 ||
		len(readyReport.BlockedReasons) != 0 ||
		!readyReport.RemoteAuthPolicyReady ||
		!readyReport.RemoteAuthPolicyAllowed ||
		readyReport.RemoteAuthPolicyMethodCallable ||
		!readyReport.RemoteMethodAllowlistEnforced ||
		readyReport.OpensNetworkListener ||
		readyReport.AcceptsRemoteClient ||
		readyReport.AcceptsUnauthenticatedRemoteClient ||
		readyReport.AcceptsRemoteInitializeBeforeAuth ||
		readyReport.RemoteEndpointPublished ||
		readyReport.StoresRemoteAuthPayload ||
		readyReport.StoresAuthenticationSecret ||
		readyReport.StoresConnectionToken {
		t.Fatalf("unexpected ready remote auth policy report: %#v", readyReport)
	}

	endpointBlocked := NewACPRemoteAuthPolicy().Evaluate(ACPRemoteAuthPolicyRequest{
		RemoteAuthMethodDeclared:        true,
		RemoteAuthConfigured:            true,
		InitializeAuthBoundaryReady:     true,
		ConnectionTokenBoundaryReady:    true,
		CookiePersistenceDisabled:       true,
		SessionHeaderBoundaryReady:      true,
		ExternalAccountBoundaryReady:    true,
		NoUploadPolicyReady:             true,
		MethodAllowlistReady:            true,
		MethodAllowlistBlocksWrites:     true,
		RemoteEndpointPublished:         true,
		RemoteClientAcceptanceEnabled:   true,
		AuthSecretStorageEnabled:        true,
		ConnectionTokenStorageEnabled:   true,
		RemoteAuthPayloadStorageEnabled: true,
	})
	joinedReasons := strings.Join(endpointBlocked.BlockedReasons, ",")
	if endpointBlocked.Readiness != "remote_auth_policy_blocked" ||
		!strings.Contains(joinedReasons, "remote_auth_endpoint_published") ||
		!strings.Contains(joinedReasons, "remote_auth_remote_client_acceptance_enabled") ||
		!strings.Contains(joinedReasons, "remote_auth_secret_storage_enabled") ||
		!strings.Contains(joinedReasons, "remote_auth_connection_token_storage_enabled") ||
		!strings.Contains(joinedReasons, "remote_auth_payload_storage_enabled") ||
		endpointBlocked.RemoteEndpointPublished ||
		endpointBlocked.AcceptsRemoteClient ||
		endpointBlocked.StoresRemoteAuthPayload ||
		endpointBlocked.StoresAuthenticationSecret ||
		endpointBlocked.StoresConnectionToken ||
		endpointBlocked.RemoteAuthPolicyAllowed {
		t.Fatalf("published remote auth policy must stay blocked and non-executing: %#v", endpointBlocked)
	}

	srv := NewServer("test")
	serverReport, err := srv.NewRemoteAuthPolicyReport(ACPRemoteAuthPolicyRequest{RemoteAuthConfigured: true})
	if err != nil {
		t.Fatalf("NewRemoteAuthPolicyReport: %v", err)
	}
	if serverReport.Readiness != "remote_auth_policy_blocked" || serverReport.OpensNetworkListener || serverReport.AcceptsRemoteClient {
		t.Fatalf("server remote auth policy must not open network listener: %#v", serverReport)
	}
}

func TestACPRemoteAuthWireReportsBlockedBoundary(t *testing.T) {
	report := NewACPRemoteAuthWire().Evaluate(ACPRemoteAuthWireRequest{
		Source:       "remote-auth-wire-sk-testsecret123456789",
		AuthMethodID: "method-sk-testsecret123456789",
		ChallengeID:  "challenge-sk-testsecret123456789",
		ResponseID:   "response-sk-testsecret123456789",
		ConnectionID: "connection-sk-testsecret123456789",
		SessionID:    "session-sk-testsecret123456789",
	})
	if report.Mode != "non_executing_remote_auth_challenge_response_wire" ||
		report.Readiness != "remote_auth_wire_blocked" ||
		!report.Ready ||
		report.SafeSummary != "remote auth challenge response wire fixture blocked" ||
		report.RemoteAuthWireReady ||
		!report.RemoteAuthWireSkeleton ||
		report.RemoteAuthWireAllowed ||
		report.RemoteAuthWireMethodCallable ||
		report.RemoteAuthPolicyReady ||
		report.RemoteAuthMethodsDeclared ||
		report.RemoteAuthMethodIDBoundaryReady ||
		report.RemoteAuthChallengeIDBoundaryReady ||
		report.RemoteAuthResponseIDBoundaryReady ||
		report.RemoteAuthConnectionScopeBoundaryReady ||
		report.RemoteAuthSessionScopeBoundaryReady ||
		report.RemoteAuthErrorClassMappingReady ||
		report.RemoteAuthWireRedactionBoundaryReady ||
		report.RemoteAuthWireNoStorePolicyReady ||
		report.RemoteMethodAllowlistReady ||
		report.RemoteExternalAccountBoundaryReady ||
		report.RemoteAuthWireBlockedReasonCount != 12 ||
		report.RemoteAuthWireCheckCount != 22 ||
		report.RemoteAuthWireSummaryCount != 1 {
		t.Fatalf("unexpected blocked remote auth wire report: %#v", report)
	}
	if report.DispatchesRemoteAuthChallenge ||
		report.WaitsForRemoteAuthResponse ||
		report.AcceptsRemoteAuthResponse ||
		report.EmitsRemoteAuthChallenge ||
		report.ReceivesRemoteAuthResponse ||
		report.RemoteEndpointPublished ||
		report.OpensNetworkListener ||
		report.AcceptsRemoteClient ||
		report.AcceptsUnauthenticatedRemoteClient ||
		report.AcceptsRemoteInitializeBeforeAuth ||
		report.RemoteWrite ||
		report.RemoteUploadsEnabled ||
		report.ReadsDatabase ||
		report.ConnectsMCPServers ||
		report.RestoresRemoteState ||
		report.ExecutesPrompt ||
		report.ExecutesTools ||
		report.WritesFiles ||
		report.StoresPromptContent ||
		report.StoresMessageBody ||
		report.StoresEventData ||
		report.StoresAuditInput ||
		report.StoresRemoteAuthChallenge ||
		report.StoresRemoteAuthResponse ||
		report.StoresRemoteAuthPayload ||
		report.StoresRemoteTransportPayload ||
		report.StoresRemoteRequestPayload ||
		report.StoresRemoteResponsePayload ||
		report.StoresConnectionToken ||
		report.StoresAuthenticationSecret ||
		report.StoresCookie ||
		report.StoresRawInput ||
		report.StoresRawOutput ||
		report.StoresToolOutput ||
		report.StoresUsageCost ||
		report.StoresDiffContent ||
		report.StoresFileContent ||
		report.StoresStdoutStderr {
		t.Fatalf("remote auth wire must stay no-network/no-store/no-execute: %#v", report)
	}
	blockedReasons := strings.Join(report.BlockedReasons, ",")
	for _, reason := range []string{
		"remote_auth_wire_policy_not_ready",
		"remote_auth_wire_auth_methods_not_declared",
		"remote_auth_wire_method_id_boundary_not_ready",
		"remote_auth_wire_challenge_id_boundary_not_ready",
		"remote_auth_wire_response_id_boundary_not_ready",
		"remote_auth_wire_connection_scope_not_ready",
		"remote_auth_wire_session_scope_not_ready",
		"remote_auth_wire_error_class_mapping_not_ready",
		"remote_auth_wire_redaction_boundary_not_ready",
		"remote_auth_wire_no_store_policy_not_ready",
		"remote_auth_wire_method_allowlist_not_ready",
		"remote_auth_wire_external_account_boundary_not_ready",
	} {
		if !strings.Contains(blockedReasons, reason) {
			t.Fatalf("remote auth wire report missing blocked reason %q: %#v", reason, report.BlockedReasons)
		}
	}
	checks := map[string]ACPRemoteAuthWireCheck{}
	for _, check := range report.ReadinessChecks {
		checks[check.Condition] = check
	}
	for _, condition := range []string{"remote_auth_policy", "initialize_auth_methods", "auth_method_id_boundary", "challenge_id_boundary", "response_id_boundary", "connection_scope_boundary", "session_scope_boundary", "error_class_mapping", "redaction_boundary", "no_store_policy", "method_allowlist", "external_account_boundary", "remote_endpoint_publication", "remote_client_acceptance", "challenge_dispatch", "response_wait", "response_acceptance", "challenge_payload_storage", "response_payload_storage", "auth_secret_storage", "connection_token_storage", "cookie_storage"} {
		if _, ok := checks[condition]; !ok {
			t.Fatalf("missing remote auth wire check %q: %#v", condition, report.ReadinessChecks)
		}
	}
	if !checks["remote_auth_policy"].BlocksWire || checks["remote_endpoint_publication"].BlocksWire {
		t.Fatalf("unexpected remote auth wire check blocking state: %#v", checks)
	}
	data, err := json.Marshal(report)
	if err != nil {
		t.Fatalf("marshal remote auth wire report: %v", err)
	}
	for _, forbidden := range []string{"sk-testsecret123456789", "rawInput", "rawOutput", "toolOutput", "Bearer"} {
		if strings.Contains(string(data), forbidden) {
			t.Fatalf("remote auth wire report leaked forbidden content %q: %s", forbidden, string(data))
		}
	}

	readyReport := NewACPRemoteAuthWire().Evaluate(ACPRemoteAuthWireRequest{
		Source:                       "remote_auth_wire_ready_probe",
		AuthMethodID:                 "local-auth-method",
		ChallengeID:                  "challenge-1",
		ResponseID:                   "response-1",
		ConnectionID:                 "connection-1",
		SessionID:                    "session-1",
		RemoteAuthPolicyReady:        true,
		AuthMethodsDeclared:          true,
		AuthMethodIDBoundaryReady:    true,
		ChallengeIDBoundaryReady:     true,
		ResponseIDBoundaryReady:      true,
		ConnectionScopeBoundaryReady: true,
		SessionScopeBoundaryReady:    true,
		ErrorClassMappingReady:       true,
		RedactionBoundaryReady:       true,
		NoStorePolicyReady:           true,
		MethodAllowlistReady:         true,
		ExternalAccountBoundaryReady: true,
	})
	if readyReport.Readiness != "remote_auth_wire_ready" ||
		readyReport.RemoteAuthWireBlockedReasonCount != 0 ||
		len(readyReport.BlockedReasons) != 0 ||
		!readyReport.RemoteAuthWireReady ||
		!readyReport.RemoteAuthWireAllowed ||
		readyReport.RemoteAuthWireMethodCallable ||
		readyReport.AuthMethodID != "local-auth-method" ||
		readyReport.ChallengeID != "challenge-1" ||
		readyReport.ResponseID != "response-1" ||
		readyReport.DispatchesRemoteAuthChallenge ||
		readyReport.WaitsForRemoteAuthResponse ||
		readyReport.AcceptsRemoteAuthResponse ||
		readyReport.OpensNetworkListener ||
		readyReport.AcceptsRemoteClient ||
		readyReport.StoresRemoteAuthChallenge ||
		readyReport.StoresRemoteAuthResponse ||
		readyReport.StoresAuthenticationSecret ||
		readyReport.StoresConnectionToken ||
		readyReport.StoresCookie {
		t.Fatalf("unexpected ready remote auth wire report: %#v", readyReport)
	}

	dispatchBlocked := NewACPRemoteAuthWire().Evaluate(ACPRemoteAuthWireRequest{
		RemoteAuthPolicyReady:          true,
		AuthMethodsDeclared:            true,
		AuthMethodIDBoundaryReady:      true,
		ChallengeIDBoundaryReady:       true,
		ResponseIDBoundaryReady:        true,
		ConnectionScopeBoundaryReady:   true,
		SessionScopeBoundaryReady:      true,
		ErrorClassMappingReady:         true,
		RedactionBoundaryReady:         true,
		NoStorePolicyReady:             true,
		MethodAllowlistReady:           true,
		ExternalAccountBoundaryReady:   true,
		RemoteEndpointPublished:        true,
		RemoteClientAcceptanceEnabled:  true,
		ChallengeDispatchEnabled:       true,
		ResponseWaitEnabled:            true,
		ResponseAcceptanceEnabled:      true,
		ChallengePayloadStorageEnabled: true,
		ResponsePayloadStorageEnabled:  true,
		AuthSecretStorageEnabled:       true,
		ConnectionTokenStorageEnabled:  true,
		CookieStorageEnabled:           true,
	})
	joinedReasons := strings.Join(dispatchBlocked.BlockedReasons, ",")
	for _, reason := range []string{
		"remote_auth_wire_endpoint_published",
		"remote_auth_wire_remote_client_acceptance_enabled",
		"remote_auth_wire_challenge_dispatch_enabled",
		"remote_auth_wire_response_wait_enabled",
		"remote_auth_wire_response_acceptance_enabled",
		"remote_auth_wire_challenge_payload_storage_enabled",
		"remote_auth_wire_response_payload_storage_enabled",
		"remote_auth_wire_secret_storage_enabled",
		"remote_auth_wire_connection_token_storage_enabled",
		"remote_auth_wire_cookie_storage_enabled",
	} {
		if !strings.Contains(joinedReasons, reason) {
			t.Fatalf("remote auth wire dispatch report missing blocked reason %q: %#v", reason, dispatchBlocked.BlockedReasons)
		}
	}
	if dispatchBlocked.Readiness != "remote_auth_wire_blocked" ||
		dispatchBlocked.RemoteEndpointPublished ||
		dispatchBlocked.AcceptsRemoteClient ||
		dispatchBlocked.DispatchesRemoteAuthChallenge ||
		dispatchBlocked.WaitsForRemoteAuthResponse ||
		dispatchBlocked.AcceptsRemoteAuthResponse ||
		dispatchBlocked.StoresRemoteAuthChallenge ||
		dispatchBlocked.StoresRemoteAuthResponse ||
		dispatchBlocked.StoresAuthenticationSecret ||
		dispatchBlocked.StoresConnectionToken ||
		dispatchBlocked.StoresCookie ||
		dispatchBlocked.RemoteAuthWireAllowed {
		t.Fatalf("dispatching remote auth wire must stay blocked and non-executing: %#v", dispatchBlocked)
	}

	srv := NewServer("test")
	serverReport, err := srv.NewRemoteAuthWireReport(ACPRemoteAuthWireRequest{RemoteAuthPolicyReady: true})
	if err != nil {
		t.Fatalf("NewRemoteAuthWireReport: %v", err)
	}
	if serverReport.Readiness != "remote_auth_wire_blocked" || serverReport.OpensNetworkListener || serverReport.DispatchesRemoteAuthChallenge {
		t.Fatalf("server remote auth wire must not open network listener or dispatch challenge: %#v", serverReport)
	}
}

func TestACPRemoteTransportStreamRoutingReportsBlockedBoundary(t *testing.T) {
	report := NewACPRemoteTransportStreamRouting().Evaluate(ACPRemoteTransportStreamRoutingRequest{
		Source:       "remote-stream-sk-testsecret123456789",
		ConnectionID: "connection-sk-testsecret123456789",
		SessionID:    "session-sk-testsecret123456789",
	})
	if report.Mode != "non_executing_remote_transport_stream_routing" ||
		report.Readiness != "remote_transport_stream_routing_blocked" ||
		!report.Ready ||
		report.SafeSummary != "remote transport stream routing fixture blocked" ||
		report.RemoteTransportStreamRoutingReady ||
		!report.RemoteTransportStreamRoutingSkeleton ||
		report.RemoteTransportStreamRoutingAllowed ||
		report.RemoteTransportStreamRoutingMethodCallable ||
		report.RemoteTransportReady ||
		report.RemoteAuthWireReady ||
		report.RemoteConnectionStreamBoundaryReady ||
		report.RemoteSessionStreamBoundaryReady ||
		report.RemoteConnectionIDHeaderBoundaryReady ||
		report.RemoteSessionIDHeaderBoundaryReady ||
		report.RemotePOSTAcceptedRoutingReady ||
		report.RemoteInitializeResponseRoutingReady ||
		report.RemoteSSEAcceptBoundaryReady ||
		report.RemoteHTTP2MultiplexBoundaryReady ||
		report.RemoteCookieAffinityBoundaryReady ||
		report.RemoteReconnectBoundaryReady ||
		report.RemoteNoReplayPolicyReady ||
		report.RemoteStreamCloseBoundaryReady ||
		report.RemoteMethodAllowlistReady ||
		report.RemoteExternalAccountBoundaryReady ||
		report.RemoteTransportStreamRoutingBlockedReasonCount != 16 ||
		report.RemoteTransportStreamRoutingCheckCount != 26 ||
		report.RemoteTransportStreamRoutingSummaryCount != 1 {
		t.Fatalf("unexpected blocked remote transport stream routing report: %#v", report)
	}
	if report.RemoteEndpointPublished ||
		report.OpensNetworkListener ||
		report.BindsNetworkAddress ||
		report.StartsHTTPServer ||
		report.StartsWebSocketServer ||
		report.OpensConnectionStream ||
		report.OpensSessionStream ||
		report.UpgradesWebSocketConnections ||
		report.ServesSSEStreams ||
		report.ReplaysStreamMessages ||
		report.EmitsStreamPayload ||
		report.AcceptsRemoteClient ||
		report.AcceptsUnauthenticatedRemoteClient ||
		report.AcceptsRemoteInitializeBeforeAuth ||
		report.RemoteWrite ||
		report.RemoteUploadsEnabled ||
		report.ReadsDatabase ||
		report.ConnectsMCPServers ||
		report.RestoresRemoteState ||
		report.ExecutesPrompt ||
		report.ExecutesTools ||
		report.WritesFiles ||
		report.StoresPromptContent ||
		report.StoresMessageBody ||
		report.StoresEventData ||
		report.StoresAuditInput ||
		report.StoresRemoteStreamPayload ||
		report.StoresRemoteTransportPayload ||
		report.StoresRemoteRequestPayload ||
		report.StoresRemoteResponsePayload ||
		report.StoresConnectionToken ||
		report.StoresAuthenticationSecret ||
		report.StoresCookie ||
		report.StoresRawInput ||
		report.StoresRawOutput ||
		report.StoresToolOutput ||
		report.StoresUsageCost ||
		report.StoresDiffContent ||
		report.StoresFileContent ||
		report.StoresStdoutStderr {
		t.Fatalf("remote transport stream routing must stay no-network/no-store/no-execute: %#v", report)
	}
	blockedReasons := strings.Join(report.BlockedReasons, ",")
	for _, reason := range []string{
		"remote_stream_routing_transport_not_ready",
		"remote_stream_routing_auth_wire_not_ready",
		"remote_stream_routing_connection_stream_boundary_not_ready",
		"remote_stream_routing_session_stream_boundary_not_ready",
		"remote_stream_routing_connection_id_header_boundary_not_ready",
		"remote_stream_routing_session_id_header_boundary_not_ready",
		"remote_stream_routing_post_accepted_not_ready",
		"remote_stream_routing_initialize_response_not_ready",
		"remote_stream_routing_sse_accept_not_ready",
		"remote_stream_routing_http2_multiplex_not_ready",
		"remote_stream_routing_cookie_affinity_not_ready",
		"remote_stream_routing_reconnect_not_ready",
		"remote_stream_routing_no_replay_policy_not_ready",
		"remote_stream_routing_stream_close_not_ready",
		"remote_stream_routing_method_allowlist_not_ready",
		"remote_stream_routing_external_account_boundary_not_ready",
	} {
		if !strings.Contains(blockedReasons, reason) {
			t.Fatalf("remote transport stream routing report missing blocked reason %q: %#v", reason, report.BlockedReasons)
		}
	}
	checks := map[string]ACPRemoteTransportStreamRoutingCheck{}
	for _, check := range report.ReadinessChecks {
		checks[check.Condition] = check
	}
	for _, condition := range []string{"remote_transport_readiness", "remote_auth_wire", "connection_stream_boundary", "session_stream_boundary", "connection_id_header_boundary", "session_id_header_boundary", "post_accepted_routing", "initialize_response_routing", "sse_accept_boundary", "http2_multiplex_boundary", "cookie_affinity_boundary", "reconnect_boundary", "no_replay_policy", "stream_close_boundary", "method_allowlist", "external_account_boundary", "remote_endpoint_publication", "network_listener", "connection_stream_open", "session_stream_open", "websocket_upgrade", "sse_stream_service", "message_replay", "stream_payload_storage", "connection_token_storage", "cookie_storage"} {
		if _, ok := checks[condition]; !ok {
			t.Fatalf("missing remote transport stream routing check %q: %#v", condition, report.ReadinessChecks)
		}
	}
	if !checks["remote_transport_readiness"].BlocksRouting || checks["remote_endpoint_publication"].BlocksRouting {
		t.Fatalf("unexpected remote transport stream routing check blocking state: %#v", checks)
	}
	data, err := json.Marshal(report)
	if err != nil {
		t.Fatalf("marshal remote transport stream routing report: %v", err)
	}
	for _, forbidden := range []string{"sk-testsecret123456789", "rawInput", "rawOutput", "toolOutput", "Bearer"} {
		if strings.Contains(string(data), forbidden) {
			t.Fatalf("remote transport stream routing report leaked forbidden content %q: %s", forbidden, string(data))
		}
	}

	readyReport := NewACPRemoteTransportStreamRouting().Evaluate(ACPRemoteTransportStreamRoutingRequest{
		Source:                          "remote_stream_routing_ready_probe",
		ConnectionID:                    "connection-1",
		SessionID:                       "session-1",
		RemoteTransportReady:            true,
		RemoteAuthWireReady:             true,
		ConnectionStreamBoundaryReady:   true,
		SessionStreamBoundaryReady:      true,
		ConnectionIDHeaderBoundaryReady: true,
		SessionIDHeaderBoundaryReady:    true,
		POSTAcceptedRoutingReady:        true,
		InitializeResponseRoutingReady:  true,
		SSEAcceptBoundaryReady:          true,
		HTTP2MultiplexBoundaryReady:     true,
		CookieAffinityBoundaryReady:     true,
		ReconnectBoundaryReady:          true,
		NoReplayPolicyReady:             true,
		StreamCloseBoundaryReady:        true,
		MethodAllowlistReady:            true,
		ExternalAccountBoundaryReady:    true,
	})
	if readyReport.Readiness != "remote_transport_stream_routing_ready" ||
		readyReport.RemoteTransportStreamRoutingBlockedReasonCount != 0 ||
		len(readyReport.BlockedReasons) != 0 ||
		!readyReport.RemoteTransportStreamRoutingReady ||
		!readyReport.RemoteTransportStreamRoutingAllowed ||
		readyReport.RemoteTransportStreamRoutingMethodCallable ||
		readyReport.ConnectionID != "connection-1" ||
		readyReport.SessionID != "session-1" ||
		readyReport.OpensNetworkListener ||
		readyReport.OpensConnectionStream ||
		readyReport.OpensSessionStream ||
		readyReport.ServesSSEStreams ||
		readyReport.UpgradesWebSocketConnections ||
		readyReport.ReplaysStreamMessages ||
		readyReport.StoresRemoteStreamPayload ||
		readyReport.StoresConnectionToken ||
		readyReport.StoresCookie {
		t.Fatalf("unexpected ready remote transport stream routing report: %#v", readyReport)
	}

	streamBlocked := NewACPRemoteTransportStreamRouting().Evaluate(ACPRemoteTransportStreamRoutingRequest{
		RemoteTransportReady:            true,
		RemoteAuthWireReady:             true,
		ConnectionStreamBoundaryReady:   true,
		SessionStreamBoundaryReady:      true,
		ConnectionIDHeaderBoundaryReady: true,
		SessionIDHeaderBoundaryReady:    true,
		POSTAcceptedRoutingReady:        true,
		InitializeResponseRoutingReady:  true,
		SSEAcceptBoundaryReady:          true,
		HTTP2MultiplexBoundaryReady:     true,
		CookieAffinityBoundaryReady:     true,
		ReconnectBoundaryReady:          true,
		NoReplayPolicyReady:             true,
		StreamCloseBoundaryReady:        true,
		MethodAllowlistReady:            true,
		ExternalAccountBoundaryReady:    true,
		RemoteEndpointPublished:         true,
		NetworkListenerEnabled:          true,
		ConnectionStreamOpened:          true,
		SessionStreamOpened:             true,
		WebSocketUpgradeEnabled:         true,
		SSEStreamServed:                 true,
		MessageReplayEnabled:            true,
		StreamPayloadStorageEnabled:     true,
		ConnectionTokenStorageEnabled:   true,
		CookieStorageEnabled:            true,
	})
	joinedReasons := strings.Join(streamBlocked.BlockedReasons, ",")
	for _, reason := range []string{
		"remote_stream_routing_endpoint_published",
		"remote_stream_routing_network_listener_enabled",
		"remote_stream_routing_connection_stream_opened",
		"remote_stream_routing_session_stream_opened",
		"remote_stream_routing_websocket_upgrade_enabled",
		"remote_stream_routing_sse_stream_served",
		"remote_stream_routing_message_replay_enabled",
		"remote_stream_routing_stream_payload_storage_enabled",
		"remote_stream_routing_connection_token_storage_enabled",
		"remote_stream_routing_cookie_storage_enabled",
	} {
		if !strings.Contains(joinedReasons, reason) {
			t.Fatalf("remote transport stream routing report missing blocked reason %q: %#v", reason, streamBlocked.BlockedReasons)
		}
	}
	if streamBlocked.Readiness != "remote_transport_stream_routing_blocked" ||
		streamBlocked.RemoteEndpointPublished ||
		streamBlocked.OpensNetworkListener ||
		streamBlocked.OpensConnectionStream ||
		streamBlocked.OpensSessionStream ||
		streamBlocked.UpgradesWebSocketConnections ||
		streamBlocked.ServesSSEStreams ||
		streamBlocked.ReplaysStreamMessages ||
		streamBlocked.StoresRemoteStreamPayload ||
		streamBlocked.StoresConnectionToken ||
		streamBlocked.StoresCookie ||
		streamBlocked.RemoteTransportStreamRoutingAllowed {
		t.Fatalf("opening remote streams must stay blocked and non-executing: %#v", streamBlocked)
	}

	srv := NewServer("test")
	serverReport, err := srv.NewRemoteTransportStreamRoutingReport(ACPRemoteTransportStreamRoutingRequest{RemoteTransportReady: true})
	if err != nil {
		t.Fatalf("NewRemoteTransportStreamRoutingReport: %v", err)
	}
	if serverReport.Readiness != "remote_transport_stream_routing_blocked" || serverReport.OpensNetworkListener || serverReport.OpensConnectionStream {
		t.Fatalf("server remote transport stream routing must not open network listener or stream: %#v", serverReport)
	}
}

func TestACPRemoteTransportEndpointPublicationReportsBlockedBoundary(t *testing.T) {
	report := NewACPRemoteTransportEndpointPublicationGate().Evaluate(ACPRemoteTransportEndpointPublicationRequest{
		Source:        "endpoint-sk-testsecret123456789",
		EndpointURL:   "http://127.0.0.1/acp?probe=fixture",
		ListenAddress: "127.0.0.1:0 fixture",
	})
	if report.Mode != "non_executing_remote_transport_endpoint_publication_gate" ||
		report.Readiness != "remote_transport_endpoint_publication_blocked" ||
		!report.Ready ||
		report.SafeSummary != "remote transport endpoint publication gate blocked" ||
		report.RemoteTransportEndpointPublicationReady ||
		!report.RemoteTransportEndpointPublicationSkeleton ||
		report.RemoteTransportEndpointPublicationAllowed ||
		report.RemoteTransportEndpointPublicationMethodCallable ||
		report.RemoteTransportReady ||
		report.RemoteAuthPolicyReady ||
		report.RemoteAuthWireReady ||
		report.RemoteTransportStreamRoutingReady ||
		report.RemoteEndpointPublicationSwitchReady ||
		report.RemoteEndpointIdentityBoundaryReady ||
		report.RemoteEndpointLoopbackBoundaryReady ||
		report.RemoteEndpointTLSBoundaryReady ||
		report.RemoteEndpointListenAddressBoundaryReady ||
		report.RemoteEndpointAuthBoundaryReady ||
		report.RemoteEndpointStreamRoutingBoundaryReady ||
		report.RemoteMethodAllowlistReady ||
		report.RemoteNoUploadPolicyReady ||
		report.RemoteEndpointAuditSummaryBoundaryReady ||
		report.RemoteExternalAccountBoundaryReady ||
		report.RemoteTransportEndpointPublicationBlockedReasonCount != 14 ||
		report.RemoteTransportEndpointPublicationCheckCount != 31 ||
		report.RemoteTransportEndpointPublicationSummaryCount != 1 {
		t.Fatalf("unexpected blocked remote transport endpoint publication report: %#v", report)
	}
	if report.RemoteEndpointPublished ||
		report.RemoteEndpointURLPublished ||
		report.PublishesRemoteEndpoint ||
		report.OpensNetworkListener ||
		report.BindsNetworkAddress ||
		report.StartsHTTPServer ||
		report.StartsWebSocketServer ||
		report.OpensConnectionStream ||
		report.OpensSessionStream ||
		report.UpgradesWebSocketConnections ||
		report.ServesSSEStreams ||
		report.ReplaysStreamMessages ||
		report.AcceptsRemoteClient ||
		report.AcceptsUnauthenticatedRemoteClient ||
		report.AcceptsRemoteInitializeBeforeAuth ||
		report.RemoteWrite ||
		report.RemoteUploadsEnabled ||
		report.ReadsDatabase ||
		report.ConnectsMCPServers ||
		report.RestoresRemoteState ||
		report.ExecutesPrompt ||
		report.ExecutesTools ||
		report.WritesFiles ||
		report.StoresPromptContent ||
		report.StoresMessageBody ||
		report.StoresEventData ||
		report.StoresAuditInput ||
		report.StoresRemoteStreamPayload ||
		report.StoresRemoteTransportPayload ||
		report.StoresRemoteRequestPayload ||
		report.StoresRemoteResponsePayload ||
		report.StoresConnectionToken ||
		report.StoresAuthenticationSecret ||
		report.StoresCookie ||
		report.StoresRawInput ||
		report.StoresRawOutput ||
		report.StoresToolOutput ||
		report.StoresUsageCost ||
		report.StoresDiffContent ||
		report.StoresFileContent ||
		report.StoresStdoutStderr {
		t.Fatalf("remote transport endpoint publication must stay no-network/no-store/no-execute: %#v", report)
	}
	blockedReasons := strings.Join(report.BlockedReasons, ",")
	for _, reason := range []string{
		"remote_endpoint_publication_transport_not_ready",
		"remote_endpoint_publication_auth_policy_not_ready",
		"remote_endpoint_publication_auth_wire_not_ready",
		"remote_endpoint_publication_stream_routing_not_ready",
		"remote_endpoint_publication_switch_not_ready",
		"remote_endpoint_publication_identity_boundary_not_ready",
		"remote_endpoint_publication_loopback_boundary_not_ready",
		"remote_endpoint_publication_tls_boundary_not_ready",
		"remote_endpoint_publication_listen_address_boundary_not_ready",
		"remote_endpoint_publication_auth_boundary_not_ready",
		"remote_endpoint_publication_method_allowlist_not_ready",
		"remote_endpoint_publication_no_upload_policy_not_ready",
		"remote_endpoint_publication_audit_summary_not_ready",
		"remote_endpoint_publication_external_account_boundary_not_ready",
	} {
		if !strings.Contains(blockedReasons, reason) {
			t.Fatalf("remote transport endpoint publication report missing blocked reason %q: %#v", reason, report.BlockedReasons)
		}
	}
	checks := map[string]ACPRemoteTransportEndpointPublicationCheck{}
	for _, check := range report.ReadinessChecks {
		checks[check.Condition] = check
	}
	for _, condition := range []string{"remote_transport_readiness", "remote_auth_policy", "remote_auth_wire", "remote_transport_stream_routing", "publication_switch", "endpoint_identity_boundary", "loopback_boundary", "tls_boundary", "listen_address_boundary", "auth_boundary", "method_allowlist", "no_upload_policy", "audit_summary_boundary", "external_account_boundary", "endpoint_publication", "endpoint_url_publication", "network_listener", "network_address_binding", "http_server_start", "websocket_server_start", "remote_client_acceptance", "unauthenticated_remote_client", "remote_initialize_before_auth", "remote_write", "remote_uploads", "remote_request_payload_storage", "remote_response_payload_storage", "connection_token_storage", "cookie_storage", "auth_secret_storage", "audit_input_storage"} {
		if _, ok := checks[condition]; !ok {
			t.Fatalf("missing remote transport endpoint publication check %q: %#v", condition, report.ReadinessChecks)
		}
	}
	if !checks["remote_transport_readiness"].BlocksPublication || checks["endpoint_publication"].BlocksPublication {
		t.Fatalf("unexpected remote transport endpoint publication check blocking state: %#v", checks)
	}
	data, err := json.Marshal(report)
	if err != nil {
		t.Fatalf("marshal remote transport endpoint publication report: %v", err)
	}
	for _, forbidden := range []string{"sk-testsecret123456789", "rawInput", "rawOutput", "toolOutput", "Bearer"} {
		if strings.Contains(string(data), forbidden) {
			t.Fatalf("remote transport endpoint publication report leaked forbidden content %q: %s", forbidden, string(data))
		}
	}

	readyReport := NewACPRemoteTransportEndpointPublicationGate().Evaluate(ACPRemoteTransportEndpointPublicationRequest{
		Source:                            "endpoint_publication_ready_probe",
		EndpointURL:                       "http://127.0.0.1/acp",
		ListenAddress:                     "127.0.0.1:0",
		RemoteTransportReady:              true,
		RemoteAuthPolicyReady:             true,
		RemoteAuthWireReady:               true,
		RemoteTransportStreamRoutingReady: true,
		PublicationSwitchReady:            true,
		EndpointIdentityBoundaryReady:     true,
		LoopbackBoundaryReady:             true,
		TLSBoundaryReady:                  true,
		ListenAddressBoundaryReady:        true,
		AuthBoundaryReady:                 true,
		MethodAllowlistReady:              true,
		NoUploadPolicyReady:               true,
		AuditSummaryBoundaryReady:         true,
		ExternalAccountBoundaryReady:      true,
	})
	if readyReport.Readiness != "remote_transport_endpoint_publication_ready" ||
		readyReport.RemoteTransportEndpointPublicationBlockedReasonCount != 0 ||
		len(readyReport.BlockedReasons) != 0 ||
		!readyReport.RemoteTransportEndpointPublicationReady ||
		!readyReport.RemoteTransportEndpointPublicationAllowed ||
		readyReport.RemoteTransportEndpointPublicationMethodCallable ||
		readyReport.EndpointURL != "http://127.0.0.1/acp" ||
		readyReport.ListenAddress != "127.0.0.1:0" ||
		readyReport.RemoteEndpointPublished ||
		readyReport.PublishesRemoteEndpoint ||
		readyReport.OpensNetworkListener ||
		readyReport.BindsNetworkAddress ||
		readyReport.StartsHTTPServer ||
		readyReport.StartsWebSocketServer ||
		readyReport.AcceptsRemoteClient ||
		readyReport.RemoteWrite ||
		readyReport.RemoteUploadsEnabled ||
		readyReport.StoresRemoteRequestPayload ||
		readyReport.StoresRemoteResponsePayload ||
		readyReport.StoresConnectionToken ||
		readyReport.StoresCookie {
		t.Fatalf("unexpected ready remote transport endpoint publication report: %#v", readyReport)
	}

	publishedBlocked := NewACPRemoteTransportEndpointPublicationGate().Evaluate(ACPRemoteTransportEndpointPublicationRequest{
		RemoteTransportReady:                true,
		RemoteAuthPolicyReady:               true,
		RemoteAuthWireReady:                 true,
		RemoteTransportStreamRoutingReady:   true,
		PublicationSwitchReady:              true,
		EndpointIdentityBoundaryReady:       true,
		LoopbackBoundaryReady:               true,
		TLSBoundaryReady:                    true,
		ListenAddressBoundaryReady:          true,
		AuthBoundaryReady:                   true,
		MethodAllowlistReady:                true,
		NoUploadPolicyReady:                 true,
		AuditSummaryBoundaryReady:           true,
		ExternalAccountBoundaryReady:        true,
		EndpointPublished:                   true,
		EndpointURLPublished:                true,
		NetworkListenerEnabled:              true,
		NetworkAddressBound:                 true,
		HTTPServerStarted:                   true,
		WebSocketServerStarted:              true,
		RemoteClientAccepted:                true,
		UnauthenticatedRemoteClientAccepted: true,
		RemoteInitializeBeforeAuthAccepted:  true,
		RemoteWriteEnabled:                  true,
		RemoteUploadsEnabled:                true,
		RemoteRequestPayloadStorageEnabled:  true,
		RemoteResponsePayloadStorageEnabled: true,
		ConnectionTokenStorageEnabled:       true,
		CookieStorageEnabled:                true,
		AuthenticationSecretStorageEnabled:  true,
		AuditInputStorageEnabled:            true,
	})
	joinedReasons := strings.Join(publishedBlocked.BlockedReasons, ",")
	for _, reason := range []string{
		"remote_endpoint_publication_endpoint_published",
		"remote_endpoint_publication_endpoint_url_published",
		"remote_endpoint_publication_network_listener_enabled",
		"remote_endpoint_publication_network_address_bound",
		"remote_endpoint_publication_http_server_started",
		"remote_endpoint_publication_websocket_server_started",
		"remote_endpoint_publication_remote_client_accepted",
		"remote_endpoint_publication_unauthenticated_client_accepted",
		"remote_endpoint_publication_initialize_before_auth_accepted",
		"remote_endpoint_publication_remote_write_enabled",
		"remote_endpoint_publication_uploads_enabled",
		"remote_endpoint_publication_request_payload_storage_enabled",
		"remote_endpoint_publication_response_payload_storage_enabled",
		"remote_endpoint_publication_connection_token_storage_enabled",
		"remote_endpoint_publication_cookie_storage_enabled",
		"remote_endpoint_publication_auth_secret_storage_enabled",
		"remote_endpoint_publication_audit_input_storage_enabled",
	} {
		if !strings.Contains(joinedReasons, reason) {
			t.Fatalf("remote transport endpoint publication report missing blocked reason %q: %#v", reason, publishedBlocked.BlockedReasons)
		}
	}
	if publishedBlocked.Readiness != "remote_transport_endpoint_publication_blocked" ||
		publishedBlocked.RemoteEndpointPublished ||
		publishedBlocked.RemoteEndpointURLPublished ||
		publishedBlocked.PublishesRemoteEndpoint ||
		publishedBlocked.OpensNetworkListener ||
		publishedBlocked.BindsNetworkAddress ||
		publishedBlocked.StartsHTTPServer ||
		publishedBlocked.StartsWebSocketServer ||
		publishedBlocked.AcceptsRemoteClient ||
		publishedBlocked.RemoteWrite ||
		publishedBlocked.RemoteUploadsEnabled ||
		publishedBlocked.StoresRemoteRequestPayload ||
		publishedBlocked.StoresRemoteResponsePayload ||
		publishedBlocked.StoresConnectionToken ||
		publishedBlocked.StoresAuthenticationSecret ||
		publishedBlocked.StoresCookie ||
		publishedBlocked.StoresAuditInput ||
		publishedBlocked.RemoteTransportEndpointPublicationAllowed {
		t.Fatalf("publishing remote endpoint must stay blocked and non-executing: %#v", publishedBlocked)
	}

	srv := NewServer("test")
	serverReport, err := srv.NewRemoteTransportEndpointPublicationReport(ACPRemoteTransportEndpointPublicationRequest{RemoteTransportReady: true})
	if err != nil {
		t.Fatalf("NewRemoteTransportEndpointPublicationReport: %v", err)
	}
	if serverReport.Readiness != "remote_transport_endpoint_publication_blocked" || serverReport.OpensNetworkListener || serverReport.RemoteEndpointPublished {
		t.Fatalf("server remote transport endpoint publication must not publish or listen: %#v", serverReport)
	}
}
