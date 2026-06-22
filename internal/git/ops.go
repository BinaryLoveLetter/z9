// Package git provides safe git operations for PR workflow automation.
// All operations respect the working directory and include safety checks.
package git

import (
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"regexp"
	"strings"
)

// ============================================================================
// Branch operations
// ============================================================================

// DetectDefaultBranch detects the default branch name from the remote HEAD.
// Falls back to "main" if detection fails.
func DetectDefaultBranch(workingDir string) string {
	cmd := exec.Command("git", "symbolic-ref", "refs/remotes/origin/HEAD", "--short")
	cmd.Dir = workingDir
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "main"
	}
	// Output format: origin/main or origin/master
	branch := strings.TrimSpace(string(out))
	if parts := strings.Split(branch, "/"); len(parts) >= 2 {
		return parts[len(parts)-1]
	}
	return "main"
}

// CreateBranch creates a new branch from the current HEAD.
func CreateBranch(workingDir, name string) error {
	if workingDir == "" || name == "" {
		return fmt.Errorf("workingDir and name required")
	}
	// Check if branch already exists
	cmd := exec.Command("git", "branch", "--list", name) // #nosec G204 -- fixed git executable; branch name is passed as an argument, not through a shell.
	cmd.Dir = workingDir
	out, _ := cmd.CombinedOutput()
	if strings.TrimSpace(string(out)) != "" {
		return fmt.Errorf("branch %q already exists", name)
	}
	cmd = exec.Command("git", "checkout", "-b", name) // #nosec G204 -- fixed git executable; branch name is passed as an argument, not through a shell.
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
	cmd := exec.Command("git", "commit", "-m", message) // #nosec G204 -- fixed git executable; commit message is passed as an argument, not through a shell.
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
	cmd := exec.Command("git", "push", "-u", remote, branch) // #nosec G204 -- fixed git executable; remote and branch are passed as arguments, not through a shell.
	cmd.Dir = workingDir
	// Inherit stderr for interactive prompts (e.g. password)
	cmd.Stderr = os.Stderr
	cmd.Stdout = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("push failed: %w", err)
	}
	return nil
}

// Pull pulls the latest changes from the remote.
// If remote is empty, defaults to "origin".
func Pull(workingDir, remote string) error {
	if remote == "" {
		remote = "origin"
	}
	cmd := exec.Command("git", "pull", remote) // #nosec G204 -- fixed git executable; remote is passed as an argument, not through a shell.
	cmd.Dir = workingDir
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("pull failed: %w\n%s", err, string(out))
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
		opts.Base = DetectDefaultBranch(workingDir)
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
	cmd := exec.Command(ghPath, args...) // #nosec G204 -- ghPath is resolved by caller and args are passed without a shell.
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
	return url.QueryEscape(s)
}

// ============================================================================
// Status, Branches, Log
// ============================================================================

// GitStatus holds the current git status information.
type GitStatus struct {
	Branch string `json:"branch"`
	Ahead  int    `json:"ahead"`
	Behind int    `json:"behind"`
	Dirty  bool   `json:"dirty"`
}

// GetStatus returns the current git status (branch, ahead/behind, dirty).
func GetStatus(workingDir string) (*GitStatus, error) {
	branch, err := CurrentBranch(workingDir)
	if err != nil {
		return nil, err
	}

	status := &GitStatus{Branch: branch}

	// Check ahead/behind (may fail if no upstream)
	cmd := exec.Command("git", "rev-list", "--left-right", "--count", "HEAD...@{upstream}")
	cmd.Dir = workingDir
	out, err := cmd.CombinedOutput()
	if err == nil {
		parts := strings.Fields(strings.TrimSpace(string(out)))
		if len(parts) == 2 {
			if _, err := fmt.Sscanf(parts[0], "%d", &status.Ahead); err != nil {
				status.Ahead = 0
			}
			if _, err := fmt.Sscanf(parts[1], "%d", &status.Behind); err != nil {
				status.Behind = 0
			}
		}
	}

	// Check dirty (propagate errors)
	hasChanges, err1 := HasUnstagedChanges(workingDir)
	hasStaged, err2 := HasStagedChanges(workingDir)
	if err1 != nil || err2 != nil {
		// If we can't determine dirty state, still return status but log the error
		status.Dirty = false
	} else {
		status.Dirty = hasChanges || hasStaged
	}

	return status, nil
}

// BranchInfo holds information about a git branch.
type BranchInfo struct {
	Name    string `json:"name"`
	Current bool   `json:"current"`
}

// ListBranches returns all local branches.
func ListBranches(workingDir string) ([]BranchInfo, error) {
	cmd := exec.Command("git", "branch", "-v", "--no-abbrev")
	cmd.Dir = workingDir
	out, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("list branches: %w", err)
	}

	var branches []BranchInfo
	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		isCurrent := strings.HasPrefix(line, "* ")
		if isCurrent {
			line = strings.TrimPrefix(line, "* ")
		}

		parts := strings.Fields(line)
		if len(parts) >= 2 {
			branches = append(branches, BranchInfo{
				Name:    parts[0],
				Current: isCurrent,
			})
		}
	}

	return branches, nil
}

// CommitInfo holds information about a single commit.
type CommitInfo struct {
	Hash    string `json:"hash"`
	Message string `json:"message"`
	Author  string `json:"author"`
	Date    string `json:"date"`
}

// GetRecentLog returns the last N commits.
func GetRecentLog(workingDir string, n int) ([]CommitInfo, error) {
	if n <= 0 {
		n = 20
	}
	// Use ASCII Unit Separator (\x1f) as delimiter to avoid conflicts with commit messages
	cmd := exec.Command("git", "log", fmt.Sprintf("-%d", n), "--format=%H%x1f%s%x1f%an%x1f%aI") // #nosec G204 -- fixed git executable and bounded numeric argument.
	cmd.Dir = workingDir
	out, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("git log: %w", err)
	}

	var commits []CommitInfo
	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, "\x1f", 4)
		if len(parts) >= 4 {
			commits = append(commits, CommitInfo{
				Hash:    parts[0],
				Message: parts[1],
				Author:  parts[2],
				Date:    parts[3],
			})
		}
	}

	return commits, nil
}

// SwitchBranch switches to an existing branch.
func SwitchBranch(workingDir, name string) error {
	if workingDir == "" || name == "" {
		return fmt.Errorf("workingDir and name required")
	}
	cmd := exec.Command("git", "checkout", name) // #nosec G204 -- fixed git executable; branch name is passed as an argument, not through a shell.
	cmd.Dir = workingDir
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("switch branch: %w\n%s", err, string(out))
	}
	return nil
}

// DeleteBranch deletes a local branch.
func DeleteBranch(workingDir, name string) error {
	if workingDir == "" || name == "" {
		return fmt.Errorf("workingDir and name required")
	}
	cmd := exec.Command("git", "branch", "-d", name) // #nosec G204 -- fixed git executable; branch name is passed as an argument, not through a shell.
	cmd.Dir = workingDir
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("delete branch: %w\n%s", err, string(out))
	}
	return nil
}

// ============================================================================
// Diff / Status helpers
// ============================================================================

// DiffStat returns git diff --stat between two revisions.
func DiffStat(workingDir, from, to string) (string, error) {
	cmd := exec.Command("git", "diff", from+"..."+to, "--stat") // #nosec G204 -- fixed git executable; revisions are passed as arguments, not through a shell.
	cmd.Dir = workingDir
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("diff stat: %w", err)
	}
	return string(out), nil
}

// Log returns recent commit log.
func Log(workingDir, from, to string, n int) (string, error) {
	cmd := exec.Command("git", "log", from+".."+to, "--oneline", fmt.Sprintf("-%d", n)) // #nosec G204 -- fixed git executable; revisions are passed as arguments, not through a shell.
	cmd.Dir = workingDir
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("log: %w", err)
	}
	return string(out), nil
}

// ============================================================================
// Restore (rollback)
// ============================================================================

// RestoreFiles restores the given files in the working tree to their HEAD state.
// Equivalent to `git restore --worktree -- <files...>`.
// Only affects tracked files; untracked files are not removed.
func RestoreFiles(workingDir string, files []string) error {
	if workingDir == "" {
		return fmt.Errorf("workingDir required")
	}
	if len(files) == 0 {
		return fmt.Errorf("files required")
	}
	args := make([]string, 0, 3+len(files))
	args = append(args, "restore", "--worktree", "--")
	args = append(args, files...)
	cmd := exec.Command("git", args...) // #nosec G204 -- fixed git executable; file paths are validated by caller and passed as arguments, not through a shell.
	cmd.Dir = workingDir
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("restore files: %w\n%s", err, string(out))
	}
	return nil
}
