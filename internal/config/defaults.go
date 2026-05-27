package config

import (
	"github.com/alaric-ai/alaric/internal/provider"
	"github.com/alaric-ai/alaric/internal/types"
)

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
		CloudRunner:         DefaultCloudRunnerConfig(),
		Providers:           make(map[types.ModelProvider]provider.ProviderConfig),
		MCPServers:          make(map[string]MCPServerConfig),
		LSPServers:          make(map[string]LSPServerConfig),
	}
}
