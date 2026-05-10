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

	"github.com/z9-ai/z9/internal/types"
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
	OpenFiles      []string          `json:"open_files,omitempty"`
	LastRefreshAt  time.Time         `json:"last_refresh_at,omitempty"`
	LastRefreshErr string            `json:"last_refresh_error,omitempty"`
}

func NewManager(workingDir string, configs []ServerConfig) *Manager {
	if len(configs) == 0 {
		configs = DefaultServerConfigs()
	}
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
	content, err := os.ReadFile(absPath)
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
	for file := range m.openFiles {
		out.OpenFiles = append(out.OpenFiles, file)
	}
	sort.Strings(out.OpenFiles)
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
	if reason := m.disabled[key]; reason != "" {
		m.mu.Unlock()
		return nil, fmt.Errorf("LSP server %s disabled: %s", key, reason)
	}
	m.mu.Unlock()

	if m.lookPath != nil {
		if _, err := m.lookPath(cfg.Command); err != nil {
			m.disable(key, err.Error())
			return nil, err
		}
	}

	client, err := m.newClient(ctx, cfg, m.workingDir)
	if err != nil {
		m.disable(key, err.Error())
		return nil, err
	}
	m.mu.Lock()
	if existing := m.clients[key]; existing != nil {
		m.mu.Unlock()
		_ = client.Shutdown(ctx)
		return existing, nil
	}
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

func managerKey(cfg ServerConfig) string {
	if cfg.LanguageID != "" {
		return cfg.LanguageID
	}
	return cfg.Command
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
