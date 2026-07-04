package acp

const maxPlanEntryContentRunes = 240
const maxUpdateTitleRunes = 120
const maxUpdateIDRunes = 80

const (
	SessionUpdatePlan           = "plan"
	SessionUpdateToolCall       = "tool_call"
	SessionUpdateToolCallUpdate = "tool_call_update"
	SessionUpdateUsage          = "usage_update"
	SessionUpdateSessionInfo    = "session_info_update"
	SessionUpdateAgentMessage   = "agent_message_chunk"

	ToolCallStatusPending    = "pending"
	ToolCallStatusInProgress = "in_progress"
	ToolCallStatusCompleted  = "completed"
	ToolCallStatusFailed     = "failed"

	PlanEntryPriorityHigh   = "high"
	PlanEntryPriorityMedium = "medium"
	PlanEntryPriorityLow    = "low"

	PlanEntryStatusPending    = "pending"
	PlanEntryStatusInProgress = "in_progress"
	PlanEntryStatusCompleted  = "completed"
)

type SessionUpdateNotification struct {
	JSONRPC string              `json:"jsonrpc"`
	Method  string              `json:"method"`
	Params  SessionUpdateParams `json:"params"`
}

type SessionUpdateParams struct {
	SessionID string                            `json:"sessionId"`
	Update    PlanUpdate                        `json:"update"`
	Meta      map[string]SessionUpdateLocalMeta `json:"_meta,omitempty"`
}

type PlanUpdate struct {
	SessionUpdate string        `json:"sessionUpdate"`
	Entries       []PlanEntry   `json:"entries,omitempty"`
	ToolCallID    string        `json:"toolCallId,omitempty"`
	MessageID     string        `json:"messageId,omitempty"`
	Title         string        `json:"title,omitempty"`
	Kind          string        `json:"kind,omitempty"`
	Status        string        `json:"status,omitempty"`
	Content       *ContentBlock `json:"content,omitempty"`
	Used          uint64        `json:"used,omitempty"`
	Size          uint64        `json:"size,omitempty"`
	UpdatedAt     string        `json:"updatedAt,omitempty"`
}

type ContentBlock struct {
	Type string `json:"type"`
	Text string `json:"text,omitempty"`
}

type PlanEntry struct {
	Content  string `json:"content"`
	Priority string `json:"priority"`
	Status   string `json:"status"`
}

type ACPToolStatusUpdate struct {
	ToolCallID string
	ToolName   string
	Title      string
	Status     string
}

type ACPUsageUpdate struct {
	Used uint64
	Size uint64
}

type ACPSessionInfoUpdate struct {
	Title     string
	UpdatedAt string
}

type ACPToolResultSummaryUpdate struct {
	ToolCallID string
	ToolName   string
	Title      string
	Status     string
	Summary    string
	ItemCount  int
}

type ACPAgentMessageChunkUpdate struct {
	MessageID string
	Content   string
}

type ACPContentMappingKind string

const (
	ACPContentMappingDiff     ACPContentMappingKind = "diff"
	ACPContentMappingTerminal ACPContentMappingKind = "terminal"
)

type ACPContentMappingUpdate struct {
	ToolCallID string
	ToolName   string
	Title      string
	Status     string
	Kind       ACPContentMappingKind
	OldText    string
	NewText    string
	Output     string
}
