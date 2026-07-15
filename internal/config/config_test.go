package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/alaric-ai/alaric/internal/types"
)

func TestLoadProjectHooksFromTOML(t *testing.T) {
	workingDir := t.TempDir()
	path := filepath.Join(workingDir, ".alaric.toml")
	content := `
[[hooks]]
event_name = "PreToolUse"
command = "echo {\"outcome\":\"allow\"}"
timeout = "1500ms"
matcher = "read"

[hooks.env]
ALARIC_TEST_HOOK = "1"
`
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}

	hooks, err := LoadProjectHooks(workingDir)
	if err != nil {
		t.Fatalf("LoadProjectHooks failed: %v", err)
	}
	if len(hooks) != 1 {
		t.Fatalf("hooks = %d, want 1", len(hooks))
	}
	hook := hooks[0]
	if hook.EventName != "PreToolUse" {
		t.Fatalf("EventName = %q", hook.EventName)
	}
	if hook.Command != `echo {"outcome":"allow"}` {
		t.Fatalf("Command = %q", hook.Command)
	}
	if hook.Timeout != "1500ms" {
		t.Fatalf("Timeout = %q", hook.Timeout)
	}
	if hook.Matcher != "read" {
		t.Fatalf("Matcher = %q", hook.Matcher)
	}
	if hook.Env["ALARIC_TEST_HOOK"] != "1" {
		t.Fatalf("Env = %#v", hook.Env)
	}
	if hook.SourcePath != path {
		t.Fatalf("SourcePath = %q, want %q", hook.SourcePath, path)
	}
}

func TestLoadProjectHookConfigFromTOML(t *testing.T) {
	workingDir := t.TempDir()
	path := filepath.Join(workingDir, ".alaric.toml")
	content := `
[hook_settings]
profiles = ["default", "ci"]
include = ["hooks.shared.json"]

[[hook_disabled]]
id = "legacy-check"

[[hooks]]
id = "root"
event_name = "PreToolUse"
command = "echo {\"outcome\":\"allow\"}"
profile = "default"
enabled = true
`
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}

	hooks, settings, disabled, err := LoadProjectHookConfig(workingDir)
	if err != nil {
		t.Fatalf("LoadProjectHookConfig failed: %v", err)
	}
	if len(hooks) != 1 {
		t.Fatalf("hooks = %d, want 1", len(hooks))
	}
	if hooks[0].ID != "root" || hooks[0].Profile != "default" {
		t.Fatalf("hook = %#v", hooks[0])
	}
	if len(settings.Profiles) != 2 || settings.Profiles[0] != "default" || settings.Profiles[1] != "ci" {
		t.Fatalf("settings = %#v", settings)
	}
	if len(settings.Include) != 1 || filepath.Clean(settings.Include[0]) != filepath.Clean(filepath.Join(workingDir, "hooks.shared.json")) {
		t.Fatalf("include = %#v", settings.Include)
	}
	if len(disabled) != 1 || disabled[0].ID != "legacy-check" {
		t.Fatalf("disabled = %#v", disabled)
	}
}

func TestLoadProjectHooksMissingFile(t *testing.T) {
	if _, err := LoadProjectHooks(t.TempDir()); err == nil {
		t.Fatal("expected missing .alaric.toml error")
	}
}

func TestLoadProjectConfigFromTOML(t *testing.T) {
	workingDir := t.TempDir()
	path := filepath.Join(workingDir, ".alaric.toml")
	content := `
max_turns = 12
max_tool_calls_per_turn = 3
permission_mode = "plan"

[sandbox]
enabled = false

[skills]
roots = ["team/skills"]

[mcp_servers.filesystem]
command = "npx"
args = ["-y", "@modelcontextprotocol/server-filesystem", "."]
enabled = true

[mcp_servers.filesystem.env]
SAFE_ENV = "1"

[lsp.servers.gopls]
command = "custom-gopls"
args = ["serve"]
extensions = [".go", "go"]
enabled = true

[lsp.servers.pyright]
enabled = false

[model_routing]
enabled = true
planner = "claude-opus-4-20250514"
executor = "gpt-4.1-mini"
fallback = "gpt-4.1"

[model_effort]
default = "HIGH"
review = "invalid"
edit = " medium "
summary = "low"

[vision]
enabled = true
provider = "openai"
model = "gpt-4o-mini"
base_url = "https://example.invalid/v1"
detail = "high"
max_image_bytes = 123456

[cloud_runner]
enabled = true
provider = "alaric-cloud"
endpoint = "https://cloud.example.invalid"
workspace_template = "go-ci"
timeout = "20m"
network_policy = "allowlist"
required_env = ["ALARIC_CLOUD_TOKEN", "ALARIC_CLOUD_TOKEN=placeholder", "ALARIC_CLOUD_WORKSPACE"]
`
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}

	cfg, err := LoadProjectConfig(workingDir)
	if err != nil {
		t.Fatalf("LoadProjectConfig failed: %v", err)
	}
	if cfg.MaxTurns != 12 {
		t.Fatalf("MaxTurns = %d, want 12", cfg.MaxTurns)
	}
	if cfg.MaxToolCallsPerTurn != 3 {
		t.Fatalf("MaxToolCallsPerTurn = %d, want 3", cfg.MaxToolCallsPerTurn)
	}
	if cfg.PermissionMode != types.ModePlan {
		t.Fatalf("PermissionMode = %q, want %q", cfg.PermissionMode, types.ModePlan)
	}
	if cfg.SandboxEnabled == nil || *cfg.SandboxEnabled {
		t.Fatalf("SandboxEnabled = %#v, want false pointer", cfg.SandboxEnabled)
	}
	if len(cfg.SkillRoots) != 1 || cfg.SkillRoots[0] != filepath.Join(workingDir, "team", "skills") {
		t.Fatalf("SkillRoots = %#v", cfg.SkillRoots)
	}
	server, ok := cfg.MCPServers["filesystem"]
	if !ok {
		t.Fatalf("MCPServers missing filesystem: %#v", cfg.MCPServers)
	}
	if server.Command != "npx" {
		t.Fatalf("server.Command = %q", server.Command)
	}
	wantArgs := []string{"-y", "@modelcontextprotocol/server-filesystem", "."}
	if len(server.Args) != len(wantArgs) {
		t.Fatalf("server.Args = %#v, want %#v", server.Args, wantArgs)
	}
	for i := range wantArgs {
		if server.Args[i] != wantArgs[i] {
			t.Fatalf("server.Args[%d] = %q, want %q", i, server.Args[i], wantArgs[i])
		}
	}
	if server.Enabled == nil || !*server.Enabled {
		t.Fatalf("server.Enabled = %#v, want true pointer", server.Enabled)
	}
	if server.Env["SAFE_ENV"] != "1" {
		t.Fatalf("server.Env = %#v", server.Env)
	}
	goLSP, ok := cfg.LSPServers["gopls"]
	if !ok {
		t.Fatalf("LSPServers missing gopls: %#v", cfg.LSPServers)
	}
	if goLSP.Command != "custom-gopls" || goLSP.LanguageID != "gopls" {
		t.Fatalf("gopls config = %#v", goLSP)
	}
	if len(goLSP.Args) != 1 || goLSP.Args[0] != "serve" {
		t.Fatalf("gopls args = %#v", goLSP.Args)
	}
	if len(goLSP.Extensions) != 2 || goLSP.Extensions[0] != ".go" || goLSP.Extensions[1] != "go" {
		t.Fatalf("gopls extensions = %#v", goLSP.Extensions)
	}
	if goLSP.Enabled == nil || !*goLSP.Enabled {
		t.Fatalf("gopls enabled = %#v", goLSP.Enabled)
	}
	pyright, ok := cfg.LSPServers["pyright"]
	if !ok {
		t.Fatalf("LSPServers missing disabled pyright: %#v", cfg.LSPServers)
	}
	if pyright.Enabled == nil || *pyright.Enabled {
		t.Fatalf("pyright enabled = %#v, want false pointer", pyright.Enabled)
	}
	if !cfg.ModelRouting.Enabled {
		t.Fatal("ModelRouting.Enabled = false, want true")
	}
	if cfg.ModelRouting.Planner != "claude-opus-4-20250514" {
		t.Fatalf("ModelRouting.Planner = %q", cfg.ModelRouting.Planner)
	}
	if cfg.ModelRouting.Executor != "gpt-4.1-mini" {
		t.Fatalf("ModelRouting.Executor = %q", cfg.ModelRouting.Executor)
	}
	if cfg.ModelRouting.Fallback != "gpt-4.1" {
		t.Fatalf("ModelRouting.Fallback = %q", cfg.ModelRouting.Fallback)
	}
	if cfg.ModelEffort.Default != "high" {
		t.Fatalf("ModelEffort.Default = %q", cfg.ModelEffort.Default)
	}
	if cfg.ModelEffort.Review != "" {
		t.Fatalf("ModelEffort.Review = %q, want empty invalid value", cfg.ModelEffort.Review)
	}
	if cfg.ModelEffort.Edit != "medium" {
		t.Fatalf("ModelEffort.Edit = %q", cfg.ModelEffort.Edit)
	}
	if cfg.ModelEffort.Summary != "low" {
		t.Fatalf("ModelEffort.Summary = %q", cfg.ModelEffort.Summary)
	}
	if !cfg.Vision.Enabled || cfg.Vision.Provider != types.ProviderOpenAI || cfg.Vision.Model != "gpt-4o-mini" {
		t.Fatalf("Vision = %#v", cfg.Vision)
	}
	if cfg.Vision.BaseURL != "https://example.invalid/v1" || cfg.Vision.Detail != "high" || cfg.Vision.MaxImageBytes != 123456 {
		t.Fatalf("Vision normalized fields = %#v", cfg.Vision)
	}
	if !cfg.CloudRunner.Enabled || cfg.CloudRunner.Provider != "alaric-cloud" {
		t.Fatalf("CloudRunner = %#v", cfg.CloudRunner)
	}
	if cfg.CloudRunner.Endpoint != "https://cloud.example.invalid" || cfg.CloudRunner.WorkspaceTemplate != "go-ci" {
		t.Fatalf("CloudRunner endpoint/template = %#v", cfg.CloudRunner)
	}
	if cfg.CloudRunner.Timeout != "20m" || cfg.CloudRunner.NetworkPolicy != "allowlist" {
		t.Fatalf("CloudRunner timeout/policy = %#v", cfg.CloudRunner)
	}
	if len(cfg.CloudRunner.RequiredEnv) != 2 || cfg.CloudRunner.RequiredEnv[0] != "ALARIC_CLOUD_TOKEN" || cfg.CloudRunner.RequiredEnv[1] != "ALARIC_CLOUD_WORKSPACE" {
		t.Fatalf("CloudRunner required env should keep names only: %#v", cfg.CloudRunner.RequiredEnv)
	}
}

func TestLoadProjectConfigAppliesMCPRuntimeDefaults(t *testing.T) {
	workingDir := t.TempDir()
	path := filepath.Join(workingDir, ".alaric.toml")
	content := `
[mcp_servers.playwright]
command = "playwright-mcp"
`
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}

	cfg, err := LoadProjectConfig(workingDir)
	if err != nil {
		t.Fatalf("LoadProjectConfig failed: %v", err)
	}
	server := cfg.MCPServers["playwright"]
	if server.StdioFraming != MCPStdioFramingJSONL {
		t.Fatalf("StdioFraming = %q, want %q", server.StdioFraming, MCPStdioFramingJSONL)
	}
	if server.StartupTimeout != DefaultMCPServerStartupTimeout.String() {
		t.Fatalf("StartupTimeout = %q, want %q", server.StartupTimeout, DefaultMCPServerStartupTimeout.String())
	}
	if server.InheritEnv == nil || *server.InheritEnv {
		t.Fatalf("InheritEnv = %#v, want false pointer", server.InheritEnv)
	}
}

func TestLoadProjectConfigNormalizesMCPRuntimeOptions(t *testing.T) {
	workingDir := t.TempDir()
	path := filepath.Join(workingDir, ".alaric.toml")
	content := `
[mcp_servers.legacy]
command = "legacy-mcp"
stdio_framing = "content_length"
startup_timeout = "60s"
inherit_env = false

[mcp_servers.newline_alias]
command = "jsonl-mcp"
stdio_framing = "newline"
startup_timeout = "2500ms"
inherit_env = true

[mcp_servers.invalid]
command = "invalid-mcp"
stdio_framing = "unknown"
startup_timeout = "61s"

[mcp_servers.malformed]
command = "malformed-mcp"
startup_timeout = "not-a-duration"
`
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}

	cfg, err := LoadProjectConfig(workingDir)
	if err != nil {
		t.Fatalf("LoadProjectConfig failed: %v", err)
	}

	legacy := cfg.MCPServers["legacy"]
	if legacy.StdioFraming != MCPStdioFramingContentLength || legacy.StartupTimeout != "1m0s" {
		t.Fatalf("legacy runtime options = %#v", legacy)
	}
	if legacy.InheritEnv == nil || *legacy.InheritEnv {
		t.Fatalf("legacy InheritEnv = %#v, want false pointer", legacy.InheritEnv)
	}

	newlineAlias := cfg.MCPServers["newline_alias"]
	if newlineAlias.StdioFraming != MCPStdioFramingJSONL || newlineAlias.StartupTimeout != "2.5s" {
		t.Fatalf("newline alias runtime options = %#v", newlineAlias)
	}
	if newlineAlias.InheritEnv == nil || !*newlineAlias.InheritEnv {
		t.Fatalf("newline alias InheritEnv = %#v, want true pointer", newlineAlias.InheritEnv)
	}

	for _, name := range []string{"invalid", "malformed"} {
		server := cfg.MCPServers[name]
		if server.StdioFraming != MCPStdioFramingJSONL {
			t.Fatalf("%s StdioFraming = %q, want default", name, server.StdioFraming)
		}
		if server.StartupTimeout != DefaultMCPServerStartupTimeout.String() {
			t.Fatalf("%s StartupTimeout = %q, want default", name, server.StartupTimeout)
		}
	}
}

func TestLoadProjectConfigRejectsInvalidCloudRunner(t *testing.T) {
	workingDir := t.TempDir()
	path := filepath.Join(workingDir, ".alaric.toml")
	content := `
[cloud_runner]
enabled = true
provider = "alaric-cloud"
endpoint = "https://cloud.example.invalid"
timeout = "soon"
`
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}

	if _, err := LoadProjectConfig(workingDir); err == nil {
		t.Fatal("expected invalid cloud runner config error")
	}
}

func TestParseTOMLConfigMiniMaxProvider(t *testing.T) {
	content := `
default_provider = "minimax"

[provider.minimax]
base_url = "https://api.minimaxi.com/v1"
model = "minimax-m2.7"
`
	entries, defaultProvider, _, _ := parseTOMLConfig(content)
	if defaultProvider != "minimax" {
		t.Fatalf("defaultProvider = %q", defaultProvider)
	}
	if len(entries) != 1 {
		t.Fatalf("entries = %d, want 1", len(entries))
	}
	entry := entries[0]
	if entry.Name != types.ProviderMiniMax {
		t.Fatalf("provider = %q", entry.Name)
	}
	if entry.Model != "minimax-m2.7" {
		t.Fatalf("model = %q", entry.Model)
	}
	if entry.BaseURL != "https://api.minimaxi.com/v1" {
		t.Fatalf("baseURL = %q", entry.BaseURL)
	}
}

func TestParseTOMLConfigMiMoProviderUsesEnvironmentCredential(t *testing.T) {
	t.Setenv("MIMO_API_KEY", "runtime-only-test-value")
	content := `
default_provider = "mimo"

[provider.mimo]
base_url = "https://token-plan-cn.xiaomimimo.com/v1"
model = "mimo-v2.5-pro"
`
	entries, defaultProvider, _, _ := parseTOMLConfig(content)
	if defaultProvider != "mimo" || len(entries) != 1 {
		t.Fatalf("defaultProvider=%q entries=%d", defaultProvider, len(entries))
	}
	entry := entries[0]
	if entry.Name != types.ProviderMiMo || entry.Model != "mimo-v2.5-pro" {
		t.Fatalf("entry = %#v", entry)
	}
	if entry.BaseURL != "https://token-plan-cn.xiaomimimo.com/v1" || entry.APIKey != "runtime-only-test-value" {
		t.Fatalf("MiMo runtime settings were not resolved")
	}
}

func TestLoadProjectSkillRootsFromTOML(t *testing.T) {
	workingDir := t.TempDir()
	path := filepath.Join(workingDir, ".alaric.toml")
	content := `
[skills]
roots = ["team/skills", "./shared/skills", "team/skills"]
`
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}

	roots, err := LoadProjectSkillRoots(workingDir)
	if err != nil {
		t.Fatalf("LoadProjectSkillRoots failed: %v", err)
	}
	want := []string{
		filepath.Join(workingDir, "team", "skills"),
		filepath.Join(workingDir, "shared", "skills"),
	}
	if len(roots) != len(want) {
		t.Fatalf("roots = %#v, want %#v", roots, want)
	}
	for i := range want {
		if roots[i] != want[i] {
			t.Fatalf("roots[%d] = %q, want %q", i, roots[i], want[i])
		}
	}
}

func TestLoadProjectSkillRootsMissingFile(t *testing.T) {
	if _, err := LoadProjectSkillRoots(t.TempDir()); err == nil {
		t.Fatal("expected missing .alaric.toml error")
	}
}

// ============================================================================
// parseContextWindow Tests
// ============================================================================

func TestParseContextWindow_Empty(t *testing.T) {
	if v := parseContextWindow(""); v != 0 {
		t.Errorf("expected 0, got %d", v)
	}
	if v := parseContextWindow("  "); v != 0 {
		t.Errorf("expected 0 for whitespace, got %d", v)
	}
}

func TestParseContextWindow_PlainNumber(t *testing.T) {
	if v := parseContextWindow("1048576"); v != 1048576 {
		t.Errorf("expected 1048576, got %d", v)
	}
}

func TestParseContextWindow_Megabytes(t *testing.T) {
	if v := parseContextWindow("1M"); v != 1048576 {
		t.Errorf("expected 1048576, got %d", v)
	}
	if v := parseContextWindow("2m"); v != 2097152 {
		t.Errorf("expected 2097152, got %d", v)
	}
}

func TestParseContextWindow_Kilobytes(t *testing.T) {
	if v := parseContextWindow("200K"); v != 204800 {
		t.Errorf("expected 204800, got %d", v)
	}
	if v := parseContextWindow("100k"); v != 102400 {
		t.Errorf("expected 102400, got %d", v)
	}
}

func TestParseContextWindow_Invalid(t *testing.T) {
	if v := parseContextWindow("abc"); v != 0 {
		t.Errorf("expected 0 for invalid input, got %d", v)
	}
	if v := parseContextWindow("1.5M"); v != 0 {
		t.Errorf("expected 0 for float, got %d", v)
	}
}

func TestParseContextWindow_WithSpaces(t *testing.T) {
	if v := parseContextWindow("  1M  "); v != 1048576 {
		t.Errorf("expected 1048576, got %d", v)
	}
}
