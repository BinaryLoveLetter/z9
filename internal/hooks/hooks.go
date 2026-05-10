package hooks

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"
)

// ============================================================================
// Hooks 系统 — 8 种事件钩子（Claude Code 兼容）
// 参考: Codex hooks/ + Claude Code hooks 规范
// ============================================================================

// EventType 事件类型
type EventType string

const (
	EventPreToolUse        EventType = "PreToolUse"
	EventPostToolUse       EventType = "PostToolUse"
	EventUserPromptSubmit  EventType = "UserPromptSubmit"
	EventSessionStart      EventType = "SessionStart"
	EventStop              EventType = "Stop"
	EventPreCompact        EventType = "PreCompact"
	EventPostCompact       EventType = "PostCompact"
	EventPermissionRequest EventType = "PermissionRequest"
)

// AllEventTypes 所有事件类型
var AllEventTypes = []EventType{
	EventPreToolUse, EventPostToolUse,
	EventUserPromptSubmit, EventSessionStart,
	EventStop, EventPreCompact, EventPostCompact,
	EventPermissionRequest,
}

// ============================================================================
// HookOutcome — Hook 执行结果
// ============================================================================

// Outcome Hook 执行结果
type Outcome string

const (
	OutcomeAllow    Outcome = "allow"
	OutcomeDeny     Outcome = "deny"
	OutcomeModify   Outcome = "modify"
	OutcomeContinue Outcome = "continue"
)

// Decision Hook 决策
type Decision struct {
	Outcome      Outcome `json:"outcome"`
	Message      string  `json:"message,omitempty"`
	ModifiedData any     `json:"modified_data,omitempty"`
}

// ============================================================================
// EventData — 各事件的数据结构
// ============================================================================

// PreToolUseData PreToolUse 事件数据
type PreToolUseData struct {
	ToolName  string         `json:"tool_name"`
	Input     map[string]any `json:"input"`
	SessionID string         `json:"session_id"`
}

// PostToolUseData PostToolUse 事件数据
type PostToolUseData struct {
	ToolName  string         `json:"tool_name"`
	Input     map[string]any `json:"input"`
	Output    string         `json:"output"`
	IsError   bool           `json:"is_error"`
	SessionID string         `json:"session_id"`
}

// UserPromptSubmitData 用户提交数据
type UserPromptSubmitData struct {
	Prompt    string `json:"prompt"`
	SessionID string `json:"session_id"`
}

// SessionStartData SessionStart 事件数据
type SessionStartData struct {
	SessionID  string `json:"session_id"`
	WorkingDir string `json:"working_dir"`
	Model      string `json:"model"`
}

// StopData Stop 事件数据
type StopData struct {
	SessionID   string `json:"session_id"`
	TurnCount   int    `json:"turn_count"`
	TotalTokens int    `json:"total_tokens"`
}

// CompactData Compact 事件数据
type CompactData struct {
	SessionID   string `json:"session_id"`
	BeforeCount int    `json:"before_count"`
	AfterCount  int    `json:"after_count"`
}

// PermissionRequestData 权限请求数据
type PermissionRequestData struct {
	ToolName  string `json:"tool_name"`
	Input     string `json:"input"`
	SessionID string `json:"session_id"`
}

// ============================================================================
// Handler — Hook 处理器定义
// ============================================================================

// Handler Hook 处理器
type Handler struct {
	EventName  string            `json:"event_name"`
	Command    string            `json:"command"`
	Matcher    string            `json:"matcher"` // 正则匹配器（为空则匹配所有）
	Timeout    time.Duration     `json:"timeout"`
	Env        map[string]string `json:"env"`
	SourcePath string            `json:"source_path"`
}

// UnmarshalJSON accepts user-friendly timeout values in hooks.json.
func (h *Handler) UnmarshalJSON(data []byte) error {
	type rawHandler struct {
		EventName      string            `json:"event_name"`
		Command        string            `json:"command"`
		Matcher        string            `json:"matcher"`
		Timeout        json.RawMessage   `json:"timeout"`
		TimeoutMS      int64             `json:"timeout_ms"`
		TimeoutSeconds float64           `json:"timeout_seconds"`
		Env            map[string]string `json:"env"`
		SourcePath     string            `json:"source_path"`
	}
	var raw rawHandler
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	h.EventName = raw.EventName
	h.Command = raw.Command
	h.Matcher = raw.Matcher
	h.Env = raw.Env
	h.SourcePath = raw.SourcePath
	h.Timeout = 0
	if raw.TimeoutMS > 0 {
		h.Timeout = time.Duration(raw.TimeoutMS) * time.Millisecond
	}
	if raw.TimeoutSeconds > 0 {
		h.Timeout = time.Duration(raw.TimeoutSeconds * float64(time.Second))
	}
	if len(raw.Timeout) > 0 && string(raw.Timeout) != "null" {
		timeout, err := parseHookTimeout(raw.Timeout)
		if err != nil {
			return err
		}
		h.Timeout = timeout
	}
	return nil
}

// Matches 检查事件是否匹配
func (h *Handler) Matches(eventType EventType) bool {
	return string(eventType) == h.EventName
}

func parseHookTimeout(raw json.RawMessage) (time.Duration, error) {
	var text string
	if err := json.Unmarshal(raw, &text); err == nil {
		if text == "" {
			return 0, nil
		}
		d, err := time.ParseDuration(text)
		if err != nil {
			return 0, fmt.Errorf("invalid hook timeout %q: %w", text, err)
		}
		return d, nil
	}
	var seconds float64
	if err := json.Unmarshal(raw, &seconds); err != nil {
		return 0, fmt.Errorf("invalid hook timeout: %w", err)
	}
	if seconds <= 0 {
		return 0, nil
	}
	return time.Duration(seconds * float64(time.Second)), nil
}

// ============================================================================
// Engine — Hook 执行引擎
// ============================================================================

// Engine Hook 引擎
type Engine struct {
	handlers map[EventType][]Handler
	mu       sync.RWMutex
}

// NewEngine 创建引擎
func NewEngine() *Engine {
	e := &Engine{
		handlers: make(map[EventType][]Handler),
	}
	for _, et := range AllEventTypes {
		e.handlers[et] = make([]Handler, 0)
	}
	return e
}

// Register 注册 Hook
func (e *Engine) Register(handler Handler) {
	e.mu.Lock()
	defer e.mu.Unlock()
	et := EventType(handler.EventName)
	e.handlers[et] = append(e.handlers[et], handler)
}

// RegisterAll 批量注册
func (e *Engine) RegisterAll(handlers []Handler) {
	for _, h := range handlers {
		e.Register(h)
	}
}

// Clear 清除所有注册
func (e *Engine) Clear() {
	e.mu.Lock()
	defer e.mu.Unlock()
	for et := range e.handlers {
		e.handlers[et] = make([]Handler, 0)
	}
}

// ============================================================================
// Fire — 触发 Hook
// ============================================================================

// Fire 触发指定事件的 Hook
// 返回聚合决策：deny 优先，多个 allow 合并
func (e *Engine) Fire(ctx context.Context, eventType EventType, data any) *Decision {
	e.mu.RLock()
	handlers := e.handlers[eventType]
	e.mu.RUnlock()

	if len(handlers) == 0 {
		return &Decision{Outcome: OutcomeAllow}
	}

	// 并发执行所有匹配的 handler
	finalDecision := &Decision{Outcome: OutcomeAllow}
	var resultsMu sync.Mutex

	var wg sync.WaitGroup
	for _, handler := range handlers {
		wg.Add(1)
		go func(h Handler) {
			defer wg.Done()

			decision := e.executeHandler(ctx, h, data)

			resultsMu.Lock()
			defer resultsMu.Unlock()

			// deny 优先级最高
			if decision.Outcome == OutcomeDeny {
				finalDecision.Outcome = OutcomeDeny
				if decision.Message != "" {
					finalDecision.Message = decision.Message
				}
			}
			// modify / allow 不影响已存在的 deny
			if finalDecision.Outcome != OutcomeDeny {
				finalDecision.Outcome = decision.Outcome
			}
		}(handler)
	}
	wg.Wait()

	return finalDecision
}

func (e *Engine) executeHandler(ctx context.Context, handler Handler, data any) *Decision {
	dataJSON, err := json.Marshal(data)
	if err != nil {
		dataJSON = []byte("{}")
	}

	timeoutCtx, cancel := context.WithTimeout(ctx, handler.Timeout)
	if handler.Timeout == 0 {
		timeoutCtx, cancel = context.WithTimeout(ctx, 30*time.Second)
	}
	defer cancel()

	var cmd *exec.Cmd
	if strings.Contains(handler.Command, " ") {
		parts := strings.Fields(handler.Command)
		cmd = exec.CommandContext(timeoutCtx, parts[0], parts[1:]...)
	} else {
		cmd = exec.CommandContext(timeoutCtx, handler.Command)
	}

	cmd.Env = cmd.Environ()
	for k, v := range handler.Env {
		cmd.Env = append(cmd.Env, fmt.Sprintf("%s=%s", k, v))
	}

	cmd.Stdin = strings.NewReader(string(dataJSON))
	output, err := cmd.CombinedOutput()

	if err != nil {
		if timeoutCtx.Err() != nil {
			return &Decision{Outcome: OutcomeAllow,
				Message: fmt.Sprintf("Hook %s 超时，默认允许", handler.EventName)}
		}
		return &Decision{Outcome: OutcomeAllow,
			Message: fmt.Sprintf("Hook 执行错误: %v", err)}
	}

	var decision Decision
	if err := json.Unmarshal(output, &decision); err != nil {
		return &Decision{Outcome: OutcomeAllow}
	}

	return &decision
}

// ============================================================================
// 便捷方法 — 对应 8 种事件
// ============================================================================

func (e *Engine) OnPreToolUse(ctx context.Context, data PreToolUseData) *Decision {
	return e.Fire(ctx, EventPreToolUse, data)
}

func (e *Engine) OnPostToolUse(ctx context.Context, data PostToolUseData) *Decision {
	return e.Fire(ctx, EventPostToolUse, data)
}

func (e *Engine) OnUserPromptSubmit(ctx context.Context, data UserPromptSubmitData) *Decision {
	return e.Fire(ctx, EventUserPromptSubmit, data)
}

func (e *Engine) OnSessionStart(ctx context.Context, data SessionStartData) *Decision {
	return e.Fire(ctx, EventSessionStart, data)
}

func (e *Engine) OnStop(ctx context.Context, data StopData) *Decision {
	return e.Fire(ctx, EventStop, data)
}

func (e *Engine) OnPreCompact(ctx context.Context, data CompactData) *Decision {
	return e.Fire(ctx, EventPreCompact, data)
}

func (e *Engine) OnPostCompact(ctx context.Context, data CompactData) *Decision {
	return e.Fire(ctx, EventPostCompact, data)
}

func (e *Engine) OnPermissionRequest(ctx context.Context, data PermissionRequestData) *Decision {
	return e.Fire(ctx, EventPermissionRequest, data)
}

// ============================================================================
// Config — Hook 配置加载
// ============================================================================

// ConfigFile Hook 配置文件格式
type ConfigFile struct {
	Hooks []Handler `json:"hooks"`
}

// LoadFromConfig 从配置加载
func (e *Engine) LoadFromConfig(config ConfigFile) {
	e.RegisterAll(config.Hooks)
}

// LoadFromFile loads hooks from a JSON config file.
func (e *Engine) LoadFromFile(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var cfg ConfigFile
	if err := json.Unmarshal(data, &cfg); err != nil {
		return fmt.Errorf("解析 Hook 配置失败: %w", err)
	}
	for i := range cfg.Hooks {
		if cfg.Hooks[i].SourcePath == "" {
			cfg.Hooks[i].SourcePath = path
		}
	}
	e.LoadFromConfig(cfg)
	return nil
}

// ============================================================================
// 内置默认 Hook — 可选的安全 Hook 示例
// ============================================================================

// DefaultSecurityHooks 默认安全 Hook
func DefaultSecurityHooks() []Handler {
	return []Handler{
		{
			EventName: string(EventPreToolUse),
			Command:   "echo {\"outcome\":\"allow\"}",
			Timeout:   10 * time.Second,
		},
	}
}
