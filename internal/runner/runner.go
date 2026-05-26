package runner

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/alaric-ai/alaric/internal/types"
)

// Kind identifies the execution backend behind a runner.
type Kind string

const (
	KindLocal    Kind = "local"
	KindWorktree Kind = "worktree"
	KindCloud    Kind = "cloud"
)

// EventType is the normalized event stream emitted by a runner.
type EventType string

const (
	EventPrepared      EventType = "prepared"
	EventStarted       EventType = "started"
	EventContentDelta  EventType = "content_delta"
	EventToolCall      EventType = "tool_call"
	EventToolResult    EventType = "tool_result"
	EventArtifactReady EventType = "artifact_ready"
	EventCompleted     EventType = "completed"
	EventFailed        EventType = "failed"
	EventCleanup       EventType = "cleanup"
)

// Status describes the terminal outcome of a run.
type Status string

const (
	StatusCompleted Status = "completed"
	StatusFailed    Status = "failed"
	StatusCanceled  Status = "canceled"
	StatusSkipped   Status = "skipped"
)

// Spec is the stable request contract for local, worktree, and future cloud runners.
type Spec struct {
	ID          string          `json:"id,omitempty"`
	SessionID   string          `json:"session_id,omitempty"`
	ThreadID    string          `json:"thread_id,omitempty"`
	Kind        Kind            `json:"kind"`
	WorkingDir  string          `json:"working_dir,omitempty"`
	Prompt      string          `json:"prompt"`
	Messages    []types.Message `json:"messages,omitempty"`
	Metadata    map[string]any  `json:"metadata,omitempty"`
	Environment Environment     `json:"environment,omitempty"`
}

// Environment captures the execution envelope without storing secret values.
type Environment struct {
	ProfileID       string   `json:"profile_id,omitempty"`
	AllowedCommands []string `json:"allowed_commands,omitempty"`
	DeniedCommands  []string `json:"denied_commands,omitempty"`
	ValidationIDs   []string `json:"validation_ids,omitempty"`
	SensitiveRules  []string `json:"sensitive_rules,omitempty"`
}

// Prepared is returned after a runner has reserved local resources.
type Prepared struct {
	RunID      string         `json:"run_id"`
	Kind       Kind           `json:"kind"`
	WorkingDir string         `json:"working_dir,omitempty"`
	Metadata   map[string]any `json:"metadata,omitempty"`
	StartedAt  time.Time      `json:"started_at,omitempty"`
}

// Event is the normalized stream unit for UI and audit replay.
type Event struct {
	Type      EventType      `json:"type"`
	RunID     string         `json:"run_id,omitempty"`
	Message   string         `json:"message,omitempty"`
	Data      map[string]any `json:"data,omitempty"`
	CreatedAt time.Time      `json:"created_at"`
}

// Artifact summarizes the output collected after a run.
type Artifact struct {
	RunID        string    `json:"run_id"`
	Status       Status    `json:"status"`
	Summary      string    `json:"summary,omitempty"`
	DiffStat     string    `json:"diff_stat,omitempty"`
	DiffFiles    []string  `json:"diff_files,omitempty"`
	TestOutput   string    `json:"test_output,omitempty"`
	ErrorMessage string    `json:"error_message,omitempty"`
	Worktree     string    `json:"worktree,omitempty"`
	StartedAt    time.Time `json:"started_at,omitempty"`
	FinishedAt   time.Time `json:"finished_at,omitempty"`
}

// Result is the terminal response from Run.
type Result struct {
	RunID    string          `json:"run_id"`
	Status   Status          `json:"status"`
	Messages []types.Message `json:"messages,omitempty"`
	Artifact Artifact        `json:"artifact"`
}

// Runner is the minimal execution interface shared by local, worktree, and cloud adapters.
type Runner interface {
	Kind() Kind
	Prepare(context.Context, Spec) (Prepared, error)
	Run(context.Context, Prepared, Spec) (Result, error)
	Events() <-chan Event
	CollectArtifacts(context.Context, Prepared) (Artifact, error)
	Cleanup(context.Context, Prepared) error
}

// UnavailableReason classifies why a runner cannot execute.
type UnavailableReason string

const (
	UnavailableNotConfigured  UnavailableReason = "not_configured"
	UnavailableNotImplemented UnavailableReason = "not_implemented"
	UnavailablePermission     UnavailableReason = "permission_denied"
	UnavailableCapacity       UnavailableReason = "capacity_unavailable"
)

// UnavailableError is returned by adapters that cannot currently execute.
type UnavailableError struct {
	Kind   Kind              `json:"kind"`
	Reason UnavailableReason `json:"reason"`
	Detail string            `json:"detail,omitempty"`
}

func (e UnavailableError) Error() string {
	if e.Detail == "" {
		return fmt.Sprintf("%s runner unavailable: %s", e.Kind, e.Reason)
	}
	return fmt.Sprintf("%s runner unavailable: %s: %s", e.Kind, e.Reason, e.Detail)
}

// ValidateSpec checks the minimal contract before a runner prepares work.
func ValidateSpec(spec Spec) error {
	if spec.Kind == "" {
		return fmt.Errorf("runner kind required")
	}
	switch spec.Kind {
	case KindLocal, KindWorktree, KindCloud:
	default:
		return fmt.Errorf("unsupported runner kind: %s", spec.Kind)
	}
	if strings.TrimSpace(spec.Prompt) == "" && len(spec.Messages) == 0 {
		return fmt.Errorf("runner prompt or messages required")
	}
	return nil
}
