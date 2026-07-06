package acp

import (
	"errors"
	"strings"
)

type ACPRunnerEventStreamFixtureRequest struct {
	SessionID     string
	AdapterRunID  string
	Source        string
	EventCount    int
	MaxEventBytes int
}

type ACPRunnerEventStreamFixtureReport struct {
	Mode                                string   `json:"mode"`
	SessionID                           string   `json:"sessionId,omitempty"`
	AdapterRunID                        string   `json:"adapterRunId,omitempty"`
	Source                              string   `json:"source"`
	Readiness                           string   `json:"readiness"`
	Ready                               bool     `json:"ready"`
	SafeSummary                         string   `json:"safeSummary"`
	BlockedReasons                      []string `json:"blockedReasons"`
	EventCount                          int      `json:"eventCount"`
	MaxEventBytes                       int      `json:"maxEventBytes"`
	RunnerEventStreamReady              bool     `json:"runnerEventStreamReady"`
	RunnerEventStreamFixtureSkeleton    bool     `json:"runnerEventStreamFixtureSkeleton"`
	RunnerEventSequenceBoundaryReady    bool     `json:"runnerEventSequenceBoundaryReady"`
	RunnerEventCancelBoundaryReady      bool     `json:"runnerEventCancelBoundaryReady"`
	RunnerEventModelMappingReady        bool     `json:"runnerEventModelMappingReady"`
	RunnerEventToolMappingReady         bool     `json:"runnerEventToolMappingReady"`
	RunnerEventUpdateMappingReady       bool     `json:"runnerEventUpdateMappingReady"`
	RunnerEventStreamBlockedReasonCount int      `json:"runnerEventStreamBlockedReasonCount"`
	RunnerEventStreamSummaryCount       int      `json:"runnerEventStreamSummaryCount"`
	RunnerEventStreamConsumesEvents     bool     `json:"runnerEventStreamConsumesEvents"`
	CallsModelRunner                    bool     `json:"callsModelRunner"`
	CallsToolRunner                     bool     `json:"callsToolRunner"`
	StartsModelRunner                   bool     `json:"startsModelRunner"`
	StartsToolRunner                    bool     `json:"startsToolRunner"`
	ModelExecutionStartEnabled          bool     `json:"modelExecutionStartEnabled"`
	ToolExecutionStartEnabled           bool     `json:"toolExecutionStartEnabled"`
	EmitsRunnerEventContent             bool     `json:"emitsRunnerEventContent"`
	Redacted                            bool     `json:"redacted"`
	ExecutesPrompt                      bool     `json:"executesPrompt"`
	ExecutesTools                       bool     `json:"executesTools"`
	WritesFiles                         bool     `json:"writesFiles"`
	StoresPromptContent                 bool     `json:"storesPromptContent"`
	StoresMessageBody                   bool     `json:"storesMessageBody"`
	StoresEventData                     bool     `json:"storesEventData"`
	StoresAuditInput                    bool     `json:"storesAuditInput"`
	StoresRunnerInput                   bool     `json:"storesRunnerInput"`
	StoresModelInput                    bool     `json:"storesModelInput"`
	StoresToolInput                     bool     `json:"storesToolInput"`
	StoresRunnerEventPayload            bool     `json:"storesRunnerEventPayload"`
	StoresModelRunnerEventPayload       bool     `json:"storesModelRunnerEventPayload"`
	StoresToolRunnerEventPayload        bool     `json:"storesToolRunnerEventPayload"`
	StoresToolOutput                    bool     `json:"storesToolOutput"`
	StoresRawInput                      bool     `json:"storesRawInput"`
	StoresRawOutput                     bool     `json:"storesRawOutput"`
	StoresUsageCost                     bool     `json:"storesUsageCost"`
	StoresDiffContent                   bool     `json:"storesDiffContent"`
	StoresFileContent                   bool     `json:"storesFileContent"`
	StoresStdoutStderr                  bool     `json:"storesStdoutStderr"`
}

type ACPRunnerEventStreamFixture struct{}

type runnerEventStreamSnapshot struct {
	RunnerEventStreamMode               string
	RunnerEventStreamReady              bool
	RunnerEventStreamFixtureSkeleton    bool
	RunnerEventSequenceBoundaryReady    bool
	RunnerEventCancelBoundaryReady      bool
	RunnerEventModelMappingReady        bool
	RunnerEventToolMappingReady         bool
	RunnerEventUpdateMappingReady       bool
	RunnerEventStreamBlockedReasonCount int
	RunnerEventStreamSummaryCount       int
	RunnerEventStreamConsumesEvents     bool
	CallsModelRunner                    bool
	CallsToolRunner                     bool
	StartsModelRunner                   bool
	StartsToolRunner                    bool
	ModelExecutionStartEnabled          bool
	ToolExecutionStartEnabled           bool
	EmitsRunnerEventContent             bool
	StoresRunnerInput                   bool
	StoresModelInput                    bool
	StoresToolInput                     bool
	StoresRunnerEventPayload            bool
	StoresModelRunnerEventPayload       bool
	StoresToolRunnerEventPayload        bool
}

func NewACPRunnerEventStreamFixture() ACPRunnerEventStreamFixture {
	return ACPRunnerEventStreamFixture{}
}

func (g ACPRunnerEventStreamFixture) Evaluate(request ACPRunnerEventStreamFixtureRequest) (ACPRunnerEventStreamFixtureReport, error) {
	if request.EventCount < 0 {
		return ACPRunnerEventStreamFixtureReport{}, errors.New("eventCount cannot be negative")
	}
	if request.MaxEventBytes < 0 {
		return ACPRunnerEventStreamFixtureReport{}, errors.New("maxEventBytes cannot be negative")
	}
	blockedReasons := []string{
		"runner_event_stream_consumption_disabled",
		"runner_event_payload_storage_disabled",
		"runner_event_content_emission_disabled",
	}
	return ACPRunnerEventStreamFixtureReport{
		Mode:                                "non_executing_runner_event_stream_fixture",
		SessionID:                           sanitizeUpdateIdentifier(request.SessionID),
		AdapterRunID:                        sanitizeUpdateIdentifier(request.AdapterRunID),
		Source:                              normalizeACPReportSource(request.Source),
		Readiness:                           "fixture_ready",
		Ready:                               true,
		SafeSummary:                         "runner event stream fixture skeleton ready",
		BlockedReasons:                      blockedReasons,
		EventCount:                          request.EventCount,
		MaxEventBytes:                       request.MaxEventBytes,
		RunnerEventStreamReady:              true,
		RunnerEventStreamFixtureSkeleton:    true,
		RunnerEventSequenceBoundaryReady:    true,
		RunnerEventCancelBoundaryReady:      true,
		RunnerEventModelMappingReady:        true,
		RunnerEventToolMappingReady:         true,
		RunnerEventUpdateMappingReady:       true,
		RunnerEventStreamBlockedReasonCount: len(blockedReasons),
		RunnerEventStreamSummaryCount:       1,
		RunnerEventStreamConsumesEvents:     false,
		CallsModelRunner:                    false,
		CallsToolRunner:                     false,
		StartsModelRunner:                   false,
		StartsToolRunner:                    false,
		ModelExecutionStartEnabled:          false,
		ToolExecutionStartEnabled:           false,
		EmitsRunnerEventContent:             false,
		Redacted:                            true,
		ExecutesPrompt:                      false,
		ExecutesTools:                       false,
		WritesFiles:                         false,
		StoresRunnerInput:                   false,
		StoresModelInput:                    false,
		StoresToolInput:                     false,
		StoresRunnerEventPayload:            false,
		StoresModelRunnerEventPayload:       false,
		StoresToolRunnerEventPayload:        false,
	}, nil
}

func (s *Server) NewRunnerEventStreamReport(request ACPRunnerEventStreamFixtureRequest) (ACPRunnerEventStreamFixtureReport, error) {
	sessionID := strings.TrimSpace(request.SessionID)
	if sessionID != "" && !s.hasSession(sessionID) {
		return ACPRunnerEventStreamFixtureReport{}, errors.New("sessionId is unknown")
	}
	if sessionID != "" && strings.TrimSpace(request.AdapterRunID) != "" {
		s.mu.Lock()
		run, ok := s.activeRuns[sessionID]
		s.mu.Unlock()
		if !ok || run.ID != sanitizeUpdateIdentifier(request.AdapterRunID) {
			return ACPRunnerEventStreamFixtureReport{}, errors.New("adapterRunId does not match active prompt run")
		}
	}
	return NewACPRunnerEventStreamFixture().Evaluate(request)
}

func newRunnerEventStreamSnapshot(sessionID, runID string) runnerEventStreamSnapshot {
	report, err := NewACPRunnerEventStreamFixture().Evaluate(ACPRunnerEventStreamFixtureRequest{
		SessionID:    sessionID,
		AdapterRunID: runID,
		Source:       MethodSessionPrompt,
	})
	if err != nil {
		return runnerEventStreamSnapshot{RunnerEventStreamMode: "non_executing_runner_event_stream_fixture"}
	}
	return runnerEventStreamSnapshot{
		RunnerEventStreamMode:               report.Mode,
		RunnerEventStreamReady:              report.RunnerEventStreamReady,
		RunnerEventStreamFixtureSkeleton:    report.RunnerEventStreamFixtureSkeleton,
		RunnerEventSequenceBoundaryReady:    report.RunnerEventSequenceBoundaryReady,
		RunnerEventCancelBoundaryReady:      report.RunnerEventCancelBoundaryReady,
		RunnerEventModelMappingReady:        report.RunnerEventModelMappingReady,
		RunnerEventToolMappingReady:         report.RunnerEventToolMappingReady,
		RunnerEventUpdateMappingReady:       report.RunnerEventUpdateMappingReady,
		RunnerEventStreamBlockedReasonCount: report.RunnerEventStreamBlockedReasonCount,
		RunnerEventStreamSummaryCount:       report.RunnerEventStreamSummaryCount,
		RunnerEventStreamConsumesEvents:     report.RunnerEventStreamConsumesEvents,
		CallsModelRunner:                    report.CallsModelRunner,
		CallsToolRunner:                     report.CallsToolRunner,
		StartsModelRunner:                   report.StartsModelRunner,
		StartsToolRunner:                    report.StartsToolRunner,
		ModelExecutionStartEnabled:          report.ModelExecutionStartEnabled,
		ToolExecutionStartEnabled:           report.ToolExecutionStartEnabled,
		EmitsRunnerEventContent:             report.EmitsRunnerEventContent,
		StoresRunnerInput:                   report.StoresRunnerInput,
		StoresModelInput:                    report.StoresModelInput,
		StoresToolInput:                     report.StoresToolInput,
		StoresRunnerEventPayload:            report.StoresRunnerEventPayload,
		StoresModelRunnerEventPayload:       report.StoresModelRunnerEventPayload,
		StoresToolRunnerEventPayload:        report.StoresToolRunnerEventPayload,
	}
}
