package git

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"os/exec"
	"strings"
	"time"
)

const githubStatusTimeout = 5 * time.Second

var lookupExecutable = exec.LookPath
var runGHCommand = runGHCommandDefault
var runGHCommandWithInput = runGHCommandWithInputDefault

// GitHubStatus describes the local repository's ability to start a GitHub PR flow.
type GitHubStatus struct {
	State          string `json:"state"`
	Message        string `json:"message"`
	OwnerRepo      string `json:"owner_repo,omitempty"`
	Remote         string `json:"remote,omitempty"`
	RemoteURL      string `json:"remote_url,omitempty"`
	Branch         string `json:"branch,omitempty"`
	GitInstalled   bool   `json:"git_installed"`
	GHInstalled    bool   `json:"gh_installed"`
	AuthConfigured bool   `json:"auth_configured"`
}

// PRDryRun describes the PR payload and manual creation URL without performing remote writes.
type PRDryRun struct {
	URL       string       `json:"url"`
	Base      string       `json:"base"`
	Head      string       `json:"head"`
	Title     string       `json:"title"`
	Body      string       `json:"body,omitempty"`
	Draft     bool         `json:"draft"`
	Automated bool         `json:"automated"`
	Status    GitHubStatus `json:"status"`
}

// CheckGitHubStatus returns safe metadata for the GitHub PR workflow.
func CheckGitHubStatus(workingDir string) GitHubStatus {
	status := GitHubStatus{
		State:   "unknown_error",
		Message: "GitHub status could not be determined.",
		Remote:  "origin",
	}
	if strings.TrimSpace(workingDir) == "" {
		status.State = "not_git"
		status.Message = "Working directory is not configured."
		return status
	}
	if _, err := lookupExecutable("git"); err != nil {
		status.State = "git_missing"
		status.Message = "git executable is not available."
		return status
	}
	status.GitInstalled = true

	if _, err := runGitStatusCommand(workingDir, "rev-parse", "--is-inside-work-tree"); err != nil {
		status.State = "not_git"
		status.Message = "Working directory is not a git repository."
		return status
	}
	if branch, err := CurrentBranch(workingDir); err == nil {
		status.Branch = strings.TrimSpace(branch)
	}

	remoteURL, err := gitRemoteURL(workingDir)
	if err != nil || strings.TrimSpace(remoteURL) == "" {
		status.State = "no_remote"
		status.Message = "Git origin remote is not configured."
		return status
	}
	status.RemoteURL = sanitizeRemoteURL(remoteURL)
	status.OwnerRepo = parseOwnerRepo(remoteURL)
	if status.OwnerRepo == "" {
		status.State = "non_github_remote"
		status.Message = "Git origin remote is not a GitHub repository."
		return status
	}

	ghPath, err := lookupExecutable("gh")
	if err != nil {
		status.State = "gh_missing"
		status.Message = "GitHub CLI is not installed; manual PR URL generation is available."
		return status
	}
	status.GHInstalled = true

	if authErr := checkGHAuth(workingDir, ghPath); authErr != nil {
		status.State, status.Message = classifyGHAuthError(authErr)
		return status
	}
	status.AuthConfigured = true
	status.State = "available"
	status.Message = "GitHub CLI is authenticated and ready for PR operations."
	return status
}

// DryRunPR prepares a PR payload and manual URL without committing, pushing, or invoking gh.
func DryRunPR(workingDir string, opts CreatePROpts) (*PRDryRun, error) {
	prepared, err := prepareCreatePROpts(workingDir, opts)
	if err != nil {
		return nil, err
	}
	status := CheckGitHubStatus(workingDir)
	url := generateManualPRURL(workingDir, prepared)
	if url == "" {
		return nil, fmt.Errorf("could not generate manual PR URL")
	}
	return &PRDryRun{
		URL:       url,
		Base:      prepared.Base,
		Head:      prepared.Head,
		Title:     prepared.Title,
		Body:      prepared.Body,
		Draft:     prepared.Draft,
		Automated: false,
		Status:    status,
	}, nil
}

func gitRemoteURL(workingDir string) (string, error) {
	return runGitStatusCommand(workingDir, "remote", "get-url", "origin")
}

func runGitStatusCommand(workingDir string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), githubStatusTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, "git", args...) // #nosec G204 -- fixed git executable; args come from GitHub status helpers and are passed without a shell.
	cmd.Dir = workingDir
	out, err := cmd.CombinedOutput()
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return "", fmt.Errorf("git %s timed out", strings.Join(args, " "))
	}
	if err != nil {
		return "", fmt.Errorf("git %s: %w", strings.Join(args, " "), err)
	}
	return strings.TrimSpace(string(out)), nil
}

func checkGHAuth(workingDir, ghPath string) error {
	out, err := runGHCommand(workingDir, ghPath, "auth", "status", "-h", "github.com")
	if err != nil {
		return fmt.Errorf("%w: %s", err, strings.TrimSpace(out))
	}
	return nil
}

func runGHCommandDefault(workingDir, ghPath string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), githubStatusTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, ghPath, args...) // #nosec G204 -- ghPath is discovered/validated by the caller and args are passed without a shell.
	cmd.Dir = workingDir
	out, err := cmd.CombinedOutput()
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return "", fmt.Errorf("gh %s timed out", strings.Join(args, " "))
	}
	if err != nil {
		return strings.TrimSpace(string(out)), err
	}
	return strings.TrimSpace(string(out)), nil
}

func runGHCommandWithInputDefault(workingDir, ghPath, input string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), githubStatusTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, ghPath, args...) // #nosec G204 -- ghPath is discovered/validated by the caller and args are passed without a shell.
	cmd.Dir = workingDir
	cmd.Stdin = strings.NewReader(input)
	out, err := cmd.CombinedOutput()
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return "", fmt.Errorf("gh %s timed out", strings.Join(args, " "))
	}
	if err != nil {
		return strings.TrimSpace(string(out)), err
	}
	return strings.TrimSpace(string(out)), nil
}

func classifyGHAuthError(err error) (string, string) {
	msg := strings.ToLower(err.Error())
	switch {
	case strings.Contains(msg, "not logged"), strings.Contains(msg, "not authenticated"), strings.Contains(msg, "authentication required"), strings.Contains(msg, "no hosts"):
		return "auth_missing", "GitHub CLI is installed but not authenticated."
	case strings.Contains(msg, "forbidden"), strings.Contains(msg, "insufficient"), strings.Contains(msg, "permission"), strings.Contains(msg, "scope"):
		return "insufficient_permission", "GitHub CLI authentication does not have sufficient permission."
	case strings.Contains(msg, "timeout"), strings.Contains(msg, "timed out"), strings.Contains(msg, "network"), strings.Contains(msg, "connection"):
		return "network_failure", "GitHub CLI authentication check failed due to a network problem."
	default:
		return "auth_missing", "GitHub CLI authentication is not usable."
	}
}

func sanitizeRemoteURL(remoteURL string) string {
	trimmed := strings.TrimSpace(remoteURL)
	if trimmed == "" {
		return ""
	}
	if parsed, err := url.Parse(trimmed); err == nil && parsed.Scheme != "" {
		parsed.User = nil
		return parsed.String()
	}
	if idx := strings.Index(trimmed, "://"); idx >= 0 {
		prefix := trimmed[:idx+3]
		rest := trimmed[idx+3:]
		if at := strings.Index(rest, "@"); at >= 0 {
			return prefix + rest[at+1:]
		}
	}
	return trimmed
}
