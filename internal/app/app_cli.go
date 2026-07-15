package app

import (
	"context"
	"fmt"
	"strings"

	"github.com/alaric-ai/alaric/internal/commands"
	"github.com/alaric-ai/alaric/internal/goal"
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
	if err := a.beginGoalRun(plan.metadata); err != nil {
		h.CloseEvents()
		return fmt.Errorf("启动 Goal Run 失败: %w", err)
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
			stats := h.RunStats()
			h.CloseEvents()
			resolution, finishErr := a.finishGoalRun(plan.metadata, stats, result.err)
			if result.err != nil {
				return fmt.Errorf("执行失败: %w", result.err)
			}
			if finishErr != nil {
				return fmt.Errorf("Goal Run 收口失败: %w", finishErr)
			}
			finalMessages := result.msgs
			if resolution.ShouldContinue {
				info := interactiveGoalInfo(plan.metadata, session)
				var continuationErr error
				resolution, finalMessages, continuationErr = a.runGoalUntilResolved(ctx, info, 2, resolution)
				if continuationErr != nil {
					return continuationErr
				}
			}
			if resolution.Status != "" && resolution.Status != goal.StatusComplete {
				return goalRunResolutionError(strings.TrimSpace(fmt.Sprint(plan.metadata["goal_id"])), resolution)
			}
			printLastAssistantMessage(finalMessages)
			return nil

		case <-ctx.Done():
			h.Abort()
			_, _ = a.finishGoalRun(plan.metadata, h.RunStats(), ctx.Err())
			return ctx.Err()
		}
	}
}

func interactiveGoalInfo(metadata map[string]any, session *types.Session) commands.GoalInfo {
	info := commands.GoalInfo{
		ID:          strings.TrimSpace(fmt.Sprint(metadata["goal_id"])),
		Description: strings.TrimSpace(fmt.Sprint(metadata["description"])),
	}
	if session != nil {
		info.SessionID = session.ID
	}
	if info.SessionID == "" {
		info.SessionID = strings.TrimSpace(fmt.Sprint(metadata["session_id"]))
	}
	return info
}

func printLastAssistantMessage(messages []types.Message) {
	for index := len(messages) - 1; index >= 0; index-- {
		if messages[index].Role != types.RoleAssistant {
			continue
		}
		for _, part := range messages[index].Parts {
			if text, ok := part.(types.TextContent); ok && strings.TrimSpace(text.Text) != "" {
				fmt.Println(text.Text)
			}
		}
		return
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
