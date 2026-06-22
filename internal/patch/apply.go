package patch

import (
	"fmt"
	"strings"
)

// ============================================================================
// applyHunks — 核心匹配与替换算法
// 参考: Codex apply-patch/src/apply.rs apply_hunks()
// 设计哲学: 纯内容锚定，不依赖行号
// ============================================================================

// applyHunks 将 Hunks 应用到原始文件内容
func applyHunks(original string, hunks []Hunk) (string, error) {
	if len(hunks) == 0 {
		return original, nil
	}

	lines := strings.Split(original, "\n")
	result := make([]string, 0)
	lineIdx := 0

	for i, hunk := range hunks {
		if hunk.Type != HunkUpdateFile {
			continue
		}

		// Step 1: scan_forward — 从 lineIdx 向前扫描，寻找 change_context 锚点
		matchStart, ok := scanForward(lines, lineIdx, hunk.ChangeContext)
		if !ok {
			return "", &ApplyError{
				HunkIndex: i,
				File:      hunk.File,
				Reason:    fmt.Sprintf("未找到匹配上下文: %s", truncate(hunk.ChangeContext, 80)),
			}
		}

		// Step 2: find_match — 在匹配区间内找到最佳替换范围
		matchRange, ok := findMatch(lines, matchStart, &hunk)
		if !ok {
			return "", &ApplyError{
				HunkIndex: i,
				File:      hunk.File,
				Reason:    fmt.Sprintf("未能在上下文 '%s' 附近找到匹配的替换范围", truncate(hunk.ChangeContext, 80)),
			}
		}

		// Step 3: 追加 matchRange 之前的未修改行
		result = append(result, lines[lineIdx:matchRange.start]...)

		// Step 4: 追加新行（替换内容）
		result = append(result, hunk.NewLines...)

		// Step 5: 推进 lineIdx 到替换区域之后
		lineIdx = matchRange.end
	}

	// 追加剩余的未修改行
	if lineIdx < len(lines) {
		result = append(result, lines[lineIdx:]...)
	}

	return strings.Join(result, "\n"), nil
}

// ============================================================================
// scanForward — 内容锚定扫描
// 参考: Codex apply-patch/src/apply.rs scan_forward()
// ============================================================================

// MatchRange 匹配范围
type matchRange struct {
	start int
	end   int
}

// scanForward 从前位置向前扫描，寻找包含 changeContext 的行
func scanForward(lines []string, start int, context string) (int, bool) {
	if context == "" {
		return start, true // 无上下文时从当前位置开始
	}

	searchStart := start
	if searchStart < 0 {
		searchStart = 0
	}
	if searchStart >= len(lines) {
		searchStart = len(lines) - 1
	}

	// 搜索窗口: 当前行前后 200 行
	windowStart := searchStart
	if windowStart > 200 {
		windowStart = searchStart - 200
	} else {
		windowStart = 0
	}
	windowEnd := searchStart + 200
	if windowEnd > len(lines) {
		windowEnd = len(lines)
	}

	// 逐行搜索，寻找包含 context 的行
	for i := windowStart; i < windowEnd; i++ {
		if strings.Contains(lines[i], context) {
			return i, true
		}
	}

	// 窗口内未找到：回退全文件搜索
	// 先向后搜索（窗口之后到文件末尾），hunks 通常按顺序应用
	for i := windowEnd; i < len(lines); i++ {
		if strings.Contains(lines[i], context) {
			return i, true
		}
	}
	// 再向前搜索（文件开头到窗口之前）
	for i := 0; i < windowStart; i++ {
		if strings.Contains(lines[i], context) {
			return i, true
		}
	}

	return 0, false
}

// ============================================================================
// findMatch — 最佳匹配范围算法
// 参考: Codex apply-patch/src/apply.rs find_match()
// ============================================================================

// findMatchInRange 在 [start, end) 范围内找 oldLines 的最佳匹配
// 返回匹配范围和相似度分数；精确匹配时立即返回
func findMatchInRange(lines []string, start, end int, oldLines []string) (*matchRange, float64) {
	if start < 0 {
		start = 0
	}
	if end > len(lines) {
		end = len(lines)
	}
	if len(oldLines) == 0 || start > end-len(oldLines) {
		return nil, -1.0
	}

	bestScore := -1.0
	bestRange := &matchRange{start: 0, end: 0}

	for i := start; i <= end-len(oldLines); i++ {
		score := similarityScore(lines[i:i+len(oldLines)], oldLines)
		if score > bestScore {
			bestScore = score
			bestRange = &matchRange{start: i, end: i + len(oldLines)}
		}
		// 精确匹配 — 立即返回
		if score >= 1.0 {
			return bestRange, 1.0
		}
	}

	return bestRange, bestScore
}

func findMatch(lines []string, anchorLine int, hunk *Hunk) (*matchRange, bool) {
	oldLines := hunk.OldLines
	if len(oldLines) == 0 {
		// 空 oldLines 表示在 anchorLine 处插入（IsEndOfFile 或纯新增）
		if hunk.IsEndOfFile {
			return &matchRange{start: len(lines), end: len(lines)}, true
		}
		return &matchRange{start: anchorLine, end: anchorLine}, true
	}

	// 搜索窗口：anchorLine 上下各 100 行
	searchStart := anchorLine - 100
	if searchStart < 0 {
		searchStart = 0
	}
	searchEnd := anchorLine + 100 + len(oldLines)
	if searchEnd > len(lines) {
		searchEnd = len(lines)
	}

	// 窗口内搜索
	bestRange, bestScore := findMatchInRange(lines, searchStart, searchEnd, oldLines)
	if bestScore >= 0.6 {
		return bestRange, true
	}

	// 窗口内未找到：回退全文件搜索
	bestRange, bestScore = findMatchInRange(lines, 0, len(lines), oldLines)
	if bestScore >= 0.6 {
		return bestRange, true
	}

	return nil, false
}

// ============================================================================
// similarityScore — 行级相似度计算
// ============================================================================

// similarityScore 计算两段文本的相似度
// 返回值: 0.0 ~ 1.0，1.0 表示完全匹配
func similarityScore(actual []string, expected []string) float64 {
	if len(actual) != len(expected) {
		return 0
	}

	if len(expected) == 0 {
		return 1.0
	}

	matchCount := 0
	for i := range expected {
		if actual[i] == expected[i] {
			matchCount++
		} else if len(expected[i]) > 0 && strings.TrimSpace(actual[i]) == strings.TrimSpace(expected[i]) {
			// 容错：忽略首尾空格的差异
			matchCount++
		}
	}

	return float64(matchCount) / float64(len(expected))
}

// ============================================================================
// ApplyError — 应用错误（含上下文信息）
// ============================================================================

// ApplyError Patch 应用错误
type ApplyError struct {
	HunkIndex int    `json:"hunk_index"`
	File      string `json:"file"`
	Reason    string `json:"reason"`
}

func (e *ApplyError) Error() string {
	return fmt.Sprintf("patch apply error at hunk %d (%s): %s", e.HunkIndex, e.File, e.Reason)
}

// ============================================================================
// applyFileOperations — 执行文件级操作（Add/Delete/Move）
// ============================================================================

// FileOperationResult 文件操作结果
type FileOperationResult struct {
	Type     HunkType `json:"type"`
	File     string   `json:"file"`
	FromFile string   `json:"from_file,omitempty"`
	ToFile   string   `json:"to_file,omitempty"`
	Content  string   `json:"content,omitempty"` // AddFile 的新内容
}

// collectFileOperations 收集所有文件操作（AddFile/DeleteFile/MoveFile）
func collectFileOperations(hunks []Hunk) []FileOperationResult {
	var ops []FileOperationResult
	for _, h := range hunks {
		switch h.Type {
		case HunkAddFile:
			ops = append(ops, FileOperationResult{
				Type:    HunkAddFile,
				File:    h.File,
				Content: strings.Join(h.NewLines, "\n"),
			})
		case HunkDeleteFile:
			ops = append(ops, FileOperationResult{
				Type: HunkDeleteFile,
				File: h.File,
			})
		case HunkMoveFile:
			ops = append(ops, FileOperationResult{
				Type:     HunkMoveFile,
				FromFile: h.FromFile,
				ToFile:   h.ToFile,
			})
		}
	}
	return ops
}

// applyHunksToFile 将 Hunks 应用到单个文件
// hunks 必须按文件中出现顺序排列
func applyHunksToFile(originalContent string, hunks []Hunk) (string, error) {
	// 过滤出 UpdateFile 的 hunks
	var updateHunks []Hunk
	for _, h := range hunks {
		if h.Type == HunkUpdateFile {
			updateHunks = append(updateHunks, h)
		}
	}

	if len(updateHunks) > 0 {
		return applyHunks(originalContent, updateHunks)
	}
	return originalContent, nil
}

// ============================================================================
// 辅助函数
// ============================================================================

// truncate 截断字符串
func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}

// GroupHunksByFile 将 Hunks 按文件分组
func GroupHunksByFile(hunks []Hunk) map[string][]Hunk {
	groups := make(map[string][]Hunk)
	for _, h := range hunks {
		key := h.File
		if h.Type == HunkMoveFile {
			key = h.FromFile
		}
		groups[key] = append(groups[key], h)
	}
	return groups
}
