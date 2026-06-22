package worktree

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// BenchmarkWorktreeCreateRemove 测量 git worktree 创建+删除的端到端开销。
// 这是多 agent 隔离的 I/O 基线，用于评估未来 worktree pooling 的收益空间。
func BenchmarkWorktreeCreateRemove(b *testing.B) {
	if testing.Short() {
		b.Skip("skipping git worktree benchmark in short mode")
	}
	dir := b.TempDir()
	runGitB(b, dir, "init")
	runGitB(b, dir, "config", "user.email", "bench@test.com")
	runGitB(b, dir, "config", "user.name", "Bench")
	if err := os.WriteFile(filepath.Join(dir, "README.md"), []byte("# bench"), 0644); err != nil {
		b.Fatalf("write README: %v", err)
	}
	runGitB(b, dir, "add", "README.md")
	runGitB(b, dir, "commit", "-m", "init")

	mgr, err := NewManager(dir)
	if err != nil {
		b.Fatalf("NewManager: %v", err)
	}

	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		name := fmt.Sprintf("bench-%d", i)
		wtPath, err := mgr.Create(name)
		if err != nil {
			b.Fatalf("Create: %v", err)
		}
		if err := mgr.Remove(wtPath); err != nil {
			b.Fatalf("Remove: %v", err)
		}
	}
}

func runGitB(b *testing.B, dir string, args ...string) {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		b.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, string(out))
	}
}
