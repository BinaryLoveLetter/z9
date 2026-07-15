package config

import (
	"errors"
	"fmt"
	"os"
	"sync"
	"time"

	"github.com/alaric-ai/alaric/internal/models"
	"github.com/alaric-ai/alaric/internal/provider"
	"github.com/alaric-ai/alaric/internal/types"
)

// ============================================================================
// 配置系统 — 环境变量自动发现 Provider
// 参考: OpenCode config/config.go setProviderDefaults()
// ============================================================================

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
	ModelRouting ModelRouting      `json:"model_routing,omitempty"`
	ModelEffort  ModelEffort       `json:"model_effort,omitempty"`
	Vision       VisionConfig      `json:"vision,omitempty"`
	CloudRunner  CloudRunnerConfig `json:"cloud_runner,omitempty"`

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

type SkillsConfig struct {
	Roots []string `json:"roots,omitempty" toml:"roots"`
}

const (
	MCPStdioFramingJSONL         = "jsonl"
	MCPStdioFramingContentLength = "content_length"

	DefaultMCPServerStartupTimeout = 10 * time.Second
	MaxMCPServerStartupTimeout     = 60 * time.Second
)

// MCPServerConfig 是 .alaric.toml 中的 MCP server 配置。
type MCPServerConfig struct {
	Command        string            `json:"command" toml:"command"`
	Args           []string          `json:"args,omitempty" toml:"args"`
	Env            map[string]string `json:"env,omitempty" toml:"env"`
	URL            string            `json:"url,omitempty" toml:"url"`
	Headers        map[string]string `json:"headers,omitempty" toml:"headers"`
	Enabled        *bool             `json:"enabled,omitempty" toml:"enabled"`
	StdioFraming   string            `json:"stdio_framing,omitempty" toml:"stdio_framing"`
	StartupTimeout string            `json:"startup_timeout,omitempty" toml:"startup_timeout"`
	InheritEnv     *bool             `json:"inherit_env,omitempty" toml:"inherit_env"`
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
		return nil, fmt.Errorf(`provider 自动检测失败: %w

请设置以下任一环境变量:
  export OPENAI_API_KEY=<your-openai-api-key>
  export ANTHROPIC_API_KEY=<your-anthropic-api-key>
  export GEMINI_API_KEY=<your-gemini-api-key>
  export GROQ_API_KEY=<your-groq-api-key>
  请配置后重试`, err)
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
		cfg.CloudRunner = projectCfg.CloudRunner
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
