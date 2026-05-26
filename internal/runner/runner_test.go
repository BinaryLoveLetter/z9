package runner

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestValidateSpec(t *testing.T) {
	tests := []struct {
		name    string
		spec    Spec
		wantErr string
	}{
		{
			name:    "valid local prompt",
			spec:    Spec{Kind: KindLocal, Prompt: "run task"},
			wantErr: "",
		},
		{
			name:    "missing kind",
			spec:    Spec{Prompt: "run task"},
			wantErr: "kind required",
		},
		{
			name:    "unsupported kind",
			spec:    Spec{Kind: Kind("remote"), Prompt: "run task"},
			wantErr: "unsupported runner kind",
		},
		{
			name:    "missing work",
			spec:    Spec{Kind: KindWorktree},
			wantErr: "prompt or messages required",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateSpec(tt.spec)
			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("ValidateSpec returned error: %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("ValidateSpec error = %v, want containing %q", err, tt.wantErr)
			}
		})
	}
}

func TestUnavailableErrorClassifiesRunnerFailure(t *testing.T) {
	err := UnavailableError{Kind: KindCloud, Reason: UnavailableNotConfigured, Detail: "missing endpoint"}
	if !strings.Contains(err.Error(), "cloud") || !strings.Contains(err.Error(), "not_configured") {
		t.Fatalf("unexpected error string: %s", err.Error())
	}
	var unavailable UnavailableError
	if !errors.As(err, &unavailable) {
		t.Fatalf("UnavailableError should support errors.As")
	}
	if unavailable.Reason != UnavailableNotConfigured {
		t.Fatalf("reason = %s", unavailable.Reason)
	}
}

func TestRunnerInterfaceCompileContract(t *testing.T) {
	var _ Runner = fakeRunner{}
}

type fakeRunner struct{}

func (fakeRunner) Kind() Kind { return KindLocal }

func (fakeRunner) Prepare(context.Context, Spec) (Prepared, error) {
	return Prepared{RunID: "run-1", Kind: KindLocal}, nil
}

func (fakeRunner) Run(context.Context, Prepared, Spec) (Result, error) {
	return Result{RunID: "run-1", Status: StatusCompleted}, nil
}

func (fakeRunner) Events() <-chan Event {
	ch := make(chan Event)
	close(ch)
	return ch
}

func (fakeRunner) CollectArtifacts(context.Context, Prepared) (Artifact, error) {
	return Artifact{RunID: "run-1", Status: StatusCompleted}, nil
}

func (fakeRunner) Cleanup(context.Context, Prepared) error {
	return nil
}
