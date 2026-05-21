package commands

import (
	"context"
	"sort"
	"sync"

	"github.com/alaric-ai/alaric/internal/types"
)

// CommandType 命令类型
type CommandType string

const (
	PromptCommand   CommandType = "prompt"
	LocalCommand    CommandType = "local"
	SlashCommand    CommandType = "slash"
	InternalCommand CommandType = "internal"
)

// CommandCategory 命令分类
type CommandCategory string

const (
	CategoryGeneral CommandCategory = "general"
	CategoryCode    CommandCategory = "code"
	CategoryGit     CommandCategory = "git"
	CategoryDebug   CommandCategory = "debug"
	CategorySystem  CommandCategory = "system"
)

// ============================================================================
// Command 定义
// ============================================================================

// CommandDef 命令定义
type CommandDef struct {
	Name                   string          `json:"name"`
	Aliases                []string        `json:"aliases,omitempty"`
	Description            string          `json:"description"`
	Type                   CommandType     `json:"type"`
	Category               CommandCategory `json:"category"`
	ArgumentHint           string          `json:"argument_hint,omitempty"`
	WhenToUse              string          `json:"when_to_use"`
	IsHidden               bool            `json:"is_hidden,omitempty"`
	IsEnabled              bool            `json:"is_enabled"`
	DisableModelInvocation bool            `json:"disable_model_invocation,omitempty"`
	AllowedTools           []string        `json:"allowed_tools,omitempty"`
	Priority               int             `json:"priority"`
	Source                 string          `json:"source,omitempty"`
}

// CommandHandler 命令处理器接口
type CommandHandler interface {
	Handle(ctx context.Context, args []string, sessionCtx CommandContext) (CommandResult, error)
}

// CommandContext 命令执行上下文
type CommandContext struct {
	SessionID  string
	WorkingDir string
	Input      string
	Messages   []types.Message
	Services   *ServiceContext
}

// CommandResult 命令执行结果
type CommandResult struct {
	Content  string          `json:"content,omitempty"`
	Messages []types.Message `json:"messages,omitempty"`
	Metadata map[string]any  `json:"metadata,omitempty"`
	Action   Action          `json:"action"`
}

// Action 命令执行后的动作
type Action string

const (
	ActionContinue Action = "continue"
	ActionCompact  Action = "compact"
	ActionAbort    Action = "abort"
)

// ============================================================================
// Command 完整定义
// ============================================================================

// Command 完整命令
type Command struct {
	Def     CommandDef
	Handler CommandHandler
}

// ShouldRunHarness reports whether a command result should continue into the model loop.
func ShouldRunHarness(def CommandDef, result CommandResult) bool {
	if def.Type != PromptCommand || result.Content == "" {
		return false
	}
	if run, ok := result.Metadata["run_harness"].(bool); ok && !run {
		return false
	}
	return true
}

// ============================================================================
// Registry — 命令注册中心
// ============================================================================

// Registry 命令注册中心
type Registry struct {
	mu         sync.RWMutex
	commands   map[string]*Command
	byCategory map[CommandCategory][]string
}

// NewRegistry 创建命令注册中心
func NewRegistry() *Registry {
	return &Registry{
		commands:   make(map[string]*Command),
		byCategory: make(map[CommandCategory][]string),
	}
}

// Register 注册命令
func (r *Registry) Register(cmd *Command) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.commands[cmd.Def.Name] = cmd
	for _, alias := range cmd.Def.Aliases {
		r.commands[alias] = cmd
	}
	r.byCategory[cmd.Def.Category] = append(r.byCategory[cmd.Def.Category], cmd.Def.Name)
}

// RegisterAll 批量注册
func (r *Registry) RegisterAll(cmds []*Command) {
	for _, cmd := range cmds {
		r.Register(cmd)
	}
}

// Get 按名称获取命令
func (r *Registry) Get(name string) (*Command, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	cmd, ok := r.commands[name]
	return cmd, ok
}

// List 列出所有可用命令（按优先级排序）
func (r *Registry) List() []CommandDef {
	r.mu.RLock()
	defer r.mu.RUnlock()
	seen := make(map[string]bool)
	var defs []CommandDef
	for _, cmd := range r.commands {
		if seen[cmd.Def.Name] {
			continue
		}
		seen[cmd.Def.Name] = true
		if cmd.Def.IsEnabled && !cmd.Def.IsHidden {
			defs = append(defs, cmd.Def)
		}
	}
	sort.Slice(defs, func(i, j int) bool { return defs[i].Priority > defs[j].Priority })
	return defs
}

// ListModelUsable 列出 LLM 可调用的命令
func (r *Registry) ListModelUsable() []CommandDef {
	r.mu.RLock()
	defer r.mu.RUnlock()
	seen := make(map[string]bool)
	var defs []CommandDef
	for _, cmd := range r.commands {
		if seen[cmd.Def.Name] {
			continue
		}
		seen[cmd.Def.Name] = true
		if cmd.Def.IsEnabled && !cmd.Def.DisableModelInvocation &&
			(cmd.Def.Type == PromptCommand || cmd.Def.Type == SlashCommand) {
			defs = append(defs, cmd.Def)
		}
	}
	return defs
}

// ============================================================================
