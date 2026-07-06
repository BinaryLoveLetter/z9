package acp

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"
)

func TestSessionPromptRejectsUnknownSession(t *testing.T) {
	srv := NewServer("test")
	resp, ok := srv.HandleLine([]byte(`{"jsonrpc":"2.0","id":"prompt-1","method":"session/prompt","params":{"sessionId":"missing-session","prompt":[{"type":"text","text":"do work"}]}}`))
	if !ok {
		t.Fatal("expected response")
	}
	if resp.Error == nil || resp.Error.Code != ErrorInvalidParams {
		t.Fatalf("error = %#v, want invalid params", resp.Error)
	}
	if string(resp.ID) != `"prompt-1"` {
		t.Fatalf("id = %s, want prompt-1", string(resp.ID))
	}
	if srv.sessionCount() != 0 {
		t.Fatalf("session count = %d, want 0", srv.sessionCount())
	}
}

func TestACPNoOpPromptRunnerDefaultsDisabled(t *testing.T) {
	var runner ACPPromptRunner = NewACPNoOpPromptRunner()
	report, err := runner.RunPrompt(context.Background(), ACPPromptRunnerRequest{
		SessionID:    "alaric-acp-session-000001",
		AdapterRunID: "alaric-acp-run-000001",
		Source:       MethodSessionPrompt,
	})
	if err != nil {
		t.Fatalf("RunPrompt: %v", err)
	}
	if report.Mode != "noop_runner_disabled" ||
		report.StopReason != StopReasonRefusal ||
		report.NoOpEnabled ||
		!report.PreflightChecked ||
		report.PromptRunCreated ||
		report.RunnerInvoked ||
		report.EventConsumed ||
		report.FinalResponsePrepared ||
		report.PromptRunCompleted ||
		report.CallsModelRunner ||
		report.CallsToolRunner ||
		report.ExecutesPrompt ||
		report.ExecutesTools ||
		report.WritesFiles ||
		report.AccessesNetwork ||
		report.ReadsPrivateConfig ||
		report.RemoteEndpointPublished ||
		report.StoresPromptContent ||
		report.StoresMessageBody ||
		report.StoresEventData ||
		report.StoresRunnerInput ||
		report.StoresRunnerOutput ||
		report.StoresToolOutput ||
		report.StoresFinalResponsePayload ||
		report.StoresStdoutStderr ||
		report.StoresPermissionWirePayload ||
		report.StoresPermissionWireResponse {
		t.Fatalf("default no-op runner must stay closed and non-storing: %#v", report)
	}
}

func TestACPNoOpPromptRunnerCompletesSafeLifecycleWhenExplicitlyEnabled(t *testing.T) {
	report, err := NewACPNoOpPromptRunner().RunPrompt(context.Background(), ACPPromptRunnerRequest{
		SessionID:          "alaric-acp-session-000001",
		AdapterRunID:       "alaric-acp-run-000001",
		Source:             MethodSessionPrompt,
		NoOpEnabled:        true,
		PermissionDecision: PermissionOutcomeSelected,
	})
	if err != nil {
		t.Fatalf("RunPrompt: %v", err)
	}
	if report.Mode != "noop_runner_completed" ||
		report.StopReason != StopReasonEndTurn ||
		!report.NoOpEnabled ||
		!report.PromptRunCreated ||
		!report.PreflightChecked ||
		!report.RunnerInvoked ||
		!report.EventConsumed ||
		!report.FinalResponsePrepared ||
		!report.PromptRunCompleted ||
		report.PermissionDenied ||
		report.Cancelled ||
		report.RunnerError ||
		report.CallsModelRunner ||
		report.CallsToolRunner ||
		report.StartsModelRunner ||
		report.StartsToolRunner ||
		report.ExecutesPrompt ||
		report.ExecutesTools ||
		report.WritesFiles ||
		report.AccessesNetwork ||
		report.ReadsPrivateConfig ||
		report.RemoteEndpointPublished ||
		report.StoresPromptContent ||
		report.StoresMessageBody ||
		report.StoresEventData ||
		report.StoresRunnerInput ||
		report.StoresRunnerOutput ||
		report.StoresToolOutput ||
		report.StoresFinalResponsePayload ||
		report.StoresStdoutStderr {
		t.Fatalf("enabled no-op runner must complete only safe lifecycle state: %#v", report)
	}
	if report.EventCount != 6 || len(report.Events) != 6 {
		t.Fatalf("events = %#v count=%d, want six safe lifecycle events", report.Events, report.EventCount)
	}
	for _, event := range report.Events {
		if event.EmitsContent || event.StoresContent || event.Type == "" || event.SafeSummary == "" {
			t.Fatalf("event must not emit or store content: %#v", event)
		}
	}
	body, err := json.Marshal(report)
	if err != nil {
		t.Fatalf("marshal no-op report: %v", err)
	}
	for _, forbidden := range []string{"secret body", "runner input", "runner output", "tool output"} {
		if strings.Contains(string(body), forbidden) {
			t.Fatalf("no-op report leaked forbidden content %q: %s", forbidden, body)
		}
	}
}

func TestACPNoOpPromptRunnerMapsCancelPermissionDeniedAndError(t *testing.T) {
	cancelledContext, cancel := context.WithCancel(context.Background())
	cancel()

	tests := []struct {
		name             string
		ctx              context.Context
		request          ACPPromptRunnerRequest
		wantMode         string
		wantStopReason   string
		wantCancelled    bool
		wantDenied       bool
		wantRunnerError  bool
		wantRunnerInvoke bool
	}{
		{
			name: "context cancelled",
			ctx:  cancelledContext,
			request: ACPPromptRunnerRequest{
				SessionID:          "alaric-acp-session-000001",
				AdapterRunID:       "alaric-acp-run-000001",
				NoOpEnabled:        true,
				PermissionDecision: PermissionOutcomeSelected,
			},
			wantMode:       "noop_runner_cancelled",
			wantStopReason: StopReasonCancelled,
			wantCancelled:  true,
		},
		{
			name: "permission denied",
			ctx:  context.Background(),
			request: ACPPromptRunnerRequest{
				SessionID:          "alaric-acp-session-000001",
				AdapterRunID:       "alaric-acp-run-000001",
				NoOpEnabled:        true,
				PermissionDecision: "deny",
			},
			wantMode:       "noop_runner_permission_denied",
			wantStopReason: StopReasonRefusal,
			wantDenied:     true,
		},
		{
			name: "runner error",
			ctx:  context.Background(),
			request: ACPPromptRunnerRequest{
				SessionID:          "alaric-acp-session-000001",
				AdapterRunID:       "alaric-acp-run-000001",
				NoOpEnabled:        true,
				PermissionDecision: PermissionOutcomeSelected,
				ForceRunnerError:   true,
			},
			wantMode:         "noop_runner_error",
			wantStopReason:   StopReasonError,
			wantRunnerError:  true,
			wantRunnerInvoke: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			report, err := NewACPNoOpPromptRunner().RunPrompt(tt.ctx, tt.request)
			if err != nil {
				t.Fatalf("RunPrompt: %v", err)
			}
			if report.Mode != tt.wantMode ||
				report.StopReason != tt.wantStopReason ||
				report.Cancelled != tt.wantCancelled ||
				report.PermissionDenied != tt.wantDenied ||
				report.RunnerError != tt.wantRunnerError ||
				report.RunnerInvoked != tt.wantRunnerInvoke ||
				!report.FinalResponsePrepared ||
				!report.PromptRunCompleted ||
				report.CallsModelRunner ||
				report.CallsToolRunner ||
				report.ExecutesPrompt ||
				report.ExecutesTools ||
				report.WritesFiles ||
				report.StoresRunnerInput ||
				report.StoresRunnerOutput ||
				report.StoresFinalResponsePayload {
				t.Fatalf("unexpected no-op outcome report: %#v", report)
			}
		})
	}
}

func TestSessionPromptReturnsNonExecutingRefusalForActiveSession(t *testing.T) {
	srv := NewServer("test")
	sessionID := createSessionForTest(t, srv)

	resp, ok := srv.HandleLine([]byte(`{"jsonrpc":"2.0","id":"prompt-after-session","method":"session/prompt","params":{"sessionId":"` + sessionID + `","prompt":[{"type":"text","text":"do work with sk-testsecret123456789"}]}}`))
	if !ok {
		t.Fatal("expected session/prompt response")
	}
	if resp.Error != nil {
		t.Fatalf("unexpected session/prompt error: %#v", resp.Error)
	}
	got := decodePromptResponse(t, resp.Result)
	if got.StopReason != StopReasonRefusal {
		t.Fatalf("stopReason = %q, want refusal", got.StopReason)
	}
	local := got.Meta["alaric.local"]
	if local.Mode != "prompt_run_registry_non_executing_skeleton" ||
		local.RunRegistryMode != "non_executing_run_registry" ||
		!strings.HasPrefix(local.RunID, "alaric-acp-run-") ||
		local.PermissionBridgeMode != "non_executing_permission_bridge" ||
		local.ToolBoundaryMode != "non_executing_tool_boundary" ||
		local.RunnerPreflightMode != "non_executing_runner_preflight" ||
		local.RunnerConnectorMode != "non_executing_runner_connector_preflight" ||
		local.AgentMessageStreamMode != "non_executing_agent_message_redaction" ||
		local.ContentMappingMode != "non_executing_content_mapping_gate" ||
		local.CancelLifecycleMode != "non_executing_cancel_lifecycle_bridge" ||
		local.UpdateEmitterMode != "non_executing_update_emitter" ||
		local.AuditSinkMode != "non_executing_audit_sink" ||
		local.ConfirmationBrokerMode != "non_executing_confirmation_broker" ||
		local.PermissionRequestLifecycleMode != "non_executing_request_permission_lifecycle" ||
		local.PermissionWireMode != "non_executing_client_permission_wire" ||
		local.ExecutionHandoffMode != "non_executing_execution_handoff_dry_run" ||
		local.ModelRunnerContractMode != "non_executing_model_runner_contract_fixture" ||
		local.ToolRunnerContractMode != "non_executing_tool_runner_contract_fixture" ||
		local.RunnerEventStreamMode != "non_executing_runner_event_stream_fixture" ||
		local.StopReasonMappingMode != "non_executing_stop_reason_mapping_fixture" ||
		local.FinalResponseEnvelopeMode != "non_executing_final_response_envelope_fixture" ||
		local.RunnerExecutionDryRunMode != "non_executing_runner_execution_dry_run_coordinator" ||
		local.PromptRunnerActivationMode != "non_executing_prompt_runner_activation_gate" ||
		local.PromptRunnerActivationAuditMode != "non_executing_prompt_runner_activation_audit_trail" ||
		local.PromptRunnerActivationKillSwitchBindingMode != "non_executing_prompt_runner_activation_kill_switch_binding" ||
		local.PromptRunnerActivationReadinessMatrixMode != "non_executing_prompt_runner_activation_readiness_matrix" ||
		local.PromptRunnerActivationDryRunUnlockPolicyMode != "non_executing_prompt_runner_activation_dry_run_unlock_policy" ||
		local.PromptRunnerActivationImplementationEntryMode != "non_executing_prompt_runner_activation_implementation_entry" ||
		local.PromptRunnerNoOpActivationHarnessMode != "non_executing_prompt_runner_noop_activation_harness" ||
		local.PromptRunnerNoOpEventUpdateBridgeMode != "non_executing_prompt_runner_noop_event_update_bridge" ||
		!local.CancelLookupEnabled ||
		!local.PendingResponseFlushed ||
		local.PendingUpdatesFlushed != 1 ||
		local.RunCancelled ||
		local.PermissionRequestCount != 0 ||
		local.PendingPermissionRequestCount != 0 ||
		local.RunnerPreflightReady ||
		!local.RunnerPreflightBlocksExecution ||
		local.RunnerPreflightBlockedReasonCount != 56 ||
		local.RunnerPreflightEventMappingCount != 9 ||
		!local.RunnerConnectorReady ||
		!local.ModelRunnerConnectorSkeleton ||
		!local.ToolRunnerConnectorSkeleton ||
		!local.RunnerInputBoundaryReady ||
		!local.ModelRunnerDryRunReady ||
		!local.ToolRunnerDryRunReady ||
		local.RunnerDryRunBlockedReasonCount != 3 ||
		local.RunnerConnectorSummaryCount != 1 ||
		local.ModelRunnerConnected ||
		local.ToolRunnerConnected ||
		local.CallsModelRunner ||
		local.CallsToolRunner ||
		!local.AgentMessageStreamReady ||
		!local.AgentMessageChunkSkeleton ||
		!local.AgentMessageContentBlocked ||
		!local.AgentMessageForbiddenContentGate ||
		local.AgentMessageBlockedReasonCount != 3 ||
		local.AgentMessageRedactedChunkCount != 0 ||
		local.EmitsAgentMessageContent ||
		!local.DiffTerminalMappingReady ||
		!local.DiffContentMappingSkeleton ||
		!local.TerminalContentMappingSkeleton ||
		!local.DiffContentBlocked ||
		!local.TerminalContentBlocked ||
		!local.ContentMappingForbiddenContentGate ||
		local.ContentMappingBlockedReasonCount != 3 ||
		local.ContentMappingSummaryCount != 0 ||
		local.EmitsDiffContent ||
		local.EmitsTerminalContent ||
		!local.CancelLifecycleReady ||
		local.CancelRequestRecorded ||
		local.ActiveRunCancellationRecorded ||
		!local.PendingUpdateFlushReady ||
		!local.CancelledStopReasonBridge ||
		!local.CancelPendingPermissionRequests ||
		local.CancelLifecycleBlockedReasonCount != 0 ||
		local.CancelLifecycleSummaryCount != 0 ||
		local.InvokesAbortEndpoint ||
		local.SendsProcessSignal ||
		local.ExecutesRunCancellation ||
		!local.LocalPermissionEngineChecked ||
		!local.LocalDenyPriority ||
		!local.ExternalApprovalCannotBypassLocalPolicy ||
		local.ExternalApprovalBypassesLocalPolicy ||
		local.ClientPermissionRequestEnabled ||
		local.ClientPermissionRequestSent ||
		!local.PendingPermissionRequestRegistry ||
		!local.PermissionRequestAskStateRecorded ||
		!local.PermissionRequestSelectedStateRecorded ||
		!local.PermissionRequestCancelledStateRecorded ||
		!local.PermissionRequestCancelLinked ||
		!local.ClientPermissionWireReady ||
		!local.ClientPermissionRequestWireSkeleton ||
		!local.ClientPermissionResponseWireSkeleton ||
		local.PermissionWireRequestRecorded ||
		local.PermissionWireResponseMapped ||
		!local.PermissionWireSelectedOutcomeMapped ||
		!local.PermissionWireCancelledOutcomeMapped ||
		!local.PermissionWireOptionIDBoundaryReady ||
		local.PermissionWireDispatchesClientRequest ||
		local.PermissionWireWaitsForClientResponse ||
		local.ClientPermissionResponseReceived ||
		local.PermissionWireBlockedReasonCount != 3 ||
		local.PermissionWireSummaryCount != 0 ||
		!local.ExecutionHandoffReady ||
		!local.ExecutionHandoffDryRunSkeleton ||
		!local.RunnerHandoffPlanReady ||
		!local.ModelExecutionHandoffReady ||
		!local.ToolExecutionHandoffReady ||
		!local.ExecutionBudgetBoundaryReady ||
		!local.ExecutionCancelBoundaryReady ||
		!local.ExecutionPermissionBoundaryReady ||
		local.ExecutionHandoffBlockedReasonCount != 3 ||
		local.ExecutionHandoffSummaryCount != 1 ||
		local.StartsModelRunner ||
		local.StartsToolRunner ||
		local.ModelExecutionStartEnabled ||
		local.ToolExecutionStartEnabled ||
		!local.ModelRunnerContractReady ||
		!local.ModelRunnerContractFixtureSkeleton ||
		!local.ModelRunnerInputContractReady ||
		!local.ModelRunnerOutputContractReady ||
		!local.ModelRunnerEventMappingReady ||
		!local.ModelRunnerBudgetBoundaryReady ||
		!local.ModelRunnerCancelBoundaryReady ||
		local.ModelRunnerContractBlockedReasonCount != 3 ||
		local.ModelRunnerContractSummaryCount != 1 ||
		local.ModelRunnerContractInvokesModel ||
		local.EmitsModelOutputContent ||
		!local.ToolRunnerContractReady ||
		!local.ToolRunnerContractFixtureSkeleton ||
		!local.ToolRunnerInputContractReady ||
		!local.ToolRunnerOutputContractReady ||
		!local.ToolRunnerEventMappingReady ||
		!local.ToolRunnerPermissionBoundaryReady ||
		!local.ToolRunnerCancelBoundaryReady ||
		local.ToolRunnerContractBlockedReasonCount != 3 ||
		local.ToolRunnerContractSummaryCount != 1 ||
		local.ToolRunnerContractInvokesTool ||
		local.EmitsToolOutputContent ||
		!local.RunnerEventStreamReady ||
		!local.RunnerEventStreamFixtureSkeleton ||
		!local.RunnerEventSequenceBoundaryReady ||
		!local.RunnerEventCancelBoundaryReady ||
		!local.RunnerEventModelMappingReady ||
		!local.RunnerEventToolMappingReady ||
		!local.RunnerEventUpdateMappingReady ||
		local.RunnerEventStreamBlockedReasonCount != 3 ||
		local.RunnerEventStreamSummaryCount != 1 ||
		local.RunnerEventStreamConsumesEvents ||
		local.EmitsRunnerEventContent ||
		!local.StopReasonMappingReady ||
		!local.StopReasonMappingFixtureSkeleton ||
		!local.StopReasonEndTurnReady ||
		!local.StopReasonRefusalReady ||
		!local.StopReasonCancelledReady ||
		!local.StopReasonMaxTokensReady ||
		!local.StopReasonMaxTurnRequestsReady ||
		!local.StopReasonErrorMappingReady ||
		local.StopReasonMappingBlockedReasonCount != 3 ||
		local.StopReasonMappingSummaryCount != 1 ||
		local.StopReasonMappingEndsPromptTurn ||
		local.StopReasonMappingConsumesRunnerCompletion ||
		local.EmitsStopReasonContent ||
		!local.FinalResponseEnvelopeReady ||
		!local.FinalResponseEnvelopeFixtureSkeleton ||
		!local.FinalResponsePendingFlushReady ||
		!local.FinalResponseStopReasonReady ||
		!local.FinalResponseMetaEnvelopeReady ||
		!local.FinalResponseUpdateFlushReady ||
		!local.FinalResponseCancelMappingReady ||
		local.FinalResponseEnvelopeBlockedReasonCount != 3 ||
		local.FinalResponseEnvelopeSummaryCount != 1 ||
		local.FinalResponseEnvelopeConsumesRunnerResult ||
		local.FinalResponseEnvelopeCompletesPrompt ||
		local.EmitsFinalResponseContent ||
		!local.RunnerExecutionDryRunReady ||
		!local.RunnerExecutionDryRunCoordinatorSkeleton ||
		!local.RunnerExecutionConnectorReady ||
		!local.RunnerExecutionHandoffReady ||
		!local.RunnerExecutionEventStreamReady ||
		!local.RunnerExecutionStopReasonReady ||
		!local.RunnerExecutionFinalResponseReady ||
		local.RunnerExecutionBlockedReasonCount != 4 ||
		local.RunnerExecutionSummaryCount != 1 ||
		local.RunnerExecutionDryRunCallsRunner ||
		local.RunnerExecutionDryRunConsumesEvents ||
		local.RunnerExecutionDryRunCompletesPrompt ||
		local.EmitsRunnerExecutionContent ||
		!local.PromptRunnerActivationGateReady ||
		!local.PromptRunnerActivationGateSkeleton ||
		!local.PromptRunnerActivationDryRunReady ||
		local.PromptRunnerActivationSwitchEnabled ||
		local.PromptRunnerActivationModelRunnerEnabled ||
		local.PromptRunnerActivationToolRunnerEnabled ||
		local.PromptRunnerActivationAllowed ||
		local.PromptRunnerActivationBlockedReasonCount != 4 ||
		local.PromptRunnerActivationSummaryCount != 1 ||
		local.PromptRunnerActivationStartsRunner ||
		local.PromptRunnerActivationPassesControlToRunner ||
		local.EmitsPromptRunnerActivationContent ||
		!local.PromptRunnerActivationAuditTrailReady ||
		!local.PromptRunnerActivationAuditTrailSkeleton ||
		!local.PromptRunnerActivationDecisionRecorded ||
		!local.PromptRunnerActivationKillSwitchRecorded ||
		!local.PromptRunnerActivationBlockedSummaryRecorded ||
		local.PromptRunnerActivationAuditBlockedReasonCount != 3 ||
		local.PromptRunnerActivationAuditSummaryCount != 1 ||
		local.PromptRunnerActivationAuditWritesExternal ||
		local.PromptRunnerActivationAuditStartsRunner ||
		local.EmitsPromptRunnerActivationAuditContent ||
		!local.PromptRunnerActivationKillSwitchBindingReady ||
		!local.PromptRunnerActivationKillSwitchBindingSkeleton ||
		!local.PromptRunnerActivationKillSwitchStateBound ||
		!local.PromptRunnerActivationKillSwitchConfigProbeReady ||
		!local.PromptRunnerActivationKillSwitchEnvProbeReady ||
		local.PromptRunnerActivationKillSwitchConfigStateBound ||
		local.PromptRunnerActivationKillSwitchEnvStateBound ||
		!local.PromptRunnerActivationKillSwitchDefaultEngaged ||
		!local.PromptRunnerActivationKillSwitchEngaged ||
		local.PromptRunnerActivationKillSwitchEnvVarPresent ||
		!local.PromptRunnerActivationKillSwitchBindingReadOnly ||
		local.PromptRunnerActivationKillSwitchBindingBlockedReasonCount != 3 ||
		local.PromptRunnerActivationKillSwitchBindingSummaryCount != 1 ||
		!local.PromptRunnerActivationKillSwitchBindingReadsConfig ||
		!local.PromptRunnerActivationKillSwitchBindingReadsEnv ||
		local.PromptRunnerActivationKillSwitchBindingWritesConfig ||
		local.PromptRunnerActivationKillSwitchBindingStartsRunner ||
		local.EmitsPromptRunnerActivationKillSwitchBindingContent ||
		!local.PromptRunnerActivationReadinessMatrixReady ||
		!local.PromptRunnerActivationReadinessMatrixSkeleton ||
		!local.PromptRunnerActivationReadinessMatrixEvaluatesKillSwitch ||
		!local.PromptRunnerActivationReadinessMatrixEvaluatesActivation ||
		!local.PromptRunnerActivationReadinessMatrixEvaluatesModelRunner ||
		!local.PromptRunnerActivationReadinessMatrixEvaluatesToolRunner ||
		local.PromptRunnerActivationReadinessMatrixKillSwitchDisengaged ||
		local.PromptRunnerActivationReadinessMatrixActivationGateOpen ||
		local.PromptRunnerActivationReadinessMatrixModelRunnerEnabled ||
		local.PromptRunnerActivationReadinessMatrixToolRunnerEnabled ||
		local.PromptRunnerActivationReadinessMatrixAllowsActivation ||
		!local.PromptRunnerActivationReadinessMatrixBlocksActivation ||
		local.PromptRunnerActivationReadinessMatrixBlockedReasonCount != 4 ||
		local.PromptRunnerActivationReadinessMatrixRowCount != 4 ||
		local.PromptRunnerActivationReadinessMatrixSummaryCount != 1 ||
		local.PromptRunnerActivationReadinessMatrixStartsRunner ||
		local.PromptRunnerActivationReadinessMatrixPassesControl ||
		local.EmitsPromptRunnerActivationReadinessMatrixContent ||
		!local.PromptRunnerActivationDryRunUnlockPolicyReady ||
		!local.PromptRunnerActivationDryRunUnlockPolicySkeleton ||
		!local.PromptRunnerActivationDryRunUnlockPolicyEvaluatesReadinessMatrix ||
		!local.PromptRunnerActivationDryRunUnlockPolicyEvaluatesUnlockSwitch ||
		!local.PromptRunnerActivationDryRunUnlockPolicyEvaluatesRollbackSwitch ||
		local.PromptRunnerActivationDryRunUnlockPolicyMatrixAllowsActivation ||
		local.PromptRunnerActivationDryRunUnlockPolicyDryRunUnlockSwitchEnabled ||
		local.PromptRunnerActivationDryRunUnlockPolicyRollbackSwitchEnabled ||
		local.PromptRunnerActivationDryRunUnlockPolicyAllowsDryRunUnlock ||
		!local.PromptRunnerActivationDryRunUnlockPolicyBlocksDryRunUnlock ||
		local.PromptRunnerActivationDryRunUnlockPolicyBlockedReasonCount != 3 ||
		local.PromptRunnerActivationDryRunUnlockPolicyCheckCount != 3 ||
		local.PromptRunnerActivationDryRunUnlockPolicySummaryCount != 1 ||
		local.PromptRunnerActivationDryRunUnlockPolicyStartsRunner ||
		local.PromptRunnerActivationDryRunUnlockPolicyPassesControl ||
		local.EmitsPromptRunnerActivationDryRunUnlockPolicyContent ||
		local.PromptRunnerNoOpActivationHarnessReady ||
		!local.PromptRunnerNoOpActivationHarnessSkeleton ||
		local.PromptRunnerNoOpActivationHarnessAllowed ||
		local.PromptRunnerNoOpActivationHarnessMethodCallable ||
		!local.PromptRunnerNoOpActivationHarnessEvaluatesImplementationEntry ||
		local.PromptRunnerNoOpActivationHarnessImplementationEntryReady ||
		local.PromptRunnerNoOpActivationHarnessSwitchEnabled ||
		local.PromptRunnerNoOpActivationHarnessAdapterWiringReady ||
		local.PromptRunnerNoOpActivationHarnessRollbackBindingReady ||
		local.PromptRunnerNoOpActivationHarnessAuditBindingReady ||
		local.PromptRunnerNoOpActivationHarnessUpdateBindingReady ||
		local.PromptRunnerNoOpActivationHarnessCancelBindingReady ||
		local.PromptRunnerNoOpActivationHarnessPermissionBoundaryReady ||
		local.PromptRunnerNoOpActivationHarnessResultEnvelopeReady ||
		local.PromptRunnerNoOpActivationHarnessCompletionPolicyReady ||
		!local.PromptRunnerNoOpActivationHarnessNoStorePolicyReady ||
		local.PromptRunnerNoOpActivationHarnessBlockedReasonCount != 10 ||
		local.PromptRunnerNoOpActivationHarnessCheckCount != 23 ||
		local.PromptRunnerNoOpActivationHarnessSummaryCount != 1 ||
		local.PromptRunnerNoOpActivationHarnessStartsRunner ||
		local.PromptRunnerNoOpActivationHarnessPassesControl ||
		local.PromptRunnerNoOpActivationHarnessCallsModelRunner ||
		local.PromptRunnerNoOpActivationHarnessCallsToolRunner ||
		local.PromptRunnerNoOpActivationHarnessStartsModelRunner ||
		local.PromptRunnerNoOpActivationHarnessStartsToolRunner ||
		local.EmitsPromptRunnerNoOpActivationHarnessContent ||
		local.ToolKindClassificationCount != len(KnownACPToolKinds()) ||
		!local.DangerousCommandDenied ||
		!local.SensitivePathDenied ||
		!local.UnknownToolDenied ||
		!local.ToolStatusUpdateSkeleton ||
		!local.UsageUpdateSkeleton ||
		!local.SessionInfoUpdateSkeleton ||
		!local.ToolResultSummarySkeleton ||
		!local.RawInputOutputBlocked ||
		!local.ToolContentBlocked ||
		!local.AuditSummarySkeleton ||
		!local.AuditMethodRecorded ||
		!local.AuditRunIDRecorded ||
		!local.AuditToolKindRecorded ||
		!local.AuditDecisionRecorded ||
		!local.AuditStopReasonRecorded ||
		!local.AuditCountsRecorded ||
		!local.AuditErrorClassRecorded ||
		!local.ConfirmationAskStateRecorded ||
		!local.ConfirmationSelectedStateRecorded ||
		!local.ConfirmationCancelledStateRecorded ||
		!local.LocalPolicyAuthoritative ||
		!local.ExternalSelectedRequiresLocalConfirm ||
		!local.ConfirmationAuditLinked ||
		!local.PermissionEngineRequired ||
		!local.LocalConfirmationRequired {
		t.Fatalf("unexpected prompt meta: %#v", local)
	}
	if local.ExecutesPrompt || local.ExecutesTools || local.WritesFiles ||
		local.StoresPromptContent || local.StoresMessageBody || local.StoresToolOutput ||
		local.StoresRunnerInput || local.StoresModelInput || local.StoresToolInput ||
		local.StoresEventMappingContent ||
		local.StoresAgentMessageContent ||
		local.StoresPermissionRequestPayload || local.StoresPermissionOptionNames ||
		local.StoresPermissionWirePayload || local.StoresPermissionWireResponse ||
		local.StoresExecutionHandoffPayload || local.StoresExecutionBudget ||
		local.StoresModelRunnerRequest || local.StoresModelRunnerResponse ||
		local.StoresModelRunnerEventPayload ||
		local.StoresToolRunnerRequest || local.StoresToolRunnerResponse ||
		local.StoresToolRunnerEventPayload ||
		local.StoresRunnerEventPayload ||
		local.StoresStopReasonPayload ||
		local.StoresFinalResponsePayload ||
		local.StoresRunnerExecutionPayload ||
		local.StoresPromptRunnerActivationPayload ||
		local.StoresPromptRunnerActivationAuditPayload ||
		local.StoresPromptRunnerActivationKillSwitchBindingPayload ||
		local.StoresPromptRunnerActivationReadinessMatrixPayload ||
		local.StoresPromptRunnerActivationDryRunUnlockPolicyPayload ||
		local.StoresPromptRunnerActivationImplementationEntryPayload ||
		local.StoresPromptRunnerNoOpActivationHarnessPayload ||
		local.StoresPromptRunnerNoOpEventUpdateBridgePayload ||
		local.StoresPromptRunnerNoOpResponseFlushBridgePayload ||
		local.StoresPromptRunnerRealRunReadinessReviewPayload ||
		local.StoresPromptRunnerRealRunActivationRehearsalGatePayload ||
		local.StoresPromptRunnerOperatorEnablementChecklistPayload ||
		local.StoresPromptRunnerControlledActivationEntryPayload ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportPayload ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportReviewPayload ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportPublishPayload ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePayload ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewPayload ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishPayload ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewPayload ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizePayload ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalPayload ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewPayload ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalPayload ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpPayload ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationPayload ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpPayload ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalPayload ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewPayload ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpPayload ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalPayload ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpPayload ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalPayload ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpPayload ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalPayload ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpPayload ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalPayload ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpPayload ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalPayload ||
		local.StoresCancelRequestPayload ||
		local.StoresRawInput || local.StoresRawOutput || local.StoresUsageCost ||
		local.StoresEventData || local.StoresAuditInput ||
		local.StoresDiffContent || local.StoresFileContent || local.StoresStdoutStderr {
		t.Fatalf("session/prompt must stay non-executing and non-storing: %#v", local)
	}
	assertPromptLocalNoOpEventUpdateBridgeBlocked(t, local)
	assertPromptLocalNoOpResponseFlushBridgeBlocked(t, local)
	assertPromptLocalRealRunReadinessReviewBlocked(t, local)
	assertPromptLocalRealRunActivationRehearsalGateBlocked(t, local)
	assertPromptLocalOperatorEnablementChecklistBlocked(t, local)
	assertPromptLocalControlledActivationEntryBlocked(t, local)
	assertPromptLocalAdapterWiringProofBlocked(t, local)
	assertPromptLocalAdapterInvocationQuarantineBlocked(t, local)
	assertPromptLocalAdapterResultQuarantineBlocked(t, local)
	assertPromptLocalResponseDispatchQuarantineBlocked(t, local)
	assertPromptLocalPromptTurnCompletionQuarantineBlocked(t, local)
	assertPromptLocalPromptTurnFinalResponseHandoffBlocked(t, local)
	assertPromptLocalPromptTurnResponseCommitQuarantineBlocked(t, local)
	assertPromptLocalPromptTurnTerminalResponseDeliveryBlocked(t, local)
	assertPromptLocalPromptTurnCompletionStateCommitBlocked(t, local)
	assertPromptLocalPromptTurnLifecycleCloseBlocked(t, local)
	assertPromptLocalPromptTurnRunRegistryFinalizerBlocked(t, local)
	assertPromptLocalPromptTurnRunRegistryCloseCommitBlocked(t, local)
	assertPromptLocalPromptTurnRunRegistryCleanupAuditBlocked(t, local)
	assertPromptLocalPromptTurnRunRegistryRetentionPolicyBlocked(t, local)
	assertPromptLocalPromptTurnRunRegistryRetentionExpiryReviewBlocked(t, local)
	assertPromptLocalPromptTurnRunRegistryRetentionPurgeRehearsalBlocked(t, local)
	assertPromptLocalPromptTurnRunRegistryRetentionPurgeCommitBlocked(t, local)
	assertPromptLocalPromptTurnRunRegistryRetentionPurgeAuditTrailBlocked(t, local)
	assertPromptLocalPromptTurnRunRegistryRetentionPurgeAuditExportBlocked(t, local)
	assertPromptLocalPromptTurnRunRegistryRetentionPurgeAuditExportReviewBlocked(t, local)
	assertPromptLocalPromptTurnRunRegistryRetentionPurgeAuditExportPublishBlocked(t, local)
	assertPromptLocalPromptTurnRunRegistryRetentionPurgeAuditExportArchiveBlocked(t, local)
	assertPromptLocalPromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewBlocked(t, local)
	assertPromptLocalPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishBlocked(t, local)
	assertPromptLocalPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewBlocked(t, local)
	assertPromptLocalPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeBlocked(t, local)
	assertPromptLocalPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalBlocked(t, local)
	assertPromptLocalPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewBlocked(t, local)
	assertPromptLocalPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalBlocked(t, local)
	assertPromptLocalPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpBlocked(t, local)
	assertPromptLocalPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationBlocked(t, local)
	assertPromptLocalPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpBlocked(t, local)
	assertPromptLocalPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalBlocked(t, local)
	assertPromptLocalPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewBlocked(t, local)
	assertPromptLocalPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpBlocked(t, local)
	assertPromptLocalPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalBlocked(t, local)
	assertPromptLocalPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpBlocked(t, local)
	assertPromptLocalPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalBlocked(t, local)
	assertPromptLocalPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpBlocked(t, local)
	assertPromptLocalPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalBlocked(t, local)
	assertPromptLocalPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpBlocked(t, local)
	assertPromptLocalPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalBlocked(t, local)
	assertPromptLocalPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpBlocked(t, local)
	assertPromptLocalPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalBlocked(t, local)
	assertPromptLocalPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpBlocked(t, local)
	data, err := json.Marshal(resp)
	if err != nil {
		t.Fatalf("marshal response: %v", err)
	}
	if strings.Contains(string(data), "sk-testsecret") {
		t.Fatalf("session/prompt response leaked prompt text: %s", string(data))
	}
	if srv.sessionCount() != 1 {
		t.Fatalf("session count = %d, want 1", srv.sessionCount())
	}
}

func TestSessionPromptRunnerActivationRequiresExplicitOperatorConfirmation(t *testing.T) {
	srv := NewServer("test", WithACPPromptRunnerActivation(ACPPromptRunnerActivationConfig{
		Runner:      NewACPNoOpPromptRunner(),
		NoOpEnabled: true,
	}))
	sessionID := createSessionForTest(t, srv)

	resp, ok := srv.HandleLine([]byte(`{"jsonrpc":"2.0","id":"prompt-no-confirmation","method":"session/prompt","params":{"sessionId":"` + sessionID + `","prompt":[{"type":"text","text":"do work"}]}}`))
	if !ok {
		t.Fatal("expected session/prompt response")
	}
	if resp.Error != nil {
		t.Fatalf("unexpected session/prompt error: %#v", resp.Error)
	}
	got := decodePromptResponse(t, resp.Result)
	local := got.Meta["alaric.local"]
	if got.StopReason != StopReasonRefusal ||
		local.Mode != "prompt_run_registry_non_executing_skeleton" ||
		local.ExecutesPrompt ||
		local.ExecutesTools ||
		local.WritesFiles ||
		local.CallsModelRunner ||
		local.CallsToolRunner ||
		local.StoresRunnerInput ||
		local.StoresFinalResponsePayload {
		t.Fatalf("prompt runner activation must stay closed without operator confirmation: %#v", got)
	}
}

func TestSessionPromptUsesExplicitNoOpRunnerActivationEntry(t *testing.T) {
	srv := NewServer("test", WithACPPromptRunnerActivation(ACPPromptRunnerActivationConfig{
		Runner:             NewACPNoOpPromptRunner(),
		NoOpEnabled:        true,
		OperatorConfirmed:  true,
		PermissionDecision: PermissionOutcomeSelected,
	}))
	sessionID := createSessionForTest(t, srv)

	messages, ok := srv.HandleLineMessages([]byte(`{"jsonrpc":"2.0","id":"prompt-noop","method":"session/prompt","params":{"sessionId":"` + sessionID + `","prompt":[{"type":"text","text":"safe prompt with sk-testsecret123456789"}]}}`))
	if !ok {
		t.Fatal("expected session/prompt messages")
	}
	if len(messages) != 3 {
		t.Fatalf("messages = %#v, want pending update, lifecycle update, and prompt response", messages)
	}
	update, ok := messages[0].(SessionUpdateNotification)
	if !ok {
		t.Fatalf("first message = %#v, want session/update notification", messages[0])
	}
	if update.Params.SessionID != sessionID || update.Params.Update.SessionUpdate != SessionUpdatePlan {
		t.Fatalf("unexpected no-op pending update: %#v", update)
	}
	lifecycleUpdate, ok := messages[1].(SessionUpdateNotification)
	if !ok {
		t.Fatalf("second message = %#v, want no-op lifecycle update", messages[1])
	}
	lifecycleMeta := lifecycleUpdate.Params.Meta["alaric.local"]
	if lifecycleUpdate.Params.SessionID != sessionID ||
		lifecycleUpdate.Params.Update.SessionUpdate != SessionUpdatePlan ||
		lifecycleMeta.Mode != "prompt_runner_noop_lifecycle_update" ||
		len(lifecycleUpdate.Params.Update.Entries) != 7 {
		t.Fatalf("unexpected no-op lifecycle update: %#v", lifecycleUpdate)
	}
	for _, entry := range lifecycleUpdate.Params.Update.Entries {
		if entry.Status != PlanEntryStatusCompleted ||
			entry.Content == "" ||
			strings.Contains(entry.Content, "sk-testsecret") ||
			strings.Contains(entry.Content, "safe prompt with") {
			t.Fatalf("lifecycle entry must be completed and safe: %#v", entry)
		}
	}
	resp, ok := messages[2].(Response)
	if !ok {
		t.Fatalf("third message = %#v, want response", messages[2])
	}
	if resp.Error != nil {
		t.Fatalf("unexpected session/prompt error: %#v", resp.Error)
	}
	got := decodePromptResponse(t, resp.Result)
	local := got.Meta["alaric.local"]
	if got.StopReason != StopReasonEndTurn ||
		local.Mode != "noop_runner_completed" ||
		!local.PendingResponseFlushed ||
		local.PendingUpdatesFlushed != 2 ||
		local.RunCancelled ||
		local.ExecutesPrompt ||
		local.ExecutesTools ||
		local.WritesFiles ||
		local.CallsModelRunner ||
		local.CallsToolRunner ||
		local.StartsModelRunner ||
		local.StartsToolRunner ||
		local.StoresPromptContent ||
		local.StoresMessageBody ||
		local.StoresEventData ||
		local.StoresRunnerInput ||
		local.StoresToolOutput ||
		local.StoresFinalResponsePayload ||
		local.StoresStdoutStderr {
		t.Fatalf("explicit no-op runner should complete only safe prompt lifecycle: %#v", local)
	}
	body, err := json.Marshal(messages)
	if err != nil {
		t.Fatalf("marshal no-op prompt messages: %v", err)
	}
	for _, forbidden := range []string{"sk-testsecret", "safe prompt with", "runner input", "runner output", "tool output"} {
		if strings.Contains(string(body), forbidden) {
			t.Fatalf("explicit no-op prompt leaked forbidden content %q: %s", forbidden, body)
		}
	}
}

type recordingPromptRunner struct {
	delegate    ACPPromptRunner
	calls       int
	lastRequest ACPPromptRunnerRequest
}

func (r *recordingPromptRunner) RunPrompt(ctx context.Context, request ACPPromptRunnerRequest) (ACPPromptRunnerResult, error) {
	r.calls++
	r.lastRequest = request
	return r.delegate.RunPrompt(ctx, request)
}

func TestSessionPromptNoOpRunnerRequiresExplicitPermissionDecision(t *testing.T) {
	runner := &recordingPromptRunner{delegate: NewACPNoOpPromptRunner()}
	srv := NewServer("test", WithACPPromptRunnerActivation(ACPPromptRunnerActivationConfig{
		Runner:            runner,
		NoOpEnabled:       true,
		OperatorConfirmed: true,
	}))
	sessionID := createSessionForTest(t, srv)

	resp, ok := srv.HandleLine([]byte(`{"jsonrpc":"2.0","id":"prompt-missing-permission","method":"session/prompt","params":{"sessionId":"` + sessionID + `","prompt":[{"type":"text","text":"do work"}]}}`))
	if !ok {
		t.Fatal("expected session/prompt response")
	}
	if resp.Error != nil {
		t.Fatalf("unexpected session/prompt error: %#v", resp.Error)
	}
	if runner.calls != 0 {
		t.Fatalf("runner calls = %d, want 0 without explicit permission decision", runner.calls)
	}
	got := decodePromptResponse(t, resp.Result)
	local := got.Meta["alaric.local"]
	if got.StopReason != StopReasonRefusal ||
		local.Mode != "prompt_run_registry_non_executing_skeleton" ||
		local.ExecutesPrompt ||
		local.ExecutesTools ||
		local.WritesFiles ||
		local.CallsModelRunner ||
		local.CallsToolRunner ||
		local.StoresRunnerInput ||
		local.StoresFinalResponsePayload {
		t.Fatalf("prompt runner activation must stay closed without explicit permission decision: %#v", got)
	}
}

func TestSessionPromptNoOpRunnerPermissionWaitBlocksUntilResumeConfirmed(t *testing.T) {
	runner := &recordingPromptRunner{delegate: NewACPNoOpPromptRunner()}
	srv := NewServer("test", WithACPPromptRunnerActivation(ACPPromptRunnerActivationConfig{
		Runner:                  runner,
		NoOpEnabled:             true,
		OperatorConfirmed:       true,
		RequirePermissionResume: true,
		PermissionDecision:      PermissionOutcomeSelected,
	}))
	sessionID := createSessionForTest(t, srv)

	messages, ok := srv.HandleLineMessages([]byte(`{"jsonrpc":"2.0","id":"prompt-wait","method":"session/prompt","params":{"sessionId":"` + sessionID + `","prompt":[{"type":"text","text":"safe prompt with sk-testsecret123456789"}]}}`))
	if !ok {
		t.Fatal("expected session/prompt messages")
	}
	if runner.calls != 0 {
		t.Fatalf("runner calls = %d, want 0 before permission resume confirmation", runner.calls)
	}
	if len(messages) != 3 {
		t.Fatalf("messages = %#v, want pending update, permission wait update, and prompt response", messages)
	}
	waitUpdate, ok := messages[1].(SessionUpdateNotification)
	if !ok {
		t.Fatalf("second message = %#v, want permission wait update", messages[1])
	}
	waitMeta := waitUpdate.Params.Meta["alaric.local"]
	if waitUpdate.Params.SessionID != sessionID ||
		waitUpdate.Params.Update.SessionUpdate != SessionUpdatePlan ||
		waitMeta.Mode != "prompt_runner_permission_wait_update" ||
		len(waitUpdate.Params.Update.Entries) != 2 {
		t.Fatalf("unexpected permission wait update: %#v", waitUpdate)
	}
	for _, entry := range waitUpdate.Params.Update.Entries {
		if entry.Status != PlanEntryStatusCompleted ||
			entry.Content == "" ||
			strings.Contains(entry.Content, "sk-testsecret") ||
			strings.Contains(entry.Content, "safe prompt with") {
			t.Fatalf("permission wait entry must be completed and safe: %#v", entry)
		}
	}
	resp, ok := messages[2].(Response)
	if !ok {
		t.Fatalf("third message = %#v, want response", messages[2])
	}
	if resp.Error != nil {
		t.Fatalf("unexpected session/prompt error: %#v", resp.Error)
	}
	got := decodePromptResponse(t, resp.Result)
	local := got.Meta["alaric.local"]
	if got.StopReason != StopReasonRefusal ||
		local.Mode != "prompt_runner_permission_wait_required" ||
		!local.LocalConfirmationRequired ||
		!local.PendingResponseFlushed ||
		local.PendingUpdatesFlushed != 2 ||
		local.ExecutesPrompt ||
		local.ExecutesTools ||
		local.WritesFiles ||
		local.CallsModelRunner ||
		local.CallsToolRunner ||
		local.StartsModelRunner ||
		local.StartsToolRunner ||
		local.ClientPermissionRequestSent ||
		local.PermissionWireWaitsForClientResponse ||
		local.StoresRunnerInput ||
		local.StoresPermissionWirePayload ||
		local.StoresFinalResponsePayload {
		t.Fatalf("permission wait must stay local and non-executing: %#v", local)
	}
	body, err := json.Marshal(messages)
	if err != nil {
		t.Fatalf("marshal permission wait messages: %v", err)
	}
	for _, forbidden := range []string{"sk-testsecret", "safe prompt with", "runner input", "runner output", "tool output"} {
		if strings.Contains(string(body), forbidden) {
			t.Fatalf("permission wait leaked forbidden content %q: %s", forbidden, body)
		}
	}
}

func TestSessionPromptNoOpRunnerPermissionResumeContinuesToRunner(t *testing.T) {
	runner := &recordingPromptRunner{delegate: NewACPNoOpPromptRunner()}
	srv := NewServer("test", WithACPPromptRunnerActivation(ACPPromptRunnerActivationConfig{
		Runner:                    runner,
		NoOpEnabled:               true,
		OperatorConfirmed:         true,
		RequirePermissionResume:   true,
		PermissionResumeConfirmed: true,
		PermissionDecision:        PermissionOutcomeSelected,
	}))
	sessionID := createSessionForTest(t, srv)

	messages, ok := srv.HandleLineMessages([]byte(`{"jsonrpc":"2.0","id":"prompt-resume","method":"session/prompt","params":{"sessionId":"` + sessionID + `","prompt":[{"type":"text","text":"do work"}]}}`))
	if !ok {
		t.Fatal("expected session/prompt messages")
	}
	if runner.calls != 1 {
		t.Fatalf("runner calls = %d, want 1 after permission resume confirmation", runner.calls)
	}
	if !runner.lastRequest.PermissionResumeRequired ||
		!runner.lastRequest.PermissionResumeConfirmed ||
		runner.lastRequest.PermissionDecision != PermissionOutcomeSelected ||
		runner.lastRequest.SessionID != sessionID {
		t.Fatalf("runner request did not preserve permission resume gate: %#v", runner.lastRequest)
	}
	if len(messages) != 3 {
		t.Fatalf("messages = %#v, want pending update, lifecycle update, and prompt response", messages)
	}
	lifecycleUpdate, ok := messages[1].(SessionUpdateNotification)
	if !ok {
		t.Fatalf("second message = %#v, want no-op lifecycle update", messages[1])
	}
	lifecycleMeta := lifecycleUpdate.Params.Meta["alaric.local"]
	if lifecycleMeta.Mode != "prompt_runner_noop_lifecycle_update" {
		t.Fatalf("unexpected lifecycle update: %#v", lifecycleUpdate)
	}
	resp, ok := messages[2].(Response)
	if !ok {
		t.Fatalf("third message = %#v, want response", messages[2])
	}
	if resp.Error != nil {
		t.Fatalf("unexpected session/prompt error: %#v", resp.Error)
	}
	got := decodePromptResponse(t, resp.Result)
	local := got.Meta["alaric.local"]
	if got.StopReason != StopReasonEndTurn ||
		local.Mode != "noop_runner_completed" ||
		!local.PendingResponseFlushed ||
		local.PendingUpdatesFlushed != 2 ||
		local.ExecutesPrompt ||
		local.ExecutesTools ||
		local.WritesFiles ||
		local.CallsModelRunner ||
		local.CallsToolRunner ||
		local.StoresRunnerInput ||
		local.StoresFinalResponsePayload {
		t.Fatalf("permission resume should continue only to safe no-op runner: %#v", got)
	}
}

func TestSessionPromptExplicitNoOpRunnerMapsDeniedAndErrorOutcomes(t *testing.T) {
	tests := []struct {
		name             string
		config           ACPPromptRunnerActivationConfig
		wantStopReason   string
		wantMode         string
		wantPromptClosed bool
	}{
		{
			name: "permission denied",
			config: ACPPromptRunnerActivationConfig{
				Runner:             NewACPNoOpPromptRunner(),
				NoOpEnabled:        true,
				OperatorConfirmed:  true,
				PermissionDecision: "deny",
			},
			wantStopReason: StopReasonRefusal,
			wantMode:       "noop_runner_permission_denied",
		},
		{
			name: "runner error",
			config: ACPPromptRunnerActivationConfig{
				Runner:             NewACPNoOpPromptRunner(),
				NoOpEnabled:        true,
				OperatorConfirmed:  true,
				PermissionDecision: PermissionOutcomeSelected,
				ForceRunnerError:   true,
			},
			wantStopReason: StopReasonError,
			wantMode:       "noop_runner_error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := NewServer("test", WithACPPromptRunnerActivation(tt.config))
			sessionID := createSessionForTest(t, srv)
			resp, ok := srv.HandleLine([]byte(`{"jsonrpc":"2.0","id":"prompt-outcome","method":"session/prompt","params":{"sessionId":"` + sessionID + `","prompt":[{"type":"text","text":"do work"}]}}`))
			if !ok {
				t.Fatal("expected session/prompt response")
			}
			if resp.Error != nil {
				t.Fatalf("unexpected session/prompt error: %#v", resp.Error)
			}
			got := decodePromptResponse(t, resp.Result)
			local := got.Meta["alaric.local"]
			if got.StopReason != tt.wantStopReason ||
				local.Mode != tt.wantMode ||
				!local.PendingResponseFlushed ||
				local.PendingUpdatesFlushed != 2 ||
				local.ExecutesPrompt ||
				local.ExecutesTools ||
				local.WritesFiles ||
				local.CallsModelRunner ||
				local.CallsToolRunner ||
				local.StoresRunnerInput ||
				local.StoresFinalResponsePayload {
				t.Fatalf("unexpected explicit no-op outcome: %#v", got)
			}
		})
	}
}

func TestSessionPromptReturnsCancelledForCancelledSession(t *testing.T) {
	srv := NewServer("test")
	sessionID := createSessionForTest(t, srv)
	_, ok := srv.HandleLine(sessionCancelNotificationLine(t, sessionID))
	if ok {
		t.Fatal("session/cancel notification should not produce a response")
	}

	resp, ok := srv.HandleLine([]byte(`{"jsonrpc":"2.0","id":"prompt-cancelled","method":"session/prompt","params":{"sessionId":"` + sessionID + `","prompt":[]}}`))
	if !ok {
		t.Fatal("expected session/prompt response")
	}
	if resp.Error != nil {
		t.Fatalf("unexpected session/prompt error: %#v", resp.Error)
	}
	got := decodePromptResponse(t, resp.Result)
	if got.StopReason != StopReasonCancelled {
		t.Fatalf("stopReason = %q, want cancelled", got.StopReason)
	}
	local := got.Meta["alaric.local"]
	if local.Mode != "prompt_cancelled_before_execution" || local.ExecutesPrompt || local.ExecutesTools || local.WritesFiles {
		t.Fatalf("unexpected cancelled prompt meta: %#v", local)
	}
	if !local.RunCancelled || local.PendingUpdatesFlushed != 2 || !local.PendingResponseFlushed ||
		local.CancelLifecycleMode != "non_executing_cancel_lifecycle_bridge" ||
		!local.CancelLifecycleReady ||
		!local.CancelRequestRecorded ||
		!local.ActiveRunCancellationRecorded ||
		!local.PendingUpdateFlushReady ||
		!local.CancelledStopReasonBridge ||
		local.InvokesAbortEndpoint ||
		local.SendsProcessSignal ||
		local.ExecutesRunCancellation ||
		local.StoresCancelRequestPayload {
		t.Fatalf("cancelled prompt should flush registry and cancel updates: %#v", local)
	}
}

func TestSessionPromptRejectsMissingPromptArray(t *testing.T) {
	srv := NewServer("test")
	sessionID := createSessionForTest(t, srv)
	for _, line := range []string{
		`{"jsonrpc":"2.0","id":"prompt-missing","method":"session/prompt","params":{"sessionId":"` + sessionID + `"}}`,
		`{"jsonrpc":"2.0","id":"prompt-object","method":"session/prompt","params":{"sessionId":"` + sessionID + `","prompt":{"type":"text","text":"not an array"}}}`,
		`{"jsonrpc":"2.0","id":"prompt-null","method":"session/prompt","params":{"sessionId":"` + sessionID + `","prompt":null}}`,
	} {
		resp, ok := srv.HandleLine([]byte(line))
		if !ok {
			t.Fatalf("expected response for %s", line)
		}
		if resp.Error == nil || resp.Error.Code != ErrorInvalidParams {
			t.Fatalf("error = %#v, want invalid params for %s", resp.Error, line)
		}
	}
	if srv.sessionCount() != 1 {
		t.Fatalf("session count = %d, want 1", srv.sessionCount())
	}
}

func TestSessionPromptServeFlushesRunUpdateBeforeRefusal(t *testing.T) {
	srv := NewServer("test")
	cwd := t.TempDir()
	var out bytes.Buffer
	input := strings.NewReader(
		string(sessionNewRequestLine(t, "session-1", map[string]any{"cwd": cwd, "mcpServers": []any{}})) + "\n" +
			`{"jsonrpc":"2.0","id":"prompt-after-session","method":"session/prompt","params":{"sessionId":"alaric-acp-session-000001","prompt":[{"type":"text","text":"do work with sk-testsecret123456789"}]}}` + "\n",
	)
	if err := srv.Serve(input, &out); err != nil {
		t.Fatalf("Serve: %v", err)
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 3 {
		t.Fatalf("stdout lines = %#v, want session/new response, session/update notification, and prompt response", lines)
	}
	update := decodeSessionUpdateNotification(t, []byte(lines[1]))
	if update.Method != MethodSessionUpdate || update.Params.SessionID != "alaric-acp-session-000001" {
		t.Fatalf("unexpected update notification: %#v", update)
	}
	if update.Params.Update.SessionUpdate != SessionUpdatePlan || len(update.Params.Update.Entries) != 2 {
		t.Fatalf("unexpected update payload: %#v", update.Params.Update)
	}
	entry := update.Params.Update.Entries[0]
	if entry.Status != PlanEntryStatusInProgress || strings.Contains(entry.Content, "sk-testsecret") {
		t.Fatalf("unsafe prompt run update entry: %#v", entry)
	}
	boundaryEntry := update.Params.Update.Entries[1]
	if boundaryEntry.Status != PlanEntryStatusInProgress || !strings.Contains(boundaryEntry.Content, "permission bridge") {
		t.Fatalf("missing permission boundary update entry: %#v", boundaryEntry)
	}
	local := update.Params.Meta["alaric.local"]
	if local.Mode != "prompt_run_registry_pending_update" ||
		local.RunRegistryMode != "non_executing_run_registry" ||
		!strings.HasPrefix(local.RunID, "alaric-acp-run-") ||
		local.PermissionBridgeMode != "non_executing_permission_bridge" ||
		local.ToolBoundaryMode != "non_executing_tool_boundary" ||
		local.RunnerPreflightMode != "non_executing_runner_preflight" ||
		local.RunnerConnectorMode != "non_executing_runner_connector_preflight" ||
		local.AgentMessageStreamMode != "non_executing_agent_message_redaction" ||
		local.ContentMappingMode != "non_executing_content_mapping_gate" ||
		local.CancelLifecycleMode != "non_executing_cancel_lifecycle_bridge" ||
		local.UpdateEmitterMode != "non_executing_update_emitter" ||
		local.AuditSinkMode != "non_executing_audit_sink" ||
		local.ConfirmationBrokerMode != "non_executing_confirmation_broker" ||
		local.PermissionRequestLifecycleMode != "non_executing_request_permission_lifecycle" ||
		local.PermissionWireMode != "non_executing_client_permission_wire" ||
		local.ExecutionHandoffMode != "non_executing_execution_handoff_dry_run" ||
		local.ModelRunnerContractMode != "non_executing_model_runner_contract_fixture" ||
		local.ToolRunnerContractMode != "non_executing_tool_runner_contract_fixture" ||
		local.RunnerEventStreamMode != "non_executing_runner_event_stream_fixture" ||
		local.StopReasonMappingMode != "non_executing_stop_reason_mapping_fixture" ||
		local.FinalResponseEnvelopeMode != "non_executing_final_response_envelope_fixture" ||
		local.RunnerExecutionDryRunMode != "non_executing_runner_execution_dry_run_coordinator" ||
		local.PromptRunnerActivationMode != "non_executing_prompt_runner_activation_gate" ||
		local.PromptRunnerActivationAuditMode != "non_executing_prompt_runner_activation_audit_trail" ||
		local.PromptRunnerActivationKillSwitchBindingMode != "non_executing_prompt_runner_activation_kill_switch_binding" ||
		local.PromptRunnerActivationReadinessMatrixMode != "non_executing_prompt_runner_activation_readiness_matrix" ||
		local.PromptRunnerActivationDryRunUnlockPolicyMode != "non_executing_prompt_runner_activation_dry_run_unlock_policy" ||
		local.PromptRunnerActivationImplementationEntryMode != "non_executing_prompt_runner_activation_implementation_entry" ||
		local.PromptRunnerNoOpActivationHarnessMode != "non_executing_prompt_runner_noop_activation_harness" ||
		local.PromptRunnerNoOpEventUpdateBridgeMode != "non_executing_prompt_runner_noop_event_update_bridge" ||
		!local.PendingResponse ||
		local.PermissionRequestCount != 0 ||
		local.PendingPermissionRequestCount != 0 ||
		local.RunnerPreflightReady ||
		!local.RunnerPreflightBlocksExecution ||
		local.RunnerPreflightBlockedReasonCount != 56 ||
		local.RunnerPreflightEventMappingCount != 9 ||
		!local.RunnerConnectorReady ||
		!local.ModelRunnerConnectorSkeleton ||
		!local.ToolRunnerConnectorSkeleton ||
		!local.RunnerInputBoundaryReady ||
		!local.ModelRunnerDryRunReady ||
		!local.ToolRunnerDryRunReady ||
		local.RunnerDryRunBlockedReasonCount != 3 ||
		local.RunnerConnectorSummaryCount != 1 ||
		local.ModelRunnerConnected ||
		local.ToolRunnerConnected ||
		local.CallsModelRunner ||
		local.CallsToolRunner ||
		!local.AgentMessageStreamReady ||
		!local.AgentMessageChunkSkeleton ||
		!local.AgentMessageContentBlocked ||
		!local.AgentMessageForbiddenContentGate ||
		local.AgentMessageBlockedReasonCount != 3 ||
		local.AgentMessageRedactedChunkCount != 0 ||
		local.EmitsAgentMessageContent ||
		!local.DiffTerminalMappingReady ||
		!local.DiffContentMappingSkeleton ||
		!local.TerminalContentMappingSkeleton ||
		!local.DiffContentBlocked ||
		!local.TerminalContentBlocked ||
		!local.ContentMappingForbiddenContentGate ||
		local.ContentMappingBlockedReasonCount != 3 ||
		local.ContentMappingSummaryCount != 0 ||
		local.EmitsDiffContent ||
		local.EmitsTerminalContent ||
		!local.CancelLifecycleReady ||
		local.CancelRequestRecorded ||
		local.ActiveRunCancellationRecorded ||
		!local.PendingUpdateFlushReady ||
		!local.CancelledStopReasonBridge ||
		!local.CancelPendingPermissionRequests ||
		local.CancelLifecycleBlockedReasonCount != 0 ||
		local.CancelLifecycleSummaryCount != 0 ||
		local.InvokesAbortEndpoint ||
		local.SendsProcessSignal ||
		local.ExecutesRunCancellation ||
		!local.LocalDenyPriority ||
		!local.ExternalApprovalCannotBypassLocalPolicy ||
		local.ClientPermissionRequestEnabled ||
		local.ClientPermissionRequestSent ||
		!local.PendingPermissionRequestRegistry ||
		!local.PermissionRequestAskStateRecorded ||
		!local.PermissionRequestSelectedStateRecorded ||
		!local.PermissionRequestCancelledStateRecorded ||
		!local.PermissionRequestCancelLinked ||
		!local.ClientPermissionWireReady ||
		!local.ClientPermissionRequestWireSkeleton ||
		!local.ClientPermissionResponseWireSkeleton ||
		local.PermissionWireRequestRecorded ||
		local.PermissionWireResponseMapped ||
		!local.PermissionWireSelectedOutcomeMapped ||
		!local.PermissionWireCancelledOutcomeMapped ||
		!local.PermissionWireOptionIDBoundaryReady ||
		local.PermissionWireDispatchesClientRequest ||
		local.PermissionWireWaitsForClientResponse ||
		local.ClientPermissionResponseReceived ||
		local.PermissionWireBlockedReasonCount != 3 ||
		local.PermissionWireSummaryCount != 0 ||
		!local.ExecutionHandoffReady ||
		!local.ExecutionHandoffDryRunSkeleton ||
		!local.RunnerHandoffPlanReady ||
		!local.ModelExecutionHandoffReady ||
		!local.ToolExecutionHandoffReady ||
		!local.ExecutionBudgetBoundaryReady ||
		!local.ExecutionCancelBoundaryReady ||
		!local.ExecutionPermissionBoundaryReady ||
		local.ExecutionHandoffBlockedReasonCount != 3 ||
		local.ExecutionHandoffSummaryCount != 1 ||
		local.StartsModelRunner ||
		local.StartsToolRunner ||
		local.ModelExecutionStartEnabled ||
		local.ToolExecutionStartEnabled ||
		!local.ModelRunnerContractReady ||
		!local.ModelRunnerContractFixtureSkeleton ||
		!local.ModelRunnerInputContractReady ||
		!local.ModelRunnerOutputContractReady ||
		!local.ModelRunnerEventMappingReady ||
		!local.ModelRunnerBudgetBoundaryReady ||
		!local.ModelRunnerCancelBoundaryReady ||
		local.ModelRunnerContractBlockedReasonCount != 3 ||
		local.ModelRunnerContractSummaryCount != 1 ||
		local.ModelRunnerContractInvokesModel ||
		local.EmitsModelOutputContent ||
		!local.ToolRunnerContractReady ||
		!local.ToolRunnerContractFixtureSkeleton ||
		!local.ToolRunnerInputContractReady ||
		!local.ToolRunnerOutputContractReady ||
		!local.ToolRunnerEventMappingReady ||
		!local.ToolRunnerPermissionBoundaryReady ||
		!local.ToolRunnerCancelBoundaryReady ||
		local.ToolRunnerContractBlockedReasonCount != 3 ||
		local.ToolRunnerContractSummaryCount != 1 ||
		local.ToolRunnerContractInvokesTool ||
		local.EmitsToolOutputContent ||
		!local.RunnerEventStreamReady ||
		!local.RunnerEventStreamFixtureSkeleton ||
		!local.RunnerEventSequenceBoundaryReady ||
		!local.RunnerEventCancelBoundaryReady ||
		!local.RunnerEventModelMappingReady ||
		!local.RunnerEventToolMappingReady ||
		!local.RunnerEventUpdateMappingReady ||
		local.RunnerEventStreamBlockedReasonCount != 3 ||
		local.RunnerEventStreamSummaryCount != 1 ||
		local.RunnerEventStreamConsumesEvents ||
		local.EmitsRunnerEventContent ||
		!local.StopReasonMappingReady ||
		!local.StopReasonMappingFixtureSkeleton ||
		!local.StopReasonEndTurnReady ||
		!local.StopReasonRefusalReady ||
		!local.StopReasonCancelledReady ||
		!local.StopReasonMaxTokensReady ||
		!local.StopReasonMaxTurnRequestsReady ||
		!local.StopReasonErrorMappingReady ||
		local.StopReasonMappingBlockedReasonCount != 3 ||
		local.StopReasonMappingSummaryCount != 1 ||
		local.StopReasonMappingEndsPromptTurn ||
		local.StopReasonMappingConsumesRunnerCompletion ||
		local.EmitsStopReasonContent ||
		!local.FinalResponseEnvelopeReady ||
		!local.FinalResponseEnvelopeFixtureSkeleton ||
		!local.FinalResponsePendingFlushReady ||
		!local.FinalResponseStopReasonReady ||
		!local.FinalResponseMetaEnvelopeReady ||
		!local.FinalResponseUpdateFlushReady ||
		!local.FinalResponseCancelMappingReady ||
		local.FinalResponseEnvelopeBlockedReasonCount != 3 ||
		local.FinalResponseEnvelopeSummaryCount != 1 ||
		local.FinalResponseEnvelopeConsumesRunnerResult ||
		local.FinalResponseEnvelopeCompletesPrompt ||
		local.EmitsFinalResponseContent ||
		!local.RunnerExecutionDryRunReady ||
		!local.RunnerExecutionDryRunCoordinatorSkeleton ||
		!local.RunnerExecutionConnectorReady ||
		!local.RunnerExecutionHandoffReady ||
		!local.RunnerExecutionEventStreamReady ||
		!local.RunnerExecutionStopReasonReady ||
		!local.RunnerExecutionFinalResponseReady ||
		local.RunnerExecutionBlockedReasonCount != 4 ||
		local.RunnerExecutionSummaryCount != 1 ||
		local.RunnerExecutionDryRunCallsRunner ||
		local.RunnerExecutionDryRunConsumesEvents ||
		local.RunnerExecutionDryRunCompletesPrompt ||
		local.EmitsRunnerExecutionContent ||
		!local.PromptRunnerActivationGateReady ||
		!local.PromptRunnerActivationGateSkeleton ||
		!local.PromptRunnerActivationDryRunReady ||
		local.PromptRunnerActivationSwitchEnabled ||
		local.PromptRunnerActivationModelRunnerEnabled ||
		local.PromptRunnerActivationToolRunnerEnabled ||
		local.PromptRunnerActivationAllowed ||
		local.PromptRunnerActivationBlockedReasonCount != 4 ||
		local.PromptRunnerActivationSummaryCount != 1 ||
		local.PromptRunnerActivationStartsRunner ||
		local.PromptRunnerActivationPassesControlToRunner ||
		local.EmitsPromptRunnerActivationContent ||
		!local.PromptRunnerActivationAuditTrailReady ||
		!local.PromptRunnerActivationAuditTrailSkeleton ||
		!local.PromptRunnerActivationDecisionRecorded ||
		!local.PromptRunnerActivationKillSwitchRecorded ||
		!local.PromptRunnerActivationBlockedSummaryRecorded ||
		local.PromptRunnerActivationAuditBlockedReasonCount != 3 ||
		local.PromptRunnerActivationAuditSummaryCount != 1 ||
		local.PromptRunnerActivationAuditWritesExternal ||
		local.PromptRunnerActivationAuditStartsRunner ||
		local.EmitsPromptRunnerActivationAuditContent ||
		!local.PromptRunnerActivationReadinessMatrixReady ||
		!local.PromptRunnerActivationReadinessMatrixSkeleton ||
		!local.PromptRunnerActivationReadinessMatrixEvaluatesKillSwitch ||
		!local.PromptRunnerActivationReadinessMatrixEvaluatesActivation ||
		!local.PromptRunnerActivationReadinessMatrixEvaluatesModelRunner ||
		!local.PromptRunnerActivationReadinessMatrixEvaluatesToolRunner ||
		local.PromptRunnerActivationReadinessMatrixKillSwitchDisengaged ||
		local.PromptRunnerActivationReadinessMatrixActivationGateOpen ||
		local.PromptRunnerActivationReadinessMatrixModelRunnerEnabled ||
		local.PromptRunnerActivationReadinessMatrixToolRunnerEnabled ||
		local.PromptRunnerActivationReadinessMatrixAllowsActivation ||
		!local.PromptRunnerActivationReadinessMatrixBlocksActivation ||
		local.PromptRunnerActivationReadinessMatrixBlockedReasonCount != 4 ||
		local.PromptRunnerActivationReadinessMatrixRowCount != 4 ||
		local.PromptRunnerActivationReadinessMatrixSummaryCount != 1 ||
		local.PromptRunnerActivationReadinessMatrixStartsRunner ||
		local.PromptRunnerActivationReadinessMatrixPassesControl ||
		local.EmitsPromptRunnerActivationReadinessMatrixContent ||
		!local.PromptRunnerActivationDryRunUnlockPolicyReady ||
		!local.PromptRunnerActivationDryRunUnlockPolicySkeleton ||
		!local.PromptRunnerActivationDryRunUnlockPolicyEvaluatesReadinessMatrix ||
		!local.PromptRunnerActivationDryRunUnlockPolicyEvaluatesUnlockSwitch ||
		!local.PromptRunnerActivationDryRunUnlockPolicyEvaluatesRollbackSwitch ||
		local.PromptRunnerActivationDryRunUnlockPolicyMatrixAllowsActivation ||
		local.PromptRunnerActivationDryRunUnlockPolicyDryRunUnlockSwitchEnabled ||
		local.PromptRunnerActivationDryRunUnlockPolicyRollbackSwitchEnabled ||
		local.PromptRunnerActivationDryRunUnlockPolicyAllowsDryRunUnlock ||
		!local.PromptRunnerActivationDryRunUnlockPolicyBlocksDryRunUnlock ||
		local.PromptRunnerActivationDryRunUnlockPolicyBlockedReasonCount != 3 ||
		local.PromptRunnerActivationDryRunUnlockPolicyCheckCount != 3 ||
		local.PromptRunnerActivationDryRunUnlockPolicySummaryCount != 1 ||
		local.PromptRunnerActivationDryRunUnlockPolicyStartsRunner ||
		local.PromptRunnerActivationDryRunUnlockPolicyPassesControl ||
		local.EmitsPromptRunnerActivationDryRunUnlockPolicyContent ||
		local.PromptRunnerNoOpActivationHarnessReady ||
		!local.PromptRunnerNoOpActivationHarnessSkeleton ||
		local.PromptRunnerNoOpActivationHarnessAllowed ||
		local.PromptRunnerNoOpActivationHarnessMethodCallable ||
		!local.PromptRunnerNoOpActivationHarnessEvaluatesImplementationEntry ||
		local.PromptRunnerNoOpActivationHarnessImplementationEntryReady ||
		local.PromptRunnerNoOpActivationHarnessSwitchEnabled ||
		local.PromptRunnerNoOpActivationHarnessAdapterWiringReady ||
		local.PromptRunnerNoOpActivationHarnessRollbackBindingReady ||
		local.PromptRunnerNoOpActivationHarnessAuditBindingReady ||
		local.PromptRunnerNoOpActivationHarnessUpdateBindingReady ||
		local.PromptRunnerNoOpActivationHarnessCancelBindingReady ||
		local.PromptRunnerNoOpActivationHarnessPermissionBoundaryReady ||
		local.PromptRunnerNoOpActivationHarnessResultEnvelopeReady ||
		local.PromptRunnerNoOpActivationHarnessCompletionPolicyReady ||
		!local.PromptRunnerNoOpActivationHarnessNoStorePolicyReady ||
		local.PromptRunnerNoOpActivationHarnessBlockedReasonCount != 10 ||
		local.PromptRunnerNoOpActivationHarnessCheckCount != 23 ||
		local.PromptRunnerNoOpActivationHarnessSummaryCount != 1 ||
		local.PromptRunnerNoOpActivationHarnessStartsRunner ||
		local.PromptRunnerNoOpActivationHarnessPassesControl ||
		local.PromptRunnerNoOpActivationHarnessCallsModelRunner ||
		local.PromptRunnerNoOpActivationHarnessCallsToolRunner ||
		local.PromptRunnerNoOpActivationHarnessStartsModelRunner ||
		local.PromptRunnerNoOpActivationHarnessStartsToolRunner ||
		local.EmitsPromptRunnerNoOpActivationHarnessContent ||
		local.ToolKindClassificationCount != len(KnownACPToolKinds()) ||
		!local.ToolStatusUpdateSkeleton ||
		!local.UsageUpdateSkeleton ||
		!local.SessionInfoUpdateSkeleton ||
		!local.ToolResultSummarySkeleton ||
		!local.RawInputOutputBlocked ||
		!local.ToolContentBlocked ||
		!local.AuditSummarySkeleton ||
		!local.AuditMethodRecorded ||
		!local.AuditRunIDRecorded ||
		!local.AuditToolKindRecorded ||
		!local.AuditDecisionRecorded ||
		!local.AuditStopReasonRecorded ||
		!local.AuditCountsRecorded ||
		!local.AuditErrorClassRecorded ||
		!local.ConfirmationAskStateRecorded ||
		!local.ConfirmationSelectedStateRecorded ||
		!local.ConfirmationCancelledStateRecorded ||
		!local.LocalPolicyAuthoritative ||
		!local.ExternalSelectedRequiresLocalConfirm ||
		!local.ConfirmationAuditLinked ||
		local.ClientCallable ||
		local.ExecutesTools ||
		local.WritesFiles ||
		local.StoresPromptContent ||
		local.StoresMessageBody ||
		local.StoresEventData ||
		local.StoresAuditInput ||
		local.StoresRunnerInput ||
		local.StoresModelInput ||
		local.StoresToolInput ||
		local.StoresAgentMessageContent ||
		local.StoresEventMappingContent ||
		local.StoresPermissionRequestPayload ||
		local.StoresPermissionOptionNames ||
		local.StoresPermissionWirePayload ||
		local.StoresPermissionWireResponse ||
		local.StoresExecutionHandoffPayload ||
		local.StoresExecutionBudget ||
		local.StoresModelRunnerRequest ||
		local.StoresModelRunnerResponse ||
		local.StoresModelRunnerEventPayload ||
		local.StoresToolRunnerRequest ||
		local.StoresToolRunnerResponse ||
		local.StoresToolRunnerEventPayload ||
		local.StoresRunnerEventPayload ||
		local.StoresStopReasonPayload ||
		local.StoresFinalResponsePayload ||
		local.StoresRunnerExecutionPayload ||
		local.StoresPromptRunnerActivationPayload ||
		local.StoresPromptRunnerActivationAuditPayload ||
		local.StoresPromptRunnerActivationKillSwitchBindingPayload ||
		local.StoresPromptRunnerActivationReadinessMatrixPayload ||
		local.StoresPromptRunnerActivationDryRunUnlockPolicyPayload ||
		local.StoresPromptRunnerActivationImplementationEntryPayload ||
		local.StoresPromptRunnerNoOpActivationHarnessPayload ||
		local.StoresPromptRunnerNoOpEventUpdateBridgePayload ||
		local.StoresPromptRunnerNoOpResponseFlushBridgePayload ||
		local.StoresPromptRunnerRealRunReadinessReviewPayload ||
		local.StoresPromptRunnerRealRunActivationRehearsalGatePayload ||
		local.StoresPromptRunnerOperatorEnablementChecklistPayload ||
		local.StoresPromptRunnerControlledActivationEntryPayload ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportPayload ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportReviewPayload ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportPublishPayload ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePayload ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewPayload ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishPayload ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewPayload ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizePayload ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalPayload ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewPayload ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalPayload ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpPayload ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationPayload ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpPayload ||
		local.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalPayload ||
		local.StoresCancelRequestPayload ||
		local.StoresToolOutput ||
		local.StoresRawInput ||
		local.StoresRawOutput ||
		local.StoresUsageCost ||
		local.StoresDiffContent ||
		local.StoresFileContent ||
		local.StoresStdoutStderr {
		t.Fatalf("unexpected update meta: %#v", local)
	}
	assertSessionUpdateNoOpEventUpdateBridgeBlocked(t, local)
	assertSessionUpdateNoOpResponseFlushBridgeBlocked(t, local)
	assertSessionUpdateRealRunReadinessReviewBlocked(t, local)
	assertSessionUpdateRealRunActivationRehearsalGateBlocked(t, local)
	assertSessionUpdateOperatorEnablementChecklistBlocked(t, local)
	assertSessionUpdateControlledActivationEntryBlocked(t, local)
	assertSessionUpdateAdapterWiringProofBlocked(t, local)
	assertSessionUpdateAdapterInvocationQuarantineBlocked(t, local)
	assertSessionUpdateAdapterResultQuarantineBlocked(t, local)
	assertSessionUpdateResponseDispatchQuarantineBlocked(t, local)
	assertSessionUpdatePromptTurnCompletionQuarantineBlocked(t, local)
	assertSessionUpdatePromptTurnFinalResponseHandoffBlocked(t, local)
	assertSessionUpdatePromptTurnResponseCommitQuarantineBlocked(t, local)
	assertSessionUpdatePromptTurnTerminalResponseDeliveryBlocked(t, local)
	assertSessionUpdatePromptTurnCompletionStateCommitBlocked(t, local)
	assertSessionUpdatePromptTurnLifecycleCloseBlocked(t, local)
	assertSessionUpdatePromptTurnRunRegistryFinalizerBlocked(t, local)
	assertSessionUpdatePromptTurnRunRegistryCloseCommitBlocked(t, local)
	assertSessionUpdatePromptTurnRunRegistryCleanupAuditBlocked(t, local)
	assertSessionUpdatePromptTurnRunRegistryRetentionPolicyBlocked(t, local)
	assertSessionUpdatePromptTurnRunRegistryRetentionExpiryReviewBlocked(t, local)
	assertSessionUpdatePromptTurnRunRegistryRetentionPurgeRehearsalBlocked(t, local)
	assertSessionUpdatePromptTurnRunRegistryRetentionPurgeCommitBlocked(t, local)
	assertSessionUpdatePromptTurnRunRegistryRetentionPurgeAuditTrailBlocked(t, local)
	assertSessionUpdatePromptTurnRunRegistryRetentionPurgeAuditExportBlocked(t, local)
	assertSessionUpdatePromptTurnRunRegistryRetentionPurgeAuditExportReviewBlocked(t, local)
	assertSessionUpdatePromptTurnRunRegistryRetentionPurgeAuditExportPublishBlocked(t, local)
	assertSessionUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchiveBlocked(t, local)
	assertSessionUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewBlocked(t, local)
	assertSessionUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishBlocked(t, local)
	assertSessionUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewBlocked(t, local)
	assertSessionUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeBlocked(t, local)
	assertSessionUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalBlocked(t, local)
	assertSessionUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewBlocked(t, local)
	assertSessionUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalBlocked(t, local)
	assertSessionUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpBlocked(t, local)
	assertSessionUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationBlocked(t, local)
	assertSessionUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpBlocked(t, local)
	assertSessionUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalBlocked(t, local)
	assertSessionUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewBlocked(t, local)
	assertSessionUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpBlocked(t, local)
	assertSessionUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalBlocked(t, local)
	assertSessionUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpBlocked(t, local)
	assertSessionUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalBlocked(t, local)
	assertSessionUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpBlocked(t, local)
	assertSessionUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalBlocked(t, local)
	assertSessionUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpBlocked(t, local)
	assertSessionUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalBlocked(t, local)
	assertSessionUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpBlocked(t, local)
	assertSessionUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalBlocked(t, local)
	assertSessionUpdatePromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpBlocked(t, local)
	var promptResp Response
	if err := json.Unmarshal([]byte(lines[2]), &promptResp); err != nil {
		t.Fatalf("decode prompt response: %v\n%s", err, lines[2])
	}
	if promptResp.Error != nil {
		t.Fatalf("unexpected prompt error: %#v", promptResp.Error)
	}
	got := decodePromptResponse(t, promptResp.Result)
	if got.StopReason != StopReasonRefusal {
		t.Fatalf("stopReason = %q, want refusal", got.StopReason)
	}
	if strings.Contains(out.String(), "sk-testsecret") {
		t.Fatalf("stdout leaked prompt text: %s", out.String())
	}
}

func TestSessionPromptRejectsConcurrentActiveRun(t *testing.T) {
	srv := NewServer("test")
	sessionID := createSessionForTest(t, srv)
	run, err := srv.beginPromptRun(sessionID, json.RawMessage(`"prompt-1"`))
	if err != nil {
		t.Fatalf("beginPromptRun: %v", err)
	}
	defer func() {
		_, _, _ = srv.finishPromptRun(sessionID, run.ID, StopReasonRefusal, "prompt_run_registry_non_executing_skeleton")
	}()

	resp, ok := srv.HandleLine([]byte(`{"jsonrpc":"2.0","id":"prompt-2","method":"session/prompt","params":{"sessionId":"` + sessionID + `","prompt":[]}}`))
	if !ok {
		t.Fatal("expected concurrent prompt response")
	}
	if resp.Error == nil || resp.Error.Code != ErrorInvalidParams || !strings.Contains(resp.Error.Message, "active prompt run") {
		t.Fatalf("error = %#v, want active prompt run invalid params", resp.Error)
	}
}
