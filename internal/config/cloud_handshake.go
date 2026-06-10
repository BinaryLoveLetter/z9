package config

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/alaric-ai/alaric/internal/vault"
)

const CloudRunnerHandshakeProtocolV1 = "cloud-handshake.v1"

type CloudRunnerHandshakeRequest struct {
	ProtocolVersion    string          `json:"protocol_version"`
	Provider           string          `json:"provider,omitempty"`
	Endpoint           string          `json:"endpoint,omitempty"`
	EndpointHost       string          `json:"endpoint_host,omitempty"`
	WorkspaceTemplate  string          `json:"workspace_template,omitempty"`
	NetworkPolicy      string          `json:"network_policy,omitempty"`
	RequiredEnvPresent map[string]bool `json:"required_env_present,omitempty"`
	RemoteWrite        bool            `json:"remote_write"`
	CapabilityProbe    []string        `json:"capability_probe,omitempty"`
}

type CloudRunnerHandshakeResponse struct {
	Status       string         `json:"status"`
	Reason       string         `json:"reason,omitempty"`
	Capabilities []string       `json:"capabilities,omitempty"`
	Limits       map[string]any `json:"limits,omitempty"`
	Message      string         `json:"message,omitempty"`
	NextAction   string         `json:"next_action,omitempty"`
}

type CloudRunnerHandshakeResult struct {
	Status       string         `json:"status"`
	Reason       string         `json:"reason"`
	Capabilities []string       `json:"capabilities,omitempty"`
	Limits       map[string]any `json:"limits,omitempty"`
	Message      string         `json:"message,omitempty"`
	NextAction   string         `json:"next_action,omitempty"`
	RemoteWrite  bool           `json:"remote_write"`
}

func BuildCloudRunnerHandshakeRequest(in CloudRunnerConfig, envPresent func(string) bool) CloudRunnerHandshakeRequest {
	cfg := NormalizeCloudRunnerConfig(in)
	required := map[string]bool{}
	for _, name := range cfg.RequiredEnv {
		required[name] = envPresent != nil && envPresent(name)
	}
	host := ""
	if u, err := url.Parse(cfg.Endpoint); err == nil {
		host = u.Host
	}
	return CloudRunnerHandshakeRequest{
		ProtocolVersion:    CloudRunnerHandshakeProtocolV1,
		Provider:           cfg.Provider,
		Endpoint:           safeCloudRunnerEndpoint(cfg.Endpoint),
		EndpointHost:       vault.ScrubSecrets(host),
		WorkspaceTemplate:  cfg.WorkspaceTemplate,
		NetworkPolicy:      cfg.NetworkPolicy,
		RequiredEnvPresent: required,
		RemoteWrite:        false,
		CapabilityProbe:    []string{"prepare_supported", "artifact_summary_supported"},
	}
}

func ProbeCloudRunnerHandshake(ctx context.Context, in CloudRunnerConfig, envPresent func(string) bool, client *http.Client) CloudRunnerHandshakeResult {
	cfg := NormalizeCloudRunnerConfig(in)
	gate := CloudRunnerReadiness(cfg, envPresent)
	if gate.Status != "ready" {
		return CloudRunnerHandshakeResult{
			Status:      "blocked",
			Reason:      "not_configured",
			Message:     scrubHandshakeMessage(strings.Join(gate.Missing, ", ")),
			NextAction:  gate.NextAction,
			RemoteWrite: false,
		}
	}
	if client == nil {
		client = &http.Client{}
	}
	timeout := cloudRunnerHandshakeTimeout(cfg.Timeout)
	if timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, timeout)
		defer cancel()
	}
	requestPayload := BuildCloudRunnerHandshakeRequest(cfg, envPresent)
	body, err := json.Marshal(requestPayload)
	if err != nil {
		return handshakeLocalFailure("provider_error", vault.ScrubSecrets(err.Error()))
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, cfg.Endpoint, bytes.NewReader(body))
	if err != nil {
		return handshakeLocalFailure("provider_error", vault.ScrubSecrets(err.Error()))
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return handshakeLocalFailure("timeout", "cloud runner handshake timed out")
		}
		return handshakeLocalFailure("provider_error", vault.ScrubSecrets(err.Error()))
	}
	defer func() { _ = resp.Body.Close() }()
	limited, err := io.ReadAll(io.LimitReader(resp.Body, 64*1024))
	if err != nil {
		return handshakeLocalFailure("provider_error", vault.ScrubSecrets(err.Error()))
	}
	if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
		return handshakeProviderFailure("auth_missing", string(limited))
	}
	if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode == http.StatusServiceUnavailable {
		return handshakeProviderFailure("capacity_unavailable", string(limited))
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return handshakeProviderFailure("provider_error", string(limited))
	}
	var parsed CloudRunnerHandshakeResponse
	if err := json.Unmarshal(limited, &parsed); err != nil {
		return handshakeProviderFailure("invalid_response", string(limited))
	}
	return normalizeCloudRunnerHandshakeResponse(parsed)
}

func normalizeCloudRunnerHandshakeResponse(resp CloudRunnerHandshakeResponse) CloudRunnerHandshakeResult {
	status := strings.TrimSpace(resp.Status)
	switch status {
	case "ready", "blocked", "unavailable":
	default:
		return CloudRunnerHandshakeResult{
			Status:      "unavailable",
			Reason:      "invalid_response",
			Message:     scrubHandshakeMessage("unsupported handshake status"),
			RemoteWrite: false,
		}
	}
	reason := strings.TrimSpace(resp.Reason)
	if reason == "" {
		if status == "ready" {
			reason = "ok"
		} else {
			reason = "provider_error"
		}
	}
	return CloudRunnerHandshakeResult{
		Status:       status,
		Reason:       reason,
		Capabilities: cleanHandshakeStringList(resp.Capabilities),
		Limits:       scrubHandshakeLimits(resp.Limits),
		Message:      scrubHandshakeMessage(resp.Message),
		NextAction:   scrubHandshakeMessage(resp.NextAction),
		RemoteWrite:  false,
	}
}

func handshakeLocalFailure(reason, message string) CloudRunnerHandshakeResult {
	return CloudRunnerHandshakeResult{
		Status:      "unavailable",
		Reason:      reason,
		Message:     scrubHandshakeMessage(message),
		RemoteWrite: false,
	}
}

func handshakeProviderFailure(reason, body string) CloudRunnerHandshakeResult {
	return CloudRunnerHandshakeResult{
		Status:      "unavailable",
		Reason:      reason,
		Message:     scrubHandshakeMessage(body),
		RemoteWrite: false,
	}
}

func cloudRunnerHandshakeTimeout(raw string) time.Duration {
	timeout := 5 * time.Second
	if parsed, err := time.ParseDuration(strings.TrimSpace(raw)); err == nil && parsed > 0 && parsed < timeout {
		timeout = parsed
	}
	return timeout
}

func safeCloudRunnerEndpoint(raw string) string {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return vault.ScrubSecrets(raw)
	}
	u.User = nil
	u.RawQuery = ""
	u.Fragment = ""
	return vault.ScrubSecrets(u.String())
}

func scrubHandshakeMessage(message string) string {
	message = strings.TrimSpace(vault.ScrubSecrets(message))
	if len(message) > 220 {
		message = message[:220] + "..."
	}
	return message
}

func cleanHandshakeStringList(values []string) []string {
	out := []string{}
	seen := map[string]struct{}{}
	for _, value := range values {
		value = scrubHandshakeMessage(value)
		if value == "" {
			continue
		}
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		out = append(out, value)
	}
	return out
}

func scrubHandshakeLimits(values map[string]any) map[string]any {
	if len(values) == 0 {
		return nil
	}
	out := map[string]any{}
	for key, value := range values {
		key = scrubHandshakeMessage(key)
		if key == "" {
			continue
		}
		switch v := value.(type) {
		case string:
			out[key] = scrubHandshakeMessage(v)
		case float64, bool, int:
			out[key] = v
		default:
			out[key] = scrubHandshakeMessage(fmt.Sprint(v))
		}
	}
	return out
}
