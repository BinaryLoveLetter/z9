package release

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"github.com/alaric-ai/alaric/internal/git"
	"github.com/alaric-ai/alaric/internal/vault"
)

type Runner struct {
	WorkingDir string
	Timeout    time.Duration
	Now        func() time.Time
	RunCommand func(ctx context.Context, workingDir, command string) (string, error)
}

func (r Runner) Run(ctx context.Context, defs []Definition, ids ...string) Checklist {
	checklist := NewChecklist(defs)
	selected := selectedIDs(ids)
	for i := range checklist.Runs {
		run := &checklist.Runs[i]
		if len(selected) > 0 {
			if _, ok := selected[run.Definition.ID]; !ok {
				run.Status = StatusSkipped
				run.Summary = "not selected"
				continue
			}
		}
		r.runOne(ctx, run)
	}
	return checklist
}

func (r Runner) runOne(ctx context.Context, run *Run) {
	now := r.now()
	run.StartedAt = now
	run.Status = StatusRunning
	timeout := r.Timeout
	if timeout <= 0 {
		timeout = 10 * time.Minute
	}
	runCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	var output string
	var err error
	switch run.Definition.Kind {
	case KindShell:
		output, err = r.runCommand(runCtx, run.Definition.Command)
	case KindAction:
		output, err = r.runAction(runCtx, run.Definition)
	default:
		err = fmt.Errorf("unsupported check kind %q", run.Definition.Kind)
	}

	run.FinishedAt = r.now()
	run.Duration = run.FinishedAt.Sub(run.StartedAt)
	run.Summary = BoundExcerpt(vault.ScrubSecrets(output), 12, 1200)
	if err != nil {
		if strings.TrimSpace(run.Summary) == "" {
			run.Summary = BoundExcerpt(vault.ScrubSecrets(err.Error()), 12, 1200)
		}
		run.Status = StatusFailed
		return
	}
	run.Status = StatusPassed
	if strings.TrimSpace(run.Summary) == "" {
		run.Summary = "ok"
	}
}

func (r Runner) runAction(ctx context.Context, def Definition) (string, error) {
	switch def.ID {
	case "secret-scan":
		var findings []string
		if err := git.ScanStagedForSecrets(r.WorkingDir); err != nil {
			findings = append(findings, "staged changes contain possible secrets")
		}
		diffFindings, err := r.scanDiffSecrets(ctx)
		if err != nil {
			return vault.ScrubSecrets(err.Error()), err
		}
		findings = append(findings, diffFindings...)
		if len(findings) > 0 {
			return strings.Join(findings, "\n"), fmt.Errorf("secret scan found %d issue(s)", len(findings))
		}
		return "no secrets detected in staged or unstaged changes", nil
	case "web-http-smoke":
		return "", errors.New("web HTTP smoke runner is not configured")
	default:
		return "", fmt.Errorf("unsupported action check %q", def.ID)
	}
}

func (r Runner) scanDiffSecrets(ctx context.Context) ([]string, error) {
	var findings []string
	for _, spec := range []struct {
		label string
		args  []string
	}{
		{label: "staged diff", args: []string{"diff", "--cached", "--unified=0"}},
		{label: "unstaged diff", args: []string{"diff", "--unified=0"}},
	} {
		cmd := exec.CommandContext(ctx, "git", spec.args...)
		cmd.Dir = r.WorkingDir
		out, err := cmd.CombinedOutput()
		if err != nil {
			return nil, fmt.Errorf("%s secret scan: %w", spec.label, err)
		}
		if vault.HasSecrets(string(out)) {
			findings = append(findings, spec.label+" contains possible secrets")
		}
	}
	return findings, nil
}

func (r Runner) runCommand(ctx context.Context, command string) (string, error) {
	if r.RunCommand != nil {
		return r.RunCommand(ctx, r.WorkingDir, command)
	}
	return defaultRunCommand(ctx, r.WorkingDir, command)
}

func (r Runner) now() time.Time {
	if r.Now != nil {
		return r.Now()
	}
	return time.Now()
}

func defaultRunCommand(ctx context.Context, workingDir, command string) (string, error) {
	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.CommandContext(ctx, "powershell.exe", "-NoProfile", "-Command", command)
	} else {
		cmd = exec.CommandContext(ctx, "sh", "-c", command)
	}
	cmd.Dir = workingDir

	var buf bytes.Buffer
	cmd.Stdout = &buf
	cmd.Stderr = &buf
	err := cmd.Run()
	output := buf.String()
	if ctx.Err() != nil {
		return output, ctx.Err()
	}
	return output, err
}

func selectedIDs(ids []string) map[string]struct{} {
	if len(ids) == 0 {
		return nil
	}
	selected := make(map[string]struct{}, len(ids))
	for _, id := range ids {
		if strings.TrimSpace(id) == "" {
			continue
		}
		selected[id] = struct{}{}
	}
	return selected
}
