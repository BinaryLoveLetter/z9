package git

import (
	"os"
	"path/filepath"
	"testing"
)

// ============================================================================
// New operations: GetStatus, ListBranches, GetRecentLog, SwitchBranch, DeleteBranch
// ============================================================================

func TestGetStatus(t *testing.T) {
	skipShortGitIntegration(t)
	dir := t.TempDir()
	initGitRepo(t, dir)
	os.WriteFile(filepath.Join(dir, "a.txt"), []byte("a"), 0644)
	runGit(t, dir, "add", "a.txt")
	runGit(t, dir, "commit", "-m", "init")

	status, err := GetStatus(dir)
	if err != nil {
		t.Fatalf("GetStatus: %v", err)
	}
	if status.Branch == "" {
		t.Error("expected non-empty branch name")
	}
	if status.Dirty {
		t.Error("expected clean repo")
	}
}

func TestGetStatusDirty(t *testing.T) {
	skipShortGitIntegration(t)
	dir := t.TempDir()
	initGitRepo(t, dir)
	os.WriteFile(filepath.Join(dir, "a.txt"), []byte("a"), 0644)
	runGit(t, dir, "add", "a.txt")
	runGit(t, dir, "commit", "-m", "init")

	// Create a new file to make repo dirty
	os.WriteFile(filepath.Join(dir, "dirty.txt"), []byte("dirty"), 0644)
	status, err := GetStatus(dir)
	if err != nil {
		t.Fatalf("GetStatus: %v", err)
	}
	if !status.Dirty {
		t.Error("expected dirty repo")
	}
}

func TestListBranches(t *testing.T) {
	skipShortGitIntegration(t)
	dir := t.TempDir()
	initGitRepo(t, dir)
	os.WriteFile(filepath.Join(dir, "a.txt"), []byte("a"), 0644)
	runGit(t, dir, "add", "a.txt")
	runGit(t, dir, "commit", "-m", "init")

	branches, err := ListBranches(dir)
	if err != nil {
		t.Fatalf("ListBranches: %v", err)
	}
	if len(branches) == 0 {
		t.Error("expected at least one branch")
	}
	// Should have a current branch
	found := false
	for _, b := range branches {
		if b.Current {
			found = true
			break
		}
	}
	if !found {
		t.Error("expected a current branch")
	}
}

func TestSwitchBranch(t *testing.T) {
	skipShortGitIntegration(t)
	dir := t.TempDir()
	initGitRepo(t, dir)
	os.WriteFile(filepath.Join(dir, "a.txt"), []byte("a"), 0644)
	runGit(t, dir, "add", "a.txt")
	runGit(t, dir, "commit", "-m", "init")

	// Create feature branch
	if err := CreateBranch(dir, "feature"); err != nil {
		t.Fatalf("CreateBranch: %v", err)
	}

	// Switch back to main/master
	if err := SwitchBranch(dir, "main"); err != nil {
		if err := SwitchBranch(dir, "master"); err != nil {
			t.Fatalf("SwitchBranch: %v", err)
		}
	}

	branch, _ := CurrentBranch(dir)
	if branch != "main" && branch != "master" {
		t.Errorf("expected main or master, got %s", branch)
	}
}

func TestDeleteBranch(t *testing.T) {
	skipShortGitIntegration(t)
	dir := t.TempDir()
	initGitRepo(t, dir)
	os.WriteFile(filepath.Join(dir, "a.txt"), []byte("a"), 0644)
	runGit(t, dir, "add", "a.txt")
	runGit(t, dir, "commit", "-m", "init")

	// Get current branch name
	currentBranch, _ := CurrentBranch(dir)

	// Create feature branch (but don't switch to it)
	runGit(t, dir, "branch", "feature")

	// Delete feature branch (we're still on main/master)
	err := DeleteBranch(dir, "feature")
	if err != nil {
		t.Fatalf("DeleteBranch: %v", err)
	}
	// Verify branch is deleted
	branches, _ := ListBranches(dir)
	for _, b := range branches {
		if b.Name == "feature" {
			t.Error("feature branch should be deleted")
		}
	}
	// Verify we're still on original branch
	branch, _ := CurrentBranch(dir)
	if branch != currentBranch {
		t.Errorf("expected to stay on %s, got %s", currentBranch, branch)
	}
}

func TestGetRecentLog(t *testing.T) {
	skipShortGitIntegration(t)
	dir := t.TempDir()
	initGitRepo(t, dir)
	os.WriteFile(filepath.Join(dir, "a.txt"), []byte("a"), 0644)
	runGit(t, dir, "add", "a.txt")
	runGit(t, dir, "commit", "-m", "first commit")

	os.WriteFile(filepath.Join(dir, "b.txt"), []byte("b"), 0644)
	runGit(t, dir, "add", "b.txt")
	runGit(t, dir, "commit", "-m", "second commit")

	commits, err := GetRecentLog(dir, 10)
	if err != nil {
		t.Fatalf("GetRecentLog: %v", err)
	}
	if len(commits) < 2 {
		t.Errorf("expected at least 2 commits, got %d", len(commits))
	}
	if commits[0].Hash == "" {
		t.Error("expected non-empty hash")
	}
	if commits[0].Message != "second commit" {
		t.Errorf("expected 'second commit', got %s", commits[0].Message)
	}
}

// ============================================================================
// Edge case tests
// ============================================================================

func TestGetRecentLog_DefaultLimit(t *testing.T) {
	skipShortGitIntegration(t)
	dir := t.TempDir()
	initGitRepo(t, dir)
	os.WriteFile(filepath.Join(dir, "a.txt"), []byte("a"), 0644)
	runGit(t, dir, "add", "a.txt")
	runGit(t, dir, "commit", "-m", "init")

	// Test with n <= 0 (should default to 20)
	commits, err := GetRecentLog(dir, 0)
	if err != nil {
		t.Fatalf("GetRecentLog with n=0: %v", err)
	}
	if len(commits) != 1 {
		t.Errorf("expected 1 commit, got %d", len(commits))
	}
}

func TestGetRecentLog_WithPipeInMessage(t *testing.T) {
	skipShortGitIntegration(t)
	dir := t.TempDir()
	initGitRepo(t, dir)
	os.WriteFile(filepath.Join(dir, "a.txt"), []byte("a"), 0644)
	runGit(t, dir, "add", "a.txt")
	runGit(t, dir, "commit", "-m", "fix: handle A | B cases")

	commits, err := GetRecentLog(dir, 10)
	if err != nil {
		t.Fatalf("GetRecentLog: %v", err)
	}
	if len(commits) != 1 {
		t.Fatalf("expected 1 commit, got %d", len(commits))
	}
	if commits[0].Message != "fix: handle A | B cases" {
		t.Errorf("expected 'fix: handle A | B cases', got %s", commits[0].Message)
	}
}

func TestCommit_EmptyMessage(t *testing.T) {
	skipShortGitIntegration(t)
	dir := t.TempDir()
	initGitRepo(t, dir)
	os.WriteFile(filepath.Join(dir, "a.txt"), []byte("a"), 0644)
	runGit(t, dir, "add", "a.txt")
	runGit(t, dir, "commit", "-m", "init")

	os.WriteFile(filepath.Join(dir, "a.txt"), []byte("modified"), 0644)
	StageAll(dir)

	err := Commit(dir, "")
	if err == nil {
		t.Error("expected error for empty commit message")
	}
}

func TestSwitchBranch_Nonexistent(t *testing.T) {
	skipShortGitIntegration(t)
	dir := t.TempDir()
	initGitRepo(t, dir)
	os.WriteFile(filepath.Join(dir, "a.txt"), []byte("a"), 0644)
	runGit(t, dir, "add", "a.txt")
	runGit(t, dir, "commit", "-m", "init")

	err := SwitchBranch(dir, "nonexistent-branch")
	if err == nil {
		t.Error("expected error for nonexistent branch")
	}
}

func TestDeleteBranch_Unmerged(t *testing.T) {
	skipShortGitIntegration(t)
	dir := t.TempDir()
	initGitRepo(t, dir)
	os.WriteFile(filepath.Join(dir, "a.txt"), []byte("a"), 0644)
	runGit(t, dir, "add", "a.txt")
	runGit(t, dir, "commit", "-m", "init")

	// Get current branch name
	currentBranch, _ := CurrentBranch(dir)

	// Create feature branch with new commit
	runGit(t, dir, "checkout", "-b", "feature")
	os.WriteFile(filepath.Join(dir, "b.txt"), []byte("b"), 0644)
	runGit(t, dir, "add", "b.txt")
	runGit(t, dir, "commit", "-m", "feature commit")

	// Switch back to original branch
	runGit(t, dir, "checkout", currentBranch)

	// Try to delete unmerged branch (should fail with -d)
	err := DeleteBranch(dir, "feature")
	if err == nil {
		t.Error("expected error for unmerged branch deletion")
	}
}

func TestUrlEncode_SpecialChars(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"hello world", "hello+world"},
		{"foo&bar=baz", "foo%26bar%3Dbaz"},
		{"100%", "100%25"},
		{"a+b", "a%2Bb"},
	}
	for _, tt := range tests {
		result := urlEncode(tt.input)
		if result != tt.expected {
			t.Errorf("urlEncode(%q) = %q, want %q", tt.input, result, tt.expected)
		}
	}
}

func TestDetectDefaultBranch(t *testing.T) {
	skipShortGitIntegration(t)
	dir := t.TempDir()
	initGitRepo(t, dir)
	os.WriteFile(filepath.Join(dir, "a.txt"), []byte("a"), 0644)
	runGit(t, dir, "add", "a.txt")
	runGit(t, dir, "commit", "-m", "init")
	runGit(t, dir, "remote", "add", "origin", "https://github.com/owner/repo.git")

	// Without symbolic-ref set, should fallback to "main"
	branch := DetectDefaultBranch(dir)
	if branch != "main" {
		t.Errorf("expected 'main', got %s", branch)
	}
}
