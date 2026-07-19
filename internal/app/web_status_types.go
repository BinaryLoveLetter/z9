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
	TestRuns    []webHistoryTestRun     `json:"test_runs"`
	Diagnostics []webHistoryDiagnostic  `json:"diagnostics"`
	Process     []webProcessHealthPoint `json:"process,omitempty"`
	UpdatedAt   int64                   `json:"updated_at,omitempty"`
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

type webProcessHealthPoint struct {
	At               int64  `json:"at"`
	UptimeSeconds    int64  `json:"uptime_seconds"`
	Goroutines       int    `json:"goroutines"`
	HeapAllocBytes   uint64 `json:"heap_alloc_bytes"`
	RecentErrorCount int    `json:"recent_error_count"`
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

type webLocalEnvironmentSummary struct {
	Status       string                    `json:"status"`
	Summary      string                    `json:"summary"`
	NextAction   string                    `json:"next_action"`
	Tools        []webLocalToolStatus      `json:"tools"`
	ProviderEnvs []webProviderEnvVarStatus `json:"provider_envs"`
	Missing      []string                  `json:"missing,omitempty"`
}

type webDeepSeekLongSessionSummary struct {
	Active           bool     `json:"active"`
	Status           string   `json:"status"`
	Summary          string   `json:"summary"`
	NextAction       string   `json:"next_action"`
	Provider         string   `json:"provider,omitempty"`
	Model            string   `json:"model,omitempty"`
	ContextWindow    int64    `json:"context_window,omitempty"`
	SessionTokens    int64    `json:"session_tokens,omitempty"`
	ContextUsedRatio float64  `json:"context_used_ratio,omitempty"`
	Calls            int64    `json:"calls,omitempty"`
	InputTokens      int64    `json:"input_tokens,omitempty"`
	CacheReadTokens  int64    `json:"cache_read_tokens,omitempty"`
	CacheHitRate     float64  `json:"cache_hit_rate,omitempty"`
	Recommendations  []string `json:"recommendations"`
}

type webProcessHealthSummary struct {
	Status           string `json:"status"`
	Summary          string `json:"summary"`
	NextAction       string `json:"next_action"`
	StartedAt        int64  `json:"started_at,omitempty"`
	UptimeSeconds    int64  `json:"uptime_seconds"`
	Goroutines       int    `json:"goroutines"`
	AllocBytes       uint64 `json:"alloc_bytes"`
	SysBytes         uint64 `json:"sys_bytes"`
	HeapAllocBytes   uint64 `json:"heap_alloc_bytes"`
	RecentErrorCount int    `json:"recent_error_count"`
	HistoryCount     int    `json:"history_count"`
	GoroutineDelta   int    `json:"goroutine_delta"`
	HeapAllocDelta   int64  `json:"heap_alloc_delta"`
	TrendSummary     string `json:"trend_summary,omitempty"`
}

type webLocalToolStatus struct {
	Name     string `json:"name"`
	Required bool   `json:"required"`
	Found    bool   `json:"found"`
	Message  string `json:"message"`
}

type webProviderEnvVarStatus struct {
	Provider string `json:"provider"`
	EnvVar   string `json:"env_var"`
	Loaded   bool   `json:"loaded"`
	Current  bool   `json:"current,omitempty"`
}

type webRuntimeLogEntry struct {
	Kind    string
	Message string
	At      time.Time
}

type webRecoverySummary struct {
	Status              string                `json:"status"`
	Summary             string                `json:"summary"`
	NextAction          string                `json:"next_action"`
	StartedAt           int64                 `json:"started_at,omitempty"`
	LastSeenAt          int64                 `json:"last_seen_at,omitempty"`
	LastCleanShutdownAt int64                 `json:"last_clean_shutdown_at,omitempty"`
	LastAbnormalExitAt  int64                 `json:"last_abnormal_exit_at,omitempty"`
	LatestSession       *webRecoverySession   `json:"latest_session,omitempty"`
	InterruptedRuns     []webRecoveryRun      `json:"interrupted_runs"`
	ResumableGoals      []webRecoveryGoal     `json:"resumable_goals"`
	Automation          webRecoveryAutomation `json:"automation"`
}

type webRecoverySession struct {
	ID           string `json:"id"`
	Title        string `json:"title"`
	MessageCount int32  `json:"message_count"`
	UpdatedAt    int64  `json:"updated_at"`
}

type webRecoveryRun struct {
	SessionID       string                       `json:"session_id"`
	RunID           string                       `json:"run_id"`
	Status          string                       `json:"status"`
	Summary         string                       `json:"summary,omitempty"`
	UpdatedAt       int64                        `json:"updated_at,omitempty"`
	CanResume       bool                         `json:"can_resume,omitempty"`
	ConfirmRequired bool                         `json:"confirm_required,omitempty"`
	ResumeEndpoint  string                       `json:"resume_endpoint,omitempty"`
	Reason          string                       `json:"reason,omitempty"`
	Workspace       webRunRecoveryWorkspaceState `json:"workspace_state,omitempty"`
	Goal            webRunRecoveryGoalState      `json:"goal,omitempty"`
}

type webRecoveryGoal struct {
	ID          string `json:"id"`
	SessionID   string `json:"session_id,omitempty"`
	Description string `json:"description"`
	Status      string `json:"status"`
}

type webRecoveryAutomation struct {
	Enabled      int    `json:"enabled"`
	LastRunAt    string `json:"last_run_at,omitempty"`
	LastRunError string `json:"last_run_error,omitempty"`
}
