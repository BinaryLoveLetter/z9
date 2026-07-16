package harness

import (
	"context"
	"strings"
	"sync"
	"time"

	"github.com/alaric-ai/alaric/internal/config"
	"github.com/alaric-ai/alaric/internal/db"
	"github.com/alaric-ai/alaric/internal/executor"
	"github.com/alaric-ai/alaric/internal/tools"
	"github.com/alaric-ai/alaric/internal/types"
)

// ============================================================================
// Harness — Agent 编排循环
// 参考: Claude Code queryLoop + Codex ThreadManager + Harness 模式
// 核心能力: State 跨轮次传递 + 恢复路径 + Token Budget + 工具摘要
// ============================================================================

// State 编排状态（跨轮次持久化）
// 参考: Claude Code queryLoop State 结构体
type State struct {
	Messages     []types.Message
	SystemPrompt string
	ToolContext  types.ToolContext
	Tools        []tools.Tool
	Provider     LLMProvider

	// 压缩追踪
	AutoCompactTracking CompactTracking

	// 恢复计数器
	MaxOutputTokensRecoveryCount int
	HasAttemptedReactiveCompact  bool
	MaxOutputTokensOverride      int64

	// 工具摘要
	PendingToolSummary string

	// 任务追踪
	TaskTracker TaskTracker

	// Prompt Caching: 前 N 条消息永不修改，保证多模型缓存命中
	PrefixLockCount int

	// 流控制
	TurnCount           int
	MaxTurns            int
	MaxToolCallsPerTurn int
	Transition          Transition

	// Session 持久化
	SessionID        string
	ThreadID         string
	DB               *db.DB
	eventRecorder    SessionEventRecorder
	LastPersistedIdx int

	// 对话记忆：跨会话传递的关键发现
	SessionMemory []string

	// TDD 自动修复循环
	TDDLoop TDDLoop
	// 事务性编辑
	Transaction           Transaction
	WorkingDir            string
	MutatingToolCallCount int

	// Circuit breaker: stop after N consecutive failures to avoid runaway retry loops
	ConsecutiveFailures        int
	DesktopConsecutiveFailures int

	// 5-Layer context shaping config
	CompactionCfg config.CompactionConfig

	// External context providers (set by app layer)
	GoalContextProvider  func() string // returns active goal context
	AgentContextProvider func() string // returns completed agent results
}

const maxConsecutiveFailures = 3

const maxDesktopConsecutiveFailures = 2

// SessionEventRecorder persists append-only session runtime events.
type SessionEventRecorder interface {
	AppendSessionEvent(event *types.SessionEvent) (int64, error)
}

// Transaction 事务性编辑：写操作前 git stash，失败自动回滚
type Transaction struct {
	Active   bool
	StashRef string
}

// Transition 状态转换标记
type Transition string

const (
	TransitionContinue            Transition = "continue"
	TransitionComplete            Transition = "complete"
	TransitionAborted             Transition = "aborted"
	TransitionTokenBudgetExceeded Transition = "token_budget_exceeded" // #nosec G101 -- token here means model token budget, not a credential.
	TransitionMaxTurns            Transition = "max_turns"
	TransitionError               Transition = "error"
)

// LLMProvider LLM 提供商接口
type LLMProvider interface {
	StreamResponse(ctx context.Context, messages []types.Message, systemPrompt string, tls []tools.ToolDef) <-chan types.ProviderEvent
	Model() types.Model
	SetMaxTokens(n int64)
}

// Harness 编排引擎
type Harness struct {
	mu       sync.Mutex
	state    *State
	executor *executor.StreamingExecutor

	researchObservationBudget researchObservationBudgetState

	// 中止信号
	abortChan chan struct{}
	aborted   bool

	// 事件流
	eventCh  chan Event
	runStats RunStats

	// 模型路由: 简单任务用便宜 executor
	executorProvider LLMProvider
}

// RunStats 是最近一次 Run 调用的权威运行统计，不依赖可能丢弃的事件通道。
type RunStats struct {
	Transition    Transition    `json:"transition"`
	TurnCount     uint32        `json:"turn_count"`
	ToolCallCount uint32        `json:"tool_call_count"`
	InputTokens   int64         `json:"input_tokens"`
	OutputTokens  int64         `json:"output_tokens"`
	Elapsed       time.Duration `json:"elapsed"`
}

// routeForTask selects the right provider based on task complexity.
func (h *Harness) routeForTask(messages []types.Message) LLMProvider {
	if h.executorProvider == nil {
		return h.state.Provider
	}
	if messagesContainImages(messages) {
		if providerSupportsImages(h.state.Provider) {
			return h.state.Provider
		}
		if providerSupportsImages(h.executorProvider) {
			return h.executorProvider
		}
		return h.state.Provider
	}
	if text := latestUserText(messages); text != "" {
		lower := strings.ToLower(text)
		if strings.Contains(lower, "refactor") ||
			strings.Contains(lower, "review") ||
			strings.Contains(lower, "debug") ||
			strings.Contains(lower, "analyze") ||
			strings.Contains(lower, "explain") ||
			strings.Contains(lower, "design") ||
			strings.Contains(lower, "architecture") ||
			len(text) > 200 {
			return h.state.Provider
		}
		return h.executorProvider
	}
	// Simple task detection: short message, basic keywords
	for _, m := range messages {
		if m.Role != types.RoleUser {
			continue
		}
		for _, p := range m.Parts {
			if tc, ok := p.(types.TextContent); ok {
				lower := strings.ToLower(tc.Text)
				// Complex tasks → use default provider (planner)
				if strings.Contains(lower, "refactor") ||
					strings.Contains(lower, "review") ||
					strings.Contains(lower, "debug") ||
					strings.Contains(lower, "analyze") ||
					strings.Contains(lower, "explain") ||
					strings.Contains(lower, "design") ||
					strings.Contains(lower, "architecture") ||
					len(tc.Text) > 200 {
					return h.state.Provider
				}
				// Simple tasks → use executor
				return h.executorProvider
			}
		}
	}
	return h.state.Provider
}

func messagesContainImages(messages []types.Message) bool {
	for _, msg := range messages {
		for _, part := range msg.Parts {
			if _, ok := part.(types.ImageURLContent); ok {
				return true
			}
		}
	}
	return false
}

func providerSupportsImages(provider LLMProvider) bool {
	if provider == nil {
		return false
	}
	return provider.Model().SupportsAttachments
}

func latestUserText(messages []types.Message) string {
	for i := len(messages) - 1; i >= 0; i-- {
		if messages[i].Role != types.RoleUser {
			continue
		}
		for j := len(messages[i].Parts) - 1; j >= 0; j-- {
			if tc, ok := messages[i].Parts[j].(types.TextContent); ok {
				return tc.Text
			}
		}
	}
	return ""
}

// Option 编排引擎可选配置
type Option func(*Harness)

// WithThreadID 设置 Agent 线程 ID
func WithThreadID(threadID string) Option {
	if threadID == "" {
		threadID = "main"
	}
	return func(h *Harness) {
		h.state.ThreadID = threadID
	}
}

// WithWorkingDir sets the working directory for the harness.
// When set, memory files (ALARIC.md, MEMORY.md), git stash transactions,
// and auto-skill extraction become active.
func WithWorkingDir(dir string) Option {
	return func(h *Harness) {
		h.state.WorkingDir = dir
	}
}

// WithRouter sets a cheaper executor provider for simple tasks.
func WithRouter(executor LLMProvider) Option {
	return func(h *Harness) {
		h.executorProvider = executor
	}
}

// WithMaxTurns 覆盖最大轮次
func WithMaxTurns(n int) Option {
	return func(h *Harness) {
		if n > 0 {
			h.state.MaxTurns = n
		}
	}
}

// New 创建编排引擎
func New(provider LLMProvider, systemPrompt string, tls []tools.Tool, database *db.DB, sessionID string, maxTurns, maxToolCallsPerTurn int, permMode types.PermissionMode, permChecker types.PermissionChecker, opts ...Option) *Harness {
	if maxTurns <= 0 {
		maxTurns = 50
	}
	if maxToolCallsPerTurn <= 0 {
		maxToolCallsPerTurn = 8
	}
	if permMode == "" {
		permMode = types.ModeAcceptEdits
	}
	h := &Harness{
		state: &State{
			SystemPrompt:        systemPrompt,
			Tools:               tls,
			Provider:            provider,
			MaxTurns:            maxTurns,
			MaxToolCallsPerTurn: maxToolCallsPerTurn,
			Transition:          TransitionContinue,
			SessionID:           sessionID,
			ThreadID:            "main",
			eventRecorder:       dbIfNotNil(database),
			DB:                  database,
			ToolContext: types.ToolContext{
				Permissions: &types.PermissionContext{Mode: permMode},
				PermChecker: permChecker,
			},
			TaskTracker: TaskTracker{Enabled: true},
			AutoCompactTracking: CompactTracking{
				Enabled:     true,
				TokenBudget: provider.Model().ContextWindow,
				TaskBudget:  10,
			},
			CompactionCfg: config.DefaultCompactionConfig(),
		},
		executor:  executor.NewStreamingExecutor(),
		abortChan: make(chan struct{}),
		eventCh:   make(chan Event, 100),
	}
	for _, opt := range opts {
		opt(h)
	}
	return h
}
