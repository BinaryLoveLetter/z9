package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/alaric-ai/alaric/internal/app"
	"github.com/alaric-ai/alaric/internal/config"
	"github.com/alaric-ai/alaric/internal/harness"
	"github.com/alaric-ai/alaric/internal/logging"
	"github.com/alaric-ai/alaric/internal/tui"
	"github.com/alaric-ai/alaric/internal/types"
)

const version = "v1.2.0-rc1"

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "alaric: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	args := os.Args[1:]
	workingDir, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("获取工作目录失败: %w", err)
	}

	debug := hasFlag(args, "--debug") || hasFlag(args, "-d")
	logging.InitFromEnv(debug)
	usePrompts := hasFlag(args, "--prompt") || hasFlag(args, "-p")
	showVersion := hasFlag(args, "--version") || hasFlag(args, "-v")
	useWeb := hasFlag(args, "--web") || hasFlag(args, "-w")
	useRun := hasFlag(args, "--run")
	showHelp := hasFlag(args, "--help") || hasFlag(args, "-h")
	noSandbox := hasFlag(args, "--no-sandbox")
	modelName := getFlagValue(args, "--model", "-m")
	sessionID := getFlagValue(args, "--session", "-s")
	maxTurns := 0
	if v := getFlagValue(args, "--max-turns", ""); v != "" {
		if _, err := fmt.Sscanf(v, "%d", &maxTurns); err != nil {
			maxTurns = 0
		}
	}

	if showHelp {
		fmt.Printf("Alaric %s\n", version)
		fmt.Println()
		fmt.Println("Usage: alaric [flags] [prompt]")
		fmt.Println()
		fmt.Println("Flags:")
		fmt.Println("  --web, -w        启动 Web 界面 (http://localhost:9876)")
		fmt.Println("  --debug, -d      启用调试模式")
		fmt.Println("  --version, -v    显示版本信息")
		fmt.Println("  --help, -h       显示帮助信息")
		fmt.Println("  --prompt, -p     从命令行发送消息给 AI（TUI 模式）")
		fmt.Println("  --model, -m <n>  指定使用的模型")
		fmt.Println("  --max-turns <n>  最大对话轮次（默认 50）")
		fmt.Println("  --session, -s <id> 恢复指定会话")
		fmt.Println("  --no-sandbox     禁用沙箱")
		fmt.Println()
		fmt.Println("Examples:")
		fmt.Println("  alaric                        启动 TUI 交互界面")
		fmt.Println("  alaric --web                  启动 Web 界面")
		fmt.Println("  alaric --model deepseek-v4-pro 指定模型启动")
		fmt.Println("  alaric --session <id>         恢复历史会话")
		fmt.Println("  alaric '帮我写一个 HTTP 服务'   直接提问（TUI 模式）")
		fmt.Println()
		fmt.Println("Configuration:")
		fmt.Println("  在项目目录或 $HOME 创建 .alaric.toml 配置 Provider")
		fmt.Println("  或设置环境变量: OPENAI_API_KEY / ANTHROPIC_API_KEY / GEMINI_API_KEY")
		return nil
	}

	if showVersion {
		fmt.Printf("Alaric %s\n", version)
		fmt.Println("架构: Claude Code(框架) + Codex CLI(引擎) + OpenCode(适配)")
		fmt.Println("语言: Go")
		return nil
	}

	cfg, err := config.Load(workingDir, debug)
	if err != nil {
		return err
	}
	config.SetGlobal(cfg)

	// CLI 参数覆盖配置
	if modelName != "" {
		cfg.DefaultModel = types.ModelID(modelName)
	}
	if noSandbox {
		cfg.SandboxEnabled = false
	}
	if maxTurns > 0 {
		cfg.MaxTurns = maxTurns
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-sigCh
		cancel()
	}()

	application, appErr := app.New(cfg)
	if appErr != nil {
		return fmt.Errorf("应用初始化失败: %w", appErr)
	}
	defer func() { _ = application.Shutdown() }()

	if useRun {
		prompt := getFlagValue(args, "--run", "")
		if prompt == "" {
			return fmt.Errorf("--run requires a prompt argument, e.g.: alaric --run 'fix this bug'")
		}
		result, err := application.RunNonInteractive(ctx, prompt)
		if err != nil {
			return err
		}
		fmt.Println(result)
		return nil
	}

	if usePrompts || hasAnyArg(args) {
		prompt := getPrompt(args)
		if prompt != "" {
			return application.RunInteractive(ctx, prompt)
		}
	}

	if useWeb {
		return app.RunWeb(ctx, application, cfg)
	}

	return runTUI(application, cfg, &sessionID)
}

func runTUI(a *app.App, cfg *config.Config, sessionID *string) error {
	model := tui.NewModel()
	model.SetStatus(
		string(cfg.DefaultModel),
		0, 0,
		string(cfg.PermissionMode),
	)
	model.SetCommands(a.CommandRegistry, a.CommandServices)
	model.SetGoalRunCoordinator(a)
	model.SetSessionRestorer(func(sid string) (*harness.Harness, *types.Session, error) {
		h, session, err := a.NewHarness(&sid, cfg.MaxTurns)
		if err != nil {
			return nil, nil, err
		}
		return h, session, nil
	})

	var restoreSessionID *string
	if sessionID != nil && *sessionID != "" {
		restoreSessionID = sessionID
	}
	h, session, err := a.NewHarness(restoreSessionID, cfg.MaxTurns)
	if err != nil {
		fmt.Fprintf(os.Stderr, "z9: Provider 初始化失败: %v\n", err)
		model.Error("Provider 初始化失败: %v\n\n请设置 API Key 环境变量后重启，例如:\n  $env:DEEPSEEK_API_KEY=\"<your-deepseek-api-key>\"\n\n当前为 Demo 模式，功能受限。", err)
	} else {
		if session != nil {
			model.SetPermissionStore(a.DB, session.ID)
		}
		model.SetHarness(h, session)
	}

	p := tea.NewProgram(
		model,
		tea.WithAltScreen(),
		tea.WithMouseCellMotion(),
	)

	if _, err := p.Run(); err != nil {
		return fmt.Errorf("TUI 错误: %w", err)
	}
	return nil
}

func hasFlag(args []string, flag string) bool {
	for _, a := range args {
		if a == flag {
			return true
		}
	}
	return false
}

func getFlagValue(args []string, flag, shortFlag string) string {
	for i, a := range args {
		if a == flag || (shortFlag != "" && a == shortFlag) {
			if i+1 < len(args) {
				return args[i+1]
			}
		}
	}
	return ""
}

func hasAnyArg(args []string) bool {
	return len(positionalArgs(args)) > 0
}

func getPrompt(args []string) string {
	for i, a := range args {
		if a == "--prompt" || a == "-p" {
			if i+1 < len(args) {
				return args[i+1]
			}
		}
	}
	positional := positionalArgs(args)
	if len(positional) > 0 {
		return positional[0]
	}
	return ""
}

func positionalArgs(args []string) []string {
	out := []string{}
	for i := 0; i < len(args); i++ {
		a := args[i]
		if isValueFlag(a) {
			if i+1 < len(args) {
				i++
			}
			continue
		}
		if hasEmbeddedFlagValue(a) {
			continue
		}
		if hasPrefix(a, "-") {
			continue
		}
		out = append(out, a)
	}
	return out
}

func isValueFlag(arg string) bool {
	switch arg {
	case "--prompt", "-p", "--model", "-m", "--session", "-s", "--max-turns", "--run":
		return true
	default:
		return false
	}
}

func hasEmbeddedFlagValue(arg string) bool {
	for _, prefix := range []string{"--prompt=", "--model=", "--session=", "--max-turns=", "--run="} {
		if hasPrefix(arg, prefix) {
			return true
		}
	}
	return false
}

func hasPrefix(s, prefix string) bool {
	return len(s) >= len(prefix) && s[:len(prefix)] == prefix
}
