package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunWebReviewGitCommandRejectsMissingWorkingDir(t *testing.T) {
	out, err := runWebReviewGitCommand("", nil, "status")
	if err == nil {
		t.Fatal("expected missing working directory error")
	}
	if len(out) != 0 {
		t.Fatalf("expected no output for rejected command, got %q", string(out))
	}
	if !strings.Contains(err.Error(), "working directory not configured") {
		t.Fatalf("expected working directory error, got %v", err)
	}
}

func TestWebReviewAppendNewFilePatchPreservesEmptyAndNoTrailingNewline(t *testing.T) {
	skipRealGitIntegrationInShort(t)

	repoRoot := t.TempDir()
	runWebGitTestCommand(t, repoRoot, "init")
	runWebGitTestCommand(t, repoRoot, "config", "user.email", "test@example.invalid")
	runWebGitTestCommand(t, repoRoot, "config", "user.name", "Test User")
	if err := os.WriteFile(filepath.Join(repoRoot, "base.txt"), []byte("base\n"), 0600); err != nil {
		t.Fatalf("write base file: %v", err)
	}
	runWebGitTestCommand(t, repoRoot, "add", "base.txt")
	runWebGitTestCommand(t, repoRoot, "commit", "-m", "base")

	var patch strings.Builder
	webReviewAppendNewFilePatch(&patch, "empty.txt", "")
	webReviewAppendNewFilePatch(&patch, "no-newline.txt", "hello")

	if out, err := runWebReviewGitCommand(repoRoot, strings.NewReader(patch.String()), "apply"); err != nil {
		t.Fatalf("git apply generated new-file patch failed: %v\n%s\npatch:\n%s", err, string(out), patch.String())
	}
	emptyInfo, err := os.Stat(filepath.Join(repoRoot, "empty.txt"))
	if err != nil {
		t.Fatalf("stat empty file: %v", err)
	}
	if emptyInfo.Size() != 0 {
		t.Fatalf("empty file should remain empty, got %d bytes", emptyInfo.Size())
	}
	noNewline, err := os.ReadFile(filepath.Join(repoRoot, "no-newline.txt"))
	if err != nil {
		t.Fatalf("read no-newline file: %v", err)
	}
	if string(noNewline) != "hello" {
		t.Fatalf("new file without trailing newline was changed to %q", string(noNewline))
	}
}
