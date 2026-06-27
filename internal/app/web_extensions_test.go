package app

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alaric-ai/alaric/internal/commands"
	"github.com/alaric-ai/alaric/internal/config"
	alaricplugin "github.com/alaric-ai/alaric/internal/plugin"
)

func TestHandleExtensionsSummaryRedactsMCPEnvValues(t *testing.T) {
	enabled := true
	cfg := &config.Config{
		MCPServers: map[string]config.MCPServerConfig{
			"filesystem": {
				Command: "mcp-filesystem",
				Env:     map[string]string{"SAFE_ENV_NAME": "secret-value"},
				Enabled: &enabled,
			},
		},
		PluginLoad: []string{"local-plugin.so"},
	}
	registry := commands.NewRegistry()
	registry.Register(&commands.Command{Def: commands.CommandDef{
		Name:        "doctor",
		Description: "检查本地状态",
		Type:        commands.LocalCommand,
		Category:    commands.CategorySystem,
		IsEnabled:   true,
	}})
	server := newWebServer(&App{
		Config:          cfg,
		CommandRegistry: registry,
		PluginRegistry:  alaricplugin.NewRegistry(),
	}, cfg)

	req := httptest.NewRequest(http.MethodGet, "/api/extensions/summary", nil)
	rec := httptest.NewRecorder()
	server.handleExtensionsSummary(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d body=%s", rec.Code, rec.Body.String())
	}
	body := rec.Body.String()
	if strings.Contains(body, "secret-value") {
		t.Fatalf("response leaked env value: %s", body)
	}
	if !strings.Contains(body, "SAFE_ENV_NAME") {
		t.Fatalf("response should include env variable name: %s", body)
	}

	var payload struct {
		Summary webExtensionSummary `json:"summary"`
		Items   []webExtensionItem  `json:"items"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if payload.Summary.MCP != 1 || payload.Summary.Plugins != 1 || payload.Summary.Commands != 1 {
		t.Fatalf("unexpected summary: %#v", payload.Summary)
	}

	dryReq := httptest.NewRequest(http.MethodPost, "/api/extensions/dry-run", strings.NewReader(`{"id":"mcp:filesystem"}`))
	dryRec := httptest.NewRecorder()
	server.handleExtensionDryRun(dryRec, dryReq)
	if dryRec.Code != http.StatusOK {
		t.Fatalf("unexpected dry-run status: %d body=%s", dryRec.Code, dryRec.Body.String())
	}
	if strings.Contains(dryRec.Body.String(), "secret-value") {
		t.Fatalf("dry-run leaked env value: %s", dryRec.Body.String())
	}
	if !strings.Contains(dryRec.Body.String(), "env:SAFE_ENV_NAME") {
		t.Fatalf("dry-run should mention env variable name: %s", dryRec.Body.String())
	}
}

func TestExtensionsUseEffectiveConfigWhenAppConfigMissing(t *testing.T) {
	enabled := true
	cfg := &config.Config{
		MCPServers: map[string]config.MCPServerConfig{
			"filesystem": {
				Command: "mcp-filesystem",
				Env:     map[string]string{"SAFE_ENV_NAME": "secret-value"},
				Enabled: &enabled,
			},
		},
		PluginLoad: []string{"local-plugin.so"},
	}
	srv := &webServer{
		cfg: cfg,
		app: &App{
			CommandRegistry: commands.NewRegistry(),
			PluginRegistry:  alaricplugin.NewRegistry(),
		},
	}

	items := srv.extensionItems()

	counts := map[string]int{}
	for _, item := range items {
		counts[item.Type]++
	}
	if counts["mcp"] != 1 || counts["plugin"] != 1 {
		t.Fatalf("extension counts = %#v, want mcp=1 plugin=1", counts)
	}
	dryRun := srv.mcpExtensionDryRun("filesystem", "mcp:filesystem")
	if dryRun.Status != "passed" {
		t.Fatalf("mcp dry-run status = %q checks=%#v", dryRun.Status, dryRun.Checks)
	}
	for _, check := range dryRun.Checks {
		if check.Message == "secret-value" {
			t.Fatalf("dry-run leaked env value: %#v", dryRun.Checks)
		}
	}
}

func TestPluginExtensionDryRunUsesConfiguredWorkingDir(t *testing.T) {
	configDir := t.TempDir()
	servicesDir := t.TempDir()
	pluginName := "local-plugin.so"
	if err := os.WriteFile(filepath.Join(servicesDir, pluginName), []byte("demo"), 0600); err != nil {
		t.Fatalf("write plugin fixture: %v", err)
	}
	srv := &webServer{
		cfg: &config.Config{
			WorkingDir: configDir,
			PluginLoad: []string{pluginName},
		},
		app: &App{
			CommandServices: &commands.ServiceContext{WorkingDir: servicesDir},
		},
	}

	got := srv.pluginExtensionDryRun(pluginName, "plugin:"+pluginName)

	for _, check := range got.Checks {
		if check.Name == "file" {
			if check.Status != "passed" {
				t.Fatalf("file check = %#v, want passed from command services working dir", check)
			}
			return
		}
	}
	t.Fatalf("missing file check: %#v", got.Checks)
}

func TestResolveConfiguredPathUsesRootForRelativePath(t *testing.T) {
	root := t.TempDir()
	relative := filepath.Join("plugins", "local-plugin.so")
	if got, want := resolveConfiguredPath(root, relative), filepath.Join(root, relative); got != want {
		t.Fatalf("resolveConfiguredPath(relative) = %q, want %q", got, want)
	}

	absolute := filepath.Join(root, "absolute-plugin.so")
	if got := resolveConfiguredPath(root, absolute); got != absolute {
		t.Fatalf("resolveConfiguredPath(absolute) = %q, want unchanged %q", got, absolute)
	}
	if got := resolveConfiguredPath("", relative); got != relative {
		t.Fatalf("resolveConfiguredPath(empty root) = %q, want unchanged %q", got, relative)
	}
}
