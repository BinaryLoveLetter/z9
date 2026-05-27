package config

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestBuildCloudRunnerHandshakeRequestKeepsNoUploadMetadata(t *testing.T) {
	req := BuildCloudRunnerHandshakeRequest(CloudRunnerConfig{
		Enabled:           true,
		Provider:          "alaric-cloud",
		Endpoint:          "https://user:placeholder@example.invalid/handshake?credential=placeholder",
		WorkspaceTemplate: "go-ci",
		NetworkPolicy:     CloudNetworkPolicyRestricted,
		RequiredEnv:       []string{"ALARIC_CLOUD_TOKEN"},
	}, func(name string) bool { return name == "ALARIC_CLOUD_TOKEN" })

	if req.ProtocolVersion != CloudRunnerHandshakeProtocolV1 || req.RemoteWrite {
		t.Fatalf("unexpected handshake identity: %#v", req)
	}
	if req.Endpoint != "https://example.invalid/handshake" || req.EndpointHost != "example.invalid" {
		t.Fatalf("endpoint should be scrubbed: %#v", req)
	}
	if !req.RequiredEnvPresent["ALARIC_CLOUD_TOKEN"] {
		t.Fatalf("required env presence should record only boolean metadata: %#v", req.RequiredEnvPresent)
	}
	raw, _ := json.Marshal(req)
	text := string(raw)
	for _, forbidden := range []string{"secret", "prompt", "messages", "diff", "shell"} {
		if strings.Contains(strings.ToLower(text), forbidden) {
			t.Fatalf("handshake request leaked forbidden content %q in %s", forbidden, text)
		}
	}
}

func TestProbeCloudRunnerHandshakeSuccess(t *testing.T) {
	var got CloudRunnerHandshakeRequest
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
			t.Fatalf("decode request: %v", err)
		}
		_ = json.NewEncoder(w).Encode(CloudRunnerHandshakeResponse{
			Status:       "ready",
			Reason:       "ok",
			Capabilities: []string{"prepare_supported", "artifact_summary_supported"},
			Limits:       map[string]any{"max_artifacts": 4},
			Message:      "metadata accepted",
			NextAction:   "continue dry-run review",
		})
	}))
	defer server.Close()

	result := ProbeCloudRunnerHandshake(context.Background(), readyHandshakeConfig(server.URL, "1s"), presentEnv, server.Client())
	if result.Status != "ready" || result.Reason != "ok" || result.RemoteWrite {
		t.Fatalf("unexpected success result: %#v", result)
	}
	if got.RemoteWrite || got.Provider != "alaric-cloud" || got.RequiredEnvPresent["ALARIC_CLOUD_TOKEN"] != true {
		t.Fatalf("unexpected request payload: %#v", got)
	}
}

func TestProbeCloudRunnerHandshakeBlockedBeforeNetwork(t *testing.T) {
	called := false
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
	}))
	defer server.Close()

	result := ProbeCloudRunnerHandshake(context.Background(), CloudRunnerConfig{
		Enabled:           true,
		Endpoint:          server.URL,
		WorkspaceTemplate: "go-ci",
		NetworkPolicy:     CloudNetworkPolicyRestricted,
	}, nil, server.Client())
	if called {
		t.Fatal("blocked readiness must not call provider")
	}
	if result.Status != "blocked" || result.Reason != "not_configured" {
		t.Fatalf("unexpected blocked result: %#v", result)
	}
}

func TestProbeCloudRunnerHandshakeClassifiesHTTPFailures(t *testing.T) {
	tests := []struct {
		name       string
		statusCode int
		wantReason string
	}{
		{name: "auth", statusCode: http.StatusUnauthorized, wantReason: "auth_missing"},
		{name: "capacity", statusCode: http.StatusServiceUnavailable, wantReason: "capacity_unavailable"},
		{name: "provider", statusCode: http.StatusInternalServerError, wantReason: "provider_error"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			placeholderSecret := "sk-" + "abcdefghijklmnopqrstuvwxyz"
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tt.statusCode)
				_, _ = w.Write([]byte("provider failed with credential " + placeholderSecret))
			}))
			defer server.Close()

			result := ProbeCloudRunnerHandshake(context.Background(), readyHandshakeConfig(server.URL, "1s"), presentEnv, server.Client())
			if result.Status != "unavailable" || result.Reason != tt.wantReason {
				t.Fatalf("unexpected result: %#v", result)
			}
			if strings.Contains(result.Message, placeholderSecret) {
				t.Fatalf("message should be scrubbed: %#v", result)
			}
		})
	}
}

func TestProbeCloudRunnerHandshakeInvalidResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("not-json"))
	}))
	defer server.Close()

	result := ProbeCloudRunnerHandshake(context.Background(), readyHandshakeConfig(server.URL, "1s"), presentEnv, server.Client())
	if result.Status != "unavailable" || result.Reason != "invalid_response" {
		t.Fatalf("unexpected invalid response result: %#v", result)
	}
}

func TestProbeCloudRunnerHandshakeTimeout(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(50 * time.Millisecond)
		_, _ = w.Write([]byte(`{"status":"ready"}`))
	}))
	defer server.Close()

	result := ProbeCloudRunnerHandshake(context.Background(), readyHandshakeConfig(server.URL, "1ms"), presentEnv, server.Client())
	if result.Status != "unavailable" || result.Reason != "timeout" {
		t.Fatalf("unexpected timeout result: %#v", result)
	}
}

func readyHandshakeConfig(endpoint, timeout string) CloudRunnerConfig {
	return CloudRunnerConfig{
		Enabled:           true,
		Provider:          "alaric-cloud",
		Endpoint:          endpoint,
		WorkspaceTemplate: "go-ci",
		Timeout:           timeout,
		NetworkPolicy:     CloudNetworkPolicyRestricted,
		RequiredEnv:       []string{"ALARIC_CLOUD_TOKEN"},
	}
}

func presentEnv(name string) bool {
	return name == "ALARIC_CLOUD_TOKEN"
}
