package runner

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/alaric-ai/alaric/internal/harness"
	"github.com/alaric-ai/alaric/internal/safego"
	"github.com/alaric-ai/alaric/internal/types"
	"github.com/alaric-ai/alaric/internal/vault"
)

// LocalHarness is the existing local execution shape adapted by LocalRunner.
type LocalHarness interface {
	Run(context.Context, []types.Message) ([]types.Message, error)
	Events() <-chan harness.Event
	CloseEvents()
}

// LocalHarnessFactory creates the concrete local harness for a runner spec.
type LocalHarnessFactory func(context.Context, Spec) (LocalHarness, error)

// LocalRunner adapts the existing local harness execution path to the Runner contract.
type LocalRunner struct {
	factory LocalHarnessFactory
	events  chan Event
	now     func() time.Time

	mu        sync.Mutex
	artifacts map[string]Artifact
}

// NewLocalRunner creates a runner adapter around the existing local harness path.
func NewLocalRunner(factory LocalHarnessFactory) *LocalRunner {
	return &LocalRunner{
		factory:   factory,
		events:    make(chan Event, 64),
		now:       time.Now,
		artifacts: map[string]Artifact{},
	}
}

func (r *LocalRunner) Kind() Kind { return KindLocal }

func (r *LocalRunner) Prepare(ctx context.Context, spec Spec) (Prepared, error) {
	if err := ValidateSpec(spec); err != nil {
		return Prepared{}, err
	}
	if spec.Kind != KindLocal {
		return Prepared{}, fmt.Errorf("local runner cannot prepare %s", spec.Kind)
	}
	runID := spec.ID
	if runID == "" {
		runID = "local-" + r.now().Format("20060102150405.000000000")
	}
	prepared := Prepared{
		RunID:      runID,
		Kind:       KindLocal,
		WorkingDir: spec.WorkingDir,
		Metadata:   cloneMetadata(spec.Metadata),
		StartedAt:  r.now(),
	}
	r.emit(ctx, Event{Type: EventPrepared, RunID: prepared.RunID, Message: "local runner prepared"})
	return prepared, nil
}

func (r *LocalRunner) Run(ctx context.Context, prepared Prepared, spec Spec) (Result, error) {
	if r.factory == nil {
		return Result{}, UnavailableError{Kind: KindLocal, Reason: UnavailableNotConfigured, Detail: "local harness factory not configured"}
	}
	if err := ValidateSpec(spec); err != nil {
		return Result{}, err
	}
	if prepared.RunID == "" {
		return Result{}, fmt.Errorf("prepared run_id required")
	}
	startedAt := r.now()
	r.emit(ctx, Event{Type: EventStarted, RunID: prepared.RunID, Message: "local runner started"})

	h, err := r.factory(ctx, spec)
	if err != nil {
		artifact := Artifact{RunID: prepared.RunID, Status: StatusFailed, ErrorMessage: vault.ScrubSecrets(err.Error()), StartedAt: startedAt, FinishedAt: r.now()}
		r.storeArtifact(artifact)
		r.emit(ctx, Event{Type: EventFailed, RunID: prepared.RunID, Message: vault.ScrubSecrets(err.Error())})
		return Result{RunID: prepared.RunID, Status: StatusFailed, Artifact: artifact}, err
	}
	forwardDone := make(chan struct{})
	safego.Go("runner.forward_events", func() {
		defer close(forwardDone)
		r.forwardHarnessEvents(ctx, prepared.RunID, h.Events())
	})

	messages := spec.Messages
	if len(messages) == 0 {
		messages = []types.Message{{
			Role:  types.RoleUser,
			Parts: []types.ContentPart{types.TextContent{Text: spec.Prompt}},
		}}
	}
	finalMessages, runErr := h.Run(ctx, messages)
	runStats := localHarnessRunStats(h)
	h.CloseEvents()
	<-forwardDone

	status := StatusCompleted
	if runErr != nil {
		status = StatusFailed
	}
	artifact := Artifact{
		RunID:        prepared.RunID,
		Status:       status,
		Summary:      firstAssistantText(finalMessages),
		StartedAt:    startedAt,
		FinishedAt:   r.now(),
		Worktree:     prepared.WorkingDir,
		ErrorMessage: vault.ScrubSecrets(errorString(runErr)),
	}
	r.storeArtifact(artifact)
	if runErr != nil {
		r.emit(ctx, Event{Type: EventFailed, RunID: prepared.RunID, Message: vault.ScrubSecrets(runErr.Error())})
		return Result{RunID: prepared.RunID, Status: status, Messages: finalMessages, Artifact: artifact, RunStats: runStats}, runErr
	}
	r.emit(ctx, Event{Type: EventCompleted, RunID: prepared.RunID, Message: "local runner completed"})
	return Result{RunID: prepared.RunID, Status: status, Messages: finalMessages, Artifact: artifact, RunStats: runStats}, nil
}

type localHarnessRunStatsProvider interface {
	RunStats() harness.RunStats
}

func localHarnessRunStats(h LocalHarness) harness.RunStats {
	provider, ok := h.(localHarnessRunStatsProvider)
	if !ok || provider == nil {
		return harness.RunStats{}
	}
	return provider.RunStats()
}

func (r *LocalRunner) Events() <-chan Event {
	return r.events
}

func (r *LocalRunner) CollectArtifacts(ctx context.Context, prepared Prepared) (Artifact, error) {
	if prepared.RunID == "" {
		return Artifact{}, fmt.Errorf("prepared run_id required")
	}
	r.mu.Lock()
	artifact, ok := r.artifacts[prepared.RunID]
	r.mu.Unlock()
	if !ok {
		return Artifact{RunID: prepared.RunID, Status: StatusSkipped, Worktree: prepared.WorkingDir}, nil
	}
	return artifact, nil
}

func (r *LocalRunner) Cleanup(ctx context.Context, prepared Prepared) error {
	r.emit(ctx, Event{Type: EventCleanup, RunID: prepared.RunID, Message: "local runner cleanup complete"})
	return nil
}

func (r *LocalRunner) forwardHarnessEvents(ctx context.Context, runID string, events <-chan harness.Event) {
	for event := range events {
		converted := harnessEventToRunnerEvent(runID, event, r.now())
		r.emit(ctx, converted)
	}
}

func (r *LocalRunner) emit(ctx context.Context, event Event) {
	if event.CreatedAt.IsZero() {
		event.CreatedAt = r.now()
	}
	select {
	case r.events <- event:
	case <-ctx.Done():
	default:
		slog.Warn("runner.local: event dropped, channel full", "event_type", event.Type)
	}
}

func (r *LocalRunner) storeArtifact(artifact Artifact) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.artifacts[artifact.RunID] = artifact
}

func harnessEventToRunnerEvent(runID string, event harness.Event, createdAt time.Time) Event {
	out := Event{RunID: runID, CreatedAt: createdAt}
	switch event.Type {
	case harness.EventToolCall:
		out.Type = EventToolCall
	case harness.EventToolResult:
		out.Type = EventToolResult
	case harness.EventContentDelta:
		out.Type = EventContentDelta
	case harness.EventError, harness.EventBudgetExceeded:
		out.Type = EventFailed
	case harness.EventTurnComplete:
		out.Type = EventCompleted
	default:
		out.Type = EventType(event.Type)
	}
	out.Data = map[string]any{"harness_event": string(event.Type), "data": event.Data}
	return out
}

func firstAssistantText(messages []types.Message) string {
	for i := len(messages) - 1; i >= 0; i-- {
		if messages[i].Role != types.RoleAssistant {
			continue
		}
		for _, part := range messages[i].Parts {
			if text, ok := part.(types.TextContent); ok {
				return text.Text
			}
		}
	}
	return ""
}

func errorString(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

func cloneMetadata(metadata map[string]any) map[string]any {
	if metadata == nil {
		return nil
	}
	out := make(map[string]any, len(metadata))
	for key, value := range metadata {
		out[key] = value
	}
	return out
}
