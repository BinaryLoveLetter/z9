package goal

import (
	"sync"
	"time"
)

// ============================================================================
// GoalManager — 目标管理器
// ============================================================================

// GoalManager 管理多个 Goals
type GoalManager struct {
	goals map[string]*Goal
	mu    sync.RWMutex
}

// NewManager 创建目标管理器
func NewManager() *GoalManager {
	return &GoalManager{
		goals: make(map[string]*Goal),
	}
}

// Create 创建新目标
func (m *GoalManager) Create(description string, tokenBudget uint32, timeBudget time.Duration) *Goal {
	g := NewGoal(description, tokenBudget, timeBudget)
	m.mu.Lock()
	m.goals[g.ID] = g
	m.mu.Unlock()
	return g
}

// Upsert stores an existing goal, typically one restored from persistence.
func (m *GoalManager) Upsert(g *Goal) {
	if m == nil || g == nil || g.ID == "" {
		return
	}
	m.mu.Lock()
	m.goals[g.ID] = g
	m.mu.Unlock()
}

// Get 获取目标
func (m *GoalManager) Get(id string) (*Goal, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	g, ok := m.goals[id]
	return g, ok
}

// List 列出所有目标
func (m *GoalManager) List() []*Goal {
	m.mu.RLock()
	defer m.mu.RUnlock()
	goals := make([]*Goal, 0, len(m.goals))
	for _, g := range m.goals {
		goals = append(goals, g)
	}
	return goals
}

// ListActive 列出活跃的目标
func (m *GoalManager) ListActive() []*Goal {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var active []*Goal
	for _, g := range m.goals {
		if g.Status == StatusActive {
			active = append(active, g)
		}
	}
	return active
}

// ListResumable 列出可恢复的目标
func (m *GoalManager) ListResumable() []*Goal {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var resumable []*Goal
	for _, g := range m.goals {
		if g.Status.CanResume() {
			resumable = append(resumable, g)
		}
	}
	return resumable
}

// Delete 删除目标
func (m *GoalManager) Delete(id string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.goals, id)
}

// CleanupCompleted 清理已完成/失败的目标
func (m *GoalManager) CleanupCompleted() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	count := 0
	for id, g := range m.goals {
		if g.Status.IsTerminal() {
			delete(m.goals, id)
			count++
		}
	}
	return count
}
