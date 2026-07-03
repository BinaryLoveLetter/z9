package main

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/alaric-ai/alaric/internal/acp"
)

func TestRunInitializeWritesOnlyJSONRPCToStdout(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	input := strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"initialize"}` + "\n")
	if err := run(input, &stdout, &stderr); err != nil {
		t.Fatalf("run: %v", err)
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %q, want empty", stderr.String())
	}
	lines := strings.Split(strings.TrimSpace(stdout.String()), "\n")
	if len(lines) != 1 {
		t.Fatalf("stdout lines = %#v, want one", lines)
	}
	var resp acp.Response
	if err := json.Unmarshal([]byte(lines[0]), &resp); err != nil {
		t.Fatalf("stdout is not JSON-RPC JSON: %v\n%s", err, stdout.String())
	}
	if resp.JSONRPC != "2.0" || resp.Error != nil {
		t.Fatalf("unexpected response: %#v", resp)
	}
}

func TestRunInitializeExposesRemoteTransportAsNonExecuting(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	input := strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"initialize"}` + "\n")
	if err := run(input, &stdout, &stderr); err != nil {
		t.Fatalf("run: %v", err)
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %q, want empty", stderr.String())
	}
	var resp struct {
		JSONRPC string               `json:"jsonrpc"`
		Result  acp.InitializeResult `json:"result"`
		Error   *acp.ResponseError   `json:"error,omitempty"`
	}
	if err := json.Unmarshal(bytes.TrimSpace(stdout.Bytes()), &resp); err != nil {
		t.Fatalf("stdout is not JSON-RPC JSON: %v\n%s", err, stdout.String())
	}
	if resp.JSONRPC != "2.0" || resp.Error != nil {
		t.Fatalf("unexpected response: %#v", resp)
	}
	local := resp.Result.AgentCapabilities.Meta["alaric.local"]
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
		t.Fatalf("initialize must keep remote transport non-executing: %#v", local)
	}
}

func TestRunInitializeExposesRemoteAuthPolicyAsNonExecuting(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	input := strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"initialize"}` + "\n")
	if err := run(input, &stdout, &stderr); err != nil {
		t.Fatalf("run: %v", err)
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %q, want empty", stderr.String())
	}
	var resp struct {
		JSONRPC string               `json:"jsonrpc"`
		Result  acp.InitializeResult `json:"result"`
		Error   *acp.ResponseError   `json:"error,omitempty"`
	}
	if err := json.Unmarshal(bytes.TrimSpace(stdout.Bytes()), &resp); err != nil {
		t.Fatalf("stdout is not JSON-RPC JSON: %v\n%s", err, stdout.String())
	}
	if resp.JSONRPC != "2.0" || resp.Error != nil {
		t.Fatalf("unexpected response: %#v", resp)
	}
	local := resp.Result.AgentCapabilities.Meta["alaric.local"]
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
		local.RemoteEndpointPublished ||
		local.OpensNetworkListener ||
		local.AcceptsRemoteClient ||
		local.StoresRemoteAuthPayload ||
		local.StoresAuthenticationSecret ||
		local.StoresConnectionToken {
		t.Fatalf("initialize must keep remote auth policy non-executing: %#v", local)
	}
}

func TestRunInitializeExposesRemoteAuthWireAsNonExecuting(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	input := strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"initialize"}` + "\n")
	if err := run(input, &stdout, &stderr); err != nil {
		t.Fatalf("run: %v", err)
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %q, want empty", stderr.String())
	}
	var resp struct {
		JSONRPC string               `json:"jsonrpc"`
		Result  acp.InitializeResult `json:"result"`
		Error   *acp.ResponseError   `json:"error,omitempty"`
	}
	if err := json.Unmarshal(bytes.TrimSpace(stdout.Bytes()), &resp); err != nil {
		t.Fatalf("stdout is not JSON-RPC JSON: %v\n%s", err, stdout.String())
	}
	if resp.JSONRPC != "2.0" || resp.Error != nil {
		t.Fatalf("unexpected response: %#v", resp)
	}
	local := resp.Result.AgentCapabilities.Meta["alaric.local"]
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
		local.RemoteEndpointPublished ||
		local.OpensNetworkListener ||
		local.AcceptsRemoteClient ||
		local.StoresRemoteAuthChallenge ||
		local.StoresRemoteAuthResponse ||
		local.StoresRemoteAuthPayload ||
		local.StoresAuthenticationSecret ||
		local.StoresConnectionToken {
		t.Fatalf("initialize must keep remote auth wire non-executing: %#v", local)
	}
}

func TestRunInitializeExposesRemoteTransportStreamRoutingAsNonExecuting(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	input := strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"initialize"}` + "\n")
	if err := run(input, &stdout, &stderr); err != nil {
		t.Fatalf("run: %v", err)
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %q, want empty", stderr.String())
	}
	var resp struct {
		JSONRPC string               `json:"jsonrpc"`
		Result  acp.InitializeResult `json:"result"`
		Error   *acp.ResponseError   `json:"error,omitempty"`
	}
	if err := json.Unmarshal(bytes.TrimSpace(stdout.Bytes()), &resp); err != nil {
		t.Fatalf("stdout is not JSON-RPC JSON: %v\n%s", err, stdout.String())
	}
	if resp.JSONRPC != "2.0" || resp.Error != nil {
		t.Fatalf("unexpected response: %#v", resp)
	}
	local := resp.Result.AgentCapabilities.Meta["alaric.local"]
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
		local.RemoteEndpointPublished ||
		local.OpensNetworkListener ||
		local.AcceptsRemoteClient ||
		local.OpensConnectionStream ||
		local.OpensSessionStream ||
		local.ReplaysStreamMessages ||
		local.StoresRemoteStreamPayload ||
		local.StoresConnectionToken {
		t.Fatalf("initialize must keep remote transport stream routing non-executing: %#v", local)
	}
}

func TestRunInitializeExposesRemoteEndpointPublicationAsNonExecuting(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	input := strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"initialize"}` + "\n")
	if err := run(input, &stdout, &stderr); err != nil {
		t.Fatalf("run: %v", err)
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %q, want empty", stderr.String())
	}
	var resp struct {
		JSONRPC string               `json:"jsonrpc"`
		Result  acp.InitializeResult `json:"result"`
		Error   *acp.ResponseError   `json:"error,omitempty"`
	}
	if err := json.Unmarshal(bytes.TrimSpace(stdout.Bytes()), &resp); err != nil {
		t.Fatalf("stdout is not JSON-RPC JSON: %v\n%s", err, stdout.String())
	}
	if resp.JSONRPC != "2.0" || resp.Error != nil {
		t.Fatalf("unexpected response: %#v", resp)
	}
	local := resp.Result.AgentCapabilities.Meta["alaric.local"]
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
		local.RemoteEndpointPublished ||
		local.PublishesRemoteEndpoint ||
		local.OpensNetworkListener ||
		local.BindsNetworkAddress ||
		local.StartsHTTPServer ||
		local.StartsWebSocketServer ||
		local.AcceptsRemoteClient ||
		local.StoresRemoteTransportPayload ||
		local.StoresConnectionToken {
		t.Fatalf("initialize must keep remote transport endpoint publication non-executing: %#v", local)
	}
}

func TestRunSessionNewWritesAdapterLocalSessionID(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	request, err := json.Marshal(map[string]any{
		"jsonrpc": "2.0",
		"id":      "session-1",
		"method":  acp.MethodSessionNew,
		"params": map[string]any{
			"cwd":        t.TempDir(),
			"mcpServers": []any{},
		},
	})
	if err != nil {
		t.Fatalf("marshal request: %v", err)
	}
	input := strings.NewReader(string(request) + "\n")
	if err := run(input, &stdout, &stderr); err != nil {
		t.Fatalf("run: %v", err)
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %q, want empty", stderr.String())
	}
	lines := strings.Split(strings.TrimSpace(stdout.String()), "\n")
	if len(lines) != 1 {
		t.Fatalf("stdout lines = %#v, want one", lines)
	}
	var resp struct {
		JSONRPC string               `json:"jsonrpc"`
		Result  acp.NewSessionResult `json:"result"`
		Error   *acp.ResponseError   `json:"error,omitempty"`
	}
	if err := json.Unmarshal([]byte(lines[0]), &resp); err != nil {
		t.Fatalf("stdout is not JSON-RPC JSON: %v\n%s", err, stdout.String())
	}
	if resp.JSONRPC != "2.0" || resp.Error != nil {
		t.Fatalf("unexpected response: %#v", resp)
	}
	if !strings.HasPrefix(resp.Result.SessionID, "alaric-acp-session-") {
		t.Fatalf("sessionId = %q, want alaric-acp-session prefix", resp.Result.SessionID)
	}
	local := resp.Result.Meta["alaric.local"]
	if local.ExecutesPrompt || local.ExecutesTools || local.WritesFiles {
		t.Fatalf("session/new must stay non-executing: %#v", local)
	}
}

func TestRunSessionListWritesReadOnlyMetadata(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	sessionRequest, err := json.Marshal(map[string]any{
		"jsonrpc": "2.0",
		"id":      "session-1",
		"method":  acp.MethodSessionNew,
		"params": map[string]any{
			"cwd":        t.TempDir(),
			"mcpServers": []any{},
		},
	})
	if err != nil {
		t.Fatalf("marshal session request: %v", err)
	}
	listRequest, err := json.Marshal(map[string]any{
		"jsonrpc": "2.0",
		"id":      "list-1",
		"method":  acp.MethodSessionList,
		"params":  map[string]any{},
	})
	if err != nil {
		t.Fatalf("marshal list request: %v", err)
	}
	input := strings.NewReader(string(sessionRequest) + "\n" + string(listRequest) + "\n")
	if err := run(input, &stdout, &stderr); err != nil {
		t.Fatalf("run: %v", err)
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %q, want empty", stderr.String())
	}
	lines := strings.Split(strings.TrimSpace(stdout.String()), "\n")
	if len(lines) != 2 {
		t.Fatalf("stdout lines = %#v, want session/new and session/list responses", lines)
	}
	var resp struct {
		JSONRPC string                 `json:"jsonrpc"`
		Result  acp.ListSessionsResult `json:"result"`
		Error   *acp.ResponseError     `json:"error,omitempty"`
	}
	if err := json.Unmarshal([]byte(lines[1]), &resp); err != nil {
		t.Fatalf("stdout list response is not JSON-RPC JSON: %v\n%s", err, stdout.String())
	}
	if resp.JSONRPC != "2.0" || resp.Error != nil {
		t.Fatalf("unexpected list response: %#v", resp)
	}
	if len(resp.Result.Sessions) != 1 {
		t.Fatalf("sessions = %#v, want one", resp.Result.Sessions)
	}
	info := resp.Result.Sessions[0]
	if info.SessionID != "alaric-acp-session-000001" || info.CWD == "" || info.UpdatedAt == "" {
		t.Fatalf("unexpected session info: %#v", info)
	}
	local := resp.Result.Meta["alaric.local"]
	if !local.AdapterLocalOnly || local.ExecutesPrompt || local.ExecutesTools || local.WritesFiles ||
		local.StoresMessageBody || local.StoresPromptContent || local.StoresEventData ||
		local.StoresAuditInput || local.StoresDiffContent || local.StoresFileContent || local.StoresStdoutStderr {
		t.Fatalf("session/list must stay read-only and non-storing: %#v", local)
	}
}

func TestRunSessionUpdateRequestIsMethodNotFound(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	input := strings.NewReader(`{"jsonrpc":"2.0","id":"update-1","method":"session/update","params":{"sessionId":"local","update":{"sessionUpdate":"plan","entries":[]}}}` + "\n")
	if err := run(input, &stdout, &stderr); err != nil {
		t.Fatalf("run: %v", err)
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %q, want empty", stderr.String())
	}
	var resp acp.Response
	if err := json.Unmarshal(bytes.TrimSpace(stdout.Bytes()), &resp); err != nil {
		t.Fatalf("stdout is not JSON-RPC JSON: %v\n%s", err, stdout.String())
	}
	if resp.Error == nil || resp.Error.Code != acp.ErrorMethodNotFound {
		t.Fatalf("error = %#v, want method not found", resp.Error)
	}
}

func TestRunSessionLoadResumeRequestsAreMethodNotFound(t *testing.T) {
	for _, method := range []string{acp.MethodSessionLoad, acp.MethodSessionResume} {
		var stdout bytes.Buffer
		var stderr bytes.Buffer
		request, err := json.Marshal(map[string]any{
			"jsonrpc": "2.0",
			"id":      method + "-1",
			"method":  method,
			"params": map[string]any{
				"sessionId": "alaric-acp-session-000001",
				"message":   "never echo sk-testsecret123456789",
			},
		})
		if err != nil {
			t.Fatalf("marshal %s request: %v", method, err)
		}
		input := strings.NewReader(string(request) + "\n")
		if err := run(input, &stdout, &stderr); err != nil {
			t.Fatalf("run %s: %v", method, err)
		}
		if stderr.Len() != 0 {
			t.Fatalf("%s stderr = %q, want empty", method, stderr.String())
		}
		var resp acp.Response
		if err := json.Unmarshal(bytes.TrimSpace(stdout.Bytes()), &resp); err != nil {
			t.Fatalf("%s stdout is not JSON-RPC JSON: %v\n%s", method, err, stdout.String())
		}
		if resp.Error == nil || resp.Error.Code != acp.ErrorMethodNotFound {
			t.Fatalf("%s error = %#v, want method not found", method, resp.Error)
		}
		if strings.Contains(stdout.String(), "sk-testsecret123456789") {
			t.Fatalf("%s stdout leaked request payload: %s", method, stdout.String())
		}
	}
}

func TestRunSessionCancelNotificationWritesNoResponse(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	sessionRequest, err := json.Marshal(map[string]any{
		"jsonrpc": "2.0",
		"id":      "session-1",
		"method":  acp.MethodSessionNew,
		"params": map[string]any{
			"cwd":        t.TempDir(),
			"mcpServers": []any{},
		},
	})
	if err != nil {
		t.Fatalf("marshal session request: %v", err)
	}
	cancelNotification, err := json.Marshal(map[string]any{
		"jsonrpc": "2.0",
		"method":  acp.MethodSessionCancel,
		"params": map[string]any{
			"sessionId": "alaric-acp-session-000001",
		},
	})
	if err != nil {
		t.Fatalf("marshal cancel notification: %v", err)
	}
	input := strings.NewReader(string(sessionRequest) + "\n" + string(cancelNotification) + "\n")
	if err := run(input, &stdout, &stderr); err != nil {
		t.Fatalf("run: %v", err)
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %q, want empty", stderr.String())
	}
	lines := strings.Split(strings.TrimSpace(stdout.String()), "\n")
	if len(lines) != 1 {
		t.Fatalf("stdout lines = %#v, want one session/new response only", lines)
	}
}

func TestRunSessionCancelRequestIsInvalidRequest(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	input := strings.NewReader(`{"jsonrpc":"2.0","id":"cancel-1","method":"session/cancel","params":{"sessionId":"local"}}` + "\n")
	if err := run(input, &stdout, &stderr); err != nil {
		t.Fatalf("run: %v", err)
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %q, want empty", stderr.String())
	}
	var resp acp.Response
	if err := json.Unmarshal(bytes.TrimSpace(stdout.Bytes()), &resp); err != nil {
		t.Fatalf("stdout is not JSON-RPC JSON: %v\n%s", err, stdout.String())
	}
	if resp.Error == nil || resp.Error.Code != acp.ErrorInvalidRequest {
		t.Fatalf("error = %#v, want invalid request", resp.Error)
	}
}

func TestRunMalformedJSONWritesParseError(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	input := strings.NewReader(`{"jsonrpc":"2.0"` + "\n")
	if err := run(input, &stdout, &stderr); err != nil {
		t.Fatalf("run: %v", err)
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %q, want empty", stderr.String())
	}
	var resp acp.Response
	if err := json.Unmarshal(bytes.TrimSpace(stdout.Bytes()), &resp); err != nil {
		t.Fatalf("stdout is not JSON-RPC JSON: %v\n%s", err, stdout.String())
	}
	if resp.Error == nil || resp.Error.Code != acp.ErrorParseError {
		t.Fatalf("error = %#v, want parse error", resp.Error)
	}
}

func TestNoOpPromptRunnerRequiresExplicitEnablementInCLIContext(t *testing.T) {
	report, err := acp.NewACPNoOpPromptRunner().RunPrompt(context.Background(), acp.ACPPromptRunnerRequest{
		SessionID:    "alaric-acp-session-cli-000001",
		AdapterRunID: "alaric-acp-run-cli-000001",
		Source:       acp.MethodSessionPrompt,
	})
	if err != nil {
		t.Fatalf("RunPrompt: %v", err)
	}
	if report.Mode != "noop_runner_disabled" ||
		report.StopReason != acp.StopReasonRefusal ||
		report.NoOpEnabled ||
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
		report.StoresRunnerInput ||
		report.StoresRunnerOutput ||
		report.StoresToolOutput ||
		report.StoresFinalResponsePayload {
		t.Fatalf("CLI-visible no-op runner must stay disabled by default: %#v", report)
	}
}

func TestRunSessionPromptReturnsNonExecutingRefusal(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	sessionRequest, err := json.Marshal(map[string]any{
		"jsonrpc": "2.0",
		"id":      "session-1",
		"method":  acp.MethodSessionNew,
		"params": map[string]any{
			"cwd":        t.TempDir(),
			"mcpServers": []any{},
		},
	})
	if err != nil {
		t.Fatalf("marshal session request: %v", err)
	}
	promptRequest, err := json.Marshal(map[string]any{
		"jsonrpc": "2.0",
		"id":      "prompt-1",
		"method":  acp.MethodSessionPrompt,
		"params": map[string]any{
			"sessionId": "alaric-acp-session-000001",
			"prompt": []any{
				map[string]any{"type": "text", "text": "do work with sk-testsecret123456789"},
			},
		},
	})
	if err != nil {
		t.Fatalf("marshal prompt request: %v", err)
	}
	input := strings.NewReader(string(sessionRequest) + "\n" + string(promptRequest) + "\n")
	if err := run(input, &stdout, &stderr); err != nil {
		t.Fatalf("run: %v", err)
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %q, want empty", stderr.String())
	}
	lines := strings.Split(strings.TrimSpace(stdout.String()), "\n")
	if len(lines) != 3 {
		t.Fatalf("stdout lines = %#v, want session/new response, session/update notification, and session/prompt response", lines)
	}
	var update acp.SessionUpdateNotification
	if err := json.Unmarshal([]byte(lines[1]), &update); err != nil {
		t.Fatalf("stdout update notification is not JSON-RPC JSON: %v\n%s", err, stdout.String())
	}
	if update.Method != acp.MethodSessionUpdate || update.Params.SessionID != "alaric-acp-session-000001" {
		t.Fatalf("unexpected session/update notification: %#v", update)
	}
	if update.Params.Update.SessionUpdate != acp.SessionUpdatePlan || len(update.Params.Update.Entries) != 2 {
		t.Fatalf("unexpected session/update payload: %#v", update.Params.Update)
	}
	updateMeta := update.Params.Meta["alaric.local"]
	if updateMeta.ClientCallable ||
		!updateMeta.Redacted ||
		!updateMeta.PendingResponse ||
		updateMeta.RunID == "" ||
		updateMeta.PermissionBridgeMode != "non_executing_permission_bridge" ||
		updateMeta.ToolBoundaryMode != "non_executing_tool_boundary" ||
		updateMeta.RunnerPreflightMode != "non_executing_runner_preflight" ||
		updateMeta.RunnerConnectorMode != "non_executing_runner_connector_preflight" ||
		updateMeta.AgentMessageStreamMode != "non_executing_agent_message_redaction" ||
		updateMeta.ContentMappingMode != "non_executing_content_mapping_gate" ||
		updateMeta.CancelLifecycleMode != "non_executing_cancel_lifecycle_bridge" ||
		updateMeta.UpdateEmitterMode != "non_executing_update_emitter" ||
		updateMeta.AuditSinkMode != "non_executing_audit_sink" ||
		updateMeta.ConfirmationBrokerMode != "non_executing_confirmation_broker" ||
		updateMeta.PermissionRequestLifecycleMode != "non_executing_request_permission_lifecycle" ||
		updateMeta.PermissionWireMode != "non_executing_client_permission_wire" ||
		updateMeta.ExecutionHandoffMode != "non_executing_execution_handoff_dry_run" ||
		updateMeta.ModelRunnerContractMode != "non_executing_model_runner_contract_fixture" ||
		updateMeta.ToolRunnerContractMode != "non_executing_tool_runner_contract_fixture" ||
		updateMeta.RunnerEventStreamMode != "non_executing_runner_event_stream_fixture" ||
		updateMeta.StopReasonMappingMode != "non_executing_stop_reason_mapping_fixture" ||
		updateMeta.FinalResponseEnvelopeMode != "non_executing_final_response_envelope_fixture" ||
		updateMeta.RunnerExecutionDryRunMode != "non_executing_runner_execution_dry_run_coordinator" ||
		updateMeta.PromptRunnerActivationMode != "non_executing_prompt_runner_activation_gate" ||
		updateMeta.PromptRunnerActivationAuditMode != "non_executing_prompt_runner_activation_audit_trail" ||
		updateMeta.PromptRunnerActivationKillSwitchBindingMode != "non_executing_prompt_runner_activation_kill_switch_binding" ||
		updateMeta.PromptRunnerActivationReadinessMatrixMode != "non_executing_prompt_runner_activation_readiness_matrix" ||
		updateMeta.PromptRunnerActivationDryRunUnlockPolicyMode != "non_executing_prompt_runner_activation_dry_run_unlock_policy" ||
		updateMeta.PromptRunnerActivationImplementationEntryMode != "non_executing_prompt_runner_activation_implementation_entry" ||
		updateMeta.PromptRunnerNoOpActivationHarnessMode != "non_executing_prompt_runner_noop_activation_harness" ||
		updateMeta.PromptRunnerNoOpEventUpdateBridgeMode != "non_executing_prompt_runner_noop_event_update_bridge" ||
		updateMeta.PromptRunnerNoOpResponseFlushBridgeMode != "non_executing_prompt_runner_noop_response_flush_bridge" ||
		updateMeta.PromptRunnerRealRunReadinessReviewMode != "non_executing_prompt_runner_real_run_readiness_review" ||
		updateMeta.PromptRunnerRealRunActivationRehearsalGateMode != "non_executing_prompt_runner_real_run_activation_rehearsal_gate" ||
		updateMeta.PermissionRequestCount != 0 ||
		updateMeta.PendingPermissionRequestCount != 0 ||
		updateMeta.RunnerPreflightReady ||
		!updateMeta.RunnerPreflightBlocksExecution ||
		updateMeta.RunnerPreflightBlockedReasonCount != 56 ||
		updateMeta.RunnerPreflightEventMappingCount != 9 ||
		!updateMeta.RunnerConnectorReady ||
		!updateMeta.ModelRunnerConnectorSkeleton ||
		!updateMeta.ToolRunnerConnectorSkeleton ||
		!updateMeta.RunnerInputBoundaryReady ||
		!updateMeta.ModelRunnerDryRunReady ||
		!updateMeta.ToolRunnerDryRunReady ||
		updateMeta.RunnerDryRunBlockedReasonCount != 3 ||
		updateMeta.RunnerConnectorSummaryCount != 1 ||
		updateMeta.ModelRunnerConnected ||
		updateMeta.ToolRunnerConnected ||
		updateMeta.CallsModelRunner ||
		updateMeta.CallsToolRunner ||
		!updateMeta.AgentMessageStreamReady ||
		!updateMeta.AgentMessageChunkSkeleton ||
		!updateMeta.AgentMessageContentBlocked ||
		!updateMeta.AgentMessageForbiddenContentGate ||
		updateMeta.AgentMessageBlockedReasonCount != 3 ||
		updateMeta.AgentMessageRedactedChunkCount != 0 ||
		updateMeta.EmitsAgentMessageContent ||
		!updateMeta.DiffTerminalMappingReady ||
		!updateMeta.DiffContentMappingSkeleton ||
		!updateMeta.TerminalContentMappingSkeleton ||
		!updateMeta.DiffContentBlocked ||
		!updateMeta.TerminalContentBlocked ||
		!updateMeta.ContentMappingForbiddenContentGate ||
		updateMeta.ContentMappingBlockedReasonCount != 3 ||
		updateMeta.ContentMappingSummaryCount != 0 ||
		updateMeta.EmitsDiffContent ||
		updateMeta.EmitsTerminalContent ||
		!updateMeta.CancelLifecycleReady ||
		updateMeta.CancelRequestRecorded ||
		updateMeta.ActiveRunCancellationRecorded ||
		!updateMeta.PendingUpdateFlushReady ||
		!updateMeta.CancelledStopReasonBridge ||
		!updateMeta.CancelPendingPermissionRequests ||
		updateMeta.CancelLifecycleBlockedReasonCount != 0 ||
		updateMeta.CancelLifecycleSummaryCount != 0 ||
		updateMeta.InvokesAbortEndpoint ||
		updateMeta.SendsProcessSignal ||
		updateMeta.ExecutesRunCancellation ||
		!updateMeta.LocalDenyPriority ||
		!updateMeta.ExternalApprovalCannotBypassLocalPolicy ||
		updateMeta.ClientPermissionRequestEnabled ||
		updateMeta.ClientPermissionRequestSent ||
		!updateMeta.PendingPermissionRequestRegistry ||
		!updateMeta.PermissionRequestAskStateRecorded ||
		!updateMeta.PermissionRequestSelectedStateRecorded ||
		!updateMeta.PermissionRequestCancelledStateRecorded ||
		!updateMeta.PermissionRequestCancelLinked ||
		!updateMeta.ClientPermissionWireReady ||
		!updateMeta.ClientPermissionRequestWireSkeleton ||
		!updateMeta.ClientPermissionResponseWireSkeleton ||
		updateMeta.PermissionWireRequestRecorded ||
		updateMeta.PermissionWireResponseMapped ||
		!updateMeta.PermissionWireSelectedOutcomeMapped ||
		!updateMeta.PermissionWireCancelledOutcomeMapped ||
		!updateMeta.PermissionWireOptionIDBoundaryReady ||
		updateMeta.PermissionWireDispatchesClientRequest ||
		updateMeta.PermissionWireWaitsForClientResponse ||
		updateMeta.ClientPermissionResponseReceived ||
		updateMeta.PermissionWireBlockedReasonCount != 3 ||
		updateMeta.PermissionWireSummaryCount != 0 ||
		!updateMeta.ExecutionHandoffReady ||
		!updateMeta.ExecutionHandoffDryRunSkeleton ||
		!updateMeta.RunnerHandoffPlanReady ||
		!updateMeta.ModelExecutionHandoffReady ||
		!updateMeta.ToolExecutionHandoffReady ||
		!updateMeta.ExecutionBudgetBoundaryReady ||
		!updateMeta.ExecutionCancelBoundaryReady ||
		!updateMeta.ExecutionPermissionBoundaryReady ||
		updateMeta.ExecutionHandoffBlockedReasonCount != 3 ||
		updateMeta.ExecutionHandoffSummaryCount != 1 ||
		updateMeta.StartsModelRunner ||
		updateMeta.StartsToolRunner ||
		updateMeta.ModelExecutionStartEnabled ||
		updateMeta.ToolExecutionStartEnabled ||
		!updateMeta.ModelRunnerContractReady ||
		!updateMeta.ModelRunnerContractFixtureSkeleton ||
		!updateMeta.ModelRunnerInputContractReady ||
		!updateMeta.ModelRunnerOutputContractReady ||
		!updateMeta.ModelRunnerEventMappingReady ||
		!updateMeta.ModelRunnerBudgetBoundaryReady ||
		!updateMeta.ModelRunnerCancelBoundaryReady ||
		updateMeta.ModelRunnerContractBlockedReasonCount != 3 ||
		updateMeta.ModelRunnerContractSummaryCount != 1 ||
		updateMeta.ModelRunnerContractInvokesModel ||
		updateMeta.EmitsModelOutputContent ||
		!updateMeta.ToolRunnerContractReady ||
		!updateMeta.ToolRunnerContractFixtureSkeleton ||
		!updateMeta.ToolRunnerInputContractReady ||
		!updateMeta.ToolRunnerOutputContractReady ||
		!updateMeta.ToolRunnerEventMappingReady ||
		!updateMeta.ToolRunnerPermissionBoundaryReady ||
		!updateMeta.ToolRunnerCancelBoundaryReady ||
		updateMeta.ToolRunnerContractBlockedReasonCount != 3 ||
		updateMeta.ToolRunnerContractSummaryCount != 1 ||
		updateMeta.ToolRunnerContractInvokesTool ||
		updateMeta.EmitsToolOutputContent ||
		!updateMeta.RunnerEventStreamReady ||
		!updateMeta.RunnerEventStreamFixtureSkeleton ||
		!updateMeta.RunnerEventSequenceBoundaryReady ||
		!updateMeta.RunnerEventCancelBoundaryReady ||
		!updateMeta.RunnerEventModelMappingReady ||
		!updateMeta.RunnerEventToolMappingReady ||
		!updateMeta.RunnerEventUpdateMappingReady ||
		updateMeta.RunnerEventStreamBlockedReasonCount != 3 ||
		updateMeta.RunnerEventStreamSummaryCount != 1 ||
		updateMeta.RunnerEventStreamConsumesEvents ||
		updateMeta.EmitsRunnerEventContent ||
		!updateMeta.StopReasonMappingReady ||
		!updateMeta.StopReasonMappingFixtureSkeleton ||
		!updateMeta.StopReasonEndTurnReady ||
		!updateMeta.StopReasonRefusalReady ||
		!updateMeta.StopReasonCancelledReady ||
		!updateMeta.StopReasonMaxTokensReady ||
		!updateMeta.StopReasonMaxTurnRequestsReady ||
		!updateMeta.StopReasonErrorMappingReady ||
		updateMeta.StopReasonMappingBlockedReasonCount != 3 ||
		updateMeta.StopReasonMappingSummaryCount != 1 ||
		updateMeta.StopReasonMappingEndsPromptTurn ||
		updateMeta.StopReasonMappingConsumesRunnerCompletion ||
		updateMeta.EmitsStopReasonContent ||
		!updateMeta.FinalResponseEnvelopeReady ||
		!updateMeta.FinalResponseEnvelopeFixtureSkeleton ||
		!updateMeta.FinalResponsePendingFlushReady ||
		!updateMeta.FinalResponseStopReasonReady ||
		!updateMeta.FinalResponseMetaEnvelopeReady ||
		!updateMeta.FinalResponseUpdateFlushReady ||
		!updateMeta.FinalResponseCancelMappingReady ||
		updateMeta.FinalResponseEnvelopeBlockedReasonCount != 3 ||
		updateMeta.FinalResponseEnvelopeSummaryCount != 1 ||
		updateMeta.FinalResponseEnvelopeConsumesRunnerResult ||
		updateMeta.FinalResponseEnvelopeCompletesPrompt ||
		updateMeta.EmitsFinalResponseContent ||
		!updateMeta.RunnerExecutionDryRunReady ||
		!updateMeta.RunnerExecutionDryRunCoordinatorSkeleton ||
		!updateMeta.RunnerExecutionConnectorReady ||
		!updateMeta.RunnerExecutionHandoffReady ||
		!updateMeta.RunnerExecutionEventStreamReady ||
		!updateMeta.RunnerExecutionStopReasonReady ||
		!updateMeta.RunnerExecutionFinalResponseReady ||
		updateMeta.RunnerExecutionBlockedReasonCount != 4 ||
		updateMeta.RunnerExecutionSummaryCount != 1 ||
		updateMeta.RunnerExecutionDryRunCallsRunner ||
		updateMeta.RunnerExecutionDryRunConsumesEvents ||
		updateMeta.RunnerExecutionDryRunCompletesPrompt ||
		updateMeta.EmitsRunnerExecutionContent ||
		!updateMeta.PromptRunnerActivationGateReady ||
		!updateMeta.PromptRunnerActivationGateSkeleton ||
		!updateMeta.PromptRunnerActivationDryRunReady ||
		updateMeta.PromptRunnerActivationSwitchEnabled ||
		updateMeta.PromptRunnerActivationModelRunnerEnabled ||
		updateMeta.PromptRunnerActivationToolRunnerEnabled ||
		updateMeta.PromptRunnerActivationAllowed ||
		updateMeta.PromptRunnerActivationBlockedReasonCount != 4 ||
		updateMeta.PromptRunnerActivationSummaryCount != 1 ||
		updateMeta.PromptRunnerActivationStartsRunner ||
		updateMeta.PromptRunnerActivationPassesControlToRunner ||
		updateMeta.EmitsPromptRunnerActivationContent ||
		!updateMeta.PromptRunnerActivationAuditTrailReady ||
		!updateMeta.PromptRunnerActivationAuditTrailSkeleton ||
		!updateMeta.PromptRunnerActivationDecisionRecorded ||
		!updateMeta.PromptRunnerActivationKillSwitchRecorded ||
		!updateMeta.PromptRunnerActivationBlockedSummaryRecorded ||
		updateMeta.PromptRunnerActivationAuditBlockedReasonCount != 3 ||
		updateMeta.PromptRunnerActivationAuditSummaryCount != 1 ||
		updateMeta.PromptRunnerActivationAuditWritesExternal ||
		updateMeta.PromptRunnerActivationAuditStartsRunner ||
		updateMeta.EmitsPromptRunnerActivationAuditContent ||
		!updateMeta.PromptRunnerActivationKillSwitchBindingReady ||
		!updateMeta.PromptRunnerActivationKillSwitchBindingSkeleton ||
		!updateMeta.PromptRunnerActivationKillSwitchStateBound ||
		!updateMeta.PromptRunnerActivationKillSwitchConfigProbeReady ||
		!updateMeta.PromptRunnerActivationKillSwitchEnvProbeReady ||
		updateMeta.PromptRunnerActivationKillSwitchConfigStateBound ||
		updateMeta.PromptRunnerActivationKillSwitchEnvStateBound ||
		!updateMeta.PromptRunnerActivationKillSwitchDefaultEngaged ||
		!updateMeta.PromptRunnerActivationKillSwitchEngaged ||
		updateMeta.PromptRunnerActivationKillSwitchEnvVarPresent ||
		!updateMeta.PromptRunnerActivationKillSwitchBindingReadOnly ||
		updateMeta.PromptRunnerActivationKillSwitchBindingBlockedReasonCount != 3 ||
		updateMeta.PromptRunnerActivationKillSwitchBindingSummaryCount != 1 ||
		!updateMeta.PromptRunnerActivationKillSwitchBindingReadsConfig ||
		!updateMeta.PromptRunnerActivationKillSwitchBindingReadsEnv ||
		updateMeta.PromptRunnerActivationKillSwitchBindingWritesConfig ||
		updateMeta.PromptRunnerActivationKillSwitchBindingStartsRunner ||
		updateMeta.EmitsPromptRunnerActivationKillSwitchBindingContent ||
		!updateMeta.PromptRunnerActivationReadinessMatrixReady ||
		!updateMeta.PromptRunnerActivationReadinessMatrixSkeleton ||
		!updateMeta.PromptRunnerActivationReadinessMatrixEvaluatesKillSwitch ||
		!updateMeta.PromptRunnerActivationReadinessMatrixEvaluatesActivation ||
		!updateMeta.PromptRunnerActivationReadinessMatrixEvaluatesModelRunner ||
		!updateMeta.PromptRunnerActivationReadinessMatrixEvaluatesToolRunner ||
		updateMeta.PromptRunnerActivationReadinessMatrixKillSwitchDisengaged ||
		updateMeta.PromptRunnerActivationReadinessMatrixActivationGateOpen ||
		updateMeta.PromptRunnerActivationReadinessMatrixModelRunnerEnabled ||
		updateMeta.PromptRunnerActivationReadinessMatrixToolRunnerEnabled ||
		updateMeta.PromptRunnerActivationReadinessMatrixAllowsActivation ||
		!updateMeta.PromptRunnerActivationReadinessMatrixBlocksActivation ||
		updateMeta.PromptRunnerActivationReadinessMatrixBlockedReasonCount != 4 ||
		updateMeta.PromptRunnerActivationReadinessMatrixRowCount != 4 ||
		updateMeta.PromptRunnerActivationReadinessMatrixSummaryCount != 1 ||
		updateMeta.PromptRunnerActivationReadinessMatrixStartsRunner ||
		updateMeta.PromptRunnerActivationReadinessMatrixPassesControl ||
		updateMeta.EmitsPromptRunnerActivationReadinessMatrixContent ||
		!updateMeta.PromptRunnerActivationDryRunUnlockPolicyReady ||
		!updateMeta.PromptRunnerActivationDryRunUnlockPolicySkeleton ||
		!updateMeta.PromptRunnerActivationDryRunUnlockPolicyEvaluatesReadinessMatrix ||
		!updateMeta.PromptRunnerActivationDryRunUnlockPolicyEvaluatesUnlockSwitch ||
		!updateMeta.PromptRunnerActivationDryRunUnlockPolicyEvaluatesRollbackSwitch ||
		updateMeta.PromptRunnerActivationDryRunUnlockPolicyMatrixAllowsActivation ||
		updateMeta.PromptRunnerActivationDryRunUnlockPolicyDryRunUnlockSwitchEnabled ||
		updateMeta.PromptRunnerActivationDryRunUnlockPolicyRollbackSwitchEnabled ||
		updateMeta.PromptRunnerActivationDryRunUnlockPolicyAllowsDryRunUnlock ||
		!updateMeta.PromptRunnerActivationDryRunUnlockPolicyBlocksDryRunUnlock ||
		updateMeta.PromptRunnerActivationDryRunUnlockPolicyBlockedReasonCount != 3 ||
		updateMeta.PromptRunnerActivationDryRunUnlockPolicyCheckCount != 3 ||
		updateMeta.PromptRunnerActivationDryRunUnlockPolicySummaryCount != 1 ||
		updateMeta.PromptRunnerActivationDryRunUnlockPolicyStartsRunner ||
		updateMeta.PromptRunnerActivationDryRunUnlockPolicyPassesControl ||
		updateMeta.EmitsPromptRunnerActivationDryRunUnlockPolicyContent ||
		updateMeta.PromptRunnerActivationImplementationEntryReady ||
		!updateMeta.PromptRunnerActivationImplementationEntrySkeleton ||
		updateMeta.PromptRunnerActivationImplementationEntryAllowed ||
		updateMeta.PromptRunnerActivationImplementationEntryMethodCallable ||
		!updateMeta.PromptRunnerActivationImplementationEntryEvaluatesActivationGate ||
		!updateMeta.PromptRunnerActivationImplementationEntryEvaluatesKillSwitch ||
		!updateMeta.PromptRunnerActivationImplementationEntryEvaluatesDryRunUnlock ||
		!updateMeta.PromptRunnerActivationImplementationEntryEvaluatesImplementation ||
		!updateMeta.PromptRunnerActivationImplementationEntryEvaluatesRollbackPlan ||
		!updateMeta.PromptRunnerActivationImplementationEntryEvaluatesRemoteEndpoint ||
		!updateMeta.PromptRunnerActivationImplementationEntryActivationGateFailClosed ||
		updateMeta.PromptRunnerActivationImplementationEntryKillSwitchDisengaged ||
		!updateMeta.PromptRunnerActivationImplementationEntryDryRunUnlockReady ||
		updateMeta.PromptRunnerActivationImplementationEntryImplementationEnabled ||
		updateMeta.PromptRunnerActivationImplementationEntryRollbackSwitchEnabled ||
		updateMeta.PromptRunnerActivationImplementationEntryRollbackPlanReady ||
		updateMeta.PromptRunnerActivationImplementationEntryLocalOnlyBoundaryReady ||
		updateMeta.PromptRunnerActivationImplementationEntryOperatorConfirmation ||
		!updateMeta.PromptRunnerActivationImplementationEntryRemoteEndpointClosed ||
		!updateMeta.PromptRunnerActivationImplementationEntryNoStorePolicyReady ||
		updateMeta.PromptRunnerActivationImplementationEntryTestGateReady ||
		updateMeta.PromptRunnerActivationImplementationEntryBlockedReasonCount != 7 ||
		updateMeta.PromptRunnerActivationImplementationEntryCheckCount != 27 ||
		updateMeta.PromptRunnerActivationImplementationEntrySummaryCount != 1 ||
		updateMeta.PromptRunnerActivationImplementationEntryStartsRunner ||
		updateMeta.PromptRunnerActivationImplementationEntryPassesControl ||
		updateMeta.EmitsPromptRunnerActivationImplementationEntryContent ||
		updateMeta.PromptRunnerNoOpActivationHarnessReady ||
		!updateMeta.PromptRunnerNoOpActivationHarnessSkeleton ||
		updateMeta.PromptRunnerNoOpActivationHarnessAllowed ||
		updateMeta.PromptRunnerNoOpActivationHarnessMethodCallable ||
		!updateMeta.PromptRunnerNoOpActivationHarnessEvaluatesImplementationEntry ||
		updateMeta.PromptRunnerNoOpActivationHarnessImplementationEntryReady ||
		updateMeta.PromptRunnerNoOpActivationHarnessSwitchEnabled ||
		updateMeta.PromptRunnerNoOpActivationHarnessAdapterWiringReady ||
		updateMeta.PromptRunnerNoOpActivationHarnessRollbackBindingReady ||
		updateMeta.PromptRunnerNoOpActivationHarnessAuditBindingReady ||
		updateMeta.PromptRunnerNoOpActivationHarnessUpdateBindingReady ||
		updateMeta.PromptRunnerNoOpActivationHarnessCancelBindingReady ||
		updateMeta.PromptRunnerNoOpActivationHarnessPermissionBoundaryReady ||
		updateMeta.PromptRunnerNoOpActivationHarnessResultEnvelopeReady ||
		updateMeta.PromptRunnerNoOpActivationHarnessCompletionPolicyReady ||
		!updateMeta.PromptRunnerNoOpActivationHarnessNoStorePolicyReady ||
		updateMeta.PromptRunnerNoOpActivationHarnessBlockedReasonCount != 10 ||
		updateMeta.PromptRunnerNoOpActivationHarnessCheckCount != 23 ||
		updateMeta.PromptRunnerNoOpActivationHarnessSummaryCount != 1 ||
		updateMeta.PromptRunnerNoOpActivationHarnessStartsRunner ||
		updateMeta.PromptRunnerNoOpActivationHarnessPassesControl ||
		updateMeta.PromptRunnerNoOpActivationHarnessCallsModelRunner ||
		updateMeta.PromptRunnerNoOpActivationHarnessCallsToolRunner ||
		updateMeta.PromptRunnerNoOpActivationHarnessStartsModelRunner ||
		updateMeta.PromptRunnerNoOpActivationHarnessStartsToolRunner ||
		updateMeta.EmitsPromptRunnerNoOpActivationHarnessContent ||
		!updateMeta.ToolStatusUpdateSkeleton ||
		!updateMeta.UsageUpdateSkeleton ||
		!updateMeta.SessionInfoUpdateSkeleton ||
		!updateMeta.ToolResultSummarySkeleton ||
		!updateMeta.RawInputOutputBlocked ||
		!updateMeta.ToolContentBlocked ||
		!updateMeta.AuditSummarySkeleton ||
		!updateMeta.AuditMethodRecorded ||
		!updateMeta.AuditRunIDRecorded ||
		!updateMeta.AuditToolKindRecorded ||
		!updateMeta.AuditDecisionRecorded ||
		!updateMeta.AuditStopReasonRecorded ||
		!updateMeta.AuditCountsRecorded ||
		!updateMeta.AuditErrorClassRecorded ||
		!updateMeta.ConfirmationAskStateRecorded ||
		!updateMeta.ConfirmationSelectedStateRecorded ||
		!updateMeta.ConfirmationCancelledStateRecorded ||
		!updateMeta.LocalPolicyAuthoritative ||
		!updateMeta.ExternalSelectedRequiresLocalConfirm ||
		!updateMeta.ConfirmationAuditLinked ||
		updateMeta.ExecutesTools ||
		updateMeta.WritesFiles ||
		updateMeta.StoresPromptContent ||
		updateMeta.StoresEventData ||
		updateMeta.StoresAuditInput ||
		updateMeta.StoresRunnerInput ||
		updateMeta.StoresModelInput ||
		updateMeta.StoresToolInput ||
		updateMeta.StoresAgentMessageContent ||
		updateMeta.StoresEventMappingContent ||
		updateMeta.StoresPermissionRequestPayload ||
		updateMeta.StoresPermissionOptionNames ||
		updateMeta.StoresPermissionWirePayload ||
		updateMeta.StoresPermissionWireResponse ||
		updateMeta.StoresExecutionHandoffPayload ||
		updateMeta.StoresExecutionBudget ||
		updateMeta.StoresModelRunnerRequest ||
		updateMeta.StoresModelRunnerResponse ||
		updateMeta.StoresModelRunnerEventPayload ||
		updateMeta.StoresToolRunnerRequest ||
		updateMeta.StoresToolRunnerResponse ||
		updateMeta.StoresToolRunnerEventPayload ||
		updateMeta.StoresRunnerEventPayload ||
		updateMeta.StoresStopReasonPayload ||
		updateMeta.StoresFinalResponsePayload ||
		updateMeta.StoresRunnerExecutionPayload ||
		updateMeta.StoresPromptRunnerActivationPayload ||
		updateMeta.StoresPromptRunnerActivationAuditPayload ||
		updateMeta.StoresPromptRunnerActivationKillSwitchBindingPayload ||
		updateMeta.StoresPromptRunnerActivationReadinessMatrixPayload ||
		updateMeta.StoresPromptRunnerActivationDryRunUnlockPolicyPayload ||
		updateMeta.StoresPromptRunnerActivationImplementationEntryPayload ||
		updateMeta.StoresPromptRunnerNoOpActivationHarnessPayload ||
		updateMeta.StoresPromptRunnerNoOpEventUpdateBridgePayload ||
		updateMeta.StoresPromptRunnerNoOpResponseFlushBridgePayload ||
		updateMeta.StoresPromptRunnerRealRunReadinessReviewPayload ||
		updateMeta.StoresPromptRunnerRealRunActivationRehearsalGatePayload ||
		updateMeta.StoresPromptRunnerOperatorEnablementChecklistPayload ||
		updateMeta.StoresPromptRunnerControlledActivationEntryPayload ||
		updateMeta.StoresPromptTurnRunRegistryRetentionPurgeAuditExportPayload ||
		updateMeta.StoresPromptTurnRunRegistryRetentionPurgeAuditExportReviewPayload ||
		updateMeta.StoresPromptTurnRunRegistryRetentionPurgeAuditExportPublishPayload ||
		updateMeta.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePayload ||
		updateMeta.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewPayload ||
		updateMeta.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishPayload ||
		updateMeta.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewPayload ||
		updateMeta.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizePayload ||
		updateMeta.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalPayload ||
		updateMeta.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewPayload ||
		updateMeta.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalPayload ||
		updateMeta.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpPayload ||
		updateMeta.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationPayload ||
		updateMeta.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpPayload ||
		updateMeta.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalPayload ||
		updateMeta.StoresCancelRequestPayload ||
		updateMeta.StoresRawInput ||
		updateMeta.StoresRawOutput ||
		updateMeta.StoresUsageCost {
		t.Fatalf("unexpected update meta: %#v", updateMeta)
	}
	assertCLIUpdateNoOpEventUpdateBridgeBlocked(t, updateMeta)
	assertCLIUpdateNoOpResponseFlushBridgeBlocked(t, updateMeta)
	assertCLIUpdateRealRunReadinessReviewBlocked(t, updateMeta)
	assertCLIUpdateRealRunActivationRehearsalGateBlocked(t, updateMeta)
	assertCLIUpdateOperatorEnablementChecklistBlocked(t, updateMeta)
	assertCLIUpdateControlledActivationEntryBlocked(t, updateMeta)
	assertCLIUpdateAdapterWiringProofBlocked(t, updateMeta)
	assertCLIUpdateAdapterInvocationQuarantineBlocked(t, updateMeta)
	assertCLIUpdateAdapterResultQuarantineBlocked(t, updateMeta)
	assertCLIUpdateResponseDispatchQuarantineBlocked(t, updateMeta)
	assertCLIUpdatePromptTurnCompletionQuarantineBlocked(t, updateMeta)
	assertCLIUpdatePromptTurnFinalResponseHandoffBlocked(t, updateMeta)
	assertCLIUpdatePromptTurnResponseCommitQuarantineBlocked(t, updateMeta)
	assertCLIUpdatePromptTurnTerminalResponseDeliveryBlocked(t, updateMeta)
	assertCLIUpdatePromptTurnCompletionStateCommitBlocked(t, updateMeta)
	assertCLIUpdatePromptTurnLifecycleCloseBlocked(t, updateMeta)
	assertCLIUpdatePromptTurnRunRegistryFinalizerBlocked(t, updateMeta)
	assertCLIUpdatePromptTurnRunRegistryCloseCommitBlocked(t, updateMeta)
	assertCLIUpdatePromptTurnRunRegistryCleanupAuditBlocked(t, updateMeta)
	assertCLIUpdatePromptTurnRunRegistryRetentionPolicyBlocked(t, updateMeta)
	assertCLIUpdatePromptTurnRunRegistryRetentionExpiryReviewBlocked(t, updateMeta)
	assertCLIUpdatePromptTurnRunRegistryRetentionPurgeRehearsalBlocked(t, updateMeta)
	assertCLIUpdatePromptTurnRunRegistryRetentionPurgeCommitBlocked(t, updateMeta)
	assertCLIUpdatePromptTurnRunRegistryRetentionPurgeAuditTrailBlocked(t, updateMeta)
	assertCLIUpdatePromptTurnRunRegistryRetentionPurgeAuditExportBlocked(t, updateMeta)
	assertCLIUpdatePromptTurnRunRegistryRetentionPurgeAuditExportReviewBlocked(t, updateMeta)
	assertCLIUpdatePromptTurnRunRegistryRetentionPurgeAuditExportPublishBlocked(t, updateMeta)
	assertCLIUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchiveBlocked(t, updateMeta)
	assertCLIUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewBlocked(t, updateMeta)
	assertCLIUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishBlocked(t, updateMeta)
	assertCLIUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewBlocked(t, updateMeta)
	assertCLIUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeBlocked(t, updateMeta)
	assertCLIUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalBlocked(t, updateMeta)
	assertCLIUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewBlocked(t, updateMeta)
	assertCLIUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalBlocked(t, updateMeta)
	assertCLIUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpBlocked(t, updateMeta)
	assertCLIUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationBlocked(t, updateMeta)
	assertCLIUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpBlocked(t, updateMeta)
	assertCLIUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalBlocked(t, updateMeta)
	assertCLIUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewBlocked(t, updateMeta)
	assertCLIUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpBlocked(t, updateMeta)
	assertCLIUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalBlocked(t, updateMeta)
	assertCLIUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpBlocked(t, updateMeta)
	assertCLIUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalBlocked(t, updateMeta)
	assertCLIUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpBlocked(t, updateMeta)
	assertCLIUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalBlocked(t, updateMeta)
	assertCLIUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpBlocked(t, updateMeta)
	assertCLIUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalBlocked(t, updateMeta)
	assertCLIUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpBlocked(t, updateMeta)
	assertCLIUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalBlocked(t, updateMeta)
	assertCLIUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpBlocked(t, updateMeta)
	var resp struct {
		JSONRPC string             `json:"jsonrpc"`
		Result  acp.PromptResponse `json:"result"`
		Error   *acp.ResponseError `json:"error,omitempty"`
	}
	if err := json.Unmarshal([]byte(lines[2]), &resp); err != nil {
		t.Fatalf("stdout prompt response is not JSON-RPC JSON: %v\n%s", err, stdout.String())
	}
	if resp.JSONRPC != "2.0" || resp.Error != nil {
		t.Fatalf("unexpected prompt response: %#v", resp)
	}
	if resp.Result.StopReason != acp.StopReasonRefusal {
		t.Fatalf("stopReason = %q, want refusal", resp.Result.StopReason)
	}
	local := resp.Result.Meta["alaric.local"]
	if !local.PendingResponseFlushed || local.PendingUpdatesFlushed != 1 || !local.CancelLookupEnabled ||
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
		local.PromptRunnerNoOpResponseFlushBridgeMode != "non_executing_prompt_runner_noop_response_flush_bridge" ||
		local.PromptRunnerRealRunReadinessReviewMode != "non_executing_prompt_runner_real_run_readiness_review" ||
		local.PromptRunnerRealRunActivationRehearsalGateMode != "non_executing_prompt_runner_real_run_activation_rehearsal_gate" ||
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
		local.PromptRunnerActivationImplementationEntryReady ||
		!local.PromptRunnerActivationImplementationEntrySkeleton ||
		local.PromptRunnerActivationImplementationEntryAllowed ||
		local.PromptRunnerActivationImplementationEntryMethodCallable ||
		!local.PromptRunnerActivationImplementationEntryEvaluatesActivationGate ||
		!local.PromptRunnerActivationImplementationEntryEvaluatesKillSwitch ||
		!local.PromptRunnerActivationImplementationEntryEvaluatesDryRunUnlock ||
		!local.PromptRunnerActivationImplementationEntryEvaluatesImplementation ||
		!local.PromptRunnerActivationImplementationEntryEvaluatesRollbackPlan ||
		!local.PromptRunnerActivationImplementationEntryEvaluatesRemoteEndpoint ||
		!local.PromptRunnerActivationImplementationEntryActivationGateFailClosed ||
		local.PromptRunnerActivationImplementationEntryKillSwitchDisengaged ||
		!local.PromptRunnerActivationImplementationEntryDryRunUnlockReady ||
		local.PromptRunnerActivationImplementationEntryImplementationEnabled ||
		local.PromptRunnerActivationImplementationEntryRollbackSwitchEnabled ||
		local.PromptRunnerActivationImplementationEntryRollbackPlanReady ||
		local.PromptRunnerActivationImplementationEntryLocalOnlyBoundaryReady ||
		local.PromptRunnerActivationImplementationEntryOperatorConfirmation ||
		!local.PromptRunnerActivationImplementationEntryRemoteEndpointClosed ||
		!local.PromptRunnerActivationImplementationEntryNoStorePolicyReady ||
		local.PromptRunnerActivationImplementationEntryTestGateReady ||
		local.PromptRunnerActivationImplementationEntryBlockedReasonCount != 7 ||
		local.PromptRunnerActivationImplementationEntryCheckCount != 27 ||
		local.PromptRunnerActivationImplementationEntrySummaryCount != 1 ||
		local.PromptRunnerActivationImplementationEntryStartsRunner ||
		local.PromptRunnerActivationImplementationEntryPassesControl ||
		local.EmitsPromptRunnerActivationImplementationEntryContent ||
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
		local.ExecutesPrompt || local.ExecutesTools || local.WritesFiles || local.StoresPromptContent || local.StoresMessageBody ||
		local.StoresEventData || local.StoresAuditInput ||
		local.StoresRunnerInput || local.StoresModelInput || local.StoresToolInput ||
		local.StoresAgentMessageContent || local.StoresEventMappingContent ||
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
		local.StoresCancelRequestPayload ||
		local.StoresRawInput || local.StoresRawOutput || local.StoresUsageCost {
		t.Fatalf("session/prompt must stay non-executing and non-storing: %#v", local)
	}
	assertCLIPromptNoOpEventUpdateBridgeBlocked(t, local)
	assertCLIPromptNoOpResponseFlushBridgeBlocked(t, local)
	assertCLIPromptRealRunReadinessReviewBlocked(t, local)
	assertCLIPromptRealRunActivationRehearsalGateBlocked(t, local)
	assertCLIPromptOperatorEnablementChecklistBlocked(t, local)
	assertCLIPromptControlledActivationEntryBlocked(t, local)
	assertCLIPromptAdapterWiringProofBlocked(t, local)
	assertCLIPromptAdapterInvocationQuarantineBlocked(t, local)
	assertCLIPromptAdapterResultQuarantineBlocked(t, local)
	assertCLIPromptResponseDispatchQuarantineBlocked(t, local)
	assertCLIPromptTurnCompletionQuarantineBlocked(t, local)
	assertCLIPromptTurnFinalResponseHandoffBlocked(t, local)
	assertCLIPromptTurnResponseCommitQuarantineBlocked(t, local)
	assertCLIPromptTurnTerminalResponseDeliveryBlocked(t, local)
	assertCLIPromptTurnCompletionStateCommitBlocked(t, local)
	assertCLIPromptTurnLifecycleCloseBlocked(t, local)
	assertCLIPromptTurnRunRegistryFinalizerBlocked(t, local)
	assertCLIPromptTurnRunRegistryCloseCommitBlocked(t, local)
	assertCLIPromptTurnRunRegistryCleanupAuditBlocked(t, local)
	assertCLIPromptTurnRunRegistryRetentionPolicyBlocked(t, local)
	assertCLIPromptTurnRunRegistryRetentionExpiryReviewBlocked(t, local)
	assertCLIPromptTurnRunRegistryRetentionPurgeRehearsalBlocked(t, local)
	assertCLIPromptTurnRunRegistryRetentionPurgeCommitBlocked(t, local)
	assertCLIPromptTurnRunRegistryRetentionPurgeAuditTrailBlocked(t, local)
	assertCLIPromptTurnRunRegistryRetentionPurgeAuditExportBlocked(t, local)
	assertCLIPromptTurnRunRegistryRetentionPurgeAuditExportReviewBlocked(t, local)
	assertCLIPromptTurnRunRegistryRetentionPurgeAuditExportPublishBlocked(t, local)
	assertCLIPromptTurnRunRegistryRetentionPurgeAuditExportArchiveBlocked(t, local)
	assertCLIPromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewBlocked(t, local)
	assertCLIPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishBlocked(t, local)
	assertCLIPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewBlocked(t, local)
	assertCLIPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeBlocked(t, local)
	assertCLIPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalBlocked(t, local)
	assertCLIPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewBlocked(t, local)
	assertCLIPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalBlocked(t, local)
	assertCLIPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpBlocked(t, local)
	assertCLIPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationBlocked(t, local)
	assertCLIPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpBlocked(t, local)
	assertCLIPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalBlocked(t, local)
	assertCLIPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewBlocked(t, local)
	assertCLIPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpBlocked(t, local)
	assertCLIPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalBlocked(t, local)
	assertCLIPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpBlocked(t, local)
	assertCLIPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalBlocked(t, local)
	assertCLIPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpBlocked(t, local)
	assertCLIPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalBlocked(t, local)
	assertCLIPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpBlocked(t, local)
	assertCLIPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalBlocked(t, local)
	assertCLIPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpBlocked(t, local)
	assertCLIPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalBlocked(t, local)
	if strings.Contains(stdout.String(), "sk-testsecret") {
		t.Fatalf("stdout leaked prompt text: %s", stdout.String())
	}
}

func assertCLIUpdateNoOpEventUpdateBridgeBlocked(t *testing.T, local acp.SessionUpdateLocalMeta) {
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
		t.Fatalf("unexpected CLI no-op event/update bridge meta: %#v", local)
	}
}

func assertCLIUpdateNoOpResponseFlushBridgeBlocked(t *testing.T, local acp.SessionUpdateLocalMeta) {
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
		t.Fatalf("unexpected CLI no-op response flush bridge meta: %#v", local)
	}
}

func assertCLIUpdateRealRunReadinessReviewBlocked(t *testing.T, local acp.SessionUpdateLocalMeta) {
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
		t.Fatalf("unexpected CLI real-run readiness review meta: %#v", local)
	}
}

func assertCLIUpdateRealRunActivationRehearsalGateBlocked(t *testing.T, local acp.SessionUpdateLocalMeta) {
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
		t.Fatalf("unexpected CLI real-run activation rehearsal gate meta: %#v", local)
	}
}

func assertCLIUpdateOperatorEnablementChecklistBlocked(t *testing.T, local acp.SessionUpdateLocalMeta) {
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
		t.Fatalf("unexpected CLI update operator enablement checklist meta: %#v", local)
	}
}

func assertCLIUpdateControlledActivationEntryBlocked(t *testing.T, local acp.SessionUpdateLocalMeta) {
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
		t.Fatalf("unexpected CLI update controlled activation entry meta: %#v", local)
	}
}

func assertCLIUpdateAdapterWiringProofBlocked(t *testing.T, local acp.SessionUpdateLocalMeta) {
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
		t.Fatalf("unexpected CLI update adapter wiring proof meta: %#v", local)
	}
}

func assertCLIUpdateAdapterInvocationQuarantineBlocked(t *testing.T, local acp.SessionUpdateLocalMeta) {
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
		t.Fatalf("unexpected CLI update adapter invocation quarantine meta: %#v", local)
	}
}

func assertCLIUpdateAdapterResultQuarantineBlocked(t *testing.T, local acp.SessionUpdateLocalMeta) {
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
		t.Fatalf("unexpected CLI update adapter result quarantine meta: %#v", local)
	}
}

func assertCLIUpdateResponseDispatchQuarantineBlocked(t *testing.T, local acp.SessionUpdateLocalMeta) {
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
		t.Fatalf("unexpected CLI update response dispatch quarantine meta: %#v", local)
	}
}

func assertCLIUpdatePromptTurnCompletionQuarantineBlocked(t *testing.T, local acp.SessionUpdateLocalMeta) {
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
		t.Fatalf("unexpected CLI update prompt turn completion quarantine meta: %#v", local)
	}
}

func assertCLIUpdatePromptTurnFinalResponseHandoffBlocked(t *testing.T, local acp.SessionUpdateLocalMeta) {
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
		t.Fatalf("unexpected CLI update prompt turn final response handoff meta: %#v", local)
	}
}

func assertCLIUpdatePromptTurnResponseCommitQuarantineBlocked(t *testing.T, local acp.SessionUpdateLocalMeta) {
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
		t.Fatalf("unexpected CLI update prompt turn response commit quarantine meta: %#v", local)
	}
}

func assertCLIUpdatePromptTurnTerminalResponseDeliveryBlocked(t *testing.T, local acp.SessionUpdateLocalMeta) {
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
		t.Fatalf("unexpected CLI update prompt turn terminal response delivery meta: %#v", local)
	}
}

func assertCLIUpdatePromptTurnCompletionStateCommitBlocked(t *testing.T, local acp.SessionUpdateLocalMeta) {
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
		t.Fatalf("unexpected CLI update prompt turn completion state commit meta: %#v", local)
	}
}

func assertCLIUpdatePromptTurnLifecycleCloseBlocked(t *testing.T, local acp.SessionUpdateLocalMeta) {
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
		t.Fatalf("unexpected CLI update prompt turn lifecycle close meta: %#v", local)
	}
}

func assertCLIUpdatePromptTurnRunRegistryFinalizerBlocked(t *testing.T, local acp.SessionUpdateLocalMeta) {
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
		t.Fatalf("unexpected CLI update prompt turn run registry finalizer meta: %#v", local)
	}
}

func assertCLIUpdatePromptTurnRunRegistryCloseCommitBlocked(t *testing.T, local acp.SessionUpdateLocalMeta) {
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
		t.Fatalf("unexpected CLI update prompt turn run registry close commit meta: %#v", local)
	}
}

func assertCLIUpdatePromptTurnRunRegistryCleanupAuditBlocked(t *testing.T, local acp.SessionUpdateLocalMeta) {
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
		t.Fatalf("unexpected CLI update prompt turn run registry cleanup audit meta: %#v", local)
	}
}

func assertCLIUpdatePromptTurnRunRegistryRetentionPolicyBlocked(t *testing.T, local acp.SessionUpdateLocalMeta) {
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
		t.Fatalf("unexpected CLI update prompt turn run registry retention policy meta: %#v", local)
	}
}

func assertCLIUpdatePromptTurnRunRegistryRetentionExpiryReviewBlocked(t *testing.T, local acp.SessionUpdateLocalMeta) {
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
		t.Fatalf("unexpected CLI update prompt turn run registry retention expiry review meta: %#v", local)
	}
}

func assertCLIUpdatePromptTurnRunRegistryRetentionPurgeRehearsalBlocked(t *testing.T, local acp.SessionUpdateLocalMeta) {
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
		t.Fatalf("unexpected CLI update prompt turn run registry retention purge rehearsal meta: %#v", local)
	}
}

func assertCLIUpdatePromptTurnRunRegistryRetentionPurgeCommitBlocked(t *testing.T, local acp.SessionUpdateLocalMeta) {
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
		t.Fatalf("unexpected CLI update prompt turn run registry retention purge commit meta: %#v", local)
	}
}

func assertCLIUpdatePromptTurnRunRegistryRetentionPurgeAuditTrailBlocked(t *testing.T, local acp.SessionUpdateLocalMeta) {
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
		t.Fatalf("unexpected CLI update prompt turn run registry retention purge audit trail meta: %#v", local)
	}
}

func assertCLIUpdatePromptTurnRunRegistryRetentionPurgeAuditExportBlocked(t *testing.T, local acp.SessionUpdateLocalMeta) {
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
		t.Fatalf("unexpected CLI update prompt turn run registry retention purge audit export meta: %#v", local)
	}
}

func assertCLIUpdatePromptTurnRunRegistryRetentionPurgeAuditExportReviewBlocked(t *testing.T, local acp.SessionUpdateLocalMeta) {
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
		t.Fatalf("unexpected CLI update prompt turn run registry retention purge audit export review meta: %#v", local)
	}
}

func assertCLIUpdatePromptTurnRunRegistryRetentionPurgeAuditExportPublishBlocked(t *testing.T, local acp.SessionUpdateLocalMeta) {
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
		t.Fatalf("unexpected CLI update prompt turn run registry retention purge audit export publish meta: %#v", local)
	}
}

func assertCLIUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchiveBlocked(t *testing.T, local acp.SessionUpdateLocalMeta) {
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
		t.Fatalf("unexpected CLI update prompt turn run registry retention purge audit export archive meta: %#v", local)
	}
}

func assertCLIUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewBlocked(t *testing.T, local acp.SessionUpdateLocalMeta) {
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
		t.Fatalf("unexpected CLI update prompt turn run registry retention purge audit export archive review meta: %#v", local)
	}
}

func assertCLIUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishBlocked(t *testing.T, local acp.SessionUpdateLocalMeta) {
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
		t.Fatalf("unexpected CLI update prompt turn run registry retention purge audit export archive publish meta: %#v", local)
	}
}

func assertCLIUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewBlocked(t *testing.T, local acp.SessionUpdateLocalMeta) {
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
		t.Fatalf("unexpected CLI update prompt turn run registry retention purge audit export archive publish review meta: %#v", local)
	}
}

func assertCLIUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeBlocked(t *testing.T, local acp.SessionUpdateLocalMeta) {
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
		t.Fatalf("unexpected CLI update prompt turn run registry retention purge audit export archive publish review finalize meta: %#v", local)
	}
}

func assertCLIUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalBlocked(t *testing.T, local acp.SessionUpdateLocalMeta) {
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
		t.Fatalf("unexpected CLI update prompt turn run registry retention purge audit export archive publish review finalize approval meta: %#v", local)
	}
}

func assertCLIUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewBlocked(t *testing.T, local acp.SessionUpdateLocalMeta) {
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
		t.Fatalf("unexpected CLI update prompt turn run registry retention purge audit export archive publish review finalize approval review meta: %#v", local)
	}
}

func assertCLIUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalBlocked(t *testing.T, local acp.SessionUpdateLocalMeta) {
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
		t.Fatalf("unexpected CLI update prompt turn run registry retention purge audit export archive publish review finalize approval review final meta: %#v", local)
	}
}

func assertCLIUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpBlocked(t *testing.T, local acp.SessionUpdateLocalMeta) {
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
		t.Fatalf("unexpected CLI update prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up meta: %#v", local)
	}
}

func assertCLIUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationBlocked(t *testing.T, local acp.SessionUpdateLocalMeta) {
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
		t.Fatalf("unexpected CLI update prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation meta: %#v", local)
	}
}

func assertCLIUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpBlocked(t *testing.T, local acp.SessionUpdateLocalMeta) {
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
		t.Fatalf("unexpected CLI update prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up meta: %#v", local)
	}
}

func assertCLIUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalBlocked(t *testing.T, local acp.SessionUpdateLocalMeta) {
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
		t.Fatalf("unexpected CLI update prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final meta: %#v", local)
	}
}

func assertCLIUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewBlocked(t *testing.T, local acp.SessionUpdateLocalMeta) {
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
		t.Fatalf("unexpected CLI update prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final meta: %#v", local)
	}
}

func assertCLIUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpBlocked(t *testing.T, local acp.SessionUpdateLocalMeta) {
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
		t.Fatalf("unexpected CLI update prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final meta: %#v", local)
	}
}

func assertCLIUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalBlocked(t *testing.T, local acp.SessionUpdateLocalMeta) {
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
		t.Fatalf("unexpected CLI update prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final meta: %#v", local)
	}
}
func assertCLIUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpBlocked(t *testing.T, local acp.SessionUpdateLocalMeta) {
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
		t.Fatalf("unexpected CLI update prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final meta: %#v", local)
	}
}
func assertCLIUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalBlocked(t *testing.T, local acp.SessionUpdateLocalMeta) {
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
		t.Fatalf("unexpected CLI update prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final meta: %#v", local)
	}
}

func assertCLIUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpBlocked(t *testing.T, local acp.SessionUpdateLocalMeta) {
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
		t.Fatalf("unexpected CLI update prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final meta: %#v", local)
	}
}

func assertCLIUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalBlocked(t *testing.T, local acp.SessionUpdateLocalMeta) {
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
		t.Fatalf("unexpected CLI update prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final meta: %#v", local)
	}
}

func assertCLIUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpBlocked(t *testing.T, local acp.SessionUpdateLocalMeta) {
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
		t.Fatalf("unexpected CLI update prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final meta: %#v", local)
	}
}
func assertCLIUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalBlocked(t *testing.T, local acp.SessionUpdateLocalMeta) {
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
		t.Fatalf("unexpected CLI update prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final meta: %#v", local)
	}
}

func assertCLIUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpBlocked(t *testing.T, local acp.SessionUpdateLocalMeta) {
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
		t.Fatalf("unexpected CLI update prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final meta: %#v", local)
	}
}
func assertCLIUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalBlocked(t *testing.T, local acp.SessionUpdateLocalMeta) {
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
		t.Fatalf("unexpected CLI update prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final meta: %#v", local)
	}
}
func assertCLIUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpBlocked(t *testing.T, local acp.SessionUpdateLocalMeta) {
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
		t.Fatalf("unexpected CLI update prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final meta: %#v", local)
	}
}

func assertCLIPromptNoOpEventUpdateBridgeBlocked(t *testing.T, local acp.PromptLocalMeta) {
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
		t.Fatalf("unexpected CLI prompt no-op event/update bridge meta: %#v", local)
	}
}

func assertCLIPromptNoOpResponseFlushBridgeBlocked(t *testing.T, local acp.PromptLocalMeta) {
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
		t.Fatalf("unexpected CLI prompt no-op response flush bridge meta: %#v", local)
	}
}

func assertCLIPromptRealRunReadinessReviewBlocked(t *testing.T, local acp.PromptLocalMeta) {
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
		t.Fatalf("unexpected CLI prompt real-run readiness review meta: %#v", local)
	}
}

func assertCLIPromptRealRunActivationRehearsalGateBlocked(t *testing.T, local acp.PromptLocalMeta) {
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
		t.Fatalf("unexpected CLI prompt real-run activation rehearsal gate meta: %#v", local)
	}
}

func assertCLIPromptOperatorEnablementChecklistBlocked(t *testing.T, local acp.PromptLocalMeta) {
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
		t.Fatalf("unexpected CLI prompt operator enablement checklist meta: %#v", local)
	}
}

func assertCLIPromptControlledActivationEntryBlocked(t *testing.T, local acp.PromptLocalMeta) {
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
		t.Fatalf("unexpected CLI prompt controlled activation entry meta: %#v", local)
	}
}

func assertCLIPromptAdapterWiringProofBlocked(t *testing.T, local acp.PromptLocalMeta) {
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
		t.Fatalf("unexpected CLI prompt adapter wiring proof meta: %#v", local)
	}
}

func assertCLIPromptAdapterInvocationQuarantineBlocked(t *testing.T, local acp.PromptLocalMeta) {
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
		t.Fatalf("unexpected CLI prompt adapter invocation quarantine meta: %#v", local)
	}
}

func assertCLIPromptAdapterResultQuarantineBlocked(t *testing.T, local acp.PromptLocalMeta) {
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
		t.Fatalf("unexpected CLI prompt adapter result quarantine meta: %#v", local)
	}
}

func assertCLIPromptResponseDispatchQuarantineBlocked(t *testing.T, local acp.PromptLocalMeta) {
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
		t.Fatalf("unexpected CLI prompt response dispatch quarantine meta: %#v", local)
	}
}

func assertCLIPromptTurnCompletionQuarantineBlocked(t *testing.T, local acp.PromptLocalMeta) {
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
		t.Fatalf("unexpected CLI prompt turn completion quarantine meta: %#v", local)
	}
}

func assertCLIPromptTurnFinalResponseHandoffBlocked(t *testing.T, local acp.PromptLocalMeta) {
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
		t.Fatalf("unexpected CLI prompt turn final response handoff meta: %#v", local)
	}
}

func assertCLIPromptTurnResponseCommitQuarantineBlocked(t *testing.T, local acp.PromptLocalMeta) {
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
		t.Fatalf("unexpected CLI prompt turn response commit quarantine meta: %#v", local)
	}
}

func assertCLIPromptTurnTerminalResponseDeliveryBlocked(t *testing.T, local acp.PromptLocalMeta) {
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
		t.Fatalf("unexpected CLI prompt turn terminal response delivery meta: %#v", local)
	}
}

func assertCLIPromptTurnCompletionStateCommitBlocked(t *testing.T, local acp.PromptLocalMeta) {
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
		t.Fatalf("unexpected CLI prompt turn completion state commit meta: %#v", local)
	}
}

func assertCLIPromptTurnLifecycleCloseBlocked(t *testing.T, local acp.PromptLocalMeta) {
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
		t.Fatalf("unexpected CLI prompt turn lifecycle close meta: %#v", local)
	}
}

func assertCLIPromptTurnRunRegistryFinalizerBlocked(t *testing.T, local acp.PromptLocalMeta) {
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
		t.Fatalf("unexpected CLI prompt turn run registry finalizer meta: %#v", local)
	}
}

func assertCLIPromptTurnRunRegistryCloseCommitBlocked(t *testing.T, local acp.PromptLocalMeta) {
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
		t.Fatalf("unexpected CLI prompt turn run registry close commit meta: %#v", local)
	}
}

func assertCLIPromptTurnRunRegistryCleanupAuditBlocked(t *testing.T, local acp.PromptLocalMeta) {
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
		t.Fatalf("unexpected CLI prompt turn run registry cleanup audit meta: %#v", local)
	}
}

func assertCLIPromptTurnRunRegistryRetentionPolicyBlocked(t *testing.T, local acp.PromptLocalMeta) {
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
		t.Fatalf("unexpected CLI prompt turn run registry retention policy meta: %#v", local)
	}
}

func assertCLIPromptTurnRunRegistryRetentionExpiryReviewBlocked(t *testing.T, local acp.PromptLocalMeta) {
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
		t.Fatalf("unexpected CLI prompt turn run registry retention expiry review meta: %#v", local)
	}
}

func assertCLIPromptTurnRunRegistryRetentionPurgeRehearsalBlocked(t *testing.T, local acp.PromptLocalMeta) {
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
		t.Fatalf("unexpected CLI prompt turn run registry retention purge rehearsal meta: %#v", local)
	}
}

func assertCLIPromptTurnRunRegistryRetentionPurgeCommitBlocked(t *testing.T, local acp.PromptLocalMeta) {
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
		t.Fatalf("unexpected CLI prompt turn run registry retention purge commit meta: %#v", local)
	}
}

func assertCLIPromptTurnRunRegistryRetentionPurgeAuditTrailBlocked(t *testing.T, local acp.PromptLocalMeta) {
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
		t.Fatalf("unexpected CLI prompt turn run registry retention purge audit trail meta: %#v", local)
	}
}

func assertCLIPromptTurnRunRegistryRetentionPurgeAuditExportBlocked(t *testing.T, local acp.PromptLocalMeta) {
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
		t.Fatalf("unexpected CLI prompt turn run registry retention purge audit export meta: %#v", local)
	}
}

func assertCLIPromptTurnRunRegistryRetentionPurgeAuditExportReviewBlocked(t *testing.T, local acp.PromptLocalMeta) {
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
		t.Fatalf("unexpected CLI prompt turn run registry retention purge audit export review meta: %#v", local)
	}
}

func assertCLIPromptTurnRunRegistryRetentionPurgeAuditExportPublishBlocked(t *testing.T, local acp.PromptLocalMeta) {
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
		t.Fatalf("unexpected CLI prompt turn run registry retention purge audit export publish meta: %#v", local)
	}
}

func assertCLIPromptTurnRunRegistryRetentionPurgeAuditExportArchiveBlocked(t *testing.T, local acp.PromptLocalMeta) {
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
		t.Fatalf("unexpected CLI prompt turn run registry retention purge audit export archive meta: %#v", local)
	}
}

func assertCLIPromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewBlocked(t *testing.T, local acp.PromptLocalMeta) {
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
		t.Fatalf("unexpected CLI prompt turn run registry retention purge audit export archive review meta: %#v", local)
	}
}

func assertCLIPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishBlocked(t *testing.T, local acp.PromptLocalMeta) {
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
		t.Fatalf("unexpected CLI prompt turn run registry retention purge audit export archive publish meta: %#v", local)
	}
}

func assertCLIPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewBlocked(t *testing.T, local acp.PromptLocalMeta) {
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
		t.Fatalf("unexpected CLI prompt turn run registry retention purge audit export archive publish review meta: %#v", local)
	}
}

func assertCLIPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeBlocked(t *testing.T, local acp.PromptLocalMeta) {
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
		t.Fatalf("unexpected CLI prompt turn run registry retention purge audit export archive publish review finalize meta: %#v", local)
	}
}

func assertCLIPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalBlocked(t *testing.T, local acp.PromptLocalMeta) {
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
		t.Fatalf("unexpected CLI prompt turn run registry retention purge audit export archive publish review finalize approval meta: %#v", local)
	}
}

func assertCLIPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewBlocked(t *testing.T, local acp.PromptLocalMeta) {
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
		t.Fatalf("unexpected CLI prompt turn run registry retention purge audit export archive publish review finalize approval review meta: %#v", local)
	}
}

func assertCLIPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalBlocked(t *testing.T, local acp.PromptLocalMeta) {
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
		t.Fatalf("unexpected CLI prompt turn run registry retention purge audit export archive publish review finalize approval review final meta: %#v", local)
	}
}

func assertCLIPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpBlocked(t *testing.T, local acp.PromptLocalMeta) {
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
		t.Fatalf("unexpected CLI prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up meta: %#v", local)
	}
}
func assertCLIPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationBlocked(t *testing.T, local acp.PromptLocalMeta) {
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
		t.Fatalf("unexpected CLI prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation meta: %#v", local)
	}
}

func assertCLIPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpBlocked(t *testing.T, local acp.PromptLocalMeta) {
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
		t.Fatalf("unexpected CLI prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up meta: %#v", local)
	}
}

func assertCLIPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalBlocked(t *testing.T, local acp.PromptLocalMeta) {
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
		t.Fatalf("unexpected CLI prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final meta: %#v", local)
	}
}

func assertCLIPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewBlocked(t *testing.T, local acp.PromptLocalMeta) {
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
		t.Fatalf("unexpected CLI prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final meta: %#v", local)
	}
}
func assertCLIPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpBlocked(t *testing.T, local acp.PromptLocalMeta) {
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
		t.Fatalf("unexpected CLI prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final meta: %#v", local)
	}
}

func assertCLIPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalBlocked(t *testing.T, local acp.PromptLocalMeta) {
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
		t.Fatalf("unexpected CLI prompt prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final meta: %#v", local)
	}
}
func assertCLIPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpBlocked(t *testing.T, local acp.PromptLocalMeta) {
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
		t.Fatalf("unexpected CLI prompt prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final meta: %#v", local)
	}
}
func assertCLIPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalBlocked(t *testing.T, local acp.PromptLocalMeta) {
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
		t.Fatalf("unexpected CLI prompt prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final meta: %#v", local)
	}
}
func assertCLIPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpBlocked(t *testing.T, local acp.PromptLocalMeta) {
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
		t.Fatalf("unexpected CLI prompt prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final meta: %#v", local)
	}
}

func assertCLIPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalBlocked(t *testing.T, local acp.PromptLocalMeta) {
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
		t.Fatalf("unexpected CLI prompt prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final meta: %#v", local)
	}
}

func assertCLIPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpBlocked(t *testing.T, local acp.PromptLocalMeta) {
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
		t.Fatalf("unexpected CLI prompt prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final meta: %#v", local)
	}
}
func assertCLIPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalBlocked(t *testing.T, local acp.PromptLocalMeta) {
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
		t.Fatalf("unexpected CLI prompt prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final meta: %#v", local)
	}
}
func assertCLIPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpBlocked(t *testing.T, local acp.PromptLocalMeta) {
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
		t.Fatalf("unexpected CLI prompt prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final meta: %#v", local)
	}
}
func assertCLIPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalBlocked(t *testing.T, local acp.PromptLocalMeta) {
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
		t.Fatalf("unexpected CLI prompt prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final meta: %#v", local)
	}
}
func assertCLIPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpBlocked(t *testing.T, local acp.PromptLocalMeta) {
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
		t.Fatalf("unexpected CLI prompt prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final meta: %#v", local)
	}
}
