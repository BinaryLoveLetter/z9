package config

import (
	"strings"
	"testing"
)

func TestNormalizeCloudRunnerConfigKeepsSecretFreeMetadata(t *testing.T) {
	cfg := NormalizeCloudRunnerConfig(CloudRunnerConfig{
		Enabled:           true,
		Provider:          " alaric-cloud ",
		Endpoint:          " https://cloud.example.invalid ",
		WorkspaceTemplate: " go-ci ",
		Timeout:           " 20m ",
		NetworkPolicy:     " ALLOWLIST ",
		RequiredEnv:       []string{"ALARIC_CLOUD_TOKEN", " ALARIC_CLOUD_TOKEN=placeholder ", "ALARIC_CLOUD_WORKSPACE"},
	})

	if !cfg.Enabled || cfg.Provider != "alaric-cloud" || cfg.Endpoint != "https://cloud.example.invalid" {
		t.Fatalf("cloud runner config not normalized: %#v", cfg)
	}
	if cfg.WorkspaceTemplate != "go-ci" || cfg.Timeout != "20m" || cfg.NetworkPolicy != CloudNetworkPolicyAllowlist {
		t.Fatalf("cloud runner config normalized fields mismatch: %#v", cfg)
	}
	if len(cfg.RequiredEnv) != 2 || cfg.RequiredEnv[0] != "ALARIC_CLOUD_TOKEN" || cfg.RequiredEnv[1] != "ALARIC_CLOUD_WORKSPACE" {
		t.Fatalf("required env should keep names only: %#v", cfg.RequiredEnv)
	}
}

func TestValidateCloudRunnerConfigRequiresEnabledMetadata(t *testing.T) {
	err := ValidateCloudRunnerConfig(CloudRunnerConfig{
		Enabled:       true,
		Provider:      "alaric-cloud",
		Endpoint:      "https://cloud.example.invalid",
		NetworkPolicy: CloudNetworkPolicyRestricted,
	})
	if err == nil || !strings.Contains(err.Error(), "workspace_template") {
		t.Fatalf("expected missing workspace_template error, got %v", err)
	}
}

func TestValidateCloudRunnerConfigRejectsInvalidPolicyAndTimeout(t *testing.T) {
	if err := ValidateCloudRunnerConfig(CloudRunnerConfig{Timeout: "soon"}); err == nil || !strings.Contains(err.Error(), "timeout") {
		t.Fatalf("expected invalid timeout error, got %v", err)
	}
	if err := ValidateCloudRunnerConfig(CloudRunnerConfig{NetworkPolicy: "open-internet"}); err == nil || !strings.Contains(err.Error(), "network policy") {
		t.Fatalf("expected invalid network policy error, got %v", err)
	}
}

func TestCloudRunnerMissingReasons(t *testing.T) {
	reasons := CloudRunnerMissingReasons(CloudRunnerConfig{NetworkPolicy: "open-internet", Timeout: "soon"})
	for _, want := range []string{"cloud_runner_disabled", "missing_provider", "missing_endpoint", "missing_workspace_template", "invalid_timeout", "invalid_network_policy"} {
		if !hasCloudRunnerReason(reasons, want) {
			t.Fatalf("missing reason %q in %#v", want, reasons)
		}
	}
}

func hasCloudRunnerReason(reasons []string, want string) bool {
	for _, reason := range reasons {
		if reason == want {
			return true
		}
	}
	return false
}
