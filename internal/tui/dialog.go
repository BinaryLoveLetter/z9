package tui

import (
	"fmt"
)

// DialogType 对话框类型
type DialogType int

const (
	DialogPermission DialogType = iota
	DialogConfirm
	DialogQuit
)

// ============================================================================
// DialogModel — 对话框
// ============================================================================

type DialogModel struct {
	Title        string
	Message      string
	IsQuit       bool
	IsPermission bool
	ToolName     string
}

func NewDialogModel() DialogModel {
	return DialogModel{}
}

func NewConfirmDialog(title, message string) DialogModel {
	d := NewDialogModel()
	d.Title = title
	d.Message = message
	d.IsQuit = true
	return d
}

func NewPermissionDialog(toolName, input string) DialogModel {
	d := NewDialogModel()
	d.Title = "权限确认"
	d.Message = fmt.Sprintf("允许执行工具 '%s'？\n输入: %s\n\n[y] 允许  [n] 拒绝", toolName, input)
	d.IsPermission = true
	d.ToolName = toolName
	return d
}
