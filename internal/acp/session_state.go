package acp

import (
	"encoding/json"
	"time"
)

type Session struct {
	ID             string
	CWD            string
	CreatedAt      time.Time
	MCPServerCount int
	Cancelled      bool
	CancelledAt    time.Time
}

type promptRun struct {
	ID                     string
	SessionID              string
	RequestID              json.RawMessage
	CreatedAt              time.Time
	Cancelled              bool
	CancelledAt            time.Time
	PendingResponse        bool
	PendingUpdates         []SessionUpdateNotification
	PermissionBoundary     permissionBoundarySnapshot
	RunnerBoundary         runnerPreflightSnapshot
	RunnerConnector        runnerConnectorSnapshot
	MessageBoundary        agentMessageStreamSnapshot
	ContentBoundary        contentMappingSnapshot
	CancelBoundary         cancelLifecycleSnapshot
	UpdateBoundary         updateEmitterSnapshot
	AuditBoundary          auditSinkSnapshot
	ConfirmBoundary        confirmationBrokerSnapshot
	RequestBoundary        permissionRequestLifecycleSnapshot
	PermissionWire         permissionWireSnapshot
	ExecutionHandoff       executionHandoffSnapshot
	ModelRunnerContract    modelRunnerContractSnapshot
	ToolRunnerContract     toolRunnerContractSnapshot
	RunnerEventStream      runnerEventStreamSnapshot
	StopReasonMapping      stopReasonMappingSnapshot
	FinalResponseEnvelope  finalResponseEnvelopeSnapshot
	RunnerExecutionDryRun  runnerExecutionDryRunSnapshot
	PromptRunnerActivation promptRunnerActivationSnapshot
	PromptRunnerAudit      promptRunnerActivationAuditSnapshot
	RequestCount           int
	PendingRequestCount    int
	CancelUpdateQueued     bool
}

type newSessionParams struct {
	CWD                   string
	MCPServers            []json.RawMessage
	AdditionalDirectories []string
}

type listSessionsParams struct {
	CWD    string
	Cursor string
	Offset int
}

type sessionListCursor struct {
	Offset int `json:"offset"`
}

type promptParams struct {
	SessionID string
	Prompt    []json.RawMessage
}

type cancelSessionParams struct {
	SessionID string `json:"sessionId"`
}
