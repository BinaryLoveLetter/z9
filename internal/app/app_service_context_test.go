package app

import (
	"context"
	"github.com/alaric-ai/alaric/internal/commands"
	"github.com/alaric-ai/alaric/internal/config"
	"github.com/alaric-ai/alaric/internal/hooks"
	"github.com/alaric-ai/alaric/internal/lsp"
	"github.com/alaric-ai/alaric/internal/mcp"
	"github.com/alaric-ai/alaric/internal/provider"
	"github.com/alaric-ai/alaric/internal/sandbox"
	"github.com/alaric-ai/alaric/internal/skills"
	"github.com/alaric-ai/alaric/internal/tools"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestBuildServiceContextIncludesMCPSummary(t *testing.T) {
	disabled := false
	manager := mcp.NewManager(context.Background(), map[string]config.MCPServerConfig{
		"disabled": {
			Command: "unused",
			Enabled: &disabled,
		},
	})
	defer manager.Close()

	application := &App{
		Config: &config.Config{
			WorkingDir: t.TempDir(),
			DataDir:    t.TempDir(),
			MaxTurns:   5,
		},
		MultiProvider:  provider.NewMultiProvider(),
		SandboxManager: sandbox.NewManager(sandbox.Config{Enabled: false}),
		HookEngine:     hooks.NewEngine(),
		MCPManager:     manager,
	}

	svc := application.buildServiceContext()
	if svc.MCPSummary == nil {
		t.Fatal("MCPSummary callback should be set")
	}
	summary := svc.MCPSummary()
	if summary.Configured != 1 || summary.Connected != 0 || summary.ToolCount != 0 {
		t.Fatalf("unexpected MCP summary: %#v", summary)
	}
	if len(summary.Servers) != 1 || summary.Servers[0].Name != "disabled" || summary.Servers[0].Enabled {
		t.Fatalf("unexpected MCP server summary: %#v", summary.Servers)
	}
}

func TestBuildServiceContextIncludesLSPServers(t *testing.T) {
	application := &App{
		Config: &config.Config{
			WorkingDir: t.TempDir(),
			DataDir:    t.TempDir(),
			MaxTurns:   5,
		},
		MultiProvider:  provider.NewMultiProvider(),
		SandboxManager: sandbox.NewManager(sandbox.Config{Enabled: false}),
		HookEngine:     hooks.NewEngine(),
		LSPManager: lsp.NewManager(t.TempDir(), []lsp.ServerConfig{{
			Name:         "gopls",
			LanguageID:   "go",
			Command:      "custom-gopls",
			FilePatterns: []string{"*.go"},
			Enabled:      true,
			Source:       "project",
		}}),
	}

	svc := application.buildServiceContext()
	if svc.LSPSummary == nil {
		t.Fatal("LSPSummary callback should be set")
	}
	summary := svc.LSPSummary()
	if len(summary.Servers) != 4 {
		t.Fatalf("unexpected LSP servers: %#v", summary.Servers)
	}
	var goServer commands.LSPServerInfo
	for _, server := range summary.Servers {
		if server.Name == "gopls" {
			goServer = server
			break
		}
	}
	if goServer.Command != "custom-gopls" || goServer.LanguageID != "go" || goServer.Source != "project" || !goServer.Enabled {
		t.Fatalf("unexpected gopls summary: %#v", goServer)
	}
}

func TestLSPConfigsFromProjectConvertsExtensions(t *testing.T) {
	disabled := false
	configs := lspConfigsFromProject(map[string]config.LSPServerConfig{
		"templ": {
			Command:      "templ-lsp",
			LanguageID:   "templ",
			Extensions:   []string{".templ", "go"},
			FilePatterns: []string{"templates/*.tmpl"},
		},
		"pyright": {
			Enabled: &disabled,
		},
	})
	if len(configs) != 2 {
		t.Fatalf("configs = %#v", configs)
	}
	if configs[0].Name != "pyright" || configs[0].Enabled {
		t.Fatalf("disabled config = %#v", configs[0])
	}
	if configs[1].Name != "templ" || configs[1].Command != "templ-lsp" || configs[1].Source != "project" {
		t.Fatalf("templ config = %#v", configs[1])
	}
	want := []string{"templates/*.tmpl", "*.templ", "*.go"}
	if len(configs[1].FilePatterns) != len(want) {
		t.Fatalf("patterns = %#v, want %#v", configs[1].FilePatterns, want)
	}
	for i := range want {
		if configs[1].FilePatterns[i] != want[i] {
			t.Fatalf("patterns[%d] = %q, want %q", i, configs[1].FilePatterns[i], want[i])
		}
	}
}

func TestAllToolsIncludesMCPTools(t *testing.T) {
	manager := mcp.NewManager(context.Background(), map[string]config.MCPServerConfig{
		"fake": {
			Command: "missing-alaric-mcp-server",
		},
	})
	defer manager.Close()
	application := &App{
		Config:     &config.Config{WorkingDir: t.TempDir()},
		MCPManager: manager,
	}
	tls := application.AllTools()
	if len(tls) != len(tools.BuiltinTools(application.Config.WorkingDir)) {
		t.Fatalf("failed MCP server should not add tools: %d", len(tls))
	}
}

func TestBuildServiceContextIncludesHookSummary(t *testing.T) {
	application := &App{
		Config: &config.Config{
			WorkingDir: t.TempDir(),
			DataDir:    t.TempDir(),
			MaxTurns:   5,
		},
		MultiProvider:  provider.NewMultiProvider(),
		SandboxManager: sandbox.NewManager(sandbox.Config{Enabled: false}),
		HookEngine:     hooks.NewEngine(),
	}
	application.HookEngine.Register(hooks.Handler{
		EventName: string(hooks.EventPreToolUse),
		Command:   `echo {"outcome":"allow"}`,
		Timeout:   time.Second,
	})

	svc := application.buildServiceContext()
	if svc.HookSummary == nil {
		t.Fatal("HookSummary callback should be set")
	}
	summary := svc.HookSummary()
	if summary.TotalHandlers != 1 {
		t.Fatalf("TotalHandlers = %d, want 1", summary.TotalHandlers)
	}
	if summary.ByEvent[string(hooks.EventPreToolUse)] != 1 {
		t.Fatalf("ByEvent = %#v", summary.ByEvent)
	}
}

func TestBuildServiceContextIncludesSkillSummary(t *testing.T) {
	workingDir := t.TempDir()
	skillDir := filepath.Join(workingDir, ".alaric", "skills", "project-rule")
	if err := os.MkdirAll(skillDir, 0700); err != nil {
		t.Fatalf("MkdirAll failed: %v", err)
	}
	if err := os.WriteFile(filepath.Join(skillDir, "skill.md"), []byte(`---
name: project-rule
description: 项目规则
when_to_use: 处理本项目任务时
---
技能正文不应出现在状态摘要。
`), 0600); err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}

	application := &App{
		Config: &config.Config{
			WorkingDir: workingDir,
			DataDir:    t.TempDir(),
			MaxTurns:   5,
		},
		MultiProvider:  provider.NewMultiProvider(),
		SandboxManager: sandbox.NewManager(sandbox.Config{Enabled: false}),
		HookEngine:     hooks.NewEngine(),
		SkillManager:   skills.NewManager(projectSkillRoots(workingDir, nil), 4000),
	}

	svc := application.buildServiceContext()
	if svc.SkillSummary == nil {
		t.Fatal("SkillSummary callback should be set")
	}
	summary := svc.SkillSummary()
	if summary.TotalSkills != 1 {
		t.Fatalf("TotalSkills = %d, want 1", summary.TotalSkills)
	}
	if summary.ByScope["project"] != 1 {
		t.Fatalf("ByScope = %#v", summary.ByScope)
	}
	if len(summary.Skills) != 1 || summary.Skills[0].Name != "project-rule" {
		t.Fatalf("Skills = %#v", summary.Skills)
	}
	if strings.Contains(summary.Skills[0].Description, "技能正文") {
		t.Fatalf("skill summary should not expose full content: %#v", summary.Skills[0])
	}
}
