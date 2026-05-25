package goal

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
