package commands

import (
	"context"
	"fmt"
	"os"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"

	"github.com/z9-ai/z9/internal/models"
	"github.com/z9-ai/z9/internal/types"
)

// ============================================================================
// 命令系统 — 三种命令类型 + 优先级加载
// 参考: Claude Code commands.ts + loadAllCommands()
// ============================================================================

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

	// 回调函数
	OnCompact        func() error
	OnModelSwitch    func(modelID types.ModelID) error
	OnProviderSwitch func(provider types.ModelProvider) error
	GoalCreate       func(description string, tokenBudget uint32, sessionID string) (string, error)
	GoalList         func() []GoalInfo
	GoalResume       func(id string) error
	GoalComplete     func(id string) error
	GoalFail         func(id string, reason string) error
	SessionList      func() ([]types.Session, error)
}

// GoalInfo 目标信息（给命令层使用）
type GoalInfo struct {
	ID            string  `json:"id"`
	Description   string  `json:"description"`
	Status        string  `json:"status"`
	TokenProgress float64 `json:"token_progress"`
}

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
// BuiltinCommands — 所有内置命令（注入服务工厂）
// ============================================================================

// BuiltinCommands 内置命令
func BuiltinCommands(svc *ServiceContext) []*Command {
	return []*Command{
		{
			Def: CommandDef{Name: "/goal", Description: "启动目标驱动的自主编程循环",
				Type: PromptCommand, Category: CategoryGeneral,
				ArgumentHint: "<目标描述>",
				WhenToUse:    "当需要执行复杂的多步骤编程任务时使用",
				IsEnabled:    true, Priority: 100, Source: "builtin"},
			Handler: &goalHandler{svc: svc},
		},
		{
			Def: CommandDef{Name: "/review", Description: "代码审查当前变更",
				Type: PromptCommand, Category: CategoryCode,
				WhenToUse: "当需要审查代码变更、检查代码质量时使用",
				IsEnabled: true, Priority: 90, Source: "builtin"},
			Handler: &reviewHandler{},
		},
		{
			Def: CommandDef{Name: "/compact", Description: "压缩对话上下文",
				Type: LocalCommand, Category: CategorySystem,
				WhenToUse: "当对话历史过长、上下文窗口紧张时使用",
				IsEnabled: true, Priority: 80, Source: "builtin"},
			Handler: &compactHandler{svc: svc},
		},
		{
			Def: CommandDef{Name: "/init", Description: "初始化项目配置",
				Type: PromptCommand, Category: CategorySystem,
				ArgumentHint: "[项目名称]",
				WhenToUse:    "当首次使用或需要重新配置项目时使用",
				IsEnabled:    true, Priority: 70, Source: "builtin"},
			Handler: &initHandler{},
		},
		{
			Def: CommandDef{Name: "/doctor", Description: "诊断系统状态",
				Type: LocalCommand, Category: CategoryDebug,
				WhenToUse: "当遇到问题需要诊断环境配置时使用",
				IsEnabled: true, Priority: 60, Source: "builtin"},
			Handler: &doctorHandler{svc: svc},
		},
		{
			Def: CommandDef{Name: "/config", Aliases: []string{"/settings"},
				Description: "查看或修改配置",
				Type:        SlashCommand, Category: CategorySystem,
				WhenToUse: "当需要查看或修改项目/模型配置时使用",
				IsEnabled: true, Priority: 50, Source: "builtin"},
			Handler: &configHandler{svc: svc},
		},
		{
			Def: CommandDef{Name: "/model", Description: "切换或查看当前模型",
				Type: SlashCommand, Category: CategoryGeneral,
				ArgumentHint: "[模型名称]",
				WhenToUse:    "当需要切换 LLM 模型时使用",
				IsEnabled:    true, Priority: 40, Source: "builtin"},
			Handler: &modelHandler{svc: svc},
		},
		{
			Def: CommandDef{Name: "/history", Aliases: []string{"/sessions"},
				Description: "查看会话历史",
				Type:        LocalCommand, Category: CategoryGeneral,
				WhenToUse: "当需要查看或切换历史会话时使用",
				IsEnabled: true, Priority: 30, Source: "builtin"},
			Handler: &historyHandler{svc: svc},
		},
		{
			Def: CommandDef{Name: "/help", Aliases: []string{"/?"},
				Description: "显示帮助信息",
				Type:        LocalCommand, Category: CategoryGeneral,
				WhenToUse: "当需要查看可用命令和功能时使用",
				IsEnabled: true, Priority: 20, Source: "builtin"},
			Handler: &helpHandler{},
		},
		{
			Def: CommandDef{Name: "/clear",
				Description: "清空当前界面消息",
				Type:        LocalCommand, Category: CategoryGeneral,
				IsEnabled: true, Priority: 15, Source: "builtin"},
			Handler: &clearHandler{},
		},
		{
			Def: CommandDef{Name: "/exit", Aliases: []string{"/quit", "/q"},
				Description: "退出程序",
				Type:        LocalCommand, Category: CategoryGeneral,
				IsEnabled: true, Priority: 10, Source: "builtin"},
			Handler: &exitHandler{},
		},
	}
}

// ============================================================================
// /goal — 目标驱动自主循环
// ============================================================================

type goalHandler struct{ svc *ServiceContext }

func (h *goalHandler) Handle(ctx context.Context, args []string, sessionCtx CommandContext) (CommandResult, error) {
	svc := h.svc
	if sessionCtx.Services != nil {
		svc = sessionCtx.Services
	}
	if svc == nil || svc.GoalCreate == nil {
		return CommandResult{
			Content: "Goal 服务未初始化。",
			Action:  ActionContinue,
		}, nil
	}

	desc := strings.Join(args, " ")
	if desc == "" {
		desc = "执行编程任务"
	}

	id, err := svc.GoalCreate(desc, 100000, sessionCtx.SessionID)
	if err != nil {
		return CommandResult{Content: fmt.Sprintf("创建 Goal 失败: %v", err), Action: ActionContinue}, nil
	}

	prompt := goalExecutionPrompt(id, desc)
	metadata := map[string]any{"goal_id": id, "description": desc, "token_budget": 100000}
	if sessionCtx.SessionID != "" {
		metadata["session_id"] = sessionCtx.SessionID
	}
	return CommandResult{
		Content:  prompt,
		Action:   ActionContinue,
		Metadata: metadata,
	}, nil
}

func goalExecutionPrompt(id, description string) string {
	return fmt.Sprintf(`你正在执行 Z9 Goal。

Goal ID: %s
目标: %s

请围绕这个目标自主完成一次完整的编程任务闭环：
1. 先检查当前仓库状态和相关文件，理解现有实现。
2. 将目标拆成必要的子步骤，并按顺序推进。
3. 需要修改代码时，保持变更范围聚焦，并遵循项目现有风格。
4. 完成后运行相关测试或自检命令。
5. 最后用简洁总结说明完成内容、验证结果和剩余风险。

如果目标信息不足，请明确指出缺少什么输入，不要编造需求。`, id, description)
}

// ============================================================================
// /review — 代码审查
// ============================================================================

type reviewHandler struct{}

func (h *reviewHandler) Handle(ctx context.Context, args []string, sessionCtx CommandContext) (CommandResult, error) {
	prompt := `你正在进行代码审查。请系统性地检查当前工作目录中的所有代码变更：

1. **潜在 Bug** — 逻辑错误、空指针、数组越界、竞态条件
2. **安全问题** — 注入漏洞、认证缺陷、敏感信息泄露
3. **性能问题** — 不必要的分配、N+1 查询、阻塞操作
4. **可维护性** — 命名规范、函数长度、重复代码
5. **项目规范** — 是否遵循项目的编码标准和设计模式

对每个文件，请按严重程度排序（Critical > High > Medium > Low）。
对于 Critical 和 High 问题，提供具体的修复建议和代码示例。`

	return CommandResult{
		Content: prompt,
		Action:  ActionContinue,
	}, nil
}

// ============================================================================
// /compact — 压缩上下文
// ============================================================================

type compactHandler struct{ svc *ServiceContext }

func (h *compactHandler) Handle(ctx context.Context, args []string, sessionCtx CommandContext) (CommandResult, error) {
	svc := h.svc
	if sessionCtx.Services != nil {
		svc = sessionCtx.Services
	}
	if svc == nil || svc.OnCompact == nil {
		return CommandResult{
			Content: "Context Compaction 未初始化。请先启动对话。",
			Action:  ActionContinue,
		}, nil
	}

	if err := svc.OnCompact(); err != nil {
		return CommandResult{
			Content: fmt.Sprintf("压缩失败: %v", err),
			Action:  ActionContinue,
		}, nil
	}

	return CommandResult{
		Content:  "✅ 对话上下文已压缩。\n历史消息已被摘要替换，新的上下文窗口有更多空间。",
		Action:   ActionCompact,
		Metadata: map[string]any{"compacted": true},
	}, nil
}

// ============================================================================
// /init — 初始化项目
// ============================================================================

type initHandler struct{}

func (h *initHandler) Handle(ctx context.Context, args []string, sessionCtx CommandContext) (CommandResult, error) {
	projectName := strings.Join(args, " ")
	if projectName == "" {
		projectName = "z9-project"
	}

	wd := sessionCtx.WorkingDir
	if wd == "" {
		wd, _ = os.Getwd()
	}

	prompt := fmt.Sprintf(`你正在初始化一个新项目：「%s」

请完成以下步骤：
1. 分析当前目录 "%s" 的内容（调用 ls 工具）
2. 如果目录为空，创建项目基础结构（README、main 源文件等）
3. 生成符合项目规范的 .gitignore 文件
4. 如果检测到 Go/C/Rust/JS/Python 项目特征，创建对应的构建配置
5. 最后执行 /doctor 检查环境是否正常

注意：优先使用项目已有的文件结构和配置，不要覆盖现有的构建文件。`, projectName, wd)

	return CommandResult{
		Content: prompt,
		Action:  ActionContinue,
	}, nil
}

// ============================================================================
// /doctor — 系统诊断
// ============================================================================

type doctorHandler struct{ svc *ServiceContext }

func (h *doctorHandler) Handle(ctx context.Context, args []string, sessionCtx CommandContext) (CommandResult, error) {
	var sb strings.Builder
	sb.WriteString("┌─────────────────────────────────────────┐\n")
	sb.WriteString("│          Z9 系统诊断报告                  │\n")
	sb.WriteString("├─────────────────────────────────────────┤\n\n")

	sb.WriteString(fmt.Sprintf("Go 版本:     %s\n", runtime.Version()))
	sb.WriteString(fmt.Sprintf("操作系统:    %s/%s\n", runtime.GOOS, runtime.GOARCH))
	sb.WriteString(fmt.Sprintf("CPU 核心:    %d\n", runtime.NumCPU()))
	sb.WriteString(fmt.Sprintf("工作目录:    %s\n", sessionCtx.WorkingDir))

	if h.svc != nil {
		sb.WriteString(fmt.Sprintf("\n默认模型:    %s\n", h.svc.DefaultModel))
		sb.WriteString(fmt.Sprintf("默认 Provider: %s\n", h.svc.DefaultProvider))
		sb.WriteString(fmt.Sprintf("权限模式:    %s\n", h.svc.PermissionMode))
		sb.WriteString(fmt.Sprintf("沙箱层级:    %s\n", h.svc.SandboxLevel))
		sb.WriteString(fmt.Sprintf("数据目录:    %s\n", h.svc.DBPath))
		sb.WriteString(fmt.Sprintf("最大轮次:    %d\n", h.svc.MaxTurns))

		sb.WriteString("\n可用 Provider:\n")
		for _, p := range h.svc.ProviderList {
			models := models.ListModelsByProvider(p)
			sb.WriteString(fmt.Sprintf("  ✅ %-12s (%d 模型)\n", p, len(models)))
		}
	}

	sb.WriteString("\n└─────────────────────────────────────────┘\n")
	return CommandResult{Content: sb.String(), Action: ActionContinue}, nil
}

// ============================================================================
// /config — 查看/修改配置
// ============================================================================

type configHandler struct{ svc *ServiceContext }

func (h *configHandler) Handle(ctx context.Context, args []string, sessionCtx CommandContext) (CommandResult, error) {
	if h.svc == nil {
		return CommandResult{Content: "配置服务未初始化", Action: ActionContinue}, nil
	}

	if len(args) == 0 {
		var sb strings.Builder
		sb.WriteString("📋 当前配置:\n\n")
		sb.WriteString(fmt.Sprintf("  模型:        %s\n", h.svc.DefaultModel))
		sb.WriteString(fmt.Sprintf("  Provider:    %s\n", h.svc.DefaultProvider))
		sb.WriteString(fmt.Sprintf("  权限模式:    %s\n", h.svc.PermissionMode))
		sb.WriteString(fmt.Sprintf("  沙箱层级:    %s\n", h.svc.SandboxLevel))
		sb.WriteString(fmt.Sprintf("  最大轮次:    %d\n", h.svc.MaxTurns))
		sb.WriteString(fmt.Sprintf("  工作目录:    %s\n", h.svc.WorkingDir))
		sb.WriteString("\n使用 /config <key> <value> 修改配置\n")
		sb.WriteString("可用的 key: model, provider, permission_mode\n")
		return CommandResult{Content: sb.String(), Action: ActionContinue}, nil
	}

	key, val := args[0], ""
	if len(args) > 1 {
		val = args[1]
	}

	switch key {
	case "model":
		if h.svc.OnModelSwitch == nil {
			return CommandResult{Content: "模型切换尚未接入运行时，仅支持查看可用模型。", Action: ActionContinue}, nil
		}
		id := types.ModelID(val)
		if _, ok := models.GetModel(id); !ok {
			return CommandResult{Content: fmt.Sprintf("未知模型: %s。使用 /model list 查看可用模型。", val), Action: ActionContinue}, nil
		}
		if h.svc.OnModelSwitch != nil {
			if err := h.svc.OnModelSwitch(id); err != nil {
				return CommandResult{Content: fmt.Sprintf("切换模型失败: %v", err), Action: ActionContinue}, nil
			}
		}
		return CommandResult{Content: fmt.Sprintf("✅ 模型已切换为: %s", val), Action: ActionContinue}, nil

	case "permission_mode", "perm":
		return CommandResult{Content: "配置修改尚未接入运行时，仅支持查看配置。", Action: ActionContinue}, nil

	default:
		return CommandResult{Content: fmt.Sprintf("未知配置项: %s。可用: model, permission_mode", key), Action: ActionContinue}, nil
	}
}

// ============================================================================
// /model — 切换模型
// ============================================================================

type modelHandler struct{ svc *ServiceContext }

func (h *modelHandler) Handle(ctx context.Context, args []string, sessionCtx CommandContext) (CommandResult, error) {
	if h.svc == nil {
		return CommandResult{Content: "模型服务未初始化", Action: ActionContinue}, nil
	}

	if len(args) == 0 || (len(args) == 1 && args[0] == "list") {
		var sb strings.Builder
		sb.WriteString("📋 可用模型:\n\n")
		for _, p := range h.svc.ProviderList {
			models := models.ListModelsByProvider(p)
			if len(models) == 0 {
				continue
			}
			sb.WriteString(fmt.Sprintf("── %s ──\n", strings.ToUpper(string(p))))
			for _, m := range models {
				marker := "  "
				if m.ID == h.svc.DefaultModel {
					marker = "★ "
				}
				reason := ""
				if m.CanReason {
					reason = " 🧠"
				}
				sb.WriteString(fmt.Sprintf("%s%s (%s)%s — $%.2f/$%.2f per 1M\n",
					marker, m.Name, m.ID, reason, m.CostPer1MInput, m.CostPer1MOutput))
			}
			sb.WriteString("\n")
		}
		sb.WriteString("★ = 当前模型\n使用 /model <model-id> 切换模型\n")
		return CommandResult{Content: sb.String(), Action: ActionContinue}, nil
	}

	if h.svc.OnModelSwitch != nil {
		id := types.ModelID(args[0])
		if err := h.svc.OnModelSwitch(id); err != nil {
			return CommandResult{Content: fmt.Sprintf("切换失败: %v", err), Action: ActionContinue}, nil
		}
	}
	return CommandResult{Content: fmt.Sprintf("✅ 模型已切换为: %s", args[0]), Action: ActionContinue}, nil
}

// ============================================================================
// /history — 会话历史
// ============================================================================

type historyHandler struct{ svc *ServiceContext }

func (h *historyHandler) Handle(ctx context.Context, args []string, sessionCtx CommandContext) (CommandResult, error) {
	svc := h.svc
	if svc == nil {
		svc = sessionCtx.Services
	}
	if svc == nil || svc.SessionList == nil {
		return CommandResult{
			Content: "会话历史服务未初始化。\n当前会话: " + sessionCtx.SessionID,
			Action:  ActionContinue,
		}, nil
	}
	sessions, err := svc.SessionList()
	if err != nil {
		return CommandResult{Content: fmt.Sprintf("读取会话历史失败: %v", err), Action: ActionContinue}, nil
	}
	if len(args) > 0 {
		arg := strings.TrimSpace(args[0])
		if arg == "" || arg == "list" {
			return CommandResult{Content: formatSessionHistory(sessions, sessionCtx.SessionID), Action: ActionContinue}, nil
		}
		session, reason := resolveHistorySession(arg, sessions)
		if session == nil {
			return CommandResult{Content: reason, Action: ActionContinue}, nil
		}
		return CommandResult{
			Content: fmt.Sprintf("恢复会话: %s\nID: %s", session.Title, session.ID),
			Metadata: map[string]any{
				"restore_session_id": session.ID,
			},
			Action: ActionContinue,
		}, nil
	}
	return CommandResult{
		Content: formatSessionHistory(sessions, sessionCtx.SessionID),
		Action:  ActionContinue,
	}, nil
}

func formatSessionHistory(sessions []types.Session, currentID string) string {
	if len(sessions) == 0 {
		return "会话历史为空。"
	}
	var b strings.Builder
	b.WriteString("会话历史\n\n")
	limit := len(sessions)
	if limit > 20 {
		limit = 20
	}
	for i := 0; i < limit; i++ {
		session := sessions[i]
		marker := " "
		if session.ID == currentID {
			marker = "*"
		}
		title := strings.TrimSpace(session.Title)
		if title == "" {
			title = "未命名会话"
		}
		updated := session.UpdatedAt.Format("2006-01-02 15:04")
		shortID := session.ID
		if len(shortID) > 8 {
			shortID = shortID[:8]
		}
		fmt.Fprintf(&b, "%s %2d. %s  [%s]  消息:%d  更新:%s\n", marker, i+1, title, shortID, session.MessageCount, updated)
	}
	if len(sessions) > limit {
		fmt.Fprintf(&b, "\n仅显示最近 %d 个，会话总数: %d。\n", limit, len(sessions))
	}
	b.WriteString("\n使用 /sessions <序号或 session id> 恢复会话。")
	return b.String()
}

func resolveHistorySession(arg string, sessions []types.Session) (*types.Session, string) {
	if idx, err := strconv.Atoi(arg); err == nil {
		if idx >= 1 && idx <= len(sessions) {
			return &sessions[idx-1], ""
		}
		return nil, fmt.Sprintf("会话序号超出范围: %d", idx)
	}

	for i := range sessions {
		if sessions[i].ID == arg {
			return &sessions[i], ""
		}
	}

	var match *types.Session
	for i := range sessions {
		if strings.HasPrefix(sessions[i].ID, arg) {
			if match != nil {
				return nil, fmt.Sprintf("会话 ID 前缀不唯一: %s", arg)
			}
			match = &sessions[i]
		}
	}
	if match != nil {
		return match, ""
	}
	return nil, fmt.Sprintf("未找到会话: %s", arg)
}

// ============================================================================
// /help — 帮助
// ============================================================================

type helpHandler struct{}

func (h *helpHandler) Handle(ctx context.Context, args []string, sessionCtx CommandContext) (CommandResult, error) {
	return CommandResult{
		Content: `Z9 AI 编程智能体

命令列表:
  /goal     <描述>   启动目标驱动的自主编程循环
  /review            代码审查当前变更
  /compact           压缩对话上下文
  /init     [名称]   初始化项目配置
  /doctor            诊断系统状态
  /config   [key] [val] 查看或修改配置
  /model    [名称]   切换或查看当前模型
  /history           查看会话历史
  /help              显示此帮助
  /exit              退出程序

快捷键:
  Ctrl+C             中断当前操作 / 退出
  Ctrl+H             显示帮助`,
		Action: ActionContinue,
	}, nil
}

// ============================================================================
// /clear — 清空当前 UI 消息
// ============================================================================

type clearHandler struct{}

func (h *clearHandler) Handle(ctx context.Context, args []string, sessionCtx CommandContext) (CommandResult, error) {
	return CommandResult{
		Content:  "当前界面消息已清空。",
		Action:   ActionContinue,
		Metadata: map[string]any{"clear": true},
	}, nil
}

// ============================================================================
// /exit — 退出
// ============================================================================

type exitHandler struct{}

func (h *exitHandler) Handle(ctx context.Context, args []string, sessionCtx CommandContext) (CommandResult, error) {
	return CommandResult{Content: "再见！👋", Action: ActionAbort}, nil
}
