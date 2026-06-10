package lsp

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/alaric-ai/alaric/internal/types"
)

type managedClient interface {
	OpenFile(ctx context.Context, filePath, languageID, content string) error
	NotifyChange(ctx context.Context, filePath, content string) error
	CloseFile(ctx context.Context, filePath string) error
	GetAllDiagnostics() map[string][]Diagnostic
	Shutdown(ctx context.Context) error
}

// Manager lazily starts language servers, keeps opened files in sync, and
// exposes the latest diagnostics as a prompt-ready summary.
type Manager struct {
	workingDir string
	configs    []ServerConfig

	mu             sync.Mutex
	clients        map[string]managedClient
	openFiles      map[string]string
	disabled       map[string]string
	lastRefreshAt  time.Time
	lastRefreshErr string

	newClient func(ctx context.Context, cfg ServerConfig, workingDir string) (managedClient, error)
	lookPath  func(file string) (string, error)
}

type ManagerStatus struct {
	ActiveServers  int               `json:"active_servers"`
	Disabled       map[string]string `json:"disabled,omitempty"`
	Servers        []ServerStatus    `json:"servers"`
	OpenFiles      []string          `json:"open_files,omitempty"`
	LastRefreshAt  time.Time         `json:"last_refresh_at,omitempty"`
	LastRefreshErr string            `json:"last_refresh_error,omitempty"`
}

type ServerStatus struct {
	Name         string   `json:"name"`
	LanguageID   string   `json:"language_id,omitempty"`
	Command      string   `json:"command,omitempty"`
	Enabled      bool     `json:"enabled"`
	Active       bool     `json:"active"`
	Source       string   `json:"source,omitempty"`
	FilePatterns []string `json:"file_patterns,omitempty"`
	LastError    string   `json:"last_error,omitempty"`
}

func NewManager(workingDir string, configs []ServerConfig) *Manager {
	configs = mergeServerConfigs(configs)
	m := &Manager{
		workingDir: workingDir,
		configs:    append([]ServerConfig(nil), configs...),
		clients:    make(map[string]managedClient),
		openFiles:  make(map[string]string),
		disabled:   make(map[string]string),
		lookPath:   exec.LookPath,
	}
	m.newClient = func(ctx context.Context, cfg ServerConfig, workingDir string) (managedClient, error) {
		return NewClient(ctx, cfg.Command, cfg.Args, workingDir)
	}
	for _, cfg := range m.configs {
		if !cfg.Enabled {
			m.disabled[managerKey(cfg)] = "disabled by configuration"
		}
	}
	return m
}

func (m *Manager) RefreshFromTool(ctx context.Context, data types.ToolHookData, result types.ToolResult) error {
	if m == nil {
		return nil
	}
	switch data.ToolName {
	case "read":
		return m.RefreshFile(ctx, inputString(data.Input, "file_path"))
	case "write", "edit", "patch":
		if result.IsError {
			return nil
		}
		return m.RefreshFile(ctx, inputString(data.Input, "file_path"))
	case "bash":
		return m.RefreshOpenFiles(ctx)
	default:
		return nil
	}
}

func (m *Manager) RefreshFile(ctx context.Context, filePath string) error {
	if m == nil {
		return nil
	}
	absPath, err := m.resolvePath(filePath)
	if err != nil {
		m.recordRefreshError(err)
		return err
	}
	cfg, ok := m.configForFile(absPath)
	if !ok {
		return nil
	}
	content, err := os.ReadFile(absPath) // #nosec G304 -- absPath is constrained by resolvePath before reading.
	if err != nil {
		m.recordRefreshError(err)
		return err
	}
	client, err := m.ensureClient(ctx, cfg)
	if err != nil {
		m.recordRefreshError(err)
		return err
	}

	m.mu.Lock()
	_, alreadyOpen := m.openFiles[absPath]
	m.mu.Unlock()

	if alreadyOpen {
		err = client.NotifyChange(ctx, absPath, string(content))
	} else {
		err = client.OpenFile(ctx, absPath, cfg.LanguageID, string(content))
		if err == nil {
			m.mu.Lock()
			m.openFiles[absPath] = managerKey(cfg)
			m.mu.Unlock()
		}
	}
	if err != nil {
		m.recordRefreshError(err)
		return err
	}
	m.recordRefreshSuccess()
	return nil
}

func (m *Manager) RefreshOpenFiles(ctx context.Context) error {
	if m == nil {
		return nil
	}
	m.mu.Lock()
	files := make([]string, 0, len(m.openFiles))
	for file := range m.openFiles {
		files = append(files, file)
	}
	m.mu.Unlock()
	var firstErr error
	for _, file := range files {
		if err := m.RefreshFile(ctx, file); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return firstErr
}

func (m *Manager) BuildDiagnosticsSummary() *DiagnosticSummary {
	if m == nil {
		return nil
	}
	all := make(map[string][]Diagnostic)
	m.mu.Lock()
	clients := make([]managedClient, 0, len(m.clients))
	for _, client := range m.clients {
		clients = append(clients, client)
	}
	m.mu.Unlock()
	for _, client := range clients {
		for file, diagnostics := range client.GetAllDiagnostics() {
			all[file] = append(all[file], diagnostics...)
		}
	}
	return BuildDiagnosticsSummary(all)
}

func (m *Manager) Status() ManagerStatus {
	out := ManagerStatus{
		Disabled: map[string]string{},
		Servers:  []ServerStatus{},
	}
	if m == nil {
		return out
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	out.ActiveServers = len(m.clients)
	out.LastRefreshAt = m.lastRefreshAt
	out.LastRefreshErr = m.lastRefreshErr
	for key, reason := range m.disabled {
		out.Disabled[key] = reason
	}
	for _, cfg := range m.configs {
		key := managerKey(cfg)
		status := ServerStatus{
			Name:         displayName(cfg),
			LanguageID:   cfg.LanguageID,
			Command:      cfg.Command,
			Enabled:      cfg.Enabled,
			Active:       m.clients[key] != nil,
			Source:       cfg.Source,
			FilePatterns: append([]string(nil), cfg.FilePatterns...),
			LastError:    m.disabled[key],
		}
		out.Servers = append(out.Servers, status)
	}
	for file := range m.openFiles {
		out.OpenFiles = append(out.OpenFiles, file)
	}
	sort.Strings(out.OpenFiles)
	sort.Slice(out.Servers, func(i, j int) bool {
		return out.Servers[i].Name < out.Servers[j].Name
	})
	if len(out.Disabled) == 0 {
		out.Disabled = nil
	}
	return out
}

func (m *Manager) Shutdown(ctx context.Context) error {
	if m == nil {
		return nil
	}
	m.mu.Lock()
	clients := make([]managedClient, 0, len(m.clients))
	for _, client := range m.clients {
		clients = append(clients, client)
	}
	m.clients = make(map[string]managedClient)
	m.openFiles = make(map[string]string)
	m.mu.Unlock()

	var firstErr error
	for _, client := range clients {
		if err := client.Shutdown(ctx); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return firstErr
}

func (m *Manager) ensureClient(ctx context.Context, cfg ServerConfig) (managedClient, error) {
	key := managerKey(cfg)
	m.mu.Lock()
	if client := m.clients[key]; client != nil {
		m.mu.Unlock()
		return client, nil
	}
	if !cfg.Enabled {
		m.mu.Unlock()
		return nil, fmt.Errorf("LSP server %s disabled by configuration", key)
	}
	if reason := m.disabled[key]; reason != "" {
		m.mu.Unlock()
		return nil, fmt.Errorf("LSP server %s disabled: %s", key, reason)
	}
	m.mu.Unlock()

	if strings.TrimSpace(cfg.Command) == "" {
		err := fmt.Errorf("LSP server %s command is required", key)
		m.disable(key, err.Error())
		return nil, err
	}
	if m.lookPath != nil {
		if _, err := m.lookPath(cfg.Command); err != nil {
			m.disable(key, err.Error())
			return nil, err
		}
	}

	m.mu.Lock()
	if existing := m.clients[key]; existing != nil {
		m.mu.Unlock()
		return existing, nil
	}
	m.mu.Unlock()
	client, err := m.newClient(ctx, cfg, m.workingDir)
	if err != nil {
		m.disable(key, err.Error())
		return nil, err
	}
	m.mu.Lock()
	m.clients[key] = client
	m.mu.Unlock()
	return client, nil
}

func (m *Manager) disable(key, reason string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.disabled[key] = reason
}

func (m *Manager) recordRefreshSuccess() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.lastRefreshAt = time.Now()
	m.lastRefreshErr = ""
}

func (m *Manager) recordRefreshError(err error) {
	if err == nil {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.lastRefreshErr = err.Error()
}

func (m *Manager) configForFile(filePath string) (ServerConfig, bool) {
	rel := filePath
	if m.workingDir != "" {
		if r, err := filepath.Rel(m.workingDir, filePath); err == nil {
			rel = r
		}
	}
	base := filepath.Base(filePath)
	for _, cfg := range m.configs {
		if !cfg.Enabled {
			continue
		}
		for _, pattern := range cfg.FilePatterns {
			if matchPattern(pattern, base) || matchPattern(filepath.ToSlash(pattern), filepath.ToSlash(rel)) {
				return cfg, true
			}
		}
	}
	return ServerConfig{}, false
}

func (m *Manager) resolvePath(path string) (string, error) {
	path = strings.TrimSpace(path)
	if path == "" {
		return "", fmt.Errorf("file path is required")
	}
	if !filepath.IsAbs(path) {
		path = filepath.Join(m.workingDir, path)
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	if m.workingDir == "" {
		return abs, nil
	}
	root, err := filepath.Abs(m.workingDir)
	if err != nil {
		return "", err
	}
	rel, err := filepath.Rel(root, abs)
	if err != nil {
		return "", err
	}
	if rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) || filepath.IsAbs(rel) {
		return "", fmt.Errorf("refusing to refresh diagnostics outside working directory: %s", path)
	}
	return abs, nil
}

func matchPattern(pattern, value string) bool {
	ok, err := filepath.Match(pattern, value)
	return err == nil && ok
}

func mergeServerConfigs(project []ServerConfig) []ServerConfig {
	defaults := DefaultServerConfigs()
	if len(project) == 0 {
		return defaults
	}
	merged := make([]ServerConfig, 0, len(defaults)+len(project))
	index := make(map[string]int, len(defaults)+len(project))
	for _, cfg := range defaults {
		cfg = normalizeServerConfig(cfg, "default")
		key := configIdentity(cfg)
		index[key] = len(merged)
		merged = append(merged, cfg)
	}
	for _, cfg := range project {
		cfg = normalizeServerConfig(cfg, "project")
		key := configIdentity(cfg)
		if pos, ok := index[key]; ok {
			merged[pos] = overlayServerConfig(merged[pos], cfg)
			continue
		}
		index[key] = len(merged)
		merged = append(merged, cfg)
	}
	return merged
}

func overlayServerConfig(base, override ServerConfig) ServerConfig {
	out := base
	out.Source = override.Source
	out.Enabled = override.Enabled
	if override.Name != "" {
		out.Name = override.Name
	}
	if override.LanguageID != "" && override.LanguageID != override.Name {
		out.LanguageID = override.LanguageID
	}
	if override.Command != "" {
		out.Command = override.Command
	}
	if len(override.Args) > 0 {
		out.Args = override.Args
	}
	if len(override.FilePatterns) > 0 {
		out.FilePatterns = override.FilePatterns
	}
	return normalizeServerConfig(out, out.Source)
}

func normalizeServerConfig(cfg ServerConfig, fallbackSource string) ServerConfig {
	cfg.Name = strings.TrimSpace(cfg.Name)
	cfg.LanguageID = strings.TrimSpace(cfg.LanguageID)
	cfg.Command = strings.TrimSpace(cfg.Command)
	cfg.Source = strings.TrimSpace(cfg.Source)
	if cfg.Source == "" {
		cfg.Source = fallbackSource
	}
	if cfg.Name == "" {
		cfg.Name = cfg.LanguageID
	}
	if cfg.LanguageID == "" {
		cfg.LanguageID = cfg.Name
	}
	if !cfg.Enabled && cfg.Source == "default" {
		cfg.Enabled = true
	}
	cfg.Args = normalizeList(cfg.Args)
	cfg.FilePatterns = normalizeList(cfg.FilePatterns)
	return cfg
}

func normalizeList(values []string) []string {
	seen := make(map[string]struct{}, len(values))
	out := make([]string, 0, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}
		key := strings.ToLower(value)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, value)
	}
	return out
}

func configIdentity(cfg ServerConfig) string {
	key := strings.TrimSpace(cfg.Name)
	if key == "" {
		key = strings.TrimSpace(cfg.LanguageID)
	}
	if key == "" {
		key = strings.TrimSpace(cfg.Command)
	}
	return strings.ToLower(key)
}

func managerKey(cfg ServerConfig) string {
	if cfg.Name != "" {
		return cfg.Name
	}
	if cfg.LanguageID != "" {
		return cfg.LanguageID
	}
	return cfg.Command
}

func displayName(cfg ServerConfig) string {
	if cfg.Name != "" {
		return cfg.Name
	}
	return managerKey(cfg)
}

func inputString(input map[string]any, key string) string {
	if input == nil {
		return ""
	}
	if v, ok := input[key]; ok {
		return fmt.Sprintf("%v", v)
	}
	return ""
}
