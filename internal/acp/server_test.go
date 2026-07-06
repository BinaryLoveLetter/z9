package acp

import (
	"encoding/json"
	"testing"
)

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
