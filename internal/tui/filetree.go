package tui

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// FileTreeModel is a navigable file tree using bubbles/list.
type FileTreeModel struct {
	list     list.Model
	rootPath string
	entries  []fileEntry
	width    int
	height   int
	visible  bool
	selected string
}

type fileEntry struct {
	name  string
	path  string
	isDir bool
	depth int
}

func (f fileEntry) Title() string {
	prefix := "  "
	if f.isDir {
		prefix = "📁 "
	} else {
		prefix = "📄 "
	}
	return strings.Repeat("  ", f.depth) + prefix + f.name
}

func (f fileEntry) Description() string {
	if f.isDir {
		return "目录"
	}
	info, err := os.Stat(f.path)
	if err != nil {
		return ""
	}
	size := info.Size()
	if size < 1024 {
		return fmt.Sprintf("%dB", size)
	}
	return fmt.Sprintf("%.1fKB", float64(size)/1024)
}

func (f fileEntry) FilterValue() string { return f.name }

func NewFileTree(rootPath string) FileTreeModel {
	items := readDir(rootPath, 0)
	d := list.NewDefaultDelegate()
	d.Styles.SelectedTitle = lipgloss.NewStyle().
		Foreground(PrimaryColor).
		Bold(true)
	d.Styles.SelectedDesc = lipgloss.NewStyle().
		Foreground(SecondaryColor)

	l := list.New(items, d, 40, 20)
	l.Title = "文件浏览"
	l.SetShowStatusBar(false)
	l.SetFilteringEnabled(true)
	l.Styles.Title = lipgloss.NewStyle().Foreground(PrimaryColor).Bold(true)
	l.Styles.FilterPrompt = lipgloss.NewStyle().Foreground(WarningColor)

	return FileTreeModel{
		list:     l,
		rootPath: rootPath,
		entries:  nil,
	}
}

func (m *FileTreeModel) SetSize(w, h int) {
	m.width = w
	m.height = h
	m.list.SetSize(w, h-2)
}

func (m FileTreeModel) Update(msg tea.Msg) (FileTreeModel, tea.Cmd) {
	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)

	switch msg := msg.(type) {
	case tea.KeyMsg:
		if msg.String() == "enter" {
			if item, ok := m.list.SelectedItem().(fileEntry); ok {
				m.selected = item.path
			}
		}
	}

	return m, cmd
}

func (m FileTreeModel) View() string {
	return lipgloss.NewStyle().
		Border(lipgloss.NormalBorder()).
		BorderForeground(DimColor).
		Width(m.width).
		Height(m.height).
		Render(m.list.View())
}

func (m FileTreeModel) SelectedPath() string { return m.selected }

func readDir(root string, depth int) []list.Item {
	if depth > 4 {
		return nil
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil
	}

	var items []list.Item
	// Directories first, then files
	sort.Slice(entries, func(i, j int) bool {
		if entries[i].IsDir() != entries[j].IsDir() {
			return entries[i].IsDir()
		}
		return entries[i].Name() < entries[j].Name()
	})

	for _, e := range entries {
		// Skip hidden files
		if strings.HasPrefix(e.Name(), ".") {
			continue
		}
		path := filepath.Join(root, e.Name())
		fe := fileEntry{
			name:  e.Name(),
			path:  path,
			isDir: e.IsDir(),
			depth: depth,
		}
		if !e.IsDir() || depth < 3 {
			items = append(items, fe)
		}
		if e.IsDir() && depth < 3 {
			children := readDir(path, depth+1)
			items = append(items, children...)
		}
	}

	// Limit total entries
	if len(items) > 200 {
		items = items[:200]
	}

	return items
}

// FilterDirFiles filters entries to only Go source files.
func FilterDirFiles(root string) []string {
	var files []string
	filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() && (strings.HasPrefix(d.Name(), ".") || d.Name() == "vendor" || d.Name() == "node_modules") {
			return fs.SkipDir
		}
		if !d.IsDir() && strings.HasSuffix(path, ".go") {
			files = append(files, path)
		}
		return nil
	})
	return files
}
