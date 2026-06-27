package app

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"

	"github.com/alaric-ai/alaric/internal/commands"
)

type webExtensionSummary struct {
	Total     int `json:"total"`
	Attention int `json:"attention"`
	MCP       int `json:"mcp"`
	Skills    int `json:"skills"`
	Plugins   int `json:"plugins"`
	Commands  int `json:"commands"`
}

type webExtensionItem struct {
	ID            string   `json:"id"`
	Type          string   `json:"type"`
	Name          string   `json:"name"`
	Source        string   `json:"source,omitempty"`
	Status        string   `json:"status"`
	Enabled       bool     `json:"enabled"`
	Risk          string   `json:"risk"`
	Health        string   `json:"health"`
	Details       string   `json:"details,omitempty"`
	EnvVars       []string `json:"env_vars,omitempty"`
	ToolCount     int      `json:"tool_count,omitempty"`
	ResourceCount int      `json:"resource_count,omitempty"`
	PromptCount   int      `json:"prompt_count,omitempty"`
	Actions       []string `json:"actions,omitempty"`
}

type webExtensionDryRunCheck struct {
	Name    string `json:"name"`
	Status  string `json:"status"`
	Message string `json:"message,omitempty"`
}

type webExtensionDryRunResponse struct {
	OK     bool                      `json:"ok"`
	ID     string                    `json:"id"`
	Status string                    `json:"status"`
	Checks []webExtensionDryRunCheck `json:"checks"`
}

func (s *webServer) handleExtensionsSummary(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		webJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	items := s.extensionItems()
	summary := webExtensionSummary{Total: len(items)}
	for _, item := range items {
		switch item.Type {
		case "mcp":
			summary.MCP++
		case "skill":
			summary.Skills++
		case "plugin":
			summary.Plugins++
		case "command":
			summary.Commands++
		}
		if item.Status == "attention" || item.Risk == "high" {
			summary.Attention++
		}
	}
	webJSON(w, http.StatusOK, map[string]any{
		"summary": summary,
		"items":   items,
	})
}

func (s *webServer) handleExtensionDryRun(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		webJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	var req struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.ID) == "" {
		webJSONError(w, http.StatusBadRequest, "id required")
		return
	}
	result := s.extensionDryRun(strings.TrimSpace(req.ID))
	webJSON(w, http.StatusOK, result)
}

func (s *webServer) extensionItems() []webExtensionItem {
	items := []webExtensionItem{}
	items = append(items, s.mcpExtensionItems()...)
	items = append(items, s.skillExtensionItems()...)
	items = append(items, s.pluginExtensionItems()...)
	items = append(items, s.commandExtensionItems()...)
	sort.Slice(items, func(i, j int) bool {
		if items[i].Type != items[j].Type {
			return items[i].Type < items[j].Type
		}
		return items[i].Name < items[j].Name
	})
	return items
}

func (s *webServer) extensionDryRun(id string) webExtensionDryRunResponse {
	switch {
	case strings.HasPrefix(id, "mcp:"):
		return s.mcpExtensionDryRun(strings.TrimPrefix(id, "mcp:"), id)
	case strings.HasPrefix(id, "skill:"):
		return s.skillExtensionDryRun(strings.TrimPrefix(id, "skill:"), id)
	case strings.HasPrefix(id, "plugin:"):
		return s.pluginExtensionDryRun(strings.TrimPrefix(id, "plugin:"), id)
	case strings.HasPrefix(id, "command:"):
		return s.commandExtensionDryRun(strings.TrimPrefix(id, "command:"), id)
	default:
		return webExtensionDryRunResponse{OK: false, ID: id, Status: "failed", Checks: []webExtensionDryRunCheck{{Name: "id", Status: "failed", Message: "未知扩展 id。"}}}
	}
}

func (s *webServer) mcpExtensionItems() []webExtensionItem {
	cfg := s.effectiveConfig()
	if cfg == nil {
		return []webExtensionItem{}
	}
	statusByName := map[string]commands.MCPServerInfo{}
	if s != nil && s.app != nil && s.app.MCPManager != nil {
		for _, server := range mcpSummaryForCommands(s.app.MCPManager).Servers {
			statusByName[server.Name] = server
		}
	}
	items := make([]webExtensionItem, 0, len(cfg.MCPServers))
	for name, serverCfg := range cfg.MCPServers {
		enabled := serverCfg.Enabled == nil || *serverCfg.Enabled
		status := "ready"
		health := "已配置，等待连接状态。"
		risk := "medium"
		if !enabled {
			status = "disabled"
			health = "已禁用，不会连接。"
			risk = "low"
		}
		runtimeStatus, ok := statusByName[name]
		if ok && runtimeStatus.Connected {
			status = "ready"
			health = "已连接。"
			risk = "low"
		} else if ok && runtimeStatus.LastError != "" {
			status = "attention"
			health = runtimeStatus.LastError
		}
		items = append(items, webExtensionItem{
			ID:            "mcp:" + name,
			Type:          "mcp",
			Name:          name,
			Source:        mcpSourceLabel(serverCfg.Command, serverCfg.URL),
			Status:        status,
			Enabled:       enabled,
			Risk:          risk,
			Health:        health,
			Details:       "MCP server 只展示安全摘要；环境变量和 header 只显示名称。",
			EnvVars:       sortedMapKeys(serverCfg.Env),
			ToolCount:     runtimeStatus.ToolCount,
			ResourceCount: runtimeStatus.ResourceCount,
			PromptCount:   runtimeStatus.PromptCount,
			Actions:       []string{"dry-run", "toggle", "remove"},
		})
	}
	return items
}

func (s *webServer) mcpExtensionDryRun(name, id string) webExtensionDryRunResponse {
	checks := []webExtensionDryRunCheck{}
	cfg := s.effectiveConfig()
	if cfg == nil {
		return dryRunResponse(id, checks, "app", "failed", "应用配置不可用。")
	}
	serverCfg, ok := cfg.MCPServers[name]
	if !ok {
		return dryRunResponse(id, checks, "config", "failed", "MCP server 未配置。")
	}
	if serverCfg.Enabled != nil && !*serverCfg.Enabled {
		checks = append(checks, webExtensionDryRunCheck{Name: "enabled", Status: "warning", Message: "当前已禁用。"})
	} else {
		checks = append(checks, webExtensionDryRunCheck{Name: "enabled", Status: "passed", Message: "当前允许启用。"})
	}
	if strings.TrimSpace(serverCfg.Command) == "" && strings.TrimSpace(serverCfg.URL) == "" {
		checks = append(checks, webExtensionDryRunCheck{Name: "entry", Status: "failed", Message: "缺少 command 或 url。"})
	} else {
		checks = append(checks, webExtensionDryRunCheck{Name: "entry", Status: "passed", Message: mcpSourceLabel(serverCfg.Command, serverCfg.URL)})
	}
	for _, key := range sortedMapKeys(serverCfg.Env) {
		status := "passed"
		message := "已配置。"
		if strings.TrimSpace(serverCfg.Env[key]) == "" {
			status = "warning"
			message = "已声明但值为空。"
		}
		checks = append(checks, webExtensionDryRunCheck{Name: "env:" + key, Status: status, Message: message})
	}
	return finalizeDryRun(id, checks)
}

func (s *webServer) skillExtensionItems() []webExtensionItem {
	if s == nil || s.app == nil || s.app.SkillManager == nil {
		return []webExtensionItem{}
	}
	summary := skillSummaryForCommands(s.app.SkillManager)
	items := make([]webExtensionItem, 0, len(summary.Skills))
	for _, skill := range summary.Skills {
		risk := "low"
		if skill.Scope == "project" {
			risk = "medium"
		}
		items = append(items, webExtensionItem{
			ID:      "skill:" + skill.Name,
			Type:    "skill",
			Name:    skill.Name,
			Source:  safeBasePath(skill.Path),
			Status:  "ready",
			Enabled: true,
			Risk:    risk,
			Health:  "已加载。",
			Details: firstNonEmpty(skill.Description, skill.WhenToUse),
			Actions: []string{"inspect"},
		})
	}
	return items
}

func (s *webServer) skillExtensionDryRun(name, id string) webExtensionDryRunResponse {
	if s == nil || s.app == nil || s.app.SkillManager == nil {
		return dryRunResponse(id, nil, "skills", "failed", "Skill manager 不可用。")
	}
	for _, skill := range skillSummaryForCommands(s.app.SkillManager).Skills {
		if skill.Name != name {
			continue
		}
		checks := []webExtensionDryRunCheck{{Name: "loaded", Status: "passed", Message: "已加载。"}}
		if skill.Path != "" {
			checks = append(checks, fileExistsCheck("path", skill.Path))
		}
		return finalizeDryRun(id, checks)
	}
	return dryRunResponse(id, nil, "skill", "failed", "未找到已加载 Skill。")
}

func (s *webServer) pluginExtensionItems() []webExtensionItem {
	cfg := s.effectiveConfig()
	if cfg == nil {
		return []webExtensionItem{}
	}
	loaded := map[string]struct{}{}
	if s != nil && s.app != nil && s.app.PluginRegistry != nil {
		for _, name := range s.app.PluginRegistry.List() {
			loaded[name] = struct{}{}
		}
	}
	items := make([]webExtensionItem, 0, len(cfg.PluginLoad))
	for _, pluginPath := range cfg.PluginLoad {
		name := safeBasePath(pluginPath)
		status := "attention"
		health := "已配置但未确认加载成功。"
		if runtime.GOOS == "windows" {
			health = "当前 Windows 环境不支持 Go native plugin。"
		}
		if _, ok := loaded[name]; ok {
			status = "ready"
			health = "已加载。"
		}
		items = append(items, webExtensionItem{
			ID:      "plugin:" + name,
			Type:    "plugin",
			Name:    name,
			Source:  safeBasePath(pluginPath),
			Status:  status,
			Enabled: true,
			Risk:    "high",
			Health:  health,
			Details: "Go native plugin 可执行本地代码，只建议加载可信本地文件。",
			Actions: []string{"inspect"},
		})
	}
	return items
}

func (s *webServer) pluginExtensionDryRun(name, id string) webExtensionDryRunResponse {
	cfg := s.effectiveConfig()
	if cfg == nil {
		return dryRunResponse(id, nil, "plugins", "failed", "应用配置不可用。")
	}
	for _, pluginPath := range cfg.PluginLoad {
		if safeBasePath(pluginPath) != name {
			continue
		}
		checks := []webExtensionDryRunCheck{{Name: "platform", Status: "passed", Message: runtime.GOOS}}
		if runtime.GOOS == "windows" {
			checks[0] = webExtensionDryRunCheck{Name: "platform", Status: "failed", Message: "Windows 不支持 Go native plugin。"}
		}
		workingDir, _ := s.configuredWorkingDir()
		checks = append(checks, fileExistsCheck("file", resolveConfiguredPath(workingDir, pluginPath)))
		return finalizeDryRun(id, checks)
	}
	return dryRunResponse(id, nil, "plugin", "failed", "Plugin 未配置。")
}

func (s *webServer) commandExtensionItems() []webExtensionItem {
	if s == nil || s.app == nil || s.app.CommandRegistry == nil {
		return []webExtensionItem{}
	}
	defs := s.app.CommandRegistry.List()
	items := make([]webExtensionItem, 0, len(defs))
	for _, def := range defs {
		items = append(items, webExtensionItem{
			ID:      "command:" + def.Name,
			Type:    "command",
			Name:    "/" + def.Name,
			Source:  string(def.Category),
			Status:  "ready",
			Enabled: true,
			Risk:    commandRisk(def),
			Health:  "可用。",
			Details: firstNonEmpty(def.Description, def.WhenToUse),
			Actions: []string{"inspect"},
		})
	}
	return items
}

func (s *webServer) commandExtensionDryRun(name, id string) webExtensionDryRunResponse {
	if s == nil || s.app == nil || s.app.CommandRegistry == nil {
		return dryRunResponse(id, nil, "commands", "failed", "Command registry 不可用。")
	}
	name = strings.TrimPrefix(name, "/")
	if _, ok := s.app.CommandRegistry.Get(name); !ok {
		return dryRunResponse(id, nil, "command", "failed", "命令未注册。")
	}
	return dryRunResponse(id, nil, "registered", "passed", "命令已注册。")
}

func mcpSourceLabel(command, url string) string {
	if strings.TrimSpace(url) != "" {
		return "http"
	}
	command = strings.TrimSpace(command)
	if command == "" {
		return "stdio"
	}
	return filepath.Base(strings.Fields(command)[0])
}

func sortedMapKeys(values map[string]string) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		if strings.TrimSpace(key) != "" {
			keys = append(keys, key)
		}
	}
	sort.Strings(keys)
	return keys
}

func dryRunResponse(id string, checks []webExtensionDryRunCheck, name, status, message string) webExtensionDryRunResponse {
	checks = append(checks, webExtensionDryRunCheck{Name: name, Status: status, Message: message})
	return finalizeDryRun(id, checks)
}

func finalizeDryRun(id string, checks []webExtensionDryRunCheck) webExtensionDryRunResponse {
	status := "passed"
	for _, check := range checks {
		if check.Status == "failed" {
			status = "failed"
			break
		}
		if check.Status == "warning" && status == "passed" {
			status = "warning"
		}
	}
	return webExtensionDryRunResponse{OK: status != "failed", ID: id, Status: status, Checks: checks}
}

func fileExistsCheck(name, path string) webExtensionDryRunCheck {
	if strings.TrimSpace(path) == "" {
		return webExtensionDryRunCheck{Name: name, Status: "warning", Message: "路径为空。"}
	}
	if _, err := os.Stat(path); err != nil {
		return webExtensionDryRunCheck{Name: name, Status: "failed", Message: "本地文件不存在。"}
	}
	return webExtensionDryRunCheck{Name: name, Status: "passed", Message: safeBasePath(path)}
}

func resolveConfiguredPath(root, value string) string {
	value = strings.TrimSpace(value)
	if value == "" || filepath.IsAbs(value) || root == "" {
		return value
	}
	return filepath.Join(root, value)
}

func safeBasePath(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return ""
	}
	return filepath.Base(value)
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

func commandRisk(def commands.CommandDef) string {
	if def.Type == commands.LocalCommand {
		return "medium"
	}
	return "low"
}
