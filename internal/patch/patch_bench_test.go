package patch

import (
	"fmt"
	"strings"
	"testing"
)

func BenchmarkScanForward_1K(t *testing.B) {
	lines := generateLines(1000)
	needle := "FIND_ME_HERE"
	lines[500] = needle

	t.ResetTimer()
	for i := 0; i < t.N; i++ {
		scanForward(lines, 0, needle)
	}
}

func BenchmarkScanForward_10K(t *testing.B) {
	lines := generateLines(10000)
	needle := "FIND_ME_HERE"
	lines[5000] = needle

	t.ResetTimer()
	for i := 0; i < t.N; i++ {
		scanForward(lines, 0, needle)
	}
}

func BenchmarkScanForward_100K(t *testing.B) {
	lines := generateLines(100000)
	needle := "FIND_ME_HERE"
	lines[50000] = needle

	t.ResetTimer()
	for i := 0; i < t.N; i++ {
		scanForward(lines, 0, needle)
	}
}

func BenchmarkApplyHunks_Small(t *testing.B) {
	original := strings.Repeat("line content here\n", 100)
	p, _ := ExtractPatch(`*** Begin Patch
*** Update File: test.txt
@@ line
  line content here
- line content here
+ new line content here
  line content here
*** End Patch`)

	t.ResetTimer()
	for i := 0; i < t.N; i++ {
		applyHunks(original, p.Hunks)
	}
}

func BenchmarkApplyHunks_Large(t *testing.B) {
	original := strings.Repeat("line content here\n", 10000)
	p, _ := ExtractPatch(`*** Begin Patch
*** Update File: test.txt
@@ line
  line content here
- line content here
+ new line content here
  line content here
*** End Patch`)

	t.ResetTimer()
	for i := 0; i < t.N; i++ {
		applyHunks(original, p.Hunks)
	}
}

func BenchmarkFindMatch(t *testing.B) {
	lines := generateLines(1000)
	anchor := 500
	hunk := &Hunk{
		Type: HunkUpdateFile,
		OldLines: []string{
			generateLines(5)[0],
			generateLines(5)[1],
			generateLines(5)[2],
		},
	}

	t.ResetTimer()
	for i := 0; i < t.N; i++ {
		findMatch(lines, anchor, hunk)
	}
}

func BenchmarkAtomicWriteFile(t *testing.B) {
	tmpDir := t.TempDir()
	filePath := tmpDir + "/bench.txt"
	data := []byte(strings.Repeat("a", 10240)) // 10KB

	t.ResetTimer()
	for i := 0; i < t.N; i++ {
		AtomicWriteFile(filePath, data)
	}
}

func generateLines(n int) []string {
	lines := make([]string, n)
	for i := 0; i < n; i++ {
		lines[i] = fmt.Sprintf("line_%08d", i)
	}
	return lines
}
