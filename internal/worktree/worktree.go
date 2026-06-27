// Package worktree provides git worktree management for agent isolation.
//
// Each agent run creates an independent worktree (a separate working directory
// based on the same git repository) so that multiple agents don't step on each
// other's files. When an agent completes, its diff is extracted and the worktree
// is removed (or kept for debugging on failure).
package worktree

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const worktreeGitCommandTimeout = 30 * time.Second

// Manager manages git worktrees for agent isolation.
type Manager struct {
	mu          sync.Mutex
	projectRoot string // the main working tree path
	storeDir    string // e.g. .alaric/worktrees/
}

// NewManager creates a worktree manager rooted at the project directory.
// storeDir is created automatically if it doesn't exist.
func NewManager(projectRoot string) (*Manager, error) {
	if projectRoot == "" {
		return nil, fmt.Errorf("project root is empty")
	}
	abs, err := filepath.Abs(projectRoot)
	if err != nil {
		return nil, fmt.Errorf("resolve project root: %w", err)
	}
	storeDir := filepath.Join(abs, ".alaric", "worktrees")
	if err := os.MkdirAll(storeDir, 0700); err != nil {
		return nil, fmt.Errorf("create worktree store: %w", err)
	}
	return &Manager{
		projectRoot: abs,
		storeDir:    storeDir,
	}, nil
}

// ProjectRoot returns the main project directory.
func (m *Manager) ProjectRoot() string {
	return m.projectRoot
}

// Create creates a new worktree at .alaric/worktrees/{name} based on HEAD.
// Returns the full path to the new worktree.
func (m *Manager) Create(name string) (string, error) {
	if m == nil {
		return "", fmt.Errorf("manager is nil")
	}
	if name == "" {
		return "", fmt.Errorf("worktree name is empty")
	}
	// Sanitize name: keep only alphanumeric, dash, underscore
	name = sanitizeName(name)
	if name == "" {
		return "", fmt.Errorf("worktree name sanitized to empty")
	}

	worktreePath := filepath.Join(m.storeDir, name)

	m.mu.Lock()
	defer m.mu.Unlock()

	// Check if already exists
	if _, err := os.Stat(worktreePath); err == nil {
		// Try to remove it first (stale worktree from previous run)
		if rmErr := m.removeWorktree(worktreePath); rmErr != nil {
			return "", fmt.Errorf("worktree path already exists and removal failed: %s — %w", worktreePath, rmErr)
		}
	}

	// git worktree add --detach <path> HEAD
	// --detach avoids creating a new branch that would clutter the repo
	out, err := runGitCommand(m.projectRoot, "worktree", "add", "--detach", worktreePath, "HEAD")
	if err != nil {
		return "", fmt.Errorf("git worktree add failed: %w\n%s", err, strings.TrimSpace(string(out)))
	}

	return worktreePath, nil
}

// Remove deletes a worktree and prunes its administrative data.
func (m *Manager) Remove(worktreePath string) error {
	if m == nil {
		return fmt.Errorf("manager is nil")
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.removeWorktree(worktreePath)
}

// removeWorktree is the internal implementation. Callers that can race with
// other worktree mutations must hold m.mu before invoking it.
func (m *Manager) removeWorktree(worktreePath string) error {
	if err := m.validateManagedWorktreePath(worktreePath); err != nil {
		return err
	}
	// git worktree remove <path> --force
	out, err := runGitCommand(m.projectRoot, "worktree", "remove", worktreePath, "--force")
	if err != nil {
		// Fallback: manual cleanup
		if rmErr := os.RemoveAll(worktreePath); rmErr != nil {
			return fmt.Errorf("git worktree remove failed: %w; fallback cleanup failed: %v\n%s", err, rmErr, strings.TrimSpace(string(out)))
		}
		// Also prune
		if _, pruneErr := runGitCommand(m.projectRoot, "worktree", "prune"); pruneErr != nil {
			return fmt.Errorf("git worktree remove failed: %w; prune failed: %v\n%s", err, pruneErr, strings.TrimSpace(string(out)))
		}
		return fmt.Errorf("git worktree remove failed: %w\n%s", err, strings.TrimSpace(string(out)))
	}
	return nil
}

func (m *Manager) validateManagedWorktreePath(worktreePath string) error {
	if strings.TrimSpace(worktreePath) == "" {
		return fmt.Errorf("worktree path is empty")
	}
	if strings.TrimSpace(m.storeDir) == "" {
		return fmt.Errorf("worktree store is not configured")
	}
	if strings.ContainsRune(worktreePath, 0) || strings.ContainsRune(m.storeDir, 0) {
		return fmt.Errorf("worktree path contains null byte")
	}
	if info, err := os.Lstat(m.storeDir); err == nil && info.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("worktree store cannot be a symlink")
	} else if err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("inspect worktree store: %w", err)
	}
	storeAbs, err := filepath.Abs(m.storeDir)
	if err != nil {
		return fmt.Errorf("resolve worktree store: %w", err)
	}
	worktreeAbs, err := filepath.Abs(worktreePath)
	if err != nil {
		return fmt.Errorf("resolve worktree path: %w", err)
	}
	rel, err := filepath.Rel(storeAbs, worktreeAbs)
	if err != nil || rel == "." || rel == ".." || filepath.IsAbs(rel) || strings.HasPrefix(rel, ".."+string(os.PathSeparator)) {
		return fmt.Errorf("worktree path is outside managed worktree store")
	}
	if strings.Contains(filepath.Clean(rel), string(os.PathSeparator)) {
		return fmt.Errorf("worktree path must be a direct child of managed worktree store")
	}
	if info, err := os.Lstat(worktreeAbs); err == nil && info.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("worktree path cannot be a symlink")
	} else if err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("inspect worktree path: %w", err)
	}
	return nil
}

// Diff returns the unified diff between the worktree and its base (HEAD at creation time),
// including content of untracked new files as "new file" sections.
func (m *Manager) Diff(worktreePath string) (string, error) {
	if m == nil {
		return "", fmt.Errorf("manager is nil")
	}
	if err := m.validateManagedWorktreePath(worktreePath); err != nil {
		return "", err
	}
	var sb strings.Builder
	// Modified/deleted files
	out, err := runGitCommand("", "-C", worktreePath, "diff", "HEAD")
	if err != nil {
		return "", fmt.Errorf("git diff failed: %w\n%s", err, strings.TrimSpace(string(out)))
	}
	sb.Write(out)
	// Untracked new files — include content as "new file" (safe: skip binary/large)
	if untrackedOut, uErr := runGitCommand("", "-C", worktreePath, "ls-files", "--others", "--exclude-standard"); uErr == nil {
		for _, line := range strings.Split(strings.TrimSpace(string(untrackedOut)), "\n") {
			line = strings.TrimSpace(line)
			content, ok := readReviewableUntrackedFile(worktreePath, line)
			if !ok {
				continue
			}
			appendNewFilePatch(&sb, line, content)
		}
	}
	return sb.String(), nil
}

// DiffStat returns a summary of changes (git diff --stat).
func (m *Manager) DiffStat(worktreePath string) (string, error) {
	if m == nil {
		return "", fmt.Errorf("manager is nil")
	}
	if err := m.validateManagedWorktreePath(worktreePath); err != nil {
		return "", err
	}
	out, err := runGitCommand("", "-C", worktreePath, "diff", "HEAD", "--stat")
	if err != nil {
		return "", fmt.Errorf("git diff --stat failed: %w\n%s", err, strings.TrimSpace(string(out)))
	}
	return string(out), nil
}

// DiffFiles returns the list of files that were changed in the worktree,
// including modified, deleted, AND untracked new files.
func (m *Manager) DiffFiles(worktreePath string) ([]string, error) {
	return m.ChangedFiles(worktreePath)
}

// ChangedFiles returns reviewable changed files using a low-cost clean probe.
// Untracked binary or large files follow the same filtering policy as Diff.
func (m *Manager) ChangedFiles(worktreePath string) ([]string, error) {
	if m == nil {
		return nil, fmt.Errorf("manager is nil")
	}
	if err := m.validateManagedWorktreePath(worktreePath); err != nil {
		return nil, err
	}
	var files []string

	trackedChanged, err := m.hasTrackedChanges(worktreePath)
	if err != nil {
		return nil, err
	}
	if trackedChanged {
		out, err := runGitCommand("", "-C", worktreePath, "diff", "HEAD", "--name-only")
		if err != nil {
			return nil, fmt.Errorf("git diff --name-only failed: %w\n%s", err, strings.TrimSpace(string(out)))
		}
		for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
			if line = strings.TrimSpace(line); line != "" {
				files = append(files, line)
			}
		}
	}

	if untrackedOut, uErr := runGitCommand("", "-C", worktreePath, "ls-files", "--others", "--exclude-standard"); uErr == nil {
		for _, line := range strings.Split(strings.TrimSpace(string(untrackedOut)), "\n") {
			if line = strings.TrimSpace(line); line != "" && isReviewableUntrackedFile(worktreePath, line) {
				files = append(files, line)
			}
		}
	}
	return files, nil
}

func (m *Manager) hasTrackedChanges(worktreePath string) (bool, error) {
	out, err := runGitCommand("", "-C", worktreePath, "diff-index", "--quiet", "HEAD", "--")
	if err == nil {
		return false, nil
	}
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) && exitErr.ExitCode() == 1 {
		return true, nil
	}
	return false, fmt.Errorf("git diff-index --quiet failed: %w\n%s", err, strings.TrimSpace(string(out)))
}

func isReviewableUntrackedFile(worktreePath, path string) bool {
	if isBinaryExt(path) {
		return false
	}
	cleanRel := filepath.Clean(filepath.FromSlash(path))
	if cleanRel == "." || cleanRel == ".." || filepath.IsAbs(cleanRel) || strings.HasPrefix(cleanRel, ".."+string(os.PathSeparator)) {
		return false
	}
	fullPath := filepath.Join(worktreePath, cleanRel)
	if !pathStaysInsideAfterSymlinkResolution(worktreePath, fullPath) {
		return false
	}
	info, err := os.Lstat(fullPath)
	if err != nil || !info.Mode().IsRegular() || info.Mode()&os.ModeSymlink != 0 || info.Size() > 500*1024 {
		return false
	}
	return true
}

func pathStaysInsideAfterSymlinkResolution(root, target string) bool {
	rootEval, err := filepath.EvalSymlinks(root)
	if err != nil {
		return false
	}
	targetEval, err := filepath.EvalSymlinks(target)
	if err != nil {
		return false
	}
	rel, err := filepath.Rel(rootEval, targetEval)
	if err != nil || rel == "." || rel == ".." || filepath.IsAbs(rel) || strings.HasPrefix(rel, ".."+string(os.PathSeparator)) {
		return false
	}
	return true
}

func readReviewableUntrackedFile(worktreePath, path string) ([]byte, bool) {
	if !isReviewableUntrackedFile(worktreePath, path) {
		return nil, false
	}
	fullPath := filepath.Join(worktreePath, filepath.Clean(filepath.FromSlash(path)))
	content, err := os.ReadFile(fullPath) // #nosec G304 -- fullPath is constrained to a regular untracked file under worktreePath.
	if err != nil || isBinaryContent(content) {
		return nil, false
	}
	return content, true
}

func appendNewFilePatch(sb *strings.Builder, rel string, content []byte) {
	text := string(content)
	if text == "" {
		fmt.Fprintf(sb, "\ndiff --git a/%s b/%s\n", rel, rel)
		sb.WriteString("new file mode 100644\n")
		sb.WriteString("index 0000000..e69de29\n")
		sb.WriteString("--- /dev/null\n")
		fmt.Fprintf(sb, "+++ b/%s\n", rel)
		return
	}
	hasTrailingNewline := strings.HasSuffix(text, "\n")
	lines := strings.Split(text, "\n")
	if hasTrailingNewline {
		lines = lines[:len(lines)-1]
	}
	fmt.Fprintf(sb, "\ndiff --git a/%s b/%s\n", rel, rel)
	sb.WriteString("new file mode 100644\n")
	sb.WriteString("--- /dev/null\n")
	fmt.Fprintf(sb, "+++ b/%s\n", rel)
	fmt.Fprintf(sb, "@@ -0,0 +1,%d @@\n", len(lines))
	for i, line := range lines {
		sb.WriteString("+")
		sb.WriteString(line)
		sb.WriteString("\n")
		if i == len(lines)-1 && !hasTrailingNewline {
			sb.WriteString("\\ No newline at end of file\n")
		}
	}
}

// List returns all worktrees in the store directory.
func (m *Manager) List() ([]string, error) {
	if m == nil {
		return nil, fmt.Errorf("manager is nil")
	}
	entries, err := os.ReadDir(m.storeDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var paths []string
	for _, entry := range entries {
		if entry.IsDir() {
			paths = append(paths, filepath.Join(m.storeDir, entry.Name()))
		}
	}
	return paths, nil
}

// GC removes worktrees older than maxAge.
func (m *Manager) GC(maxAge time.Duration) (int, error) {
	if m == nil {
		return 0, fmt.Errorf("manager is nil")
	}
	entries, err := os.ReadDir(m.storeDir)
	if err != nil {
		if os.IsNotExist(err) {
			return 0, nil
		}
		return 0, err
	}
	cutoff := time.Now().Add(-maxAge)
	removed := 0
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			continue
		}
		if info.ModTime().Before(cutoff) {
			path := filepath.Join(m.storeDir, entry.Name())
			m.mu.Lock()
			if err := m.removeWorktree(path); err == nil {
				removed++
			}
			m.mu.Unlock()
		}
	}
	return removed, nil
}

func runGitCommand(workingDir string, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), worktreeGitCommandTimeout)
	defer cancel()
	// #nosec G204 -- fixed git executable; args are built by worktree helpers and passed without a shell.
	cmd := exec.CommandContext(ctx, "git", args...)
	if strings.TrimSpace(workingDir) != "" {
		cmd.Dir = workingDir
	}
	cmd.Env = append(os.Environ(),
		"GIT_TERMINAL_PROMPT=0",
		"GIT_OPTIONAL_LOCKS=0",
		"GIT_PAGER=cat",
	)
	cmd.WaitDelay = 2 * time.Second
	return cmd.CombinedOutput()
}

// isBinaryExt returns true for file extensions likely to contain binary data.
func isBinaryExt(path string) bool {
	ext := strings.ToLower(filepath.Ext(path))
	switch ext {
	case ".png", ".jpg", ".jpeg", ".gif", ".ico", ".svgz",
		".zip", ".tar", ".gz", ".bz2", ".xz", ".7z",
		".exe", ".dll", ".so", ".dylib",
		".mp3", ".mp4", ".avi", ".mov", ".wav",
		".pdf", ".doc", ".docx", ".xls", ".xlsx",
		".ttf", ".otf", ".woff", ".woff2",
		".o", ".a", ".lib", ".class":
		return true
	}
	return false
}

// isBinaryContent checks if data contains null bytes (indicating binary content).
func isBinaryContent(data []byte) bool {
	for i := 0; i < len(data) && i < 8000; i++ {
		if data[i] == 0 {
			return true
		}
	}
	return false
}

// sanitizeName keeps only alphanumeric, dash, and underscore characters.
// Consecutive invalid chars are collapsed to a single dash.
func sanitizeName(name string) string {
	var b strings.Builder
	lastDash := false
	for _, r := range name {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_' {
			b.WriteRune(r)
			lastDash = false
		} else if !lastDash {
			b.WriteRune('-')
			lastDash = true
		}
	}
	result := strings.Trim(b.String(), "-")
	if len(result) > 64 {
		result = result[:64]
	}
	return result
}
