package acp

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestACPAuditSinkBuildsRedactedSummary(t *testing.T) {
	srv := NewServer("test")
	sessionID := createSessionForTest(t, srv)

	summary, err := srv.NewAuditSummary(ACPAuditEvent{
		Method:           MethodSessionPrompt,
		SessionID:        sessionID,
		AdapterRunID:     "alaric-acp-run-000001",
		ToolName:         "bash",
		Decision:         "deny",
		StopReason:       StopReasonRefusal,
		PlanUpdateCount:  1,
		ToolUpdateCount:  2,
		UsageUpdateCount: 1,
		ErrorClass:       "policy.deny token=demo-secret sk-testsecret123456789",
	})
	if err != nil {
		t.Fatalf("NewAuditSummary: %v", err)
	}
	if summary.Mode != "non_executing_audit_sink" ||
		summary.Method != MethodSessionPrompt ||
		summary.SessionID != sessionID ||
		summary.AdapterRunID != "alaric-acp-run-000001" ||
		summary.ToolKind != ToolKindExecute ||
		summary.Decision != "deny" ||
		summary.StopReason != StopReasonRefusal ||
		summary.PlanUpdateCount != 1 ||
		summary.ToolUpdateCount != 2 ||
		summary.UsageUpdateCount != 1 ||
		summary.TotalUpdateCount != 4 ||
		summary.ErrorClass == "" ||
		!summary.Redacted {
		t.Fatalf("unexpected audit summary: %#v", summary)
	}
	if summary.ExecutesPrompt || summary.ExecutesTools || summary.WritesFiles ||
		summary.StoresPromptContent || summary.StoresMessageBody || summary.StoresEventData ||
		summary.StoresAuditInput || summary.StoresToolOutput || summary.StoresRawInput ||
		summary.StoresRawOutput || summary.StoresUsageCost || summary.StoresDiffContent ||
		summary.StoresFileContent || summary.StoresStdoutStderr {
		t.Fatalf("audit summary must stay non-executing and non-storing: %#v", summary)
	}
	data, err := json.Marshal(summary)
	if err != nil {
		t.Fatalf("marshal audit summary: %v", err)
	}
	body := string(data)
	for _, forbidden := range []string{"demo-secret", "sk-testsecret", `"prompt"`, `"message"`, `"eventData"`, `"auditInput"`, `"rawInput"`, `"rawOutput"`, `"diff"`, `"fileContent"`, `"toolOutput"`, `"stdout"`, `"stderr"`, `"content"`, `"cost"`} {
		if strings.Contains(body, forbidden) {
			t.Fatalf("audit summary leaked forbidden field/value %q: %s", forbidden, body)
		}
	}
}

func TestACPAuditSinkRejectsUnsafeOrInvalidSummary(t *testing.T) {
	srv := NewServer("test")
	sessionID := createSessionForTest(t, srv)
	if _, err := srv.NewAuditSummary(ACPAuditEvent{SessionID: "missing-session", Method: MethodSessionPrompt}); err == nil {
		t.Fatal("expected unknown session error")
	}
	if _, err := NewACPAuditSink().Summarize(ACPAuditEvent{}); err == nil {
		t.Fatal("expected missing audit method error")
	}
	if _, err := NewACPAuditSink().Summarize(ACPAuditEvent{
		Method:          MethodSessionPrompt,
		SessionID:       sessionID,
		PlanUpdateCount: -1,
	}); err == nil {
		t.Fatal("expected negative count error")
	}
}

func TestACPConfirmationBrokerKeepsExternalSelectedNonExecuting(t *testing.T) {
	srv := NewServer("test")
	sessionID := createSessionForTest(t, srv)

	decision, err := srv.NewConfirmationDecision(ACPConfirmationRequest{
		Method:          MethodSessionRequestPermission,
		SessionID:       sessionID,
		AdapterRunID:    "alaric-acp-run-000001",
		ToolName:        "bash",
		Input:           "go test ./... token=demo-secret sk-testsecret123456789",
		ExternalOutcome: PermissionOutcomeSelected,
	})
	if err != nil {
		t.Fatalf("NewConfirmationDecision: %v", err)
	}
	if decision.Mode != "non_executing_confirmation_broker" ||
		decision.Method != MethodSessionRequestPermission ||
		decision.SessionID != sessionID ||
		decision.AdapterRunID != "alaric-acp-run-000001" ||
		decision.ToolKind != ToolKindExecute ||
		decision.ConfirmationState != ConfirmationStateSelected ||
		decision.LocalBehavior != "ask" ||
		decision.FinalBehavior != "ask" ||
		decision.ExternalOutcome != PermissionOutcomeSelected ||
		decision.StopReason != StopReasonRefusal ||
		decision.ErrorClass != "local_confirmation_required" ||
		!decision.LocalPermissionEngineChecked ||
		!decision.LocalPolicyAuthoritative ||
		!decision.LocalDenyPriority ||
		!decision.LocalConfirmationRequired ||
		!decision.ExternalSelectedRequiresLocalConfirm ||
		!decision.ExternalApprovalCannotBypassLocalPolicy ||
		decision.ExternalApprovalBypassesLocalPolicy ||
		decision.ClientPermissionRequestEnabled ||
		!decision.Redacted {
		t.Fatalf("unexpected confirmation decision: %#v", decision)
	}
	if decision.AuditSummary.Mode != "non_executing_audit_sink" ||
		decision.AuditSummary.Decision != "ask" ||
		decision.AuditSummary.StopReason != StopReasonRefusal ||
		decision.AuditSummary.ErrorClass != "local_confirmation_required" ||
		decision.AuditSummary.TotalUpdateCount != 0 {
		t.Fatalf("unexpected confirmation audit summary: %#v", decision.AuditSummary)
	}
	if decision.ExecutesPrompt || decision.ExecutesTools || decision.WritesFiles ||
		decision.StoresPromptContent || decision.StoresMessageBody || decision.StoresEventData ||
		decision.StoresAuditInput || decision.StoresToolOutput || decision.StoresRawInput ||
		decision.StoresRawOutput || decision.StoresUsageCost || decision.StoresDiffContent ||
		decision.StoresFileContent || decision.StoresStdoutStderr {
		t.Fatalf("confirmation decision must stay non-executing and non-storing: %#v", decision)
	}
	data, err := json.Marshal(decision)
	if err != nil {
		t.Fatalf("marshal confirmation decision: %v", err)
	}
	body := string(data)
	for _, forbidden := range []string{"demo-secret", "sk-testsecret", `"input"`, `"rawInput"`, `"rawOutput"`, `"auditInput"`, `"toolOutput"`, `"content"`, `"cost"`} {
		if strings.Contains(body, forbidden) {
			t.Fatalf("confirmation decision leaked forbidden field/value %q: %s", forbidden, body)
		}
	}
}

func TestACPConfirmationBrokerRecordsCancelledAsk(t *testing.T) {
	decision, err := NewACPConfirmationBroker(nil).Evaluate(ACPConfirmationRequest{
		Method:          MethodSessionRequestPermission,
		SessionID:       "session-1",
		AdapterRunID:    "alaric-acp-run-000001",
		ToolName:        "bash",
		Input:           "go test ./...",
		ExternalOutcome: PermissionOutcomeCancelled,
	})
	if err != nil {
		t.Fatalf("Evaluate: %v", err)
	}
	if decision.ConfirmationState != ConfirmationStateCancelled ||
		decision.LocalBehavior != "ask" ||
		decision.FinalBehavior != "deny" ||
		decision.StopReason != StopReasonCancelled ||
		decision.ErrorClass != "client_cancelled" ||
		!decision.ExternalCancelledDeniesPendingAsk ||
		decision.AuditSummary.StopReason != StopReasonCancelled ||
		decision.AuditSummary.Decision != "deny" ||
		decision.AuditSummary.ErrorClass != "client_cancelled" {
		t.Fatalf("unexpected cancelled confirmation decision: %#v", decision)
	}
}

func TestACPConfirmationBrokerKeepsLocalDenyAboveExternalSelected(t *testing.T) {
	decision, err := NewACPConfirmationBroker(nil).Evaluate(ACPConfirmationRequest{
		Method:          MethodSessionRequestPermission,
		SessionID:       "session-1",
		AdapterRunID:    "alaric-acp-run-000001",
		ToolName:        "bash",
		Input:           "rm -rf /",
		ExternalOutcome: PermissionOutcomeSelected,
	})
	if err != nil {
		t.Fatalf("Evaluate: %v", err)
	}
	if decision.ConfirmationState != ConfirmationStateSelected ||
		decision.LocalBehavior != "deny" ||
		decision.FinalBehavior != "deny" ||
		decision.ErrorClass != "local_policy_denied" ||
		!decision.LocalPolicyAuthoritative ||
		!decision.ExternalApprovalCannotBypassLocalPolicy ||
		decision.ExternalApprovalBypassesLocalPolicy ||
		decision.ExecutesTools ||
		decision.WritesFiles {
		t.Fatalf("external selected must not bypass local deny: %#v", decision)
	}
}

func TestACPConfirmationBrokerRejectsUnsafeOrInvalidDecision(t *testing.T) {
	srv := NewServer("test")
	if _, err := srv.NewConfirmationDecision(ACPConfirmationRequest{
		Method:    MethodSessionRequestPermission,
		SessionID: "missing-session",
		ToolName:  "bash",
	}); err == nil {
		t.Fatal("expected unknown session error")
	}
	if _, err := NewACPConfirmationBroker(nil).Evaluate(ACPConfirmationRequest{ToolName: "bash"}); err == nil {
		t.Fatal("expected missing confirmation method error")
	}
}
