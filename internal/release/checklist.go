package release

import (
	"strings"
	"time"
)

type Status string

const (
	StatusPending Status = "pending"
	StatusRunning Status = "running"
	StatusPassed  Status = "passed"
	StatusFailed  Status = "failed"
	StatusSkipped Status = "skipped"
)

type Kind string

const (
	KindShell  Kind = "shell"
	KindAction Kind = "action"
)

type Definition struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Kind        Kind   `json:"kind"`
	Command     string `json:"command,omitempty"`
	Description string `json:"description"`
	Required    bool   `json:"required"`
}

type Run struct {
	Definition Definition    `json:"definition"`
	Status     Status        `json:"status"`
	Duration   time.Duration `json:"duration"`
	Summary    string        `json:"summary,omitempty"`
	StartedAt  time.Time     `json:"started_at,omitempty"`
	FinishedAt time.Time     `json:"finished_at,omitempty"`
}

type Checklist struct {
	Runs []Run `json:"runs"`
}

func DefaultDefinitions() []Definition {
	return []Definition{
		{ID: "go-test-short", Title: "Go short tests", Kind: KindShell, Command: "go test -short -count=1 ./...", Description: "Fast test pass for quick signal.", Required: true},
		{ID: "go-test-full", Title: "Go full tests", Kind: KindShell, Command: "go test -count=1 ./...", Description: "Full Go test suite.", Required: true},
		{ID: "go-vet", Title: "Go vet", Kind: KindShell, Command: "go vet ./...", Description: "Static analysis for Go packages.", Required: true},
		{ID: "go-build", Title: "Go build", Kind: KindShell, Command: "go build ./...", Description: "Compile all Go packages.", Required: true},
		{ID: "binary-build", Title: "Binary build", Kind: KindAction, Description: "Build the final Alaric executable artifact in a temporary directory.", Required: true},
		{ID: "release-package-smoke", Title: "Release package smoke", Kind: KindAction, Description: "Build the final executable and verify it starts from a clean directory with Web HTTP smoke.", Required: true},
		{ID: "frontend-build", Title: "Frontend build", Kind: KindShell, Command: "cd frontend && npm run build:embed", Description: "TypeScript production bundle check and Go embed asset sync.", Required: true},
		{ID: "frontend-lint", Title: "Frontend lint", Kind: KindShell, Command: "cd frontend && npm run lint", Description: "Frontend lint baseline check.", Required: true},
		{ID: "frontend-test", Title: "Frontend unit tests", Kind: KindShell, Command: "cd frontend && npm test", Description: "Frontend unit tests for changed source paths.", Required: false},
		{ID: "dev-web-check", Title: "Local Web startup check", Kind: KindShell, Command: "powershell -NoProfile -ExecutionPolicy Bypass -File scripts/dev-web.ps1 -CheckOnly", Description: "Check the local Windows Web startup script without launching the server.", Required: false},
		{ID: "git-diff-check", Title: "Git diff check", Kind: KindShell, Command: "git diff --check", Description: "Whitespace and patch sanity check.", Required: true},
		{ID: "secret-scan", Title: "Secret scan", Kind: KindAction, Description: "Scan the current diff for key-like secrets and direct credential values.", Required: true},
		{ID: "regression-preflight", Title: "Regression preflight", Kind: KindShell, Command: ".\\scripts\\regression-preflight.ps1", Description: "Run architecture boundary, core Go, frontend lint, Run Details, workspace lazy tree, collaboration layout, acceptance, release optional, and interaction performance checks.", Required: false},
		{ID: "project-onboarding-smoke", Title: "Project onboarding smoke", Kind: KindAction, Description: "Read-only project intake check for Git, config, providers, commands, secret ignores, and permission defaults.", Required: true},
		{ID: "local-runner-preflight", Title: "Local runner preflight", Kind: KindAction, Description: "Check local runner readiness metadata without starting a task.", Required: false},
		{ID: "local-runner-smoke", Title: "Local runner smoke", Kind: KindAction, Description: "Run the explicit gated local runner Web smoke with redacted local test data.", Required: false},
		{ID: "web-http-smoke", Title: "Web HTTP smoke", Kind: KindAction, Description: "Verify HTTP endpoints, the Web index, and referenced static assets.", Required: true},
		{ID: "web-vision-smoke", Title: "Web vision smoke", Kind: KindAction, Description: "Verify Web screenshot analysis returns a vision observation.", Required: false},
		{ID: "frontend-ui-smoke", Title: "Frontend UI smoke", Kind: KindAction, Description: "Run optional local browser smoke checks for the React UI using redacted fixtures.", Required: false},
	}
}

func NewChecklist(defs []Definition) Checklist {
	runs := make([]Run, 0, len(defs))
	for _, def := range defs {
		runs = append(runs, Run{Definition: def, Status: StatusPending})
	}
	return Checklist{Runs: runs}
}

func DefaultChecklist() Checklist {
	return NewChecklist(DefaultDefinitions())
}

func (c *Checklist) Find(id string) *Run {
	for i := range c.Runs {
		if c.Runs[i].Definition.ID == id {
			return &c.Runs[i]
		}
	}
	return nil
}

func (c *Checklist) SetResult(id string, status Status, summary string, duration time.Duration, startedAt, finishedAt time.Time) bool {
	run := c.Find(id)
	if run == nil {
		return false
	}
	run.Status = status
	run.Summary = BoundExcerpt(summary, 12, 1200)
	run.Duration = duration
	run.StartedAt = startedAt
	run.FinishedAt = finishedAt
	return true
}

func (c Checklist) Counts() map[Status]int {
	counts := map[Status]int{
		StatusPending: 0,
		StatusRunning: 0,
		StatusPassed:  0,
		StatusFailed:  0,
		StatusSkipped: 0,
	}
	for _, run := range c.Runs {
		counts[run.Status]++
	}
	return counts
}

func BoundExcerpt(text string, maxLines, maxChars int) string {
	if text == "" || maxLines <= 0 || maxChars <= 0 {
		return ""
	}

	lines := strings.Split(text, "\n")
	if len(lines) > maxLines {
		lines = append(lines[:maxLines], "...")
	}
	out := strings.Join(lines, "\n")
	if len(out) > maxChars {
		return out[:maxChars] + "..."
	}
	return out
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
