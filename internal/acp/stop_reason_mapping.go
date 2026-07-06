package acp

import (
	"errors"
	"strings"
)

type ACPStopReasonMappingFixtureRequest struct {
	SessionID       string
	AdapterRunID    string
	Source          string
	RunnerOutcome   string
	MaxTurnRequests int
	MaxOutputTokens int
}

type ACPStopReasonMappingFixtureReport struct {
	Mode                                      string   `json:"mode"`
	SessionID                                 string   `json:"sessionId,omitempty"`
	AdapterRunID                              string   `json:"adapterRunId,omitempty"`
	Source                                    string   `json:"source"`
	RunnerOutcome                             string   `json:"runnerOutcome"`
	Readiness                                 string   `json:"readiness"`
	Ready                                     bool     `json:"ready"`
	SafeSummary                               string   `json:"safeSummary"`
	BlockedReasons                            []string `json:"blockedReasons"`
	MaxTurnRequests                           int      `json:"maxTurnRequests"`
	MaxOutputTokens                           int      `json:"maxOutputTokens"`
	StopReasonMappingReady                    bool     `json:"stopReasonMappingReady"`
	StopReasonMappingFixtureSkeleton          bool     `json:"stopReasonMappingFixtureSkeleton"`
	StopReasonEndTurnReady                    bool     `json:"stopReasonEndTurnReady"`
	StopReasonRefusalReady                    bool     `json:"stopReasonRefusalReady"`
	StopReasonCancelledReady                  bool     `json:"stopReasonCancelledReady"`
	StopReasonMaxTokensReady                  bool     `json:"stopReasonMaxTokensReady"`
	StopReasonMaxTurnRequestsReady            bool     `json:"stopReasonMaxTurnRequestsReady"`
	StopReasonErrorMappingReady               bool     `json:"stopReasonErrorMappingReady"`
	StopReasonMappingBlockedReasonCount       int      `json:"stopReasonMappingBlockedReasonCount"`
	StopReasonMappingSummaryCount             int      `json:"stopReasonMappingSummaryCount"`
	StopReasonMappingConsumesRunnerCompletion bool     `json:"stopReasonMappingConsumesRunnerCompletion"`
	StopReasonMappingEndsPromptTurn           bool     `json:"stopReasonMappingEndsPromptTurn"`
	CallsModelRunner                          bool     `json:"callsModelRunner"`
	CallsToolRunner                           bool     `json:"callsToolRunner"`
	StartsModelRunner                         bool     `json:"startsModelRunner"`
	StartsToolRunner                          bool     `json:"startsToolRunner"`
	ModelExecutionStartEnabled                bool     `json:"modelExecutionStartEnabled"`
	ToolExecutionStartEnabled                 bool     `json:"toolExecutionStartEnabled"`
	EmitsStopReasonContent                    bool     `json:"emitsStopReasonContent"`
	Redacted                                  bool     `json:"redacted"`
	ExecutesPrompt                            bool     `json:"executesPrompt"`
	ExecutesTools                             bool     `json:"executesTools"`
	WritesFiles                               bool     `json:"writesFiles"`
	StoresPromptContent                       bool     `json:"storesPromptContent"`
	StoresMessageBody                         bool     `json:"storesMessageBody"`
	StoresEventData                           bool     `json:"storesEventData"`
	StoresAuditInput                          bool     `json:"storesAuditInput"`
	StoresRunnerInput                         bool     `json:"storesRunnerInput"`
	StoresModelInput                          bool     `json:"storesModelInput"`
	StoresToolInput                           bool     `json:"storesToolInput"`
	StoresRunnerEventPayload                  bool     `json:"storesRunnerEventPayload"`
	StoresModelRunnerEventPayload             bool     `json:"storesModelRunnerEventPayload"`
	StoresToolRunnerEventPayload              bool     `json:"storesToolRunnerEventPayload"`
	StoresStopReasonPayload                   bool     `json:"storesStopReasonPayload"`
	StoresToolOutput                          bool     `json:"storesToolOutput"`
	StoresRawInput                            bool     `json:"storesRawInput"`
	StoresRawOutput                           bool     `json:"storesRawOutput"`
	StoresUsageCost                           bool     `json:"storesUsageCost"`
	StoresDiffContent                         bool     `json:"storesDiffContent"`
	StoresFileContent                         bool     `json:"storesFileContent"`
	StoresStdoutStderr                        bool     `json:"storesStdoutStderr"`
}

type ACPStopReasonMappingFixture struct{}

type stopReasonMappingSnapshot struct {
	StopReasonMappingMode                     string
	StopReasonMappingReady                    bool
	StopReasonMappingFixtureSkeleton          bool
	StopReasonEndTurnReady                    bool
	StopReasonRefusalReady                    bool
	StopReasonCancelledReady                  bool
	StopReasonMaxTokensReady                  bool
	StopReasonMaxTurnRequestsReady            bool
	StopReasonErrorMappingReady               bool
	StopReasonMappingBlockedReasonCount       int
	StopReasonMappingSummaryCount             int
	StopReasonMappingConsumesRunnerCompletion bool
	StopReasonMappingEndsPromptTurn           bool
	CallsModelRunner                          bool
	CallsToolRunner                           bool
	StartsModelRunner                         bool
	StartsToolRunner                          bool
	ModelExecutionStartEnabled                bool
	ToolExecutionStartEnabled                 bool
	EmitsStopReasonContent                    bool
	StoresRunnerInput                         bool
	StoresModelInput                          bool
	StoresToolInput                           bool
	StoresRunnerEventPayload                  bool
	StoresModelRunnerEventPayload             bool
	StoresToolRunnerEventPayload              bool
	StoresStopReasonPayload                   bool
}

func NewACPStopReasonMappingFixture() ACPStopReasonMappingFixture {
	return ACPStopReasonMappingFixture{}
}

func (g ACPStopReasonMappingFixture) Evaluate(request ACPStopReasonMappingFixtureRequest) (ACPStopReasonMappingFixtureReport, error) {
	if request.MaxTurnRequests < 0 {
		return ACPStopReasonMappingFixtureReport{}, errors.New("maxTurnRequests cannot be negative")
	}
	if request.MaxOutputTokens < 0 {
		return ACPStopReasonMappingFixtureReport{}, errors.New("maxOutputTokens cannot be negative")
	}
	blockedReasons := []string{
		"stop_reason_completion_consumption_disabled",
		"stop_reason_payload_storage_disabled",
		"stop_reason_prompt_completion_disabled",
	}
	return ACPStopReasonMappingFixtureReport{
		Mode:                                "non_executing_stop_reason_mapping_fixture",
		SessionID:                           sanitizeUpdateIdentifier(request.SessionID),
		AdapterRunID:                        sanitizeUpdateIdentifier(request.AdapterRunID),
		Source:                              normalizeACPReportSource(request.Source),
		RunnerOutcome:                       sanitizeStatusText(request.RunnerOutcome),
		Readiness:                           "fixture_ready",
		Ready:                               true,
		SafeSummary:                         "stop reason mapping fixture skeleton ready",
		BlockedReasons:                      blockedReasons,
		MaxTurnRequests:                     request.MaxTurnRequests,
		MaxOutputTokens:                     request.MaxOutputTokens,
		StopReasonMappingReady:              true,
		StopReasonMappingFixtureSkeleton:    true,
		StopReasonEndTurnReady:              true,
		StopReasonRefusalReady:              true,
		StopReasonCancelledReady:            true,
		StopReasonMaxTokensReady:            true,
		StopReasonMaxTurnRequestsReady:      true,
		StopReasonErrorMappingReady:         true,
		StopReasonMappingBlockedReasonCount: len(blockedReasons),
		StopReasonMappingSummaryCount:       1,
		StopReasonMappingConsumesRunnerCompletion: false,
		StopReasonMappingEndsPromptTurn:           false,
		CallsModelRunner:                          false,
		CallsToolRunner:                           false,
		StartsModelRunner:                         false,
		StartsToolRunner:                          false,
		ModelExecutionStartEnabled:                false,
		ToolExecutionStartEnabled:                 false,
		EmitsStopReasonContent:                    false,
		Redacted:                                  true,
		ExecutesPrompt:                            false,
		ExecutesTools:                             false,
		WritesFiles:                               false,
		StoresRunnerInput:                         false,
		StoresModelInput:                          false,
		StoresToolInput:                           false,
		StoresRunnerEventPayload:                  false,
		StoresModelRunnerEventPayload:             false,
		StoresToolRunnerEventPayload:              false,
		StoresStopReasonPayload:                   false,
	}, nil
}

func (s *Server) NewStopReasonMappingReport(request ACPStopReasonMappingFixtureRequest) (ACPStopReasonMappingFixtureReport, error) {
	sessionID := strings.TrimSpace(request.SessionID)
	if sessionID != "" && !s.hasSession(sessionID) {
		return ACPStopReasonMappingFixtureReport{}, errors.New("sessionId is unknown")
	}
	if sessionID != "" && strings.TrimSpace(request.AdapterRunID) != "" {
		s.mu.Lock()
		run, ok := s.activeRuns[sessionID]
		s.mu.Unlock()
		if !ok || run.ID != sanitizeUpdateIdentifier(request.AdapterRunID) {
			return ACPStopReasonMappingFixtureReport{}, errors.New("adapterRunId does not match active prompt run")
		}
	}
	return NewACPStopReasonMappingFixture().Evaluate(request)
}

func newStopReasonMappingSnapshot(sessionID, runID string) stopReasonMappingSnapshot {
	report, err := NewACPStopReasonMappingFixture().Evaluate(ACPStopReasonMappingFixtureRequest{
		SessionID:     sessionID,
		AdapterRunID:  runID,
		Source:        MethodSessionPrompt,
		RunnerOutcome: StopReasonRefusal,
	})
	if err != nil {
		return stopReasonMappingSnapshot{StopReasonMappingMode: "non_executing_stop_reason_mapping_fixture"}
	}
	return stopReasonMappingSnapshot{
		StopReasonMappingMode:                     report.Mode,
		StopReasonMappingReady:                    report.StopReasonMappingReady,
		StopReasonMappingFixtureSkeleton:          report.StopReasonMappingFixtureSkeleton,
		StopReasonEndTurnReady:                    report.StopReasonEndTurnReady,
		StopReasonRefusalReady:                    report.StopReasonRefusalReady,
		StopReasonCancelledReady:                  report.StopReasonCancelledReady,
		StopReasonMaxTokensReady:                  report.StopReasonMaxTokensReady,
		StopReasonMaxTurnRequestsReady:            report.StopReasonMaxTurnRequestsReady,
		StopReasonErrorMappingReady:               report.StopReasonErrorMappingReady,
		StopReasonMappingBlockedReasonCount:       report.StopReasonMappingBlockedReasonCount,
		StopReasonMappingSummaryCount:             report.StopReasonMappingSummaryCount,
		StopReasonMappingConsumesRunnerCompletion: report.StopReasonMappingConsumesRunnerCompletion,
		StopReasonMappingEndsPromptTurn:           report.StopReasonMappingEndsPromptTurn,
		CallsModelRunner:                          report.CallsModelRunner,
		CallsToolRunner:                           report.CallsToolRunner,
		StartsModelRunner:                         report.StartsModelRunner,
		StartsToolRunner:                          report.StartsToolRunner,
		ModelExecutionStartEnabled:                report.ModelExecutionStartEnabled,
		ToolExecutionStartEnabled:                 report.ToolExecutionStartEnabled,
		EmitsStopReasonContent:                    report.EmitsStopReasonContent,
		StoresRunnerInput:                         report.StoresRunnerInput,
		StoresModelInput:                          report.StoresModelInput,
		StoresToolInput:                           report.StoresToolInput,
		StoresRunnerEventPayload:                  report.StoresRunnerEventPayload,
		StoresModelRunnerEventPayload:             report.StoresModelRunnerEventPayload,
		StoresToolRunnerEventPayload:              report.StoresToolRunnerEventPayload,
		StoresStopReasonPayload:                   report.StoresStopReasonPayload,
	}
}
