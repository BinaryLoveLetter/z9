package harness

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/alaric-ai/alaric/internal/config"
	"github.com/alaric-ai/alaric/internal/db"
	"github.com/alaric-ai/alaric/internal/executor"
	"github.com/alaric-ai/alaric/internal/tools"
	"github.com/alaric-ai/alaric/internal/types"
	"github.com/alaric-ai/alaric/internal/vault"
	"github.com/google/uuid"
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
	MaxOutputTokensOverride      int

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
	Transaction Transaction
	WorkingDir  string

	// Circuit breaker: stop after N consecutive failures to avoid runaway retry loops
	ConsecutiveFailures int

	// 5-Layer context shaping config
	CompactionCfg config.CompactionConfig

	// External context providers (set by app layer)
	GoalContextProvider  func() string // returns active goal context
	AgentContextProvider func() string // returns completed agent results
}

const maxConsecutiveFailures = 3

// SessionEventRecorder persists append-only session runtime events.
type SessionEventRecorder interface {
	AppendSessionEvent(event *types.SessionEvent) (int64, error)
}

// TaskTracker 内部任务追踪
// 参考: Claude Code 内部 TODO 系统
type TaskTracker struct {
	Tasks   []TrackedTask
	Enabled bool
}

// TrackedTask 追踪中的任务
type TrackedTask struct {
	ID     string
	Title  string
	Status string // pending / in_progress / completed / failed
}

// UpdateFromMessages 从最近的 assistant 消息中提取任务更新
func (tt *TaskTracker) UpdateFromMessages(msgs []types.Message) {
	if !tt.Enabled {
		return
	}
	// 扫描最近的消息，查找任务模式
	for i := len(msgs) - 1; i >= 0 && i >= len(msgs)-3; i-- {
		for _, part := range msgs[i].Parts {
			if text, ok := part.(types.TextContent); ok {
				tt.parseTaskLines(text.Text)
			}
		}
	}
}

func (tt *TaskTracker) parseTaskLines(text string) {
	lines := strings.Split(text, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		// 匹配 "- [x] 任务描述" (完成) 或 "- [ ] 任务描述" (待办)
		if strings.HasPrefix(line, "- [x]") || strings.HasPrefix(line, "- [X]") {
			title := strings.TrimSpace(line[5:])
			if title != "" {
				tt.upsert(title, "completed")
			}
		} else if strings.HasPrefix(line, "- [ ]") {
			title := strings.TrimSpace(line[5:])
			if title != "" {
				tt.upsert(title, "pending")
			}
		} else if strings.HasPrefix(line, "- [-]") {
			title := strings.TrimSpace(line[5:])
			if title != "" {
				tt.upsert(title, "in_progress")
			}
		}
	}
}

func (tt *TaskTracker) upsert(title, status string) {
	for i, t := range tt.Tasks {
		if t.Title == title {
			tt.Tasks[i].Status = status
			return
		}
	}
	tt.Tasks = append(tt.Tasks, TrackedTask{
		ID:     fmt.Sprintf("task-%d", len(tt.Tasks)+1),
		Title:  title,
		Status: status,
	})
}

// Summary 生成当前任务状态的文本摘要
func (tt *TaskTracker) Summary() string {
	if len(tt.Tasks) == 0 {
		return ""
	}
	var pending, inProgress, completed int
	for _, t := range tt.Tasks {
		switch t.Status {
		case "pending":
			pending++
		case "in_progress":
			inProgress++
		case "completed":
			completed++
		}
	}
	summary := fmt.Sprintf("任务追踪: %d 待办 / %d 进行中 / %d 已完成\n", pending, inProgress, completed)
	for _, t := range tt.Tasks {
		icon := "○"
		switch t.Status {
		case "completed":
			icon = "✓"
		case "in_progress":
			icon = "●"
		case "failed":
			icon = "✗"
		}
		summary += fmt.Sprintf("  %s %s\n", icon, t.Title)
	}
	return summary
}

// TDDLoop TDD 自动修复循环
// 检测测试失败/build错误 → 通知模型 → 模型修复 → 重试 → 循环直到通过
type TDDLoop struct {
	Active      bool
	Mode        string // "test" or "build"
	MaxRetries  int    // 默认 3
	RetryCount  int
	LastTestCmd string   // 最后一次执行的命令
	FailedTests []string // 失败的测试/错误列表
	ErrorOutput string   // 最后一次失败的详细输出
}

// Reset 重置 TDD 循环状态
func (t *TDDLoop) Reset() {
	t.Active = false
	t.Mode = ""
	t.RetryCount = 0
	t.LastTestCmd = ""
	t.FailedTests = nil
	t.ErrorOutput = ""
}

// Transaction 事务性编辑：写操作前 git stash，失败自动回滚
type Transaction struct {
	Active   bool
	StashRef string
}

// CompactTracking 自动压缩追踪
// 参考: Claude Code AutoCompactTracking + Codex compact.rs
type CompactTracking struct {
	Enabled       bool
	TokenBudget   int64
	TaskBudget    int
	CompactCount  int
	LastCompactAt time.Time
}

// Transition 状态转换标记
type Transition string

const (
	TransitionContinue            Transition = "continue"
	TransitionComplete            Transition = "complete"
	TransitionAborted             Transition = "aborted"
	TransitionTokenBudgetExceeded Transition = "token_budget_exceeded"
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

	// 中止信号
	abortChan chan struct{}
	aborted   bool

	// 事件流
	eventCh chan Event

	// 模型路由: 简单任务用便宜 executor
	executorProvider LLMProvider
}

// routeForTask selects the right provider based on task complexity.
func (h *Harness) routeForTask(messages []types.Message) LLMProvider {
	if h.executorProvider == nil {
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

// Event 编排事件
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

type Event struct {
	Type EventType
	Data any
}

// ToolCallData 工具调用事件数据
type ToolCallData struct {
	ID     string
	Name   string
	Input  map[string]any
	Status string // "running" | "done" | "error"
}

// ToolResultData 工具结果事件数据
type ToolResultData struct {
	CallID  string
	Name    string
	Content string
	IsError bool
	File    string // 关联文件路径
}

// UsageData Token 用量事件数据
type UsageData struct {
	InputTokens  int64
	OutputTokens int64
}

// EventType 编排事件类型
type EventType string

const (
	EventTurnStarted    EventType = "turn_started"
	EventTurnComplete             = "turn_complete"
	EventToolCall                 = "tool_call"
	EventToolResult               = "tool_result"
	EventError                    = "error"
	EventCompact                  = "compact"
	EventBudgetExceeded           = "budget_exceeded"
	EventContentDelta             = "content_delta"
	EventContentDone              = "content_done"
	EventThinking                 = "thinking"
	EventUsage                    = "usage"
)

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

// ============================================================================
// Run — 主编排循环
// ============================================================================

// Run 启动编排循环
func (h *Harness) Run(ctx context.Context, messages []types.Message) ([]types.Message, error) {
	h.mu.Lock()
	appended := h.appendMessagesLocked(messages)
	if len(messages) > 0 && h.state.Transition != TransitionContinue {
		h.state.Transition = TransitionContinue
	}
	h.mu.Unlock()
	h.recordMessages(types.SessionEventUserMessage, appended)

	// 入口处检查 context 是否已取消
	if err := ctx.Err(); err != nil {
		h.state.Transition = TransitionAborted
		return h.copyMessages(), err
	}

	for {
		h.mu.Lock()
		transition := h.state.Transition
		h.mu.Unlock()
		if transition != TransitionContinue {
			break
		}

		select {
		case <-ctx.Done():
			h.mu.Lock()
			h.state.Transition = TransitionAborted
			msgs := h.copyMessages()
			turnCount := h.state.TurnCount
			h.mu.Unlock()
			h.persistMessages()
			h.recordSessionEvent(types.SessionEventSessionStatus, map[string]any{
				"status":        string(TransitionAborted),
				"reason":        ctx.Err().Error(),
				"turn_count":    turnCount,
				"message_count": len(msgs),
				"needs_review":  true,
			})
			return msgs, ctx.Err()
		case <-h.abortChan:
			h.mu.Lock()
			h.state.Transition = TransitionAborted
			msgs := h.copyMessages()
			turnCount := h.state.TurnCount
			h.mu.Unlock()
			h.persistMessages()
			h.recordSessionEvent(types.SessionEventSessionStatus, map[string]any{
				"status":        string(TransitionAborted),
				"reason":        "aborted",
				"turn_count":    turnCount,
				"message_count": len(msgs),
				"needs_review":  true,
			})
			return msgs, fmt.Errorf("aborted")
		default:
		}

		if err := h.runTurn(ctx); err != nil {
			if recoveryErr := h.attemptRecovery(ctx, err); recoveryErr != nil {
				h.mu.Lock()
				h.state.ConsecutiveFailures++
				failures := h.state.ConsecutiveFailures
				h.mu.Unlock()

				// Circuit breaker: stop after N consecutive unrecoverable failures
				if failures >= maxConsecutiveFailures {
					h.mu.Lock()
					h.state.Transition = TransitionError
					msgs := h.copyMessages()
					turnCount := h.state.TurnCount
					h.mu.Unlock()
					h.persistMessages()
					h.recordSessionEvent(types.SessionEventError, map[string]any{
						"error":                sanitizeEventString(recoveryErr.Error()),
						"original_error":       sanitizeEventString(err.Error()),
						"turn_count":           turnCount,
						"message_count":        len(msgs),
						"circuit_breaker":      true,
						"consecutive_failures": failures,
					})
					return msgs, fmt.Errorf("circuit breaker: %d consecutive failures, last error: %w", failures, recoveryErr)
				}
				// Under threshold: report error and stop (don't continue looping)
				h.mu.Lock()
				h.state.Transition = TransitionError
				msgs := h.copyMessages()
				turnCount := h.state.TurnCount
				h.mu.Unlock()
				h.persistMessages()
				h.recordSessionEvent(types.SessionEventError, map[string]any{
					"error":          sanitizeEventString(recoveryErr.Error()),
					"original_error": sanitizeEventString(err.Error()),
					"turn_count":     turnCount,
					"message_count":  len(msgs),
					"needs_review":   true,
				})
				return msgs, fmt.Errorf("unrecoverable error: %w", recoveryErr)
			}
			continue
		}

		// Reset circuit breaker on successful turn
		h.mu.Lock()
		h.state.ConsecutiveFailures = 0
		h.mu.Unlock()

		h.persistMessages()
	}

	h.extractSessionMemory()
	h.extractSkill()
	h.mu.Lock()
	msgs := h.copyMessages()
	h.mu.Unlock()
	return msgs, nil
}

// loadMemories 从 DB 和文件加载历史记忆。
// 优先级: DB 中的 SessionEventMemory > MEMORY.md 文件 > ALARIC.md 文件
func (h *Harness) loadMemories() {
	h.loadMemoriesFromDB()
	h.loadFileMemories()
}

// loadAGENTSMD walks from the working directory up, collecting AGENTS.md files.
// Files are accumulated root-first (most general → most specific).
func (h *Harness) loadAGENTSMD() {
	if h.state.WorkingDir == "" {
		return
	}
	var files []string
	dir := h.state.WorkingDir
	for {
		md := filepath.Join(dir, "AGENTS.md")
		if _, err := os.Stat(md); err == nil {
			files = append(files, md)
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	// Inject root → leaf order
	for i := len(files) - 1; i >= 0; i-- {
		data, err := os.ReadFile(files[i])
		if err == nil && len(data) > 0 {
			h.state.SessionMemory = append(h.state.SessionMemory,
				fmt.Sprintf("[AGENTS.md:%s] %s", files[i], string(data)))
		}
	}
}

// loadFileMemories 读取 ALARIC.md（项目根目录）和 MEMORY.md（数据目录）作为记忆。
func (h *Harness) loadFileMemories() {
	if h.state.WorkingDir == "" {
		return
	}
	h.loadAGENTSMD()
	// 1. 读取项目根目录 ALARIC.md (类似 Claude Code CLAUDE.md)
	alaricMD := filepath.Join(h.state.WorkingDir, "ALARIC.md")
	if data, err := os.ReadFile(alaricMD); err == nil {
		h.state.SessionMemory = append(h.state.SessionMemory,
			"[ALARIC.md] "+string(data))
	}
	// 2. 读取 MEMORY.md (类似 Claude Code memory 文件)
	memoryDir := os.ExpandEnv("${HOME}/.alaric/projects")
	if memoryDir == "" || memoryDir == "/.alaric/projects" {
		memoryDir = filepath.Join(h.state.WorkingDir, ".alaric", "memory")
	}
	memoryMD := filepath.Join(memoryDir, "MEMORY.md")
	if data, err := os.ReadFile(memoryMD); err == nil {
		h.state.SessionMemory = append(h.state.SessionMemory,
			"[MEMORY.md] "+string(data))
	}
}

// loadMemoriesFromDB 从事件日志中加载历史会话记忆。
func (h *Harness) loadMemoriesFromDB() {
	if h.state.DB == nil || h.state.SessionID == "" {
		return
	}
	events, err := h.state.DB.ListSessionEvents(h.state.SessionID, types.SessionEventFilter{Limit: 100})
	if err != nil {
		return
	}
	for _, evt := range events {
		if evt.Type == types.SessionEventMemory {
			if data, ok := evt.Data.(map[string]any); ok {
				if mem, ok2 := data["memory"].(string); ok2 && mem != "" {
					h.state.SessionMemory = append(h.state.SessionMemory, mem)
				}
			}
		}
	}
}

// memoryKeywords for both Chinese and English extraction.
var memoryKeywords = []string{
	"总结", "建议", "完成", "修复", "发现", "关键", "结论",
	"IMPORTANT", "REMEMBER", "KEY", "NOTE", "SUMMARY", "CONCLUSION",
	"重要", "记住", "注意", "关键点",
}

// extractSessionMemory extracts cross-session key learnings and persists them.
func (h *Harness) extractSessionMemory() {
	if len(h.state.Messages) < 2 {
		return
	}
	nl := string([]byte{10})
	count := 0
	for i := len(h.state.Messages) - 1; i >= 0 && i >= len(h.state.Messages)-5; i-- {
		if h.state.Messages[i].Role != types.RoleAssistant {
			continue
		}
		for _, part := range h.state.Messages[i].Parts {
			if text, ok := part.(types.TextContent); ok && len(text.Text) > 100 {
				for _, line := range strings.Split(text.Text, nl) {
					line = strings.TrimSpace(line)
					if len(line) < 20 || len(line) > 300 {
						continue
					}
					lower := strings.ToLower(line)
					for _, kw := range memoryKeywords {
						if strings.Contains(lower, strings.ToLower(kw)) {
							h.state.SessionMemory = append(h.state.SessionMemory, line)
							h.recordSessionEvent(types.SessionEventMemory, map[string]any{
								"memory": line,
							})
							// Append to MEMORY.md file
							h.appendToMemoryFile(line)
							count++
							break
						}
					}
				}
			}
		}
	}
}

// extractSkill 检测复杂任务完成，自动创建可复用 Skill。
func (h *Harness) extractSkill() {
	if h.state.TurnCount < 3 || h.state.WorkingDir == "" {
		return
	}
	// Count tool calls in the last turn
	toolCount := 0
	for i := len(h.state.Messages) - 1; i >= 0 && i >= len(h.state.Messages)-5; i-- {
		for _, p := range h.state.Messages[i].Parts {
			if _, ok := p.(types.ToolCall); ok {
				toolCount++
			}
		}
	}
	if toolCount < 3 {
		return // Not complex enough
	}

	// Generate skill name from first user message
	var taskDesc string
	for _, m := range h.state.Messages {
		if m.Role == types.RoleUser {
			for _, p := range m.Parts {
				if tc, ok := p.(types.TextContent); ok {
					taskDesc = tc.Text
					break
				}
			}
			break
		}
	}
	if taskDesc == "" {
		return
	}

	// Create skill file
	skillDir := filepath.Join(h.state.WorkingDir, ".alaric", "skills", "auto")
	os.MkdirAll(skillDir, 0700)
	skillName := sanitizeSkillName(taskDesc)
	skillPath := filepath.Join(skillDir, skillName+".md")
	if _, err := os.Stat(skillPath); err == nil {
		return // Already exists
	}

	// Collect tool sequence
	var tools []string
	for _, m := range h.state.Messages {
		if m.Role == types.RoleAssistant {
			for _, p := range m.Parts {
				if tc, ok := p.(types.ToolCall); ok {
					tools = append(tools, tc.Name)
				}
			}
		}
	}

	content := fmt.Sprintf("# %s\n\n## Trigger\n%s\n\n## Tool Sequence\n", skillName, taskDesc)
	for i, t := range tools {
		content += fmt.Sprintf("%d. %s\n", i+1, t)
	}
	content += "\n## Auto-generated\nThis skill was auto-created by Alaric after a successful complex task.\n"
	os.WriteFile(skillPath, []byte(content), 0644)
}

func sanitizeSkillName(desc string) string {
	name := strings.ToLower(desc)
	name = strings.Map(func(r rune) rune {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' {
			return r
		}
		return '-'
	}, name)
	name = strings.Trim(name, "-")
	if len(name) > 40 {
		name = name[:40]
	}
	if name == "" {
		name = "auto-skill"
	}
	return name
}

// appendToMemoryFile 追加记忆到 MEMORY.md 文件。
func (h *Harness) appendToMemoryFile(line string) {
	memoryDir := os.ExpandEnv("${HOME}/.alaric/projects")
	if memoryDir == "" || memoryDir == "/.alaric/projects" {
		memoryDir = filepath.Join(h.state.WorkingDir, ".alaric", "memory")
	}
	os.MkdirAll(memoryDir, 0700)
	memoryPath := filepath.Join(memoryDir, "MEMORY.md")
	f, err := os.OpenFile(memoryPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return
	}
	defer f.Close()
	f.WriteString(fmt.Sprintf("- %s\n", line))
}

func (h *Harness) copyMessages() []types.Message {
	result := make([]types.Message, len(h.state.Messages))
	copy(result, h.state.Messages)
	return result
}

func (h *Harness) appendMessagesLocked(messages []types.Message) []types.Message {
	if len(messages) == 0 {
		return nil
	}

	copied := make([]types.Message, len(messages))
	copy(copied, messages)
	for i := range copied {
		ensureMessageIdentity(&copied[i])
	}

	if len(h.state.Messages) == 0 {
		h.state.Messages = copied
		return copied
	}
	h.state.Messages = append(h.state.Messages, copied...)

	// 第一次用户+助手对完成后，锁定前缀（保证缓存命中）
	if h.state.PrefixLockCount == 0 {
		userCount := 0
		assistantCount := 0
		for _, m := range h.state.Messages {
			if m.Role == types.RoleUser {
				userCount++
			} else if m.Role == types.RoleAssistant {
				assistantCount++
			}
		}
		if userCount >= 1 && assistantCount >= 1 {
			// 找到第一个助手消息的位置作为锁边界
			for i, m := range h.state.Messages {
				if m.Role == types.RoleAssistant {
					h.state.PrefixLockCount = i + 1
					break
				}
			}
		}
	}
	return copied
}

func ensureMessageIdentity(msg *types.Message) {
	now := time.Now()
	if msg.ID == "" {
		msg.ID = uuid.NewString()
	}
	if msg.CreatedAt.IsZero() {
		msg.CreatedAt = now
	}
	if msg.UpdatedAt.IsZero() {
		msg.UpdatedAt = now
	}
}

// persistMessages 将当前消息持久化到数据库
func (h *Harness) persistMessages() {
	if h.state.DB == nil || h.state.SessionID == "" {
		return
	}

	h.mu.Lock()
	for i := range h.state.Messages {
		ensureMessageIdentity(&h.state.Messages[i])
	}
	msgs := h.copyMessages()
	sessionID := h.state.SessionID
	h.mu.Unlock()

	for _, msg := range msgs {
		if msg.SessionID == "" {
			msg.SessionID = sessionID
		}
		if err := h.state.DB.SaveMessage(&msg); err != nil {
			log.Printf("[harness] persist message %s failed: %v", msg.ID, err)
		}
	}

	promptTokens := int64(0)
	completionTokens := int64(0)
	for _, msg := range msgs {
		for _, part := range msg.Parts {
			if text, ok := part.(types.TextContent); ok {
				if msg.Role == types.RoleAssistant {
					completionTokens += estimateTextTokens(text.Text)
				} else {
					promptTokens += estimateTextTokens(text.Text)
				}
			}
		}
	}
	h.state.DB.Conn().Exec(
		"UPDATE sessions SET prompt_tokens=?, completion_tokens=?, message_count=(SELECT COUNT(*) FROM messages WHERE session_id=?), updated_at=strftime('%s', 'now') WHERE id=?",
		promptTokens, completionTokens, sessionID, sessionID)
}

// ============================================================================
// runTurn — 执行一个完整的 Turn
// ============================================================================

func (h *Harness) runTurn(ctx context.Context) error {
	h.mu.Lock()
	if h.state.TurnCount >= h.state.MaxTurns {
		h.state.Transition = TransitionMaxTurns
		h.mu.Unlock()
		return nil
	}

	// Per-turn recovery budget reset
	h.state.HasAttemptedReactiveCompact = false
	h.state.MaxOutputTokensRecoveryCount = 0

	if h.state.AutoCompactTracking.Enabled {
		if exceeded := h.checkTokenBudget(); exceeded {
			h.state.Transition = TransitionTokenBudgetExceeded
			h.mu.Unlock()
			h.emitEvent(EventBudgetExceeded, nil)
			return fmt.Errorf("token budget exceeded")
		}
	}

	h.state.TurnCount++
	h.mu.Unlock()
	h.emitEvent(EventTurnStarted, h.state.TurnCount)

	if h.state.PendingToolSummary != "" {
		summaryMsg := types.Message{
			Role: types.RoleUser,
			Parts: []types.ContentPart{
				types.TextContent{Text: "[Tool Use Summary]\n" + h.state.PendingToolSummary},
			},
		}
		ensureMessageIdentity(&summaryMsg)
		h.mu.Lock()
		h.state.Messages = append(h.state.Messages, summaryMsg)
		h.state.PendingToolSummary = ""
		h.mu.Unlock()
	}

	// Inject goal context (every turn if available)
	if h.state.GoalContextProvider != nil {
		if goalCtx := h.state.GoalContextProvider(); goalCtx != "" {
			goalMsg := types.Message{Role: types.RoleSystem, Parts: []types.ContentPart{types.TextContent{Text: "[Current Goals]\n" + goalCtx}}}
			ensureMessageIdentity(&goalMsg)
			h.mu.Lock()
			h.state.Messages = append(h.state.Messages, goalMsg)
			h.mu.Unlock()
		}
	}

	// Inject completed agent results (every 3 turns)
	if h.state.TurnCount%3 == 0 {
		provider := h.state.AgentContextProvider
		if provider == nil {
			provider = h.defaultAgentContextProvider
		}
		if agentCtx := provider(); agentCtx != "" {
			agentMsg := types.Message{Role: types.RoleSystem, Parts: []types.ContentPart{types.TextContent{Text: "[Agent Results]\n" + agentCtx}}}
			ensureMessageIdentity(&agentMsg)
			h.mu.Lock()
			h.state.Messages = append(h.state.Messages, agentMsg)
			h.mu.Unlock()
		}
	}

	// 每 3 轮注入一次任务追踪状态
	if h.state.TaskTracker.Enabled && h.state.TurnCount%3 == 0 {
		if taskSummary := h.state.TaskTracker.Summary(); taskSummary != "" {
			taskMsg := types.Message{
				Role: types.RoleUser,
				Parts: []types.ContentPart{
					types.TextContent{Text: "[Task Tracker]\n" + taskSummary + "\n继续推进未完成的任务。"},
				},
			}
			ensureMessageIdentity(&taskMsg)
			h.mu.Lock()
			h.state.Messages = append(h.state.Messages, taskMsg)
			h.mu.Unlock()
		}
	}

	// TDD/Build 修复模式：注入失败详情和修复指令
	h.mu.Lock()
	tddActive := h.state.TDDLoop.Active
	tddRetry := h.state.TDDLoop.RetryCount
	tddMax := h.state.TDDLoop.MaxRetries
	tddMode := h.state.TDDLoop.Mode
	tddErrOut := h.state.TDDLoop.ErrorOutput
	tddFailed := make([]string, len(h.state.TDDLoop.FailedTests))
	copy(tddFailed, h.state.TDDLoop.FailedTests)
	h.mu.Unlock()

	if tddActive && tddRetry <= tddMax {
		var tddPrompt string
		if tddMode == "build" {
			tddPrompt = fmt.Sprintf("[Build Fix Mode] 第 %d/%d 次修复\n编译错误:\n%s\n请分析错误原因并修复代码。只修改必要的文件。",
				tddRetry, tddMax, tddErrOut)
		} else {
			tddPrompt = fmt.Sprintf("[TDD Fix Mode] 第 %d/%d 次修复\n以下测试失败:\n",
				tddRetry, tddMax)
			for _, ft := range tddFailed {
				tddPrompt += ft + "\n"
			}
			if tddErrOut != "" {
				out := tddErrOut
				if len(out) > 1500 {
					out = out[:1500] + "...(truncated)"
				}
				tddPrompt += "\n详细输出:\n" + out + "\n"
			}
			tddPrompt += "\n请分析失败原因并修复代码。只修改必要的文件。"
		}
		tddMsg := types.Message{Role: types.RoleUser, Parts: []types.ContentPart{types.TextContent{Text: tddPrompt}}}
		ensureMessageIdentity(&tddMsg)
		h.mu.Lock()
		h.state.Messages = append(h.state.Messages, tddMsg)
		h.mu.Unlock()
	}
	// Inject session memory + chronicle context (System role, every 5 turns)
	h.injectMemoryContext()

	// 4. 构建工具定义列表（智能分发：长对话时只发送最近使用的工具 + 核心工具）
	toolDefs := h.buildToolDefs()

	// 5. 5-Layer Context Shaping (cheapest first)
	h.mu.Lock()
	currentMsgs := h.copyMessages()
	cfg := h.state.CompactionCfg
	h.mu.Unlock()

	currentMsgs = h.applyBudgetReduction(currentMsgs, cfg) // L1: cap per-message size
	currentMsgs = h.applySnip(currentMsgs, cfg)            // L2: trim oldest messages
	currentMsgs = h.applyMicrocompact(currentMsgs, cfg)    // L3: condense tool results
	currentMsgs = h.applyContextCollapse(currentMsgs, cfg) // L4: virtual projection

	provider := h.routeForTask(currentMsgs)
	eventCh := provider.StreamResponse(ctx, currentMsgs, h.state.SystemPrompt, toolDefs)

	// 6. 流式处理事件
	assistantMsg, toolCalls, err := h.processStream(ctx, eventCh)
	if err != nil {
		return fmt.Errorf("stream processing error: %w", err)
	}

	// 7. 追加 assistant 消息
	h.mu.Lock()
	ensureMessageIdentity(&assistantMsg)
	h.state.Messages = append(h.state.Messages, assistantMsg)
	// 更新任务追踪
	h.state.TaskTracker.UpdateFromMessages([]types.Message{assistantMsg})
	h.mu.Unlock()
	h.recordMessages(types.SessionEventAgentMessage, []types.Message{assistantMsg})

	// 8. 处理工具调用
	if len(toolCalls) > 0 {
		return h.processToolCalls(ctx, toolCalls)
	}

	// 9. Turn 成功完成
	h.mu.Lock()
	h.state.Transition = TransitionComplete
	h.mu.Unlock()
	h.emitEvent(EventTurnComplete, nil)
	h.recordSessionEvent(types.SessionEventSessionStatus, map[string]any{"status": string(TransitionComplete), "turn": h.state.TurnCount})
	return nil
}

// ============================================================================
// processStream — 处理 LLM 流式响应
// ============================================================================

func (h *Harness) processStream(ctx context.Context, eventCh <-chan types.ProviderEvent) (types.Message, []types.ToolCall, error) {
	msg := types.Message{
		Role: types.RoleAssistant,
	}
	var toolCalls []types.ToolCall
	var textBuf string
	var reasoningBuf string
	var totalUsage types.TokenUsage
	textFinalized := false

	for event := range eventCh {
		select {
		case <-ctx.Done():
			return msg, toolCalls, ctx.Err()
		default:
		}

		switch event.Type {
		case types.EventContentDelta:
			textBuf += event.Delta
			h.emitEvent(EventContentDelta, event.Delta)

		case types.EventContentStop:
			if textBuf != "" && !textFinalized {
				msg.Parts = append(msg.Parts, types.TextContent{Text: textBuf})
				textFinalized = true
			}
			if reasoningBuf != "" {
				msg.Parts = append(msg.Parts, types.ReasoningContent{Content: reasoningBuf})
				reasoningBuf = ""
			}
			h.emitEvent(EventContentDone, textBuf)

		case types.EventThinkingDelta:
			reasoningBuf += event.Delta
			h.emitEvent(EventThinking, event.Delta)

		case types.EventToolUseStart:
			if event.Tool != nil {
				toolCalls = append(toolCalls, *event.Tool)
			}

		case types.EventComplete:
			if event.Usage != nil {
				totalUsage = *event.Usage
				h.emitEvent(EventUsage, UsageData{
					InputTokens:  totalUsage.InputTokens,
					OutputTokens: totalUsage.OutputTokens,
				})
				h.recordSessionEvent(types.SessionEventUsage, map[string]any{
					"input_tokens":  totalUsage.InputTokens,
					"output_tokens": totalUsage.OutputTokens,
				})
				// Record cost to usage_logs
				if h.state.DB != nil && h.state.SessionID != "" {
					modelName := string(h.state.Provider.Model().ID)
					cost := h.state.Provider.Model().CostInDollars(totalUsage)
					go h.state.DB.RecordUsage(h.state.SessionID, modelName,
						totalUsage.InputTokens, totalUsage.OutputTokens,
						totalUsage.CacheReadTokens, totalUsage.CacheCreationTokens, cost)
				}
			}
			if textBuf != "" && !textFinalized {
				msg.Parts = append(msg.Parts, types.TextContent{Text: textBuf})
				textFinalized = true
				h.emitEvent(EventContentDone, textBuf)
			}
			finish := types.Finish{
				Reason:       "stop",
				InputTokens:  totalUsage.InputTokens,
				OutputTokens: totalUsage.OutputTokens,
			}
			msg.Parts = append(msg.Parts, finish)

			for _, tc := range toolCalls {
				msg.Parts = append(msg.Parts, tc)
			}
			return msg, toolCalls, nil

		case types.EventError:
			return msg, toolCalls, event.Error
		}
	}

	if textBuf != "" && !textFinalized {
		msg.Parts = append(msg.Parts, types.TextContent{Text: textBuf})
	}

	return msg, toolCalls, nil
}

// ============================================================================
// processToolCalls — 处理工具调用
// ============================================================================

func (h *Harness) processToolCalls(ctx context.Context, toolCalls []types.ToolCall) error {
	toolMap := make(map[string]tools.Tool)
	for _, t := range h.state.Tools {
		toolMap[t.Info().Name] = t
	}

	// 事务性编辑：写操作前创建 git stash checkpoint
	hasWriteOps := false
	for _, call := range toolCalls {
		if call.Name == "write" || call.Name == "edit" || call.Name == "patch" || call.Name == "bash" {
			hasWriteOps = true
			break
		}
	}
	if hasWriteOps {
		h.startTransaction()
	}

	// 依赖分析：按文件路径分组，同一文件的读必须在写之前
	groups := groupToolCallsByDependency(toolCalls, toolMap)
	var allResults map[string]*executor.ToolTaskResult

	for _, group := range groups {
		for _, call := range group {
			tool, ok := toolMap[call.Name]
			if !ok {
				errMsg := types.Message{
					Role: types.RoleTool,
					Parts: []types.ContentPart{
						types.ToolResult{
							ToolCallID: call.ID,
							Content:    fmt.Sprintf("Error: Unknown tool '%s'", call.Name),
							IsError:    true,
						},
					},
				}
				ensureMessageIdentity(&errMsg)
				h.mu.Lock()
				h.state.Messages = append(h.state.Messages, errMsg)
				h.mu.Unlock()
				continue
			}

			input, err := executor.ParseToolInput(call)
			if err != nil {
				msg := types.Message{
					Role: types.RoleTool,
					Parts: []types.ContentPart{
						types.ToolResult{ToolCallID: call.ID, Content: err.Error(), IsError: true},
					},
				}
				ensureMessageIdentity(&msg)
				h.mu.Lock()
				h.state.Messages = append(h.state.Messages, msg)
				h.mu.Unlock()
				continue
			}

			task := executor.ToolTask{
				Call:    call,
				Tool:    tool,
				Input:   input,
				Context: h.state.ToolContext,
			}
			h.executor.QueueTask(ctx, task)
			h.emitEvent(EventToolCall, ToolCallData{
				ID:     call.ID,
				Name:   call.Name,
				Input:  input,
				Status: "running",
			})
			h.recordSessionEvent(types.SessionEventAgentToolUse, map[string]any{
				"call_id": call.ID,
				"name":    call.Name,
				"input":   sanitizeEventData(input),
				"status":  "running",
			})
		}
		// 等待当前组完成后再执行下一组
		groupResults := h.executor.WaitAll(ctx)
		if allResults == nil {
			allResults = groupResults
		} else {
			for k, v := range groupResults {
				allResults[k] = v
			}
		}
	}
	if allResults == nil {
		allResults = make(map[string]*executor.ToolTaskResult)
	}
	results := allResults

	toolMsgs := executor.BuildToolResultMessages(results)
	// 截断过长的工具输出，节省上下文
	for i := range toolMsgs {
		for j, part := range toolMsgs[i].Parts {
			if tr, ok := part.(types.ToolResult); ok {
				tr.Content = truncateToolResult(tr.Content)
				toolMsgs[i].Parts[j] = tr
			}
		}
		ensureMessageIdentity(&toolMsgs[i])
	}
	h.mu.Lock()
	h.state.Messages = append(h.state.Messages, toolMsgs...)
	h.mu.Unlock()

	for _, r := range results {
		toolName := ""
		content := r.Result.Content
		for _, call := range toolCalls {
			if call.ID == r.CallID {
				toolName = call.Name
				break
			}
		}
		for _, msg := range toolMsgs {
			for _, part := range msg.Parts {
				if tr, ok := part.(types.ToolResult); ok && tr.ToolCallID == r.CallID {
					content = tr.Content
					if tr.IsError {
						content = "Error: " + content
					}
				}
			}
		}

		h.emitEvent(EventToolResult, ToolResultData{
			CallID:  r.CallID,
			Name:    toolName,
			Content: content,
			IsError: r.Result.IsError,
		})
		h.recordSessionEvent(types.SessionEventAgentToolResult, map[string]any{
			"call_id":  r.CallID,
			"name":     toolName,
			"content":  sanitizeEventString(content),
			"is_error": r.Result.IsError,
		})
	}

	// 事务提交或回滚
	h.mu.Lock()
	txActive := h.state.Transaction.Active
	h.mu.Unlock()
	if txActive {
		hasErrors := false
		for _, r := range results {
			if r.Result.IsError {
				hasErrors = true
				break
			}
		}
		if hasErrors {
			h.rollbackTransaction()
		} else {
			h.commitTransaction()
		}
	}

	h.generateToolSummary(results)

	h.state.Transition = TransitionContinue
	return nil
}

// ============================================================================
// 恢复路径 — 处理各种错误并尝试恢复
// ============================================================================

// attemptRecovery 尝试错误恢复
// 参考: Claude Code 恢复链: collapse → compact → escalation
func (h *Harness) attemptRecovery(ctx context.Context, originalErr error) error {
	errMsg := originalErr.Error()

	// 1. 上下文过长 — 尝试压缩
	if isContextOverflow(errMsg) {
		return h.reactiveCompact(ctx)
	}

	// 2. 输出 Token 超限 — 逐步提升限制
	if isOutputTokenLimit(errMsg) {
		return h.escalateOutputTokens()
	}

	// 3. 取消 — 保存当前状态并返回
	if isCancellation(errMsg) {
		h.state.Transition = TransitionAborted
		return originalErr
	}

	// 4. 不可恢复的错误
	return originalErr
}

// reactiveCompact 响应式压缩
func (h *Harness) reactiveCompact(ctx context.Context) error {
	if h.state.HasAttemptedReactiveCompact {
		return fmt.Errorf("reactive compact already attempted")
	}
	h.state.HasAttemptedReactiveCompact = true

	h.emitEvent(EventCompact, "reactive")

	// 压缩策略：保留最近的消息，用摘要替换早期消息
	return h.compact(ctx)
}

// escalateOutputTokens 逐步提升输出 Token 限制
func (h *Harness) escalateOutputTokens() error {
	h.state.MaxOutputTokensRecoveryCount++
	if h.state.MaxOutputTokensRecoveryCount > 3 {
		return fmt.Errorf("max output token escalation exhausted (%d attempts)", h.state.MaxOutputTokensRecoveryCount)
	}
	// 每次提升 50%，base 默认取模型 DefaultMaxTokens
	base := int64(h.state.Provider.Model().DefaultMaxTokens)
	if h.state.MaxOutputTokensOverride > 0 {
		base = int64(h.state.MaxOutputTokensOverride)
	}
	h.state.MaxOutputTokensOverride = int(float64(base) * 1.5)
	// 生效：推送至 Provider
	h.state.Provider.SetMaxTokens(int64(h.state.MaxOutputTokensOverride))
	h.state.Transition = TransitionContinue
	return nil
}

// ============================================================================
// Context Compaction — 上下文压缩
// 参考: Codex compact.rs + Claude Code autoCompactTracking
// ============================================================================

// compact 执行上下文压缩（分层策略）
// 三层保留规则:
//  1. 系统 prompt（首条 system 消息）— 永久保留
//  2. 首条用户消息（任务定义）— 永久保留
//  3. 最近 N 条用户消息及其上下文 — 保留
//
// 中间层压缩为结构化摘要：用户消息保留全文，工具调用折叠为单行，工具结果提取关键行
func (h *Harness) compact(ctx context.Context) error {
	h.state.AutoCompactTracking.CompactCount++
	h.state.AutoCompactTracking.LastCompactAt = time.Now()

	lockCount := h.state.PrefixLockCount
	unlockedLen := len(h.state.Messages) - lockCount

	// 至少 6 条可压缩消息才触发
	if unlockedLen < 6 {
		return nil
	}

	// 只统计可压缩区域的 user 消息数
	totalUsers := 0
	for i := lockCount; i < len(h.state.Messages); i++ {
		if h.state.Messages[i].Role == types.RoleUser {
			totalUsers++
		}
	}
	retainUser := 10
	if totalUsers/2 < retainUser {
		retainUser = totalUsers / 2
	}
	if retainUser < 2 {
		retainUser = 2
	}

	// 倒序扫描可压缩区域，找到保留起始位置（但不会低于 lockCount）
	userCount := 0
	keepFrom := len(h.state.Messages)
	for i := len(h.state.Messages) - 1; i >= lockCount; i-- {
		if h.state.Messages[i].Role == types.RoleUser {
			userCount++
			if userCount >= retainUser {
				keepFrom = i
				break
			}
		}
	}

	// 确保至少压缩了部分消息（且不碰锁定的前缀）
	if keepFrom <= lockCount || keepFrom >= len(h.state.Messages)-2 {
		// Fallback: compress the middle half of the unlocked region
		mid := lockCount + unlockedLen/2
		keepFrom = mid
		if keepFrom >= len(h.state.Messages) {
			keepFrom = len(h.state.Messages) - 1
		}
		for i := keepFrom; i < len(h.state.Messages); i++ {
			if h.state.Messages[i].Role == types.RoleUser {
				keepFrom = i
				break
			}
		}
	}
	if keepFrom <= lockCount {
		return nil
	}

	if keepFrom <= 0 {
		return nil
	}

	summaryText := h.buildCompactSummaryV2(keepFrom)
	compactMsg := types.Message{
		Role: types.RoleSystem,
		Parts: []types.ContentPart{
			types.TextContent{Text: "[上下文压缩摘要]\n" + summaryText},
		},
	}
	ensureMessageIdentity(&compactMsg)

	// 保留锁定前缀 + 压缩摘要 + 最近消息
	lockedPrefix := h.state.Messages[:lockCount]
	recentMsgs := h.state.Messages[keepFrom:]
	newMessages := make([]types.Message, 0, len(lockedPrefix)+1+len(recentMsgs))
	newMessages = append(newMessages, lockedPrefix...)
	newMessages = append(newMessages, compactMsg)
	newMessages = append(newMessages, recentMsgs...)
	h.state.Messages = newMessages

	// 压缩后锁往前移到包含摘要，后续压缩不再触碰这个摘要
	h.state.PrefixLockCount = len(lockedPrefix) + 1

	// Token 预算衰减（每次压缩减少 10%，最低保留 40%）
	decayFactor := 1.0 - float64(h.state.AutoCompactTracking.CompactCount)*0.1
	if decayFactor < 0.4 {
		decayFactor = 0.4
	}
	// If we freed significant context, reset the decay counter
	if float64(len(h.state.Messages))/float64(len(recentMsgs)+keepFrom) < 0.3 {
		h.state.AutoCompactTracking.CompactCount = 0
		h.state.AutoCompactTracking.TokenBudget = h.state.Provider.Model().ContextWindow
	} else {
		h.state.AutoCompactTracking.TokenBudget = int64(float64(h.state.Provider.Model().ContextWindow) * decayFactor)
	}

	h.emitEvent(EventCompact, fmt.Sprintf("compact #%d: %d → %d 条消息 (保留最近 %d 条用户消息)",
		h.state.AutoCompactTracking.CompactCount, len(recentMsgs)+keepFrom, len(newMessages), retainUser))
	h.recordSessionEvent(types.SessionEventContextTransform, map[string]any{
		"type":          "compact",
		"compact_count": h.state.AutoCompactTracking.CompactCount,
		"before":        len(recentMsgs) + keepFrom,
		"after":         len(newMessages),
		"retain_user":   retainUser,
	})
	return nil
}

// buildCompactSummaryV2 分层构建结构化压缩摘要
// - 用户消息: 保留全文（任务指令是关键上下文）
// - 助手文本: 超过 300 字符则截断
// - 工具调用: 折叠为 1 行（工具名 + 关键参数）
// - 工具结果: 提取关键行（错误、文件路径、测试结果）
// buildToolDefs 智能工具分发：长对话时只发送核心工具 + 最近使用过的工具
// 短对话或前 3 轮发送全部工具，保证模型有完整的工具上下文
func (h *Harness) buildToolDefs() []tools.ToolDef {
	allTools := h.state.Tools
	turnCount := h.state.TurnCount

	// 始终按名称排序，保证工具定义字节序列稳定（对 Prompt Caching 关键）
	sort.Slice(allTools, func(i, j int) bool {
		return allTools[i].Info().Name < allTools[j].Info().Name
	})

	// 前 3 轮或工具数不多时，发送全部
	if turnCount <= 3 || len(allTools) <= 5 {
		defs := make([]tools.ToolDef, len(allTools))
		for i, t := range allTools {
			defs[i] = t.Info()
		}
		return defs
	}

	// 核心工具：始终发送
	coreTools := map[string]bool{
		"bash": true, "read": true, "write": true, "edit": true,
	}
	// 统计最近使用过的工具
	recentTools := make(map[string]bool)
	msgs := h.state.Messages
	scanStart := len(msgs) - 10
	if scanStart < 0 {
		scanStart = 0
	}
	for i := scanStart; i < len(msgs); i++ {
		for _, part := range msgs[i].Parts {
			if tc, ok := part.(types.ToolCall); ok {
				recentTools[tc.Name] = true
			}
			if tr, ok := part.(types.ToolResult); ok && tr.Error != "" {
				// 工具出错时扩大工具集，方便模型排查
				recentTools["grep"] = true
				recentTools["glob"] = true
			}
		}
	}

	// 过滤工具
	var defs []tools.ToolDef
	for _, t := range allTools {
		name := t.Info().Name
		if coreTools[name] || recentTools[name] {
			defs = append(defs, t.Info())
		}
	}
	if len(defs) == 0 {
		// fallback: 至少发送核心工具
		for _, t := range allTools {
			if coreTools[t.Info().Name] {
				defs = append(defs, t.Info())
			}
		}
	}
	return defs
}

// toolTarget 从工具调用中提取操作目标（文件路径或命令类型）
func toolTarget(call types.ToolCall) string {
	input, _ := executor.ParseToolInput(call)
	switch call.Name {
	case "read", "write", "edit", "patch":
		if path, ok := input["file_path"]; ok {
			return fmt.Sprintf("file:%v", path)
		}
	case "bash":
		if cmd, ok := input["command"]; ok {
			cmdStr := fmt.Sprintf("%v", cmd)
			// 识别构建/测试命令的依赖关系
			if strings.Contains(cmdStr, "go build") || strings.Contains(cmdStr, "cargo build") {
				return "cmd:build"
			}
			if strings.Contains(cmdStr, "go test") || strings.Contains(cmdStr, "cargo test") {
				return "cmd:test"
			}
			if strings.Contains(cmdStr, "go vet") || strings.Contains(cmdStr, "cargo clippy") {
				return "cmd:lint"
			}
			return "cmd:other"
		}
	case "grep", "glob", "ls":
		return "cmd:search" // 搜索类工具互不依赖，同组并行
	}
	return "other:" + call.ID
}

// groupToolCallsByDependency 按文件依赖关系分组工具调用
// 规则：同一文件的操作按序执行（读→写），不同文件可并行；build→test→lint 有顺序依赖
func groupToolCallsByDependency(calls []types.ToolCall, toolMap map[string]tools.Tool) [][]types.ToolCall {
	if len(calls) <= 1 {
		return [][]types.ToolCall{calls}
	}

	// 为每个调用分配组号
	groupIdx := make([]int, len(calls))
	targetToGroup := make(map[string]int)
	nextGroup := 0

	for i, call := range calls {
		target := toolTarget(call)
		if g, ok := targetToGroup[target]; ok {
			groupIdx[i] = g
		} else {
			// 检查是否需要新组：write/edit/bash 不能和同文件的 read 并行
			needsNewGroup := false
			if call.Name == "write" || call.Name == "edit" || call.Name == "patch" || call.Name == "bash" {
				// 查找之前同文件的操作在哪个组，确保它们在下一组
				for j := 0; j < i; j++ {
					if toolTarget(calls[j]) == target {
						needsNewGroup = true
						break
					}
				}
			}

			// 特殊依赖检查：test 应该在 build 之后
			if strings.HasPrefix(target, "cmd:test") {
				for t, g := range targetToGroup {
					if strings.HasPrefix(t, "cmd:build") {
						groupIdx[i] = g + 1
						targetToGroup[target] = g + 1
						if g+1 > nextGroup {
							nextGroup = g + 1
						}
						goto placed
					}
				}
			}

			if needsNewGroup {
				nextGroup++
			}
			groupIdx[i] = nextGroup
			targetToGroup[target] = nextGroup
			if !needsNewGroup {
				// 同目标的后续操作可能在同一组（如果都是只读的话）
			}
		}
	placed:
	}

	// 按组号收集
	maxGroup := nextGroup
	for _, g := range groupIdx {
		if g > maxGroup {
			maxGroup = g
		}
	}
	groups := make([][]types.ToolCall, maxGroup+1)
	for i, call := range calls {
		g := groupIdx[i]
		groups[g] = append(groups[g], call)
	}

	// 移除空组
	var result [][]types.ToolCall
	for _, g := range groups {
		if len(g) > 0 {
			result = append(result, g)
		}
	}
	return result
}

// truncateToolResult 截断过长的工具输出，保留关键行
func truncateToolResult(content string) string {
	const maxLen = 2000
	if len(content) <= maxLen {
		return content
	}
	lines := strings.Split(content, "\n")
	var keyLines []string
	totalChars := 0
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		lower := strings.ToLower(trimmed)
		isKey := strings.Contains(lower, "error") ||
			strings.Contains(lower, "fail") ||
			strings.Contains(lower, "warn") ||
			strings.Contains(lower, "panic") ||
			strings.Contains(lower, "--- pass") ||
			strings.Contains(lower, "--- fail") ||
			strings.Contains(lower, "ok ") ||
			strings.Contains(lower, "? ") ||
			strings.Contains(trimmed, ".go:") ||
			strings.Contains(trimmed, ".ts:")
		if isKey || totalChars < maxLen/2 {
			s := trimmed
			if len(s) > 200 {
				s = s[:200] + "..."
			}
			keyLines = append(keyLines, s)
			totalChars += len(s)
		}
		if totalChars > maxLen {
			break
		}
	}
	if len(keyLines) == 0 {
		return content[:maxLen] + fmt.Sprintf("\n... [截断 %d 字符]", len(content)-maxLen)
	}
	return strings.Join(keyLines, "\n") + fmt.Sprintf("\n... [从 %d 字符中提取关键行，省略 %d 字符]", len(content), len(content)-totalChars)
}

func (h *Harness) buildCompactSummaryV2(keepFrom int) string {
	if keepFrom <= 0 {
		return "对话开始"
	}

	// 只压缩锁定的前缀之后的中间段
	lockCount := h.state.PrefixLockCount
	if lockCount >= keepFrom {
		return "对话开始"
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("历史上下文摘要（第 %d 到 %d 条消息）:\n\n", lockCount+1, keepFrom))

	userCount := 0
	toolCount := 0
	errorCount := 0
	totalChars := 0
	maxChars := 6000

	for i := lockCount; i < keepFrom; i++ {
		msg := h.state.Messages[i]
		switch msg.Role {
		case types.RoleUser:
			userCount++
			sb.WriteString("### 用户\n")
			for _, part := range msg.Parts {
				if text, ok := part.(types.TextContent); ok {
					sb.WriteString(text.Text)
					totalChars += len(text.Text)
					sb.WriteString("\n\n")
				}
			}

		case types.RoleAssistant:
			var toolCalls []string
			for _, part := range msg.Parts {
				if tc, ok := part.(types.ToolCall); ok {
					toolCount++
					toolCalls = append(toolCalls, summarizeToolCall(tc))
				}
				if text, ok := part.(types.TextContent); ok {
					content := text.Text
					if len(content) > 300 {
						content = content[:300] + "..."
					}
					sb.WriteString(fmt.Sprintf("[助手] %s\n", content))
					totalChars += len(content)
				}
			}
			if len(toolCalls) > 0 {
				sb.WriteString("工具调用:\n")
				for _, tc := range toolCalls {
					sb.WriteString("  - " + tc + "\n")
				}
			}
			sb.WriteString("\n")

		case types.RoleTool:
			for _, part := range msg.Parts {
				if tr, ok := part.(types.ToolResult); ok {
					summary := summarizeToolResult(tr)
					sb.WriteString(summary + "\n")
					totalChars += len(summary)
					if tr.IsError {
						errorCount++
					}
				}
			}
		}

		if totalChars > maxChars {
			sb.WriteString("\n... [摘要截断，已保留关键信息]\n")
			break
		}
	}

	sb.WriteString(fmt.Sprintf("\n---\n统计: %d 条用户消息 | %d 次工具调用 | %d 个错误", userCount, toolCount, errorCount))
	return sb.String()
}

// summarizeToolCall 将工具调用折叠为单行摘要
func summarizeToolCall(tc types.ToolCall) string {
	// Input 是 JSON 字符串，尝试解析关键字段
	path := extractJSONField(string(tc.Input), "file_path")
	cmd := extractJSONField(string(tc.Input), "command")
	pattern := extractJSONField(string(tc.Input), "pattern")

	switch tc.Name {
	case "read":
		if path != "" {
			return fmt.Sprintf("read %s", path)
		}
	case "write":
		if path != "" {
			return fmt.Sprintf("write %s", path)
		}
	case "edit":
		if path != "" {
			return fmt.Sprintf("edit %s", path)
		}
	case "bash":
		if cmd != "" {
			if len(cmd) > 80 {
				cmd = cmd[:80] + "..."
			}
			return fmt.Sprintf("bash %s", cmd)
		}
	case "grep":
		if pattern != "" {
			return fmt.Sprintf("grep %s", pattern)
		}
	case "glob":
		if pattern != "" {
			return fmt.Sprintf("glob %s", pattern)
		}
	}
	// 回退：尝试解析 input JSON 的第一个有意义字段
	if inputMap, err := parseSimpleJSON(string(tc.Input)); err == nil {
		for k, v := range inputMap {
			if k != "working_dir" && k != "session_id" {
				val := fmt.Sprintf("%v", v)
				if len(val) > 60 {
					val = val[:60] + "..."
				}
				return fmt.Sprintf("%s(%s=%s)", tc.Name, k, val)
			}
		}
	}
	return tc.Name
}

// extractJSONField 从 JSON 字符串中提取指定字段的值
func extractJSONField(jsonStr, field string) string {
	if jsonStr == "" {
		return ""
	}
	m, err := parseSimpleJSON(jsonStr)
	if err != nil {
		return ""
	}
	if v, ok := m[field]; ok {
		return fmt.Sprintf("%v", v)
	}
	return ""
}

// parseSimpleJSON 简单的 JSON 键值提取（避免导入 encoding/json 对紧凑字符串的开销）
func parseSimpleJSON(s string) (map[string]any, error) {
	result := make(map[string]any)
	s = strings.TrimSpace(s)
	if s == "" || s == "{}" {
		return result, nil
	}
	// 简单的 key:value 提取，适用于工具输入 JSON
	if err := json.Unmarshal([]byte(s), &result); err != nil {
		return nil, err
	}
	return result, nil
}

// summarizeToolResult 提取工具结果中的关键行
func summarizeToolResult(tr types.ToolResult) string {
	content := tr.Content
	if tr.IsError && tr.Error != "" {
		content = tr.Error
	}
	if content == "" {
		return ""
	}

	// 提取关键行：错误信息、文件路径、测试结果
	lines := strings.Split(content, "\n")
	var keyLines []string
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		// 错误/警告/失败行
		lower := strings.ToLower(trimmed)
		if strings.Contains(lower, "error") ||
			strings.Contains(lower, "fail") ||
			strings.Contains(lower, "warn") ||
			strings.Contains(lower, "panic") ||
			strings.Contains(lower, "undefined") ||
			strings.Contains(lower, "cannot") ||
			strings.Contains(lower, "not found") {
			keyLines = append(keyLines, trimmed)
		}
		// 测试结果行
		if strings.Contains(lower, "--- pass") || strings.Contains(lower, "--- fail") ||
			strings.Contains(lower, "ok ") && strings.Contains(lower, ".go") {
			keyLines = append(keyLines, trimmed)
		}
		// 文件路径行
		if strings.Contains(trimmed, ".go:") || strings.Contains(trimmed, ".ts:") ||
			strings.Contains(trimmed, ".tsx:") || strings.Contains(trimmed, ".js:") {
			keyLines = append(keyLines, trimmed)
		}
	}

	if len(keyLines) == 0 {
		// 没有关键行，取前 3 行非空行
		for _, line := range lines {
			if t := strings.TrimSpace(line); t != "" {
				if len(t) > 200 {
					t = t[:200] + "..."
				}
				keyLines = append(keyLines, t)
				if len(keyLines) >= 3 {
					break
				}
			}
		}
	}

	result := strings.Join(keyLines, "\n  ")
	status := "✓"
	if tr.IsError {
		status = "✗"
	}
	if len(result) > 600 {
		result = result[:600] + "..."
	}
	if result == "" {
		return fmt.Sprintf("[工具结果 %s]", status)
	}
	return fmt.Sprintf("[工具结果 %s]\n  %s", status, result)
}

// checkTokenBudget 检查 Token 预算（使用更精确的估算）
func (h *Harness) checkTokenBudget() bool {
	estimatedTokens := h.estimateTotalTokens()
	threshold := int64(float64(h.state.AutoCompactTracking.TokenBudget) * 0.95)
	return estimatedTokens >= threshold
}

// estimateTotalTokens 估算消息总 token 数
func (h *Harness) estimateTotalTokens() int64 {
	var total int64
	for _, msg := range h.state.Messages {
		for _, part := range msg.Parts {
			if text, ok := part.(types.TextContent); ok {
				total += estimateTextTokens(text.Text)
			} else {
				total += 50 // 工具调用/结果占用约 50 token
			}
		}
	}
	return total
}

// estimateTextTokens 使用字符类型感知的 token 估算
// ASCII 字母/数字: ~4 字符/token
// CJK 字符 (中日韩): ~1 字符/token
// 其他 Unicode: ~2 字符/token
func estimateTextTokens(text string) int64 {
	var tokens float64
	for _, r := range text {
		if r <= 127 {
			tokens += 0.25 // ASCII
		} else if (r >= 0x4E00 && r <= 0x9FFF) || // CJK Unified
			(r >= 0x3400 && r <= 0x4DBF) || // CJK Ext-A
			(r >= 0x3000 && r <= 0x303F) || // CJK 标点
			(r >= 0xFF00 && r <= 0xFFEF) || // 全角字符
			(r >= 0x3040 && r <= 0x309F) || // 平假名
			(r >= 0x30A0 && r <= 0x30FF) || // 片假名
			(r >= 0xAC00 && r <= 0xD7AF) { // 韩文
			tokens += 1.0
		} else if r <= 0x7FF {
			tokens += 0.5 // Latin 扩展/希腊/西里尔
		} else {
			tokens += 0.5 // 其他 Unicode
		}
	}
	return int64(tokens) + 1
}

// ============================================================================
// 工具摘要 — 异步生成工具使用摘要
// 参考: Claude Code Tool Use Summary 系统
// ============================================================================

// generateToolSummary 异步生成工具摘要 + TDD 检测
func (h *Harness) generateToolSummary(results map[string]*executor.ToolTaskResult) {
	turnCount := h.state.TurnCount
	go func() {
		defer func() {
			if r := recover(); r != nil {
				fmt.Fprintf(os.Stderr, "[alaric] generateToolSummary panic: %v\n", r)
			}
		}()
		var sb strings.Builder
		sb.WriteString(fmt.Sprintf("Turn %d tool results:\n", turnCount))

		// 检测是否运行了测试命令
		var testCmd string
		var testOutput string
		for _, r := range results {
			content := r.Result.Content
			status := "ok"
			if r.Result.IsError {
				status = "failed: " + r.Result.Error
			}
			if len(content) > 500 {
				content = content[:500] + "..."
			}
			sb.WriteString(fmt.Sprintf("- [%s] %s\n  %s\n", r.CallID, status, content))

			// 检测 go test 命令的输出
			if strings.Contains(content, "--- FAIL") || strings.Contains(content, "--- PASS") ||
				strings.Contains(content, "FAIL\t") {
				testOutput = r.Result.Content
				// 反查是哪个工具调用的
				testCmd = "go test" // 默认
			}
		}

		// TDD 循环: 检测到测试失败时激活自动修复模式
		if testOutput != "" && strings.Contains(testOutput, "--- FAIL") {
			h.state.TDDLoop.Active = true
			h.state.TDDLoop.Mode = "test"
			if h.state.TDDLoop.MaxRetries == 0 {
				h.state.TDDLoop.MaxRetries = 3
			}
			h.state.TDDLoop.RetryCount++
			h.state.TDDLoop.LastTestCmd = testCmd
			h.state.TDDLoop.ErrorOutput = testOutput

			// 提取失败测试名称
			h.state.TDDLoop.FailedTests = nil
			for _, line := range strings.Split(testOutput, "\n") {
				line = strings.TrimSpace(line)
				if strings.HasPrefix(line, "--- FAIL:") {
					h.state.TDDLoop.FailedTests = append(h.state.TDDLoop.FailedTests, line)
				}
			}

			sb.WriteString(fmt.Sprintf("\n[TDD Fix Mode] 第 %d/%d 次修复\n", h.state.TDDLoop.RetryCount, h.state.TDDLoop.MaxRetries))
			if h.state.TDDLoop.RetryCount >= h.state.TDDLoop.MaxRetries {
				sb.WriteString("已达到最大重试次数，请手动介入。\n")
				h.state.TDDLoop.Reset()
			}
			// Build 循环: 检测到编译/构建错误时激活自动修复
		} else if hasBuildErrors(results) {
			h.state.TDDLoop.Active = true
			h.state.TDDLoop.Mode = "build"
			if h.state.TDDLoop.MaxRetries == 0 {
				h.state.TDDLoop.MaxRetries = 3
			}
			h.state.TDDLoop.RetryCount++
			h.state.TDDLoop.ErrorOutput = extractBuildErrors(results)

			sb.WriteString(fmt.Sprintf("\n[Build Fix Mode] 第 %d/%d 次修复\n", h.state.TDDLoop.RetryCount, h.state.TDDLoop.MaxRetries))
			sb.WriteString(h.state.TDDLoop.ErrorOutput)
			if h.state.TDDLoop.RetryCount >= h.state.TDDLoop.MaxRetries {
				sb.WriteString("已达到最大重试次数，请手动介入。\n")
				h.state.TDDLoop.Reset()
			}
		} else if testOutput != "" && !strings.Contains(testOutput, "FAIL") {
			// 测试全部通过，清除 TDD 状态
			if h.state.TDDLoop.Active {
				sb.WriteString("\n[TDD] 全部测试通过! 修复成功。\n")
				h.state.TDDLoop.Reset()
			}
		}

		// 智能分析: 从工具输出中提取可操作信息
		analysis := analyzeToolOutputs(results)
		if analysis != "" {
			sb.WriteString("\n[Analysis]\n")
			sb.WriteString(analysis)
		}

		h.mu.Lock()
		h.state.PendingToolSummary = sb.String()
		h.mu.Unlock()
	}()
}

// hasBuildErrors 检测工具结果中是否包含编译/构建错误
func hasBuildErrors(results map[string]*executor.ToolTaskResult) bool {
	for _, r := range results {
		content := r.Result.Content
		if strings.Contains(content, "syntax error") ||
			strings.Contains(content, "cannot find package") ||
			strings.Contains(content, "imported and not used") ||
			strings.Contains(content, "declared and not used") ||
			(strings.Contains(content, ".go:") && strings.Contains(content, "error")) ||
			strings.Contains(content, "undefined:") {
			return true
		}
	}
	return false
}

// extractBuildErrors 从工具结果中提取 build 错误信息（文件:行号:错误）
func extractBuildErrors(results map[string]*executor.ToolTaskResult) string {
	for _, r := range results {
		content := r.Result.Content
		var errors []string
		lines := strings.Split(content, "\n")
		for _, line := range lines {
			line = strings.TrimSpace(line)
			if strings.Contains(line, ".go:") &&
				(strings.Contains(line, "error") || strings.Contains(line, "undefined") ||
					strings.Contains(line, "cannot") || strings.Contains(line, "not used")) {
				errors = append(errors, line)
				if len(errors) >= 10 {
					break
				}
			}
		}
		if len(errors) > 0 {
			return strings.Join(errors, "\n")
		}
	}
	return ""
}

// analyzeToolOutputs 分析工具输出，提取可操作的结构化信息
func analyzeToolOutputs(results map[string]*executor.ToolTaskResult) string {
	var insights []string

	for _, r := range results {
		content := r.Result.Content
		if content == "" {
			continue
		}

		// 检测 Go 测试输出
		if strings.Contains(content, "--- FAIL") || strings.Contains(content, "--- PASS") {
			analysis := parseGoTestOutput(content)
			if analysis != "" {
				insights = append(insights, analysis)
			}
		}

		// 检测构建/编译错误
		if strings.Contains(content, "cannot find package") ||
			strings.Contains(content, "undefined:") ||
			strings.Contains(content, "syntax error") {
			lines := strings.Split(content, "\n")
			for _, line := range lines {
				line = strings.TrimSpace(line)
				if strings.Contains(line, ".go:") &&
					(strings.Contains(line, "error") || strings.Contains(line, "undefined") || strings.Contains(line, "cannot")) {
					insights = append(insights, "Build error: "+line)
				}
			}
		}

		// 检测 lint/vet 输出
		if strings.Contains(content, ".go:") &&
			(strings.Contains(content, "warning") || strings.Contains(content, "vet:")) {
			lines := strings.Split(content, "\n")
			count := 0
			for _, line := range lines {
				line = strings.TrimSpace(line)
				if strings.Contains(line, ".go:") && count < 5 {
					insights = append(insights, "Lint: "+line)
					count++
				}
			}
		}

		// 检测 panic/goroutine 泄漏
		if strings.Contains(content, "panic:") {
			lines := strings.Split(content, "\n")
			for _, line := range lines {
				line = strings.TrimSpace(line)
				if strings.HasPrefix(line, "panic:") {
					insights = append(insights, "Panic detected: "+line)
					break
				}
			}
		}
	}

	if len(insights) == 0 {
		return ""
	}

	result := "Key findings:\n"
	for i, insight := range insights {
		if i >= 8 {
			result += fmt.Sprintf("  ... and %d more issues\n", len(insights)-8)
			break
		}
		result += "  - " + insight + "\n"
	}
	return result
}

// parseGoTestOutput 解析 Go 测试输出，提取失败测试和位置
func parseGoTestOutput(content string) string {
	var failedTests []string
	var failedPkgs []string
	lines := strings.Split(content, "\n")

	for _, line := range lines {
		line = strings.TrimSpace(line)
		// --- FAIL: TestName (0.00s)
		if strings.HasPrefix(line, "--- FAIL:") {
			failedTests = append(failedTests, line)
		}
		// FAIL    package   0.000s
		if strings.HasPrefix(line, "FAIL\t") || strings.HasPrefix(line, "FAIL ") {
			failedPkgs = append(failedPkgs, line)
		}
	}

	if len(failedTests) == 0 && len(failedPkgs) == 0 {
		return ""
	}

	summary := "Go test results:\n"
	for _, ft := range failedTests {
		summary += fmt.Sprintf("  %s\n", ft)
	}
	for _, fp := range failedPkgs {
		if !strings.Contains(summary, fp) {
			summary += fmt.Sprintf("  %s\n", fp)
		}
	}
	if len(failedTests) > 0 {
		summary += fmt.Sprintf("  → %d tests failed, review the test output above for details\n", len(failedTests))
	}
	return summary
}

// ============================================================================
// 控制方法
// ============================================================================

// startTransaction creates a git stash checkpoint before write operations.
func (h *Harness) startTransaction() {
	if h.state.WorkingDir == "" || h.state.Transaction.Active {
		return
	}
	cmd := exec.Command("git", "stash", "push", "-m", "alaric-checkpoint")
	cmd.Dir = h.state.WorkingDir
	out, err := cmd.CombinedOutput()
	if err == nil {
		h.state.Transaction.Active = true
		h.state.Transaction.StashRef = strings.TrimSpace(string(out))
	} else {
		h.emitEvent(EventError, fmt.Sprintf("git stash push failed: %v — %s", err, strings.TrimSpace(string(out))))
	}
}

// rollbackTransaction restores files from stash checkpoint.
func (h *Harness) rollbackTransaction() {
	if !h.state.Transaction.Active {
		return
	}
	cmd := exec.Command("git", "stash", "pop")
	cmd.Dir = h.state.WorkingDir
	out, err := cmd.CombinedOutput()
	if err != nil {
		h.emitEvent(EventError, fmt.Sprintf("git stash pop failed: %v — %s", err, strings.TrimSpace(string(out))))
	}
	h.state.Transaction.Active = false
}

// commitTransaction drops the stash checkpoint on success.
func (h *Harness) commitTransaction() {
	if !h.state.Transaction.Active {
		return
	}
	cmd := exec.Command("git", "stash", "drop")
	cmd.Dir = h.state.WorkingDir
	out, err := cmd.CombinedOutput()
	if err != nil {
		h.emitEvent(EventError, fmt.Sprintf("git stash drop failed: %v — %s", err, strings.TrimSpace(string(out))))
	}
	h.state.Transaction.Active = false
}

// Abort 中止编排循环
// dbIfNotNil avoids the classic Go nil-interface trap: when a typed nil *db.DB
// is assigned to the SessionEventRecorder interface, the interface itself is
// non-nil. The only correct way to get a nil interface is to return nil directly.
func dbIfNotNil(database *db.DB) SessionEventRecorder {
	if database == nil {
		return nil // explicitly nil interface, not typed nil
	}
	// Safe: database is non-nil, so the interface won't be typed-nil
	return database
}

func (h *Harness) Abort() {
	h.mu.Lock()
	defer h.mu.Unlock()

	if !h.aborted {
		h.aborted = true
		close(h.abortChan)
		h.executor.Interrupt()
	}
}

// State 获取当前状态（只读副本）
func (h *Harness) State() State {
	h.mu.Lock()
	defer h.mu.Unlock()
	return *h.state
}

// Messages 获取当前消息列表
func (h *Harness) Messages() []types.Message {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.state.Messages
}

// SetMessages replaces the in-memory conversation history without running a turn.
func (h *Harness) SetMessages(messages []types.Message) {
	h.mu.Lock()
	defer h.mu.Unlock()
	copied := make([]types.Message, len(messages))
	copy(copied, messages)
	for i := range copied {
		ensureMessageIdentity(&copied[i])
	}
	h.state.Messages = copied
}

// Compact 压缩当前上下文
func (h *Harness) Compact(ctx context.Context) error {
	return h.compact(ctx)
}

// Model 返回当前使用的模型信息
func (h *Harness) Model() types.Model {
	return h.state.Provider.Model()
}

// Tools returns the registered tool list.
func (h *Harness) Tools() []tools.Tool {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.state.Tools
}

// SystemPrompt returns the current system prompt.
func (h *Harness) SystemPrompt() string {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.state.SystemPrompt
}

// SetRuntime 注入工具执行运行时扩展
func (h *Harness) SetRuntime(runtime types.ToolRuntime) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.state.ToolContext.Runtime = runtime
}

// SetPermissionRequester installs an interactive approval bridge on top of the
// current runtime. If no requester is provided, the runtime is left unchanged.
func (h *Harness) SetPermissionRequester(requester types.PermissionRequester) {
	if requester == nil {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()

	base := h.state.ToolContext.Runtime
	if wrapper, ok := base.(*permissionRuntime); ok {
		wrapper.requester = requester
		return
	}

	h.state.ToolContext.Runtime = &permissionRuntime{
		base:      base,
		requester: requester,
	}
}

type permissionRuntime struct {
	base      types.ToolRuntime
	requester types.PermissionRequester
}

func (r *permissionRuntime) PrepareCommand(ctx context.Context, cmd *exec.Cmd) (*exec.Cmd, error) {
	if r != nil && r.base != nil {
		return r.base.PrepareCommand(ctx, cmd)
	}
	return cmd, nil
}

func (r *permissionRuntime) CleanupCommand(cmd *exec.Cmd) {
	if r != nil && r.base != nil {
		r.base.CleanupCommand(cmd)
	}
}

func (r *permissionRuntime) PreToolUse(ctx context.Context, data types.ToolHookData) types.HookDecision {
	if r != nil && r.base != nil {
		return r.base.PreToolUse(ctx, data)
	}
	return types.HookDecision{Outcome: "allow"}
}

func (r *permissionRuntime) PostToolUse(ctx context.Context, data types.ToolHookData, result types.ToolResult) {
	if r != nil && r.base != nil {
		r.base.PostToolUse(ctx, data, result)
	}
}

func (r *permissionRuntime) RequestPermission(ctx context.Context, data types.PermissionRequestData) types.PermissionDecision {
	if r != nil && r.requester != nil {
		return r.requester.RequestPermission(ctx, data)
	}
	if r != nil && r.base != nil {
		return r.base.RequestPermission(ctx, data)
	}
	return types.PermissionDecision{
		Behavior: "deny",
		Reason:   "interactive permission approval is unavailable",
	}
}

// Events 获取事件通道
func (h *Harness) Events() <-chan Event {
	return h.eventCh
}

// CloseEvents 关闭事件通道，通知消费者不再有新事件
func (h *Harness) CloseEvents() {
	close(h.eventCh)
}

// emitEvent 发送事件
func (h *Harness) emitEvent(eventType EventType, data any) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Fprintf(os.Stderr, "[alaric] panic in emitEvent(%v): %v\n", eventType, r)
		}
	}()
	select {
	case h.eventCh <- Event{Type: eventType, Data: data}:
	default:
	}
}

func (h *Harness) recordMessages(eventType types.SessionEventType, messages []types.Message) {
	for _, msg := range messages {
		h.recordSessionEvent(eventType, sessionMessageEventData(msg))
	}
}

func (h *Harness) recordSessionEvent(eventType types.SessionEventType, data any) {
	if h == nil || eventType == "" {
		return
	}
	h.mu.Lock()
	sessionID := h.state.SessionID
	threadID := h.state.ThreadID
	recorder := h.state.eventRecorder
	h.mu.Unlock()
	if recorder == nil || sessionID == "" {
		return
	}
	if _, err := recorder.AppendSessionEvent(&types.SessionEvent{
		SessionID: sessionID,
		ThreadID:  threadID,
		Type:      eventType,
		Data:      sanitizeEventData(data),
	}); err != nil {
		log.Printf("[harness] record session event failed: %v", err)
	}
}

func sessionMessageEventData(msg types.Message) map[string]any {
	return map[string]any{
		"message_id": msg.ID,
		"role":       string(msg.Role),
		"model":      msg.Model,
		"summary":    messageSummary(msg),
		"parts":      len(msg.Parts),
	}
}

func messageSummary(msg types.Message) string {
	var parts []string
	for _, part := range msg.Parts {
		switch p := part.(type) {
		case types.TextContent:
			parts = append(parts, p.Text)
		case types.ToolCall:
			parts = append(parts, "tool_call:"+p.Name)
		case types.ToolResult:
			if p.IsError {
				parts = append(parts, "tool_result:error")
			} else {
				parts = append(parts, "tool_result")
			}
		case types.ReasoningContent:
			parts = append(parts, "thinking")
		case types.Finish:
			parts = append(parts, "finish:"+p.Reason)
		}
	}
	summary := sanitizeEventString(strings.Join(parts, "\n"))
	if len(summary) > 800 {
		summary = summary[:800] + "..."
	}
	return summary
}

func sanitizeEventData(value any) any {
	return vault.ScrubEventData(value)
}

func sanitizeEventString(text string) string {
	return vault.ScrubSecrets(text)
}

// ============================================================================
// 错误检测辅助函数
// ============================================================================

func isContextOverflow(errMsg string) bool {
	keywords := []string{"prompt too long", "context length exceeded", "maximum context length", "token limit exceeded", "too many tokens"}
	for _, kw := range keywords {
		if strings.Contains(errMsg, kw) {
			return true
		}
	}
	return false
}

func isOutputTokenLimit(errMsg string) bool {
	keywords := []string{"max_tokens", "maximum output", "output length exceeded"}
	for _, kw := range keywords {
		if strings.Contains(errMsg, kw) {
			return true
		}
	}
	return false
}

func isCancellation(errMsg string) bool {
	keywords := []string{"aborted", "cancelled", "canceled", "context canceled"}
	for _, kw := range keywords {
		if strings.Contains(errMsg, kw) {
			return true
		}
	}
	return false
}
