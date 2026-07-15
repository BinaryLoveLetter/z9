package app

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/alaric-ai/alaric/internal/config"
	"github.com/alaric-ai/alaric/internal/mcp"
)

// handleMCPManage handles CRUD operations for MCP server configs.
// POST /api/mcp/add     — add a new server
// POST /api/mcp/update  — update an existing server
// POST /api/mcp/remove  — remove a server
// POST /api/mcp/toggle  — enable/disable a server
// GET  /api/mcp/list    — list configured servers
func (s *webServer) handleMCPManage(w http.ResponseWriter, r *http.Request) {
	if s == nil {
		webJSONError(w, http.StatusServiceUnavailable, "app not available")
		return
	}

	path := strings.TrimPrefix(r.URL.Path, "/api/mcp")
	switch path {
	case "/list":
		if r.Method != http.MethodGet {
			webJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		s.handleMCPList(w, r)
	case "/add":
		if r.Method != http.MethodPost {
			webJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		s.handleMCPAdd(w, r)
	case "/update":
		if r.Method != http.MethodPost {
			webJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		s.handleMCPUpdate(w, r)
	case "/remove":
		if r.Method != http.MethodPost {
			webJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		s.handleMCPRemove(w, r)
	case "/toggle":
		if r.Method != http.MethodPost {
			webJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		s.handleMCPToggle(w, r)
	default:
		webJSONError(w, http.StatusNotFound, "unknown mcp endpoint")
	}
}

type mcpServerRequest struct {
	Name           string            `json:"name"`
	URL            string            `json:"url,omitempty"`
	Command        string            `json:"command,omitempty"`
	Args           []string          `json:"args,omitempty"`
	Env            map[string]string `json:"env,omitempty"`
	Headers        map[string]string `json:"headers,omitempty"`
	Enabled        *bool             `json:"enabled,omitempty"`
	StdioFraming   string            `json:"stdio_framing,omitempty"`
	StartupTimeout string            `json:"startup_timeout,omitempty"`
	InheritEnv     *bool             `json:"inherit_env,omitempty"`
}

func (s *webServer) handleMCPList(w http.ResponseWriter, _ *http.Request) {
	servers := s.getMCPConfigs()
	webJSON(w, http.StatusOK, map[string]any{"servers": servers})
}

func (s *webServer) requireWritableMCPConfig(w http.ResponseWriter) bool {
	if s == nil || s.app == nil || s.app.Config == nil {
		webJSONError(w, http.StatusServiceUnavailable, "mcp config is not writable")
		return false
	}
	return true
}

func (s *webServer) handleMCPAdd(w http.ResponseWriter, r *http.Request) {
	var req mcpServerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Name == "" {
		webJSONError(w, http.StatusBadRequest, "name required")
		return
	}
	if req.URL == "" && req.Command == "" {
		webJSONError(w, http.StatusBadRequest, "url or command required")
		return
	}
	if !s.requireWritableMCPConfig(w) {
		return
	}

	servers := s.getMCPConfigs()
	if _, exists := servers[req.Name]; exists {
		webJSONError(w, http.StatusConflict, "server already exists")
		return
	}

	servers[req.Name] = mcpServerRequest{
		Name:           req.Name,
		URL:            req.URL,
		Command:        req.Command,
		Args:           req.Args,
		Env:            req.Env,
		Headers:        req.Headers,
		Enabled:        req.Enabled,
		StdioFraming:   req.StdioFraming,
		StartupTimeout: req.StartupTimeout,
		InheritEnv:     req.InheritEnv,
	}
	if err := s.saveMCPConfigs(servers); err != nil {
		webJSONError(w, http.StatusInternalServerError, webFriendlyError(err))
		return
	}
	s.reloadMCPManager()
	webJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *webServer) handleMCPUpdate(w http.ResponseWriter, r *http.Request) {
	var req mcpServerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Name == "" {
		webJSONError(w, http.StatusBadRequest, "name required")
		return
	}
	if !s.requireWritableMCPConfig(w) {
		return
	}

	servers := s.getMCPConfigs()
	existing, exists := servers[req.Name]
	if !exists {
		webJSONError(w, http.StatusNotFound, "server not found")
		return
	}
	if req.StdioFraming == "" {
		req.StdioFraming = existing.StdioFraming
	}
	if req.StartupTimeout == "" {
		req.StartupTimeout = existing.StartupTimeout
	}
	if req.InheritEnv == nil {
		req.InheritEnv = existing.InheritEnv
	}

	servers[req.Name] = mcpServerRequest{
		Name:           req.Name,
		URL:            req.URL,
		Command:        req.Command,
		Args:           req.Args,
		Env:            req.Env,
		Headers:        req.Headers,
		Enabled:        req.Enabled,
		StdioFraming:   req.StdioFraming,
		StartupTimeout: req.StartupTimeout,
		InheritEnv:     req.InheritEnv,
	}
	if err := s.saveMCPConfigs(servers); err != nil {
		webJSONError(w, http.StatusInternalServerError, webFriendlyError(err))
		return
	}
	s.reloadMCPManager()
	webJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *webServer) handleMCPRemove(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name string `json:"name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Name == "" {
		webJSONError(w, http.StatusBadRequest, "name required")
		return
	}
	if !s.requireWritableMCPConfig(w) {
		return
	}

	servers := s.getMCPConfigs()
	if _, exists := servers[req.Name]; !exists {
		webJSONError(w, http.StatusNotFound, "server not found")
		return
	}

	delete(servers, req.Name)
	if err := s.saveMCPConfigs(servers); err != nil {
		webJSONError(w, http.StatusInternalServerError, webFriendlyError(err))
		return
	}
	s.reloadMCPManager()
	webJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *webServer) handleMCPToggle(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name    string `json:"name"`
		Enabled bool   `json:"enabled"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Name == "" {
		webJSONError(w, http.StatusBadRequest, "name required")
		return
	}
	if !s.requireWritableMCPConfig(w) {
		return
	}

	servers := s.getMCPConfigs()
	srv, exists := servers[req.Name]
	if !exists {
		webJSONError(w, http.StatusNotFound, "server not found")
		return
	}

	srv.Enabled = &req.Enabled
	servers[req.Name] = srv
	if err := s.saveMCPConfigs(servers); err != nil {
		webJSONError(w, http.StatusInternalServerError, webFriendlyError(err))
		return
	}
	s.reloadMCPManager()
	webJSON(w, http.StatusOK, map[string]any{"ok": true})
}

// getMCPConfigs reads current MCP server configs from the config.
func (s *webServer) getMCPConfigs() map[string]mcpServerRequest {
	servers := make(map[string]mcpServerRequest)
	cfg := s.effectiveConfig()
	if cfg == nil || cfg.MCPServers == nil {
		return servers
	}
	for name, serverCfg := range cfg.MCPServers {
		servers[name] = mcpServerRequest{
			Name:           name,
			URL:            serverCfg.URL,
			Command:        serverCfg.Command,
			Args:           serverCfg.Args,
			Env:            serverCfg.Env,
			Headers:        serverCfg.Headers,
			Enabled:        serverCfg.Enabled,
			StdioFraming:   serverCfg.StdioFraming,
			StartupTimeout: serverCfg.StartupTimeout,
			InheritEnv:     serverCfg.InheritEnv,
		}
	}
	return servers
}

// saveMCPConfigs persists MCP server configs to .alaric/mcp-servers.json.
func (s *webServer) saveMCPConfigs(servers map[string]mcpServerRequest) error {
	if s == nil || s.app == nil || s.app.Config == nil {
		return fmt.Errorf("MCP app config is not available")
	}
	mcpServers := make(map[string]config.MCPServerConfig)
	for name, srv := range servers {
		mcpServers[name] = config.MCPServerConfig{
			Command:        srv.Command,
			Args:           srv.Args,
			Env:            srv.Env,
			URL:            srv.URL,
			Headers:        srv.Headers,
			Enabled:        srv.Enabled,
			StdioFraming:   srv.StdioFraming,
			StartupTimeout: srv.StartupTimeout,
			InheritEnv:     srv.InheritEnv,
		}
	}
	s.app.Config.MCPServers = mcpServers

	workingDir, ok := s.configuredWorkingDir()
	if !ok {
		return fmt.Errorf("MCP config working directory is not configured")
	}
	dir := filepath.Join(workingDir, ".alaric")
	if err := os.MkdirAll(dir, 0750); err != nil {
		return fmt.Errorf("create MCP config directory: %w", err)
	}
	path := filepath.Join(dir, "mcp-servers.json")
	data, err := json.MarshalIndent(servers, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0600)
}

// reloadMCPManager restarts the MCP manager with updated configs.
func (s *webServer) reloadMCPManager() {
	if s == nil || s.app == nil || s.app.Config == nil {
		return
	}
	if s.app.MCPManager != nil {
		if err := s.app.MCPManager.Close(); err != nil {
			slog.Warn("mcp: manager close failed during reload", "error", err)
		}
	}
	s.app.MCPManager = mcp.NewManager(context.Background(), s.app.Config.MCPServers)
}
