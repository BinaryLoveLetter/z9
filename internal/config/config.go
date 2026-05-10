package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/BurntSushi/toml"
	"github.com/z9-ai/z9/internal/models"
	"github.com/z9-ai/z9/internal/provider"
	"github.com/z9-ai/z9/internal/types"
)

// ============================================================================
// 配置系统 — 环境变量自动发现 Provider
// 参考: OpenCode config/config.go setProviderDefaults()
// ============================================================================

// Config 应用配置
type Config struct {
	WorkingDir          string `json:"working_dir"`
	DataDir             string `json:"data_dir"`
	Debug               bool   `json:"debug"`
	AutoCompact         bool   `json:"auto_compact"`
	MaxTurns            int    `json:"max_turns"`
	MaxToolCallsPerTurn int    `json:"max_tool_calls_per_turn"`

	// Provider 配置
	DefaultModel    types.ModelID                                   `json:"default_model"`
	DefaultProvider types.ModelProvider                             `json:"default_provider"`
	Providers       map[types.ModelProvider]provider.ProviderConfig `json:"providers"`

	// 多 Provider（从配置文件加载的全部）
	AllProviders []ProviderEntry `json:"all_providers"`

	// Hooks（从项目 .z9.toml 加载）
	Hooks        []HookConfig       `json:"hooks,omitempty"`
	HookProfiles []string           `json:"hook_profiles,omitempty"`
	HookIncludes []string           `json:"hook_includes,omitempty"`
	HookDisabled []HookDisabledRule `json:"hook_disabled,omitempty"`

	// Skills（从项目 .z9.toml 加载）
	SkillRoots []string `json:"skill_roots,omitempty"`

	// 权限模式
	PermissionMode types.PermissionMode `json:"permission_mode"`

	// 沙箱
	SandboxEnabled bool `json:"sandbox_enabled"`
}

// ProviderEntry 配置文件中的 Provider 条目
type ProviderEntry struct {
	Name    types.ModelProvider `json:"name"`
	APIKey  string              `json:"api_key"`
	BaseURL string              `json:"base_url"`
	Model   types.ModelID       `json:"model"`
}

// HookConfig 是 .z9.toml 中的 Hook 配置条目。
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

// HookSettingsConfig 是 .z9.toml 中的 Hook 加载控制配置。
type HookSettingsConfig struct {
	Profiles []string `json:"profiles,omitempty" toml:"profiles"`
	Include  []string `json:"include,omitempty" toml:"include"`
	Includes []string `json:"includes,omitempty" toml:"includes"`
}

// HookDisabledRule 是 .z9.toml 中的 Hook 禁用规则。
type HookDisabledRule struct {
	ID         string   `json:"id,omitempty" toml:"id"`
	Name       string   `json:"name,omitempty" toml:"name"`
	EventName  string   `json:"event_name,omitempty" toml:"event_name"`
	Profile    string   `json:"profile,omitempty" toml:"profile"`
	Profiles   []string `json:"profiles,omitempty" toml:"profiles"`
	SourcePath string   `json:"source_path,omitempty" toml:"source_path"`
	Command    string   `json:"command,omitempty" toml:"command"`
}

// SkillsConfig 是 .z9.toml 中的 Skills 配置。
type SkillsConfig struct {
	Roots []string `json:"roots,omitempty" toml:"roots"`
}

// Default 返回默认配置
func Default() *Config {
	return &Config{
		AutoCompact:         true,
		MaxTurns:            50,
		MaxToolCallsPerTurn: 8,
		PermissionMode:      types.ModeDefault,
		SandboxEnabled:      true,
		Providers:           make(map[types.ModelProvider]provider.ProviderConfig),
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
// 按优先级依次检查: 1) 配置文件 .z9.toml  2) 环境变量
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

	return nil, fmt.Errorf("未检测到任何可用的 AI Provider。请设置 API Key 环境变量或创建 .z9.toml 配置文件")
}

// detectFromConfigFile 从 .z9.toml 读取多 Provider 配置
func detectFromConfigFile() ([]ProviderEntry, string, int, int) {
	dirs := []string{"."}
	homeDir, err := os.UserHomeDir()
	if err == nil {
		dirs = append(dirs, homeDir)
	}

	for _, dir := range dirs {
		path := dir + "/.z9.toml"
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

// z9TOMLConfig 对应 .z9.toml 文件结构
type z9TOMLConfig struct {
	DefaultProvider string                    `toml:"default_provider"`
	Provider        map[string]z9TOMLProvider `toml:"provider"`
	MaxTurns        int                       `toml:"max_turns"`
	MaxToolCalls    int                       `toml:"max_tool_calls_per_turn"`
	PermissionMode  string                    `toml:"permission_mode"`
	Hooks           []HookConfig              `toml:"hooks"`
	HookSettings    HookSettingsConfig        `toml:"hook_settings"`
	HookDisabled    []HookDisabledRule        `toml:"hook_disabled"`
	Skills          SkillsConfig              `toml:"skills"`
}

type z9TOMLProvider struct {
	APIKey  string `toml:"api_key"`
	BaseURL string `toml:"base_url"`
	Model   string `toml:"model"`
}

// parseTOMLConfig 使用 BurntSushi/toml 解析 .z9.toml 配置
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
		entries = append(entries, makeEntry(name, p.APIKey, p.BaseURL, p.Model))
	}

	return entries, cfg.DefaultProvider, cfg.MaxTurns, cfg.MaxToolCalls
}

// LoadProjectHooks 从项目 .z9.toml 读取 Hook 配置。
func LoadProjectHooks(workingDir string) ([]HookConfig, error) {
	hooks, _, _, err := LoadProjectHookConfig(workingDir)
	return hooks, err
}

// LoadProjectHookConfig 从项目 .z9.toml 读取 Hook 配置和加载规则。
func LoadProjectHookConfig(workingDir string) ([]HookConfig, HookSettingsConfig, []HookDisabledRule, error) {
	path := filepath.Join(workingDir, ".z9.toml")
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, HookSettingsConfig{}, nil, err
	}

	var cfg z9TOMLConfig
	if _, err := toml.Decode(string(data), &cfg); err != nil {
		return nil, HookSettingsConfig{}, nil, err
	}
	for i := range cfg.Hooks {
		if cfg.Hooks[i].SourcePath == "" {
			cfg.Hooks[i].SourcePath = path
		}
	}
	return cfg.Hooks, normalizeHookSettings(workingDir, cfg.HookSettings), normalizeHookDisabledRules(workingDir, cfg.HookDisabled), nil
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

// LoadProjectSkillRoots 从项目 .z9.toml 读取额外 Skills roots。
func LoadProjectSkillRoots(workingDir string) ([]string, error) {
	path := filepath.Join(workingDir, ".z9.toml")
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var cfg z9TOMLConfig
	if _, err := toml.Decode(string(data), &cfg); err != nil {
		return nil, err
	}
	return normalizeSkillRoots(workingDir, cfg.Skills.Roots), nil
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

func makeEntry(provName, apiKey, baseURL, modelID string) ProviderEntry {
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
	return ProviderEntry{Name: p, APIKey: apiKey, BaseURL: baseURL, Model: m.ID}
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
		cfg.DataDir = homeDir + "/.z9"
	} else {
		cfg.DataDir = workingDir + "/.z9"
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
		APIKey:  result.APIKey,
		BaseURL: result.BaseURL,
		Model:   defaultModel,
	}

	// 注册所有配置文件中的 Provider
	for _, e := range allEntries {
		cfg.AllProviders = append(cfg.AllProviders, e)
		m, ok := models.GetModel(e.Model)
		if !ok {
			m, _ = models.DefaultModel(e.Name)
		}
		cfg.Providers[e.Name] = provider.ProviderConfig{
			APIKey:  e.APIKey,
			BaseURL: e.BaseURL,
			Model:   m,
		}
	}
	if hooks, hookSettings, disabledRules, err := LoadProjectHookConfig(workingDir); err == nil {
		cfg.Hooks = hooks
		cfg.HookProfiles = hookSettings.Profiles
		cfg.HookIncludes = append(hookSettings.Include, hookSettings.Includes...)
		cfg.HookDisabled = disabledRules
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("读取 .z9.toml Hook 配置失败: %w", err)
	}
	if roots, err := LoadProjectSkillRoots(workingDir); err == nil {
		cfg.SkillRoots = roots
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("读取 .z9.toml Skills 配置失败: %w", err)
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
