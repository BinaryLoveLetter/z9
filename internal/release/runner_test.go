package release

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestRunnerRunsSelectedChecksAndSkipsOthers(t *testing.T) {
	defs := []Definition{
		{ID: "ok", Title: "OK", Kind: KindShell, Command: "ok", Description: "ok"},
		{ID: "skip", Title: "Skip", Kind: KindShell, Command: "skip", Description: "skip"},
	}
	runner := Runner{
		Now: func() time.Time { return time.Unix(10, 0) },
		RunCommand: func(ctx context.Context, workingDir, command string) (string, error) {
			if command != "ok" {
				t.Fatalf("unexpected command: %s", command)
			}
			return "ok output", nil
		},
	}

	checklist := runner.Run(context.Background(), defs, "ok")
	if got := checklist.Find("ok"); got == nil || got.Status != StatusPassed {
		t.Fatalf("selected check should pass: %+v", got)
	}
	if got := checklist.Find("skip"); got == nil || got.Status != StatusSkipped {
		t.Fatalf("unselected check should be skipped: %+v", got)
	}
}

func TestRunnerBoundsAndScrubsFailingOutput(t *testing.T) {
	defs := []Definition{{ID: "fail", Title: "Fail", Kind: KindShell, Command: "fail", Description: "fail"}}
	runner := Runner{
		RunCommand: func(ctx context.Context, workingDir, command string) (string, error) {
			return strings.Repeat("line\n", 20) + "api_key=" + releaseTestSecretValue(), errors.New("failed")
		},
	}

	checklist := runner.Run(context.Background(), defs)
	run := checklist.Find("fail")
	if run == nil {
		t.Fatal("expected run")
	}
	if run.Status != StatusFailed {
		t.Fatalf("expected failed status, got %s", run.Status)
	}
	if strings.Contains(run.Summary, releaseTestSecretValue()) {
		t.Fatalf("summary leaked secret: %q", run.Summary)
	}
	if len(run.Summary) > 1300 {
		t.Fatalf("summary should be bounded, got %d chars", len(run.Summary))
	}
}

func releaseTestSecretValue() string {
	return "sk" + "-local-example-secret-value"
}

func TestDefaultRunCommandSupportsChainedCommands(t *testing.T) {
	dir := t.TempDir()
	nested := filepath.Join(dir, "nested")
	if err := os.Mkdir(nested, 0755); err != nil {
		t.Fatal(err)
	}

	out, err := defaultRunCommand(context.Background(), dir, "cd nested && echo ok")
	if err != nil {
		t.Fatalf("chained command should pass: %v output=%q", err, out)
	}
	if !strings.Contains(out, "ok") {
		t.Fatalf("unexpected output: %q", out)
	}
}

func TestRunnerSkipsGitDiffCheckOutsideGitRepo(t *testing.T) {
	defs := []Definition{{ID: "git-diff-check", Title: "Git diff check", Kind: KindShell, Command: "git diff --check", Description: "diff"}}
	checklist := Runner{WorkingDir: t.TempDir()}.Run(context.Background(), defs)
	run := checklist.Find("git-diff-check")
	if run == nil {
		t.Fatal("expected run")
	}
	if run.Status != StatusSkipped {
		t.Fatalf("expected git diff check to be skipped outside git repo, got %s summary=%q", run.Status, run.Summary)
	}
	if !strings.Contains(run.Summary, "not a git repository") {
		t.Fatalf("expected non-git summary, got %q", run.Summary)
	}
}

func TestRunnerActionSecretScanSkipsOutsideGitRepo(t *testing.T) {
	defs := []Definition{{ID: "secret-scan", Title: "Secret scan", Kind: KindAction, Description: "scan"}}
	runner := Runner{WorkingDir: t.TempDir()}

	checklist := runner.Run(context.Background(), defs)
	run := checklist.Find("secret-scan")
	if run == nil {
		t.Fatal("expected run")
	}
	if run.Status != StatusSkipped {
		t.Fatalf("expected secret scan to skip outside git repo, got %s summary=%q", run.Status, run.Summary)
	}
	if strings.Contains(strings.ToLower(run.Summary), "bearer ") || strings.Contains(run.Summary, "sk-") {
		t.Fatalf("secret scan summary should be scrubbed: %q", run.Summary)
	}
}

func TestRunnerActionSecretScanDetectsUnstagedDiffWithoutLeakingValue(t *testing.T) {
	dir := t.TempDir()
	runGit(t, dir, "init")
	runGit(t, dir, "config", "user.email", "test@example.com")
	runGit(t, dir, "config", "user.name", "Test")
	path := filepath.Join(dir, "config.txt")
	if err := os.WriteFile(path, []byte("safe=true\n"), 0600); err != nil {
		t.Fatal(err)
	}
	runGit(t, dir, "add", "config.txt")
	runGit(t, dir, "commit", "-m", "init")
	if err := os.WriteFile(path, []byte("api_key="+releaseTestSecretValue()+"\n"), 0600); err != nil {
		t.Fatal(err)
	}

	defs := []Definition{{ID: "secret-scan", Title: "Secret scan", Kind: KindAction, Description: "scan"}}
	checklist := Runner{WorkingDir: dir}.Run(context.Background(), defs)
	run := checklist.Find("secret-scan")
	if run == nil {
		t.Fatal("expected run")
	}
	if run.Status != StatusFailed {
		t.Fatalf("expected secret scan failure, got %s summary=%q", run.Status, run.Summary)
	}
	if strings.Contains(run.Summary, releaseTestSecretValue()) {
		t.Fatalf("summary leaked secret: %q", run.Summary)
	}
	if !strings.Contains(run.Summary, "unstaged diff") {
		t.Fatalf("expected unstaged diff finding, got %q", run.Summary)
	}
}

func TestRunnerProjectOnboardingSmokePassesForRepo(t *testing.T) {
	t.Setenv("DEEPSEEK_API_KEY", "configured-for-test")
	defs := []Definition{{ID: "project-onboarding-smoke", Title: "Project onboarding smoke", Kind: KindAction, Description: "project"}}
	checklist := Runner{WorkingDir: repoRoot(t)}.Run(context.Background(), defs)
	run := checklist.Find("project-onboarding-smoke")
	if run == nil {
		t.Fatal("expected run")
	}
	if run.Status != StatusPassed {
		t.Fatalf("expected project onboarding smoke to pass, got %s summary=%q", run.Status, run.Summary)
	}
	for _, want := range []string{"summary:", "pass working_dir:", "pass git:", "pass commands:", "npm run build:embed", "pass ignored_paths:", "pass permission_sandbox:"} {
		if !strings.Contains(run.Summary, want) {
			t.Fatalf("summary missing %q: %q", want, run.Summary)
		}
	}
	if !strings.Contains(run.Summary, "DEEPSEEK_API_KEY") {
		t.Fatalf("summary should include provider env var names, got %q", run.Summary)
	}
	if strings.Contains(run.Summary, "configured-for-test") {
		t.Fatalf("summary leaked provider env var value: %q", run.Summary)
	}
}

func TestRunnerProjectOnboardingSmokeHandlesNonGitDirectory(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "README.md"), []byte("temporary project"), 0600); err != nil {
		t.Fatal(err)
	}
	defs := []Definition{{ID: "project-onboarding-smoke", Title: "Project onboarding smoke", Kind: KindAction, Description: "project"}}
	checklist := Runner{WorkingDir: dir}.Run(context.Background(), defs)
	run := checklist.Find("project-onboarding-smoke")
	if run == nil {
		t.Fatal("expected run")
	}
	if run.Status != StatusPassed {
		t.Fatalf("expected non-git project smoke to pass with skips, got %s summary=%q", run.Status, run.Summary)
	}
	if !strings.Contains(run.Summary, "skip git: not a repository") {
		t.Fatalf("expected non-git downgrade in summary, got %q", run.Summary)
	}
	if !strings.Contains(run.Summary, "warn no common build or test commands detected") {
		t.Fatalf("expected command warning in summary, got %q", run.Summary)
	}
}

func TestRunnerProjectOnboardingSmokeWarnsForPartialSecretIgnores(t *testing.T) {
	dir := t.TempDir()
	runGit(t, dir, "init")
	runGit(t, dir, "config", "user.email", "test@example.com")
	runGit(t, dir, "config", "user.name", "Test")
	if err := os.WriteFile(filepath.Join(dir, "README.md"), []byte("temporary project"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".gitignore"), []byte(".env\n"), 0600); err != nil {
		t.Fatal(err)
	}
	runGit(t, dir, "add", "README.md", ".gitignore")
	runGit(t, dir, "commit", "-m", "init")

	defs := []Definition{{ID: "project-onboarding-smoke", Title: "Project onboarding smoke", Kind: KindAction, Description: "project"}}
	checklist := Runner{WorkingDir: dir}.Run(context.Background(), defs)
	run := checklist.Find("project-onboarding-smoke")
	if run == nil {
		t.Fatal("expected run")
	}
	if run.Status != StatusPassed {
		t.Fatalf("expected partial ignore coverage to warn without failing, got %s summary=%q", run.Status, run.Summary)
	}
	if strings.Contains(run.Summary, "pass ignored_paths:") {
		t.Fatalf("partial ignore coverage should not be reported as pass: %q", run.Summary)
	}
	if !strings.Contains(run.Summary, "warn some common local credential paths are not ignored") || !strings.Contains(run.Summary, ".env.local") {
		t.Fatalf("expected partial ignore warning, got %q", run.Summary)
	}
}

func TestGitIgnoresAllBatchesPathsIncludingLastItem(t *testing.T) {
	dir := t.TempDir()
	runGit(t, dir, "init")
	if err := os.WriteFile(filepath.Join(dir, ".gitignore"), []byte("*.pem\n*.pfx\n"), 0600); err != nil {
		t.Fatal(err)
	}

	got, err := (Runner{WorkingDir: dir}).gitIgnoresAll(context.Background(), "sample.pem", "sample.pfx")
	if err != nil {
		t.Fatalf("gitIgnoresAll: %v", err)
	}
	if strings.Join(got, ",") != "sample.pem,sample.pfx" {
		t.Fatalf("expected both ignored paths including final stdin item, got %#v", got)
	}
}

func TestSplitTrackedOnboardingPathsSeparatesRuntimeArtifacts(t *testing.T) {
	credentials, runtimeArtifacts := splitTrackedOnboardingPaths([]string{
		".alaric/settings.json",
		".Alaric/state.json",
		".env",
		"service-account-test.json",
	})
	if strings.Join(credentials, ",") != ".env,service-account-test.json" {
		t.Fatalf("unexpected credential paths: %#v", credentials)
	}
	if strings.Join(runtimeArtifacts, ",") != ".alaric/settings.json,.Alaric/state.json" {
		t.Fatalf("unexpected runtime artifact paths: %#v", runtimeArtifacts)
	}
}

func TestRunnerProjectOnboardingSmokeFailsForTrackedSensitiveConfig(t *testing.T) {
	dir := t.TempDir()
	runGit(t, dir, "init")
	runGit(t, dir, "config", "user.email", "test@example.com")
	runGit(t, dir, "config", "user.name", "Test")
	if err := os.WriteFile(filepath.Join(dir, ".alaric.toml"), []byte("permission_mode = \"default\"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	runGit(t, dir, "add", ".alaric.toml")
	runGit(t, dir, "commit", "-m", "track local config")

	defs := []Definition{{ID: "project-onboarding-smoke", Title: "Project onboarding smoke", Kind: KindAction, Description: "project"}}
	checklist := Runner{WorkingDir: dir}.Run(context.Background(), defs)
	run := checklist.Find("project-onboarding-smoke")
	if run == nil {
		t.Fatal("expected run")
	}
	if run.Status != StatusFailed {
		t.Fatalf("expected tracked local config to fail, got %s summary=%q", run.Status, run.Summary)
	}
	if !strings.Contains(run.Summary, "fail sensitive_files: tracked local credential path") {
		t.Fatalf("expected tracked sensitive file finding, got %q", run.Summary)
	}
}

func TestRunnerProjectOnboardingSmokeFailsForTrackedExtendedSensitivePath(t *testing.T) {
	dir := t.TempDir()
	runGit(t, dir, "init")
	runGit(t, dir, "config", "user.email", "test@example.com")
	runGit(t, dir, "config", "user.name", "Test")
	if err := os.WriteFile(filepath.Join(dir, "service-account-test.json"), []byte("{}\n"), 0600); err != nil {
		t.Fatal(err)
	}
	runGit(t, dir, "add", "-f", "service-account-test.json")
	runGit(t, dir, "commit", "-m", "track local credential")

	defs := []Definition{{ID: "project-onboarding-smoke", Title: "Project onboarding smoke", Kind: KindAction, Description: "project"}}
	checklist := Runner{WorkingDir: dir}.Run(context.Background(), defs)
	run := checklist.Find("project-onboarding-smoke")
	if run == nil {
		t.Fatal("expected run")
	}
	if run.Status != StatusFailed {
		t.Fatalf("expected tracked extended sensitive path to fail, got %s summary=%q", run.Status, run.Summary)
	}
	if !strings.Contains(run.Summary, "service-account-test.json") {
		t.Fatalf("expected tracked extended sensitive path in summary, got %q", run.Summary)
	}
}

func TestRunnerLocalRunnerPreflightSkipsWhenSettingDisabled(t *testing.T) {
	dir := t.TempDir()
	settingsDir := filepath.Join(dir, ".alaric")
	if err := os.MkdirAll(settingsDir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(settingsDir, "settings.json"), []byte(`{"local_runner_enabled":false}`), 0600); err != nil {
		t.Fatal(err)
	}
	defs := []Definition{{ID: "local-runner-preflight", Title: "Local runner preflight", Kind: KindAction, Description: "local runner"}}

	checklist := Runner{WorkingDir: dir}.Run(context.Background(), defs)

	run := checklist.Find("local-runner-preflight")
	if run == nil {
		t.Fatal("expected run")
	}
	if run.Status != StatusSkipped {
		t.Fatalf("expected preflight to skip when disabled, got %s summary=%q", run.Status, run.Summary)
	}
	for _, want := range []string{"local_runner_enabled=false", "environment_package: version=1", "decision: local runner disabled by current settings", "intentional or legacy configuration"} {
		if !strings.Contains(run.Summary, want) {
			t.Fatalf("summary missing %q: %q", want, run.Summary)
		}
	}
}

func TestRunnerLocalRunnerPreflightUsesEnabledDefaultWhenSettingsMissing(t *testing.T) {
	dir := t.TempDir()
	defs := []Definition{{ID: "local-runner-preflight", Title: "Local runner preflight", Kind: KindAction, Description: "local runner"}}

	checklist := Runner{WorkingDir: dir}.Run(context.Background(), defs)

	run := checklist.Find("local-runner-preflight")
	if run == nil {
		t.Fatal("expected run")
	}
	if run.Status != StatusPassed {
		t.Fatalf("expected missing settings to use the enabled default, got %s summary=%q", run.Status, run.Summary)
	}
	for _, want := range []string{"default local_runner_enabled=true", "decision: local runner enabled by default"} {
		if !strings.Contains(run.Summary, want) {
			t.Fatalf("summary missing %q: %q", want, run.Summary)
		}
	}
}

func TestRunnerLocalRunnerPreflightUsesEnabledDefaultWhenFieldMissing(t *testing.T) {
	dir := t.TempDir()
	settingsDir := filepath.Join(dir, ".alaric")
	if err := os.MkdirAll(settingsDir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(settingsDir, "settings.json"), []byte(`{"approval_mode":"manual"}`), 0600); err != nil {
		t.Fatal(err)
	}
	defs := []Definition{{ID: "local-runner-preflight", Title: "Local runner preflight", Kind: KindAction, Description: "local runner"}}

	checklist := Runner{WorkingDir: dir}.Run(context.Background(), defs)

	run := checklist.Find("local-runner-preflight")
	if run == nil || run.Status != StatusPassed {
		t.Fatalf("expected legacy settings without local_runner_enabled to use the enabled default: %#v", run)
	}
	if !strings.Contains(run.Summary, "local_runner_enabled=true") {
		t.Fatalf("summary should expose the effective enabled default: %q", run.Summary)
	}
}

func TestRunnerLocalRunnerPreflightPassesWhenSettingEnabled(t *testing.T) {
	dir := t.TempDir()
	settingsDir := filepath.Join(dir, ".alaric")
	if err := os.MkdirAll(settingsDir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(settingsDir, "settings.json"), []byte(`{"local_runner_enabled":true}`), 0600); err != nil {
		t.Fatal(err)
	}
	defs := []Definition{{ID: "local-runner-preflight", Title: "Local runner preflight", Kind: KindAction, Description: "local runner"}}

	checklist := Runner{WorkingDir: dir}.Run(context.Background(), defs)

	run := checklist.Find("local-runner-preflight")
	if run == nil {
		t.Fatal("expected run")
	}
	if run.Status != StatusPassed {
		t.Fatalf("expected preflight to pass when enabled, got %s summary=%q", run.Status, run.Summary)
	}
	for _, want := range []string{"local_runner_enabled=true", "validation_strategy: git-diff-check and secret-scan available", "ALARIC_LOCAL_RUNNER_SMOKE=1", "decision: local runner enabled by default"} {
		if !strings.Contains(run.Summary, want) {
			t.Fatalf("summary missing %q: %q", want, run.Summary)
		}
	}
}

func TestRunnerLocalRunnerSmokeRunsGatedGoSmoke(t *testing.T) {
	dir := t.TempDir()
	defs := []Definition{{ID: "local-runner-smoke", Title: "Local runner smoke", Kind: KindAction, Description: "local runner smoke"}}
	var gotCommand string
	runner := Runner{
		WorkingDir: dir,
		RunCommand: func(ctx context.Context, workingDir, command string) (string, error) {
			if workingDir != dir {
				t.Fatalf("unexpected working dir: %q", workingDir)
			}
			gotCommand = command
			return "ok TestWebStartLocalRunnerSmoke", nil
		},
	}

	checklist := runner.Run(context.Background(), defs, "local-runner-smoke")

	run := checklist.Find("local-runner-smoke")
	if run == nil {
		t.Fatal("expected run")
	}
	if run.Status != StatusPassed {
		t.Fatalf("expected local runner smoke to pass, got %s summary=%q", run.Status, run.Summary)
	}
	for _, want := range []string{"ALARIC_LOCAL_RUNNER_SMOKE", "TestWebStartLocalRunnerSmoke"} {
		if !strings.Contains(gotCommand, want) {
			t.Fatalf("command missing %q: %q", want, gotCommand)
		}
		if !strings.Contains(run.Summary, want) {
			t.Fatalf("summary missing %q: %q", want, run.Summary)
		}
	}
}

func TestRunnerLocalRunnerSmokeFailsWithoutLeakingOutput(t *testing.T) {
	dir := t.TempDir()
	defs := []Definition{{ID: "local-runner-smoke", Title: "Local runner smoke", Kind: KindAction, Description: "local runner smoke"}}
	runner := Runner{
		WorkingDir: dir,
		RunCommand: func(ctx context.Context, workingDir, command string) (string, error) {
			return "secret=LOCAL_RUNNER_SMOKE_TEST_VALUE", errors.New("failed")
		},
	}

	checklist := runner.Run(context.Background(), defs, "local-runner-smoke")

	run := checklist.Find("local-runner-smoke")
	if run == nil {
		t.Fatal("expected run")
	}
	if run.Status != StatusFailed {
		t.Fatalf("expected local runner smoke to fail, got %s summary=%q", run.Status, run.Summary)
	}
	if !strings.Contains(run.Summary, "fail local_runner_smoke") {
		t.Fatalf("expected failing smoke label in summary, got %q", run.Summary)
	}
	if strings.Contains(run.Summary, "LOCAL_RUNNER_SMOKE_TEST_VALUE") {
		t.Fatalf("summary leaked secret: %q", run.Summary)
	}
}

func TestRunnerLocalRunnerSmokeSkippedWhenNotSelected(t *testing.T) {
	dir := t.TempDir()
	defs := []Definition{
		{ID: "go-build", Title: "Go build", Kind: KindShell, Command: "go build ./...", Description: "build", Required: true},
		{ID: "local-runner-smoke", Title: "Local runner smoke", Kind: KindAction, Description: "local runner smoke", Required: false},
	}
	runner := Runner{
		WorkingDir: dir,
		RunCommand: func(ctx context.Context, workingDir, command string) (string, error) {
			if strings.Contains(command, "ALARIC_LOCAL_RUNNER_SMOKE") {
				t.Fatalf("local runner smoke should not run when unselected: %s", command)
			}
			return "ok", nil
		},
	}

	checklist := runner.Run(context.Background(), defs, "go-build")

	run := checklist.Find("local-runner-smoke")
	if run == nil {
		t.Fatal("expected run")
	}
	if run.Status != StatusSkipped || run.Summary != "not selected" {
		t.Fatalf("expected skipped optional smoke, got %+v", run)
	}
}

func TestRunnerFrontendUISmokeRunsScriptsInOrder(t *testing.T) {
	dir := t.TempDir()
	frontendDir := filepath.Join(dir, "frontend")
	if err := os.Mkdir(frontendDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(frontendDir, "package.json"), []byte(`{"scripts":{}}`), 0600); err != nil {
		t.Fatal(err)
	}
	defs := []Definition{{ID: "frontend-ui-smoke", Title: "Frontend UI smoke", Kind: KindAction, Description: "frontend"}}
	var commands []string
	runner := Runner{
		WorkingDir: dir,
		RunCommand: func(ctx context.Context, workingDir, command string) (string, error) {
			if workingDir != dir {
				t.Fatalf("unexpected working dir: %q", workingDir)
			}
			commands = append(commands, command)
			return "ok " + command, nil
		},
	}

	checklist := runner.Run(context.Background(), defs, "frontend-ui-smoke")

	run := checklist.Find("frontend-ui-smoke")
	if run == nil {
		t.Fatal("expected run")
	}
	if run.Status != StatusPassed {
		t.Fatalf("expected frontend smoke to pass, got %s summary=%q", run.Status, run.Summary)
	}
	wantCommands := []string{
		"cd frontend && npm run smoke:ui",
		"cd frontend && npm run smoke:run-details",
		"cd frontend && npm run smoke:left-tree",
	}
	if strings.Join(commands, "\n") != strings.Join(wantCommands, "\n") {
		t.Fatalf("unexpected commands:\n got %q\nwant %q", commands, wantCommands)
	}
	for _, want := range []string{"pass frontend: package.json detected", "pass smoke:ui", "pass smoke:run-details", "pass smoke:left-tree"} {
		if !strings.Contains(run.Summary, want) {
			t.Fatalf("summary missing %q: %q", want, run.Summary)
		}
	}
}

func TestRunnerFrontendUISmokeFailsWithoutLeakingOutput(t *testing.T) {
	dir := t.TempDir()
	frontendDir := filepath.Join(dir, "frontend")
	if err := os.Mkdir(frontendDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(frontendDir, "package.json"), []byte(`{"scripts":{}}`), 0600); err != nil {
		t.Fatal(err)
	}
	defs := []Definition{{ID: "frontend-ui-smoke", Title: "Frontend UI smoke", Kind: KindAction, Description: "frontend"}}
	runner := Runner{
		WorkingDir: dir,
		RunCommand: func(ctx context.Context, workingDir, command string) (string, error) {
			if command == "cd frontend && npm run smoke:run-details" {
				return "secret=FRONTEND_UI_SMOKE_TEST_VALUE", errors.New("failed")
			}
			return "ok", nil
		},
	}

	checklist := runner.Run(context.Background(), defs, "frontend-ui-smoke")

	run := checklist.Find("frontend-ui-smoke")
	if run == nil {
		t.Fatal("expected run")
	}
	if run.Status != StatusFailed {
		t.Fatalf("expected frontend smoke to fail, got %s summary=%q", run.Status, run.Summary)
	}
	if !strings.Contains(run.Summary, "fail smoke:run-details") {
		t.Fatalf("expected failing smoke label in summary, got %q", run.Summary)
	}
	if strings.Contains(run.Summary, "FRONTEND_UI_SMOKE_TEST_VALUE") {
		t.Fatalf("summary leaked secret: %q", run.Summary)
	}
}

func TestRunnerFrontendUISmokeSkippedWhenNotSelected(t *testing.T) {
	dir := t.TempDir()
	defs := []Definition{
		{ID: "go-build", Title: "Go build", Kind: KindShell, Command: "go build ./...", Description: "build", Required: true},
		{ID: "frontend-ui-smoke", Title: "Frontend UI smoke", Kind: KindAction, Description: "frontend", Required: false},
	}
	runner := Runner{
		WorkingDir: dir,
		RunCommand: func(ctx context.Context, workingDir, command string) (string, error) {
			if strings.Contains(command, "smoke:") {
				t.Fatalf("frontend smoke should not run when unselected: %s", command)
			}
			return "ok", nil
		},
	}

	checklist := runner.Run(context.Background(), defs, "go-build")

	run := checklist.Find("frontend-ui-smoke")
	if run == nil {
		t.Fatal("expected run")
	}
	if run.Status != StatusSkipped || run.Summary != "not selected" {
		t.Fatalf("expected skipped optional smoke, got %+v", run)
	}
}

func TestRunnerBinaryBuildProducesArtifact(t *testing.T) {
	defs := []Definition{{ID: "binary-build", Title: "Binary build", Kind: KindAction, Description: "binary"}}
	checklist := Runner{WorkingDir: repoRoot(t)}.Run(context.Background(), defs)
	run := checklist.Find("binary-build")
	if run == nil {
		t.Fatal("expected run")
	}
	if run.Status != StatusPassed {
		t.Fatalf("expected binary build to pass, got %s summary=%q", run.Status, run.Summary)
	}
	if !strings.Contains(run.Summary, "built alaric") {
		t.Fatalf("unexpected binary build summary: %q", run.Summary)
	}
}

func TestRunnerReleasePackageSmokeStartsCleanWeb(t *testing.T) {
	defs := []Definition{{ID: "release-package-smoke", Title: "Release package smoke", Kind: KindAction, Description: "package smoke"}}
	checklist := Runner{WorkingDir: repoRoot(t), Timeout: 2 * time.Minute}.Run(context.Background(), defs)
	run := checklist.Find("release-package-smoke")
	if run == nil {
		t.Fatal("expected run")
	}
	if run.Status != StatusPassed {
		t.Fatalf("expected release package smoke to pass, got %s summary=%q", run.Status, run.Summary)
	}
	for _, want := range []string{"built alaric", "missing provider -> actionable error", "/ping -> 200", "/api/status -> 200", "/ -> 200"} {
		if !strings.Contains(run.Summary, want) {
			t.Fatalf("expected summary to contain %q, got %q", want, run.Summary)
		}
	}
	if strings.Contains(run.Summary, "release-package-smoke-token") || strings.Contains(run.Summary, "release-package-smoke-key") {
		t.Fatalf("release package smoke summary leaked test credential: %q", run.Summary)
	}
}

func TestReleasePackageMissingProviderOutputIsActionable(t *testing.T) {
	output := "alaric: Provider 自动检测失败: 未检测到任何可用的 AI Provider。请设置 API Key 环境变量或创建 .alaric.toml 配置文件\n  export OPENAI_API_KEY=<your-openai-api-key>\n"
	if !releasePackageMissingProviderOK(output) {
		t.Fatalf("expected missing provider output to be accepted")
	}
	if !releasePackageMissingProviderOK("alaric: Provider 自动检测失败: 请创建 .alaric.toml 配置文件") {
		t.Fatalf("expected config-file guidance to be accepted")
	}
	if releasePackageMissingProviderOK("alaric: api_key=real-looking-secret-value") {
		t.Fatalf("secret-like output should not be accepted")
	}
}

func TestReleasePackageEnvRemovesProviderSecrets(t *testing.T) {
	env := withoutReleasePackageSensitiveEnv([]string{
		"OPENAI_API_KEY=real-looking-secret-value",
		"DEEPSEEK_API_KEY=real-looking-secret-value",
		"PATH=C:\\bin",
	})
	joined := strings.Join(env, "\n")
	if strings.Contains(joined, "OPENAI_API_KEY") || strings.Contains(joined, "DEEPSEEK_API_KEY") {
		t.Fatalf("provider secrets should be removed from release package env: %q", joined)
	}
	if !strings.Contains(joined, "PATH=C:\\bin") {
		t.Fatalf("non-sensitive env should be preserved: %q", joined)
	}
}

func TestRunnerUnsupportedActionFails(t *testing.T) {
	defs := []Definition{{ID: "unknown", Title: "Unknown", Kind: KindAction, Description: "unknown"}}
	checklist := Runner{}.Run(context.Background(), defs)
	run := checklist.Find("unknown")
	if run == nil || run.Status != StatusFailed {
		t.Fatalf("expected unsupported action to fail: %+v", run)
	}
}

func TestRunnerHTTPSmokeRequiresBaseURL(t *testing.T) {
	defs := []Definition{{ID: "web-http-smoke", Title: "Web smoke", Kind: KindAction, Description: "smoke"}}
	checklist := Runner{}.Run(context.Background(), defs)
	run := checklist.Find("web-http-smoke")
	if run == nil || run.Status != StatusFailed {
		t.Fatalf("expected unconfigured smoke to fail: %+v", run)
	}
}

func TestRunnerHTTPSmokePasses(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/ping":
			fmt.Fprint(w, "ok")
		case "/api/status":
			fmt.Fprint(w, `{"ok":true}`)
		case "/":
			w.Header().Set("Content-Type", "text/html")
			fmt.Fprint(w, `<html><head><link rel="stylesheet" href="/assets/app.css"></head><body><script src="/assets/app.js"></script></body></html>`)
		case "/assets/app.css":
			w.Header().Set("Content-Type", "text/css")
			fmt.Fprint(w, `body{}`)
		case "/assets/app.js":
			w.Header().Set("Content-Type", "application/javascript")
			fmt.Fprint(w, `console.log("ok")`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	defs := []Definition{{ID: "web-http-smoke", Title: "Web smoke", Kind: KindAction, Description: "smoke"}}
	checklist := Runner{SmokeBaseURL: server.URL, HTTPClient: server.Client()}.Run(context.Background(), defs)
	run := checklist.Find("web-http-smoke")
	if run == nil {
		t.Fatal("expected run")
	}
	if run.Status != StatusPassed {
		t.Fatalf("expected smoke to pass, got %s summary=%q", run.Status, run.Summary)
	}
	if !strings.Contains(run.Summary, "/ping -> 200") || !strings.Contains(run.Summary, "/api/status -> 200") || !strings.Contains(run.Summary, "/assets/app.js -> 200") {
		t.Fatalf("unexpected smoke summary: %q", run.Summary)
	}
}

func TestRunnerHTTPSmokeFailsOnBadStatus(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/ping" {
			fmt.Fprint(w, "ok")
			return
		}
		http.Error(w, "no", http.StatusInternalServerError)
	}))
	defer server.Close()

	defs := []Definition{{ID: "web-http-smoke", Title: "Web smoke", Kind: KindAction, Description: "smoke"}}
	checklist := Runner{SmokeBaseURL: server.URL, HTTPClient: server.Client()}.Run(context.Background(), defs)
	run := checklist.Find("web-http-smoke")
	if run == nil || run.Status != StatusFailed {
		t.Fatalf("expected smoke to fail: %+v", run)
	}
}

func TestRunnerHTTPSmokeFailsOnMissingStaticAsset(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/ping":
			fmt.Fprint(w, "ok")
		case "/api/status":
			fmt.Fprint(w, `{"ok":true}`)
		case "/":
			fmt.Fprint(w, `<html><head><script src="/assets/missing.js"></script></head></html>`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	defs := []Definition{{ID: "web-http-smoke", Title: "Web smoke", Kind: KindAction, Description: "smoke"}}
	checklist := Runner{SmokeBaseURL: server.URL, HTTPClient: server.Client()}.Run(context.Background(), defs)
	run := checklist.Find("web-http-smoke")
	if run == nil || run.Status != StatusFailed {
		t.Fatalf("expected smoke to fail: %+v", run)
	}
	if !strings.Contains(run.Summary, "/assets/missing.js -> 404") {
		t.Fatalf("expected missing asset in summary, got %q", run.Summary)
	}
}

func TestRunnerVisionSmokePasses(t *testing.T) {
	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/vision/analyze":
			var body struct {
				URL string `json:"url"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatalf("decode body: %v", err)
			}
			if body.URL != server.URL {
				t.Fatalf("unexpected analyze url: %q", body.URL)
			}
			fmt.Fprint(w, `{"ok":true,"vision":{"mode":"local_fallback","summary":"ok"}}`)
		case "/ping", "/api/status":
			fmt.Fprint(w, `{"ok":true}`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	defs := []Definition{{ID: "web-vision-smoke", Title: "Web vision smoke", Kind: KindAction, Description: "vision"}}
	checklist := Runner{SmokeBaseURL: server.URL, HTTPClient: server.Client()}.Run(context.Background(), defs)
	run := checklist.Find("web-vision-smoke")
	if run == nil {
		t.Fatal("expected run")
	}
	if run.Status != StatusPassed {
		t.Fatalf("expected vision smoke to pass, got %s summary=%q", run.Status, run.Summary)
	}
	if !strings.Contains(run.Summary, "/api/vision/analyze -> 200") || !strings.Contains(run.Summary, "local_fallback") {
		t.Fatalf("unexpected vision summary: %q", run.Summary)
	}
}

func runGit(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v failed: %v\n%s", args, err, out)
	}
}

func repoRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("go.mod not found")
		}
		dir = parent
	}
}
