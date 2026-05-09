package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/z9-ai/z9/internal/app"
	"github.com/z9-ai/z9/internal/config"
	"github.com/z9-ai/z9/internal/harness"
	"github.com/z9-ai/z9/internal/tui"
	"github.com/z9-ai/z9/internal/types"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "z9: %v\n", err)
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
	usePrompts := hasFlag(args, "--prompt") || hasFlag(args, "-p")
	showVersion := hasFlag(args, "--version") || hasFlag(args, "-v")
	useWeb := hasFlag(args, "--web") || hasFlag(args, "-w")
	showHelp := hasFlag(args, "--help") || hasFlag(args, "-h")

	if showHelp {
		fmt.Println("Z9 AI Coding Agent v0.1.0")
		fmt.Println()
		fmt.Println("Usage: z9 [flags] [prompt]")
		fmt.Println()
		fmt.Println("Flags:")
		fmt.Println("  --web, -w       启动 Web 界面 (http://localhost:9876)")
		fmt.Println("  --debug, -d     启用调试模式")
		fmt.Println("  --version, -v   显示版本信息")
		fmt.Println("  --help, -h      显示帮助信息")
		fmt.Println("  --prompt, -p    从命令行发送消息给 AI（TUI 模式）")
		fmt.Println()
		fmt.Println("Examples:")
		fmt.Println("  z9                   启动 TUI 交互界面")
		fmt.Println("  z9 --web             启动 Web 界面")
		fmt.Println("  z9 '帮我写一个 HTTP 服务'   直接提问（TUI 模式）")
		fmt.Println()
		fmt.Println("Configuration:")
		fmt.Println("  在项目目录或 $HOME 创建 .z9.toml 配置 Provider")
		fmt.Println("  或设置环境变量: OPENAI_API_KEY / ANTHROPIC_API_KEY / GEMINI_API_KEY")
		return nil
	}

	if showVersion {
		fmt.Println("Z9 AI Coding Agent v0.1.0")
		fmt.Println("架构: Claude Code(框架) + Codex CLI(引擎) + OpenCode(适配)")
		fmt.Println("语言: Go")
		return nil
	}

	cfg, err := config.Load(workingDir, debug)
	if err != nil {
		return err
	}
	config.SetGlobal(cfg)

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
	defer application.Shutdown()

	if usePrompts || hasAnyArg(args) {
		prompt := getPrompt(args)
		if prompt != "" {
			return application.RunInteractive(ctx, prompt)
		}
	}

	if useWeb {
		return app.RunWeb(ctx, application, cfg)
	}

	return runTUI(application, cfg)
}

func runTUI(a *app.App, cfg *config.Config) error {
	model := tui.NewModel()
	model.SetStatus(
		string(cfg.DefaultModel),
		0, 0,
		string(cfg.PermissionMode),
	)
	model.SetCommands(a.CommandRegistry, a.CommandServices)
	model.SetSessionRestorer(func(sessionID string) (*harness.Harness, *types.Session, error) {
		h, session, err := a.NewHarness(&sessionID, cfg.MaxTurns)
		if err != nil {
			return nil, nil, err
		}
		if a.DB != nil && session != nil {
			messages, err := a.DB.GetMessages(session.ID)
			if err != nil {
				return nil, nil, err
			}
			h.SetMessages(messages)
		}
		return h, session, nil
	})

	// 创建 Harness（自动创建/恢复 Session）
	h, session, err := a.NewHarness(nil, cfg.MaxTurns)
	if err != nil {
		fmt.Fprintf(os.Stderr, "z9: Provider 初始化失败: %v\n", err)
		model.Error("Provider 初始化失败: %v\n\n请设置 API Key 环境变量后重启，例如:\n  $env:DEEPSEEK_API_KEY=\"sk-...\"\n\n当前为 Demo 模式，功能受限。", err)
	} else {
		if session != nil {
			model.SetPermissionStore(a.DB, session.ID)
		}
		model.SetHarness(h, session)
	}

	p := tea.NewProgram(
		&model,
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

func hasAnyArg(args []string) bool {
	for _, a := range args {
		if !hasPrefix(a, "-") {
			return true
		}
	}
	return false
}

func getPrompt(args []string) string {
	for i, a := range args {
		if a == "--prompt" || a == "-p" {
			if i+1 < len(args) {
				return args[i+1]
			}
		}
	}
	for _, a := range args {
		if !hasPrefix(a, "-") {
			return a
		}
	}
	return ""
}

func hasPrefix(s, prefix string) bool {
	return len(s) >= len(prefix) && s[:len(prefix)] == prefix
}
