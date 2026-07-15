package app

import (
	"fmt"
	"time"

	"github.com/alaric-ai/alaric/internal/config"
	"github.com/alaric-ai/alaric/internal/harness"
	"github.com/alaric-ai/alaric/internal/types"
)

// NewHarness 创建编排引擎（自动创建或恢复 Session）
func (a *App) NewHarness(sessionID *string, maxTurns int) (*harness.Harness, *types.Session, error) {
	return a.newHarness(sessionID, maxTurns, "")
}

// NewHarnessForThread 创建绑定到指定 Agent 线程的编排引擎。
func (a *App) NewHarnessForThread(sessionID *string, maxTurns int, threadID string) (*harness.Harness, *types.Session, error) {
	return a.newHarness(sessionID, maxTurns, threadID)
}

func (a *App) newHarness(sessionID *string, maxTurns int, threadID string) (*harness.Harness, *types.Session, error) {
	defaultProvider, err := a.defaultHarnessProvider()
	if err != nil {
		return nil, nil, fmt.Errorf("没有可用的 Provider: %w", err)
	}

	var opts []harness.Option
	if threadID != "" {
		opts = append(opts, harness.WithThreadID(threadID))
	}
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
			s, err := a.DB.CreateSession(nil, title, "")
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

func drainHarnessEvents(events <-chan harness.Event) {
	for range events {
	}
}
