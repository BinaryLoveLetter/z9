package tui

import (
	"context"
	"fmt"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/alaric-ai/alaric/internal/harness"
	"github.com/alaric-ai/alaric/internal/safego"
	"github.com/alaric-ai/alaric/internal/types"
)

// Event 内部事件类型
type Event int

const (
	EventNone Event = iota
	EventQuit
	EventConfirm
	EventCancel
	EventStreamStart
	EventStreamChunk
	EventStreamDone
	EventToolUse
	EventToolResult
	EventPermissionRequest
	EventError
)

// listenEvents 监听内部事件通道，将事件转为 Bubble Tea 消息
func (m *Model) listenEvents() tea.Cmd {
	return func() tea.Msg {
		return <-m.eventCh
	}
}

func (m *Model) handleEvent(event Event) (tea.Model, tea.Cmd) {
	switch event {
	case EventStreamStart:
		m.streaming = true
		return m, m.listenEvents()

	case EventStreamChunk:
		// streamBuf 已由 goroutine 写入，触发重绘即可
		return m, m.listenEvents()

	case EventStreamDone:
		m.streaming = false
		m.running = false
		m.streamMu.Lock()
		content := m.streamBuf.String()
		m.streamBuf.Reset()
		m.streamMu.Unlock()
		if content != "" {
			m.messages = append(m.messages, ChatMessage{
				Role: "assistant", Content: content,
			})
		}
		return m, m.listenEvents()

	case EventToolUse:
		return m, m.listenEvents()

	case EventToolResult:
		return m, m.listenEvents()

	case EventPermissionRequest:
		if m.permissionBroker == nil {
			return m, m.listenEvents()
		}
		req, ok := m.permissionBroker.NextRequest()
		if !ok {
			return m, m.listenEvents()
		}
		m.activePermission = req
		m.permDialog = NewPermDialogFromRequest(req.data)
		m.page = PagePermDialog
		return m, m.listenEvents()

	case EventError:
		m.streaming = false
		m.running = false
		m.streamMu.Lock()
		content := m.streamBuf.String()
		m.streamBuf.Reset()
		m.streamMu.Unlock()
		if content != "" {
			m.messages = append(m.messages, ChatMessage{
				Role: "error", Content: content, IsError: true,
			})
		}
		return m, m.listenEvents()

	case EventConfirm:
		m.page = PageChat
		return m, m.listenEvents()

	case EventCancel:
		m.running = false
		m.streaming = false
		m.streamMu.Lock()
		m.streamBuf.Reset()
		m.streamMu.Unlock()
		if m.cancel != nil {
			m.cancel()
		}
		return m, m.listenEvents()

	case EventQuit:
		return m, tea.Quit

	default:
		return m, m.listenEvents()
	}
}

func (m *Model) demoRespond(input string) {
	defer m.clearActiveGoalRun()
	m.eventCh <- EventStreamStart
	demoResponse := generateDemoResponse(input)
	for _, chunk := range splitIntoChunks(demoResponse, 3) {
		m.streamMu.Lock()
		m.streamBuf.WriteString(chunk)
		m.streamMu.Unlock()
		m.eventCh <- EventStreamChunk
	}
	m.eventCh <- EventStreamDone
}

func (m *Model) realRespond(input string) {
	m.eventCh <- EventStreamStart
	m.ctx, m.cancel = context.WithCancel(context.Background())

	userMsg := types.Message{
		Role: types.RoleUser,
		Parts: []types.ContentPart{
			types.TextContent{Text: input},
		},
	}

	doneCh := make(chan struct{})
	eventsDone := make(chan struct{})

	safego.Go("tui.harness_events", func() {
		defer close(eventsDone)
		m.pumpHarnessEvents(doneCh)
	})

	safego.Go("tui.harness_run", func() {
		msgs, err := m.harness.Run(m.ctx, []types.Message{userMsg})
		stats := m.harness.RunStats()
		close(doneCh)
		<-eventsDone
		finishErr := m.finishActiveGoal(stats, err)
		if finishErr != nil {
			m.streamMu.Lock()
			m.streamBuf.WriteString(fmt.Sprintf("\n[Goal 收口失败: %s]", finishErr))
			m.streamMu.Unlock()
		}
		if err != nil || finishErr != nil {
			m.eventCh <- EventError
		} else {
			m.eventCh <- EventStreamDone
		}
		_ = msgs
	})
}

// pumpHarnessEvents 将 harness 编排事件转为 TUI 事件
func (m *Model) pumpHarnessEvents(done <-chan struct{}) {
	for {
		select {
		case event, ok := <-m.harness.Events():
			if !ok {
				return
			}
			switch event.Type {
			case harness.EventContentDelta:
				if delta, ok := event.Data.(string); ok {
					m.streamMu.Lock()
					m.streamBuf.WriteString(delta)
					m.streamMu.Unlock()
					m.eventCh <- EventStreamChunk
				}

			case harness.EventContentDone:
				// Harness 子事件只更新内容；终态由 realRespond 在 Goal 收口后发送。

			case harness.EventToolCall:
				if td, ok := event.Data.(harness.ToolCallData); ok {
					m.messages = append(m.messages, ChatMessage{
						Role:    "tool",
						Content: formatToolCall(td),
						Tool:    &td,
						IsTool:  true,
					})
					m.eventCh <- EventToolUse
				}

			case harness.EventToolResult:
				if tr, ok := event.Data.(harness.ToolResultData); ok {
					m.messages = append(m.messages, ChatMessage{
						Role:       "tool_result",
						Content:    formatToolResult(tr),
						ToolResult: &tr,
						IsTool:     true,
						IsToolDone: true,
					})
					m.eventCh <- EventToolResult
				}

			case harness.EventError:
				if errStr, ok := event.Data.(string); ok {
					m.streamMu.Lock()
					m.streamBuf.WriteString(fmt.Sprintf("\n[❌ %s]", errStr))
					m.streamMu.Unlock()
					m.eventCh <- EventStreamChunk
				}

			case harness.EventTurnComplete:

			case harness.EventBudgetExceeded:
				m.streamMu.Lock()
				m.streamBuf.WriteString("\n[💰 预算耗尽]")
				m.streamMu.Unlock()
				m.eventCh <- EventStreamChunk
			}

		case <-done:
			m.drainRemainingEvents()
			return
		}
	}
}

func (m *Model) drainRemainingEvents() {
	for {
		select {
		case event, ok := <-m.harness.Events():
			if !ok {
				return
			}
			switch event.Type {
			case harness.EventContentDelta:
				if delta, ok := event.Data.(string); ok {
					m.streamMu.Lock()
					m.streamBuf.WriteString(delta)
					m.streamMu.Unlock()
					m.eventCh <- EventStreamChunk
				}
			case harness.EventContentDone:
				// 由 realRespond 在权威 Goal 收口后发送唯一终态。
			case harness.EventToolCall:
				if td, ok := event.Data.(harness.ToolCallData); ok {
					m.messages = append(m.messages, ChatMessage{
						Role:    "tool",
						Content: formatToolCall(td),
						Tool:    &td,
						IsTool:  true,
					})
					m.eventCh <- EventToolUse
				}
			case harness.EventToolResult:
				if tr, ok := event.Data.(harness.ToolResultData); ok {
					m.messages = append(m.messages, ChatMessage{
						Role:       "tool_result",
						Content:    formatToolResult(tr),
						ToolResult: &tr,
						IsTool:     true,
						IsToolDone: true,
					})
					m.eventCh <- EventToolResult
				}
			case harness.EventError:
				if errStr, ok := event.Data.(string); ok {
					m.streamMu.Lock()
					m.streamBuf.WriteString(fmt.Sprintf("\n[%s]", errStr))
					m.streamMu.Unlock()
					m.eventCh <- EventStreamChunk
				}
			case harness.EventBudgetExceeded:
				m.streamMu.Lock()
				m.streamBuf.WriteString("\n[budget exceeded]")
				m.streamMu.Unlock()
				m.eventCh <- EventStreamChunk
			case harness.EventThinking:
				// 忽略，窗口模式下不展示
			case harness.EventTurnStarted:
				// 忽略
			case harness.EventTurnComplete:
				// 忽略
			case harness.EventUsage:
				// 忽略
			}
		default:
			return
		}
	}
}
