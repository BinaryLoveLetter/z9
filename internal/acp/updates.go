package acp

import (
	"errors"
	"strings"
	"time"
)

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

type ACPUpdateEmitter struct {
	toolBoundary ACPToolBoundary
}

func NewACPUpdateEmitter() ACPUpdateEmitter {
	return ACPUpdateEmitter{toolBoundary: ACPToolBoundary{}}
}

func (s *Server) NewPlanUpdateNotification(sessionID string, entries []PlanEntry) (SessionUpdateNotification, error) {
	if strings.TrimSpace(sessionID) == "" {
		return SessionUpdateNotification{}, errors.New("sessionId is required")
	}
	if !s.hasSession(sessionID) {
		return SessionUpdateNotification{}, errors.New("sessionId is unknown")
	}
	if len(entries) == 0 {
		return SessionUpdateNotification{}, errors.New("plan entries are required")
	}

	sanitizedEntries := make([]PlanEntry, 0, len(entries))
	for _, entry := range entries {
		sanitizedEntry, err := sanitizePlanEntry(entry)
		if err != nil {
			return SessionUpdateNotification{}, err
		}
		sanitizedEntries = append(sanitizedEntries, sanitizedEntry)
	}

	return SessionUpdateNotification{
		JSONRPC: "2.0",
		Method:  MethodSessionUpdate,
		Params: SessionUpdateParams{
			SessionID: sessionID,
			Update: PlanUpdate{
				SessionUpdate: SessionUpdatePlan,
				Entries:       sanitizedEntries,
			},
			Meta: map[string]SessionUpdateLocalMeta{
				"alaric.local": {
					Mode:                    "plan_update_skeleton",
					AuditSinkMode:           "non_executing_audit_sink",
					AuditSummarySkeleton:    true,
					AuditMethodRecorded:     true,
					AuditRunIDRecorded:      true,
					AuditToolKindRecorded:   true,
					AuditDecisionRecorded:   true,
					AuditStopReasonRecorded: true,
					AuditCountsRecorded:     true,
					AuditErrorClassRecorded: true,
					Direction:               "agent_to_client",
					ClientCallable:          false,
					Redacted:                true,
					StoresPromptContent:     false,
					StoresMessageBody:       false,
					StoresEventData:         false,
					StoresAuditInput:        false,
					StoresToolOutput:        false,
					StoresRawInput:          false,
					StoresRawOutput:         false,
					StoresUsageCost:         false,
					StoresDiffContent:       false,
					StoresFileContent:       false,
					StoresStdoutStderr:      false,
				},
			},
		},
	}, nil
}

func (s *Server) NewAgentMessageChunkNotification(sessionID string, update ACPAgentMessageChunkUpdate) (SessionUpdateNotification, error) {
	if !s.hasSession(sessionID) {
		return SessionUpdateNotification{}, errors.New("sessionId is unknown")
	}
	return NewACPUpdateEmitter().NewAgentMessageChunkNotification(sessionID, update)
}

func (s *Server) NewToolContentMappingNotification(sessionID string, update ACPContentMappingUpdate) (SessionUpdateNotification, error) {
	if !s.hasSession(sessionID) {
		return SessionUpdateNotification{}, errors.New("sessionId is unknown")
	}
	return NewACPUpdateEmitter().NewToolContentMappingNotification(sessionID, update)
}

func (s *Server) NewToolCallNotification(sessionID string, update ACPToolStatusUpdate) (SessionUpdateNotification, error) {
	if !s.hasSession(sessionID) {
		return SessionUpdateNotification{}, errors.New("sessionId is unknown")
	}
	return NewACPUpdateEmitter().NewToolCallNotification(sessionID, update)
}

func (s *Server) NewToolCallStatusUpdateNotification(sessionID string, update ACPToolStatusUpdate) (SessionUpdateNotification, error) {
	if !s.hasSession(sessionID) {
		return SessionUpdateNotification{}, errors.New("sessionId is unknown")
	}
	return NewACPUpdateEmitter().NewToolCallStatusUpdateNotification(sessionID, update)
}

func (s *Server) NewUsageUpdateNotification(sessionID string, update ACPUsageUpdate) (SessionUpdateNotification, error) {
	if !s.hasSession(sessionID) {
		return SessionUpdateNotification{}, errors.New("sessionId is unknown")
	}
	return NewACPUpdateEmitter().NewUsageUpdateNotification(sessionID, update)
}

func (s *Server) NewSessionInfoUpdateNotification(sessionID string, update ACPSessionInfoUpdate) (SessionUpdateNotification, error) {
	if !s.hasSession(sessionID) {
		return SessionUpdateNotification{}, errors.New("sessionId is unknown")
	}
	return NewACPUpdateEmitter().NewSessionInfoUpdateNotification(sessionID, update)
}

func (s *Server) NewToolResultSummaryUpdateNotification(sessionID string, update ACPToolResultSummaryUpdate) (SessionUpdateNotification, error) {
	if !s.hasSession(sessionID) {
		return SessionUpdateNotification{}, errors.New("sessionId is unknown")
	}
	return NewACPUpdateEmitter().NewToolResultSummaryUpdateNotification(sessionID, update)
}

func (e ACPUpdateEmitter) NewToolCallNotification(sessionID string, update ACPToolStatusUpdate) (SessionUpdateNotification, error) {
	return e.newToolStatusNotification(sessionID, SessionUpdateToolCall, update)
}

func (e ACPUpdateEmitter) NewToolCallStatusUpdateNotification(sessionID string, update ACPToolStatusUpdate) (SessionUpdateNotification, error) {
	return e.newToolStatusNotification(sessionID, SessionUpdateToolCallUpdate, update)
}

func (e ACPUpdateEmitter) NewUsageUpdateNotification(sessionID string, update ACPUsageUpdate) (SessionUpdateNotification, error) {
	if strings.TrimSpace(sessionID) == "" {
		return SessionUpdateNotification{}, errors.New("sessionId is required")
	}
	if update.Size == 0 {
		return SessionUpdateNotification{}, errors.New("usage size is required")
	}
	if update.Used > update.Size {
		return SessionUpdateNotification{}, errors.New("usage used must be less than or equal to size")
	}
	return SessionUpdateNotification{
		JSONRPC: "2.0",
		Method:  MethodSessionUpdate,
		Params: SessionUpdateParams{
			SessionID: sessionID,
			Update: PlanUpdate{
				SessionUpdate: SessionUpdateUsage,
				Used:          update.Used,
				Size:          update.Size,
			},
			Meta: newUpdateEmitterMeta("usage_update_skeleton", newUpdateEmitterSnapshot()),
		},
	}, nil
}

func (e ACPUpdateEmitter) NewSessionInfoUpdateNotification(sessionID string, update ACPSessionInfoUpdate) (SessionUpdateNotification, error) {
	if strings.TrimSpace(sessionID) == "" {
		return SessionUpdateNotification{}, errors.New("sessionId is required")
	}
	title := sanitizeUpdateTitle(update.Title)
	updatedAt, err := sanitizeUpdateTimestamp(update.UpdatedAt)
	if err != nil {
		return SessionUpdateNotification{}, err
	}
	if title == "" && updatedAt == "" {
		return SessionUpdateNotification{}, errors.New("session info title or updatedAt is required")
	}
	return SessionUpdateNotification{
		JSONRPC: "2.0",
		Method:  MethodSessionUpdate,
		Params: SessionUpdateParams{
			SessionID: sessionID,
			Update: PlanUpdate{
				SessionUpdate: SessionUpdateSessionInfo,
				Title:         title,
				UpdatedAt:     updatedAt,
			},
			Meta: newUpdateEmitterMeta("session_info_update_skeleton", newUpdateEmitterSnapshot()),
		},
	}, nil
}

func (e ACPUpdateEmitter) NewToolResultSummaryUpdateNotification(sessionID string, update ACPToolResultSummaryUpdate) (SessionUpdateNotification, error) {
	if strings.TrimSpace(sessionID) == "" {
		return SessionUpdateNotification{}, errors.New("sessionId is required")
	}
	if update.ItemCount < 0 {
		return SessionUpdateNotification{}, errors.New("tool result item count must be non-negative")
	}
	summary := sanitizeStatusText(update.Summary)
	if summary == "" {
		return SessionUpdateNotification{}, errors.New("tool result summary is required")
	}
	return e.newToolStatusNotificationWithMeta(sessionID, SessionUpdateToolCallUpdate, ACPToolStatusUpdate{
		ToolCallID: update.ToolCallID,
		ToolName:   update.ToolName,
		Title:      update.Title,
		Status:     update.Status,
	}, newUpdateEmitterMetaWithSummary("tool_result_summary_skeleton", newUpdateEmitterSnapshot(), summary, update.ItemCount))
}

func (e ACPUpdateEmitter) NewAgentMessageChunkNotification(sessionID string, update ACPAgentMessageChunkUpdate) (SessionUpdateNotification, error) {
	if strings.TrimSpace(sessionID) == "" {
		return SessionUpdateNotification{}, errors.New("sessionId is required")
	}
	report, err := NewACPAgentMessageRedactor().Redact(update)
	if err != nil {
		return SessionUpdateNotification{}, err
	}
	return SessionUpdateNotification{
		JSONRPC: "2.0",
		Method:  MethodSessionUpdate,
		Params: SessionUpdateParams{
			SessionID: sessionID,
			Update: PlanUpdate{
				SessionUpdate: SessionUpdateAgentMessage,
				MessageID:     report.MessageID,
				Content: &ContentBlock{
					Type: report.ContentBlockType,
					Text: report.SafeSummary,
				},
			},
			Meta: newUpdateEmitterMetaWithAgentMessage("agent_message_redaction_skeleton", newUpdateEmitterSnapshot(), report),
		},
	}, nil
}

func (e ACPUpdateEmitter) NewToolContentMappingNotification(sessionID string, update ACPContentMappingUpdate) (SessionUpdateNotification, error) {
	if strings.TrimSpace(sessionID) == "" {
		return SessionUpdateNotification{}, errors.New("sessionId is required")
	}
	report, err := NewACPContentMappingGate().Evaluate(update)
	if err != nil {
		return SessionUpdateNotification{}, err
	}
	toolCallID := sanitizeUpdateIdentifier(update.ToolCallID)
	if toolCallID == "" {
		return SessionUpdateNotification{}, errors.New("toolCallId is required")
	}
	status := strings.TrimSpace(update.Status)
	if !isValidToolCallStatus(status) {
		return SessionUpdateNotification{}, errors.New("tool status is invalid")
	}
	classification := e.toolBoundary.Classify(update.ToolName)
	title := sanitizeUpdateTitle(update.Title)
	if title == "" {
		title = "Tool content summary"
	}
	return SessionUpdateNotification{
		JSONRPC: "2.0",
		Method:  MethodSessionUpdate,
		Params: SessionUpdateParams{
			SessionID: sessionID,
			Update: PlanUpdate{
				SessionUpdate: SessionUpdateToolCallUpdate,
				ToolCallID:    toolCallID,
				Title:         title,
				Kind:          classification.Kind,
				Status:        status,
			},
			Meta: newUpdateEmitterMetaWithContentMapping("content_mapping_summary_skeleton", newUpdateEmitterSnapshot(), report),
		},
	}, nil
}

func (e ACPUpdateEmitter) newToolStatusNotification(sessionID, updateType string, update ACPToolStatusUpdate) (SessionUpdateNotification, error) {
	return e.newToolStatusNotificationWithMeta(sessionID, updateType, update, newUpdateEmitterMeta("tool_status_update_skeleton", newUpdateEmitterSnapshot()))
}

func (e ACPUpdateEmitter) newToolStatusNotificationWithMeta(sessionID, updateType string, update ACPToolStatusUpdate, meta map[string]SessionUpdateLocalMeta) (SessionUpdateNotification, error) {
	if strings.TrimSpace(sessionID) == "" {
		return SessionUpdateNotification{}, errors.New("sessionId is required")
	}
	if updateType != SessionUpdateToolCall && updateType != SessionUpdateToolCallUpdate {
		return SessionUpdateNotification{}, errors.New("tool update type is invalid")
	}
	toolCallID := sanitizeUpdateIdentifier(update.ToolCallID)
	if toolCallID == "" {
		return SessionUpdateNotification{}, errors.New("toolCallId is required")
	}
	status := strings.TrimSpace(update.Status)
	if !isValidToolCallStatus(status) {
		return SessionUpdateNotification{}, errors.New("tool status is invalid")
	}
	classification := e.toolBoundary.Classify(update.ToolName)
	title := sanitizeUpdateTitle(update.Title)
	if title == "" {
		title = sanitizeUpdateTitle(classification.ToolName)
	}
	if title == "" {
		title = "Tool update"
	}

	return SessionUpdateNotification{
		JSONRPC: "2.0",
		Method:  MethodSessionUpdate,
		Params: SessionUpdateParams{
			SessionID: sessionID,
			Update: PlanUpdate{
				SessionUpdate: updateType,
				ToolCallID:    toolCallID,
				Title:         title,
				Kind:          classification.Kind,
				Status:        status,
			},
			Meta: meta,
		},
	}, nil
}

func newUpdateEmitterMeta(mode string, boundary updateEmitterSnapshot) map[string]SessionUpdateLocalMeta {
	return newUpdateEmitterMetaWithSummary(mode, boundary, "", 0)
}

func newUpdateEmitterMetaWithAgentMessage(mode string, boundary updateEmitterSnapshot, report ACPAgentMessageRedactionReport) map[string]SessionUpdateLocalMeta {
	meta := newUpdateEmitterMetaWithSummary(mode, boundary, report.SafeSummary, report.AgentMessageRedactedChunkCount)
	local := meta["alaric.local"]
	messageBoundary := newAgentMessageStreamSnapshot(report.AgentMessageRedactedChunkCount)
	local.AgentMessageStreamMode = messageBoundary.AgentMessageStreamMode
	local.AgentMessageStreamReady = messageBoundary.AgentMessageStreamReady
	local.AgentMessageChunkSkeleton = messageBoundary.AgentMessageChunkSkeleton
	local.AgentMessageContentBlocked = messageBoundary.AgentMessageContentBlocked
	local.AgentMessageForbiddenContentGate = messageBoundary.AgentMessageForbiddenContentGate
	local.AgentMessageBlockedReasonCount = messageBoundary.AgentMessageBlockedReasonCount
	local.AgentMessageRedactedChunkCount = messageBoundary.AgentMessageRedactedChunkCount
	local.EmitsAgentMessageContent = messageBoundary.EmitsAgentMessageContent
	local.StoresAgentMessageContent = messageBoundary.StoresAgentMessageContent
	meta["alaric.local"] = local
	return meta
}

func newUpdateEmitterMetaWithContentMapping(mode string, boundary updateEmitterSnapshot, report ACPContentMappingReport) map[string]SessionUpdateLocalMeta {
	meta := newUpdateEmitterMetaWithSummary(mode, boundary, report.SafeSummary, report.ContentMappingSummaryCount)
	local := meta["alaric.local"]
	contentBoundary := newContentMappingSnapshot(report.ContentMappingSummaryCount)
	local.ContentMappingMode = contentBoundary.ContentMappingMode
	local.DiffTerminalMappingReady = contentBoundary.DiffTerminalMappingReady
	local.DiffContentMappingSkeleton = contentBoundary.DiffContentMappingSkeleton
	local.TerminalContentMappingSkeleton = contentBoundary.TerminalContentMappingSkeleton
	local.DiffContentBlocked = contentBoundary.DiffContentBlocked
	local.TerminalContentBlocked = contentBoundary.TerminalContentBlocked
	local.ContentMappingForbiddenContentGate = contentBoundary.ContentMappingForbiddenContentGate
	local.ContentMappingBlockedReasonCount = len(report.BlockedReasons)
	local.ContentMappingSummaryCount = contentBoundary.ContentMappingSummaryCount
	local.EmitsDiffContent = contentBoundary.EmitsDiffContent
	local.EmitsTerminalContent = contentBoundary.EmitsTerminalContent
	meta["alaric.local"] = local
	return meta
}

func newUpdateEmitterMetaWithSummary(mode string, boundary updateEmitterSnapshot, summary string, itemCount int) map[string]SessionUpdateLocalMeta {
	runnerBoundary := newRunnerPreflightSnapshot("", "")
	runnerConnector := newRunnerConnectorSnapshot("", "")
	executionHandoff := newExecutionHandoffSnapshot("", "")
	modelRunnerContract := newModelRunnerContractSnapshot("", "")
	toolRunnerContract := newToolRunnerContractSnapshot("", "")
	runnerEventStream := newRunnerEventStreamSnapshot("", "")
	stopReasonMapping := newStopReasonMappingSnapshot("", "")
	finalResponseEnvelope := newFinalResponseEnvelopeSnapshot("", "")
	runnerExecutionDryRun := newRunnerExecutionDryRunSnapshot("", "")
	promptRunnerActivation := newPromptRunnerActivationSnapshot("", "")
	promptRunnerAudit := newPromptRunnerActivationAuditSnapshot("", "")
	messageBoundary := newAgentMessageStreamSnapshot(0)
	contentBoundary := newContentMappingSnapshot(0)
	cancelBoundary := newCancelLifecycleSnapshot(false, 0, 0)
	auditBoundary := newAuditSinkSnapshot()
	confirmBoundary := newConfirmationBrokerSnapshot()
	requestBoundary := newPermissionRequestLifecycleSnapshot()
	permissionWire := newPermissionWireSnapshot("", "")
	return map[string]SessionUpdateLocalMeta{
		"alaric.local": {
			Mode:                                                                              mode,
			RunnerPreflightMode:                                                               runnerBoundary.RunnerPreflightMode,
			RunnerConnectorMode:                                                               runnerConnector.RunnerConnectorMode,
			AgentMessageStreamMode:                                                            messageBoundary.AgentMessageStreamMode,
			ContentMappingMode:                                                                contentBoundary.ContentMappingMode,
			CancelLifecycleMode:                                                               cancelBoundary.CancelLifecycleMode,
			UpdateEmitterMode:                                                                 boundary.UpdateEmitterMode,
			AuditSinkMode:                                                                     auditBoundary.AuditSinkMode,
			ConfirmationBrokerMode:                                                            confirmBoundary.ConfirmationBrokerMode,
			PermissionRequestLifecycleMode:                                                    requestBoundary.PermissionRequestLifecycleMode,
			PermissionWireMode:                                                                permissionWire.PermissionWireMode,
			ExecutionHandoffMode:                                                              executionHandoff.ExecutionHandoffMode,
			ModelRunnerContractMode:                                                           modelRunnerContract.ModelRunnerContractMode,
			ToolRunnerContractMode:                                                            toolRunnerContract.ToolRunnerContractMode,
			RunnerEventStreamMode:                                                             runnerEventStream.RunnerEventStreamMode,
			StopReasonMappingMode:                                                             stopReasonMapping.StopReasonMappingMode,
			FinalResponseEnvelopeMode:                                                         finalResponseEnvelope.FinalResponseEnvelopeMode,
			RunnerExecutionDryRunMode:                                                         runnerExecutionDryRun.RunnerExecutionDryRunMode,
			PromptRunnerActivationMode:                                                        promptRunnerActivation.PromptRunnerActivationMode,
			PromptRunnerActivationAuditMode:                                                   promptRunnerAudit.PromptRunnerActivationAuditMode,
			PromptRunnerActivationKillSwitchBindingMode:                                       promptRunnerAudit.PromptRunnerActivationKillSwitchBindingMode,
			PromptRunnerActivationReadinessMatrixMode:                                         promptRunnerAudit.PromptRunnerActivationReadinessMatrixMode,
			PromptRunnerActivationDryRunUnlockPolicyMode:                                      promptRunnerAudit.PromptRunnerActivationDryRunUnlockPolicyMode,
			PromptRunnerActivationImplementationEntryMode:                                     promptRunnerAudit.PromptRunnerActivationImplementationEntryMode,
			PromptRunnerNoOpActivationHarnessMode:                                             promptRunnerAudit.PromptRunnerNoOpActivationHarnessMode,
			PromptRunnerNoOpEventUpdateBridgeMode:                                             promptRunnerAudit.PromptRunnerNoOpEventUpdateBridgeMode,
			PromptRunnerNoOpResponseFlushBridgeMode:                                           promptRunnerAudit.PromptRunnerNoOpResponseFlushBridgeMode,
			PromptRunnerRealRunReadinessReviewMode:                                            promptRunnerAudit.PromptRunnerRealRunReadinessReviewMode,
			PromptRunnerRealRunActivationRehearsalGateMode:                                    promptRunnerAudit.PromptRunnerRealRunActivationRehearsalGateMode,
			ACPPromptRunnerOperatorEnablementChecklistMeta:                                    promptRunnerAudit.ACPPromptRunnerOperatorEnablementChecklistMeta,
			ACPPromptRunnerControlledActivationEntryMeta:                                      promptRunnerAudit.ACPPromptRunnerControlledActivationEntryMeta,
			ACPPromptRunnerAdapterWiringProofMeta:                                             promptRunnerAudit.ACPPromptRunnerAdapterWiringProofMeta,
			ACPPromptRunnerAdapterInvocationQuarantineMeta:                                    promptRunnerAudit.ACPPromptRunnerAdapterInvocationQuarantineMeta,
			ACPPromptRunnerAdapterResultQuarantineMeta:                                        promptRunnerAudit.ACPPromptRunnerAdapterResultQuarantineMeta,
			ACPPromptRunnerResponseDispatchQuarantineMeta:                                     promptRunnerAudit.ACPPromptRunnerResponseDispatchQuarantineMeta,
			ACPPromptTurnCompletionQuarantineMeta:                                             promptRunnerAudit.ACPPromptTurnCompletionQuarantineMeta,
			ACPPromptTurnFinalResponseHandoffMeta:                                             promptRunnerAudit.ACPPromptTurnFinalResponseHandoffMeta,
			ACPPromptTurnResponseCommitQuarantineMeta:                                         promptRunnerAudit.ACPPromptTurnResponseCommitQuarantineMeta,
			ACPPromptTurnTerminalResponseDeliveryMeta:                                         promptRunnerAudit.ACPPromptTurnTerminalResponseDeliveryMeta,
			ACPPromptTurnCompletionStateCommitMeta:                                            promptRunnerAudit.ACPPromptTurnCompletionStateCommitMeta,
			ACPPromptTurnLifecycleCloseMeta:                                                   promptRunnerAudit.ACPPromptTurnLifecycleCloseMeta,
			ACPPromptTurnRunRegistryFinalizerMeta:                                             promptRunnerAudit.ACPPromptTurnRunRegistryFinalizerMeta,
			ACPPromptTurnRunRegistryCloseCommitMeta:                                           promptRunnerAudit.ACPPromptTurnRunRegistryCloseCommitMeta,
			ACPPromptTurnRunRegistryCleanupAuditMeta:                                          promptRunnerAudit.ACPPromptTurnRunRegistryCleanupAuditMeta,
			ACPPromptTurnRunRegistryRetentionPolicyMeta:                                       promptRunnerAudit.ACPPromptTurnRunRegistryRetentionPolicyMeta,
			ACPPromptTurnRunRegistryRetentionExpiryReviewMeta:                                 promptRunnerAudit.ACPPromptTurnRunRegistryRetentionExpiryReviewMeta,
			ACPPromptTurnRunRegistryRetentionPurgeRehearsalMeta:                               promptRunnerAudit.ACPPromptTurnRunRegistryRetentionPurgeRehearsalMeta,
			ACPPromptTurnRunRegistryRetentionPurgeCommitMeta:                                  promptRunnerAudit.ACPPromptTurnRunRegistryRetentionPurgeCommitMeta,
			ACPPromptTurnRunRegistryRetentionPurgeAuditTrailMeta:                              promptRunnerAudit.ACPPromptTurnRunRegistryRetentionPurgeAuditTrailMeta,
			ACPPromptTurnRunRegistryRetentionPurgeAuditExportMeta:                             promptRunnerAudit.ACPPromptTurnRunRegistryRetentionPurgeAuditExportMeta,
			ACPPromptTurnRunRegistryRetentionPurgeAuditExportReviewMeta:                       promptRunnerAudit.ACPPromptTurnRunRegistryRetentionPurgeAuditExportReviewMeta,
			ACPPromptTurnRunRegistryRetentionPurgeAuditExportPublishMeta:                      promptRunnerAudit.ACPPromptTurnRunRegistryRetentionPurgeAuditExportPublishMeta,
			ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchiveMeta:                      promptRunnerAudit.ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchiveMeta,
			ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewMeta:                promptRunnerAudit.ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewMeta,
			ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishMeta:               promptRunnerAudit.ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishMeta,
			ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewMeta:         promptRunnerAudit.ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewMeta,
			ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeMeta: promptRunnerAudit.ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeMeta,
			ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalMeta:            promptRunnerAudit.ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalMeta,
			ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewMeta:      promptRunnerAudit.ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewMeta,
			ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalMeta: promptRunnerAudit.ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalMeta,
			ClientPermissionRequestSent:                                        requestBoundary.ClientPermissionRequestSent,
			PendingPermissionRequestRegistry:                                   requestBoundary.PendingPermissionRequestRegistry,
			RunnerPreflightReady:                                               runnerBoundary.RunnerPreflightReady,
			RunnerPreflightBlocksExecution:                                     runnerBoundary.RunnerPreflightBlocksExecution,
			RunnerPreflightBlockedReasonCount:                                  runnerBoundary.RunnerPreflightBlockedReasonCount,
			RunnerPreflightEventMappingCount:                                   runnerBoundary.RunnerPreflightEventMappingCount,
			RunnerConnectorReady:                                               runnerConnector.RunnerConnectorReady,
			ModelRunnerConnectorSkeleton:                                       runnerConnector.ModelRunnerConnectorSkeleton,
			ToolRunnerConnectorSkeleton:                                        runnerConnector.ToolRunnerConnectorSkeleton,
			RunnerInputBoundaryReady:                                           runnerConnector.RunnerInputBoundaryReady,
			ModelRunnerDryRunReady:                                             runnerConnector.ModelRunnerDryRunReady,
			ToolRunnerDryRunReady:                                              runnerConnector.ToolRunnerDryRunReady,
			RunnerDryRunBlockedReasonCount:                                     runnerConnector.RunnerDryRunBlockedReasonCount,
			RunnerConnectorSummaryCount:                                        runnerConnector.RunnerConnectorSummaryCount,
			ModelRunnerConnected:                                               runnerConnector.ModelRunnerConnected,
			ToolRunnerConnected:                                                runnerConnector.ToolRunnerConnected,
			CallsModelRunner:                                                   runnerConnector.CallsModelRunner,
			CallsToolRunner:                                                    runnerConnector.CallsToolRunner,
			AgentMessageStreamReady:                                            messageBoundary.AgentMessageStreamReady,
			AgentMessageChunkSkeleton:                                          messageBoundary.AgentMessageChunkSkeleton,
			AgentMessageContentBlocked:                                         messageBoundary.AgentMessageContentBlocked,
			AgentMessageForbiddenContentGate:                                   messageBoundary.AgentMessageForbiddenContentGate,
			AgentMessageBlockedReasonCount:                                     messageBoundary.AgentMessageBlockedReasonCount,
			AgentMessageRedactedChunkCount:                                     messageBoundary.AgentMessageRedactedChunkCount,
			EmitsAgentMessageContent:                                           messageBoundary.EmitsAgentMessageContent,
			DiffTerminalMappingReady:                                           contentBoundary.DiffTerminalMappingReady,
			DiffContentMappingSkeleton:                                         contentBoundary.DiffContentMappingSkeleton,
			TerminalContentMappingSkeleton:                                     contentBoundary.TerminalContentMappingSkeleton,
			DiffContentBlocked:                                                 contentBoundary.DiffContentBlocked,
			TerminalContentBlocked:                                             contentBoundary.TerminalContentBlocked,
			ContentMappingForbiddenContentGate:                                 contentBoundary.ContentMappingForbiddenContentGate,
			ContentMappingBlockedReasonCount:                                   contentBoundary.ContentMappingBlockedReasonCount,
			ContentMappingSummaryCount:                                         contentBoundary.ContentMappingSummaryCount,
			EmitsDiffContent:                                                   contentBoundary.EmitsDiffContent,
			EmitsTerminalContent:                                               contentBoundary.EmitsTerminalContent,
			CancelLifecycleReady:                                               cancelBoundary.CancelLifecycleReady,
			CancelRequestRecorded:                                              cancelBoundary.CancelRequestRecorded,
			ActiveRunCancellationRecorded:                                      cancelBoundary.ActiveRunCancellationRecorded,
			PendingUpdateFlushReady:                                            cancelBoundary.PendingUpdateFlushReady,
			CancelledStopReasonBridge:                                          cancelBoundary.CancelledStopReasonBridge,
			CancelPendingPermissionRequests:                                    cancelBoundary.CancelPendingPermissionRequests,
			CancelLifecycleBlockedReasonCount:                                  cancelBoundary.CancelLifecycleBlockedReasonCount,
			CancelLifecycleSummaryCount:                                        cancelBoundary.CancelLifecycleSummaryCount,
			InvokesAbortEndpoint:                                               cancelBoundary.InvokesAbortEndpoint,
			SendsProcessSignal:                                                 cancelBoundary.SendsProcessSignal,
			ExecutesRunCancellation:                                            cancelBoundary.ExecutesRunCancellation,
			PermissionRequestAskStateRecorded:                                  requestBoundary.PermissionRequestAskStateRecorded,
			PermissionRequestSelectedStateRecorded:                             requestBoundary.PermissionRequestSelectedStateRecorded,
			PermissionRequestCancelledStateRecorded:                            requestBoundary.PermissionRequestCancelledStateRecorded,
			PermissionRequestCancelLinked:                                      requestBoundary.PermissionRequestCancelLinked,
			ClientPermissionWireReady:                                          permissionWire.ClientPermissionWireReady,
			ClientPermissionRequestWireSkeleton:                                permissionWire.ClientPermissionRequestWireSkeleton,
			ClientPermissionResponseWireSkeleton:                               permissionWire.ClientPermissionResponseWireSkeleton,
			PermissionWireRequestRecorded:                                      permissionWire.PermissionWireRequestRecorded,
			PermissionWireResponseMapped:                                       permissionWire.PermissionWireResponseMapped,
			PermissionWireSelectedOutcomeMapped:                                permissionWire.PermissionWireSelectedOutcomeMapped,
			PermissionWireCancelledOutcomeMapped:                               permissionWire.PermissionWireCancelledOutcomeMapped,
			PermissionWireOptionIDBoundaryReady:                                permissionWire.PermissionWireOptionIDBoundaryReady,
			PermissionWireDispatchesClientRequest:                              permissionWire.PermissionWireDispatchesClientRequest,
			PermissionWireWaitsForClientResponse:                               permissionWire.PermissionWireWaitsForClientResponse,
			ClientPermissionResponseReceived:                                   permissionWire.ClientPermissionResponseReceived,
			PermissionWireBlockedReasonCount:                                   permissionWire.PermissionWireBlockedReasonCount,
			PermissionWireSummaryCount:                                         permissionWire.PermissionWireSummaryCount,
			ExecutionHandoffReady:                                              executionHandoff.ExecutionHandoffReady,
			ExecutionHandoffDryRunSkeleton:                                     executionHandoff.ExecutionHandoffDryRunSkeleton,
			RunnerHandoffPlanReady:                                             executionHandoff.RunnerHandoffPlanReady,
			ModelExecutionHandoffReady:                                         executionHandoff.ModelExecutionHandoffReady,
			ToolExecutionHandoffReady:                                          executionHandoff.ToolExecutionHandoffReady,
			ExecutionBudgetBoundaryReady:                                       executionHandoff.ExecutionBudgetBoundaryReady,
			ExecutionCancelBoundaryReady:                                       executionHandoff.ExecutionCancelBoundaryReady,
			ExecutionPermissionBoundaryReady:                                   executionHandoff.ExecutionPermissionBoundaryReady,
			ExecutionHandoffBlockedReasonCount:                                 executionHandoff.ExecutionHandoffBlockedReasonCount,
			ExecutionHandoffSummaryCount:                                       executionHandoff.ExecutionHandoffSummaryCount,
			StartsModelRunner:                                                  executionHandoff.StartsModelRunner,
			StartsToolRunner:                                                   executionHandoff.StartsToolRunner,
			ModelExecutionStartEnabled:                                         executionHandoff.ModelExecutionStartEnabled,
			ToolExecutionStartEnabled:                                          executionHandoff.ToolExecutionStartEnabled,
			ModelRunnerContractReady:                                           modelRunnerContract.ModelRunnerContractReady,
			ModelRunnerContractFixtureSkeleton:                                 modelRunnerContract.ModelRunnerContractFixtureSkeleton,
			ModelRunnerInputContractReady:                                      modelRunnerContract.ModelRunnerInputContractReady,
			ModelRunnerOutputContractReady:                                     modelRunnerContract.ModelRunnerOutputContractReady,
			ModelRunnerEventMappingReady:                                       modelRunnerContract.ModelRunnerEventMappingReady,
			ModelRunnerBudgetBoundaryReady:                                     modelRunnerContract.ModelRunnerBudgetBoundaryReady,
			ModelRunnerCancelBoundaryReady:                                     modelRunnerContract.ModelRunnerCancelBoundaryReady,
			ModelRunnerContractBlockedReasonCount:                              modelRunnerContract.ModelRunnerContractBlockedReasonCount,
			ModelRunnerContractSummaryCount:                                    modelRunnerContract.ModelRunnerContractSummaryCount,
			ModelRunnerContractInvokesModel:                                    modelRunnerContract.ModelRunnerContractInvokesModel,
			EmitsModelOutputContent:                                            modelRunnerContract.EmitsModelOutputContent,
			ToolRunnerContractReady:                                            toolRunnerContract.ToolRunnerContractReady,
			ToolRunnerContractFixtureSkeleton:                                  toolRunnerContract.ToolRunnerContractFixtureSkeleton,
			ToolRunnerInputContractReady:                                       toolRunnerContract.ToolRunnerInputContractReady,
			ToolRunnerOutputContractReady:                                      toolRunnerContract.ToolRunnerOutputContractReady,
			ToolRunnerEventMappingReady:                                        toolRunnerContract.ToolRunnerEventMappingReady,
			ToolRunnerPermissionBoundaryReady:                                  toolRunnerContract.ToolRunnerPermissionBoundaryReady,
			ToolRunnerCancelBoundaryReady:                                      toolRunnerContract.ToolRunnerCancelBoundaryReady,
			ToolRunnerContractBlockedReasonCount:                               toolRunnerContract.ToolRunnerContractBlockedReasonCount,
			ToolRunnerContractSummaryCount:                                     toolRunnerContract.ToolRunnerContractSummaryCount,
			ToolRunnerContractInvokesTool:                                      toolRunnerContract.ToolRunnerContractInvokesTool,
			EmitsToolOutputContent:                                             toolRunnerContract.EmitsToolOutputContent,
			RunnerEventStreamReady:                                             runnerEventStream.RunnerEventStreamReady,
			RunnerEventStreamFixtureSkeleton:                                   runnerEventStream.RunnerEventStreamFixtureSkeleton,
			RunnerEventSequenceBoundaryReady:                                   runnerEventStream.RunnerEventSequenceBoundaryReady,
			RunnerEventCancelBoundaryReady:                                     runnerEventStream.RunnerEventCancelBoundaryReady,
			RunnerEventModelMappingReady:                                       runnerEventStream.RunnerEventModelMappingReady,
			RunnerEventToolMappingReady:                                        runnerEventStream.RunnerEventToolMappingReady,
			RunnerEventUpdateMappingReady:                                      runnerEventStream.RunnerEventUpdateMappingReady,
			RunnerEventStreamBlockedReasonCount:                                runnerEventStream.RunnerEventStreamBlockedReasonCount,
			RunnerEventStreamSummaryCount:                                      runnerEventStream.RunnerEventStreamSummaryCount,
			RunnerEventStreamConsumesEvents:                                    runnerEventStream.RunnerEventStreamConsumesEvents,
			EmitsRunnerEventContent:                                            runnerEventStream.EmitsRunnerEventContent,
			StopReasonMappingReady:                                             stopReasonMapping.StopReasonMappingReady,
			StopReasonMappingFixtureSkeleton:                                   stopReasonMapping.StopReasonMappingFixtureSkeleton,
			StopReasonEndTurnReady:                                             stopReasonMapping.StopReasonEndTurnReady,
			StopReasonRefusalReady:                                             stopReasonMapping.StopReasonRefusalReady,
			StopReasonCancelledReady:                                           stopReasonMapping.StopReasonCancelledReady,
			StopReasonMaxTokensReady:                                           stopReasonMapping.StopReasonMaxTokensReady,
			StopReasonMaxTurnRequestsReady:                                     stopReasonMapping.StopReasonMaxTurnRequestsReady,
			StopReasonErrorMappingReady:                                        stopReasonMapping.StopReasonErrorMappingReady,
			StopReasonMappingBlockedReasonCount:                                stopReasonMapping.StopReasonMappingBlockedReasonCount,
			StopReasonMappingSummaryCount:                                      stopReasonMapping.StopReasonMappingSummaryCount,
			StopReasonMappingEndsPromptTurn:                                    stopReasonMapping.StopReasonMappingEndsPromptTurn,
			StopReasonMappingConsumesRunnerCompletion:                          stopReasonMapping.StopReasonMappingConsumesRunnerCompletion,
			EmitsStopReasonContent:                                             stopReasonMapping.EmitsStopReasonContent,
			FinalResponseEnvelopeReady:                                         finalResponseEnvelope.FinalResponseEnvelopeReady,
			FinalResponseEnvelopeFixtureSkeleton:                               finalResponseEnvelope.FinalResponseEnvelopeFixtureSkeleton,
			FinalResponsePendingFlushReady:                                     finalResponseEnvelope.FinalResponsePendingFlushReady,
			FinalResponseStopReasonReady:                                       finalResponseEnvelope.FinalResponseStopReasonReady,
			FinalResponseMetaEnvelopeReady:                                     finalResponseEnvelope.FinalResponseMetaEnvelopeReady,
			FinalResponseUpdateFlushReady:                                      finalResponseEnvelope.FinalResponseUpdateFlushReady,
			FinalResponseCancelMappingReady:                                    finalResponseEnvelope.FinalResponseCancelMappingReady,
			FinalResponseEnvelopeBlockedReasonCount:                            finalResponseEnvelope.FinalResponseEnvelopeBlockedReasonCount,
			FinalResponseEnvelopeSummaryCount:                                  finalResponseEnvelope.FinalResponseEnvelopeSummaryCount,
			FinalResponseEnvelopeConsumesRunnerResult:                          finalResponseEnvelope.FinalResponseEnvelopeConsumesRunnerResult,
			FinalResponseEnvelopeCompletesPrompt:                               finalResponseEnvelope.FinalResponseEnvelopeCompletesPrompt,
			EmitsFinalResponseContent:                                          finalResponseEnvelope.EmitsFinalResponseContent,
			RunnerExecutionDryRunReady:                                         runnerExecutionDryRun.RunnerExecutionDryRunReady,
			RunnerExecutionDryRunCoordinatorSkeleton:                           runnerExecutionDryRun.RunnerExecutionDryRunCoordinatorSkeleton,
			RunnerExecutionConnectorReady:                                      runnerExecutionDryRun.RunnerExecutionConnectorReady,
			RunnerExecutionHandoffReady:                                        runnerExecutionDryRun.RunnerExecutionHandoffReady,
			RunnerExecutionEventStreamReady:                                    runnerExecutionDryRun.RunnerExecutionEventStreamReady,
			RunnerExecutionStopReasonReady:                                     runnerExecutionDryRun.RunnerExecutionStopReasonReady,
			RunnerExecutionFinalResponseReady:                                  runnerExecutionDryRun.RunnerExecutionFinalResponseReady,
			RunnerExecutionBlockedReasonCount:                                  runnerExecutionDryRun.RunnerExecutionBlockedReasonCount,
			RunnerExecutionSummaryCount:                                        runnerExecutionDryRun.RunnerExecutionSummaryCount,
			RunnerExecutionDryRunCallsRunner:                                   runnerExecutionDryRun.RunnerExecutionDryRunCallsRunner,
			RunnerExecutionDryRunConsumesEvents:                                runnerExecutionDryRun.RunnerExecutionDryRunConsumesEvents,
			RunnerExecutionDryRunCompletesPrompt:                               runnerExecutionDryRun.RunnerExecutionDryRunCompletesPrompt,
			EmitsRunnerExecutionContent:                                        runnerExecutionDryRun.EmitsRunnerExecutionContent,
			PromptRunnerActivationGateReady:                                    promptRunnerActivation.PromptRunnerActivationGateReady,
			PromptRunnerActivationGateSkeleton:                                 promptRunnerActivation.PromptRunnerActivationGateSkeleton,
			PromptRunnerActivationDryRunReady:                                  promptRunnerActivation.PromptRunnerActivationDryRunReady,
			PromptRunnerActivationSwitchEnabled:                                promptRunnerActivation.PromptRunnerActivationSwitchEnabled,
			PromptRunnerActivationModelRunnerEnabled:                           promptRunnerActivation.PromptRunnerActivationModelRunnerEnabled,
			PromptRunnerActivationToolRunnerEnabled:                            promptRunnerActivation.PromptRunnerActivationToolRunnerEnabled,
			PromptRunnerActivationAllowed:                                      promptRunnerActivation.PromptRunnerActivationAllowed,
			PromptRunnerActivationBlockedReasonCount:                           promptRunnerActivation.PromptRunnerActivationBlockedReasonCount,
			PromptRunnerActivationSummaryCount:                                 promptRunnerActivation.PromptRunnerActivationSummaryCount,
			PromptRunnerActivationStartsRunner:                                 promptRunnerActivation.PromptRunnerActivationStartsRunner,
			PromptRunnerActivationPassesControlToRunner:                        promptRunnerActivation.PromptRunnerActivationPassesControlToRunner,
			EmitsPromptRunnerActivationContent:                                 promptRunnerActivation.EmitsPromptRunnerActivationContent,
			PromptRunnerActivationAuditTrailReady:                              promptRunnerAudit.PromptRunnerActivationAuditTrailReady,
			PromptRunnerActivationAuditTrailSkeleton:                           promptRunnerAudit.PromptRunnerActivationAuditTrailSkeleton,
			PromptRunnerActivationDecisionRecorded:                             promptRunnerAudit.PromptRunnerActivationDecisionRecorded,
			PromptRunnerActivationKillSwitchRecorded:                           promptRunnerAudit.PromptRunnerActivationKillSwitchRecorded,
			PromptRunnerActivationBlockedSummaryRecorded:                       promptRunnerAudit.PromptRunnerActivationBlockedSummaryRecorded,
			PromptRunnerActivationAuditBlockedReasonCount:                      promptRunnerAudit.PromptRunnerActivationAuditBlockedReasonCount,
			PromptRunnerActivationAuditSummaryCount:                            promptRunnerAudit.PromptRunnerActivationAuditSummaryCount,
			PromptRunnerActivationAuditWritesExternal:                          promptRunnerAudit.PromptRunnerActivationAuditWritesExternal,
			PromptRunnerActivationAuditStartsRunner:                            promptRunnerAudit.PromptRunnerActivationAuditStartsRunner,
			EmitsPromptRunnerActivationAuditContent:                            promptRunnerAudit.EmitsPromptRunnerActivationAuditContent,
			PromptRunnerActivationKillSwitchBindingReady:                       promptRunnerAudit.PromptRunnerActivationKillSwitchBindingReady,
			PromptRunnerActivationKillSwitchBindingSkeleton:                    promptRunnerAudit.PromptRunnerActivationKillSwitchBindingSkeleton,
			PromptRunnerActivationKillSwitchStateBound:                         promptRunnerAudit.PromptRunnerActivationKillSwitchStateBound,
			PromptRunnerActivationKillSwitchConfigProbeReady:                   promptRunnerAudit.PromptRunnerActivationKillSwitchConfigProbeReady,
			PromptRunnerActivationKillSwitchEnvProbeReady:                      promptRunnerAudit.PromptRunnerActivationKillSwitchEnvProbeReady,
			PromptRunnerActivationKillSwitchConfigStateBound:                   promptRunnerAudit.PromptRunnerActivationKillSwitchConfigStateBound,
			PromptRunnerActivationKillSwitchEnvStateBound:                      promptRunnerAudit.PromptRunnerActivationKillSwitchEnvStateBound,
			PromptRunnerActivationKillSwitchDefaultEngaged:                     promptRunnerAudit.PromptRunnerActivationKillSwitchDefaultEngaged,
			PromptRunnerActivationKillSwitchEngaged:                            promptRunnerAudit.PromptRunnerActivationKillSwitchEngaged,
			PromptRunnerActivationKillSwitchEnvVarPresent:                      promptRunnerAudit.PromptRunnerActivationKillSwitchEnvVarPresent,
			PromptRunnerActivationKillSwitchBindingReadOnly:                    promptRunnerAudit.PromptRunnerActivationKillSwitchBindingReadOnly,
			PromptRunnerActivationKillSwitchBindingBlockedReasonCount:          promptRunnerAudit.PromptRunnerActivationKillSwitchBindingBlockedReasonCount,
			PromptRunnerActivationKillSwitchBindingSummaryCount:                promptRunnerAudit.PromptRunnerActivationKillSwitchBindingSummaryCount,
			PromptRunnerActivationKillSwitchBindingReadsConfig:                 promptRunnerAudit.PromptRunnerActivationKillSwitchBindingReadsConfig,
			PromptRunnerActivationKillSwitchBindingReadsEnv:                    promptRunnerAudit.PromptRunnerActivationKillSwitchBindingReadsEnv,
			PromptRunnerActivationKillSwitchBindingWritesConfig:                promptRunnerAudit.PromptRunnerActivationKillSwitchBindingWritesConfig,
			PromptRunnerActivationKillSwitchBindingStartsRunner:                promptRunnerAudit.PromptRunnerActivationKillSwitchBindingStartsRunner,
			EmitsPromptRunnerActivationKillSwitchBindingContent:                promptRunnerAudit.EmitsPromptRunnerActivationKillSwitchBindingContent,
			PromptRunnerActivationReadinessMatrixReady:                         promptRunnerAudit.PromptRunnerActivationReadinessMatrixReady,
			PromptRunnerActivationReadinessMatrixSkeleton:                      promptRunnerAudit.PromptRunnerActivationReadinessMatrixSkeleton,
			PromptRunnerActivationReadinessMatrixEvaluatesKillSwitch:           promptRunnerAudit.PromptRunnerActivationReadinessMatrixEvaluatesKillSwitch,
			PromptRunnerActivationReadinessMatrixEvaluatesActivation:           promptRunnerAudit.PromptRunnerActivationReadinessMatrixEvaluatesActivation,
			PromptRunnerActivationReadinessMatrixEvaluatesModelRunner:          promptRunnerAudit.PromptRunnerActivationReadinessMatrixEvaluatesModelRunner,
			PromptRunnerActivationReadinessMatrixEvaluatesToolRunner:           promptRunnerAudit.PromptRunnerActivationReadinessMatrixEvaluatesToolRunner,
			PromptRunnerActivationReadinessMatrixKillSwitchDisengaged:          promptRunnerAudit.PromptRunnerActivationReadinessMatrixKillSwitchDisengaged,
			PromptRunnerActivationReadinessMatrixActivationGateOpen:            promptRunnerAudit.PromptRunnerActivationReadinessMatrixActivationGateOpen,
			PromptRunnerActivationReadinessMatrixModelRunnerEnabled:            promptRunnerAudit.PromptRunnerActivationReadinessMatrixModelRunnerEnabled,
			PromptRunnerActivationReadinessMatrixToolRunnerEnabled:             promptRunnerAudit.PromptRunnerActivationReadinessMatrixToolRunnerEnabled,
			PromptRunnerActivationReadinessMatrixAllowsActivation:              promptRunnerAudit.PromptRunnerActivationReadinessMatrixAllowsActivation,
			PromptRunnerActivationReadinessMatrixBlocksActivation:              promptRunnerAudit.PromptRunnerActivationReadinessMatrixBlocksActivation,
			PromptRunnerActivationReadinessMatrixBlockedReasonCount:            promptRunnerAudit.PromptRunnerActivationReadinessMatrixBlockedReasonCount,
			PromptRunnerActivationReadinessMatrixRowCount:                      promptRunnerAudit.PromptRunnerActivationReadinessMatrixRowCount,
			PromptRunnerActivationReadinessMatrixSummaryCount:                  promptRunnerAudit.PromptRunnerActivationReadinessMatrixSummaryCount,
			PromptRunnerActivationReadinessMatrixStartsRunner:                  promptRunnerAudit.PromptRunnerActivationReadinessMatrixStartsRunner,
			PromptRunnerActivationReadinessMatrixPassesControl:                 promptRunnerAudit.PromptRunnerActivationReadinessMatrixPassesControl,
			EmitsPromptRunnerActivationReadinessMatrixContent:                  promptRunnerAudit.EmitsPromptRunnerActivationReadinessMatrixContent,
			PromptRunnerActivationDryRunUnlockPolicyReady:                      promptRunnerAudit.PromptRunnerActivationDryRunUnlockPolicyReady,
			PromptRunnerActivationDryRunUnlockPolicySkeleton:                   promptRunnerAudit.PromptRunnerActivationDryRunUnlockPolicySkeleton,
			PromptRunnerActivationDryRunUnlockPolicyEvaluatesReadinessMatrix:   promptRunnerAudit.PromptRunnerActivationDryRunUnlockPolicyEvaluatesReadinessMatrix,
			PromptRunnerActivationDryRunUnlockPolicyEvaluatesUnlockSwitch:      promptRunnerAudit.PromptRunnerActivationDryRunUnlockPolicyEvaluatesUnlockSwitch,
			PromptRunnerActivationDryRunUnlockPolicyEvaluatesRollbackSwitch:    promptRunnerAudit.PromptRunnerActivationDryRunUnlockPolicyEvaluatesRollbackSwitch,
			PromptRunnerActivationDryRunUnlockPolicyMatrixAllowsActivation:     promptRunnerAudit.PromptRunnerActivationDryRunUnlockPolicyMatrixAllowsActivation,
			PromptRunnerActivationDryRunUnlockPolicyDryRunUnlockSwitchEnabled:  promptRunnerAudit.PromptRunnerActivationDryRunUnlockPolicyDryRunUnlockSwitchEnabled,
			PromptRunnerActivationDryRunUnlockPolicyRollbackSwitchEnabled:      promptRunnerAudit.PromptRunnerActivationDryRunUnlockPolicyRollbackSwitchEnabled,
			PromptRunnerActivationDryRunUnlockPolicyAllowsDryRunUnlock:         promptRunnerAudit.PromptRunnerActivationDryRunUnlockPolicyAllowsDryRunUnlock,
			PromptRunnerActivationDryRunUnlockPolicyBlocksDryRunUnlock:         promptRunnerAudit.PromptRunnerActivationDryRunUnlockPolicyBlocksDryRunUnlock,
			PromptRunnerActivationDryRunUnlockPolicyBlockedReasonCount:         promptRunnerAudit.PromptRunnerActivationDryRunUnlockPolicyBlockedReasonCount,
			PromptRunnerActivationDryRunUnlockPolicyCheckCount:                 promptRunnerAudit.PromptRunnerActivationDryRunUnlockPolicyCheckCount,
			PromptRunnerActivationDryRunUnlockPolicySummaryCount:               promptRunnerAudit.PromptRunnerActivationDryRunUnlockPolicySummaryCount,
			PromptRunnerActivationDryRunUnlockPolicyStartsRunner:               promptRunnerAudit.PromptRunnerActivationDryRunUnlockPolicyStartsRunner,
			PromptRunnerActivationDryRunUnlockPolicyPassesControl:              promptRunnerAudit.PromptRunnerActivationDryRunUnlockPolicyPassesControl,
			EmitsPromptRunnerActivationDryRunUnlockPolicyContent:               promptRunnerAudit.EmitsPromptRunnerActivationDryRunUnlockPolicyContent,
			PromptRunnerActivationImplementationEntryReady:                     promptRunnerAudit.PromptRunnerActivationImplementationEntryReady,
			PromptRunnerActivationImplementationEntrySkeleton:                  promptRunnerAudit.PromptRunnerActivationImplementationEntrySkeleton,
			PromptRunnerActivationImplementationEntryAllowed:                   promptRunnerAudit.PromptRunnerActivationImplementationEntryAllowed,
			PromptRunnerActivationImplementationEntryMethodCallable:            promptRunnerAudit.PromptRunnerActivationImplementationEntryMethodCallable,
			PromptRunnerActivationImplementationEntryEvaluatesActivationGate:   promptRunnerAudit.PromptRunnerActivationImplementationEntryEvaluatesActivationGate,
			PromptRunnerActivationImplementationEntryEvaluatesKillSwitch:       promptRunnerAudit.PromptRunnerActivationImplementationEntryEvaluatesKillSwitch,
			PromptRunnerActivationImplementationEntryEvaluatesDryRunUnlock:     promptRunnerAudit.PromptRunnerActivationImplementationEntryEvaluatesDryRunUnlock,
			PromptRunnerActivationImplementationEntryEvaluatesImplementation:   promptRunnerAudit.PromptRunnerActivationImplementationEntryEvaluatesImplementation,
			PromptRunnerActivationImplementationEntryEvaluatesRollbackPlan:     promptRunnerAudit.PromptRunnerActivationImplementationEntryEvaluatesRollbackPlan,
			PromptRunnerActivationImplementationEntryEvaluatesRemoteEndpoint:   promptRunnerAudit.PromptRunnerActivationImplementationEntryEvaluatesRemoteEndpoint,
			PromptRunnerActivationImplementationEntryActivationGateFailClosed:  promptRunnerAudit.PromptRunnerActivationImplementationEntryActivationGateFailClosed,
			PromptRunnerActivationImplementationEntryKillSwitchDisengaged:      promptRunnerAudit.PromptRunnerActivationImplementationEntryKillSwitchDisengaged,
			PromptRunnerActivationImplementationEntryDryRunUnlockReady:         promptRunnerAudit.PromptRunnerActivationImplementationEntryDryRunUnlockReady,
			PromptRunnerActivationImplementationEntryImplementationEnabled:     promptRunnerAudit.PromptRunnerActivationImplementationEntryImplementationEnabled,
			PromptRunnerActivationImplementationEntryRollbackSwitchEnabled:     promptRunnerAudit.PromptRunnerActivationImplementationEntryRollbackSwitchEnabled,
			PromptRunnerActivationImplementationEntryRollbackPlanReady:         promptRunnerAudit.PromptRunnerActivationImplementationEntryRollbackPlanReady,
			PromptRunnerActivationImplementationEntryLocalOnlyBoundaryReady:    promptRunnerAudit.PromptRunnerActivationImplementationEntryLocalOnlyBoundaryReady,
			PromptRunnerActivationImplementationEntryOperatorConfirmation:      promptRunnerAudit.PromptRunnerActivationImplementationEntryOperatorConfirmation,
			PromptRunnerActivationImplementationEntryRemoteEndpointClosed:      promptRunnerAudit.PromptRunnerActivationImplementationEntryRemoteEndpointClosed,
			PromptRunnerActivationImplementationEntryNoStorePolicyReady:        promptRunnerAudit.PromptRunnerActivationImplementationEntryNoStorePolicyReady,
			PromptRunnerActivationImplementationEntryTestGateReady:             promptRunnerAudit.PromptRunnerActivationImplementationEntryTestGateReady,
			PromptRunnerActivationImplementationEntryBlockedReasonCount:        promptRunnerAudit.PromptRunnerActivationImplementationEntryBlockedReasonCount,
			PromptRunnerActivationImplementationEntryCheckCount:                promptRunnerAudit.PromptRunnerActivationImplementationEntryCheckCount,
			PromptRunnerActivationImplementationEntrySummaryCount:              promptRunnerAudit.PromptRunnerActivationImplementationEntrySummaryCount,
			PromptRunnerActivationImplementationEntryStartsRunner:              promptRunnerAudit.PromptRunnerActivationImplementationEntryStartsRunner,
			PromptRunnerActivationImplementationEntryPassesControl:             promptRunnerAudit.PromptRunnerActivationImplementationEntryPassesControl,
			EmitsPromptRunnerActivationImplementationEntryContent:              promptRunnerAudit.EmitsPromptRunnerActivationImplementationEntryContent,
			PromptRunnerNoOpActivationHarnessReady:                             promptRunnerAudit.PromptRunnerNoOpActivationHarnessReady,
			PromptRunnerNoOpActivationHarnessSkeleton:                          promptRunnerAudit.PromptRunnerNoOpActivationHarnessSkeleton,
			PromptRunnerNoOpActivationHarnessAllowed:                           promptRunnerAudit.PromptRunnerNoOpActivationHarnessAllowed,
			PromptRunnerNoOpActivationHarnessMethodCallable:                    promptRunnerAudit.PromptRunnerNoOpActivationHarnessMethodCallable,
			PromptRunnerNoOpActivationHarnessEvaluatesImplementationEntry:      promptRunnerAudit.PromptRunnerNoOpActivationHarnessEvaluatesImplementationEntry,
			PromptRunnerNoOpActivationHarnessImplementationEntryReady:          promptRunnerAudit.PromptRunnerNoOpActivationHarnessImplementationEntryReady,
			PromptRunnerNoOpActivationHarnessSwitchEnabled:                     promptRunnerAudit.PromptRunnerNoOpActivationHarnessSwitchEnabled,
			PromptRunnerNoOpActivationHarnessAdapterWiringReady:                promptRunnerAudit.PromptRunnerNoOpActivationHarnessAdapterWiringReady,
			PromptRunnerNoOpActivationHarnessRollbackBindingReady:              promptRunnerAudit.PromptRunnerNoOpActivationHarnessRollbackBindingReady,
			PromptRunnerNoOpActivationHarnessAuditBindingReady:                 promptRunnerAudit.PromptRunnerNoOpActivationHarnessAuditBindingReady,
			PromptRunnerNoOpActivationHarnessUpdateBindingReady:                promptRunnerAudit.PromptRunnerNoOpActivationHarnessUpdateBindingReady,
			PromptRunnerNoOpActivationHarnessCancelBindingReady:                promptRunnerAudit.PromptRunnerNoOpActivationHarnessCancelBindingReady,
			PromptRunnerNoOpActivationHarnessPermissionBoundaryReady:           promptRunnerAudit.PromptRunnerNoOpActivationHarnessPermissionBoundaryReady,
			PromptRunnerNoOpActivationHarnessResultEnvelopeReady:               promptRunnerAudit.PromptRunnerNoOpActivationHarnessResultEnvelopeReady,
			PromptRunnerNoOpActivationHarnessCompletionPolicyReady:             promptRunnerAudit.PromptRunnerNoOpActivationHarnessCompletionPolicyReady,
			PromptRunnerNoOpActivationHarnessNoStorePolicyReady:                promptRunnerAudit.PromptRunnerNoOpActivationHarnessNoStorePolicyReady,
			PromptRunnerNoOpActivationHarnessBlockedReasonCount:                promptRunnerAudit.PromptRunnerNoOpActivationHarnessBlockedReasonCount,
			PromptRunnerNoOpActivationHarnessCheckCount:                        promptRunnerAudit.PromptRunnerNoOpActivationHarnessCheckCount,
			PromptRunnerNoOpActivationHarnessSummaryCount:                      promptRunnerAudit.PromptRunnerNoOpActivationHarnessSummaryCount,
			PromptRunnerNoOpActivationHarnessStartsRunner:                      promptRunnerAudit.PromptRunnerNoOpActivationHarnessStartsRunner,
			PromptRunnerNoOpActivationHarnessPassesControl:                     promptRunnerAudit.PromptRunnerNoOpActivationHarnessPassesControl,
			PromptRunnerNoOpActivationHarnessCallsModelRunner:                  promptRunnerAudit.PromptRunnerNoOpActivationHarnessCallsModelRunner,
			PromptRunnerNoOpActivationHarnessCallsToolRunner:                   promptRunnerAudit.PromptRunnerNoOpActivationHarnessCallsToolRunner,
			PromptRunnerNoOpActivationHarnessStartsModelRunner:                 promptRunnerAudit.PromptRunnerNoOpActivationHarnessStartsModelRunner,
			PromptRunnerNoOpActivationHarnessStartsToolRunner:                  promptRunnerAudit.PromptRunnerNoOpActivationHarnessStartsToolRunner,
			EmitsPromptRunnerNoOpActivationHarnessContent:                      promptRunnerAudit.EmitsPromptRunnerNoOpActivationHarnessContent,
			PromptRunnerNoOpEventUpdateBridgeReady:                             promptRunnerAudit.PromptRunnerNoOpEventUpdateBridgeReady,
			PromptRunnerNoOpEventUpdateBridgeSkeleton:                          promptRunnerAudit.PromptRunnerNoOpEventUpdateBridgeSkeleton,
			PromptRunnerNoOpEventUpdateBridgeAllowed:                           promptRunnerAudit.PromptRunnerNoOpEventUpdateBridgeAllowed,
			PromptRunnerNoOpEventUpdateBridgeMethodCallable:                    promptRunnerAudit.PromptRunnerNoOpEventUpdateBridgeMethodCallable,
			PromptRunnerNoOpEventUpdateBridgeEvaluatesNoOpHarness:              promptRunnerAudit.PromptRunnerNoOpEventUpdateBridgeEvaluatesNoOpHarness,
			PromptRunnerNoOpEventUpdateBridgeNoOpHarnessReady:                  promptRunnerAudit.PromptRunnerNoOpEventUpdateBridgeNoOpHarnessReady,
			PromptRunnerNoOpEventUpdateBridgeSwitchEnabled:                     promptRunnerAudit.PromptRunnerNoOpEventUpdateBridgeSwitchEnabled,
			PromptRunnerNoOpEventUpdateBridgeEventSequenceReady:                promptRunnerAudit.PromptRunnerNoOpEventUpdateBridgeEventSequenceReady,
			PromptRunnerNoOpEventUpdateBridgeUpdateEnvelopeReady:               promptRunnerAudit.PromptRunnerNoOpEventUpdateBridgeUpdateEnvelopeReady,
			PromptRunnerNoOpEventUpdateBridgeCompletionEnvelopeReady:           promptRunnerAudit.PromptRunnerNoOpEventUpdateBridgeCompletionEnvelopeReady,
			PromptRunnerNoOpEventUpdateBridgeCancelEnvelopeReady:               promptRunnerAudit.PromptRunnerNoOpEventUpdateBridgeCancelEnvelopeReady,
			PromptRunnerNoOpEventUpdateBridgeUpdateRedactionReady:              promptRunnerAudit.PromptRunnerNoOpEventUpdateBridgeUpdateRedactionReady,
			PromptRunnerNoOpEventUpdateBridgeCompletionStopReasonReady:         promptRunnerAudit.PromptRunnerNoOpEventUpdateBridgeCompletionStopReasonReady,
			PromptRunnerNoOpEventUpdateBridgeCancelStopReasonReady:             promptRunnerAudit.PromptRunnerNoOpEventUpdateBridgeCancelStopReasonReady,
			PromptRunnerNoOpEventUpdateBridgeNoStorePolicyReady:                promptRunnerAudit.PromptRunnerNoOpEventUpdateBridgeNoStorePolicyReady,
			PromptRunnerNoOpEventUpdateBridgeBlockedReasonCount:                promptRunnerAudit.PromptRunnerNoOpEventUpdateBridgeBlockedReasonCount,
			PromptRunnerNoOpEventUpdateBridgeCheckCount:                        promptRunnerAudit.PromptRunnerNoOpEventUpdateBridgeCheckCount,
			PromptRunnerNoOpEventUpdateBridgeSummaryCount:                      promptRunnerAudit.PromptRunnerNoOpEventUpdateBridgeSummaryCount,
			PromptRunnerNoOpEventUpdateBridgeConsumesRunnerEvents:              promptRunnerAudit.PromptRunnerNoOpEventUpdateBridgeConsumesRunnerEvents,
			PromptRunnerNoOpEventUpdateBridgeConsumesRunnerCompletion:          promptRunnerAudit.PromptRunnerNoOpEventUpdateBridgeConsumesRunnerCompletion,
			PromptRunnerNoOpEventUpdateBridgeConsumesRunnerResult:              promptRunnerAudit.PromptRunnerNoOpEventUpdateBridgeConsumesRunnerResult,
			PromptRunnerNoOpEventUpdateBridgeDispatchesClientUpdate:            promptRunnerAudit.PromptRunnerNoOpEventUpdateBridgeDispatchesClientUpdate,
			PromptRunnerNoOpEventUpdateBridgeStartsRunner:                      promptRunnerAudit.PromptRunnerNoOpEventUpdateBridgeStartsRunner,
			PromptRunnerNoOpEventUpdateBridgePassesControl:                     promptRunnerAudit.PromptRunnerNoOpEventUpdateBridgePassesControl,
			PromptRunnerNoOpEventUpdateBridgeCallsModelRunner:                  promptRunnerAudit.PromptRunnerNoOpEventUpdateBridgeCallsModelRunner,
			PromptRunnerNoOpEventUpdateBridgeCallsToolRunner:                   promptRunnerAudit.PromptRunnerNoOpEventUpdateBridgeCallsToolRunner,
			PromptRunnerNoOpEventUpdateBridgeStartsModelRunner:                 promptRunnerAudit.PromptRunnerNoOpEventUpdateBridgeStartsModelRunner,
			PromptRunnerNoOpEventUpdateBridgeStartsToolRunner:                  promptRunnerAudit.PromptRunnerNoOpEventUpdateBridgeStartsToolRunner,
			EmitsPromptRunnerNoOpEventUpdateBridgeContent:                      promptRunnerAudit.EmitsPromptRunnerNoOpEventUpdateBridgeContent,
			PromptRunnerNoOpResponseFlushBridgeReady:                           promptRunnerAudit.PromptRunnerNoOpResponseFlushBridgeReady,
			PromptRunnerNoOpResponseFlushBridgeSkeleton:                        promptRunnerAudit.PromptRunnerNoOpResponseFlushBridgeSkeleton,
			PromptRunnerNoOpResponseFlushBridgeAllowed:                         promptRunnerAudit.PromptRunnerNoOpResponseFlushBridgeAllowed,
			PromptRunnerNoOpResponseFlushBridgeMethodCallable:                  promptRunnerAudit.PromptRunnerNoOpResponseFlushBridgeMethodCallable,
			PromptRunnerNoOpResponseFlushBridgeEvaluatesEventBridge:            promptRunnerAudit.PromptRunnerNoOpResponseFlushBridgeEvaluatesEventBridge,
			PromptRunnerNoOpResponseFlushBridgeEventBridgeReady:                promptRunnerAudit.PromptRunnerNoOpResponseFlushBridgeEventBridgeReady,
			PromptRunnerNoOpResponseFlushBridgeSwitchEnabled:                   promptRunnerAudit.PromptRunnerNoOpResponseFlushBridgeSwitchEnabled,
			PromptRunnerNoOpResponseFlushBridgePendingFlushReady:               promptRunnerAudit.PromptRunnerNoOpResponseFlushBridgePendingFlushReady,
			PromptRunnerNoOpResponseFlushBridgeCompletionFlushReady:            promptRunnerAudit.PromptRunnerNoOpResponseFlushBridgeCompletionFlushReady,
			PromptRunnerNoOpResponseFlushBridgeCancelledFlushReady:             promptRunnerAudit.PromptRunnerNoOpResponseFlushBridgeCancelledFlushReady,
			PromptRunnerNoOpResponseFlushBridgeRedactionReady:                  promptRunnerAudit.PromptRunnerNoOpResponseFlushBridgeRedactionReady,
			PromptRunnerNoOpResponseFlushBridgeStopReasonReady:                 promptRunnerAudit.PromptRunnerNoOpResponseFlushBridgeStopReasonReady,
			PromptRunnerNoOpResponseFlushBridgeMetaEnvelopeReady:               promptRunnerAudit.PromptRunnerNoOpResponseFlushBridgeMetaEnvelopeReady,
			PromptRunnerNoOpResponseFlushBridgeNoStorePolicyReady:              promptRunnerAudit.PromptRunnerNoOpResponseFlushBridgeNoStorePolicyReady,
			PromptRunnerNoOpResponseFlushBridgeBlockedReasonCount:              promptRunnerAudit.PromptRunnerNoOpResponseFlushBridgeBlockedReasonCount,
			PromptRunnerNoOpResponseFlushBridgeCheckCount:                      promptRunnerAudit.PromptRunnerNoOpResponseFlushBridgeCheckCount,
			PromptRunnerNoOpResponseFlushBridgeSummaryCount:                    promptRunnerAudit.PromptRunnerNoOpResponseFlushBridgeSummaryCount,
			PromptRunnerNoOpResponseFlushBridgeFlushesPendingResponse:          promptRunnerAudit.PromptRunnerNoOpResponseFlushBridgeFlushesPendingResponse,
			PromptRunnerNoOpResponseFlushBridgeCompletesPrompt:                 promptRunnerAudit.PromptRunnerNoOpResponseFlushBridgeCompletesPrompt,
			PromptRunnerNoOpResponseFlushBridgeDispatchesClientResponse:        promptRunnerAudit.PromptRunnerNoOpResponseFlushBridgeDispatchesClientResponse,
			PromptRunnerNoOpResponseFlushBridgeStartsRunner:                    promptRunnerAudit.PromptRunnerNoOpResponseFlushBridgeStartsRunner,
			PromptRunnerNoOpResponseFlushBridgePassesControl:                   promptRunnerAudit.PromptRunnerNoOpResponseFlushBridgePassesControl,
			PromptRunnerNoOpResponseFlushBridgeCallsModelRunner:                promptRunnerAudit.PromptRunnerNoOpResponseFlushBridgeCallsModelRunner,
			PromptRunnerNoOpResponseFlushBridgeCallsToolRunner:                 promptRunnerAudit.PromptRunnerNoOpResponseFlushBridgeCallsToolRunner,
			PromptRunnerNoOpResponseFlushBridgeStartsModelRunner:               promptRunnerAudit.PromptRunnerNoOpResponseFlushBridgeStartsModelRunner,
			PromptRunnerNoOpResponseFlushBridgeStartsToolRunner:                promptRunnerAudit.PromptRunnerNoOpResponseFlushBridgeStartsToolRunner,
			EmitsPromptRunnerNoOpResponseFlushBridgeContent:                    promptRunnerAudit.EmitsPromptRunnerNoOpResponseFlushBridgeContent,
			PromptRunnerRealRunReadinessReviewReady:                            promptRunnerAudit.PromptRunnerRealRunReadinessReviewReady,
			PromptRunnerRealRunReadinessReviewSkeleton:                         promptRunnerAudit.PromptRunnerRealRunReadinessReviewSkeleton,
			PromptRunnerRealRunReadinessReviewAllowed:                          promptRunnerAudit.PromptRunnerRealRunReadinessReviewAllowed,
			PromptRunnerRealRunReadinessReviewMethodCallable:                   promptRunnerAudit.PromptRunnerRealRunReadinessReviewMethodCallable,
			PromptRunnerRealRunReadinessReviewEvaluatesResponseFlushBridge:     promptRunnerAudit.PromptRunnerRealRunReadinessReviewEvaluatesResponseFlushBridge,
			PromptRunnerRealRunReadinessReviewResponseFlushBridgeReady:         promptRunnerAudit.PromptRunnerRealRunReadinessReviewResponseFlushBridgeReady,
			PromptRunnerRealRunReadinessReviewSwitchEnabled:                    promptRunnerAudit.PromptRunnerRealRunReadinessReviewSwitchEnabled,
			PromptRunnerRealRunReadinessReviewKillSwitchDisengaged:             promptRunnerAudit.PromptRunnerRealRunReadinessReviewKillSwitchDisengaged,
			PromptRunnerRealRunReadinessReviewActivationSwitchEnabled:          promptRunnerAudit.PromptRunnerRealRunReadinessReviewActivationSwitchEnabled,
			PromptRunnerRealRunReadinessReviewImplementationSwitchEnabled:      promptRunnerAudit.PromptRunnerRealRunReadinessReviewImplementationSwitchEnabled,
			PromptRunnerRealRunReadinessReviewRollbackSwitchEnabled:            promptRunnerAudit.PromptRunnerRealRunReadinessReviewRollbackSwitchEnabled,
			PromptRunnerRealRunReadinessReviewRollbackPlanReady:                promptRunnerAudit.PromptRunnerRealRunReadinessReviewRollbackPlanReady,
			PromptRunnerRealRunReadinessReviewLocalOnlyBoundaryReady:           promptRunnerAudit.PromptRunnerRealRunReadinessReviewLocalOnlyBoundaryReady,
			PromptRunnerRealRunReadinessReviewOperatorConfirmation:             promptRunnerAudit.PromptRunnerRealRunReadinessReviewOperatorConfirmation,
			PromptRunnerRealRunReadinessReviewTestGateReady:                    promptRunnerAudit.PromptRunnerRealRunReadinessReviewTestGateReady,
			PromptRunnerRealRunReadinessReviewRegressionGateReady:              promptRunnerAudit.PromptRunnerRealRunReadinessReviewRegressionGateReady,
			PromptRunnerRealRunReadinessReviewRemoteEndpointClosed:             promptRunnerAudit.PromptRunnerRealRunReadinessReviewRemoteEndpointClosed,
			PromptRunnerRealRunReadinessReviewNoStorePolicyReady:               promptRunnerAudit.PromptRunnerRealRunReadinessReviewNoStorePolicyReady,
			PromptRunnerRealRunReadinessReviewBlockedReasonCount:               promptRunnerAudit.PromptRunnerRealRunReadinessReviewBlockedReasonCount,
			PromptRunnerRealRunReadinessReviewCheckCount:                       promptRunnerAudit.PromptRunnerRealRunReadinessReviewCheckCount,
			PromptRunnerRealRunReadinessReviewSummaryCount:                     promptRunnerAudit.PromptRunnerRealRunReadinessReviewSummaryCount,
			PromptRunnerRealRunReadinessReviewStartsRunner:                     promptRunnerAudit.PromptRunnerRealRunReadinessReviewStartsRunner,
			PromptRunnerRealRunReadinessReviewPassesControl:                    promptRunnerAudit.PromptRunnerRealRunReadinessReviewPassesControl,
			PromptRunnerRealRunReadinessReviewCallsModelRunner:                 promptRunnerAudit.PromptRunnerRealRunReadinessReviewCallsModelRunner,
			PromptRunnerRealRunReadinessReviewCallsToolRunner:                  promptRunnerAudit.PromptRunnerRealRunReadinessReviewCallsToolRunner,
			PromptRunnerRealRunReadinessReviewStartsModelRunner:                promptRunnerAudit.PromptRunnerRealRunReadinessReviewStartsModelRunner,
			PromptRunnerRealRunReadinessReviewStartsToolRunner:                 promptRunnerAudit.PromptRunnerRealRunReadinessReviewStartsToolRunner,
			PromptRunnerRealRunReadinessReviewFlushesPendingResponse:           promptRunnerAudit.PromptRunnerRealRunReadinessReviewFlushesPendingResponse,
			PromptRunnerRealRunReadinessReviewCompletesPrompt:                  promptRunnerAudit.PromptRunnerRealRunReadinessReviewCompletesPrompt,
			PromptRunnerRealRunReadinessReviewDispatchesClientResponse:         promptRunnerAudit.PromptRunnerRealRunReadinessReviewDispatchesClientResponse,
			EmitsPromptRunnerRealRunReadinessReviewContent:                     promptRunnerAudit.EmitsPromptRunnerRealRunReadinessReviewContent,
			PromptRunnerRealRunActivationRehearsalGateReady:                    promptRunnerAudit.PromptRunnerRealRunActivationRehearsalGateReady,
			PromptRunnerRealRunActivationRehearsalGateSkeleton:                 promptRunnerAudit.PromptRunnerRealRunActivationRehearsalGateSkeleton,
			PromptRunnerRealRunActivationRehearsalGateAllowed:                  promptRunnerAudit.PromptRunnerRealRunActivationRehearsalGateAllowed,
			PromptRunnerRealRunActivationRehearsalGateMethodCallable:           promptRunnerAudit.PromptRunnerRealRunActivationRehearsalGateMethodCallable,
			PromptRunnerRealRunActivationRehearsalGateEvaluatesReadinessReview: promptRunnerAudit.PromptRunnerRealRunActivationRehearsalGateEvaluatesReadinessReview,
			PromptRunnerRealRunActivationRehearsalGateReadinessReviewReady:     promptRunnerAudit.PromptRunnerRealRunActivationRehearsalGateReadinessReviewReady,
			PromptRunnerRealRunActivationRehearsalGateSwitchEnabled:            promptRunnerAudit.PromptRunnerRealRunActivationRehearsalGateSwitchEnabled,
			PromptRunnerRealRunActivationRehearsalGateKillSwitchDisengaged:     promptRunnerAudit.PromptRunnerRealRunActivationRehearsalGateKillSwitchDisengaged,
			PromptRunnerRealRunActivationRehearsalGateRollbackPlanReady:        promptRunnerAudit.PromptRunnerRealRunActivationRehearsalGateRollbackPlanReady,
			PromptRunnerRealRunActivationRehearsalGateOperatorConfirmation:     promptRunnerAudit.PromptRunnerRealRunActivationRehearsalGateOperatorConfirmation,
			PromptRunnerRealRunActivationRehearsalGateTestGateReady:            promptRunnerAudit.PromptRunnerRealRunActivationRehearsalGateTestGateReady,
			PromptRunnerRealRunActivationRehearsalGateRegressionGateReady:      promptRunnerAudit.PromptRunnerRealRunActivationRehearsalGateRegressionGateReady,
			PromptRunnerRealRunActivationRehearsalGateRemoteEndpointClosed:     promptRunnerAudit.PromptRunnerRealRunActivationRehearsalGateRemoteEndpointClosed,
			PromptRunnerRealRunActivationRehearsalGateNoStorePolicyReady:       promptRunnerAudit.PromptRunnerRealRunActivationRehearsalGateNoStorePolicyReady,
			PromptRunnerRealRunActivationRehearsalGateBlockedReasonCount:       promptRunnerAudit.PromptRunnerRealRunActivationRehearsalGateBlockedReasonCount,
			PromptRunnerRealRunActivationRehearsalGateCheckCount:               promptRunnerAudit.PromptRunnerRealRunActivationRehearsalGateCheckCount,
			PromptRunnerRealRunActivationRehearsalGateSummaryCount:             promptRunnerAudit.PromptRunnerRealRunActivationRehearsalGateSummaryCount,
			PromptRunnerRealRunActivationRehearsalGateStartsRunner:             promptRunnerAudit.PromptRunnerRealRunActivationRehearsalGateStartsRunner,
			PromptRunnerRealRunActivationRehearsalGatePassesControl:            promptRunnerAudit.PromptRunnerRealRunActivationRehearsalGatePassesControl,
			PromptRunnerRealRunActivationRehearsalGateCallsModelRunner:         promptRunnerAudit.PromptRunnerRealRunActivationRehearsalGateCallsModelRunner,
			PromptRunnerRealRunActivationRehearsalGateCallsToolRunner:          promptRunnerAudit.PromptRunnerRealRunActivationRehearsalGateCallsToolRunner,
			PromptRunnerRealRunActivationRehearsalGateStartsModelRunner:        promptRunnerAudit.PromptRunnerRealRunActivationRehearsalGateStartsModelRunner,
			PromptRunnerRealRunActivationRehearsalGateStartsToolRunner:         promptRunnerAudit.PromptRunnerRealRunActivationRehearsalGateStartsToolRunner,
			PromptRunnerRealRunActivationRehearsalGateFlushesPendingResponse:   promptRunnerAudit.PromptRunnerRealRunActivationRehearsalGateFlushesPendingResponse,
			PromptRunnerRealRunActivationRehearsalGateCompletesPrompt:          promptRunnerAudit.PromptRunnerRealRunActivationRehearsalGateCompletesPrompt,
			PromptRunnerRealRunActivationRehearsalGateDispatchesClientResponse: promptRunnerAudit.PromptRunnerRealRunActivationRehearsalGateDispatchesClientResponse,
			EmitsPromptRunnerRealRunActivationRehearsalGateContent:             promptRunnerAudit.EmitsPromptRunnerRealRunActivationRehearsalGateContent,
			ToolStatusUpdateSkeleton:                                           boundary.ToolStatusUpdateSkeleton,
			UsageUpdateSkeleton:                                                boundary.UsageUpdateSkeleton,
			SessionInfoUpdateSkeleton:                                          boundary.SessionInfoUpdateSkeleton,
			ToolResultSummarySkeleton:                                          boundary.ToolResultSummarySkeleton,
			RawInputOutputBlocked:                                              boundary.RawInputOutputBlocked,
			ToolContentBlocked:                                                 boundary.ToolContentBlocked,
			AuditSummarySkeleton:                                               auditBoundary.AuditSummarySkeleton,
			AuditMethodRecorded:                                                auditBoundary.AuditMethodRecorded,
			AuditRunIDRecorded:                                                 auditBoundary.AuditRunIDRecorded,
			AuditToolKindRecorded:                                              auditBoundary.AuditToolKindRecorded,
			AuditDecisionRecorded:                                              auditBoundary.AuditDecisionRecorded,
			AuditStopReasonRecorded:                                            auditBoundary.AuditStopReasonRecorded,
			AuditCountsRecorded:                                                auditBoundary.AuditCountsRecorded,
			AuditErrorClassRecorded:                                            auditBoundary.AuditErrorClassRecorded,
			ConfirmationAskStateRecorded:                                       confirmBoundary.ConfirmationAskStateRecorded,
			ConfirmationSelectedStateRecorded:                                  confirmBoundary.ConfirmationSelectedStateRecorded,
			ConfirmationCancelledStateRecorded:                                 confirmBoundary.ConfirmationCancelledStateRecorded,
			LocalPolicyAuthoritative:                                           confirmBoundary.LocalPolicyAuthoritative,
			ExternalSelectedRequiresLocalConfirm:                               confirmBoundary.ExternalSelectedRequiresLocalConfirm,
			ConfirmationAuditLinked:                                            confirmBoundary.ConfirmationAuditLinked,
			Direction:                                                          "agent_to_client",
			ClientCallable:                                                     false,
			Redacted:                                                           true,
			SafeSummary:                                                        summary,
			SummaryItemCount:                                                   itemCount,
			ExecutesTools:                                                      false,
			WritesFiles:                                                        false,
			StoresPromptContent:                                                false,
			StoresMessageBody:                                                  false,
			StoresEventData:                                                    false,
			StoresAuditInput:                                                   auditBoundary.StoresAuditInput || confirmBoundary.StoresAuditInput,
			StoresRunnerInput:                                                  runnerBoundary.StoresRunnerInput || runnerConnector.StoresRunnerInput || executionHandoff.StoresRunnerInput || modelRunnerContract.StoresRunnerInput || toolRunnerContract.StoresRunnerInput || runnerEventStream.StoresRunnerInput || stopReasonMapping.StoresRunnerInput || finalResponseEnvelope.StoresRunnerInput || runnerExecutionDryRun.StoresRunnerInput || promptRunnerActivation.StoresRunnerInput || promptRunnerAudit.StoresRunnerInput,
			StoresModelInput:                                                   runnerConnector.StoresModelInput || executionHandoff.StoresModelInput || modelRunnerContract.StoresModelInput || runnerEventStream.StoresModelInput || stopReasonMapping.StoresModelInput || finalResponseEnvelope.StoresModelInput || runnerExecutionDryRun.StoresModelInput || promptRunnerActivation.StoresModelInput || promptRunnerAudit.StoresModelInput,
			StoresToolInput:                                                    runnerConnector.StoresToolInput || executionHandoff.StoresToolInput || toolRunnerContract.StoresToolInput || runnerEventStream.StoresToolInput || stopReasonMapping.StoresToolInput || finalResponseEnvelope.StoresToolInput || runnerExecutionDryRun.StoresToolInput || promptRunnerActivation.StoresToolInput || promptRunnerAudit.StoresToolInput,
			StoresAgentMessageContent:                                          messageBoundary.StoresAgentMessageContent,
			StoresEventMappingContent:                                          runnerBoundary.StoresEventMappingContent,
			StoresPermissionRequestPayload:                                     requestBoundary.StoresPermissionRequestPayload,
			StoresPermissionOptionNames:                                        requestBoundary.StoresPermissionOptionNames,
			StoresPermissionWirePayload:                                        permissionWire.StoresPermissionWirePayload,
			StoresPermissionWireResponse:                                       permissionWire.StoresPermissionWireResponse,
			StoresExecutionHandoffPayload:                                      executionHandoff.StoresExecutionHandoffPayload,
			StoresExecutionBudget:                                              executionHandoff.StoresExecutionBudget,
			StoresModelRunnerRequest:                                           modelRunnerContract.StoresModelRunnerRequest,
			StoresModelRunnerResponse:                                          modelRunnerContract.StoresModelRunnerResponse,
			StoresModelRunnerEventPayload:                                      modelRunnerContract.StoresModelRunnerEventPayload || runnerEventStream.StoresModelRunnerEventPayload || stopReasonMapping.StoresModelRunnerEventPayload || finalResponseEnvelope.StoresModelRunnerEventPayload || runnerExecutionDryRun.StoresModelRunnerEventPayload || promptRunnerActivation.StoresModelRunnerEventPayload || promptRunnerAudit.StoresModelRunnerEventPayload,
			StoresToolRunnerRequest:                                            toolRunnerContract.StoresToolRunnerRequest,
			StoresToolRunnerResponse:                                           toolRunnerContract.StoresToolRunnerResponse,
			StoresToolRunnerEventPayload:                                       toolRunnerContract.StoresToolRunnerEventPayload || runnerEventStream.StoresToolRunnerEventPayload || stopReasonMapping.StoresToolRunnerEventPayload || finalResponseEnvelope.StoresToolRunnerEventPayload || runnerExecutionDryRun.StoresToolRunnerEventPayload || promptRunnerActivation.StoresToolRunnerEventPayload || promptRunnerAudit.StoresToolRunnerEventPayload,
			StoresRunnerEventPayload:                                           runnerEventStream.StoresRunnerEventPayload || stopReasonMapping.StoresRunnerEventPayload || finalResponseEnvelope.StoresRunnerEventPayload || runnerExecutionDryRun.StoresRunnerEventPayload || promptRunnerActivation.StoresRunnerEventPayload || promptRunnerAudit.StoresRunnerEventPayload,
			StoresStopReasonPayload:                                            stopReasonMapping.StoresStopReasonPayload || finalResponseEnvelope.StoresStopReasonPayload || runnerExecutionDryRun.StoresStopReasonPayload || promptRunnerActivation.StoresStopReasonPayload || promptRunnerAudit.StoresStopReasonPayload,
			StoresFinalResponsePayload:                                         finalResponseEnvelope.StoresFinalResponsePayload || runnerExecutionDryRun.StoresFinalResponsePayload || promptRunnerActivation.StoresFinalResponsePayload || promptRunnerAudit.StoresFinalResponsePayload,
			StoresRunnerExecutionPayload:                                       runnerExecutionDryRun.StoresRunnerExecutionPayload || promptRunnerActivation.StoresRunnerExecutionPayload || promptRunnerAudit.StoresRunnerExecutionPayload,
			StoresPromptRunnerActivationPayload:                                promptRunnerActivation.StoresPromptRunnerActivationPayload || promptRunnerAudit.StoresPromptRunnerActivationPayload,
			StoresPromptRunnerActivationAuditPayload:                           promptRunnerAudit.StoresPromptRunnerActivationAuditPayload,
			StoresPromptRunnerActivationKillSwitchBindingPayload:               promptRunnerAudit.StoresPromptRunnerActivationKillSwitchBindingPayload,
			StoresPromptRunnerActivationReadinessMatrixPayload:                 promptRunnerAudit.StoresPromptRunnerActivationReadinessMatrixPayload,
			StoresPromptRunnerActivationDryRunUnlockPolicyPayload:              promptRunnerAudit.StoresPromptRunnerActivationDryRunUnlockPolicyPayload,
			StoresPromptRunnerActivationImplementationEntryPayload:             promptRunnerAudit.StoresPromptRunnerActivationImplementationEntryPayload,
			StoresPromptRunnerNoOpActivationHarnessPayload:                     promptRunnerAudit.StoresPromptRunnerNoOpActivationHarnessPayload,
			StoresPromptRunnerNoOpEventUpdateBridgePayload:                     promptRunnerAudit.StoresPromptRunnerNoOpEventUpdateBridgePayload,
			StoresPromptRunnerNoOpResponseFlushBridgePayload:                   promptRunnerAudit.StoresPromptRunnerNoOpResponseFlushBridgePayload,
			StoresPromptRunnerRealRunReadinessReviewPayload:                    promptRunnerAudit.StoresPromptRunnerRealRunReadinessReviewPayload,
			StoresPromptRunnerRealRunActivationRehearsalGatePayload:            promptRunnerAudit.StoresPromptRunnerRealRunActivationRehearsalGatePayload,
			StoresCancelRequestPayload:                                         cancelBoundary.StoresCancelRequestPayload,
			StoresToolOutput:                                                   false,
			StoresRawInput:                                                     boundary.StoresRawInput,
			StoresRawOutput:                                                    boundary.StoresRawOutput,
			StoresUsageCost:                                                    boundary.StoresUsageCost,
			StoresDiffContent:                                                  false,
			StoresFileContent:                                                  false,
			StoresStdoutStderr:                                                 false,
		},
	}
}

func sanitizeUpdateIdentifier(value string) string {
	safe := sanitizeStatusText(value)
	runes := []rune(safe)
	if len(runes) > maxUpdateIDRunes {
		safe = string(runes[:maxUpdateIDRunes])
	}
	return safe
}

func sanitizeUpdateTitle(value string) string {
	safe := sanitizeStatusText(value)
	runes := []rune(safe)
	if len(runes) > maxUpdateTitleRunes {
		safe = string(runes[:maxUpdateTitleRunes]) + "..."
	}
	return safe
}

func sanitizeUpdateTimestamp(value string) (string, error) {
	safe := strings.TrimSpace(value)
	if safe == "" {
		return "", nil
	}
	if _, err := time.Parse(time.RFC3339, safe); err != nil {
		return "", errors.New("updatedAt must be RFC3339")
	}
	return safe, nil
}

func isValidToolCallStatus(status string) bool {
	switch status {
	case ToolCallStatusPending, ToolCallStatusInProgress, ToolCallStatusCompleted, ToolCallStatusFailed:
		return true
	default:
		return false
	}
}

func sanitizePlanEntry(entry PlanEntry) (PlanEntry, error) {
	content := sanitizeStatusText(entry.Content)
	if content == "" {
		return PlanEntry{}, errors.New("plan entry content is required")
	}
	priority := strings.TrimSpace(entry.Priority)
	if !isValidPlanEntryPriority(priority) {
		return PlanEntry{}, errors.New("plan entry priority is invalid")
	}
	status := strings.TrimSpace(entry.Status)
	if !isValidPlanEntryStatus(status) {
		return PlanEntry{}, errors.New("plan entry status is invalid")
	}
	return PlanEntry{
		Content:  content,
		Priority: priority,
		Status:   status,
	}, nil
}

func sanitizeStatusText(text string) string {
	safe := strings.Join(strings.Fields(text), " ")
	for _, redactor := range sensitiveTextRedactors {
		safe = redactor.pattern.ReplaceAllString(safe, redactor.replacement)
	}
	runes := []rune(safe)
	if len(runes) > maxPlanEntryContentRunes {
		safe = string(runes[:maxPlanEntryContentRunes]) + "..."
	}
	return safe
}

func isValidPlanEntryPriority(priority string) bool {
	switch priority {
	case PlanEntryPriorityHigh, PlanEntryPriorityMedium, PlanEntryPriorityLow:
		return true
	default:
		return false
	}
}

func isValidPlanEntryStatus(status string) bool {
	switch status {
	case PlanEntryStatusPending, PlanEntryStatusInProgress, PlanEntryStatusCompleted:
		return true
	default:
		return false
	}
}
