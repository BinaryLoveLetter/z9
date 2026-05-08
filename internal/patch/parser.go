package patch

import (
	"bufio"
	"fmt"
	"strings"
)

// ============================================================================
// 自定义 Patch 格式解析器
// 参考: Codex apply-patch/src/parser.rs
// 设计哲学: 不使用行号，使用上下文内容作为唯一锚点
// ============================================================================

// HunkType Patch 操作类型
type HunkType string

const (
	HunkAddFile    HunkType = "AddFile"
	HunkDeleteFile HunkType = "DeleteFile"
	HunkMoveFile   HunkType = "MoveFile"
	HunkUpdateFile HunkType = "UpdateFile"
)

// Hunk 一个 Patch 操作单元
type Hunk struct {
	Type          HunkType `json:"type"`
	File          string   `json:"file"`
	ChangeContext string   `json:"change_context,omitempty"` // 上下文锚定文本
	OldLines      []string `json:"old_lines,omitempty"`
	NewLines      []string `json:"new_lines,omitempty"`
	IsEndOfFile   bool     `json:"is_end_of_file,omitempty"`
	// MoveFile 专用
	FromFile string `json:"from_file,omitempty"`
	ToFile   string `json:"to_file,omitempty"`
}

// ParseMode 解析模式
type ParseMode int

const (
	ModeStrict ParseMode = iota // 严格模式 — 仅接受标准格式
	ModeLenient                  // 宽松模式 — 兼容 markdown 代码块/heredoc 包装
)

// Patch 完整的 Patch
type Patch struct {
	Hunks []Hunk `json:"hunks"`
}

// ============================================================================
// Parse — 解析 Patch 文本
// ============================================================================

// Parse 解析 Patch 文本为 Hunk 列表
func Parse(text string, mode ParseMode) (*Patch, error) {
	lines := strings.Split(text, "\n")
	p := &parser{
		mode:  mode,
		lines: lines,
	}
	return p.parse()
}

type parser struct {
	mode      ParseMode
	lines     []string
	pos       int
	inPatch   bool
	inHeredoc bool
}

func (p *parser) parse() (*Patch, error) {
	var hunks []Hunk

	for p.pos < len(p.lines) {
		line := p.lines[p.pos]

		// 宽松模式：跳过 markdown 代码块边界
		if p.mode == ModeLenient {
			if strings.HasPrefix(strings.TrimSpace(line), "```") {
				p.pos++
				continue
			}
		}

		// 检测 Patch 开始
		if strings.HasPrefix(line, "*** Begin Patch") {
			p.inPatch = true
			p.pos++
			continue
		}

		// 检测 Patch 结束
		if strings.HasPrefix(line, "*** End Patch") {
			p.inPatch = false
			p.pos++
			continue
		}

		// 在 Patch 内部解析 Hunk
		if p.inPatch {
			hunk, err := p.parseHunk()
			if err != nil {
				return nil, err
			}
			if hunk != nil {
				hunks = append(hunks, *hunk)
			}
		} else {
			p.pos++
		}
	}

	if len(hunks) == 0 && p.mode == ModeStrict {
		return nil, fmt.Errorf("no valid patch hunks found")
	}

	return &Patch{Hunks: hunks}, nil
}

func (p *parser) parseHunk() (*Hunk, error) {
	line := p.lines[p.pos]

	switch {
	case strings.HasPrefix(line, "*** Add File:"):
		return p.parseAddFile()

	case strings.HasPrefix(line, "*** Delete File:"):
		return p.parseDeleteFile()

	case strings.HasPrefix(line, "*** Move File:"):
		return p.parseMoveFile()

	case strings.HasPrefix(line, "*** Update File:"):
		return p.parseUpdateFile()

	default:
		// 非 Hunk 行，可能是空白或注释
		if p.mode == ModeLenient && strings.TrimSpace(line) == "" {
			p.pos++
			return nil, nil
		}
		return nil, fmt.Errorf("line %d: unexpected line in patch: %s", p.pos+1, line)
	}
}

func (p *parser) parseAddFile() (*Hunk, error) {
	file := strings.TrimSpace(strings.TrimPrefix(p.lines[p.pos], "*** Add File:"))
	p.pos++

	hunk := &Hunk{
		Type: HunkAddFile,
		File: cleanFilePath(file),
	}

	// 收集文件内容行
	for p.pos < len(p.lines) {
		line := p.lines[p.pos]
		if isHunkBoundary(line) {
			break
		}
		hunk.NewLines = append(hunk.NewLines, line)
		p.pos++
	}

	return hunk, nil
}

func (p *parser) parseDeleteFile() (*Hunk, error) {
	file := strings.TrimSpace(strings.TrimPrefix(p.lines[p.pos], "*** Delete File:"))
	p.pos++

	return &Hunk{
		Type: HunkDeleteFile,
		File: cleanFilePath(file),
	}, nil
}

func (p *parser) parseMoveFile() (*Hunk, error) {
	file := strings.TrimSpace(strings.TrimPrefix(p.lines[p.pos], "*** Move File:"))
	p.pos++

	// 格式: "from -> to"
	parts := strings.Split(file, "->")
	if len(parts) != 2 {
		return nil, fmt.Errorf("line %d: invalid move file format, expected 'from -> to'", p.pos)
	}

	return &Hunk{
		Type:     HunkMoveFile,
		FromFile: cleanFilePath(strings.TrimSpace(parts[0])),
		ToFile:   cleanFilePath(strings.TrimSpace(parts[1])),
	}, nil
}

func (p *parser) parseUpdateFile() (*Hunk, error) {
	file := strings.TrimSpace(strings.TrimPrefix(p.lines[p.pos], "*** Update File:"))
	p.pos++

	hunk := &Hunk{
		Type: HunkUpdateFile,
		File: cleanFilePath(file),
	}

	// 收集变更上下文 @@ <context>
	for p.pos < len(p.lines) {
		line := p.lines[p.pos]
		if isHunkBoundary(line) {
			break
		}

		trimmed := strings.TrimSpace(line)

		// 检测上下文标记
		if strings.HasPrefix(trimmed, "@@ ") {
			hunk.ChangeContext = strings.TrimPrefix(trimmed, "@@ ")
			p.pos++
			continue
		}

		// 检测是否是 EOF 标记
		if trimmed == "@@ EOF" || trimmed == "@@ end-of-file" {
			hunk.IsEndOfFile = true
			p.pos++
			continue
		}

		// 收集行: - 旧行, + 新行, _ 上下文行
		if strings.HasPrefix(line, "- ") {
			hunk.OldLines = append(hunk.OldLines, line[2:])
		} else if strings.HasPrefix(line, "+ ") {
			hunk.NewLines = append(hunk.NewLines, line[2:])
		} else if strings.HasPrefix(line, "  ") || line == "" {
			// 上下文行（同时加入 old 和 new 以保持对齐）
			contextContent := ""
			if len(line) >= 2 {
				contextContent = line[2:]
			}
			hunk.OldLines = append(hunk.OldLines, contextContent)
			hunk.NewLines = append(hunk.NewLines, contextContent)
		}

		p.pos++
	}

	return hunk, nil
}

// ============================================================================
// 辅助函数
// ============================================================================

// isHunkBoundary 检测是否是下一个 Hunk 的边界
func isHunkBoundary(line string) bool {
	trimmed := strings.TrimSpace(line)
	if trimmed == "" {
		return false
	}
	return strings.HasPrefix(trimmed, "*** ") ||
		strings.HasPrefix(trimmed, "```")
}

// cleanFilePath 清理文件路径
func cleanFilePath(path string) string {
	path = strings.TrimSpace(path)
	// 移除可能的引号
	path = strings.Trim(path, "\"'")
	// 统一路径分隔符为 /
	path = strings.ReplaceAll(path, "\\", "/")
	return path
}

// ============================================================================
// 从 LLM 文本中提取 Patch
// ============================================================================

// ExtractPatch 从 LLM 响应文本中提取 Patch
// 处理常见的 LLM 输出格式: markdown 代码块包裹、heredoc 包裹等
func ExtractPatch(text string) (*Patch, error) {
	// 先尝试严格模式
	p, err := Parse(text, ModeStrict)
	if err == nil && len(p.Hunks) > 0 {
		return p, nil
	}

	// 宽松模式回退
	return Parse(text, ModeLenient)
}

// ============================================================================
// 从 writer/reader 读取
// ============================================================================

// ParseReader 从 io.Reader 解析 Patch
func ParseReader(r *bufio.Reader, mode ParseMode) (*Patch, error) {
	var lines []string
	for {
		line, err := r.ReadString('\n')
		if err != nil {
			if line != "" {
				lines = append(lines, strings.TrimRight(line, "\r\n"))
			}
			break
		}
		lines = append(lines, strings.TrimRight(line, "\r\n"))
	}
	text := strings.Join(lines, "\n")
	return Parse(text, mode)
}
