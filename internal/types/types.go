package types

import (
	"context"
	"encoding/json"
	"os/exec"
	"time"

	"github.com/alaric-ai/alaric/internal/schema"
)

// ============================================================================
// 消息类型 — 定义 LLM 对话中的消息结构
// 参考: OpenCode message.ContentPart 接口体系 + Claude Code Message 结构
// ============================================================================

// MessageRole 消息角色
type MessageRole string

const (
	RoleUser      MessageRole = "user"
	RoleAssistant MessageRole = "assistant"
	RoleSystem    MessageRole = "system"
	RoleTool      MessageRole = "tool"
)

// Message 一条对话消息
type Message struct {
	ID        string        `json:"id"`
	Role      MessageRole   `json:"role"`
	SessionID string        `json:"session_id"`
	Parts     []ContentPart `json:"parts"`
	Model     string        `json:"model,omitempty"`
	CreatedAt time.Time     `json:"created_at"`
	UpdatedAt time.Time     `json:"updated_at"`
}

// ============================================================================
// 内容部分 — 多态内容块，支持文本/思考/工具调用/工具结果/图片
// 参考: OpenCode ContentPart 接口体系
// ============================================================================

// ContentPart 内容部分接口
type ContentPart interface {
	Type() ContentType
}

// ContentType 内容类型
type ContentType string

const (
	ContentText       ContentType = "text"
	ContentThinking   ContentType = "thinking"
	ContentImage      ContentType = "image"
	ContentToolCall   ContentType = "tool_call"
	ContentToolResult ContentType = "tool_result"
	ContentFinish     ContentType = "finish"
)

// TextContent 文本内容
type TextContent struct {
	Text string `json:"text"`
}

func (t TextContent) Type() ContentType { return ContentText }

// ReasoningContent 推理/思考过程（支持推理模型如 o1/o3/claude-thinking）
type ReasoningContent struct {
	Content  string        `json:"content"`
	Duration time.Duration `json:"duration,omitempty"`
}

func (r ReasoningContent) Type() ContentType { return ContentThinking }

// ImageURLContent 图片内容
type ImageURLContent struct {
	URL    string `json:"url"`
	Detail string `json:"detail,omitempty"` // low | high | auto
}

func (i ImageURLContent) Type() ContentType { return ContentImage }

// ToolCall 工具调用请求
type ToolCall struct {
	ID     string          `json:"id"`
	Name   string          `json:"name"`
	Input  json.RawMessage `json:"input"`  // JSON (避免二次序列化)
	Status string          `json:"status"` // pending | running | completed | failed
}

func (t ToolCall) Type() ContentType { return ContentToolCall }

// ToolResult 工具执行结果
type ToolResult struct {
	ToolCallID string             `json:"tool_call_id"`
	Content    string             `json:"content"`
	Error      string             `json:"error,omitempty"`
	IsError    bool               `json:"is_error"`
	Images     []ImageArtifact    `json:"images,omitempty"`
	Vision     *VisionObservation `json:"vision,omitempty"`
}

func (t ToolResult) Type() ContentType { return ContentToolResult }

type ImageArtifact struct {
	ID        string `json:"id"`
	MimeType  string `json:"mime_type"`
	DataURL   string `json:"data_url,omitempty"`
	FilePath  string `json:"file_path,omitempty"`
	Width     int    `json:"width,omitempty"`
	Height    int    `json:"height,omitempty"`
	Source    string `json:"source,omitempty"`
	CreatedAt int64  `json:"created_at,omitempty"`
}

type VisionObservation struct {
	Mode             string   `json:"mode"`
	Summary          string   `json:"summary"`
	TextSeen         []string `json:"text_seen,omitempty"`
	UIElements       []string `json:"ui_elements,omitempty"`
	LayoutIssues     []string `json:"layout_issues,omitempty"`
	RiskFlags        []string `json:"risk_flags,omitempty"`
	SuggestedActions []string `json:"suggested_actions,omitempty"`
	Confidence       string   `json:"confidence,omitempty"`
}

type VisionCapabilities struct {
	Enabled        bool   `json:"enabled"`
	Mode           string `json:"mode"`
	Provider       string `json:"provider,omitempty"`
	Model          string `json:"model,omitempty"`
	NativeVision   bool   `json:"native_vision"`
	AdapterVision  bool   `json:"adapter_vision"`
	LocalFallback  bool   `json:"local_fallback"`
	SupportsImages bool   `json:"supports_images"`
	Status         string `json:"status"`
}

type VisionOptions struct {
	Detail string `json:"detail,omitempty"`
}

type VisionService interface {
	Analyze(ctx context.Context, image ImageArtifact, prompt string, opts VisionOptions) (VisionObservation, error)
	Capabilities() VisionCapabilities
}

// Finish 结束标记
type Finish struct {
	Reason       string `json:"reason"` // stop | length | tool_use
	InputTokens  int64  `json:"input_tokens"`
	OutputTokens int64  `json:"output_tokens"`
}

func (f Finish) Type() ContentType { return ContentFinish }

// ============================================================================
// 事件类型 — LLM 流式响应的事件流
// ============================================================================

// EventType 事件类型
type EventType string

const (
	EventContentStart  EventType = "content_start"
	EventContentDelta  EventType = "content_delta"
	EventContentStop   EventType = "content_stop"
	EventThinkingDelta           = "thinking_delta"
	EventToolUseStart            = "tool_use_start"
	EventToolUseDelta            = "tool_use_delta"
	EventToolUseStop             = "tool_use_stop"
	EventComplete                = "complete"
	EventError                   = "error"
)

// ProviderEvent LLM 流式事件
type ProviderEvent struct {
	Type         EventType   `json:"type"`
	Delta        string      `json:"delta,omitempty"`
	Tool         *ToolCall   `json:"tool,omitempty"`
	Usage        *TokenUsage `json:"usage,omitempty"`
	Error        error       `json:"-"`
	FinishReason string      `json:"finish_reason,omitempty"`
}

// ProviderResponse 非流式响应
type ProviderResponse struct {
	Content []ContentPart `json:"content"`
	Usage   TokenUsage    `json:"usage"`
}

// TokenUsage Token 用量统计
type TokenUsage struct {
	InputTokens         int64 `json:"input_tokens"`
	OutputTokens        int64 `json:"output_tokens"`
	CacheCreationTokens int64 `json:"cache_creation_tokens,omitempty"`
	CacheReadTokens     int64 `json:"cache_read_tokens,omitempty"`
}

// TotalInputTokens returns an input-token denominator that includes provider
// cache bookkeeping when the provider reports cached tokens outside input_tokens.
func (u TokenUsage) TotalInputTokens() int64 {
	total := u.InputTokens
	if total < u.CacheCreationTokens+u.CacheReadTokens {
		total = u.InputTokens + u.CacheCreationTokens + u.CacheReadTokens
	}
	return total
}

// ============================================================================
// 模型定义
// ============================================================================

// ModelProvider 模型提供商
type ModelProvider string

const (
	ProviderAnthropic  ModelProvider = "anthropic"
	ProviderOpenAI     ModelProvider = "openai"
	ProviderGemini     ModelProvider = "gemini"
	ProviderGroq       ModelProvider = "groq"
	ProviderOpenRouter ModelProvider = "openrouter"
	ProviderXAI        ModelProvider = "xai"
	ProviderBedrock    ModelProvider = "bedrock"
	ProviderAzure      ModelProvider = "azure"
	ProviderVertexAI   ModelProvider = "vertexai"
	ProviderCopilot    ModelProvider = "copilot"
	ProviderOllama     ModelProvider = "ollama"
	ProviderDeepSeek   ModelProvider = "deepseek"
	ProviderMiniMax    ModelProvider = "minimax"
	ProviderMiMo       ModelProvider = "mimo"
	ProviderLocal      ModelProvider = "local"
)

// Model 模型定义
type Model struct {
	ID                    ModelID       `json:"id"`
	Name                  string        `json:"name"`
	Provider              ModelProvider `json:"provider"`
	APIModel              string        `json:"api_model"`
	CostPer1MInput        float64       `json:"cost_per_1m_input"`
	CostPer1MInputCached  float64       `json:"cost_per_1m_input_cached"`
	CostPer1MOutput       float64       `json:"cost_per_1m_output"`
	CostPer1MOutputCached float64       `json:"cost_per_1m_output_cached"`
	ContextWindow         int64         `json:"context_window"`
	DefaultMaxTokens      int64         `json:"default_max_tokens"`
	CanReason             bool          `json:"can_reason"`
	SupportsAttachments   bool          `json:"supports_attachments"`
}

// ModelID 模型唯一标识
type ModelID string

// CostInDollars 计算本次调用的总费用（美元）
func (m Model) CostInDollars(usage TokenUsage) float64 {
	input := float64(usage.TotalInputTokens())
	output := float64(usage.OutputTokens)
	cacheCreate := float64(usage.CacheCreationTokens)
	cacheRead := float64(usage.CacheReadTokens)
	// Fresh input = total input minus cached (both creation and read are input tokens)
	freshInput := input - cacheCreate - cacheRead
	if freshInput < 0 {
		freshInput = 0
	}
	return (cacheCreate * m.CostPer1MInputCached / 1e6) +
		(cacheRead * m.CostPer1MInputCached / 1e6) +
		(freshInput * m.CostPer1MInput / 1e6) +
		(output * m.CostPer1MOutput / 1e6)
}

// ============================================================================
// 工具上下文 — 工具执行时的上下文信息
// 参考: Claude Code ToolUseContext
// ============================================================================

// ToolContext 工具执行上下文
type ToolContext struct {
	SessionID   string             `json:"session_id"`
	WorkingDir  string             `json:"working_dir"`
	AgentID     string             `json:"agent_id"`
	CallID      string             `json:"call_id"`
	Messages    []Message          `json:"-"`
	Permissions *PermissionContext `json:"-"`
	Config      any                `json:"-"`
	Runtime     ToolRuntime        `json:"-"`
	PermChecker PermissionChecker  `json:"-"`
}

// PermissionChecker 权限检查器接口，避免 types → permission 的循环依赖
type PermissionChecker interface {
	Check(toolName string, input string, toolCtx ToolContext) PermissionDecision
}

// PermissionContext 权限上下文
type PermissionContext struct {
	Mode             PermissionMode              `json:"mode"`
	AlwaysAllowRules map[string][]PermissionRule `json:"always_allow_rules,omitempty"`
	AlwaysDenyRules  map[string][]PermissionRule `json:"always_deny_rules,omitempty"`
	AlwaysAskRules   map[string][]PermissionRule `json:"always_ask_rules,omitempty"`
}

// PermissionMode 权限模式
// 参考: Claude Code 8 种权限模式
type PermissionMode string

const (
	ModeDefault     PermissionMode = "default"
	ModePlan        PermissionMode = "plan"
	ModeAcceptEdits PermissionMode = "accept_edits"
	ModeBypass      PermissionMode = "bypass_permissions"
	ModeDontAsk     PermissionMode = "dont_ask"
	ModeAuto        PermissionMode = "auto"
)

// PermissionDecision 权限决策
type PermissionDecision struct {
	Behavior string `json:"behavior"` // allow | deny | ask
	Reason   string `json:"reason,omitempty"`
	Rule     string `json:"rule,omitempty"`
}

// ToolHookData 工具钩子数据
// PermissionRequestData contains the context an interactive runtime needs to
// ask the user before executing an operation that matched an ask rule.
type PermissionRequestData struct {
	ToolName  string         `json:"tool_name"`
	Input     map[string]any `json:"input"`
	Reason    string         `json:"reason,omitempty"`
	Rule      string         `json:"rule,omitempty"`
	SessionID string         `json:"session_id,omitempty"`
	CallID    string         `json:"call_id,omitempty"`
}

// PermissionRequester can pause tool execution and return a user approval
// decision. Non-interactive implementations should deny by default.
type PermissionRequester interface {
	RequestPermission(ctx context.Context, data PermissionRequestData) PermissionDecision
}

type ToolHookData struct {
	ToolName  string         `json:"tool_name"`
	Input     map[string]any `json:"input"`
	SessionID string         `json:"session_id"`
	CallID    string         `json:"call_id"`
}

// HookDecision 钩子决策
type HookDecision struct {
	Outcome      string `json:"outcome"` // allow | deny | ask | modify | continue
	Message      string `json:"message,omitempty"`
	ModifiedData any    `json:"modified_data,omitempty"`
}

// ToolRuntime 工具执行运行时扩展
type ToolRuntime interface {
	PermissionRequester
	PrepareCommand(ctx context.Context, cmd *exec.Cmd) (*exec.Cmd, error)
	CleanupCommand(cmd *exec.Cmd)
	PreToolUse(ctx context.Context, data ToolHookData) HookDecision
	PostToolUse(ctx context.Context, data ToolHookData, result ToolResult)
}

// PermissionRule 权限规则
type PermissionRule struct {
	ToolName string `json:"tool_name"`
	Pattern  string `json:"pattern"`
	Behavior string `json:"behavior"` // allow | deny | ask
	Source   string `json:"source,omitempty"`
}

// ============================================================================
// 会话类型
// ============================================================================

// Session 会话
type Session struct {
	ID               string    `json:"id"`
	ParentSessionID  *string   `json:"parent_session_id,omitempty"`
	Title            string    `json:"title"`
	ModelID          string    `json:"model_id,omitempty"`
	WorkingDir       string    `json:"working_dir,omitempty"`
	Pinned           bool      `json:"pinned,omitempty"`
	Archived         bool      `json:"archived,omitempty"`
	MessageCount     int32     `json:"message_count"`
	PromptTokens     int64     `json:"prompt_tokens"`
	CompletionTokens int64     `json:"completion_tokens"`
	SummaryMessageID *string   `json:"summary_message_id,omitempty"`
	Cost             float64   `json:"cost"`
	LastOpenedAt     time.Time `json:"last_opened_at,omitempty"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

// SessionEventType describes an append-only runtime event for a session.
type SessionEventType string

const (
	SessionEventUserMessage      SessionEventType = "user.message"
	SessionEventAgentMessage     SessionEventType = "agent.message"
	SessionEventAgentToolUse     SessionEventType = "agent.tool_use"
	SessionEventAgentToolResult  SessionEventType = "agent.tool_result"
	SessionEventAgentToolBatch   SessionEventType = "agent.tool_batch"
	SessionEventSessionStatus    SessionEventType = "session.status"
	SessionEventContextTransform SessionEventType = "context.transform"
	SessionEventUsage            SessionEventType = "usage"
	SessionEventError            SessionEventType = "error"
	SessionEventMemory           SessionEventType = "session.memory"
	SessionEventRunArtifact      SessionEventType = "run.artifact"
	SessionEventRunReport        SessionEventType = "run.report"
	SessionEventTaskRun          SessionEventType = "task.run"
	SessionEventTransaction      SessionEventType = "transaction"
)

// SessionEvent is the durable event-log unit used to replay or inspect a run.
type SessionEvent struct {
	ID          string           `json:"id"`
	SessionID   string           `json:"session_id"`
	ThreadID    string           `json:"thread_id,omitempty"`
	Type        SessionEventType `json:"type"`
	Position    int64            `json:"position"`
	Data        any              `json:"data,omitempty"`
	ProcessedAt *time.Time       `json:"processed_at,omitempty"`
	CreatedAt   time.Time        `json:"created_at"`
}

// SessionEventFilter constrains event-log reads.
type SessionEventFilter struct {
	ThreadID string
	Type     SessionEventType
	From     int64
	Limit    int
}

// TriggerEventStatus describes the local lifecycle of an external trigger.
type TriggerEventStatus string

const (
	TriggerEventReceived  TriggerEventStatus = "received"
	TriggerEventReady     TriggerEventStatus = "ready"
	TriggerEventSkipped   TriggerEventStatus = "skipped"
	TriggerEventFailed    TriggerEventStatus = "failed"
	TriggerEventConverted TriggerEventStatus = "converted"
)

// TriggerEvent is the durable, redacted intake record for external automation triggers.
type TriggerEvent struct {
	ID             string             `json:"id"`
	Source         string             `json:"source"`
	EventType      string             `json:"event_type"`
	DedupeKey      string             `json:"dedupe_key,omitempty"`
	PayloadSummary map[string]any     `json:"payload_summary,omitempty"`
	Status         TriggerEventStatus `json:"status"`
	StatusReason   string             `json:"status_reason,omitempty"`
	ReceivedAt     time.Time          `json:"received_at"`
	CreatedAt      time.Time          `json:"created_at"`
	UpdatedAt      time.Time          `json:"updated_at"`
}

// AgentProfile 预置 Agent 配置
type AgentProfile struct {
	Name         string   `json:"name"`
	Role         string   `json:"role"`
	SystemPrompt string   `json:"system_prompt"`
	Tools        []string `json:"tools"`
	Model        string   `json:"model,omitempty"`
}

// AgentThreadStatus Agent 线程状态
type AgentThreadStatus string

const (
	AgentThreadPending   AgentThreadStatus = "pending"
	AgentThreadRunning   AgentThreadStatus = "running"
	AgentThreadCompleted AgentThreadStatus = "completed"
	AgentThreadFailed    AgentThreadStatus = "failed"
	AgentThreadAborted   AgentThreadStatus = "aborted"
	AgentThreadStopped   AgentThreadStatus = "stopped"
)

// AgentThread 持久化的 Agent 线程元数据
type AgentThread struct {
	ID             string            `json:"id"`
	SessionID      string            `json:"session_id"`
	ThreadID       string            `json:"thread_id"`
	AgentName      string            `json:"agent_name"`
	AgentRole      string            `json:"agent_role"`
	ParentThreadID string            `json:"parent_thread_id,omitempty"`
	Status         AgentThreadStatus `json:"status"`
	ResultSummary  string            `json:"result_summary,omitempty"`
	ErrorMessage   string            `json:"error_message,omitempty"`
	CreatedAt      time.Time         `json:"created_at"`
	UpdatedAt      time.Time         `json:"updated_at"`
}

// SandboxLevel 沙箱级别
type SandboxLevel string

const (
	SandboxLevelNone     SandboxLevel = "none"
	SandboxLevelPolicy   SandboxLevel = "policy"
	SandboxLevelPlatform SandboxLevel = "platform"
	SandboxLevelKernel   SandboxLevel = "kernel"
)

// PackageManager 包管理器类型
type PackageManager string

const (
	PackageManagerNpm   PackageManager = "npm"
	PackageManagerPip   PackageManager = "pip"
	PackageManagerGo    PackageManager = "go"
	PackageManagerCargo PackageManager = "cargo"
)

// EnvironmentCommand 是环境 profile 中由用户确认后的建议命令。
type EnvironmentCommand struct {
	Category   string `json:"category"`
	Label      string `json:"label"`
	Command    string `json:"command"`
	WorkingDir string `json:"working_dir,omitempty"`
	Source     string `json:"source,omitempty"`
	Confidence string `json:"confidence,omitempty"`
}

// EnvironmentProfile 可配置的运行环境配置
type EnvironmentProfile struct {
	ID              string               `json:"id"`
	Name            string               `json:"name"`
	Description     string               `json:"description,omitempty"`
	WorkingDir      string               `json:"working_dir"`
	SandboxLevel    SandboxLevel         `json:"sandbox_level"`
	NetworkAllowed  bool                 `json:"network_allowed"`
	ReadablePaths   []string             `json:"readable_paths,omitempty"`
	WritablePaths   []string             `json:"writable_paths,omitempty"`
	DeniedPaths     []string             `json:"denied_paths,omitempty"`
	AllowedCommands []string             `json:"allowed_commands,omitempty"`
	DeniedCommands  []string             `json:"denied_commands,omitempty"`
	MaxFileSize     int64                `json:"max_file_size"`
	Timeout         int64                `json:"timeout"`
	PackageManagers []PackageManager     `json:"package_managers,omitempty"`
	Commands        []EnvironmentCommand `json:"commands,omitempty"`
	IsActive        bool                 `json:"is_active"`
	CreatedAt       time.Time            `json:"created_at"`
	UpdatedAt       time.Time            `json:"updated_at"`
}

// SessionService 会话服务接口
type SessionService interface {
	Create(ctx context.Context, parentSessionID *string, title string) (*Session, error)
	Get(ctx context.Context, id string) (*Session, error)
	List(ctx context.Context) ([]Session, error)
	Save(ctx context.Context, session *Session) error
	Delete(ctx context.Context, id string) error
}

// ============================================================================
// Tool 接口 — 工具系统的核心契约
// 从 tools 包提升到 types 包，使上层包无需依赖 tools 包即可引用 Tool 接口
// ============================================================================

// ToolInfo 工具定义信息
type ToolInfo struct {
	Name              string
	Description       string
	Parameters        []schema.Field
	IsReadOnly        bool
	IsConcurrencySafe bool
}

// Tool 工具接口 — 所有工具必须实现此接口
type Tool interface {
	// Info 返回工具定义
	Info() ToolInfo

	// ValidateInput 验证输入参数
	ValidateInput(input map[string]any) error

	// CheckPermissions 检查执行权限
	CheckPermissions(input map[string]any, ctx ToolContext) PermissionDecision

	// Execute 执行工具逻辑
	Execute(ctx context.Context, input map[string]any, toolCtx ToolContext) (ToolResult, error)
}
