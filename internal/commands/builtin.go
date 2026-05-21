package commands

// ============================================================================
// BuiltinCommands — 所有内置命令（注入服务工厂）
// ============================================================================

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
			Def: CommandDef{Name: "/commit", Description: "分析变更生成中文 commit message",
				Type: PromptCommand, Category: CategoryGit,
				WhenToUse: "当需要提交代码变更时使用，自动分析 diff 生成规范的中文提交信息",
				IsEnabled: true, Priority: 95, Source: "builtin"},
			Handler: &commitHandler{},
		},
		{
			Def: CommandDef{Name: "/pr", Description: "生成 PR 标题和描述",
				Type: PromptCommand, Category: CategoryGit,
				WhenToUse: "当需要创建 Pull Request 时使用，基于分支 diff 生成标题和描述",
				IsEnabled: true, Priority: 85, Source: "builtin"},
			Handler: &prHandler{svc: svc},
		},
		{
			Def: CommandDef{Name: "/ship", Description: "自审变更并暂存",
				Aliases: []string{"/commit --execute"},
				Type:    LocalCommand, Category: CategoryGit,
				WhenToUse: "当代码变更完成需要安全提交时使用",
				IsEnabled: true, Priority: 83, Source: "builtin"},
			Handler: &shipHandler{svc: svc},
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
			Def: CommandDef{Name: "/status", Description: "查看运行时状态快照",
				Type: LocalCommand, Category: CategoryDebug,
				WhenToUse: "当需要快速查看状态时使用",
				IsEnabled: true, Priority: 58, Source: "builtin"},
			Handler: &statusHandler{svc: svc},
		},
		{
			Def: CommandDef{Name: "/test", Description: "运行测试并显示结果",
				Type: LocalCommand, Category: CategoryCode,
				ArgumentHint: "[package]",
				WhenToUse:    "当需要快速运行 Go 测试时使用",
				IsEnabled:    true, Priority: 56, Source: "builtin"},
			Handler: &testHandler{svc: svc},
		},
		{
			Def: CommandDef{Name: "/skills", Description: "查看已加载 Skills",
				Type: LocalCommand, Category: CategorySystem,
				WhenToUse: "当需要确认项目 Skills 是否已加载时使用",
				IsEnabled: true, Priority: 55, Source: "builtin"},
			Handler: &skillsHandler{svc: svc},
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
