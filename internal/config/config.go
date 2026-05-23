package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"

	"github.com/BurntSushi/toml"
	"github.com/alaric-ai/alaric/internal/models"
	"github.com/alaric-ai/alaric/internal/provider"
	"github.com/alaric-ai/alaric/internal/types"
)

// ============================================================================
// 配置系统 — 环境变量自动发现 Provider
// 参考: OpenCode config/config.go setProviderDefaults()
// ============================================================================

// Config 应用配置
type Config struct {
	WorkingDir          string           `json:"working_dir"`
	DataDir             string           `json:"data_dir"`
	Debug               bool             `json:"debug"`
	AutoCompact         bool             `json:"auto_compact"`
	MaxTurns            int              `json:"max_turns"`
	MaxToolCallsPerTurn int              `json:"max_tool_calls_per_turn"`
	Compaction          CompactionConfig `json:"compaction"`

	// Provider 配置
	DefaultModel    types.ModelID                                   `json:"default_model"`
	DefaultProvider types.ModelProvider                             `json:"default_provider"`
	Providers       map[types.ModelProvider]provider.ProviderConfig `json:"providers"`

	// 多 Provider（从配置文件加载的全部）
	AllProviders []ProviderEntry `json:"all_providers"`

	// Hooks（从项目 .alaric.toml 加载）
	Hooks        []HookConfig       `json:"hooks,omitempty"`
	HookProfiles []string           `json:"hook_profiles,omitempty"`
	HookIncludes []string           `json:"hook_includes,omitempty"`
	HookDisabled []HookDisabledRule `json:"hook_disabled,omitempty"`

	// Skills（从项目 .alaric.toml 加载）
	SkillRoots []string `json:"skill_roots,omitempty"`

	// MCP servers（从项目 .alaric.toml 加载）
	MCPServers map[string]MCPServerConfig `json:"mcp_servers,omitempty"`

	// LSP servers（从项目 .alaric.toml 加载）
	LSPServers map[string]LSPServerConfig `json:"lsp_servers,omitempty"`

	// 权限模式
	PermissionMode types.PermissionMode `json:"permission_mode"`

	// GitHub webhook secret (optional, enables signature verification)
	GitHubWebhookSecret string `json:"github_webhook_secret,omitempty"`

	// Plugin 插件（从项目 .alaric.toml 加载）
	PluginLoad []string `json:"plugin_load,omitempty"`

	// 模型路由
	ModelRouting ModelRouting `json:"model_routing,omitempty"`
	ModelEffort  ModelEffort  `json:"model_effort,omitempty"`
	Vision       VisionConfig `json:"vision,omitempty"`

	// 沙箱
	SandboxEnabled bool `json:"sandbox_enabled"`
}

// ModelRouting 模型路由配置：按任务类型分派不同模型
type ModelRouting struct {
	Enabled  bool          `json:"enabled" toml:"enabled"`
	Planner  types.ModelID `json:"planner" toml:"planner"`   // 决策/规划用强模型
	Executor types.ModelID `json:"executor" toml:"executor"` // 执行/编辑用便宜模型
	Fallback types.ModelID `json:"fallback" toml:"fallback"` // 限速/失败回退
}

type ModelEffort struct {
	Default string `json:"default" toml:"default"`
	Review  string `json:"review" toml:"review"`
	Edit    string `json:"edit" toml:"edit"`
	Summary string `json:"summary" toml:"summary"`
}

type VisionConfig struct {
	Enabled       bool                `json:"enabled" toml:"enabled"`
	Provider      types.ModelProvider `json:"provider" toml:"provider"`
	Model         types.ModelID       `json:"model" toml:"model"`
	APIKey        string              `json:"-" toml:"api_key"`
	BaseURL       string              `json:"base_url" toml:"base_url"`
	Detail        string              `json:"detail" toml:"detail"`
	MaxImageBytes int                 `json:"max_image_bytes" toml:"max_image_bytes"`
}

// CompactionConfig 上下文压缩配置
type CompactionConfig struct {
	RetainUserMessages int `json:"retain_user_messages"`  // 保留最近 N 条用户消息（默认 10）
	MaxSummaryChars    int `json:"max_summary_chars"`     // 压缩摘要最大字符数（默认 6000）
	ToolOutputMaxChars int `json:"tool_output_max_chars"` // 单条工具输出最大保留字符（默认 500）

	// 5-Layer Context Shaping（参考 Claude Code）
	BudgetReduction BudgetReductionConfig `json:"budget_reduction"` // Layer 1
	Snip            SnipConfig            `json:"snip"`             // Layer 2
	Microcompact    MicrocompactConfig    `json:"microcompact"`     // Layer 3
	ContextCollapse ContextCollapseConfig `json:"context_collapse"` // Layer 4
}

type BudgetReductionConfig struct {
	Enabled            bool `json:"enabled"`               // 默认 true
	MaxUserMsgChars    int  `json:"max_user_msg_chars"`    // 用户消息最大字符（默认 4000）
	MaxAssistantChars  int  `json:"max_assistant_chars"`   // 助手消息最大字符（默认 8000）
	MaxToolResultChars int  `json:"max_tool_result_chars"` // 工具结果最大字符（默认 2000）
}

type SnipConfig struct {
	Enabled      bool `json:"enabled"`        // 默认 true
	MaxMessages  int  `json:"max_messages"`   // 最多保留消息数（默认 200）
	MinKeepTurns int  `json:"min_keep_turns"` // 最少保留轮次（默认 5）
}

type MicrocompactConfig struct {
	Enabled             bool `json:"enabled"`               // 默认 true
	MaxConsecutiveTools int  `json:"max_consecutive_tools"` // 连续工具调用合并阈值（默认 5）
	IntervalTurns       int  `json:"interval_turns"`        // 每 N 轮触发一次（默认 10）
}

type ContextCollapseConfig struct {
	Enabled    bool  `json:"enabled"`     // 默认 true
	MaxTokens  int64 `json:"max_tokens"`  // 超过此 token 数触发折叠（默认 80000）
	CollapseTo int64 `json:"collapse_to"` // 折叠后目标 token 数（默认 40000）
}

// DefaultCompactionConfig 返回默认压缩配置
func DefaultCompactionConfig() CompactionConfig {
	return CompactionConfig{
		RetainUserMessages: 10,
		MaxSummaryChars:    6000,
		ToolOutputMaxChars: 500,
		BudgetReduction: BudgetReductionConfig{
			Enabled:            true,
			MaxUserMsgChars:    4000,
			MaxAssistantChars:  8000,
			MaxToolResultChars: 2000,
		},
		Snip: SnipConfig{
			Enabled:      true,
			MaxMessages:  200,
			MinKeepTurns: 5,
		},
		Microcompact: MicrocompactConfig{
			Enabled:             true,
			MaxConsecutiveTools: 5,
			IntervalTurns:       10,
		},
		ContextCollapse: ContextCollapseConfig{
			Enabled:    true,
			MaxTokens:  80000,
			CollapseTo: 40000,
		},
	}
}

func DefaultVisionConfig() VisionConfig {
	return VisionConfig{
		Enabled:       false,
		Provider:      types.ProviderOpenAI,
		Model:         types.ModelID("gpt-4o-mini"),
		Detail:        "auto",
		MaxImageBytes: 4 * 1024 * 1024,
	}
}

// ProviderEntry 配置文件中的 Provider 条目
type ProviderEntry struct {
	Name          types.ModelProvider `json:"name"`
	APIKey        string              `json:"-"`
	BaseURL       string              `json:"base_url"`
	Model         types.ModelID       `json:"model"`
	ContextWindow int64               `json:"context_window,omitempty"`
}

// HookConfig 是 .alaric.toml 中的 Hook 配置条目。
type HookConfig struct {
	ID             string            `json:"id,omitempty" toml:"id"`
	Name           string            `json:"name,omitempty" toml:"name"`
	EventName      string            `json:"event_name" toml:"event_name"`
	Command        string            `json:"command" toml:"command"`
	Matcher        string            `json:"matcher,omitempty" toml:"matcher"`
	Timeout        string            `json:"timeout,omitempty" toml:"timeout"`
	TimeoutMS      int64             `json:"timeout_ms,omitempty" toml:"timeout_ms"`
	TimeoutSeconds float64           `json:"timeout_seconds,omitempty" toml:"timeout_seconds"`
	Env            map[string]string `json:"env,omitempty" toml:"env"`
	SourcePath     string            `json:"source_path,omitempty" toml:"source_path"`
	Profile        string            `json:"profile,omitempty" toml:"profile"`
	Profiles       []string          `json:"profiles,omitempty" toml:"profiles"`
	Disabled       bool              `json:"disabled,omitempty" toml:"disabled"`
	Enabled        *bool             `json:"enabled,omitempty" toml:"enabled"`
}

// HookSettingsConfig 是 .alaric.toml 中的 Hook 加载控制配置。
type HookSettingsConfig struct {
	Profiles []string `json:"profiles,omitempty" toml:"profiles"`
	Include  []string `json:"include,omitempty" toml:"include"`
	Includes []string `json:"includes,omitempty" toml:"includes"`
}

// HookDisabledRule 是 .alaric.toml 中的 Hook 禁用规则。
type HookDisabledRule struct {
	ID         string   `json:"id,omitempty" toml:"id"`
	Name       string   `json:"name,omitempty" toml:"name"`
	EventName  string   `json:"event_name,omitempty" toml:"event_name"`
	Profile    string   `json:"profile,omitempty" toml:"profile"`
	Profiles   []string `json:"profiles,omitempty" toml:"profiles"`
	SourcePath string   `json:"source_path,omitempty" toml:"source_path"`
	Command    string   `json:"command,omitempty" toml:"command"`
}

// SkillsConfig 是 .alaric.toml 中的 Skills 配置。
type SkillsConfig struct {
	Roots []string `json:"roots,omitempty" toml:"roots"`
}

// MCPServerConfig 是 .alaric.toml 中的 MCP server 配置。
type MCPServerConfig struct {
	Command string            `json:"command" toml:"command"`
	Args    []string          `json:"args,omitempty" toml:"args"`
	Env     map[string]string `json:"env,omitempty" toml:"env"`
	Enabled *bool             `json:"enabled,omitempty" toml:"enabled"`
}

// LSPConfig 是 .alaric.toml 中的 LSP 配置。
type LSPConfig struct {
	Servers map[string]LSPServerConfig `json:"servers,omitempty" toml:"servers"`
}

// LSPServerConfig 是 .alaric.toml 中的 LSP server 配置。
type LSPServerConfig struct {
	Command      string   `json:"command,omitempty" toml:"command"`
	Args         []string `json:"args,omitempty" toml:"args"`
	LanguageID   string   `json:"language_id,omitempty" toml:"language_id"`
	Extensions   []string `json:"extensions,omitempty" toml:"extensions"`
	FilePatterns []string `json:"file_patterns,omitempty" toml:"file_patterns"`
	Enabled      *bool    `json:"enabled,omitempty" toml:"enabled"`
}

// ProjectConfig 是项目 .alaric.toml 的非 Provider 配置集合。
type ProjectConfig struct {
	MaxTurns            int
	MaxToolCallsPerTurn int
	PermissionMode      types.PermissionMode
	WebhookSecret       string // GitHub webhook HMAC secret
	SandboxEnabled      *bool
	Hooks               []HookConfig
	HookSettings        HookSettingsConfig
	HookDisabled        []HookDisabledRule
	SkillRoots          []string
	MCPServers          map[string]MCPServerConfig
	LSPServers          map[string]LSPServerConfig
	PluginLoad          []string
	ModelRouting        ModelRouting
	ModelEffort         ModelEffort
	Vision              VisionConfig
}

// Default 返回默认配置
func Default() *Config {
	return &Config{
		AutoCompact:         true,
		MaxTurns:            50,
		MaxToolCallsPerTurn: 8,
		Compaction:          DefaultCompactionConfig(),
		PermissionMode:      types.ModeDefault,
		SandboxEnabled:      true,
		Vision:              DefaultVisionConfig(),
		Providers:           make(map[types.ModelProvider]provider.ProviderConfig),
		MCPServers:          make(map[string]MCPServerConfig),
		LSPServers:          make(map[string]LSPServerConfig),
	}
}

// ============================================================================
// AutoDetect — 自动检测可用的 Provider
// ============================================================================

// AutoDetectResult 自动检测结果
type AutoDetectResult struct {
	Provider            types.ModelProvider `json:"provider"`
	Model               types.ModelID       `json:"model"`
	APIKey              string              `json:"-"`
	BaseURL             string              `json:"base_url"`
	MaxTurns            int                 `json:"-"`
	MaxToolCallsPerTurn int                 `json:"-"`
}

// AutoDetect 自动检测可用的 Provider
// 按优先级依次检查: 1) 配置文件 .alaric.toml  2) 环境变量
func AutoDetect() ([]ProviderEntry, *AutoDetectResult, error) {
	// 1. 尝试读取配置文件
	if entries, defaultProv, maxTurns, maxToolCalls := detectFromConfigFile(); len(entries) > 0 {
		// 找到默认 provider
		for _, e := range entries {
			if string(e.Name) == defaultProv {
				return entries, &AutoDetectResult{
					Provider:            e.Name,
					Model:               e.Model,
					APIKey:              e.APIKey,
					BaseURL:             e.BaseURL,
					MaxTurns:            maxTurns,
					MaxToolCallsPerTurn: maxToolCalls,
				}, nil
			}
		}
		// 没有匹配的默认，用第一个
		first := entries[0]
		return entries, &AutoDetectResult{
			Provider:            first.Name,
			Model:               first.Model,
			APIKey:              first.APIKey,
			BaseURL:             first.BaseURL,
			MaxTurns:            maxTurns,
			MaxToolCallsPerTurn: maxToolCalls,
		}, nil
	}

	// 2. 回退到环境变量
	result, err := detectFromEnv()
	if err != nil {
		return nil, nil, err
	}
	return nil, result, nil
}

func detectFromEnv() (*AutoDetectResult, error) {
	for _, d := range provider.DetectableProviders {
		apiKey := os.Getenv(d.EnvAPIKey)
		if apiKey == "" && d.EnvAPIKey == "" {
			apiKey = "auto"
		}
		if apiKey == "" {
			continue
		}

		model, ok := models.DefaultModel(d.Provider)
		if !ok {
			continue
		}

		return &AutoDetectResult{
			Provider: d.Provider,
			Model:    model.ID,
			APIKey:   apiKey,
			BaseURL:  d.BaseURL,
		}, nil
	}

	return nil, fmt.Errorf("未检测到任何可用的 AI Provider。请设置 API Key 环境变量或创建 .alaric.toml 配置文件")
}

// detectFromConfigFile 从 .alaric.toml 读取多 Provider 配置
func detectFromConfigFile() ([]ProviderEntry, string, int, int) {
	dirs := []string{"."}
	homeDir, err := os.UserHomeDir()
	if err == nil {
		dirs = append(dirs, homeDir)
	}

	for _, dir := range dirs {
		path := dir + "/.alaric.toml"
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}

		entries, defaultProv, maxTurns, maxToolCalls := parseTOMLConfig(string(data))
		if len(entries) > 0 {
			return entries, defaultProv, maxTurns, maxToolCalls
		}
	}

	return nil, "", 0, 0
}

// z9TOMLConfig 对应 .alaric.toml 文件结构
type z9TOMLConfig struct {
	DefaultProvider string                     `toml:"default_provider"`
	Provider        map[string]z9TOMLProvider  `toml:"provider"`
	MaxTurns        int                        `toml:"max_turns"`
	MaxToolCalls    int                        `toml:"max_tool_calls_per_turn"`
	PermissionMode  string                     `toml:"permission_mode"`
	Hooks           []HookConfig               `toml:"hooks"`
	HookSettings    HookSettingsConfig         `toml:"hook_settings"`
	HookDisabled    []HookDisabledRule         `toml:"hook_disabled"`
	Skills          SkillsConfig               `toml:"skills"`
	Sandbox         SandboxConfig              `toml:"sandbox"`
	MCPServers      map[string]MCPServerConfig `toml:"mcp_servers"`
	LSP             LSPConfig                  `toml:"lsp"`
	Plugins         []string                   `toml:"plugins"`
	ModelRouting    ModelRouting               `toml:"model_routing"`
	ModelEffort     ModelEffort                `toml:"model_effort"`
	Vision          VisionConfig               `toml:"vision"`
	WebhookSecret   string                     `toml:"webhook_secret"` // GitHub webhook secret
}

type z9TOMLProvider struct {
	APIKey        string `toml:"api_key"`
	BaseURL       string `toml:"base_url"`
	Model         string `toml:"model"`
	ContextWindow string `toml:"context_window"` // "1M", "200K", "1048576"
}

type SandboxConfig struct {
	Enabled *bool `toml:"enabled"`
}

// parseTOMLConfig 使用 BurntSushi/toml 解析 .alaric.toml 配置
func parseTOMLConfig(content string) ([]ProviderEntry, string, int, int) {
	var cfg z9TOMLConfig
	if _, err := toml.Decode(content, &cfg); err != nil {
		return nil, "", 0, 0
	}

	var entries []ProviderEntry
	for name, p := range cfg.Provider {
		if p.APIKey == "" && p.BaseURL == "" {
			continue
		}
		entries = append(entries, makeEntry(name, p.APIKey, p.BaseURL, p.Model, p.ContextWindow))
	}

	return entries, cfg.DefaultProvider, cfg.MaxTurns, cfg.MaxToolCalls
}

// LoadProjectConfig 从项目 .alaric.toml 读取非 Provider 配置。
func LoadProjectConfig(workingDir string) (*ProjectConfig, error) {
	path := filepath.Join(workingDir, ".alaric.toml")
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var cfg z9TOMLConfig
	if _, err := toml.Decode(string(data), &cfg); err != nil {
		return nil, err
	}
	mode := types.PermissionMode(strings.TrimSpace(cfg.PermissionMode))
	out := &ProjectConfig{
		MaxTurns:            cfg.MaxTurns,
		MaxToolCallsPerTurn: cfg.MaxToolCalls,
		PermissionMode:      mode,
		SandboxEnabled:      cfg.Sandbox.Enabled,
		Hooks:               cfg.Hooks,
		HookSettings:        normalizeHookSettings(workingDir, cfg.HookSettings),
		HookDisabled:        normalizeHookDisabledRules(workingDir, cfg.HookDisabled),
		SkillRoots:          normalizeSkillRoots(workingDir, cfg.Skills.Roots),
		MCPServers:          normalizeMCPServers(cfg.MCPServers),
		LSPServers:          normalizeLSPServers(cfg.LSP.Servers),
		PluginLoad:          cfg.Plugins,
		ModelRouting:        cfg.ModelRouting,
		ModelEffort:         normalizeModelEffort(cfg.ModelEffort),
		Vision:              normalizeVisionConfig(cfg.Vision),
		WebhookSecret:       cfg.WebhookSecret,
	}
	for i := range out.Hooks {
		if out.Hooks[i].SourcePath == "" {
			out.Hooks[i].SourcePath = path
		}
	}
	return out, nil
}

func normalizeModelEffort(in ModelEffort) ModelEffort {
	return ModelEffort{
		Default: normalizeEffortValue(in.Default),
		Review:  normalizeEffortValue(in.Review),
		Edit:    normalizeEffortValue(in.Edit),
		Summary: normalizeEffortValue(in.Summary),
	}
}

func normalizeVisionConfig(in VisionConfig) VisionConfig {
	defaults := DefaultVisionConfig()
	if in.Provider == "" {
		in.Provider = defaults.Provider
	}
	if in.Model == "" {
		in.Model = defaults.Model
	}
	if strings.TrimSpace(in.Detail) == "" {
		in.Detail = defaults.Detail
	}
	if in.MaxImageBytes <= 0 {
		in.MaxImageBytes = defaults.MaxImageBytes
	}
	if strings.TrimSpace(in.APIKey) == "" {
		switch in.Provider {
		case types.ProviderAnthropic:
			in.APIKey = os.Getenv("ANTHROPIC_API_KEY")
		case types.ProviderOpenAI:
			in.APIKey = os.Getenv("OPENAI_API_KEY")
		case types.ProviderGemini:
			in.APIKey = os.Getenv("GEMINI_API_KEY")
		case types.ProviderOpenRouter:
			in.APIKey = os.Getenv("OPENROUTER_API_KEY")
		case types.ProviderXAI:
			in.APIKey = os.Getenv("XAI_API_KEY")
		case types.ProviderMiniMax:
			in.APIKey = os.Getenv("MINIMAX_API_KEY")
		case types.ProviderDeepSeek:
			in.APIKey = os.Getenv("DEEPSEEK_API_KEY")
		}
	}
	if strings.TrimSpace(in.BaseURL) == "" {
		for _, d := range provider.DetectableProviders {
			if d.Provider == in.Provider && strings.TrimSpace(d.BaseURL) != "" {
				in.BaseURL = d.BaseURL
				break
			}
		}
		if in.BaseURL == "" && in.Provider == types.ProviderOpenAI {
			in.BaseURL = "https://api.openai.com/v1"
		}
	}
	return in
}

func normalizeEffortValue(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case string(provider.ReasoningEffortLow):
		return string(provider.ReasoningEffortLow)
	case string(provider.ReasoningEffortMedium):
		return string(provider.ReasoningEffortMedium)
	case string(provider.ReasoningEffortHigh):
		return string(provider.ReasoningEffortHigh)
	default:
		return ""
	}
}

func applyModelEffortToProviders(providers map[types.ModelProvider]provider.ProviderConfig, effort ModelEffort) {
	defaultEffort := provider.ReasoningEffort(effort.Default)
	for name, cfg := range providers {
		cfg.ReasoningEffort = defaultEffort
		providers[name] = cfg
	}
}

// LoadProjectHooks 从项目 .alaric.toml 读取 Hook 配置。
func LoadProjectHooks(workingDir string) ([]HookConfig, error) {
	cfg, err := LoadProjectConfig(workingDir)
	if err != nil {
		return nil, err
	}
	return cfg.Hooks, nil
}

// LoadProjectHookConfig 从项目 .alaric.toml 读取 Hook 配置和加载规则。
func LoadProjectHookConfig(workingDir string) ([]HookConfig, HookSettingsConfig, []HookDisabledRule, error) {
	cfg, err := LoadProjectConfig(workingDir)
	if err != nil {
		return nil, HookSettingsConfig{}, nil, err
	}
	return cfg.Hooks, cfg.HookSettings, cfg.HookDisabled, nil
}

func normalizeHookSettings(workingDir string, settings HookSettingsConfig) HookSettingsConfig {
	settings.Profiles = normalizeStringList(settings.Profiles)
	settings.Include = normalizeHookIncludes(workingDir, settings.Include)
	settings.Includes = normalizeHookIncludes(workingDir, settings.Includes)
	return settings
}

func normalizeHookDisabledRules(workingDir string, rules []HookDisabledRule) []HookDisabledRule {
	out := make([]HookDisabledRule, 0, len(rules))
	for _, rule := range rules {
		rule.ID = strings.TrimSpace(rule.ID)
		rule.Name = strings.TrimSpace(rule.Name)
		rule.EventName = strings.TrimSpace(rule.EventName)
		rule.Profile = strings.TrimSpace(rule.Profile)
		rule.Profiles = normalizeStringList(rule.Profiles)
		rule.Command = strings.TrimSpace(rule.Command)
		rule.SourcePath = strings.TrimSpace(rule.SourcePath)
		if rule.SourcePath != "" && !filepath.IsAbs(rule.SourcePath) {
			rule.SourcePath = filepath.Join(workingDir, rule.SourcePath)
		}
		if rule.SourcePath != "" {
			rule.SourcePath = filepath.Clean(rule.SourcePath)
		}
		out = append(out, rule)
	}
	return out
}

func normalizeHookIncludes(workingDir string, includes []string) []string {
	includes = normalizeStringList(includes)
	out := make([]string, 0, len(includes))
	for _, include := range includes {
		if !filepath.IsAbs(include) {
			include = filepath.Join(workingDir, include)
		}
		out = append(out, filepath.Clean(include))
	}
	return out
}

func normalizeStringList(values []string) []string {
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

func normalizeMCPServers(servers map[string]MCPServerConfig) map[string]MCPServerConfig {
	if len(servers) == 0 {
		return nil
	}
	out := make(map[string]MCPServerConfig, len(servers))
	seen := make(map[string]struct{}, len(servers))
	for name, server := range servers {
		name = strings.TrimSpace(name)
		if name == "" {
			continue
		}
		key := strings.ToLower(name)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}

		server.Command = strings.TrimSpace(server.Command)
		if server.Command == "" {
			continue
		}
		server.Args = normalizeStringList(server.Args)
		if len(server.Env) > 0 {
			env := make(map[string]string, len(server.Env))
			for envKey, envValue := range server.Env {
				envKey = strings.TrimSpace(envKey)
				if envKey == "" {
					continue
				}
				env[envKey] = envValue
			}
			if len(env) > 0 {
				server.Env = env
			} else {
				server.Env = nil
			}
		}
		out[name] = server
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// LoadProjectSkillRoots 从项目 .alaric.toml 读取额外 Skills roots。
func LoadProjectSkillRoots(workingDir string) ([]string, error) {
	cfg, err := LoadProjectConfig(workingDir)
	if err != nil {
		return nil, err
	}
	return cfg.SkillRoots, nil
}

func normalizeLSPServers(servers map[string]LSPServerConfig) map[string]LSPServerConfig {
	if len(servers) == 0 {
		return nil
	}
	names := make([]string, 0, len(servers))
	for name := range servers {
		names = append(names, name)
	}
	sort.Strings(names)

	out := make(map[string]LSPServerConfig, len(servers))
	seen := make(map[string]struct{}, len(servers))
	for _, rawName := range names {
		name := strings.TrimSpace(rawName)
		if name == "" {
			continue
		}
		key := strings.ToLower(name)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}

		server := servers[rawName]
		server.Command = strings.TrimSpace(server.Command)
		server.LanguageID = strings.TrimSpace(server.LanguageID)
		if server.LanguageID == "" {
			server.LanguageID = name
		}
		server.Args = normalizeStringList(server.Args)
		server.Extensions = normalizeStringList(server.Extensions)
		server.FilePatterns = normalizeStringList(server.FilePatterns)
		if server.Enabled != nil && !*server.Enabled {
			out[name] = server
			continue
		}
		if server.Command == "" {
			continue
		}
		out[name] = server
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func normalizeSkillRoots(workingDir string, roots []string) []string {
	seen := make(map[string]struct{}, len(roots))
	out := make([]string, 0, len(roots))
	for _, root := range roots {
		root = strings.TrimSpace(root)
		root = filepath.Clean(root)
		if root == "." || root == "" {
			continue
		}
		if !filepath.IsAbs(root) {
			root = filepath.Join(workingDir, root)
		}
		root = filepath.Clean(root)
		key := root
		if vol := filepath.VolumeName(key); vol != "" {
			key = strings.ToLower(vol) + key[len(vol):]
		}
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, root)
	}
	return out
}

// parseContextWindow converts "1M"->1048576, "200K"->204800, "1048576"->1048576
func parseContextWindow(s string) int64 {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0
	}
	multiplier := int64(1)
	if strings.HasSuffix(s, "M") || strings.HasSuffix(s, "m") {
		multiplier = 1048576
		s = strings.TrimSuffix(strings.TrimSuffix(s, "M"), "m")
	} else if strings.HasSuffix(s, "K") || strings.HasSuffix(s, "k") {
		multiplier = 1024
		s = strings.TrimSuffix(strings.TrimSuffix(s, "K"), "k")
	}
	v, err := strconv.ParseInt(strings.TrimSpace(s), 10, 64)
	if err != nil {
		return 0
	}
	return v * multiplier
}

func makeEntry(provName, apiKey, baseURL, modelID, contextWindow string) ProviderEntry {
	p := types.ModelProvider(provName)
	m, _ := models.DefaultModel(p)
	if modelID != "" {
		if mm, ok := models.GetModel(types.ModelID(modelID)); ok {
			m = mm
		}
	}
	if baseURL == "" {
		for _, d := range provider.DetectableProviders {
			if d.Provider == p {
				baseURL = d.BaseURL
				break
			}
		}
	}
	if apiKey == "" {
		for _, d := range provider.DetectableProviders {
			if d.Provider == p && d.EnvAPIKey != "" {
				apiKey = os.Getenv(d.EnvAPIKey)
				break
			}
		}
	}
	cw := parseContextWindow(contextWindow)
	return ProviderEntry{Name: p, APIKey: apiKey, BaseURL: baseURL, Model: m.ID, ContextWindow: cw}
}

// ============================================================================
// Load — 加载并初始化配置
// ============================================================================

// Load 加载配置
func Load(workingDir string, debug bool) (*Config, error) {
	cfg := Default()
	cfg.WorkingDir = workingDir
	cfg.Debug = debug

	homeDir, err := os.UserHomeDir()
	if err == nil {
		cfg.DataDir = homeDir + "/.alaric"
	} else {
		cfg.DataDir = workingDir + "/.alaric"
	}

	allEntries, result, err := AutoDetect()
	if err != nil {
		return nil, fmt.Errorf("Provider 自动检测失败: %w\n\n请设置以下任一环境变量:\n  export OPENAI_API_KEY=sk-...\n  export ANTHROPIC_API_KEY=sk-ant-...\n  export GEMINI_API_KEY=...\n  export GROQ_API_KEY=gsk_...", err)
	}

	cfg.DefaultProvider = result.Provider
	cfg.DefaultModel = result.Model
	if result.MaxTurns > 0 {
		cfg.MaxTurns = result.MaxTurns
	}
	if result.MaxToolCallsPerTurn > 0 {
		cfg.MaxToolCallsPerTurn = result.MaxToolCallsPerTurn
	}
	defaultModel, _ := models.GetModel(result.Model)
	cfg.Providers[result.Provider] = provider.ProviderConfig{
		APIKey:          result.APIKey,
		BaseURL:         result.BaseURL,
		Provider:        result.Provider,
		Model:           defaultModel,
		ReasoningEffort: provider.ReasoningEffort(cfg.ModelEffort.Default),
	}

	// 注册所有配置文件中的 Provider
	for _, e := range allEntries {
		cfg.AllProviders = append(cfg.AllProviders, e)
		m, ok := models.GetModel(e.Model)
		if !ok {
			m, _ = models.DefaultModel(e.Name)
		}
		if e.ContextWindow > 0 {
			m.ContextWindow = e.ContextWindow
		}
		cfg.Providers[e.Name] = provider.ProviderConfig{
			APIKey:          e.APIKey,
			BaseURL:         e.BaseURL,
			Provider:        e.Name,
			Model:           m,
			ReasoningEffort: provider.ReasoningEffort(cfg.ModelEffort.Default),
			ContextWindow:   e.ContextWindow,
		}
	}

	if projectCfg, err := LoadProjectConfig(workingDir); err == nil {
		if projectCfg.MaxTurns > 0 {
			cfg.MaxTurns = projectCfg.MaxTurns
		}
		if projectCfg.MaxToolCallsPerTurn > 0 {
			cfg.MaxToolCallsPerTurn = projectCfg.MaxToolCallsPerTurn
		}
		if projectCfg.PermissionMode != "" {
			cfg.PermissionMode = projectCfg.PermissionMode
		}
		if projectCfg.SandboxEnabled != nil {
			cfg.SandboxEnabled = *projectCfg.SandboxEnabled
		}
		cfg.Hooks = projectCfg.Hooks
		cfg.HookProfiles = projectCfg.HookSettings.Profiles
		cfg.HookIncludes = append(projectCfg.HookSettings.Include, projectCfg.HookSettings.Includes...)
		cfg.HookDisabled = projectCfg.HookDisabled
		cfg.SkillRoots = projectCfg.SkillRoots
		if projectCfg.MCPServers != nil {
			cfg.MCPServers = projectCfg.MCPServers
		}
		if projectCfg.LSPServers != nil {
			cfg.LSPServers = projectCfg.LSPServers
		}
		cfg.PluginLoad = projectCfg.PluginLoad
		if projectCfg.ModelRouting.Enabled {
			cfg.ModelRouting = projectCfg.ModelRouting
		}
		cfg.ModelEffort = projectCfg.ModelEffort
		cfg.Vision = projectCfg.Vision
		applyModelEffortToProviders(cfg.Providers, cfg.ModelEffort)
		if projectCfg.WebhookSecret != "" {
			cfg.GitHubWebhookSecret = projectCfg.WebhookSecret
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("读取 .alaric.toml 项目配置失败: %w", err)
	}

	return cfg, nil
}

// ============================================================================
// 全局单例
// ============================================================================

var (
	global *Config
	mu     sync.RWMutex
)

// SetGlobal 设置全局配置
func SetGlobal(cfg *Config) {
	mu.Lock()
	defer mu.Unlock()
	global = cfg
}

// Get 获取全局配置
func Get() *Config {
	mu.RLock()
	defer mu.RUnlock()
	return global
}
