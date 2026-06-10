package config

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/BurntSushi/toml"
	"github.com/alaric-ai/alaric/internal/types"
)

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
	CloudRunner         CloudRunnerConfig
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
	CloudRunner     CloudRunnerConfig          `toml:"cloud_runner"`
	WebhookSecret   string                     `toml:"webhook_secret"` // GitHub webhook secret
}

type SandboxConfig struct {
	Enabled *bool `toml:"enabled"`
}

// LoadProjectConfig 从项目 .alaric.toml 读取非 Provider 配置。
func LoadProjectConfig(workingDir string) (*ProjectConfig, error) {
	path := filepath.Join(workingDir, ".alaric.toml")
	data, err := os.ReadFile(path) // #nosec G304 -- path is fixed to .alaric.toml under the selected working directory.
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
		CloudRunner:         NormalizeCloudRunnerConfig(cfg.CloudRunner),
		WebhookSecret:       cfg.WebhookSecret,
	}
	if err := ValidateCloudRunnerConfig(out.CloudRunner); err != nil {
		return nil, err
	}
	for i := range out.Hooks {
		if out.Hooks[i].SourcePath == "" {
			out.Hooks[i].SourcePath = path
		}
	}
	return out, nil
}

// LoadProjectSkillRoots 从项目 .alaric.toml 读取额外 Skills roots。
func LoadProjectSkillRoots(workingDir string) ([]string, error) {
	cfg, err := LoadProjectConfig(workingDir)
	if err != nil {
		return nil, err
	}
	return cfg.SkillRoots, nil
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
