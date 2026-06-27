package app

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/alaric-ai/alaric/internal/commands"
	"github.com/alaric-ai/alaric/internal/config"
	"github.com/alaric-ai/alaric/internal/safety"
	"github.com/alaric-ai/alaric/internal/sandbox"
	"github.com/alaric-ai/alaric/internal/types"
)

func TestPolicySnapshotForRunCapturesLocalPolicy(t *testing.T) {
	sandboxCfg := sandbox.DefaultConfig()
	sandboxCfg.Level = sandbox.LevelPolicy
	sandboxCfg.NetworkLevel = sandbox.NetworkNone
	sandboxCfg.NetworkAllowed = false
	sandboxCfg.AllowedCommands = []string{"go", "git", "npm", "node", "python", "rg", "ls", "cat", "echo", "make", "gh", "curl", "extra"}
	sandboxCfg.DeniedCommands = []string{"sudo", "su", "mkfs"}
	sandboxCfg.WritablePaths = []string{t.TempDir()}
	manager := sandbox.NewManager(sandboxCfg)

	policy := safety.NewExecPolicy()
	srv := &webServer{app: &App{
		Config:         &config.Config{PermissionMode: types.ModeAcceptEdits},
		ExecPolicy:     policy,
		SandboxManager: manager,
	}}

	snapshot := srv.policySnapshotForRun()

	if snapshot.Version != webPolicySnapshotVersion || !snapshot.GeneratedAtRunStart {
		t.Fatalf("unexpected snapshot header: %#v", snapshot)
	}
	if snapshot.PermissionMode != string(types.ModeAcceptEdits) {
		t.Fatalf("permission mode = %q", snapshot.PermissionMode)
	}
	if !snapshot.Sandbox.Enabled || snapshot.Sandbox.Level != "policy" || snapshot.Sandbox.NetworkAllowed {
		t.Fatalf("sandbox snapshot = %#v", snapshot.Sandbox)
	}
	if len(snapshot.Sandbox.AllowedCommands) != webPolicyListLimit {
		t.Fatalf("allowed command limit = %d", len(snapshot.Sandbox.AllowedCommands))
	}
	if !containsPolicyString(snapshot.ExecutionPolicy.Deny, "rm rm -rf /*") || !containsPolicyString(snapshot.ExecutionPolicy.Ask, "git git push *") {
		t.Fatalf("execution policy missing expected rules: %#v", snapshot.ExecutionPolicy)
	}
	if !snapshot.SensitiveRules.SecretScanning || !containsPolicyString(snapshot.SensitiveRules.DenyPaths, ".env") {
		t.Fatalf("sensitive rules missing: %#v", snapshot.SensitiveRules)
	}
}

func TestPolicySnapshotForRunUsesCommandServicesPermissionMode(t *testing.T) {
	srv := &webServer{app: &App{
		Config:          &config.Config{PermissionMode: types.ModeDefault},
		CommandServices: &commands.ServiceContext{PermissionMode: types.ModePlan},
	}}

	snapshot := srv.policySnapshotForRun()

	if snapshot.PermissionMode != string(types.ModePlan) {
		t.Fatalf("permission mode = %q, want command services value", snapshot.PermissionMode)
	}
}

func TestPolicySnapshotFromAnySanitizesMaps(t *testing.T) {
	raw := map[string]any{
		"version":                float64(1),
		"permission_mode":        "default secret=SECRET_VALUE_FOR_TEST",
		"generated_at_run_start": true,
		"sandbox": map[string]any{
			"enabled":           true,
			"level":             "policy",
			"driver":            "policy",
			"network_allowed":   false,
			"protect_sensitive": true,
			"allowed_commands":  []any{"go", "npm", "secret=SECRET_VALUE_FOR_TEST"},
		},
		"execution_policy": map[string]any{
			"deny": []any{"rm -rf /", "secret=SECRET_VALUE_FOR_TEST"},
		},
		"sensitive_rules": map[string]any{
			"secret_scanning":  true,
			"content_patterns": []any{"secret=SECRET_VALUE_FOR_TEST"},
		},
	}

	got := webPolicySnapshotFromAny(raw)
	encoded, err := json.Marshal(got)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if strings.Contains(string(encoded), "SECRET_VALUE_FOR_TEST") {
		t.Fatalf("policy snapshot leaked secret: %s", string(encoded))
	}
	if got["permission_mode"] == "" || got["sandbox"] == nil || got["execution_policy"] == nil || got["sensitive_rules"] == nil {
		t.Fatalf("snapshot missing sections: %#v", got)
	}
}

func containsPolicyString(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}
