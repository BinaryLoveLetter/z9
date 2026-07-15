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
)

func TestSaveMCPConfigsUsesConfiguredWorkingDir(t *testing.T) {
	configDir := t.TempDir()
	servicesDir := t.TempDir()
	inheritEnv := false
	cfg := &config.Config{WorkingDir: configDir}
	srv := &webServer{app: &App{
		Config:          cfg,
		CommandServices: &commands.ServiceContext{WorkingDir: servicesDir},
	}}

	err := srv.saveMCPConfigs(map[string]mcpServerRequest{
		"demo": {
			Name:           "demo",
			Command:        "demo-mcp",
			StdioFraming:   config.MCPStdioFramingJSONL,
			StartupTimeout: "30s",
			InheritEnv:     &inheritEnv,
		},
	})

	if err != nil {
		t.Fatalf("saveMCPConfigs failed: %v", err)
	}
	path := filepath.Join(servicesDir, ".alaric", "mcp-servers.json")
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("expected MCP config under command services working dir: %v", err)
	}
	configPath := filepath.Join(configDir, ".alaric", "mcp-servers.json")
	if _, err := os.Stat(configPath); !os.IsNotExist(err) {
		t.Fatalf("MCP config should not be written under app config dir, stat err=%v", err)
	}
	server := cfg.MCPServers["demo"]
	if server.Command != "demo-mcp" || server.StdioFraming != config.MCPStdioFramingJSONL || server.StartupTimeout != "30s" || server.InheritEnv == nil || *server.InheritEnv {
		t.Fatalf("config MCP server was not updated: %#v", cfg.MCPServers)
	}
}

func TestHandleMCPListUsesEffectiveConfigWhenAppConfigMissing(t *testing.T) {
	enabled := true
	inheritEnv := false
	srv := &webServer{
		cfg: &config.Config{MCPServers: map[string]config.MCPServerConfig{
			"demo": {
				Command:        "demo-mcp",
				Args:           []string{"--stdio"},
				Enabled:        &enabled,
				StdioFraming:   config.MCPStdioFramingJSONL,
				StartupTimeout: "30s",
				InheritEnv:     &inheritEnv,
			},
		}},
		app: &App{},
	}
	req := httptest.NewRequest(http.MethodGet, "/api/mcp/list", nil)
	rr := httptest.NewRecorder()

	srv.handleMCPManage(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d body=%s", rr.Code, rr.Body.String())
	}
	var got struct {
		Servers map[string]mcpServerRequest `json:"servers"`
	}
	if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	server, ok := got.Servers["demo"]
	if !ok || server.Command != "demo-mcp" || len(server.Args) != 1 || server.Args[0] != "--stdio" || server.Enabled == nil || !*server.Enabled || server.StdioFraming != config.MCPStdioFramingJSONL || server.StartupTimeout != "30s" || server.InheritEnv == nil || *server.InheritEnv {
		t.Fatalf("unexpected MCP list response: %#v", got.Servers)
	}
}

func TestHandleMCPUpdatePreservesRuntimeOptionsWhenOmitted(t *testing.T) {
	workingDir := t.TempDir()
	enabled := false
	inheritEnv := false
	cfg := &config.Config{
		WorkingDir: workingDir,
		MCPServers: map[string]config.MCPServerConfig{
			"demo": {
				Command:        "demo-mcp",
				Enabled:        &enabled,
				StdioFraming:   config.MCPStdioFramingJSONL,
				StartupTimeout: "30s",
				InheritEnv:     &inheritEnv,
			},
		},
	}
	srv := &webServer{app: &App{
		Config:          cfg,
		CommandServices: &commands.ServiceContext{WorkingDir: workingDir},
	}}
	req := httptest.NewRequest(http.MethodPost, "/api/mcp/update", strings.NewReader(`{"name":"demo","command":"updated-mcp","enabled":false}`))
	rr := httptest.NewRecorder()

	srv.handleMCPManage(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d body=%s", rr.Code, rr.Body.String())
	}
	server := cfg.MCPServers["demo"]
	if server.Command != "updated-mcp" || server.StdioFraming != config.MCPStdioFramingJSONL || server.StartupTimeout != "30s" || server.InheritEnv == nil || *server.InheritEnv {
		t.Fatalf("MCP runtime options were not preserved: %#v", server)
	}
}

func TestMCPWriteEndpointsRequireWritableAppConfig(t *testing.T) {
	enabled := true
	srv := &webServer{
		cfg: &config.Config{MCPServers: map[string]config.MCPServerConfig{
			"demo": {Command: "demo-mcp", Enabled: &enabled},
		}},
		app: &App{},
	}
	tests := []struct {
		name string
		path string
		body string
	}{
		{name: "add", path: "/api/mcp/add", body: `{"name":"new","command":"new-mcp"}`},
		{name: "update", path: "/api/mcp/update", body: `{"name":"demo","command":"updated-mcp"}`},
		{name: "remove", path: "/api/mcp/remove", body: `{"name":"demo"}`},
		{name: "toggle", path: "/api/mcp/toggle", body: `{"name":"demo","enabled":false}`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, tc.path, strings.NewReader(tc.body))
			rr := httptest.NewRecorder()

			srv.handleMCPManage(rr, req)

			if rr.Code != http.StatusServiceUnavailable {
				t.Fatalf("unexpected status: %d body=%s", rr.Code, rr.Body.String())
			}
			if !strings.Contains(rr.Body.String(), "mcp config is not writable") {
				t.Fatalf("expected writable config error, got %s", rr.Body.String())
			}
		})
	}
}
