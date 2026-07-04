package acp

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestACPPromptRunnerActivationImplementationEntryReportsBlockedChecks(t *testing.T) {
	report, err := NewACPPromptRunnerActivationImplementationEntry().Evaluate(ACPPromptRunnerActivationImplementationEntryRequest{
		SessionID:                     "session-1",
		AdapterRunID:                  "run-1",
		Source:                        MethodSessionPrompt,
		StopReason:                    StopReasonRefusal,
		MaxTurnRequests:               4,
		ToolCallBudget:                2,
		EventCount:                    3,
		PendingUpdateCount:            1,
		PendingPermissionRequestCount: 1,
	})
	if err != nil {
		t.Fatalf("Evaluate prompt runner activation implementation entry: %v", err)
	}
	if report.Mode != "non_executing_prompt_runner_activation_implementation_entry" ||
		report.SessionID != "session-1" ||
		report.AdapterRunID != "run-1" ||
		report.Source != MethodSessionPrompt ||
		report.StopReason != StopReasonRefusal ||
		report.Readiness != "activation_implementation_entry_blocked" ||
		!report.Ready ||
		report.SafeSummary != "prompt runner activation implementation entry fixture blocked" ||
		len(report.BlockedReasons) != 7 ||
		len(report.EntryChecks) != 27 ||
		report.ActivationGateReadiness != "activation_blocked" ||
		report.ActivationAuditReadiness != "audit_trail_ready" ||
		report.DryRunUnlockPolicyReadiness != "unlock_blocked" ||
		report.KillSwitchState != "engaged" ||
		!report.KillSwitchEngaged ||
		!report.ActivationGateFailClosed ||
		!report.DryRunUnlockPolicyBlocksUnlock ||
		!report.RemoteEndpointPublicationClosed ||
		report.ImplementationSwitchEnabled ||
		report.RollbackSwitchEnabled ||
		report.RollbackPlanReady ||
		report.LocalOnlyBoundaryReady ||
		report.OperatorConfirmationBoundaryReady ||
		report.TestGateReady ||
		report.MaxTurnRequests != 4 ||
		report.ToolCallBudget != 2 ||
		report.EventCount != 3 ||
		report.PendingUpdateCount != 1 ||
		report.PendingPermissionRequestCount != 1 ||
		report.PromptRunnerActivationImplementationEntryReady ||
		!report.PromptRunnerActivationImplementationEntrySkeleton ||
		report.PromptRunnerActivationImplementationEntryAllowed ||
		report.PromptRunnerActivationImplementationEntryMethodCallable ||
		!report.PromptRunnerActivationImplementationEntryEvaluatesActivationGate ||
		!report.PromptRunnerActivationImplementationEntryEvaluatesKillSwitch ||
		!report.PromptRunnerActivationImplementationEntryEvaluatesDryRunUnlockPolicy ||
		!report.PromptRunnerActivationImplementationEntryEvaluatesImplementationSwitch ||
		!report.PromptRunnerActivationImplementationEntryEvaluatesRollbackPlan ||
		!report.PromptRunnerActivationImplementationEntryEvaluatesRemoteEndpointBoundary ||
		!report.PromptRunnerActivationImplementationEntryActivationGateFailClosed ||
		report.PromptRunnerActivationImplementationEntryKillSwitchDisengaged ||
		!report.PromptRunnerActivationImplementationEntryDryRunUnlockFixtureReady ||
		report.PromptRunnerActivationImplementationEntryImplementationSwitchEnabled ||
		report.PromptRunnerActivationImplementationEntryRollbackSwitchEnabled ||
		report.PromptRunnerActivationImplementationEntryRollbackPlanReady ||
		report.PromptRunnerActivationImplementationEntryLocalOnlyBoundaryReady ||
		report.PromptRunnerActivationImplementationEntryOperatorConfirmationReady ||
		!report.PromptRunnerActivationImplementationEntryRemoteEndpointClosed ||
		!report.PromptRunnerActivationImplementationEntryNoStorePolicyReady ||
		report.PromptRunnerActivationImplementationEntryTestGateReady ||
		report.PromptRunnerActivationImplementationEntryBlockedReasonCount != 7 ||
		report.PromptRunnerActivationImplementationEntryCheckCount != 27 ||
		report.PromptRunnerActivationImplementationEntrySummaryCount != 1 ||
		report.PromptRunnerActivationImplementationEntryStartsRunner ||
		report.PromptRunnerActivationImplementationEntryPassesControl ||
		report.EmitsPromptRunnerActivationImplementationEntryContent ||
		report.CallsModelRunner ||
		report.CallsToolRunner ||
		report.StartsModelRunner ||
		report.StartsToolRunner ||
		report.ModelExecutionStartEnabled ||
		report.ToolExecutionStartEnabled ||
		!report.Redacted {
		t.Fatalf("unexpected prompt runner activation implementation entry report: %#v", report)
	}
	for index, expected := range []struct {
		condition     string
		requiredState string
		actualState   string
		ready         bool
		reason        string
	}{
		{"runner_execution_dry_run", "ready", "ready", true, ""},
		{"activation_gate_fail_closed", "closed", "closed", true, ""},
		{"activation_audit_trail", "ready", "ready", true, ""},
		{"kill_switch_binding", "ready", "ready", true, ""},
		{"kill_switch_state", "disengaged", "engaged", false, "prompt_runner_activation_implementation_entry_kill_switch_engaged"},
	} {
		check := report.EntryChecks[index]
		if check.Condition != expected.condition ||
			check.RequiredState != expected.requiredState ||
			check.ActualState != expected.actualState ||
			check.Ready != expected.ready ||
			check.BlockedReason != expected.reason {
			t.Fatalf("unexpected prompt runner activation implementation entry check %d: %#v", index, check)
		}
	}
	blockedReasons := strings.Join(report.BlockedReasons, ",")
	for _, reason := range []string{
		"prompt_runner_activation_implementation_entry_kill_switch_engaged",
		"prompt_runner_activation_implementation_entry_switch_disabled",
		"prompt_runner_activation_implementation_entry_rollback_switch_disabled",
		"prompt_runner_activation_implementation_entry_rollback_plan_not_ready",
		"prompt_runner_activation_implementation_entry_local_only_boundary_not_ready",
		"prompt_runner_activation_implementation_entry_operator_confirmation_not_ready",
		"prompt_runner_activation_implementation_entry_test_gate_not_ready",
	} {
		if !strings.Contains(blockedReasons, reason) {
			t.Fatalf("prompt runner activation implementation entry missing blocked reason %q: %#v", reason, report.BlockedReasons)
		}
	}
	if report.ExecutesPrompt || report.ExecutesTools || report.WritesFiles ||
		report.StoresPromptContent || report.StoresMessageBody || report.StoresEventData ||
		report.StoresAuditInput || report.StoresRunnerInput || report.StoresModelInput ||
		report.StoresToolInput || report.StoresExecutionHandoffPayload ||
		report.StoresExecutionBudget || report.StoresRunnerEventPayload ||
		report.StoresModelRunnerEventPayload || report.StoresToolRunnerEventPayload ||
		report.StoresStopReasonPayload || report.StoresFinalResponsePayload ||
		report.StoresRunnerExecutionPayload || report.StoresPromptRunnerActivationPayload ||
		report.StoresPromptRunnerActivationAuditPayload ||
		report.StoresPromptRunnerActivationKillSwitchBindingPayload ||
		report.StoresPromptRunnerActivationReadinessMatrixPayload ||
		report.StoresPromptRunnerActivationDryRunUnlockPolicyPayload ||
		report.StoresPromptRunnerActivationImplementationEntryPayload ||
		report.StoresToolOutput || report.StoresRawInput || report.StoresRawOutput ||
		report.StoresUsageCost || report.StoresDiffContent || report.StoresFileContent ||
		report.StoresStdoutStderr {
		t.Fatalf("prompt runner activation implementation entry report must stay non-executing and non-storing: %#v", report)
	}

	readyReport, err := NewACPPromptRunnerActivationImplementationEntry().Evaluate(ACPPromptRunnerActivationImplementationEntryRequest{
		KillSwitchConfigState:             "off",
		ActivationSwitchEnabled:           true,
		ModelRunnerSwitchEnabled:          true,
		ToolRunnerSwitchEnabled:           true,
		RollbackSwitchEnabled:             true,
		ImplementationSwitchEnabled:       true,
		RollbackPlanReady:                 true,
		LocalOnlyBoundaryReady:            true,
		OperatorConfirmationBoundaryReady: true,
		TestGateReady:                     true,
	})
	if err != nil {
		t.Fatalf("Evaluate prompt runner activation implementation entry ready case: %v", err)
	}
	if readyReport.Readiness != "activation_implementation_entry_ready" ||
		len(readyReport.BlockedReasons) != 0 ||
		!readyReport.PromptRunnerActivationImplementationEntryReady ||
		!readyReport.PromptRunnerActivationImplementationEntryAllowed ||
		readyReport.PromptRunnerActivationImplementationEntryMethodCallable ||
		!readyReport.PromptRunnerActivationImplementationEntryKillSwitchDisengaged ||
		!readyReport.PromptRunnerActivationImplementationEntryImplementationSwitchEnabled ||
		!readyReport.PromptRunnerActivationImplementationEntryRollbackSwitchEnabled ||
		!readyReport.PromptRunnerActivationImplementationEntryRollbackPlanReady ||
		!readyReport.PromptRunnerActivationImplementationEntryLocalOnlyBoundaryReady ||
		!readyReport.PromptRunnerActivationImplementationEntryOperatorConfirmationReady ||
		!readyReport.PromptRunnerActivationImplementationEntryNoStorePolicyReady ||
		!readyReport.PromptRunnerActivationImplementationEntryTestGateReady ||
		readyReport.PromptRunnerActivationImplementationEntryStartsRunner ||
		readyReport.PromptRunnerActivationImplementationEntryPassesControl ||
		readyReport.EmitsPromptRunnerActivationImplementationEntryContent ||
		readyReport.StartsModelRunner ||
		readyReport.StartsToolRunner ||
		readyReport.CallsModelRunner ||
		readyReport.CallsToolRunner ||
		readyReport.StoresPromptRunnerActivationImplementationEntryPayload {
		t.Fatalf("unexpected ready prompt runner activation implementation entry report: %#v", readyReport)
	}
	startBlocked, err := NewACPPromptRunnerActivationImplementationEntry().Evaluate(ACPPromptRunnerActivationImplementationEntryRequest{
		KillSwitchConfigState:             "off",
		RollbackSwitchEnabled:             true,
		ImplementationSwitchEnabled:       true,
		RollbackPlanReady:                 true,
		LocalOnlyBoundaryReady:            true,
		OperatorConfirmationBoundaryReady: true,
		TestGateReady:                     true,
		ModelRunnerStartEnabled:           true,
		ActivationPayloadStorageEnabled:   true,
	})
	if err != nil {
		t.Fatalf("Evaluate prompt runner activation implementation entry start blocked case: %v", err)
	}
	if len(startBlocked.BlockedReasons) != 3 ||
		!strings.Contains(strings.Join(startBlocked.BlockedReasons, ","), "prompt_runner_activation_implementation_entry_model_runner_start_enabled") ||
		!strings.Contains(strings.Join(startBlocked.BlockedReasons, ","), "prompt_runner_activation_implementation_entry_no_store_policy_not_ready") ||
		!strings.Contains(strings.Join(startBlocked.BlockedReasons, ","), "prompt_runner_activation_implementation_entry_activation_payload_storage_enabled") ||
		startBlocked.PromptRunnerActivationImplementationEntryAllowed ||
		startBlocked.PromptRunnerActivationImplementationEntryStartsRunner ||
		startBlocked.StoresPromptRunnerActivationImplementationEntryPayload {
		t.Fatalf("unexpected start blocked prompt runner activation implementation entry report: %#v", startBlocked)
	}

	data, err := json.Marshal(report)
	if err != nil {
		t.Fatalf("marshal prompt runner activation implementation entry report: %v", err)
	}
	body := string(data)
	for _, forbidden := range []string{"demo-secret", "sk-testsecret", `"prompt"`, `"message"`, `"rawInput"`, `"rawOutput"`, `"toolOutput"`, `"content"`, `"cost"`} {
		if strings.Contains(body, forbidden) {
			t.Fatalf("prompt runner activation implementation entry report leaked forbidden field/value %q: %s", forbidden, body)
		}
	}

	for name, request := range map[string]ACPPromptRunnerActivationImplementationEntryRequest{
		"max turn requests":                {MaxTurnRequests: -1},
		"tool call budget":                 {ToolCallBudget: -1},
		"event count":                      {EventCount: -1},
		"pending update count":             {PendingUpdateCount: -1},
		"pending permission request count": {PendingPermissionRequestCount: -1},
	} {
		if _, err := NewACPPromptRunnerActivationImplementationEntry().Evaluate(request); err == nil {
			t.Fatalf("expected negative %s error", name)
		}
	}

	srv := NewServer("test")
	sessionID := createSessionForTest(t, srv)
	if _, err := srv.NewPromptRunnerActivationImplementationEntryReport(ACPPromptRunnerActivationImplementationEntryRequest{SessionID: "missing-session"}); err == nil {
		t.Fatal("expected unknown session error")
	}
	if _, err := srv.NewPromptRunnerActivationImplementationEntryReport(ACPPromptRunnerActivationImplementationEntryRequest{
		SessionID:    sessionID,
		AdapterRunID: "missing-run",
	}); err == nil {
		t.Fatal("expected adapter run mismatch error")
	}
	run, err := srv.beginPromptRun(sessionID, json.RawMessage(`"prompt-1"`))
	if err != nil {
		t.Fatalf("beginPromptRun: %v", err)
	}
	defer func() {
		_, _, _ = srv.finishPromptRun(sessionID, run.ID, StopReasonRefusal, "prompt_run_registry_non_executing_skeleton")
	}()
	report, err = srv.NewPromptRunnerActivationImplementationEntryReport(ACPPromptRunnerActivationImplementationEntryRequest{
		SessionID:    sessionID,
		AdapterRunID: run.ID,
	})
	if err != nil {
		t.Fatalf("NewPromptRunnerActivationImplementationEntryReport: %v", err)
	}
	if !report.PromptRunnerActivationImplementationEntrySkeleton ||
		report.SessionID != sessionID ||
		report.AdapterRunID != run.ID ||
		report.PromptRunnerActivationImplementationEntryBlockedReasonCount != 7 ||
		report.PromptRunnerActivationImplementationEntryCheckCount != 27 ||
		report.PromptRunnerActivationImplementationEntryStartsRunner ||
		report.PromptRunnerActivationImplementationEntryPassesControl ||
		report.EmitsPromptRunnerActivationImplementationEntryContent ||
		report.StoresPromptRunnerActivationImplementationEntryPayload {
		t.Fatalf("unexpected server prompt runner activation implementation entry report: %#v", report)
	}
}

func TestACPPromptRunnerNoOpActivationHarnessReportsBlockedChecks(t *testing.T) {
	report, err := NewACPPromptRunnerNoOpActivationHarness().Evaluate(ACPPromptRunnerNoOpActivationHarnessRequest{
		SessionID:                     "session-1",
		AdapterRunID:                  "run-1",
		Source:                        MethodSessionPrompt,
		StopReason:                    StopReasonRefusal,
		MaxTurnRequests:               4,
		ToolCallBudget:                2,
		EventCount:                    3,
		PendingUpdateCount:            1,
		PendingPermissionRequestCount: 1,
	})
	if err != nil {
		t.Fatalf("Evaluate prompt runner no-op activation harness: %v", err)
	}
	if report.Mode != "non_executing_prompt_runner_noop_activation_harness" ||
		report.SessionID != "session-1" ||
		report.AdapterRunID != "run-1" ||
		report.Source != MethodSessionPrompt ||
		report.StopReason != StopReasonRefusal ||
		report.Readiness != "noop_activation_harness_blocked" ||
		!report.Ready ||
		report.SafeSummary != "prompt runner no-op activation harness fixture blocked" ||
		len(report.BlockedReasons) != 10 ||
		len(report.HarnessChecks) != 23 ||
		report.ImplementationEntryReadiness != "activation_implementation_entry_blocked" ||
		report.ImplementationEntryBlockedReasonCount != 7 ||
		report.NoOpHarnessSwitchEnabled ||
		report.NoOpAdapterWiringReady ||
		report.NoOpRollbackBindingReady ||
		report.NoOpAuditBindingReady ||
		report.NoOpUpdateBindingReady ||
		report.NoOpCancelBindingReady ||
		report.NoOpPermissionBoundaryReady ||
		report.NoOpResultEnvelopeReady ||
		report.NoOpCompletionPolicyReady ||
		report.MaxTurnRequests != 4 ||
		report.ToolCallBudget != 2 ||
		report.EventCount != 3 ||
		report.PendingUpdateCount != 1 ||
		report.PendingPermissionRequestCount != 1 ||
		report.PromptRunnerNoOpActivationHarnessReady ||
		!report.PromptRunnerNoOpActivationHarnessSkeleton ||
		report.PromptRunnerNoOpActivationHarnessAllowed ||
		report.PromptRunnerNoOpActivationHarnessMethodCallable ||
		!report.PromptRunnerNoOpActivationHarnessEvaluatesImplementationEntry ||
		report.PromptRunnerNoOpActivationHarnessImplementationEntryReady ||
		report.PromptRunnerNoOpActivationHarnessSwitchEnabled ||
		report.PromptRunnerNoOpActivationHarnessAdapterWiringReady ||
		report.PromptRunnerNoOpActivationHarnessRollbackBindingReady ||
		report.PromptRunnerNoOpActivationHarnessAuditBindingReady ||
		report.PromptRunnerNoOpActivationHarnessUpdateBindingReady ||
		report.PromptRunnerNoOpActivationHarnessCancelBindingReady ||
		report.PromptRunnerNoOpActivationHarnessPermissionBoundaryReady ||
		report.PromptRunnerNoOpActivationHarnessResultEnvelopeReady ||
		report.PromptRunnerNoOpActivationHarnessCompletionPolicyReady ||
		!report.PromptRunnerNoOpActivationHarnessNoStorePolicyReady ||
		report.PromptRunnerNoOpActivationHarnessBlockedReasonCount != 10 ||
		report.PromptRunnerNoOpActivationHarnessCheckCount != 23 ||
		report.PromptRunnerNoOpActivationHarnessSummaryCount != 1 ||
		report.PromptRunnerNoOpActivationHarnessStartsRunner ||
		report.PromptRunnerNoOpActivationHarnessPassesControl ||
		report.PromptRunnerNoOpActivationHarnessCallsModelRunner ||
		report.PromptRunnerNoOpActivationHarnessCallsToolRunner ||
		report.PromptRunnerNoOpActivationHarnessStartsModelRunner ||
		report.PromptRunnerNoOpActivationHarnessStartsToolRunner ||
		report.EmitsPromptRunnerNoOpActivationHarnessContent ||
		report.CallsModelRunner ||
		report.CallsToolRunner ||
		report.StartsModelRunner ||
		report.StartsToolRunner ||
		report.ModelExecutionStartEnabled ||
		report.ToolExecutionStartEnabled ||
		!report.Redacted {
		t.Fatalf("unexpected prompt runner no-op activation harness report: %#v", report)
	}
	for index, expected := range []struct {
		condition     string
		requiredState string
		actualState   string
		ready         bool
		reason        string
	}{
		{"activation_implementation_entry", "ready", "not_ready", false, "prompt_runner_noop_activation_harness_implementation_entry_not_ready"},
		{"no_op_harness_switch", "enabled", "disabled", false, "prompt_runner_noop_activation_harness_switch_disabled"},
		{"no_op_adapter_wiring", "ready", "not_ready", false, "prompt_runner_noop_activation_harness_adapter_wiring_not_ready"},
	} {
		check := report.HarnessChecks[index]
		if check.Condition != expected.condition ||
			check.RequiredState != expected.requiredState ||
			check.ActualState != expected.actualState ||
			check.Ready != expected.ready ||
			check.BlockedReason != expected.reason {
			t.Fatalf("unexpected prompt runner no-op activation harness check %d: %#v", index, check)
		}
	}
	blockedReasons := strings.Join(report.BlockedReasons, ",")
	for _, reason := range []string{
		"prompt_runner_noop_activation_harness_implementation_entry_not_ready",
		"prompt_runner_noop_activation_harness_switch_disabled",
		"prompt_runner_noop_activation_harness_adapter_wiring_not_ready",
		"prompt_runner_noop_activation_harness_rollback_binding_not_ready",
		"prompt_runner_noop_activation_harness_audit_binding_not_ready",
		"prompt_runner_noop_activation_harness_update_binding_not_ready",
		"prompt_runner_noop_activation_harness_cancel_binding_not_ready",
		"prompt_runner_noop_activation_harness_permission_boundary_not_ready",
		"prompt_runner_noop_activation_harness_result_envelope_not_ready",
		"prompt_runner_noop_activation_harness_completion_policy_not_ready",
	} {
		if !strings.Contains(blockedReasons, reason) {
			t.Fatalf("prompt runner no-op activation harness missing blocked reason %q: %#v", reason, report.BlockedReasons)
		}
	}
	if report.ExecutesPrompt || report.ExecutesTools || report.WritesFiles ||
		report.StoresPromptContent || report.StoresMessageBody || report.StoresEventData ||
		report.StoresAuditInput || report.StoresRunnerInput || report.StoresModelInput ||
		report.StoresToolInput || report.StoresExecutionHandoffPayload ||
		report.StoresExecutionBudget || report.StoresRunnerEventPayload ||
		report.StoresModelRunnerEventPayload || report.StoresToolRunnerEventPayload ||
		report.StoresStopReasonPayload || report.StoresFinalResponsePayload ||
		report.StoresRunnerExecutionPayload || report.StoresPromptRunnerActivationPayload ||
		report.StoresPromptRunnerActivationAuditPayload ||
		report.StoresPromptRunnerActivationKillSwitchBindingPayload ||
		report.StoresPromptRunnerActivationReadinessMatrixPayload ||
		report.StoresPromptRunnerActivationDryRunUnlockPolicyPayload ||
		report.StoresPromptRunnerActivationImplementationEntryPayload ||
		report.StoresPromptRunnerNoOpActivationHarnessPayload ||
		report.StoresToolOutput || report.StoresRawInput || report.StoresRawOutput ||
		report.StoresUsageCost || report.StoresDiffContent || report.StoresFileContent ||
		report.StoresStdoutStderr {
		t.Fatalf("prompt runner no-op activation harness report must stay non-executing and non-storing: %#v", report)
	}

	readyReport, err := NewACPPromptRunnerNoOpActivationHarness().Evaluate(ACPPromptRunnerNoOpActivationHarnessRequest{
		KillSwitchConfigState:             "off",
		ActivationSwitchEnabled:           true,
		ModelRunnerSwitchEnabled:          true,
		ToolRunnerSwitchEnabled:           true,
		RollbackSwitchEnabled:             true,
		ImplementationSwitchEnabled:       true,
		RollbackPlanReady:                 true,
		LocalOnlyBoundaryReady:            true,
		OperatorConfirmationBoundaryReady: true,
		TestGateReady:                     true,
		NoOpHarnessSwitchEnabled:          true,
		NoOpAdapterWiringReady:            true,
		NoOpRollbackBindingReady:          true,
		NoOpAuditBindingReady:             true,
		NoOpUpdateBindingReady:            true,
		NoOpCancelBindingReady:            true,
		NoOpPermissionBoundaryReady:       true,
		NoOpResultEnvelopeReady:           true,
		NoOpCompletionPolicyReady:         true,
	})
	if err != nil {
		t.Fatalf("Evaluate prompt runner no-op activation harness ready case: %v", err)
	}
	if readyReport.Readiness != "noop_activation_harness_ready" ||
		len(readyReport.BlockedReasons) != 0 ||
		!readyReport.PromptRunnerNoOpActivationHarnessReady ||
		!readyReport.PromptRunnerNoOpActivationHarnessAllowed ||
		readyReport.PromptRunnerNoOpActivationHarnessMethodCallable ||
		!readyReport.PromptRunnerNoOpActivationHarnessImplementationEntryReady ||
		!readyReport.PromptRunnerNoOpActivationHarnessSwitchEnabled ||
		!readyReport.PromptRunnerNoOpActivationHarnessAdapterWiringReady ||
		!readyReport.PromptRunnerNoOpActivationHarnessRollbackBindingReady ||
		!readyReport.PromptRunnerNoOpActivationHarnessAuditBindingReady ||
		!readyReport.PromptRunnerNoOpActivationHarnessUpdateBindingReady ||
		!readyReport.PromptRunnerNoOpActivationHarnessCancelBindingReady ||
		!readyReport.PromptRunnerNoOpActivationHarnessPermissionBoundaryReady ||
		!readyReport.PromptRunnerNoOpActivationHarnessResultEnvelopeReady ||
		!readyReport.PromptRunnerNoOpActivationHarnessCompletionPolicyReady ||
		!readyReport.PromptRunnerNoOpActivationHarnessNoStorePolicyReady ||
		readyReport.PromptRunnerNoOpActivationHarnessStartsRunner ||
		readyReport.PromptRunnerNoOpActivationHarnessPassesControl ||
		readyReport.StartsModelRunner ||
		readyReport.StartsToolRunner ||
		readyReport.CallsModelRunner ||
		readyReport.CallsToolRunner ||
		readyReport.StoresPromptRunnerNoOpActivationHarnessPayload {
		t.Fatalf("unexpected ready prompt runner no-op activation harness report: %#v", readyReport)
	}
	startBlocked, err := NewACPPromptRunnerNoOpActivationHarness().Evaluate(ACPPromptRunnerNoOpActivationHarnessRequest{
		KillSwitchConfigState:             "off",
		RollbackSwitchEnabled:             true,
		ImplementationSwitchEnabled:       true,
		RollbackPlanReady:                 true,
		LocalOnlyBoundaryReady:            true,
		OperatorConfirmationBoundaryReady: true,
		TestGateReady:                     true,
		NoOpHarnessSwitchEnabled:          true,
		NoOpAdapterWiringReady:            true,
		NoOpRollbackBindingReady:          true,
		NoOpAuditBindingReady:             true,
		NoOpUpdateBindingReady:            true,
		NoOpCancelBindingReady:            true,
		NoOpPermissionBoundaryReady:       true,
		NoOpResultEnvelopeReady:           true,
		NoOpCompletionPolicyReady:         true,
		ModelRunnerStartEnabled:           true,
		NoOpHarnessPayloadStorageEnabled:  true,
	})
	if err != nil {
		t.Fatalf("Evaluate prompt runner no-op activation harness start blocked case: %v", err)
	}
	if len(startBlocked.BlockedReasons) != 4 ||
		!strings.Contains(strings.Join(startBlocked.BlockedReasons, ","), "prompt_runner_noop_activation_harness_implementation_entry_not_ready") ||
		!strings.Contains(strings.Join(startBlocked.BlockedReasons, ","), "prompt_runner_noop_activation_harness_no_store_policy_not_ready") ||
		!strings.Contains(strings.Join(startBlocked.BlockedReasons, ","), "prompt_runner_noop_activation_harness_model_runner_start_enabled") ||
		!strings.Contains(strings.Join(startBlocked.BlockedReasons, ","), "prompt_runner_noop_activation_harness_payload_storage_enabled") ||
		startBlocked.PromptRunnerNoOpActivationHarnessAllowed ||
		startBlocked.PromptRunnerNoOpActivationHarnessStartsRunner ||
		startBlocked.StoresPromptRunnerNoOpActivationHarnessPayload {
		t.Fatalf("unexpected start blocked prompt runner no-op activation harness report: %#v", startBlocked)
	}

	data, err := json.Marshal(report)
	if err != nil {
		t.Fatalf("marshal prompt runner no-op activation harness report: %v", err)
	}
	body := string(data)
	for _, forbidden := range []string{"demo-secret", "sk-testsecret", `"prompt"`, `"message"`, `"rawInput"`, `"rawOutput"`, `"toolOutput"`, `"content"`, `"cost"`} {
		if strings.Contains(body, forbidden) {
			t.Fatalf("prompt runner no-op activation harness report leaked forbidden field/value %q: %s", forbidden, body)
		}
	}

	for name, request := range map[string]ACPPromptRunnerNoOpActivationHarnessRequest{
		"max turn requests":                {MaxTurnRequests: -1},
		"tool call budget":                 {ToolCallBudget: -1},
		"event count":                      {EventCount: -1},
		"pending update count":             {PendingUpdateCount: -1},
		"pending permission request count": {PendingPermissionRequestCount: -1},
	} {
		if _, err := NewACPPromptRunnerNoOpActivationHarness().Evaluate(request); err == nil {
			t.Fatalf("expected negative %s error", name)
		}
	}

	srv := NewServer("test")
	sessionID := createSessionForTest(t, srv)
	if _, err := srv.NewPromptRunnerNoOpActivationHarnessReport(ACPPromptRunnerNoOpActivationHarnessRequest{SessionID: "missing-session"}); err == nil {
		t.Fatal("expected unknown session error")
	}
	if _, err := srv.NewPromptRunnerNoOpActivationHarnessReport(ACPPromptRunnerNoOpActivationHarnessRequest{
		SessionID:    sessionID,
		AdapterRunID: "missing-run",
	}); err == nil {
		t.Fatal("expected adapter run mismatch error")
	}
	run, err := srv.beginPromptRun(sessionID, json.RawMessage(`"prompt-1"`))
	if err != nil {
		t.Fatalf("beginPromptRun: %v", err)
	}
	defer func() {
		_, _, _ = srv.finishPromptRun(sessionID, run.ID, StopReasonRefusal, "prompt_run_registry_non_executing_skeleton")
	}()
	report, err = srv.NewPromptRunnerNoOpActivationHarnessReport(ACPPromptRunnerNoOpActivationHarnessRequest{
		SessionID:    sessionID,
		AdapterRunID: run.ID,
	})
	if err != nil {
		t.Fatalf("NewPromptRunnerNoOpActivationHarnessReport: %v", err)
	}
	if !report.PromptRunnerNoOpActivationHarnessSkeleton ||
		report.SessionID != sessionID ||
		report.AdapterRunID != run.ID ||
		report.PromptRunnerNoOpActivationHarnessBlockedReasonCount != 10 ||
		report.PromptRunnerNoOpActivationHarnessCheckCount != 23 ||
		report.PromptRunnerNoOpActivationHarnessStartsRunner ||
		report.PromptRunnerNoOpActivationHarnessPassesControl ||
		report.EmitsPromptRunnerNoOpActivationHarnessContent ||
		report.StoresPromptRunnerNoOpActivationHarnessPayload {
		t.Fatalf("unexpected server prompt runner no-op activation harness report: %#v", report)
	}
}

func TestACPPromptRunnerRealRunReadinessReviewReportsBlockedChecks(t *testing.T) {
	report, err := NewACPPromptRunnerRealRunReadinessReview().Evaluate(ACPPromptRunnerRealRunReadinessReviewRequest{
		SessionID:                     "session-1",
		AdapterRunID:                  "run-1",
		Source:                        MethodSessionPrompt,
		StopReason:                    StopReasonRefusal,
		MaxTurnRequests:               8,
		ToolCallBudget:                5,
		EventCount:                    2,
		PendingUpdateCount:            1,
		PendingPermissionRequestCount: 0,
	})
	if err != nil {
		t.Fatalf("Evaluate prompt runner real-run readiness review: %v", err)
	}
	if report.Mode != "non_executing_prompt_runner_real_run_readiness_review" ||
		report.SessionID != "session-1" ||
		report.AdapterRunID != "run-1" ||
		report.Source != MethodSessionPrompt ||
		report.StopReason != StopReasonRefusal ||
		report.Readiness != "real_run_readiness_review_blocked" ||
		!report.Ready ||
		report.SafeSummary != "prompt runner real-run readiness review fixture blocked" ||
		len(report.BlockedReasons) != 11 ||
		len(report.ReviewChecks) != 34 ||
		report.NoOpResponseFlushBridgeReadiness != "noop_response_flush_bridge_blocked" ||
		report.NoOpResponseFlushBridgeBlockedReasonCount != 8 ||
		report.NoOpResponseFlushBridgeCheckCount != 30 ||
		report.KillSwitchState != "engaged" ||
		!report.KillSwitchEngaged ||
		report.RealRunReadinessReviewSwitchEnabled ||
		report.ActivationSwitchEnabled ||
		report.ImplementationSwitchEnabled ||
		report.RollbackSwitchEnabled ||
		report.RollbackPlanReady ||
		report.LocalOnlyBoundaryReady ||
		report.OperatorConfirmationBoundaryReady ||
		report.TestGateReady ||
		report.RegressionGateReady ||
		!report.RemoteEndpointClosed ||
		report.MaxTurnRequests != 8 ||
		report.ToolCallBudget != 5 ||
		report.EventCount != 2 ||
		report.PendingUpdateCount != 1 ||
		report.PendingPermissionRequestCount != 0 ||
		report.PromptRunnerRealRunReadinessReviewReady ||
		!report.PromptRunnerRealRunReadinessReviewSkeleton ||
		report.PromptRunnerRealRunReadinessReviewAllowed ||
		report.PromptRunnerRealRunReadinessReviewMethodCallable ||
		!report.PromptRunnerRealRunReadinessReviewEvaluatesResponseFlushBridge ||
		report.PromptRunnerRealRunReadinessReviewResponseFlushBridgeReady ||
		report.PromptRunnerRealRunReadinessReviewSwitchEnabled ||
		report.PromptRunnerRealRunReadinessReviewKillSwitchDisengaged ||
		report.PromptRunnerRealRunReadinessReviewActivationSwitchEnabled ||
		report.PromptRunnerRealRunReadinessReviewImplementationSwitchEnabled ||
		report.PromptRunnerRealRunReadinessReviewRollbackSwitchEnabled ||
		report.PromptRunnerRealRunReadinessReviewRollbackPlanReady ||
		report.PromptRunnerRealRunReadinessReviewLocalOnlyBoundaryReady ||
		report.PromptRunnerRealRunReadinessReviewOperatorConfirmation ||
		report.PromptRunnerRealRunReadinessReviewTestGateReady ||
		report.PromptRunnerRealRunReadinessReviewRegressionGateReady ||
		!report.PromptRunnerRealRunReadinessReviewRemoteEndpointClosed ||
		!report.PromptRunnerRealRunReadinessReviewNoStorePolicyReady ||
		report.PromptRunnerRealRunReadinessReviewBlockedReasonCount != 11 ||
		report.PromptRunnerRealRunReadinessReviewCheckCount != 34 ||
		report.PromptRunnerRealRunReadinessReviewSummaryCount != 1 ||
		report.PromptRunnerRealRunReadinessReviewStartsRunner ||
		report.PromptRunnerRealRunReadinessReviewPassesControl ||
		report.PromptRunnerRealRunReadinessReviewCallsModelRunner ||
		report.PromptRunnerRealRunReadinessReviewCallsToolRunner ||
		report.PromptRunnerRealRunReadinessReviewStartsModelRunner ||
		report.PromptRunnerRealRunReadinessReviewStartsToolRunner ||
		report.PromptRunnerRealRunReadinessReviewFlushesPendingResponse ||
		report.PromptRunnerRealRunReadinessReviewCompletesPrompt ||
		report.PromptRunnerRealRunReadinessReviewDispatchesClientResponse ||
		report.EmitsPromptRunnerRealRunReadinessReviewContent ||
		report.CallsModelRunner ||
		report.CallsToolRunner ||
		report.StartsModelRunner ||
		report.StartsToolRunner ||
		report.ModelExecutionStartEnabled ||
		report.ToolExecutionStartEnabled ||
		!report.Redacted {
		t.Fatalf("unexpected prompt runner real-run readiness review report: %#v", report)
	}
	for index, expected := range []struct {
		condition     string
		requiredState string
		actualState   string
		ready         bool
		reason        string
	}{
		{"no_op_response_flush_bridge", "ready", "not_ready", false, "prompt_runner_real_run_readiness_review_response_flush_bridge_not_ready"},
		{"real_run_readiness_review_switch", "enabled", "disabled", false, "prompt_runner_real_run_readiness_review_switch_disabled"},
		{"kill_switch_state", "disengaged", "engaged", false, "prompt_runner_real_run_readiness_review_kill_switch_engaged"},
	} {
		check := report.ReviewChecks[index]
		if check.Condition != expected.condition ||
			check.RequiredState != expected.requiredState ||
			check.ActualState != expected.actualState ||
			check.Ready != expected.ready ||
			!check.BlocksReview ||
			check.BlockedReason != expected.reason {
			t.Fatalf("unexpected prompt runner real-run readiness review check %d: %#v", index, check)
		}
	}
	blockedReasons := strings.Join(report.BlockedReasons, ",")
	for _, reason := range []string{
		"prompt_runner_real_run_readiness_review_response_flush_bridge_not_ready",
		"prompt_runner_real_run_readiness_review_switch_disabled",
		"prompt_runner_real_run_readiness_review_kill_switch_engaged",
		"prompt_runner_real_run_readiness_review_activation_switch_disabled",
		"prompt_runner_real_run_readiness_review_implementation_switch_disabled",
		"prompt_runner_real_run_readiness_review_rollback_switch_disabled",
		"prompt_runner_real_run_readiness_review_rollback_plan_not_ready",
		"prompt_runner_real_run_readiness_review_local_only_boundary_not_ready",
		"prompt_runner_real_run_readiness_review_operator_confirmation_not_ready",
		"prompt_runner_real_run_readiness_review_test_gate_not_ready",
		"prompt_runner_real_run_readiness_review_regression_gate_not_ready",
	} {
		if !strings.Contains(blockedReasons, reason) {
			t.Fatalf("prompt runner real-run readiness review missing blocked reason %q: %#v", reason, report.BlockedReasons)
		}
	}
	if report.ExecutesPrompt || report.ExecutesTools || report.WritesFiles ||
		report.StoresPromptContent || report.StoresMessageBody || report.StoresEventData ||
		report.StoresAuditInput || report.StoresRunnerInput || report.StoresModelInput ||
		report.StoresToolInput || report.StoresExecutionHandoffPayload ||
		report.StoresExecutionBudget || report.StoresRunnerEventPayload ||
		report.StoresModelRunnerEventPayload || report.StoresToolRunnerEventPayload ||
		report.StoresStopReasonPayload || report.StoresFinalResponsePayload ||
		report.StoresRunnerExecutionPayload || report.StoresPromptRunnerActivationPayload ||
		report.StoresPromptRunnerActivationAuditPayload ||
		report.StoresPromptRunnerActivationKillSwitchBindingPayload ||
		report.StoresPromptRunnerActivationReadinessMatrixPayload ||
		report.StoresPromptRunnerActivationDryRunUnlockPolicyPayload ||
		report.StoresPromptRunnerActivationImplementationEntryPayload ||
		report.StoresPromptRunnerNoOpActivationHarnessPayload ||
		report.StoresPromptRunnerNoOpEventUpdateBridgePayload ||
		report.StoresPromptRunnerNoOpResponseFlushBridgePayload ||
		report.StoresPromptRunnerRealRunReadinessReviewPayload ||
		report.StoresToolOutput || report.StoresRawInput || report.StoresRawOutput ||
		report.StoresUsageCost || report.StoresDiffContent || report.StoresFileContent ||
		report.StoresStdoutStderr {
		t.Fatalf("prompt runner real-run readiness review report must stay non-executing and non-storing: %#v", report)
	}

	readyRequest := ACPPromptRunnerRealRunReadinessReviewRequest{
		KillSwitchConfigState:               "off",
		ActivationSwitchEnabled:             true,
		ModelRunnerSwitchEnabled:            true,
		ToolRunnerSwitchEnabled:             true,
		RollbackSwitchEnabled:               true,
		ImplementationSwitchEnabled:         true,
		RollbackPlanReady:                   true,
		LocalOnlyBoundaryReady:              true,
		OperatorConfirmationBoundaryReady:   true,
		TestGateReady:                       true,
		NoOpHarnessSwitchEnabled:            true,
		NoOpAdapterWiringReady:              true,
		NoOpRollbackBindingReady:            true,
		NoOpAuditBindingReady:               true,
		NoOpUpdateBindingReady:              true,
		NoOpCancelBindingReady:              true,
		NoOpPermissionBoundaryReady:         true,
		NoOpResultEnvelopeReady:             true,
		NoOpCompletionPolicyReady:           true,
		NoOpEventBridgeSwitchEnabled:        true,
		NoOpEventSequenceReady:              true,
		NoOpUpdateEnvelopeReady:             true,
		NoOpCompletionEnvelopeReady:         true,
		NoOpCancelEnvelopeReady:             true,
		NoOpUpdateRedactionReady:            true,
		NoOpCompletionStopReasonReady:       true,
		NoOpCancelStopReasonReady:           true,
		NoOpResponseFlushSwitchEnabled:      true,
		PendingResponseFlushReady:           true,
		CompletionFlushReady:                true,
		CancelledFlushReady:                 true,
		ResponseFlushRedactionReady:         true,
		ResponseFlushStopReasonReady:        true,
		ResponseFlushMetaEnvelopeReady:      true,
		RealRunReadinessReviewSwitchEnabled: true,
		RegressionGateReady:                 true,
	}
	readyReport, err := NewACPPromptRunnerRealRunReadinessReview().Evaluate(readyRequest)
	if err != nil {
		t.Fatalf("Evaluate prompt runner real-run readiness review ready case: %v", err)
	}
	if readyReport.Readiness != "real_run_readiness_review_ready" ||
		readyReport.SafeSummary != "prompt runner real-run readiness review fixture ready" ||
		len(readyReport.BlockedReasons) != 0 ||
		readyReport.NoOpResponseFlushBridgeReadiness != "noop_response_flush_bridge_ready" ||
		readyReport.NoOpResponseFlushBridgeBlockedReasonCount != 0 ||
		!readyReport.PromptRunnerRealRunReadinessReviewReady ||
		!readyReport.PromptRunnerRealRunReadinessReviewAllowed ||
		readyReport.PromptRunnerRealRunReadinessReviewMethodCallable ||
		!readyReport.PromptRunnerRealRunReadinessReviewResponseFlushBridgeReady ||
		!readyReport.PromptRunnerRealRunReadinessReviewSwitchEnabled ||
		!readyReport.PromptRunnerRealRunReadinessReviewKillSwitchDisengaged ||
		!readyReport.PromptRunnerRealRunReadinessReviewActivationSwitchEnabled ||
		!readyReport.PromptRunnerRealRunReadinessReviewImplementationSwitchEnabled ||
		!readyReport.PromptRunnerRealRunReadinessReviewRollbackSwitchEnabled ||
		!readyReport.PromptRunnerRealRunReadinessReviewRollbackPlanReady ||
		!readyReport.PromptRunnerRealRunReadinessReviewLocalOnlyBoundaryReady ||
		!readyReport.PromptRunnerRealRunReadinessReviewOperatorConfirmation ||
		!readyReport.PromptRunnerRealRunReadinessReviewTestGateReady ||
		!readyReport.PromptRunnerRealRunReadinessReviewRegressionGateReady ||
		!readyReport.PromptRunnerRealRunReadinessReviewRemoteEndpointClosed ||
		!readyReport.PromptRunnerRealRunReadinessReviewNoStorePolicyReady ||
		readyReport.PromptRunnerRealRunReadinessReviewStartsRunner ||
		readyReport.PromptRunnerRealRunReadinessReviewPassesControl ||
		readyReport.PromptRunnerRealRunReadinessReviewFlushesPendingResponse ||
		readyReport.PromptRunnerRealRunReadinessReviewCompletesPrompt ||
		readyReport.PromptRunnerRealRunReadinessReviewDispatchesClientResponse ||
		readyReport.EmitsPromptRunnerRealRunReadinessReviewContent ||
		readyReport.StoresPromptRunnerRealRunReadinessReviewPayload {
		t.Fatalf("unexpected ready prompt runner real-run readiness review report: %#v", readyReport)
	}
	blockedRequest := readyRequest
	blockedRequest.ModelRunnerStartEnabled = true
	blockedRequest.RealRunReadinessReviewPayloadStorageEnabled = true
	blockedReport, err := NewACPPromptRunnerRealRunReadinessReview().Evaluate(blockedRequest)
	if err != nil {
		t.Fatalf("Evaluate prompt runner real-run readiness review blocked case: %v", err)
	}
	blockedReasons = strings.Join(blockedReport.BlockedReasons, ",")
	if len(blockedReport.BlockedReasons) != 4 ||
		!strings.Contains(blockedReasons, "prompt_runner_real_run_readiness_review_response_flush_bridge_not_ready") ||
		!strings.Contains(blockedReasons, "prompt_runner_real_run_readiness_review_no_store_policy_not_ready") ||
		!strings.Contains(blockedReasons, "prompt_runner_real_run_readiness_review_model_runner_start_enabled") ||
		!strings.Contains(blockedReasons, "prompt_runner_real_run_readiness_review_payload_storage_enabled") ||
		blockedReport.PromptRunnerRealRunReadinessReviewAllowed ||
		blockedReport.PromptRunnerRealRunReadinessReviewStartsRunner ||
		blockedReport.PromptRunnerRealRunReadinessReviewCallsModelRunner ||
		blockedReport.StoresPromptRunnerRealRunReadinessReviewPayload {
		t.Fatalf("unexpected blocked prompt runner real-run readiness review report: %#v", blockedReport)
	}

	data, err := json.Marshal(report)
	if err != nil {
		t.Fatalf("marshal prompt runner real-run readiness review report: %v", err)
	}
	body := string(data)
	for _, forbidden := range []string{"demo-secret", "sk-testsecret", `"prompt"`, `"message"`, `"rawInput"`, `"rawOutput"`, `"toolOutput"`, `"content"`, `"cost"`} {
		if strings.Contains(body, forbidden) {
			t.Fatalf("prompt runner real-run readiness review report leaked forbidden field/value %q: %s", forbidden, body)
		}
	}
	for name, request := range map[string]ACPPromptRunnerRealRunReadinessReviewRequest{
		"max turn requests":                {MaxTurnRequests: -1},
		"tool call budget":                 {ToolCallBudget: -1},
		"event count":                      {EventCount: -1},
		"pending update count":             {PendingUpdateCount: -1},
		"pending permission request count": {PendingPermissionRequestCount: -1},
	} {
		if _, err := NewACPPromptRunnerRealRunReadinessReview().Evaluate(request); err == nil {
			t.Fatalf("expected negative %s error", name)
		}
	}

	srv := NewServer("test")
	sessionID := createSessionForTest(t, srv)
	if _, err := srv.NewPromptRunnerRealRunReadinessReviewReport(ACPPromptRunnerRealRunReadinessReviewRequest{SessionID: "missing-session"}); err == nil {
		t.Fatal("expected unknown session error")
	}
	if _, err := srv.NewPromptRunnerRealRunReadinessReviewReport(ACPPromptRunnerRealRunReadinessReviewRequest{
		SessionID:    sessionID,
		AdapterRunID: "missing-run",
	}); err == nil {
		t.Fatal("expected adapter run mismatch error")
	}
	run, err := srv.beginPromptRun(sessionID, json.RawMessage(`"prompt-1"`))
	if err != nil {
		t.Fatalf("beginPromptRun: %v", err)
	}
	defer func() {
		_, _, _ = srv.finishPromptRun(sessionID, run.ID, StopReasonRefusal, "prompt_run_registry_non_executing_skeleton")
	}()
	report, err = srv.NewPromptRunnerRealRunReadinessReviewReport(ACPPromptRunnerRealRunReadinessReviewRequest{
		SessionID:    sessionID,
		AdapterRunID: run.ID,
	})
	if err != nil {
		t.Fatalf("NewPromptRunnerRealRunReadinessReviewReport: %v", err)
	}
	if !report.PromptRunnerRealRunReadinessReviewSkeleton ||
		report.SessionID != sessionID ||
		report.AdapterRunID != run.ID ||
		report.PromptRunnerRealRunReadinessReviewBlockedReasonCount != 11 ||
		report.PromptRunnerRealRunReadinessReviewCheckCount != 34 ||
		report.PromptRunnerRealRunReadinessReviewStartsRunner ||
		report.PromptRunnerRealRunReadinessReviewPassesControl ||
		report.PromptRunnerRealRunReadinessReviewFlushesPendingResponse ||
		report.EmitsPromptRunnerRealRunReadinessReviewContent ||
		report.StoresPromptRunnerRealRunReadinessReviewPayload {
		t.Fatalf("unexpected server prompt runner real-run readiness review report: %#v", report)
	}
}
