package agent

import (
	"testing"
)

func TestNewDiffMerger(t *testing.T) {
	merger := NewDiffMerger()
	if merger == nil {
		t.Fatal("expected non-nil merger")
	}
}

func TestDiffMergerMerge_Empty(t *testing.T) {
	merger := NewDiffMerger()
	_, err := merger.Merge([]string{})
	if err == nil {
		t.Error("expected error for empty diffs")
	}
}

func TestMerge_SingleDiff(t *testing.T) {
	merger := NewDiffMerger()

	diff := `diff --git a/file.go b/file.go
index 1234567..abcdefg 100644
--- a/file.go
+++ b/file.go
@@ -1,3 +1,4 @@
 package main
+import "fmt"
 func main() {
 }`

	result, err := merger.Merge([]string{diff})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !result.Success {
		t.Error("expected success")
	}
	if result.FileCount != 1 {
		t.Errorf("expected 1 file, got %d", result.FileCount)
	}
}

func TestMerge_MultipleDiffsNoConflicts(t *testing.T) {
	merger := NewDiffMerger()

	diff1 := `diff --git a/a.go b/a.go
--- a/a.go
+++ b/a.go
@@ -1,3 +1,4 @@
 package main
+import "fmt"
 func main() {
 }`

	diff2 := `diff --git a/b.go b/b.go
--- a/b.go
+++ b/b.go
@@ -1,3 +1,4 @@
 package utils
+import "log"
 func helper() {
 }`

	result, err := merger.Merge([]string{diff1, diff2})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !result.Success {
		t.Error("expected success")
	}
	if result.FileCount != 2 {
		t.Errorf("expected 2 files, got %d", result.FileCount)
	}
}

func TestDiffMergerMerge_WithConflicts(t *testing.T) {
	merger := NewDiffMerger()

	diff1 := `diff --git a/file.go b/file.go
--- a/file.go
+++ b/file.go
@@ -1,3 +1,4 @@
 package main
+import "fmt"
 func main() {
 }`

	diff2 := `diff --git a/file.go b/file.go
--- a/file.go
+++ b/file.go
@@ -1,3 +1,4 @@
 package main
+import "log"
 func main() {
 }`

	result, err := merger.Merge([]string{diff1, diff2})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result.Success {
		t.Error("expected failure due to conflicts")
	}
	if len(result.Conflicts) != 1 {
		t.Errorf("expected 1 conflict, got %d", len(result.Conflicts))
	}
}

func TestParseDiffSections(t *testing.T) {
	merger := NewDiffMerger()

	diff := `diff --git a/a.go b/a.go
--- a/a.go
+++ b/a.go
@@ -1,3 +1,4 @@
 package main
+import "fmt"
 func main() {
 }
diff --git a/b.go b/b.go
--- a/b.go
+++ b/b.go
@@ -1,3 +1,4 @@
 package utils
+import "log"
 func helper() {
 }`

	sections := merger.parseDiffSections(diff)
	if len(sections) != 2 {
		t.Errorf("expected 2 sections, got %d", len(sections))
	}
}

func TestDiffMergerGetConflicts(t *testing.T) {
	merger := NewDiffMerger()

	result := &DiffMergeResult{
		Conflicts: []string{"a.go", "b.go"},
	}

	conflicts := merger.GetConflicts(result)
	if len(conflicts) != 2 {
		t.Errorf("expected 2 conflicts, got %d", len(conflicts))
	}
}

func TestDiffMergerHasConflicts(t *testing.T) {
	merger := NewDiffMerger()

	resultWithConflicts := &DiffMergeResult{
		Conflicts: []string{"a.go"},
	}
	if !merger.HasConflicts(resultWithConflicts) {
		t.Error("expected conflicts")
	}

	resultWithoutConflicts := &DiffMergeResult{
		Conflicts: []string{},
	}
	if merger.HasConflicts(resultWithoutConflicts) {
		t.Error("expected no conflicts")
	}
}

func TestDiffMergerString(t *testing.T) {
	merger := NewDiffMerger()

	result := &DiffMergeResult{
		Success:   true,
		FileCount: 2,
	}

	str := merger.String(result)
	if str == "" {
		t.Error("expected non-empty string")
	}
}
