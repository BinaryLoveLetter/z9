package app

import (
	"context"
	"encoding/json"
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
	w.Header().Set("Content-Type", "application/json")

	if s.app == nil || s.app.Config == nil {
		webJSON(w, http.StatusServiceUnavailable, map[string]any{"error": "app not available"})
		return
	}

	path := strings.TrimPrefix(r.URL.Path, "/api/mcp")
	switch path {
	case "/list":
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		s.handleMCPList(w, r)
	case "/add":
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		s.handleMCPAdd(w, r)
	case "/update":
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		s.handleMCPUpdate(w, r)
	case "/remove":
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		s.handleMCPRemove(w, r)
	case "/toggle":
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		s.handleMCPToggle(w, r)
	default:
		webJSON(w, http.StatusNotFound, map[string]any{"error": "unknown mcp endpoint"})
	}
}

type mcpServerRequest struct {
	Name    string            `json:"name"`
	URL     string            `json:"url,omitempty"`
	Command string            `json:"command,omitempty"`
	Args    []string          `json:"args,omitempty"`
	Env     map[string]string `json:"env,omitempty"`
	Headers map[string]string `json:"headers,omitempty"`
	Enabled *bool             `json:"enabled,omitempty"`
}

func (s *webServer) handleMCPList(w http.ResponseWriter, _ *http.Request) {
	servers := s.getMCPConfigs()
	webJSON(w, http.StatusOK, map[string]any{"servers": servers})
}

func (s *webServer) handleMCPAdd(w http.ResponseWriter, r *http.Request) {
	var req mcpServerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Name == "" {
		webJSON(w, http.StatusBadRequest, map[string]any{"error": "name required"})
		return
	}
	if req.URL == "" && req.Command == "" {
		webJSON(w, http.StatusBadRequest, map[string]any{"error": "url or command required"})
		return
	}

	servers := s.getMCPConfigs()
	if _, exists := servers[req.Name]; exists {
		webJSON(w, http.StatusConflict, map[string]any{"error": "server already exists"})
		return
	}

	servers[req.Name] = mcpServerRequest{
		Name:    req.Name,
		URL:     req.URL,
		Command: req.Command,
		Args:    req.Args,
		Env:     req.Env,
		Headers: req.Headers,
		Enabled: req.Enabled,
	}
	if err := s.saveMCPConfigs(servers); err != nil {
		webJSON(w, http.StatusInternalServerError, map[string]any{"error": webFriendlyError(err)})
		return
	}
	s.reloadMCPManager()
	webJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *webServer) handleMCPUpdate(w http.ResponseWriter, r *http.Request) {
	var req mcpServerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Name == "" {
		webJSON(w, http.StatusBadRequest, map[string]any{"error": "name required"})
		return
	}

	servers := s.getMCPConfigs()
	if _, exists := servers[req.Name]; !exists {
		webJSON(w, http.StatusNotFound, map[string]any{"error": "server not found"})
		return
	}

	servers[req.Name] = mcpServerRequest{
		Name:    req.Name,
		URL:     req.URL,
		Command: req.Command,
		Args:    req.Args,
		Env:     req.Env,
		Headers: req.Headers,
		Enabled: req.Enabled,
	}
	if err := s.saveMCPConfigs(servers); err != nil {
		webJSON(w, http.StatusInternalServerError, map[string]any{"error": webFriendlyError(err)})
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
		webJSON(w, http.StatusBadRequest, map[string]any{"error": "name required"})
		return
	}

	servers := s.getMCPConfigs()
	if _, exists := servers[req.Name]; !exists {
		webJSON(w, http.StatusNotFound, map[string]any{"error": "server not found"})
		return
	}

	delete(servers, req.Name)
	if err := s.saveMCPConfigs(servers); err != nil {
		webJSON(w, http.StatusInternalServerError, map[string]any{"error": webFriendlyError(err)})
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
		webJSON(w, http.StatusBadRequest, map[string]any{"error": "name required"})
		return
	}

	servers := s.getMCPConfigs()
	srv, exists := servers[req.Name]
	if !exists {
		webJSON(w, http.StatusNotFound, map[string]any{"error": "server not found"})
		return
	}

	srv.Enabled = &req.Enabled
	servers[req.Name] = srv
	if err := s.saveMCPConfigs(servers); err != nil {
		webJSON(w, http.StatusInternalServerError, map[string]any{"error": webFriendlyError(err)})
		return
	}
	s.reloadMCPManager()
	webJSON(w, http.StatusOK, map[string]any{"ok": true})
}

// getMCPConfigs reads current MCP server configs from the config.
func (s *webServer) getMCPConfigs() map[string]mcpServerRequest {
	servers := make(map[string]mcpServerRequest)
	if s.app.Config.MCPServers == nil {
		return servers
	}
	for name, cfg := range s.app.Config.MCPServers {
		servers[name] = mcpServerRequest{
			Name:    name,
			URL:     cfg.URL,
			Command: cfg.Command,
			Args:    cfg.Args,
			Env:     cfg.Env,
			Headers: cfg.Headers,
			Enabled: cfg.Enabled,
		}
	}
	return servers
}

// saveMCPConfigs persists MCP server configs to .alaric/mcp-servers.json.
func (s *webServer) saveMCPConfigs(servers map[string]mcpServerRequest) error {
	mcpServers := make(map[string]config.MCPServerConfig)
	for name, srv := range servers {
		mcpServers[name] = config.MCPServerConfig{
			Command: srv.Command,
			Args:    srv.Args,
			Env:     srv.Env,
			URL:     srv.URL,
			Headers: srv.Headers,
			Enabled: srv.Enabled,
		}
	}
	s.app.Config.MCPServers = mcpServers

	dir := filepath.Join(s.app.Config.WorkingDir, ".alaric")
	os.MkdirAll(dir, 0755)
	path := filepath.Join(dir, "mcp-servers.json")
	data, err := json.MarshalIndent(servers, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0600)
}

// reloadMCPManager restarts the MCP manager with updated configs.
func (s *webServer) reloadMCPManager() {
	if s.app.MCPManager != nil {
		_ = s.app.MCPManager.Close()
	}
	s.app.MCPManager = mcp.NewManager(context.Background(), s.app.Config.MCPServers)
}
