package runner

import (
	"context"
	"strings"
	"time"

	"github.com/alaric-ai/alaric/internal/vault"
)

// CloudStubRunner is an explicit non-executing placeholder for future cloud runners.
type CloudStubRunner struct {
	Reason UnavailableReason
	Detail string
	events chan Event
	now    func() time.Time
}

// NewCloudStubRunner creates a cloud runner that always reports unavailable.
func NewCloudStubRunner(reason UnavailableReason, detail string) *CloudStubRunner {
	if reason == "" {
		reason = UnavailableNotConfigured
	}
	if strings.TrimSpace(detail) == "" {
		detail = "cloud runner is not configured"
	}
	return &CloudStubRunner{
		Reason: reason,
		Detail: detail,
		events: make(chan Event, 8),
		now:    time.Now,
	}
}

func (r *CloudStubRunner) Kind() Kind { return KindCloud }

func (r *CloudStubRunner) Prepare(ctx context.Context, spec Spec) (Prepared, error) {
	if err := ValidateSpec(spec); err != nil {
		return Prepared{}, err
	}
	if spec.Kind != KindCloud {
		return Prepared{}, UnavailableError{Kind: KindCloud, Reason: UnavailablePermission, Detail: "cloud runner only accepts cloud specs"}
	}
	prepared := Prepared{
		RunID:      spec.ID,
		Kind:       KindCloud,
		WorkingDir: spec.WorkingDir,
		Metadata:   cloneMetadata(spec.Metadata),
		StartedAt:  r.now(),
	}
	if prepared.RunID == "" {
		prepared.RunID = "cloud-unavailable"
	}
	err := r.unavailable()
	r.emit(ctx, Event{Type: EventFailed, RunID: prepared.RunID, Message: vault.ScrubSecrets(err.Error()), Data: map[string]any{
		"reason": string(r.Reason),
		"detail": r.Detail,
	}})
	return prepared, err
}

func (r *CloudStubRunner) Run(ctx context.Context, prepared Prepared, spec Spec) (Result, error) {
	err := r.unavailable()
	artifact := Artifact{
		RunID:        prepared.RunID,
		Status:       StatusSkipped,
		ErrorMessage: vault.ScrubSecrets(err.Error()),
		StartedAt:    prepared.StartedAt,
		FinishedAt:   r.now(),
	}
	r.emit(ctx, Event{Type: EventFailed, RunID: prepared.RunID, Message: vault.ScrubSecrets(err.Error()), Data: map[string]any{
		"reason": string(r.Reason),
		"detail": r.Detail,
	}})
	return Result{RunID: prepared.RunID, Status: StatusSkipped, Artifact: artifact}, err
}

func (r *CloudStubRunner) Events() <-chan Event {
	return r.events
}

func (r *CloudStubRunner) CollectArtifacts(ctx context.Context, prepared Prepared) (Artifact, error) {
	err := r.unavailable()
	return Artifact{
		RunID:        prepared.RunID,
		Status:       StatusSkipped,
		ErrorMessage: vault.ScrubSecrets(err.Error()),
		StartedAt:    prepared.StartedAt,
		FinishedAt:   r.now(),
	}, err
}

func (r *CloudStubRunner) Cleanup(ctx context.Context, prepared Prepared) error {
	r.emit(ctx, Event{Type: EventCleanup, RunID: prepared.RunID, Message: "cloud runner cleanup skipped"})
	return nil
}

func (r *CloudStubRunner) unavailable() UnavailableError {
	return UnavailableError{Kind: KindCloud, Reason: r.Reason, Detail: r.Detail}
}

func (r *CloudStubRunner) emit(ctx context.Context, event Event) {
	if event.CreatedAt.IsZero() {
		event.CreatedAt = r.now()
	}
	select {
	case r.events <- event:
	case <-ctx.Done():
	default:
	}
}
