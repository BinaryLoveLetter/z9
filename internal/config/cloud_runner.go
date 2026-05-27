package config

import (
	"fmt"
	"strings"
	"time"

	"github.com/alaric-ai/alaric/internal/vault"
)

const (
	CloudNetworkPolicyRestricted = "restricted"
	CloudNetworkPolicyDisabled   = "disabled"
	CloudNetworkPolicyAllowlist  = "allowlist"
)

// CloudRunnerConfig is the secret-free contract for a future cloud runner.
type CloudRunnerConfig struct {
	Enabled           bool     `json:"enabled" toml:"enabled"`
	Provider          string   `json:"provider,omitempty" toml:"provider"`
	Endpoint          string   `json:"endpoint,omitempty" toml:"endpoint"`
	WorkspaceTemplate string   `json:"workspace_template,omitempty" toml:"workspace_template"`
	Timeout           string   `json:"timeout,omitempty" toml:"timeout"`
	NetworkPolicy     string   `json:"network_policy,omitempty" toml:"network_policy"`
	RequiredEnv       []string `json:"required_env,omitempty" toml:"required_env"`
}

type CloudRunnerReadinessGate struct {
	Status            string   `json:"status"`
	RemoteWrite       bool     `json:"remote_write"`
	Provider          string   `json:"provider,omitempty"`
	Endpoint          string   `json:"endpoint,omitempty"`
	WorkspaceTemplate string   `json:"workspace_template,omitempty"`
	Timeout           string   `json:"timeout,omitempty"`
	NetworkPolicy     string   `json:"network_policy,omitempty"`
	RequiredEnv       []string `json:"required_env,omitempty"`
	Missing           []string `json:"missing,omitempty"`
	PermissionStatus  string   `json:"permission_status,omitempty"`
	NextAction        string   `json:"next_action,omitempty"`
}

func DefaultCloudRunnerConfig() CloudRunnerConfig {
	return CloudRunnerConfig{
		Enabled:       false,
		NetworkPolicy: CloudNetworkPolicyRestricted,
	}
}

func NormalizeCloudRunnerConfig(in CloudRunnerConfig) CloudRunnerConfig {
	defaults := DefaultCloudRunnerConfig()
	in.Provider = safeCloudRunnerString(in.Provider)
	in.Endpoint = safeCloudRunnerString(in.Endpoint)
	in.WorkspaceTemplate = safeCloudRunnerString(in.WorkspaceTemplate)
	in.Timeout = strings.TrimSpace(in.Timeout)
	in.NetworkPolicy = strings.ToLower(strings.TrimSpace(in.NetworkPolicy))
	if in.NetworkPolicy == "" {
		in.NetworkPolicy = defaults.NetworkPolicy
	}
	in.RequiredEnv = normalizeCloudRunnerEnvNames(in.RequiredEnv)
	return in
}

func ValidateCloudRunnerConfig(in CloudRunnerConfig) error {
	cfg := NormalizeCloudRunnerConfig(in)
	if cfg.Timeout != "" {
		if _, err := time.ParseDuration(cfg.Timeout); err != nil {
			return fmt.Errorf("cloud runner timeout invalid: %w", err)
		}
	}
	switch cfg.NetworkPolicy {
	case CloudNetworkPolicyRestricted, CloudNetworkPolicyDisabled, CloudNetworkPolicyAllowlist:
	default:
		return fmt.Errorf("unsupported cloud runner network policy: %s", cfg.NetworkPolicy)
	}
	if !cfg.Enabled {
		return nil
	}
	if cfg.Provider == "" {
		return fmt.Errorf("cloud runner provider required")
	}
	if cfg.Endpoint == "" {
		return fmt.Errorf("cloud runner endpoint required")
	}
	if cfg.WorkspaceTemplate == "" {
		return fmt.Errorf("cloud runner workspace_template required")
	}
	return nil
}

func CloudRunnerMissingReasons(in CloudRunnerConfig) []string {
	cfg := NormalizeCloudRunnerConfig(in)
	var reasons []string
	if !cfg.Enabled {
		reasons = append(reasons, "cloud_runner_disabled")
	}
	if cfg.Provider == "" {
		reasons = append(reasons, "missing_provider")
	}
	if cfg.Endpoint == "" {
		reasons = append(reasons, "missing_endpoint")
	}
	if cfg.WorkspaceTemplate == "" {
		reasons = append(reasons, "missing_workspace_template")
	}
	if cfg.Timeout != "" {
		if _, err := time.ParseDuration(cfg.Timeout); err != nil {
			reasons = append(reasons, "invalid_timeout")
		}
	}
	switch cfg.NetworkPolicy {
	case CloudNetworkPolicyRestricted, CloudNetworkPolicyDisabled, CloudNetworkPolicyAllowlist:
	default:
		reasons = append(reasons, "invalid_network_policy")
	}
	return reasons
}

func CloudRunnerReadiness(in CloudRunnerConfig, envPresent func(string) bool) CloudRunnerReadinessGate {
	cfg := NormalizeCloudRunnerConfig(in)
	gate := CloudRunnerReadinessGate{
		Status:            "skipped",
		RemoteWrite:       false,
		Provider:          cfg.Provider,
		Endpoint:          cfg.Endpoint,
		WorkspaceTemplate: cfg.WorkspaceTemplate,
		Timeout:           cfg.Timeout,
		NetworkPolicy:     cfg.NetworkPolicy,
		RequiredEnv:       append([]string(nil), cfg.RequiredEnv...),
		PermissionStatus:  "not_required",
		NextAction:        "keep local runner; enable cloud_runner only after the readiness gate is ready",
	}
	missing := CloudRunnerMissingReasons(cfg)
	if cfg.Enabled && len(cfg.RequiredEnv) > 0 {
		missingEnv := missingCloudRunnerEnvNames(cfg.RequiredEnv, envPresent)
		if len(missingEnv) > 0 {
			missing = append(missing, missingEnv...)
			gate.PermissionStatus = "missing_required_env"
		} else {
			gate.PermissionStatus = "required_env_present"
		}
	}
	if cfg.Enabled && gate.PermissionStatus == "not_required" {
		gate.PermissionStatus = "metadata_only"
	}
	gate.Missing = uniqueCloudRunnerReasons(missing)
	switch {
	case !cfg.Enabled:
		gate.Status = "skipped"
		gate.NextAction = "keep local execution or explicitly configure cloud_runner metadata"
	case len(gate.Missing) > 0:
		gate.Status = "blocked"
		gate.NextAction = "complete cloud_runner metadata and required environment variable names before cloud dry-run"
	default:
		gate.Status = "ready"
		gate.NextAction = "cloud runner metadata is ready for adapter contract review; remote execution remains disabled"
	}
	return gate
}

func safeCloudRunnerString(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return ""
	}
	return vault.ScrubSecrets(value)
}

func normalizeCloudRunnerEnvNames(values []string) []string {
	seen := map[string]struct{}{}
	out := make([]string, 0, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if before, _, ok := strings.Cut(value, "="); ok {
			value = strings.TrimSpace(before)
		}
		if value == "" {
			continue
		}
		key := strings.ToUpper(value)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, value)
	}
	return out
}

func missingCloudRunnerEnvNames(names []string, envPresent func(string) bool) []string {
	out := []string{}
	for _, name := range names {
		name = strings.TrimSpace(name)
		if name == "" {
			continue
		}
		if envPresent == nil || !envPresent(name) {
			out = append(out, "missing_env:"+name)
		}
	}
	return out
}

func uniqueCloudRunnerReasons(values []string) []string {
	seen := map[string]struct{}{}
	out := []string{}
	for _, value := range values {
		value = strings.TrimSpace(value)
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
