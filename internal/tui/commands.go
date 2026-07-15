package tui

import (
	"context"
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/alaric-ai/alaric/internal/commands"
	"github.com/alaric-ai/alaric/internal/harness"
	"github.com/alaric-ai/alaric/internal/safego"
	"github.com/alaric-ai/alaric/internal/types"
)

func (m *Model) handleSlashCommand(cmd string) (tea.Model, tea.Cmd) {
	name, args := parseSlashCommand(cmd)
	if name == "/exit" || name == "/quit" || name == "/q" {
		m.page = PageDialog
		m.dialog = NewConfirmDialog("确认退出", "确定要退出 Alaric 吗？(y/n)")
		return m, nil
	}

	if m.commands == nil {
		m.messages = append(m.messages, ChatMessage{
			Role:    "error",
			Content: "命令系统未初始化。",
			IsError: true,
		})
		return m, nil
	}

	command, ok := m.commands.Get(name)
	if !ok {
		m.messages = append(m.messages, ChatMessage{
			Role:    "error",
			Content: fmt.Sprintf("未知命令: %s。使用 /help 查看可用命令。", name),
			IsError: true,
		})
		return m, nil
	}

	result, err := command.Handler.Handle(context.Background(), args, m.commandContext(cmd))
	if err != nil {
		m.messages = append(m.messages, ChatMessage{
			Role:    "error",
			Content: fmt.Sprintf("命令执行失败: %v", err),
			IsError: true,
		})
		return m, nil
	}

	if clear, _ := result.Metadata["clear"].(bool); clear {
		m.messages = nil
	}

	switch result.Action {
	case commands.ActionAbort:
		m.page = PageDialog
		m.dialog = NewConfirmDialog("确认退出", "确定要退出 Alaric 吗？(y/n)")
	case commands.ActionCompact:
		// 已由服务回调完成压缩，UI 只展示命令结果。
	}

	if restoreID, _ := result.Metadata["restore_session_id"].(string); restoreID != "" {
		if err := m.restoreHistorySession(restoreID); err != nil {
			m.messages = append(m.messages, ChatMessage{
				Role:    "error",
				Content: fmt.Sprintf("恢复会话失败: %v", err),
				IsError: true,
			})
			return m, nil
		}
		if commands.ShouldRunHarness(command.Def, result) {
			m.activateGoalRun(result.Metadata)
			return m.submitPromptFromCommand(result.Content)
		}
		if result.Content != "" {
			m.messages = append(m.messages, ChatMessage{
				Role:    "system",
				Content: result.Content,
			})
		}
		return m, nil
	}

	if commands.ShouldRunHarness(command.Def, result) {
		m.activateGoalRun(result.Metadata)
		return m.submitPromptFromCommand(result.Content)
	}

	if result.Content != "" {
		m.messages = append(m.messages, ChatMessage{
			Role:    "system",
			Content: result.Content,
		})
	}

	return m, nil
}

func (m *Model) activateGoalRun(metadata map[string]any) {
	m.clearActiveGoalRun()
	goalID := strings.TrimSpace(fmt.Sprint(metadata["goal_id"]))
	if goalID == "" || goalID == "<nil>" {
		return
	}
	m.activeGoalID = goalID
	m.activeGoalMetadata = make(map[string]any, len(metadata))
	for key, value := range metadata {
		m.activeGoalMetadata[key] = value
	}
}

func (m *Model) clearActiveGoalRun() {
	m.activeGoalID = ""
	m.activeGoalMetadata = nil
}

func (m *Model) beginActiveGoalRun() error {
	if m.activeGoalMetadata == nil || m.goalRunCoordinator == nil {
		return nil
	}
	return m.goalRunCoordinator.BeginGoalRun(m.activeGoalMetadata)
}

func (m *Model) finishActiveGoal(stats harness.RunStats, runErr error) error {
	goalID := m.activeGoalID
	metadata := m.activeGoalMetadata
	defer m.clearActiveGoalRun()
	if goalID == "" || metadata == nil || m.goalRunCoordinator == nil {
		return nil
	}
	resolution, err := m.goalRunCoordinator.FinishGoalRun(metadata, stats, runErr)
	if err != nil {
		return err
	}
	if resolution.ShouldContinue {
		m.goalRunCoordinator.EnqueueGoalRun(goalID)
	}
	return nil
}

func parseSlashCommand(input string) (string, []string) {
	fields := strings.Fields(input)
	if len(fields) == 0 {
		return "", nil
	}
	return fields[0], fields[1:]
}

func (m *Model) commandContext(input string) commands.CommandContext {
	sessionID := ""
	if m.session != nil {
		sessionID = m.session.ID
	}
	workingDir := ""
	if m.services != nil {
		workingDir = m.services.WorkingDir
	}
	return commands.CommandContext{
		SessionID:  sessionID,
		WorkingDir: workingDir,
		Input:      input,
		Messages:   m.harnessMessages(),
		Services:   m.services,
	}
}

func (m *Model) harnessMessages() []types.Message {
	if m.harness == nil {
		return nil
	}
	return m.harness.Messages()
}

func (m *Model) restoreHistorySession(sessionID string) error {
	if m.running {
		return fmt.Errorf("当前仍有任务在运行")
	}
	if m.restoreSession == nil {
		return fmt.Errorf("会话恢复服务未初始化")
	}
	h, session, err := m.restoreSession(sessionID)
	if err != nil {
		return err
	}
	if h == nil || session == nil {
		return fmt.Errorf("会话恢复服务返回空结果")
	}
	m.SetHarness(h, session)
	return nil
}

func (m *Model) submitPromptFromCommand(prompt string) (tea.Model, tea.Cmd) {
	if m.running {
		return m, nil
	}
	if !m.demoMode && m.harness != nil {
		if err := m.beginActiveGoalRun(); err != nil {
			m.clearActiveGoalRun()
			m.messages = append(m.messages, ChatMessage{
				Role:    "error",
				Content: fmt.Sprintf("Goal 启动失败: %v", err),
				IsError: true,
			})
			return m, nil
		}
	}
	m.history = append(m.history, prompt)
	m.historyIdx = len(m.history)
	m.messages = append(m.messages, ChatMessage{Role: "user", Content: prompt})
	m.input = ""
	m.cursorPos = 0
	m.scrollOffset = 0
	m.running = true
	m.streaming = true
	m.streamMu.Lock()
	m.streamBuf.Reset()
	m.streamMu.Unlock()

	if m.demoMode {
		safego.Go("tui.demo_respond", func() { m.demoRespond(prompt) })
	} else if m.harness != nil {
		safego.Go("tui.real_respond", func() { m.realRespond(prompt) })
	} else {
		m.clearActiveGoalRun()
		m.messages = append(m.messages, ChatMessage{
			Role:    "error",
			Content: "未配置 AI Provider。请设置 API Key 环境变量后重启。",
			IsError: true,
		})
		m.running = false
		m.streaming = false
	}
	return m, nil
}
