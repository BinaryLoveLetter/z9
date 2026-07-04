package acp

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestACPPromptRunnerAdapterInvocationQuarantineReportsBlockedChecks(t *testing.T) {
	report, err := NewACPPromptRunnerAdapterInvocationQuarantine().Evaluate(ACPPromptRunnerAdapterInvocationQuarantineRequest{
		ACPPromptRunnerAdapterWiringProofRequest: ACPPromptRunnerAdapterWiringProofRequest{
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
		},
	})
	if err != nil {
		t.Fatalf("Evaluate prompt runner adapter invocation quarantine: %v", err)
	}
	if report.Mode != "non_executing_prompt_runner_adapter_invocation_quarantine" ||
		report.SessionID != "session-1" ||
		report.AdapterRunID != "run-1" ||
		report.Source != MethodSessionPrompt ||
		report.StopReason != StopReasonRefusal ||
		report.Readiness != "adapter_invocation_quarantine_blocked" ||
		!report.Ready ||
		report.SafeSummary != "prompt runner adapter invocation quarantine fixture blocked" ||
		len(report.BlockedReasons) != 7 ||
		len(report.AdapterInvocationQuarantineChecks) != 35 ||
		report.AdapterWiringProofReadiness != "adapter_wiring_proof_blocked" ||
		report.AdapterWiringProofBlockedReasonCount != 6 ||
		report.AdapterWiringProofCheckCount != 33 ||
		report.KillSwitchState != "engaged" ||
		!report.KillSwitchEngaged ||
		report.RunnerAdapterInvocationQuarantineSwitchEnabled ||
		report.RunnerAdapterInvocationQuarantinePolicyReady ||
		report.RunnerAdapterInvocationAllowlistReady ||
		report.RunnerAdapterInvocationDryRunEnvelopeReady ||
		report.RunnerAdapterInvocationResponseBoundaryReady ||
		report.RunnerAdapterInvocationSideEffectBoundaryReady ||
		!report.RemoteEndpointClosed ||
		report.MaxTurnRequests != 8 ||
		report.ToolCallBudget != 5 ||
		report.EventCount != 2 ||
		report.PendingUpdateCount != 1 ||
		report.PendingPermissionRequestCount != 0 ||
		report.PromptRunnerAdapterInvocationQuarantineMode != "non_executing_prompt_runner_adapter_invocation_quarantine" ||
		report.PromptRunnerAdapterInvocationQuarantineReady ||
		!report.PromptRunnerAdapterInvocationQuarantineSkeleton ||
		report.PromptRunnerAdapterInvocationQuarantineAllowed ||
		report.PromptRunnerAdapterInvocationQuarantineMethodCallable ||
		!report.PromptRunnerAdapterInvocationQuarantineEvaluatesAdapterWiringProof ||
		report.PromptRunnerAdapterInvocationQuarantineAdapterWiringProofReady ||
		report.PromptRunnerAdapterInvocationQuarantineSwitchEnabled ||
		report.PromptRunnerAdapterInvocationQuarantineKillSwitchDisengaged ||
		report.PromptRunnerAdapterInvocationQuarantinePolicyReady ||
		report.PromptRunnerAdapterInvocationQuarantineAllowlistReady ||
		report.PromptRunnerAdapterInvocationQuarantineDryRunEnvelopeReady ||
		report.PromptRunnerAdapterInvocationQuarantineResponseBoundaryReady ||
		report.PromptRunnerAdapterInvocationQuarantineSideEffectBoundaryReady ||
		!report.PromptRunnerAdapterInvocationQuarantineRemoteEndpointClosed ||
		!report.PromptRunnerAdapterInvocationQuarantineNoStorePolicyReady ||
		report.PromptRunnerAdapterInvocationQuarantineBlockedReasonCount != 7 ||
		report.PromptRunnerAdapterInvocationQuarantineCheckCount != 35 ||
		report.PromptRunnerAdapterInvocationQuarantineSummaryCount != 1 ||
		report.PromptRunnerAdapterInvocationQuarantineCallsAdapter ||
		report.PromptRunnerAdapterInvocationQuarantineStartsRunner ||
		report.PromptRunnerAdapterInvocationQuarantinePassesControl ||
		report.PromptRunnerAdapterInvocationQuarantineCallsModelRunner ||
		report.PromptRunnerAdapterInvocationQuarantineCallsToolRunner ||
		report.PromptRunnerAdapterInvocationQuarantineStartsModelRunner ||
		report.PromptRunnerAdapterInvocationQuarantineStartsToolRunner ||
		report.PromptRunnerAdapterInvocationQuarantineFlushesPendingResponse ||
		report.PromptRunnerAdapterInvocationQuarantineCompletesPrompt ||
		report.PromptRunnerAdapterInvocationQuarantineDispatchesClientResponse ||
		report.EmitsPromptRunnerAdapterInvocationQuarantineContent ||
		report.StoresPromptRunnerAdapterInvocationQuarantinePayload ||
		report.CallsAdapter ||
		report.CallsModelRunner ||
		report.CallsToolRunner ||
		report.StartsModelRunner ||
		report.StartsToolRunner ||
		report.ModelExecutionStartEnabled ||
		report.ToolExecutionStartEnabled ||
		!report.Redacted {
		t.Fatalf("unexpected prompt runner adapter invocation quarantine report: %#v", report)
	}
	for index, expected := range []struct {
		condition     string
		requiredState string
		actualState   string
		ready         bool
		reason        string
	}{
		{"adapter_wiring_proof", "ready", "not_ready", false, "prompt_runner_adapter_invocation_quarantine_adapter_wiring_proof_not_ready"},
		{"runner_adapter_invocation_quarantine_switch", "enabled", "disabled", false, "prompt_runner_adapter_invocation_quarantine_switch_disabled"},
		{"runner_adapter_invocation_quarantine_policy", "ready", "not_ready", false, "prompt_runner_adapter_invocation_quarantine_policy_not_ready"},
	} {
		check := report.AdapterInvocationQuarantineChecks[index]
		if check.Condition != expected.condition ||
			check.RequiredState != expected.requiredState ||
			check.ActualState != expected.actualState ||
			check.Ready != expected.ready ||
			!check.BlocksAdapterInvocation ||
			check.BlockedReason != expected.reason {
			t.Fatalf("unexpected prompt runner adapter invocation quarantine check %d: %#v", index, check)
		}
	}
	blockedReasons := strings.Join(report.BlockedReasons, ",")
	for _, reason := range []string{
		"prompt_runner_adapter_invocation_quarantine_adapter_wiring_proof_not_ready",
		"prompt_runner_adapter_invocation_quarantine_switch_disabled",
		"prompt_runner_adapter_invocation_quarantine_policy_not_ready",
		"prompt_runner_adapter_invocation_quarantine_allowlist_not_ready",
		"prompt_runner_adapter_invocation_quarantine_dry_run_envelope_not_ready",
		"prompt_runner_adapter_invocation_quarantine_response_boundary_not_ready",
		"prompt_runner_adapter_invocation_quarantine_side_effect_boundary_not_ready",
	} {
		if !strings.Contains(blockedReasons, reason) {
			t.Fatalf("prompt runner adapter invocation quarantine missing blocked reason %q: %#v", reason, report.BlockedReasons)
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
		report.StoresPromptRunnerAdapterInvocationQuarantinePayload ||
		report.StoresToolOutput || report.StoresRawInput || report.StoresRawOutput ||
		report.StoresUsageCost || report.StoresDiffContent || report.StoresFileContent ||
		report.StoresStdoutStderr {
		t.Fatalf("prompt runner adapter invocation quarantine report must stay non-executing and non-storing: %#v", report)
	}

	readyRequest := ACPPromptRunnerAdapterInvocationQuarantineRequest{
		ACPPromptRunnerAdapterWiringProofRequest: ACPPromptRunnerAdapterWiringProofRequest{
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
		},
		RunnerAdapterInvocationQuarantineSwitchEnabled: true,
		RunnerAdapterInvocationQuarantinePolicyReady:   true,
		RunnerAdapterInvocationAllowlistReady:          true,
		RunnerAdapterInvocationDryRunEnvelopeReady:     true,
		RunnerAdapterInvocationResponseBoundaryReady:   true,
		RunnerAdapterInvocationSideEffectBoundaryReady: true,
	}
	readyReport, err := NewACPPromptRunnerAdapterInvocationQuarantine().Evaluate(readyRequest)
	if err != nil {
		t.Fatalf("Evaluate prompt runner adapter invocation quarantine ready case: %v", err)
	}
	if readyReport.Readiness != "adapter_invocation_quarantine_ready" ||
		readyReport.SafeSummary != "prompt runner adapter invocation quarantine fixture ready" ||
		len(readyReport.BlockedReasons) != 0 ||
		readyReport.AdapterWiringProofReadiness != "adapter_wiring_proof_ready" ||
		readyReport.AdapterWiringProofBlockedReasonCount != 0 ||
		!readyReport.PromptRunnerAdapterInvocationQuarantineReady ||
		!readyReport.PromptRunnerAdapterInvocationQuarantineAllowed ||
		readyReport.PromptRunnerAdapterInvocationQuarantineMethodCallable ||
		!readyReport.PromptRunnerAdapterInvocationQuarantineAdapterWiringProofReady ||
		!readyReport.PromptRunnerAdapterInvocationQuarantineSwitchEnabled ||
		!readyReport.PromptRunnerAdapterInvocationQuarantineKillSwitchDisengaged ||
		!readyReport.PromptRunnerAdapterInvocationQuarantinePolicyReady ||
		!readyReport.PromptRunnerAdapterInvocationQuarantineAllowlistReady ||
		!readyReport.PromptRunnerAdapterInvocationQuarantineDryRunEnvelopeReady ||
		!readyReport.PromptRunnerAdapterInvocationQuarantineResponseBoundaryReady ||
		!readyReport.PromptRunnerAdapterInvocationQuarantineSideEffectBoundaryReady ||
		!readyReport.PromptRunnerAdapterInvocationQuarantineRemoteEndpointClosed ||
		!readyReport.PromptRunnerAdapterInvocationQuarantineNoStorePolicyReady ||
		readyReport.PromptRunnerAdapterInvocationQuarantineCallsAdapter ||
		readyReport.PromptRunnerAdapterInvocationQuarantineStartsRunner ||
		readyReport.PromptRunnerAdapterInvocationQuarantinePassesControl ||
		readyReport.PromptRunnerAdapterInvocationQuarantineFlushesPendingResponse ||
		readyReport.PromptRunnerAdapterInvocationQuarantineCompletesPrompt ||
		readyReport.PromptRunnerAdapterInvocationQuarantineDispatchesClientResponse ||
		readyReport.EmitsPromptRunnerAdapterInvocationQuarantineContent ||
		readyReport.StoresPromptRunnerAdapterInvocationQuarantinePayload {
		t.Fatalf("unexpected ready prompt runner adapter invocation quarantine report: %#v", readyReport)
	}
	blockedRequest := readyRequest
	blockedRequest.RunnerAdapterInvocationQuarantinePolicyReady = false
	blockedRequest.ModelRunnerStartEnabled = true
	blockedRequest.RunnerAdapterInvocationQuarantinePayloadStorageEnabled = true
	blockedReport, err := NewACPPromptRunnerAdapterInvocationQuarantine().Evaluate(blockedRequest)
	if err != nil {
		t.Fatalf("Evaluate prompt runner adapter invocation quarantine blocked case: %v", err)
	}
	blockedReasons = strings.Join(blockedReport.BlockedReasons, ",")
	if len(blockedReport.BlockedReasons) != 5 ||
		!strings.Contains(blockedReasons, "prompt_runner_adapter_invocation_quarantine_adapter_wiring_proof_not_ready") ||
		!strings.Contains(blockedReasons, "prompt_runner_adapter_invocation_quarantine_policy_not_ready") ||
		!strings.Contains(blockedReasons, "prompt_runner_adapter_invocation_quarantine_no_store_policy_not_ready") ||
		!strings.Contains(blockedReasons, "prompt_runner_adapter_invocation_quarantine_model_runner_start_enabled") ||
		!strings.Contains(blockedReasons, "prompt_runner_adapter_invocation_quarantine_payload_storage_enabled") ||
		blockedReport.PromptRunnerAdapterInvocationQuarantineAllowed ||
		blockedReport.PromptRunnerAdapterInvocationQuarantineCallsAdapter ||
		blockedReport.PromptRunnerAdapterInvocationQuarantineStartsRunner ||
		blockedReport.PromptRunnerAdapterInvocationQuarantineCallsModelRunner ||
		blockedReport.StoresPromptRunnerAdapterInvocationQuarantinePayload {
		t.Fatalf("unexpected blocked prompt runner adapter invocation quarantine report: %#v", blockedReport)
	}

	data, err := json.Marshal(report)
	if err != nil {
		t.Fatalf("marshal prompt runner adapter invocation quarantine report: %v", err)
	}
	body := string(data)
	for _, forbidden := range []string{"demo-secret", "sk-testsecret", `"prompt"`, `"message"`, `"rawInput"`, `"rawOutput"`, `"toolOutput"`, `"content"`, `"cost"`} {
		if strings.Contains(body, forbidden) {
			t.Fatalf("prompt runner adapter invocation quarantine report leaked forbidden field/value %q: %s", forbidden, body)
		}
	}
	for name, request := range map[string]ACPPromptRunnerAdapterInvocationQuarantineRequest{
		"max turn requests": {
			ACPPromptRunnerAdapterWiringProofRequest: ACPPromptRunnerAdapterWiringProofRequest{
				ACPPromptRunnerControlledActivationEntryRequest: ACPPromptRunnerControlledActivationEntryRequest{
					ACPPromptRunnerOperatorEnablementChecklistRequest: ACPPromptRunnerOperatorEnablementChecklistRequest{
						ACPPromptRunnerRealRunActivationRehearsalGateRequest: ACPPromptRunnerRealRunActivationRehearsalGateRequest{
							ACPPromptRunnerRealRunReadinessReviewRequest: ACPPromptRunnerRealRunReadinessReviewRequest{MaxTurnRequests: -1},
						},
					},
				},
			},
		},
		"tool call budget": {
			ACPPromptRunnerAdapterWiringProofRequest: ACPPromptRunnerAdapterWiringProofRequest{
				ACPPromptRunnerControlledActivationEntryRequest: ACPPromptRunnerControlledActivationEntryRequest{
					ACPPromptRunnerOperatorEnablementChecklistRequest: ACPPromptRunnerOperatorEnablementChecklistRequest{
						ACPPromptRunnerRealRunActivationRehearsalGateRequest: ACPPromptRunnerRealRunActivationRehearsalGateRequest{
							ACPPromptRunnerRealRunReadinessReviewRequest: ACPPromptRunnerRealRunReadinessReviewRequest{ToolCallBudget: -1},
						},
					},
				},
			},
		},
		"event count": {
			ACPPromptRunnerAdapterWiringProofRequest: ACPPromptRunnerAdapterWiringProofRequest{
				ACPPromptRunnerControlledActivationEntryRequest: ACPPromptRunnerControlledActivationEntryRequest{
					ACPPromptRunnerOperatorEnablementChecklistRequest: ACPPromptRunnerOperatorEnablementChecklistRequest{
						ACPPromptRunnerRealRunActivationRehearsalGateRequest: ACPPromptRunnerRealRunActivationRehearsalGateRequest{
							ACPPromptRunnerRealRunReadinessReviewRequest: ACPPromptRunnerRealRunReadinessReviewRequest{EventCount: -1},
						},
					},
				},
			},
		},
		"pending update count": {
			ACPPromptRunnerAdapterWiringProofRequest: ACPPromptRunnerAdapterWiringProofRequest{
				ACPPromptRunnerControlledActivationEntryRequest: ACPPromptRunnerControlledActivationEntryRequest{
					ACPPromptRunnerOperatorEnablementChecklistRequest: ACPPromptRunnerOperatorEnablementChecklistRequest{
						ACPPromptRunnerRealRunActivationRehearsalGateRequest: ACPPromptRunnerRealRunActivationRehearsalGateRequest{
							ACPPromptRunnerRealRunReadinessReviewRequest: ACPPromptRunnerRealRunReadinessReviewRequest{PendingUpdateCount: -1},
						},
					},
				},
			},
		},
		"pending permission request count": {
			ACPPromptRunnerAdapterWiringProofRequest: ACPPromptRunnerAdapterWiringProofRequest{
				ACPPromptRunnerControlledActivationEntryRequest: ACPPromptRunnerControlledActivationEntryRequest{
					ACPPromptRunnerOperatorEnablementChecklistRequest: ACPPromptRunnerOperatorEnablementChecklistRequest{
						ACPPromptRunnerRealRunActivationRehearsalGateRequest: ACPPromptRunnerRealRunActivationRehearsalGateRequest{
							ACPPromptRunnerRealRunReadinessReviewRequest: ACPPromptRunnerRealRunReadinessReviewRequest{PendingPermissionRequestCount: -1},
						},
					},
				},
			},
		},
	} {
		if _, err := NewACPPromptRunnerAdapterInvocationQuarantine().Evaluate(request); err == nil {
			t.Fatalf("expected negative %s error", name)
		}
	}

	srv := NewServer("test")
	sessionID := createSessionForTest(t, srv)
	if _, err := srv.NewPromptRunnerAdapterInvocationQuarantineReport(ACPPromptRunnerAdapterInvocationQuarantineRequest{
		ACPPromptRunnerAdapterWiringProofRequest: ACPPromptRunnerAdapterWiringProofRequest{
			ACPPromptRunnerControlledActivationEntryRequest: ACPPromptRunnerControlledActivationEntryRequest{
				ACPPromptRunnerOperatorEnablementChecklistRequest: ACPPromptRunnerOperatorEnablementChecklistRequest{
					ACPPromptRunnerRealRunActivationRehearsalGateRequest: ACPPromptRunnerRealRunActivationRehearsalGateRequest{
						ACPPromptRunnerRealRunReadinessReviewRequest: ACPPromptRunnerRealRunReadinessReviewRequest{SessionID: "missing-session"},
					},
				},
			},
		},
	}); err == nil {
		t.Fatal("expected unknown session error")
	}
	if _, err := srv.NewPromptRunnerAdapterInvocationQuarantineReport(ACPPromptRunnerAdapterInvocationQuarantineRequest{
		ACPPromptRunnerAdapterWiringProofRequest: ACPPromptRunnerAdapterWiringProofRequest{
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
	report, err = srv.NewPromptRunnerAdapterInvocationQuarantineReport(ACPPromptRunnerAdapterInvocationQuarantineRequest{
		ACPPromptRunnerAdapterWiringProofRequest: ACPPromptRunnerAdapterWiringProofRequest{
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
		},
	})
	if err != nil {
		t.Fatalf("NewPromptRunnerAdapterInvocationQuarantineReport: %v", err)
	}
	if !report.PromptRunnerAdapterInvocationQuarantineSkeleton ||
		report.SessionID != sessionID ||
		report.AdapterRunID != run.ID ||
		report.PromptRunnerAdapterInvocationQuarantineBlockedReasonCount != 7 ||
		report.PromptRunnerAdapterInvocationQuarantineCheckCount != 35 ||
		report.PromptRunnerAdapterInvocationQuarantineCallsAdapter ||
		report.PromptRunnerAdapterInvocationQuarantineStartsRunner ||
		report.PromptRunnerAdapterInvocationQuarantinePassesControl ||
		report.PromptRunnerAdapterInvocationQuarantineFlushesPendingResponse ||
		report.EmitsPromptRunnerAdapterInvocationQuarantineContent ||
		report.StoresPromptRunnerAdapterInvocationQuarantinePayload {
		t.Fatalf("unexpected server prompt runner adapter invocation quarantine report: %#v", report)
	}
}

func TestACPPromptRunnerAdapterResultQuarantineReportsBlockedChecks(t *testing.T) {
	report, err := NewACPPromptRunnerAdapterResultQuarantine().Evaluate(ACPPromptRunnerAdapterResultQuarantineRequest{
		ACPPromptRunnerAdapterInvocationQuarantineRequest: ACPPromptRunnerAdapterInvocationQuarantineRequest{
			ACPPromptRunnerAdapterWiringProofRequest: ACPPromptRunnerAdapterWiringProofRequest{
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
			},
		},
	})
	if err != nil {
		t.Fatalf("Evaluate prompt runner adapter result quarantine: %v", err)
	}
	if report.Mode != "non_executing_prompt_runner_adapter_result_quarantine" ||
		report.SessionID != "session-1" ||
		report.AdapterRunID != "run-1" ||
		report.Source != MethodSessionPrompt ||
		report.StopReason != StopReasonRefusal ||
		report.Readiness != "adapter_result_quarantine_blocked" ||
		!report.Ready ||
		report.SafeSummary != "prompt runner adapter result quarantine fixture blocked" ||
		len(report.BlockedReasons) != 7 ||
		len(report.AdapterResultQuarantineChecks) != 36 ||
		report.AdapterInvocationQuarantineReadiness != "adapter_invocation_quarantine_blocked" ||
		report.AdapterInvocationQuarantineBlockedReasonCount != 7 ||
		report.AdapterInvocationQuarantineCheckCount != 35 ||
		report.KillSwitchState != "engaged" ||
		!report.KillSwitchEngaged ||
		report.RunnerAdapterResultQuarantineSwitchEnabled ||
		report.RunnerAdapterResultQuarantinePolicyReady ||
		report.RunnerAdapterResultEnvelopeReady ||
		report.RunnerAdapterResponseCaptureQuarantineReady ||
		report.RunnerAdapterResultFailureEnvelopeReady ||
		report.RunnerAdapterResultRedactionReady ||
		!report.RemoteEndpointClosed ||
		report.MaxTurnRequests != 8 ||
		report.ToolCallBudget != 5 ||
		report.EventCount != 2 ||
		report.PendingUpdateCount != 1 ||
		report.PendingPermissionRequestCount != 0 ||
		report.PromptRunnerAdapterResultQuarantineMode != "non_executing_prompt_runner_adapter_result_quarantine" ||
		report.PromptRunnerAdapterResultQuarantineReady ||
		!report.PromptRunnerAdapterResultQuarantineSkeleton ||
		report.PromptRunnerAdapterResultQuarantineAllowed ||
		report.PromptRunnerAdapterResultQuarantineMethodCallable ||
		!report.PromptRunnerAdapterResultQuarantineEvaluatesAdapterInvocationQuarantine ||
		report.PromptRunnerAdapterResultQuarantineAdapterInvocationQuarantineReady ||
		report.PromptRunnerAdapterResultQuarantineSwitchEnabled ||
		report.PromptRunnerAdapterResultQuarantineKillSwitchDisengaged ||
		report.PromptRunnerAdapterResultQuarantinePolicyReady ||
		report.PromptRunnerAdapterResultQuarantineEnvelopeReady ||
		report.PromptRunnerAdapterResultQuarantineResponseCaptureReady ||
		report.PromptRunnerAdapterResultQuarantineFailureEnvelopeReady ||
		report.PromptRunnerAdapterResultQuarantineRedactionReady ||
		!report.PromptRunnerAdapterResultQuarantineRemoteEndpointClosed ||
		!report.PromptRunnerAdapterResultQuarantineNoStorePolicyReady ||
		report.PromptRunnerAdapterResultQuarantineBlockedReasonCount != 7 ||
		report.PromptRunnerAdapterResultQuarantineCheckCount != 36 ||
		report.PromptRunnerAdapterResultQuarantineSummaryCount != 1 ||
		report.PromptRunnerAdapterResultQuarantineCallsAdapter ||
		report.PromptRunnerAdapterResultQuarantineConsumesAdapterResult ||
		report.PromptRunnerAdapterResultQuarantineStartsRunner ||
		report.PromptRunnerAdapterResultQuarantinePassesControl ||
		report.PromptRunnerAdapterResultQuarantineCallsModelRunner ||
		report.PromptRunnerAdapterResultQuarantineCallsToolRunner ||
		report.PromptRunnerAdapterResultQuarantineStartsModelRunner ||
		report.PromptRunnerAdapterResultQuarantineStartsToolRunner ||
		report.PromptRunnerAdapterResultQuarantineFlushesPendingResponse ||
		report.PromptRunnerAdapterResultQuarantineCompletesPrompt ||
		report.PromptRunnerAdapterResultQuarantineDispatchesClientResponse ||
		report.EmitsPromptRunnerAdapterResultQuarantineContent ||
		report.StoresPromptRunnerAdapterResultQuarantinePayload ||
		report.CallsAdapter ||
		report.ConsumesAdapterResult ||
		report.CallsModelRunner ||
		report.CallsToolRunner ||
		report.StartsModelRunner ||
		report.StartsToolRunner ||
		report.ModelExecutionStartEnabled ||
		report.ToolExecutionStartEnabled ||
		!report.Redacted {
		t.Fatalf("unexpected prompt runner adapter result quarantine report: %#v", report)
	}
	for index, expected := range []struct {
		condition     string
		requiredState string
		actualState   string
		ready         bool
		reason        string
	}{
		{"adapter_invocation_quarantine", "ready", "not_ready", false, "prompt_runner_adapter_result_quarantine_adapter_invocation_quarantine_not_ready"},
		{"runner_adapter_result_quarantine_switch", "enabled", "disabled", false, "prompt_runner_adapter_result_quarantine_switch_disabled"},
		{"runner_adapter_result_quarantine_policy", "ready", "not_ready", false, "prompt_runner_adapter_result_quarantine_policy_not_ready"},
	} {
		check := report.AdapterResultQuarantineChecks[index]
		if check.Condition != expected.condition ||
			check.RequiredState != expected.requiredState ||
			check.ActualState != expected.actualState ||
			check.Ready != expected.ready ||
			!check.BlocksAdapterResult ||
			check.BlockedReason != expected.reason {
			t.Fatalf("unexpected prompt runner adapter result quarantine check %d: %#v", index, check)
		}
	}
	blockedReasons := strings.Join(report.BlockedReasons, ",")
	for _, reason := range []string{
		"prompt_runner_adapter_result_quarantine_adapter_invocation_quarantine_not_ready",
		"prompt_runner_adapter_result_quarantine_switch_disabled",
		"prompt_runner_adapter_result_quarantine_policy_not_ready",
		"prompt_runner_adapter_result_quarantine_envelope_not_ready",
		"prompt_runner_adapter_result_quarantine_response_capture_not_ready",
		"prompt_runner_adapter_result_quarantine_failure_envelope_not_ready",
		"prompt_runner_adapter_result_quarantine_redaction_not_ready",
	} {
		if !strings.Contains(blockedReasons, reason) {
			t.Fatalf("prompt runner adapter result quarantine missing blocked reason %q: %#v", reason, report.BlockedReasons)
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
		report.StoresPromptRunnerAdapterResultQuarantinePayload ||
		report.StoresToolOutput || report.StoresRawInput || report.StoresRawOutput ||
		report.StoresUsageCost || report.StoresDiffContent || report.StoresFileContent ||
		report.StoresStdoutStderr {
		t.Fatalf("prompt runner adapter result quarantine report must stay non-executing and non-storing: %#v", report)
	}

	readyRequest := ACPPromptRunnerAdapterResultQuarantineRequest{
		ACPPromptRunnerAdapterInvocationQuarantineRequest: ACPPromptRunnerAdapterInvocationQuarantineRequest{
			ACPPromptRunnerAdapterWiringProofRequest: ACPPromptRunnerAdapterWiringProofRequest{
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
			},
			RunnerAdapterInvocationQuarantineSwitchEnabled: true,
			RunnerAdapterInvocationQuarantinePolicyReady:   true,
			RunnerAdapterInvocationAllowlistReady:          true,
			RunnerAdapterInvocationDryRunEnvelopeReady:     true,
			RunnerAdapterInvocationResponseBoundaryReady:   true,
			RunnerAdapterInvocationSideEffectBoundaryReady: true,
		},
		RunnerAdapterResultQuarantineSwitchEnabled:  true,
		RunnerAdapterResultQuarantinePolicyReady:    true,
		RunnerAdapterResultEnvelopeReady:            true,
		RunnerAdapterResponseCaptureQuarantineReady: true,
		RunnerAdapterResultFailureEnvelopeReady:     true,
		RunnerAdapterResultRedactionReady:           true,
	}
	readyReport, err := NewACPPromptRunnerAdapterResultQuarantine().Evaluate(readyRequest)
	if err != nil {
		t.Fatalf("Evaluate prompt runner adapter result quarantine ready case: %v", err)
	}
	if readyReport.Readiness != "adapter_result_quarantine_ready" ||
		readyReport.SafeSummary != "prompt runner adapter result quarantine fixture ready" ||
		len(readyReport.BlockedReasons) != 0 ||
		readyReport.AdapterInvocationQuarantineReadiness != "adapter_invocation_quarantine_ready" ||
		readyReport.AdapterInvocationQuarantineBlockedReasonCount != 0 ||
		!readyReport.PromptRunnerAdapterResultQuarantineReady ||
		!readyReport.PromptRunnerAdapterResultQuarantineAllowed ||
		readyReport.PromptRunnerAdapterResultQuarantineMethodCallable ||
		!readyReport.PromptRunnerAdapterResultQuarantineAdapterInvocationQuarantineReady ||
		!readyReport.PromptRunnerAdapterResultQuarantineSwitchEnabled ||
		!readyReport.PromptRunnerAdapterResultQuarantineKillSwitchDisengaged ||
		!readyReport.PromptRunnerAdapterResultQuarantinePolicyReady ||
		!readyReport.PromptRunnerAdapterResultQuarantineEnvelopeReady ||
		!readyReport.PromptRunnerAdapterResultQuarantineResponseCaptureReady ||
		!readyReport.PromptRunnerAdapterResultQuarantineFailureEnvelopeReady ||
		!readyReport.PromptRunnerAdapterResultQuarantineRedactionReady ||
		!readyReport.PromptRunnerAdapterResultQuarantineRemoteEndpointClosed ||
		!readyReport.PromptRunnerAdapterResultQuarantineNoStorePolicyReady ||
		readyReport.PromptRunnerAdapterResultQuarantineCallsAdapter ||
		readyReport.PromptRunnerAdapterResultQuarantineConsumesAdapterResult ||
		readyReport.PromptRunnerAdapterResultQuarantineStartsRunner ||
		readyReport.PromptRunnerAdapterResultQuarantinePassesControl ||
		readyReport.PromptRunnerAdapterResultQuarantineFlushesPendingResponse ||
		readyReport.PromptRunnerAdapterResultQuarantineCompletesPrompt ||
		readyReport.PromptRunnerAdapterResultQuarantineDispatchesClientResponse ||
		readyReport.EmitsPromptRunnerAdapterResultQuarantineContent ||
		readyReport.StoresPromptRunnerAdapterResultQuarantinePayload {
		t.Fatalf("unexpected ready prompt runner adapter result quarantine report: %#v", readyReport)
	}
	blockedRequest := readyRequest
	blockedRequest.RunnerAdapterResultQuarantinePolicyReady = false
	blockedRequest.ModelRunnerStartEnabled = true
	blockedRequest.RunnerAdapterResultQuarantinePayloadStorageEnabled = true
	blockedReport, err := NewACPPromptRunnerAdapterResultQuarantine().Evaluate(blockedRequest)
	if err != nil {
		t.Fatalf("Evaluate prompt runner adapter result quarantine blocked case: %v", err)
	}
	blockedReasons = strings.Join(blockedReport.BlockedReasons, ",")
	if len(blockedReport.BlockedReasons) != 5 ||
		!strings.Contains(blockedReasons, "prompt_runner_adapter_result_quarantine_adapter_invocation_quarantine_not_ready") ||
		!strings.Contains(blockedReasons, "prompt_runner_adapter_result_quarantine_policy_not_ready") ||
		!strings.Contains(blockedReasons, "prompt_runner_adapter_result_quarantine_no_store_policy_not_ready") ||
		!strings.Contains(blockedReasons, "prompt_runner_adapter_result_quarantine_model_runner_start_enabled") ||
		!strings.Contains(blockedReasons, "prompt_runner_adapter_result_quarantine_payload_storage_enabled") ||
		blockedReport.PromptRunnerAdapterResultQuarantineAllowed ||
		blockedReport.PromptRunnerAdapterResultQuarantineCallsAdapter ||
		blockedReport.PromptRunnerAdapterResultQuarantineConsumesAdapterResult ||
		blockedReport.PromptRunnerAdapterResultQuarantineStartsRunner ||
		blockedReport.PromptRunnerAdapterResultQuarantineCallsModelRunner ||
		blockedReport.StoresPromptRunnerAdapterResultQuarantinePayload {
		t.Fatalf("unexpected blocked prompt runner adapter result quarantine report: %#v", blockedReport)
	}

	data, err := json.Marshal(report)
	if err != nil {
		t.Fatalf("marshal prompt runner adapter result quarantine report: %v", err)
	}
	body := string(data)
	for _, forbidden := range []string{"demo-secret", "sk-testsecret", `"prompt"`, `"message"`, `"rawInput"`, `"rawOutput"`, `"toolOutput"`, `"content"`, `"cost"`} {
		if strings.Contains(body, forbidden) {
			t.Fatalf("prompt runner adapter result quarantine report leaked forbidden field/value %q: %s", forbidden, body)
		}
	}
	for name, request := range map[string]ACPPromptRunnerAdapterResultQuarantineRequest{
		"max turn requests": {
			ACPPromptRunnerAdapterInvocationQuarantineRequest: ACPPromptRunnerAdapterInvocationQuarantineRequest{
				ACPPromptRunnerAdapterWiringProofRequest: ACPPromptRunnerAdapterWiringProofRequest{
					ACPPromptRunnerControlledActivationEntryRequest: ACPPromptRunnerControlledActivationEntryRequest{
						ACPPromptRunnerOperatorEnablementChecklistRequest: ACPPromptRunnerOperatorEnablementChecklistRequest{
							ACPPromptRunnerRealRunActivationRehearsalGateRequest: ACPPromptRunnerRealRunActivationRehearsalGateRequest{
								ACPPromptRunnerRealRunReadinessReviewRequest: ACPPromptRunnerRealRunReadinessReviewRequest{MaxTurnRequests: -1},
							},
						},
					},
				},
			},
		},
		"tool call budget": {
			ACPPromptRunnerAdapterInvocationQuarantineRequest: ACPPromptRunnerAdapterInvocationQuarantineRequest{
				ACPPromptRunnerAdapterWiringProofRequest: ACPPromptRunnerAdapterWiringProofRequest{
					ACPPromptRunnerControlledActivationEntryRequest: ACPPromptRunnerControlledActivationEntryRequest{
						ACPPromptRunnerOperatorEnablementChecklistRequest: ACPPromptRunnerOperatorEnablementChecklistRequest{
							ACPPromptRunnerRealRunActivationRehearsalGateRequest: ACPPromptRunnerRealRunActivationRehearsalGateRequest{
								ACPPromptRunnerRealRunReadinessReviewRequest: ACPPromptRunnerRealRunReadinessReviewRequest{ToolCallBudget: -1},
							},
						},
					},
				},
			},
		},
		"event count": {
			ACPPromptRunnerAdapterInvocationQuarantineRequest: ACPPromptRunnerAdapterInvocationQuarantineRequest{
				ACPPromptRunnerAdapterWiringProofRequest: ACPPromptRunnerAdapterWiringProofRequest{
					ACPPromptRunnerControlledActivationEntryRequest: ACPPromptRunnerControlledActivationEntryRequest{
						ACPPromptRunnerOperatorEnablementChecklistRequest: ACPPromptRunnerOperatorEnablementChecklistRequest{
							ACPPromptRunnerRealRunActivationRehearsalGateRequest: ACPPromptRunnerRealRunActivationRehearsalGateRequest{
								ACPPromptRunnerRealRunReadinessReviewRequest: ACPPromptRunnerRealRunReadinessReviewRequest{EventCount: -1},
							},
						},
					},
				},
			},
		},
		"pending update count": {
			ACPPromptRunnerAdapterInvocationQuarantineRequest: ACPPromptRunnerAdapterInvocationQuarantineRequest{
				ACPPromptRunnerAdapterWiringProofRequest: ACPPromptRunnerAdapterWiringProofRequest{
					ACPPromptRunnerControlledActivationEntryRequest: ACPPromptRunnerControlledActivationEntryRequest{
						ACPPromptRunnerOperatorEnablementChecklistRequest: ACPPromptRunnerOperatorEnablementChecklistRequest{
							ACPPromptRunnerRealRunActivationRehearsalGateRequest: ACPPromptRunnerRealRunActivationRehearsalGateRequest{
								ACPPromptRunnerRealRunReadinessReviewRequest: ACPPromptRunnerRealRunReadinessReviewRequest{PendingUpdateCount: -1},
							},
						},
					},
				},
			},
		},
		"pending permission request count": {
			ACPPromptRunnerAdapterInvocationQuarantineRequest: ACPPromptRunnerAdapterInvocationQuarantineRequest{
				ACPPromptRunnerAdapterWiringProofRequest: ACPPromptRunnerAdapterWiringProofRequest{
					ACPPromptRunnerControlledActivationEntryRequest: ACPPromptRunnerControlledActivationEntryRequest{
						ACPPromptRunnerOperatorEnablementChecklistRequest: ACPPromptRunnerOperatorEnablementChecklistRequest{
							ACPPromptRunnerRealRunActivationRehearsalGateRequest: ACPPromptRunnerRealRunActivationRehearsalGateRequest{
								ACPPromptRunnerRealRunReadinessReviewRequest: ACPPromptRunnerRealRunReadinessReviewRequest{PendingPermissionRequestCount: -1},
							},
						},
					},
				},
			},
		},
	} {
		if _, err := NewACPPromptRunnerAdapterResultQuarantine().Evaluate(request); err == nil {
			t.Fatalf("expected negative %s error", name)
		}
	}

	srv := NewServer("test")
	sessionID := createSessionForTest(t, srv)
	if _, err := srv.NewPromptRunnerAdapterResultQuarantineReport(ACPPromptRunnerAdapterResultQuarantineRequest{
		ACPPromptRunnerAdapterInvocationQuarantineRequest: ACPPromptRunnerAdapterInvocationQuarantineRequest{
			ACPPromptRunnerAdapterWiringProofRequest: ACPPromptRunnerAdapterWiringProofRequest{
				ACPPromptRunnerControlledActivationEntryRequest: ACPPromptRunnerControlledActivationEntryRequest{
					ACPPromptRunnerOperatorEnablementChecklistRequest: ACPPromptRunnerOperatorEnablementChecklistRequest{
						ACPPromptRunnerRealRunActivationRehearsalGateRequest: ACPPromptRunnerRealRunActivationRehearsalGateRequest{
							ACPPromptRunnerRealRunReadinessReviewRequest: ACPPromptRunnerRealRunReadinessReviewRequest{SessionID: "missing-session"},
						},
					},
				},
			},
		},
	}); err == nil {
		t.Fatal("expected unknown session error")
	}
	if _, err := srv.NewPromptRunnerAdapterResultQuarantineReport(ACPPromptRunnerAdapterResultQuarantineRequest{
		ACPPromptRunnerAdapterInvocationQuarantineRequest: ACPPromptRunnerAdapterInvocationQuarantineRequest{
			ACPPromptRunnerAdapterWiringProofRequest: ACPPromptRunnerAdapterWiringProofRequest{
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
	report, err = srv.NewPromptRunnerAdapterResultQuarantineReport(ACPPromptRunnerAdapterResultQuarantineRequest{
		ACPPromptRunnerAdapterInvocationQuarantineRequest: ACPPromptRunnerAdapterInvocationQuarantineRequest{
			ACPPromptRunnerAdapterWiringProofRequest: ACPPromptRunnerAdapterWiringProofRequest{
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
			},
		},
	})
	if err != nil {
		t.Fatalf("NewPromptRunnerAdapterResultQuarantineReport: %v", err)
	}
	if !report.PromptRunnerAdapterResultQuarantineSkeleton ||
		report.SessionID != sessionID ||
		report.AdapterRunID != run.ID ||
		report.PromptRunnerAdapterResultQuarantineBlockedReasonCount != 7 ||
		report.PromptRunnerAdapterResultQuarantineCheckCount != 36 ||
		report.PromptRunnerAdapterResultQuarantineCallsAdapter ||
		report.PromptRunnerAdapterResultQuarantineConsumesAdapterResult ||
		report.PromptRunnerAdapterResultQuarantineStartsRunner ||
		report.PromptRunnerAdapterResultQuarantinePassesControl ||
		report.PromptRunnerAdapterResultQuarantineFlushesPendingResponse ||
		report.EmitsPromptRunnerAdapterResultQuarantineContent ||
		report.StoresPromptRunnerAdapterResultQuarantinePayload {
		t.Fatalf("unexpected server prompt runner adapter result quarantine report: %#v", report)
	}
}

func TestACPPromptRunnerResponseDispatchQuarantineReportsBlockedChecks(t *testing.T) {
	report, err := NewACPPromptRunnerResponseDispatchQuarantine().Evaluate(ACPPromptRunnerResponseDispatchQuarantineRequest{
		ACPPromptRunnerAdapterResultQuarantineRequest: ACPPromptRunnerAdapterResultQuarantineRequest{
			ACPPromptRunnerAdapterInvocationQuarantineRequest: ACPPromptRunnerAdapterInvocationQuarantineRequest{
				ACPPromptRunnerAdapterWiringProofRequest: ACPPromptRunnerAdapterWiringProofRequest{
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
				},
			},
		},
	})
	if err != nil {
		t.Fatalf("Evaluate prompt runner response dispatch quarantine: %v", err)
	}
	if report.Mode != "non_executing_prompt_runner_response_dispatch_quarantine" ||
		report.SessionID != "session-1" ||
		report.AdapterRunID != "run-1" ||
		report.Source != MethodSessionPrompt ||
		report.StopReason != StopReasonRefusal ||
		report.Readiness != "response_dispatch_quarantine_blocked" ||
		!report.Ready ||
		report.SafeSummary != "prompt runner response dispatch quarantine fixture blocked" ||
		len(report.BlockedReasons) != 7 ||
		len(report.ResponseDispatchQuarantineChecks) != 37 ||
		report.AdapterResultQuarantineReadiness != "adapter_result_quarantine_blocked" ||
		report.AdapterResultQuarantineBlockedReasonCount != 7 ||
		report.AdapterResultQuarantineCheckCount != 36 ||
		report.KillSwitchState != "engaged" ||
		!report.KillSwitchEngaged ||
		report.RunnerResponseDispatchQuarantineSwitchEnabled ||
		report.RunnerResponseDispatchQuarantinePolicyReady ||
		report.RunnerResponseDispatchEnvelopeReady ||
		report.RunnerClientResponseQuarantineReady ||
		report.RunnerCompletionHandoffReady ||
		report.RunnerResponseDispatchRedactionReady ||
		!report.RemoteEndpointClosed ||
		report.MaxTurnRequests != 8 ||
		report.ToolCallBudget != 5 ||
		report.EventCount != 2 ||
		report.PendingUpdateCount != 1 ||
		report.PendingPermissionRequestCount != 0 ||
		report.PromptRunnerResponseDispatchQuarantineMode != "non_executing_prompt_runner_response_dispatch_quarantine" ||
		report.PromptRunnerResponseDispatchQuarantineReady ||
		!report.PromptRunnerResponseDispatchQuarantineSkeleton ||
		report.PromptRunnerResponseDispatchQuarantineAllowed ||
		report.PromptRunnerResponseDispatchQuarantineMethodCallable ||
		!report.PromptRunnerResponseDispatchQuarantineEvaluatesAdapterResult ||
		report.PromptRunnerResponseDispatchQuarantineAdapterResultReady ||
		report.PromptRunnerResponseDispatchQuarantineSwitchEnabled ||
		report.PromptRunnerResponseDispatchQuarantineKillSwitchDisengaged ||
		report.PromptRunnerResponseDispatchQuarantinePolicyReady ||
		report.PromptRunnerResponseDispatchQuarantineEnvelopeReady ||
		report.PromptRunnerResponseDispatchQuarantineClientResponseReady ||
		report.PromptRunnerResponseDispatchQuarantineCompletionHandoffReady ||
		report.PromptRunnerResponseDispatchQuarantineRedactionReady ||
		!report.PromptRunnerResponseDispatchQuarantineRemoteEndpointClosed ||
		!report.PromptRunnerResponseDispatchQuarantineNoStorePolicyReady ||
		report.PromptRunnerResponseDispatchQuarantineBlockedReasonCount != 7 ||
		report.PromptRunnerResponseDispatchQuarantineCheckCount != 37 ||
		report.PromptRunnerResponseDispatchQuarantineSummaryCount != 1 ||
		report.PromptRunnerResponseDispatchQuarantineCallsAdapter ||
		report.PromptRunnerResponseDispatchQuarantineConsumesAdapterResult ||
		report.PromptRunnerResponseDispatchQuarantineStartsRunner ||
		report.PromptRunnerResponseDispatchQuarantinePassesControl ||
		report.PromptRunnerResponseDispatchQuarantineCallsModelRunner ||
		report.PromptRunnerResponseDispatchQuarantineCallsToolRunner ||
		report.PromptRunnerResponseDispatchQuarantineStartsModelRunner ||
		report.PromptRunnerResponseDispatchQuarantineStartsToolRunner ||
		report.PromptRunnerResponseDispatchQuarantineFlushesPendingResponse ||
		report.PromptRunnerResponseDispatchQuarantineCompletesPrompt ||
		report.PromptRunnerResponseDispatchQuarantineDispatchesClientResponse ||
		report.EmitsPromptRunnerResponseDispatchQuarantineContent ||
		report.StoresPromptRunnerResponseDispatchQuarantinePayload ||
		report.CallsAdapter ||
		report.ConsumesAdapterResult ||
		report.CallsModelRunner ||
		report.CallsToolRunner ||
		report.StartsModelRunner ||
		report.StartsToolRunner ||
		report.ModelExecutionStartEnabled ||
		report.ToolExecutionStartEnabled ||
		!report.Redacted {
		t.Fatalf("unexpected prompt runner response dispatch quarantine report: %#v", report)
	}
	for index, expected := range []struct {
		condition     string
		requiredState string
		actualState   string
		ready         bool
		reason        string
	}{
		{"adapter_result_quarantine", "ready", "not_ready", false, "prompt_runner_response_dispatch_quarantine_adapter_result_not_ready"},
		{"runner_response_dispatch_quarantine_switch", "enabled", "disabled", false, "prompt_runner_response_dispatch_quarantine_switch_disabled"},
		{"runner_response_dispatch_quarantine_policy", "ready", "not_ready", false, "prompt_runner_response_dispatch_quarantine_policy_not_ready"},
	} {
		check := report.ResponseDispatchQuarantineChecks[index]
		if check.Condition != expected.condition ||
			check.RequiredState != expected.requiredState ||
			check.ActualState != expected.actualState ||
			check.Ready != expected.ready ||
			!check.BlocksResponseDispatch ||
			check.BlockedReason != expected.reason {
			t.Fatalf("unexpected prompt runner response dispatch quarantine check %d: %#v", index, check)
		}
	}
	blockedReasons := strings.Join(report.BlockedReasons, ",")
	for _, reason := range []string{
		"prompt_runner_response_dispatch_quarantine_adapter_result_not_ready",
		"prompt_runner_response_dispatch_quarantine_switch_disabled",
		"prompt_runner_response_dispatch_quarantine_policy_not_ready",
		"prompt_runner_response_dispatch_quarantine_envelope_not_ready",
		"prompt_runner_response_dispatch_quarantine_client_response_not_ready",
		"prompt_runner_response_dispatch_quarantine_completion_handoff_not_ready",
		"prompt_runner_response_dispatch_quarantine_redaction_not_ready",
	} {
		if !strings.Contains(blockedReasons, reason) {
			t.Fatalf("prompt runner response dispatch quarantine missing blocked reason %q: %#v", reason, report.BlockedReasons)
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
		report.StoresPromptRunnerAdapterInvocationQuarantinePayload ||
		report.StoresPromptRunnerAdapterResultQuarantinePayload ||
		report.StoresPromptRunnerResponseDispatchQuarantinePayload ||
		report.StoresToolOutput || report.StoresRawInput || report.StoresRawOutput ||
		report.StoresUsageCost || report.StoresDiffContent || report.StoresFileContent ||
		report.StoresStdoutStderr {
		t.Fatalf("prompt runner response dispatch quarantine report must stay non-executing and non-storing: %#v", report)
	}

	readyRequest := newReadyPromptRunnerResponseDispatchQuarantineRequest()
	readyReport, err := NewACPPromptRunnerResponseDispatchQuarantine().Evaluate(readyRequest)
	if err != nil {
		t.Fatalf("Evaluate prompt runner response dispatch quarantine ready case: %v", err)
	}
	if readyReport.Readiness != "response_dispatch_quarantine_ready" ||
		readyReport.SafeSummary != "prompt runner response dispatch quarantine fixture ready" ||
		len(readyReport.BlockedReasons) != 0 ||
		readyReport.AdapterResultQuarantineReadiness != "adapter_result_quarantine_ready" ||
		readyReport.AdapterResultQuarantineBlockedReasonCount != 0 ||
		!readyReport.PromptRunnerResponseDispatchQuarantineReady ||
		!readyReport.PromptRunnerResponseDispatchQuarantineAllowed ||
		readyReport.PromptRunnerResponseDispatchQuarantineMethodCallable ||
		!readyReport.PromptRunnerResponseDispatchQuarantineAdapterResultReady ||
		!readyReport.PromptRunnerResponseDispatchQuarantineSwitchEnabled ||
		!readyReport.PromptRunnerResponseDispatchQuarantineKillSwitchDisengaged ||
		!readyReport.PromptRunnerResponseDispatchQuarantinePolicyReady ||
		!readyReport.PromptRunnerResponseDispatchQuarantineEnvelopeReady ||
		!readyReport.PromptRunnerResponseDispatchQuarantineClientResponseReady ||
		!readyReport.PromptRunnerResponseDispatchQuarantineCompletionHandoffReady ||
		!readyReport.PromptRunnerResponseDispatchQuarantineRedactionReady ||
		!readyReport.PromptRunnerResponseDispatchQuarantineRemoteEndpointClosed ||
		!readyReport.PromptRunnerResponseDispatchQuarantineNoStorePolicyReady ||
		readyReport.PromptRunnerResponseDispatchQuarantineCallsAdapter ||
		readyReport.PromptRunnerResponseDispatchQuarantineConsumesAdapterResult ||
		readyReport.PromptRunnerResponseDispatchQuarantineStartsRunner ||
		readyReport.PromptRunnerResponseDispatchQuarantinePassesControl ||
		readyReport.PromptRunnerResponseDispatchQuarantineFlushesPendingResponse ||
		readyReport.PromptRunnerResponseDispatchQuarantineCompletesPrompt ||
		readyReport.PromptRunnerResponseDispatchQuarantineDispatchesClientResponse ||
		readyReport.EmitsPromptRunnerResponseDispatchQuarantineContent ||
		readyReport.StoresPromptRunnerResponseDispatchQuarantinePayload {
		t.Fatalf("unexpected ready prompt runner response dispatch quarantine report: %#v", readyReport)
	}
	blockedRequest := readyRequest
	blockedRequest.RunnerResponseDispatchQuarantinePolicyReady = false
	blockedRequest.ModelRunnerStartEnabled = true
	blockedRequest.RunnerResponseDispatchQuarantinePayloadStorageEnabled = true
	blockedReport, err := NewACPPromptRunnerResponseDispatchQuarantine().Evaluate(blockedRequest)
	if err != nil {
		t.Fatalf("Evaluate prompt runner response dispatch quarantine blocked case: %v", err)
	}
	blockedReasons = strings.Join(blockedReport.BlockedReasons, ",")
	if len(blockedReport.BlockedReasons) != 5 ||
		!strings.Contains(blockedReasons, "prompt_runner_response_dispatch_quarantine_adapter_result_not_ready") ||
		!strings.Contains(blockedReasons, "prompt_runner_response_dispatch_quarantine_policy_not_ready") ||
		!strings.Contains(blockedReasons, "prompt_runner_response_dispatch_quarantine_no_store_policy_not_ready") ||
		!strings.Contains(blockedReasons, "prompt_runner_response_dispatch_quarantine_model_runner_start_enabled") ||
		!strings.Contains(blockedReasons, "prompt_runner_response_dispatch_quarantine_payload_storage_enabled") ||
		blockedReport.PromptRunnerResponseDispatchQuarantineAllowed ||
		blockedReport.PromptRunnerResponseDispatchQuarantineCallsAdapter ||
		blockedReport.PromptRunnerResponseDispatchQuarantineConsumesAdapterResult ||
		blockedReport.PromptRunnerResponseDispatchQuarantineStartsRunner ||
		blockedReport.PromptRunnerResponseDispatchQuarantineCallsModelRunner ||
		blockedReport.StoresPromptRunnerResponseDispatchQuarantinePayload {
		t.Fatalf("unexpected blocked prompt runner response dispatch quarantine report: %#v", blockedReport)
	}

	data, err := json.Marshal(report)
	if err != nil {
		t.Fatalf("marshal prompt runner response dispatch quarantine report: %v", err)
	}
	body := string(data)
	for _, forbidden := range []string{"demo-secret", "sk-testsecret", `"prompt"`, `"message"`, `"rawInput"`, `"rawOutput"`, `"toolOutput"`, `"content"`, `"cost"`} {
		if strings.Contains(body, forbidden) {
			t.Fatalf("prompt runner response dispatch quarantine report leaked forbidden field/value %q: %s", forbidden, body)
		}
	}
	for name, mutate := range map[string]func(*ACPPromptRunnerResponseDispatchQuarantineRequest){
		"max turn requests": func(request *ACPPromptRunnerResponseDispatchQuarantineRequest) {
			request.MaxTurnRequests = -1
		},
		"tool call budget": func(request *ACPPromptRunnerResponseDispatchQuarantineRequest) {
			request.ToolCallBudget = -1
		},
		"event count": func(request *ACPPromptRunnerResponseDispatchQuarantineRequest) {
			request.EventCount = -1
		},
		"pending update count": func(request *ACPPromptRunnerResponseDispatchQuarantineRequest) {
			request.PendingUpdateCount = -1
		},
		"pending permission request count": func(request *ACPPromptRunnerResponseDispatchQuarantineRequest) {
			request.PendingPermissionRequestCount = -1
		},
	} {
		request := ACPPromptRunnerResponseDispatchQuarantineRequest{}
		mutate(&request)
		if _, err := NewACPPromptRunnerResponseDispatchQuarantine().Evaluate(request); err == nil {
			t.Fatalf("expected negative %s error", name)
		}
	}

	srv := NewServer("test")
	sessionID := createSessionForTest(t, srv)
	if _, err := srv.NewPromptRunnerResponseDispatchQuarantineReport(newResponseDispatchQuarantineRequestForSession("missing-session", "")); err == nil {
		t.Fatal("expected unknown session error")
	}
	if _, err := srv.NewPromptRunnerResponseDispatchQuarantineReport(newResponseDispatchQuarantineRequestForSession(sessionID, "missing-run")); err == nil {
		t.Fatal("expected adapter run mismatch error")
	}
	run, err := srv.beginPromptRun(sessionID, json.RawMessage(`"prompt-1"`))
	if err != nil {
		t.Fatalf("beginPromptRun: %v", err)
	}
	defer func() {
		_, _, _ = srv.finishPromptRun(sessionID, run.ID, StopReasonRefusal, "prompt_run_registry_non_executing_skeleton")
	}()
	report, err = srv.NewPromptRunnerResponseDispatchQuarantineReport(newResponseDispatchQuarantineRequestForSession(sessionID, run.ID))
	if err != nil {
		t.Fatalf("NewPromptRunnerResponseDispatchQuarantineReport: %v", err)
	}
	if !report.PromptRunnerResponseDispatchQuarantineSkeleton ||
		report.SessionID != sessionID ||
		report.AdapterRunID != run.ID ||
		report.PromptRunnerResponseDispatchQuarantineBlockedReasonCount != 7 ||
		report.PromptRunnerResponseDispatchQuarantineCheckCount != 37 ||
		report.PromptRunnerResponseDispatchQuarantineCallsAdapter ||
		report.PromptRunnerResponseDispatchQuarantineConsumesAdapterResult ||
		report.PromptRunnerResponseDispatchQuarantineStartsRunner ||
		report.PromptRunnerResponseDispatchQuarantinePassesControl ||
		report.PromptRunnerResponseDispatchQuarantineFlushesPendingResponse ||
		report.EmitsPromptRunnerResponseDispatchQuarantineContent ||
		report.StoresPromptRunnerResponseDispatchQuarantinePayload {
		t.Fatalf("unexpected server prompt runner response dispatch quarantine report: %#v", report)
	}
}
