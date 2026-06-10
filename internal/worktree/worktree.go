// Package worktree provides git worktree management for agent isolation.
//
// Each agent run creates an independent worktree (a separate working directory
// based on the same git repository) so that multiple agents don't step on each
// other's files. When an agent completes, its diff is extracted and the worktree
// is removed (or kept for debugging on failure).
package worktree

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// Manager manages git worktrees for agent isolation.
type Manager struct {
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

	// Check if already exists
	if _, err := os.Stat(worktreePath); err == nil {
		// Try to remove it first (stale worktree from previous run)
		if rmErr := m.removeWorktree(worktreePath); rmErr != nil {
			return "", fmt.Errorf("worktree path already exists and removal failed: %s — %w", worktreePath, rmErr)
		}
	}

	// git worktree add --detach <path> HEAD
	// --detach avoids creating a new branch that would clutter the repo
	cmd := exec.Command("git", "worktree", "add", "--detach", worktreePath, "HEAD") // #nosec G204 -- fixed git executable; worktreePath is an internal managed path.
	cmd.Dir = m.projectRoot
	out, err := cmd.CombinedOutput()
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
	return m.removeWorktree(worktreePath)
}

// removeWorktree is the internal implementation.
func (m *Manager) removeWorktree(worktreePath string) error {
	// git worktree remove <path> --force
	cmd := exec.Command("git", "worktree", "remove", worktreePath, "--force") // #nosec G204 -- fixed git executable; worktreePath is an internal managed path.
	cmd.Dir = m.projectRoot
	out, err := cmd.CombinedOutput()
	if err != nil {
		// Fallback: manual cleanup
		if rmErr := os.RemoveAll(worktreePath); rmErr != nil {
			return fmt.Errorf("git worktree remove failed: %w; fallback cleanup failed: %v\n%s", err, rmErr, strings.TrimSpace(string(out)))
		}
		// Also prune
		if pruneErr := exec.Command("git", "worktree", "prune").Run(); pruneErr != nil { // #nosec G204 -- fixed git executable and static args.
			return fmt.Errorf("git worktree remove failed: %w; prune failed: %v\n%s", err, pruneErr, strings.TrimSpace(string(out)))
		}
		return fmt.Errorf("git worktree remove failed: %w\n%s", err, strings.TrimSpace(string(out)))
	}
	return nil
}

// Diff returns the unified diff between the worktree and its base (HEAD at creation time),
// including content of untracked new files as "new file" sections.
func (m *Manager) Diff(worktreePath string) (string, error) {
	if m == nil {
		return "", fmt.Errorf("manager is nil")
	}
	var sb strings.Builder
	// Modified/deleted files
	cmd := exec.Command("git", "-C", worktreePath, "diff", "HEAD") // #nosec G204 -- fixed git executable; worktreePath is an internal managed path.
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("git diff failed: %w\n%s", err, strings.TrimSpace(string(out)))
	}
	sb.Write(out)
	// Untracked new files — include content as "new file" (safe: skip binary/large)
	untrackedCmd := exec.Command("git", "-C", worktreePath, "ls-files", "--others", "--exclude-standard") // #nosec G204 -- fixed git executable; worktreePath is an internal managed path.
	if untrackedOut, uErr := untrackedCmd.CombinedOutput(); uErr == nil {
		for _, line := range strings.Split(strings.TrimSpace(string(untrackedOut)), "\n") {
			line = strings.TrimSpace(line)
			if line == "" || isBinaryExt(line) {
				continue
			}
			fullPath := filepath.Join(worktreePath, line)
			info, statErr := os.Stat(fullPath)
			if statErr != nil || info.Size() > 500*1024 { // skip > 500KB
				continue
			}
			content, rErr := os.ReadFile(fullPath) // #nosec G304 -- fullPath comes from git ls-files output under worktreePath and is size/binary checked.
			if rErr != nil {
				continue
			}
			if isBinaryContent(content) {
				continue
			}
			fmt.Fprintf(&sb, "\ndiff --git a/%s b/%s\n", line, line)
			sb.WriteString("new file mode 100644\n")
			sb.WriteString("--- /dev/null\n")
			fmt.Fprintf(&sb, "+++ b/%s\n", line)
			lines := strings.Split(string(content), "\n")
			fmt.Fprintf(&sb, "@@ -0,0 +1,%d @@\n", len(lines))
			for _, l := range lines {
				sb.WriteString("+" + l + "\n")
			}
		}
	}
	return sb.String(), nil
}

// DiffStat returns a summary of changes (git diff --stat).
func (m *Manager) DiffStat(worktreePath string) (string, error) {
	if m == nil {
		return "", fmt.Errorf("manager is nil")
	}
	cmd := exec.Command("git", "-C", worktreePath, "diff", "HEAD", "--stat") // #nosec G204 -- fixed git executable; worktreePath is an internal managed path.
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("git diff --stat failed: %w\n%s", err, strings.TrimSpace(string(out)))
	}
	return string(out), nil
}

// DiffFiles returns the list of files that were changed in the worktree,
// including modified, deleted, AND untracked new files.
func (m *Manager) DiffFiles(worktreePath string) ([]string, error) {
	if m == nil {
		return nil, fmt.Errorf("manager is nil")
	}
	var files []string
	// Modified/deleted files
	cmd := exec.Command("git", "-C", worktreePath, "diff", "HEAD", "--name-only") // #nosec G204 -- fixed git executable; worktreePath is an internal managed path.
	out, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("git diff --name-only failed: %w\n%s", err, strings.TrimSpace(string(out)))
	}
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		if line = strings.TrimSpace(line); line != "" {
			files = append(files, line)
		}
	}
	// Untracked new files — filter same as Diff (skip binary/large)
	untrackedCmd := exec.Command("git", "-C", worktreePath, "ls-files", "--others", "--exclude-standard") // #nosec G204 -- fixed git executable; worktreePath is an internal managed path.
	if untrackedOut, uErr := untrackedCmd.CombinedOutput(); uErr == nil {
		for _, line := range strings.Split(strings.TrimSpace(string(untrackedOut)), "\n") {
			if line = strings.TrimSpace(line); line != "" {
				if isBinaryExt(line) {
					continue
				}
				fullPath := filepath.Join(worktreePath, line)
				if info, stErr := os.Stat(fullPath); stErr != nil || info.Size() > 500*1024 {
					continue
				}
				files = append(files, line)
			}
		}
	}
	return files, nil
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
			if err := m.removeWorktree(path); err == nil {
				removed++
			}
		}
	}
	return removed, nil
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
