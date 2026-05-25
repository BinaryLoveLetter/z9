// Package git provides safe git operations for PR workflow automation.
// All operations respect the working directory and include safety checks.
package git

import (
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strings"
)

// ============================================================================
// Branch operations
// ============================================================================

// CreateBranch creates a new branch from the current HEAD.
func CreateBranch(workingDir, name string) error {
	if workingDir == "" || name == "" {
		return fmt.Errorf("workingDir and name required")
	}
	// Check if branch already exists
	cmd := exec.Command("git", "branch", "--list", name)
	cmd.Dir = workingDir
	out, _ := cmd.CombinedOutput()
	if strings.TrimSpace(string(out)) != "" {
		return fmt.Errorf("branch %q already exists", name)
	}
	cmd = exec.Command("git", "checkout", "-b", name)
	cmd.Dir = workingDir
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("create branch: %w\n%s", err, string(out))
	}
	return nil
}

// CurrentBranch returns the current git branch name.
func CurrentBranch(workingDir string) (string, error) {
	cmd := exec.Command("git", "branch", "--show-current")
	cmd.Dir = workingDir
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("get current branch: %w", err)
	}
	return strings.TrimSpace(string(out)), nil
}

// ============================================================================
// Staging and commit
// ============================================================================

// StageAll stages all changes (tracked files + new files).
func StageAll(workingDir string) error {
	cmd := exec.Command("git", "add", "-A")
	cmd.Dir = workingDir
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("stage all: %w\n%s", err, string(out))
	}
	return nil
}

// HasStagedChanges returns true if there are staged changes ready to commit.
func HasStagedChanges(workingDir string) (bool, error) {
	cmd := exec.Command("git", "diff", "--cached", "--quiet")
	cmd.Dir = workingDir
	if err := cmd.Run(); err != nil {
		// Exit code 1 means there are changes
		if exitErr, ok := err.(*exec.ExitError); ok && exitErr.ExitCode() == 1 {
			return true, nil
		}
		return false, err
	}
	return false, nil
}

// HasUnstagedChanges returns true if there are uncommitted changes.
func HasUnstagedChanges(workingDir string) (bool, error) {
	cmd := exec.Command("git", "diff", "--quiet")
	cmd.Dir = workingDir
	if err := cmd.Run(); err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok && exitErr.ExitCode() == 1 {
			return true, nil
		}
		return false, err
	}
	// Also check untracked
	cmd = exec.Command("git", "ls-files", "--others", "--exclude-standard")
	cmd.Dir = workingDir
	out, _ := cmd.CombinedOutput()
	if strings.TrimSpace(string(out)) != "" {
		return true, nil
	}
	return false, nil
}

// Commit creates a commit with the given message.
// Returns an error if safety scanning fails.
func Commit(workingDir, message string) error {
	if workingDir == "" || message == "" {
		return fmt.Errorf("workingDir and message required")
	}
	has, err := HasStagedChanges(workingDir)
	if err != nil {
		return fmt.Errorf("check staged: %w", err)
	}
	if !has {
		return fmt.Errorf("no staged changes to commit")
	}
	// Safety scan before commit
	if err := ScanStagedForSecrets(workingDir); err != nil {
		return fmt.Errorf("safety scan failed: %w", err)
	}
	cmd := exec.Command("git", "commit", "-m", message)
	cmd.Dir = workingDir
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("commit: %w\n%s", err, string(out))
	}
	return nil
}

// ============================================================================
// Push
// ============================================================================

// Push pushes the current branch to the remote.
// If remote is empty, defaults to "origin".
func Push(workingDir, remote string) error {
	if remote == "" {
		remote = "origin"
	}
	branch, err := CurrentBranch(workingDir)
	if err != nil {
		return err
	}
	cmd := exec.Command("git", "push", "-u", remote, branch)
	cmd.Dir = workingDir
	// Inherit stderr for interactive prompts (e.g. password)
	cmd.Stderr = os.Stderr
	cmd.Stdout = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("push failed: %w", err)
	}
	return nil
}

// ============================================================================
// PR operations
// ============================================================================

// CreatePROpts holds options for creating a pull request.
type CreatePROpts struct {
	Title string
	Body  string
	Base  string // default: "main"
	Head  string // default: current branch
	Draft bool
}

func prepareCreatePROpts(workingDir string, opts CreatePROpts) (CreatePROpts, error) {
	if opts.Base == "" {
		opts.Base = "main"
	}
	if opts.Head == "" {
		branch, err := CurrentBranch(workingDir)
		if err != nil {
			return opts, err
		}
		opts.Head = branch
	}
	return opts, nil
}

// CreatePR attempts to create a PR using gh CLI, with a fallback URL.
// Returns the PR URL or the manual creation URL.
func CreatePR(workingDir string, opts CreatePROpts) (string, bool, error) {
	opts, err := prepareCreatePROpts(workingDir, opts)
	if err != nil {
		return "", false, err
	}

	// Try gh CLI first
	if ghPath, err := exec.LookPath("gh"); err == nil {
		url, err := createPRWithGH(workingDir, ghPath, opts)
		if err == nil {
			return url, true, nil
		}
		// Fall through to manual URL
	}

	// Fallback: generate manual creation URL
	url := generateManualPRURL(workingDir, opts)
	if url == "" {
		return "", false, fmt.Errorf("could not create PR: gh CLI not found and no remote URL to generate manual link")
	}
	return url, false, nil
}

func createPRWithGH(workingDir, ghPath string, opts CreatePROpts) (string, error) {
	args := []string{"pr", "create",
		"--title", opts.Title,
		"--body", opts.Body,
		"--base", opts.Base,
		"--head", opts.Head,
	}
	if opts.Draft {
		args = append(args, "--draft")
	}
	cmd := exec.Command(ghPath, args...)
	cmd.Dir = workingDir
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("gh pr create: %w\n%s", err, string(out))
	}
	return strings.TrimSpace(string(out)), nil
}

// generateManualPRURL generates a GitHub "create PR" URL for manual creation.
func generateManualPRURL(workingDir string, opts CreatePROpts) string {
	// Get remote URL
	cmd := exec.Command("git", "remote", "get-url", "origin")
	cmd.Dir = workingDir
	out, err := cmd.CombinedOutput()
	if err != nil {
		return ""
	}
	remoteURL := strings.TrimSpace(string(out))

	// Parse owner/repo from remote URL
	ownerRepo := parseOwnerRepo(remoteURL)
	if ownerRepo == "" {
		return ""
	}

	return fmt.Sprintf("https://github.com/%s/compare/%s...%s?expand=1&title=%s&body=%s",
		ownerRepo,
		opts.Base,
		opts.Head,
		urlEncode(opts.Title),
		urlEncode(opts.Body),
	)
}

// parseOwnerRepo extracts "owner/repo" from a git remote URL.
func parseOwnerRepo(remoteURL string) string {
	// Handle: git@github.com:owner/repo.git
	// Handle: https://github.com/owner/repo.git
	// Handle: https://github.com/owner/repo
	re := regexp.MustCompile(`(?:github\.com[:/])([^/]+/[^/\s]+?)(?:\.git)?$`)
	matches := re.FindStringSubmatch(strings.TrimSpace(remoteURL))
	if len(matches) >= 2 {
		return matches[1]
	}
	return ""
}

func urlEncode(s string) string {
	// Simple encoding sufficient for GitHub URLs
	s = strings.ReplaceAll(s, " ", "+")
	s = strings.ReplaceAll(s, "\n", "%0A")
	s = strings.ReplaceAll(s, "#", "%23")
	return s
}

// ============================================================================
// Diff / Status helpers
// ============================================================================

// DiffStat returns git diff --stat between two revisions.
func DiffStat(workingDir, from, to string) (string, error) {
	cmd := exec.Command("git", "diff", from+"..."+to, "--stat")
	cmd.Dir = workingDir
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("diff stat: %w", err)
	}
	return string(out), nil
}

// Log returns recent commit log.
func Log(workingDir, from, to string, n int) (string, error) {
	cmd := exec.Command("git", "log", from+".."+to, "--oneline", fmt.Sprintf("-%d", n))
	cmd.Dir = workingDir
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("log: %w", err)
	}
	return string(out), nil
}
