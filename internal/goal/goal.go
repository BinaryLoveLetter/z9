package goal

import (
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"
)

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
	LastRunID          string            `json:"last_run_id,omitempty"`

	steps []GoalStep

	mu sync.Mutex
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

// MarkIncomplete 标记目标已停止执行，但验收结果尚未达成。
func (g *Goal) MarkIncomplete(reason string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.Status = StatusIncomplete
	g.CheckpointData = reason
}

// SaveCheckpoint 保存检查点
func (g *Goal) SaveCheckpoint(data string, tokens uint32) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.CheckpointData = data
	g.CheckpointToken = tokens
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
