package runner

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/alaric-ai/alaric/internal/types"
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
		{
			name: "invalid environment",
			spec: Spec{
				Kind:   KindLocal,
				Prompt: "run task",
				Environment: Environment{Package: EnvironmentPackage{
					Version: 2,
					Repository: EnvironmentRepository{
						WorkingDir: t.TempDir(),
					},
				}},
			},
			wantErr: "environment package version",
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

func TestBuildEnvironmentPackageFromProfileAndPolicy(t *testing.T) {
	workingDir := t.TempDir()
	profile := types.EnvironmentProfile{
		ID:              "profile-1",
		Name:            "默认环境",
		WorkingDir:      workingDir,
		SandboxLevel:    types.SandboxLevelPolicy,
		NetworkAllowed:  false,
		ReadablePaths:   []string{workingDir},
		WritablePaths:   []string{workingDir},
		DeniedPaths:     []string{".env"},
		AllowedCommands: []string{"go", "npm", "go"},
		DeniedCommands:  []string{"sudo"},
		PackageManagers: []types.PackageManager{types.PackageManagerGo, types.PackageManagerNpm},
		Commands: []types.EnvironmentCommand{
			{Category: "test", Label: "Go test", Command: "go test ./...", Source: "go.mod", Confidence: "high"},
			{Category: "build", Label: "Frontend build", Command: "npm run build", WorkingDir: "frontend", Source: "package.json", Confidence: "high"},
		},
	}
	policy := map[string]any{
		"sensitive_rules": map[string]any{
			"deny_paths":       []any{".env", ".ssh/*"},
			"content_patterns": []any{"(?i)secret=SECRET_VALUE_FOR_TEST"},
			"secret_scanning":  true,
		},
	}
	commandSecret := strings.Join([]string{"sk", "runnercommand123456"}, "-")
	labelSecret := strings.Join([]string{"ghp", "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"}, "_")
	sourceSecret := "source_token=" + strings.Repeat("a", 20)
	profile.Commands = append(profile.Commands, types.EnvironmentCommand{
		Category:   "test",
		Label:      "Secret command " + labelSecret,
		Command:    "echo api_key=" + commandSecret,
		WorkingDir: "frontend/" + sourceSecret,
		Source:     sourceSecret,
	})

	pkg := BuildEnvironmentPackage(EnvironmentPackageInput{
		WorkingDir:     workingDir,
		GitBranch:      "master",
		DirtyFiles:     2,
		Profile:        profile,
		PolicySnapshot: policy,
	})

	if pkg.Version != 1 || pkg.Repository.WorkingDir == "" || pkg.Repository.Branch != "master" || pkg.Repository.DirtyFiles != 2 {
		t.Fatalf("repository package mismatch: %#v", pkg.Repository)
	}
	if pkg.Profile.ID != "profile-1" || pkg.Profile.SandboxLevel != "policy" || pkg.Profile.NetworkAllowed {
		t.Fatalf("profile package mismatch: %#v", pkg.Profile)
	}
	if !sameRunnerStrings(pkg.AllowedCommands, []string{"go", "npm"}) {
		t.Fatalf("allowed commands = %#v", pkg.AllowedCommands)
	}
	if len(pkg.Validation) != 3 || pkg.Validation[1].WorkingDir != "frontend" {
		t.Fatalf("validation commands = %#v", pkg.Validation)
	}
	if pkg.Validation[2].Command != "echo api_key=<redacted>" {
		t.Fatalf("validation command was not scrubbed: %q", pkg.Validation[2].Command)
	}
	if strings.Contains(pkg.Validation[2].Label, labelSecret) || strings.Contains(pkg.Validation[2].Source, sourceSecret) || strings.Contains(pkg.Validation[2].WorkingDir, sourceSecret) {
		t.Fatalf("validation metadata was not scrubbed: %#v", pkg.Validation[2])
	}
	if !pkg.SensitiveRules.SecretScanning || !sameRunnerStrings(pkg.SensitiveRules.DenyPaths, []string{".env", ".ssh/*"}) {
		t.Fatalf("sensitive rules = %#v", pkg.SensitiveRules)
	}
	if err := ValidateEnvironment(Environment{Package: pkg}); err != nil {
		t.Fatalf("ValidateEnvironment failed: %v", err)
	}
	encoded, err := json.Marshal(pkg)
	if err != nil {
		t.Fatalf("marshal package: %v", err)
	}
	encodedString := string(encoded)
	if strings.Contains(encodedString, "SECRET_VALUE_FOR_TEST") || strings.Contains(encodedString, commandSecret) || strings.Contains(encodedString, labelSecret) || strings.Contains(encodedString, sourceSecret) {
		t.Fatalf("environment package leaked secret fixture: %s", string(encoded))
	}
}

func TestValidateEnvironmentPackageRejectsIncompleteValidationCommand(t *testing.T) {
	err := ValidateEnvironment(Environment{Package: EnvironmentPackage{
		Version:    1,
		Repository: EnvironmentRepository{WorkingDir: t.TempDir()},
		Validation: []EnvironmentCommand{{Category: "test"}},
	}})
	if err == nil || !strings.Contains(err.Error(), "validation command required") {
		t.Fatalf("ValidateEnvironment error = %v", err)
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

func sameRunnerStrings(got []string, want []string) bool {
	if len(got) != len(want) {
		return false
	}
	counts := make(map[string]int, len(want))
	for _, value := range got {
		counts[value]++
	}
	for _, value := range want {
		if counts[value] == 0 {
			return false
		}
		counts[value]--
	}
	return true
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
