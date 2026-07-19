package app

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/alaric-ai/alaric/internal/commands"
	"github.com/alaric-ai/alaric/internal/lsp"
	"github.com/alaric-ai/alaric/internal/sandbox"
	"github.com/alaric-ai/alaric/internal/skills"
	"github.com/alaric-ai/alaric/internal/tools"
	"github.com/alaric-ai/alaric/internal/worktree"
)

// SwitchWorkingDir rebinds runtime services that are scoped to the active
// project directory. It intentionally does not rewrite user config files.
func (a *App) SwitchWorkingDir(dir string) (string, error) {
	if a == nil || a.Config == nil {
		return "", fmt.Errorf("app config unavailable")
	}
	resolved, err := resolveSwitchWorkingDir(dir)
	if err != nil {
		return "", err
	}
	if filepath.Clean(a.Config.WorkingDir) == resolved {
		return resolved, nil
	}

	a.Config.WorkingDir = resolved
	if a.FileChecker != nil {
		a.FileChecker.WritableRoots = []string{resolved}
	}

	sboxConfig := sandbox.DefaultConfig()
	sboxConfig.Enabled = a.Config.SandboxEnabled
	sboxConfig.ReadablePaths = []string{resolved}
	sboxConfig.WritablePaths = []string{resolved}
	a.SandboxManager = sandbox.NewManager(sboxConfig)
	if a.ToolRuntime != nil {
		a.ToolRuntime.SandboxManager = a.SandboxManager
		a.ToolRuntime.FileChecker = a.FileChecker
	}

	if a.LSPManager != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		_ = a.LSPManager.Shutdown(ctx)
		cancel()
	}
	a.SkillManager = skills.NewManager(projectSkillRoots(resolved, a.Config.SkillRoots), 12000)
	a.LSPManager = lsp.NewManager(resolved, lspConfigsFromProject(a.Config.LSPServers))
	a.Diagnostics = a.LSPManager
	if a.ToolRuntime != nil {
		a.ToolRuntime.Diagnostics = a.LSPManager
	}

	if wm, err := worktree.NewManager(resolved); err == nil {
		a.WorktreeManager = wm
		if a.AgentOrchestrator != nil {
			a.AgentOrchestrator.SetWorktreeManager(wm, a.AllToolsForDir)
		}
	} else {
		a.WorktreeManager = nil
	}

	a.ToolExecutor = tools.NewToolExecutor(a.AllTools())
	if a.PluginRegistry != nil {
		for _, tool := range a.PluginRegistry.AllTools() {
			a.ToolExecutor.Add(tool)
		}
	}

	a.CommandServices = a.buildServiceContext()
	a.CommandRegistry = commands.NewRegistry()
	a.CommandRegistry.RegisterAll(commands.BuiltinCommands(a.CommandServices))
	if a.PluginRegistry != nil {
		for _, cmd := range a.PluginRegistry.AllCommands() {
			cmdCopy := cmd
			a.CommandRegistry.Register(&cmdCopy)
		}
	}

	return resolved, nil
}

func resolveSwitchWorkingDir(dir string) (string, error) {
	trimmed := strings.TrimSpace(dir)
	if trimmed == "" {
		return "", fmt.Errorf("working directory is required")
	}
	resolved, err := filepath.Abs(trimmed)
	if err != nil {
		return "", fmt.Errorf("resolve working directory: %w", err)
	}
	resolved = filepath.Clean(resolved)
	info, err := os.Stat(resolved)
	if err != nil {
		return "", fmt.Errorf("working directory unavailable: %w", err)
	}
	if !info.IsDir() {
		return "", fmt.Errorf("working directory is not a directory: %s", resolved)
	}
	return resolved, nil
}
