package acp

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestACPCancelLifecycleBridgeBuildsSafeCancellationReport(t *testing.T) {
	report, err := NewACPCancelLifecycleBridge().Evaluate(ACPCancelLifecycleRequest{
		SessionID:                     "session-1",
		AdapterRunID:                  "run-1",
		Source:                        "session/cancel demo-secret sk-testsecret123456789",
		Cancelled:                     true,
		ActiveRun:                     true,
		PendingResponse:               true,
		PendingUpdateCount:            2,
		PendingPermissionRequestCount: 1,
	})
	if err != nil {
		t.Fatalf("Evaluate: %v", err)
	}
	if report.Mode != "non_executing_cancel_lifecycle_bridge" ||
		report.SessionID != "session-1" ||
		report.AdapterRunID != "run-1" ||
		report.Readiness != "skeleton_ready" ||
		!report.Ready ||
		!report.CancelLifecycleReady ||
		!report.CancelRequestRecorded ||
		!report.ActiveRunCancellationRecorded ||
		!report.PendingResponseBridge ||
		!report.PendingUpdateFlushReady ||
		!report.CancelledStopReasonBridge ||
		!report.CancelPendingPermissionRequests ||
		report.PendingUpdateCount != 2 ||
		report.PendingPermissionRequestCount != 1 ||
		report.CancelLifecycleSummaryCount != 1 ||
		len(report.BlockedReasons) != 0 ||
		report.InvokesAbortEndpoint ||
		report.SendsProcessSignal ||
		report.ExecutesRunCancellation ||
		!report.Redacted {
		t.Fatalf("unexpected cancel lifecycle report: %#v", report)
	}
	if report.ExecutesPrompt || report.ExecutesTools || report.WritesFiles ||
		report.StoresPromptContent || report.StoresMessageBody || report.StoresEventData ||
		report.StoresAuditInput || report.StoresRunnerInput || report.StoresPermissionRequestPayload ||
		report.StoresPermissionOptionNames || report.StoresCancelRequestPayload ||
		report.StoresToolOutput || report.StoresRawInput || report.StoresRawOutput ||
		report.StoresUsageCost || report.StoresDiffContent || report.StoresFileContent ||
		report.StoresStdoutStderr {
		t.Fatalf("cancel lifecycle report must stay non-executing and non-storing: %#v", report)
	}
	if !strings.Contains(report.SafeSummary, "cancel lifecycle skeleton ready") ||
		strings.Contains(report.SafeSummary, "demo-secret") ||
		strings.Contains(report.SafeSummary, "sk-testsecret") {
		t.Fatalf("unsafe cancel lifecycle summary: %q", report.SafeSummary)
	}

	srv := NewServer("test")
	sessionID := createSessionForTest(t, srv)
	run, err := srv.beginPromptRun(sessionID, json.RawMessage(`"prompt-1"`))
	if err != nil {
		t.Fatalf("beginPromptRun: %v", err)
	}
	report, err = srv.NewCancelLifecycleReport(ACPCancelLifecycleRequest{
		SessionID:    sessionID,
		AdapterRunID: run.ID,
	})
	if err != nil {
		t.Fatalf("NewCancelLifecycleReport: %v", err)
	}
	if !report.CancelLifecycleReady ||
		report.CancelRequestRecorded ||
		report.ActiveRunCancellationRecorded ||
		report.PendingUpdateCount != 1 ||
		report.CancelLifecycleSummaryCount != 0 ||
		report.InvokesAbortEndpoint ||
		report.SendsProcessSignal ||
		report.ExecutesRunCancellation {
		t.Fatalf("unexpected active non-cancelled report: %#v", report)
	}
	_, ok := srv.HandleLine(sessionCancelNotificationLine(t, sessionID))
	if ok {
		t.Fatal("session/cancel notification should not produce a response")
	}
	report, err = srv.NewCancelLifecycleReport(ACPCancelLifecycleRequest{
		SessionID:    sessionID,
		AdapterRunID: run.ID,
	})
	if err != nil {
		t.Fatalf("NewCancelLifecycleReport after cancel: %v", err)
	}
	if !report.CancelRequestRecorded ||
		!report.ActiveRunCancellationRecorded ||
		report.PendingUpdateCount != 2 ||
		report.CancelLifecycleSummaryCount != 1 ||
		report.InvokesAbortEndpoint ||
		report.SendsProcessSignal ||
		report.ExecutesRunCancellation {
		t.Fatalf("unexpected active cancelled report: %#v", report)
	}
	bodyBytes, err := json.Marshal(report)
	if err != nil {
		t.Fatalf("marshal cancel lifecycle report: %v", err)
	}
	body := string(bodyBytes)
	for _, forbidden := range []string{"demo-secret", "sk-testsecret", "rawInput", "rawOutput", "toolOutput", "stdout", "stderr"} {
		if strings.Contains(body, forbidden) {
			t.Fatalf("cancel lifecycle report leaked forbidden field/value %q: %s", forbidden, body)
		}
	}
	if _, err := srv.NewCancelLifecycleReport(ACPCancelLifecycleRequest{SessionID: "missing-session"}); err == nil {
		t.Fatal("expected unknown session error")
	}
	if _, err := srv.NewCancelLifecycleReport(ACPCancelLifecycleRequest{SessionID: sessionID, AdapterRunID: "other-run"}); err == nil {
		t.Fatal("expected adapter run mismatch error")
	}
	if _, err := NewACPCancelLifecycleBridge().Evaluate(ACPCancelLifecycleRequest{SessionID: "session-1", PendingUpdateCount: -1}); err == nil {
		t.Fatal("expected negative pending update count error")
	}
	if _, err := NewACPCancelLifecycleBridge().Evaluate(ACPCancelLifecycleRequest{SessionID: "session-1", PendingPermissionRequestCount: -1}); err == nil {
		t.Fatal("expected negative pending permission count error")
	}
	_, _, _ = srv.finishPromptRun(sessionID, run.ID, StopReasonRefusal, "prompt_run_registry_non_executing_skeleton")
}
