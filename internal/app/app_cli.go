package app

import (
	"context"
	"fmt"
	"strings"

	"github.com/alaric-ai/alaric/internal/commands"
	"github.com/alaric-ai/alaric/internal/harness"
	"github.com/alaric-ai/alaric/internal/safego"
	"github.com/alaric-ai/alaric/internal/types"
)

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
