package acp

import (
	"errors"
	"strings"
)

type ACPModelRunnerContractRequest struct {
	SessionID       string
	AdapterRunID    string
	Source          string
	MaxTurnRequests int
	MaxOutputTokens int
}

type ACPModelRunnerContractReport struct {
	Mode                               string   `json:"mode"`
	SessionID                          string   `json:"sessionId,omitempty"`
	AdapterRunID                       string   `json:"adapterRunId,omitempty"`
	Source                             string   `json:"source"`
	Readiness                          string   `json:"readiness"`
	Ready                              bool     `json:"ready"`
	SafeSummary                        string   `json:"safeSummary"`
	BlockedReasons                     []string `json:"blockedReasons"`
	MaxTurnRequests                    int      `json:"maxTurnRequests"`
	MaxOutputTokens                    int      `json:"maxOutputTokens"`
	ModelRunnerContractReady           bool     `json:"modelRunnerContractReady"`
	ModelRunnerContractFixtureSkeleton bool     `json:"modelRunnerContractFixtureSkeleton"`
	ModelRunnerInputContractReady      bool     `json:"modelRunnerInputContractReady"`
	ModelRunnerOutputContractReady     bool     `json:"modelRunnerOutputContractReady"`
	ModelRunnerEventMappingReady       bool     `json:"modelRunnerEventMappingReady"`
	ModelRunnerBudgetBoundaryReady     bool     `json:"modelRunnerBudgetBoundaryReady"`
	ModelRunnerCancelBoundaryReady     bool     `json:"modelRunnerCancelBoundaryReady"`
	ModelRunnerContractSummaryCount    int      `json:"modelRunnerContractSummaryCount"`
	ModelRunnerContractInvokesModel    bool     `json:"modelRunnerContractInvokesModel"`
	CallsModelRunner                   bool     `json:"callsModelRunner"`
	StartsModelRunner                  bool     `json:"startsModelRunner"`
	ModelExecutionStartEnabled         bool     `json:"modelExecutionStartEnabled"`
	EmitsModelOutputContent            bool     `json:"emitsModelOutputContent"`
	Redacted                           bool     `json:"redacted"`
	ExecutesPrompt                     bool     `json:"executesPrompt"`
	ExecutesTools                      bool     `json:"executesTools"`
	WritesFiles                        bool     `json:"writesFiles"`
	StoresPromptContent                bool     `json:"storesPromptContent"`
	StoresMessageBody                  bool     `json:"storesMessageBody"`
	StoresEventData                    bool     `json:"storesEventData"`
	StoresAuditInput                   bool     `json:"storesAuditInput"`
	StoresRunnerInput                  bool     `json:"storesRunnerInput"`
	StoresModelInput                   bool     `json:"storesModelInput"`
	StoresModelRunnerRequest           bool     `json:"storesModelRunnerRequest"`
	StoresModelRunnerResponse          bool     `json:"storesModelRunnerResponse"`
	StoresModelRunnerEventPayload      bool     `json:"storesModelRunnerEventPayload"`
	StoresToolOutput                   bool     `json:"storesToolOutput"`
	StoresRawInput                     bool     `json:"storesRawInput"`
	StoresRawOutput                    bool     `json:"storesRawOutput"`
	StoresUsageCost                    bool     `json:"storesUsageCost"`
	StoresDiffContent                  bool     `json:"storesDiffContent"`
	StoresFileContent                  bool     `json:"storesFileContent"`
	StoresStdoutStderr                 bool     `json:"storesStdoutStderr"`
}

type ACPModelRunnerContractFixture struct{}

type modelRunnerContractSnapshot struct {
	ModelRunnerContractMode               string
	ModelRunnerContractReady              bool
	ModelRunnerContractFixtureSkeleton    bool
	ModelRunnerInputContractReady         bool
	ModelRunnerOutputContractReady        bool
	ModelRunnerEventMappingReady          bool
	ModelRunnerBudgetBoundaryReady        bool
	ModelRunnerCancelBoundaryReady        bool
	ModelRunnerContractBlockedReasonCount int
	ModelRunnerContractSummaryCount       int
	ModelRunnerContractInvokesModel       bool
	CallsModelRunner                      bool
	StartsModelRunner                     bool
	ModelExecutionStartEnabled            bool
	EmitsModelOutputContent               bool
	StoresRunnerInput                     bool
	StoresModelInput                      bool
	StoresModelRunnerRequest              bool
	StoresModelRunnerResponse             bool
	StoresModelRunnerEventPayload         bool
}

func NewACPModelRunnerContractFixture() ACPModelRunnerContractFixture {
	return ACPModelRunnerContractFixture{}
}

func (g ACPModelRunnerContractFixture) Evaluate(request ACPModelRunnerContractRequest) (ACPModelRunnerContractReport, error) {
	if request.MaxTurnRequests < 0 {
		return ACPModelRunnerContractReport{}, errors.New("maxTurnRequests cannot be negative")
	}
	if request.MaxOutputTokens < 0 {
		return ACPModelRunnerContractReport{}, errors.New("maxOutputTokens cannot be negative")
	}
	blockedReasons := []string{
		"model_runner_invocation_disabled",
		"model_runner_request_storage_disabled",
		"model_runner_response_storage_disabled",
	}
	return ACPModelRunnerContractReport{
		Mode:                               "non_executing_model_runner_contract_fixture",
		SessionID:                          sanitizeUpdateIdentifier(request.SessionID),
		AdapterRunID:                       sanitizeUpdateIdentifier(request.AdapterRunID),
		Source:                             normalizeACPReportSource(request.Source),
		Readiness:                          "fixture_ready",
		Ready:                              true,
		SafeSummary:                        "model runner contract fixture skeleton ready",
		BlockedReasons:                     blockedReasons,
		MaxTurnRequests:                    request.MaxTurnRequests,
		MaxOutputTokens:                    request.MaxOutputTokens,
		ModelRunnerContractReady:           true,
		ModelRunnerContractFixtureSkeleton: true,
		ModelRunnerInputContractReady:      true,
		ModelRunnerOutputContractReady:     true,
		ModelRunnerEventMappingReady:       true,
		ModelRunnerBudgetBoundaryReady:     true,
		ModelRunnerCancelBoundaryReady:     true,
		ModelRunnerContractSummaryCount:    1,
		ModelRunnerContractInvokesModel:    false,
		CallsModelRunner:                   false,
		StartsModelRunner:                  false,
		ModelExecutionStartEnabled:         false,
		EmitsModelOutputContent:            false,
		Redacted:                           true,
		ExecutesPrompt:                     false,
		ExecutesTools:                      false,
		WritesFiles:                        false,
		StoresRunnerInput:                  false,
		StoresModelInput:                   false,
		StoresModelRunnerRequest:           false,
		StoresModelRunnerResponse:          false,
		StoresModelRunnerEventPayload:      false,
	}, nil
}

func (s *Server) NewModelRunnerContractReport(request ACPModelRunnerContractRequest) (ACPModelRunnerContractReport, error) {
	sessionID := strings.TrimSpace(request.SessionID)
	if sessionID != "" && !s.hasSession(sessionID) {
		return ACPModelRunnerContractReport{}, errors.New("sessionId is unknown")
	}
	if sessionID != "" && strings.TrimSpace(request.AdapterRunID) != "" {
		s.mu.Lock()
		run, ok := s.activeRuns[sessionID]
		s.mu.Unlock()
		if !ok || run.ID != sanitizeUpdateIdentifier(request.AdapterRunID) {
			return ACPModelRunnerContractReport{}, errors.New("adapterRunId does not match active prompt run")
		}
	}
	return NewACPModelRunnerContractFixture().Evaluate(request)
}

func newModelRunnerContractSnapshot(sessionID, runID string) modelRunnerContractSnapshot {
	report, err := NewACPModelRunnerContractFixture().Evaluate(ACPModelRunnerContractRequest{
		SessionID:    sessionID,
		AdapterRunID: runID,
		Source:       MethodSessionPrompt,
	})
	if err != nil {
		return modelRunnerContractSnapshot{ModelRunnerContractMode: "non_executing_model_runner_contract_fixture"}
	}
	return modelRunnerContractSnapshot{
		ModelRunnerContractMode:               report.Mode,
		ModelRunnerContractReady:              report.ModelRunnerContractReady,
		ModelRunnerContractFixtureSkeleton:    report.ModelRunnerContractFixtureSkeleton,
		ModelRunnerInputContractReady:         report.ModelRunnerInputContractReady,
		ModelRunnerOutputContractReady:        report.ModelRunnerOutputContractReady,
		ModelRunnerEventMappingReady:          report.ModelRunnerEventMappingReady,
		ModelRunnerBudgetBoundaryReady:        report.ModelRunnerBudgetBoundaryReady,
		ModelRunnerCancelBoundaryReady:        report.ModelRunnerCancelBoundaryReady,
		ModelRunnerContractBlockedReasonCount: len(report.BlockedReasons),
		ModelRunnerContractSummaryCount:       report.ModelRunnerContractSummaryCount,
		ModelRunnerContractInvokesModel:       report.ModelRunnerContractInvokesModel,
		CallsModelRunner:                      report.CallsModelRunner,
		StartsModelRunner:                     report.StartsModelRunner,
		ModelExecutionStartEnabled:            report.ModelExecutionStartEnabled,
		EmitsModelOutputContent:               report.EmitsModelOutputContent,
		StoresRunnerInput:                     report.StoresRunnerInput,
		StoresModelInput:                      report.StoresModelInput,
		StoresModelRunnerRequest:              report.StoresModelRunnerRequest,
		StoresModelRunnerResponse:             report.StoresModelRunnerResponse,
		StoresModelRunnerEventPayload:         report.StoresModelRunnerEventPayload,
	}
}
