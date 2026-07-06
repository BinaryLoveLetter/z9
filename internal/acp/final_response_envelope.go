package acp

import (
	"errors"
	"strings"
)

type ACPFinalResponseEnvelopeFixtureRequest struct {
	SessionID                     string
	AdapterRunID                  string
	Source                        string
	StopReason                    string
	PendingUpdateCount            int
	PendingPermissionRequestCount int
}

type ACPFinalResponseEnvelopeFixtureReport struct {
	Mode                                      string   `json:"mode"`
	SessionID                                 string   `json:"sessionId,omitempty"`
	AdapterRunID                              string   `json:"adapterRunId,omitempty"`
	Source                                    string   `json:"source"`
	StopReason                                string   `json:"stopReason"`
	Readiness                                 string   `json:"readiness"`
	Ready                                     bool     `json:"ready"`
	SafeSummary                               string   `json:"safeSummary"`
	BlockedReasons                            []string `json:"blockedReasons"`
	PendingUpdateCount                        int      `json:"pendingUpdateCount"`
	PendingPermissionRequestCount             int      `json:"pendingPermissionRequestCount"`
	FinalResponseEnvelopeReady                bool     `json:"finalResponseEnvelopeReady"`
	FinalResponseEnvelopeFixtureSkeleton      bool     `json:"finalResponseEnvelopeFixtureSkeleton"`
	FinalResponsePendingFlushReady            bool     `json:"finalResponsePendingFlushReady"`
	FinalResponseStopReasonReady              bool     `json:"finalResponseStopReasonReady"`
	FinalResponseMetaEnvelopeReady            bool     `json:"finalResponseMetaEnvelopeReady"`
	FinalResponseUpdateFlushReady             bool     `json:"finalResponseUpdateFlushReady"`
	FinalResponseCancelMappingReady           bool     `json:"finalResponseCancelMappingReady"`
	FinalResponseEnvelopeBlockedReasonCount   int      `json:"finalResponseEnvelopeBlockedReasonCount"`
	FinalResponseEnvelopeSummaryCount         int      `json:"finalResponseEnvelopeSummaryCount"`
	FinalResponseEnvelopeConsumesRunnerResult bool     `json:"finalResponseEnvelopeConsumesRunnerResult"`
	FinalResponseEnvelopeCompletesPrompt      bool     `json:"finalResponseEnvelopeCompletesPrompt"`
	CallsModelRunner                          bool     `json:"callsModelRunner"`
	CallsToolRunner                           bool     `json:"callsToolRunner"`
	StartsModelRunner                         bool     `json:"startsModelRunner"`
	StartsToolRunner                          bool     `json:"startsToolRunner"`
	ModelExecutionStartEnabled                bool     `json:"modelExecutionStartEnabled"`
	ToolExecutionStartEnabled                 bool     `json:"toolExecutionStartEnabled"`
	EmitsFinalResponseContent                 bool     `json:"emitsFinalResponseContent"`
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
	StoresFinalResponsePayload                bool     `json:"storesFinalResponsePayload"`
	StoresToolOutput                          bool     `json:"storesToolOutput"`
	StoresRawInput                            bool     `json:"storesRawInput"`
	StoresRawOutput                           bool     `json:"storesRawOutput"`
	StoresUsageCost                           bool     `json:"storesUsageCost"`
	StoresDiffContent                         bool     `json:"storesDiffContent"`
	StoresFileContent                         bool     `json:"storesFileContent"`
	StoresStdoutStderr                        bool     `json:"storesStdoutStderr"`
}

type ACPFinalResponseEnvelopeFixture struct{}

type finalResponseEnvelopeSnapshot struct {
	FinalResponseEnvelopeMode                 string
	FinalResponseEnvelopeReady                bool
	FinalResponseEnvelopeFixtureSkeleton      bool
	FinalResponsePendingFlushReady            bool
	FinalResponseStopReasonReady              bool
	FinalResponseMetaEnvelopeReady            bool
	FinalResponseUpdateFlushReady             bool
	FinalResponseCancelMappingReady           bool
	FinalResponseEnvelopeBlockedReasonCount   int
	FinalResponseEnvelopeSummaryCount         int
	FinalResponseEnvelopeConsumesRunnerResult bool
	FinalResponseEnvelopeCompletesPrompt      bool
	CallsModelRunner                          bool
	CallsToolRunner                           bool
	StartsModelRunner                         bool
	StartsToolRunner                          bool
	ModelExecutionStartEnabled                bool
	ToolExecutionStartEnabled                 bool
	EmitsFinalResponseContent                 bool
	StoresRunnerInput                         bool
	StoresModelInput                          bool
	StoresToolInput                           bool
	StoresRunnerEventPayload                  bool
	StoresModelRunnerEventPayload             bool
	StoresToolRunnerEventPayload              bool
	StoresStopReasonPayload                   bool
	StoresFinalResponsePayload                bool
}

func NewACPFinalResponseEnvelopeFixture() ACPFinalResponseEnvelopeFixture {
	return ACPFinalResponseEnvelopeFixture{}
}

func (g ACPFinalResponseEnvelopeFixture) Evaluate(request ACPFinalResponseEnvelopeFixtureRequest) (ACPFinalResponseEnvelopeFixtureReport, error) {
	if request.PendingUpdateCount < 0 {
		return ACPFinalResponseEnvelopeFixtureReport{}, errors.New("pendingUpdateCount cannot be negative")
	}
	if request.PendingPermissionRequestCount < 0 {
		return ACPFinalResponseEnvelopeFixtureReport{}, errors.New("pendingPermissionRequestCount cannot be negative")
	}
	blockedReasons := []string{
		"final_response_runner_result_consumption_disabled",
		"final_response_payload_storage_disabled",
		"final_response_prompt_completion_disabled",
	}
	return ACPFinalResponseEnvelopeFixtureReport{
		Mode:                                      "non_executing_final_response_envelope_fixture",
		SessionID:                                 sanitizeUpdateIdentifier(request.SessionID),
		AdapterRunID:                              sanitizeUpdateIdentifier(request.AdapterRunID),
		Source:                                    normalizeACPReportSource(request.Source),
		StopReason:                                normalizeACPReportStopReason(request.StopReason),
		Readiness:                                 "fixture_ready",
		Ready:                                     true,
		SafeSummary:                               "final response envelope fixture skeleton ready",
		BlockedReasons:                            blockedReasons,
		PendingUpdateCount:                        request.PendingUpdateCount,
		PendingPermissionRequestCount:             request.PendingPermissionRequestCount,
		FinalResponseEnvelopeReady:                true,
		FinalResponseEnvelopeFixtureSkeleton:      true,
		FinalResponsePendingFlushReady:            true,
		FinalResponseStopReasonReady:              true,
		FinalResponseMetaEnvelopeReady:            true,
		FinalResponseUpdateFlushReady:             true,
		FinalResponseCancelMappingReady:           true,
		FinalResponseEnvelopeBlockedReasonCount:   len(blockedReasons),
		FinalResponseEnvelopeSummaryCount:         1,
		FinalResponseEnvelopeConsumesRunnerResult: false,
		FinalResponseEnvelopeCompletesPrompt:      false,
		CallsModelRunner:                          false,
		CallsToolRunner:                           false,
		StartsModelRunner:                         false,
		StartsToolRunner:                          false,
		ModelExecutionStartEnabled:                false,
		ToolExecutionStartEnabled:                 false,
		EmitsFinalResponseContent:                 false,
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
		StoresFinalResponsePayload:                false,
	}, nil
}

func (s *Server) NewFinalResponseEnvelopeReport(request ACPFinalResponseEnvelopeFixtureRequest) (ACPFinalResponseEnvelopeFixtureReport, error) {
	sessionID := strings.TrimSpace(request.SessionID)
	if sessionID != "" && !s.hasSession(sessionID) {
		return ACPFinalResponseEnvelopeFixtureReport{}, errors.New("sessionId is unknown")
	}
	if sessionID != "" && strings.TrimSpace(request.AdapterRunID) != "" {
		s.mu.Lock()
		run, ok := s.activeRuns[sessionID]
		s.mu.Unlock()
		if !ok || run.ID != sanitizeUpdateIdentifier(request.AdapterRunID) {
			return ACPFinalResponseEnvelopeFixtureReport{}, errors.New("adapterRunId does not match active prompt run")
		}
	}
	return NewACPFinalResponseEnvelopeFixture().Evaluate(request)
}

func newFinalResponseEnvelopeSnapshot(sessionID, runID string) finalResponseEnvelopeSnapshot {
	report, err := NewACPFinalResponseEnvelopeFixture().Evaluate(ACPFinalResponseEnvelopeFixtureRequest{
		SessionID:    sessionID,
		AdapterRunID: runID,
		Source:       MethodSessionPrompt,
		StopReason:   StopReasonRefusal,
	})
	if err != nil {
		return finalResponseEnvelopeSnapshot{FinalResponseEnvelopeMode: "non_executing_final_response_envelope_fixture"}
	}
	return finalResponseEnvelopeSnapshot{
		FinalResponseEnvelopeMode:                 report.Mode,
		FinalResponseEnvelopeReady:                report.FinalResponseEnvelopeReady,
		FinalResponseEnvelopeFixtureSkeleton:      report.FinalResponseEnvelopeFixtureSkeleton,
		FinalResponsePendingFlushReady:            report.FinalResponsePendingFlushReady,
		FinalResponseStopReasonReady:              report.FinalResponseStopReasonReady,
		FinalResponseMetaEnvelopeReady:            report.FinalResponseMetaEnvelopeReady,
		FinalResponseUpdateFlushReady:             report.FinalResponseUpdateFlushReady,
		FinalResponseCancelMappingReady:           report.FinalResponseCancelMappingReady,
		FinalResponseEnvelopeBlockedReasonCount:   report.FinalResponseEnvelopeBlockedReasonCount,
		FinalResponseEnvelopeSummaryCount:         report.FinalResponseEnvelopeSummaryCount,
		FinalResponseEnvelopeConsumesRunnerResult: report.FinalResponseEnvelopeConsumesRunnerResult,
		FinalResponseEnvelopeCompletesPrompt:      report.FinalResponseEnvelopeCompletesPrompt,
		CallsModelRunner:                          report.CallsModelRunner,
		CallsToolRunner:                           report.CallsToolRunner,
		StartsModelRunner:                         report.StartsModelRunner,
		StartsToolRunner:                          report.StartsToolRunner,
		ModelExecutionStartEnabled:                report.ModelExecutionStartEnabled,
		ToolExecutionStartEnabled:                 report.ToolExecutionStartEnabled,
		EmitsFinalResponseContent:                 report.EmitsFinalResponseContent,
		StoresRunnerInput:                         report.StoresRunnerInput,
		StoresModelInput:                          report.StoresModelInput,
		StoresToolInput:                           report.StoresToolInput,
		StoresRunnerEventPayload:                  report.StoresRunnerEventPayload,
		StoresModelRunnerEventPayload:             report.StoresModelRunnerEventPayload,
		StoresToolRunnerEventPayload:              report.StoresToolRunnerEventPayload,
		StoresStopReasonPayload:                   report.StoresStopReasonPayload,
		StoresFinalResponsePayload:                report.StoresFinalResponsePayload,
	}
}
