package lsp

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/z9-ai/z9/internal/types"
)

type fakeManagedClient struct {
	opened   []string
	changed  []string
	closed   bool
	diags    map[string][]Diagnostic
	contents map[string]string
}

func (c *fakeManagedClient) OpenFile(ctx context.Context, filePath, languageID, content string) error {
	c.opened = append(c.opened, filePath)
	if c.contents == nil {
		c.contents = map[string]string{}
	}
	c.contents[filePath] = content
	return nil
}

func (c *fakeManagedClient) NotifyChange(ctx context.Context, filePath, content string) error {
	c.changed = append(c.changed, filePath)
	if c.contents == nil {
		c.contents = map[string]string{}
	}
	c.contents[filePath] = content
	return nil
}

func (c *fakeManagedClient) CloseFile(ctx context.Context, filePath string) error { return nil }

func (c *fakeManagedClient) GetAllDiagnostics() map[string][]Diagnostic {
	return c.diags
}

func (c *fakeManagedClient) Shutdown(ctx context.Context) error {
	c.closed = true
	return nil
}

func TestManagerRefreshFileStartsServerAndTracksChanges(t *testing.T) {
	workingDir := t.TempDir()
	filePath := filepath.Join(workingDir, "main.go")
	writeTestFile(t, filePath, "package main\n")
	fake := &fakeManagedClient{}
	manager := NewManager(workingDir, []ServerConfig{{
		LanguageID: "go",
		Command:    "gopls",
		FilePatterns: []string{
			"*.go",
		},
	}})
	manager.lookPath = func(file string) (string, error) { return file, nil }
	manager.newClient = func(ctx context.Context, cfg ServerConfig, workingDir string) (managedClient, error) {
		return fake, nil
	}

	if err := manager.RefreshFile(context.Background(), "main.go"); err != nil {
		t.Fatalf("RefreshFile failed: %v", err)
	}
	if len(fake.opened) != 1 || fake.opened[0] != filePath {
		t.Fatalf("opened = %#v, want %q", fake.opened, filePath)
	}

	writeTestFile(t, filePath, "package main\nfunc main(){}\n")
	if err := manager.RefreshFile(context.Background(), "main.go"); err != nil {
		t.Fatalf("RefreshFile change failed: %v", err)
	}
	if len(fake.changed) != 1 || fake.changed[0] != filePath {
		t.Fatalf("changed = %#v, want %q", fake.changed, filePath)
	}

	status := manager.Status()
	if status.ActiveServers != 1 {
		t.Fatalf("ActiveServers = %d, want 1", status.ActiveServers)
	}
	if len(status.OpenFiles) != 1 || status.OpenFiles[0] != filePath {
		t.Fatalf("OpenFiles = %#v", status.OpenFiles)
	}
}

func TestManagerRefreshFromToolSkipsFailedWrites(t *testing.T) {
	workingDir := t.TempDir()
	filePath := filepath.Join(workingDir, "main.go")
	writeTestFile(t, filePath, "package main\n")
	fake := &fakeManagedClient{}
	manager := NewManager(workingDir, []ServerConfig{{LanguageID: "go", Command: "gopls", FilePatterns: []string{"*.go"}}})
	manager.lookPath = func(file string) (string, error) { return file, nil }
	manager.newClient = func(ctx context.Context, cfg ServerConfig, workingDir string) (managedClient, error) {
		return fake, nil
	}

	err := manager.RefreshFromTool(context.Background(), types.ToolHookData{
		ToolName: "write",
		Input:    map[string]any{"file_path": "main.go"},
	}, types.ToolResult{IsError: true})
	if err != nil {
		t.Fatalf("RefreshFromTool failed: %v", err)
	}
	if len(fake.opened) != 0 {
		t.Fatalf("failed write should not refresh diagnostics: %#v", fake.opened)
	}
}

func TestManagerBuildDiagnosticsSummaryAggregatesClients(t *testing.T) {
	workingDir := t.TempDir()
	filePath := filepath.Join(workingDir, "main.go")
	fake := &fakeManagedClient{diags: map[string][]Diagnostic{
		filePath: []Diagnostic{{File: filePath, Line: 1, Message: "undefined: thing", Severity: 1}},
	}}
	manager := NewManager(workingDir, []ServerConfig{{LanguageID: "go", Command: "gopls", FilePatterns: []string{"*.go"}}})
	manager.clients["go"] = fake

	summary := manager.BuildDiagnosticsSummary()
	if summary.ErrorCount != 1 {
		t.Fatalf("ErrorCount = %d, want 1", summary.ErrorCount)
	}
	if len(summary.Files) != 1 || summary.Files[0].Path != filePath {
		t.Fatalf("Files = %#v", summary.Files)
	}
}

func writeTestFile(t *testing.T, path string, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatalf("write %s failed: %v", path, err)
	}
}
