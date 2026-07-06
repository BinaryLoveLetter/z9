package acp

import (
	"errors"
	"strings"
)

type ACPPromptRunnerActivationDryRunUnlockPolicyRequest struct {
	SessionID                     string
	AdapterRunID                  string
	Source                        string
	StopReason                    string
	KillSwitchConfigState         string
	KillSwitchEnvVarName          string
	ActivationSwitchEnabled       bool
	ModelRunnerSwitchEnabled      bool
	ToolRunnerSwitchEnabled       bool
	DryRunUnlockSwitchEnabled     bool
	RollbackSwitchEnabled         bool
	MaxTurnRequests               int
	ToolCallBudget                int
	EventCount                    int
	PendingUpdateCount            int
	PendingPermissionRequestCount int
}

type ACPPromptRunnerActivationDryRunUnlockPolicyCheck struct {
	Condition     string `json:"condition"`
	RequiredState string `json:"requiredState"`
	ActualState   string `json:"actualState"`
	Ready         bool   `json:"ready"`
	BlocksUnlock  bool   `json:"blocksUnlock"`
	BlockedReason string `json:"blockedReason,omitempty"`
}

type ACPPromptRunnerActivationDryRunUnlockPolicyReport struct {
	Mode                                                              string                                             `json:"mode"`
	SessionID                                                         string                                             `json:"sessionId,omitempty"`
	AdapterRunID                                                      string                                             `json:"adapterRunId,omitempty"`
	Source                                                            string                                             `json:"source"`
	StopReason                                                        string                                             `json:"stopReason"`
	Readiness                                                         string                                             `json:"readiness"`
	Ready                                                             bool                                               `json:"ready"`
	SafeSummary                                                       string                                             `json:"safeSummary"`
	BlockedReasons                                                    []string                                           `json:"blockedReasons"`
	PolicyChecks                                                      []ACPPromptRunnerActivationDryRunUnlockPolicyCheck `json:"policyChecks"`
	ReadinessMatrixReadiness                                          string                                             `json:"readinessMatrixReadiness"`
	KillSwitchState                                                   string                                             `json:"killSwitchState"`
	KillSwitchEngaged                                                 bool                                               `json:"killSwitchEngaged"`
	ActivationSwitchEnabled                                           bool                                               `json:"activationSwitchEnabled"`
	ModelRunnerSwitchEnabled                                          bool                                               `json:"modelRunnerSwitchEnabled"`
	ToolRunnerSwitchEnabled                                           bool                                               `json:"toolRunnerSwitchEnabled"`
	DryRunUnlockSwitchEnabled                                         bool                                               `json:"dryRunUnlockSwitchEnabled"`
	RollbackSwitchEnabled                                             bool                                               `json:"rollbackSwitchEnabled"`
	MaxTurnRequests                                                   int                                                `json:"maxTurnRequests"`
	ToolCallBudget                                                    int                                                `json:"toolCallBudget"`
	EventCount                                                        int                                                `json:"eventCount"`
	PendingUpdateCount                                                int                                                `json:"pendingUpdateCount"`
	PendingPermissionRequestCount                                     int                                                `json:"pendingPermissionRequestCount"`
	PromptRunnerActivationDryRunUnlockPolicyReady                     bool                                               `json:"promptRunnerActivationDryRunUnlockPolicyReady"`
	PromptRunnerActivationDryRunUnlockPolicySkeleton                  bool                                               `json:"promptRunnerActivationDryRunUnlockPolicySkeleton"`
	PromptRunnerActivationDryRunUnlockPolicyEvaluatesReadinessMatrix  bool                                               `json:"promptRunnerActivationDryRunUnlockPolicyEvaluatesReadinessMatrix"`
	PromptRunnerActivationDryRunUnlockPolicyEvaluatesUnlockSwitch     bool                                               `json:"promptRunnerActivationDryRunUnlockPolicyEvaluatesUnlockSwitch"`
	PromptRunnerActivationDryRunUnlockPolicyEvaluatesRollbackSwitch   bool                                               `json:"promptRunnerActivationDryRunUnlockPolicyEvaluatesRollbackSwitch"`
	PromptRunnerActivationDryRunUnlockPolicyMatrixAllowsActivation    bool                                               `json:"promptRunnerActivationDryRunUnlockPolicyMatrixAllowsActivation"`
	PromptRunnerActivationDryRunUnlockPolicyDryRunUnlockSwitchEnabled bool                                               `json:"promptRunnerActivationDryRunUnlockPolicyDryRunUnlockSwitchEnabled"`
	PromptRunnerActivationDryRunUnlockPolicyRollbackSwitchEnabled     bool                                               `json:"promptRunnerActivationDryRunUnlockPolicyRollbackSwitchEnabled"`
	PromptRunnerActivationDryRunUnlockPolicyAllowsDryRunUnlock        bool                                               `json:"promptRunnerActivationDryRunUnlockPolicyAllowsDryRunUnlock"`
	PromptRunnerActivationDryRunUnlockPolicyBlocksDryRunUnlock        bool                                               `json:"promptRunnerActivationDryRunUnlockPolicyBlocksDryRunUnlock"`
	PromptRunnerActivationDryRunUnlockPolicyBlockedReasonCount        int                                                `json:"promptRunnerActivationDryRunUnlockPolicyBlockedReasonCount"`
	PromptRunnerActivationDryRunUnlockPolicyCheckCount                int                                                `json:"promptRunnerActivationDryRunUnlockPolicyCheckCount"`
	PromptRunnerActivationDryRunUnlockPolicySummaryCount              int                                                `json:"promptRunnerActivationDryRunUnlockPolicySummaryCount"`
	PromptRunnerActivationDryRunUnlockPolicyStartsRunner              bool                                               `json:"promptRunnerActivationDryRunUnlockPolicyStartsRunner"`
	PromptRunnerActivationDryRunUnlockPolicyPassesControl             bool                                               `json:"promptRunnerActivationDryRunUnlockPolicyPassesControl"`
	EmitsPromptRunnerActivationDryRunUnlockPolicyContent              bool                                               `json:"emitsPromptRunnerActivationDryRunUnlockPolicyContent"`
	CallsModelRunner                                                  bool                                               `json:"callsModelRunner"`
	CallsToolRunner                                                   bool                                               `json:"callsToolRunner"`
	StartsModelRunner                                                 bool                                               `json:"startsModelRunner"`
	StartsToolRunner                                                  bool                                               `json:"startsToolRunner"`
	ModelExecutionStartEnabled                                        bool                                               `json:"modelExecutionStartEnabled"`
	ToolExecutionStartEnabled                                         bool                                               `json:"toolExecutionStartEnabled"`
	Redacted                                                          bool                                               `json:"redacted"`
	ExecutesPrompt                                                    bool                                               `json:"executesPrompt"`
	ExecutesTools                                                     bool                                               `json:"executesTools"`
	WritesFiles                                                       bool                                               `json:"writesFiles"`
	StoresPromptContent                                               bool                                               `json:"storesPromptContent"`
	StoresMessageBody                                                 bool                                               `json:"storesMessageBody"`
	StoresEventData                                                   bool                                               `json:"storesEventData"`
	StoresAuditInput                                                  bool                                               `json:"storesAuditInput"`
	StoresRunnerInput                                                 bool                                               `json:"storesRunnerInput"`
	StoresModelInput                                                  bool                                               `json:"storesModelInput"`
	StoresToolInput                                                   bool                                               `json:"storesToolInput"`
	StoresExecutionHandoffPayload                                     bool                                               `json:"storesExecutionHandoffPayload"`
	StoresExecutionBudget                                             bool                                               `json:"storesExecutionBudget"`
	StoresRunnerEventPayload                                          bool                                               `json:"storesRunnerEventPayload"`
	StoresModelRunnerEventPayload                                     bool                                               `json:"storesModelRunnerEventPayload"`
	StoresToolRunnerEventPayload                                      bool                                               `json:"storesToolRunnerEventPayload"`
	StoresStopReasonPayload                                           bool                                               `json:"storesStopReasonPayload"`
	StoresFinalResponsePayload                                        bool                                               `json:"storesFinalResponsePayload"`
	StoresRunnerExecutionPayload                                      bool                                               `json:"storesRunnerExecutionPayload"`
	StoresPromptRunnerActivationPayload                               bool                                               `json:"storesPromptRunnerActivationPayload"`
	StoresPromptRunnerActivationAuditPayload                          bool                                               `json:"storesPromptRunnerActivationAuditPayload"`
	StoresPromptRunnerActivationKillSwitchBindingPayload              bool                                               `json:"storesPromptRunnerActivationKillSwitchBindingPayload"`
	StoresPromptRunnerActivationReadinessMatrixPayload                bool                                               `json:"storesPromptRunnerActivationReadinessMatrixPayload"`
	StoresPromptRunnerActivationDryRunUnlockPolicyPayload             bool                                               `json:"storesPromptRunnerActivationDryRunUnlockPolicyPayload"`
	StoresToolOutput                                                  bool                                               `json:"storesToolOutput"`
	StoresRawInput                                                    bool                                               `json:"storesRawInput"`
	StoresRawOutput                                                   bool                                               `json:"storesRawOutput"`
	StoresUsageCost                                                   bool                                               `json:"storesUsageCost"`
	StoresDiffContent                                                 bool                                               `json:"storesDiffContent"`
	StoresFileContent                                                 bool                                               `json:"storesFileContent"`
	StoresStdoutStderr                                                bool                                               `json:"storesStdoutStderr"`
}

type ACPPromptRunnerActivationDryRunUnlockPolicy struct{}

func NewACPPromptRunnerActivationDryRunUnlockPolicy() ACPPromptRunnerActivationDryRunUnlockPolicy {
	return ACPPromptRunnerActivationDryRunUnlockPolicy{}
}

func (g ACPPromptRunnerActivationDryRunUnlockPolicy) Evaluate(request ACPPromptRunnerActivationDryRunUnlockPolicyRequest) (ACPPromptRunnerActivationDryRunUnlockPolicyReport, error) {
	if err := validateACPNonNegativeCounts(request, "prompt runner activation dry-run unlock policy"); err != nil {
		return ACPPromptRunnerActivationDryRunUnlockPolicyReport{}, err
	}
	matrix, err := NewACPPromptRunnerActivationReadinessMatrix().Evaluate(acpRequestAs[ACPPromptRunnerActivationReadinessMatrixRequest](request))
	if err != nil {
		return ACPPromptRunnerActivationDryRunUnlockPolicyReport{}, err
	}
	conditions := []acpGateCondition{
		acpCondition("readiness_matrix", "allows_activation", "allows_activation", "disabled", matrix.PromptRunnerActivationReadinessMatrixAllowsActivation, "prompt_runner_activation_readiness_matrix_blocked"),
		acpSwitchCondition(request, "dry_run_unlock_switch", "DryRunUnlockSwitchEnabled", "prompt_runner_activation_dry_run_unlock_switch_disabled"),
		acpSwitchCondition(request, "rollback_switch", "RollbackSwitchEnabled", "prompt_runner_activation_dry_run_rollback_switch_disabled"),
	}
	blockedReasons := []string{}
	for _, condition := range conditions {
		if !condition.Ready {
			blockedReasons = append(blockedReasons, condition.BlockedReason)
		}
	}
	allowsUnlock := len(blockedReasons) == 0
	readiness := "unlock_blocked"
	summary := "prompt runner activation dry-run unlock policy fixture blocked"
	if allowsUnlock {
		readiness = "unlock_policy_ready"
		summary = "prompt runner activation dry-run unlock policy fixture ready"
	}
	report := ACPPromptRunnerActivationDryRunUnlockPolicyReport{
		Mode:                          "non_executing_prompt_runner_activation_dry_run_unlock_policy",
		SessionID:                     sanitizeUpdateIdentifier(request.SessionID),
		AdapterRunID:                  sanitizeUpdateIdentifier(request.AdapterRunID),
		Source:                        normalizeACPReportSource(request.Source),
		StopReason:                    normalizeACPReportStopReason(request.StopReason),
		Readiness:                     readiness,
		Ready:                         true,
		SafeSummary:                   summary,
		BlockedReasons:                blockedReasons,
		ReadinessMatrixReadiness:      matrix.Readiness,
		KillSwitchState:               matrix.KillSwitchState,
		KillSwitchEngaged:             matrix.KillSwitchEngaged,
		ActivationSwitchEnabled:       request.ActivationSwitchEnabled,
		ModelRunnerSwitchEnabled:      request.ModelRunnerSwitchEnabled,
		ToolRunnerSwitchEnabled:       request.ToolRunnerSwitchEnabled,
		DryRunUnlockSwitchEnabled:     request.DryRunUnlockSwitchEnabled,
		RollbackSwitchEnabled:         request.RollbackSwitchEnabled,
		MaxTurnRequests:               request.MaxTurnRequests,
		ToolCallBudget:                request.ToolCallBudget,
		EventCount:                    request.EventCount,
		PendingUpdateCount:            request.PendingUpdateCount,
		PendingPermissionRequestCount: request.PendingPermissionRequestCount,
		PromptRunnerActivationDryRunUnlockPolicyReady:                     true,
		PromptRunnerActivationDryRunUnlockPolicySkeleton:                  true,
		PromptRunnerActivationDryRunUnlockPolicyEvaluatesReadinessMatrix:  true,
		PromptRunnerActivationDryRunUnlockPolicyEvaluatesUnlockSwitch:     true,
		PromptRunnerActivationDryRunUnlockPolicyEvaluatesRollbackSwitch:   true,
		PromptRunnerActivationDryRunUnlockPolicyMatrixAllowsActivation:    matrix.PromptRunnerActivationReadinessMatrixAllowsActivation,
		PromptRunnerActivationDryRunUnlockPolicyDryRunUnlockSwitchEnabled: request.DryRunUnlockSwitchEnabled,
		PromptRunnerActivationDryRunUnlockPolicyRollbackSwitchEnabled:     request.RollbackSwitchEnabled,
		PromptRunnerActivationDryRunUnlockPolicyAllowsDryRunUnlock:        allowsUnlock,
		PromptRunnerActivationDryRunUnlockPolicyBlocksDryRunUnlock:        !allowsUnlock,
		PromptRunnerActivationDryRunUnlockPolicyBlockedReasonCount:        len(blockedReasons),
		PromptRunnerActivationDryRunUnlockPolicyCheckCount:                len(conditions),
		PromptRunnerActivationDryRunUnlockPolicySummaryCount:              1,
		PromptRunnerActivationDryRunUnlockPolicyStartsRunner:              false,
		PromptRunnerActivationDryRunUnlockPolicyPassesControl:             false,
		EmitsPromptRunnerActivationDryRunUnlockPolicyContent:              false,
		CallsModelRunner:                         false,
		CallsToolRunner:                          false,
		StartsModelRunner:                        false,
		StartsToolRunner:                         false,
		ModelExecutionStartEnabled:               false,
		ToolExecutionStartEnabled:                false,
		Redacted:                                 true,
		ExecutesPrompt:                           false,
		ExecutesTools:                            false,
		WritesFiles:                              false,
		StoresRunnerInput:                        false,
		StoresModelInput:                         false,
		StoresToolInput:                          false,
		StoresExecutionHandoffPayload:            false,
		StoresExecutionBudget:                    false,
		StoresRunnerEventPayload:                 false,
		StoresModelRunnerEventPayload:            false,
		StoresToolRunnerEventPayload:             false,
		StoresStopReasonPayload:                  false,
		StoresFinalResponsePayload:               false,
		StoresRunnerExecutionPayload:             false,
		StoresPromptRunnerActivationPayload:      false,
		StoresPromptRunnerActivationAuditPayload: false,
		StoresPromptRunnerActivationKillSwitchBindingPayload:  false,
		StoresPromptRunnerActivationReadinessMatrixPayload:    false,
		StoresPromptRunnerActivationDryRunUnlockPolicyPayload: false,
	}
	acpSetCheckSlice(&report, "PolicyChecks", conditions, len(conditions))
	return report, nil
}

func (s *Server) NewPromptRunnerActivationDryRunUnlockPolicyReport(request ACPPromptRunnerActivationDryRunUnlockPolicyRequest) (ACPPromptRunnerActivationDryRunUnlockPolicyReport, error) {
	sessionID := strings.TrimSpace(request.SessionID)
	if sessionID != "" && !s.hasSession(sessionID) {
		return ACPPromptRunnerActivationDryRunUnlockPolicyReport{}, errors.New("sessionId is unknown")
	}
	if sessionID != "" && strings.TrimSpace(request.AdapterRunID) != "" {
		s.mu.Lock()
		run, ok := s.activeRuns[sessionID]
		s.mu.Unlock()
		if !ok || run.ID != sanitizeUpdateIdentifier(request.AdapterRunID) {
			return ACPPromptRunnerActivationDryRunUnlockPolicyReport{}, errors.New("adapterRunId does not match active prompt run")
		}
	}
	return NewACPPromptRunnerActivationDryRunUnlockPolicy().Evaluate(request)
}
