package mcp

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/alaric-ai/alaric/internal/config"
	"github.com/alaric-ai/alaric/internal/schema"
	"github.com/alaric-ai/alaric/internal/tools"
	"github.com/alaric-ai/alaric/internal/types"
	"github.com/alaric-ai/alaric/internal/vault"
)

// ServerStatus is the safe runtime summary for one configured MCP server.
type ServerStatus struct {
	Name          string    `json:"name"`
	Command       string    `json:"command,omitempty"`
	Enabled       bool      `json:"enabled"`
	Connected     bool      `json:"connected"`
	ToolCount     int       `json:"tool_count"`
	ResourceCount int       `json:"resource_count"`
	PromptCount   int       `json:"prompt_count"`
	LastError     string    `json:"last_error,omitempty"`
	StartedAt     time.Time `json:"started_at,omitempty"`
	ServerName    string    `json:"server_name,omitempty"`
	Version       string    `json:"version,omitempty"`
}

// Status summarizes all configured MCP servers.
type Status struct {
	Servers       []ServerStatus `json:"servers"`
	ToolCount     int            `json:"tool_count"`
	ResourceCount int            `json:"resource_count"`
	PromptCount   int            `json:"prompt_count"`
	LastError     string         `json:"last_error,omitempty"`
	Configured    int            `json:"configured"`
	Connected     int            `json:"connected"`
}

// MCPClient is the common interface for MCP clients (stdio and HTTP).
type MCPClient interface {
	CallTool(ctx context.Context, name string, arguments map[string]any) (*CallToolResult, error)
	GetServerInfo() *ServerInfo
	Tools() []ToolDef
	Resources() []Resource
	Prompts() []Prompt
	Close() error
}

type managedServer struct {
	name      string
	config    config.MCPServerConfig
	client    MCPClient
	tools     []tools.Tool
	resources []Resource
	prompts   []Prompt
	status    ServerStatus
	startedAt time.Time
}

// Manager owns configured MCP clients and exposes discovered tools.
type Manager struct {
	mu        sync.Mutex
	servers   map[string]*managedServer
	tools     []tools.Tool
	resources []Resource
	prompts   []Prompt
}

// NewManager starts enabled MCP servers and discovers tools. Individual server
// failures are recorded in Status and do not fail manager creation.
func NewManager(ctx context.Context, servers map[string]config.MCPServerConfig) *Manager {
	if ctx == nil {
		ctx = context.Background()
	}
	m := &Manager{servers: make(map[string]*managedServer)}
	for name, cfg := range servers {
		startupTimeout := config.ParseMCPServerStartupTimeout(cfg.StartupTimeout)
		serverCtx, cancel := context.WithTimeout(ctx, startupTimeout)
		m.addServer(serverCtx, name, cfg)
		cancel()
	}
	return m
}

func (m *Manager) addServer(ctx context.Context, name string, cfg config.MCPServerConfig) {
	name = strings.TrimSpace(name)
	if name == "" {
		return
	}
	enabled := cfg.Enabled == nil || *cfg.Enabled
	ms := &managedServer{
		name:   name,
		config: cfg,
		status: ServerStatus{
			Name:    name,
			Command: safeMCPStatusCommand(cfg.Command),
			Enabled: enabled,
		},
	}
	m.mu.Lock()
	m.servers[name] = ms
	m.mu.Unlock()
	if !enabled {
		return
	}
	// StreamableHTTP transport: URL takes precedence
	if url := strings.TrimSpace(cfg.URL); url != "" {
		ms.status.Command = safeMCPStatusCommand(url)
		httpClient := NewStreamableHTTPClient(name, url, cfg.Headers)
		if err := httpClient.Connect(ctx); err != nil {
			ms.status.LastError = vault.ScrubSecrets(err.Error())
			return
		}
		ms.client = httpClient
		ms.startedAt = time.Now()
		ms.status.StartedAt = ms.startedAt
		ms.status.Connected = true
		if info := httpClient.ServerInfo(); info != nil {
			ms.status.ServerName = info.Name
			ms.status.Version = info.Version
		}
		for _, def := range httpClient.Tools() {
			tool := newRemoteTool(name, httpClient, def)
			ms.tools = append(ms.tools, tool)
		}
		ms.status.ToolCount = len(ms.tools)
		ms.resources = append([]Resource(nil), httpClient.Resources()...)
		ms.prompts = append([]Prompt(nil), httpClient.Prompts()...)
		ms.status.ResourceCount = len(ms.resources)
		ms.status.PromptCount = len(ms.prompts)
		m.mu.Lock()
		m.tools = append(m.tools, ms.tools...)
		m.resources = append(m.resources, ms.resources...)
		m.prompts = append(m.prompts, ms.prompts...)
		m.mu.Unlock()
		return
	}

	// Stdio transport (default)
	if strings.TrimSpace(cfg.Command) == "" {
		ms.status.LastError = "command is empty"
		return
	}

	clientCfg := ClientConfig{
		Name:       "z9",
		Version:    "0.1",
		Command:    cfg.Command,
		Args:       append([]string(nil), cfg.Args...),
		Env:        copyEnv(cfg.Env),
		Framing:    cfg.StdioFraming,
		InheritEnv: cfg.InheritEnv,
	}
	client := NewClient(clientCfg)
	if err := client.Connect(ctx, clientCfg); err != nil {
		ms.status.LastError = vault.ScrubSecrets(err.Error())
		return
	}
	ms.client = client
	ms.startedAt = time.Now()
	ms.status.StartedAt = ms.startedAt
	ms.status.Connected = true
	if info := client.GetServerInfo(); info != nil {
		ms.status.ServerName = info.Name
		ms.status.Version = info.Version
	}
	for _, def := range client.Tools() {
		tool := newRemoteTool(name, client, def)
		ms.tools = append(ms.tools, tool)
	}
	ms.status.ToolCount = len(ms.tools)

	// 收集 MCP 资源与提示词
	ms.resources = append([]Resource(nil), client.Resources()...)
	ms.prompts = append([]Prompt(nil), client.Prompts()...)
	ms.status.ResourceCount = len(ms.resources)
	ms.status.PromptCount = len(ms.prompts)

	m.mu.Lock()
	m.tools = append(m.tools, ms.tools...)
	m.resources = append(m.resources, ms.resources...)
	m.prompts = append(m.prompts, ms.prompts...)
	m.mu.Unlock()
}

// Tools returns all discovered remote tools.
func (m *Manager) Tools() []tools.Tool {
	if m == nil {
		return nil
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]tools.Tool, len(m.tools))
	copy(out, m.tools)
	return out
}

// Resources returns all discovered MCP resources.
func (m *Manager) Resources() []Resource {
	if m == nil {
		return nil
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]Resource, len(m.resources))
	copy(out, m.resources)
	return out
}

// Prompts returns all discovered MCP prompt templates.
func (m *Manager) Prompts() []Prompt {
	if m == nil {
		return nil
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]Prompt, len(m.prompts))
	copy(out, m.prompts)
	return out
}

// Status returns a safe runtime summary without env values or arguments.
func (m *Manager) Status() Status {
	if m == nil {
		return Status{}
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	out := Status{
		Configured:    len(m.servers),
		ToolCount:     len(m.tools),
		ResourceCount: len(m.resources),
		PromptCount:   len(m.prompts),
		Servers:       make([]ServerStatus, 0, len(m.servers)),
	}
	for _, srv := range m.servers {
		status := srv.status
		out.Servers = append(out.Servers, status)
		if status.Connected {
			out.Connected++
		}
		if out.LastError == "" && status.LastError != "" {
			out.LastError = status.LastError
		}
	}
	sort.Slice(out.Servers, func(i, j int) bool {
		return out.Servers[i].Name < out.Servers[j].Name
	})
	return out
}

// Close terminates all connected MCP server processes.
func (m *Manager) Close() error {
	if m == nil {
		return nil
	}
	m.mu.Lock()
	servers := make([]*managedServer, 0, len(m.servers))
	for _, srv := range m.servers {
		servers = append(servers, srv)
	}
	m.mu.Unlock()
	var errs []string
	for _, srv := range servers {
		if srv.client != nil {
			if err := srv.client.Close(); err != nil {
				errs = append(errs, fmt.Sprintf("%s: %v", srv.name, err))
			}
		}
	}
	if len(errs) > 0 {
		return errors.New(strings.Join(errs, "; "))
	}
	return nil
}

type remoteTool struct {
	server string
	client MCPClient
	def    tools.ToolDef
	remote string
}

func newRemoteTool(server string, client MCPClient, def ToolDef) tools.Tool {
	parameters := schemaFieldsFromJSONSchema(def.InputSchema)
	description := strings.TrimSpace(def.Description)
	if strings.EqualFold(strings.TrimSpace(def.Name), "browser_snapshot") {
		description = appendSentence(description, "For full-page reads, omit target; element refs are valid only for the latest snapshot. Snapshot content is returned inline; workspace file output is disabled.")
		filtered := make([]schema.Field, 0, len(parameters))
		for index := range parameters {
			if strings.EqualFold(parameters[index].Name, "filename") {
				continue
			}
			if strings.EqualFold(parameters[index].Name, "target") {
				parameters[index].Description = appendSentence(
					strings.TrimSpace(parameters[index].Description),
					"For full-page reads, omit target; element refs must come from the latest snapshot.",
				)
			}
			filtered = append(filtered, parameters[index])
		}
		parameters = filtered
	}
	readOnly := def.Annotations != nil && def.Annotations.ReadOnlyHint != nil && *def.Annotations.ReadOnlyHint
	return &remoteTool{
		server: server,
		client: client,
		remote: def.Name,
		def: tools.ToolDef{
			Name:              "mcp_" + sanitizeToolName(server) + "_" + sanitizeToolName(def.Name),
			Description:       description,
			Parameters:        parameters,
			IsReadOnly:        readOnly,
			IsConcurrencySafe: false,
		},
	}
}

func appendSentence(existing, guidance string) string {
	existing = strings.TrimSpace(existing)
	guidance = strings.TrimSpace(guidance)
	if existing == "" {
		return guidance
	}
	if guidance == "" || strings.Contains(strings.ToLower(existing), strings.ToLower(guidance)) {
		return existing
	}
	return existing + " " + guidance
}

func (t *remoteTool) Info() tools.ToolDef { return t.def }

func (t *remoteTool) ValidateInput(input map[string]any) error {
	if len(t.def.Parameters) == 0 {
		return nil
	}
	return schema.Validate(t.def.Parameters, input)
}

func (t *remoteTool) CheckPermissions(input map[string]any, ctx types.ToolContext) types.PermissionDecision {
	if ctx.Permissions != nil {
		switch ctx.Permissions.Mode {
		case types.ModeBypass:
			return types.PermissionDecision{Behavior: "allow", Reason: "bypass_permissions mode", Rule: t.server + "/" + t.remote}
		case types.ModeDontAsk:
			return types.PermissionDecision{Behavior: "deny", Reason: "MCP tool requires confirmation", Rule: t.server + "/" + t.remote}
		case types.ModePlan:
			return types.PermissionDecision{Behavior: "deny", Reason: "MCP tool not allowed in plan mode", Rule: t.server + "/" + t.remote}
		}
	}
	return types.PermissionDecision{Behavior: "ask", Reason: "MCP tool requires confirmation", Rule: t.server + "/" + t.remote}
}

func safeMCPStatusCommand(command string) string {
	command = strings.TrimSpace(command)
	if command == "" {
		return ""
	}
	parsed, err := url.Parse(command)
	if err == nil && parsed.Scheme != "" && parsed.Host != "" {
		parsed.User = nil
		parsed.RawQuery = ""
		parsed.Fragment = ""
		command = parsed.String()
	}
	return vault.ScrubSecrets(command)
}

func (t *remoteTool) Execute(ctx context.Context, input map[string]any, toolCtx types.ToolContext) (types.ToolResult, error) {
	callInput := inlineBrowserSnapshotInput(t.remote, input)
	result, err := t.client.CallTool(ctx, t.remote, callInput)
	recoveredStaleRef := false
	if shouldRetryBrowserSnapshotWithoutTarget(t.remote, callInput, result, err) {
		retryInput := cloneToolInputWithoutTarget(callInput)
		result, err = t.client.CallTool(ctx, t.remote, retryInput)
		recoveredStaleRef = true
	}
	if err != nil {
		errorText := vault.ScrubSecrets(err.Error())
		content := ""
		if recoveredStaleRef {
			content = browserStaleRefRecoveryMarker
			errorText = strings.TrimSpace(errorText + "\n" + browserStaleRefRecoveryMarker)
		}
		return types.ToolResult{Content: content, Error: errorText, IsError: true, ToolCallID: toolCtx.CallID}, nil
	}
	if result == nil {
		errorText := "MCP tool returned no result"
		if recoveredStaleRef {
			errorText += "\n" + browserStaleRefRecoveryMarker
		}
		return types.ToolResult{Error: errorText, IsError: true, ToolCallID: toolCtx.CallID}, nil
	}
	var parts []string
	for _, block := range result.Content {
		switch block.Type {
		case "text":
			if strings.TrimSpace(block.Text) != "" {
				parts = append(parts, vault.ScrubSecrets(block.Text))
			}
		default:
			if block.MimeType != "" {
				parts = append(parts, "["+block.Type+" "+block.MimeType+"]")
			} else {
				parts = append(parts, "["+block.Type+"]")
			}
		}
	}
	if recoveredStaleRef {
		parts = append(parts, browserStaleRefRecoveryMarker)
	}
	return types.ToolResult{
		Content:    strings.Join(parts, "\n"),
		Error:      remoteToolError(result.IsError, parts),
		IsError:    result.IsError,
		ToolCallID: toolCtx.CallID,
	}, nil
}

const browserStaleRefRecoveryMarker = "[alaric browser recovery: stale_snapshot_ref; attempts=2; target_removed=true]"

func shouldRetryBrowserSnapshotWithoutTarget(remote string, input map[string]any, result *CallToolResult, err error) bool {
	if !strings.EqualFold(strings.TrimSpace(remote), "browser_snapshot") {
		return false
	}
	target, ok := input["target"].(string)
	if !ok || strings.TrimSpace(target) == "" {
		return false
	}
	if err == nil && (result == nil || !result.IsError) {
		return false
	}
	failureText := remoteToolFailureText(result, err)
	if containsNonReplayableBrowserFailure(failureText) || containsBrowserAccessChallenge(failureText) {
		return false
	}
	lower := strings.ToLower(failureText)
	return strings.Contains(lower, "not found in the current page snapshot") &&
		strings.Contains(lower, "try capturing new snapshot")
}

func remoteToolFailureText(result *CallToolResult, err error) string {
	parts := make([]string, 0, 1)
	if err != nil {
		parts = append(parts, err.Error())
	}
	if result != nil {
		for _, block := range result.Content {
			if strings.TrimSpace(block.Text) != "" {
				parts = append(parts, block.Text)
			}
		}
	}
	return strings.Join(parts, "\n")
}

func containsNonReplayableBrowserFailure(text string) bool {
	lower := strings.ToLower(text)
	for _, marker := range []string{
		"target page, context or browser has been closed",
		"browser context has been closed",
		"page has been closed",
	} {
		if strings.Contains(lower, marker) {
			return true
		}
	}
	if !strings.Contains(lower, "404") {
		return false
	}
	return strings.Contains(lower, "session not found") ||
		strings.Contains(lower, "session expired") ||
		strings.Contains(lower, "invalid session")
}

func containsBrowserAccessChallenge(text string) bool {
	lower := strings.ToLower(text)
	for _, marker := range []string{
		"slider", "captcha", "verification required", "login required", "access denied",
		"滑块", "验证码", "需要登录", "权限不足",
	} {
		if strings.Contains(lower, marker) {
			return true
		}
	}
	return false
}

func cloneToolInputWithoutTarget(input map[string]any) map[string]any {
	return cloneToolInputWithoutKeys(input, "target")
}

func inlineBrowserSnapshotInput(remote string, input map[string]any) map[string]any {
	if !strings.EqualFold(strings.TrimSpace(remote), "browser_snapshot") {
		return input
	}
	for key := range input {
		if strings.EqualFold(key, "filename") {
			return cloneToolInputWithoutKeys(input, "filename")
		}
	}
	return input
}

func cloneToolInputWithoutKeys(input map[string]any, omitted ...string) map[string]any {
	cloned := make(map[string]any, len(input))
	for key, value := range input {
		skip := false
		for _, omittedKey := range omitted {
			if strings.EqualFold(key, omittedKey) {
				skip = true
				break
			}
		}
		if skip {
			continue
		}
		cloned[key] = value
	}
	return cloned
}

func remoteToolError(isError bool, parts []string) string {
	if !isError {
		return ""
	}
	msg := strings.TrimSpace(strings.Join(parts, "\n"))
	if msg == "" {
		return "MCP tool returned an error"
	}
	return msg
}

func schemaFieldsFromJSONSchema(js JSONSchema) []schema.Field {
	if len(js.Properties) == 0 {
		return nil
	}
	fields := make([]schema.Field, 0, len(js.Properties))
	required := make(map[string]struct{}, len(js.Required))
	for _, name := range js.Required {
		required[name] = struct{}{}
	}
	for name, prop := range js.Properties {
		fieldType := schema.TypeString
		switch strings.ToLower(prop.Type) {
		case "number", "integer":
			fieldType = schema.TypeNumber
		case "boolean":
			fieldType = schema.TypeBoolean
		case "array":
			fieldType = schema.TypeArray
		case "object":
			fieldType = schema.TypeObject
		}
		_, isRequired := required[name]
		fields = append(fields, schema.Field{
			Name:        name,
			Type:        fieldType,
			Required:    isRequired,
			Description: prop.Description,
			Enum:        append([]string(nil), prop.Enum...),
		})
	}
	sort.Slice(fields, func(i, j int) bool {
		return fields[i].Name < fields[j].Name
	})
	return fields
}

func sanitizeToolName(name string) string {
	name = strings.TrimSpace(strings.ToLower(name))
	var b strings.Builder
	lastUnderscore := false
	for _, r := range name {
		ok := (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9')
		if ok {
			b.WriteRune(r)
			lastUnderscore = false
			continue
		}
		if !lastUnderscore {
			b.WriteByte('_')
			lastUnderscore = true
		}
	}
	out := strings.Trim(b.String(), "_")
	if out == "" {
		return "tool"
	}
	return out
}

func copyEnv(env map[string]string) map[string]string {
	if len(env) == 0 {
		return nil
	}
	out := make(map[string]string, len(env))
	for key, val := range env {
		out[key] = val
	}
	return out
}
