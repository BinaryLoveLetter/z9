package patch

import (
	"os"
	"strings"
	"testing"
)

func TestParse_BasicUpdateFile(t *testing.T) {
	text := `*** Begin Patch
*** Update File: src/main.go
@@ func main() {
  fmt.Println("hello")
- old line
+ new line
  fmt.Println("world")
}
*** End Patch`

	p, err := Parse(text, ModeStrict)
	if err != nil {
		t.Fatalf("解析失败: %v", err)
	}
	if len(p.Hunks) != 1 {
		t.Fatalf("期待 1 个 hunk，得到 %d", len(p.Hunks))
	}
	h := p.Hunks[0]
	if h.Type != HunkUpdateFile {
		t.Errorf("期待 HunkUpdateFile，得到 %s", h.Type)
	}
	if h.File != "src/main.go" {
		t.Errorf("期待 src/main.go，得到 %s", h.File)
	}
	if h.ChangeContext != "func main() {" {
		t.Errorf("期待上下文 'func main() {'，得到 '%s'", h.ChangeContext)
	}
}

func TestParse_AddFile(t *testing.T) {
	text := `*** Begin Patch
*** Add File: src/new.go
package main

func NewFunction() string {
    return "hello"
}
*** End Patch`

	p, err := Parse(text, ModeStrict)
	if err != nil {
		t.Fatalf("解析失败: %v", err)
	}
	if len(p.Hunks) != 1 {
		t.Fatalf("期待 1 个 hunk，得到 %d", len(p.Hunks))
	}
	h := p.Hunks[0]
	if h.Type != HunkAddFile {
		t.Errorf("期待 HunkAddFile，得到 %s", h.Type)
	}
	if len(h.NewLines) < 3 {
		t.Errorf("期待至少 3 行新内容，得到 %d", len(h.NewLines))
	}
}

func TestParse_DeleteFile(t *testing.T) {
	text := `*** Begin Patch
*** Delete File: src/old.go
*** End Patch`

	p, err := Parse(text, ModeStrict)
	if err != nil {
		t.Fatalf("解析失败: %v", err)
	}
	if len(p.Hunks) != 1 {
		t.Fatalf("期待 1 个 hunk，得到 %d", len(p.Hunks))
	}
	if p.Hunks[0].Type != HunkDeleteFile {
		t.Errorf("期待 HunkDeleteFile")
	}
}

func TestParse_MoveFile(t *testing.T) {
	text := `*** Begin Patch
*** Move File: src/old.go -> src/new.go
*** End Patch`

	p, err := Parse(text, ModeStrict)
	if err != nil {
		t.Fatalf("解析失败: %v", err)
	}
	h := p.Hunks[0]
	if h.Type != HunkMoveFile {
		t.Errorf("期待 HunkMoveFile")
	}
	if h.FromFile != "src/old.go" || h.ToFile != "src/new.go" {
		t.Errorf("MoveFile 路径错误: %s -> %s", h.FromFile, h.ToFile)
	}
}

func TestParse_MultipleHunks(t *testing.T) {
	text := `*** Begin Patch
*** Update File: src/a.go
@@ func A() {
- old
+ new
}
*** Delete File: src/b.go
*** End Patch`

	p, err := Parse(text, ModeStrict)
	if err != nil {
		t.Fatalf("解析失败: %v", err)
	}
	if len(p.Hunks) != 2 {
		t.Fatalf("期待 2 个 hunk，得到 %d", len(p.Hunks))
	}
}

func TestParse_EmptyPatch(t *testing.T) {
	_, err := Parse("", ModeStrict)
	if err == nil {
		t.Error("空 Patch 应返回错误")
	}
}

func TestApplyHunks_SimpleReplace(t *testing.T) {
	original := "line1\nline2\nline3\nline4\nline5"
	p, _ := Parse(`*** Begin Patch
*** Update File: test.txt
@@ line3
  line3
- line4
+ new_line4
*** End Patch`, ModeStrict)

	result, err := applyHunks(original, p.Hunks)
	if err != nil {
		t.Fatalf("apply 失败: %v", err)
	}
	if !strings.Contains(result, "new_line4") {
		t.Errorf("结果应包含 'new_line4'，得到: %s", result)
	}
	if strings.Contains(result, "line4") && !strings.Contains(result, "new_line4") {
		t.Error("旧行 line4 应该被替换")
	}
}

func TestApplyHunks_MultipleUpdates(t *testing.T) {
	original := "package main\n\nfunc main() {\n    x := 1\n    y := 2\n    z := 3\n}\n"
	p, _ := Parse(`*** Begin Patch
*** Update File: main.go
@@ x := 1
     x := 1
-    y := 2
+    y := 42
@@ z := 3
     z := 3
*** End Patch`, ModeStrict)

	result, err := applyHunks(original, p.Hunks)
	if err != nil {
		t.Fatalf("apply 失败: %v", err)
	}
	if !strings.Contains(result, "y := 42") {
		t.Errorf("y 的值应该被修改为 42")
	}
}

func TestScanForward_FindsContext(t *testing.T) {
	lines := []string{"a", "b", "c", "target line here", "d", "e"}
	idx, ok := scanForward(lines, 0, "target")
	if !ok {
		t.Fatal("应找到上下文")
	}
	if idx != 3 {
		t.Errorf("期待索引 3，得到 %d", idx)
	}
}

func TestScanForward_NotFound(t *testing.T) {
	lines := []string{"a", "b", "c"}
	_, ok := scanForward(lines, 0, "xyz")
	if ok {
		t.Error("不应找到不存在的上下文")
	}
}

func TestScanForward_EmptyContext(t *testing.T) {
	lines := []string{"a", "b", "c"}
	idx, ok := scanForward(lines, 1, "")
	if !ok {
		t.Fatal("空上下文应从 start 位置开始")
	}
	if idx != 1 {
		t.Errorf("期待索引 1，得到 %d", idx)
	}
}

func TestSimilarityScore_PerfectMatch(t *testing.T) {
	a := []string{"hello", "world"}
	b := []string{"hello", "world"}
	score := similarityScore(a, b)
	if score != 1.0 {
		t.Errorf("完全匹配应是 1.0，得到 %f", score)
	}
}

func TestSimilarityScore_PartialMatch(t *testing.T) {
	a := []string{"hello", "world", "foo"}
	b := []string{"hello", "other", "foo"}
	score := similarityScore(a, b)
	if score <= 0.5 {
		t.Errorf("部分匹配应 > 0.5，得到 %f", score)
	}
}

func TestSimilarityScore_WhitespaceTolerance(t *testing.T) {
	a := []string{" hello ", "world"}
	b := []string{"hello", "world"}
	score := similarityScore(a, b)
	// 容错：忽略首尾空格
	if score < 0.5 {
		t.Errorf("空格容错应至少匹配 world，得到 %f", score)
	}
}

func TestSimilarityScore_Mismatch(t *testing.T) {
	a := []string{"a", "b", "c"}
	b := []string{"x", "y", "z"}
	score := similarityScore(a, b)
	if score > 0.0 {
		t.Errorf("完全不匹配应是 0.0，得到 %f", score)
	}
}

func TestSimilarityScore_DifferentLengths(t *testing.T) {
	score := similarityScore([]string{"a"}, []string{"a", "b"})
	if score != 0 {
		t.Errorf("不同长度应是 0")
	}
}

func TestAtomicWriteFile(t *testing.T) {
	tmpDir := t.TempDir()
	filePath := tmpDir + "/test.txt"

	err := AtomicWriteFile(filePath, []byte("hello"))
	if err != nil {
		t.Fatalf("原子写入失败: %v", err)
	}

	data, err := os.ReadFile(filePath)
	if err != nil {
		t.Fatalf("读取文件失败: %v", err)
	}
	if string(data) != "hello" {
		t.Errorf("期待 'hello'，得到 '%s'", string(data))
	}

	// 不应遗留临时文件
	files, _ := os.ReadDir(tmpDir)
	for _, f := range files {
		if strings.HasSuffix(f.Name(), "-tmp") || strings.HasSuffix(f.Name(), ".alaric-tmp") {
			t.Errorf("临时文件残留: %s", f.Name())
		}
	}
}

func TestAtomicWriteFile_Overwrite(t *testing.T) {
	tmpDir := t.TempDir()
	filePath := tmpDir + "/test.txt"

	os.WriteFile(filePath, []byte("old"), 0644)
	err := AtomicWriteFile(filePath, []byte("new"))
	if err != nil {
		t.Fatalf("原子写入失败: %v", err)
	}

	data, _ := os.ReadFile(filePath)
	if string(data) != "new" {
		t.Errorf("期待 'new'，得到 '%s'", string(data))
	}
}

func TestAtomicWriteFile_CreateDirectories(t *testing.T) {
	tmpDir := t.TempDir()
	filePath := tmpDir + "/sub/dir/test.txt"

	err := AtomicWriteFile(filePath, []byte("deep"))
	if err != nil {
		t.Fatalf("创建深层目录+文件失败: %v", err)
	}
}

func TestGroupHunksByFile(t *testing.T) {
	p, _ := Parse(`*** Begin Patch
*** Update File: src/a.go
@@ func A() {
  old
+ new
}
*** Update File: src/a.go
@@ func B() {
  old2
+ new2
}
*** Update File: src/b.go
@@ func C() {
  old3
+ new3
}
*** End Patch`, ModeStrict)

	groups := GroupHunksByFile(p.Hunks)
	if len(groups) != 2 {
		t.Fatalf("期待 2 个文件组，得到 %d", len(groups))
	}
	if len(groups["src/a.go"]) != 2 {
		t.Errorf("src/a.go 应有 2 个 hunk，得到 %d", len(groups["src/a.go"]))
	}
	if len(groups["src/b.go"]) != 1 {
		t.Errorf("src/b.go 应有 1 个 hunk，得到 %d", len(groups["src/b.go"]))
	}
}

func TestExtractPatch_LenientMode(t *testing.T) {
	text := "```\n*** Begin Patch\n*** Update File: test.go\n@@ main\n- old\n+ new\n*** End Patch\n```"
	p, err := ExtractPatch(text)
	if err != nil {
		t.Fatalf("宽松模式应成功: %v", err)
	}
	if len(p.Hunks) != 1 {
		t.Errorf("应有 1 个 hunk，得到 %d", len(p.Hunks))
	}
}
