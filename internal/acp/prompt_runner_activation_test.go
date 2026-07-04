package acp

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestACPPromptRunnerActivationGateReportsBlockedReadiness(t *testing.T) {
	report, err := NewACPPromptRunnerActivationGate().Evaluate(ACPPromptRunnerActivationRequest{
		SessionID:                     "session-1",
		AdapterRunID:                  "run-1",
		Source:                        MethodSessionPrompt,
		StopReason:                    StopReasonCancelled,
		MaxTurnRequests:               4,
		ToolCallBudget:                2,
		EventCount:                    3,
		PendingUpdateCount:            1,
		PendingPermissionRequestCount: 1,
	})
	if err != nil {
		t.Fatalf("Evaluate prompt runner activation gate: %v", err)
	}
	if report.Mode != "non_executing_prompt_runner_activation_gate" ||
		report.SessionID != "session-1" ||
		report.AdapterRunID != "run-1" ||
		report.Source != MethodSessionPrompt ||
		report.StopReason != StopReasonCancelled ||
		report.Readiness != "activation_blocked" ||
		report.Ready ||
		report.SafeSummary != "prompt runner activation gate skeleton blocked" ||
		len(report.BlockedReasons) != 4 ||
		report.MaxTurnRequests != 4 ||
		report.ToolCallBudget != 2 ||
		report.EventCount != 3 ||
		report.PendingUpdateCount != 1 ||
		report.PendingPermissionRequestCount != 1 ||
		!report.PromptRunnerActivationGateReady ||
		!report.PromptRunnerActivationGateSkeleton ||
		!report.PromptRunnerActivationDryRunReady ||
		report.PromptRunnerActivationSwitchEnabled ||
		report.PromptRunnerActivationModelRunnerEnabled ||
		report.PromptRunnerActivationToolRunnerEnabled ||
		report.PromptRunnerActivationAllowed ||
		report.PromptRunnerActivationBlockedReasonCount != 4 ||
		report.PromptRunnerActivationSummaryCount != 1 ||
		report.PromptRunnerActivationStartsRunner ||
		report.PromptRunnerActivationPassesControlToRunner ||
		report.EmitsPromptRunnerActivationContent ||
		report.CallsModelRunner ||
		report.CallsToolRunner ||
		report.StartsModelRunner ||
		report.StartsToolRunner ||
		report.ModelExecutionStartEnabled ||
		report.ToolExecutionStartEnabled ||
		!report.Redacted {
		t.Fatalf("unexpected prompt runner activation report: %#v", report)
	}
	blockedReasons := strings.Join(report.BlockedReasons, ",")
	for _, reason := range []string{
		"prompt_runner_activation_disabled",
		"prompt_runner_model_activation_disabled",
		"prompt_runner_tool_activation_disabled",
		"prompt_runner_activation_payload_storage_disabled",
	} {
		if !strings.Contains(blockedReasons, reason) {
			t.Fatalf("prompt runner activation report missing blocked reason %q: %#v", reason, report.BlockedReasons)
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
		report.StoresToolOutput || report.StoresRawInput || report.StoresRawOutput ||
		report.StoresUsageCost || report.StoresDiffContent || report.StoresFileContent ||
		report.StoresStdoutStderr {
		t.Fatalf("prompt runner activation report must stay non-executing and non-storing: %#v", report)
	}
	data, err := json.Marshal(report)
	if err != nil {
		t.Fatalf("marshal prompt runner activation report: %v", err)
	}
	body := string(data)
	for _, forbidden := range []string{"demo-secret", "sk-testsecret", `"prompt"`, `"message"`, `"rawInput"`, `"rawOutput"`, `"toolOutput"`, `"content"`, `"cost"`} {
		if strings.Contains(body, forbidden) {
			t.Fatalf("prompt runner activation report leaked forbidden field/value %q: %s", forbidden, body)
		}
	}
	for name, request := range map[string]ACPPromptRunnerActivationRequest{
		"max turn requests":                {MaxTurnRequests: -1},
		"tool call budget":                 {ToolCallBudget: -1},
		"event count":                      {EventCount: -1},
		"pending update count":             {PendingUpdateCount: -1},
		"pending permission request count": {PendingPermissionRequestCount: -1},
	} {
		if _, err := NewACPPromptRunnerActivationGate().Evaluate(request); err == nil {
			t.Fatalf("expected negative %s error", name)
		}
	}

	srv := NewServer("test")
	sessionID := createSessionForTest(t, srv)
	if _, err := srv.NewPromptRunnerActivationReport(ACPPromptRunnerActivationRequest{SessionID: "missing-session"}); err == nil {
		t.Fatal("expected unknown session error")
	}
	if _, err := srv.NewPromptRunnerActivationReport(ACPPromptRunnerActivationRequest{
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
	report, err = srv.NewPromptRunnerActivationReport(ACPPromptRunnerActivationRequest{
		SessionID:                     sessionID,
		AdapterRunID:                  run.ID,
		StopReason:                    StopReasonCancelled,
		MaxTurnRequests:               2,
		ToolCallBudget:                1,
		EventCount:                    1,
		PendingUpdateCount:            1,
		PendingPermissionRequestCount: 0,
	})
	if err != nil {
		t.Fatalf("NewPromptRunnerActivationReport: %v", err)
	}
	if !report.PromptRunnerActivationGateReady ||
		!report.PromptRunnerActivationDryRunReady ||
		report.SessionID != sessionID ||
		report.AdapterRunID != run.ID ||
		report.StopReason != StopReasonCancelled ||
		report.MaxTurnRequests != 2 ||
		report.ToolCallBudget != 1 ||
		report.EventCount != 1 ||
		report.PendingUpdateCount != 1 ||
		report.PendingPermissionRequestCount != 0 ||
		report.PromptRunnerActivationAllowed ||
		report.PromptRunnerActivationStartsRunner ||
		report.PromptRunnerActivationPassesControlToRunner ||
		report.EmitsPromptRunnerActivationContent ||
		report.StoresPromptRunnerActivationPayload {
		t.Fatalf("unexpected server prompt runner activation report: %#v", report)
	}
}

func TestACPPromptRunnerActivationKillSwitchBindingReportsReadOnlyState(t *testing.T) {
	t.Setenv("ALARIC_TEST_ACP_KILL_SWITCH", "off")
	report, err := NewACPPromptRunnerActivationKillSwitchBinding().Evaluate(ACPPromptRunnerActivationKillSwitchBindingRequest{
		SessionID:                     "session-1",
		AdapterRunID:                  "run-1",
		Source:                        MethodSessionPrompt,
		StopReason:                    StopReasonCancelled,
		KillSwitchEnvVarName:          "ALARIC_TEST_ACP_KILL_SWITCH",
		MaxTurnRequests:               4,
		ToolCallBudget:                2,
		EventCount:                    3,
		PendingUpdateCount:            1,
		PendingPermissionRequestCount: 1,
	})
	if err != nil {
		t.Fatalf("Evaluate prompt runner activation kill-switch binding: %v", err)
	}
	if report.Mode != "non_executing_prompt_runner_activation_kill_switch_binding" ||
		report.SessionID != "session-1" ||
		report.AdapterRunID != "run-1" ||
		report.Source != MethodSessionPrompt ||
		report.StopReason != StopReasonCancelled ||
		report.Readiness != "kill_switch_binding_ready" ||
		!report.Ready ||
		report.SafeSummary != "prompt runner activation kill-switch binding fixture ready" ||
		len(report.BlockedReasons) != 3 ||
		report.KillSwitchState != "disengaged" ||
		report.KillSwitchStateSource != "environment" ||
		report.KillSwitchEnvVarName != "ALARIC_TEST_ACP_KILL_SWITCH" ||
		!report.KillSwitchEnvVarPresent ||
		report.KillSwitchConfigStateBound ||
		!report.KillSwitchEnvStateBound ||
		report.KillSwitchDefaultEngaged ||
		report.KillSwitchEngaged ||
		!report.KillSwitchBindingReadOnly ||
		report.MaxTurnRequests != 4 ||
		report.ToolCallBudget != 2 ||
		report.EventCount != 3 ||
		report.PendingUpdateCount != 1 ||
		report.PendingPermissionRequestCount != 1 ||
		!report.PromptRunnerActivationKillSwitchBindingReady ||
		!report.PromptRunnerActivationKillSwitchBindingSkeleton ||
		!report.PromptRunnerActivationKillSwitchStateBound ||
		!report.PromptRunnerActivationKillSwitchConfigProbeReady ||
		!report.PromptRunnerActivationKillSwitchEnvProbeReady ||
		report.PromptRunnerActivationKillSwitchConfigStateBound ||
		!report.PromptRunnerActivationKillSwitchEnvStateBound ||
		report.PromptRunnerActivationKillSwitchDefaultEngaged ||
		report.PromptRunnerActivationKillSwitchEngaged ||
		!report.PromptRunnerActivationKillSwitchEnvVarPresent ||
		!report.PromptRunnerActivationKillSwitchBindingReadOnly ||
		report.PromptRunnerActivationKillSwitchBindingBlockedReasonCount != 3 ||
		report.PromptRunnerActivationKillSwitchBindingSummaryCount != 1 ||
		!report.PromptRunnerActivationKillSwitchBindingReadsConfig ||
		!report.PromptRunnerActivationKillSwitchBindingReadsEnv ||
		report.PromptRunnerActivationKillSwitchBindingWritesConfig ||
		report.PromptRunnerActivationKillSwitchBindingStartsRunner ||
		report.EmitsPromptRunnerActivationKillSwitchBindingContent ||
		report.CallsModelRunner ||
		report.CallsToolRunner ||
		report.StartsModelRunner ||
		report.StartsToolRunner ||
		report.ModelExecutionStartEnabled ||
		report.ToolExecutionStartEnabled ||
		!report.Redacted {
		t.Fatalf("unexpected prompt runner activation kill-switch binding report: %#v", report)
	}
	blockedReasons := strings.Join(report.BlockedReasons, ",")
	for _, reason := range []string{
		"prompt_runner_activation_kill_switch_binding_read_only",
		"prompt_runner_activation_kill_switch_binding_payload_storage_disabled",
		"prompt_runner_activation_kill_switch_binding_runner_start_disabled",
	} {
		if !strings.Contains(blockedReasons, reason) {
			t.Fatalf("prompt runner activation kill-switch binding report missing blocked reason %q: %#v", reason, report.BlockedReasons)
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
		report.StoresToolOutput || report.StoresRawInput || report.StoresRawOutput ||
		report.StoresUsageCost || report.StoresDiffContent || report.StoresFileContent ||
		report.StoresStdoutStderr {
		t.Fatalf("prompt runner activation kill-switch binding report must stay non-executing and non-storing: %#v", report)
	}

	configReport, err := NewACPPromptRunnerActivationKillSwitchBinding().Evaluate(ACPPromptRunnerActivationKillSwitchBindingRequest{
		KillSwitchConfigState: "engaged",
		KillSwitchEnvVarName:  "ALARIC_TEST_ACP_KILL_SWITCH",
	})
	if err != nil {
		t.Fatalf("Evaluate config prompt runner activation kill-switch binding: %v", err)
	}
	if configReport.KillSwitchState != "engaged" ||
		configReport.KillSwitchStateSource != "config" ||
		!configReport.KillSwitchConfigStateBound ||
		!configReport.KillSwitchEnvStateBound ||
		configReport.KillSwitchDefaultEngaged ||
		!configReport.KillSwitchEngaged {
		t.Fatalf("unexpected config-bound kill-switch report: %#v", configReport)
	}

	t.Setenv("ALARIC_SECRET_ACP_KILL_SWITCH", "sk-testsecret-value")
	secretReport, err := NewACPPromptRunnerActivationKillSwitchBinding().Evaluate(ACPPromptRunnerActivationKillSwitchBindingRequest{
		KillSwitchEnvVarName: "ALARIC_SECRET_ACP_KILL_SWITCH",
	})
	if err != nil {
		t.Fatalf("Evaluate secret prompt runner activation kill-switch binding: %v", err)
	}
	if secretReport.KillSwitchState != "engaged" ||
		secretReport.KillSwitchStateSource != "default" ||
		!secretReport.KillSwitchEnvVarPresent ||
		secretReport.KillSwitchEnvStateBound ||
		!secretReport.KillSwitchDefaultEngaged ||
		!secretReport.KillSwitchEngaged {
		t.Fatalf("unexpected secret-value kill-switch report: %#v", secretReport)
	}
	data, err := json.Marshal(secretReport)
	if err != nil {
		t.Fatalf("marshal prompt runner activation kill-switch binding report: %v", err)
	}
	body := string(data)
	for _, forbidden := range []string{"sk-testsecret", `"rawInput"`, `"rawOutput"`, `"toolOutput"`, `"content"`, `"cost"`} {
		if strings.Contains(body, forbidden) {
			t.Fatalf("prompt runner activation kill-switch binding report leaked forbidden field/value %q: %s", forbidden, body)
		}
	}

	for name, request := range map[string]ACPPromptRunnerActivationKillSwitchBindingRequest{
		"max turn requests":                {MaxTurnRequests: -1},
		"tool call budget":                 {ToolCallBudget: -1},
		"event count":                      {EventCount: -1},
		"pending update count":             {PendingUpdateCount: -1},
		"pending permission request count": {PendingPermissionRequestCount: -1},
	} {
		if _, err := NewACPPromptRunnerActivationKillSwitchBinding().Evaluate(request); err == nil {
			t.Fatalf("expected negative %s error", name)
		}
	}

	srv := NewServer("test")
	sessionID := createSessionForTest(t, srv)
	if _, err := srv.NewPromptRunnerActivationKillSwitchBindingReport(ACPPromptRunnerActivationKillSwitchBindingRequest{SessionID: "missing-session"}); err == nil {
		t.Fatal("expected unknown session error")
	}
	if _, err := srv.NewPromptRunnerActivationKillSwitchBindingReport(ACPPromptRunnerActivationKillSwitchBindingRequest{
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
	report, err = srv.NewPromptRunnerActivationKillSwitchBindingReport(ACPPromptRunnerActivationKillSwitchBindingRequest{
		SessionID:             sessionID,
		AdapterRunID:          run.ID,
		StopReason:            StopReasonCancelled,
		KillSwitchConfigState: "disengaged",
	})
	if err != nil {
		t.Fatalf("NewPromptRunnerActivationKillSwitchBindingReport: %v", err)
	}
	if !report.PromptRunnerActivationKillSwitchBindingReady ||
		report.SessionID != sessionID ||
		report.AdapterRunID != run.ID ||
		report.StopReason != StopReasonCancelled ||
		report.KillSwitchState != "disengaged" ||
		report.KillSwitchStateSource != "config" ||
		!report.PromptRunnerActivationKillSwitchConfigStateBound ||
		report.PromptRunnerActivationKillSwitchBindingWritesConfig ||
		report.PromptRunnerActivationKillSwitchBindingStartsRunner ||
		report.EmitsPromptRunnerActivationKillSwitchBindingContent ||
		report.StoresPromptRunnerActivationKillSwitchBindingPayload {
		t.Fatalf("unexpected server prompt runner activation kill-switch binding report: %#v", report)
	}
}

func TestACPPromptRunnerActivationReadinessMatrixReportsBlockedRows(t *testing.T) {
	report, err := NewACPPromptRunnerActivationReadinessMatrix().Evaluate(ACPPromptRunnerActivationReadinessMatrixRequest{
		SessionID:                     "session-1",
		AdapterRunID:                  "run-1",
		Source:                        MethodSessionPrompt,
		StopReason:                    StopReasonRefusal,
		KillSwitchConfigState:         "engaged",
		MaxTurnRequests:               4,
		ToolCallBudget:                2,
		EventCount:                    3,
		PendingUpdateCount:            1,
		PendingPermissionRequestCount: 1,
	})
	if err != nil {
		t.Fatalf("Evaluate prompt runner activation readiness matrix: %v", err)
	}
	if report.Mode != "non_executing_prompt_runner_activation_readiness_matrix" ||
		report.SessionID != "session-1" ||
		report.AdapterRunID != "run-1" ||
		report.Source != MethodSessionPrompt ||
		report.StopReason != StopReasonRefusal ||
		report.Readiness != "activation_matrix_blocked" ||
		!report.Ready ||
		report.SafeSummary != "prompt runner activation readiness matrix fixture blocked" ||
		len(report.BlockedReasons) != 4 ||
		len(report.MatrixRows) != 4 ||
		report.KillSwitchState != "engaged" ||
		!report.KillSwitchEngaged ||
		report.ActivationSwitchEnabled ||
		report.ModelRunnerSwitchEnabled ||
		report.ToolRunnerSwitchEnabled ||
		report.MaxTurnRequests != 4 ||
		report.ToolCallBudget != 2 ||
		report.EventCount != 3 ||
		report.PendingUpdateCount != 1 ||
		report.PendingPermissionRequestCount != 1 ||
		!report.PromptRunnerActivationReadinessMatrixReady ||
		!report.PromptRunnerActivationReadinessMatrixSkeleton ||
		!report.PromptRunnerActivationReadinessMatrixEvaluatesKillSwitch ||
		!report.PromptRunnerActivationReadinessMatrixEvaluatesActivation ||
		!report.PromptRunnerActivationReadinessMatrixEvaluatesModelRunner ||
		!report.PromptRunnerActivationReadinessMatrixEvaluatesToolRunner ||
		report.PromptRunnerActivationReadinessMatrixKillSwitchDisengaged ||
		report.PromptRunnerActivationReadinessMatrixActivationGateOpen ||
		report.PromptRunnerActivationReadinessMatrixModelRunnerEnabled ||
		report.PromptRunnerActivationReadinessMatrixToolRunnerEnabled ||
		report.PromptRunnerActivationReadinessMatrixAllowsActivation ||
		!report.PromptRunnerActivationReadinessMatrixBlocksActivation ||
		report.PromptRunnerActivationReadinessMatrixBlockedReasonCount != 4 ||
		report.PromptRunnerActivationReadinessMatrixRowCount != 4 ||
		report.PromptRunnerActivationReadinessMatrixSummaryCount != 1 ||
		report.PromptRunnerActivationReadinessMatrixStartsRunner ||
		report.PromptRunnerActivationReadinessMatrixPassesControl ||
		report.EmitsPromptRunnerActivationReadinessMatrixContent ||
		report.CallsModelRunner ||
		report.CallsToolRunner ||
		report.StartsModelRunner ||
		report.StartsToolRunner ||
		report.ModelExecutionStartEnabled ||
		report.ToolExecutionStartEnabled ||
		!report.Redacted {
		t.Fatalf("unexpected prompt runner activation readiness matrix report: %#v", report)
	}
	firstRow := report.MatrixRows[0]
	if firstRow.Condition != "kill_switch" ||
		firstRow.RequiredState != "disengaged" ||
		firstRow.ActualState != "engaged" ||
		firstRow.Ready ||
		!firstRow.BlocksActivation ||
		firstRow.BlockedReason != "prompt_runner_activation_kill_switch_engaged" {
		t.Fatalf("unexpected first readiness matrix row: %#v", firstRow)
	}
	blockedReasons := strings.Join(report.BlockedReasons, ",")
	for _, reason := range []string{
		"prompt_runner_activation_kill_switch_engaged",
		"prompt_runner_activation_switch_disabled",
		"prompt_runner_model_runner_switch_disabled",
		"prompt_runner_tool_runner_switch_disabled",
	} {
		if !strings.Contains(blockedReasons, reason) {
			t.Fatalf("prompt runner activation readiness matrix missing blocked reason %q: %#v", reason, report.BlockedReasons)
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
		report.StoresToolOutput || report.StoresRawInput || report.StoresRawOutput ||
		report.StoresUsageCost || report.StoresDiffContent || report.StoresFileContent ||
		report.StoresStdoutStderr {
		t.Fatalf("prompt runner activation readiness matrix report must stay non-executing and non-storing: %#v", report)
	}

	readyReport, err := NewACPPromptRunnerActivationReadinessMatrix().Evaluate(ACPPromptRunnerActivationReadinessMatrixRequest{
		KillSwitchConfigState:    "off",
		ActivationSwitchEnabled:  true,
		ModelRunnerSwitchEnabled: true,
		ToolRunnerSwitchEnabled:  true,
	})
	if err != nil {
		t.Fatalf("Evaluate prompt runner activation readiness matrix ready case: %v", err)
	}
	if readyReport.Readiness != "activation_matrix_ready" ||
		len(readyReport.BlockedReasons) != 0 ||
		!readyReport.PromptRunnerActivationReadinessMatrixKillSwitchDisengaged ||
		!readyReport.PromptRunnerActivationReadinessMatrixActivationGateOpen ||
		!readyReport.PromptRunnerActivationReadinessMatrixModelRunnerEnabled ||
		!readyReport.PromptRunnerActivationReadinessMatrixToolRunnerEnabled ||
		!readyReport.PromptRunnerActivationReadinessMatrixAllowsActivation ||
		readyReport.PromptRunnerActivationReadinessMatrixBlocksActivation ||
		readyReport.PromptRunnerActivationReadinessMatrixStartsRunner ||
		readyReport.PromptRunnerActivationReadinessMatrixPassesControl {
		t.Fatalf("unexpected ready prompt runner activation readiness matrix report: %#v", readyReport)
	}

	data, err := json.Marshal(report)
	if err != nil {
		t.Fatalf("marshal prompt runner activation readiness matrix report: %v", err)
	}
	body := string(data)
	for _, forbidden := range []string{"demo-secret", "sk-testsecret", `"prompt"`, `"message"`, `"rawInput"`, `"rawOutput"`, `"toolOutput"`, `"content"`, `"cost"`} {
		if strings.Contains(body, forbidden) {
			t.Fatalf("prompt runner activation readiness matrix report leaked forbidden field/value %q: %s", forbidden, body)
		}
	}

	for name, request := range map[string]ACPPromptRunnerActivationReadinessMatrixRequest{
		"max turn requests":                {MaxTurnRequests: -1},
		"tool call budget":                 {ToolCallBudget: -1},
		"event count":                      {EventCount: -1},
		"pending update count":             {PendingUpdateCount: -1},
		"pending permission request count": {PendingPermissionRequestCount: -1},
	} {
		if _, err := NewACPPromptRunnerActivationReadinessMatrix().Evaluate(request); err == nil {
			t.Fatalf("expected negative %s error", name)
		}
	}

	srv := NewServer("test")
	sessionID := createSessionForTest(t, srv)
	if _, err := srv.NewPromptRunnerActivationReadinessMatrixReport(ACPPromptRunnerActivationReadinessMatrixRequest{SessionID: "missing-session"}); err == nil {
		t.Fatal("expected unknown session error")
	}
	if _, err := srv.NewPromptRunnerActivationReadinessMatrixReport(ACPPromptRunnerActivationReadinessMatrixRequest{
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
	report, err = srv.NewPromptRunnerActivationReadinessMatrixReport(ACPPromptRunnerActivationReadinessMatrixRequest{
		SessionID:    sessionID,
		AdapterRunID: run.ID,
	})
	if err != nil {
		t.Fatalf("NewPromptRunnerActivationReadinessMatrixReport: %v", err)
	}
	if !report.PromptRunnerActivationReadinessMatrixReady ||
		report.SessionID != sessionID ||
		report.AdapterRunID != run.ID ||
		report.PromptRunnerActivationReadinessMatrixBlockedReasonCount != 4 ||
		report.PromptRunnerActivationReadinessMatrixStartsRunner ||
		report.PromptRunnerActivationReadinessMatrixPassesControl ||
		report.EmitsPromptRunnerActivationReadinessMatrixContent ||
		report.StoresPromptRunnerActivationReadinessMatrixPayload {
		t.Fatalf("unexpected server prompt runner activation readiness matrix report: %#v", report)
	}
}

func TestACPPromptRunnerActivationDryRunUnlockPolicyReportsBlockedChecks(t *testing.T) {
	report, err := NewACPPromptRunnerActivationDryRunUnlockPolicy().Evaluate(ACPPromptRunnerActivationDryRunUnlockPolicyRequest{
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
		t.Fatalf("Evaluate prompt runner activation dry-run unlock policy: %v", err)
	}
	if report.Mode != "non_executing_prompt_runner_activation_dry_run_unlock_policy" ||
		report.SessionID != "session-1" ||
		report.AdapterRunID != "run-1" ||
		report.Source != MethodSessionPrompt ||
		report.StopReason != StopReasonRefusal ||
		report.Readiness != "unlock_blocked" ||
		!report.Ready ||
		report.SafeSummary != "prompt runner activation dry-run unlock policy fixture blocked" ||
		len(report.BlockedReasons) != 3 ||
		len(report.PolicyChecks) != 3 ||
		report.ReadinessMatrixReadiness != "activation_matrix_blocked" ||
		report.KillSwitchState != "engaged" ||
		!report.KillSwitchEngaged ||
		report.ActivationSwitchEnabled ||
		report.ModelRunnerSwitchEnabled ||
		report.ToolRunnerSwitchEnabled ||
		report.DryRunUnlockSwitchEnabled ||
		report.RollbackSwitchEnabled ||
		report.MaxTurnRequests != 4 ||
		report.ToolCallBudget != 2 ||
		report.EventCount != 3 ||
		report.PendingUpdateCount != 1 ||
		report.PendingPermissionRequestCount != 1 ||
		!report.PromptRunnerActivationDryRunUnlockPolicyReady ||
		!report.PromptRunnerActivationDryRunUnlockPolicySkeleton ||
		!report.PromptRunnerActivationDryRunUnlockPolicyEvaluatesReadinessMatrix ||
		!report.PromptRunnerActivationDryRunUnlockPolicyEvaluatesUnlockSwitch ||
		!report.PromptRunnerActivationDryRunUnlockPolicyEvaluatesRollbackSwitch ||
		report.PromptRunnerActivationDryRunUnlockPolicyMatrixAllowsActivation ||
		report.PromptRunnerActivationDryRunUnlockPolicyDryRunUnlockSwitchEnabled ||
		report.PromptRunnerActivationDryRunUnlockPolicyRollbackSwitchEnabled ||
		report.PromptRunnerActivationDryRunUnlockPolicyAllowsDryRunUnlock ||
		!report.PromptRunnerActivationDryRunUnlockPolicyBlocksDryRunUnlock ||
		report.PromptRunnerActivationDryRunUnlockPolicyBlockedReasonCount != 3 ||
		report.PromptRunnerActivationDryRunUnlockPolicyCheckCount != 3 ||
		report.PromptRunnerActivationDryRunUnlockPolicySummaryCount != 1 ||
		report.PromptRunnerActivationDryRunUnlockPolicyStartsRunner ||
		report.PromptRunnerActivationDryRunUnlockPolicyPassesControl ||
		report.EmitsPromptRunnerActivationDryRunUnlockPolicyContent ||
		report.CallsModelRunner ||
		report.CallsToolRunner ||
		report.StartsModelRunner ||
		report.StartsToolRunner ||
		report.ModelExecutionStartEnabled ||
		report.ToolExecutionStartEnabled ||
		!report.Redacted {
		t.Fatalf("unexpected prompt runner activation dry-run unlock policy report: %#v", report)
	}
	for index, expected := range []struct {
		condition     string
		requiredState string
		actualState   string
		reason        string
	}{
		{"readiness_matrix", "allows_activation", "disabled", "prompt_runner_activation_readiness_matrix_blocked"},
		{"dry_run_unlock_switch", "enabled", "disabled", "prompt_runner_activation_dry_run_unlock_switch_disabled"},
		{"rollback_switch", "enabled", "disabled", "prompt_runner_activation_dry_run_rollback_switch_disabled"},
	} {
		check := report.PolicyChecks[index]
		if check.Condition != expected.condition ||
			check.RequiredState != expected.requiredState ||
			check.ActualState != expected.actualState ||
			check.Ready ||
			!check.BlocksUnlock ||
			check.BlockedReason != expected.reason {
			t.Fatalf("unexpected prompt runner activation dry-run unlock policy check %d: %#v", index, check)
		}
	}
	blockedReasons := strings.Join(report.BlockedReasons, ",")
	for _, reason := range []string{
		"prompt_runner_activation_readiness_matrix_blocked",
		"prompt_runner_activation_dry_run_unlock_switch_disabled",
		"prompt_runner_activation_dry_run_rollback_switch_disabled",
	} {
		if !strings.Contains(blockedReasons, reason) {
			t.Fatalf("prompt runner activation dry-run unlock policy missing blocked reason %q: %#v", reason, report.BlockedReasons)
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
		report.StoresToolOutput || report.StoresRawInput || report.StoresRawOutput ||
		report.StoresUsageCost || report.StoresDiffContent || report.StoresFileContent ||
		report.StoresStdoutStderr {
		t.Fatalf("prompt runner activation dry-run unlock policy report must stay non-executing and non-storing: %#v", report)
	}

	readyReport, err := NewACPPromptRunnerActivationDryRunUnlockPolicy().Evaluate(ACPPromptRunnerActivationDryRunUnlockPolicyRequest{
		KillSwitchConfigState:     "off",
		ActivationSwitchEnabled:   true,
		ModelRunnerSwitchEnabled:  true,
		ToolRunnerSwitchEnabled:   true,
		DryRunUnlockSwitchEnabled: true,
		RollbackSwitchEnabled:     true,
	})
	if err != nil {
		t.Fatalf("Evaluate prompt runner activation dry-run unlock policy ready case: %v", err)
	}
	if readyReport.Readiness != "unlock_policy_ready" ||
		len(readyReport.BlockedReasons) != 0 ||
		!readyReport.PromptRunnerActivationDryRunUnlockPolicyMatrixAllowsActivation ||
		!readyReport.PromptRunnerActivationDryRunUnlockPolicyDryRunUnlockSwitchEnabled ||
		!readyReport.PromptRunnerActivationDryRunUnlockPolicyRollbackSwitchEnabled ||
		!readyReport.PromptRunnerActivationDryRunUnlockPolicyAllowsDryRunUnlock ||
		readyReport.PromptRunnerActivationDryRunUnlockPolicyBlocksDryRunUnlock ||
		readyReport.PromptRunnerActivationDryRunUnlockPolicyStartsRunner ||
		readyReport.PromptRunnerActivationDryRunUnlockPolicyPassesControl ||
		readyReport.EmitsPromptRunnerActivationDryRunUnlockPolicyContent ||
		readyReport.StoresPromptRunnerActivationDryRunUnlockPolicyPayload {
		t.Fatalf("unexpected ready prompt runner activation dry-run unlock policy report: %#v", readyReport)
	}

	data, err := json.Marshal(report)
	if err != nil {
		t.Fatalf("marshal prompt runner activation dry-run unlock policy report: %v", err)
	}
	body := string(data)
	for _, forbidden := range []string{"demo-secret", "sk-testsecret", `"prompt"`, `"message"`, `"rawInput"`, `"rawOutput"`, `"toolOutput"`, `"content"`, `"cost"`} {
		if strings.Contains(body, forbidden) {
			t.Fatalf("prompt runner activation dry-run unlock policy report leaked forbidden field/value %q: %s", forbidden, body)
		}
	}

	for name, request := range map[string]ACPPromptRunnerActivationDryRunUnlockPolicyRequest{
		"max turn requests":                {MaxTurnRequests: -1},
		"tool call budget":                 {ToolCallBudget: -1},
		"event count":                      {EventCount: -1},
		"pending update count":             {PendingUpdateCount: -1},
		"pending permission request count": {PendingPermissionRequestCount: -1},
	} {
		if _, err := NewACPPromptRunnerActivationDryRunUnlockPolicy().Evaluate(request); err == nil {
			t.Fatalf("expected negative %s error", name)
		}
	}

	srv := NewServer("test")
	sessionID := createSessionForTest(t, srv)
	if _, err := srv.NewPromptRunnerActivationDryRunUnlockPolicyReport(ACPPromptRunnerActivationDryRunUnlockPolicyRequest{SessionID: "missing-session"}); err == nil {
		t.Fatal("expected unknown session error")
	}
	if _, err := srv.NewPromptRunnerActivationDryRunUnlockPolicyReport(ACPPromptRunnerActivationDryRunUnlockPolicyRequest{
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
	report, err = srv.NewPromptRunnerActivationDryRunUnlockPolicyReport(ACPPromptRunnerActivationDryRunUnlockPolicyRequest{
		SessionID:    sessionID,
		AdapterRunID: run.ID,
	})
	if err != nil {
		t.Fatalf("NewPromptRunnerActivationDryRunUnlockPolicyReport: %v", err)
	}
	if !report.PromptRunnerActivationDryRunUnlockPolicyReady ||
		report.SessionID != sessionID ||
		report.AdapterRunID != run.ID ||
		report.PromptRunnerActivationDryRunUnlockPolicyBlockedReasonCount != 3 ||
		report.PromptRunnerActivationDryRunUnlockPolicyCheckCount != 3 ||
		report.PromptRunnerActivationDryRunUnlockPolicyStartsRunner ||
		report.PromptRunnerActivationDryRunUnlockPolicyPassesControl ||
		report.EmitsPromptRunnerActivationDryRunUnlockPolicyContent ||
		report.StoresPromptRunnerActivationDryRunUnlockPolicyPayload {
		t.Fatalf("unexpected server prompt runner activation dry-run unlock policy report: %#v", report)
	}
}

func TestACPPromptRunnerActivationAuditTrailReportsDecisionReadiness(t *testing.T) {
	report, err := NewACPPromptRunnerActivationAuditTrail().Evaluate(ACPPromptRunnerActivationAuditRequest{
		SessionID:                     "session-1",
		AdapterRunID:                  "run-1",
		Source:                        MethodSessionPrompt,
		StopReason:                    StopReasonCancelled,
		MaxTurnRequests:               4,
		ToolCallBudget:                2,
		EventCount:                    3,
		PendingUpdateCount:            1,
		PendingPermissionRequestCount: 1,
	})
	if err != nil {
		t.Fatalf("Evaluate prompt runner activation audit trail: %v", err)
	}
	if report.Mode != "non_executing_prompt_runner_activation_audit_trail" ||
		report.SessionID != "session-1" ||
		report.AdapterRunID != "run-1" ||
		report.Source != MethodSessionPrompt ||
		report.StopReason != StopReasonCancelled ||
		report.Readiness != "audit_trail_ready" ||
		!report.Ready ||
		report.SafeSummary != "prompt runner activation audit trail skeleton recorded" ||
		len(report.BlockedReasons) != 3 ||
		report.ActivationDecision != "activation_blocked" ||
		report.KillSwitchState != "engaged" ||
		!report.KillSwitchEngaged ||
		report.ActivationAllowed ||
		report.ActivationBlockedReasonCount != 4 ||
		report.MaxTurnRequests != 4 ||
		report.ToolCallBudget != 2 ||
		report.EventCount != 3 ||
		report.PendingUpdateCount != 1 ||
		report.PendingPermissionRequestCount != 1 ||
		!report.PromptRunnerActivationGateReady ||
		report.PromptRunnerActivationAllowed ||
		!report.PromptRunnerActivationAuditTrailReady ||
		!report.PromptRunnerActivationAuditTrailSkeleton ||
		!report.PromptRunnerActivationDecisionRecorded ||
		!report.PromptRunnerActivationKillSwitchRecorded ||
		!report.PromptRunnerActivationBlockedSummaryRecorded ||
		report.PromptRunnerActivationAuditBlockedReasonCount != 3 ||
		report.PromptRunnerActivationAuditSummaryCount != 1 ||
		report.PromptRunnerActivationAuditWritesExternal ||
		report.PromptRunnerActivationAuditStartsRunner ||
		report.EmitsPromptRunnerActivationAuditContent ||
		!report.PromptRunnerActivationKillSwitchBindingReady ||
		!report.PromptRunnerActivationKillSwitchBindingSkeleton ||
		!report.PromptRunnerActivationKillSwitchStateBound ||
		!report.PromptRunnerActivationKillSwitchConfigProbeReady ||
		!report.PromptRunnerActivationKillSwitchEnvProbeReady ||
		report.PromptRunnerActivationKillSwitchConfigStateBound ||
		report.PromptRunnerActivationKillSwitchEnvStateBound ||
		!report.PromptRunnerActivationKillSwitchDefaultEngaged ||
		!report.PromptRunnerActivationKillSwitchEngaged ||
		report.PromptRunnerActivationKillSwitchEnvVarPresent ||
		!report.PromptRunnerActivationKillSwitchBindingReadOnly ||
		report.PromptRunnerActivationKillSwitchBindingBlockedReasonCount != 3 ||
		report.PromptRunnerActivationKillSwitchBindingSummaryCount != 1 ||
		!report.PromptRunnerActivationKillSwitchBindingReadsConfig ||
		!report.PromptRunnerActivationKillSwitchBindingReadsEnv ||
		report.PromptRunnerActivationKillSwitchBindingWritesConfig ||
		report.PromptRunnerActivationKillSwitchBindingStartsRunner ||
		report.EmitsPromptRunnerActivationKillSwitchBindingContent ||
		report.CallsModelRunner ||
		report.CallsToolRunner ||
		report.StartsModelRunner ||
		report.StartsToolRunner ||
		report.ModelExecutionStartEnabled ||
		report.ToolExecutionStartEnabled ||
		!report.Redacted {
		t.Fatalf("unexpected prompt runner activation audit report: %#v", report)
	}
	blockedReasons := strings.Join(report.BlockedReasons, ",")
	for _, reason := range []string{
		"prompt_runner_activation_audit_external_write_disabled",
		"prompt_runner_activation_audit_payload_storage_disabled",
		"prompt_runner_activation_audit_runner_start_disabled",
	} {
		if !strings.Contains(blockedReasons, reason) {
			t.Fatalf("prompt runner activation audit report missing blocked reason %q: %#v", reason, report.BlockedReasons)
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
		report.StoresToolOutput || report.StoresRawInput || report.StoresRawOutput ||
		report.StoresUsageCost || report.StoresDiffContent || report.StoresFileContent ||
		report.StoresStdoutStderr {
		t.Fatalf("prompt runner activation audit report must stay non-executing and non-storing: %#v", report)
	}
	data, err := json.Marshal(report)
	if err != nil {
		t.Fatalf("marshal prompt runner activation audit report: %v", err)
	}
	body := string(data)
	for _, forbidden := range []string{"demo-secret", "sk-testsecret", `"prompt"`, `"message"`, `"rawInput"`, `"rawOutput"`, `"toolOutput"`, `"content"`, `"cost"`} {
		if strings.Contains(body, forbidden) {
			t.Fatalf("prompt runner activation audit report leaked forbidden field/value %q: %s", forbidden, body)
		}
	}
	for name, request := range map[string]ACPPromptRunnerActivationAuditRequest{
		"max turn requests":                {MaxTurnRequests: -1},
		"tool call budget":                 {ToolCallBudget: -1},
		"event count":                      {EventCount: -1},
		"pending update count":             {PendingUpdateCount: -1},
		"pending permission request count": {PendingPermissionRequestCount: -1},
	} {
		if _, err := NewACPPromptRunnerActivationAuditTrail().Evaluate(request); err == nil {
			t.Fatalf("expected negative %s error", name)
		}
	}

	srv := NewServer("test")
	sessionID := createSessionForTest(t, srv)
	if _, err := srv.NewPromptRunnerActivationAuditReport(ACPPromptRunnerActivationAuditRequest{SessionID: "missing-session"}); err == nil {
		t.Fatal("expected unknown session error")
	}
	if _, err := srv.NewPromptRunnerActivationAuditReport(ACPPromptRunnerActivationAuditRequest{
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
	report, err = srv.NewPromptRunnerActivationAuditReport(ACPPromptRunnerActivationAuditRequest{
		SessionID:                     sessionID,
		AdapterRunID:                  run.ID,
		StopReason:                    StopReasonCancelled,
		MaxTurnRequests:               2,
		ToolCallBudget:                1,
		EventCount:                    1,
		PendingUpdateCount:            1,
		PendingPermissionRequestCount: 0,
	})
	if err != nil {
		t.Fatalf("NewPromptRunnerActivationAuditReport: %v", err)
	}
	if !report.PromptRunnerActivationAuditTrailReady ||
		report.SessionID != sessionID ||
		report.AdapterRunID != run.ID ||
		report.StopReason != StopReasonCancelled ||
		report.MaxTurnRequests != 2 ||
		report.ToolCallBudget != 1 ||
		report.EventCount != 1 ||
		report.PendingUpdateCount != 1 ||
		report.PendingPermissionRequestCount != 0 ||
		report.ActivationAllowed ||
		report.PromptRunnerActivationAuditWritesExternal ||
		report.PromptRunnerActivationAuditStartsRunner ||
		report.EmitsPromptRunnerActivationAuditContent ||
		!report.PromptRunnerActivationKillSwitchBindingReady ||
		report.PromptRunnerActivationKillSwitchBindingWritesConfig ||
		report.PromptRunnerActivationKillSwitchBindingStartsRunner ||
		report.EmitsPromptRunnerActivationKillSwitchBindingContent ||
		report.StoresPromptRunnerActivationAuditPayload ||
		report.StoresPromptRunnerActivationKillSwitchBindingPayload {
		t.Fatalf("unexpected server prompt runner activation audit report: %#v", report)
	}
}
