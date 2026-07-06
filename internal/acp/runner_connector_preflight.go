package acp

import (
	"errors"
	"strings"
)

type ACPRunnerConnectorRequest struct {
	SessionID    string
	AdapterRunID string
	Source       string
}

type ACPRunnerConnectorReport struct {
	Mode                         string   `json:"mode"`
	SessionID                    string   `json:"sessionId,omitempty"`
	AdapterRunID                 string   `json:"adapterRunId,omitempty"`
	Source                       string   `json:"source"`
	Readiness                    string   `json:"readiness"`
	Ready                        bool     `json:"ready"`
	SafeSummary                  string   `json:"safeSummary"`
	BlockedReasons               []string `json:"blockedReasons"`
	RunnerConnectorReady         bool     `json:"runnerConnectorReady"`
	ModelRunnerConnectorSkeleton bool     `json:"modelRunnerConnectorSkeleton"`
	ToolRunnerConnectorSkeleton  bool     `json:"toolRunnerConnectorSkeleton"`
	RunnerInputBoundaryReady     bool     `json:"runnerInputBoundaryReady"`
	ModelRunnerDryRunReady       bool     `json:"modelRunnerDryRunReady"`
	ToolRunnerDryRunReady        bool     `json:"toolRunnerDryRunReady"`
	ModelRunnerConnected         bool     `json:"modelRunnerConnected"`
	ToolRunnerConnected          bool     `json:"toolRunnerConnected"`
	RunnerConnectorSummaryCount  int      `json:"runnerConnectorSummaryCount"`
	CallsModelRunner             bool     `json:"callsModelRunner"`
	CallsToolRunner              bool     `json:"callsToolRunner"`
	Redacted                     bool     `json:"redacted"`
	ExecutesPrompt               bool     `json:"executesPrompt"`
	ExecutesTools                bool     `json:"executesTools"`
	WritesFiles                  bool     `json:"writesFiles"`
	StoresPromptContent          bool     `json:"storesPromptContent"`
	StoresMessageBody            bool     `json:"storesMessageBody"`
	StoresEventData              bool     `json:"storesEventData"`
	StoresAuditInput             bool     `json:"storesAuditInput"`
	StoresRunnerInput            bool     `json:"storesRunnerInput"`
	StoresModelInput             bool     `json:"storesModelInput"`
	StoresToolInput              bool     `json:"storesToolInput"`
	StoresToolOutput             bool     `json:"storesToolOutput"`
	StoresRawInput               bool     `json:"storesRawInput"`
	StoresRawOutput              bool     `json:"storesRawOutput"`
	StoresUsageCost              bool     `json:"storesUsageCost"`
	StoresDiffContent            bool     `json:"storesDiffContent"`
	StoresFileContent            bool     `json:"storesFileContent"`
	StoresStdoutStderr           bool     `json:"storesStdoutStderr"`
}

type ACPRunnerConnectorPreflight struct{}

type runnerConnectorSnapshot struct {
	RunnerConnectorMode            string
	RunnerConnectorReady           bool
	ModelRunnerConnectorSkeleton   bool
	ToolRunnerConnectorSkeleton    bool
	RunnerInputBoundaryReady       bool
	ModelRunnerDryRunReady         bool
	ToolRunnerDryRunReady          bool
	RunnerDryRunBlockedReasonCount int
	RunnerConnectorSummaryCount    int
	ModelRunnerConnected           bool
	ToolRunnerConnected            bool
	CallsModelRunner               bool
	CallsToolRunner                bool
	StoresRunnerInput              bool
	StoresModelInput               bool
	StoresToolInput                bool
}

func NewACPRunnerConnectorPreflight() ACPRunnerConnectorPreflight {
	return ACPRunnerConnectorPreflight{}
}

func (g ACPRunnerConnectorPreflight) Evaluate(request ACPRunnerConnectorRequest) (ACPRunnerConnectorReport, error) {
	blockedReasons := []string{
		"model_runner_call_disabled",
		"tool_runner_call_disabled",
		"runner_input_content_blocked",
	}
	return ACPRunnerConnectorReport{
		Mode:                         "non_executing_runner_connector_preflight",
		SessionID:                    sanitizeUpdateIdentifier(request.SessionID),
		AdapterRunID:                 sanitizeUpdateIdentifier(request.AdapterRunID),
		Source:                       normalizeACPReportSource(request.Source),
		Readiness:                    "dry_run_ready",
		Ready:                        true,
		SafeSummary:                  "model/tool runner connector dry-run skeleton ready",
		BlockedReasons:               blockedReasons,
		RunnerConnectorReady:         true,
		ModelRunnerConnectorSkeleton: true,
		ToolRunnerConnectorSkeleton:  true,
		RunnerInputBoundaryReady:     true,
		ModelRunnerDryRunReady:       true,
		ToolRunnerDryRunReady:        true,
		ModelRunnerConnected:         false,
		ToolRunnerConnected:          false,
		RunnerConnectorSummaryCount:  1,
		CallsModelRunner:             false,
		CallsToolRunner:              false,
		Redacted:                     true,
		ExecutesPrompt:               false,
		ExecutesTools:                false,
		WritesFiles:                  false,
		StoresRunnerInput:            false,
		StoresModelInput:             false,
		StoresToolInput:              false,
	}, nil
}

func (s *Server) NewRunnerConnectorReport(request ACPRunnerConnectorRequest) (ACPRunnerConnectorReport, error) {
	sessionID := strings.TrimSpace(request.SessionID)
	if sessionID != "" && !s.hasSession(sessionID) {
		return ACPRunnerConnectorReport{}, errors.New("sessionId is unknown")
	}
	if sessionID != "" && strings.TrimSpace(request.AdapterRunID) != "" {
		s.mu.Lock()
		run, ok := s.activeRuns[sessionID]
		s.mu.Unlock()
		if !ok || run.ID != sanitizeUpdateIdentifier(request.AdapterRunID) {
			return ACPRunnerConnectorReport{}, errors.New("adapterRunId does not match active prompt run")
		}
	}
	return NewACPRunnerConnectorPreflight().Evaluate(request)
}

func newRunnerConnectorSnapshot(sessionID, runID string) runnerConnectorSnapshot {
	report, err := NewACPRunnerConnectorPreflight().Evaluate(ACPRunnerConnectorRequest{
		SessionID:    sessionID,
		AdapterRunID: runID,
		Source:       MethodSessionPrompt,
	})
	if err != nil {
		return runnerConnectorSnapshot{RunnerConnectorMode: "non_executing_runner_connector_preflight"}
	}
	return runnerConnectorSnapshot{
		RunnerConnectorMode:            report.Mode,
		RunnerConnectorReady:           report.RunnerConnectorReady,
		ModelRunnerConnectorSkeleton:   report.ModelRunnerConnectorSkeleton,
		ToolRunnerConnectorSkeleton:    report.ToolRunnerConnectorSkeleton,
		RunnerInputBoundaryReady:       report.RunnerInputBoundaryReady,
		ModelRunnerDryRunReady:         report.ModelRunnerDryRunReady,
		ToolRunnerDryRunReady:          report.ToolRunnerDryRunReady,
		RunnerDryRunBlockedReasonCount: len(report.BlockedReasons),
		RunnerConnectorSummaryCount:    report.RunnerConnectorSummaryCount,
		ModelRunnerConnected:           report.ModelRunnerConnected,
		ToolRunnerConnected:            report.ToolRunnerConnected,
		CallsModelRunner:               report.CallsModelRunner,
		CallsToolRunner:                report.CallsToolRunner,
		StoresRunnerInput:              report.StoresRunnerInput,
		StoresModelInput:               report.StoresModelInput,
		StoresToolInput:                report.StoresToolInput,
	}
}
