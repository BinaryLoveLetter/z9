package app

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/alaric-ai/alaric/internal/agent"
	"github.com/alaric-ai/alaric/internal/automation"
	"github.com/alaric-ai/alaric/internal/commands"
	"github.com/alaric-ai/alaric/internal/config"
	"github.com/alaric-ai/alaric/internal/db"
	"github.com/alaric-ai/alaric/internal/goal"
	"github.com/alaric-ai/alaric/internal/harness"
	"github.com/alaric-ai/alaric/internal/hooks"
	"github.com/alaric-ai/alaric/internal/lsp"
	"github.com/alaric-ai/alaric/internal/mcp"
	"github.com/alaric-ai/alaric/internal/permission"
	alaricplugin "github.com/alaric-ai/alaric/internal/plugin"
	"github.com/alaric-ai/alaric/internal/provider"
	"github.com/alaric-ai/alaric/internal/safego"
	"github.com/alaric-ai/alaric/internal/safety"
	"github.com/alaric-ai/alaric/internal/sandbox"
	"github.com/alaric-ai/alaric/internal/skills"
	"github.com/alaric-ai/alaric/internal/tools"
	"github.com/alaric-ai/alaric/internal/types"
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
		if err := alaricplugin.LoadFile(app.PluginRegistry, p, nil); err != nil {
			slog.Error("app.plugin_load_failed",
				"path", p,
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

// NewHarness 创建编排引擎（自动创建或恢复 Session）
func (a *App) NewHarness(sessionID *string, maxTurns int) (*harness.Harness, *types.Session, error) {
	defaultProvider, err := a.defaultHarnessProvider()
	if err != nil {
		return nil, nil, fmt.Errorf("没有可用的 Provider: %w", err)
	}

	var opts []harness.Option
	if a.Config != nil && a.Config.ModelRouting.Enabled {
		if plannerProvider, _, ok := a.providerForModelRoute(config.ModelRoutePlanner); ok {
			defaultProvider = plannerProvider
		}
		if executorProvider, _, ok := a.providerForModelRoute(config.ModelRouteExecutor); ok {
			opts = append(opts, harness.WithRouter(executorProvider))
		}
	}

	var session *types.Session
	sid := ""
	if sessionID != nil {
		sid = *sessionID
	}

	if a.DB != nil {
		if sid != "" {
			s, err := a.DB.GetSession(sid)
			if err == nil {
				session = s
			}
		}
		if session == nil {
			title := fmt.Sprintf("会话 %s", time.Now().Format("01-02 15:04"))
			s, err := a.DB.CreateSession(nil, title)
			if err == nil {
				session = s
				sid = s.ID
			}
		}
	}

	systemPrompt := "你是 Alaric，一个高效的 AI 编程智能体。你帮助用户完成软件工程任务。\n\n行为准则:\n- 始终用简体中文回复用户\n- 工具操作成功后不要再次验证（如不要 read 刚 write 的文件，不要 ls 刚创建的目录）\n- 当任务完成时直接总结结果，避免多余的检查步骤\n- 优先使用尽可能少的工具调用完成任务"
	if skillPrompt := a.skillPrompt(); skillPrompt != "" {
		systemPrompt += "\n\n" + skillPrompt
	}
	if diagnosticPrompt := a.diagnosticPrompt(); diagnosticPrompt != "" {
		systemPrompt += "\n\n" + diagnosticPrompt
	}

	h := harness.New(defaultProvider, systemPrompt, a.AllTools(), a.DB, sid, maxTurns, a.Config.MaxToolCallsPerTurn, a.Config.PermissionMode, a.PermissionEngine, opts...)
	h.SetRuntime(a.ToolRuntime)
	if a.DB != nil && session != nil {
		if messages, err := a.DB.GetMessages(session.ID); err == nil && len(messages) > 0 {
			h.SetMessages(messages)
		}
	}
	return h, session, nil
}

// allTools returns builtin tools plus connected MCP tools.
func (a *App) AllTools() []tools.Tool {
	if a == nil || a.Config == nil {
		return nil
	}
	tls := tools.BuiltinTools(a.Config.WorkingDir)
	a.injectVisionService(tls)
	if a.MCPManager != nil {
		tls = append(tls, a.MCPManager.Tools()...)
	}
	return tls
}

// AllToolsForDir is the factory used by the orchestrator to create per-agent
// tool instances bound to a specific worktree directory. MCP tools are shared
// (they don't depend on a working directory).
func (a *App) AllToolsForDir(workDir string) []tools.Tool {
	if a == nil {
		return nil
	}
	tls := tools.BuiltinTools(workDir)
	a.injectVisionService(tls)
	if a.MCPManager != nil {
		tls = append(tls, a.MCPManager.Tools()...)
	}
	return tls
}

func (a *App) injectVisionService(tls []tools.Tool) {
	if a == nil || a.Config == nil || !a.Config.Vision.Enabled {
		return
	}
	service := a.newVisionService()
	if service == nil {
		return
	}
	for _, tool := range tls {
		if browser, ok := tool.(*tools.BrowserTool); ok {
			browser.SetVisionService(service)
		}
	}
}

func (a *App) newVisionService() types.VisionService {
	if a == nil || a.Config == nil || !a.Config.Vision.Enabled {
		return nil
	}
	vcfg := a.Config.Vision
	switch vcfg.Provider {
	case types.ProviderAnthropic:
		return provider.NewAnthropicVisionService(provider.AnthropicVisionConfig{
			APIKey:        vcfg.APIKey,
			BaseURL:       vcfg.BaseURL,
			Model:         string(vcfg.Model),
			Provider:      vcfg.Provider,
			MaxImageBytes: vcfg.MaxImageBytes,
		})
	case "", types.ProviderOpenAI, types.ProviderOpenRouter, types.ProviderXAI:
		return provider.NewOpenAIVisionService(provider.OpenAIVisionConfig{
			APIKey:        vcfg.APIKey,
			BaseURL:       vcfg.BaseURL,
			Model:         string(vcfg.Model),
			Provider:      vcfg.Provider,
			Detail:        vcfg.Detail,
			MaxImageBytes: vcfg.MaxImageBytes,
		})
	case types.ProviderGemini:
		service, err := provider.NewGeminiVisionService(context.Background(), provider.GeminiVisionConfig{
			APIKey:        vcfg.APIKey,
			BaseURL:       vcfg.BaseURL,
			Model:         string(vcfg.Model),
			Provider:      vcfg.Provider,
			MaxImageBytes: vcfg.MaxImageBytes,
		})
		if err != nil {
			return nil
		}
		return service
	default:
		return nil
	}
}

// ApplyEnvironmentProfile 应用指定环境配置到当前沙箱
func (a *App) ApplyEnvironmentProfile(profileID string) error {
	if a.DB == nil {
		return fmt.Errorf("database not available")
	}
	profile, err := a.DB.GetEnvironmentProfile(profileID)
	if err != nil {
		return fmt.Errorf("get profile failed: %w", err)
	}
	if err := a.DB.ActivateEnvironmentProfile(profileID); err != nil {
		return fmt.Errorf("activate profile failed: %w", err)
	}
	sboxConfig := sandbox.ConfigFromProfile(*profile)
	sboxConfig.Enabled = a.SandboxManager != nil && a.SandboxManager.Status().Enabled
	a.SandboxManager = sandbox.NewManager(sboxConfig)
	if a.ToolRuntime != nil {
		a.ToolRuntime.SandboxManager = a.SandboxManager
	}
	return nil
}

// syncVaultFromProviders 从 Provider 配置同步凭证元数据到 Vault
func (a *App) syncVaultFromProviders() {
	if a.Vault == nil || a.Config == nil {
		return
	}
	for _, d := range provider.DetectableProviders {
		entry := a.Vault.ResolveCredential(d.Provider)
		if a.DB != nil {
			persisted, err := a.DB.ListVaultEntriesByScope(vault.ScopeProvider)
			if err == nil {
				for _, pe := range persisted {
					if pe.Provider == string(d.Provider) {
						entry.ID = pe.ID
						entry.CreatedAt = pe.CreatedAt
						break
					}
				}
			}
			if entry.ID == "" {
				_ = a.DB.SaveVaultEntry(&entry)
			} else {
				_ = a.DB.SaveVaultEntry(&entry)
			}
		}
		a.Vault.Register(entry)
	}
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
		_ = a.MCPManager.Close()
	}
	if a.DB != nil {
		return a.DB.Close()
	}
	return nil
}

// ToolRuntime bridges app-level services into tool execution without coupling tools to App.
type ToolRuntime struct {
	SandboxManager *sandbox.Manager
	HookEngine     *hooks.Engine
	Diagnostics    interface {
		RefreshFromTool(context.Context, types.ToolHookData, types.ToolResult) error
	}
	Permission types.PermissionRequester
}

func (r *ToolRuntime) PrepareCommand(ctx context.Context, cmd *exec.Cmd) (*exec.Cmd, error) {
	if r == nil || r.SandboxManager == nil {
		return cmd, nil
	}
	return r.SandboxManager.Prepare(ctx, cmd)
}

func (r *ToolRuntime) CleanupCommand(cmd *exec.Cmd) {
	if r == nil || r.SandboxManager == nil {
		return
	}
	r.SandboxManager.CleanupCommand(cmd)
}

func (r *ToolRuntime) PreToolUse(ctx context.Context, data types.ToolHookData) types.HookDecision {
	if r == nil || r.HookEngine == nil {
		return types.HookDecision{Outcome: "allow"}
	}
	decision := r.HookEngine.OnPreToolUse(ctx, hooks.PreToolUseData{
		ToolName:  data.ToolName,
		Input:     data.Input,
		SessionID: data.SessionID,
	})
	return types.HookDecision{
		Outcome:      string(decision.Outcome),
		Message:      decision.Message,
		ModifiedData: decision.ModifiedData,
	}
}

func (r *ToolRuntime) PostToolUse(ctx context.Context, data types.ToolHookData, result types.ToolResult) {
	if r == nil {
		return
	}
	if r.HookEngine != nil {
		output := result.Content
		if result.IsError && result.Error != "" {
			output = result.Error
		}
		_ = r.HookEngine.OnPostToolUse(ctx, hooks.PostToolUseData{
			ToolName:  data.ToolName,
			Input:     data.Input,
			Output:    output,
			IsError:   result.IsError,
			SessionID: data.SessionID,
		})
	}
	if r.Diagnostics != nil {
		_ = r.Diagnostics.RefreshFromTool(ctx, data, result)
	}
}

func (r *ToolRuntime) RequestPermission(ctx context.Context, data types.PermissionRequestData) types.PermissionDecision {
	if r != nil && r.Permission != nil {
		return r.Permission.RequestPermission(ctx, data)
	}
	return types.PermissionDecision{
		Behavior: "deny",
		Reason:   "interactive permission approval is unavailable",
	}
}

func (a *App) loadHookConfig() error {
	if a == nil || a.Config == nil || a.HookEngine == nil {
		return nil
	}
	if len(a.Config.Hooks) > 0 {
		handlers, err := hookHandlersFromConfig(a.Config.Hooks, filepath.Join(a.Config.WorkingDir, ".alaric.toml"), a.Config.HookProfiles, a.Config.HookDisabled)
		if err != nil {
			return fmt.Errorf("加载 .alaric.toml Hook 配置失败: %w", err)
		}
		a.HookEngine.RegisterAll(handlers)
	}
	for _, include := range a.Config.HookIncludes {
		if err := a.HookEngine.LoadFromFileWithOptions(include, hookLoadOptions(a.Config.HookProfiles, a.Config.HookDisabled)); err != nil {
			return fmt.Errorf("加载 Hook include 配置失败: %w", err)
		}
	}

	path := filepath.Join(a.Config.WorkingDir, ".alaric", "hooks.json")
	if _, err := os.Stat(path); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return fmt.Errorf("读取 Hook 配置失败: %w", err)
	}
	if err := a.HookEngine.LoadFromFileWithOptions(path, hookLoadOptions(a.Config.HookProfiles, a.Config.HookDisabled)); err != nil {
		return fmt.Errorf("加载 Hook 配置失败: %w", err)
	}
	return nil
}

func hookHandlersFromConfig(entries []config.HookConfig, defaultSourcePath string, profiles []string, disabled []config.HookDisabledRule) ([]hooks.Handler, error) {
	handlers := make([]hooks.Handler, 0, len(entries))
	for i, entry := range entries {
		payload := map[string]any{
			"id":         entry.ID,
			"name":       entry.Name,
			"event_name": entry.EventName,
			"command":    entry.Command,
			"matcher":    entry.Matcher,
			"env":        entry.Env,
			"profile":    entry.Profile,
			"profiles":   entry.Profiles,
			"disabled":   entry.Disabled,
		}
		if entry.Enabled != nil {
			payload["enabled"] = *entry.Enabled
		}
		if entry.Timeout != "" {
			payload["timeout"] = entry.Timeout
		}
		if entry.TimeoutMS > 0 {
			payload["timeout_ms"] = entry.TimeoutMS
		}
		if entry.TimeoutSeconds > 0 {
			payload["timeout_seconds"] = entry.TimeoutSeconds
		}
		sourcePath := entry.SourcePath
		if sourcePath == "" {
			sourcePath = defaultSourcePath
		}
		if sourcePath != "" {
			payload["source_path"] = sourcePath
		}

		data, err := json.Marshal(payload)
		if err != nil {
			return nil, fmt.Errorf("第 %d 个 Hook 配置编码失败: %w", i+1, err)
		}
		var handler hooks.Handler
		if err := json.Unmarshal(data, &handler); err != nil {
			return nil, fmt.Errorf("第 %d 个 Hook 配置无效: %w", i+1, err)
		}
		handlers = append(handlers, handler)
	}
	cfg := hooks.ConfigFile{Hooks: handlers}
	cfg.Profiles = profiles
	cfg.Disabled = hookDisabledRules(disabled)
	return hooks.FilterHandlersForConfig(cfg), nil
}

func hookLoadOptions(profiles []string, disabled []config.HookDisabledRule) hooks.LoadOptions {
	return hooks.LoadOptions{
		Profiles: profiles,
		Disabled: hookDisabledRules(disabled),
	}
}

func hookDisabledRules(rules []config.HookDisabledRule) []hooks.DisabledRule {
	out := make([]hooks.DisabledRule, 0, len(rules))
	for _, rule := range rules {
		out = append(out, hooks.DisabledRule{
			ID:         rule.ID,
			Name:       rule.Name,
			EventName:  rule.EventName,
			Profile:    rule.Profile,
			Profiles:   append([]string(nil), rule.Profiles...),
			SourcePath: rule.SourcePath,
			Command:    rule.Command,
		})
	}
	return out
}

func projectSkillRoots(workingDir string, extraRoots []string) []string {
	if workingDir == "" {
		return uniqueSkillRoots(extraRoots)
	}
	roots := []string{filepath.Join(workingDir, ".alaric", "skills")}
	roots = append(roots, extraRoots...)
	return uniqueSkillRoots(roots)
}

func uniqueSkillRoots(roots []string) []string {
	seen := make(map[string]struct{}, len(roots))
	out := make([]string, 0, len(roots))
	for _, root := range roots {
		root = strings.TrimSpace(root)
		if root == "" {
			continue
		}
		root = filepath.Clean(root)
		key := root
		if vol := filepath.VolumeName(key); vol != "" {
			key = strings.ToLower(vol) + key[len(vol):]
		}
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, root)
	}
	return out
}

func lspConfigsFromProject(servers map[string]config.LSPServerConfig) []lsp.ServerConfig {
	if len(servers) == 0 {
		return nil
	}
	names := make([]string, 0, len(servers))
	for name := range servers {
		names = append(names, name)
	}
	sort.Strings(names)

	out := make([]lsp.ServerConfig, 0, len(names))
	for _, name := range names {
		server := servers[name]
		enabled := true
		if server.Enabled != nil {
			enabled = *server.Enabled
		}
		patterns := append([]string(nil), server.FilePatterns...)
		for _, ext := range server.Extensions {
			if pattern := lspExtensionPattern(ext); pattern != "" {
				patterns = append(patterns, pattern)
			}
		}
		out = append(out, lsp.ServerConfig{
			Name:         name,
			LanguageID:   server.LanguageID,
			Command:      server.Command,
			Args:         append([]string(nil), server.Args...),
			FilePatterns: uniqueLSPPatterns(patterns),
			Enabled:      enabled,
			Source:       "project",
		})
	}
	return out
}

func lspExtensionPattern(ext string) string {
	ext = strings.TrimSpace(ext)
	if ext == "" {
		return ""
	}
	if strings.ContainsAny(ext, "*?[") {
		return ext
	}
	ext = strings.TrimPrefix(ext, ".")
	if ext == "" {
		return ""
	}
	return "*." + ext
}

func uniqueLSPPatterns(patterns []string) []string {
	seen := make(map[string]struct{}, len(patterns))
	out := make([]string, 0, len(patterns))
	for _, pattern := range patterns {
		pattern = strings.TrimSpace(pattern)
		if pattern == "" {
			continue
		}
		key := strings.ToLower(pattern)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, pattern)
	}
	return out
}

func (a *App) skillPrompt() string {
	if a == nil || a.SkillManager == nil {
		return ""
	}
	return strings.TrimSpace(a.SkillManager.GetPrompt())
}

func (a *App) diagnosticPrompt() string {
	if a == nil || a.Diagnostics == nil {
		return ""
	}
	summary := a.Diagnostics.BuildDiagnosticsSummary()
	if summary == nil {
		return ""
	}
	return strings.TrimSpace(summary.ToPromptInjection())
}

func (a *App) loadPersistedGoals() error {
	if a == nil || a.DB == nil || a.GoalManager == nil {
		return nil
	}
	records, err := a.DB.ListGoals()
	if err != nil {
		return err
	}
	for _, rec := range records {
		// Reset stuck "active" goals to "paused" so scheduler can re-enqueue
		if rec.Goal != nil && rec.Goal.Status == goal.StatusActive {
			rec.Goal.Pause()
		}
		a.GoalManager.Upsert(rec.Goal)
	}
	// Re-enqueue resumable goals on restart
	if a.GoalScheduler != nil {
		a.GoalScheduler.Tick()
	}
	return nil
}

func (a *App) findGoal(id string) (*goal.Goal, error) {
	if id == "" {
		return nil, fmt.Errorf("goal id is required")
	}
	if a != nil && a.GoalManager != nil {
		if g, ok := a.GoalManager.Get(id); ok {
			return g, nil
		}
	}
	if a != nil && a.DB != nil {
		rec, err := a.DB.GetGoal(id)
		if err == nil {
			if a.GoalManager != nil {
				a.GoalManager.Upsert(rec.Goal)
			}
			return rec.Goal, nil
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return nil, err
		}
	}
	return nil, fmt.Errorf("goal not found: %s", id)
}

func (a *App) saveGoal(g *goal.Goal, sessionID string) error {
	if a == nil || a.DB == nil || g == nil {
		return nil
	}
	return a.DB.SaveGoal(g, sessionID)
}

func (a *App) bindGoalFromMetadata(metadata map[string]any, sessionID string) error {
	if a == nil || sessionID == "" || metadata == nil {
		return nil
	}
	goalID, _ := metadata["goal_id"].(string)
	if goalID == "" {
		return nil
	}
	g, err := a.findGoal(goalID)
	if err != nil {
		return err
	}
	return a.saveGoal(g, sessionID)
}

func goalInfoFromSnapshot(snap goal.Snapshot, sessionID string) commands.GoalInfo {
	return commands.GoalInfo{
		ID:            snap.ID,
		ParentID:      snap.ParentID,
		SessionID:     sessionID,
		Description:   snap.Description,
		Status:        string(snap.Status),
		TokenProgress: snap.Accounting.ProgressPercent(),
		TokenCount:    snap.Accounting.TokenCount,
		TokenBudget:   snap.Accounting.TokenBudget,
		Checkpoint:    snap.CheckpointToken,
		HasCheckpoint: snap.CheckpointData != "",
		LastActiveAt:  snap.Accounting.LastActiveAt,
		Steps:         goalStepInfosFromSnapshot(snap.Steps),
	}
}

func goalStepInfosFromSnapshot(steps []goal.GoalStep) []commands.GoalStepInfo {
	if len(steps) == 0 {
		return nil
	}
	out := make([]commands.GoalStepInfo, len(steps))
	for i, step := range steps {
		out[i] = goalStepInfoFromStep(step)
	}
	return out
}

func goalStepInfoFromStep(step goal.GoalStep) commands.GoalStepInfo {
	return commands.GoalStepInfo{
		ID:          step.ID,
		Title:       step.Title,
		Status:      string(step.Status),
		Detail:      step.Detail,
		Attempt:     step.Attempt,
		CreatedAt:   step.CreatedAt,
		UpdatedAt:   step.UpdatedAt,
		CompletedAt: step.CompletedAt,
		LastError:   step.LastError,
	}
}

// ============================================================================
// buildServiceContext — 构建命令服务上下文
// ============================================================================

func (a *App) buildServiceContext() *commands.ServiceContext {
	svc := &commands.ServiceContext{
		WorkingDir:      a.Config.WorkingDir,
		DefaultModel:    a.Config.DefaultModel,
		DefaultProvider: a.Config.DefaultProvider,
		ProviderList:    a.MultiProvider.List(),
		PermissionMode:  a.Config.PermissionMode,
		SandboxLevel:    a.SandboxManager.Level().String(),
		DBPath:          a.Config.DataDir,
		MaxTurns:        a.Config.MaxTurns,
		ModelRuntime: func() commands.ModelRuntimeSummary {
			return modelRuntimeSummaryForConfig(a.Config)
		},
		OnModelSwitch: func(modelID types.ModelID) error {
			a.Config.DefaultModel = modelID
			return nil
		},
		OnProviderSwitch: func(provider types.ModelProvider) error {
			a.Config.DefaultProvider = provider
			return nil
		},
		HookSummary: func() commands.HookSummary {
			return hookSummaryForCommands(a.HookEngine)
		},
		SkillSummary: func() commands.SkillSummary {
			return skillSummaryForCommands(a.SkillManager)
		},
		SandboxSummary: func() commands.SandboxSummary {
			return sandboxSummaryForCommands(a.SandboxManager)
		},
		LSPSummary: func() commands.LSPSummary {
			return lspSummaryForCommands(a.LSPManager)
		},
		MCPSummary: func() commands.MCPSummary {
			return mcpSummaryForCommands(a.MCPManager)
		},
	}

	if a.GoalManager != nil {
		if a.GoalScheduler != nil {
			svc.GoalScheduler = func() commands.GoalSchedulerSummary {
				return goalSchedulerSummaryForCommands(a.GoalScheduler)
			}
		}
		svc.GoalCreate = func(description string, tokenBudget uint32, sessionID string) (string, error) {
			if tokenBudget == 0 {
				tokenBudget = 100000
			}
			g := a.GoalManager.Create(description, tokenBudget, 0)
			if err := a.saveGoal(g, sessionID); err != nil {
				return "", err
			}
			return g.ID, nil
		}
		svc.GoalList = func() []commands.GoalInfo {
			if a.DB != nil {
				records, err := a.DB.ListGoals()
				if err == nil {
					out := make([]commands.GoalInfo, 0, len(records))
					for _, rec := range records {
						if rec.Goal == nil {
							continue
						}
						a.GoalManager.Upsert(rec.Goal)
						snap := rec.Goal.Snapshot()
						out = append(out, goalInfoFromSnapshot(snap, rec.SessionID))
					}
					return out
				}
			}
			goals := a.GoalManager.List()
			out := make([]commands.GoalInfo, 0, len(goals))
			for _, g := range goals {
				snap := g.Snapshot()
				out = append(out, goalInfoFromSnapshot(snap, ""))
			}
			return out
		}
		svc.GoalResume = func(id string) (commands.GoalInfo, error) {
			var sessionID string
			g, err := a.findGoal(id)
			if err != nil {
				return commands.GoalInfo{}, err
			}
			if a.DB != nil {
				rec, err := a.DB.GetGoal(id)
				if err == nil {
					sessionID = rec.SessionID
					g = rec.Goal
					a.GoalManager.Upsert(g)
				} else if !errors.Is(err, sql.ErrNoRows) {
					return commands.GoalInfo{}, err
				}
			}
			snap := g.Snapshot()
			if snap.Status.IsTerminal() {
				return commands.GoalInfo{}, fmt.Errorf("goal status is %s and cannot resume", snap.Status)
			}
			if snap.Status.CanResume() {
				if err := g.Resume(); err != nil {
					return commands.GoalInfo{}, err
				}
			}
			if err := a.saveGoal(g, ""); err != nil {
				return commands.GoalInfo{}, err
			}
			snap = g.Snapshot()
			return goalInfoFromSnapshot(snap, sessionID), nil
		}
		svc.GoalComplete = func(id string) error {
			g, err := a.findGoal(id)
			if err != nil {
				return err
			}
			g.Complete()
			return a.saveGoal(g, "")
		}
		svc.GoalFail = func(id string, reason string) error {
			g, err := a.findGoal(id)
			if err != nil {
				return err
			}
			g.Fail(reason)
			return a.saveGoal(g, "")
		}
		svc.GoalStepAdd = func(goalID string, title string) (commands.GoalStepInfo, error) {
			g, err := a.findGoal(goalID)
			if err != nil {
				return commands.GoalStepInfo{}, err
			}
			step, err := g.AddStep(title)
			if err != nil {
				return commands.GoalStepInfo{}, err
			}
			if err := a.saveGoal(g, ""); err != nil {
				return commands.GoalStepInfo{}, err
			}
			return goalStepInfoFromStep(step), nil
		}
		svc.GoalStepUpdate = func(goalID string, stepID string, action string, detail string) (commands.GoalStepInfo, error) {
			g, err := a.findGoal(goalID)
			if err != nil {
				return commands.GoalStepInfo{}, err
			}
			switch action {
			case "start", "run":
				err = g.StartStep(stepID)
			case "done", "complete":
				err = g.CompleteStep(stepID)
			case "fail":
				err = g.FailStep(stepID, detail)
			case "skip":
				err = g.SkipStep(stepID, detail)
			case "retry":
				err = g.RetryStep(stepID)
			default:
				err = fmt.Errorf("unsupported step action: %s", action)
			}
			if err != nil {
				return commands.GoalStepInfo{}, err
			}
			if err := a.saveGoal(g, ""); err != nil {
				return commands.GoalStepInfo{}, err
			}
			for _, step := range g.Steps() {
				if step.ID == stepID {
					return goalStepInfoFromStep(step), nil
				}
			}
			return commands.GoalStepInfo{}, fmt.Errorf("step not found after update: %s", stepID)
		}
	}

	svc.GoalSetOutcome = func(goalID string, outcome string, rubric []goal.RubricItem, maxIterations int) error {
		g, err := a.findGoal(goalID)
		if err != nil {
			return err
		}
		g.SetOutcome(outcome, rubric, maxIterations)
		return a.saveGoal(g, "")
	}

	svc.GoalEvaluate = func(goalID string) (*goal.EvaluationResult, error) {
		g, err := a.findGoal(goalID)
		if err != nil {
			return nil, err
		}
		eval := goal.NewEvaluator()
		result := eval.Evaluate(g)
		g.SetEvaluation(result)
		if err := a.saveGoal(g, ""); err != nil {
			return nil, err
		}
		return result, nil
	}

	if a.DB != nil {
		svc.SessionList = func() ([]types.Session, error) {
			return a.DB.ListSessions()
		}
		svc.SessionRecommend = func(query string, currentSessionID string, limit int) ([]commands.SessionRecommendation, error) {
			return a.recommendSessions(query, currentSessionID, limit)
		}
	}

	return svc
}

func (a *App) recommendSessions(query string, currentSessionID string, limit int) ([]commands.SessionRecommendation, error) {
	if a == nil || a.DB == nil {
		return nil, nil
	}
	if limit <= 0 {
		limit = 5
	}
	sessions, err := a.DB.ListSessions()
	if err != nil {
		return nil, err
	}
	terms := sessionRecommendationTerms(query)
	now := time.Now()

	sessionTexts := make([]string, 0, len(sessions))
	sessionIndex := make([]types.Session, 0, len(sessions))
	for _, session := range sessions {
		if session.ID == currentSessionID {
			continue
		}
		text := strings.ToLower(session.Title)
		if messages, err := a.DB.GetMessages(session.ID); err == nil {
			text += " " + strings.ToLower(recentMessageText(messages, 6))
		}
		sessionTexts = append(sessionTexts, text)
		sessionIndex = append(sessionIndex, session)
	}

	tfidfVectors, idf := buildTFIDFVectors(sessionTexts, len(sessions))

	queryVec := buildTFIDFQueryVector(terms, idf)

	out := make([]commands.SessionRecommendation, 0, len(sessionIndex))
	for i, session := range sessionIndex {
		cosim := cosineSimilarity(queryVec, tfidfVectors[i])
		if len(terms) > 0 && cosim <= 0 {
			continue
		}
		score := cosim * 10
		if session.MessageCount > 0 {
			score += 1
		}
		ageHours := now.Sub(session.UpdatedAt).Hours()
		if session.UpdatedAt.IsZero() {
			ageHours = 24 * 365
		}
		recency := 4.0 / (1.0 + ageHours/24.0)
		score += recency

		matches := 0
		for _, term := range terms {
			if strings.Contains(sessionTexts[i], term) {
				matches++
			}
		}
		out = append(out, commands.SessionRecommendation{
			Session: session,
			Score:   score,
			Reason:  sessionRecommendationReason(cosim, matches, len(terms), recency),
		})
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Score == out[j].Score {
			return out[i].Session.UpdatedAt.After(out[j].Session.UpdatedAt)
		}
		return out[i].Score > out[j].Score
	})
	if len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

func buildTFIDFVectors(texts []string, corpusSize int) ([]map[string]float64, map[string]float64) {
	df := make(map[string]int)
	for _, text := range texts {
		seen := make(map[string]struct{})
		for _, term := range tokenizeForTFIDF(text) {
			if _, ok := seen[term]; ok {
				continue
			}
			seen[term] = struct{}{}
			df[term]++
		}
	}
	idf := make(map[string]float64, len(df))
	for term, count := range df {
		idf[term] = math.Log(float64(corpusSize+1) / (float64(count) + 1))
	}
	vectors := make([]map[string]float64, len(texts))
	for i, text := range texts {
		vec := make(map[string]float64)
		termFreq := make(map[string]int)
		total := 0
		for _, term := range tokenizeForTFIDF(text) {
			termFreq[term]++
			total++
		}
		if total == 0 {
			vectors[i] = vec
			continue
		}
		for term, tf := range termFreq {
			normalizedTF := float64(tf) / float64(total)
			vec[term] = normalizedTF * idf[term]
		}
		vectors[i] = vec
	}
	return vectors, idf
}

func buildTFIDFQueryVector(terms []string, idf map[string]float64) map[string]float64 {
	vec := make(map[string]float64)
	total := len(terms)
	if total == 0 {
		return vec
	}
	termFreq := make(map[string]int)
	for _, term := range terms {
		termFreq[term]++
	}
	for term, tf := range termFreq {
		normalizedTF := float64(tf) / float64(total)
		vec[term] = normalizedTF * idf[term]
	}
	return vec
}

func tokenizeForTFIDF(text string) []string {
	fields := strings.Fields(text)
	out := make([]string, 0, len(fields))
	for _, f := range fields {
		f = strings.Trim(f, " \t\r\n.,;:!?()[]{}<>\"'`/\\|")
		if len([]rune(f)) < 2 {
			continue
		}
		out = append(out, strings.ToLower(f))
		out = append(out, cjkBigrams(f)...)
	}
	return out
}

func cosineSimilarity(a, b map[string]float64) float64 {
	if len(a) == 0 || len(b) == 0 {
		return 0
	}
	var dot, normA, normB float64
	for k, va := range a {
		vb := b[k]
		dot += va * vb
		normA += va * va
	}
	for _, vb := range b {
		normB += vb * vb
	}
	if normA == 0 || normB == 0 {
		return 0
	}
	return dot / (math.Sqrt(normA) * math.Sqrt(normB))
}

func sessionRecommendationReason(cosim float64, matches int, total int, recency float64) string {
	if total == 0 {
		return fmt.Sprintf("recent activity score %.2f", recency)
	}
	if cosim > 0.8 {
		return fmt.Sprintf("high similarity %.2f", cosim)
	}
	if cosim > 0.4 {
		return fmt.Sprintf("partial match %d/%d, similarity %.2f", matches, total, cosim)
	}
	return fmt.Sprintf("weak match %d/%d, similarity %.2f", matches, total, cosim)
}

func sessionRecommendationTerms(query string) []string {
	fields := strings.Fields(strings.ToLower(query))
	seen := map[string]struct{}{}
	out := make([]string, 0, len(fields))
	for _, field := range fields {
		field = strings.Trim(field, " \t\r\n.,;:!?()[]{}<>\"'`/\\|")
		if len([]rune(field)) < 2 {
			continue
		}
		if _, ok := seen[field]; ok {
			continue
		}
		seen[field] = struct{}{}
		out = append(out, field)
		for _, gram := range cjkBigrams(field) {
			if _, ok := seen[gram]; ok {
				continue
			}
			seen[gram] = struct{}{}
			out = append(out, gram)
		}
	}
	return out
}

func cjkBigrams(text string) []string {
	runes := []rune(strings.ToLower(text))
	out := make([]string, 0, len(runes))
	for i := 0; i < len(runes)-1; i++ {
		if !isCJKRune(runes[i]) || !isCJKRune(runes[i+1]) {
			continue
		}
		out = append(out, string(runes[i:i+2]))
	}
	return out
}

func isCJKRune(r rune) bool {
	return (r >= 0x4E00 && r <= 0x9FFF) ||
		(r >= 0x3400 && r <= 0x4DBF) ||
		(r >= 0xF900 && r <= 0xFAFF)
}

func recentMessageText(messages []types.Message, limit int) string {
	if limit <= 0 || limit > len(messages) {
		limit = len(messages)
	}
	start := len(messages) - limit
	if start < 0 {
		start = 0
	}
	var b strings.Builder
	for _, msg := range messages[start:] {
		if msg.Role != types.RoleUser && msg.Role != types.RoleAssistant {
			continue
		}
		for _, part := range msg.Parts {
			if text, ok := part.(types.TextContent); ok {
				b.WriteString(" ")
				b.WriteString(text.Text)
			}
		}
	}
	return b.String()
}

func hookSummaryForCommands(engine *hooks.Engine) commands.HookSummary {
	if engine == nil {
		return commands.HookSummary{
			ByEvent:  map[string]int{},
			Handlers: []commands.HookHandlerInfo{},
			Recent:   []commands.HookDiagnostic{},
		}
	}

	summary := engine.Summary()
	out := commands.HookSummary{
		TotalHandlers: summary.TotalHandlers,
		ByEvent:       make(map[string]int, len(summary.ByEvent)),
		Handlers:      make([]commands.HookHandlerInfo, 0, len(summary.Handlers)),
		Recent:        make([]commands.HookDiagnostic, 0, len(summary.Recent)),
	}
	for eventName, count := range summary.ByEvent {
		out.ByEvent[eventName] = count
	}
	for _, handler := range summary.Handlers {
		out.Handlers = append(out.Handlers, commands.HookHandlerInfo{
			EventName:  handler.EventName,
			ID:         handler.ID,
			Name:       handler.Name,
			Command:    handler.Command,
			SourcePath: handler.SourcePath,
			Timeout:    handler.Timeout,
			Profiles:   append([]string(nil), handler.Profiles...),
		})
	}
	for _, diag := range summary.Recent {
		out.Recent = append(out.Recent, commands.HookDiagnostic{
			EventName:  diag.EventName,
			Command:    diag.Command,
			SourcePath: diag.SourcePath,
			Outcome:    diag.Outcome,
			Message:    diag.Message,
			DurationMS: diag.DurationMS,
			Error:      diag.Error,
			StartedAt:  diag.StartedAt,
		})
	}
	return out
}

func skillSummaryForCommands(manager *skills.Manager) commands.SkillSummary {
	out := commands.SkillSummary{
		ByScope: map[string]int{},
		Skills:  []commands.SkillInfo{},
	}
	if manager == nil {
		return out
	}
	loaded := manager.List()
	out.TotalSkills = len(loaded)
	out.Skills = make([]commands.SkillInfo, 0, len(loaded))
	for _, skill := range loaded {
		scope := skill.Scope.String()
		out.ByScope[scope]++
		out.Skills = append(out.Skills, commands.SkillInfo{
			Name:        skill.Name,
			Path:        skill.Path,
			Scope:       scope,
			Description: skill.Description,
			WhenToUse:   skill.WhenToUse,
		})
	}
	return out
}

func sandboxSummaryForCommands(manager *sandbox.Manager) commands.SandboxSummary {
	if manager == nil {
		return commands.SandboxSummary{Level: "none", Driver: "none"}
	}
	status := manager.Status()
	return commands.SandboxSummary{
		Enabled:         status.Enabled,
		Level:           status.Level,
		Driver:          status.Driver,
		NativeAvailable: status.NativeAvailable,
		FallbackReason:  status.FallbackReason,
	}
}

func goalSchedulerSummaryForCommands(scheduler *goal.Scheduler) commands.GoalSchedulerSummary {
	if scheduler == nil {
		return commands.GoalSchedulerSummary{State: string(goal.SchedulerStopped)}
	}
	snap := scheduler.Snapshot()
	out := commands.GoalSchedulerSummary{
		State:       string(snap.State),
		Queued:      snap.Queued,
		LastTickAt:  snap.LastTickAt,
		LastRunAt:   snap.LastRunAt,
		LastRunErr:  snap.LastRunErr,
		QueuedGoals: make([]commands.GoalScheduledInfo, 0, len(snap.QueuedGoals)),
	}
	if snap.RunningGoal != nil {
		out.RunningGoal = &commands.GoalScheduledInfo{
			ID:          snap.RunningGoal.GoalID,
			Description: snap.RunningGoal.Description,
			Status:      string(snap.RunningGoal.Status),
			QueuedAt:    snap.RunningGoal.QueuedAt,
		}
	}
	for _, item := range snap.QueuedGoals {
		out.QueuedGoals = append(out.QueuedGoals, commands.GoalScheduledInfo{
			ID:          item.GoalID,
			Description: item.Description,
			Status:      string(item.Status),
			QueuedAt:    item.QueuedAt,
		})
	}
	return out
}

func lspSummaryForCommands(manager *lsp.Manager) commands.LSPSummary {
	if manager == nil {
		return commands.LSPSummary{}
	}
	status := manager.Status()
	out := commands.LSPSummary{
		ActiveServers:  status.ActiveServers,
		Disabled:       status.Disabled,
		Servers:        make([]commands.LSPServerInfo, 0, len(status.Servers)),
		OpenFiles:      append([]string(nil), status.OpenFiles...),
		LastRefreshAt:  status.LastRefreshAt,
		LastRefreshErr: status.LastRefreshErr,
	}
	for _, server := range status.Servers {
		out.Servers = append(out.Servers, commands.LSPServerInfo{
			Name:         server.Name,
			LanguageID:   server.LanguageID,
			Command:      server.Command,
			Enabled:      server.Enabled,
			Active:       server.Active,
			Source:       server.Source,
			FilePatterns: append([]string(nil), server.FilePatterns...),
			LastError:    server.LastError,
		})
	}
	if summary := manager.BuildDiagnosticsSummary(); summary != nil {
		out.ErrorCount = summary.ErrorCount
		out.WarningCount = summary.WarningCount
		for _, file := range summary.Files {
			for _, diag := range file.Errors {
				out.Diagnostics = append(out.Diagnostics, commands.LSPDiagnostic{
					File:     file.Path,
					Line:     diag.Line + 1,
					Column:   diag.Column + 1,
					Severity: "error",
					Message:  diag.Message,
				})
			}
			for _, diag := range file.Warnings {
				out.Diagnostics = append(out.Diagnostics, commands.LSPDiagnostic{
					File:     file.Path,
					Line:     diag.Line + 1,
					Column:   diag.Column + 1,
					Severity: "warning",
					Message:  diag.Message,
				})
			}
		}
		if len(out.Diagnostics) > 20 {
			out.Diagnostics = out.Diagnostics[:20]
		}
	}
	return out
}

func mcpSummaryForCommands(manager *mcp.Manager) commands.MCPSummary {
	out := commands.MCPSummary{Servers: []commands.MCPServerInfo{}}
	if manager == nil {
		return out
	}
	status := manager.Status()
	out.Configured = status.Configured
	out.Connected = status.Connected
	out.ToolCount = status.ToolCount
	out.ResourceCount = status.ResourceCount
	out.PromptCount = status.PromptCount
	out.LastError = status.LastError
	out.Servers = make([]commands.MCPServerInfo, 0, len(status.Servers))
	for _, server := range status.Servers {
		out.Servers = append(out.Servers, commands.MCPServerInfo{
			Name:          server.Name,
			Command:       server.Command,
			Enabled:       server.Enabled,
			Connected:     server.Connected,
			ToolCount:     server.ToolCount,
			ResourceCount: server.ResourceCount,
			PromptCount:   server.PromptCount,
			LastError:     server.LastError,
			StartedAt:     server.StartedAt,
			ServerName:    server.ServerName,
			Version:       server.Version,
		})
	}
	sort.Slice(out.Servers, func(i, j int) bool {
		return out.Servers[i].Name < out.Servers[j].Name
	})
	return out
}

// enqueueAutomationGoal creates a Goal from an automation and enqueues it.
func (a *App) enqueueAutomationGoal(am automation.Automation) error {
	budget := am.GoalBudget
	if budget == 0 {
		budget = 100000
	}
	g := a.GoalManager.Create(am.Name+": "+am.GoalPrompt, uint32(budget), 0)
	if g == nil {
		return fmt.Errorf("goal manager create failed")
	}
	g.ParentID = am.ID

	// Bind a session so runScheduledGoal can execute
	session, err := a.DB.CreateSession(nil, am.Name)
	if err != nil {
		return fmt.Errorf("create automation session: %w", err)
	}
	if err := a.saveGoal(g, session.ID); err != nil {
		return fmt.Errorf("save automation goal: %w", err)
	}
	a.GoalScheduler.Enqueue(g.ID)
	return nil
}

func (a *App) runScheduledGoal(ctx context.Context, item goal.ScheduledGoal) error {
	if a == nil {
		return fmt.Errorf("app unavailable")
	}
	goalID := strings.TrimSpace(item.GoalID)
	if goalID == "" {
		return fmt.Errorf("scheduled goal id is empty")
	}
	if a.CommandServices == nil || a.CommandServices.GoalResume == nil {
		return fmt.Errorf("goal resume service unavailable")
	}
	info, err := a.CommandServices.GoalResume(goalID)
	if err != nil {
		return err
	}
	if strings.TrimSpace(info.SessionID) == "" {
		return fmt.Errorf("scheduled goal %s has no session", goalID)
	}
	sessionID := info.SessionID
	h, _, err := a.NewHarness(&sessionID, a.Config.MaxTurns)
	if err != nil {
		return err
	}
	defer h.CloseEvents()
	safego.Go("app.drain_harness_events", func() { drainHarnessEvents(h.Events()) })
	prompt := fmt.Sprintf("继续执行后台 Goal。\n\nGoal ID: %s\n目标: %s\n\n请基于已恢复的历史上下文继续推进，完成后总结结果。", info.ID, info.Description)
	userMsg := types.Message{
		Role: types.RoleUser,
		Parts: []types.ContentPart{
			types.TextContent{Text: prompt},
		},
	}
	_, runErr := h.Run(ctx, []types.Message{userMsg})
	a.finishGoalFromMetadata(map[string]any{"goal_id": info.ID}, runErr)

	// Record completion in automation store if this goal came from an automation
	if a.AutomationStore != nil && info.ParentID != "" {
		a.AutomationStore.RecordRun(info.ParentID, runErr)
	}
	if runErr != nil {
		return runErr
	}
	return nil
}

func drainHarnessEvents(events <-chan harness.Event) {
	for range events {
	}
}

// RunNonInteractive runs a prompt and returns the response text (for CI/CD).
func (a *App) RunNonInteractive(ctx context.Context, prompt string) (string, error) {
	h, _, err := a.NewHarness(nil, a.Config.MaxTurns)
	if err != nil {
		return "", err
	}
	userMsg := types.Message{
		Role: types.RoleUser,
		Parts: []types.ContentPart{
			types.TextContent{Text: prompt},
		},
	}
	msgs, err := h.Run(ctx, []types.Message{userMsg})
	if err != nil {
		return "", err
	}
	// Extract last assistant message text
	for i := len(msgs) - 1; i >= 0; i-- {
		if msgs[i].Role == types.RoleAssistant {
			for _, p := range msgs[i].Parts {
				if tc, ok := p.(types.TextContent); ok {
					return tc.Text, nil
				}
			}
		}
	}
	return "", fmt.Errorf("no assistant response")
}

// RunInteractive 交互模式入口（CLI 流式输出）
func (a *App) RunInteractive(ctx context.Context, prompt string) error {
	plan, err := a.planInteractivePrompt(ctx, prompt)
	if err != nil {
		return err
	}
	if plan.output != "" {
		fmt.Println(plan.output)
	}
	if !plan.runHarness {
		return nil
	}
	prompt = plan.prompt

	var restoreSessionID *string
	if id, _ := plan.metadata["restore_session_id"].(string); id != "" {
		restoreSessionID = &id
	}
	h, session, err := a.NewHarness(restoreSessionID, a.Config.MaxTurns)
	if err != nil {
		return err
	}
	if session != nil {
		if err := a.bindGoalFromMetadata(plan.metadata, session.ID); err != nil {
			return fmt.Errorf("关联 Goal 会话失败: %w", err)
		}
	}

	userMsg := types.Message{
		Role: types.RoleUser,
		Parts: []types.ContentPart{
			types.TextContent{Text: prompt},
		},
	}

	// 启动 goroutine 执行，边收事件边输出
	resultCh := make(chan struct {
		msgs []types.Message
		err  error
	}, 1)

	go func() {
		defer safego.RecoverFunc("app.interactive_run", func(err error) {
			resultCh <- struct {
				msgs []types.Message
				err  error
			}{nil, err}
		})
		msgs, err := h.Run(ctx, []types.Message{userMsg})
		resultCh <- struct {
			msgs []types.Message
			err  error
		}{msgs, err}
	}()

	// 监听编排事件，流式输出
	for {
		select {
		case event := <-h.Events():
			switch event.Type {
			case harness.EventTurnStarted:
			case harness.EventToolCall:
				if td, ok := event.Data.(harness.ToolCallData); ok {
					detail := ""
					switch td.Name {
					case "read", "write", "edit", "patch":
						if v, ok2 := td.Input["file_path"]; ok2 {
							detail = fmt.Sprintf(": %v", v)
						}
					case "bash":
						if v, ok2 := td.Input["command"]; ok2 {
							detail = fmt.Sprintf(": %v", v)
						}
					case "grep", "glob":
						if v, ok2 := td.Input["pattern"]; ok2 {
							detail = fmt.Sprintf(": %v", v)
						}
					}
					fmt.Printf("\n  [🔧 %s%s]\n", td.Name, detail)
				}
			case harness.EventCompact:
				fmt.Printf("\n  [📦 压缩: %v]\n", event.Data)
			case harness.EventError:
				fmt.Printf("\n  [❌ 错误: %v]\n", event.Data)
			case harness.EventBudgetExceeded:
				fmt.Printf("\n  [💰 预算耗尽: %v]\n", event.Data)
			case harness.EventTurnComplete:
			}

		case result := <-resultCh:
			a.finishGoalFromMetadata(plan.metadata, result.err)
			if result.err != nil {
				return fmt.Errorf("执行失败: %w", result.err)
			}
			// 输出最终结果
			for _, msg := range result.msgs {
				for _, part := range msg.Parts {
					if text, ok := part.(types.TextContent); ok {
						fmt.Println(text.Text)
					}
				}
			}
			return nil

		case <-ctx.Done():
			h.Abort()
			return ctx.Err()
		}
	}
}

type interactivePromptPlan struct {
	runHarness bool
	prompt     string
	output     string
	metadata   map[string]any
}

func (a *App) planInteractivePrompt(ctx context.Context, input string) (interactivePromptPlan, error) {
	trimmed := strings.TrimSpace(input)
	if !strings.HasPrefix(trimmed, "/") {
		return interactivePromptPlan{runHarness: true, prompt: input}, nil
	}

	if a == nil || a.CommandRegistry == nil {
		return interactivePromptPlan{}, fmt.Errorf("command system is not initialized")
	}
	fields := strings.Fields(trimmed)
	if len(fields) == 0 {
		return interactivePromptPlan{runHarness: true, prompt: input}, nil
	}
	command, ok := a.CommandRegistry.Get(fields[0])
	if !ok {
		return interactivePromptPlan{}, fmt.Errorf("unknown command: %s", fields[0])
	}

	result, err := command.Handler.Handle(ctx, fields[1:], a.cliCommandContext(nil, trimmed))
	if err != nil {
		return interactivePromptPlan{}, fmt.Errorf("command failed: %w", err)
	}
	if commands.ShouldRunHarness(command.Def, result) {
		return interactivePromptPlan{runHarness: true, prompt: result.Content, metadata: result.Metadata}, nil
	}
	if restoreID, _ := result.Metadata["restore_session_id"].(string); restoreID != "" {
		if restorePrompt, _ := result.Metadata["restore_prompt"].(string); strings.TrimSpace(restorePrompt) != "" {
			return interactivePromptPlan{runHarness: true, prompt: strings.TrimSpace(restorePrompt), metadata: result.Metadata}, nil
		}
		prompt := strings.TrimSpace(result.Content)
		if prompt != "" {
			prompt += "\n\n"
		}
		prompt += "请基于已恢复的历史会话继续。先简要说明你已恢复上下文，并提示用户下一步可以继续提出任务。"
		return interactivePromptPlan{runHarness: true, prompt: prompt, metadata: result.Metadata}, nil
	}
	return interactivePromptPlan{output: result.Content}, nil
}

func (a *App) cliCommandContext(messages []types.Message, input string) commands.CommandContext {
	workingDir := ""
	if a != nil && a.Config != nil {
		workingDir = a.Config.WorkingDir
	}
	services := (*commands.ServiceContext)(nil)
	if a != nil && a.CommandServices != nil {
		svcCopy := *a.CommandServices
		services = &svcCopy
		if services.WorkingDir != "" {
			workingDir = services.WorkingDir
		}
	}
	return commands.CommandContext{
		WorkingDir: workingDir,
		Input:      input,
		Messages:   messages,
		Services:   services,
	}
}

func (a *App) finishGoalFromMetadata(metadata map[string]any, runErr error) {
	if a == nil || a.CommandServices == nil || metadata == nil {
		return
	}
	goalID, _ := metadata["goal_id"].(string)
	if goalID == "" {
		return
	}
	if isGoalAbortError(runErr) {
		_ = a.pauseGoalFromMetadata(metadata)
		return
	}
	if runErr != nil {
		if a.CommandServices.GoalFail != nil {
			_ = a.CommandServices.GoalFail(goalID, runErr.Error())
		}
		return
	}
	if a.CommandServices.GoalComplete != nil {
		_ = a.CommandServices.GoalComplete(goalID)
	}
}

func isGoalAbortError(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, context.Canceled) {
		return true
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "aborted") || strings.Contains(msg, "context canceled") || strings.Contains(msg, "context cancelled")
}

func (a *App) pauseGoalFromMetadata(metadata map[string]any) error {
	if a == nil || metadata == nil {
		return nil
	}
	goalID, _ := metadata["goal_id"].(string)
	if strings.TrimSpace(goalID) == "" {
		return nil
	}
	g, err := a.findGoal(goalID)
	if err != nil {
		return err
	}
	g.Pause()
	return a.saveGoal(g, "")
}
