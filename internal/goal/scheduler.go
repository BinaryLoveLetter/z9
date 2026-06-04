package goal

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/alaric-ai/alaric/internal/safego"
	"github.com/alaric-ai/alaric/internal/vault"
)

// ============================================================================
// Scheduler — 后台 Goal 调度队列
// ============================================================================

// SchedulerState 调度器状态。
type SchedulerState string

const (
	SchedulerStopped SchedulerState = "stopped"
	SchedulerRunning SchedulerState = "running"
)

// ScheduledGoal 是后台调度器发现的待恢复 Goal 快照。
type ScheduledGoal struct {
	GoalID      string    `json:"goal_id"`
	Description string    `json:"description"`
	Status      Status    `json:"status"`
	QueuedAt    time.Time `json:"queued_at"`
}

// SchedulerSnapshot 是调度器可安全展示的状态快照。
type SchedulerSnapshot struct {
	State       SchedulerState  `json:"state"`
	Queued      int             `json:"queued"`
	LastTickAt  time.Time       `json:"last_tick_at,omitempty"`
	LastRunAt   time.Time       `json:"last_run_at,omitempty"`
	LastRunErr  string          `json:"last_run_error,omitempty"`
	RunningGoal *ScheduledGoal  `json:"running_goal,omitempty"`
	QueuedGoals []ScheduledGoal `json:"queued_goals"`
}

// GoalRunner consumes a scheduled goal. It should respect ctx cancellation.
type GoalRunner func(ctx context.Context, item ScheduledGoal) error

// Scheduler 负责在后台发现可恢复 Goal，并维护待执行队列。
type Scheduler struct {
	manager *GoalManager
	tick    time.Duration
	events  chan Event

	mu         sync.Mutex
	state      SchedulerState
	queued     map[string]ScheduledGoal
	runner     GoalRunner
	running    *ScheduledGoal
	lastTickAt time.Time
	lastRunAt  time.Time
	lastRunErr string
	stopCh     chan struct{}
	doneCh     chan struct{}
}

// NewScheduler 创建后台 Goal 调度器。
func NewScheduler(manager *GoalManager, tick time.Duration) *Scheduler {
	if tick <= 0 {
		tick = time.Second
	}
	return &Scheduler{
		manager: manager,
		tick:    tick,
		events:  make(chan Event, 100),
		state:   SchedulerStopped,
		queued:  make(map[string]ScheduledGoal),
	}
}

// Events 返回调度器事件流。
func (s *Scheduler) Events() <-chan Event {
	if s == nil {
		return nil
	}
	return s.events
}

// SetRunner installs the consumer used by the background loop after each tick.
func (s *Scheduler) SetRunner(runner GoalRunner) {
	if s == nil {
		return
	}
	s.mu.Lock()
	s.runner = runner
	s.mu.Unlock()
}

// Start 启动后台扫描循环。
func (s *Scheduler) Start() {
	if s == nil {
		return
	}
	s.mu.Lock()
	if s.state == SchedulerRunning {
		s.mu.Unlock()
		return
	}
	s.state = SchedulerRunning
	s.stopCh = make(chan struct{})
	s.doneCh = make(chan struct{})
	stopCh := s.stopCh
	doneCh := s.doneCh
	tick := s.tick
	s.mu.Unlock()

	safego.Go("goal.scheduler_loop", func() { s.loop(stopCh, doneCh, tick) })
}

func (s *Scheduler) loop(stopCh <-chan struct{}, doneCh chan<- struct{}, tick time.Duration) {
	defer close(doneCh)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	safego.Go("goal.scheduler_cancel", func() {
		select {
		case <-stopCh:
			cancel()
		case <-ctx.Done():
		}
	})
	ticker := time.NewTicker(tick)
	defer ticker.Stop()
	s.Tick()
	s.ConsumeAvailable(ctx)
	for {
		select {
		case <-ticker.C:
			s.Tick()
			s.ConsumeAvailable(ctx)
		case <-stopCh:
			return
		}
	}
}

// Stop 停止后台扫描循环。
func (s *Scheduler) Stop() {
	if s == nil {
		return
	}
	s.mu.Lock()
	if s.state == SchedulerStopped {
		s.mu.Unlock()
		return
	}
	stopCh := s.stopCh
	doneCh := s.doneCh
	s.state = SchedulerStopped
	s.stopCh = nil
	s.doneCh = nil
	s.mu.Unlock()

	if stopCh != nil {
		close(stopCh)
	}
	if doneCh != nil {
		<-doneCh
	}
}

// Tick 扫描可恢复 Goal 并入队。
func (s *Scheduler) Tick() []ScheduledGoal {
	if s == nil || s.manager == nil {
		return nil
	}
	now := time.Now()
	var added []ScheduledGoal
	for _, g := range s.manager.ListResumable() {
		snap := g.Snapshot()
		if snap.ID == "" {
			continue
		}
		s.mu.Lock()
		if _, ok := s.queued[snap.ID]; ok || (s.running != nil && s.running.GoalID == snap.ID) {
			s.lastTickAt = now
			s.mu.Unlock()
			continue
		}
		item := ScheduledGoal{
			GoalID:      snap.ID,
			Description: snap.Description,
			Status:      snap.Status,
			QueuedAt:    now,
		}
		s.queued[snap.ID] = item
		s.lastTickAt = now
		s.mu.Unlock()
		added = append(added, item)
		s.emit(Event{Type: EventGoalQueued, GoalID: snap.ID, Data: item})
	}
	s.mu.Lock()
	s.lastTickAt = now
	s.mu.Unlock()
	return added
}

// Enqueue 手动将一个 Goal 加入调度队列（如有 GoalID 对应的活跃 Goal 也一并入列）。
func (s *Scheduler) Enqueue(goalID string) {
	if s == nil || s.manager == nil || goalID == "" {
		return
	}
	g, ok := s.manager.Get(goalID)
	if !ok {
		return
	}
	snap := g.Snapshot()
	if snap.ID == "" {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.queued[snap.ID]; ok || (s.running != nil && s.running.GoalID == snap.ID) {
		return
	}
	now := time.Now()
	item := ScheduledGoal{
		GoalID:      snap.ID,
		Description: snap.Description,
		Status:      snap.Status,
		QueuedAt:    now,
	}
	s.queued[snap.ID] = item
	s.lastTickAt = now
	s.emit(Event{Type: EventGoalQueued, GoalID: snap.ID, Data: item})
}

// Dequeue 取出一个待恢复 Goal。
func (s *Scheduler) Dequeue() (ScheduledGoal, bool) {
	if s == nil {
		return ScheduledGoal{}, false
	}
	s.mu.Lock()
	var item ScheduledGoal
	for id, queued := range s.queued {
		item = queued
		delete(s.queued, id)
		break
	}
	s.mu.Unlock()
	if item.GoalID == "" {
		return ScheduledGoal{}, false
	}
	s.emit(Event{Type: EventGoalDequeued, GoalID: item.GoalID, Data: item})
	return item, true
}

func (s *Scheduler) dequeueForRun() (ScheduledGoal, bool) {
	if s == nil {
		return ScheduledGoal{}, false
	}
	s.mu.Lock()
	var item ScheduledGoal
	for id, queued := range s.queued {
		item = queued
		delete(s.queued, id)
		break
	}
	if item.GoalID != "" {
		copy := item
		s.running = &copy
		s.lastRunErr = ""
	}
	s.mu.Unlock()
	if item.GoalID == "" {
		return ScheduledGoal{}, false
	}
	s.emit(Event{Type: EventGoalDequeued, GoalID: item.GoalID, Data: item})
	return item, true
}

// ConsumeAvailable runs queued goals sequentially with the configured runner.
func (s *Scheduler) ConsumeAvailable(ctx context.Context) {
	if s == nil {
		return
	}
	s.mu.Lock()
	runner := s.runner
	s.mu.Unlock()
	if runner == nil {
		return
	}
	for {
		if ctx != nil && ctx.Err() != nil {
			return
		}
		item, ok := s.dequeueForRun()
		if !ok {
			return
		}
		err := runner(ctx, item)
		s.finishRun(item, err)
	}
}

func (s *Scheduler) finishRun(item ScheduledGoal, err error) {
	s.mu.Lock()
	s.running = nil
	s.lastRunAt = time.Now()
	if err != nil {
		s.lastRunErr = vault.ScrubSecrets(err.Error())
	} else {
		s.lastRunErr = ""
	}
	s.mu.Unlock()
	if err != nil {
		s.emit(Event{Type: EventGoalFailed, GoalID: item.GoalID, Data: vault.ScrubSecrets(err.Error())})
		return
	}
	s.emit(Event{Type: EventGoalCompleted, GoalID: item.GoalID, Data: item})
}

func (s *Scheduler) emit(event Event) {
	select {
	case s.events <- event:
	default:
		slog.Warn("goal.scheduler: event dropped, channel full", "event_type", event.Type)
	}
}
