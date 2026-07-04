package acp

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestACPRunnerConnectorPreflightReportsDryRunReadiness(t *testing.T) {
	report, err := NewACPRunnerConnectorPreflight().Evaluate(ACPRunnerConnectorRequest{
		SessionID:    "session-1",
		AdapterRunID: "run-1",
		Source:       MethodSessionPrompt,
	})
	if err != nil {
		t.Fatalf("Evaluate runner connector preflight: %v", err)
	}
	if report.Mode != "non_executing_runner_connector_preflight" ||
		report.SessionID != "session-1" ||
		report.AdapterRunID != "run-1" ||
		report.Source != MethodSessionPrompt ||
		report.Readiness != "dry_run_ready" ||
		!report.Ready ||
		report.SafeSummary != "model/tool runner connector dry-run skeleton ready" ||
		len(report.BlockedReasons) != 3 ||
		!report.RunnerConnectorReady ||
		!report.ModelRunnerConnectorSkeleton ||
		!report.ToolRunnerConnectorSkeleton ||
		!report.RunnerInputBoundaryReady ||
		!report.ModelRunnerDryRunReady ||
		!report.ToolRunnerDryRunReady ||
		report.ModelRunnerConnected ||
		report.ToolRunnerConnected ||
		report.RunnerConnectorSummaryCount != 1 ||
		report.CallsModelRunner ||
		report.CallsToolRunner ||
		!report.Redacted {
		t.Fatalf("unexpected runner connector report: %#v", report)
	}
	blockedReasons := strings.Join(report.BlockedReasons, ",")
	for _, reason := range []string{
		"model_runner_call_disabled",
		"tool_runner_call_disabled",
		"runner_input_content_blocked",
	} {
		if !strings.Contains(blockedReasons, reason) {
			t.Fatalf("runner connector report missing blocked reason %q: %#v", reason, report.BlockedReasons)
		}
	}
	if report.ExecutesPrompt || report.ExecutesTools || report.WritesFiles ||
		report.StoresPromptContent || report.StoresMessageBody || report.StoresEventData ||
		report.StoresAuditInput || report.StoresRunnerInput || report.StoresModelInput ||
		report.StoresToolInput || report.StoresToolOutput || report.StoresRawInput ||
		report.StoresRawOutput || report.StoresUsageCost || report.StoresDiffContent ||
		report.StoresFileContent || report.StoresStdoutStderr {
		t.Fatalf("runner connector report must stay non-executing and non-storing: %#v", report)
	}
	data, err := json.Marshal(report)
	if err != nil {
		t.Fatalf("marshal runner connector report: %v", err)
	}
	body := string(data)
	for _, forbidden := range []string{"demo-secret", "sk-testsecret", `"rawInput"`, `"rawOutput"`, `"toolOutput"`, `"prompt"`, `"message"`, `"cost"`} {
		if strings.Contains(body, forbidden) {
			t.Fatalf("runner connector report leaked forbidden field/value %q: %s", forbidden, body)
		}
	}

	srv := NewServer("test")
	sessionID := createSessionForTest(t, srv)
	if _, err := srv.NewRunnerConnectorReport(ACPRunnerConnectorRequest{SessionID: "missing-session"}); err == nil {
		t.Fatal("expected unknown session error")
	}
	if _, err := srv.NewRunnerConnectorReport(ACPRunnerConnectorRequest{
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
	report, err = srv.NewRunnerConnectorReport(ACPRunnerConnectorRequest{
		SessionID:    sessionID,
		AdapterRunID: run.ID,
	})
	if err != nil {
		t.Fatalf("NewRunnerConnectorReport: %v", err)
	}
	if !report.RunnerConnectorReady ||
		report.SessionID != sessionID ||
		report.AdapterRunID != run.ID ||
		report.CallsModelRunner ||
		report.CallsToolRunner {
		t.Fatalf("unexpected server runner connector report: %#v", report)
	}
}

func TestACPExecutionHandoffDryRunReportsSafeReadiness(t *testing.T) {
	report, err := NewACPExecutionHandoffDryRun().Evaluate(ACPExecutionHandoffRequest{
		SessionID:       "session-1",
		AdapterRunID:    "run-1",
		Source:          MethodSessionPrompt,
		MaxTurnRequests: 8,
		ToolCallBudget:  5,
	})
	if err != nil {
		t.Fatalf("Evaluate execution handoff dry-run: %v", err)
	}
	if report.Mode != "non_executing_execution_handoff_dry_run" ||
		report.SessionID != "session-1" ||
		report.AdapterRunID != "run-1" ||
		report.Source != MethodSessionPrompt ||
		report.Readiness != "dry_run_ready" ||
		!report.Ready ||
		report.SafeSummary != "model/tool execution handoff dry-run skeleton ready" ||
		len(report.BlockedReasons) != 3 ||
		report.MaxTurnRequests != 8 ||
		report.ToolCallBudget != 5 ||
		!report.ExecutionHandoffReady ||
		!report.ExecutionHandoffDryRunSkeleton ||
		!report.RunnerHandoffPlanReady ||
		!report.ModelExecutionHandoffReady ||
		!report.ToolExecutionHandoffReady ||
		!report.ExecutionBudgetBoundaryReady ||
		!report.ExecutionCancelBoundaryReady ||
		!report.ExecutionPermissionBoundaryReady ||
		report.ExecutionHandoffSummaryCount != 1 ||
		report.StartsModelRunner ||
		report.StartsToolRunner ||
		report.ModelExecutionStartEnabled ||
		report.ToolExecutionStartEnabled ||
		report.CallsModelRunner ||
		report.CallsToolRunner ||
		!report.Redacted {
		t.Fatalf("unexpected execution handoff report: %#v", report)
	}
	blockedReasons := strings.Join(report.BlockedReasons, ",")
	for _, reason := range []string{
		"model_execution_start_disabled",
		"tool_execution_start_disabled",
		"execution_handoff_payload_storage_disabled",
	} {
		if !strings.Contains(blockedReasons, reason) {
			t.Fatalf("execution handoff report missing blocked reason %q: %#v", reason, report.BlockedReasons)
		}
	}
	if report.ExecutesPrompt || report.ExecutesTools || report.WritesFiles ||
		report.StoresPromptContent || report.StoresMessageBody || report.StoresEventData ||
		report.StoresAuditInput || report.StoresRunnerInput || report.StoresModelInput ||
		report.StoresToolInput || report.StoresExecutionHandoffPayload ||
		report.StoresExecutionBudget || report.StoresToolOutput || report.StoresRawInput ||
		report.StoresRawOutput || report.StoresUsageCost || report.StoresDiffContent ||
		report.StoresFileContent || report.StoresStdoutStderr {
		t.Fatalf("execution handoff report must stay non-executing and non-storing: %#v", report)
	}
	data, err := json.Marshal(report)
	if err != nil {
		t.Fatalf("marshal execution handoff report: %v", err)
	}
	body := string(data)
	for _, forbidden := range []string{"demo-secret", "sk-testsecret", `"prompt"`, `"message"`, `"rawInput"`, `"rawOutput"`, `"toolOutput"`, `"content"`, `"cost"`} {
		if strings.Contains(body, forbidden) {
			t.Fatalf("execution handoff report leaked forbidden field/value %q: %s", forbidden, body)
		}
	}
	if _, err := NewACPExecutionHandoffDryRun().Evaluate(ACPExecutionHandoffRequest{MaxTurnRequests: -1}); err == nil {
		t.Fatal("expected negative max turn request error")
	}
	if _, err := NewACPExecutionHandoffDryRun().Evaluate(ACPExecutionHandoffRequest{ToolCallBudget: -1}); err == nil {
		t.Fatal("expected negative tool call budget error")
	}

	srv := NewServer("test")
	sessionID := createSessionForTest(t, srv)
	if _, err := srv.NewExecutionHandoffReport(ACPExecutionHandoffRequest{SessionID: "missing-session"}); err == nil {
		t.Fatal("expected unknown session error")
	}
	if _, err := srv.NewExecutionHandoffReport(ACPExecutionHandoffRequest{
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
	report, err = srv.NewExecutionHandoffReport(ACPExecutionHandoffRequest{
		SessionID:       sessionID,
		AdapterRunID:    run.ID,
		MaxTurnRequests: 3,
		ToolCallBudget:  2,
	})
	if err != nil {
		t.Fatalf("NewExecutionHandoffReport: %v", err)
	}
	if !report.ExecutionHandoffReady ||
		report.SessionID != sessionID ||
		report.AdapterRunID != run.ID ||
		report.MaxTurnRequests != 3 ||
		report.ToolCallBudget != 2 ||
		report.StartsModelRunner ||
		report.StartsToolRunner {
		t.Fatalf("unexpected server execution handoff report: %#v", report)
	}
}

func TestACPModelRunnerContractFixtureReportsSafeReadiness(t *testing.T) {
	report, err := NewACPModelRunnerContractFixture().Evaluate(ACPModelRunnerContractRequest{
		SessionID:       "session-1",
		AdapterRunID:    "run-1",
		Source:          MethodSessionPrompt,
		MaxTurnRequests: 6,
		MaxOutputTokens: 2048,
	})
	if err != nil {
		t.Fatalf("Evaluate model runner contract fixture: %v", err)
	}
	if report.Mode != "non_executing_model_runner_contract_fixture" ||
		report.SessionID != "session-1" ||
		report.AdapterRunID != "run-1" ||
		report.Source != MethodSessionPrompt ||
		report.Readiness != "fixture_ready" ||
		!report.Ready ||
		report.SafeSummary != "model runner contract fixture skeleton ready" ||
		len(report.BlockedReasons) != 3 ||
		report.MaxTurnRequests != 6 ||
		report.MaxOutputTokens != 2048 ||
		!report.ModelRunnerContractReady ||
		!report.ModelRunnerContractFixtureSkeleton ||
		!report.ModelRunnerInputContractReady ||
		!report.ModelRunnerOutputContractReady ||
		!report.ModelRunnerEventMappingReady ||
		!report.ModelRunnerBudgetBoundaryReady ||
		!report.ModelRunnerCancelBoundaryReady ||
		report.ModelRunnerContractSummaryCount != 1 ||
		report.ModelRunnerContractInvokesModel ||
		report.CallsModelRunner ||
		report.StartsModelRunner ||
		report.ModelExecutionStartEnabled ||
		report.EmitsModelOutputContent ||
		!report.Redacted {
		t.Fatalf("unexpected model runner contract report: %#v", report)
	}
	blockedReasons := strings.Join(report.BlockedReasons, ",")
	for _, reason := range []string{
		"model_runner_invocation_disabled",
		"model_runner_request_storage_disabled",
		"model_runner_response_storage_disabled",
	} {
		if !strings.Contains(blockedReasons, reason) {
			t.Fatalf("model runner contract report missing blocked reason %q: %#v", reason, report.BlockedReasons)
		}
	}
	if report.ExecutesPrompt || report.ExecutesTools || report.WritesFiles ||
		report.StoresPromptContent || report.StoresMessageBody || report.StoresEventData ||
		report.StoresAuditInput || report.StoresRunnerInput || report.StoresModelInput ||
		report.StoresModelRunnerRequest || report.StoresModelRunnerResponse ||
		report.StoresModelRunnerEventPayload || report.StoresToolOutput ||
		report.StoresRawInput || report.StoresRawOutput || report.StoresUsageCost ||
		report.StoresDiffContent || report.StoresFileContent || report.StoresStdoutStderr {
		t.Fatalf("model runner contract report must stay non-executing and non-storing: %#v", report)
	}
	data, err := json.Marshal(report)
	if err != nil {
		t.Fatalf("marshal model runner contract report: %v", err)
	}
	body := string(data)
	for _, forbidden := range []string{"demo-secret", "sk-testsecret", `"prompt"`, `"message"`, `"rawInput"`, `"rawOutput"`, `"toolOutput"`, `"content"`, `"cost"`} {
		if strings.Contains(body, forbidden) {
			t.Fatalf("model runner contract report leaked forbidden field/value %q: %s", forbidden, body)
		}
	}
	if _, err := NewACPModelRunnerContractFixture().Evaluate(ACPModelRunnerContractRequest{MaxTurnRequests: -1}); err == nil {
		t.Fatal("expected negative max turn request error")
	}
	if _, err := NewACPModelRunnerContractFixture().Evaluate(ACPModelRunnerContractRequest{MaxOutputTokens: -1}); err == nil {
		t.Fatal("expected negative max output tokens error")
	}

	srv := NewServer("test")
	sessionID := createSessionForTest(t, srv)
	if _, err := srv.NewModelRunnerContractReport(ACPModelRunnerContractRequest{SessionID: "missing-session"}); err == nil {
		t.Fatal("expected unknown session error")
	}
	if _, err := srv.NewModelRunnerContractReport(ACPModelRunnerContractRequest{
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
	report, err = srv.NewModelRunnerContractReport(ACPModelRunnerContractRequest{
		SessionID:       sessionID,
		AdapterRunID:    run.ID,
		MaxTurnRequests: 4,
		MaxOutputTokens: 1024,
	})
	if err != nil {
		t.Fatalf("NewModelRunnerContractReport: %v", err)
	}
	if !report.ModelRunnerContractReady ||
		report.SessionID != sessionID ||
		report.AdapterRunID != run.ID ||
		report.MaxTurnRequests != 4 ||
		report.MaxOutputTokens != 1024 ||
		report.ModelRunnerContractInvokesModel ||
		report.CallsModelRunner ||
		report.StartsModelRunner {
		t.Fatalf("unexpected server model runner contract report: %#v", report)
	}
}

func TestACPToolRunnerContractFixtureReportsSafeReadiness(t *testing.T) {
	report, err := NewACPToolRunnerContractFixture().Evaluate(ACPToolRunnerContractRequest{
		SessionID:          "session-1",
		AdapterRunID:       "run-1",
		Source:             MethodSessionPrompt,
		ToolCallBudget:     5,
		MaxToolResultBytes: 8192,
	})
	if err != nil {
		t.Fatalf("Evaluate tool runner contract fixture: %v", err)
	}
	if report.Mode != "non_executing_tool_runner_contract_fixture" ||
		report.SessionID != "session-1" ||
		report.AdapterRunID != "run-1" ||
		report.Source != MethodSessionPrompt ||
		report.Readiness != "fixture_ready" ||
		!report.Ready ||
		report.SafeSummary != "tool runner contract fixture skeleton ready" ||
		len(report.BlockedReasons) != 3 ||
		report.ToolCallBudget != 5 ||
		report.MaxToolResultBytes != 8192 ||
		!report.ToolRunnerContractReady ||
		!report.ToolRunnerContractFixtureSkeleton ||
		!report.ToolRunnerInputContractReady ||
		!report.ToolRunnerOutputContractReady ||
		!report.ToolRunnerEventMappingReady ||
		!report.ToolRunnerPermissionBoundaryReady ||
		!report.ToolRunnerCancelBoundaryReady ||
		report.ToolRunnerContractSummaryCount != 1 ||
		report.ToolRunnerContractInvokesTool ||
		report.CallsToolRunner ||
		report.StartsToolRunner ||
		report.ToolExecutionStartEnabled ||
		report.EmitsToolOutputContent ||
		!report.Redacted {
		t.Fatalf("unexpected tool runner contract report: %#v", report)
	}
	blockedReasons := strings.Join(report.BlockedReasons, ",")
	for _, reason := range []string{
		"tool_runner_invocation_disabled",
		"tool_runner_request_storage_disabled",
		"tool_runner_response_storage_disabled",
	} {
		if !strings.Contains(blockedReasons, reason) {
			t.Fatalf("tool runner contract report missing blocked reason %q: %#v", reason, report.BlockedReasons)
		}
	}
	if report.ExecutesPrompt || report.ExecutesTools || report.WritesFiles ||
		report.StoresPromptContent || report.StoresMessageBody || report.StoresEventData ||
		report.StoresAuditInput || report.StoresRunnerInput || report.StoresToolInput ||
		report.StoresToolRunnerRequest || report.StoresToolRunnerResponse ||
		report.StoresToolRunnerEventPayload || report.StoresToolOutput ||
		report.StoresRawInput || report.StoresRawOutput || report.StoresUsageCost ||
		report.StoresDiffContent || report.StoresFileContent || report.StoresStdoutStderr {
		t.Fatalf("tool runner contract report must stay non-executing and non-storing: %#v", report)
	}
	data, err := json.Marshal(report)
	if err != nil {
		t.Fatalf("marshal tool runner contract report: %v", err)
	}
	body := string(data)
	for _, forbidden := range []string{"demo-secret", "sk-testsecret", `"prompt"`, `"message"`, `"rawInput"`, `"rawOutput"`, `"toolOutput"`, `"content"`, `"cost"`} {
		if strings.Contains(body, forbidden) {
			t.Fatalf("tool runner contract report leaked forbidden field/value %q: %s", forbidden, body)
		}
	}
	if _, err := NewACPToolRunnerContractFixture().Evaluate(ACPToolRunnerContractRequest{ToolCallBudget: -1}); err == nil {
		t.Fatal("expected negative tool call budget error")
	}
	if _, err := NewACPToolRunnerContractFixture().Evaluate(ACPToolRunnerContractRequest{MaxToolResultBytes: -1}); err == nil {
		t.Fatal("expected negative max tool result bytes error")
	}

	srv := NewServer("test")
	sessionID := createSessionForTest(t, srv)
	if _, err := srv.NewToolRunnerContractReport(ACPToolRunnerContractRequest{SessionID: "missing-session"}); err == nil {
		t.Fatal("expected unknown session error")
	}
	if _, err := srv.NewToolRunnerContractReport(ACPToolRunnerContractRequest{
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
	report, err = srv.NewToolRunnerContractReport(ACPToolRunnerContractRequest{
		SessionID:          sessionID,
		AdapterRunID:       run.ID,
		ToolCallBudget:     3,
		MaxToolResultBytes: 4096,
	})
	if err != nil {
		t.Fatalf("NewToolRunnerContractReport: %v", err)
	}
	if !report.ToolRunnerContractReady ||
		report.SessionID != sessionID ||
		report.AdapterRunID != run.ID ||
		report.ToolCallBudget != 3 ||
		report.MaxToolResultBytes != 4096 ||
		report.ToolRunnerContractInvokesTool ||
		report.CallsToolRunner ||
		report.StartsToolRunner {
		t.Fatalf("unexpected server tool runner contract report: %#v", report)
	}
}

func TestACPRunnerEventStreamFixtureReportsSafeReadiness(t *testing.T) {
	report, err := NewACPRunnerEventStreamFixture().Evaluate(ACPRunnerEventStreamFixtureRequest{
		SessionID:     "session-1",
		AdapterRunID:  "run-1",
		Source:        MethodSessionPrompt,
		EventCount:    7,
		MaxEventBytes: 16384,
	})
	if err != nil {
		t.Fatalf("Evaluate runner event stream fixture: %v", err)
	}
	if report.Mode != "non_executing_runner_event_stream_fixture" ||
		report.SessionID != "session-1" ||
		report.AdapterRunID != "run-1" ||
		report.Source != MethodSessionPrompt ||
		report.Readiness != "fixture_ready" ||
		!report.Ready ||
		report.SafeSummary != "runner event stream fixture skeleton ready" ||
		len(report.BlockedReasons) != 3 ||
		report.EventCount != 7 ||
		report.MaxEventBytes != 16384 ||
		!report.RunnerEventStreamReady ||
		!report.RunnerEventStreamFixtureSkeleton ||
		!report.RunnerEventSequenceBoundaryReady ||
		!report.RunnerEventCancelBoundaryReady ||
		!report.RunnerEventModelMappingReady ||
		!report.RunnerEventToolMappingReady ||
		!report.RunnerEventUpdateMappingReady ||
		report.RunnerEventStreamBlockedReasonCount != 3 ||
		report.RunnerEventStreamSummaryCount != 1 ||
		report.RunnerEventStreamConsumesEvents ||
		report.CallsModelRunner ||
		report.CallsToolRunner ||
		report.StartsModelRunner ||
		report.StartsToolRunner ||
		report.ModelExecutionStartEnabled ||
		report.ToolExecutionStartEnabled ||
		report.EmitsRunnerEventContent ||
		!report.Redacted {
		t.Fatalf("unexpected runner event stream report: %#v", report)
	}
	blockedReasons := strings.Join(report.BlockedReasons, ",")
	for _, reason := range []string{
		"runner_event_stream_consumption_disabled",
		"runner_event_payload_storage_disabled",
		"runner_event_content_emission_disabled",
	} {
		if !strings.Contains(blockedReasons, reason) {
			t.Fatalf("runner event stream report missing blocked reason %q: %#v", reason, report.BlockedReasons)
		}
	}
	if report.ExecutesPrompt || report.ExecutesTools || report.WritesFiles ||
		report.StoresPromptContent || report.StoresMessageBody || report.StoresEventData ||
		report.StoresAuditInput || report.StoresRunnerInput || report.StoresModelInput ||
		report.StoresToolInput || report.StoresRunnerEventPayload ||
		report.StoresModelRunnerEventPayload || report.StoresToolRunnerEventPayload ||
		report.StoresToolOutput || report.StoresRawInput || report.StoresRawOutput ||
		report.StoresUsageCost || report.StoresDiffContent || report.StoresFileContent ||
		report.StoresStdoutStderr {
		t.Fatalf("runner event stream report must stay non-executing and non-storing: %#v", report)
	}
	data, err := json.Marshal(report)
	if err != nil {
		t.Fatalf("marshal runner event stream report: %v", err)
	}
	body := string(data)
	for _, forbidden := range []string{"demo-secret", "sk-testsecret", `"prompt"`, `"message"`, `"rawInput"`, `"rawOutput"`, `"toolOutput"`, `"content"`, `"cost"`} {
		if strings.Contains(body, forbidden) {
			t.Fatalf("runner event stream report leaked forbidden field/value %q: %s", forbidden, body)
		}
	}
	if _, err := NewACPRunnerEventStreamFixture().Evaluate(ACPRunnerEventStreamFixtureRequest{EventCount: -1}); err == nil {
		t.Fatal("expected negative event count error")
	}
	if _, err := NewACPRunnerEventStreamFixture().Evaluate(ACPRunnerEventStreamFixtureRequest{MaxEventBytes: -1}); err == nil {
		t.Fatal("expected negative max event bytes error")
	}

	srv := NewServer("test")
	sessionID := createSessionForTest(t, srv)
	if _, err := srv.NewRunnerEventStreamReport(ACPRunnerEventStreamFixtureRequest{SessionID: "missing-session"}); err == nil {
		t.Fatal("expected unknown session error")
	}
	if _, err := srv.NewRunnerEventStreamReport(ACPRunnerEventStreamFixtureRequest{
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
	report, err = srv.NewRunnerEventStreamReport(ACPRunnerEventStreamFixtureRequest{
		SessionID:     sessionID,
		AdapterRunID:  run.ID,
		EventCount:    2,
		MaxEventBytes: 4096,
	})
	if err != nil {
		t.Fatalf("NewRunnerEventStreamReport: %v", err)
	}
	if !report.RunnerEventStreamReady ||
		report.SessionID != sessionID ||
		report.AdapterRunID != run.ID ||
		report.EventCount != 2 ||
		report.MaxEventBytes != 4096 ||
		report.RunnerEventStreamConsumesEvents ||
		report.EmitsRunnerEventContent {
		t.Fatalf("unexpected server runner event stream report: %#v", report)
	}
}

func TestACPStopReasonMappingFixtureReportsSafeReadiness(t *testing.T) {
	report, err := NewACPStopReasonMappingFixture().Evaluate(ACPStopReasonMappingFixtureRequest{
		SessionID:       "session-1",
		AdapterRunID:    "run-1",
		Source:          MethodSessionPrompt,
		RunnerOutcome:   "max_tokens",
		MaxTurnRequests: 12,
		MaxOutputTokens: 4096,
	})
	if err != nil {
		t.Fatalf("Evaluate stop reason mapping fixture: %v", err)
	}
	if report.Mode != "non_executing_stop_reason_mapping_fixture" ||
		report.SessionID != "session-1" ||
		report.AdapterRunID != "run-1" ||
		report.Source != MethodSessionPrompt ||
		report.RunnerOutcome != "max_tokens" ||
		report.Readiness != "fixture_ready" ||
		!report.Ready ||
		report.SafeSummary != "stop reason mapping fixture skeleton ready" ||
		len(report.BlockedReasons) != 3 ||
		report.MaxTurnRequests != 12 ||
		report.MaxOutputTokens != 4096 ||
		!report.StopReasonMappingReady ||
		!report.StopReasonMappingFixtureSkeleton ||
		!report.StopReasonEndTurnReady ||
		!report.StopReasonRefusalReady ||
		!report.StopReasonCancelledReady ||
		!report.StopReasonMaxTokensReady ||
		!report.StopReasonMaxTurnRequestsReady ||
		!report.StopReasonErrorMappingReady ||
		report.StopReasonMappingBlockedReasonCount != 3 ||
		report.StopReasonMappingSummaryCount != 1 ||
		report.StopReasonMappingConsumesRunnerCompletion ||
		report.StopReasonMappingEndsPromptTurn ||
		report.CallsModelRunner ||
		report.CallsToolRunner ||
		report.StartsModelRunner ||
		report.StartsToolRunner ||
		report.ModelExecutionStartEnabled ||
		report.ToolExecutionStartEnabled ||
		report.EmitsStopReasonContent ||
		!report.Redacted {
		t.Fatalf("unexpected stop reason mapping report: %#v", report)
	}
	blockedReasons := strings.Join(report.BlockedReasons, ",")
	for _, reason := range []string{
		"stop_reason_completion_consumption_disabled",
		"stop_reason_payload_storage_disabled",
		"stop_reason_prompt_completion_disabled",
	} {
		if !strings.Contains(blockedReasons, reason) {
			t.Fatalf("stop reason mapping report missing blocked reason %q: %#v", reason, report.BlockedReasons)
		}
	}
	if report.ExecutesPrompt || report.ExecutesTools || report.WritesFiles ||
		report.StoresPromptContent || report.StoresMessageBody || report.StoresEventData ||
		report.StoresAuditInput || report.StoresRunnerInput || report.StoresModelInput ||
		report.StoresToolInput || report.StoresRunnerEventPayload ||
		report.StoresModelRunnerEventPayload || report.StoresToolRunnerEventPayload ||
		report.StoresStopReasonPayload || report.StoresToolOutput ||
		report.StoresRawInput || report.StoresRawOutput || report.StoresUsageCost ||
		report.StoresDiffContent || report.StoresFileContent || report.StoresStdoutStderr {
		t.Fatalf("stop reason mapping report must stay non-executing and non-storing: %#v", report)
	}
	data, err := json.Marshal(report)
	if err != nil {
		t.Fatalf("marshal stop reason mapping report: %v", err)
	}
	body := string(data)
	for _, forbidden := range []string{"demo-secret", "sk-testsecret", `"prompt"`, `"message"`, `"rawInput"`, `"rawOutput"`, `"toolOutput"`, `"content"`, `"cost"`} {
		if strings.Contains(body, forbidden) {
			t.Fatalf("stop reason mapping report leaked forbidden field/value %q: %s", forbidden, body)
		}
	}
	if _, err := NewACPStopReasonMappingFixture().Evaluate(ACPStopReasonMappingFixtureRequest{MaxTurnRequests: -1}); err == nil {
		t.Fatal("expected negative max turn requests error")
	}
	if _, err := NewACPStopReasonMappingFixture().Evaluate(ACPStopReasonMappingFixtureRequest{MaxOutputTokens: -1}); err == nil {
		t.Fatal("expected negative max output tokens error")
	}

	srv := NewServer("test")
	sessionID := createSessionForTest(t, srv)
	if _, err := srv.NewStopReasonMappingReport(ACPStopReasonMappingFixtureRequest{SessionID: "missing-session"}); err == nil {
		t.Fatal("expected unknown session error")
	}
	if _, err := srv.NewStopReasonMappingReport(ACPStopReasonMappingFixtureRequest{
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
	report, err = srv.NewStopReasonMappingReport(ACPStopReasonMappingFixtureRequest{
		SessionID:       sessionID,
		AdapterRunID:    run.ID,
		RunnerOutcome:   "cancelled",
		MaxTurnRequests: 4,
		MaxOutputTokens: 1024,
	})
	if err != nil {
		t.Fatalf("NewStopReasonMappingReport: %v", err)
	}
	if !report.StopReasonMappingReady ||
		report.SessionID != sessionID ||
		report.AdapterRunID != run.ID ||
		report.RunnerOutcome != "cancelled" ||
		report.MaxTurnRequests != 4 ||
		report.MaxOutputTokens != 1024 ||
		report.StopReasonMappingConsumesRunnerCompletion ||
		report.StopReasonMappingEndsPromptTurn ||
		report.EmitsStopReasonContent ||
		report.StoresStopReasonPayload {
		t.Fatalf("unexpected server stop reason mapping report: %#v", report)
	}
}

func TestACPFinalResponseEnvelopeFixtureReportsSafeReadiness(t *testing.T) {
	report, err := NewACPFinalResponseEnvelopeFixture().Evaluate(ACPFinalResponseEnvelopeFixtureRequest{
		SessionID:                     "session-1",
		AdapterRunID:                  "run-1",
		Source:                        MethodSessionPrompt,
		StopReason:                    "max_tokens",
		PendingUpdateCount:            2,
		PendingPermissionRequestCount: 1,
	})
	if err != nil {
		t.Fatalf("Evaluate final response envelope fixture: %v", err)
	}
	if report.Mode != "non_executing_final_response_envelope_fixture" ||
		report.SessionID != "session-1" ||
		report.AdapterRunID != "run-1" ||
		report.Source != MethodSessionPrompt ||
		report.StopReason != "max_tokens" ||
		report.Readiness != "fixture_ready" ||
		!report.Ready ||
		report.SafeSummary != "final response envelope fixture skeleton ready" ||
		len(report.BlockedReasons) != 3 ||
		report.PendingUpdateCount != 2 ||
		report.PendingPermissionRequestCount != 1 ||
		!report.FinalResponseEnvelopeReady ||
		!report.FinalResponseEnvelopeFixtureSkeleton ||
		!report.FinalResponsePendingFlushReady ||
		!report.FinalResponseStopReasonReady ||
		!report.FinalResponseMetaEnvelopeReady ||
		!report.FinalResponseUpdateFlushReady ||
		!report.FinalResponseCancelMappingReady ||
		report.FinalResponseEnvelopeBlockedReasonCount != 3 ||
		report.FinalResponseEnvelopeSummaryCount != 1 ||
		report.FinalResponseEnvelopeConsumesRunnerResult ||
		report.FinalResponseEnvelopeCompletesPrompt ||
		report.CallsModelRunner ||
		report.CallsToolRunner ||
		report.StartsModelRunner ||
		report.StartsToolRunner ||
		report.ModelExecutionStartEnabled ||
		report.ToolExecutionStartEnabled ||
		report.EmitsFinalResponseContent ||
		!report.Redacted {
		t.Fatalf("unexpected final response envelope report: %#v", report)
	}
	blockedReasons := strings.Join(report.BlockedReasons, ",")
	for _, reason := range []string{
		"final_response_runner_result_consumption_disabled",
		"final_response_payload_storage_disabled",
		"final_response_prompt_completion_disabled",
	} {
		if !strings.Contains(blockedReasons, reason) {
			t.Fatalf("final response envelope report missing blocked reason %q: %#v", reason, report.BlockedReasons)
		}
	}
	if report.ExecutesPrompt || report.ExecutesTools || report.WritesFiles ||
		report.StoresPromptContent || report.StoresMessageBody || report.StoresEventData ||
		report.StoresAuditInput || report.StoresRunnerInput || report.StoresModelInput ||
		report.StoresToolInput || report.StoresRunnerEventPayload ||
		report.StoresModelRunnerEventPayload || report.StoresToolRunnerEventPayload ||
		report.StoresStopReasonPayload || report.StoresFinalResponsePayload ||
		report.StoresToolOutput || report.StoresRawInput || report.StoresRawOutput ||
		report.StoresUsageCost || report.StoresDiffContent || report.StoresFileContent ||
		report.StoresStdoutStderr {
		t.Fatalf("final response envelope report must stay non-executing and non-storing: %#v", report)
	}
	data, err := json.Marshal(report)
	if err != nil {
		t.Fatalf("marshal final response envelope report: %v", err)
	}
	body := string(data)
	for _, forbidden := range []string{"demo-secret", "sk-testsecret", `"prompt"`, `"message"`, `"rawInput"`, `"rawOutput"`, `"toolOutput"`, `"content"`, `"cost"`} {
		if strings.Contains(body, forbidden) {
			t.Fatalf("final response envelope report leaked forbidden field/value %q: %s", forbidden, body)
		}
	}
	if _, err := NewACPFinalResponseEnvelopeFixture().Evaluate(ACPFinalResponseEnvelopeFixtureRequest{PendingUpdateCount: -1}); err == nil {
		t.Fatal("expected negative pending update count error")
	}
	if _, err := NewACPFinalResponseEnvelopeFixture().Evaluate(ACPFinalResponseEnvelopeFixtureRequest{PendingPermissionRequestCount: -1}); err == nil {
		t.Fatal("expected negative pending permission request count error")
	}

	srv := NewServer("test")
	sessionID := createSessionForTest(t, srv)
	if _, err := srv.NewFinalResponseEnvelopeReport(ACPFinalResponseEnvelopeFixtureRequest{SessionID: "missing-session"}); err == nil {
		t.Fatal("expected unknown session error")
	}
	if _, err := srv.NewFinalResponseEnvelopeReport(ACPFinalResponseEnvelopeFixtureRequest{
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
	report, err = srv.NewFinalResponseEnvelopeReport(ACPFinalResponseEnvelopeFixtureRequest{
		SessionID:                     sessionID,
		AdapterRunID:                  run.ID,
		StopReason:                    StopReasonCancelled,
		PendingUpdateCount:            1,
		PendingPermissionRequestCount: 0,
	})
	if err != nil {
		t.Fatalf("NewFinalResponseEnvelopeReport: %v", err)
	}
	if !report.FinalResponseEnvelopeReady ||
		report.SessionID != sessionID ||
		report.AdapterRunID != run.ID ||
		report.StopReason != StopReasonCancelled ||
		report.PendingUpdateCount != 1 ||
		report.PendingPermissionRequestCount != 0 ||
		report.FinalResponseEnvelopeConsumesRunnerResult ||
		report.FinalResponseEnvelopeCompletesPrompt ||
		report.EmitsFinalResponseContent ||
		report.StoresFinalResponsePayload {
		t.Fatalf("unexpected server final response envelope report: %#v", report)
	}
}

func TestACPRunnerExecutionDryRunCoordinatorReportsSafeReadiness(t *testing.T) {
	report, err := NewACPRunnerExecutionDryRunCoordinator().Evaluate(ACPRunnerExecutionDryRunRequest{
		SessionID:                     "session-1",
		AdapterRunID:                  "run-1",
		Source:                        MethodSessionPrompt,
		StopReason:                    "max_tokens",
		MaxTurnRequests:               4,
		ToolCallBudget:                2,
		EventCount:                    3,
		PendingUpdateCount:            1,
		PendingPermissionRequestCount: 1,
	})
	if err != nil {
		t.Fatalf("Evaluate runner execution dry-run coordinator: %v", err)
	}
	if report.Mode != "non_executing_runner_execution_dry_run_coordinator" ||
		report.SessionID != "session-1" ||
		report.AdapterRunID != "run-1" ||
		report.Source != MethodSessionPrompt ||
		report.StopReason != "max_tokens" ||
		report.Readiness != "dry_run_ready" ||
		!report.Ready ||
		report.SafeSummary != "runner execution dry-run coordinator skeleton ready" ||
		len(report.BlockedReasons) != 4 ||
		report.MaxTurnRequests != 4 ||
		report.ToolCallBudget != 2 ||
		report.EventCount != 3 ||
		report.PendingUpdateCount != 1 ||
		report.PendingPermissionRequestCount != 1 ||
		!report.RunnerExecutionDryRunReady ||
		!report.RunnerExecutionDryRunCoordinatorSkeleton ||
		!report.RunnerExecutionConnectorReady ||
		!report.RunnerExecutionHandoffReady ||
		!report.RunnerExecutionEventStreamReady ||
		!report.RunnerExecutionStopReasonReady ||
		!report.RunnerExecutionFinalResponseReady ||
		report.RunnerExecutionBlockedReasonCount != 4 ||
		report.RunnerExecutionSummaryCount != 1 ||
		report.RunnerExecutionDryRunCallsRunner ||
		report.RunnerExecutionDryRunConsumesEvents ||
		report.RunnerExecutionDryRunCompletesPrompt ||
		report.CallsModelRunner ||
		report.CallsToolRunner ||
		report.StartsModelRunner ||
		report.StartsToolRunner ||
		report.ModelExecutionStartEnabled ||
		report.ToolExecutionStartEnabled ||
		report.EmitsRunnerExecutionContent ||
		!report.Redacted {
		t.Fatalf("unexpected runner execution dry-run report: %#v", report)
	}
	blockedReasons := strings.Join(report.BlockedReasons, ",")
	for _, reason := range []string{
		"runner_execution_model_call_disabled",
		"runner_execution_tool_call_disabled",
		"runner_execution_result_consumption_disabled",
		"runner_execution_payload_storage_disabled",
	} {
		if !strings.Contains(blockedReasons, reason) {
			t.Fatalf("runner execution dry-run report missing blocked reason %q: %#v", reason, report.BlockedReasons)
		}
	}
	if report.ExecutesPrompt || report.ExecutesTools || report.WritesFiles ||
		report.StoresPromptContent || report.StoresMessageBody || report.StoresEventData ||
		report.StoresAuditInput || report.StoresRunnerInput || report.StoresModelInput ||
		report.StoresToolInput || report.StoresExecutionHandoffPayload ||
		report.StoresExecutionBudget || report.StoresRunnerEventPayload ||
		report.StoresModelRunnerEventPayload || report.StoresToolRunnerEventPayload ||
		report.StoresStopReasonPayload || report.StoresFinalResponsePayload ||
		report.StoresRunnerExecutionPayload || report.StoresToolOutput ||
		report.StoresRawInput || report.StoresRawOutput || report.StoresUsageCost ||
		report.StoresDiffContent || report.StoresFileContent || report.StoresStdoutStderr {
		t.Fatalf("runner execution dry-run report must stay non-executing and non-storing: %#v", report)
	}
	data, err := json.Marshal(report)
	if err != nil {
		t.Fatalf("marshal runner execution dry-run report: %v", err)
	}
	body := string(data)
	for _, forbidden := range []string{"demo-secret", "sk-testsecret", `"prompt"`, `"message"`, `"rawInput"`, `"rawOutput"`, `"toolOutput"`, `"content"`, `"cost"`} {
		if strings.Contains(body, forbidden) {
			t.Fatalf("runner execution dry-run report leaked forbidden field/value %q: %s", forbidden, body)
		}
	}
	for name, request := range map[string]ACPRunnerExecutionDryRunRequest{
		"max turn requests":                {MaxTurnRequests: -1},
		"tool call budget":                 {ToolCallBudget: -1},
		"event count":                      {EventCount: -1},
		"pending update count":             {PendingUpdateCount: -1},
		"pending permission request count": {PendingPermissionRequestCount: -1},
	} {
		if _, err := NewACPRunnerExecutionDryRunCoordinator().Evaluate(request); err == nil {
			t.Fatalf("expected negative %s error", name)
		}
	}

	srv := NewServer("test")
	sessionID := createSessionForTest(t, srv)
	if _, err := srv.NewRunnerExecutionDryRunReport(ACPRunnerExecutionDryRunRequest{SessionID: "missing-session"}); err == nil {
		t.Fatal("expected unknown session error")
	}
	if _, err := srv.NewRunnerExecutionDryRunReport(ACPRunnerExecutionDryRunRequest{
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
	report, err = srv.NewRunnerExecutionDryRunReport(ACPRunnerExecutionDryRunRequest{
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
		t.Fatalf("NewRunnerExecutionDryRunReport: %v", err)
	}
	if !report.RunnerExecutionDryRunReady ||
		report.SessionID != sessionID ||
		report.AdapterRunID != run.ID ||
		report.StopReason != StopReasonCancelled ||
		report.MaxTurnRequests != 2 ||
		report.ToolCallBudget != 1 ||
		report.EventCount != 1 ||
		report.PendingUpdateCount != 1 ||
		report.PendingPermissionRequestCount != 0 ||
		report.RunnerExecutionDryRunCallsRunner ||
		report.RunnerExecutionDryRunConsumesEvents ||
		report.RunnerExecutionDryRunCompletesPrompt ||
		report.EmitsRunnerExecutionContent ||
		report.StoresRunnerExecutionPayload {
		t.Fatalf("unexpected server runner execution dry-run report: %#v", report)
	}
}
