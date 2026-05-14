package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/alaric-ai/alaric/internal/harness"
	"github.com/alaric-ai/alaric/internal/types"
)

// ============================================================================
// 增强权限弹窗（参考 opencode permission.go 3 按钮布局 + diff 缓存）
// ============================================================================

type PermissionAction int

const (
	PermAllow PermissionAction = iota
	PermAllowSession
	PermDeny
)

type PermDialogModel struct {
	ToolName       string
	ToolInput      string
	FileContent    string // write 的新文件内容 / edit 的 diff
	SelectedOption int    // 0=Allow, 1=AllowSession, 2=Deny
	Width          int
}

func NewPermDialog(td *harness.ToolCallData, content string) PermDialogModel {
	detail := fmt.Sprintf("%+v", td.Input)
	switch td.Name {
	case "write", "edit", "patch":
		if v, ok := td.Input["file_path"]; ok {
			detail = fmt.Sprintf("文件: %v", v)
		}
	case "bash":
		if v, ok := td.Input["command"]; ok {
			detail = fmt.Sprintf("$ %v", v)
		}
	case "read":
		if v, ok := td.Input["file_path"]; ok {
			detail = fmt.Sprintf("文件: %v", v)
		}
	}
	return PermDialogModel{
		ToolName:    td.Name,
		ToolInput:   detail,
		FileContent: content,
	}
}

func NewPermDialogFromRequest(data types.PermissionRequestData) PermDialogModel {
	td := harness.ToolCallData{
		ID:     data.CallID,
		Name:   data.ToolName,
		Input:  data.Input,
		Status: "pending",
	}
	return NewPermDialog(&td, permissionPreview(data))
}

func permissionPreview(data types.PermissionRequestData) string {
	switch data.ToolName {
	case "write":
		if content, ok := data.Input["content"]; ok {
			return fmt.Sprintf("%v", content)
		}
	case "edit":
		oldText := fmt.Sprintf("%v", data.Input["old_string"])
		newText := fmt.Sprintf("%v", data.Input["new_string"])
		return fmt.Sprintf("Old:\n%s\n\nNew:\n%s", oldText, newText)
	case "patch":
		oldLines := fmt.Sprintf("%v", data.Input["old_lines"])
		newLines := fmt.Sprintf("%v", data.Input["new_lines"])
		return fmt.Sprintf("Old:\n%s\n\nNew:\n%s", oldLines, newLines)
	case "bash":
		if reason := strings.TrimSpace(data.Reason); reason != "" {
			return "Reason: " + reason
		}
	}
	return strings.TrimSpace(data.Reason)
}

func (p PermDialogModel) View(width, height int) string {
	t := lipgloss.NewStyle()
	boxStyle := t.
		Width(width-6).
		Padding(1, 2).
		Border(lipgloss.RoundedBorder()).
		BorderForeground(PrimaryColor)

	var sb strings.Builder

	// Header: 工具名 + 输入
	header := HeaderStyle.Render(fmt.Sprintf("权限确认: %s", p.ToolName))
	sb.WriteString(header + "\n\n")

	sb.WriteString(fmt.Sprintf("  %s\n", p.ToolInput))

	// 内容预览区
	if p.FileContent != "" {
		preview := TruncateWithEllipsis(p.FileContent, 400)
		previewBox := t.
			Width(width - 14).
			Height(8).
			Padding(1).
			Border(lipgloss.NormalBorder()).
			BorderForeground(MutedColor).
			Render(preview)
		sb.WriteString("\n" + previewBox + "\n")
	}

	sb.WriteString("\n")

	// 底部按钮栏
	buttons := p.renderButtons(width - 10)
	sb.WriteString(buttons)

	return lipgloss.Place(
		width, height,
		lipgloss.Center, lipgloss.Center,
		boxStyle.Render(sb.String()),
	)
}

func (p PermDialogModel) renderButtons(width int) string {
	activeStyle := lipgloss.NewStyle().
		Background(PrimaryColor).
		Foreground(TextColor).
		Padding(0, 2)

	inactiveStyle := lipgloss.NewStyle().
		Border(lipgloss.NormalBorder()).
		Foreground(MutedColor).
		Padding(0, 1)

	allowStyle := inactiveStyle
	allowSesStyle := inactiveStyle
	denyStyle := inactiveStyle

	switch p.SelectedOption {
	case 0:
		allowStyle = activeStyle
	case 1:
		allowSesStyle = activeStyle
	case 2:
		denyStyle = activeStyle
	}

	allowBtn := allowStyle.Render("Allow (a)")
	allowSesBtn := allowSesStyle.Render("Allow Session (s)")
	denyBtn := denyStyle.Render("Deny (d)")
	help := HelpTextStyle.Render("  [←→ 切换] [Enter 确认]")

	return lipgloss.JoinHorizontal(lipgloss.Left, allowBtn, " ", allowSesBtn, " ", denyBtn, help)
}

func (p *PermDialogModel) Next()                    { p.SelectedOption = (p.SelectedOption + 1) % 3 }
func (p *PermDialogModel) Prev()                    { p.SelectedOption = (p.SelectedOption + 2) % 3 }
func (p *PermDialogModel) Action() PermissionAction { return PermissionAction(p.SelectedOption) }

// isSensitiveTool 判断是否敏感工具（需要权限确认）
// 参考 opencode BashToolName/EditToolName/WriteToolName 分流
func isSensitiveTool(name string) bool {
	switch name {
	case "write", "edit", "patch", "bash":
		return true
	default:
		return false
	}
}
