package tools

import (
	"context"
	"go/ast"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alaric-ai/alaric/internal/types"
)

func TestAstTool_FindFunction(t *testing.T) {
	dir := t.TempDir()
	writeGoFile(t, dir, "sample.go", "package p\nfunc Hello() {}\nfunc World() {}\n")

	tool := NewAstTool(dir)
	result, err := tool.Execute(context.Background(), map[string]any{
		"kind": "func",
		"name": "Hello",
	}, types.ToolContext{})
	if err != nil {
		t.Fatalf("execute: %v", err)
	}
	if result.IsError {
		t.Fatalf("result error: %s", result.Error)
	}
	if !strings.Contains(result.Content, "Hello") {
		t.Errorf("expected Hello in output: %s", result.Content)
	}
	if strings.Contains(result.Content, "World") {
		t.Errorf("should not find World: %s", result.Content)
	}
}

func TestAstTool_FindType(t *testing.T) {
	dir := t.TempDir()
	writeGoFile(t, dir, "types.go", "package p\ntype User struct { Name string }\ntype Service interface { Run() }\n")

	tool := NewAstTool(dir)
	result, err := tool.Execute(context.Background(), map[string]any{
		"kind": "type",
	}, types.ToolContext{})
	if err != nil {
		t.Fatalf("execute: %v", err)
	}
	if !strings.Contains(result.Content, "struct") {
		t.Errorf("expected struct: %s", result.Content)
	}
	if !strings.Contains(result.Content, "interface") {
		t.Errorf("expected interface: %s", result.Content)
	}
}

func TestAstTool_FindCall(t *testing.T) {
	dir := t.TempDir()
	writeGoFile(t, dir, "main.go", "package p\nfunc main() { fmt.Println(\"hello\") }\n")

	tool := NewAstTool(dir)
	result, err := tool.Execute(context.Background(), map[string]any{
		"kind": "call",
		"name": "Println",
	}, types.ToolContext{})
	if err != nil {
		t.Fatalf("execute: %v", err)
	}
	if !strings.Contains(result.Content, "Println") {
		t.Errorf("expected Println: %s", result.Content)
	}
}

func TestAstTool_ExportedSymbols(t *testing.T) {
	dir := t.TempDir()
	writeGoFile(t, dir, "exported.go", "package p\nfunc ExportedFunc() {}\nfunc unexported() {}\ntype ExportedType struct{}\n")

	tool := NewAstTool(dir)
	result, err := tool.Execute(context.Background(), map[string]any{
		"kind": "symbols",
	}, types.ToolContext{})
	if err != nil {
		t.Fatalf("execute: %v", err)
	}
	if !strings.Contains(result.Content, "ExportedFunc") {
		t.Errorf("expected ExportedFunc: %s", result.Content)
	}
	if strings.Contains(result.Content, "unexported") {
		t.Errorf("should not find unexported: %s", result.Content)
	}
}

func TestAstTool_FindReferences(t *testing.T) {
	dir := t.TempDir()
	writeGoFile(t, dir, "refs.go", "package p\nvar X = 1\nfunc main() { println(X); X = 2 }\n")

	tool := NewAstTool(dir)
	result, err := tool.Execute(context.Background(), map[string]any{
		"kind": "ref",
		"name": "X",
	}, types.ToolContext{})
	if err != nil {
		t.Fatalf("execute: %v", err)
	}
	// 应该找到 println(X) 和 X = 2 两处引用，但 var X 是定义不计
	if !strings.Contains(result.Content, "ref") {
		t.Errorf("expected ref matches: %s", result.Content)
	}
}

func writeGoFile(t *testing.T, dir, name, content string) {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatalf("write file: %v", err)
	}
}

// ============================================================================
// formatReceiver Tests
// ============================================================================

func TestFormatReceiver_Ident(t *testing.T) {
	expr := &ast.Ident{Name: "MyStruct"}
	result := formatReceiver(expr)
	if result != "MyStruct" {
		t.Errorf("expected 'MyStruct', got %q", result)
	}
}

func TestFormatReceiver_StarExpr(t *testing.T) {
	expr := &ast.StarExpr{X: &ast.Ident{Name: "MyStruct"}}
	result := formatReceiver(expr)
	if result != "*MyStruct" {
		t.Errorf("expected '*MyStruct', got %q", result)
	}
}

func TestFormatReceiver_DoublePointer(t *testing.T) {
	expr := &ast.StarExpr{
		X: &ast.StarExpr{X: &ast.Ident{Name: "MyStruct"}},
	}
	result := formatReceiver(expr)
	if result != "**MyStruct" {
		t.Errorf("expected '**MyStruct', got %q", result)
	}
}

func TestFormatReceiver_UnknownType(t *testing.T) {
	expr := &ast.ArrayType{Elt: &ast.Ident{Name: "int"}}
	result := formatReceiver(expr)
	if result == "" {
		t.Error("expected non-empty result for unknown type")
	}
}
