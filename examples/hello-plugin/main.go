// Hello Plugin — Alaric 插件示例 (仅供参考，需要 Go 1.23+ plugin 支持)
//
// 构建 (仅 Linux/macOS):
//   CGO_ENABLED=1 go build -buildmode=plugin -o hello.so .
//
// 配置 (.alaric.toml):
//   plugins = ["examples/hello-plugin/hello.so"]
//
// 注意: Go plugin 不支持 Windows。Windows 用户请使用 MCP server 方式扩展 Alaric。
package main

import (
	"context"
	"fmt"

	"github.com/alaric-ai/alaric/internal/commands"
	"github.com/alaric-ai/alaric/internal/plugin"
	"github.com/alaric-ai/alaric/internal/schema"
	"github.com/alaric-ai/alaric/internal/tools"
	"github.com/alaric-ai/alaric/internal/types"
)

// Plugin 是插件入口符号。
var Plugin = &helloPlugin{greeting: "Hello from Alaric Plugin!"}

func main() {} // Required for plugin build mode

type helloPlugin struct {
	greeting string
}

func (p *helloPlugin) Name() string { return "hello-plugin" }

func (p *helloPlugin) Init(cfg map[string]any) error {
	if g, ok := cfg["greeting"].(string); ok {
		p.greeting = g
	}
	return nil
}

func (p *helloPlugin) Tools() []tools.Tool {
	return []tools.Tool{&HelloTool{plugin: p}}
}

type HelloTool struct {
	tools.BaseTool
	plugin *helloPlugin
}

func newHelloTool(p *helloPlugin) *HelloTool {
	return &HelloTool{
		BaseTool: tools.NewBaseTool("hello", "打招呼，返回问候语", false, false, []schema.Field{
			{Name: "name", Type: schema.TypeString, Description: "要打招呼的名字"},
		}),
		plugin: p,
	}
}

func (t *HelloTool) Execute(ctx context.Context, input map[string]any, tc types.ToolContext) (types.ToolResult, error) {
	name := "World"
	if n, ok := input["name"].(string); ok && n != "" {
		name = n
	}
	return types.ToolResult{
		Content: fmt.Sprintf("👋 %s\n你好，%s！这是来自 Alaric 插件的问候。", t.plugin.greeting, name),
	}, nil
}

func (p *helloPlugin) Commands() []commands.Command {
	return []commands.Command{{
		Def: commands.CommandDef{
			Name:        "/hello",
			Description: "显示插件问候语",
			Category:    "plugin",
		},
		Handler: &helloHandler{plugin: p},
	}}
}

type helloHandler struct{ plugin *helloPlugin }

func (h *helloHandler) Handle(ctx context.Context, args []string, cc commands.CommandContext) (commands.CommandResult, error) {
	name := "World"
	if len(args) > 0 {
		name = args[0]
	}
	return commands.CommandResult{
		Content: fmt.Sprintf("👋 %s\n你好，%s！", h.plugin.greeting, name),
	}, nil
}

// Ensure interface compliance
var _ tools.Tool = (*HelloTool)(nil)
var _ plugin.Plugin = (*helloPlugin)(nil)
var _ commands.CommandHandler = (*helloHandler)(nil)
