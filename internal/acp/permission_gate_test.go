package acp

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestACPPermissionBridgeKeepsLocalDenyAboveExternalSelected(t *testing.T) {
	bridge := NewACPPermissionBridge(nil)
	for _, tc := range []struct {
		name          string
		toolName      string
		input         string
		wantKind      string
		wantRule      string
		engineChecked bool
	}{
		{
			name:          "dangerous bash",
			toolName:      "bash",
			input:         "rm -rf /",
			wantKind:      ToolKindExecute,
			wantRule:      "system_dangerous_bash",
			engineChecked: true,
		},
		{
			name:          "sensitive path edit",
			toolName:      "write",
			input:         ".env",
			wantKind:      ToolKindEdit,
			wantRule:      "system_sensitive_path",
			engineChecked: true,
		},
		{
			name:          "unknown tool",
			toolName:      "unknown_remote_tool",
			input:         "opaque target",
			wantKind:      ToolKindOther,
			wantRule:      "acp_tool_boundary_other",
			engineChecked: false,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			decision := bridge.Evaluate(ACPPermissionProbe{
				ToolName:        tc.toolName,
				Input:           tc.input,
				SessionID:       "session-1",
				CallID:          "call-1",
				ExternalOutcome: PermissionOutcomeSelected,
			})
			if decision.ToolKind != tc.wantKind ||
				decision.LocalBehavior != "deny" ||
				decision.FinalBehavior != "deny" ||
				decision.LocalRule != tc.wantRule ||
				decision.LocalPermissionEngineChecked != tc.engineChecked {
				t.Fatalf("unexpected decision: %#v", decision)
			}
			if !decision.LocalDenyPriority ||
				!decision.ExternalApprovalCannotBypassLocalPolicy ||
				decision.ExternalApprovalBypassesLocalPolicy ||
				decision.ClientPermissionRequestEnabled ||
				decision.ExecutesTools ||
				decision.WritesFiles ||
				decision.StoresRawInput ||
				decision.StoresRawOutput {
				t.Fatalf("decision must keep ACP-08C non-executing deny boundary: %#v", decision)
			}
		})
	}
}

func TestACPPermissionBridgeDoesNotTreatExternalSelectedAsLocalConfirmation(t *testing.T) {
	bridge := NewACPPermissionBridge(nil)
	decision := bridge.Evaluate(ACPPermissionProbe{
		ToolName:        "bash",
		Input:           "go test ./...",
		SessionID:       "session-1",
		CallID:          "call-ask",
		ExternalOutcome: PermissionOutcomeSelected,
	})
	if decision.ToolKind != ToolKindExecute ||
		decision.LocalBehavior != "ask" ||
		decision.FinalBehavior != "ask" ||
		!decision.LocalConfirmationRequired ||
		!decision.LocalPermissionEngineChecked {
		t.Fatalf("external selected must not replace local confirmation: %#v", decision)
	}
	if decision.ExternalApprovalBypassesLocalPolicy || decision.ClientPermissionRequestEnabled {
		t.Fatalf("external approval must not become an ACP execution path: %#v", decision)
	}
}

func TestACPToolBoundaryClassifiesToolKinds(t *testing.T) {
	boundary := ACPToolBoundary{}
	for _, tc := range []struct {
		toolName              string
		wantKind              string
		wantPermissionTool    string
		wantDeniedByDefault   bool
		wantLocalConfirmation bool
		wantWritesFiles       bool
	}{
		{toolName: "read_file", wantKind: ToolKindRead, wantPermissionTool: "read"},
		{toolName: "rg", wantKind: ToolKindSearch, wantPermissionTool: "grep"},
		{toolName: "apply_patch", wantKind: ToolKindEdit, wantPermissionTool: "write", wantLocalConfirmation: true, wantWritesFiles: true},
		{toolName: "delete_file", wantKind: ToolKindDelete, wantPermissionTool: "delete_file", wantDeniedByDefault: true, wantLocalConfirmation: true},
		{toolName: "move_file", wantKind: ToolKindMove, wantPermissionTool: "write", wantLocalConfirmation: true, wantWritesFiles: true},
		{toolName: "bash", wantKind: ToolKindExecute, wantPermissionTool: "bash", wantLocalConfirmation: true},
		{toolName: "web_fetch", wantKind: ToolKindFetch, wantPermissionTool: "web_fetch", wantLocalConfirmation: true},
		{toolName: "think", wantKind: ToolKindThink, wantPermissionTool: "think"},
		{toolName: "switch_mode", wantKind: ToolKindSwitchMode, wantPermissionTool: "switch_mode", wantLocalConfirmation: true},
		{toolName: "unknown_remote_tool", wantKind: ToolKindOther, wantPermissionTool: "unknown_remote_tool", wantDeniedByDefault: true},
	} {
		classification := boundary.Classify(tc.toolName)
		if classification.Kind != tc.wantKind ||
			classification.PermissionToolName != tc.wantPermissionTool ||
			classification.DeniedByDefault != tc.wantDeniedByDefault ||
			classification.LocalConfirmationRequired != tc.wantLocalConfirmation ||
			classification.WritesFiles != tc.wantWritesFiles {
			t.Fatalf("Classify(%q) = %#v", tc.toolName, classification)
		}
		if !classification.Redacted || classification.ExecutesTool {
			t.Fatalf("classification must stay redacted and non-executing: %#v", classification)
		}
	}
	if got := KnownACPToolKinds(); len(got) != 10 || got[0] != ToolKindRead || got[len(got)-1] != ToolKindOther {
		t.Fatalf("KnownACPToolKinds = %#v", got)
	}
}

func TestACPPermissionRequestLifecycleRecordsSelectedAndCancelledStates(t *testing.T) {
	srv := NewServer("test")
	sessionID := createSessionForTest(t, srv)
	run, err := srv.beginPromptRun(sessionID, json.RawMessage(`"prompt-1"`))
	if err != nil {
		t.Fatalf("beginPromptRun: %v", err)
	}

	pending, err := srv.NewPermissionRequest(ACPPermissionRequest{
		SessionID:    sessionID,
		AdapterRunID: run.ID,
		ToolCallID:   "tool-1",
		ToolName:     "bash",
		Input:        "go test ./... token=demo-secret sk-testsecret123456789",
		Options: []ACPPermissionOption{
			{OptionID: "allow-once", Kind: PermissionOptionKindAllowOnce, Name: "Allow once token=demo-secret"},
			{OptionID: "reject-once", Kind: PermissionOptionKindRejectOnce, Name: "Reject once"},
		},
	})
	if err != nil {
		t.Fatalf("NewPermissionRequest: %v", err)
	}
	if pending.Mode != "non_executing_request_permission_lifecycle" ||
		!strings.HasPrefix(pending.RequestID, "alaric-acp-permission-") ||
		pending.SessionID != sessionID ||
		pending.AdapterRunID != run.ID ||
		pending.ToolCallID != "tool-1" ||
		pending.ToolKind != ToolKindExecute ||
		pending.Status != PermissionRequestStatusPending ||
		pending.OptionCount != 2 ||
		pending.PermissionRequestCount != 1 ||
		pending.PendingPermissionRequestCount != 1 ||
		pending.LocalBehavior != "ask" ||
		pending.FinalBehavior != "ask" ||
		pending.StopReason != StopReasonRefusal ||
		pending.ErrorClass != "local_confirmation_required" ||
		!pending.LocalPermissionEngineChecked ||
		!pending.LocalPolicyAuthoritative ||
		!pending.LocalDenyPriority ||
		!pending.LocalConfirmationRequired ||
		pending.ExternalSelectedRequiresLocalConfirm ||
		!pending.ExternalApprovalCannotBypassLocalPolicy ||
		pending.ExternalApprovalBypassesLocalPolicy ||
		pending.ClientPermissionRequestEnabled ||
		pending.ClientPermissionRequestSent ||
		!pending.PendingPermissionRequestRegistry ||
		!pending.PermissionRequestAskStateRecorded ||
		!pending.PermissionRequestSelectedStateRecorded ||
		!pending.PermissionRequestCancelledStateRecorded ||
		!pending.PermissionRequestCancelLinked ||
		!pending.Redacted {
		t.Fatalf("unexpected pending permission request state: %#v", pending)
	}
	if pending.ExecutesPrompt || pending.ExecutesTools || pending.WritesFiles ||
		pending.StoresPromptContent || pending.StoresMessageBody || pending.StoresEventData ||
		pending.StoresAuditInput || pending.StoresPermissionRequestPayload ||
		pending.StoresPermissionOptionNames || pending.StoresToolOutput ||
		pending.StoresRawInput || pending.StoresRawOutput || pending.StoresUsageCost ||
		pending.StoresDiffContent || pending.StoresFileContent || pending.StoresStdoutStderr {
		t.Fatalf("pending permission request must stay non-executing and non-storing: %#v", pending)
	}

	selected, err := srv.ResolvePermissionRequest(ACPPermissionRequestOutcome{
		RequestID: pending.RequestID,
		Outcome:   PermissionOutcomeSelected,
		OptionID:  "allow-once",
	})
	if err != nil {
		t.Fatalf("ResolvePermissionRequest selected: %v", err)
	}
	if selected.Status != PermissionRequestStatusSelected ||
		selected.Outcome != PermissionOutcomeSelected ||
		selected.SelectedOptionID != "allow-once" ||
		selected.PendingPermissionRequestCount != 0 ||
		selected.PermissionRequestCount != 1 ||
		!selected.ExternalSelectedRequiresLocalConfirm ||
		selected.FinalBehavior != "ask" ||
		selected.ErrorClass != "local_confirmation_required" ||
		selected.ExecutesTools ||
		selected.WritesFiles {
		t.Fatalf("unexpected selected permission request state: %#v", selected)
	}

	secondPending, err := srv.NewPermissionRequest(ACPPermissionRequest{
		SessionID:    sessionID,
		AdapterRunID: run.ID,
		ToolCallID:   "tool-2",
		ToolName:     "bash",
		Input:        "go test ./...",
		Options: []ACPPermissionOption{
			{OptionID: "allow-second", Kind: PermissionOptionKindAllowOnce, Name: "Allow second"},
			{OptionID: "reject-second", Kind: PermissionOptionKindRejectOnce, Name: "Reject second"},
		},
	})
	if err != nil {
		t.Fatalf("NewPermissionRequest second: %v", err)
	}
	cancelled, err := srv.ResolvePermissionRequest(ACPPermissionRequestOutcome{
		RequestID: secondPending.RequestID,
		Outcome:   PermissionOutcomeCancelled,
	})
	if err != nil {
		t.Fatalf("ResolvePermissionRequest cancelled: %v", err)
	}
	if cancelled.Status != PermissionRequestStatusCancelled ||
		cancelled.Outcome != PermissionOutcomeCancelled ||
		cancelled.FinalBehavior != "deny" ||
		cancelled.StopReason != StopReasonCancelled ||
		cancelled.ErrorClass != "client_cancelled" ||
		!cancelled.ExternalCancelledDeniesPendingAsk ||
		cancelled.PermissionRequestCount != 2 ||
		cancelled.PendingPermissionRequestCount != 0 ||
		cancelled.ExecutesTools ||
		cancelled.WritesFiles {
		t.Fatalf("unexpected cancelled permission request state: %#v", cancelled)
	}

	result, _, err := srv.finishPromptRun(sessionID, run.ID, StopReasonRefusal, "prompt_run_registry_non_executing_skeleton")
	if err != nil {
		t.Fatalf("finishPromptRun: %v", err)
	}
	local := result.Meta["alaric.local"]
	if local.PermissionRequestLifecycleMode != "non_executing_request_permission_lifecycle" ||
		local.PermissionRequestCount != 2 ||
		local.PendingPermissionRequestCount != 0 ||
		local.ClientPermissionRequestEnabled ||
		local.ClientPermissionRequestSent ||
		!local.PendingPermissionRequestRegistry ||
		!local.PermissionRequestAskStateRecorded ||
		!local.PermissionRequestSelectedStateRecorded ||
		!local.PermissionRequestCancelledStateRecorded ||
		!local.PermissionRequestCancelLinked ||
		local.PermissionWireMode != "non_executing_client_permission_wire" ||
		local.StoresPermissionRequestPayload ||
		local.StoresPermissionOptionNames ||
		local.StoresPermissionWirePayload ||
		local.StoresPermissionWireResponse {
		t.Fatalf("unexpected prompt permission request meta: %#v", local)
	}

	data, err := json.Marshal([]ACPPermissionRequestState{pending, selected, secondPending, cancelled})
	if err != nil {
		t.Fatalf("marshal permission states: %v", err)
	}
	body := string(data)
	for _, forbidden := range []string{"demo-secret", "sk-testsecret", `"input"`, `"name"`, `"prompt"`, `"rawInput"`, `"rawOutput"`, `"toolOutput"`, `"content"`, `"cost"`} {
		if strings.Contains(body, forbidden) {
			t.Fatalf("permission request lifecycle leaked forbidden field/value %q: %s", forbidden, body)
		}
	}
}

func TestACPPermissionWireBridgeReportsSafeRequestResponseMapping(t *testing.T) {
	report, err := NewACPPermissionWireBridge().Evaluate(ACPPermissionWireRequest{
		SessionID:        "session-1",
		AdapterRunID:     "run-1",
		RequestID:        "permission-1",
		ToolCallID:       "tool-call-1",
		ToolKind:         ToolKindExecute,
		Status:           PermissionRequestStatusSelected,
		Outcome:          PermissionOutcomeSelected,
		SelectedOptionID: "allow-once",
		OptionCount:      2,
		Source:           MethodSessionRequestPermission,
	})
	if err != nil {
		t.Fatalf("Evaluate permission wire bridge: %v", err)
	}
	if report.Mode != "non_executing_client_permission_wire" ||
		report.SessionID != "session-1" ||
		report.AdapterRunID != "run-1" ||
		report.RequestID != "permission-1" ||
		report.ToolCallID != "tool-call-1" ||
		report.Source != MethodSessionRequestPermission ||
		report.Readiness != "skeleton_ready" ||
		!report.Ready ||
		report.Status != PermissionRequestStatusSelected ||
		report.Outcome != PermissionOutcomeSelected ||
		report.SelectedOptionID != "allow-once" ||
		report.OptionCount != 2 ||
		report.SafeSummary != "client permission request/response wire skeleton ready" ||
		len(report.BlockedReasons) != 3 ||
		!report.ClientPermissionWireReady ||
		!report.ClientPermissionRequestWireSkeleton ||
		!report.ClientPermissionResponseWireSkeleton ||
		!report.PermissionWireRequestRecorded ||
		!report.PermissionWireResponseMapped ||
		!report.PermissionWireSelectedOutcomeMapped ||
		!report.PermissionWireCancelledOutcomeMapped ||
		!report.PermissionWireOptionIDBoundaryReady ||
		report.PermissionWireDispatchesClientRequest ||
		report.PermissionWireWaitsForClientResponse ||
		report.ClientPermissionResponseReceived ||
		report.PermissionWireSummaryCount != 1 ||
		!report.LocalPolicyAuthoritative ||
		!report.LocalDenyPriority ||
		!report.ExternalApprovalCannotBypassLocalPolicy ||
		report.ExternalApprovalBypassesLocalPolicy ||
		report.ClientPermissionRequestEnabled ||
		report.ClientPermissionRequestSent ||
		!report.Redacted {
		t.Fatalf("unexpected permission wire report: %#v", report)
	}
	blockedReasons := strings.Join(report.BlockedReasons, ",")
	for _, reason := range []string{
		"client_permission_request_dispatch_disabled",
		"client_permission_response_wait_disabled",
		"permission_wire_payload_storage_disabled",
	} {
		if !strings.Contains(blockedReasons, reason) {
			t.Fatalf("permission wire report missing blocked reason %q: %#v", reason, report.BlockedReasons)
		}
	}
	if report.ExecutesPrompt || report.ExecutesTools || report.WritesFiles ||
		report.StoresPromptContent || report.StoresMessageBody || report.StoresEventData ||
		report.StoresAuditInput || report.StoresPermissionRequestPayload ||
		report.StoresPermissionOptionNames || report.StoresPermissionWirePayload ||
		report.StoresPermissionWireResponse || report.StoresToolOutput ||
		report.StoresRawInput || report.StoresRawOutput || report.StoresUsageCost ||
		report.StoresDiffContent || report.StoresFileContent || report.StoresStdoutStderr {
		t.Fatalf("permission wire report must stay non-executing and non-storing: %#v", report)
	}
	data, err := json.Marshal(report)
	if err != nil {
		t.Fatalf("marshal permission wire report: %v", err)
	}
	body := string(data)
	for _, forbidden := range []string{"demo-secret", "sk-testsecret", `"payload"`, `"rawInput"`, `"rawOutput"`, `"toolOutput"`, `"content"`, `"cost"`} {
		if strings.Contains(body, forbidden) {
			t.Fatalf("permission wire report leaked forbidden field/value %q: %s", forbidden, body)
		}
	}
	if _, err := NewACPPermissionWireBridge().Evaluate(ACPPermissionWireRequest{OptionCount: -1}); err == nil {
		t.Fatal("expected negative option count error")
	}

	srv := NewServer("test")
	sessionID := createSessionForTest(t, srv)
	if _, err := srv.NewPermissionWireReport(ACPPermissionWireRequest{SessionID: "missing-session"}); err == nil {
		t.Fatal("expected unknown session error")
	}
	run, err := srv.beginPromptRun(sessionID, json.RawMessage(`"prompt-1"`))
	if err != nil {
		t.Fatalf("beginPromptRun: %v", err)
	}
	defer func() {
		_, _, _ = srv.finishPromptRun(sessionID, run.ID, StopReasonRefusal, "prompt_run_registry_non_executing_skeleton")
	}()
	if _, err := srv.NewPermissionWireReport(ACPPermissionWireRequest{
		SessionID:    sessionID,
		AdapterRunID: "missing-run",
	}); err == nil {
		t.Fatal("expected adapter run mismatch error")
	}
	pending, err := srv.NewPermissionRequest(ACPPermissionRequest{
		SessionID:    sessionID,
		AdapterRunID: run.ID,
		ToolCallID:   "tool-call-1",
		ToolName:     "bash",
		Input:        "printf safe",
		Options: []ACPPermissionOption{
			{OptionID: "allow-once", Kind: PermissionOptionKindAllowOnce, Name: "Allow once"},
			{OptionID: "reject-once", Kind: PermissionOptionKindRejectOnce, Name: "Reject once"},
		},
	})
	if err != nil {
		t.Fatalf("NewPermissionRequest: %v", err)
	}
	report, err = srv.NewPermissionWireReport(ACPPermissionWireRequest{
		SessionID:    sessionID,
		AdapterRunID: run.ID,
		RequestID:    pending.RequestID,
	})
	if err != nil {
		t.Fatalf("NewPermissionWireReport pending: %v", err)
	}
	if !report.PermissionWireRequestRecorded ||
		report.PermissionWireResponseMapped ||
		report.PermissionWireDispatchesClientRequest ||
		report.ClientPermissionRequestSent ||
		report.ClientPermissionResponseReceived {
		t.Fatalf("unexpected pending permission wire report: %#v", report)
	}
	selected, err := srv.ResolvePermissionRequest(ACPPermissionRequestOutcome{
		RequestID: pending.RequestID,
		Outcome:   PermissionOutcomeSelected,
		OptionID:  "allow-once",
	})
	if err != nil {
		t.Fatalf("ResolvePermissionRequest: %v", err)
	}
	report, err = srv.NewPermissionWireReport(ACPPermissionWireRequest{RequestID: selected.RequestID})
	if err != nil {
		t.Fatalf("NewPermissionWireReport selected: %v", err)
	}
	if !report.PermissionWireResponseMapped ||
		report.Outcome != PermissionOutcomeSelected ||
		report.SelectedOptionID != "allow-once" ||
		report.ClientPermissionResponseReceived {
		t.Fatalf("unexpected selected permission wire report: %#v", report)
	}
	if _, err := srv.NewPermissionWireReport(ACPPermissionWireRequest{
		SessionID: "other-session",
		RequestID: selected.RequestID,
	}); err == nil {
		t.Fatal("expected permission request session mismatch error")
	}
}

func TestSessionCancelMarksPendingPermissionRequestCancelled(t *testing.T) {
	srv := NewServer("test")
	sessionID := createSessionForTest(t, srv)
	run, err := srv.beginPromptRun(sessionID, json.RawMessage(`"prompt-1"`))
	if err != nil {
		t.Fatalf("beginPromptRun: %v", err)
	}
	pending, err := srv.NewPermissionRequest(ACPPermissionRequest{
		SessionID:    sessionID,
		AdapterRunID: run.ID,
		ToolCallID:   "tool-1",
		ToolName:     "bash",
		Input:        "go test ./...",
		Options: []ACPPermissionOption{
			{OptionID: "allow-once", Kind: PermissionOptionKindAllowOnce, Name: "Allow once"},
			{OptionID: "reject-once", Kind: PermissionOptionKindRejectOnce, Name: "Reject once"},
		},
	})
	if err != nil {
		t.Fatalf("NewPermissionRequest: %v", err)
	}

	_, ok := srv.HandleLine(sessionCancelNotificationLine(t, sessionID))
	if ok {
		t.Fatal("session/cancel notification should not produce a response")
	}
	state, ok := srv.PermissionRequestState(pending.RequestID)
	if !ok {
		t.Fatalf("permission request %q missing", pending.RequestID)
	}
	if state.Status != PermissionRequestStatusCancelled ||
		state.Outcome != PermissionOutcomeCancelled ||
		state.FinalBehavior != "deny" ||
		state.StopReason != StopReasonCancelled ||
		state.ErrorClass != "client_cancelled" ||
		!state.ExternalCancelledDeniesPendingAsk ||
		state.PermissionRequestCount != 1 ||
		state.PendingPermissionRequestCount != 0 ||
		state.ClientPermissionRequestSent ||
		state.ExecutesTools ||
		state.WritesFiles {
		t.Fatalf("unexpected cancelled permission request after session/cancel: %#v", state)
	}

	result, _, err := srv.finishPromptRun(sessionID, run.ID, StopReasonRefusal, "prompt_run_registry_non_executing_skeleton")
	if err != nil {
		t.Fatalf("finishPromptRun: %v", err)
	}
	if result.StopReason != StopReasonCancelled {
		t.Fatalf("stopReason = %q, want cancelled", result.StopReason)
	}
	if local := result.Meta["alaric.local"]; local.PermissionRequestCount != 1 ||
		local.PendingPermissionRequestCount != 0 ||
		!local.PermissionRequestCancelLinked ||
		local.ClientPermissionRequestSent ||
		local.StoresPermissionRequestPayload ||
		local.StoresPermissionOptionNames {
		t.Fatalf("unexpected cancelled prompt permission meta: %#v", local)
	}
}

func TestACPPermissionRequestLifecycleRejectsUnsafeOrInvalidRequests(t *testing.T) {
	srv := NewServer("test")
	sessionID := createSessionForTest(t, srv)
	if _, err := srv.NewPermissionRequest(ACPPermissionRequest{
		SessionID:  "missing-session",
		ToolCallID: "tool-1",
		ToolName:   "bash",
		Options:    []ACPPermissionOption{{OptionID: "allow", Kind: PermissionOptionKindAllowOnce, Name: "Allow"}},
	}); err == nil {
		t.Fatal("expected unknown session error")
	}
	if _, err := srv.NewPermissionRequest(ACPPermissionRequest{
		SessionID:  sessionID,
		ToolCallID: "tool-1",
		ToolName:   "bash",
		Options:    []ACPPermissionOption{{OptionID: "allow", Kind: PermissionOptionKindAllowOnce, Name: "Allow"}},
	}); err == nil {
		t.Fatal("expected active prompt run error")
	}
	run, err := srv.beginPromptRun(sessionID, json.RawMessage(`"prompt-1"`))
	if err != nil {
		t.Fatalf("beginPromptRun: %v", err)
	}
	defer func() {
		_, _, _ = srv.finishPromptRun(sessionID, run.ID, StopReasonRefusal, "prompt_run_registry_non_executing_skeleton")
	}()
	validOptions := []ACPPermissionOption{{OptionID: "allow", Kind: PermissionOptionKindAllowOnce, Name: "Allow"}}
	if _, err := srv.NewPermissionRequest(ACPPermissionRequest{
		SessionID:    sessionID,
		AdapterRunID: "wrong-run",
		ToolCallID:   "tool-1",
		ToolName:     "bash",
		Options:      validOptions,
	}); err == nil {
		t.Fatal("expected adapter run mismatch error")
	}
	if _, err := srv.NewPermissionRequest(ACPPermissionRequest{
		SessionID:    sessionID,
		AdapterRunID: run.ID,
		ToolName:     "bash",
		Options:      validOptions,
	}); err == nil {
		t.Fatal("expected missing toolCallId error")
	}
	if _, err := srv.NewPermissionRequest(ACPPermissionRequest{
		SessionID:    sessionID,
		AdapterRunID: run.ID,
		ToolCallID:   "tool-1",
		ToolName:     "bash",
	}); err == nil {
		t.Fatal("expected missing permission options error")
	}
	if _, err := srv.NewPermissionRequest(ACPPermissionRequest{
		SessionID:    sessionID,
		AdapterRunID: run.ID,
		ToolCallID:   "tool-1",
		ToolName:     "bash",
		Options:      []ACPPermissionOption{{OptionID: "allow", Kind: "maybe", Name: "Allow"}},
	}); err == nil {
		t.Fatal("expected invalid option kind error")
	}
	if _, err := srv.NewPermissionRequest(ACPPermissionRequest{
		SessionID:    sessionID,
		AdapterRunID: run.ID,
		ToolCallID:   "tool-1",
		ToolName:     "bash",
		Options: []ACPPermissionOption{
			{OptionID: "allow", Kind: PermissionOptionKindAllowOnce, Name: "Allow"},
			{OptionID: "allow", Kind: PermissionOptionKindRejectOnce, Name: "Reject"},
		},
	}); err == nil {
		t.Fatal("expected duplicate optionId error")
	}
	if _, err := srv.NewPermissionRequest(ACPPermissionRequest{
		SessionID:    sessionID,
		AdapterRunID: run.ID,
		ToolCallID:   "tool-1",
		ToolName:     "bash",
		Input:        "rm -rf / token=demo-secret sk-testsecret123456789",
		Options:      validOptions,
	}); err == nil {
		t.Fatal("expected local policy denied error")
	}
	pending, err := srv.NewPermissionRequest(ACPPermissionRequest{
		SessionID:    sessionID,
		AdapterRunID: run.ID,
		ToolCallID:   "tool-2",
		ToolName:     "bash",
		Input:        "go test ./...",
		Options:      validOptions,
	})
	if err != nil {
		t.Fatalf("NewPermissionRequest valid: %v", err)
	}
	if _, err := srv.ResolvePermissionRequest(ACPPermissionRequestOutcome{
		RequestID: pending.RequestID,
		Outcome:   PermissionOutcomeSelected,
		OptionID:  "missing-option",
	}); err == nil {
		t.Fatal("expected unknown option error")
	}
	if _, err := srv.ResolvePermissionRequest(ACPPermissionRequestOutcome{
		RequestID: "missing-request",
		Outcome:   PermissionOutcomeCancelled,
	}); err == nil {
		t.Fatal("expected unknown request error")
	}
	if _, err := srv.ResolvePermissionRequest(ACPPermissionRequestOutcome{
		RequestID: pending.RequestID,
		Outcome:   "allowed",
	}); err == nil {
		t.Fatal("expected invalid outcome error")
	}
}

func TestSessionRequestPermissionInboundRemainsDisabled(t *testing.T) {
	srv := NewServer("test")
	sessionID := createSessionForTest(t, srv)
	resp, ok := srv.HandleLine([]byte(`{"jsonrpc":"2.0","id":"permission-1","method":"session/request_permission","params":{"sessionId":"` + sessionID + `"}}`))
	if !ok {
		t.Fatal("expected request-form session/request_permission response")
	}
	if resp.Error == nil || resp.Error.Code != ErrorMethodNotFound {
		t.Fatalf("error = %#v, want method not found", resp.Error)
	}
	_, ok = srv.HandleLine([]byte(`{"jsonrpc":"2.0","method":"session/request_permission","params":{"sessionId":"` + sessionID + `"}}`))
	if ok {
		t.Fatal("notification-form session/request_permission should not produce a response")
	}
}
