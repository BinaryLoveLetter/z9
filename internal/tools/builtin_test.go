package tools

import (
	"testing"

	"github.com/alaric-ai/alaric/internal/permission"
	"github.com/alaric-ai/alaric/internal/types"
)

func TestResolveSafePath_RejectsEscape(t *testing.T) {
	root := t.TempDir()
	if _, err := resolveSafePath(root, "../outside.txt"); err == nil {
		t.Fatal("应拒绝工作目录外路径")
	}
}

func TestResolveSafePath_AllowsInsideRoot(t *testing.T) {
	root := t.TempDir()
	full, err := resolveSafePath(root, "sub/file.txt")
	if err != nil {
		t.Fatalf("应允许工作目录内路径: %v", err)
	}
	if full == "" {
		t.Fatal("解析后的路径不能为空")
	}
}

func TestBashPermissions_AllowGoTest(t *testing.T) {
	tool := NewBashTool(t.TempDir())
	decision := tool.CheckPermissions(map[string]any{"command": "go test ./..."}, types.ToolContext{})
	if decision.Behavior != "allow" {
		t.Fatalf("go test 应允许，得到 %s", decision.Behavior)
	}
}

func TestWritePermissions_DenyEnvFiles(t *testing.T) {
	tool := NewWriteTool(t.TempDir())
	decision := tool.CheckPermissions(map[string]any{"file_path": ".env"}, types.ToolContext{
		Permissions: &types.PermissionContext{Mode: types.ModeDefault},
	})
	if decision.Behavior != "deny" {
		t.Fatalf(".env 应被拒绝，得到 %s", decision.Behavior)
	}
}

func TestPermissionModeAcceptEdits_AllowsEdits(t *testing.T) {
	engine := permission.NewEngine(types.ModeAcceptEdits)
	engine.AddRules(permission.DefaultDenyRules())
	decision := engine.Check("write", "src/main.go", types.ToolContext{})
	if decision.Behavior != "allow" {
		t.Fatalf("accept_edits 应允许写入工具，得到 %s", decision.Behavior)
	}
}
