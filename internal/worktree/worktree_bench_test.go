package worktree

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
)

var worktreeBenchFileCounts = []int{10, 100, 1000}

type worktreeBenchRepo struct {
	dir string
	mgr *Manager
}

// BenchmarkWorktreeCreateRemove 测量 git worktree 创建+删除的端到端开销。
// 这是多 agent 隔离的 I/O 基线，用于评估未来 worktree pooling 的收益空间。
func BenchmarkWorktreeCreateRemove(b *testing.B) {
	if testing.Short() {
		b.Skip("skipping git worktree benchmark in short mode")
	}
	for _, fileCount := range worktreeBenchFileCounts {
		b.Run(fmt.Sprintf("files=%d", fileCount), func(b *testing.B) {
			repo := newWorktreeBenchRepo(b, fileCount)
			b.ResetTimer()
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				name := fmt.Sprintf("end-to-end-%d", i)
				wtPath, err := repo.mgr.Create(name)
				if err != nil {
					b.Fatalf("Create: %v", err)
				}
				if err := repo.mgr.Remove(wtPath); err != nil {
					b.Fatalf("Remove: %v", err)
				}
			}
		})
	}
}

// BenchmarkWorktreeCreate 单独测量 create 开销，remove 只作为停表后的清理动作。
func BenchmarkWorktreeCreate(b *testing.B) {
	if testing.Short() {
		b.Skip("skipping git worktree benchmark in short mode")
	}
	for _, fileCount := range worktreeBenchFileCounts {
		b.Run(fmt.Sprintf("files=%d", fileCount), func(b *testing.B) {
			repo := newWorktreeBenchRepo(b, fileCount)
			b.ResetTimer()
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				name := fmt.Sprintf("create-%d", i)
				wtPath, err := repo.mgr.Create(name)
				if err != nil {
					b.Fatalf("Create: %v", err)
				}
				b.StopTimer()
				if err := repo.mgr.Remove(wtPath); err != nil {
					b.Fatalf("cleanup Remove: %v", err)
				}
				b.StartTimer()
			}
		})
	}
}

// BenchmarkWorktreeRemove 单独测量 remove 开销，create 只作为停表后的准备动作。
func BenchmarkWorktreeRemove(b *testing.B) {
	if testing.Short() {
		b.Skip("skipping git worktree benchmark in short mode")
	}
	for _, fileCount := range worktreeBenchFileCounts {
		b.Run(fmt.Sprintf("files=%d", fileCount), func(b *testing.B) {
			repo := newWorktreeBenchRepo(b, fileCount)
			b.ResetTimer()
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				b.StopTimer()
				name := fmt.Sprintf("remove-%d", i)
				wtPath, err := repo.mgr.Create(name)
				if err != nil {
					b.Fatalf("setup Create: %v", err)
				}
				b.StartTimer()
				if err := repo.mgr.Remove(wtPath); err != nil {
					b.Fatalf("Remove: %v", err)
				}
			}
		})
	}
}

// BenchmarkWorktreeCreateParallel 测量并发 create 的 git 锁争用。
// remove 在停表后统一清理，避免把清理成本混入 create 维度。
func BenchmarkWorktreeCreateParallel(b *testing.B) {
	if testing.Short() {
		b.Skip("skipping git worktree benchmark in short mode")
	}
	for _, fileCount := range worktreeBenchFileCounts {
		b.Run(fmt.Sprintf("files=%d", fileCount), func(b *testing.B) {
			repo := newWorktreeBenchRepo(b, fileCount)
			var nextID int64
			var createdMu sync.Mutex
			created := make([]string, 0, b.N)
			b.Cleanup(func() {
				for _, wtPath := range created {
					_ = repo.mgr.Remove(wtPath)
				}
			})

			b.ResetTimer()
			b.ReportAllocs()
			b.RunParallel(func(pb *testing.PB) {
				for pb.Next() {
					id := atomic.AddInt64(&nextID, 1) - 1
					wtPath, err := repo.mgr.Create(fmt.Sprintf("parallel-%d", id))
					if err != nil {
						b.Fatalf("Create: %v", err)
					}
					createdMu.Lock()
					created = append(created, wtPath)
					createdMu.Unlock()
				}
			})
			b.StopTimer()
			for _, wtPath := range created {
				if err := repo.mgr.Remove(wtPath); err != nil {
					b.Fatalf("cleanup Remove: %v", err)
				}
			}
			createdMu.Lock()
			created = nil
			createdMu.Unlock()
		})
	}
}

// BenchmarkWorktreeReuseResetClean 测量 pooling 复用候选 worktree 的归还清理成本。
// 它不包含 create/remove，只测一个已存在 worktree 上的 reset+clean 对照成本。
func BenchmarkWorktreeReuseResetClean(b *testing.B) {
	if testing.Short() {
		b.Skip("skipping git worktree benchmark in short mode")
	}
	for _, fileCount := range worktreeBenchFileCounts {
		b.Run(fmt.Sprintf("files=%d", fileCount), func(b *testing.B) {
			repo := newWorktreeBenchRepo(b, fileCount)
			wtPath, err := repo.mgr.Create("reuse-reset-clean")
			if err != nil {
				b.Fatalf("setup Create: %v", err)
			}
			b.Cleanup(func() {
				_ = repo.mgr.Remove(wtPath)
			})

			trackedPath := filepath.Join(wtPath, "src", "file_0000.txt")
			untrackedPath := filepath.Join(wtPath, "src", "pool-untracked.txt")

			b.ResetTimer()
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				b.StopTimer()
				if err := os.WriteFile(trackedPath, fmt.Appendf(nil, "dirty bench file %d\n", i), 0644); err != nil {
					b.Fatalf("dirty tracked file: %v", err)
				}
				if err := os.WriteFile(untrackedPath, fmt.Appendf(nil, "untracked bench file %d\n", i), 0644); err != nil {
					b.Fatalf("write untracked file: %v", err)
				}
				b.StartTimer()

				runGitB(b, wtPath, "reset", "--hard", "HEAD")
				runGitB(b, wtPath, "clean", "-fdx")
			}
		})
	}
}

func newWorktreeBenchRepo(b *testing.B, fileCount int) worktreeBenchRepo {
	b.Helper()
	dir := b.TempDir()
	runGitB(b, dir, "init")
	runGitB(b, dir, "config", "user.email", "bench@test.com")
	runGitB(b, dir, "config", "user.name", "Bench")

	srcDir := filepath.Join(dir, "src")
	if err := os.MkdirAll(srcDir, 0755); err != nil {
		b.Fatalf("create src dir: %v", err)
	}
	for i := 0; i < fileCount; i++ {
		path := filepath.Join(srcDir, fmt.Sprintf("file_%04d.txt", i))
		content := fmt.Appendf(nil, "bench file %d\n", i)
		if err := os.WriteFile(path, content, 0644); err != nil {
			b.Fatalf("write %s: %v", path, err)
		}
	}
	runGitB(b, dir, "add", ".")
	runGitB(b, dir, "commit", "-m", "init")

	mgr, err := NewManager(dir)
	if err != nil {
		b.Fatalf("NewManager: %v", err)
	}
	return worktreeBenchRepo{dir: dir, mgr: mgr}
}

func runGitB(b *testing.B, dir string, args ...string) {
	b.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		b.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, string(out))
	}
}
