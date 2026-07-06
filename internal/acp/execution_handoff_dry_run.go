package acp

import (
	"errors"
	"strings"
)

type ACPExecutionHandoffRequest struct {
	SessionID       string
	AdapterRunID    string
	Source          string
	MaxTurnRequests int
	ToolCallBudget  int
}

type ACPExecutionHandoffReport struct {
	Mode                             string   `json:"mode"`
	SessionID                        string   `json:"sessionId,omitempty"`
	AdapterRunID                     string   `json:"adapterRunId,omitempty"`
	Source                           string   `json:"source"`
	Readiness                        string   `json:"readiness"`
	Ready                            bool     `json:"ready"`
	SafeSummary                      string   `json:"safeSummary"`
	BlockedReasons                   []string `json:"blockedReasons"`
	MaxTurnRequests                  int      `json:"maxTurnRequests"`
	ToolCallBudget                   int      `json:"toolCallBudget"`
	ExecutionHandoffReady            bool     `json:"executionHandoffReady"`
	ExecutionHandoffDryRunSkeleton   bool     `json:"executionHandoffDryRunSkeleton"`
	RunnerHandoffPlanReady           bool     `json:"runnerHandoffPlanReady"`
	ModelExecutionHandoffReady       bool     `json:"modelExecutionHandoffReady"`
	ToolExecutionHandoffReady        bool     `json:"toolExecutionHandoffReady"`
	ExecutionBudgetBoundaryReady     bool     `json:"executionBudgetBoundaryReady"`
	ExecutionCancelBoundaryReady     bool     `json:"executionCancelBoundaryReady"`
	ExecutionPermissionBoundaryReady bool     `json:"executionPermissionBoundaryReady"`
	ExecutionHandoffSummaryCount     int      `json:"executionHandoffSummaryCount"`
	StartsModelRunner                bool     `json:"startsModelRunner"`
	StartsToolRunner                 bool     `json:"startsToolRunner"`
	ModelExecutionStartEnabled       bool     `json:"modelExecutionStartEnabled"`
	ToolExecutionStartEnabled        bool     `json:"toolExecutionStartEnabled"`
	CallsModelRunner                 bool     `json:"callsModelRunner"`
	CallsToolRunner                  bool     `json:"callsToolRunner"`
	Redacted                         bool     `json:"redacted"`
	ExecutesPrompt                   bool     `json:"executesPrompt"`
	ExecutesTools                    bool     `json:"executesTools"`
	WritesFiles                      bool     `json:"writesFiles"`
	StoresPromptContent              bool     `json:"storesPromptContent"`
	StoresMessageBody                bool     `json:"storesMessageBody"`
	StoresEventData                  bool     `json:"storesEventData"`
	StoresAuditInput                 bool     `json:"storesAuditInput"`
	StoresRunnerInput                bool     `json:"storesRunnerInput"`
	StoresModelInput                 bool     `json:"storesModelInput"`
	StoresToolInput                  bool     `json:"storesToolInput"`
	StoresExecutionHandoffPayload    bool     `json:"storesExecutionHandoffPayload"`
	StoresExecutionBudget            bool     `json:"storesExecutionBudget"`
	StoresToolOutput                 bool     `json:"storesToolOutput"`
	StoresRawInput                   bool     `json:"storesRawInput"`
	StoresRawOutput                  bool     `json:"storesRawOutput"`
	StoresUsageCost                  bool     `json:"storesUsageCost"`
	StoresDiffContent                bool     `json:"storesDiffContent"`
	StoresFileContent                bool     `json:"storesFileContent"`
	StoresStdoutStderr               bool     `json:"storesStdoutStderr"`
}

type ACPExecutionHandoffDryRun struct{}

type executionHandoffSnapshot struct {
	ExecutionHandoffMode               string
	ExecutionHandoffReady              bool
	ExecutionHandoffDryRunSkeleton     bool
	RunnerHandoffPlanReady             bool
	ModelExecutionHandoffReady         bool
	ToolExecutionHandoffReady          bool
	ExecutionBudgetBoundaryReady       bool
	ExecutionCancelBoundaryReady       bool
	ExecutionPermissionBoundaryReady   bool
	ExecutionHandoffBlockedReasonCount int
	ExecutionHandoffSummaryCount       int
	StartsModelRunner                  bool
	StartsToolRunner                   bool
	ModelExecutionStartEnabled         bool
	ToolExecutionStartEnabled          bool
	CallsModelRunner                   bool
	CallsToolRunner                    bool
	StoresRunnerInput                  bool
	StoresModelInput                   bool
	StoresToolInput                    bool
	StoresExecutionHandoffPayload      bool
	StoresExecutionBudget              bool
}

func NewACPExecutionHandoffDryRun() ACPExecutionHandoffDryRun {
	return ACPExecutionHandoffDryRun{}
}

func (g ACPExecutionHandoffDryRun) Evaluate(request ACPExecutionHandoffRequest) (ACPExecutionHandoffReport, error) {
	if request.MaxTurnRequests < 0 {
		return ACPExecutionHandoffReport{}, errors.New("maxTurnRequests cannot be negative")
	}
	if request.ToolCallBudget < 0 {
		return ACPExecutionHandoffReport{}, errors.New("toolCallBudget cannot be negative")
	}
	blockedReasons := []string{
		"model_execution_start_disabled",
		"tool_execution_start_disabled",
		"execution_handoff_payload_storage_disabled",
	}
	return ACPExecutionHandoffReport{
		Mode:                             "non_executing_execution_handoff_dry_run",
		SessionID:                        sanitizeUpdateIdentifier(request.SessionID),
		AdapterRunID:                     sanitizeUpdateIdentifier(request.AdapterRunID),
		Source:                           normalizeACPReportSource(request.Source),
		Readiness:                        "dry_run_ready",
		Ready:                            true,
		SafeSummary:                      "model/tool execution handoff dry-run skeleton ready",
		BlockedReasons:                   blockedReasons,
		MaxTurnRequests:                  request.MaxTurnRequests,
		ToolCallBudget:                   request.ToolCallBudget,
		ExecutionHandoffReady:            true,
		ExecutionHandoffDryRunSkeleton:   true,
		RunnerHandoffPlanReady:           true,
		ModelExecutionHandoffReady:       true,
		ToolExecutionHandoffReady:        true,
		ExecutionBudgetBoundaryReady:     true,
		ExecutionCancelBoundaryReady:     true,
		ExecutionPermissionBoundaryReady: true,
		ExecutionHandoffSummaryCount:     1,
		StartsModelRunner:                false,
		StartsToolRunner:                 false,
		ModelExecutionStartEnabled:       false,
		ToolExecutionStartEnabled:        false,
		CallsModelRunner:                 false,
		CallsToolRunner:                  false,
		Redacted:                         true,
		ExecutesPrompt:                   false,
		ExecutesTools:                    false,
		WritesFiles:                      false,
		StoresRunnerInput:                false,
		StoresModelInput:                 false,
		StoresToolInput:                  false,
		StoresExecutionHandoffPayload:    false,
		StoresExecutionBudget:            false,
	}, nil
}

func (s *Server) NewExecutionHandoffReport(request ACPExecutionHandoffRequest) (ACPExecutionHandoffReport, error) {
	sessionID := strings.TrimSpace(request.SessionID)
	if sessionID != "" && !s.hasSession(sessionID) {
		return ACPExecutionHandoffReport{}, errors.New("sessionId is unknown")
	}
	if sessionID != "" && strings.TrimSpace(request.AdapterRunID) != "" {
		s.mu.Lock()
		run, ok := s.activeRuns[sessionID]
		s.mu.Unlock()
		if !ok || run.ID != sanitizeUpdateIdentifier(request.AdapterRunID) {
			return ACPExecutionHandoffReport{}, errors.New("adapterRunId does not match active prompt run")
		}
	}
	return NewACPExecutionHandoffDryRun().Evaluate(request)
}

func newExecutionHandoffSnapshot(sessionID, runID string) executionHandoffSnapshot {
	report, err := NewACPExecutionHandoffDryRun().Evaluate(ACPExecutionHandoffRequest{
		SessionID:    sessionID,
		AdapterRunID: runID,
		Source:       MethodSessionPrompt,
	})
	if err != nil {
		return executionHandoffSnapshot{ExecutionHandoffMode: "non_executing_execution_handoff_dry_run"}
	}
	return executionHandoffSnapshot{
		ExecutionHandoffMode:               report.Mode,
		ExecutionHandoffReady:              report.ExecutionHandoffReady,
		ExecutionHandoffDryRunSkeleton:     report.ExecutionHandoffDryRunSkeleton,
		RunnerHandoffPlanReady:             report.RunnerHandoffPlanReady,
		ModelExecutionHandoffReady:         report.ModelExecutionHandoffReady,
		ToolExecutionHandoffReady:          report.ToolExecutionHandoffReady,
		ExecutionBudgetBoundaryReady:       report.ExecutionBudgetBoundaryReady,
		ExecutionCancelBoundaryReady:       report.ExecutionCancelBoundaryReady,
		ExecutionPermissionBoundaryReady:   report.ExecutionPermissionBoundaryReady,
		ExecutionHandoffBlockedReasonCount: len(report.BlockedReasons),
		ExecutionHandoffSummaryCount:       report.ExecutionHandoffSummaryCount,
		StartsModelRunner:                  report.StartsModelRunner,
		StartsToolRunner:                   report.StartsToolRunner,
		ModelExecutionStartEnabled:         report.ModelExecutionStartEnabled,
		ToolExecutionStartEnabled:          report.ToolExecutionStartEnabled,
		CallsModelRunner:                   report.CallsModelRunner,
		CallsToolRunner:                    report.CallsToolRunner,
		StoresRunnerInput:                  report.StoresRunnerInput,
		StoresModelInput:                   report.StoresModelInput,
		StoresToolInput:                    report.StoresToolInput,
		StoresExecutionHandoffPayload:      report.StoresExecutionHandoffPayload,
		StoresExecutionBudget:              report.StoresExecutionBudget,
	}
}
