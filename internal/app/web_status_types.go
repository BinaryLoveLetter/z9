package app

import "time"

type webSessionRuntimeStats struct {
	MessageCount  int   `json:"message_count"`
	TurnCount     int   `json:"turn_count"`
	MaxTurns      int   `json:"max_turns"`
	TokensUsed    int64 `json:"tokens_used"`
	TokensLimit   int64 `json:"tokens_limit"`
	AgentThreads  int   `json:"agent_threads"`
	ToolCallCount int   `json:"tool_call_count"`
	ErrorCount    int   `json:"error_count"`
}

type webTestSummary struct {
	Command  string               `json:"command,omitempty"`
	Status   string               `json:"status"`
	Packages []webTestPackageInfo `json:"packages,omitempty"`
	Failures []string             `json:"failures,omitempty"`
}

type webTestPackageInfo struct {
	Package  string `json:"package"`
	Status   string `json:"status"`
	Duration string `json:"duration,omitempty"`
}

type webHistorySummary struct {
	TestRuns    []webHistoryTestRun    `json:"test_runs"`
	Diagnostics []webHistoryDiagnostic `json:"diagnostics"`
	UpdatedAt   int64                  `json:"updated_at,omitempty"`
}

type webHistoryTestRun struct {
	Command  string               `json:"command,omitempty"`
	Status   string               `json:"status"`
	Packages []webTestPackageInfo `json:"packages,omitempty"`
	Failures []string             `json:"failures,omitempty"`
	At       int64                `json:"at"`
}

type webHistoryDiagnostic struct {
	File     string `json:"file"`
	Line     int    `json:"line"`
	Column   int    `json:"column"`
	Severity string `json:"severity"`
	Message  string `json:"message"`
	At       int64  `json:"at"`
}

type webHistoryStoreFile struct {
	Version int               `json:"version"`
	Project string            `json:"project"`
	History webHistorySummary `json:"history"`
}

type webLogSummary struct {
	RecentErrors      []string `json:"recent_errors"`
	RecentPermissions int      `json:"recent_permissions"`
	LastPermission    string   `json:"last_permission,omitempty"`
	LastHook          string   `json:"last_hook,omitempty"`
}

type webCredentialSummary struct {
	Provider string `json:"provider"`
	EnvVar   string `json:"env_var,omitempty"`
	Source   string `json:"source"`
	Loaded   bool   `json:"loaded"`
	Message  string `json:"message"`
}

type webRuntimeLogEntry struct {
	Kind    string
	Message string
	At      time.Time
}
