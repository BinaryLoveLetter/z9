package tools

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alaric-ai/alaric/internal/types"
)

func TestFileMutationPermissions_DenySensitivePathsInAcceptEdits(t *testing.T) {
	root := t.TempDir()
	ctx := types.ToolContext{Permissions: &types.PermissionContext{Mode: types.ModeAcceptEdits}}

	cases := []struct {
		name  string
		tool  Tool
		input map[string]any
	}{
		{"create_directory", NewCreateDirectoryTool(root), map[string]any{"path": ".env"}},
		{"delete_file", NewDeleteFileTool(root), map[string]any{"path": ".env"}},
		{"copy_file_source", NewCopyFileTool(root), map[string]any{"source": ".env", "destination": "copy.txt"}},
		{"copy_file_destination", NewCopyFileTool(root), map[string]any{"source": "safe.txt", "destination": ".env"}},
		{"move_file_source", NewMoveFileTool(root), map[string]any{"source": ".env", "destination": "moved.txt"}},
		{"move_file_destination", NewMoveFileTool(root), map[string]any{"source": "safe.txt", "destination": ".env"}},
		{"search_replace", NewSearchReplaceTool(root), map[string]any{"file_path": ".env"}},
		{"code_generate", NewCodeGenerateTool(root), map[string]any{"file_path": ".env"}},
		{"format_code", NewFormatCodeTool(root), map[string]any{"file_path": ".env"}},
		{"batch_replace", NewBatchReplaceTool(root), map[string]any{"files": []string{".env"}}},
		{"batch_delete", NewBatchDeleteTool(root), map[string]any{"files": []string{".env"}}},
		{"batch_copy_source", NewBatchCopyTool(root), map[string]any{"files": []string{".env"}, "destination": "out"}},
		{"batch_copy_destination", NewBatchCopyTool(root), map[string]any{"files": []string{"safe.txt"}, "destination": ".env"}},
		{"batch_move_source", NewBatchMoveTool(root), map[string]any{"files": []string{".env"}, "destination": "out"}},
		{"batch_move_destination", NewBatchMoveTool(root), map[string]any{"files": []string{"safe.txt"}, "destination": ".env"}},
		{"batch_rename_derived_destination", NewBatchRenameTool(root), map[string]any{"files": []string{"safe.txt"}, "pattern": "safe\\.txt", "replacement": ".env"}},
		{"export_to_file", NewExportToFileTool(root), map[string]any{"file_path": ".env", "content": "demo"}},
		{"write_private_config", NewWriteTool(root), map[string]any{"file_path": ".z9.toml", "content": "demo"}},
		{"edit_credentials", NewEditTool(root), map[string]any{"file_path": "config/credentials.json"}},
		{"patch_private_key", NewPatchTool(root), map[string]any{"file_path": "nested/private.key"}},
		{"copy_service_account_destination", NewCopyFileTool(root), map[string]any{"source": "safe.txt", "destination": "service-account-dev.json"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			decision := tc.tool.CheckPermissions(tc.input, ctx)
			if decision.Behavior != "deny" {
				t.Fatalf("expected deny for sensitive target, got %#v", decision)
			}
		})
	}
}

func TestFileMutationPermissions_AllowSafePathsInAcceptEdits(t *testing.T) {
	root := t.TempDir()
	ctx := types.ToolContext{Permissions: &types.PermissionContext{Mode: types.ModeAcceptEdits}}

	cases := []struct {
		name  string
		tool  Tool
		input map[string]any
	}{
		{"create_directory", NewCreateDirectoryTool(root), map[string]any{"path": "src/generated"}},
		{"copy_file", NewCopyFileTool(root), map[string]any{"source": "safe.txt", "destination": "copy.txt"}},
		{"batch_rename", NewBatchRenameTool(root), map[string]any{"files": []string{"safe.txt"}, "pattern": "safe", "replacement": "renamed"}},
		{"batch_copy", NewBatchCopyTool(root), map[string]any{"files": []string{"safe.txt"}, "destination": "out"}},
		{"export_to_file", NewExportToFileTool(root), map[string]any{"file_path": "out/report.md", "content": "demo"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			decision := tc.tool.CheckPermissions(tc.input, ctx)
			if decision.Behavior != "allow" {
				t.Fatalf("expected allow for safe target, got %#v", decision)
			}
		})
	}
}

func TestFileMutationExecute_DeniesSensitivePathsBeforeFilesystemMutation(t *testing.T) {
	ctx := types.ToolContext{}

	assertDenied := func(t *testing.T, result types.ToolResult, err error) {
		t.Helper()
		if err != nil {
			t.Fatalf("Execute returned unexpected error: %v", err)
		}
		if !result.IsError {
			t.Fatalf("expected sensitive path denial, got %#v", result)
		}
		if result.Error != "sensitive file path denied" {
			t.Fatalf("unexpected denial error: %q", result.Error)
		}
		if strings.Contains(result.Error, ".env") || strings.Contains(result.Error, "demo-value") {
			t.Fatalf("denial error leaked sensitive path detail: %q", result.Error)
		}
	}

	t.Run("write", func(t *testing.T) {
		root := t.TempDir()
		result, err := NewWriteTool(root).Execute(context.Background(), map[string]any{
			"file_path": ".env",
			"content":   "secret=demo-value",
		}, ctx)
		assertDenied(t, result, err)
		if _, err := os.Stat(filepath.Join(root, ".env")); !os.IsNotExist(err) {
			t.Fatalf("sensitive file should not be created, stat error: %v", err)
		}
	})

	t.Run("copy destination", func(t *testing.T) {
		root := t.TempDir()
		writeTestFile(t, root, "safe.txt", "safe")
		result, err := NewCopyFileTool(root).Execute(context.Background(), map[string]any{
			"source":      "safe.txt",
			"destination": ".env",
		}, ctx)
		assertDenied(t, result, err)
		if _, err := os.Stat(filepath.Join(root, ".env")); !os.IsNotExist(err) {
			t.Fatalf("sensitive destination should not be created, stat error: %v", err)
		}
	})

	t.Run("copy source", func(t *testing.T) {
		root := t.TempDir()
		writeTestFile(t, root, ".env", "secret=demo-value")
		result, err := NewCopyFileTool(root).Execute(context.Background(), map[string]any{
			"source":      ".env",
			"destination": "copy.txt",
		}, ctx)
		assertDenied(t, result, err)
		if _, err := os.Stat(filepath.Join(root, "copy.txt")); !os.IsNotExist(err) {
			t.Fatalf("copy from sensitive source should not be created, stat error: %v", err)
		}
	})

	t.Run("move destination", func(t *testing.T) {
		root := t.TempDir()
		writeTestFile(t, root, "move-source.txt", "safe")
		result, err := NewMoveFileTool(root).Execute(context.Background(), map[string]any{
			"source":      "move-source.txt",
			"destination": ".env",
		}, ctx)
		assertDenied(t, result, err)
		assertFileContent(t, filepath.Join(root, "move-source.txt"), "safe")
		if _, err := os.Stat(filepath.Join(root, ".env")); !os.IsNotExist(err) {
			t.Fatalf("sensitive move destination should not be created, stat error: %v", err)
		}
	})

	t.Run("delete", func(t *testing.T) {
		root := t.TempDir()
		writeTestFile(t, root, ".env", "secret=demo-value")
		result, err := NewDeleteFileTool(root).Execute(context.Background(), map[string]any{
			"path": ".env",
		}, ctx)
		assertDenied(t, result, err)
		assertFileContent(t, filepath.Join(root, ".env"), "secret=demo-value")
	})

	t.Run("search_replace", func(t *testing.T) {
		root := t.TempDir()
		writeTestFile(t, root, ".env", "old")
		result, err := NewSearchReplaceTool(root).Execute(context.Background(), map[string]any{
			"file_path": ".env",
			"old_text":  "old",
			"new_text":  "new",
		}, ctx)
		assertDenied(t, result, err)
		assertFileContent(t, filepath.Join(root, ".env"), "old")
	})

	t.Run("code_generate", func(t *testing.T) {
		root := t.TempDir()
		result, err := NewCodeGenerateTool(root).Execute(context.Background(), map[string]any{
			"description": "demo",
			"language":    "go",
			"file_path":   ".env",
		}, ctx)
		assertDenied(t, result, err)
		if _, err := os.Stat(filepath.Join(root, ".env")); !os.IsNotExist(err) {
			t.Fatalf("code generation should not create sensitive file, stat error: %v", err)
		}
	})

	t.Run("batch_rename destination", func(t *testing.T) {
		root := t.TempDir()
		writeTestFile(t, root, "safe.txt", "safe")
		result, err := NewBatchRenameTool(root).Execute(context.Background(), map[string]any{
			"files":       []string{"safe.txt"},
			"pattern":     "safe\\.txt",
			"replacement": ".env",
		}, ctx)
		assertDenied(t, result, err)
		assertFileContent(t, filepath.Join(root, "safe.txt"), "safe")
		if _, err := os.Stat(filepath.Join(root, ".env")); !os.IsNotExist(err) {
			t.Fatalf("batch rename should not create sensitive destination, stat error: %v", err)
		}
	})

	t.Run("batch_replace", func(t *testing.T) {
		root := t.TempDir()
		writeTestFile(t, root, ".env", "old")
		result, err := NewBatchReplaceTool(root).Execute(context.Background(), map[string]any{
			"files":    []string{".env"},
			"old_text": "old",
			"new_text": "new",
		}, ctx)
		assertDenied(t, result, err)
		assertFileContent(t, filepath.Join(root, ".env"), "old")
	})

	t.Run("batch_delete", func(t *testing.T) {
		root := t.TempDir()
		writeTestFile(t, root, ".env", "secret=demo-value")
		result, err := NewBatchDeleteTool(root).Execute(context.Background(), map[string]any{
			"files":   []string{".env"},
			"confirm": true,
		}, ctx)
		assertDenied(t, result, err)
		assertFileContent(t, filepath.Join(root, ".env"), "secret=demo-value")
	})

	t.Run("batch_copy destination", func(t *testing.T) {
		root := t.TempDir()
		writeTestFile(t, root, "safe.txt", "safe")
		result, err := NewBatchCopyTool(root).Execute(context.Background(), map[string]any{
			"files":       []string{"safe.txt"},
			"destination": ".env",
		}, ctx)
		assertDenied(t, result, err)
		if _, err := os.Stat(filepath.Join(root, ".env")); !os.IsNotExist(err) {
			t.Fatalf("batch copy should not create sensitive destination, stat error: %v", err)
		}
	})

	t.Run("batch_copy source", func(t *testing.T) {
		root := t.TempDir()
		writeTestFile(t, root, ".env", "secret=demo-value")
		result, err := NewBatchCopyTool(root).Execute(context.Background(), map[string]any{
			"files":       []string{".env"},
			"destination": "copies",
		}, ctx)
		assertDenied(t, result, err)
		assertFileContent(t, filepath.Join(root, ".env"), "secret=demo-value")
		if _, err := os.Stat(filepath.Join(root, "copies")); !os.IsNotExist(err) {
			t.Fatalf("batch copy should not create destination for sensitive source, stat error: %v", err)
		}
	})

	t.Run("batch_move destination", func(t *testing.T) {
		root := t.TempDir()
		writeTestFile(t, root, "safe.txt", "safe")
		result, err := NewBatchMoveTool(root).Execute(context.Background(), map[string]any{
			"files":       []string{"safe.txt"},
			"destination": ".env",
		}, ctx)
		assertDenied(t, result, err)
		assertFileContent(t, filepath.Join(root, "safe.txt"), "safe")
		if _, err := os.Stat(filepath.Join(root, ".env")); !os.IsNotExist(err) {
			t.Fatalf("batch move should not create sensitive destination, stat error: %v", err)
		}
	})

	t.Run("batch_move source", func(t *testing.T) {
		root := t.TempDir()
		writeTestFile(t, root, ".env", "secret=demo-value")
		result, err := NewBatchMoveTool(root).Execute(context.Background(), map[string]any{
			"files":       []string{".env"},
			"destination": "moves",
		}, ctx)
		assertDenied(t, result, err)
		assertFileContent(t, filepath.Join(root, ".env"), "secret=demo-value")
		if _, err := os.Stat(filepath.Join(root, "moves")); !os.IsNotExist(err) {
			t.Fatalf("batch move should not create destination for sensitive source, stat error: %v", err)
		}
	})

	t.Run("export_to_file", func(t *testing.T) {
		root := t.TempDir()
		result, err := NewExportToFileTool(root).Execute(context.Background(), map[string]any{
			"file_path": ".env",
			"content":   "secret=demo-value",
		}, ctx)
		assertDenied(t, result, err)
	})
}

func writeTestFile(t *testing.T, root, rel, content string) {
	t.Helper()
	path := filepath.Join(root, rel)
	if err := os.MkdirAll(filepath.Dir(path), 0750); err != nil {
		t.Fatalf("create test dir: %v", err)
	}
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatalf("write test file: %v", err)
	}
}

func assertFileContent(t *testing.T, path, want string) {
	t.Helper()
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read file content: %v", err)
	}
	if string(content) != want {
		t.Fatalf("content = %q, want %q", string(content), want)
	}
}

func TestSingleFileMutationOutputsRedactSensitivePathsAndText(t *testing.T) {
	root := t.TempDir()
	ctx := types.ToolContext{}

	assertSafe := func(label string, result types.ToolResult) {
		t.Helper()
		if result.IsError {
			t.Fatalf("%s returned error: %#v", label, result)
		}
		if strings.Contains(result.Content, "demo-value") {
			t.Fatalf("%s leaked sensitive path token: %q", label, result.Content)
		}
		if !strings.Contains(result.Content, "redacted") {
			t.Fatalf("%s should include a redaction marker, got %q", label, result.Content)
		}
	}

	writeResult, err := NewWriteTool(root).Execute(context.Background(), map[string]any{
		"file_path": "token=demo-value.txt",
		"content":   "alpha",
	}, ctx)
	if err != nil {
		t.Fatalf("write returned unexpected error: %v", err)
	}
	assertSafe("write", writeResult)

	editResult, err := NewEditTool(root).Execute(context.Background(), map[string]any{
		"file_path":   "token=demo-value.txt",
		"old_string":  "alpha",
		"new_string":  "beta",
		"replace_all": false,
	}, ctx)
	if err != nil {
		t.Fatalf("edit returned unexpected error: %v", err)
	}
	assertSafe("edit", editResult)

	notFoundResult, err := NewEditTool(root).Execute(context.Background(), map[string]any{
		"file_path":   "token=demo-value.txt",
		"old_string":  "api_key=demo-value",
		"new_string":  "safe",
		"replace_all": false,
	}, ctx)
	if err != nil {
		t.Fatalf("edit not-found returned unexpected error: %v", err)
	}
	if !notFoundResult.IsError {
		t.Fatalf("expected edit not-found to fail, got %#v", notFoundResult)
	}
	if strings.Contains(notFoundResult.Error, "demo-value") || strings.Contains(notFoundResult.Error, "api_key") {
		t.Fatalf("edit not-found leaked old_string: %q", notFoundResult.Error)
	}
	if !strings.Contains(notFoundResult.Error, "redacted") {
		t.Fatalf("edit not-found should include redacted summary, got %q", notFoundResult.Error)
	}

	if err := os.MkdirAll(filepath.Join(root, "patch"), 0750); err != nil {
		t.Fatalf("failed to create patch dir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(root, "patch", "token=demo-value.txt"), []byte("line1\nline2\nline3"), 0600); err != nil {
		t.Fatalf("failed to create patch file: %v", err)
	}
	patchResult, err := NewPatchTool(root).Execute(context.Background(), map[string]any{
		"file_path":      "patch/token=demo-value.txt",
		"change_context": "line2",
		"old_lines":      []string{"line2"},
		"new_lines":      []string{"lineX"},
	}, ctx)
	if err != nil {
		t.Fatalf("patch returned unexpected error: %v", err)
	}
	assertSafe("patch", patchResult)

	if err := os.WriteFile(filepath.Join(root, "replace-token=demo-value.txt"), []byte("old text"), 0600); err != nil {
		t.Fatalf("failed to create search_replace file: %v", err)
	}
	replaceResult, err := NewSearchReplaceTool(root).Execute(context.Background(), map[string]any{
		"file_path": "replace-token=demo-value.txt",
		"old_text":  "old",
		"new_text":  "new",
	}, ctx)
	if err != nil {
		t.Fatalf("search_replace returned unexpected error: %v", err)
	}
	assertSafe("search_replace", replaceResult)

	dirResult, err := NewCreateDirectoryTool(root).Execute(context.Background(), map[string]any{
		"path": "dir-token=demo-value",
	}, ctx)
	if err != nil {
		t.Fatalf("create_directory returned unexpected error: %v", err)
	}
	assertSafe("create_directory", dirResult)

	if err := os.WriteFile(filepath.Join(root, "copy-source.txt"), []byte("copy"), 0600); err != nil {
		t.Fatalf("failed to create copy source: %v", err)
	}
	copyResult, err := NewCopyFileTool(root).Execute(context.Background(), map[string]any{
		"source":      "copy-source.txt",
		"destination": "copy-token=demo-value.txt",
	}, ctx)
	if err != nil {
		t.Fatalf("copy_file returned unexpected error: %v", err)
	}
	assertSafe("copy_file", copyResult)

	if err := os.WriteFile(filepath.Join(root, "move-source.txt"), []byte("move"), 0600); err != nil {
		t.Fatalf("failed to create move source: %v", err)
	}
	moveResult, err := NewMoveFileTool(root).Execute(context.Background(), map[string]any{
		"source":      "move-source.txt",
		"destination": "move-token=demo-value.txt",
	}, ctx)
	if err != nil {
		t.Fatalf("move_file returned unexpected error: %v", err)
	}
	assertSafe("move_file", moveResult)

	if err := os.WriteFile(filepath.Join(root, "delete-token=demo-value.txt"), []byte("delete"), 0600); err != nil {
		t.Fatalf("failed to create delete target: %v", err)
	}
	deleteResult, err := NewDeleteFileTool(root).Execute(context.Background(), map[string]any{
		"path": "delete-token=demo-value.txt",
	}, ctx)
	if err != nil {
		t.Fatalf("delete_file returned unexpected error: %v", err)
	}
	assertSafe("delete_file", deleteResult)

	codeResult, err := NewCodeGenerateTool(root).Execute(context.Background(), map[string]any{
		"description": "helper",
		"language":    "go",
		"type":        "function",
		"file_path":   "code-token=demo-value.go",
	}, ctx)
	if err != nil {
		t.Fatalf("code_generate returned unexpected error: %v", err)
	}
	assertSafe("code_generate", codeResult)

	if err := os.WriteFile(filepath.Join(root, "format-token=demo-value.go"), []byte("package main\nfunc main( ){}\n"), 0600); err != nil {
		t.Fatalf("failed to create format target: %v", err)
	}
	formatResult, err := NewFormatCodeTool(root).Execute(context.Background(), map[string]any{
		"file_path": "format-token=demo-value.go",
		"language":  "go",
	}, ctx)
	if err != nil {
		t.Fatalf("format_code returned unexpected error: %v", err)
	}
	assertSafe("format_code", formatResult)

	exportResult, err := NewExportToFileTool(root).Execute(context.Background(), map[string]any{
		"file_path": "export-token=demo-value.txt",
		"content":   "safe content",
	}, ctx)
	if err != nil {
		t.Fatalf("export_to_file returned unexpected error: %v", err)
	}
	assertSafe("export_to_file", exportResult)
}

func TestCodeGenerateToolRedactsSensitiveDescriptionInOutputAndFile(t *testing.T) {
	root := t.TempDir()
	result, err := NewCodeGenerateTool(root).Execute(context.Background(), map[string]any{
		"description": "helper token=demo-value",
		"language":    "go",
		"type":        "function",
		"file_path":   "generated.go",
	}, types.ToolContext{})
	if err != nil {
		t.Fatalf("code_generate returned unexpected error: %v", err)
	}
	if result.IsError {
		t.Fatalf("code_generate should succeed, got %#v", result)
	}
	if strings.Contains(result.Content, "demo-value") {
		t.Fatalf("code_generate output leaked sensitive description: %q", result.Content)
	}
	if !strings.Contains(result.Content, "redacted") {
		t.Fatalf("code_generate output should include redacted marker, got %q", result.Content)
	}

	generated, err := os.ReadFile(filepath.Join(root, "generated.go"))
	if err != nil {
		t.Fatalf("read generated file: %v", err)
	}
	generatedText := string(generated)
	if strings.Contains(generatedText, "demo-value") {
		t.Fatalf("generated file leaked sensitive description: %q", generatedText)
	}
	if !strings.Contains(generatedText, "redacted") {
		t.Fatalf("generated file should include redacted marker, got %q", generatedText)
	}
}

func TestExecuteTool_FileMutationRuntimeInputRedactsSensitivePaths(t *testing.T) {
	root := t.TempDir()
	runtime := &recordingRuntime{}

	result, err := ExecuteTool(context.Background(), NewWriteTool(root), map[string]any{
		"file_path": "token=demo-value.txt",
		"content":   "api_key=demo-value",
	}, types.ToolContext{
		Runtime:     runtime,
		Permissions: &types.PermissionContext{Mode: types.ModeAcceptEdits},
	})
	if err != nil {
		t.Fatalf("ExecuteTool returned unexpected error: %v", err)
	}
	if result.IsError {
		t.Fatalf("expected write to succeed, got %#v", result)
	}
	for label, input := range map[string]map[string]any{
		"pre":  runtime.lastPre.Input,
		"post": runtime.lastPostData.Input,
	} {
		got := fmt.Sprintf("%v", input)
		if strings.Contains(got, "demo-value") || strings.Contains(got, "api_key") {
			t.Fatalf("%s runtime input leaked sensitive file mutation input: %q", label, got)
		}
		if !strings.Contains(got, "redacted") {
			t.Fatalf("%s runtime input should include redacted markers, got %q", label, got)
		}
	}
}

func TestBatchMutationOutputsRedactSensitivePathsAndText(t *testing.T) {
	root := t.TempDir()
	ctx := types.ToolContext{}

	assertBatchSafe := func(label string, result types.ToolResult) {
		t.Helper()
		if result.IsError {
			t.Fatalf("%s returned error: %#v", label, result)
		}
		if strings.Contains(result.Content, "demo-value") {
			t.Fatalf("%s leaked sensitive path token: %q", label, result.Content)
		}
		if !strings.Contains(result.Content, "redacted") {
			t.Fatalf("%s should include a redaction marker, got %q", label, result.Content)
		}
	}

	if err := os.WriteFile(filepath.Join(root, "rename-token=demo-value.txt"), []byte("rename"), 0600); err != nil {
		t.Fatalf("failed to create rename file: %v", err)
	}
	renameResult, err := NewBatchRenameTool(root).Execute(context.Background(), map[string]any{
		"files":       []any{"rename-token=demo-value.txt"},
		"pattern":     "rename-(.*)",
		"replacement": "renamed-$1",
	}, ctx)
	if err != nil {
		t.Fatalf("batch_rename returned unexpected error: %v", err)
	}
	assertBatchSafe("batch_rename", renameResult)

	if err := os.WriteFile(filepath.Join(root, "batch-replace-token=demo-value.txt"), []byte("old text"), 0600); err != nil {
		t.Fatalf("failed to create replace file: %v", err)
	}
	replaceResult, err := NewBatchReplaceTool(root).Execute(context.Background(), map[string]any{
		"files":    []any{"batch-replace-token=demo-value.txt"},
		"old_text": "old",
		"new_text": "new",
	}, ctx)
	if err != nil {
		t.Fatalf("batch_replace returned unexpected error: %v", err)
	}
	assertBatchSafe("batch_replace", replaceResult)

	if err := os.WriteFile(filepath.Join(root, "batch-delete-token=demo-value.txt"), []byte("delete"), 0600); err != nil {
		t.Fatalf("failed to create delete file: %v", err)
	}
	deleteResult, err := NewBatchDeleteTool(root).Execute(context.Background(), map[string]any{
		"files":   []any{"batch-delete-token=demo-value.txt"},
		"confirm": true,
	}, ctx)
	if err != nil {
		t.Fatalf("batch_delete returned unexpected error: %v", err)
	}
	assertBatchSafe("batch_delete", deleteResult)

	if err := os.WriteFile(filepath.Join(root, "batch-copy-token=demo-value.txt"), []byte("copy"), 0600); err != nil {
		t.Fatalf("failed to create copy file: %v", err)
	}
	copyResult, err := NewBatchCopyTool(root).Execute(context.Background(), map[string]any{
		"files":       []any{"batch-copy-token=demo-value.txt"},
		"destination": "batch-copy-dest-token=demo-value",
	}, ctx)
	if err != nil {
		t.Fatalf("batch_copy returned unexpected error: %v", err)
	}
	assertBatchSafe("batch_copy", copyResult)

	if err := os.WriteFile(filepath.Join(root, "batch-move-token=demo-value.txt"), []byte("move"), 0600); err != nil {
		t.Fatalf("failed to create move file: %v", err)
	}
	moveResult, err := NewBatchMoveTool(root).Execute(context.Background(), map[string]any{
		"files":       []any{"batch-move-token=demo-value.txt"},
		"destination": "batch-move-dest-token=demo-value",
	}, ctx)
	if err != nil {
		t.Fatalf("batch_move returned unexpected error: %v", err)
	}
	assertBatchSafe("batch_move", moveResult)

	errorResult, err := NewBatchDeleteTool(root).Execute(context.Background(), map[string]any{
		"files":   []any{"../escape-token=demo-value.txt"},
		"confirm": true,
	}, ctx)
	if err != nil {
		t.Fatalf("batch_delete escape returned unexpected error: %v", err)
	}
	assertBatchSafe("batch_delete_errors", errorResult)
}

func TestExecuteTool_BatchMutationRuntimeInputRedactsSensitivePathsAndText(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "batch-runtime-token=demo-value.txt"), []byte("api_key=demo-value"), 0600); err != nil {
		t.Fatalf("failed to create batch runtime file: %v", err)
	}
	runtime := &recordingRuntime{}

	result, err := ExecuteTool(context.Background(), NewBatchReplaceTool(root), map[string]any{
		"files":    []any{"batch-runtime-token=demo-value.txt"},
		"old_text": "api_key=demo-value",
		"new_text": "safe",
	}, types.ToolContext{
		Runtime:     runtime,
		Permissions: &types.PermissionContext{Mode: types.ModeAcceptEdits},
	})
	if err != nil {
		t.Fatalf("ExecuteTool returned unexpected error: %v", err)
	}
	if result.IsError {
		t.Fatalf("expected batch_replace to succeed, got %#v", result)
	}
	for label, input := range map[string]map[string]any{
		"pre":  runtime.lastPre.Input,
		"post": runtime.lastPostData.Input,
	} {
		got := fmt.Sprintf("%v", input)
		if strings.Contains(got, "demo-value") || strings.Contains(got, "api_key") {
			t.Fatalf("%s runtime input leaked sensitive batch mutation input: %q", label, got)
		}
		if !strings.Contains(got, "redacted") {
			t.Fatalf("%s runtime input should include redacted markers, got %q", label, got)
		}
	}
}

func TestBatchDeleteTool_RejectsEscapingPath(t *testing.T) {
	root := t.TempDir()
	outsidePath := filepath.Join(filepath.Dir(root), "outside-delete.txt")
	if err := os.WriteFile(outsidePath, []byte("keep"), 0600); err != nil {
		t.Fatalf("failed to create outside file: %v", err)
	}
	defer os.Remove(outsidePath)

	tool := NewBatchDeleteTool(root)
	result, err := tool.Execute(context.Background(), map[string]any{
		"files":   []any{"../outside-delete.txt"},
		"confirm": true,
	}, types.ToolContext{})
	if err != nil {
		t.Fatalf("unexpected execute error: %v", err)
	}
	if !strings.Contains(result.Content, "拒绝访问工作目录外路径") {
		t.Fatalf("expected path escape error in result, got %#v", result)
	}
	if _, err := os.Stat(outsidePath); err != nil {
		t.Fatalf("outside file should remain untouched: %v", err)
	}
}

func TestBatchCopyTool_RejectsEscapingDestination(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "safe.txt"), []byte("safe"), 0600); err != nil {
		t.Fatalf("failed to create source file: %v", err)
	}

	tool := NewBatchCopyTool(root)
	result, err := tool.Execute(context.Background(), map[string]any{
		"files":       []any{"safe.txt"},
		"destination": "../outside-copy",
	}, types.ToolContext{})
	if err != nil {
		t.Fatalf("unexpected execute error: %v", err)
	}
	if !result.IsError || !strings.Contains(result.Error, "拒绝访问工作目录外路径") {
		t.Fatalf("expected escaping destination error, got %#v", result)
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(root), "outside-copy")); !os.IsNotExist(err) {
		t.Fatalf("escaping destination should not be created, stat error: %v", err)
	}
}

func TestBatchCopyTool_RejectsEscapingSourceWithoutCreatingDestination(t *testing.T) {
	root := t.TempDir()
	outsidePath := filepath.Join(filepath.Dir(root), "outside-copy-source.txt")
	if err := os.WriteFile(outsidePath, []byte("keep"), 0600); err != nil {
		t.Fatalf("failed to create outside source file: %v", err)
	}
	defer os.Remove(outsidePath)

	tool := NewBatchCopyTool(root)
	result, err := tool.Execute(context.Background(), map[string]any{
		"files":       []any{"../outside-copy-source.txt"},
		"destination": "copy-out",
	}, types.ToolContext{})
	if err != nil {
		t.Fatalf("unexpected execute error: %v", err)
	}
	if !strings.Contains(result.Content, "拒绝访问工作目录外路径") {
		t.Fatalf("expected escaping source error in result, got %#v", result)
	}
	if _, err := os.Stat(filepath.Join(root, "copy-out")); !os.IsNotExist(err) {
		t.Fatalf("destination should not be created for escaping source, stat error: %v", err)
	}
	assertFileContent(t, outsidePath, "keep")
}

func TestBatchMoveTool_RejectsEscapingSourceWithoutCreatingDestination(t *testing.T) {
	root := t.TempDir()
	outsidePath := filepath.Join(filepath.Dir(root), "outside-move-source.txt")
	if err := os.WriteFile(outsidePath, []byte("keep"), 0600); err != nil {
		t.Fatalf("failed to create outside source file: %v", err)
	}
	defer os.Remove(outsidePath)

	tool := NewBatchMoveTool(root)
	result, err := tool.Execute(context.Background(), map[string]any{
		"files":       []any{"../outside-move-source.txt"},
		"destination": "move-out",
	}, types.ToolContext{})
	if err != nil {
		t.Fatalf("unexpected execute error: %v", err)
	}
	if !strings.Contains(result.Content, "拒绝访问工作目录外路径") {
		t.Fatalf("expected escaping source error in result, got %#v", result)
	}
	if _, err := os.Stat(filepath.Join(root, "move-out")); !os.IsNotExist(err) {
		t.Fatalf("destination should not be created for escaping source, stat error: %v", err)
	}
	assertFileContent(t, outsidePath, "keep")
}

func TestNewFormatCodeCommandUsesNonInteractiveEnvironment(t *testing.T) {
	root := t.TempDir()
	fullPath := filepath.Join(root, "main.go")

	cmd, err := newFormatCodeCommand(context.Background(), root, "go", fullPath)
	if err != nil {
		t.Fatalf("newFormatCodeCommand returned error: %v", err)
	}
	if cmd.Dir == "" {
		t.Fatal("expected formatter command to bind a working directory")
	}
	if cmd.WaitDelay != bashCommandWaitDelay {
		t.Fatalf("expected WaitDelay %s, got %s", bashCommandWaitDelay, cmd.WaitDelay)
	}
	if len(cmd.Args) < 3 || cmd.Args[0] != "gofmt" || cmd.Args[1] != "-w" || cmd.Args[2] != fullPath {
		t.Fatalf("unexpected formatter command args: %#v", cmd.Args)
	}

	env := strings.Join(cmd.Env, "\n")
	for _, want := range []string{
		"GIT_TERMINAL_PROMPT=0",
		"GIT_OPTIONAL_LOCKS=0",
		"GIT_PAGER=cat",
		"PAGER=cat",
		"TERM=dumb",
		"NO_COLOR=1",
	} {
		if !strings.Contains(env, want) {
			t.Fatalf("expected formatter env to contain %q, got %q", want, env)
		}
	}
}

func TestTestCoverageToolPermissionBoundary(t *testing.T) {
	root := t.TempDir()
	tool := NewTestCoverageTool(root)
	if tool.Info().IsReadOnly {
		t.Fatal("test_coverage must not be globally marked read-only because coverage commands write local artifacts")
	}

	plan := tool.CheckPermissions(map[string]any{"language": "go"}, types.ToolContext{
		Permissions: &types.PermissionContext{Mode: types.ModePlan},
	})
	if plan.Behavior != "deny" {
		t.Fatalf("test_coverage should be denied in plan mode, got %#v", plan)
	}

	accept := tool.CheckPermissions(map[string]any{"language": "go"}, types.ToolContext{
		Permissions: &types.PermissionContext{Mode: types.ModeAcceptEdits},
	})
	if accept.Behavior != "ask" {
		t.Fatalf("test_coverage should require confirmation in accept_edits because it executes project code, got %#v", accept)
	}

	dontAsk := tool.CheckPermissions(map[string]any{"language": "go"}, types.ToolContext{
		Permissions: &types.PermissionContext{Mode: types.ModeDontAsk},
	})
	if dontAsk.Behavior != "deny" {
		t.Fatalf("test_coverage should be denied in dont_ask mode, got %#v", dontAsk)
	}

	bypass := tool.CheckPermissions(map[string]any{"language": "go"}, types.ToolContext{
		Permissions: &types.PermissionContext{Mode: types.ModeBypass},
	})
	if bypass.Behavior != "allow" {
		t.Fatalf("test_coverage should be allowed in bypass mode, got %#v", bypass)
	}
}

func TestTestExecutionToolsRequireConfirmationInAcceptEdits(t *testing.T) {
	root := t.TempDir()
	tests := []struct {
		name  string
		tool  Tool
		input map[string]any
	}{
		{name: "test_run", tool: NewTestRunTool(root), input: map[string]any{"language": "go"}},
		{name: "test_report_without_file", tool: NewTestReportTool(root), input: map[string]any{}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			accept := tc.tool.CheckPermissions(tc.input, types.ToolContext{
				Permissions: &types.PermissionContext{Mode: types.ModeAcceptEdits},
			})
			if accept.Behavior != "ask" {
				t.Fatalf("%s should require confirmation in accept_edits because it executes project code, got %#v", tc.name, accept)
			}

			bypass := tc.tool.CheckPermissions(tc.input, types.ToolContext{
				Permissions: &types.PermissionContext{Mode: types.ModeBypass},
			})
			if bypass.Behavior != "allow" {
				t.Fatalf("%s should be allowed in bypass mode, got %#v", tc.name, bypass)
			}
		})
	}
}

func TestTestExecutionPermissionRedactsSensitiveOperation(t *testing.T) {
	checker := &recordingPermissionChecker{
		decision: types.PermissionDecision{Behavior: "ask", Reason: "checked"},
	}
	tool := NewTestCoverageTool(t.TempDir())

	decision := tool.CheckPermissions(map[string]any{
		"language":  "go",
		"file_path": "private/token=demo-value",
	}, types.ToolContext{PermChecker: checker})

	if decision.Behavior != "ask" || decision.Reason != "checked" {
		t.Fatalf("unexpected decision: %#v", decision)
	}
	if checker.toolName != "test_coverage" {
		t.Fatalf("permission checker saw wrong tool name: %#v", checker)
	}
	if strings.Contains(checker.input, "demo-value") {
		t.Fatalf("permission checker input leaked sensitive operation: %#v", checker)
	}
	if !strings.Contains(checker.input, "redacted") {
		t.Fatalf("permission checker input should keep redacted marker, got %#v", checker)
	}
}

func TestNewTestCoverageCommandUsesNonInteractiveEnvironment(t *testing.T) {
	root := t.TempDir()

	cmd, err := newTestCoverageCommand(context.Background(), root, "go", "")
	if err != nil {
		t.Fatalf("newTestCoverageCommand returned error: %v", err)
	}
	if cmd.Dir == "" {
		t.Fatal("expected coverage command to bind a working directory")
	}
	if cmd.WaitDelay != bashCommandWaitDelay {
		t.Fatalf("expected WaitDelay %s, got %s", bashCommandWaitDelay, cmd.WaitDelay)
	}
	if len(cmd.Args) < 4 || cmd.Args[0] != "go" || cmd.Args[1] != "test" || cmd.Args[2] != "-coverprofile=coverage.out" || cmd.Args[3] != "./..." {
		t.Fatalf("unexpected coverage command args: %#v", cmd.Args)
	}

	env := strings.Join(cmd.Env, "\n")
	for _, want := range []string{
		"GIT_TERMINAL_PROMPT=0",
		"GIT_OPTIONAL_LOCKS=0",
		"GIT_PAGER=cat",
		"PAGER=cat",
		"TERM=dumb",
		"NO_COLOR=1",
	} {
		if !strings.Contains(env, want) {
			t.Fatalf("expected coverage env to contain %q, got %q", want, env)
		}
	}
}

func TestNewTestRunCommandUsesNonInteractiveEnvironment(t *testing.T) {
	root := t.TempDir()

	cmd, err := newTestRunCommand(context.Background(), root, "go", "", true)
	if err != nil {
		t.Fatalf("newTestRunCommand returned error: %v", err)
	}
	if cmd.Dir == "" {
		t.Fatal("expected test command to bind a working directory")
	}
	if cmd.WaitDelay != bashCommandWaitDelay {
		t.Fatalf("expected WaitDelay %s, got %s", bashCommandWaitDelay, cmd.WaitDelay)
	}
	if len(cmd.Args) < 4 || cmd.Args[0] != "go" || cmd.Args[1] != "test" || cmd.Args[2] != "-v" || cmd.Args[3] != "./..." {
		t.Fatalf("unexpected test command args: %#v", cmd.Args)
	}

	env := strings.Join(cmd.Env, "\n")
	for _, want := range []string{
		"GIT_TERMINAL_PROMPT=0",
		"GIT_OPTIONAL_LOCKS=0",
		"GIT_PAGER=cat",
		"PAGER=cat",
		"TERM=dumb",
		"NO_COLOR=1",
	} {
		if !strings.Contains(env, want) {
			t.Fatalf("expected test command env to contain %q, got %q", want, env)
		}
	}
}

func TestTestExecutionCommandsRejectEscapingFilePath(t *testing.T) {
	root := t.TempDir()

	if _, err := newTestCoverageCommand(context.Background(), root, "go", "../outside"); err == nil {
		t.Fatal("newTestCoverageCommand should reject file_path outside working dir")
	} else if !strings.Contains(err.Error(), "拒绝访问工作目录外路径") {
		t.Fatalf("coverage escape error should explain boundary, got %v", err)
	}

	if _, err := newTestRunCommand(context.Background(), root, "go", "../outside", false); err == nil {
		t.Fatal("newTestRunCommand should reject file_path outside working dir")
	} else if !strings.Contains(err.Error(), "拒绝访问工作目录外路径") {
		t.Fatalf("test run escape error should explain boundary, got %v", err)
	}
}

func TestTestExecutionCommandsNormalizeLocalGoTargets(t *testing.T) {
	root := t.TempDir()

	runCmd, err := newTestRunCommand(context.Background(), root, "go", "internal/tools", false)
	if err != nil {
		t.Fatalf("newTestRunCommand returned error: %v", err)
	}
	if got := runCmd.Args[len(runCmd.Args)-1]; got != "./internal/tools" {
		t.Fatalf("test run target = %q, want ./internal/tools", got)
	}

	coverageCmd, err := newTestCoverageCommand(context.Background(), root, "go", "./...")
	if err != nil {
		t.Fatalf("newTestCoverageCommand returned error: %v", err)
	}
	if got := coverageCmd.Args[len(coverageCmd.Args)-1]; got != "./..." {
		t.Fatalf("coverage target = %q, want ./...", got)
	}

	absTarget := filepath.Join(root, "pkg")
	absCmd, err := newTestRunCommand(context.Background(), root, "go", absTarget, false)
	if err != nil {
		t.Fatalf("newTestRunCommand with absolute target returned error: %v", err)
	}
	if got := absCmd.Args[len(absCmd.Args)-1]; got != "./pkg" {
		t.Fatalf("absolute test run target = %q, want ./pkg", got)
	}
}

func TestTestReportToolPermissionBoundary(t *testing.T) {
	root := t.TempDir()
	tool := NewTestReportTool(root)
	if tool.Info().IsReadOnly {
		t.Fatal("test_report must not be globally marked read-only because it can run local tests")
	}

	planRun := tool.CheckPermissions(map[string]any{}, types.ToolContext{
		Permissions: &types.PermissionContext{Mode: types.ModePlan},
	})
	if planRun.Behavior != "deny" {
		t.Fatalf("test_report without file_path should be denied in plan mode, got %#v", planRun)
	}

	planRead := tool.CheckPermissions(map[string]any{"file_path": "report.txt"}, types.ToolContext{
		Permissions: &types.PermissionContext{Mode: types.ModePlan},
	})
	if planRead.Behavior != "allow" {
		t.Fatalf("test_report with file_path should be allowed as read-only, got %#v", planRead)
	}
}

func TestGenerateTestReportEscapesHTMLContent(t *testing.T) {
	report := generateTestReport(`<script>alert("x")</script><b>fail</b>`, "html")
	if strings.Contains(report, "<script>") || strings.Contains(report, "<b>fail</b>") {
		t.Fatalf("html report should escape raw test output, got %q", report)
	}
	if !strings.Contains(report, "&lt;script&gt;") || !strings.Contains(report, "&lt;b&gt;fail&lt;/b&gt;") {
		t.Fatalf("html report should keep escaped output text, got %q", report)
	}
}

func TestTestAnalysisToolsRejectEscapingInputPaths(t *testing.T) {
	root := t.TempDir()
	cases := []struct {
		name  string
		tool  Tool
		input map[string]any
	}{
		{"test_smart_generate", NewTestSmartGenerateTool(root), map[string]any{"file_path": "../outside.go", "language": "go"}},
		{"test_report", NewTestReportTool(root), map[string]any{"file_path": "../outside-report.txt"}},
		{"test_quality", NewTestQualityTool(root), map[string]any{"file_path": "../outside_test.go"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			result, err := tc.tool.Execute(context.Background(), tc.input, types.ToolContext{})
			if err != nil {
				t.Fatalf("unexpected execute error: %v", err)
			}
			if !result.IsError || !strings.Contains(result.Error, "拒绝访问工作目录外路径") {
				t.Fatalf("expected escaping input error, got %#v", result)
			}
		})
	}
}

func TestLintToolsPermissionBoundary(t *testing.T) {
	root := t.TempDir()
	cases := []Tool{
		NewLintCheckTool(root),
		NewLintTool(root),
	}

	for _, tool := range cases {
		t.Run(tool.Info().Name, func(t *testing.T) {
			if tool.Info().IsReadOnly {
				t.Fatalf("%s must not be globally marked read-only because it runs local linters", tool.Info().Name)
			}
			decision := tool.CheckPermissions(map[string]any{}, types.ToolContext{
				Permissions: &types.PermissionContext{Mode: types.ModePlan},
			})
			if decision.Behavior != "deny" {
				t.Fatalf("%s should be denied in plan mode, got %#v", tool.Info().Name, decision)
			}
		})
	}
}

func TestNewLintCommandsUseNonInteractiveEnvironment(t *testing.T) {
	root := t.TempDir()
	lintTarget := filepath.Join(root, "main.go")

	cases := []struct {
		name string
		cmd  func() (*exec.Cmd, error)
		want []string
	}{
		{
			name: "lint_check",
			cmd:  func() (*exec.Cmd, error) { return newLintCheckCommand(context.Background(), root, "go", "main.go") },
			want: []string{"go", "vet", lintTarget},
		},
		{
			name: "lint",
			cmd: func() (*exec.Cmd, error) {
				return newLintCommand(context.Background(), root, "golangci-lint", "main.go")
			},
			want: []string{"golangci-lint", "run", lintTarget},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cmd, err := tc.cmd()
			if err != nil {
				t.Fatalf("command helper returned error: %v", err)
			}
			if cmd.Dir == "" {
				t.Fatal("expected lint command to bind a working directory")
			}
			if cmd.WaitDelay != bashCommandWaitDelay {
				t.Fatalf("expected WaitDelay %s, got %s", bashCommandWaitDelay, cmd.WaitDelay)
			}
			if len(cmd.Args) < len(tc.want) {
				t.Fatalf("unexpected lint command args: %#v", cmd.Args)
			}
			for i, want := range tc.want {
				if cmd.Args[i] != want {
					t.Fatalf("unexpected lint command args: %#v, want prefix %#v", cmd.Args, tc.want)
				}
			}

			env := strings.Join(cmd.Env, "\n")
			for _, want := range []string{
				"GIT_TERMINAL_PROMPT=0",
				"GIT_OPTIONAL_LOCKS=0",
				"GIT_PAGER=cat",
				"PAGER=cat",
				"TERM=dumb",
				"NO_COLOR=1",
			} {
				if !strings.Contains(env, want) {
					t.Fatalf("expected lint env to contain %q, got %q", want, env)
				}
			}
		})
	}
}

func TestLintToolsRejectEscapingFilePath(t *testing.T) {
	root := t.TempDir()
	cases := []struct {
		name  string
		tool  Tool
		input map[string]any
	}{
		{"lint_check", NewLintCheckTool(root), map[string]any{"file_path": "../outside.go", "language": "go"}},
		{"lint", NewLintTool(root), map[string]any{"file_path": "../outside.go", "linter": "golangci-lint"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			result, err := tc.tool.Execute(context.Background(), tc.input, types.ToolContext{})
			if err != nil {
				t.Fatalf("unexpected execute error: %v", err)
			}
			if !result.IsError || !strings.Contains(result.Error, "拒绝访问工作目录外路径") {
				t.Fatalf("expected escaping lint file error, got %#v", result)
			}
		})
	}
}

func TestDependencyAnalyzePermissionBoundary(t *testing.T) {
	root := t.TempDir()
	tool := NewDependencyAnalyzeTool(root)
	if tool.Info().IsReadOnly {
		t.Fatal("dependency_analyze must not be globally marked read-only because it runs local package-manager commands")
	}

	decision := tool.CheckPermissions(map[string]any{"language": "go"}, types.ToolContext{
		Permissions: &types.PermissionContext{Mode: types.ModePlan},
	})
	if decision.Behavior != "deny" {
		t.Fatalf("dependency_analyze should be denied in plan mode, got %#v", decision)
	}
}

func TestNewDependencyAnalyzeCommandUsesNonInteractiveEnvironment(t *testing.T) {
	root := t.TempDir()

	cmd, err := newDependencyAnalyzeCommand(context.Background(), root, "go")
	if err != nil {
		t.Fatalf("newDependencyAnalyzeCommand returned error: %v", err)
	}
	if cmd.Dir == "" {
		t.Fatal("expected dependency command to bind a working directory")
	}
	if cmd.WaitDelay != bashCommandWaitDelay {
		t.Fatalf("expected WaitDelay %s, got %s", bashCommandWaitDelay, cmd.WaitDelay)
	}
	wantArgs := []string{"go", "list", "-m", "all"}
	if len(cmd.Args) < len(wantArgs) {
		t.Fatalf("unexpected dependency command args: %#v", cmd.Args)
	}
	for i, want := range wantArgs {
		if cmd.Args[i] != want {
			t.Fatalf("unexpected dependency command args: %#v, want prefix %#v", cmd.Args, wantArgs)
		}
	}

	env := strings.Join(cmd.Env, "\n")
	for _, want := range []string{
		"GIT_TERMINAL_PROMPT=0",
		"GIT_OPTIONAL_LOCKS=0",
		"GIT_PAGER=cat",
		"PAGER=cat",
		"TERM=dumb",
		"NO_COLOR=1",
	} {
		if !strings.Contains(env, want) {
			t.Fatalf("expected dependency env to contain %q, got %q", want, env)
		}
	}
}

func TestCodeGenerateTool_RejectsEscapingOutputPath(t *testing.T) {
	root := t.TempDir()
	tool := NewCodeGenerateTool(root)
	result, err := tool.Execute(context.Background(), map[string]any{
		"description": "sample",
		"language":    "go",
		"file_path":   "../outside.go",
	}, types.ToolContext{})
	if err != nil {
		t.Fatalf("unexpected execute error: %v", err)
	}
	if !result.IsError || !strings.Contains(result.Error, "拒绝访问工作目录外路径") {
		t.Fatalf("expected escaping output error, got %#v", result)
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(root), "outside.go")); !os.IsNotExist(err) {
		t.Fatalf("escaping output should not be created, stat error: %v", err)
	}
}
