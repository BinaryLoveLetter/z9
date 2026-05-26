package runner

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestCloudStubRunnerPrepareReturnsUnavailable(t *testing.T) {
	r := NewCloudStubRunner(UnavailableNotConfigured, "missing cloud endpoint")
	prepared, err := r.Prepare(context.Background(), Spec{ID: "cloud-1", Kind: KindCloud, Prompt: "run remotely"})
	var unavailable UnavailableError
	if !errors.As(err, &unavailable) {
		t.Fatalf("expected UnavailableError, got %v", err)
	}
	if unavailable.Reason != UnavailableNotConfigured || unavailable.Detail != "missing cloud endpoint" {
		t.Fatalf("unexpected unavailable error: %#v", unavailable)
	}
	if prepared.RunID != "cloud-1" || prepared.Kind != KindCloud {
		t.Fatalf("unexpected prepared value: %#v", prepared)
	}
	events := drainRunnerEvents(r.Events())
	if !hasRunnerEvent(events, EventFailed) {
		t.Fatalf("expected failed event, got %#v", events)
	}
}

func TestCloudStubRunnerRunAndCollectArtifactsDoNotExecute(t *testing.T) {
	r := NewCloudStubRunner(UnavailableNotImplemented, "cloud runner is planned but not implemented")
	prepared := Prepared{RunID: "cloud-2", Kind: KindCloud}
	result, err := r.Run(context.Background(), prepared, Spec{Kind: KindCloud, Prompt: "run remotely"})
	var unavailable UnavailableError
	if !errors.As(err, &unavailable) {
		t.Fatalf("expected unavailable run error, got %v", err)
	}
	if result.Status != StatusSkipped || result.Artifact.Status != StatusSkipped {
		t.Fatalf("cloud stub should skip execution, got %#v", result)
	}
	artifact, err := r.CollectArtifacts(context.Background(), prepared)
	if !errors.As(err, &unavailable) {
		t.Fatalf("expected unavailable artifact error, got %v", err)
	}
	if artifact.Status != StatusSkipped || !strings.Contains(artifact.ErrorMessage, "not_implemented") {
		t.Fatalf("unexpected artifact: %#v", artifact)
	}
}

func TestCloudStubRunnerRejectsNonCloudSpec(t *testing.T) {
	r := NewCloudStubRunner("", "")
	_, err := r.Prepare(context.Background(), Spec{Kind: KindLocal, Prompt: "run locally"})
	var unavailable UnavailableError
	if !errors.As(err, &unavailable) {
		t.Fatalf("expected unavailable error, got %v", err)
	}
	if unavailable.Reason != UnavailablePermission {
		t.Fatalf("reason = %s", unavailable.Reason)
	}
}

func TestCloudStubRunnerDefaults(t *testing.T) {
	r := NewCloudStubRunner("", "")
	_, err := r.Run(context.Background(), Prepared{RunID: "cloud-3"}, Spec{Kind: KindCloud, Prompt: "run"})
	var unavailable UnavailableError
	if !errors.As(err, &unavailable) {
		t.Fatalf("expected unavailable error, got %v", err)
	}
	if unavailable.Reason != UnavailableNotConfigured || unavailable.Detail == "" {
		t.Fatalf("unexpected default unavailable error: %#v", unavailable)
	}
}
