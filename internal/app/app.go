package app

import (
	"context"
	"fmt"
	"log/slog"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/alaric-ai/alaric/internal/agent"
	"github.com/alaric-ai/alaric/internal/automation"
	"github.com/alaric-ai/alaric/internal/commands"
	"github.com/alaric-ai/alaric/internal/config"
	"github.com/alaric-ai/alaric/internal/db"
	"github.com/alaric-ai/alaric/internal/goal"
	"github.com/alaric-ai/alaric/internal/hooks"
	"github.com/alaric-ai/alaric/internal/lsp"
	"github.com/alaric-ai/alaric/internal/mcp"
	"github.com/alaric-ai/alaric/internal/permission"
	alaricplugin "github.com/alaric-ai/alaric/internal/plugin"
	"github.com/alaric-ai/alaric/internal/provider"
	"github.com/alaric-ai/alaric/internal/safety"
	"github.com/alaric-ai/alaric/internal/sandbox"
	"github.com/alaric-ai/alaric/internal/skills"
	"github.com/alaric-ai/alaric/internal/tools"
	"github.com/alaric-ai/alaric/internal/vault"
	"github.com/alaric-ai/alaric/internal/worktree"
)

// ============================================================================
// App — 依赖注入容器，组装所有服务
// 参考: OpenCode app/app.go
// ============================================================================

// App 应用实例
type App struct {
	Config            *config.Config
	DB                *db.DB
	MultiProvider     *provider.MultiProvider
	ToolExecutor      *tools.ToolExecutor
	CommandRegistry   *commands.Registry
	AgentRegistry     *agent.Registry
	AgentMailbox      *agent.Mailbox
	AgentOrchestrator *agent.Orchestrator
	WorktreeManager   *worktree.Manager // per-agent git worktree isolation
	AutomationStore   *automation.Store // cron-triggered automation schedules
	automationStop    func()            // stops cron loop
	GoalManager       *goal.GoalManager
	GoalScheduler     *goal.Scheduler
	CommandServices   *commands.ServiceContext
	HookEngine        *hooks.Engine
	ToolRuntime       *ToolRuntime
	PermissionEngine  *permission.Engine
	FileChecker       *safety.FileChecker
	ExecPolicy        *safety.ExecPolicy
	SandboxManager    *sandbox.Manager
	SkillManager      *skills.Manager
	LSPManager        *lsp.Manager
	MCPManager        *mcp.Manager
	Diagnostics       DiagnosticProvider
	Vault             *vault.Vault
	PluginRegistry    *alaricplugin.Registry

	goalRunsMu     sync.Mutex
	activeGoalRuns map[string]string
}

type DiagnosticProvider interface {
	BuildDiagnosticsSummary() *lsp.DiagnosticSummary
}

// New 创建应用实例
func New(cfg *config.Config) (*App, error) {
	app := &App{Config: cfg}

	// 1. 初始化数据库
	var err error
	app.DB, err = db.Connect(cfg.DataDir)
	if err != nil {
		return nil, fmt.Errorf("数据库初始化失败: %w", err)
	}

	// 2. 初始化多 Provider
	app.MultiProvider = provider.NewMultiProvider()
	var providerErrors []string
	for _, pcfg := range cfg.Providers {
		if pcfg.Model.ID == "" {
			continue
		}
		p, err := provider.NewProvider(pcfg.Model.Provider, pcfg)
		if err != nil {
			providerErrors = append(providerErrors, fmt.Sprintf("%s: %v", pcfg.Model.Provider, err))
			continue
		}
		app.MultiProvider.Register(p)
	}
	if app.MultiProvider.Count() == 0 {
		if len(providerErrors) > 0 {
			return nil, fmt.Errorf("所有 Provider 初始化失败: %s", strings.Join(providerErrors, "; "))
		}
		return nil, fmt.Errorf("没有配置任何可用的 Provider，请在 .alaric.toml 中配置或设置环境变量")
	}

	// 3. 初始化工具执行器
	// 4. 初始化权限引擎
	app.PermissionEngine = permission.NewEngine(cfg.PermissionMode)
	app.PermissionEngine.AddRules(permission.DefaultDenyRules())
	app.PermissionEngine.AddRules(permission.DefaultAllowRules())
	app.PermissionEngine.AddRules(permission.SafeGitRules())
	app.PermissionEngine.AddRules(permission.SafeNpmRules())
	app.PermissionEngine.AddRules(permission.SafeBuildRules())

	// 5. 初始化安全检查
	app.FileChecker = safety.DefaultFileChecker()
	app.FileChecker.WritableRoots = []string{cfg.WorkingDir}

	app.ExecPolicy = safety.NewExecPolicy()
	app.HookEngine = hooks.NewEngine()
	if err := app.loadHookConfig(); err != nil {
		return nil, err
	}

	// 6. 初始化沙箱（优先从 DB 加载 EnvironmentProfile）
	var sboxConfig sandbox.Config
	if app.DB != nil {
		activeProfile, err := app.DB.GetActiveEnvironmentProfile()
		if err == nil && activeProfile != nil {
			sboxConfig = sandbox.ConfigFromProfile(*activeProfile)
			sboxConfig.Enabled = cfg.SandboxEnabled
		}
	}
	if sboxConfig.Level == 0 {
		sboxConfig = sandbox.DefaultConfig()
		sboxConfig.Enabled = cfg.SandboxEnabled
		sboxConfig.ReadablePaths = []string{cfg.WorkingDir}
		sboxConfig.WritablePaths = []string{cfg.WorkingDir}
	}
	app.SandboxManager = sandbox.NewManager(sboxConfig)
	app.ToolRuntime = &ToolRuntime{
		SandboxManager: app.SandboxManager,
		HookEngine:     app.HookEngine,
		FileChecker:    app.FileChecker,
	}

	// 6.5 初始化 Vault（凭证引用模型）
	app.Vault = vault.New()
	app.syncVaultFromProviders()

	// 7. 初始化 Agent 注册表
	app.AgentRegistry = agent.NewRegistry()
	app.AgentMailbox = agent.NewMailbox()
	app.AgentOrchestrator = agent.NewOrchestrator(app.AgentRegistry, app.DB)
	// Wire worktree isolation: each spawned agent runs in its own git worktree
	if cfg.WorkingDir != "" {
		if wm, err := worktree.NewManager(cfg.WorkingDir); err == nil {
			app.WorktreeManager = wm
			app.AgentOrchestrator.SetWorktreeManager(wm, app.AllToolsForDir)
		}
	}
	app.GoalManager = goal.NewManager()
	app.GoalScheduler = goal.NewScheduler(app.GoalManager, 30*time.Second)
	app.SkillManager = skills.NewManager(projectSkillRoots(cfg.WorkingDir, cfg.SkillRoots), 12000)
	app.LSPManager = lsp.NewManager(cfg.WorkingDir, lspConfigsFromProject(cfg.LSPServers))
	app.MCPManager = mcp.NewManager(context.Background(), cfg.MCPServers)
	app.Diagnostics = app.LSPManager
	app.ToolRuntime.Diagnostics = app.LSPManager
	app.ToolExecutor = tools.NewToolExecutor(app.AllTools())
	if err := app.loadPersistedGoals(); err != nil {
		return nil, fmt.Errorf("加载 Goal 状态失败: %w", err)
	}

	// 8. 初始化命令注册中心
	app.CommandRegistry = commands.NewRegistry()
	app.CommandServices = app.buildServiceContext()
	app.CommandRegistry.RegisterAll(commands.BuiltinCommands(app.CommandServices))
	app.GoalScheduler.SetRunner(app.runScheduledGoal)
	app.GoalScheduler.Start()

	// 9. Automation store & cron loop
	if store, err := automation.NewStore(filepath.Join(cfg.DataDir, "automations")); err == nil {
		app.AutomationStore = store
		app.automationStop = automation.StartCronLoop(store, app.enqueueAutomationGoal)
	}

	// 加载 Plugin 插件
	app.PluginRegistry = alaricplugin.NewRegistry()
	for _, p := range cfg.PluginLoad {
		pluginPath := resolveConfiguredPath(cfg.WorkingDir, p)
		if err := alaricplugin.LoadFile(app.PluginRegistry, pluginPath, nil); err != nil {
			slog.Error("app.plugin_load_failed",
				"path", pluginPath,
				"error", err,
			)
		}
	}
	// 将插件工具注入到 ToolExecutor
	for _, t := range app.PluginRegistry.AllTools() {
		app.ToolExecutor.Add(t)
	}
	// 将插件命令注册到 CommandRegistry
	for _, cmd := range app.PluginRegistry.AllCommands() {
		cmdCopy := cmd
		app.CommandRegistry.Register(&cmdCopy)
	}

	return app, nil
}

// Shutdown gracefully closes long-lived services.
func (a *App) Shutdown() error {
	if a.GoalScheduler != nil {
		a.GoalScheduler.Stop()
	}
	if a.automationStop != nil {
		a.automationStop()
	}
	if a.LSPManager != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		_ = a.LSPManager.Shutdown(ctx)
		cancel()
	}
	if a.MCPManager != nil {
		if err := a.MCPManager.Close(); err != nil {
			slog.Warn("mcp: manager close failed during shutdown", "error", err)
		}
	}
	if a.DB != nil {
		return a.DB.Close()
	}
	return nil
}
