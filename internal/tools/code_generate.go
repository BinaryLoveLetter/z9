package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/alaric-ai/alaric/internal/schema"
	"github.com/alaric-ai/alaric/internal/types"
)

// ============================================================================
// 代码生成工具
// ============================================================================

// CodeGenerateTool 代码生成工具
type CodeGenerateTool struct {
	BaseTool
	workingDir string
}

func NewCodeGenerateTool(workingDir string) *CodeGenerateTool {
	return &CodeGenerateTool{
		BaseTool: NewBaseTool("code_generate", GetToolDescription("code_generate"), false, false, []schema.Field{
			{Name: "description", Type: schema.TypeString, Description: "代码描述", Required: true},
			{Name: "language", Type: schema.TypeString, Description: "编程语言", Required: true},
			{Name: "type", Type: schema.TypeString, Description: "代码类型：function, class, module, test"},
			{Name: "file_path", Type: schema.TypeString, Description: "目标文件路径（可选）"},
			{Name: "context", Type: schema.TypeString, Description: "上下文信息（可选）"},
		}),
		workingDir: workingDir,
	}
}

func (t *CodeGenerateTool) Execute(ctx context.Context, input map[string]any, toolCtx types.ToolContext) (types.ToolResult, error) {
	description := getString(input, "description")
	language := getString(input, "language")

	if description == "" || language == "" {
		return types.ToolResult{Error: "description and language are required", IsError: true}, nil
	}

	codeType := getString(input, "type")
	filePath := getString(input, "file_path")
	contextStr := getString(input, "context")
	safeDescription := redactCommandOutput(description)

	// 生成代码
	code := generateCode(safeDescription, language, codeType, contextStr)

	// 如果指定了文件路径，写入文件
	if filePath != "" {
		if result, denied := denySensitiveFileMutationTargets(filePath); denied {
			return result, nil
		}
		fullPath, err := resolveSafePath(t.workingDir, filePath)
		if err != nil {
			return types.ToolResult{Error: redactCommandOutput(err.Error()), IsError: true}, nil
		}
		dir := filepath.Dir(fullPath)
		if err := os.MkdirAll(dir, 0755); err != nil {
			return types.ToolResult{Error: redactedToolMessage("failed to create directory: %v", err), IsError: true}, nil
		}
		if err := os.WriteFile(fullPath, []byte(code), 0644); err != nil {
			return types.ToolResult{Error: redactedToolMessage("failed to write file: %v", err), IsError: true}, nil
		}
	}

	// 构建结果
	result := map[string]any{
		"description": safeDescription,
		"language":    language,
		"type":        codeType,
		"code":        code,
		"file_path":   redactCommandOutput(filePath),
	}

	resultJSON, _ := json.MarshalIndent(result, "", "  ")
	return types.ToolResult{
		Content: string(resultJSON),
	}, nil
}

func (t *CodeGenerateTool) CheckPermissions(input map[string]any, ctx types.ToolContext) types.PermissionDecision {
	filePath := getString(input, "file_path")
	if filePath == "" {
		return types.PermissionDecision{Behavior: "allow", Reason: "no file output requested"}
	}
	return checkFileMutationPermissions("code_generate", []string{filePath}, ctx)
}

// generateCode 生成代码
func generateCode(description string, language string, codeType string, context string) string {
	var sb strings.Builder

	switch language {
	case "go":
		sb.WriteString(generateGoCode(description, codeType, context))
	case "javascript", "typescript":
		sb.WriteString(generateJSCode(description, codeType, context))
	case "python":
		sb.WriteString(generatePythonCode(description, codeType, context))
	default:
		sb.WriteString(fmt.Sprintf("// Generated code for: %s\n// Language: %s\n// TODO: Implement", description, language))
	}

	return sb.String()
}

// generateGoCode 生成 Go 代码
func generateGoCode(description string, codeType string, context string) string {
	var sb strings.Builder

	switch codeType {
	case "function":
		sb.WriteString("package main\n\n")
		sb.WriteString(fmt.Sprintf("// %s\n", description))
		sb.WriteString("func generatedFunction() {\n")
		sb.WriteString("\t// TODO: Implement\n")
		sb.WriteString("}\n")
	case "class", "struct":
		sb.WriteString("package main\n\n")
		sb.WriteString(fmt.Sprintf("// %s\n", description))
		sb.WriteString("type GeneratedStruct struct {\n")
		sb.WriteString("\t// TODO: Add fields\n")
		sb.WriteString("}\n")
	case "test":
		sb.WriteString("package main\n\n")
		sb.WriteString("import \"testing\"\n\n")
		sb.WriteString("func TestGenerated(t *testing.T) {\n")
		sb.WriteString("\t// TODO: Add test cases\n")
		sb.WriteString("}\n")
	default:
		sb.WriteString("package main\n\n")
		sb.WriteString(fmt.Sprintf("// %s\n", description))
		sb.WriteString("// TODO: Implement\n")
	}

	return sb.String()
}

// generateJSCode 生成 JavaScript/TypeScript 代码
func generateJSCode(description string, codeType string, context string) string {
	var sb strings.Builder

	switch codeType {
	case "function":
		sb.WriteString(fmt.Sprintf("// %s\n", description))
		sb.WriteString("function generatedFunction() {\n")
		sb.WriteString("  // TODO: Implement\n")
		sb.WriteString("}\n")
		sb.WriteString("\nexport { generatedFunction };\n")
	case "class":
		sb.WriteString(fmt.Sprintf("// %s\n", description))
		sb.WriteString("class GeneratedClass {\n")
		sb.WriteString("  constructor() {\n")
		sb.WriteString("    // TODO: Initialize\n")
		sb.WriteString("  }\n")
		sb.WriteString("}\n")
		sb.WriteString("\nexport { GeneratedClass };\n")
	case "test":
		sb.WriteString("describe('Generated Test Suite', () => {\n")
		sb.WriteString(fmt.Sprintf("  test('%s', () => {\n", description))
		sb.WriteString("    // TODO: Add test cases\n")
		sb.WriteString("  });\n")
		sb.WriteString("});\n")
	default:
		sb.WriteString(fmt.Sprintf("// %s\n", description))
		sb.WriteString("// TODO: Implement\n")
	}

	return sb.String()
}

// generatePythonCode 生成 Python 代码
func generatePythonCode(description string, codeType string, context string) string {
	var sb strings.Builder

	switch codeType {
	case "function":
		sb.WriteString(fmt.Sprintf("# %s\n", description))
		sb.WriteString("def generated_function():\n")
		sb.WriteString("    # TODO: Implement\n")
		sb.WriteString("    pass\n")
	case "class":
		sb.WriteString(fmt.Sprintf("# %s\n", description))
		sb.WriteString("class GeneratedClass:\n")
		sb.WriteString("    def __init__(self):\n")
		sb.WriteString("        # TODO: Initialize\n")
		sb.WriteString("        pass\n")
	case "test":
		sb.WriteString("import unittest\n\n")
		sb.WriteString("class TestGenerated(unittest.TestCase):\n")
		sb.WriteString("    def test_generated(self):\n")
		sb.WriteString("        # TODO: Add test cases\n")
		sb.WriteString("        pass\n")
	default:
		sb.WriteString(fmt.Sprintf("# %s\n", description))
		sb.WriteString("# TODO: Implement\n")
	}

	return sb.String()
}
