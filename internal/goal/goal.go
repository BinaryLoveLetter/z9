package goal

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/alaric-ai/alaric/internal/safego"
	"github.com/google/uuid"
)

// GoalStepStatus describes the lifecycle state of one explicit plan step.
type GoalStepStatus string

const (
	GoalStepPending  GoalStepStatus = "pending"
	GoalStepRunning  GoalStepStatus = "running"
	GoalStepComplete GoalStepStatus = "complete"
	GoalStepFailed   GoalStepStatus = "failed"
	GoalStepSkipped  GoalStepStatus = "skipped"
	GoalStepRetrying GoalStepStatus = "retrying"
)

// GoalStep is a persisted checklist item inside a Goal.
type GoalStep struct {
	ID          string         `json:"id"`
	Title       string         `json:"title"`
	Status      GoalStepStatus `json:"status"`
	Detail      string         `json:"detail,omitempty"`
	Attempt     uint32         `json:"attempt,omitempty"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	CompletedAt *time.Time     `json:"completed_at,omitempty"`
	LastError   string         `json:"last_error,omitempty"`
}

// ============================================================================
// Goal System — 目标驱动的自主编程循环
// 参考: Codex goals.rs ThreadGoalStatus 四级状态机
// ============================================================================

// Status 目标状态（四级状态机）
type Status string

const (
	StatusActive        Status = "active"         // 活跃：Agent 正在执行
	StatusPaused        Status = "paused"         // 暂停：被中断或手动暂停
	StatusBudgetLimited Status = "budget_limited" // 预算受限：Token/时间预算耗尽
	StatusComplete      Status = "complete"       // 完成：目标已达成
	StatusFailed        Status = "failed"         // 失败
)

// IsTerminal 判断是否是终态
func (s Status) IsTerminal() bool {
	return s == StatusComplete || s == StatusFailed
}

// CanResume 判断是否可以恢复
func (s Status) CanResume() bool {
	return s == StatusPaused || s == StatusBudgetLimited
}

// ============================================================================
// Accounting — 双重计费系统
// 参考: Codex goals.rs GoalAccountingSnapshot
// ============================================================================

// Accounting 计费快照
type Accounting struct {
	TurnCount    uint32        `json:"turn_count"`
	TokenCount   uint32        `json:"token_count"`
	TokenBudget  uint32        `json:"token_budget"`
	WallClock    time.Duration `json:"wall_clock"`
	TimeBudget   time.Duration `json:"time_budget"`
	StartedAt    time.Time     `json:"started_at"`
	LastActiveAt time.Time     `json:"last_active_at"`
}

// IsTokenExhausted Token 预算是否耗尽
func (a *Accounting) IsTokenExhausted() bool {
	if a.TokenBudget == 0 {
		return false
	}
	return a.TokenCount >= a.TokenBudget
}

// IsTimeExhausted 时间预算是否耗尽
func (a *Accounting) IsTimeExhausted() bool {
	if a.TimeBudget == 0 {
		return false
	}
	return a.WallClock >= a.TimeBudget
}

// IsBudgetExhausted 任一预算耗尽
func (a *Accounting) IsBudgetExhausted() bool {
	return a.IsTokenExhausted() || a.IsTimeExhausted()
}

// ProgressPercent Token 预算进度百分比
func (a *Accounting) ProgressPercent() float64 {
	if a.TokenBudget == 0 {
		return 0
	}
	return float64(a.TokenCount) / float64(a.TokenBudget) * 100
}

// Account 记录一次工具调用的消耗
func (a *Accounting) Account(tokens uint32, elapsed time.Duration) {
	a.TokenCount += tokens
	a.WallClock += elapsed
	a.LastActiveAt = time.Now()
}

// ============================================================================
// Goal 目标定义
// ============================================================================

// Goal 目标
type Goal struct {
	ID          string     `json:"id"`
	Description string     `json:"description"`
	Status      Status     `json:"status"`
	Accounting  Accounting `json:"accounting"`
	ParentID    string     `json:"parent_id,omitempty"`

	CheckpointData  string `json:"checkpoint_data,omitempty"`
	CheckpointToken uint32 `json:"checkpoint_token,omitempty"`

	OutcomeDescription string            `json:"outcome_description,omitempty"`
	Rubric             []RubricItem      `json:"rubric,omitempty"`
	MaxIterations      int               `json:"max_iterations,omitempty"`
	IterationCount     int               `json:"iteration_count,omitempty"`
	EvaluationResult   *EvaluationResult `json:"evaluation_result,omitempty"`

	steps []GoalStep

	mu sync.Mutex
}

// RubricItem 评分规则条目
type RubricItem struct {
	Criterion     string  `json:"criterion"`
	Weight        float64 `json:"weight"`
	PassThreshold float64 `json:"pass_threshold"`
}

// Gap 评估缺口
type Gap struct {
	Criterion string  `json:"criterion"`
	Score     float64 `json:"score"`
	Required  float64 `json:"required"`
	Message   string  `json:"message"`
}

// EvaluationResult 评估结果
type EvaluationResult struct {
	Score            float64   `json:"score"`
	Passed           bool      `json:"passed"`
	Gaps             []Gap     `json:"gaps,omitempty"`
	SuggestedActions []string  `json:"suggested_actions,omitempty"`
	EvaluatedAt      time.Time `json:"evaluated_at"`
}

// Snapshot is a copy of a Goal's persisted fields.
type Snapshot struct {
	ID                 string
	Description        string
	Status             Status
	Accounting         Accounting
	ParentID           string
	CheckpointData     string
	CheckpointToken    uint32
	OutcomeDescription string
	Rubric             []RubricItem
	MaxIterations      int
	IterationCount     int
	EvaluationResult   *EvaluationResult
	Steps              []GoalStep
}

// NewGoal 创建新目标
func NewGoal(description string, tokenBudget uint32, timeBudget time.Duration) *Goal {
	now := time.Now()
	return &Goal{
		ID:          uuid.New().String(),
		Description: description,
		Status:      StatusActive,
		Accounting: Accounting{
			TokenBudget:  tokenBudget,
			TimeBudget:   timeBudget,
			StartedAt:    now,
			LastActiveAt: now,
		},
	}
}

// FromSnapshot restores a Goal from persisted fields.
func FromSnapshot(s Snapshot) *Goal {
	return &Goal{
		ID:                 s.ID,
		Description:        s.Description,
		Status:             s.Status,
		Accounting:         s.Accounting,
		ParentID:           s.ParentID,
		CheckpointData:     s.CheckpointData,
		CheckpointToken:    s.CheckpointToken,
		OutcomeDescription: s.OutcomeDescription,
		Rubric:             s.Rubric,
		MaxIterations:      s.MaxIterations,
		IterationCount:     s.IterationCount,
		EvaluationResult:   s.EvaluationResult,
		steps:              cloneGoalSteps(s.Steps),
	}
}

// Snapshot returns a stable copy of the goal for persistence or display.
func (g *Goal) Snapshot() Snapshot {
	if g == nil {
		return Snapshot{}
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	return Snapshot{
		ID:                 g.ID,
		Description:        g.Description,
		Status:             g.Status,
		Accounting:         g.Accounting,
		ParentID:           g.ParentID,
		CheckpointData:     g.CheckpointData,
		CheckpointToken:    g.CheckpointToken,
		OutcomeDescription: g.OutcomeDescription,
		Rubric:             g.Rubric,
		MaxIterations:      g.MaxIterations,
		IterationCount:     g.IterationCount,
		EvaluationResult:   g.EvaluationResult,
		Steps:              cloneGoalSteps(g.steps),
	}
}

// SetSteps replaces the goal checklist with pending steps built from titles.
func (g *Goal) SetSteps(titles []string) []GoalStep {
	if g == nil {
		return nil
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	now := time.Now()
	g.steps = g.steps[:0]
	g.Accounting.LastActiveAt = now
	for _, title := range titles {
		title = strings.TrimSpace(title)
		if title == "" {
			continue
		}
		g.steps = append(g.steps, GoalStep{
			ID:        uuid.New().String(),
			Title:     title,
			Status:    GoalStepPending,
			CreatedAt: now,
			UpdatedAt: now,
		})
	}
	return cloneGoalSteps(g.steps)
}

// AddStep appends one pending checklist step.
func (g *Goal) AddStep(title string) (GoalStep, error) {
	if g == nil {
		return GoalStep{}, fmt.Errorf("goal is nil")
	}
	title = strings.TrimSpace(title)
	if title == "" {
		return GoalStep{}, fmt.Errorf("step title is required")
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	now := time.Now()
	step := GoalStep{
		ID:        uuid.New().String(),
		Title:     title,
		Status:    GoalStepPending,
		CreatedAt: now,
		UpdatedAt: now,
	}
	g.steps = append(g.steps, step)
	g.Accounting.LastActiveAt = now
	return cloneGoalStep(step), nil
}

// Steps returns a stable copy of the goal checklist.
func (g *Goal) Steps() []GoalStep {
	if g == nil {
		return nil
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	return cloneGoalSteps(g.steps)
}

// StartStep marks a step as running.
func (g *Goal) StartStep(id string) error {
	return g.updateStep(id, func(step *GoalStep, now time.Time) {
		step.Status = GoalStepRunning
		if step.Attempt == 0 {
			step.Attempt = 1
		}
		step.CompletedAt = nil
		step.UpdatedAt = now
	})
}

// CompleteStep marks a step as complete.
func (g *Goal) CompleteStep(id string) error {
	return g.updateStep(id, func(step *GoalStep, now time.Time) {
		step.Status = GoalStepComplete
		step.LastError = ""
		step.CompletedAt = &now
		step.UpdatedAt = now
	})
}

// FailStep marks a step as failed and records a safe error summary.
func (g *Goal) FailStep(id, reason string) error {
	reason = strings.TrimSpace(reason)
	return g.updateStep(id, func(step *GoalStep, now time.Time) {
		step.Status = GoalStepFailed
		step.LastError = reason
		if step.Detail == "" {
			step.Detail = reason
		}
		step.CompletedAt = &now
		step.UpdatedAt = now
	})
}

// SkipStep marks a step as skipped.
func (g *Goal) SkipStep(id, reason string) error {
	reason = strings.TrimSpace(reason)
	return g.updateStep(id, func(step *GoalStep, now time.Time) {
		step.Status = GoalStepSkipped
		step.Detail = reason
		step.CompletedAt = &now
		step.UpdatedAt = now
	})
}

// RetryStep records another attempt and leaves the step ready to run again.
func (g *Goal) RetryStep(id string) error {
	return g.updateStep(id, func(step *GoalStep, now time.Time) {
		step.Status = GoalStepRetrying
		step.Attempt++
		step.CompletedAt = nil
		step.LastError = ""
		step.UpdatedAt = now
	})
}

// Pause 暂停目标
func (g *Goal) Pause() {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.Status == StatusActive {
		g.Status = StatusPaused
	}
}

// Resume 恢复目标
func (g *Goal) Resume() error {
	g.mu.Lock()
	defer g.mu.Unlock()
	if !g.Status.CanResume() {
		return fmt.Errorf("目标状态为 %s，无法恢复", g.Status)
	}
	g.Status = StatusActive
	g.Accounting.LastActiveAt = time.Now()
	return nil
}

// Complete 完成目标
func (g *Goal) Complete() {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.Status = StatusComplete
}

// Fail 标记失败
func (g *Goal) Fail(reason string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.Status = StatusFailed
	g.CheckpointData = reason
}

// Account 记录消耗
func (g *Goal) Account(tokens uint32, elapsed time.Duration) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.Accounting.Account(tokens, elapsed)

	// 自动检测预算耗尽
	if g.Accounting.IsBudgetExhausted() {
		g.Status = StatusBudgetLimited
	}
}

// AddTokenBudget 追加 Token 预算
func (g *Goal) AddTokenBudget(amount uint32) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.Accounting.TokenBudget += amount
	if g.Status == StatusBudgetLimited {
		g.Status = StatusActive
	}
}

// AddTimeBudget 追加时间预算
func (g *Goal) AddTimeBudget(d time.Duration) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.Accounting.TimeBudget += d
	if g.Status == StatusBudgetLimited {
		g.Status = StatusActive
	}
}

// SaveCheckpoint 保存检查点
func (g *Goal) SaveCheckpoint(data string, tokens uint32) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.CheckpointData = data
	g.CheckpointToken = tokens
}

// SetOutcome 设置验收标准和评分规则
func (g *Goal) SetOutcome(outcomeDescription string, rubric []RubricItem, maxIterations int) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.OutcomeDescription = outcomeDescription
	g.Rubric = rubric
	if maxIterations > 0 {
		g.MaxIterations = maxIterations
	}
}

// SetEvaluation 设置评估结果
func (g *Goal) SetEvaluation(result *EvaluationResult) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.EvaluationResult = result
	if result != nil {
		g.IterationCount++
	}
}

// ShouldIterate 判断是否需要下一轮迭代
func (g *Goal) ShouldIterate() bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.EvaluationResult == nil {
		return true
	}
	if g.EvaluationResult.Passed {
		return false
	}
	if g.MaxIterations <= 0 {
		return true
	}
	return g.IterationCount < g.MaxIterations
}

func (g *Goal) updateStep(id string, update func(step *GoalStep, now time.Time)) error {
	if g == nil {
		return fmt.Errorf("goal is nil")
	}
	id = strings.TrimSpace(id)
	if id == "" {
		return fmt.Errorf("step id is required")
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	for i := range g.steps {
		if g.steps[i].ID == id {
			now := time.Now()
			update(&g.steps[i], now)
			g.Accounting.LastActiveAt = now
			return nil
		}
	}
	return fmt.Errorf("step not found: %s", id)
}

func cloneGoalSteps(steps []GoalStep) []GoalStep {
	if len(steps) == 0 {
		return nil
	}
	out := make([]GoalStep, len(steps))
	for i, step := range steps {
		out[i] = cloneGoalStep(step)
	}
	return out
}

func cloneGoalStep(step GoalStep) GoalStep {
	if step.CompletedAt != nil {
		completedAt := *step.CompletedAt
		step.CompletedAt = &completedAt
	}
	return step
}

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

// ============================================================================
// Task — 目标内的子任务
// ============================================================================

// Task 子任务
type Task struct {
	ID          string     `json:"id"`
	GoalID      string     `json:"goal_id"`
	Description string     `json:"description"`
	Status      Status     `json:"status"`
	AssignedTo  string     `json:"assigned_to,omitempty"` // Agent ID
	CreatedAt   time.Time  `json:"created_at"`
	CompletedAt *time.Time `json:"completed_at,omitempty"`
}

// NewTask 创建子任务
func NewTask(goalID, description string) *Task {
	return &Task{
		ID:          uuid.New().String(),
		GoalID:      goalID,
		Description: description,
		Status:      StatusActive,
		CreatedAt:   time.Now(),
	}
}

// Complete 完成子任务
func (t *Task) Complete() {
	t.Status = StatusComplete
	now := time.Now()
	t.CompletedAt = &now
}

// Fail 子任务失败
func (t *Task) Fail() {
	t.Status = StatusFailed
	now := time.Now()
	t.CompletedAt = &now
}

// ============================================================================
// Orchestrator — Goal 编排器
// ============================================================================

// Event Goal 事件
type Event struct {
	Type   EventType `json:"type"`
	GoalID string    `json:"goal_id"`
	TaskID string    `json:"task_id,omitempty"`
	Data   any       `json:"data,omitempty"`
}

// EventType 事件类型
type EventType string

const (
	EventGoalCreated    EventType = "goal_created"
	EventGoalPaused     EventType = "goal_paused"
	EventGoalResumed    EventType = "goal_resumed"
	EventGoalCompleted  EventType = "goal_completed"
	EventGoalFailed     EventType = "goal_failed"
	EventBudgetWarning  EventType = "budget_warning"
	EventBudgetExceeded EventType = "budget_exceeded"
	EventGoalQueued     EventType = "goal_queued"
	EventGoalDequeued   EventType = "goal_dequeued"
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
	}
	o.mu.Lock()
	for _, ch := range o.subs {
		select {
		case ch <- event:
		default:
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
		item, ok := s.Dequeue()
		if !ok {
			return
		}
		s.startRun(item)
		err := runner(ctx, item)
		s.finishRun(item, err)
	}
}

func (s *Scheduler) startRun(item ScheduledGoal) {
	s.mu.Lock()
	copy := item
	s.running = &copy
	s.lastRunErr = ""
	s.mu.Unlock()
}

func (s *Scheduler) finishRun(item ScheduledGoal, err error) {
	s.mu.Lock()
	s.running = nil
	s.lastRunAt = time.Now()
	if err != nil {
		s.lastRunErr = err.Error()
	} else {
		s.lastRunErr = ""
	}
	s.mu.Unlock()
	if err != nil {
		s.emit(Event{Type: EventGoalFailed, GoalID: item.GoalID, Data: err.Error()})
		return
	}
	s.emit(Event{Type: EventGoalCompleted, GoalID: item.GoalID, Data: item})
}

// Snapshot 返回调度器当前状态。
func (s *Scheduler) Snapshot() SchedulerSnapshot {
	if s == nil {
		return SchedulerSnapshot{State: SchedulerStopped}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	out := SchedulerSnapshot{
		State:       s.state,
		Queued:      len(s.queued),
		LastTickAt:  s.lastTickAt,
		LastRunAt:   s.lastRunAt,
		LastRunErr:  s.lastRunErr,
		QueuedGoals: make([]ScheduledGoal, 0, len(s.queued)),
	}
	if s.running != nil {
		copy := *s.running
		out.RunningGoal = &copy
	}
	for _, item := range s.queued {
		out.QueuedGoals = append(out.QueuedGoals, item)
	}
	return out
}

func (s *Scheduler) emit(event Event) {
	select {
	case s.events <- event:
	default:
	}
}
