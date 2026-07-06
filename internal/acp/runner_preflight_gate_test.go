package acp

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestACPRunnerPreflightGateReportsBlockedReadiness(t *testing.T) {
	srv := NewServer("test")
	sessionID := createSessionForTest(t, srv)
	run, err := srv.beginPromptRun(sessionID, json.RawMessage(`"prompt-1"`))
	if err != nil {
		t.Fatalf("beginPromptRun: %v", err)
	}
	defer func() {
		_, _, _ = srv.finishPromptRun(sessionID, run.ID, StopReasonRefusal, "prompt_run_registry_non_executing_skeleton")
	}()

	report, err := srv.NewRunnerPreflightReport(ACPRunnerPreflightRequest{
		SessionID:    sessionID,
		AdapterRunID: run.ID,
	})
	if err != nil {
		t.Fatalf("NewRunnerPreflightReport: %v", err)
	}
	if report.Mode != "non_executing_runner_preflight" ||
		report.SessionID != sessionID ||
		report.AdapterRunID != run.ID ||
		report.Readiness != "blocked" ||
		report.Ready ||
		len(report.BlockedReasons) != 56 ||
		len(report.EventMappings) != 9 ||
		report.RequiredGateCount != 79 ||
		report.PassedGateCount != 23 ||
		report.BlockedGateCount != 56 ||
		!report.RunRegistryReady ||
		!report.PermissionBridgeReady ||
		!report.ToolBoundaryReady ||
		!report.UpdateEmitterReady ||
		!report.AuditSinkReady ||
		!report.ConfirmationBrokerReady ||
		!report.PermissionRequestLifecycleReady ||
		!report.CancelLifecycleReady ||
		!report.ClientPermissionWireReady ||
		!report.ClientPermissionRequestWireSkeleton ||
		!report.ClientPermissionResponseWireSkeleton ||
		!report.PermissionWireOptionIDBoundaryReady ||
		!report.PermissionWireSelectedOutcomeMapped ||
		!report.PermissionWireCancelledOutcomeMapped ||
		!report.EventMappingSkeleton ||
		!report.AgentMessageStreamReady ||
		!report.DiffTerminalMappingReady ||
		!report.RunnerConnectorReady ||
		!report.ModelRunnerConnectorSkeleton ||
		!report.ToolRunnerConnectorSkeleton ||
		!report.RunnerInputBoundaryReady ||
		!report.ModelRunnerDryRunReady ||
		!report.ToolRunnerDryRunReady ||
		!report.ExecutionHandoffReady ||
		!report.ExecutionHandoffDryRunSkeleton ||
		!report.RunnerHandoffPlanReady ||
		!report.ModelExecutionHandoffReady ||
		!report.ToolExecutionHandoffReady ||
		!report.ExecutionBudgetBoundaryReady ||
		!report.ExecutionCancelBoundaryReady ||
		!report.ExecutionPermissionBoundaryReady ||
		!report.ModelRunnerContractReady ||
		!report.ModelRunnerContractFixtureSkeleton ||
		!report.ModelRunnerInputContractReady ||
		!report.ModelRunnerOutputContractReady ||
		!report.ModelRunnerEventMappingReady ||
		!report.ModelRunnerBudgetBoundaryReady ||
		!report.ModelRunnerCancelBoundaryReady ||
		!report.ToolRunnerContractReady ||
		!report.ToolRunnerContractFixtureSkeleton ||
		!report.ToolRunnerInputContractReady ||
		!report.ToolRunnerOutputContractReady ||
		!report.ToolRunnerEventMappingReady ||
		!report.ToolRunnerPermissionBoundaryReady ||
		!report.ToolRunnerCancelBoundaryReady ||
		!report.RunnerEventStreamReady ||
		!report.RunnerEventStreamFixtureSkeleton ||
		!report.RunnerEventSequenceBoundaryReady ||
		!report.RunnerEventCancelBoundaryReady ||
		!report.RunnerEventModelMappingReady ||
		!report.RunnerEventToolMappingReady ||
		!report.RunnerEventUpdateMappingReady ||
		!report.StopReasonMappingReady ||
		!report.StopReasonMappingFixtureSkeleton ||
		!report.StopReasonEndTurnReady ||
		!report.StopReasonRefusalReady ||
		!report.StopReasonCancelledReady ||
		!report.StopReasonMaxTokensReady ||
		!report.StopReasonMaxTurnRequestsReady ||
		!report.StopReasonErrorMappingReady ||
		!report.FinalResponseEnvelopeReady ||
		!report.FinalResponseEnvelopeFixtureSkeleton ||
		!report.FinalResponsePendingFlushReady ||
		!report.FinalResponseStopReasonReady ||
		!report.FinalResponseMetaEnvelopeReady ||
		!report.FinalResponseUpdateFlushReady ||
		!report.FinalResponseCancelMappingReady ||
		report.FinalResponseEnvelopeBlockedReasonCount != 3 ||
		report.FinalResponseEnvelopeSummaryCount != 1 ||
		!report.RunnerExecutionDryRunReady ||
		!report.RunnerExecutionDryRunCoordinatorSkeleton ||
		!report.RunnerExecutionConnectorReady ||
		!report.RunnerExecutionHandoffReady ||
		!report.RunnerExecutionEventStreamReady ||
		!report.RunnerExecutionStopReasonReady ||
		!report.RunnerExecutionFinalResponseReady ||
		report.RunnerExecutionBlockedReasonCount != 4 ||
		report.RunnerExecutionSummaryCount != 1 ||
		report.ModelRunnerConnected ||
		report.ToolRunnerConnected ||
		!report.ClientPermissionRequestWireReady ||
		!report.RunnerPreflightBlocksExecution ||
		report.CallsModelRunner ||
		report.CallsToolRunner ||
		report.StartsModelRunner ||
		report.StartsToolRunner ||
		report.ModelExecutionStartEnabled ||
		report.ToolExecutionStartEnabled ||
		report.ModelRunnerContractInvokesModel ||
		report.EmitsModelOutputContent ||
		report.ToolRunnerContractInvokesTool ||
		report.EmitsToolOutputContent ||
		report.RunnerEventStreamConsumesEvents ||
		report.EmitsRunnerEventContent ||
		report.StopReasonMappingConsumesRunnerCompletion ||
		report.StopReasonMappingEndsPromptTurn ||
		report.EmitsStopReasonContent ||
		report.FinalResponseEnvelopeConsumesRunnerResult ||
		report.FinalResponseEnvelopeCompletesPrompt ||
		report.EmitsFinalResponseContent ||
		report.RunnerExecutionDryRunCallsRunner ||
		report.RunnerExecutionDryRunConsumesEvents ||
		report.RunnerExecutionDryRunCompletesPrompt ||
		report.EmitsRunnerExecutionContent ||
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
		report.PromptRunnerActivationImplementationEntryReady ||
		!report.PromptRunnerActivationImplementationEntrySkeleton ||
		report.PromptRunnerActivationImplementationEntryAllowed ||
		report.PromptRunnerActivationImplementationEntryMethodCallable ||
		!report.PromptRunnerActivationImplementationEntryEvaluatesActivationGate ||
		!report.PromptRunnerActivationImplementationEntryEvaluatesKillSwitch ||
		!report.PromptRunnerActivationImplementationEntryEvaluatesDryRunUnlock ||
		!report.PromptRunnerActivationImplementationEntryEvaluatesImplementation ||
		!report.PromptRunnerActivationImplementationEntryEvaluatesRollbackPlan ||
		!report.PromptRunnerActivationImplementationEntryEvaluatesRemoteEndpoint ||
		!report.PromptRunnerActivationImplementationEntryActivationGateFailClosed ||
		report.PromptRunnerActivationImplementationEntryKillSwitchDisengaged ||
		!report.PromptRunnerActivationImplementationEntryDryRunUnlockReady ||
		report.PromptRunnerActivationImplementationEntryImplementationEnabled ||
		report.PromptRunnerActivationImplementationEntryRollbackSwitchEnabled ||
		report.PromptRunnerActivationImplementationEntryRollbackPlanReady ||
		report.PromptRunnerActivationImplementationEntryLocalOnlyBoundaryReady ||
		report.PromptRunnerActivationImplementationEntryOperatorConfirmation ||
		!report.PromptRunnerActivationImplementationEntryRemoteEndpointClosed ||
		!report.PromptRunnerActivationImplementationEntryNoStorePolicyReady ||
		report.PromptRunnerActivationImplementationEntryTestGateReady ||
		report.PromptRunnerActivationImplementationEntryBlockedReasonCount != 7 ||
		report.PromptRunnerActivationImplementationEntryCheckCount != 27 ||
		report.PromptRunnerActivationImplementationEntrySummaryCount != 1 ||
		report.PromptRunnerActivationImplementationEntryStartsRunner ||
		report.PromptRunnerActivationImplementationEntryPassesControl ||
		report.EmitsPromptRunnerActivationImplementationEntryContent ||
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
		report.PromptRunnerNoOpEventUpdateBridgeReady ||
		!report.PromptRunnerNoOpEventUpdateBridgeSkeleton ||
		report.PromptRunnerNoOpEventUpdateBridgeAllowed ||
		report.PromptRunnerNoOpEventUpdateBridgeMethodCallable ||
		!report.PromptRunnerNoOpEventUpdateBridgeEvaluatesNoOpHarness ||
		report.PromptRunnerNoOpEventUpdateBridgeNoOpHarnessReady ||
		report.PromptRunnerNoOpEventUpdateBridgeSwitchEnabled ||
		report.PromptRunnerNoOpEventUpdateBridgeEventSequenceReady ||
		report.PromptRunnerNoOpEventUpdateBridgeUpdateEnvelopeReady ||
		report.PromptRunnerNoOpEventUpdateBridgeCompletionEnvelopeReady ||
		report.PromptRunnerNoOpEventUpdateBridgeCancelEnvelopeReady ||
		report.PromptRunnerNoOpEventUpdateBridgeUpdateRedactionReady ||
		report.PromptRunnerNoOpEventUpdateBridgeCompletionStopReasonReady ||
		report.PromptRunnerNoOpEventUpdateBridgeCancelStopReasonReady ||
		!report.PromptRunnerNoOpEventUpdateBridgeNoStorePolicyReady ||
		report.PromptRunnerNoOpEventUpdateBridgeBlockedReasonCount != 9 ||
		report.PromptRunnerNoOpEventUpdateBridgeCheckCount != 26 ||
		report.PromptRunnerNoOpEventUpdateBridgeSummaryCount != 1 ||
		report.PromptRunnerNoOpEventUpdateBridgeConsumesRunnerEvents ||
		report.PromptRunnerNoOpEventUpdateBridgeConsumesRunnerCompletion ||
		report.PromptRunnerNoOpEventUpdateBridgeConsumesRunnerResult ||
		report.PromptRunnerNoOpEventUpdateBridgeDispatchesClientUpdate ||
		report.PromptRunnerNoOpEventUpdateBridgeStartsRunner ||
		report.PromptRunnerNoOpEventUpdateBridgePassesControl ||
		report.PromptRunnerNoOpEventUpdateBridgeCallsModelRunner ||
		report.PromptRunnerNoOpEventUpdateBridgeCallsToolRunner ||
		report.PromptRunnerNoOpEventUpdateBridgeStartsModelRunner ||
		report.PromptRunnerNoOpEventUpdateBridgeStartsToolRunner ||
		report.EmitsPromptRunnerNoOpEventUpdateBridgeContent ||
		report.PromptRunnerNoOpResponseFlushBridgeReady ||
		!report.PromptRunnerNoOpResponseFlushBridgeSkeleton ||
		report.PromptRunnerNoOpResponseFlushBridgeAllowed ||
		report.PromptRunnerNoOpResponseFlushBridgeMethodCallable ||
		!report.PromptRunnerNoOpResponseFlushBridgeEvaluatesEventBridge ||
		report.PromptRunnerNoOpResponseFlushBridgeEventBridgeReady ||
		report.PromptRunnerNoOpResponseFlushBridgeSwitchEnabled ||
		report.PromptRunnerNoOpResponseFlushBridgePendingFlushReady ||
		report.PromptRunnerNoOpResponseFlushBridgeCompletionFlushReady ||
		report.PromptRunnerNoOpResponseFlushBridgeCancelledFlushReady ||
		report.PromptRunnerNoOpResponseFlushBridgeRedactionReady ||
		report.PromptRunnerNoOpResponseFlushBridgeStopReasonReady ||
		report.PromptRunnerNoOpResponseFlushBridgeMetaEnvelopeReady ||
		!report.PromptRunnerNoOpResponseFlushBridgeNoStorePolicyReady ||
		report.PromptRunnerNoOpResponseFlushBridgeBlockedReasonCount != 8 ||
		report.PromptRunnerNoOpResponseFlushBridgeCheckCount != 30 ||
		report.PromptRunnerNoOpResponseFlushBridgeSummaryCount != 1 ||
		report.PromptRunnerNoOpResponseFlushBridgeFlushesPendingResponse ||
		report.PromptRunnerNoOpResponseFlushBridgeCompletesPrompt ||
		report.PromptRunnerNoOpResponseFlushBridgeDispatchesClientResponse ||
		report.PromptRunnerNoOpResponseFlushBridgeStartsRunner ||
		report.PromptRunnerNoOpResponseFlushBridgePassesControl ||
		report.PromptRunnerNoOpResponseFlushBridgeCallsModelRunner ||
		report.PromptRunnerNoOpResponseFlushBridgeCallsToolRunner ||
		report.PromptRunnerNoOpResponseFlushBridgeStartsModelRunner ||
		report.PromptRunnerNoOpResponseFlushBridgeStartsToolRunner ||
		report.EmitsPromptRunnerNoOpResponseFlushBridgeContent ||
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
		report.PromptRunnerRealRunActivationRehearsalGateReady ||
		!report.PromptRunnerRealRunActivationRehearsalGateSkeleton ||
		report.PromptRunnerRealRunActivationRehearsalGateAllowed ||
		report.PromptRunnerRealRunActivationRehearsalGateMethodCallable ||
		!report.PromptRunnerRealRunActivationRehearsalGateEvaluatesReadinessReview ||
		report.PromptRunnerRealRunActivationRehearsalGateReadinessReviewReady ||
		report.PromptRunnerRealRunActivationRehearsalGateSwitchEnabled ||
		report.PromptRunnerRealRunActivationRehearsalGateKillSwitchDisengaged ||
		report.PromptRunnerRealRunActivationRehearsalGateRollbackPlanReady ||
		report.PromptRunnerRealRunActivationRehearsalGateOperatorConfirmation ||
		report.PromptRunnerRealRunActivationRehearsalGateTestGateReady ||
		report.PromptRunnerRealRunActivationRehearsalGateRegressionGateReady ||
		!report.PromptRunnerRealRunActivationRehearsalGateRemoteEndpointClosed ||
		!report.PromptRunnerRealRunActivationRehearsalGateNoStorePolicyReady ||
		report.PromptRunnerRealRunActivationRehearsalGateBlockedReasonCount != 7 ||
		report.PromptRunnerRealRunActivationRehearsalGateCheckCount != 31 ||
		report.PromptRunnerRealRunActivationRehearsalGateSummaryCount != 1 ||
		report.PromptRunnerRealRunActivationRehearsalGateStartsRunner ||
		report.PromptRunnerRealRunActivationRehearsalGatePassesControl ||
		report.PromptRunnerRealRunActivationRehearsalGateCallsModelRunner ||
		report.PromptRunnerRealRunActivationRehearsalGateCallsToolRunner ||
		report.PromptRunnerRealRunActivationRehearsalGateStartsModelRunner ||
		report.PromptRunnerRealRunActivationRehearsalGateStartsToolRunner ||
		report.PromptRunnerRealRunActivationRehearsalGateFlushesPendingResponse ||
		report.PromptRunnerRealRunActivationRehearsalGateCompletesPrompt ||
		report.PromptRunnerRealRunActivationRehearsalGateDispatchesClientResponse ||
		report.EmitsPromptRunnerRealRunActivationRehearsalGateContent ||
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
		report.PromptTurnCompletionQuarantineMode != "non_executing_prompt_turn_completion_quarantine" ||
		report.PromptTurnCompletionQuarantineReady ||
		!report.PromptTurnCompletionQuarantineSkeleton ||
		report.PromptTurnCompletionQuarantineAllowed ||
		report.PromptTurnCompletionQuarantineMethodCallable ||
		!report.PromptTurnCompletionQuarantineEvaluatesResponseDispatch ||
		report.PromptTurnCompletionQuarantineResponseDispatchReady ||
		report.PromptTurnCompletionQuarantineBlockedReasonCount != 7 ||
		report.PromptTurnCompletionQuarantineCheckCount != 38 ||
		report.PromptTurnCompletionQuarantineCallsAdapter ||
		report.PromptTurnCompletionQuarantineConsumesAdapterResult ||
		report.PromptTurnCompletionQuarantineStartsRunner ||
		report.PromptTurnCompletionQuarantineFlushesPendingResponse ||
		report.PromptTurnCompletionQuarantineCompletesPrompt ||
		report.PromptTurnCompletionQuarantineDispatchesClientResponse ||
		report.EmitsPromptTurnCompletionQuarantineContent ||
		report.StoresPromptTurnCompletionQuarantinePayload ||
		report.PromptTurnFinalResponseHandoffMode != "non_executing_prompt_turn_final_response_handoff" ||
		report.PromptTurnFinalResponseHandoffReady ||
		!report.PromptTurnFinalResponseHandoffSkeleton ||
		report.PromptTurnFinalResponseHandoffAllowed ||
		report.PromptTurnFinalResponseHandoffMethodCallable ||
		!report.PromptTurnFinalResponseHandoffEvaluatesCompletionQuarantine ||
		report.PromptTurnFinalResponseHandoffCompletionQuarantineReady ||
		report.PromptTurnFinalResponseHandoffBlockedReasonCount != 7 ||
		report.PromptTurnFinalResponseHandoffCheckCount != 39 ||
		report.PromptTurnFinalResponseHandoffCallsAdapter ||
		report.PromptTurnFinalResponseHandoffConsumesAdapterResult ||
		report.PromptTurnFinalResponseHandoffStartsRunner ||
		report.PromptTurnFinalResponseHandoffFlushesPendingResponse ||
		report.PromptTurnFinalResponseHandoffCompletesPrompt ||
		report.PromptTurnFinalResponseHandoffDispatchesClientResponse ||
		report.EmitsPromptTurnFinalResponseHandoffContent ||
		report.StoresPromptTurnFinalResponseHandoffPayload ||
		report.PromptTurnResponseCommitQuarantineMode != "non_executing_prompt_turn_response_commit_quarantine" ||
		report.PromptTurnResponseCommitQuarantineReady ||
		!report.PromptTurnResponseCommitQuarantineSkeleton ||
		report.PromptTurnResponseCommitQuarantineAllowed ||
		report.PromptTurnResponseCommitQuarantineMethodCallable ||
		!report.PromptTurnResponseCommitQuarantineEvaluatesFinalResponseHandoff ||
		report.PromptTurnResponseCommitQuarantineFinalResponseHandoffReady ||
		report.PromptTurnResponseCommitQuarantineBlockedReasonCount != 7 ||
		report.PromptTurnResponseCommitQuarantineCheckCount != 40 ||
		report.PromptTurnResponseCommitQuarantineCallsAdapter ||
		report.PromptTurnResponseCommitQuarantineConsumesAdapterResult ||
		report.PromptTurnResponseCommitQuarantineStartsRunner ||
		report.PromptTurnResponseCommitQuarantineFlushesPendingResponse ||
		report.PromptTurnResponseCommitQuarantineCompletesPrompt ||
		report.PromptTurnResponseCommitQuarantineDispatchesClientResponse ||
		report.EmitsPromptTurnResponseCommitQuarantineContent ||
		report.StoresPromptTurnResponseCommitQuarantinePayload ||
		report.PromptTurnTerminalResponseDeliveryMode != "non_executing_prompt_turn_terminal_response_delivery" ||
		report.PromptTurnTerminalResponseDeliveryReady ||
		!report.PromptTurnTerminalResponseDeliverySkeleton ||
		report.PromptTurnTerminalResponseDeliveryAllowed ||
		report.PromptTurnTerminalResponseDeliveryMethodCallable ||
		!report.PromptTurnTerminalResponseDeliveryEvaluatesResponseCommitQuarantine ||
		report.PromptTurnTerminalResponseDeliveryResponseCommitQuarantineReady ||
		report.PromptTurnTerminalResponseDeliveryBlockedReasonCount != 7 ||
		report.PromptTurnTerminalResponseDeliveryCheckCount != 41 ||
		report.PromptTurnTerminalResponseDeliveryCallsAdapter ||
		report.PromptTurnTerminalResponseDeliveryConsumesAdapterResult ||
		report.PromptTurnTerminalResponseDeliveryStartsRunner ||
		report.PromptTurnTerminalResponseDeliveryFlushesPendingResponse ||
		report.PromptTurnTerminalResponseDeliveryCompletesPrompt ||
		report.PromptTurnTerminalResponseDeliveryDispatchesClientResponse ||
		report.EmitsPromptTurnTerminalResponseDeliveryContent ||
		report.StoresPromptTurnTerminalResponseDeliveryPayload ||
		report.PromptTurnCompletionStateCommitMode != "non_executing_prompt_turn_completion_state_commit" ||
		report.PromptTurnCompletionStateCommitReady ||
		!report.PromptTurnCompletionStateCommitSkeleton ||
		report.PromptTurnCompletionStateCommitAllowed ||
		report.PromptTurnCompletionStateCommitMethodCallable ||
		!report.PromptTurnCompletionStateCommitEvaluatesTerminalResponseDelivery ||
		report.PromptTurnCompletionStateCommitTerminalResponseDeliveryReady ||
		report.PromptTurnCompletionStateCommitBlockedReasonCount != 7 ||
		report.PromptTurnCompletionStateCommitCheckCount != 42 ||
		report.PromptTurnCompletionStateCommitCallsAdapter ||
		report.PromptTurnCompletionStateCommitConsumesAdapterResult ||
		report.PromptTurnCompletionStateCommitStartsRunner ||
		report.PromptTurnCompletionStateCommitFlushesPendingResponse ||
		report.PromptTurnCompletionStateCommitCompletesPrompt ||
		report.PromptTurnCompletionStateCommitDispatchesClientResponse ||
		report.EmitsPromptTurnCompletionStateCommitContent ||
		report.StoresPromptTurnCompletionStateCommitPayload ||
		report.PromptTurnLifecycleCloseMode != "non_executing_prompt_turn_lifecycle_close" ||
		report.PromptTurnLifecycleCloseReady ||
		!report.PromptTurnLifecycleCloseSkeleton ||
		report.PromptTurnLifecycleCloseAllowed ||
		report.PromptTurnLifecycleCloseMethodCallable ||
		!report.PromptTurnLifecycleCloseEvaluatesCompletionStateCommit ||
		report.PromptTurnLifecycleCloseCompletionStateCommitReady ||
		report.PromptTurnLifecycleCloseBlockedReasonCount != 7 ||
		report.PromptTurnLifecycleCloseCheckCount != 43 ||
		report.PromptTurnLifecycleCloseCallsAdapter ||
		report.PromptTurnLifecycleCloseConsumesAdapterResult ||
		report.PromptTurnLifecycleCloseStartsRunner ||
		report.PromptTurnLifecycleCloseFlushesPendingResponse ||
		report.PromptTurnLifecycleCloseCompletesPrompt ||
		report.PromptTurnLifecycleCloseDispatchesClientResponse ||
		report.PromptTurnLifecycleCloseClosesRunRegistry ||
		report.EmitsPromptTurnLifecycleCloseContent ||
		report.StoresPromptTurnLifecycleClosePayload ||
		report.PromptTurnRunRegistryFinalizerMode != "non_executing_prompt_turn_run_registry_finalizer" ||
		report.PromptTurnRunRegistryFinalizerReady ||
		!report.PromptTurnRunRegistryFinalizerSkeleton ||
		report.PromptTurnRunRegistryFinalizerAllowed ||
		report.PromptTurnRunRegistryFinalizerMethodCallable ||
		!report.PromptTurnRunRegistryFinalizerEvaluatesLifecycleClose ||
		report.PromptTurnRunRegistryFinalizerLifecycleCloseReady ||
		report.PromptTurnRunRegistryFinalizerBlockedReasonCount != 7 ||
		report.PromptTurnRunRegistryFinalizerCheckCount != 44 ||
		report.PromptTurnRunRegistryFinalizerCallsAdapter ||
		report.PromptTurnRunRegistryFinalizerConsumesAdapterResult ||
		report.PromptTurnRunRegistryFinalizerStartsRunner ||
		report.PromptTurnRunRegistryFinalizerFlushesPendingResponse ||
		report.PromptTurnRunRegistryFinalizerCompletesPrompt ||
		report.PromptTurnRunRegistryFinalizerDispatchesClientResponse ||
		report.PromptTurnRunRegistryFinalizerClosesRunRegistry ||
		report.EmitsPromptTurnRunRegistryFinalizerContent ||
		report.StoresPromptTurnRunRegistryFinalizerPayload ||
		report.PromptTurnRunRegistryCloseCommitMode != "non_executing_prompt_turn_run_registry_close_commit" ||
		report.PromptTurnRunRegistryCloseCommitReady ||
		!report.PromptTurnRunRegistryCloseCommitSkeleton ||
		report.PromptTurnRunRegistryCloseCommitAllowed ||
		report.PromptTurnRunRegistryCloseCommitMethodCallable ||
		!report.PromptTurnRunRegistryCloseCommitEvaluatesRunRegistryFinalizer ||
		report.PromptTurnRunRegistryCloseCommitRunRegistryFinalizerReady ||
		report.PromptTurnRunRegistryCloseCommitBlockedReasonCount != 7 ||
		report.PromptTurnRunRegistryCloseCommitCheckCount != 45 ||
		report.PromptTurnRunRegistryCloseCommitCallsAdapter ||
		report.PromptTurnRunRegistryCloseCommitConsumesAdapterResult ||
		report.PromptTurnRunRegistryCloseCommitStartsRunner ||
		report.PromptTurnRunRegistryCloseCommitFlushesPendingResponse ||
		report.PromptTurnRunRegistryCloseCommitCompletesPrompt ||
		report.PromptTurnRunRegistryCloseCommitDispatchesClientResponse ||
		report.PromptTurnRunRegistryCloseCommitClosesRunRegistry ||
		report.EmitsPromptTurnRunRegistryCloseCommitContent ||
		report.StoresPromptTurnRunRegistryCloseCommitPayload ||
		report.PromptTurnRunRegistryCleanupAuditMode != "non_executing_prompt_turn_run_registry_cleanup_audit" ||
		report.PromptTurnRunRegistryCleanupAuditReady ||
		!report.PromptTurnRunRegistryCleanupAuditSkeleton ||
		report.PromptTurnRunRegistryCleanupAuditAllowed ||
		report.PromptTurnRunRegistryCleanupAuditMethodCallable ||
		!report.PromptTurnRunRegistryCleanupAuditEvaluatesCloseCommit ||
		report.PromptTurnRunRegistryCleanupAuditCloseCommitReady ||
		report.PromptTurnRunRegistryCleanupAuditBlockedReasonCount != 7 ||
		report.PromptTurnRunRegistryCleanupAuditCheckCount != 46 ||
		report.PromptTurnRunRegistryCleanupAuditCallsAdapter ||
		report.PromptTurnRunRegistryCleanupAuditConsumesAdapterResult ||
		report.PromptTurnRunRegistryCleanupAuditStartsRunner ||
		report.PromptTurnRunRegistryCleanupAuditFlushesPendingResponse ||
		report.PromptTurnRunRegistryCleanupAuditCompletesPrompt ||
		report.PromptTurnRunRegistryCleanupAuditDispatchesClientResponse ||
		report.PromptTurnRunRegistryCleanupAuditClosesRunRegistry ||
		report.PromptTurnRunRegistryCleanupAuditCleansRunRegistry ||
		report.EmitsPromptTurnRunRegistryCleanupAuditContent ||
		report.StoresPromptTurnRunRegistryCleanupAuditPayload ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportMode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export" ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportReady ||
		!report.PromptTurnRunRegistryRetentionPurgeAuditExportSkeleton ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportAllowed ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportMethodCallable ||
		!report.PromptTurnRunRegistryRetentionPurgeAuditExportEvaluatesPurgeAuditTrail ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportPurgeAuditTrailReady ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportBlockedReasonCount != 7 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportCheckCount != 52 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportCallsAdapter ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportConsumesAdapterResult ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportStartsRunner ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportFlushesPendingResponse ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportCompletesPrompt ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportDispatchesClientResponse ||
		report.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportContent ||
		report.StoresPromptTurnRunRegistryRetentionPurgeAuditExportPayload ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportReviewMode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export_review" ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportReviewReady ||
		!report.PromptTurnRunRegistryRetentionPurgeAuditExportReviewSkeleton ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportReviewAllowed ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportReviewMethodCallable ||
		!report.PromptTurnRunRegistryRetentionPurgeAuditExportReviewEvaluatesPurgeAuditExport ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportReviewPurgeAuditExportReady ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportReviewBlockedReasonCount != 7 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportReviewCheckCount != 53 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportReviewCallsAdapter ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportReviewConsumesAdapterResult ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportReviewStartsRunner ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportReviewFlushesPendingResponse ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportReviewCompletesPrompt ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportReviewDispatchesClientResponse ||
		report.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportReviewContent ||
		report.StoresPromptTurnRunRegistryRetentionPurgeAuditExportReviewPayload ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportPublishMode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export_publish" ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportPublishReady ||
		!report.PromptTurnRunRegistryRetentionPurgeAuditExportPublishSkeleton ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportPublishAllowed ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportPublishMethodCallable ||
		!report.PromptTurnRunRegistryRetentionPurgeAuditExportPublishEvaluatesPurgeAuditExportReview ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportPublishPurgeAuditExportReviewReady ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportPublishBlockedReasonCount != 7 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportPublishCheckCount != 54 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportPublishCallsAdapter ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportPublishConsumesAdapterResult ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportPublishStartsRunner ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportPublishFlushesPendingResponse ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportPublishCompletesPrompt ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportPublishDispatchesClientResponse ||
		report.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportPublishContent ||
		report.StoresPromptTurnRunRegistryRetentionPurgeAuditExportPublishPayload ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveMode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export_archive" ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReady ||
		!report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveSkeleton ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveAllowed ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveMethodCallable ||
		!report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveEvaluatesPurgeAuditExportPublish ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePurgeAuditExportPublishReady ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveBlockedReasonCount != 7 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveCheckCount != 55 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveCallsAdapter ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveConsumesAdapterResult ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveStartsRunner ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveFlushesPendingResponse ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveCompletesPrompt ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveDispatchesClientResponse ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveClosesRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveCleansRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveAppliesRetention ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveDeletesExpiredEntries ||
		report.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchiveContent ||
		report.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePayload ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewMode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export_archive_review" ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewReady ||
		!report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewSkeleton ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewAllowed ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewMethodCallable ||
		!report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewEvaluatesPurgeAuditExportArchive ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewPurgeAuditExportArchiveReady ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewBlockedReasonCount != 7 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewCheckCount != 56 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewCallsAdapter ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewConsumesAdapterResult ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewStartsRunner ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewFlushesPendingResponse ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewCompletesPrompt ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewDispatchesClientResponse ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewClosesRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewCleansRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewAppliesRetention ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewDeletesExpiredEntries ||
		report.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewContent ||
		report.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewPayload ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishMode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export_archive_publish" ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReady ||
		!report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishSkeleton ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishAllowed ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishMethodCallable ||
		!report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishEvaluatesPurgeAuditExportArchiveReview ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishPurgeAuditExportArchiveReviewReady ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishBlockedReasonCount != 7 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishCheckCount != 57 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishCallsAdapter ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishConsumesAdapterResult ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishStartsRunner ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishFlushesPendingResponse ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishCompletesPrompt ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishDispatchesClientResponse ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishClosesRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishCleansRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishAppliesRetention ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishDeletesExpiredEntries ||
		report.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishContent ||
		report.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishPayload ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewMode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review" ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewReady ||
		!report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewSkeleton ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewAllowed ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewMethodCallable ||
		!report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewEvaluatesPurgeAuditExportArchivePublish ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewPurgeAuditExportArchivePublishReady ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewBlockedReasonCount != 7 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewCheckCount != 58 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewCallsAdapter ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewConsumesAdapterResult ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewStartsRunner ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFlushesPendingResponse ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewCompletesPrompt ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewDispatchesClientResponse ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewClosesRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewCleansRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewAppliesRetention ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewDeletesExpiredEntries ||
		report.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewContent ||
		report.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewPayload ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeMode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize" ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeReady ||
		!report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeSkeleton ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeAllowed ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeMethodCallable ||
		!report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeEvaluatesPurgeAuditExportArchivePublishReview ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizePurgeAuditExportArchivePublishReviewReady ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeBlockedReasonCount != 7 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeCheckCount != 59 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeCallsAdapter ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeConsumesAdapterResult ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeStartsRunner ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeFlushesPendingResponse ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeCompletesPrompt ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeDispatchesClientResponse ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeClosesRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeCleansRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeAppliesRetention ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeDeletesExpiredEntries ||
		report.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeContent ||
		report.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizePayload ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalMode != "non_executing_prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval" ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReady ||
		!report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalSkeleton ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalAllowed ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalMethodCallable ||
		!report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalEvaluatesPurgeAuditExportArchivePublishReviewFinalize ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalPurgeAuditExportArchivePublishReviewFinalizeReady ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalBlockedReasonCount != 7 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalCheckCount != 60 ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalCallsAdapter ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalConsumesAdapterResult ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalStartsRunner ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalFlushesPendingResponse ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalCompletesPrompt ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalDispatchesClientResponse ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalClosesRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalCleansRunRegistry ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalAppliesRetention ||
		report.PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalDeletesExpiredEntries ||
		report.EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalContent ||
		report.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalPayload ||
		report.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewPayload ||
		report.PermissionWireDispatchesClientRequest ||
		report.PermissionWireWaitsForClientResponse ||
		report.ClientPermissionRequestEnabled ||
		report.ClientPermissionRequestSent ||
		report.ClientPermissionResponseReceived ||
		!report.Redacted {
		t.Fatalf("unexpected runner preflight report: %#v", report)
	}
	if report.EventMappings[0].Source != "prompt_envelope" ||
		report.EventMappings[0].Target != "run_registry" ||
		report.EventMappings[0].Status != "ready" ||
		report.EventMappings[0].EmitsContent ||
		report.EventMappings[0].StoresContent {
		t.Fatalf("unexpected first event mapping: %#v", report.EventMappings[0])
	}
	blockedReasons := strings.Join(report.BlockedReasons, ",")
	for _, reason := range []string{
		"prompt_runner_activation_disabled",
		"prompt_runner_activation_implementation_entry_blocked",
		"prompt_runner_noop_activation_harness_blocked",
		"prompt_runner_noop_event_update_bridge_blocked",
		"prompt_runner_noop_response_flush_bridge_blocked",
		"prompt_runner_real_run_readiness_review_blocked",
		"prompt_runner_real_run_activation_rehearsal_gate_blocked",
		"prompt_runner_operator_enablement_checklist_blocked",
		"prompt_runner_controlled_activation_entry_blocked",
		"prompt_runner_adapter_wiring_proof_blocked",
		"prompt_runner_adapter_invocation_quarantine_blocked",
		"prompt_runner_adapter_result_quarantine_blocked",
		"prompt_runner_response_dispatch_quarantine_blocked",
		"prompt_turn_completion_quarantine_blocked",
		"prompt_turn_final_response_handoff_blocked",
		"prompt_turn_response_commit_quarantine_blocked",
		"prompt_turn_terminal_response_delivery_blocked",
		"prompt_turn_completion_state_commit_blocked",
		"prompt_turn_lifecycle_close_blocked",
		"prompt_turn_run_registry_finalizer_blocked",
		"prompt_turn_run_registry_close_commit_blocked",
		"prompt_turn_run_registry_cleanup_audit_blocked",
		"prompt_turn_run_registry_retention_policy_blocked",
		"prompt_turn_run_registry_retention_expiry_review_blocked",
		"prompt_turn_run_registry_retention_purge_rehearsal_blocked",
		"prompt_turn_run_registry_retention_purge_commit_blocked",
		"prompt_turn_run_registry_retention_purge_audit_trail_blocked",
		"prompt_turn_run_registry_retention_purge_audit_export_blocked",
		"prompt_turn_run_registry_retention_purge_audit_export_review_blocked",
		"prompt_turn_run_registry_retention_purge_audit_export_publish_blocked",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_blocked",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_review_blocked",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_blocked",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_blocked",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_blocked",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_blocked",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_blocked",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_blocked",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_blocked",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_blocked",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_blocked",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_blocked",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_blocked",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_blocked",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_blocked",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_blocked",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_blocked",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_blocked",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_blocked",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_follow_up_blocked",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_follow_up_final_blocked",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_follow_up_final_follow_up_blocked",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_follow_up_final_follow_up_final_blocked",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_follow_up_final_follow_up_final_follow_up_blocked",
		"model_runner_execution_disabled",
		"tool_runner_execution_disabled",
	} {
		if !strings.Contains(blockedReasons, reason) {
			t.Fatalf("runner preflight report missing blocked reason %q: %#v", reason, report.BlockedReasons)
		}
	}
	if strings.Contains(blockedReasons, "agent_message_stream_redaction_unimplemented") {
		t.Fatalf("runner preflight should no longer block on message stream redaction: %#v", report.BlockedReasons)
	}
	if strings.Contains(blockedReasons, "diff_terminal_content_mapping_blocked") {
		t.Fatalf("runner preflight should no longer block on diff/terminal content mapping: %#v", report.BlockedReasons)
	}
	if strings.Contains(blockedReasons, "client_permission_request_wire_disabled") {
		t.Fatalf("runner preflight should no longer block on client permission wire skeleton: %#v", report.BlockedReasons)
	}
	if report.EventMappings[6].Source != "agent_message" ||
		report.EventMappings[6].Target != "session_update_agent_message_chunk_redacted" ||
		report.EventMappings[6].Status != "skeleton" ||
		report.EventMappings[6].EmitsContent ||
		report.EventMappings[6].StoresContent {
		t.Fatalf("unexpected agent message event mapping: %#v", report.EventMappings[6])
	}
	if report.EventMappings[7].Source != "diff_or_terminal" ||
		report.EventMappings[7].Target != "session_update_tool_call_update_content_redacted" ||
		report.EventMappings[7].Status != "skeleton" ||
		report.EventMappings[7].EmitsContent ||
		report.EventMappings[7].StoresContent {
		t.Fatalf("unexpected diff/terminal event mapping: %#v", report.EventMappings[7])
	}
	if report.ExecutesPrompt || report.ExecutesTools || report.WritesFiles ||
		report.StoresPromptContent || report.StoresMessageBody || report.StoresEventData ||
		report.StoresAuditInput || report.StoresRunnerInput || report.StoresModelInput ||
		report.StoresToolInput || report.StoresEventMappingContent ||
		report.StoresPermissionRequestPayload || report.StoresPermissionOptionNames ||
		report.StoresPermissionWirePayload || report.StoresPermissionWireResponse ||
		report.StoresExecutionHandoffPayload || report.StoresExecutionBudget ||
		report.StoresModelRunnerRequest || report.StoresModelRunnerResponse ||
		report.StoresModelRunnerEventPayload ||
		report.StoresToolRunnerRequest || report.StoresToolRunnerResponse ||
		report.StoresToolRunnerEventPayload ||
		report.StoresRunnerEventPayload ||
		report.StoresStopReasonPayload ||
		report.StoresFinalResponsePayload ||
		report.StoresRunnerExecutionPayload ||
		report.StoresPromptRunnerActivationPayload ||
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
		report.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalPayload ||
		report.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpPayload ||
		report.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationPayload ||
		report.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpPayload ||
		report.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalPayload ||
		report.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewPayload ||
		report.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpPayload ||
		report.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalPayload ||
		report.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpPayload ||
		report.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalPayload ||
		report.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpPayload ||
		report.StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalPayload ||
		report.StoresToolOutput || report.StoresRawInput || report.StoresRawOutput ||
		report.StoresUsageCost || report.StoresDiffContent || report.StoresFileContent ||
		report.StoresStdoutStderr {
		t.Fatalf("runner preflight report must stay non-executing and non-storing: %#v", report)
	}
	data, err := json.Marshal(report)
	if err != nil {
		t.Fatalf("marshal runner preflight report: %v", err)
	}
	body := string(data)
	for _, forbidden := range []string{"demo-secret", "sk-testsecret", `"rawInput"`, `"rawOutput"`, `"toolOutput"`, `"content"`, `"cost"`} {
		if strings.Contains(body, forbidden) {
			t.Fatalf("runner preflight report leaked forbidden field/value %q: %s", forbidden, body)
		}
	}
}

func TestACPRunnerPreflightGateRejectsUnknownOrMismatchedRun(t *testing.T) {
	srv := NewServer("test")
	sessionID := createSessionForTest(t, srv)
	if _, err := srv.NewRunnerPreflightReport(ACPRunnerPreflightRequest{
		SessionID: "missing-session",
	}); err == nil {
		t.Fatal("expected unknown session error")
	}
	if _, err := srv.NewRunnerPreflightReport(ACPRunnerPreflightRequest{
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
	if _, err := srv.NewRunnerPreflightReport(ACPRunnerPreflightRequest{
		SessionID:    sessionID,
		AdapterRunID: "missing-run",
	}); err == nil {
		t.Fatal("expected active adapter run mismatch error")
	}
}
