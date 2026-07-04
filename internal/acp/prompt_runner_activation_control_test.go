package acp

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestACPPromptRunnerOperatorEnablementChecklistReportsBlockedChecks(t *testing.T) {
	report, err := NewACPPromptRunnerOperatorEnablementChecklist().Evaluate(ACPPromptRunnerOperatorEnablementChecklistRequest{
		ACPPromptRunnerRealRunActivationRehearsalGateRequest: ACPPromptRunnerRealRunActivationRehearsalGateRequest{
			ACPPromptRunnerRealRunReadinessReviewRequest: ACPPromptRunnerRealRunReadinessReviewRequest{
				SessionID:                     "session-1",
				AdapterRunID:                  "run-1",
				Source:                        MethodSessionPrompt,
				StopReason:                    StopReasonRefusal,
				MaxTurnRequests:               8,
				ToolCallBudget:                5,
				EventCount:                    2,
				PendingUpdateCount:            1,
				PendingPermissionRequestCount: 0,
			},
		},
	})
	if err != nil {
		t.Fatalf("Evaluate prompt runner operator enablement checklist: %v", err)
	}
	if report.Mode != "non_executing_prompt_runner_operator_enablement_checklist" ||
		report.SessionID != "session-1" ||
		report.AdapterRunID != "run-1" ||
		report.Source != MethodSessionPrompt ||
		report.StopReason != StopReasonRefusal ||
		report.Readiness != "operator_enablement_blocked" ||
		!report.Ready ||
		report.SafeSummary != "prompt runner operator enablement checklist fixture blocked" ||
		len(report.BlockedReasons) != 9 ||
		len(report.ChecklistChecks) != 34 ||
		report.RealRunActivationRehearsalGateReadiness != "activation_rehearsal_blocked" ||
		report.RealRunActivationRehearsalGateBlockedReasonCount != 7 ||
		report.RealRunActivationRehearsalGateCheckCount != 31 ||
		report.KillSwitchState != "engaged" ||
		!report.KillSwitchEngaged ||
		report.OperatorEnablementChecklistSwitchEnabled ||
		report.OperatorRunbookReady ||
		report.OperatorRollbackConfirmationReady ||
		report.ReleaseReadinessReady ||
		report.OperatorConfirmationBoundaryReady ||
		report.TestGateReady ||
		report.RegressionGateReady ||
		!report.RemoteEndpointClosed ||
		report.MaxTurnRequests != 8 ||
		report.ToolCallBudget != 5 ||
		report.EventCount != 2 ||
		report.PendingUpdateCount != 1 ||
		report.PendingPermissionRequestCount != 0 ||
		report.PromptRunnerOperatorEnablementChecklistMode != "non_executing_prompt_runner_operator_enablement_checklist" ||
		report.PromptRunnerOperatorEnablementChecklistReady ||
		!report.PromptRunnerOperatorEnablementChecklistSkeleton ||
		report.PromptRunnerOperatorEnablementChecklistAllowed ||
		report.PromptRunnerOperatorEnablementChecklistMethodCallable ||
		!report.PromptRunnerOperatorEnablementChecklistEvaluatesActivationRehearsalGate ||
		report.PromptRunnerOperatorEnablementChecklistActivationRehearsalGateReady ||
		report.PromptRunnerOperatorEnablementChecklistSwitchEnabled ||
		report.PromptRunnerOperatorEnablementChecklistKillSwitchDisengaged ||
		report.PromptRunnerOperatorEnablementChecklistOperatorConfirmation ||
		report.PromptRunnerOperatorEnablementChecklistRunbookReady ||
		report.PromptRunnerOperatorEnablementChecklistRollbackConfirmationReady ||
		report.PromptRunnerOperatorEnablementChecklistTestGateReady ||
		report.PromptRunnerOperatorEnablementChecklistRegressionGateReady ||
		report.PromptRunnerOperatorEnablementChecklistReleaseReadinessReady ||
		!report.PromptRunnerOperatorEnablementChecklistRemoteEndpointClosed ||
		!report.PromptRunnerOperatorEnablementChecklistNoStorePolicyReady ||
		report.PromptRunnerOperatorEnablementChecklistBlockedReasonCount != 9 ||
		report.PromptRunnerOperatorEnablementChecklistCheckCount != 34 ||
		report.PromptRunnerOperatorEnablementChecklistSummaryCount != 1 ||
		report.PromptRunnerOperatorEnablementChecklistStartsRunner ||
		report.PromptRunnerOperatorEnablementChecklistPassesControl ||
		report.PromptRunnerOperatorEnablementChecklistCallsModelRunner ||
		report.PromptRunnerOperatorEnablementChecklistCallsToolRunner ||
		report.PromptRunnerOperatorEnablementChecklistStartsModelRunner ||
		report.PromptRunnerOperatorEnablementChecklistStartsToolRunner ||
		report.PromptRunnerOperatorEnablementChecklistFlushesPendingResponse ||
		report.PromptRunnerOperatorEnablementChecklistCompletesPrompt ||
		report.PromptRunnerOperatorEnablementChecklistDispatchesClientResponse ||
		report.EmitsPromptRunnerOperatorEnablementChecklistContent ||
		report.CallsModelRunner ||
		report.CallsToolRunner ||
		report.StartsModelRunner ||
		report.StartsToolRunner ||
		report.ModelExecutionStartEnabled ||
		report.ToolExecutionStartEnabled ||
		!report.Redacted {
		t.Fatalf("unexpected prompt runner operator enablement checklist report: %#v", report)
	}
	for index, expected := range []struct {
		condition     string
		requiredState string
		actualState   string
		ready         bool
		reason        string
	}{
		{"activation_rehearsal_gate", "ready", "not_ready", false, "prompt_runner_operator_enablement_checklist_activation_rehearsal_gate_not_ready"},
		{"operator_enablement_switch", "enabled", "disabled", false, "prompt_runner_operator_enablement_checklist_switch_disabled"},
		{"kill_switch_state", "disengaged", "engaged", false, "prompt_runner_operator_enablement_checklist_kill_switch_engaged"},
	} {
		check := report.ChecklistChecks[index]
		if check.Condition != expected.condition ||
			check.RequiredState != expected.requiredState ||
			check.ActualState != expected.actualState ||
			check.Ready != expected.ready ||
			!check.BlocksChecklist ||
			check.BlockedReason != expected.reason {
			t.Fatalf("unexpected prompt runner operator enablement checklist check %d: %#v", index, check)
		}
	}
	blockedReasons := strings.Join(report.BlockedReasons, ",")
	for _, reason := range []string{
		"prompt_runner_operator_enablement_checklist_activation_rehearsal_gate_not_ready",
		"prompt_runner_operator_enablement_checklist_switch_disabled",
		"prompt_runner_operator_enablement_checklist_kill_switch_engaged",
		"prompt_runner_operator_enablement_checklist_operator_confirmation_not_ready",
		"prompt_runner_operator_enablement_checklist_runbook_not_ready",
		"prompt_runner_operator_enablement_checklist_rollback_confirmation_not_ready",
		"prompt_runner_operator_enablement_checklist_test_gate_not_ready",
		"prompt_runner_operator_enablement_checklist_regression_gate_not_ready",
		"prompt_runner_operator_enablement_checklist_release_readiness_not_ready",
	} {
		if !strings.Contains(blockedReasons, reason) {
			t.Fatalf("prompt runner operator enablement checklist missing blocked reason %q: %#v", reason, report.BlockedReasons)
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
		report.StoresPromptRunnerRealRunActivationRehearsalGatePayload ||
		report.StoresPromptRunnerOperatorEnablementChecklistPayload ||
		report.StoresToolOutput || report.StoresRawInput || report.StoresRawOutput ||
		report.StoresUsageCost || report.StoresDiffContent || report.StoresFileContent ||
		report.StoresStdoutStderr {
		t.Fatalf("prompt runner operator enablement checklist report must stay non-executing and non-storing: %#v", report)
	}

	readyRequest := ACPPromptRunnerOperatorEnablementChecklistRequest{
		ACPPromptRunnerRealRunActivationRehearsalGateRequest: ACPPromptRunnerRealRunActivationRehearsalGateRequest{
			ACPPromptRunnerRealRunReadinessReviewRequest: ACPPromptRunnerRealRunReadinessReviewRequest{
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
			},
			RealRunActivationRehearsalSwitchEnabled: true,
		},
		OperatorEnablementChecklistSwitchEnabled: true,
		OperatorRunbookReady:                     true,
		OperatorRollbackConfirmationReady:        true,
		ReleaseReadinessReady:                    true,
	}
	readyReport, err := NewACPPromptRunnerOperatorEnablementChecklist().Evaluate(readyRequest)
	if err != nil {
		t.Fatalf("Evaluate prompt runner operator enablement checklist ready case: %v", err)
	}
	if readyReport.Readiness != "operator_enablement_ready" ||
		readyReport.SafeSummary != "prompt runner operator enablement checklist fixture ready" ||
		len(readyReport.BlockedReasons) != 0 ||
		readyReport.RealRunActivationRehearsalGateReadiness != "activation_rehearsal_ready" ||
		readyReport.RealRunActivationRehearsalGateBlockedReasonCount != 0 ||
		!readyReport.PromptRunnerOperatorEnablementChecklistReady ||
		!readyReport.PromptRunnerOperatorEnablementChecklistAllowed ||
		readyReport.PromptRunnerOperatorEnablementChecklistMethodCallable ||
		!readyReport.PromptRunnerOperatorEnablementChecklistActivationRehearsalGateReady ||
		!readyReport.PromptRunnerOperatorEnablementChecklistSwitchEnabled ||
		!readyReport.PromptRunnerOperatorEnablementChecklistKillSwitchDisengaged ||
		!readyReport.PromptRunnerOperatorEnablementChecklistOperatorConfirmation ||
		!readyReport.PromptRunnerOperatorEnablementChecklistRunbookReady ||
		!readyReport.PromptRunnerOperatorEnablementChecklistRollbackConfirmationReady ||
		!readyReport.PromptRunnerOperatorEnablementChecklistTestGateReady ||
		!readyReport.PromptRunnerOperatorEnablementChecklistRegressionGateReady ||
		!readyReport.PromptRunnerOperatorEnablementChecklistReleaseReadinessReady ||
		!readyReport.PromptRunnerOperatorEnablementChecklistRemoteEndpointClosed ||
		!readyReport.PromptRunnerOperatorEnablementChecklistNoStorePolicyReady ||
		readyReport.PromptRunnerOperatorEnablementChecklistStartsRunner ||
		readyReport.PromptRunnerOperatorEnablementChecklistPassesControl ||
		readyReport.PromptRunnerOperatorEnablementChecklistFlushesPendingResponse ||
		readyReport.PromptRunnerOperatorEnablementChecklistCompletesPrompt ||
		readyReport.PromptRunnerOperatorEnablementChecklistDispatchesClientResponse ||
		readyReport.EmitsPromptRunnerOperatorEnablementChecklistContent ||
		readyReport.StoresPromptRunnerOperatorEnablementChecklistPayload {
		t.Fatalf("unexpected ready prompt runner operator enablement checklist report: %#v", readyReport)
	}
	blockedRequest := readyRequest
	blockedRequest.ModelRunnerStartEnabled = true
	blockedRequest.OperatorEnablementChecklistPayloadStorageEnabled = true
	blockedReport, err := NewACPPromptRunnerOperatorEnablementChecklist().Evaluate(blockedRequest)
	if err != nil {
		t.Fatalf("Evaluate prompt runner operator enablement checklist blocked case: %v", err)
	}
	blockedReasons = strings.Join(blockedReport.BlockedReasons, ",")
	if len(blockedReport.BlockedReasons) != 4 ||
		!strings.Contains(blockedReasons, "prompt_runner_operator_enablement_checklist_activation_rehearsal_gate_not_ready") ||
		!strings.Contains(blockedReasons, "prompt_runner_operator_enablement_checklist_no_store_policy_not_ready") ||
		!strings.Contains(blockedReasons, "prompt_runner_operator_enablement_checklist_model_runner_start_enabled") ||
		!strings.Contains(blockedReasons, "prompt_runner_operator_enablement_checklist_payload_storage_enabled") ||
		blockedReport.PromptRunnerOperatorEnablementChecklistAllowed ||
		blockedReport.PromptRunnerOperatorEnablementChecklistStartsRunner ||
		blockedReport.PromptRunnerOperatorEnablementChecklistCallsModelRunner ||
		blockedReport.StoresPromptRunnerOperatorEnablementChecklistPayload {
		t.Fatalf("unexpected blocked prompt runner operator enablement checklist report: %#v", blockedReport)
	}

	data, err := json.Marshal(report)
	if err != nil {
		t.Fatalf("marshal prompt runner operator enablement checklist report: %v", err)
	}
	body := string(data)
	for _, forbidden := range []string{"demo-secret", "sk-testsecret", `"prompt"`, `"message"`, `"rawInput"`, `"rawOutput"`, `"toolOutput"`, `"content"`, `"cost"`} {
		if strings.Contains(body, forbidden) {
			t.Fatalf("prompt runner operator enablement checklist report leaked forbidden field/value %q: %s", forbidden, body)
		}
	}
	for name, request := range map[string]ACPPromptRunnerOperatorEnablementChecklistRequest{
		"max turn requests":                {ACPPromptRunnerRealRunActivationRehearsalGateRequest: ACPPromptRunnerRealRunActivationRehearsalGateRequest{ACPPromptRunnerRealRunReadinessReviewRequest: ACPPromptRunnerRealRunReadinessReviewRequest{MaxTurnRequests: -1}}},
		"tool call budget":                 {ACPPromptRunnerRealRunActivationRehearsalGateRequest: ACPPromptRunnerRealRunActivationRehearsalGateRequest{ACPPromptRunnerRealRunReadinessReviewRequest: ACPPromptRunnerRealRunReadinessReviewRequest{ToolCallBudget: -1}}},
		"event count":                      {ACPPromptRunnerRealRunActivationRehearsalGateRequest: ACPPromptRunnerRealRunActivationRehearsalGateRequest{ACPPromptRunnerRealRunReadinessReviewRequest: ACPPromptRunnerRealRunReadinessReviewRequest{EventCount: -1}}},
		"pending update count":             {ACPPromptRunnerRealRunActivationRehearsalGateRequest: ACPPromptRunnerRealRunActivationRehearsalGateRequest{ACPPromptRunnerRealRunReadinessReviewRequest: ACPPromptRunnerRealRunReadinessReviewRequest{PendingUpdateCount: -1}}},
		"pending permission request count": {ACPPromptRunnerRealRunActivationRehearsalGateRequest: ACPPromptRunnerRealRunActivationRehearsalGateRequest{ACPPromptRunnerRealRunReadinessReviewRequest: ACPPromptRunnerRealRunReadinessReviewRequest{PendingPermissionRequestCount: -1}}},
	} {
		if _, err := NewACPPromptRunnerOperatorEnablementChecklist().Evaluate(request); err == nil {
			t.Fatalf("expected negative %s error", name)
		}
	}

	srv := NewServer("test")
	sessionID := createSessionForTest(t, srv)
	if _, err := srv.NewPromptRunnerOperatorEnablementChecklistReport(ACPPromptRunnerOperatorEnablementChecklistRequest{
		ACPPromptRunnerRealRunActivationRehearsalGateRequest: ACPPromptRunnerRealRunActivationRehearsalGateRequest{
			ACPPromptRunnerRealRunReadinessReviewRequest: ACPPromptRunnerRealRunReadinessReviewRequest{SessionID: "missing-session"},
		},
	}); err == nil {
		t.Fatal("expected unknown session error")
	}
	if _, err := srv.NewPromptRunnerOperatorEnablementChecklistReport(ACPPromptRunnerOperatorEnablementChecklistRequest{
		ACPPromptRunnerRealRunActivationRehearsalGateRequest: ACPPromptRunnerRealRunActivationRehearsalGateRequest{
			ACPPromptRunnerRealRunReadinessReviewRequest: ACPPromptRunnerRealRunReadinessReviewRequest{
				SessionID:    sessionID,
				AdapterRunID: "missing-run",
			},
		},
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
	report, err = srv.NewPromptRunnerOperatorEnablementChecklistReport(ACPPromptRunnerOperatorEnablementChecklistRequest{
		ACPPromptRunnerRealRunActivationRehearsalGateRequest: ACPPromptRunnerRealRunActivationRehearsalGateRequest{
			ACPPromptRunnerRealRunReadinessReviewRequest: ACPPromptRunnerRealRunReadinessReviewRequest{
				SessionID:    sessionID,
				AdapterRunID: run.ID,
			},
		},
	})
	if err != nil {
		t.Fatalf("NewPromptRunnerOperatorEnablementChecklistReport: %v", err)
	}
	if !report.PromptRunnerOperatorEnablementChecklistSkeleton ||
		report.SessionID != sessionID ||
		report.AdapterRunID != run.ID ||
		report.PromptRunnerOperatorEnablementChecklistBlockedReasonCount != 9 ||
		report.PromptRunnerOperatorEnablementChecklistCheckCount != 34 ||
		report.PromptRunnerOperatorEnablementChecklistStartsRunner ||
		report.PromptRunnerOperatorEnablementChecklistPassesControl ||
		report.PromptRunnerOperatorEnablementChecklistFlushesPendingResponse ||
		report.EmitsPromptRunnerOperatorEnablementChecklistContent ||
		report.StoresPromptRunnerOperatorEnablementChecklistPayload {
		t.Fatalf("unexpected server prompt runner operator enablement checklist report: %#v", report)
	}
}

func TestACPPromptRunnerControlledActivationEntryReportsBlockedChecks(t *testing.T) {
	report, err := NewACPPromptRunnerControlledActivationEntry().Evaluate(ACPPromptRunnerControlledActivationEntryRequest{
		ACPPromptRunnerOperatorEnablementChecklistRequest: ACPPromptRunnerOperatorEnablementChecklistRequest{
			ACPPromptRunnerRealRunActivationRehearsalGateRequest: ACPPromptRunnerRealRunActivationRehearsalGateRequest{
				ACPPromptRunnerRealRunReadinessReviewRequest: ACPPromptRunnerRealRunReadinessReviewRequest{
					SessionID:                     "session-1",
					AdapterRunID:                  "run-1",
					Source:                        MethodSessionPrompt,
					StopReason:                    StopReasonRefusal,
					MaxTurnRequests:               8,
					ToolCallBudget:                5,
					EventCount:                    2,
					PendingUpdateCount:            1,
					PendingPermissionRequestCount: 0,
				},
			},
		},
	})
	if err != nil {
		t.Fatalf("Evaluate prompt runner controlled activation entry: %v", err)
	}
	if report.Mode != "non_executing_prompt_runner_controlled_activation_entry" ||
		report.SessionID != "session-1" ||
		report.AdapterRunID != "run-1" ||
		report.Source != MethodSessionPrompt ||
		report.StopReason != StopReasonRefusal ||
		report.Readiness != "controlled_activation_entry_blocked" ||
		!report.Ready ||
		report.SafeSummary != "prompt runner controlled activation entry fixture blocked" ||
		len(report.BlockedReasons) != 10 ||
		len(report.ControlledActivationChecks) != 36 ||
		report.OperatorEnablementChecklistReadiness != "operator_enablement_blocked" ||
		report.OperatorEnablementChecklistBlockedReasonCount != 9 ||
		report.OperatorEnablementChecklistCheckCount != 34 ||
		report.KillSwitchState != "engaged" ||
		!report.KillSwitchEngaged ||
		report.ControlledActivationEntrySwitchEnabled ||
		report.ControlledActivationAllowlistReady ||
		report.ControlledActivationRollbackReady ||
		report.ControlledActivationGateChainReady ||
		report.OperatorConfirmationBoundaryReady ||
		report.TestGateReady ||
		report.RegressionGateReady ||
		report.ReleaseReadinessReady ||
		!report.RemoteEndpointClosed ||
		report.MaxTurnRequests != 8 ||
		report.ToolCallBudget != 5 ||
		report.EventCount != 2 ||
		report.PendingUpdateCount != 1 ||
		report.PendingPermissionRequestCount != 0 ||
		report.PromptRunnerControlledActivationEntryMode != "non_executing_prompt_runner_controlled_activation_entry" ||
		report.PromptRunnerControlledActivationEntryReady ||
		!report.PromptRunnerControlledActivationEntrySkeleton ||
		report.PromptRunnerControlledActivationEntryAllowed ||
		report.PromptRunnerControlledActivationEntryMethodCallable ||
		!report.PromptRunnerControlledActivationEntryEvaluatesOperatorChecklist ||
		report.PromptRunnerControlledActivationEntryOperatorChecklistReady ||
		report.PromptRunnerControlledActivationEntrySwitchEnabled ||
		report.PromptRunnerControlledActivationEntryKillSwitchDisengaged ||
		report.PromptRunnerControlledActivationEntryAllowlistReady ||
		report.PromptRunnerControlledActivationEntryRollbackReady ||
		report.PromptRunnerControlledActivationEntryGateChainReady ||
		report.PromptRunnerControlledActivationEntryOperatorConfirmation ||
		report.PromptRunnerControlledActivationEntryTestGateReady ||
		report.PromptRunnerControlledActivationEntryRegressionGateReady ||
		report.PromptRunnerControlledActivationEntryReleaseReadinessReady ||
		!report.PromptRunnerControlledActivationEntryRemoteEndpointClosed ||
		!report.PromptRunnerControlledActivationEntryNoStorePolicyReady ||
		report.PromptRunnerControlledActivationEntryBlockedReasonCount != 10 ||
		report.PromptRunnerControlledActivationEntryCheckCount != 36 ||
		report.PromptRunnerControlledActivationEntrySummaryCount != 1 ||
		report.PromptRunnerControlledActivationEntryStartsRunner ||
		report.PromptRunnerControlledActivationEntryPassesControl ||
		report.PromptRunnerControlledActivationEntryCallsModelRunner ||
		report.PromptRunnerControlledActivationEntryCallsToolRunner ||
		report.PromptRunnerControlledActivationEntryStartsModelRunner ||
		report.PromptRunnerControlledActivationEntryStartsToolRunner ||
		report.PromptRunnerControlledActivationEntryFlushesPendingResponse ||
		report.PromptRunnerControlledActivationEntryCompletesPrompt ||
		report.PromptRunnerControlledActivationEntryDispatchesClientResponse ||
		report.EmitsPromptRunnerControlledActivationEntryContent ||
		report.StoresPromptRunnerControlledActivationEntryPayload ||
		report.CallsModelRunner ||
		report.CallsToolRunner ||
		report.StartsModelRunner ||
		report.StartsToolRunner ||
		report.ModelExecutionStartEnabled ||
		report.ToolExecutionStartEnabled ||
		!report.Redacted {
		t.Fatalf("unexpected prompt runner controlled activation entry report: %#v", report)
	}
	for index, expected := range []struct {
		condition     string
		requiredState string
		actualState   string
		ready         bool
		reason        string
	}{
		{"operator_enablement_checklist", "ready", "not_ready", false, "prompt_runner_controlled_activation_entry_operator_checklist_not_ready"},
		{"controlled_activation_entry_switch", "enabled", "disabled", false, "prompt_runner_controlled_activation_entry_switch_disabled"},
		{"kill_switch_state", "disengaged", "engaged", false, "prompt_runner_controlled_activation_entry_kill_switch_engaged"},
	} {
		check := report.ControlledActivationChecks[index]
		if check.Condition != expected.condition ||
			check.RequiredState != expected.requiredState ||
			check.ActualState != expected.actualState ||
			check.Ready != expected.ready ||
			!check.BlocksControlledActivation ||
			check.BlockedReason != expected.reason {
			t.Fatalf("unexpected prompt runner controlled activation entry check %d: %#v", index, check)
		}
	}
	blockedReasons := strings.Join(report.BlockedReasons, ",")
	for _, reason := range []string{
		"prompt_runner_controlled_activation_entry_operator_checklist_not_ready",
		"prompt_runner_controlled_activation_entry_switch_disabled",
		"prompt_runner_controlled_activation_entry_kill_switch_engaged",
		"prompt_runner_controlled_activation_entry_allowlist_not_ready",
		"prompt_runner_controlled_activation_entry_rollback_not_ready",
		"prompt_runner_controlled_activation_entry_gate_chain_not_ready",
		"prompt_runner_controlled_activation_entry_operator_confirmation_not_ready",
		"prompt_runner_controlled_activation_entry_test_gate_not_ready",
		"prompt_runner_controlled_activation_entry_regression_gate_not_ready",
		"prompt_runner_controlled_activation_entry_release_readiness_not_ready",
	} {
		if !strings.Contains(blockedReasons, reason) {
			t.Fatalf("prompt runner controlled activation entry missing blocked reason %q: %#v", reason, report.BlockedReasons)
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
		report.StoresPromptRunnerRealRunActivationRehearsalGatePayload ||
		report.StoresPromptRunnerControlledActivationEntryPayload ||
		report.StoresToolOutput || report.StoresRawInput || report.StoresRawOutput ||
		report.StoresUsageCost || report.StoresDiffContent || report.StoresFileContent ||
		report.StoresStdoutStderr {
		t.Fatalf("prompt runner controlled activation entry report must stay non-executing and non-storing: %#v", report)
	}

	readyRequest := ACPPromptRunnerControlledActivationEntryRequest{
		ACPPromptRunnerOperatorEnablementChecklistRequest: ACPPromptRunnerOperatorEnablementChecklistRequest{
			ACPPromptRunnerRealRunActivationRehearsalGateRequest: ACPPromptRunnerRealRunActivationRehearsalGateRequest{
				ACPPromptRunnerRealRunReadinessReviewRequest: ACPPromptRunnerRealRunReadinessReviewRequest{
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
				},
				RealRunActivationRehearsalSwitchEnabled: true,
			},
			OperatorEnablementChecklistSwitchEnabled: true,
			OperatorRunbookReady:                     true,
			OperatorRollbackConfirmationReady:        true,
			ReleaseReadinessReady:                    true,
		},
		ControlledActivationEntrySwitchEnabled: true,
		ControlledActivationAllowlistReady:     true,
		ControlledActivationRollbackReady:      true,
		ControlledActivationGateChainReady:     true,
	}
	readyReport, err := NewACPPromptRunnerControlledActivationEntry().Evaluate(readyRequest)
	if err != nil {
		t.Fatalf("Evaluate prompt runner controlled activation entry ready case: %v", err)
	}
	if readyReport.Readiness != "controlled_activation_entry_ready" ||
		readyReport.SafeSummary != "prompt runner controlled activation entry fixture ready" ||
		len(readyReport.BlockedReasons) != 0 ||
		readyReport.OperatorEnablementChecklistReadiness != "operator_enablement_ready" ||
		readyReport.OperatorEnablementChecklistBlockedReasonCount != 0 ||
		!readyReport.PromptRunnerControlledActivationEntryReady ||
		!readyReport.PromptRunnerControlledActivationEntryAllowed ||
		readyReport.PromptRunnerControlledActivationEntryMethodCallable ||
		!readyReport.PromptRunnerControlledActivationEntryOperatorChecklistReady ||
		!readyReport.PromptRunnerControlledActivationEntrySwitchEnabled ||
		!readyReport.PromptRunnerControlledActivationEntryKillSwitchDisengaged ||
		!readyReport.PromptRunnerControlledActivationEntryAllowlistReady ||
		!readyReport.PromptRunnerControlledActivationEntryRollbackReady ||
		!readyReport.PromptRunnerControlledActivationEntryGateChainReady ||
		!readyReport.PromptRunnerControlledActivationEntryOperatorConfirmation ||
		!readyReport.PromptRunnerControlledActivationEntryTestGateReady ||
		!readyReport.PromptRunnerControlledActivationEntryRegressionGateReady ||
		!readyReport.PromptRunnerControlledActivationEntryReleaseReadinessReady ||
		!readyReport.PromptRunnerControlledActivationEntryRemoteEndpointClosed ||
		!readyReport.PromptRunnerControlledActivationEntryNoStorePolicyReady ||
		readyReport.PromptRunnerControlledActivationEntryStartsRunner ||
		readyReport.PromptRunnerControlledActivationEntryPassesControl ||
		readyReport.PromptRunnerControlledActivationEntryFlushesPendingResponse ||
		readyReport.PromptRunnerControlledActivationEntryCompletesPrompt ||
		readyReport.PromptRunnerControlledActivationEntryDispatchesClientResponse ||
		readyReport.EmitsPromptRunnerControlledActivationEntryContent ||
		readyReport.StoresPromptRunnerControlledActivationEntryPayload {
		t.Fatalf("unexpected ready prompt runner controlled activation entry report: %#v", readyReport)
	}
	blockedRequest := readyRequest
	blockedRequest.ControlledActivationAllowlistReady = false
	blockedRequest.ModelRunnerStartEnabled = true
	blockedRequest.ControlledActivationEntryPayloadStorageEnabled = true
	blockedReport, err := NewACPPromptRunnerControlledActivationEntry().Evaluate(blockedRequest)
	if err != nil {
		t.Fatalf("Evaluate prompt runner controlled activation entry blocked case: %v", err)
	}
	blockedReasons = strings.Join(blockedReport.BlockedReasons, ",")
	if len(blockedReport.BlockedReasons) != 5 ||
		!strings.Contains(blockedReasons, "prompt_runner_controlled_activation_entry_operator_checklist_not_ready") ||
		!strings.Contains(blockedReasons, "prompt_runner_controlled_activation_entry_allowlist_not_ready") ||
		!strings.Contains(blockedReasons, "prompt_runner_controlled_activation_entry_no_store_policy_not_ready") ||
		!strings.Contains(blockedReasons, "prompt_runner_controlled_activation_entry_model_runner_start_enabled") ||
		!strings.Contains(blockedReasons, "prompt_runner_controlled_activation_entry_payload_storage_enabled") ||
		blockedReport.PromptRunnerControlledActivationEntryAllowed ||
		blockedReport.PromptRunnerControlledActivationEntryStartsRunner ||
		blockedReport.PromptRunnerControlledActivationEntryCallsModelRunner ||
		blockedReport.StoresPromptRunnerControlledActivationEntryPayload {
		t.Fatalf("unexpected blocked prompt runner controlled activation entry report: %#v", blockedReport)
	}

	data, err := json.Marshal(report)
	if err != nil {
		t.Fatalf("marshal prompt runner controlled activation entry report: %v", err)
	}
	body := string(data)
	for _, forbidden := range []string{"demo-secret", "sk-testsecret", `"prompt"`, `"message"`, `"rawInput"`, `"rawOutput"`, `"toolOutput"`, `"content"`, `"cost"`} {
		if strings.Contains(body, forbidden) {
			t.Fatalf("prompt runner controlled activation entry report leaked forbidden field/value %q: %s", forbidden, body)
		}
	}
	for name, request := range map[string]ACPPromptRunnerControlledActivationEntryRequest{
		"max turn requests": {
			ACPPromptRunnerOperatorEnablementChecklistRequest: ACPPromptRunnerOperatorEnablementChecklistRequest{
				ACPPromptRunnerRealRunActivationRehearsalGateRequest: ACPPromptRunnerRealRunActivationRehearsalGateRequest{
					ACPPromptRunnerRealRunReadinessReviewRequest: ACPPromptRunnerRealRunReadinessReviewRequest{MaxTurnRequests: -1},
				},
			},
		},
		"tool call budget": {
			ACPPromptRunnerOperatorEnablementChecklistRequest: ACPPromptRunnerOperatorEnablementChecklistRequest{
				ACPPromptRunnerRealRunActivationRehearsalGateRequest: ACPPromptRunnerRealRunActivationRehearsalGateRequest{
					ACPPromptRunnerRealRunReadinessReviewRequest: ACPPromptRunnerRealRunReadinessReviewRequest{ToolCallBudget: -1},
				},
			},
		},
		"event count": {
			ACPPromptRunnerOperatorEnablementChecklistRequest: ACPPromptRunnerOperatorEnablementChecklistRequest{
				ACPPromptRunnerRealRunActivationRehearsalGateRequest: ACPPromptRunnerRealRunActivationRehearsalGateRequest{
					ACPPromptRunnerRealRunReadinessReviewRequest: ACPPromptRunnerRealRunReadinessReviewRequest{EventCount: -1},
				},
			},
		},
		"pending update count": {
			ACPPromptRunnerOperatorEnablementChecklistRequest: ACPPromptRunnerOperatorEnablementChecklistRequest{
				ACPPromptRunnerRealRunActivationRehearsalGateRequest: ACPPromptRunnerRealRunActivationRehearsalGateRequest{
					ACPPromptRunnerRealRunReadinessReviewRequest: ACPPromptRunnerRealRunReadinessReviewRequest{PendingUpdateCount: -1},
				},
			},
		},
		"pending permission request count": {
			ACPPromptRunnerOperatorEnablementChecklistRequest: ACPPromptRunnerOperatorEnablementChecklistRequest{
				ACPPromptRunnerRealRunActivationRehearsalGateRequest: ACPPromptRunnerRealRunActivationRehearsalGateRequest{
					ACPPromptRunnerRealRunReadinessReviewRequest: ACPPromptRunnerRealRunReadinessReviewRequest{PendingPermissionRequestCount: -1},
				},
			},
		},
	} {
		if _, err := NewACPPromptRunnerControlledActivationEntry().Evaluate(request); err == nil {
			t.Fatalf("expected negative %s error", name)
		}
	}

	srv := NewServer("test")
	sessionID := createSessionForTest(t, srv)
	if _, err := srv.NewPromptRunnerControlledActivationEntryReport(ACPPromptRunnerControlledActivationEntryRequest{
		ACPPromptRunnerOperatorEnablementChecklistRequest: ACPPromptRunnerOperatorEnablementChecklistRequest{
			ACPPromptRunnerRealRunActivationRehearsalGateRequest: ACPPromptRunnerRealRunActivationRehearsalGateRequest{
				ACPPromptRunnerRealRunReadinessReviewRequest: ACPPromptRunnerRealRunReadinessReviewRequest{SessionID: "missing-session"},
			},
		},
	}); err == nil {
		t.Fatal("expected unknown session error")
	}
	if _, err := srv.NewPromptRunnerControlledActivationEntryReport(ACPPromptRunnerControlledActivationEntryRequest{
		ACPPromptRunnerOperatorEnablementChecklistRequest: ACPPromptRunnerOperatorEnablementChecklistRequest{
			ACPPromptRunnerRealRunActivationRehearsalGateRequest: ACPPromptRunnerRealRunActivationRehearsalGateRequest{
				ACPPromptRunnerRealRunReadinessReviewRequest: ACPPromptRunnerRealRunReadinessReviewRequest{
					SessionID:    sessionID,
					AdapterRunID: "missing-run",
				},
			},
		},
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
	report, err = srv.NewPromptRunnerControlledActivationEntryReport(ACPPromptRunnerControlledActivationEntryRequest{
		ACPPromptRunnerOperatorEnablementChecklistRequest: ACPPromptRunnerOperatorEnablementChecklistRequest{
			ACPPromptRunnerRealRunActivationRehearsalGateRequest: ACPPromptRunnerRealRunActivationRehearsalGateRequest{
				ACPPromptRunnerRealRunReadinessReviewRequest: ACPPromptRunnerRealRunReadinessReviewRequest{
					SessionID:    sessionID,
					AdapterRunID: run.ID,
				},
			},
		},
	})
	if err != nil {
		t.Fatalf("NewPromptRunnerControlledActivationEntryReport: %v", err)
	}
	if !report.PromptRunnerControlledActivationEntrySkeleton ||
		report.SessionID != sessionID ||
		report.AdapterRunID != run.ID ||
		report.PromptRunnerControlledActivationEntryBlockedReasonCount != 10 ||
		report.PromptRunnerControlledActivationEntryCheckCount != 36 ||
		report.PromptRunnerControlledActivationEntryStartsRunner ||
		report.PromptRunnerControlledActivationEntryPassesControl ||
		report.PromptRunnerControlledActivationEntryFlushesPendingResponse ||
		report.EmitsPromptRunnerControlledActivationEntryContent ||
		report.StoresPromptRunnerControlledActivationEntryPayload {
		t.Fatalf("unexpected server prompt runner controlled activation entry report: %#v", report)
	}
}

func TestACPPromptRunnerAdapterWiringProofReportsBlockedChecks(t *testing.T) {
	report, err := NewACPPromptRunnerAdapterWiringProof().Evaluate(ACPPromptRunnerAdapterWiringProofRequest{
		ACPPromptRunnerControlledActivationEntryRequest: ACPPromptRunnerControlledActivationEntryRequest{
			ACPPromptRunnerOperatorEnablementChecklistRequest: ACPPromptRunnerOperatorEnablementChecklistRequest{
				ACPPromptRunnerRealRunActivationRehearsalGateRequest: ACPPromptRunnerRealRunActivationRehearsalGateRequest{
					ACPPromptRunnerRealRunReadinessReviewRequest: ACPPromptRunnerRealRunReadinessReviewRequest{
						SessionID:                     "session-1",
						AdapterRunID:                  "run-1",
						Source:                        MethodSessionPrompt,
						StopReason:                    StopReasonRefusal,
						MaxTurnRequests:               8,
						ToolCallBudget:                5,
						EventCount:                    2,
						PendingUpdateCount:            1,
						PendingPermissionRequestCount: 0,
					},
				},
			},
		},
	})
	if err != nil {
		t.Fatalf("Evaluate prompt runner adapter wiring proof: %v", err)
	}
	if report.Mode != "non_executing_prompt_runner_adapter_wiring_proof" ||
		report.SessionID != "session-1" ||
		report.AdapterRunID != "run-1" ||
		report.Source != MethodSessionPrompt ||
		report.StopReason != StopReasonRefusal ||
		report.Readiness != "adapter_wiring_proof_blocked" ||
		!report.Ready ||
		report.SafeSummary != "prompt runner adapter wiring proof fixture blocked" ||
		len(report.BlockedReasons) != 6 ||
		len(report.AdapterWiringProofChecks) != 33 ||
		report.ControlledActivationEntryReadiness != "controlled_activation_entry_blocked" ||
		report.ControlledActivationEntryBlockedReasonCount != 10 ||
		report.ControlledActivationEntryCheckCount != 36 ||
		report.KillSwitchState != "engaged" ||
		!report.KillSwitchEngaged ||
		report.RunnerAdapterWiringProofSwitchEnabled ||
		report.RunnerAdapterWiringReady ||
		report.RunnerAdapterRollbackDrillReady ||
		report.RunnerAdapterFailureEnvelopeReady ||
		report.RunnerAdapterBoundaryReady ||
		!report.RemoteEndpointClosed ||
		report.MaxTurnRequests != 8 ||
		report.ToolCallBudget != 5 ||
		report.EventCount != 2 ||
		report.PendingUpdateCount != 1 ||
		report.PendingPermissionRequestCount != 0 ||
		report.PromptRunnerAdapterWiringProofMode != "non_executing_prompt_runner_adapter_wiring_proof" ||
		report.PromptRunnerAdapterWiringProofReady ||
		!report.PromptRunnerAdapterWiringProofSkeleton ||
		report.PromptRunnerAdapterWiringProofAllowed ||
		report.PromptRunnerAdapterWiringProofMethodCallable ||
		!report.PromptRunnerAdapterWiringProofEvaluatesControlledActivationEntry ||
		report.PromptRunnerAdapterWiringProofControlledActivationEntryReady ||
		report.PromptRunnerAdapterWiringProofSwitchEnabled ||
		report.PromptRunnerAdapterWiringProofKillSwitchDisengaged ||
		report.PromptRunnerAdapterWiringProofAdapterWiringReady ||
		report.PromptRunnerAdapterWiringProofRollbackDrillReady ||
		report.PromptRunnerAdapterWiringProofFailureEnvelopeReady ||
		report.PromptRunnerAdapterWiringProofAdapterBoundaryReady ||
		!report.PromptRunnerAdapterWiringProofRemoteEndpointClosed ||
		!report.PromptRunnerAdapterWiringProofNoStorePolicyReady ||
		report.PromptRunnerAdapterWiringProofBlockedReasonCount != 6 ||
		report.PromptRunnerAdapterWiringProofCheckCount != 33 ||
		report.PromptRunnerAdapterWiringProofSummaryCount != 1 ||
		report.PromptRunnerAdapterWiringProofStartsRunner ||
		report.PromptRunnerAdapterWiringProofPassesControl ||
		report.PromptRunnerAdapterWiringProofCallsModelRunner ||
		report.PromptRunnerAdapterWiringProofCallsToolRunner ||
		report.PromptRunnerAdapterWiringProofStartsModelRunner ||
		report.PromptRunnerAdapterWiringProofStartsToolRunner ||
		report.PromptRunnerAdapterWiringProofFlushesPendingResponse ||
		report.PromptRunnerAdapterWiringProofCompletesPrompt ||
		report.PromptRunnerAdapterWiringProofDispatchesClientResponse ||
		report.EmitsPromptRunnerAdapterWiringProofContent ||
		report.StoresPromptRunnerAdapterWiringProofPayload ||
		report.CallsModelRunner ||
		report.CallsToolRunner ||
		report.StartsModelRunner ||
		report.StartsToolRunner ||
		report.ModelExecutionStartEnabled ||
		report.ToolExecutionStartEnabled ||
		!report.Redacted {
		t.Fatalf("unexpected prompt runner adapter wiring proof report: %#v", report)
	}
	for index, expected := range []struct {
		condition     string
		requiredState string
		actualState   string
		ready         bool
		reason        string
	}{
		{"controlled_activation_entry", "ready", "not_ready", false, "prompt_runner_adapter_wiring_proof_controlled_activation_entry_not_ready"},
		{"runner_adapter_wiring_proof_switch", "enabled", "disabled", false, "prompt_runner_adapter_wiring_proof_switch_disabled"},
		{"runner_adapter_wiring", "ready", "not_ready", false, "prompt_runner_adapter_wiring_proof_adapter_wiring_not_ready"},
	} {
		check := report.AdapterWiringProofChecks[index]
		if check.Condition != expected.condition ||
			check.RequiredState != expected.requiredState ||
			check.ActualState != expected.actualState ||
			check.Ready != expected.ready ||
			!check.BlocksAdapterWiring ||
			check.BlockedReason != expected.reason {
			t.Fatalf("unexpected prompt runner adapter wiring proof check %d: %#v", index, check)
		}
	}
	blockedReasons := strings.Join(report.BlockedReasons, ",")
	for _, reason := range []string{
		"prompt_runner_adapter_wiring_proof_controlled_activation_entry_not_ready",
		"prompt_runner_adapter_wiring_proof_switch_disabled",
		"prompt_runner_adapter_wiring_proof_adapter_wiring_not_ready",
		"prompt_runner_adapter_wiring_proof_rollback_drill_not_ready",
		"prompt_runner_adapter_wiring_proof_failure_envelope_not_ready",
		"prompt_runner_adapter_wiring_proof_adapter_boundary_not_ready",
	} {
		if !strings.Contains(blockedReasons, reason) {
			t.Fatalf("prompt runner adapter wiring proof missing blocked reason %q: %#v", reason, report.BlockedReasons)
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
		report.StoresPromptRunnerRealRunActivationRehearsalGatePayload ||
		report.StoresPromptRunnerOperatorEnablementChecklistPayload ||
		report.StoresPromptRunnerControlledActivationEntryPayload ||
		report.StoresPromptRunnerAdapterWiringProofPayload ||
		report.StoresToolOutput || report.StoresRawInput || report.StoresRawOutput ||
		report.StoresUsageCost || report.StoresDiffContent || report.StoresFileContent ||
		report.StoresStdoutStderr {
		t.Fatalf("prompt runner adapter wiring proof report must stay non-executing and non-storing: %#v", report)
	}

	readyRequest := ACPPromptRunnerAdapterWiringProofRequest{
		ACPPromptRunnerControlledActivationEntryRequest: ACPPromptRunnerControlledActivationEntryRequest{
			ACPPromptRunnerOperatorEnablementChecklistRequest: ACPPromptRunnerOperatorEnablementChecklistRequest{
				ACPPromptRunnerRealRunActivationRehearsalGateRequest: ACPPromptRunnerRealRunActivationRehearsalGateRequest{
					ACPPromptRunnerRealRunReadinessReviewRequest: ACPPromptRunnerRealRunReadinessReviewRequest{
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
					},
					RealRunActivationRehearsalSwitchEnabled: true,
				},
				OperatorEnablementChecklistSwitchEnabled: true,
				OperatorRunbookReady:                     true,
				OperatorRollbackConfirmationReady:        true,
				ReleaseReadinessReady:                    true,
			},
			ControlledActivationEntrySwitchEnabled: true,
			ControlledActivationAllowlistReady:     true,
			ControlledActivationRollbackReady:      true,
			ControlledActivationGateChainReady:     true,
		},
		RunnerAdapterWiringProofSwitchEnabled: true,
		RunnerAdapterWiringReady:              true,
		RunnerAdapterRollbackDrillReady:       true,
		RunnerAdapterFailureEnvelopeReady:     true,
		RunnerAdapterBoundaryReady:            true,
	}
	readyReport, err := NewACPPromptRunnerAdapterWiringProof().Evaluate(readyRequest)
	if err != nil {
		t.Fatalf("Evaluate prompt runner adapter wiring proof ready case: %v", err)
	}
	if readyReport.Readiness != "adapter_wiring_proof_ready" ||
		readyReport.SafeSummary != "prompt runner adapter wiring proof fixture ready" ||
		len(readyReport.BlockedReasons) != 0 ||
		readyReport.ControlledActivationEntryReadiness != "controlled_activation_entry_ready" ||
		readyReport.ControlledActivationEntryBlockedReasonCount != 0 ||
		!readyReport.PromptRunnerAdapterWiringProofReady ||
		!readyReport.PromptRunnerAdapterWiringProofAllowed ||
		readyReport.PromptRunnerAdapterWiringProofMethodCallable ||
		!readyReport.PromptRunnerAdapterWiringProofControlledActivationEntryReady ||
		!readyReport.PromptRunnerAdapterWiringProofSwitchEnabled ||
		!readyReport.PromptRunnerAdapterWiringProofKillSwitchDisengaged ||
		!readyReport.PromptRunnerAdapterWiringProofAdapterWiringReady ||
		!readyReport.PromptRunnerAdapterWiringProofRollbackDrillReady ||
		!readyReport.PromptRunnerAdapterWiringProofFailureEnvelopeReady ||
		!readyReport.PromptRunnerAdapterWiringProofAdapterBoundaryReady ||
		!readyReport.PromptRunnerAdapterWiringProofRemoteEndpointClosed ||
		!readyReport.PromptRunnerAdapterWiringProofNoStorePolicyReady ||
		readyReport.PromptRunnerAdapterWiringProofStartsRunner ||
		readyReport.PromptRunnerAdapterWiringProofPassesControl ||
		readyReport.PromptRunnerAdapterWiringProofFlushesPendingResponse ||
		readyReport.PromptRunnerAdapterWiringProofCompletesPrompt ||
		readyReport.PromptRunnerAdapterWiringProofDispatchesClientResponse ||
		readyReport.EmitsPromptRunnerAdapterWiringProofContent ||
		readyReport.StoresPromptRunnerAdapterWiringProofPayload {
		t.Fatalf("unexpected ready prompt runner adapter wiring proof report: %#v", readyReport)
	}
	blockedRequest := readyRequest
	blockedRequest.ControlledActivationAllowlistReady = false
	blockedRequest.RunnerAdapterWiringReady = false
	blockedRequest.ModelRunnerStartEnabled = true
	blockedRequest.RunnerAdapterWiringProofPayloadStorageEnabled = true
	blockedReport, err := NewACPPromptRunnerAdapterWiringProof().Evaluate(blockedRequest)
	if err != nil {
		t.Fatalf("Evaluate prompt runner adapter wiring proof blocked case: %v", err)
	}
	blockedReasons = strings.Join(blockedReport.BlockedReasons, ",")
	if len(blockedReport.BlockedReasons) != 5 ||
		!strings.Contains(blockedReasons, "prompt_runner_adapter_wiring_proof_controlled_activation_entry_not_ready") ||
		!strings.Contains(blockedReasons, "prompt_runner_adapter_wiring_proof_adapter_wiring_not_ready") ||
		!strings.Contains(blockedReasons, "prompt_runner_adapter_wiring_proof_no_store_policy_not_ready") ||
		!strings.Contains(blockedReasons, "prompt_runner_adapter_wiring_proof_model_runner_start_enabled") ||
		!strings.Contains(blockedReasons, "prompt_runner_adapter_wiring_proof_payload_storage_enabled") ||
		blockedReport.PromptRunnerAdapterWiringProofAllowed ||
		blockedReport.PromptRunnerAdapterWiringProofStartsRunner ||
		blockedReport.PromptRunnerAdapterWiringProofCallsModelRunner ||
		blockedReport.StoresPromptRunnerAdapterWiringProofPayload {
		t.Fatalf("unexpected blocked prompt runner adapter wiring proof report: %#v", blockedReport)
	}

	data, err := json.Marshal(report)
	if err != nil {
		t.Fatalf("marshal prompt runner adapter wiring proof report: %v", err)
	}
	body := string(data)
	for _, forbidden := range []string{"demo-secret", "sk-testsecret", `"prompt"`, `"message"`, `"rawInput"`, `"rawOutput"`, `"toolOutput"`, `"content"`, `"cost"`} {
		if strings.Contains(body, forbidden) {
			t.Fatalf("prompt runner adapter wiring proof report leaked forbidden field/value %q: %s", forbidden, body)
		}
	}
	for name, request := range map[string]ACPPromptRunnerAdapterWiringProofRequest{
		"max turn requests": {
			ACPPromptRunnerControlledActivationEntryRequest: ACPPromptRunnerControlledActivationEntryRequest{
				ACPPromptRunnerOperatorEnablementChecklistRequest: ACPPromptRunnerOperatorEnablementChecklistRequest{
					ACPPromptRunnerRealRunActivationRehearsalGateRequest: ACPPromptRunnerRealRunActivationRehearsalGateRequest{
						ACPPromptRunnerRealRunReadinessReviewRequest: ACPPromptRunnerRealRunReadinessReviewRequest{MaxTurnRequests: -1},
					},
				},
			},
		},
		"tool call budget": {
			ACPPromptRunnerControlledActivationEntryRequest: ACPPromptRunnerControlledActivationEntryRequest{
				ACPPromptRunnerOperatorEnablementChecklistRequest: ACPPromptRunnerOperatorEnablementChecklistRequest{
					ACPPromptRunnerRealRunActivationRehearsalGateRequest: ACPPromptRunnerRealRunActivationRehearsalGateRequest{
						ACPPromptRunnerRealRunReadinessReviewRequest: ACPPromptRunnerRealRunReadinessReviewRequest{ToolCallBudget: -1},
					},
				},
			},
		},
		"event count": {
			ACPPromptRunnerControlledActivationEntryRequest: ACPPromptRunnerControlledActivationEntryRequest{
				ACPPromptRunnerOperatorEnablementChecklistRequest: ACPPromptRunnerOperatorEnablementChecklistRequest{
					ACPPromptRunnerRealRunActivationRehearsalGateRequest: ACPPromptRunnerRealRunActivationRehearsalGateRequest{
						ACPPromptRunnerRealRunReadinessReviewRequest: ACPPromptRunnerRealRunReadinessReviewRequest{EventCount: -1},
					},
				},
			},
		},
		"pending update count": {
			ACPPromptRunnerControlledActivationEntryRequest: ACPPromptRunnerControlledActivationEntryRequest{
				ACPPromptRunnerOperatorEnablementChecklistRequest: ACPPromptRunnerOperatorEnablementChecklistRequest{
					ACPPromptRunnerRealRunActivationRehearsalGateRequest: ACPPromptRunnerRealRunActivationRehearsalGateRequest{
						ACPPromptRunnerRealRunReadinessReviewRequest: ACPPromptRunnerRealRunReadinessReviewRequest{PendingUpdateCount: -1},
					},
				},
			},
		},
		"pending permission request count": {
			ACPPromptRunnerControlledActivationEntryRequest: ACPPromptRunnerControlledActivationEntryRequest{
				ACPPromptRunnerOperatorEnablementChecklistRequest: ACPPromptRunnerOperatorEnablementChecklistRequest{
					ACPPromptRunnerRealRunActivationRehearsalGateRequest: ACPPromptRunnerRealRunActivationRehearsalGateRequest{
						ACPPromptRunnerRealRunReadinessReviewRequest: ACPPromptRunnerRealRunReadinessReviewRequest{PendingPermissionRequestCount: -1},
					},
				},
			},
		},
	} {
		if _, err := NewACPPromptRunnerAdapterWiringProof().Evaluate(request); err == nil {
			t.Fatalf("expected negative %s error", name)
		}
	}

	srv := NewServer("test")
	sessionID := createSessionForTest(t, srv)
	if _, err := srv.NewPromptRunnerAdapterWiringProofReport(ACPPromptRunnerAdapterWiringProofRequest{
		ACPPromptRunnerControlledActivationEntryRequest: ACPPromptRunnerControlledActivationEntryRequest{
			ACPPromptRunnerOperatorEnablementChecklistRequest: ACPPromptRunnerOperatorEnablementChecklistRequest{
				ACPPromptRunnerRealRunActivationRehearsalGateRequest: ACPPromptRunnerRealRunActivationRehearsalGateRequest{
					ACPPromptRunnerRealRunReadinessReviewRequest: ACPPromptRunnerRealRunReadinessReviewRequest{SessionID: "missing-session"},
				},
			},
		},
	}); err == nil {
		t.Fatal("expected unknown session error")
	}
	if _, err := srv.NewPromptRunnerAdapterWiringProofReport(ACPPromptRunnerAdapterWiringProofRequest{
		ACPPromptRunnerControlledActivationEntryRequest: ACPPromptRunnerControlledActivationEntryRequest{
			ACPPromptRunnerOperatorEnablementChecklistRequest: ACPPromptRunnerOperatorEnablementChecklistRequest{
				ACPPromptRunnerRealRunActivationRehearsalGateRequest: ACPPromptRunnerRealRunActivationRehearsalGateRequest{
					ACPPromptRunnerRealRunReadinessReviewRequest: ACPPromptRunnerRealRunReadinessReviewRequest{
						SessionID:    sessionID,
						AdapterRunID: "missing-run",
					},
				},
			},
		},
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
	report, err = srv.NewPromptRunnerAdapterWiringProofReport(ACPPromptRunnerAdapterWiringProofRequest{
		ACPPromptRunnerControlledActivationEntryRequest: ACPPromptRunnerControlledActivationEntryRequest{
			ACPPromptRunnerOperatorEnablementChecklistRequest: ACPPromptRunnerOperatorEnablementChecklistRequest{
				ACPPromptRunnerRealRunActivationRehearsalGateRequest: ACPPromptRunnerRealRunActivationRehearsalGateRequest{
					ACPPromptRunnerRealRunReadinessReviewRequest: ACPPromptRunnerRealRunReadinessReviewRequest{
						SessionID:    sessionID,
						AdapterRunID: run.ID,
					},
				},
			},
		},
	})
	if err != nil {
		t.Fatalf("NewPromptRunnerAdapterWiringProofReport: %v", err)
	}
	if !report.PromptRunnerAdapterWiringProofSkeleton ||
		report.SessionID != sessionID ||
		report.AdapterRunID != run.ID ||
		report.PromptRunnerAdapterWiringProofBlockedReasonCount != 6 ||
		report.PromptRunnerAdapterWiringProofCheckCount != 33 ||
		report.PromptRunnerAdapterWiringProofStartsRunner ||
		report.PromptRunnerAdapterWiringProofPassesControl ||
		report.PromptRunnerAdapterWiringProofFlushesPendingResponse ||
		report.EmitsPromptRunnerAdapterWiringProofContent ||
		report.StoresPromptRunnerAdapterWiringProofPayload {
		t.Fatalf("unexpected server prompt runner adapter wiring proof report: %#v", report)
	}
}
