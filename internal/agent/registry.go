package agent

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"github.com/google/uuid"
)

// ============================================================================
// Multi-Agent Registry — CAS 原子计数 + RAII
// 参考: Codex agent/registry.rs AgentRegistry
// ============================================================================

const MaxAgents = 128

// State Agent 状态
type State struct {
	ID        string       `json:"id"`
	Name      string       `json:"name"`
	Role      string       `json:"role"`
	statusVal atomic.Value // Status (concurrent-safe)
	ThreadID  string       `json:"thread_id"`
	ParentID  string       `json:"parent_id,omitempty"`
	CreatedAt time.Time    `json:"created_at"`
}

// Status returns the current agent status (concurrent-safe).
func (s *State) Status() Status {
	v := s.statusVal.Load()
	if v == nil {
		return ""
	}
	status, ok := v.(Status)
	if !ok {
		return ""
	}
	return status
}

// SetStatus updates the agent status (concurrent-safe).
func (s *State) SetStatus(st Status) {
	s.statusVal.Store(st)
}

// Status Agent 状态
type Status string

const (
	StatusStarting  Status = "starting"
	StatusRunning   Status = "running"
	StatusIdle      Status = "idle"
	StatusPaused    Status = "paused"
	StatusStopping  Status = "stopping"
	StatusStopped   Status = "stopped"
	StatusCompleted Status = "completed"
	StatusFailed    Status = "failed"
)

// Registry Agent 注册表
type Registry struct {
	agents     map[string]*State
	children   map[string][]string // parentID → childIDs
	mu         sync.Mutex
	entryCount atomic.Int32 // CAS 原子计数，上限 MaxAgents(128)
	stopCh     chan struct{}
	closed     atomic.Bool
}

// NewRegistry 创建注册表
func NewRegistry() *Registry {
	return &Registry{
		agents:   make(map[string]*State),
		children: make(map[string][]string),
		stopCh:   make(chan struct{}),
	}
}

// ============================================================================
// AttemptEntry — CAS 入口控制
// ============================================================================

// ErrRegistryFull 注册表已满
var ErrRegistryFull = fmt.Errorf("agent registry is full (max %d agents)", MaxAgents)

// AttemptEntry 尝试注册新 Agent（CAS 原子操作）
// 返回 entry guard，drop（defer）时自动清理
func (r *Registry) AttemptEntry() (*EntryGuard, error) {
	for {
		current := r.entryCount.Load()
		if current >= MaxAgents {
			return nil, ErrRegistryFull
		}
		if r.entryCount.CompareAndSwap(current, current+1) {
			return &EntryGuard{registry: r, committed: false}, nil
		}
	}
}

// ============================================================================
// Register / Unregister
// ============================================================================

// Register 注册 Agent
func (r *Registry) Register(state *State, parentID string) error {
	guard, err := r.AttemptEntry()
	if err != nil {
		return err
	}
	if err := r.registerReserved(state, parentID); err != nil {
		guard.Release()
		return err
	}
	guard.Commit()
	return nil
}

func (r *Registry) registerReserved(state *State, parentID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.closed.Load() {
		return fmt.Errorf("registry is closed")
	}

	r.agents[state.ID] = state
	if parentID != "" {
		r.children[parentID] = append(r.children[parentID], state.ID)
		state.ParentID = parentID
	}

	return nil
}

// Unregister 注销 Agent
func (r *Registry) Unregister(id string) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.agents[id]; !ok {
		return
	}
	delete(r.agents, id)
	r.entryCount.Add(-1)

	// 从父节点的子列表中移除
	for parentID, children := range r.children {
		filtered := make([]string, 0)
		for _, c := range children {
			if c != id {
				filtered = append(filtered, c)
			}
		}
		if len(filtered) < len(children) {
			r.children[parentID] = filtered
			break
		}
	}
	// 移除该节点的子列表
	delete(r.children, id)
}

// ============================================================================
// Get / List
// ============================================================================

// Get 获取 Agent
func (r *Registry) Get(id string) (*State, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	state, ok := r.agents[id]
	return state, ok
}

// GetChildren 获取子 Agent 列表
func (r *Registry) GetChildren(parentID string) []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.children[parentID]
}

// List 列出所有 Agent
func (r *Registry) List() []*State {
	r.mu.Lock()
	defer r.mu.Unlock()
	states := make([]*State, 0, len(r.agents))
	for _, s := range r.agents {
		states = append(states, s)
	}
	return states
}

// Count 活跃 Agent 数
func (r *Registry) Count() int {
	return int(r.entryCount.Load())
}

// ============================================================================
// ShutdownAgentTree — DFS 后序树关闭
// 参考: Codex agent/control.rs shutdown_agent_tree()
// ============================================================================

// ShutdownAgentTree 关闭 Agent 树（DFS 后序遍历：子节点先关闭）
func (r *Registry) ShutdownAgentTree(rootID string, timeout time.Duration) error {
	r.closed.Store(true)

	// Phase 1: BFS 收集所有子孙 Agent
	allIDs := r.collectSubtree(rootID)

	// Phase 2: 反转 → DFS 后序遍历（子节点先处理）
	reversed := make([]string, len(allIDs))
	for i, id := range allIDs {
		reversed[len(allIDs)-1-i] = id
	}

	// Phase 3: 依次关闭
	for _, id := range reversed {
		if agent, ok := r.Get(id); ok {
			agent.SetStatus(StatusStopping)
		}
		r.Unregister(id)
	}

	return nil
}

// collectSubtree BFS 收集子树
func (r *Registry) collectSubtree(rootID string) []string {
	r.mu.Lock()
	defer r.mu.Unlock()

	visited := make(map[string]bool)
	var result []string
	queue := []string{rootID}

	for len(queue) > 0 {
		id := queue[0]
		queue = queue[1:]

		if visited[id] {
			continue
		}
		visited[id] = true
		result = append(result, id)

		// 加入子节点
		for _, childID := range r.children[id] {
			if !visited[childID] {
				queue = append(queue, childID)
			}
		}
	}

	return result
}

// ============================================================================
// EntryGuard — RAII 风格的自动清理
// 参考: Codex AgentDropGuard
// ============================================================================

// EntryGuard 入口守卫（RAII 模式）
type EntryGuard struct {
	registry  *Registry
	committed bool
	released  bool
}

// Commit 确认注册成功
func (g *EntryGuard) Commit() {
	g.committed = true
}

// Release 释放入口（不注册，回退计数）
func (g *EntryGuard) Release() {
	if g.released {
		return
	}
	g.released = true
	if !g.committed {
		g.registry.entryCount.Add(-1)
	}
}

// ============================================================================
// Mailbox — Agent 间异步消息传递
// 参考: Codex agent/mailbox.rs
// ============================================================================

// MessageKind 消息类型
type MessageKind string

const (
	KindToolRequest  MessageKind = "tool_request"
	KindResponse     MessageKind = "response"
	KindNotification MessageKind = "notification"
)

// MailboxMessage Agent 间消息
type MailboxMessage struct {
	ID        string      `json:"id"`
	FromAgent string      `json:"from_agent"`
	ToAgent   string      `json:"to_agent"`
	Kind      MessageKind `json:"kind"`
	Content   string      `json:"content"`
	SentAt    time.Time   `json:"sent_at"`
}

// Mailbox Agent 邮箱
type Mailbox struct {
	messages  map[string][]MailboxMessage // agentID → messages
	mu        sync.RWMutex
	cooldowns map[string]time.Time // agentID → last send time
}

// NewMailbox 创建邮箱
func NewMailbox() *Mailbox {
	return &Mailbox{
		messages:  make(map[string][]MailboxMessage),
		cooldowns: make(map[string]time.Time),
	}
}

// Send 发送消息（带 1 秒冷却）
// 参考: Codex CooldownTimer
func (m *Mailbox) Send(msg MailboxMessage) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	// 冷却检查：距上次发送不足 1 秒则丢弃
	lastSend := m.cooldowns[msg.FromAgent]
	if time.Since(lastSend) < time.Second {
		return fmt.Errorf("message rate limit: cooldown active for agent %s", msg.FromAgent)
	}

	msg.ID = uuid.New().String()
	msg.SentAt = time.Now()
	m.messages[msg.ToAgent] = append(m.messages[msg.ToAgent], msg)
	m.cooldowns[msg.FromAgent] = time.Now()
	return nil
}

// Receive 收取消息
func (m *Mailbox) Receive(agentID string) []MailboxMessage {
	m.mu.Lock()
	defer m.mu.Unlock()

	msgs := m.messages[agentID]
	delete(m.messages, agentID)
	return msgs
}

// SendToolRequest 发送工具调用请求
func (m *Mailbox) SendToolRequest(fromAgent, toAgent, content string) error {
	return m.Send(MailboxMessage{
		FromAgent: fromAgent,
		ToAgent:   toAgent,
		Kind:      KindToolRequest,
		Content:   content,
	})
}

// SendNotification 发送通知
func (m *Mailbox) SendNotification(fromAgent, toAgent, content string) error {
	return m.Send(MailboxMessage{
		FromAgent: fromAgent,
		ToAgent:   toAgent,
		Kind:      KindNotification,
		Content:   content,
	})
}
