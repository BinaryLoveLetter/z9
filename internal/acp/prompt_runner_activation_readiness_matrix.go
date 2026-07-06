package acp

import (
	"errors"
	"strings"
)

type ACPPromptRunnerActivationReadinessMatrixRequest struct {
	SessionID                     string
	AdapterRunID                  string
	Source                        string
	StopReason                    string
	KillSwitchConfigState         string
	KillSwitchEnvVarName          string
	ActivationSwitchEnabled       bool
	ModelRunnerSwitchEnabled      bool
	ToolRunnerSwitchEnabled       bool
	MaxTurnRequests               int
	ToolCallBudget                int
	EventCount                    int
	PendingUpdateCount            int
	PendingPermissionRequestCount int
}

type ACPPromptRunnerActivationReadinessMatrixRow struct {
	Condition        string `json:"condition"`
	RequiredState    string `json:"requiredState"`
	ActualState      string `json:"actualState"`
	Ready            bool   `json:"ready"`
	BlocksActivation bool   `json:"blocksActivation"`
	BlockedReason    string `json:"blockedReason,omitempty"`
}

type ACPPromptRunnerActivationReadinessMatrixReport struct {
	Mode                                                      string                                        `json:"mode"`
	SessionID                                                 string                                        `json:"sessionId,omitempty"`
	AdapterRunID                                              string                                        `json:"adapterRunId,omitempty"`
	Source                                                    string                                        `json:"source"`
	StopReason                                                string                                        `json:"stopReason"`
	Readiness                                                 string                                        `json:"readiness"`
	Ready                                                     bool                                          `json:"ready"`
	SafeSummary                                               string                                        `json:"safeSummary"`
	BlockedReasons                                            []string                                      `json:"blockedReasons"`
	MatrixRows                                                []ACPPromptRunnerActivationReadinessMatrixRow `json:"matrixRows"`
	KillSwitchState                                           string                                        `json:"killSwitchState"`
	KillSwitchEngaged                                         bool                                          `json:"killSwitchEngaged"`
	ActivationSwitchEnabled                                   bool                                          `json:"activationSwitchEnabled"`
	ModelRunnerSwitchEnabled                                  bool                                          `json:"modelRunnerSwitchEnabled"`
	ToolRunnerSwitchEnabled                                   bool                                          `json:"toolRunnerSwitchEnabled"`
	MaxTurnRequests                                           int                                           `json:"maxTurnRequests"`
	ToolCallBudget                                            int                                           `json:"toolCallBudget"`
	EventCount                                                int                                           `json:"eventCount"`
	PendingUpdateCount                                        int                                           `json:"pendingUpdateCount"`
	PendingPermissionRequestCount                             int                                           `json:"pendingPermissionRequestCount"`
	PromptRunnerActivationReadinessMatrixReady                bool                                          `json:"promptRunnerActivationReadinessMatrixReady"`
	PromptRunnerActivationReadinessMatrixSkeleton             bool                                          `json:"promptRunnerActivationReadinessMatrixSkeleton"`
	PromptRunnerActivationReadinessMatrixEvaluatesKillSwitch  bool                                          `json:"promptRunnerActivationReadinessMatrixEvaluatesKillSwitch"`
	PromptRunnerActivationReadinessMatrixEvaluatesActivation  bool                                          `json:"promptRunnerActivationReadinessMatrixEvaluatesActivation"`
	PromptRunnerActivationReadinessMatrixEvaluatesModelRunner bool                                          `json:"promptRunnerActivationReadinessMatrixEvaluatesModelRunner"`
	PromptRunnerActivationReadinessMatrixEvaluatesToolRunner  bool                                          `json:"promptRunnerActivationReadinessMatrixEvaluatesToolRunner"`
	PromptRunnerActivationReadinessMatrixKillSwitchDisengaged bool                                          `json:"promptRunnerActivationReadinessMatrixKillSwitchDisengaged"`
	PromptRunnerActivationReadinessMatrixActivationGateOpen   bool                                          `json:"promptRunnerActivationReadinessMatrixActivationGateOpen"`
	PromptRunnerActivationReadinessMatrixModelRunnerEnabled   bool                                          `json:"promptRunnerActivationReadinessMatrixModelRunnerEnabled"`
	PromptRunnerActivationReadinessMatrixToolRunnerEnabled    bool                                          `json:"promptRunnerActivationReadinessMatrixToolRunnerEnabled"`
	PromptRunnerActivationReadinessMatrixAllowsActivation     bool                                          `json:"promptRunnerActivationReadinessMatrixAllowsActivation"`
	PromptRunnerActivationReadinessMatrixBlocksActivation     bool                                          `json:"promptRunnerActivationReadinessMatrixBlocksActivation"`
	PromptRunnerActivationReadinessMatrixBlockedReasonCount   int                                           `json:"promptRunnerActivationReadinessMatrixBlockedReasonCount"`
	PromptRunnerActivationReadinessMatrixRowCount             int                                           `json:"promptRunnerActivationReadinessMatrixRowCount"`
	PromptRunnerActivationReadinessMatrixSummaryCount         int                                           `json:"promptRunnerActivationReadinessMatrixSummaryCount"`
	PromptRunnerActivationReadinessMatrixStartsRunner         bool                                          `json:"promptRunnerActivationReadinessMatrixStartsRunner"`
	PromptRunnerActivationReadinessMatrixPassesControl        bool                                          `json:"promptRunnerActivationReadinessMatrixPassesControl"`
	EmitsPromptRunnerActivationReadinessMatrixContent         bool                                          `json:"emitsPromptRunnerActivationReadinessMatrixContent"`
	CallsModelRunner                                          bool                                          `json:"callsModelRunner"`
	CallsToolRunner                                           bool                                          `json:"callsToolRunner"`
	StartsModelRunner                                         bool                                          `json:"startsModelRunner"`
	StartsToolRunner                                          bool                                          `json:"startsToolRunner"`
	ModelExecutionStartEnabled                                bool                                          `json:"modelExecutionStartEnabled"`
	ToolExecutionStartEnabled                                 bool                                          `json:"toolExecutionStartEnabled"`
	Redacted                                                  bool                                          `json:"redacted"`
	ExecutesPrompt                                            bool                                          `json:"executesPrompt"`
	ExecutesTools                                             bool                                          `json:"executesTools"`
	WritesFiles                                               bool                                          `json:"writesFiles"`
	StoresPromptContent                                       bool                                          `json:"storesPromptContent"`
	StoresMessageBody                                         bool                                          `json:"storesMessageBody"`
	StoresEventData                                           bool                                          `json:"storesEventData"`
	StoresAuditInput                                          bool                                          `json:"storesAuditInput"`
	StoresRunnerInput                                         bool                                          `json:"storesRunnerInput"`
	StoresModelInput                                          bool                                          `json:"storesModelInput"`
	StoresToolInput                                           bool                                          `json:"storesToolInput"`
	StoresExecutionHandoffPayload                             bool                                          `json:"storesExecutionHandoffPayload"`
	StoresExecutionBudget                                     bool                                          `json:"storesExecutionBudget"`
	StoresRunnerEventPayload                                  bool                                          `json:"storesRunnerEventPayload"`
	StoresModelRunnerEventPayload                             bool                                          `json:"storesModelRunnerEventPayload"`
	StoresToolRunnerEventPayload                              bool                                          `json:"storesToolRunnerEventPayload"`
	StoresStopReasonPayload                                   bool                                          `json:"storesStopReasonPayload"`
	StoresFinalResponsePayload                                bool                                          `json:"storesFinalResponsePayload"`
	StoresRunnerExecutionPayload                              bool                                          `json:"storesRunnerExecutionPayload"`
	StoresPromptRunnerActivationPayload                       bool                                          `json:"storesPromptRunnerActivationPayload"`
	StoresPromptRunnerActivationAuditPayload                  bool                                          `json:"storesPromptRunnerActivationAuditPayload"`
	StoresPromptRunnerActivationKillSwitchBindingPayload      bool                                          `json:"storesPromptRunnerActivationKillSwitchBindingPayload"`
	StoresPromptRunnerActivationReadinessMatrixPayload        bool                                          `json:"storesPromptRunnerActivationReadinessMatrixPayload"`
	StoresToolOutput                                          bool                                          `json:"storesToolOutput"`
	StoresRawInput                                            bool                                          `json:"storesRawInput"`
	StoresRawOutput                                           bool                                          `json:"storesRawOutput"`
	StoresUsageCost                                           bool                                          `json:"storesUsageCost"`
	StoresDiffContent                                         bool                                          `json:"storesDiffContent"`
	StoresFileContent                                         bool                                          `json:"storesFileContent"`
	StoresStdoutStderr                                        bool                                          `json:"storesStdoutStderr"`
}

type ACPPromptRunnerActivationReadinessMatrix struct{}

func NewACPPromptRunnerActivationReadinessMatrix() ACPPromptRunnerActivationReadinessMatrix {
	return ACPPromptRunnerActivationReadinessMatrix{}
}

func (g ACPPromptRunnerActivationReadinessMatrix) Evaluate(request ACPPromptRunnerActivationReadinessMatrixRequest) (ACPPromptRunnerActivationReadinessMatrixReport, error) {
	if err := validateACPNonNegativeCounts(request, "prompt runner activation readiness matrix"); err != nil {
		return ACPPromptRunnerActivationReadinessMatrixReport{}, err
	}
	killSwitch := newACPActivationKillSwitchSnapshot(request.KillSwitchConfigState, request.KillSwitchEnvVarName)
	rows := []ACPPromptRunnerActivationReadinessMatrixRow{
		{Condition: "kill_switch", RequiredState: "disengaged", ActualState: "engaged", BlockedReason: "prompt_runner_activation_kill_switch_engaged"},
		{Condition: "activation_switch", RequiredState: "enabled", ActualState: "disabled", BlockedReason: "prompt_runner_activation_switch_disabled"},
		{Condition: "model_runner_switch", RequiredState: "enabled", ActualState: "disabled", BlockedReason: "prompt_runner_model_runner_switch_disabled"},
		{Condition: "tool_runner_switch", RequiredState: "enabled", ActualState: "disabled", BlockedReason: "prompt_runner_tool_runner_switch_disabled"},
	}
	rows[0].Ready = !killSwitch.engaged
	rows[0].BlocksActivation = killSwitch.engaged
	if rows[0].Ready {
		rows[0].ActualState = "disengaged"
		rows[0].BlockedReason = ""
	}
	switches := []bool{request.ActivationSwitchEnabled, request.ModelRunnerSwitchEnabled, request.ToolRunnerSwitchEnabled}
	for index, ready := range switches {
		row := &rows[index+1]
		row.Ready = ready
		row.BlocksActivation = !ready
		if ready {
			row.ActualState = "enabled"
			row.BlockedReason = ""
		}
	}
	blockedReasons := []string{}
	for _, row := range rows {
		if !row.Ready {
			blockedReasons = append(blockedReasons, row.BlockedReason)
		}
	}
	allowsActivation := len(blockedReasons) == 0
	readiness := "activation_matrix_blocked"
	summary := "prompt runner activation readiness matrix fixture blocked"
	if allowsActivation {
		readiness = "activation_matrix_ready"
		summary = "prompt runner activation readiness matrix fixture ready"
	}
	return ACPPromptRunnerActivationReadinessMatrixReport{
		Mode:                          "non_executing_prompt_runner_activation_readiness_matrix",
		SessionID:                     sanitizeUpdateIdentifier(request.SessionID),
		AdapterRunID:                  sanitizeUpdateIdentifier(request.AdapterRunID),
		Source:                        normalizeACPReportSource(request.Source),
		StopReason:                    normalizeACPReportStopReason(request.StopReason),
		Readiness:                     readiness,
		Ready:                         true,
		SafeSummary:                   summary,
		BlockedReasons:                blockedReasons,
		MatrixRows:                    rows,
		KillSwitchState:               killSwitch.state,
		KillSwitchEngaged:             killSwitch.engaged,
		ActivationSwitchEnabled:       request.ActivationSwitchEnabled,
		ModelRunnerSwitchEnabled:      request.ModelRunnerSwitchEnabled,
		ToolRunnerSwitchEnabled:       request.ToolRunnerSwitchEnabled,
		MaxTurnRequests:               request.MaxTurnRequests,
		ToolCallBudget:                request.ToolCallBudget,
		EventCount:                    request.EventCount,
		PendingUpdateCount:            request.PendingUpdateCount,
		PendingPermissionRequestCount: request.PendingPermissionRequestCount,
		PromptRunnerActivationReadinessMatrixReady:                true,
		PromptRunnerActivationReadinessMatrixSkeleton:             true,
		PromptRunnerActivationReadinessMatrixEvaluatesKillSwitch:  true,
		PromptRunnerActivationReadinessMatrixEvaluatesActivation:  true,
		PromptRunnerActivationReadinessMatrixEvaluatesModelRunner: true,
		PromptRunnerActivationReadinessMatrixEvaluatesToolRunner:  true,
		PromptRunnerActivationReadinessMatrixKillSwitchDisengaged: !killSwitch.engaged,
		PromptRunnerActivationReadinessMatrixActivationGateOpen:   request.ActivationSwitchEnabled,
		PromptRunnerActivationReadinessMatrixModelRunnerEnabled:   request.ModelRunnerSwitchEnabled,
		PromptRunnerActivationReadinessMatrixToolRunnerEnabled:    request.ToolRunnerSwitchEnabled,
		PromptRunnerActivationReadinessMatrixAllowsActivation:     allowsActivation,
		PromptRunnerActivationReadinessMatrixBlocksActivation:     !allowsActivation,
		PromptRunnerActivationReadinessMatrixBlockedReasonCount:   len(blockedReasons),
		PromptRunnerActivationReadinessMatrixRowCount:             len(rows),
		PromptRunnerActivationReadinessMatrixSummaryCount:         1,
		PromptRunnerActivationReadinessMatrixStartsRunner:         false,
		PromptRunnerActivationReadinessMatrixPassesControl:        false,
		EmitsPromptRunnerActivationReadinessMatrixContent:         false,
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
		StoresPromptRunnerActivationKillSwitchBindingPayload: false,
		StoresPromptRunnerActivationReadinessMatrixPayload:   false,
	}, nil
}

func (s *Server) NewPromptRunnerActivationReadinessMatrixReport(request ACPPromptRunnerActivationReadinessMatrixRequest) (ACPPromptRunnerActivationReadinessMatrixReport, error) {
	sessionID := strings.TrimSpace(request.SessionID)
	if sessionID != "" && !s.hasSession(sessionID) {
		return ACPPromptRunnerActivationReadinessMatrixReport{}, errors.New("sessionId is unknown")
	}
	if sessionID != "" && strings.TrimSpace(request.AdapterRunID) != "" {
		s.mu.Lock()
		run, ok := s.activeRuns[sessionID]
		s.mu.Unlock()
		if !ok || run.ID != sanitizeUpdateIdentifier(request.AdapterRunID) {
			return ACPPromptRunnerActivationReadinessMatrixReport{}, errors.New("adapterRunId does not match active prompt run")
		}
	}
	return NewACPPromptRunnerActivationReadinessMatrix().Evaluate(request)
}
