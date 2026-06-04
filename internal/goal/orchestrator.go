package goal

import (
	"fmt"
	"log/slog"
	"sync"
)

// Orchestrator Goal 编排器
type Orchestrator struct {
	manager *GoalManager
	events  chan Event
	subs    []chan Event
	mu      sync.Mutex
}

// NewOrchestrator 创建编排器
func NewOrchestrator() *Orchestrator {
	return &Orchestrator{
		manager: NewManager(),
		events:  make(chan Event, 100),
	}
}

// Manager 获取管理器
func (o *Orchestrator) Manager() *GoalManager {
	return o.manager
}

// Subscribe 订阅事件
func (o *Orchestrator) Subscribe() <-chan Event {
	ch := make(chan Event, 50)
	o.mu.Lock()
	o.subs = append(o.subs, ch)
	o.mu.Unlock()
	return ch
}

// emit 发送事件
func (o *Orchestrator) emit(event Event) {
	select {
	case o.events <- event:
	default:
		slog.Warn("goal.orchestrator: event dropped, channel full", "event_type", event.Type)
	}
	o.mu.Lock()
	for _, ch := range o.subs {
		select {
		case ch <- event:
		default:
			slog.Warn("goal.orchestrator: subscriber event dropped, channel full", "event_type", event.Type)
		}
	}
	o.mu.Unlock()
}

// MaybeContinue 检查是否有需要自动续接的 Goal
// 参考: Codex goals.rs maybe_continue_goal_if_idle_runtime()
func (o *Orchestrator) MaybeContinue() []*Goal {
	resumable := o.manager.ListResumable()
	for _, g := range resumable {
		if err := g.Resume(); err == nil {
			o.emit(Event{
				Type:   EventGoalResumed,
				GoalID: g.ID,
				Data:   fmt.Sprintf("自动续接: %s", g.Description),
			})
		}
	}
	return resumable
}

// CheckBudgets 检查所有活跃目标的预算
func (o *Orchestrator) CheckBudgets() {
	for _, g := range o.manager.ListActive() {
		if g.Accounting.ProgressPercent() >= 80 {
			o.emit(Event{
				Type:   EventBudgetWarning,
				GoalID: g.ID,
				Data:   fmt.Sprintf("Token 预算已使用 %.1f%%", g.Accounting.ProgressPercent()),
			})
		}
	}
}
