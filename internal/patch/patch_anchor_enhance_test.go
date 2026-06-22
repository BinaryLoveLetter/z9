package patch

import (
	"strings"
	"testing"
)

// TestScanForward_LargeFile_OutOfWindow 验证大文件锚点在 200 行窗口外时的行为
// 当前：窗口内找不到返回 false
// 期望（增强后）：回退全文件搜索，找到锚点
func TestScanForward_LargeFile_OutOfWindow(t *testing.T) {
	lines := generateLines(1000)
	needle := "UNIQUE_ANCHOR_FAR_AWAY"
	lines[800] = needle // 800 行，远超 200 行窗口
	idx, ok := scanForward(lines, 0, needle)
	if !ok {
		t.Fatal("大文件锚点在窗口外时应回退全文件搜索并找到")
	}
	if idx != 800 {
		t.Errorf("期待索引 800，得到 %d", idx)
	}
}

// TestScanForward_LargeFile_OutOfWindow_Backward 验证锚点在 start 之前且超出窗口
func TestScanForward_LargeFile_OutOfWindow_Backward(t *testing.T) {
	lines := generateLines(1000)
	needle := "BACKWARD_ANCHOR"
	lines[10] = needle
	// start=500，窗口 [300, 700]，锚点在第 10 行，窗口外
	idx, ok := scanForward(lines, 500, needle)
	if !ok {
		t.Fatal("锚点在 start 之前且窗口外时应回退全文件搜索并找到")
	}
	if idx != 10 {
		t.Errorf("期待索引 10，得到 %d", idx)
	}
}

// TestFindMatch_LargeFile_OutOfWindow 验证 findMatch 在大文件窗口外的行为
func TestFindMatch_LargeFile_OutOfWindow(t *testing.T) {
	lines := generateLines(1000)
	// oldLines 放在第 798-800 行
	oldLines := []string{"line_00000798", "line_00000799", "line_00000800"}
	hunk := &Hunk{
		Type:     HunkUpdateFile,
		OldLines: oldLines,
	}
	// anchorLine=0，窗口 [0, 103]，oldLines 在 798-800，窗口外
	mr, ok := findMatch(lines, 0, hunk)
	if !ok {
		t.Fatal("大文件 oldLines 在窗口外时应回退全文件搜索并找到")
	}
	if mr.start != 798 {
		t.Errorf("期待 start=798，得到 %d", mr.start)
	}
	if mr.end != 801 {
		t.Errorf("期待 end=801，得到 %d", mr.end)
	}
}

// TestApplyHunks_SimilarCodeBlocks 验证相似代码段不误匹配
// 两个函数体完全一样，只有函数名不同，ChangeContext 锚定应精确区分
func TestApplyHunks_SimilarCodeBlocks(t *testing.T) {
	original := strings.Join([]string{
		"package main",
		"",
		"func handleA() {",
		"    x := 1",
		"    y := 2",
		"    return x + y",
		"}",
		"",
		"func handleB() {",
		"    x := 1",
		"    y := 2",
		"    return x + y",
		"}",
	}, "\n")
	p, _ := Parse(`*** Begin Patch
*** Update File: main.go
@@ func handleA() {
  func handleA() {
      x := 1
      y := 2
-     return x + y
+     return x * y
  }
*** End Patch`, ModeStrict)
	result, err := applyHunks(original, p.Hunks)
	if err != nil {
		t.Fatalf("apply 失败: %v", err)
	}
	// handleA 应被改
	if !strings.Contains(result, "func handleA() {\n    x := 1\n    y := 2\n    return x * y\n}") {
		t.Errorf("handleA 的 return 应被改为 x * y\n得到:\n%s", result)
	}
	// handleB 不应被改
	if !strings.Contains(result, "func handleB() {\n    x := 1\n    y := 2\n    return x + y\n}") {
		t.Errorf("handleB 不应被修改\n得到:\n%s", result)
	}
}

// TestApplyHunks_LargeFile_OutOfWindow 端到端验证大文件窗口外 patch 应用
func TestApplyHunks_LargeFile_OutOfWindow(t *testing.T) {
	// 构造 1000 行文件，在第 800 行附近做替换
	lines := generateLines(1000)
	original := strings.Join(lines, "\n")
	p, _ := Parse(`*** Begin Patch
*** Update File: big.txt
@@ line_00000800
  line_00000800
- line_00000801
+ REPLACED_LINE_801
*** End Patch`, ModeStrict)
	result, err := applyHunks(original, p.Hunks)
	if err != nil {
		t.Fatalf("apply 失败: %v", err)
	}
	if !strings.Contains(result, "REPLACED_LINE_801") {
		t.Errorf("大文件窗口外替换应成功，结果缺少 REPLACED_LINE_801")
	}
	if strings.Contains(result, "line_00000801") {
		t.Errorf("原 line_00000801 应被替换掉")
	}
}
