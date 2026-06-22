package harness

type Event struct {
	Type EventType
	Data any
}

// ToolCallData 工具调用事件数据
type ToolCallData struct {
	ID     string
	Name   string
	Input  map[string]any
	Status string // "running" | "done" | "error"
}

// ToolResultData 工具结果事件数据
type ToolResultData struct {
	CallID     string
	Name       string
	Content    string
	IsError    bool
	ErrorCause string
	File       string // 关联文件路径
}

// UsageData Token 用量事件数据
type UsageData struct {
	InputTokens  int64
	OutputTokens int64
}

// TransactionData 事务生命周期事件数据
type TransactionData struct {
	Operation  string // "start" | "commit" | "rollback"
	StashRef   string
	WorkingDir string
}

// EventType 编排事件类型
type EventType string

const (
	EventTurnStarted         EventType = "turn_started"
	EventTurnComplete        EventType = "turn_complete"
	EventToolCall            EventType = "tool_call"
	EventToolResult          EventType = "tool_result"
	EventError               EventType = "error"
	EventCompact             EventType = "compact"
	EventBudgetExceeded      EventType = "budget_exceeded"
	EventContentDelta        EventType = "content_delta"
	EventContentDone         EventType = "content_done"
	EventThinking            EventType = "thinking"
	EventUsage               EventType = "usage"
	EventTransactionStart    EventType = "transaction_start"
	EventTransactionCommit   EventType = "transaction_commit"
	EventTransactionRollback EventType = "transaction_rollback"
)
