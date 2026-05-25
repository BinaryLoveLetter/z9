package commands

import (
	"time"

	"github.com/alaric-ai/alaric/internal/goal"
	"github.com/alaric-ai/alaric/internal/types"
)

// ServiceContext — 命令处理器依赖的服务接口
// ============================================================================

// ServiceContext 命令可用的服务集合
type ServiceContext struct {
	WorkingDir      string
	DefaultModel    types.ModelID
	DefaultProvider types.ModelProvider
	ProviderList    []types.ModelProvider
	PermissionMode  types.PermissionMode
	SandboxLevel    string
	DBPath          string
	MaxTurns        int
	ModelRuntime    func() ModelRuntimeSummary

	// 回调函数
	OnCompact        func() error
	OnModelSwitch    func(modelID types.ModelID) error
	OnProviderSwitch func(provider types.ModelProvider) error
	GoalCreate       func(description string, tokenBudget uint32, sessionID string) (string, error)
	GoalList         func() []GoalInfo
	GoalResume       func(id string) (GoalInfo, error)
	GoalComplete     func(id string) error
	GoalFail         func(id string, reason string) error
	GoalStepAdd      func(goalID string, title string) (GoalStepInfo, error)
	GoalStepUpdate   func(goalID string, stepID string, action string, detail string) (GoalStepInfo, error)
	GoalScheduler    func() GoalSchedulerSummary
	GoalSetOutcome   func(goalID string, outcome string, rubric []goal.RubricItem, maxIterations int) error
	GoalEvaluate     func(goalID string) (*goal.EvaluationResult, error)
	SessionList      func() ([]types.Session, error)
	SessionRecommend func(query string, currentSessionID string, limit int) ([]SessionRecommendation, error)
	HookSummary      func() HookSummary
	SkillSummary     func() SkillSummary
	SandboxSummary   func() SandboxSummary
	LSPSummary       func() LSPSummary
	MCPSummary       func() MCPSummary
}

// ModelRuntimeSummary is the safe command/web view of effective model runtime settings.
type ModelRuntimeSummary struct {
	RoutingEnabled            bool                       `json:"routing_enabled"`
	Route                     string                     `json:"route"`
	ModelID                   string                     `json:"model_id"`
	Provider                  string                     `json:"provider"`
	Source                    string                     `json:"source"`
	FallbackReason            string                     `json:"fallback_reason,omitempty"`
	ReasoningEffortConfigured string                     `json:"reasoning_effort_configured,omitempty"`
	ReasoningEffortEffective  string                     `json:"reasoning_effort_effective,omitempty"`
	UsesMaxCompletionTokens   bool                       `json:"uses_max_completion_tokens"`
	SupportsReasoningEffort   bool                       `json:"supports_reasoning_effort"`
	SupportsThinkingBudget    bool                       `json:"supports_thinking_budget"`
	SupportsAttachments       bool                       `json:"supports_attachments"`
	Routes                    []ModelRouteRuntimeSummary `json:"routes,omitempty"`
}

// ModelRouteRuntimeSummary is a safe diagnostics view of one configured route.
type ModelRouteRuntimeSummary struct {
	Route                     string `json:"route"`
	ModelID                   string `json:"model_id"`
	Provider                  string `json:"provider"`
	Source                    string `json:"source"`
	FallbackReason            string `json:"fallback_reason,omitempty"`
	ReasoningEffortConfigured string `json:"reasoning_effort_configured,omitempty"`
	ReasoningEffortEffective  string `json:"reasoning_effort_effective,omitempty"`
	UsesMaxCompletionTokens   bool   `json:"uses_max_completion_tokens"`
	SupportsReasoningEffort   bool   `json:"supports_reasoning_effort"`
	SupportsThinkingBudget    bool   `json:"supports_thinking_budget"`
	SupportsAttachments       bool   `json:"supports_attachments"`
}

// SandboxSummary 沙箱状态摘要。
type SandboxSummary struct {
	Enabled         bool   `json:"enabled"`
	Level           string `json:"level"`
	Driver          string `json:"driver"`
	NativeAvailable bool   `json:"native_available"`
	FallbackReason  string `json:"fallback_reason,omitempty"`
}

// LSPSummary summarizes language server lifecycle and cached diagnostics.
type LSPSummary struct {
	ActiveServers  int               `json:"active_servers"`
	Disabled       map[string]string `json:"disabled,omitempty"`
	Servers        []LSPServerInfo   `json:"servers"`
	OpenFiles      []string          `json:"open_files,omitempty"`
	ErrorCount     int               `json:"error_count"`
	WarningCount   int               `json:"warning_count"`
	Diagnostics    []LSPDiagnostic   `json:"diagnostics,omitempty"`
	LastRefreshAt  time.Time         `json:"last_refresh_at,omitempty"`
	LastRefreshErr string            `json:"last_refresh_error,omitempty"`
}

// LSPDiagnostic 是前端可浏览的单条诊断摘要。
type LSPServerInfo struct {
	Name         string   `json:"name"`
	LanguageID   string   `json:"language_id,omitempty"`
	Command      string   `json:"command,omitempty"`
	Enabled      bool     `json:"enabled"`
	Active       bool     `json:"active"`
	Source       string   `json:"source,omitempty"`
	FilePatterns []string `json:"file_patterns,omitempty"`
	LastError    string   `json:"last_error,omitempty"`
}

type LSPDiagnostic struct {
	File     string `json:"file"`
	Line     int    `json:"line"`
	Column   int    `json:"column"`
	Severity string `json:"severity"`
	Message  string `json:"message"`
}

// MCPSummary summarizes configured MCP server runtime status.
type MCPSummary struct {
	Configured    int             `json:"configured"`
	Connected     int             `json:"connected"`
	ToolCount     int             `json:"tool_count"`
	ResourceCount int             `json:"resource_count"`
	PromptCount   int             `json:"prompt_count"`
	LastError     string          `json:"last_error,omitempty"`
	Servers       []MCPServerInfo `json:"servers"`
}

// MCPServerInfo is a safe per-server summary. It excludes args and env values.
type MCPServerInfo struct {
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

// SessionRecommendation 是历史会话相关性推荐结果。
type SessionRecommendation struct {
	Session types.Session `json:"session"`
	Score   float64       `json:"score"`
	Reason  string        `json:"reason,omitempty"`
}

// GoalInfo 目标信息（给命令层使用）
type GoalInfo struct {
	ID            string         `json:"id"`
	ParentID      string         `json:"parent_id,omitempty"`
	SessionID     string         `json:"session_id,omitempty"`
	Description   string         `json:"description"`
	Status        string         `json:"status"`
	TokenProgress float64        `json:"token_progress"`
	TokenCount    uint32         `json:"token_count,omitempty"`
	TokenBudget   uint32         `json:"token_budget,omitempty"`
	Checkpoint    uint32         `json:"checkpoint_token,omitempty"`
	HasCheckpoint bool           `json:"has_checkpoint,omitempty"`
	LastActiveAt  time.Time      `json:"last_active_at,omitempty"`
	Steps         []GoalStepInfo `json:"steps,omitempty"`
}

// GoalStepInfo is the command/web-safe view of a persisted Goal step.
type GoalStepInfo struct {
	ID          string     `json:"id"`
	Title       string     `json:"title"`
	Status      string     `json:"status"`
	Detail      string     `json:"detail,omitempty"`
	Attempt     uint32     `json:"attempt,omitempty"`
	CreatedAt   time.Time  `json:"created_at,omitempty"`
	UpdatedAt   time.Time  `json:"updated_at,omitempty"`
	CompletedAt *time.Time `json:"completed_at,omitempty"`
	LastError   string     `json:"last_error,omitempty"`
}

// GoalScheduledInfo 是后台 Goal 调度队列中的安全摘要。
type GoalScheduledInfo struct {
	ID          string    `json:"id"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
	QueuedAt    time.Time `json:"queued_at"`
}

// GoalSchedulerSummary 汇总后台 Goal 调度器状态。
type GoalSchedulerSummary struct {
	State       string              `json:"state"`
	Queued      int                 `json:"queued"`
	LastTickAt  time.Time           `json:"last_tick_at,omitempty"`
	LastRunAt   time.Time           `json:"last_run_at,omitempty"`
	LastRunErr  string              `json:"last_run_error,omitempty"`
	RunningGoal *GoalScheduledInfo  `json:"running_goal,omitempty"`
	QueuedGoals []GoalScheduledInfo `json:"queued_goals"`
}

// HookHandlerInfo 是已加载 Hook 的命令层摘要。
type HookHandlerInfo struct {
	EventName  string   `json:"event_name"`
	ID         string   `json:"id,omitempty"`
	Name       string   `json:"name,omitempty"`
	Command    string   `json:"command,omitempty"`
	SourcePath string   `json:"source_path,omitempty"`
	Timeout    string   `json:"timeout,omitempty"`
	Profiles   []string `json:"profiles,omitempty"`
}

// HookDiagnostic 是 Hook 最近执行结果的命令层摘要。
type HookDiagnostic struct {
	EventName  string    `json:"event_name"`
	Command    string    `json:"command,omitempty"`
	SourcePath string    `json:"source_path,omitempty"`
	Outcome    string    `json:"outcome"`
	Message    string    `json:"message,omitempty"`
	DurationMS int64     `json:"duration_ms"`
	Error      string    `json:"error,omitempty"`
	StartedAt  time.Time `json:"started_at"`
}

// HookSummary 汇总已加载 Hook 和最近诊断。
type HookSummary struct {
	TotalHandlers int               `json:"total_handlers"`
	ByEvent       map[string]int    `json:"by_event"`
	Handlers      []HookHandlerInfo `json:"handlers"`
	Recent        []HookDiagnostic  `json:"recent"`
}

// SkillInfo 是已加载 Skill 的命令层安全摘要，不包含 skill.md 全文。
type SkillInfo struct {
	Name        string `json:"name"`
	Path        string `json:"path,omitempty"`
	Scope       string `json:"scope"`
	Description string `json:"description,omitempty"`
	WhenToUse   string `json:"when_to_use,omitempty"`
}

// SkillSummary 汇总已加载 Skills。
type SkillSummary struct {
	TotalSkills int            `json:"total_skills"`
	ByScope     map[string]int `json:"by_scope"`
	Skills      []SkillInfo    `json:"skills"`
}

// ============================================================================
