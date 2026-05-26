package plugin

import (
	"context"
	"os"
	"sync"
	"testing"

	"github.com/alaric-ai/alaric/internal/commands"
	"github.com/alaric-ai/alaric/internal/tools"
	"github.com/alaric-ai/alaric/internal/types"
)

type mockPlugin struct {
	name    string
	initErr error
	tools   []tools.Tool
	cmds    []commands.Command
	initCfg map[string]any
}

func (m *mockPlugin) Name() string                 { return m.name }
func (m *mockPlugin) Init(cfg map[string]any) error { m.initCfg = cfg; return m.initErr }
func (m *mockPlugin) Tools() []tools.Tool           { return m.tools }
func (m *mockPlugin) Commands() []commands.Command  { return m.cmds }

type mockTool struct {
	name        string
	description string
}

func (m *mockTool) Info() tools.ToolDef {
	return tools.ToolDef{Name: m.name, Description: m.description, IsReadOnly: true}
}
func (m *mockTool) ValidateInput(input map[string]any) error { return nil }
func (m *mockTool) CheckPermissions(input map[string]any, ctx types.ToolContext) types.PermissionDecision {
	return types.PermissionDecision{Behavior: "allow"}
}
func (m *mockTool) Execute(ctx context.Context, input map[string]any, toolCtx types.ToolContext) (types.ToolResult, error) {
	return types.ToolResult{}, nil
}

type mockCommandHandler struct{}

func (h *mockCommandHandler) Handle(ctx context.Context, args []string, sessionCtx commands.CommandContext) (commands.CommandResult, error) {
	return commands.CommandResult{}, nil
}

func newMockCommand(name, category string) commands.Command {
	return commands.Command{
		Def: commands.CommandDef{
			Name:        name,
			Category:    commands.CommandCategory(category),
			Description: name + " description",
			Type:        commands.LocalCommand,
		},
		Handler: &mockCommandHandler{},
	}
}

func TestNewRegistry(t *testing.T) {
	r := NewRegistry()
	if r == nil {
		t.Fatal("NewRegistry 返回 nil")
	}
	if r.Count() != 0 {
		t.Fatalf("新 Registry 的 Count 应为 0，实际 %d", r.Count())
	}
	if len(r.List()) != 0 {
		t.Fatalf("新 Registry 的 List 应返回空切片，实际长度 %d", len(r.List()))
	}
}

func TestRegistryRegister(t *testing.T) {
	r := NewRegistry()
	mp := &mockPlugin{name: "test-plugin"}

	if err := r.Register(mp); err != nil {
		t.Fatalf("Register 失败: %v", err)
	}
	if r.Count() != 1 {
		t.Fatalf("注册后 Count 应为 1，实际 %d", r.Count())
	}
}

func TestRegistryRegisterEmptyName(t *testing.T) {
	r := NewRegistry()
	mp := &mockPlugin{name: ""}

	err := r.Register(mp)
	if err == nil {
		t.Fatal("空名称插件注册应返回错误，但未返回")
	}
}

func TestRegistryRegisterDuplicate(t *testing.T) {
	r := NewRegistry()
	mp1 := &mockPlugin{name: "dup", tools: []tools.Tool{&mockTool{name: "t1"}}}
	mp2 := &mockPlugin{name: "dup", tools: []tools.Tool{&mockTool{name: "t2"}}}

	if err := r.Register(mp1); err != nil {
		t.Fatalf("首次注册失败: %v", err)
	}
	if err := r.Register(mp2); err != nil {
		t.Fatalf("重名注册应覆盖而非失败: %v", err)
	}
	if r.Count() != 1 {
		t.Fatalf("重名注册后 Count 应为 1，实际 %d", r.Count())
	}
	allTools := r.AllTools()
	if len(allTools) != 1 || allTools[0].Info().Name != "t2" {
		t.Fatalf("重名注册应用第二个插件的工具: 名称应为 t2，实际 %v", allTools)
	}
}

func TestRegistryGet(t *testing.T) {
	r := NewRegistry()
	mp := &mockPlugin{name: "findable"}
	r.Register(mp)

	got, ok := r.Get("findable")
	if !ok {
		t.Fatal("Get 应找到已注册的插件")
	}
	if got.Name() != "findable" {
		t.Fatalf("Get 返回的插件名应为 findable，实际 %s", got.Name())
	}

	_, ok = r.Get("nonexistent")
	if ok {
		t.Fatal("Get 未注册的插件应返回 false")
	}
}

func TestRegistryAllTools(t *testing.T) {
	r := NewRegistry()
	r.Register(&mockPlugin{
		name: "p1",
		tools: []tools.Tool{
			&mockTool{name: "t1"},
			&mockTool{name: "t2"},
		},
	})
	r.Register(&mockPlugin{
		name: "p2",
		tools: []tools.Tool{
			&mockTool{name: "t3"},
		},
	})

	all := r.AllTools()
	if len(all) != 3 {
		t.Fatalf("AllTools 应返回 3 个工具，实际 %d", len(all))
	}
	names := make(map[string]bool)
	for _, tl := range all {
		names[tl.Info().Name] = true
	}
	for _, want := range []string{"t1", "t2", "t3"} {
		if !names[want] {
			t.Fatalf("AllTools 缺少工具: %s", want)
		}
	}
}

func TestRegistryAllCommands(t *testing.T) {
	r := NewRegistry()
	r.Register(&mockPlugin{
		name: "p1",
		cmds: []commands.Command{
			newMockCommand("cmd1", "utility"),
			newMockCommand("cmd2", "git"),
		},
	})
	r.Register(&mockPlugin{
		name: "p2",
		cmds: []commands.Command{
			newMockCommand("cmd3", "goal"),
		},
	})

	all := r.AllCommands()
	if len(all) != 3 {
		t.Fatalf("AllCommands 应返回 3 个命令，实际 %d", len(all))
	}
	nameSet := make(map[string]bool)
	for _, c := range all {
		nameSet[c.Def.Name] = true
	}
	for _, want := range []string{"cmd1", "cmd2", "cmd3"} {
		if !nameSet[want] {
			t.Fatalf("AllCommands 缺少命令: %s", want)
		}
	}
}

func TestRegistryList(t *testing.T) {
	r := NewRegistry()
	r.Register(&mockPlugin{name: "z"})
	r.Register(&mockPlugin{name: "a"})

	list := r.List()
	if len(list) != 2 {
		t.Fatalf("List 应返回 2 个名称，实际 %d", len(list))
	}
}

func TestRegistryConcurrency(t *testing.T) {
	r := NewRegistry()
	var wg sync.WaitGroup
	count := 50

	for i := 0; i < count; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			mp := &mockPlugin{name: "concurrent"}
			r.Register(mp)
			r.Get("concurrent")
			r.AllTools()
			r.AllCommands()
			r.List()
			r.Count()
		}()
	}
	wg.Wait()

	if r.Count() != 1 {
		t.Fatalf("并发 Register 重名后 Count 应为 1，实际 %d", r.Count())
	}
}

func TestIsPluginSupported(t *testing.T) {
	supported := isPluginSupported()
	if os.PathSeparator == '\\' {
		if supported {
			t.Fatal("Windows 平台 isPluginSupported 应返回 false")
		}
	} else {
		if !supported {
			t.Fatal("Linux/macOS 平台 isPluginSupported 应返回 true")
		}
	}
}

func TestLoadFromDirNonExistent(t *testing.T) {
	r := NewRegistry()
	count := LoadFromDir(r, "/nonexistent/directory/for/plugin/test")
	if count != 0 {
		t.Fatalf("不存在的目录应返回 0，实际 %d", count)
	}
}

func TestLoadFromDirEmpty(t *testing.T) {
	r := NewRegistry()
	dir := t.TempDir()
	count := LoadFromDir(r, dir)
	if count != 0 {
		t.Fatalf("空目录应返回 0，实际 %d", count)
	}
}

func TestLoadFileUnsupportedPlatform(t *testing.T) {
	if os.PathSeparator != '\\' {
		t.Skip("仅在 Windows 上测试")
	}
	r := NewRegistry()
	err := LoadFile(r, "nonexistent.so", nil)
	if err == nil {
		t.Fatal("Windows 上加载插件应返回错误")
	}
}