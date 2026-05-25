package tui

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/alaric-ai/alaric/internal/commands"
	"github.com/alaric-ai/alaric/internal/harness"
	"github.com/alaric-ai/alaric/internal/safego"
	"github.com/alaric-ai/alaric/internal/types"
)

// Page 页面标识
type Page int

const (
	PageChat Page = iota
	PageHelp
	PageLogs
	PageDialog
	PagePermDialog
	PageFileTree
	PageAgents
	PageGoal
)

// SidebarTab 侧边栏标签
type SidebarTab int

const (
	SidebarSessions SidebarTab = iota
	SidebarStatus
	SidebarFiles
	SidebarAgent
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

// DialogType 对话框类型
type DialogType int

const (
	DialogPermission DialogType = iota
	DialogConfirm
	DialogQuit
)

// ============================================================================
// Model — Bubble Tea 主模型
// ============================================================================

type Model struct {
	width  int
	height int
	page   Page

	chat   ChatModel
	help   HelpModel
	dialog DialogModel
	logs   LogsPage

	statusBar    string
	statusModel  string
	statusTokens int
	statusCost   float64
	statusMode   string
	statusSkills int

	messages     []ChatMessage
	input        string
	cursorPos    int
	streaming    bool
	streamBuf    strings.Builder
	streamMu     sync.Mutex
	eventCh      chan Event
	running      bool
	scrollOffset int

	// 输入历史
	history    []string
	historyIdx int
	tempInput  string // 浏览历史时临时保存当前输入

	harness        *harness.Harness
	session        *types.Session
	commands       *commands.Registry
	services       *commands.ServiceContext
	ctx            context.Context
	cancel         context.CancelFunc
	demoMode       bool
	restoreSession func(sessionID string) (*harness.Harness, *types.Session, error)
	activeGoalID   string

	// 权限弹窗
	permDialog       PermDialogModel
	permissionBroker *PermissionBroker
	activePermission *permissionRequest
	permissionStore  PermissionStore

	showSidebar bool
	sidebarTab  SidebarTab
	// Phase 2 新增组件
	fileTree    FileTreeModel
	diffView    DiffView
	agentsTable AgentsTable
	goalProg    GoalProgress
	workingDir  string
}

// ChatMessage 聊天消息（UI 层）
type ChatMessage struct {
	Role       string
	Content    string
	IsError    bool
	IsTool     bool
	IsToolDone bool
	Tool       *harness.ToolCallData
	ToolResult *harness.ToolResultData
}

// ============================================================================
// 初始化
// ============================================================================

func NewModel() *Model {
	eventCh := make(chan Event, 100)

	wd, _ := os.Getwd()
	permissionBroker := NewPermissionBroker()
	permissionBroker.SetNotify(func() {
		select {
		case eventCh <- EventPermissionRequest:
		default:
		}
	})

	return &Model{
		page:             PageChat,
		chat:             NewChatModel(),
		help:             NewHelpModel(),
		dialog:           NewDialogModel(),
		logs:             NewLogsPage(),
		eventCh:          eventCh,
		statusBar:        statusBarContent("Demo 模式", 0, 0, "demo"),
		statusModel:      "Demo 模式",
		statusMode:       "demo",
		demoMode:         true,
		permissionBroker: permissionBroker,
		fileTree:         NewFileTree(wd),
		diffView:         NewDiffView(),
		agentsTable:      NewAgentsTable(),
		goalProg:         NewGoalProgress(),
		workingDir:       wd,
	}
}

func (m *Model) Init() tea.Cmd {
	return m.listenEvents()
}

// listenEvents 监听内部事件通道，将事件转为 Bubble Tea 消息
func (m *Model) listenEvents() tea.Cmd {
	return func() tea.Msg {
		return <-m.eventCh
	}
}

// ============================================================================
// Update — 事件处理
// ============================================================================

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.chat.SetSize(msg.Width, msg.Height-3)
		m.fileTree.SetSize(msg.Width-4, msg.Height-4)
		m.diffView.SetSize(msg.Width-4, msg.Height-4)
		m.agentsTable.SetSize(msg.Width-4, msg.Height-4)
		m.goalProg.SetSize(msg.Width-4, msg.Height-4)
		// Delegate to sub-models based on current page
		switch m.page {
		case PageFileTree:
			ft, cmd := m.fileTree.Update(msg)
			m.fileTree = ft
			return m, cmd
		case PageAgents:
			at, cmd := m.agentsTable.Update(msg)
			m.agentsTable = at
			return m, cmd
		case PageGoal:
			gp, cmd := m.goalProg.Update(msg)
			m.goalProg = gp
			return m, cmd
		}

		return m, nil

	case Event:
		return m.handleEvent(msg)

	case tea.KeyMsg:
		return m.handleKey(msg)
	}

	return m, nil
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

func (m *Model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()

	switch m.page {
	case PageHelp:
		m.page = PageChat
		return m, m.listenEvents()

	case PageLogs:
		if key == "ctrl+l" || key == "esc" {
			m.page = PageChat
		}
		return m, m.listenEvents()

	case PageDialog:
		return m.handleDialogKey(key)

	case PagePermDialog:
		return m.handlePermDialogKey(key)

	case PageFileTree, PageAgents, PageGoal:
		if key == "esc" {
			m.page = PageChat
		}
		return m, m.listenEvents()

	default:
		return m.handleChatKey(key)
	}
}

func (m *Model) handleChatKey(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "ctrl+c":
		if m.running {
			m.eventCh <- EventCancel
			m.running = false
			m.streaming = false
			return m, m.listenEvents()
		}
		m.page = PageDialog
		m.dialog = NewConfirmDialog("确认退出", "确定要退出 Alaric 吗？(y/n)")
		return m, m.listenEvents()

	case "ctrl+h", "?":
		m.page = PageHelp
		return m, m.listenEvents()

	case "ctrl+l":
		m.page = PageLogs
		return m, m.listenEvents()

	case "ctrl+b":
		m.showSidebar = !m.showSidebar
		return m, m.listenEvents()

	case "ctrl+1":
		m.sidebarTab = SidebarSessions
		m.showSidebar = true
		return m, m.listenEvents()

	case "ctrl+2":
		m.sidebarTab = SidebarStatus
		m.showSidebar = true
		return m, m.listenEvents()

	case "ctrl+3":
		m.sidebarTab = SidebarFiles
		m.showSidebar = true
		return m, m.listenEvents()

	case "ctrl+4":
		m.sidebarTab = SidebarAgent
		m.showSidebar = true
		return m, m.listenEvents()

	case "ctrl+f":
		m.page = PageFileTree
		return m, m.listenEvents()

	case "ctrl+g":
		m.page = PageGoal
		return m, m.listenEvents()

	case "ctrl+t":
		m.page = PageAgents
		return m, m.listenEvents()

	case "ctrl+p":
		return m.showCommandPalette()

	case "up":
		return m.navigateHistory(-1)

	case "down":
		return m.navigateHistory(1)

	case "pgup":
		m.scrollOffset += 10
		if m.scrollOffset > len(m.messages) {
			m.scrollOffset = len(m.messages)
		}
		return m, m.listenEvents()

	case "pgdown":
		m.scrollOffset -= 10
		if m.scrollOffset < 0 {
			m.scrollOffset = 0
		}
		return m, m.listenEvents()

	case "home":
		m.scrollOffset = len(m.messages)
		return m, m.listenEvents()

	case "end":
		m.scrollOffset = 0
		return m, m.listenEvents()

	case "enter":
		if m.input == "" {
			return m, m.listenEvents()
		}
		return m.submitInput()

	case "backspace":
		if m.cursorPos > 0 {
			m.input = m.input[:m.cursorPos-1] + m.input[m.cursorPos:]
			m.cursorPos--
		}
		return m, m.listenEvents()

	case "left":
		if m.cursorPos > 0 {
			m.cursorPos--
		}
		return m, m.listenEvents()

	case "right":
		if m.cursorPos < len(m.input) {
			m.cursorPos++
		}
		return m, m.listenEvents()

	case "ctrl+a":
		m.cursorPos = 0
		return m, m.listenEvents()

	case "ctrl+e":
		m.cursorPos = len(m.input)
		return m, m.listenEvents()

	case "ctrl+k":
		if m.cursorPos <= len(m.input) {
			m.input = m.input[:m.cursorPos]
		}
		return m, m.listenEvents()

	default:
		if len(key) == 1 {
			m.input = m.input[:m.cursorPos] + key + m.input[m.cursorPos:]
			m.cursorPos++
		} else if key == "space" {
			m.input = m.input[:m.cursorPos] + " " + m.input[m.cursorPos:]
			m.cursorPos++
		}
		return m, m.listenEvents()
	}
}

func (m *Model) handleDialogKey(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "y", "Y", "enter":
		if m.dialog.IsQuit {
			return m, tea.Quit
		}
		if m.dialog.IsPermission {
			m.eventCh <- EventConfirm
		}
		m.page = PageChat
		return m, m.listenEvents()

	case "n", "N", "esc":
		if m.dialog.IsPermission {
			m.eventCh <- EventCancel
		}
		m.page = PageChat
		return m, m.listenEvents()
	}
	return m, m.listenEvents()
}

func (m *Model) handlePermDialogKey(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "a", "A":
		m.permDialog.SelectedOption = 0
		return m.confirmPermAction()

	case "s", "S":
		m.permDialog.SelectedOption = 1
		return m.confirmPermAction()

	case "d", "D":
		m.permDialog.SelectedOption = 2
		return m.confirmPermAction()

	case "left":
		m.permDialog.Prev()
		return m, m.listenEvents()

	case "right":
		m.permDialog.Next()
		return m, m.listenEvents()

	case "enter", " ":
		return m.confirmPermAction()

	case "esc":
		m.permDialog.SelectedOption = 2 // Deny
		return m.confirmPermAction()
	}
	return m, m.listenEvents()
}

func (m *Model) confirmPermAction() (tea.Model, tea.Cmd) {
	m.page = PageChat
	switch m.permDialog.Action() {
	case PermAllow:
		if m.activePermission != nil {
			m.activePermission.respond(types.PermissionDecision{
				Behavior: "allow",
				Reason:   "approved by user",
			})
			m.activePermission = nil
		} else {
			m.eventCh <- EventConfirm
		}
	case PermAllowSession:
		if m.activePermission != nil {
			if m.permissionBroker != nil {
				m.permissionBroker.AllowSession(m.activePermission)
			} else {
				m.activePermission.respond(types.PermissionDecision{
					Behavior: "allow",
					Reason:   "approved for session by user",
				})
			}
			m.activePermission = nil
		} else {
			m.eventCh <- EventConfirm
		}
	case PermDeny:
		if m.activePermission != nil {
			m.activePermission.respond(types.PermissionDecision{
				Behavior: "deny",
				Reason:   "denied by user",
			})
			m.activePermission = nil
		} else {
			m.eventCh <- EventCancel
		}
	}
	return m, m.listenEvents()
}

func (m *Model) submitInput() (tea.Model, tea.Cmd) {
	input := strings.TrimSpace(m.input)

	if strings.HasPrefix(input, "/") {
		return m.handleSlashCommand(input)
	}

	m.history = append(m.history, input)
	m.historyIdx = len(m.history)
	m.messages = append(m.messages, ChatMessage{Role: "user", Content: input})
	m.input = ""
	m.cursorPos = 0
	m.scrollOffset = 0
	m.running = true
	m.streaming = true
	m.streamMu.Lock()
	m.streamBuf.Reset()
	m.streamMu.Unlock()

	if m.demoMode {
		safego.Go("tui.demo_respond", func() { m.demoRespond(input) })
	} else if m.harness != nil {
		safego.Go("tui.real_respond", func() { m.realRespond(input) })
	} else {
		m.messages = append(m.messages, ChatMessage{
			Role: "error", Content: "未配置 AI Provider。请设置 API Key 环境变量后重启。",
			IsError: true,
		})
		m.running = false
		m.streaming = false
	}

	return m, nil
}

func (m *Model) demoRespond(input string) {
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

	safego.Go("tui.harness_run", func() {
		defer close(doneCh)
		msgs, err := m.harness.Run(m.ctx, []types.Message{userMsg})
		m.finishActiveGoal(err)
		if err != nil {
			m.eventCh <- EventError
		}
		_ = msgs
	})

	safego.Go("tui.harness_events", func() { m.pumpHarnessEvents(doneCh) })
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
				m.eventCh <- EventStreamDone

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
					m.eventCh <- EventError
				}

			case harness.EventTurnComplete:

			case harness.EventBudgetExceeded:
				m.streamMu.Lock()
				m.streamBuf.WriteString("\n[💰 预算耗尽]")
				m.streamMu.Unlock()
				m.eventCh <- EventStreamDone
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
			case harness.EventContentDone:
				m.eventCh <- EventStreamDone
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
					m.eventCh <- EventError
				}
			case harness.EventBudgetExceeded:
				m.streamMu.Lock()
				m.streamBuf.WriteString("\n[budget exceeded]")
				m.streamMu.Unlock()
				m.eventCh <- EventStreamDone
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
			if goalID, _ := result.Metadata["goal_id"].(string); goalID != "" {
				m.activeGoalID = goalID
			}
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
		if goalID, _ := result.Metadata["goal_id"].(string); goalID != "" {
			m.activeGoalID = goalID
		}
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

func (m *Model) finishActiveGoal(runErr error) {
	goalID := m.activeGoalID
	if goalID == "" || m.services == nil {
		return
	}
	m.activeGoalID = ""
	if runErr != nil {
		if m.services.GoalFail != nil {
			_ = m.services.GoalFail(goalID, runErr.Error())
		}
		return
	}
	if m.services.GoalComplete != nil {
		_ = m.services.GoalComplete(goalID)
	}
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

// ============================================================================
// View — 渲染
// ============================================================================

func (m *Model) View() string {
	switch m.page {
	case PageHelp:
		return m.help.View(m.width, m.height)
	case PageLogs:
		return m.logs.View(m.width, m.height)
	case PageDialog:
		return m.dialog.View(m.width, m.height)

	case PagePermDialog:
		return m.permDialog.View(m.width, m.height)
	case PageFileTree:
		return m.fileTree.View()
	case PageAgents:
		return m.agentsTable.View()
	case PageGoal:
		return m.goalProg.View()

	default:
		return m.chatView()
	}
}

func (m *Model) chatView() string {
	if m.showSidebar && m.width >= 80 {
		return m.chatViewWithSidebar()
	}
	return m.chatViewPlain()
}

func (m *Model) chatViewPlain() string {
	var sb strings.Builder

	messagesStr := m.renderMessages()
	sb.WriteString(messagesStr)

	if m.streaming {
		m.streamMu.Lock()
		bufLen := m.streamBuf.Len()
		bufStr := m.streamBuf.String()
		m.streamMu.Unlock()
		if bufLen > 0 {
			streamContent := AssistantBlockStyle.Width(m.width - 6).Render(bufStr)
			sb.WriteString(streamContent)
			sb.WriteString("\n")
		}
	}

	inputLine := m.renderInputLine()
	sb.WriteString(inputLine)

	statusBar := StatusStyle.Width(m.width).Render(m.statusBar)
	sb.WriteString("\n" + statusBar)

	return sb.String()
}

func (m *Model) chatViewWithSidebar() string {
	sidebarWidth := 28
	chatWidth := m.width - sidebarWidth
	if chatWidth < 30 {
		sidebarWidth = m.width - 30
		chatWidth = 30
	}

	sidebarContent := m.renderSidebar(sidebarWidth)

	chatContent := m.renderMessagesWithWidth(chatWidth)

	if m.streaming {
		m.streamMu.Lock()
		bufLen := m.streamBuf.Len()
		bufStr := m.streamBuf.String()
		m.streamMu.Unlock()
		if bufLen > 0 {
			chatContent += "\n" + AssistantBlockStyle.Width(chatWidth-4).Render(bufStr)
		} else {
			chatContent += "\n" + SpinnerStyle.Render("● 思考中...")
		}
	}

	inputLine := InputPromptStyle.Render("> ")
	cursorDisplay := m.input
	if m.cursorPos >= len(m.input) {
		cursorDisplay += "█"
	} else {
		cursorDisplay = m.input[:m.cursorPos] + "|" + m.input[m.cursorPos:]
	}
	if m.running {
		cursorDisplay = "[处理中...按 Ctrl+C 中断]"
	}
	hint := HelpTextStyle.Render(" [Ctrl+H 帮助] [Ctrl+B 侧栏]")
	inputLine = InputPromptStyle.Render("> ") + cursorDisplay + hint
	inputLine = lipgloss.NewStyle().Width(chatWidth).Render(inputLine)

	chatFull := chatContent + "\n" + inputLine

	sidebarStyle := lipgloss.NewStyle().
		Width(sidebarWidth).
		BorderRight(true).
		BorderStyle(lipgloss.NormalBorder()).
		BorderForeground(DimColor).
		Padding(0, 1)

	sidebarRendered := sidebarStyle.Render(sidebarContent)
	chatRendered := lipgloss.NewStyle().Width(chatWidth).Render(chatFull)

	statusBar := StatusStyle.Width(m.width).Render(m.statusBar)

	return lipgloss.JoinHorizontal(lipgloss.Top, sidebarRendered, chatRendered) + "\n" + statusBar
}

func (m *Model) renderMessagesWithWidth(w int) string {
	var sb strings.Builder
	startIdx := len(m.messages) - m.scrollOffset
	maxVisible := m.height - 5
	if startIdx < 0 {
		startIdx = 0
	}
	endIdx := startIdx + maxVisible
	if endIdx > len(m.messages) {
		endIdx = len(m.messages)
	}

	if m.scrollOffset > 0 {
		hint := HelpTextStyle.Render(fmt.Sprintf("[↑ 历史 %d/%d ↑]", len(m.messages)-endIdx, len(m.messages)))
		sb.WriteString(hint + "\n")
	}

	for i := startIdx; i < endIdx; i++ {
		msg := m.messages[i]
		var rendered string

		switch msg.Role {
		case "user":
			rendered = UserBlockStyle.Width(w - 4).Render("> " + msg.Content)
		case "assistant", "system":
			rendered = RenderMarkdown(msg.Content, w-6)
			rendered = AssistantBlockStyle.Width(w - 6).Render(rendered)
		case "tool":
			rendered = ToolBlockStyle.Width(w - 6).Render(msg.Content)
		case "tool_result":
			rendered = RenderMarkdown(msg.Content, w-6)
			rendered = ToolResultStyle.Width(w - 6).Render(rendered)
		case "error":
			rendered = ErrorBlockStyle.Width(w - 6).Render("[错误] " + msg.Content)
		default:
			rendered = msg.Content
		}

		sb.WriteString(rendered)
		sb.WriteString("\n")
	}

	if m.streaming {
		m.streamMu.Lock()
		bufLen := m.streamBuf.Len()
		bufStr := m.streamBuf.String()
		m.streamMu.Unlock()
		if bufLen > 0 {
			rendered := RenderStreamingMarkdown(bufStr, w-6)
			rendered = AssistantBlockStyle.Width(w - 6).Render(rendered)
			sb.WriteString(rendered)
			sb.WriteString("\n")
		}
	}

	return sb.String()
}

func (m *Model) renderSidebar(w int) string {
	var sb strings.Builder

	headerStyle := lipgloss.NewStyle().
		Foreground(PrimaryColor).
		Bold(true).
		Width(w).
		Align(lipgloss.Center).
		Padding(0, 0, 1, 0)
	sb.WriteString(headerStyle.Render("Alaric 控制台") + "\n")

	tabs := []struct {
		name string
		tab  SidebarTab
	}{
		{"会话", SidebarSessions},
		{"状态", SidebarStatus},
		{"文件", SidebarFiles},
		{"智能体", SidebarAgent},
	}
	var tabRenders []string
	for _, t := range tabs {
		style := lipgloss.NewStyle().
			Padding(0, 2).
			Foreground(MutedColor)
		if m.sidebarTab == t.tab {
			style = style.
				Foreground(PrimaryColor).
				Bold(true).
				BorderBottom(true).
				BorderForeground(PrimaryColor)
		}
		tabRenders = append(tabRenders, style.Render(t.name))
	}
	tabLine := lipgloss.JoinHorizontal(lipgloss.Top, tabRenders...)
	sb.WriteString(lipgloss.NewStyle().Width(w).Render(tabLine) + "\n\n")

	switch m.sidebarTab {
	case SidebarSessions:
		sb.WriteString(m.renderSidebarSessions(w))
	case SidebarStatus:
		sb.WriteString(m.renderSidebarStatus(w))
	case SidebarFiles:
		sb.WriteString(m.renderSidebarFiles(w))
	case SidebarAgent:
		sb.WriteString(m.renderSidebarAgent(w))
	}

	return sb.String()
}

func (m *Model) renderSidebarSessions(w int) string {
	var sb strings.Builder
	labelStyle := lipgloss.NewStyle().Foreground(SecondaryColor).Bold(true)
	mutedStyle := lipgloss.NewStyle().Foreground(MutedColor)

	if m.session != nil {
		sb.WriteString(labelStyle.Render("当前会话") + "\n")
		sb.WriteString(mutedStyle.Render(truncateStr(m.session.Title, w-4)) + "\n")
		sb.WriteString(mutedStyle.Render("ID: "+truncateStr(m.session.ID, w-8)) + "\n")
		if m.session.MessageCount > 0 {
			sb.WriteString(mutedStyle.Render(fmt.Sprintf("消息: %d 条", m.session.MessageCount)) + "\n")
		}
	} else {
		sb.WriteString(mutedStyle.Render("无活跃会话") + "\n")
	}

	sb.WriteString("\n" + mutedStyle.Render("快捷键") + "\n")
	sb.WriteString(mutedStyle.Render("Ctrl+B 切换侧栏") + "\n")
	sb.WriteString(mutedStyle.Render("Ctrl+1/2/3 切标签") + "\n")
	sb.WriteString(mutedStyle.Render("Ctrl+H 帮助") + "\n")
	sb.WriteString(mutedStyle.Render("Ctrl+C 退出") + "\n")

	if m.activeGoalID != "" {
		sb.WriteString("\n" + labelStyle.Render("活跃 Goal") + "\n")
		sb.WriteString(mutedStyle.Render(m.activeGoalID) + "\n")
	}

	return sb.String()
}

func (m *Model) renderSidebarStatus(w int) string {
	var sb strings.Builder
	labelStyle := lipgloss.NewStyle().Foreground(SecondaryColor).Bold(true)
	valStyle := lipgloss.NewStyle().Foreground(TextColor)
	mutedStyle := lipgloss.NewStyle().Foreground(MutedColor)

	sb.WriteString(labelStyle.Render("模型") + "\n")
	sb.WriteString(valStyle.Render(m.statusModel) + "\n\n")

	sb.WriteString(labelStyle.Render("Token 用量") + "\n")
	sb.WriteString(valStyle.Render(fmt.Sprintf("%d tokens", m.statusTokens)) + "\n\n")

	sb.WriteString(labelStyle.Render("成本") + "\n")
	sb.WriteString(valStyle.Render(fmt.Sprintf("$%.4f", m.statusCost)) + "\n\n")

	sb.WriteString(labelStyle.Render("权限模式") + "\n")
	sb.WriteString(valStyle.Render(m.statusMode) + "\n\n")

	if m.statusSkills > 0 {
		sb.WriteString(labelStyle.Render("注入技能") + "\n")
		sb.WriteString(valStyle.Render(fmt.Sprintf("%d 个已加载", m.statusSkills)) + "\n\n")
	}

	sb.WriteString(labelStyle.Render("消息") + "\n")
	sb.WriteString(valStyle.Render(fmt.Sprintf("%d 条", len(m.messages))) + "\n\n")

	sb.WriteString(mutedStyle.Render(fmt.Sprintf("窗口: %dx%d", m.width, m.height)) + "\n")

	return sb.String()
}

func (m *Model) renderSidebarFiles(w int) string {
	var sb strings.Builder
	labelStyle := lipgloss.NewStyle().Foreground(SecondaryColor).Bold(true)
	mutedStyle := lipgloss.NewStyle().Foreground(MutedColor)

	sb.WriteString(labelStyle.Render("工作目录") + "\n")
	sb.WriteString(mutedStyle.Render(truncateStr(m.workingDir, w-4)) + "\n\n")

	files := FilterDirFiles(m.workingDir)
	count := len(files)
	sb.WriteString(labelStyle.Render(fmt.Sprintf("Go 文件 (%d)", count)) + "\n")
	for i, f := range files {
		if i >= 15 {
			sb.WriteString(mutedStyle.Render(fmt.Sprintf("... 还有 %d 个文件", count-15)) + "\n")
			break
		}
		rel, _ := filepath.Rel(m.workingDir, f)
		if rel == "" {
			rel = f
		}
		sb.WriteString(mutedStyle.Render("📄 "+rel) + "\n")
	}

	sb.WriteString("\n" + mutedStyle.Render("Ctrl+F 文件树 Ctrl+G Goal") + "\n")

	return sb.String()
}

func (m *Model) renderSidebarAgent(w int) string {
	var sb strings.Builder
	labelStyle := lipgloss.NewStyle().Foreground(SecondaryColor).Bold(true)
	mutedStyle := lipgloss.NewStyle().Foreground(MutedColor)

	sb.WriteString(labelStyle.Render("系统提示词") + "\n")
	sb.WriteString(mutedStyle.Render("Alaric — 帮助完成软件工程任务，使用简体中文回复。") + "\n\n")

	sb.WriteString(labelStyle.Render("注入技能") + "\n")
	if m.services != nil && m.services.SkillSummary != nil {
		skillSum := m.services.SkillSummary()
		sb.WriteString(mutedStyle.Render(fmt.Sprintf("%d 个已加载", skillSum.TotalSkills)) + "\n")
		for _, s := range skillSum.Skills {
			sb.WriteString(mutedStyle.Render(fmt.Sprintf("· %s", s.Name)) + "\n")
		}
	} else {
		sb.WriteString(mutedStyle.Render("0 个已加载") + "\n")
	}

	sb.WriteString("\n" + labelStyle.Render("工具清单") + "\n")
	if m.harness != nil {
		tools := m.harness.Tools()
		for _, t := range tools {
			sb.WriteString(mutedStyle.Render(fmt.Sprintf("· %s", t.Info().Name)) + "\n")
		}
	} else {
		sb.WriteString(mutedStyle.Render("未初始化") + "\n")
	}

	sb.WriteString("\n" + labelStyle.Render("LSP 服务器") + "\n")
	if m.services != nil && m.services.LSPSummary != nil {
		lspSum := m.services.LSPSummary()
		sb.WriteString(mutedStyle.Render(fmt.Sprintf("%d 活跃 / %d 已配置", lspSum.ActiveServers, len(lspSum.Servers))) + "\n")
	} else {
		sb.WriteString(mutedStyle.Render("未初始化") + "\n")
	}

	sb.WriteString("\n" + labelStyle.Render("MCP 服务器") + "\n")
	if m.services != nil && m.services.MCPSummary != nil {
		mcpSum := m.services.MCPSummary()
		sb.WriteString(mutedStyle.Render(fmt.Sprintf("%d 连接 / %d 配置", mcpSum.Connected, mcpSum.Configured)) + "\n")
		sb.WriteString(mutedStyle.Render(fmt.Sprintf("工具: %d  资源: %d  提示: %d", mcpSum.ToolCount, mcpSum.ResourceCount, mcpSum.PromptCount)) + "\n")
	} else {
		sb.WriteString(mutedStyle.Render("未初始化") + "\n")
	}

	return sb.String()
}

func truncateStr(s string, maxLen int) string {
	if maxLen < 4 {
		maxLen = 4
	}
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen-3] + "..."
}

func (m *Model) renderMessages() string {
	var sb strings.Builder
	startIdx := len(m.messages) - m.scrollOffset
	maxVisible := m.height - 5
	if startIdx < 0 {
		startIdx = 0
	}
	endIdx := startIdx + maxVisible
	if endIdx > len(m.messages) {
		endIdx = len(m.messages)
	}

	if m.scrollOffset > 0 {
		hint := HelpTextStyle.Render(fmt.Sprintf("[↑ 历史 %d/%d ↑]", len(m.messages)-endIdx, len(m.messages)))
		sb.WriteString(hint + "\n")
	}

	for i := startIdx; i < endIdx; i++ {
		msg := m.messages[i]
		var rendered string

		switch msg.Role {
		case "user":
			rendered = UserBlockStyle.Width(m.width - 4).Render("> " + msg.Content)
		case "assistant", "system":
			rendered = RenderMarkdown(msg.Content, m.width-6)
			rendered = AssistantBlockStyle.Width(m.width - 6).Render(rendered)
		case "tool":
			rendered = ToolBlockStyle.Width(m.width - 6).Render(msg.Content)
		case "tool_result":
			rendered = RenderMarkdown(msg.Content, m.width-6)
			rendered = ToolResultStyle.Width(m.width - 6).Render(rendered)
		case "error":
			rendered = ErrorBlockStyle.Width(m.width - 6).Render("[错误] " + msg.Content)
		default:
			rendered = msg.Content
		}

		sb.WriteString(rendered)
		sb.WriteString("\n")
	}

	// 流式时显示实时内容
	if m.streaming {
		m.streamMu.Lock()
		bufLen := m.streamBuf.Len()
		bufStr := m.streamBuf.String()
		m.streamMu.Unlock()
		if bufLen > 0 {
			rendered := RenderStreamingMarkdown(bufStr, m.width-6)
			rendered = AssistantBlockStyle.Width(m.width - 6).Render(rendered)
			sb.WriteString(rendered)
			sb.WriteString("\n")
		} else {
			spinner := SpinnerStyle.Render("● 思考中...")
			sb.WriteString(spinner)
		}
	}

	return sb.String()
}

func (m *Model) renderInputLine() string {
	prompt := InputPromptStyle.Render("> ")

	var inputLine string
	if m.cursorPos >= len(m.input) {
		inputLine = m.input + "█"
	} else {
		inputLine = m.input[:m.cursorPos] + "|" + m.input[m.cursorPos:]
	}

	if m.running {
		inputLine = "[处理中...按 Ctrl+C 中断]"
	}

	hint := HelpTextStyle.Render("  [Ctrl+H 帮助] [Ctrl+C 退出]")
	fullLine := prompt + inputLine + hint

	return fullLine
}

// ============================================================================
// 公共方法
// ============================================================================

// SetHarness 注入 Harness + Session，可选从 DB 恢复历史
func (m *Model) SetHarness(h *harness.Harness, session *types.Session) {
	if h == nil {
		return
	}
	m.harness = h
	m.session = session
	m.demoMode = false
	model := h.Model()
	m.SetStatus(string(model.ID), 0, 0, "connected")

	m.messages = chatMessagesFromHarness(h.Messages())
	if h != nil && m.permissionBroker != nil {
		h.SetPermissionRequester(m.permissionBroker)
	}
	if session != nil && m.permissionStore != nil && m.permissionBroker != nil {
		m.permissionBroker.SetPermissionStore(m.permissionStore, session.ID)
	}
}

func (m *Model) SetPermissionStore(store PermissionStore, sessionID string) {
	m.permissionStore = store
	if m.permissionBroker != nil {
		m.permissionBroker.SetPermissionStore(store, sessionID)
	}
}

func (m *Model) SetSessionRestorer(fn func(sessionID string) (*harness.Harness, *types.Session, error)) {
	m.restoreSession = fn
}

func (m *Model) SetCommands(registry *commands.Registry, services *commands.ServiceContext) {
	m.commands = registry
	m.services = services
	if m.services != nil {
		if m.services.SkillSummary != nil {
			m.statusSkills = m.services.SkillSummary().TotalSkills
			m.refreshStatusBar()
		}
		m.services.OnCompact = func() error {
			if m.harness == nil {
				return fmt.Errorf("Harness 未初始化")
			}
			return m.harness.Compact(context.Background())
		}
	}
}

func chatMessagesFromHarness(messages []types.Message) []ChatMessage {
	out := make([]ChatMessage, 0, len(messages))
	for _, msg := range messages {
		for _, part := range msg.Parts {
			if text, ok := part.(types.TextContent); ok {
				role := "system"
				switch msg.Role {
				case types.RoleUser:
					role = "user"
				case types.RoleAssistant:
					role = "assistant"
				}
				out = append(out, ChatMessage{
					Role: role, Content: text.Text,
				})
			}
		}
	}
	return out
}

func (m *Model) SetStatus(model string, tokens int, cost float64, mode string) {
	m.statusModel = model
	m.statusTokens = tokens
	m.statusCost = cost
	m.statusMode = mode
	m.refreshStatusBar()
}

func (m *Model) refreshStatusBar() {
	m.statusBar = statusBarContentWithSkills(m.statusModel, m.statusTokens, m.statusCost, m.statusMode, m.statusSkills)
}

func (m *Model) showCommandPalette() (tea.Model, tea.Cmd) {
	m.dialog = DialogModel{
		Title:   "命令面板",
		Message: "Ctrl+F 文件 | Ctrl+G Goal | Ctrl+T Agent\nCtrl+L 日志 | Ctrl+1-4 侧栏 | Ctrl+H 帮助\nCtrl+P 面板 | Esc 返回",
		IsQuit:  false,
	}
	m.page = PageDialog
	return m, m.listenEvents()
}

func (m *Model) navigateHistory(direction int) (tea.Model, tea.Cmd) {
	if len(m.history) == 0 {
		return m, m.listenEvents()
	}

	// 首次进入历史时保存当前输入
	if m.historyIdx == len(m.history) {
		m.tempInput = m.input
	}

	m.historyIdx += direction
	if m.historyIdx < 0 {
		m.historyIdx = 0
	}
	if m.historyIdx >= len(m.history) {
		// 回到最底部，恢复当前临时输入
		m.historyIdx = len(m.history)
		m.input = m.tempInput
		m.cursorPos = len(m.input)
		return m, m.listenEvents()
	}

	m.input = m.history[m.historyIdx]
	m.cursorPos = len(m.input)
	return m, m.listenEvents()
}

func (m *Model) Error(format string, args ...any) {
	m.messages = append(m.messages, ChatMessage{
		Role:    "error",
		Content: fmt.Sprintf(format, args...),
		IsError: true,
	})
	m.running = false
	m.streaming = false
}

func (m *Model) Info(format string, args ...any) {
	m.messages = append(m.messages, ChatMessage{
		Role:    "system",
		Content: fmt.Sprintf(format, args...),
	})
}

// ============================================================================
// ChatModel — 聊天子页面
// ============================================================================

type ChatModel struct {
	width  int
	height int
}

func NewChatModel() ChatModel {
	return ChatModel{}
}

func (c *ChatModel) SetSize(w, h int) {
	c.width = w
	c.height = h
}

// ============================================================================
// DialogModel — 对话框
// ============================================================================

type DialogModel struct {
	Title        string
	Message      string
	IsQuit       bool
	IsPermission bool
	ToolName     string
}

func NewDialogModel() DialogModel {
	return DialogModel{}
}

func NewConfirmDialog(title, message string) DialogModel {
	d := NewDialogModel()
	d.Title = title
	d.Message = message
	d.IsQuit = true
	return d
}

func NewPermissionDialog(toolName, input string) DialogModel {
	d := NewDialogModel()
	d.Title = "权限确认"
	d.Message = fmt.Sprintf("允许执行工具 '%s'？\n输入: %s\n\n[y] 允许  [n] 拒绝", toolName, input)
	d.IsPermission = true
	d.ToolName = toolName
	return d
}

func (d DialogModel) View(width, height int) string {
	boxStyle := lipgloss.NewStyle().
		Width(width-10).
		Padding(2, 3).
		Border(lipgloss.RoundedBorder()).
		BorderForeground(PrimaryColor)

	title := TitleStyle.Render(d.Title)
	content := d.Message + "\n\n[y] 确认  [n] 取消"

	return lipgloss.Place(
		width, height,
		lipgloss.Center, lipgloss.Center,
		boxStyle.Render(lipgloss.JoinVertical(lipgloss.Left, title, content)),
	)
}

// ============================================================================
// HelpModel — 帮助页面
// ============================================================================

type HelpModel struct{}

func NewHelpModel() HelpModel {
	return HelpModel{}
}

func (h HelpModel) View(width, height int) string {
	boxStyle := lipgloss.NewStyle().
		Width(width-10).
		Padding(2, 3).
		Border(lipgloss.RoundedBorder()).
		BorderForeground(PrimaryColor)

	var sb strings.Builder
	sb.WriteString(HeaderStyle.Render("Alaric"))
	sb.WriteString("\n\n")

	items := [][2]string{
		{KeyStyle.Render("Ctrl+C"), "退出程序（运行中则中断当前操作）"},
		{KeyStyle.Render("Ctrl+H / ?"), "显示此帮助"},
		{KeyStyle.Render("Enter"), "发送消息"},
		{KeyStyle.Render("Ctrl+A"), "光标移动到行首"},
		{KeyStyle.Render("Ctrl+E"), "光标移动到行尾"},
		{KeyStyle.Render("Ctrl+K"), "删除光标后的内容"},
		{KeyStyle.Render("← →"), "移动光标"},
		{KeyStyle.Render("Backspace"), "删除光标前的字符"},
	}

	sb.WriteString(TitleStyle.Render("快捷键") + "\n\n")
	for _, item := range items {
		sb.WriteString(fmt.Sprintf("  %-20s %s\n", item[0], item[1]))
	}

	sb.WriteString("\n")
	sb.WriteString(TitleStyle.Render("斜杠命令") + "\n\n")
	cmds := [][2]string{
		{"/help", "显示帮助信息"},
		{"/exit / /quit", "退出程序"},
		{"/clear", "清空对话"},
	}
	for _, cmd := range cmds {
		sb.WriteString(fmt.Sprintf("  %-20s %s\n", KeyStyle.Render(cmd[0]), cmd[1]))
	}

	sb.WriteString("\n按任意键返回")

	return lipgloss.Place(
		width, height,
		lipgloss.Center, lipgloss.Center,
		boxStyle.Render(sb.String()),
	)
}

// ============================================================================
// 演示响应生成
// ============================================================================

func generateDemoResponse(input string) string {
	lower := strings.ToLower(input)
	switch {
	case strings.Contains(lower, "hello") || strings.Contains(lower, "你好"):
		return "你好！我是 Alaric。\n\n我可以帮你：\n- 编写和修改代码\n- 搜索和浏览代码库\n- 执行 shell 命令\n- 进行代码审查\n\n当前项目集成了三个顶级 AI 编程工具的精华：\n- Claude Code 的框架层（工具调用+编排+权限）\n- Codex CLI 的引擎层（精确编辑+安全+Goal 驱动）\n- OpenCode 的适配层（多模型+LSP+持久化）\n\n有什么可以帮你的？"

	case strings.Contains(lower, "help") || strings.Contains(lower, "帮助"):
		return "可用命令：\n\n`/help` — 显示帮助信息\n`/exit` — 退出程序\n`/clear` — 清空对话历史\n\n可用工具：\n- `read` — 读取文件\n- `write` — 写入文件\n- `edit` — 精确编辑（Git风格）\n- `patch` — 精确编辑（Codex风格，内容锚定）\n- `bash` — 执行 shell 命令\n- `grep` — 正则搜索\n- `glob` — 文件匹配\n- `ls` — 列出目录"

	case strings.Contains(lower, "代码") || strings.Contains(lower, "code"):
		return "我可以帮你处理代码相关任务。\n\n请告诉我你需要什么：\n1. 读取某个文件\n2. 搜索特定代码模式\n3. 执行代码重构\n4. 进行代码审查\n5. 编写新功能\n\n直接描述你的需求即可。"

	default:
		return fmt.Sprintf("收到你的消息：「%s」\n\n我是 Alaric。当前处于 Demo 模式，消息由本地模板生成。\n\n配置 API Key 后即可连接真实的 LLM：\n  export OPENAI_API_KEY=sk-...\n  export ANTHROPIC_API_KEY=sk-ant-...\n\n然后重新启动即可使用真实的 AI 能力。", input)
	}
}

func splitIntoChunks(s string, n int) []string {
	if n <= 1 {
		return []string{s}
	}
	chunkSize := len(s) / n
	if chunkSize == 0 {
		return []string{s}
	}
	var chunks []string
	pos := 0
	for i := 0; i < n-1 && pos < len(s); i++ {
		end := pos + chunkSize
		if end > len(s) {
			end = len(s)
		}
		chunks = append(chunks, s[pos:end])
		pos = end
	}
	if pos < len(s) {
		chunks = append(chunks, s[pos:])
	}
	return chunks
}

// ============================================================================
// 工具调用渲染（参考 opencode message.go renderToolMessage/renderToolResponse）
// ============================================================================

var toolActions = map[string]string{
	"read":  "读取文件",
	"write": "写入文件",
	"edit":  "准备编辑",
	"patch": "准备补丁",
	"bash":  "执行命令",
	"grep":  "搜索内容",
	"glob":  "查找文件",
	"ls":    "列出目录",
}

func formatToolCall(td harness.ToolCallData) string {
	action := toolActions[td.Name]
	if action == "" {
		action = "运行工具"
	}

	detail := ""
	switch td.Name {
	case "read", "view":
		if v, ok := td.Input["file_path"]; ok {
			detail = fmt.Sprintf(": %v", v)
		}
	case "write":
		if v, ok := td.Input["file_path"]; ok {
			detail = fmt.Sprintf(": %v", v)
		}
	case "edit", "patch":
		if v, ok := td.Input["file_path"]; ok {
			detail = fmt.Sprintf(": %v", v)
		}
	case "bash":
		if v, ok := td.Input["command"]; ok {
			s := fmt.Sprintf("%v", v)
			if len(s) > 60 {
				s = s[:57] + "..."
			}
			detail = fmt.Sprintf(": %s", s)
		}
	case "grep":
		if v, ok := td.Input["pattern"]; ok {
			detail = fmt.Sprintf(": %v", v)
		}
	case "glob":
		if v, ok := td.Input["pattern"]; ok {
			detail = fmt.Sprintf(": %v", v)
		}
	case "ls":
		if v, ok := td.Input["path"]; ok {
			detail = fmt.Sprintf(": %v", v)
		}
	}

	return fmt.Sprintf("🔧 %s%s...", action, detail)
}

func formatToolResult(tr harness.ToolResultData) string {
	if tr.IsError {
		return fmt.Sprintf("❌ 错误: %s", TruncateWithEllipsis(tr.Content, 120))
	}

	switch tr.Name {
	case "bash":
		content := TruncateWithEllipsis(tr.Content, 300)
		return fmt.Sprintf("✅ 命令输出:\n%s", content)

	case "read", "view":
		ext := "text"
		if tr.File != "" && strings.Contains(tr.File, ".") {
			ext = tr.File[strings.LastIndex(tr.File, ".")+1:]
		}
		content := TruncateWithEllipsis(tr.Content, 500)
		return fmt.Sprintf("✅ 文件内容:\n```%s\n%s\n```", ext, content)

	case "write":
		preview := TruncateWithEllipsis(tr.Content, 200)
		return fmt.Sprintf("✅ 已写入: %s\n%s", tr.File, preview)

	case "edit", "patch":
		preview := TruncateWithEllipsis(tr.Content, 300)
		return fmt.Sprintf("✅ 编辑完成: %s\n%s", tr.File, preview)

	case "grep":
		content := TruncateWithEllipsis(tr.Content, 400)
		return fmt.Sprintf("✅ 搜索结果:\n%s", content)

	case "glob":
		content := TruncateWithEllipsis(tr.Content, 200)
		return fmt.Sprintf("✅ 找到文件:\n%s", content)

	case "ls":
		content := TruncateWithEllipsis(tr.Content, 200)
		return fmt.Sprintf("✅ 目录列表:\n%s", content)

	default:
		content := TruncateWithEllipsis(tr.Content, 300)
		return fmt.Sprintf("✅ 完成\n%s", content)
	}
}
