package patch

import (
	"fmt"
	"os"
	"path/filepath"
)

// ============================================================================
// 原子文件写入 — 临时文件 + rename
// 参考: Codex apply-patch/src/lib.rs apply_patch_to_filesystem()
// ============================================================================

// AtomicWriteFile 原子写入文件
// 保证写入过程中不会出现部分写入的文件
func AtomicWriteFile(filename string, data []byte) error {
	return AtomicWriteFileWithPerm(filename, data, 0644)
}

// AtomicWriteFileWithPerm 带权限的原子写入
func AtomicWriteFileWithPerm(filename string, data []byte, perm os.FileMode) error {
	dir := filepath.Dir(filename)

	// 确保目录存在
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("创建目录失败 %s: %w", dir, err)
	}

	// 创建临时文件（同目录下以确保 rename 原子性）
	tmpPath := filename + ".alaric-tmp"

	if err := os.WriteFile(tmpPath, data, perm); err != nil {
		return fmt.Errorf("写入临时文件失败 %s: %w", tmpPath, err)
	}

	// 原子 rename
	if err := os.Rename(tmpPath, filename); err != nil {
		// 清理临时文件
		os.Remove(tmpPath)
		return fmt.Errorf("原子替换文件失败 %s: %w", filename, err)
	}

	return nil
}

// ============================================================================
// Engine — Patch 引擎统一入口
// ============================================================================

// FileContent 文件内容
type FileContent struct {
	Path    string
	Content string
	Exists  bool
}

// Engine Patch 引擎
type Engine struct {
	// FileReader 读取文件内容的函数
	FileReader func(path string) (string, bool, error)
	// FileWriter 写入文件内容的函数（应使用原子写入）
	FileWriter func(path string, content string) error
	// FileDeleter 删除文件的函数
	FileDeleter func(path string) error
	// FileMover 移动文件的函数
	FileMover func(from, to string) error
}

// NewEngine 创建 Patch 引擎
func NewEngine(reader func(string) (string, bool, error), writer func(string, string) error) *Engine {
	return &Engine{
		FileReader: reader,
		FileWriter: writer,
		FileDeleter: func(path string) error {
			return os.Remove(path)
		},
		FileMover: func(from, to string) error {
			return os.Rename(from, to)
		},
	}
}

// ============================================================================
// Apply — 应用 Patch 到文件系统
// ============================================================================

// ApplyResult 单个文件的应用结果
type ApplyResult struct {
	File       string `json:"file"`
	Operation  HunkType `json:"operation"`
	Success    bool     `json:"success"`
	Error      string   `json:"error,omitempty"`
	WasCreated bool     `json:"was_created,omitempty"`
	WasDeleted bool     `json:"was_deleted,omitempty"`
}

// ApplyPatch 将 Patch 应用到文件系统
func (e *Engine) ApplyPatch(p *Patch) ([]ApplyResult, error) {
	var results []ApplyResult

	// Step 1: 处理文件操作 (AddFile / DeleteFile / MoveFile)
	fileOps := collectFileOperations(p.Hunks)
	for _, op := range fileOps {
		switch op.Type {
		case HunkAddFile:
			err := e.FileWriter(op.File, op.Content)
			results = append(results, ApplyResult{
				File:       op.File,
				Operation:  HunkAddFile,
				Success:    err == nil,
				Error:      errToStr(err),
				WasCreated: err == nil,
			})

		case HunkDeleteFile:
			err := e.FileDeleter(op.File)
			results = append(results, ApplyResult{
				File:       op.File,
				Operation:  HunkDeleteFile,
				Success:    err == nil,
				Error:      errToStr(err),
				WasDeleted: err == nil,
			})

		case HunkMoveFile:
			err := e.FileMover(op.FromFile, op.ToFile)
			results = append(results, ApplyResult{
				File:      fmt.Sprintf("%s -> %s", op.FromFile, op.ToFile),
				Operation: HunkMoveFile,
				Success:   err == nil,
				Error:     errToStr(err),
			})
		}
	}

	// Step 2: 处理文件内容修改 (UpdateFile)
	fileGroups := GroupHunksByFile(p.Hunks)
	for file, hunks := range fileGroups {
		// 读取原始文件
		original, exists, err := e.FileReader(file)
		if err != nil {
			results = append(results, ApplyResult{
				File:      file,
				Operation: HunkUpdateFile,
				Success:   false,
				Error:     fmt.Sprintf("读取文件失败: %v", err),
			})
			continue
		}
		if !exists {
			results = append(results, ApplyResult{
				File:      file,
				Operation: HunkUpdateFile,
				Success:   false,
				Error:     "文件不存在",
			})
			continue
		}

		// 应用 hunks
		newContent, err := applyHunksToFile(original, hunks)
		if err != nil {
			results = append(results, ApplyResult{
				File:      file,
				Operation: HunkUpdateFile,
				Success:   false,
				Error:     err.Error(),
			})
			continue
		}

		// 原子写入
		err = e.FileWriter(file, newContent)
		results = append(results, ApplyResult{
			File:      file,
			Operation: HunkUpdateFile,
			Success:   err == nil,
			Error:     errToStr(err),
		})
	}

	return results, nil
}

// ============================================================================
// 便捷方法
// ============================================================================

// Apply 直接对文本应用 Patch（不涉及文件系统）
func Apply(original string, p *Patch) (string, error) {
	return applyHunksToFile(original, p.Hunks)
}

// ApplyToFile 从文件系统读取、应用 Patch、然后写回
func ApplyToFile(filePath string, p *Patch) error {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return fmt.Errorf("读取文件失败 %s: %w", filePath, err)
	}

	result, err := applyHunksToFile(string(data), p.Hunks)
	if err != nil {
		return err
	}

	if err := AtomicWriteFile(filePath, []byte(result)); err != nil {
		return fmt.Errorf("写入文件失败 %s: %w", filePath, err)
	}

	return nil
}

// ============================================================================
// 辅助函数
// ============================================================================

func errToStr(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}
