package tools

import (
	"context"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"

	"github.com/alaric-ai/alaric/internal/schema"
	"github.com/alaric-ai/alaric/internal/types"
)

// AstTool searches Go source code by structure (AST), not text.
// Supports: func, type, call, impl, symbols
type AstTool struct {
	BaseTool
	workingDir string
}

func NewAstTool(workingDir string) *AstTool {
	return &AstTool{
		BaseTool: NewBaseTool("ast", "AST-based Go code search. Find definitions/calls/implementations by code structure, not text. Use for precise symbol lookup.", false, true, schema.AstToolSchema),
		workingDir: workingDir,
	}
}

type astQuery struct {
	Kind   string // func | type | call | impl | symbols
	Name   string // symbol name or pattern
	Path   string // optional: limit to file or directory
}

func parseAstQuery(input map[string]any) astQuery {
	return astQuery{
		Kind: strings.ToLower(getString(input, "kind")),
		Name: getString(input, "name"),
		Path: getString(input, "path"),
	}
}

func (t *AstTool) Execute(ctx context.Context, input map[string]any, tc types.ToolContext) (types.ToolResult, error) {
	q := parseAstQuery(input)
	if q.Kind == "" {
		q.Kind = "func"
	}

	searchRoot := t.workingDir
	if q.Path != "" {
		if filepath.IsAbs(q.Path) {
			searchRoot = q.Path
		} else {
			searchRoot = filepath.Join(t.workingDir, q.Path)
		}
	}

	var results []astMatch
	err := filepath.Walk(searchRoot, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() || !strings.HasSuffix(path, ".go") {
			return nil
		}
		// 跳过测试文件和 vendor
		if strings.HasSuffix(path, "_test.go") || strings.Contains(path, "/vendor/") {
			return nil
		}
		matches, _ := searchFile(path, q)
		results = append(results, matches...)
		return nil
	})
	if err != nil {
		return types.ToolResult{Error: err.Error(), IsError: true}, nil
	}

	if len(results) > 50 {
		results = results[:50]
	}

	output := formatAstResults(results, q.Kind)
	if output == "" {
		output = fmt.Sprintf("No %s matches for %q", q.Kind, q.Name)
	}
	return types.ToolResult{Content: output}, nil
}

type astMatch struct {
	File string
	Line int
	Kind string // func | type | call | impl | const | var
	Name string
	Extra string // method receiver, return type, etc.
}

func searchFile(path string, q astQuery) ([]astMatch, error) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, path, nil, parser.ParseComments)
	if err != nil {
		return nil, err
	}

	var results []astMatch
	matchName := strings.ToLower(q.Name)
	relPath, _ := filepath.Rel(".", path)

	ast.Inspect(f, func(n ast.Node) bool {
		if n == nil {
			return true
		}
		pos := fset.Position(n.Pos())

		switch q.Kind {
		case "func", "function":
			if fn, ok := n.(*ast.FuncDecl); ok {
				if matchName == "" || strings.Contains(strings.ToLower(fn.Name.Name), matchName) {
					extra := ""
					if fn.Recv != nil && len(fn.Recv.List) > 0 {
						extra = formatReceiver(fn.Recv.List[0].Type)
					}
					results = append(results, astMatch{
						File: relPath, Line: pos.Line, Kind: "func",
						Name: fn.Name.Name, Extra: extra,
					})
				}
			}

		case "type":
			if ts, ok := n.(*ast.TypeSpec); ok {
				if matchName == "" || strings.Contains(strings.ToLower(ts.Name.Name), matchName) {
					kind := "type"
					switch ts.Type.(type) {
					case *ast.StructType:
						kind = "struct"
					case *ast.InterfaceType:
						kind = "interface"
					}
					results = append(results, astMatch{
						File: relPath, Line: pos.Line, Kind: kind,
						Name: ts.Name.Name,
					})
				}
			}

		case "call":
			if ce, ok := n.(*ast.CallExpr); ok {
				name := extractCallName(ce)
				if matchName == "" || strings.Contains(strings.ToLower(name), matchName) {
					results = append(results, astMatch{
						File: relPath, Line: pos.Line, Kind: "call",
						Name: name,
					})
				}
			}

		case "impl", "implements":
			if fn, ok := n.(*ast.FuncDecl); ok {
				if fn.Recv != nil && len(fn.Recv.List) > 0 {
					recvType := formatReceiver(fn.Recv.List[0].Type)
					if matchName == "" || strings.Contains(strings.ToLower(recvType), matchName) {
						results = append(results, astMatch{
							File: relPath, Line: pos.Line, Kind: "method",
							Name: fn.Name.Name, Extra: recvType,
						})
					}
				}
			}

		case "symbols", "exported":
			// 收集所有导出符号
			switch n := n.(type) {
			case *ast.FuncDecl:
				if n.Name.IsExported() {
					results = append(results, astMatch{
						File: relPath, Line: pos.Line, Kind: "func",
						Name: n.Name.Name,
					})
				}
			case *ast.TypeSpec:
				if n.Name.IsExported() {
					kind := "type"
					switch n.Type.(type) {
					case *ast.StructType:
						kind = "struct"
					case *ast.InterfaceType:
						kind = "interface"
					}
					results = append(results, astMatch{
						File: relPath, Line: pos.Line, Kind: kind,
						Name: n.Name.Name,
					})
				}
			}

		case "ref", "reference":
			// 查找符号的所有引用位置
			if matchName == "" {
				break
			}
			switch n := n.(type) {
			case *ast.Ident:
				if n.Name == q.Name && !isDefinition(n) {
					results = append(results, astMatch{
						File: relPath, Line: pos.Line, Kind: "ref",
						Name: n.Name,
					})
				}
			}
		}

		return true
	})

	return results, nil
}

func extractCallName(ce *ast.CallExpr) string {
	switch fun := ce.Fun.(type) {
	case *ast.Ident:
		return fun.Name
	case *ast.SelectorExpr:
		return fmt.Sprintf("%s.%s", extractCallName(&ast.CallExpr{Fun: fun.X}), fun.Sel.Name)
	default:
		return fmt.Sprintf("%T", ce.Fun)
	}
}

func formatReceiver(expr ast.Expr) string {
	switch e := expr.(type) {
	case *ast.StarExpr:
		return "*" + formatReceiver(e.X)
	case *ast.Ident:
		return e.Name
	default:
		return fmt.Sprintf("%T", expr)
	}
}

// isDefinition checks if an Ident node is a definition (not a reference).
// In Go AST, definitions have Obj != nil (resolved by parser within the file).
func isDefinition(id *ast.Ident) bool {
	if id.Obj != nil {
		return true
	}
	return false
}

func formatAstResults(results []astMatch, kind string) string {
	if len(results) == 0 {
		return ""
	}
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("%d %s matches:\n\n", len(results), kind))
	for _, r := range results {
		extra := ""
		if r.Extra != "" {
			extra = " (" + r.Extra + ")"
		}
		sb.WriteString(fmt.Sprintf("%s:%d  %s %s%s\n", r.File, r.Line, r.Kind, r.Name, extra))
	}
	return sb.String()
}
