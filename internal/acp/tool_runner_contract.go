package acp

import (
	"errors"
	"strings"
)

type ACPToolRunnerContractRequest struct {
	SessionID          string
	AdapterRunID       string
	Source             string
	ToolCallBudget     int
	MaxToolResultBytes int
}

type ACPToolRunnerContractReport struct {
	Mode                              string   `json:"mode"`
	SessionID                         string   `json:"sessionId,omitempty"`
	AdapterRunID                      string   `json:"adapterRunId,omitempty"`
	Source                            string   `json:"source"`
	Readiness                         string   `json:"readiness"`
	Ready                             bool     `json:"ready"`
	SafeSummary                       string   `json:"safeSummary"`
	BlockedReasons                    []string `json:"blockedReasons"`
	ToolCallBudget                    int      `json:"toolCallBudget"`
	MaxToolResultBytes                int      `json:"maxToolResultBytes"`
	ToolRunnerContractReady           bool     `json:"toolRunnerContractReady"`
	ToolRunnerContractFixtureSkeleton bool     `json:"toolRunnerContractFixtureSkeleton"`
	ToolRunnerInputContractReady      bool     `json:"toolRunnerInputContractReady"`
	ToolRunnerOutputContractReady     bool     `json:"toolRunnerOutputContractReady"`
	ToolRunnerEventMappingReady       bool     `json:"toolRunnerEventMappingReady"`
	ToolRunnerPermissionBoundaryReady bool     `json:"toolRunnerPermissionBoundaryReady"`
	ToolRunnerCancelBoundaryReady     bool     `json:"toolRunnerCancelBoundaryReady"`
	ToolRunnerContractSummaryCount    int      `json:"toolRunnerContractSummaryCount"`
	ToolRunnerContractInvokesTool     bool     `json:"toolRunnerContractInvokesTool"`
	CallsToolRunner                   bool     `json:"callsToolRunner"`
	StartsToolRunner                  bool     `json:"startsToolRunner"`
	ToolExecutionStartEnabled         bool     `json:"toolExecutionStartEnabled"`
	EmitsToolOutputContent            bool     `json:"emitsToolOutputContent"`
	Redacted                          bool     `json:"redacted"`
	ExecutesPrompt                    bool     `json:"executesPrompt"`
	ExecutesTools                     bool     `json:"executesTools"`
	WritesFiles                       bool     `json:"writesFiles"`
	StoresPromptContent               bool     `json:"storesPromptContent"`
	StoresMessageBody                 bool     `json:"storesMessageBody"`
	StoresEventData                   bool     `json:"storesEventData"`
	StoresAuditInput                  bool     `json:"storesAuditInput"`
	StoresRunnerInput                 bool     `json:"storesRunnerInput"`
	StoresToolInput                   bool     `json:"storesToolInput"`
	StoresToolRunnerRequest           bool     `json:"storesToolRunnerRequest"`
	StoresToolRunnerResponse          bool     `json:"storesToolRunnerResponse"`
	StoresToolRunnerEventPayload      bool     `json:"storesToolRunnerEventPayload"`
	StoresToolOutput                  bool     `json:"storesToolOutput"`
	StoresRawInput                    bool     `json:"storesRawInput"`
	StoresRawOutput                   bool     `json:"storesRawOutput"`
	StoresUsageCost                   bool     `json:"storesUsageCost"`
	StoresDiffContent                 bool     `json:"storesDiffContent"`
	StoresFileContent                 bool     `json:"storesFileContent"`
	StoresStdoutStderr                bool     `json:"storesStdoutStderr"`
}

type ACPToolRunnerContractFixture struct{}

type toolRunnerContractSnapshot struct {
	ToolRunnerContractMode               string
	ToolRunnerContractReady              bool
	ToolRunnerContractFixtureSkeleton    bool
	ToolRunnerInputContractReady         bool
	ToolRunnerOutputContractReady        bool
	ToolRunnerEventMappingReady          bool
	ToolRunnerPermissionBoundaryReady    bool
	ToolRunnerCancelBoundaryReady        bool
	ToolRunnerContractBlockedReasonCount int
	ToolRunnerContractSummaryCount       int
	ToolRunnerContractInvokesTool        bool
	CallsToolRunner                      bool
	StartsToolRunner                     bool
	ToolExecutionStartEnabled            bool
	EmitsToolOutputContent               bool
	StoresRunnerInput                    bool
	StoresToolInput                      bool
	StoresToolRunnerRequest              bool
	StoresToolRunnerResponse             bool
	StoresToolRunnerEventPayload         bool
}

func NewACPToolRunnerContractFixture() ACPToolRunnerContractFixture {
	return ACPToolRunnerContractFixture{}
}

func (g ACPToolRunnerContractFixture) Evaluate(request ACPToolRunnerContractRequest) (ACPToolRunnerContractReport, error) {
	if request.ToolCallBudget < 0 {
		return ACPToolRunnerContractReport{}, errors.New("toolCallBudget cannot be negative")
	}
	if request.MaxToolResultBytes < 0 {
		return ACPToolRunnerContractReport{}, errors.New("maxToolResultBytes cannot be negative")
	}
	blockedReasons := []string{
		"tool_runner_invocation_disabled",
		"tool_runner_request_storage_disabled",
		"tool_runner_response_storage_disabled",
	}
	return ACPToolRunnerContractReport{
		Mode:                              "non_executing_tool_runner_contract_fixture",
		SessionID:                         sanitizeUpdateIdentifier(request.SessionID),
		AdapterRunID:                      sanitizeUpdateIdentifier(request.AdapterRunID),
		Source:                            normalizeACPReportSource(request.Source),
		Readiness:                         "fixture_ready",
		Ready:                             true,
		SafeSummary:                       "tool runner contract fixture skeleton ready",
		BlockedReasons:                    blockedReasons,
		ToolCallBudget:                    request.ToolCallBudget,
		MaxToolResultBytes:                request.MaxToolResultBytes,
		ToolRunnerContractReady:           true,
		ToolRunnerContractFixtureSkeleton: true,
		ToolRunnerInputContractReady:      true,
		ToolRunnerOutputContractReady:     true,
		ToolRunnerEventMappingReady:       true,
		ToolRunnerPermissionBoundaryReady: true,
		ToolRunnerCancelBoundaryReady:     true,
		ToolRunnerContractSummaryCount:    1,
		ToolRunnerContractInvokesTool:     false,
		CallsToolRunner:                   false,
		StartsToolRunner:                  false,
		ToolExecutionStartEnabled:         false,
		EmitsToolOutputContent:            false,
		Redacted:                          true,
		ExecutesPrompt:                    false,
		ExecutesTools:                     false,
		WritesFiles:                       false,
		StoresRunnerInput:                 false,
		StoresToolInput:                   false,
		StoresToolRunnerRequest:           false,
		StoresToolRunnerResponse:          false,
		StoresToolRunnerEventPayload:      false,
	}, nil
}

func (s *Server) NewToolRunnerContractReport(request ACPToolRunnerContractRequest) (ACPToolRunnerContractReport, error) {
	sessionID := strings.TrimSpace(request.SessionID)
	if sessionID != "" && !s.hasSession(sessionID) {
		return ACPToolRunnerContractReport{}, errors.New("sessionId is unknown")
	}
	if sessionID != "" && strings.TrimSpace(request.AdapterRunID) != "" {
		s.mu.Lock()
		run, ok := s.activeRuns[sessionID]
		s.mu.Unlock()
		if !ok || run.ID != sanitizeUpdateIdentifier(request.AdapterRunID) {
			return ACPToolRunnerContractReport{}, errors.New("adapterRunId does not match active prompt run")
		}
	}
	return NewACPToolRunnerContractFixture().Evaluate(request)
}

func newToolRunnerContractSnapshot(sessionID, runID string) toolRunnerContractSnapshot {
	report, err := NewACPToolRunnerContractFixture().Evaluate(ACPToolRunnerContractRequest{
		SessionID:    sessionID,
		AdapterRunID: runID,
		Source:       MethodSessionPrompt,
	})
	if err != nil {
		return toolRunnerContractSnapshot{ToolRunnerContractMode: "non_executing_tool_runner_contract_fixture"}
	}
	return toolRunnerContractSnapshot{
		ToolRunnerContractMode:               report.Mode,
		ToolRunnerContractReady:              report.ToolRunnerContractReady,
		ToolRunnerContractFixtureSkeleton:    report.ToolRunnerContractFixtureSkeleton,
		ToolRunnerInputContractReady:         report.ToolRunnerInputContractReady,
		ToolRunnerOutputContractReady:        report.ToolRunnerOutputContractReady,
		ToolRunnerEventMappingReady:          report.ToolRunnerEventMappingReady,
		ToolRunnerPermissionBoundaryReady:    report.ToolRunnerPermissionBoundaryReady,
		ToolRunnerCancelBoundaryReady:        report.ToolRunnerCancelBoundaryReady,
		ToolRunnerContractBlockedReasonCount: len(report.BlockedReasons),
		ToolRunnerContractSummaryCount:       report.ToolRunnerContractSummaryCount,
		ToolRunnerContractInvokesTool:        report.ToolRunnerContractInvokesTool,
		CallsToolRunner:                      report.CallsToolRunner,
		StartsToolRunner:                     report.StartsToolRunner,
		ToolExecutionStartEnabled:            report.ToolExecutionStartEnabled,
		EmitsToolOutputContent:               report.EmitsToolOutputContent,
		StoresRunnerInput:                    report.StoresRunnerInput,
		StoresToolInput:                      report.StoresToolInput,
		StoresToolRunnerRequest:              report.StoresToolRunnerRequest,
		StoresToolRunnerResponse:             report.StoresToolRunnerResponse,
		StoresToolRunnerEventPayload:         report.StoresToolRunnerEventPayload,
	}
}
