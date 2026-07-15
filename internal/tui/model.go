package tui

import (
	"context"
	"fmt"
	"os"
	"strings"
	"sync"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/alaric-ai/alaric/internal/commands"
	"github.com/alaric-ai/alaric/internal/goal"
	"github.com/alaric-ai/alaric/internal/harness"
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

	harness            *harness.Harness
	session            *types.Session
	commands           *commands.Registry
	services           *commands.ServiceContext
	ctx                context.Context
	cancel             context.CancelFunc
	demoMode           bool
	restoreSession     func(sessionID string) (*harness.Harness, *types.Session, error)
	goalRunCoordinator GoalRunCoordinator
	activeGoalID       string
	activeGoalMetadata map[string]any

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

// GoalRunCoordinator keeps TUI lifecycle wiring thin while the app layer owns
// Goal accounting, completion decisions, leases, and scheduling.
type GoalRunCoordinator interface {
	BeginGoalRun(metadata map[string]any) error
	FinishGoalRun(metadata map[string]any, stats harness.RunStats, runErr error) (goal.RunResolution, error)
	EnqueueGoalRun(goalID string)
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
				return fmt.Errorf("harness 未初始化")
			}
			return m.harness.Compact(context.Background())
		}
	}
}

func (m *Model) SetGoalRunCoordinator(coordinator GoalRunCoordinator) {
	m.goalRunCoordinator = coordinator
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
