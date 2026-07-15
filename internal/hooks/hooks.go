package hooks

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/alaric-ai/alaric/internal/safego"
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
	OutcomeAsk      Outcome = "ask"
	OutcomeModify   Outcome = "modify"
	OutcomeContinue Outcome = "continue"
)

// Decision Hook 决策
type Decision struct {
	Outcome      Outcome `json:"outcome"`
	Message      string  `json:"message,omitempty"`
	ModifiedData any     `json:"modified_data,omitempty"`
}

const (
	defaultHookTimeout     = 30 * time.Second
	diagnosticLimit        = 50
	maxDiagnosticTextBytes = 240
)

// HandlerInfo 是对已加载 Hook 的安全摘要，不包含 env 或 stdin 数据。
type HandlerInfo struct {
	EventName  string   `json:"event_name"`
	ID         string   `json:"id,omitempty"`
	Name       string   `json:"name,omitempty"`
	Command    string   `json:"command,omitempty"`
	SourcePath string   `json:"source_path,omitempty"`
	Timeout    string   `json:"timeout,omitempty"`
	Profiles   []string `json:"profiles,omitempty"`
}

// Diagnostic 记录最近一次 Hook 处理器执行的结果元数据。
type Diagnostic struct {
	EventName  string    `json:"event_name"`
	Command    string    `json:"command,omitempty"`
	SourcePath string    `json:"source_path,omitempty"`
	Outcome    string    `json:"outcome"`
	Message    string    `json:"message,omitempty"`
	DurationMS int64     `json:"duration_ms"`
	Error      string    `json:"error,omitempty"`
	StartedAt  time.Time `json:"started_at"`
}

// Summary 汇总已加载 Hook 和最近执行诊断。
type Summary struct {
	TotalHandlers int            `json:"total_handlers"`
	ByEvent       map[string]int `json:"by_event"`
	Handlers      []HandlerInfo  `json:"handlers"`
	Recent        []Diagnostic   `json:"recent"`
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
	ID         string            `json:"id,omitempty"`
	Name       string            `json:"name,omitempty"`
	EventName  string            `json:"event_name"`
	Command    string            `json:"command"`
	Matcher    string            `json:"matcher"` // 正则匹配器（为空则匹配所有）
	Timeout    time.Duration     `json:"timeout"`
	Env        map[string]string `json:"env"`
	SourcePath string            `json:"source_path"`
	Profiles   []string          `json:"profiles,omitempty"`
	Disabled   bool              `json:"disabled,omitempty"`
	Enabled    *bool             `json:"enabled,omitempty"`
}

// UnmarshalJSON accepts user-friendly timeout values in hooks.json.
func (h *Handler) UnmarshalJSON(data []byte) error {
	type rawHandler struct {
		ID             string            `json:"id"`
		Name           string            `json:"name"`
		EventName      string            `json:"event_name"`
		Command        string            `json:"command"`
		Matcher        string            `json:"matcher"`
		Timeout        json.RawMessage   `json:"timeout"`
		TimeoutMS      int64             `json:"timeout_ms"`
		TimeoutSeconds float64           `json:"timeout_seconds"`
		Env            map[string]string `json:"env"`
		SourcePath     string            `json:"source_path"`
		Profile        string            `json:"profile"`
		Profiles       []string          `json:"profiles"`
		Disabled       bool              `json:"disabled"`
		Enabled        *bool             `json:"enabled"`
	}
	var raw rawHandler
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	h.ID = raw.ID
	h.Name = raw.Name
	h.EventName = raw.EventName
	h.Command = raw.Command
	h.Matcher = raw.Matcher
	h.Env = raw.Env
	h.SourcePath = raw.SourcePath
	h.Profiles = normalizeHookList(append(raw.Profiles, raw.Profile))
	h.Disabled = raw.Disabled
	h.Enabled = raw.Enabled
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
	handlers    map[EventType][]Handler
	diagnostics []Diagnostic
	mu          sync.RWMutex
	diagMu      sync.RWMutex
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

	e.diagMu.Lock()
	e.diagnostics = nil
	e.diagMu.Unlock()
}

// Summary 返回已注册 Hook 和最近执行结果的安全摘要。
func (e *Engine) Summary() Summary {
	if e == nil {
		return Summary{
			ByEvent:  map[string]int{},
			Handlers: []HandlerInfo{},
			Recent:   []Diagnostic{},
		}
	}

	e.mu.RLock()
	byEvent := make(map[string]int)
	handlers := make([]HandlerInfo, 0)
	total := 0
	for eventType, list := range e.handlers {
		if len(list) == 0 {
			continue
		}
		name := string(eventType)
		byEvent[name] = len(list)
		total += len(list)
		for _, handler := range list {
			info := HandlerInfo{
				EventName:  handler.EventName,
				ID:         handler.ID,
				Name:       handler.Name,
				Command:    hookCommandName(handler.Command),
				SourcePath: handler.SourcePath,
				Profiles:   append([]string(nil), handler.Profiles...),
			}
			if handler.Timeout > 0 {
				info.Timeout = handler.Timeout.String()
			}
			handlers = append(handlers, info)
		}
	}
	e.mu.RUnlock()

	return Summary{
		TotalHandlers: total,
		ByEvent:       byEvent,
		Handlers:      handlers,
		Recent:        e.Diagnostics(),
	}
}

// Diagnostics 返回最近 Hook 执行诊断，按最新在前排序。
func (e *Engine) Diagnostics() []Diagnostic {
	if e == nil {
		return []Diagnostic{}
	}
	e.diagMu.RLock()
	defer e.diagMu.RUnlock()
	out := make([]Diagnostic, 0, len(e.diagnostics))
	for i := len(e.diagnostics) - 1; i >= 0; i-- {
		out = append(out, e.diagnostics[i])
	}
	return out
}

// ============================================================================
// Fire — 触发 Hook
// ============================================================================

// Fire 触发指定事件的 Hook
// 返回聚合决策：deny 优先，多个 allow 合并
func (e *Engine) Fire(ctx context.Context, eventType EventType, data any) *Decision {
	e.mu.RLock()
	handlers := append([]Handler(nil), e.handlers[eventType]...)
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
			defer safego.RecoverFunc("hooks.handler", func(err error) {
				resultsMu.Lock()
				finalDecision.Outcome = OutcomeDeny
				finalDecision.Message = err.Error()
				resultsMu.Unlock()
			})

			hctx, hcancel := context.WithTimeout(ctx, 30*time.Second)
			defer hcancel()
			decision := e.executeHandler(hctx, h, data)

			resultsMu.Lock()
			defer resultsMu.Unlock()

			switch {
			case decision.Outcome == OutcomeDeny:
				finalDecision.Outcome = OutcomeDeny
				if decision.Message != "" {
					finalDecision.Message = decision.Message
				}
				finalDecision.ModifiedData = decision.ModifiedData
			case finalDecision.Outcome == OutcomeDeny:
				// deny 已是最终结果，后续决策不得降级。
			case decision.Outcome == OutcomeAsk:
				if finalDecision.Outcome != OutcomeAsk {
					*finalDecision = *decision
					break
				}
				if message := strings.TrimSpace(decision.Message); message != "" {
					if finalDecision.Message == "" {
						finalDecision.Message = message
					} else {
						finalDecision.Message += "; " + message
					}
				}
				if finalDecision.ModifiedData == nil {
					finalDecision.ModifiedData = decision.ModifiedData
				}
			case finalDecision.Outcome == OutcomeAsk:
				// ask 高于 allow/modify/continue，后续普通决策不得降级。
			default:
				*finalDecision = *decision
			}
		}(handler)
	}
	wg.Wait()

	return finalDecision
}

func (e *Engine) executeHandler(ctx context.Context, handler Handler, data any) *Decision {
	startedAt := time.Now()
	diag := Diagnostic{
		EventName:  handler.EventName,
		Command:    hookCommandName(handler.Command),
		SourcePath: handler.SourcePath,
		StartedAt:  startedAt,
	}
	record := func(decision *Decision) *Decision {
		if decision == nil {
			decision = &Decision{Outcome: OutcomeAllow}
		}
		if decision.Outcome == "" {
			decision.Outcome = OutcomeAllow
		}
		diag.Outcome = string(decision.Outcome)
		diag.Message = diagnosticText(decision.Message)
		diag.DurationMS = time.Since(startedAt).Milliseconds()
		e.recordDiagnostic(diag)
		return decision
	}

	dataJSON, err := json.Marshal(data)
	if err != nil {
		dataJSON = []byte("{}")
	}

	timeout := handler.Timeout
	if timeout == 0 {
		timeout = defaultHookTimeout
	}
	timeoutCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	parts := strings.Fields(handler.Command)
	if len(parts) == 0 {
		diag.Error = "empty hook command"
		return record(&Decision{Outcome: OutcomeAllow, Message: "Hook 命令为空，默认允许"})
	}

	cmd := exec.CommandContext(timeoutCtx, parts[0], parts[1:]...) // #nosec G204 -- hook commands are explicit user configuration and are executed without a shell.

	cmd.Env = cmd.Environ()
	for k, v := range handler.Env {
		cmd.Env = append(cmd.Env, fmt.Sprintf("%s=%s", k, v))
	}

	cmd.Stdin = strings.NewReader(string(dataJSON))
	output, err := cmd.CombinedOutput()

	if err != nil {
		if timeoutCtx.Err() != nil {
			diag.Error = "timeout"
			return record(&Decision{Outcome: OutcomeAllow,
				Message: fmt.Sprintf("Hook %s 超时，默认允许", handler.EventName),
			})
		}
		diag.Error = diagnosticText(err.Error())
		return record(&Decision{Outcome: OutcomeAllow,
			Message: fmt.Sprintf("Hook 执行错误: %v", err)})
	}

	var decision Decision
	if err := json.Unmarshal(output, &decision); err != nil {
		diag.Error = diagnosticText(fmt.Sprintf("invalid hook JSON: %v", err))
		return record(&Decision{Outcome: OutcomeAllow})
	}

	return record(&decision)
}

func (e *Engine) recordDiagnostic(diag Diagnostic) {
	if e == nil {
		return
	}
	e.diagMu.Lock()
	defer e.diagMu.Unlock()
	e.diagnostics = append(e.diagnostics, diag)
	if len(e.diagnostics) > diagnosticLimit {
		start := len(e.diagnostics) - diagnosticLimit
		e.diagnostics = append([]Diagnostic(nil), e.diagnostics[start:]...)
	}
}

func hookCommandName(command string) string {
	parts := strings.Fields(strings.TrimSpace(command))
	if len(parts) == 0 {
		return ""
	}
	return filepath.Base(strings.Trim(parts[0], `"'`))
}

func diagnosticText(text string) string {
	text = strings.TrimSpace(text)
	if len(text) <= maxDiagnosticTextBytes {
		return text
	}
	return text[:maxDiagnosticTextBytes] + "..."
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

// DisabledRule disables loaded handlers by id, name, event, profile, source path, or command name.
type DisabledRule struct {
	ID         string   `json:"id,omitempty"`
	Name       string   `json:"name,omitempty"`
	EventName  string   `json:"event_name,omitempty"`
	Profile    string   `json:"profile,omitempty"`
	Profiles   []string `json:"profiles,omitempty"`
	SourcePath string   `json:"source_path,omitempty"`
	Command    string   `json:"command,omitempty"`
}

// ConfigFile Hook 配置文件格式
type ConfigFile struct {
	Profiles       []string       `json:"profiles,omitempty"`
	ActiveProfiles []string       `json:"active_profiles,omitempty"`
	Include        []string       `json:"include,omitempty"`
	Includes       []string       `json:"includes,omitempty"`
	Disabled       []DisabledRule `json:"disabled,omitempty"`
	Hooks          []Handler      `json:"hooks"`
}

// LoadFromConfig 从配置加载
func (e *Engine) LoadFromConfig(config ConfigFile) {
	e.RegisterAll(FilterHandlersForConfig(config))
}

type LoadOptions struct {
	Profiles []string
	Disabled []DisabledRule
}

func (c ConfigFile) profileSelection() []string {
	if len(c.ActiveProfiles) > 0 {
		return normalizeHookList(c.ActiveProfiles)
	}
	return normalizeHookList(c.Profiles)
}

func (c ConfigFile) includePaths() []string {
	return normalizeHookList(append(c.Includes, c.Include...))
}

// LoadFromFile loads hooks from a JSON config file.
func (e *Engine) LoadFromFile(path string) error {
	return e.LoadFromFileWithOptions(path, LoadOptions{})
}

// LoadFromFileWithOptions loads hooks from a JSON config file and applies profile/disabled filters.
func (e *Engine) LoadFromFileWithOptions(path string, opts LoadOptions) error {
	return e.loadFromFileWithOptions(path, opts, make(map[string]struct{}))
}

func (e *Engine) loadFromFileWithOptions(path string, opts LoadOptions, seen map[string]struct{}) error {
	cleanPath := filepath.Clean(path)
	if _, ok := seen[cleanPath]; ok {
		return nil
	}
	seen[cleanPath] = struct{}{}
	data, err := os.ReadFile(cleanPath)
	if err != nil {
		return err
	}
	var cfg ConfigFile
	if err := json.Unmarshal(data, &cfg); err != nil {
		return fmt.Errorf("解析 Hook 配置失败: %w", err)
	}

	effective := opts
	if len(effective.Profiles) == 0 {
		effective.Profiles = cfg.profileSelection()
	}

	baseDir := filepath.Dir(cleanPath)
	effective.Disabled = append(append([]DisabledRule(nil), effective.Disabled...), normalizeDisabledRules(baseDir, cfg.Disabled)...)
	for _, include := range cfg.includePaths() {
		if err := e.loadFromFileWithOptions(resolveHookIncludePath(baseDir, include), effective, seen); err != nil {
			return err
		}
	}
	for i := range cfg.Hooks {
		if cfg.Hooks[i].SourcePath == "" {
			cfg.Hooks[i].SourcePath = cleanPath
		}
	}
	e.RegisterAll(filterHandlers(cfg.Hooks, effective))
	return nil
}

func FilterHandlersForConfig(config ConfigFile) []Handler {
	return filterHandlers(config.Hooks, LoadOptions{
		Profiles: config.profileSelection(),
		Disabled: config.Disabled,
	})
}

func filterHandlers(handlers []Handler, opts LoadOptions) []Handler {
	profiles := normalizeHookList(opts.Profiles)
	out := make([]Handler, 0, len(handlers))
	for _, handler := range handlers {
		if hookDisabledByFlag(handler) {
			continue
		}
		if !hookMatchesProfiles(handler, profiles) {
			continue
		}
		if hookDisabledByRules(handler, opts.Disabled) {
			continue
		}
		out = append(out, handler)
	}
	return out
}

func hookDisabledByFlag(handler Handler) bool {
	if handler.Disabled {
		return true
	}
	return handler.Enabled != nil && !*handler.Enabled
}

func hookMatchesProfiles(handler Handler, active []string) bool {
	if len(active) == 0 || len(handler.Profiles) == 0 {
		return true
	}
	activeSet := make(map[string]struct{}, len(active))
	for _, profile := range active {
		activeSet[strings.ToLower(profile)] = struct{}{}
	}
	for _, profile := range handler.Profiles {
		if _, ok := activeSet[strings.ToLower(profile)]; ok {
			return true
		}
	}
	return false
}

func hookDisabledByRules(handler Handler, rules []DisabledRule) bool {
	for _, rule := range rules {
		if ruleDisablesHook(rule, handler) {
			return true
		}
	}
	return false
}

func ruleDisablesHook(rule DisabledRule, handler Handler) bool {
	matched := false
	if rule.ID != "" {
		if !strings.EqualFold(strings.TrimSpace(rule.ID), handler.ID) {
			return false
		}
		matched = true
	}
	if rule.Name != "" {
		if !strings.EqualFold(strings.TrimSpace(rule.Name), handler.Name) {
			return false
		}
		matched = true
	}
	if rule.EventName != "" {
		if !strings.EqualFold(strings.TrimSpace(rule.EventName), handler.EventName) {
			return false
		}
		matched = true
	}
	if rule.SourcePath != "" {
		if filepath.Clean(rule.SourcePath) != filepath.Clean(handler.SourcePath) {
			return false
		}
		matched = true
	}
	if rule.Command != "" {
		if !strings.EqualFold(strings.TrimSpace(rule.Command), hookCommandName(handler.Command)) {
			return false
		}
		matched = true
	}
	ruleProfiles := normalizeHookList(append(rule.Profiles, rule.Profile))
	if len(ruleProfiles) > 0 {
		matched = true
		if !hookProfilesIntersect(handler.Profiles, ruleProfiles) {
			return false
		}
	}
	return matched
}

func hookProfilesIntersect(hookProfiles, ruleProfiles []string) bool {
	if len(hookProfiles) == 0 {
		return false
	}
	ruleSet := make(map[string]struct{}, len(ruleProfiles))
	for _, profile := range ruleProfiles {
		ruleSet[strings.ToLower(profile)] = struct{}{}
	}
	for _, profile := range hookProfiles {
		if _, ok := ruleSet[strings.ToLower(profile)]; ok {
			return true
		}
	}
	return false
}

func resolveHookIncludePath(baseDir, include string) string {
	include = strings.TrimSpace(include)
	if include == "" {
		return include
	}
	if filepath.IsAbs(include) {
		return filepath.Clean(include)
	}
	return filepath.Clean(filepath.Join(baseDir, include))
}

func normalizeDisabledRules(baseDir string, rules []DisabledRule) []DisabledRule {
	out := make([]DisabledRule, 0, len(rules))
	for _, rule := range rules {
		rule.SourcePath = strings.TrimSpace(rule.SourcePath)
		if rule.SourcePath != "" && !filepath.IsAbs(rule.SourcePath) {
			rule.SourcePath = filepath.Join(baseDir, rule.SourcePath)
		}
		if rule.SourcePath != "" {
			rule.SourcePath = filepath.Clean(rule.SourcePath)
		}
		out = append(out, rule)
	}
	return out
}

func normalizeHookList(values []string) []string {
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
