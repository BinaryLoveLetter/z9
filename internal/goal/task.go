package goal

import (
	"time"

	"github.com/google/uuid"
)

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
