package acp

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestACPUpdateEmitterBuildsRedactedToolAndUsageNotifications(t *testing.T) {
	srv := NewServer("test")
	sessionID := createSessionForTest(t, srv)

	toolCall, err := srv.NewToolCallNotification(sessionID, ACPToolStatusUpdate{
		ToolCallID: "tool-1",
		ToolName:   "bash",
		Title:      "Run local command token=demo-secret sk-testsecret123456789",
		Status:     ToolCallStatusPending,
	})
	if err != nil {
		t.Fatalf("NewToolCallNotification: %v", err)
	}
	if toolCall.Method != MethodSessionUpdate || toolCall.Params.SessionID != sessionID {
		t.Fatalf("unexpected tool call notification: %#v", toolCall)
	}
	if toolCall.Params.Update.SessionUpdate != SessionUpdateToolCall ||
		toolCall.Params.Update.ToolCallID != "tool-1" ||
		toolCall.Params.Update.Kind != ToolKindExecute ||
		toolCall.Params.Update.Status != ToolCallStatusPending {
		t.Fatalf("unexpected tool call update payload: %#v", toolCall.Params.Update)
	}
	if strings.Contains(toolCall.Params.Update.Title, "demo-secret") || strings.Contains(toolCall.Params.Update.Title, "sk-testsecret") {
		t.Fatalf("tool update title leaked sensitive text: %q", toolCall.Params.Update.Title)
	}
	toolMeta := toolCall.Params.Meta["alaric.local"]
	if toolMeta.Mode != "tool_status_update_skeleton" ||
		toolMeta.UpdateEmitterMode != "non_executing_update_emitter" ||
		toolMeta.AuditSinkMode != "non_executing_audit_sink" ||
		toolMeta.ConfirmationBrokerMode != "non_executing_confirmation_broker" ||
		!toolMeta.ToolStatusUpdateSkeleton ||
		!toolMeta.UsageUpdateSkeleton ||
		!toolMeta.SessionInfoUpdateSkeleton ||
		!toolMeta.ToolResultSummarySkeleton ||
		!toolMeta.RawInputOutputBlocked ||
		!toolMeta.ToolContentBlocked ||
		!toolMeta.AuditSummarySkeleton ||
		!toolMeta.AuditMethodRecorded ||
		!toolMeta.AuditRunIDRecorded ||
		!toolMeta.AuditToolKindRecorded ||
		!toolMeta.AuditDecisionRecorded ||
		!toolMeta.AuditStopReasonRecorded ||
		!toolMeta.AuditCountsRecorded ||
		!toolMeta.AuditErrorClassRecorded ||
		!toolMeta.ConfirmationAskStateRecorded ||
		!toolMeta.ConfirmationSelectedStateRecorded ||
		!toolMeta.ConfirmationCancelledStateRecorded ||
		!toolMeta.LocalPolicyAuthoritative ||
		!toolMeta.ExternalSelectedRequiresLocalConfirm ||
		!toolMeta.ConfirmationAuditLinked ||
		toolMeta.ClientCallable ||
		!toolMeta.Redacted ||
		toolMeta.ExecutesTools ||
		toolMeta.WritesFiles ||
		toolMeta.StoresPromptContent ||
		toolMeta.StoresMessageBody ||
		toolMeta.StoresEventData ||
		toolMeta.StoresAuditInput ||
		toolMeta.StoresToolOutput ||
		toolMeta.StoresRawInput ||
		toolMeta.StoresRawOutput ||
		toolMeta.StoresUsageCost ||
		toolMeta.StoresDiffContent ||
		toolMeta.StoresFileContent ||
		toolMeta.StoresStdoutStderr {
		t.Fatalf("unexpected tool update meta: %#v", toolMeta)
	}

	statusUpdate, err := srv.NewToolCallStatusUpdateNotification(sessionID, ACPToolStatusUpdate{
		ToolCallID: "tool-1",
		ToolName:   "bash",
		Title:      "Local command blocked",
		Status:     ToolCallStatusFailed,
	})
	if err != nil {
		t.Fatalf("NewToolCallStatusUpdateNotification: %v", err)
	}
	if statusUpdate.Params.Update.SessionUpdate != SessionUpdateToolCallUpdate ||
		statusUpdate.Params.Update.ToolCallID != "tool-1" ||
		statusUpdate.Params.Update.Kind != ToolKindExecute ||
		statusUpdate.Params.Update.Status != ToolCallStatusFailed {
		t.Fatalf("unexpected tool status update payload: %#v", statusUpdate.Params.Update)
	}

	usageUpdate, err := srv.NewUsageUpdateNotification(sessionID, ACPUsageUpdate{Used: 42, Size: 128})
	if err != nil {
		t.Fatalf("NewUsageUpdateNotification: %v", err)
	}
	if usageUpdate.Params.Update.SessionUpdate != SessionUpdateUsage ||
		usageUpdate.Params.Update.Used != 42 ||
		usageUpdate.Params.Update.Size != 128 {
		t.Fatalf("unexpected usage update payload: %#v", usageUpdate.Params.Update)
	}
	usageMeta := usageUpdate.Params.Meta["alaric.local"]
	if usageMeta.Mode != "usage_update_skeleton" ||
		usageMeta.AuditSinkMode != "non_executing_audit_sink" ||
		usageMeta.ConfirmationBrokerMode != "non_executing_confirmation_broker" ||
		!usageMeta.Redacted ||
		!usageMeta.RawInputOutputBlocked ||
		!usageMeta.ToolContentBlocked ||
		!usageMeta.SessionInfoUpdateSkeleton ||
		!usageMeta.ToolResultSummarySkeleton ||
		!usageMeta.AuditSummarySkeleton ||
		!usageMeta.ConfirmationAskStateRecorded ||
		!usageMeta.ConfirmationSelectedStateRecorded ||
		!usageMeta.ConfirmationCancelledStateRecorded ||
		!usageMeta.LocalPolicyAuthoritative ||
		!usageMeta.ExternalSelectedRequiresLocalConfirm ||
		!usageMeta.ConfirmationAuditLinked ||
		usageMeta.StoresUsageCost ||
		usageMeta.ExecutesTools ||
		usageMeta.WritesFiles {
		t.Fatalf("unexpected usage update meta: %#v", usageMeta)
	}

	sessionInfo, err := srv.NewSessionInfoUpdateNotification(sessionID, ACPSessionInfoUpdate{
		Title:     "Local session token=demo-secret sk-testsecret123456789",
		UpdatedAt: "2026-06-29T12:00:00Z",
	})
	if err != nil {
		t.Fatalf("NewSessionInfoUpdateNotification: %v", err)
	}
	if sessionInfo.Params.Update.SessionUpdate != SessionUpdateSessionInfo ||
		sessionInfo.Params.Update.UpdatedAt != "2026-06-29T12:00:00Z" ||
		strings.Contains(sessionInfo.Params.Update.Title, "demo-secret") ||
		strings.Contains(sessionInfo.Params.Update.Title, "sk-testsecret") {
		t.Fatalf("unexpected session info update payload: %#v", sessionInfo.Params.Update)
	}
	sessionInfoMeta := sessionInfo.Params.Meta["alaric.local"]
	if sessionInfoMeta.Mode != "session_info_update_skeleton" ||
		!sessionInfoMeta.SessionInfoUpdateSkeleton ||
		!sessionInfoMeta.ToolResultSummarySkeleton ||
		!sessionInfoMeta.RawInputOutputBlocked ||
		!sessionInfoMeta.ToolContentBlocked ||
		sessionInfoMeta.ClientCallable ||
		sessionInfoMeta.StoresToolOutput ||
		sessionInfoMeta.StoresRawInput ||
		sessionInfoMeta.StoresRawOutput ||
		sessionInfoMeta.StoresUsageCost ||
		sessionInfoMeta.ExecutesTools ||
		sessionInfoMeta.WritesFiles {
		t.Fatalf("unexpected session info meta: %#v", sessionInfoMeta)
	}

	resultSummary, err := srv.NewToolResultSummaryUpdateNotification(sessionID, ACPToolResultSummaryUpdate{
		ToolCallID: "tool-1",
		ToolName:   "bash",
		Title:      "Local command summary",
		Status:     ToolCallStatusCompleted,
		Summary:    "Result token=demo-secret sk-testsecret123456789 summarized safely",
		ItemCount:  3,
	})
	if err != nil {
		t.Fatalf("NewToolResultSummaryUpdateNotification: %v", err)
	}
	if resultSummary.Params.Update.SessionUpdate != SessionUpdateToolCallUpdate ||
		resultSummary.Params.Update.ToolCallID != "tool-1" ||
		resultSummary.Params.Update.Kind != ToolKindExecute ||
		resultSummary.Params.Update.Status != ToolCallStatusCompleted {
		t.Fatalf("unexpected tool result summary payload: %#v", resultSummary.Params.Update)
	}
	resultMeta := resultSummary.Params.Meta["alaric.local"]
	if resultMeta.Mode != "tool_result_summary_skeleton" ||
		resultMeta.SafeSummary == "" ||
		strings.Contains(resultMeta.SafeSummary, "demo-secret") ||
		strings.Contains(resultMeta.SafeSummary, "sk-testsecret") ||
		resultMeta.SummaryItemCount != 3 ||
		!resultMeta.ToolResultSummarySkeleton ||
		!resultMeta.ToolContentBlocked ||
		resultMeta.ClientCallable ||
		resultMeta.StoresToolOutput ||
		resultMeta.StoresRawInput ||
		resultMeta.StoresRawOutput ||
		resultMeta.StoresUsageCost ||
		resultMeta.ExecutesTools ||
		resultMeta.WritesFiles {
		t.Fatalf("unexpected tool result summary meta: %#v", resultMeta)
	}

	data, err := json.Marshal([]SessionUpdateNotification{toolCall, statusUpdate, usageUpdate, sessionInfo, resultSummary})
	if err != nil {
		t.Fatalf("marshal updates: %v", err)
	}
	body := string(data)
	for _, forbidden := range []string{"demo-secret", "sk-testsecret", `"rawInput"`, `"rawOutput"`, `"content"`, `"cost"`} {
		if strings.Contains(body, forbidden) {
			t.Fatalf("update notifications leaked forbidden field/value %q: %s", forbidden, body)
		}
	}
}

func TestACPAgentMessageRedactorBuildsSafeChunkNotification(t *testing.T) {
	srv := NewServer("test")
	sessionID := createSessionForTest(t, srv)

	report, err := NewACPAgentMessageRedactor().Redact(ACPAgentMessageChunkUpdate{
		MessageID: "message-1",
		Content:   "Agent response with token=demo-secret sk-testsecret123456789 and raw output body",
	})
	if err != nil {
		t.Fatalf("Redact: %v", err)
	}
	if report.Mode != "non_executing_agent_message_redaction" ||
		report.MessageID != "message-1" ||
		report.Readiness != "redacted_ready" ||
		!report.Ready ||
		report.SafeSummary == "" ||
		report.ContentBlockType != "text" ||
		report.InputRuneCount == 0 ||
		len(report.BlockedReasons) != 3 ||
		!report.AgentMessageChunkSkeleton ||
		!report.AgentMessageContentBlocked ||
		!report.AgentMessageForbiddenContentGate ||
		report.AgentMessageRedactedChunkCount != 1 ||
		!report.EmitsAgentMessageSummary ||
		report.EmitsAgentMessageContent ||
		!report.Redacted {
		t.Fatalf("unexpected redaction report: %#v", report)
	}
	blockedReasons := strings.Join(report.BlockedReasons, ",")
	for _, reason := range []string{
		"full_agent_message_content_blocked",
		"message_body_storage_disabled",
		"raw_output_storage_disabled",
	} {
		if !strings.Contains(blockedReasons, reason) {
			t.Fatalf("agent message report missing blocked reason %q: %#v", reason, report.BlockedReasons)
		}
	}
	if report.ExecutesPrompt || report.ExecutesTools || report.WritesFiles ||
		report.StoresPromptContent || report.StoresMessageBody || report.StoresAgentMessageContent ||
		report.StoresEventData || report.StoresAuditInput || report.StoresToolOutput ||
		report.StoresRawInput || report.StoresRawOutput || report.StoresUsageCost ||
		report.StoresDiffContent || report.StoresFileContent || report.StoresStdoutStderr {
		t.Fatalf("agent message report must stay non-executing and non-storing: %#v", report)
	}

	notification, err := srv.NewAgentMessageChunkNotification(sessionID, ACPAgentMessageChunkUpdate{
		MessageID: "message-1",
		Content:   "Agent response with token=demo-secret sk-testsecret123456789 and raw output body",
	})
	if err != nil {
		t.Fatalf("NewAgentMessageChunkNotification: %v", err)
	}
	if notification.Method != MethodSessionUpdate ||
		notification.Params.SessionID != sessionID ||
		notification.Params.Update.SessionUpdate != SessionUpdateAgentMessage ||
		notification.Params.Update.MessageID != "message-1" ||
		notification.Params.Update.Content == nil ||
		notification.Params.Update.Content.Type != "text" ||
		!strings.Contains(notification.Params.Update.Content.Text, "agent message chunk redacted") {
		t.Fatalf("unexpected agent message notification: %#v", notification)
	}
	if strings.Contains(notification.Params.Update.Content.Text, "demo-secret") ||
		strings.Contains(notification.Params.Update.Content.Text, "sk-testsecret") ||
		strings.Contains(notification.Params.Update.Content.Text, "raw output body") {
		t.Fatalf("agent message content leaked raw text: %#v", notification.Params.Update.Content)
	}
	meta := notification.Params.Meta["alaric.local"]
	if meta.Mode != "agent_message_redaction_skeleton" ||
		meta.AgentMessageStreamMode != "non_executing_agent_message_redaction" ||
		!meta.AgentMessageStreamReady ||
		!meta.AgentMessageChunkSkeleton ||
		!meta.AgentMessageContentBlocked ||
		!meta.AgentMessageForbiddenContentGate ||
		meta.AgentMessageBlockedReasonCount != 3 ||
		meta.AgentMessageRedactedChunkCount != 1 ||
		meta.EmitsAgentMessageContent ||
		meta.SafeSummary != notification.Params.Update.Content.Text ||
		meta.SummaryItemCount != 1 ||
		!meta.Redacted ||
		meta.ClientCallable ||
		meta.ExecutesTools ||
		meta.WritesFiles ||
		meta.StoresPromptContent ||
		meta.StoresMessageBody ||
		meta.StoresAgentMessageContent ||
		meta.StoresEventData ||
		meta.StoresAuditInput ||
		meta.StoresToolOutput ||
		meta.StoresRawInput ||
		meta.StoresRawOutput ||
		meta.StoresUsageCost ||
		meta.StoresDiffContent ||
		meta.StoresFileContent ||
		meta.StoresStdoutStderr {
		t.Fatalf("unexpected agent message meta: %#v", meta)
	}

	data, err := json.Marshal(notification)
	if err != nil {
		t.Fatalf("marshal agent message notification: %v", err)
	}
	body := string(data)
	for _, forbidden := range []string{"demo-secret", "sk-testsecret", "raw output body", `"rawInput"`, `"rawOutput"`, `"toolOutput"`, `"cost"`} {
		if strings.Contains(body, forbidden) {
			t.Fatalf("agent message notification leaked forbidden field/value %q: %s", forbidden, body)
		}
	}
	if _, err := srv.NewAgentMessageChunkNotification("missing-session", ACPAgentMessageChunkUpdate{Content: "hello"}); err == nil {
		t.Fatal("expected unknown session error")
	}
	if _, err := NewACPAgentMessageRedactor().Redact(ACPAgentMessageChunkUpdate{Content: "   "}); err == nil {
		t.Fatal("expected empty agent message content error")
	}
}

func TestACPContentMappingGateBuildsSafeDiffAndTerminalSummaries(t *testing.T) {
	srv := NewServer("test")
	sessionID := createSessionForTest(t, srv)

	diffReport, err := NewACPContentMappingGate().Evaluate(ACPContentMappingUpdate{
		ToolCallID: "tool-1",
		Kind:       ACPContentMappingDiff,
		OldText:    "old secret token=demo-secret\nold file body",
		NewText:    "new secret sk-testsecret123456789\nnew file body",
	})
	if err != nil {
		t.Fatalf("Evaluate diff: %v", err)
	}
	if diffReport.Mode != "non_executing_content_mapping_gate" ||
		diffReport.ToolCallID != "tool-1" ||
		diffReport.ContentKind != string(ACPContentMappingDiff) ||
		diffReport.Readiness != "redacted_ready" ||
		!diffReport.Ready ||
		!strings.Contains(diffReport.SafeSummary, "diff content blocked") ||
		diffReport.OldLineCount != 2 ||
		diffReport.NewLineCount != 2 ||
		len(diffReport.BlockedReasons) != 3 ||
		!diffReport.DiffTerminalMappingReady ||
		!diffReport.DiffContentMappingSkeleton ||
		!diffReport.TerminalContentMappingSkeleton ||
		!diffReport.DiffContentBlocked ||
		!diffReport.TerminalContentBlocked ||
		!diffReport.ContentMappingForbiddenContentGate ||
		diffReport.ContentMappingSummaryCount != 1 ||
		diffReport.EmitsDiffContent ||
		diffReport.EmitsTerminalContent ||
		!diffReport.Redacted {
		t.Fatalf("unexpected diff mapping report: %#v", diffReport)
	}
	diffReasons := strings.Join(diffReport.BlockedReasons, ",")
	for _, reason := range []string{
		"full_diff_content_blocked",
		"file_content_storage_disabled",
		"raw_output_storage_disabled",
	} {
		if !strings.Contains(diffReasons, reason) {
			t.Fatalf("diff mapping report missing blocked reason %q: %#v", reason, diffReport.BlockedReasons)
		}
	}

	terminalReport, err := NewACPContentMappingGate().Evaluate(ACPContentMappingUpdate{
		ToolCallID: "tool-2",
		Kind:       ACPContentMappingTerminal,
		Output:     "stdout token=demo-secret\nstderr sk-testsecret123456789\nterminal body",
	})
	if err != nil {
		t.Fatalf("Evaluate terminal: %v", err)
	}
	if terminalReport.ContentKind != string(ACPContentMappingTerminal) ||
		!strings.Contains(terminalReport.SafeSummary, "terminal content blocked") ||
		terminalReport.TerminalLineCount != 3 ||
		len(terminalReport.BlockedReasons) != 3 ||
		!terminalReport.TerminalContentBlocked ||
		terminalReport.EmitsDiffContent ||
		terminalReport.EmitsTerminalContent ||
		terminalReport.StoresStdoutStderr {
		t.Fatalf("unexpected terminal mapping report: %#v", terminalReport)
	}
	terminalReasons := strings.Join(terminalReport.BlockedReasons, ",")
	for _, reason := range []string{
		"terminal_content_blocked",
		"stdout_stderr_storage_disabled",
		"raw_output_storage_disabled",
	} {
		if !strings.Contains(terminalReasons, reason) {
			t.Fatalf("terminal mapping report missing blocked reason %q: %#v", reason, terminalReport.BlockedReasons)
		}
	}

	notification, err := srv.NewToolContentMappingNotification(sessionID, ACPContentMappingUpdate{
		ToolCallID: "tool-1",
		ToolName:   "bash",
		Title:      "Diff summary token=demo-secret sk-testsecret123456789",
		Status:     ToolCallStatusCompleted,
		Kind:       ACPContentMappingDiff,
		OldText:    "old secret token=demo-secret\nold file body",
		NewText:    "new secret sk-testsecret123456789\nnew file body",
	})
	if err != nil {
		t.Fatalf("NewToolContentMappingNotification: %v", err)
	}
	if notification.Method != MethodSessionUpdate ||
		notification.Params.SessionID != sessionID ||
		notification.Params.Update.SessionUpdate != SessionUpdateToolCallUpdate ||
		notification.Params.Update.ToolCallID != "tool-1" ||
		notification.Params.Update.Kind != ToolKindExecute ||
		notification.Params.Update.Status != ToolCallStatusCompleted ||
		notification.Params.Update.Content != nil {
		t.Fatalf("unexpected content mapping notification: %#v", notification)
	}
	if strings.Contains(notification.Params.Update.Title, "demo-secret") ||
		strings.Contains(notification.Params.Update.Title, "sk-testsecret") {
		t.Fatalf("content mapping title leaked sensitive text: %#v", notification.Params.Update)
	}
	meta := notification.Params.Meta["alaric.local"]
	if meta.Mode != "content_mapping_summary_skeleton" ||
		meta.ContentMappingMode != "non_executing_content_mapping_gate" ||
		!meta.DiffTerminalMappingReady ||
		!meta.DiffContentMappingSkeleton ||
		!meta.TerminalContentMappingSkeleton ||
		!meta.DiffContentBlocked ||
		!meta.TerminalContentBlocked ||
		!meta.ContentMappingForbiddenContentGate ||
		meta.ContentMappingBlockedReasonCount != 3 ||
		meta.ContentMappingSummaryCount != 1 ||
		meta.EmitsDiffContent ||
		meta.EmitsTerminalContent ||
		meta.SafeSummary == "" ||
		!strings.Contains(meta.SafeSummary, "diff content blocked") ||
		meta.SummaryItemCount != 1 ||
		!meta.Redacted ||
		meta.ClientCallable ||
		meta.ExecutesTools ||
		meta.WritesFiles ||
		meta.StoresPromptContent ||
		meta.StoresMessageBody ||
		meta.StoresAgentMessageContent ||
		meta.StoresEventData ||
		meta.StoresAuditInput ||
		meta.StoresToolOutput ||
		meta.StoresRawInput ||
		meta.StoresRawOutput ||
		meta.StoresUsageCost ||
		meta.StoresDiffContent ||
		meta.StoresFileContent ||
		meta.StoresStdoutStderr {
		t.Fatalf("unexpected content mapping meta: %#v", meta)
	}
	data, err := json.Marshal(notification)
	if err != nil {
		t.Fatalf("marshal content mapping notification: %v", err)
	}
	body := string(data)
	for _, forbidden := range []string{"demo-secret", "sk-testsecret", "old file body", "new file body", `"rawInput"`, `"rawOutput"`, `"toolOutput"`, `"cost"`} {
		if strings.Contains(body, forbidden) {
			t.Fatalf("content mapping notification leaked forbidden field/value %q: %s", forbidden, body)
		}
	}
	if _, err := srv.NewToolContentMappingNotification("missing-session", ACPContentMappingUpdate{ToolCallID: "tool-1", Status: ToolCallStatusCompleted, Kind: ACPContentMappingDiff, OldText: "a", NewText: "b"}); err == nil {
		t.Fatal("expected unknown session error")
	}
	if _, err := NewACPContentMappingGate().Evaluate(ACPContentMappingUpdate{Kind: "unknown", OldText: "a"}); err == nil {
		t.Fatal("expected invalid content mapping kind error")
	}
	if _, err := NewACPContentMappingGate().Evaluate(ACPContentMappingUpdate{Kind: ACPContentMappingDiff}); err == nil {
		t.Fatal("expected missing diff content error")
	}
	if _, err := NewACPContentMappingGate().Evaluate(ACPContentMappingUpdate{Kind: ACPContentMappingTerminal}); err == nil {
		t.Fatal("expected missing terminal output error")
	}
}

func TestACPUpdateEmitterRejectsUnsafeOrInvalidUpdates(t *testing.T) {
	srv := NewServer("test")
	sessionID := createSessionForTest(t, srv)
	if _, err := srv.NewToolCallNotification("missing-session", ACPToolStatusUpdate{
		ToolCallID: "tool-1",
		ToolName:   "bash",
		Status:     ToolCallStatusPending,
	}); err == nil {
		t.Fatal("expected unknown session error")
	}
	if _, err := srv.NewToolCallNotification(sessionID, ACPToolStatusUpdate{
		ToolName: "bash",
		Status:   ToolCallStatusPending,
	}); err == nil {
		t.Fatal("expected missing toolCallId error")
	}
	if _, err := srv.NewToolCallNotification(sessionID, ACPToolStatusUpdate{
		ToolCallID: "tool-1",
		ToolName:   "bash",
		Status:     "running",
	}); err == nil {
		t.Fatal("expected invalid status error")
	}
	if _, err := srv.NewUsageUpdateNotification(sessionID, ACPUsageUpdate{Used: 9, Size: 8}); err == nil {
		t.Fatal("expected invalid usage size error")
	}
	if _, err := srv.NewUsageUpdateNotification(sessionID, ACPUsageUpdate{}); err == nil {
		t.Fatal("expected missing usage size error")
	}
	if _, err := srv.NewSessionInfoUpdateNotification("missing-session", ACPSessionInfoUpdate{Title: "Local session"}); err == nil {
		t.Fatal("expected unknown session error for session info")
	}
	if _, err := srv.NewSessionInfoUpdateNotification(sessionID, ACPSessionInfoUpdate{}); err == nil {
		t.Fatal("expected missing session info field error")
	}
	if _, err := srv.NewSessionInfoUpdateNotification(sessionID, ACPSessionInfoUpdate{UpdatedAt: "not-rfc3339"}); err == nil {
		t.Fatal("expected invalid updatedAt error")
	}
	if _, err := srv.NewToolResultSummaryUpdateNotification("missing-session", ACPToolResultSummaryUpdate{
		ToolCallID: "tool-1",
		ToolName:   "bash",
		Status:     ToolCallStatusCompleted,
		Summary:    "safe",
	}); err == nil {
		t.Fatal("expected unknown session error for tool result summary")
	}
	if _, err := srv.NewToolResultSummaryUpdateNotification(sessionID, ACPToolResultSummaryUpdate{
		ToolCallID: "tool-1",
		ToolName:   "bash",
		Status:     ToolCallStatusCompleted,
	}); err == nil {
		t.Fatal("expected missing tool result summary error")
	}
	if _, err := srv.NewToolResultSummaryUpdateNotification(sessionID, ACPToolResultSummaryUpdate{
		ToolCallID: "tool-1",
		ToolName:   "bash",
		Status:     ToolCallStatusCompleted,
		Summary:    "safe",
		ItemCount:  -1,
	}); err == nil {
		t.Fatal("expected negative item count error")
	}
}

func TestNewPlanUpdateNotificationBuildsSanitizedAgentToClientNotification(t *testing.T) {
	srv := NewServer("test")
	sessionID := createSessionForTest(t, srv)
	longContent := strings.Repeat("x", maxPlanEntryContentRunes+20)

	notification, err := srv.NewPlanUpdateNotification(sessionID, []PlanEntry{
		{
			Content:  "Check status token=demo-secret sk-testsecret123456789\nBearer abcdefghijk",
			Priority: PlanEntryPriorityMedium,
			Status:   PlanEntryStatusInProgress,
		},
		{
			Content:  longContent,
			Priority: PlanEntryPriorityLow,
			Status:   PlanEntryStatusPending,
		},
	})
	if err != nil {
		t.Fatalf("NewPlanUpdateNotification: %v", err)
	}
	if notification.JSONRPC != "2.0" || notification.Method != MethodSessionUpdate {
		t.Fatalf("unexpected notification envelope: %#v", notification)
	}
	if notification.Params.SessionID != sessionID {
		t.Fatalf("sessionId = %q, want %q", notification.Params.SessionID, sessionID)
	}
	if notification.Params.Update.SessionUpdate != SessionUpdatePlan {
		t.Fatalf("sessionUpdate = %q, want plan", notification.Params.Update.SessionUpdate)
	}
	if len(notification.Params.Update.Entries) != 2 {
		t.Fatalf("entries = %d, want 2", len(notification.Params.Update.Entries))
	}
	entry := notification.Params.Update.Entries[0]
	if strings.Contains(entry.Content, "demo-secret") ||
		strings.Contains(entry.Content, "sk-testsecret") ||
		strings.Contains(entry.Content, "abcdefghijk") {
		t.Fatalf("plan entry leaked sensitive text: %q", entry.Content)
	}
	if strings.Contains(entry.Content, "\n") || !strings.Contains(entry.Content, "[redacted]") {
		t.Fatalf("plan entry was not normalized and redacted: %q", entry.Content)
	}
	if got := len([]rune(notification.Params.Update.Entries[1].Content)); got != maxPlanEntryContentRunes+3 {
		t.Fatalf("bounded content length = %d, want %d", got, maxPlanEntryContentRunes+3)
	}
	local := notification.Params.Meta["alaric.local"]
	if local.Direction != "agent_to_client" || local.ClientCallable || !local.Redacted {
		t.Fatalf("unexpected session/update meta: %#v", local)
	}
	if local.StoresMessageBody || local.StoresToolOutput || local.StoresDiffContent || local.StoresFileContent || local.StoresStdoutStderr {
		t.Fatalf("session/update meta must keep sensitive storage disabled: %#v", local)
	}

	data, err := json.Marshal(notification)
	if err != nil {
		t.Fatalf("marshal notification: %v", err)
	}
	body := string(data)
	if strings.Contains(body, `"id"`) {
		t.Fatalf("session/update notification must not include JSON-RPC id: %s", body)
	}
	if strings.Contains(body, "demo-secret") || strings.Contains(body, "sk-testsecret") || strings.Contains(body, "abcdefghijk") {
		t.Fatalf("notification JSON leaked sensitive text: %s", body)
	}
}

func TestNewPlanUpdateNotificationRejectsUnknownSession(t *testing.T) {
	srv := NewServer("test")
	_, err := srv.NewPlanUpdateNotification("missing-session", []PlanEntry{{
		Content:  "Check local state",
		Priority: PlanEntryPriorityMedium,
		Status:   PlanEntryStatusPending,
	}})
	if err == nil {
		t.Fatal("expected unknown session error")
	}
}

func TestNewPlanUpdateNotificationRejectsInvalidPlanEntry(t *testing.T) {
	srv := NewServer("test")
	sessionID := createSessionForTest(t, srv)
	_, err := srv.NewPlanUpdateNotification(sessionID, []PlanEntry{{
		Content:  "Check local state",
		Priority: "urgent",
		Status:   PlanEntryStatusPending,
	}})
	if err == nil {
		t.Fatal("expected invalid priority error")
	}
}
