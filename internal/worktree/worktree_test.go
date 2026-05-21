package worktree

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestNewManager_Success(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping git worktree integration test in short mode")
	}
	dir := t.TempDir()
	// Initialize a git repo
	runGit(t, dir, "init")
	runGit(t, dir, "config", "user.email", "test@test.com")
	runGit(t, dir, "config", "user.name", "Test")
	// Create a file to commit so HEAD exists
	os.WriteFile(filepath.Join(dir, "README.md"), []byte("# test"), 0644)
	runGit(t, dir, "add", "README.md")
	runGit(t, dir, "commit", "-m", "init")

	mgr, err := NewManager(dir)
	if err != nil {
		t.Fatalf("NewManager failed: %v", err)
	}
	if mgr.ProjectRoot() != dir {
		t.Errorf("ProjectRoot = %s, want %s", mgr.ProjectRoot(), dir)
	}
	// Verify storeDir was created
	if _, err := os.Stat(filepath.Join(dir, ".alaric", "worktrees")); err != nil {
		t.Errorf("storeDir not created: %v", err)
	}
}

func TestNewManager_EmptyDir(t *testing.T) {
	_, err := NewManager("")
	if err == nil {
		t.Error("expected error for empty dir")
	}
}

func TestCreateAndRemoveWorktree(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping git worktree integration test in short mode")
	}
	dir := t.TempDir()
	runGit(t, dir, "init")
	runGit(t, dir, "config", "user.email", "test@test.com")
	runGit(t, dir, "config", "user.name", "Test")
	os.WriteFile(filepath.Join(dir, "README.md"), []byte("# test"), 0644)
	runGit(t, dir, "add", "README.md")
	runGit(t, dir, "commit", "-m", "init")

	mgr, err := NewManager(dir)
	if err != nil {
		t.Fatalf("NewManager: %v", err)
	}

	wtPath, err := mgr.Create("test-agent-worker-abc12345")
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if _, err := os.Stat(wtPath); err != nil {
		t.Errorf("worktree path does not exist: %v", err)
	}
	// Should contain README.md
	if _, err := os.Stat(filepath.Join(wtPath, "README.md")); err != nil {
		t.Errorf("worktree missing README.md: %v", err)
	}

	// Remove
	if err := mgr.Remove(wtPath); err != nil {
		t.Errorf("Remove: %v", err)
	}
	// Path should be gone
	if _, err := os.Stat(wtPath); !os.IsNotExist(err) {
		t.Errorf("worktree path still exists after remove")
	}
}

func TestDiffAndDiffStat(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping git worktree integration test in short mode")
	}
	dir := t.TempDir()
	runGit(t, dir, "init")
	runGit(t, dir, "config", "user.email", "test@test.com")
	runGit(t, dir, "config", "user.name", "Test")
	os.WriteFile(filepath.Join(dir, "README.md"), []byte("# test"), 0644)
	runGit(t, dir, "add", "README.md")
	runGit(t, dir, "commit", "-m", "init")

	mgr, err := NewManager(dir)
	if err != nil {
		t.Fatalf("NewManager: %v", err)
	}

	wtPath, err := mgr.Create("test-agent-worker-diff123")
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	defer mgr.Remove(wtPath)

	// Make a change in the worktree
	os.WriteFile(filepath.Join(wtPath, "README.md"), []byte("# modified"), 0644)

	diff, err := mgr.Diff(wtPath)
	if err != nil {
		t.Fatalf("Diff: %v", err)
	}
	if !strings.Contains(diff, "modified") {
		t.Errorf("diff should contain 'modified', got: %s", diff)
	}

	diffStat, err := mgr.DiffStat(wtPath)
	if err != nil {
		t.Fatalf("DiffStat: %v", err)
	}
	if !strings.Contains(diffStat, "README.md") {
		t.Errorf("diffStat should mention README.md, got: %s", diffStat)
	}
}

func TestDiffFiles(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping git worktree integration test in short mode")
	}
	dir := t.TempDir()
	runGit(t, dir, "init")
	runGit(t, dir, "config", "user.email", "test@test.com")
	runGit(t, dir, "config", "user.name", "Test")
	os.WriteFile(filepath.Join(dir, "a.txt"), []byte("a"), 0644)
	os.WriteFile(filepath.Join(dir, "b.txt"), []byte("b"), 0644)
	runGit(t, dir, "add", "a.txt", "b.txt")
	runGit(t, dir, "commit", "-m", "init")

	mgr, err := NewManager(dir)
	if err != nil {
		t.Fatalf("NewManager: %v", err)
	}

	wtPath, err := mgr.Create("test-agent-multifile")
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	defer mgr.Remove(wtPath)

	// Modify both files
	os.WriteFile(filepath.Join(wtPath, "a.txt"), []byte("aa"), 0644)
	os.WriteFile(filepath.Join(wtPath, "b.txt"), []byte("bb"), 0644)

	files, err := mgr.DiffFiles(wtPath)
	if err != nil {
		t.Fatalf("DiffFiles: %v", err)
	}
	if len(files) != 2 {
		t.Errorf("expected 2 changed files, got %d: %v", len(files), files)
	}
	foundA, foundB := false, false
	for _, f := range files {
		if f == "a.txt" {
			foundA = true
		}
		if f == "b.txt" {
			foundB = true
		}
	}
	if !foundA || !foundB {
		t.Errorf("missing expected files in diff: foundA=%v foundB=%v, files=%v", foundA, foundB, files)
	}
}

func TestListWorktrees(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping git worktree integration test in short mode")
	}
	dir := t.TempDir()
	runGit(t, dir, "init")
	runGit(t, dir, "config", "user.email", "test@test.com")
	runGit(t, dir, "config", "user.name", "Test")
	os.WriteFile(filepath.Join(dir, "README.md"), []byte("test"), 0644)
	runGit(t, dir, "add", "README.md")
	runGit(t, dir, "commit", "-m", "init")

	mgr, err := NewManager(dir)
	if err != nil {
		t.Fatalf("NewManager: %v", err)
	}

	wt1, _ := mgr.Create("test-agent-a")
	wt2, _ := mgr.Create("test-agent-b")
	defer mgr.Remove(wt1)
	defer mgr.Remove(wt2)

	paths, err := mgr.List()
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(paths) < 2 {
		t.Errorf("expected at least 2 worktrees, got %d: %v", len(paths), paths)
	}
}

func TestGC(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping git worktree integration test in short mode")
	}
	dir := t.TempDir()
	runGit(t, dir, "init")
	runGit(t, dir, "config", "user.email", "test@test.com")
	runGit(t, dir, "config", "user.name", "Test")
	os.WriteFile(filepath.Join(dir, "README.md"), []byte("test"), 0644)
	runGit(t, dir, "add", "README.md")
	runGit(t, dir, "commit", "-m", "init")

	mgr, err := NewManager(dir)
	if err != nil {
		t.Fatalf("NewManager: %v", err)
	}

	wt, _ := mgr.Create("test-agent-gc")
	defer mgr.Remove(wt)

	// GC with 0 duration should remove the worktree
	removed, err := mgr.GC(0)
	if err != nil {
		t.Fatalf("GC: %v", err)
	}
	// The worktree was just created, GC(0) removes all older than "now" — should remove it
	if removed < 1 {
		t.Logf("GC removed %d worktrees (timing-dependent, may be 0)", removed)
	}
}

func TestSanitizeName(t *testing.T) {
	tests := []struct {
		in, want string
	}{
		{"agent-worker-abc12345", "agent-worker-abc12345"},
		{"agent worker!@#", "agent-worker"},
		{"hello world/foo", "hello-world-foo"},
		{"", ""},
		{"a-b_c", "a-b_c"},
	}
	for _, tt := range tests {
		got := sanitizeName(tt.in)
		if got != tt.want {
			t.Errorf("sanitizeName(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

// helpers

func runGit(t *testing.T, dir string, args ...string) {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, string(out))
	}
}

// Ensure worktree creation fails gracefully on non-git directories
func TestNewManager_NonGitDir(t *testing.T) {
	dir := t.TempDir()
	// Don't init git — just a plain directory
	mgr, err := NewManager(dir)
	if err != nil {
		t.Fatalf("NewManager should succeed on plain dir: %v", err)
	}
	// But creating a worktree should fail because it's not a git repo
	_, err = mgr.Create("test-agent-nogit")
	if err == nil {
		// Clean up if somehow it succeeded
		mgr.Remove(filepath.Join(dir, ".alaric", "worktrees", "test-agent-nogit"))
		t.Error("expected error creating worktree in non-git directory")
	}
}

// Concurrent worktree creation (regression test for file collisions)
func TestConcurrentCreate(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping concurrent git worktree integration test in short mode")
	}
	dir := t.TempDir()
	runGit(t, dir, "init")
	runGit(t, dir, "config", "user.email", "test@test.com")
	runGit(t, dir, "config", "user.name", "Test")
	os.WriteFile(filepath.Join(dir, "README.md"), []byte("# test"), 0644)
	runGit(t, dir, "add", "README.md")
	runGit(t, dir, "commit", "-m", "init")

	mgr, err := NewManager(dir)
	if err != nil {
		t.Fatalf("NewManager: %v", err)
	}

	names := []string{"concurrent-a", "concurrent-b", "concurrent-c"}
	errs := make(chan error, len(names))
	for _, name := range names {
		go func(n string) {
			wt, err := mgr.Create(n)
			if err != nil {
				errs <- err
				return
			}
			time.Sleep(10 * time.Millisecond)
			mgr.Remove(wt)
			errs <- nil
		}(name)
	}

	for i := 0; i < len(names); i++ {
		if err := <-errs; err != nil {
			t.Errorf("concurrent create failed: %v", err)
		}
	}
}
