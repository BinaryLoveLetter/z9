package acp

import (
	"errors"
	"os"
	"strings"
)

const defaultPromptRunnerActivationKillSwitchEnvVar = "ALARIC_ACP_PROMPT_RUNNER_KILL_SWITCH"

type ACPPromptRunnerActivationKillSwitchBindingRequest struct {
	SessionID                     string
	AdapterRunID                  string
	Source                        string
	StopReason                    string
	KillSwitchConfigState         string
	KillSwitchEnvVarName          string
	MaxTurnRequests               int
	ToolCallBudget                int
	EventCount                    int
	PendingUpdateCount            int
	PendingPermissionRequestCount int
}

type ACPPromptRunnerActivationKillSwitchBindingReport struct {
	Mode                                                      string   `json:"mode"`
	SessionID                                                 string   `json:"sessionId,omitempty"`
	AdapterRunID                                              string   `json:"adapterRunId,omitempty"`
	Source                                                    string   `json:"source"`
	StopReason                                                string   `json:"stopReason"`
	Readiness                                                 string   `json:"readiness"`
	Ready                                                     bool     `json:"ready"`
	SafeSummary                                               string   `json:"safeSummary"`
	BlockedReasons                                            []string `json:"blockedReasons"`
	KillSwitchState                                           string   `json:"killSwitchState"`
	KillSwitchStateSource                                     string   `json:"killSwitchStateSource"`
	KillSwitchEnvVarName                                      string   `json:"killSwitchEnvVarName"`
	KillSwitchEnvVarPresent                                   bool     `json:"killSwitchEnvVarPresent"`
	KillSwitchConfigStateBound                                bool     `json:"killSwitchConfigStateBound"`
	KillSwitchEnvStateBound                                   bool     `json:"killSwitchEnvStateBound"`
	KillSwitchDefaultEngaged                                  bool     `json:"killSwitchDefaultEngaged"`
	KillSwitchEngaged                                         bool     `json:"killSwitchEngaged"`
	KillSwitchBindingReadOnly                                 bool     `json:"killSwitchBindingReadOnly"`
	MaxTurnRequests                                           int      `json:"maxTurnRequests"`
	ToolCallBudget                                            int      `json:"toolCallBudget"`
	EventCount                                                int      `json:"eventCount"`
	PendingUpdateCount                                        int      `json:"pendingUpdateCount"`
	PendingPermissionRequestCount                             int      `json:"pendingPermissionRequestCount"`
	PromptRunnerActivationKillSwitchBindingReady              bool     `json:"promptRunnerActivationKillSwitchBindingReady"`
	PromptRunnerActivationKillSwitchBindingSkeleton           bool     `json:"promptRunnerActivationKillSwitchBindingSkeleton"`
	PromptRunnerActivationKillSwitchStateBound                bool     `json:"promptRunnerActivationKillSwitchStateBound"`
	PromptRunnerActivationKillSwitchConfigProbeReady          bool     `json:"promptRunnerActivationKillSwitchConfigProbeReady"`
	PromptRunnerActivationKillSwitchEnvProbeReady             bool     `json:"promptRunnerActivationKillSwitchEnvProbeReady"`
	PromptRunnerActivationKillSwitchConfigStateBound          bool     `json:"promptRunnerActivationKillSwitchConfigStateBound"`
	PromptRunnerActivationKillSwitchEnvStateBound             bool     `json:"promptRunnerActivationKillSwitchEnvStateBound"`
	PromptRunnerActivationKillSwitchDefaultEngaged            bool     `json:"promptRunnerActivationKillSwitchDefaultEngaged"`
	PromptRunnerActivationKillSwitchEngaged                   bool     `json:"promptRunnerActivationKillSwitchEngaged"`
	PromptRunnerActivationKillSwitchEnvVarPresent             bool     `json:"promptRunnerActivationKillSwitchEnvVarPresent"`
	PromptRunnerActivationKillSwitchBindingReadOnly           bool     `json:"promptRunnerActivationKillSwitchBindingReadOnly"`
	PromptRunnerActivationKillSwitchBindingBlockedReasonCount int      `json:"promptRunnerActivationKillSwitchBindingBlockedReasonCount"`
	PromptRunnerActivationKillSwitchBindingSummaryCount       int      `json:"promptRunnerActivationKillSwitchBindingSummaryCount"`
	PromptRunnerActivationKillSwitchBindingReadsConfig        bool     `json:"promptRunnerActivationKillSwitchBindingReadsConfig"`
	PromptRunnerActivationKillSwitchBindingReadsEnv           bool     `json:"promptRunnerActivationKillSwitchBindingReadsEnv"`
	PromptRunnerActivationKillSwitchBindingWritesConfig       bool     `json:"promptRunnerActivationKillSwitchBindingWritesConfig"`
	PromptRunnerActivationKillSwitchBindingStartsRunner       bool     `json:"promptRunnerActivationKillSwitchBindingStartsRunner"`
	EmitsPromptRunnerActivationKillSwitchBindingContent       bool     `json:"emitsPromptRunnerActivationKillSwitchBindingContent"`
	CallsModelRunner                                          bool     `json:"callsModelRunner"`
	CallsToolRunner                                           bool     `json:"callsToolRunner"`
	StartsModelRunner                                         bool     `json:"startsModelRunner"`
	StartsToolRunner                                          bool     `json:"startsToolRunner"`
	ModelExecutionStartEnabled                                bool     `json:"modelExecutionStartEnabled"`
	ToolExecutionStartEnabled                                 bool     `json:"toolExecutionStartEnabled"`
	Redacted                                                  bool     `json:"redacted"`
	ExecutesPrompt                                            bool     `json:"executesPrompt"`
	ExecutesTools                                             bool     `json:"executesTools"`
	WritesFiles                                               bool     `json:"writesFiles"`
	StoresPromptContent                                       bool     `json:"storesPromptContent"`
	StoresMessageBody                                         bool     `json:"storesMessageBody"`
	StoresEventData                                           bool     `json:"storesEventData"`
	StoresAuditInput                                          bool     `json:"storesAuditInput"`
	StoresRunnerInput                                         bool     `json:"storesRunnerInput"`
	StoresModelInput                                          bool     `json:"storesModelInput"`
	StoresToolInput                                           bool     `json:"storesToolInput"`
	StoresExecutionHandoffPayload                             bool     `json:"storesExecutionHandoffPayload"`
	StoresExecutionBudget                                     bool     `json:"storesExecutionBudget"`
	StoresRunnerEventPayload                                  bool     `json:"storesRunnerEventPayload"`
	StoresModelRunnerEventPayload                             bool     `json:"storesModelRunnerEventPayload"`
	StoresToolRunnerEventPayload                              bool     `json:"storesToolRunnerEventPayload"`
	StoresStopReasonPayload                                   bool     `json:"storesStopReasonPayload"`
	StoresFinalResponsePayload                                bool     `json:"storesFinalResponsePayload"`
	StoresRunnerExecutionPayload                              bool     `json:"storesRunnerExecutionPayload"`
	StoresPromptRunnerActivationPayload                       bool     `json:"storesPromptRunnerActivationPayload"`
	StoresPromptRunnerActivationAuditPayload                  bool     `json:"storesPromptRunnerActivationAuditPayload"`
	StoresPromptRunnerActivationKillSwitchBindingPayload      bool     `json:"storesPromptRunnerActivationKillSwitchBindingPayload"`
	StoresToolOutput                                          bool     `json:"storesToolOutput"`
	StoresRawInput                                            bool     `json:"storesRawInput"`
	StoresRawOutput                                           bool     `json:"storesRawOutput"`
	StoresUsageCost                                           bool     `json:"storesUsageCost"`
	StoresDiffContent                                         bool     `json:"storesDiffContent"`
	StoresFileContent                                         bool     `json:"storesFileContent"`
	StoresStdoutStderr                                        bool     `json:"storesStdoutStderr"`
}

type ACPPromptRunnerActivationKillSwitchBinding struct{}

type acpActivationKillSwitchSnapshot struct {
	state            string
	source           string
	envVarName       string
	envVarPresent    bool
	configBound      bool
	envBound         bool
	defaultEngaged   bool
	engaged          bool
	bindingReadOnly  bool
	readsConfig      bool
	readsEnvironment bool
}

func NewACPPromptRunnerActivationKillSwitchBinding() ACPPromptRunnerActivationKillSwitchBinding {
	return ACPPromptRunnerActivationKillSwitchBinding{}
}

func newACPActivationKillSwitchSnapshot(configState string, envVarName string) acpActivationKillSwitchSnapshot {
	envVarName = strings.TrimSpace(envVarName)
	if envVarName == "" {
		envVarName = defaultPromptRunnerActivationKillSwitchEnvVar
	}
	envValue, envPresent := os.LookupEnv(envVarName)
	envState, envBound := normalizeACPActivationKillSwitchState(envValue)
	configState, configBound := normalizeACPActivationKillSwitchState(configState)
	snapshot := acpActivationKillSwitchSnapshot{
		state:            "engaged",
		source:           "default",
		envVarName:       envVarName,
		envVarPresent:    envPresent,
		configBound:      configBound,
		envBound:         envBound,
		defaultEngaged:   true,
		engaged:          true,
		bindingReadOnly:  true,
		readsConfig:      true,
		readsEnvironment: true,
	}
	switch {
	case configBound:
		snapshot.state = configState
		snapshot.source = "config"
		snapshot.defaultEngaged = false
		snapshot.engaged = configState == "engaged"
	case envBound:
		snapshot.state = envState
		snapshot.source = "environment"
		snapshot.defaultEngaged = false
		snapshot.engaged = envState == "engaged"
	}
	return snapshot
}

func normalizeACPActivationKillSwitchState(value string) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "engaged", "on", "true", "1", "enabled", "enable":
		return "engaged", true
	case "disengaged", "off", "false", "0", "disabled", "disable":
		return "disengaged", true
	default:
		return "", false
	}
}

func (g ACPPromptRunnerActivationKillSwitchBinding) Evaluate(request ACPPromptRunnerActivationKillSwitchBindingRequest) (ACPPromptRunnerActivationKillSwitchBindingReport, error) {
	if err := validateACPNonNegativeCounts(request, "prompt runner activation kill-switch binding"); err != nil {
		return ACPPromptRunnerActivationKillSwitchBindingReport{}, err
	}
	killSwitch := newACPActivationKillSwitchSnapshot(request.KillSwitchConfigState, request.KillSwitchEnvVarName)
	blockedReasons := []string{
		"prompt_runner_activation_kill_switch_binding_read_only",
		"prompt_runner_activation_kill_switch_binding_payload_storage_disabled",
		"prompt_runner_activation_kill_switch_binding_runner_start_disabled",
	}
	return ACPPromptRunnerActivationKillSwitchBindingReport{
		Mode:                          "non_executing_prompt_runner_activation_kill_switch_binding",
		SessionID:                     sanitizeUpdateIdentifier(request.SessionID),
		AdapterRunID:                  sanitizeUpdateIdentifier(request.AdapterRunID),
		Source:                        normalizeACPReportSource(request.Source),
		StopReason:                    normalizeACPReportStopReason(request.StopReason),
		Readiness:                     "kill_switch_binding_ready",
		Ready:                         true,
		SafeSummary:                   "prompt runner activation kill-switch binding fixture ready",
		BlockedReasons:                blockedReasons,
		KillSwitchState:               killSwitch.state,
		KillSwitchStateSource:         killSwitch.source,
		KillSwitchEnvVarName:          killSwitch.envVarName,
		KillSwitchEnvVarPresent:       killSwitch.envVarPresent,
		KillSwitchConfigStateBound:    killSwitch.configBound,
		KillSwitchEnvStateBound:       killSwitch.envBound,
		KillSwitchDefaultEngaged:      killSwitch.defaultEngaged,
		KillSwitchEngaged:             killSwitch.engaged,
		KillSwitchBindingReadOnly:     killSwitch.bindingReadOnly,
		MaxTurnRequests:               request.MaxTurnRequests,
		ToolCallBudget:                request.ToolCallBudget,
		EventCount:                    request.EventCount,
		PendingUpdateCount:            request.PendingUpdateCount,
		PendingPermissionRequestCount: request.PendingPermissionRequestCount,
		PromptRunnerActivationKillSwitchBindingReady:              true,
		PromptRunnerActivationKillSwitchBindingSkeleton:           true,
		PromptRunnerActivationKillSwitchStateBound:                true,
		PromptRunnerActivationKillSwitchConfigProbeReady:          true,
		PromptRunnerActivationKillSwitchEnvProbeReady:             true,
		PromptRunnerActivationKillSwitchConfigStateBound:          killSwitch.configBound,
		PromptRunnerActivationKillSwitchEnvStateBound:             killSwitch.envBound,
		PromptRunnerActivationKillSwitchDefaultEngaged:            killSwitch.defaultEngaged,
		PromptRunnerActivationKillSwitchEngaged:                   killSwitch.engaged,
		PromptRunnerActivationKillSwitchEnvVarPresent:             killSwitch.envVarPresent,
		PromptRunnerActivationKillSwitchBindingReadOnly:           true,
		PromptRunnerActivationKillSwitchBindingBlockedReasonCount: len(blockedReasons),
		PromptRunnerActivationKillSwitchBindingSummaryCount:       1,
		PromptRunnerActivationKillSwitchBindingReadsConfig:        true,
		PromptRunnerActivationKillSwitchBindingReadsEnv:           true,
		PromptRunnerActivationKillSwitchBindingWritesConfig:       false,
		PromptRunnerActivationKillSwitchBindingStartsRunner:       false,
		EmitsPromptRunnerActivationKillSwitchBindingContent:       false,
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
	}, nil
}

func (s *Server) NewPromptRunnerActivationKillSwitchBindingReport(request ACPPromptRunnerActivationKillSwitchBindingRequest) (ACPPromptRunnerActivationKillSwitchBindingReport, error) {
	sessionID := strings.TrimSpace(request.SessionID)
	if sessionID != "" && !s.hasSession(sessionID) {
		return ACPPromptRunnerActivationKillSwitchBindingReport{}, errors.New("sessionId is unknown")
	}
	if sessionID != "" && strings.TrimSpace(request.AdapterRunID) != "" {
		s.mu.Lock()
		run, ok := s.activeRuns[sessionID]
		s.mu.Unlock()
		if !ok || run.ID != sanitizeUpdateIdentifier(request.AdapterRunID) {
			return ACPPromptRunnerActivationKillSwitchBindingReport{}, errors.New("adapterRunId does not match active prompt run")
		}
	}
	return NewACPPromptRunnerActivationKillSwitchBinding().Evaluate(request)
}
