package schema

import (
	"testing"
)

func TestValidate_RequiredFields(t *testing.T) {
	fields := []Field{
		{Name: "command", Type: TypeString, Required: true},
		{Name: "description", Type: TypeString, Required: false},
	}

	err := Validate(fields, map[string]any{})
	if err == nil {
		t.Fatal("期待必填字段错误，但验证通过了")
	}
	verr, ok := err.(*ValidationError)
	if !ok {
		t.Fatalf("期待 ValidationError，得到 %T", err)
	}
	if len(verr.Errors) != 1 {
		t.Fatalf("期待 1 个错误，得到 %d: %v", len(verr.Errors), verr.Errors)
	}
}

func TestValidate_OptionalFields(t *testing.T) {
	fields := []Field{
		{Name: "command", Type: TypeString, Required: true},
		{Name: "timeout", Type: TypeNumber, Required: false, Default: 30000.0},
	}

	err := Validate(fields, map[string]any{"command": "ls"})
	if err != nil {
		t.Fatalf("期待验证通过，但失败: %v", err)
	}
}

func TestValidate_TypeCheck_String(t *testing.T) {
	fields := []Field{{Name: "name", Type: TypeString, Required: true}}

	err := Validate(fields, map[string]any{"name": 123})
	if err == nil {
		t.Fatal("期待类型错误")
	}

	err = Validate(fields, map[string]any{"name": "valid"})
	if err != nil {
		t.Fatalf("期待验证通过: %v", err)
	}
}

func TestValidate_TypeCheck_Number(t *testing.T) {
	fields := []Field{{Name: "count", Type: TypeNumber, Required: true}}

	err := Validate(fields, map[string]any{"count": "not_a_number"})
	if err == nil {
		t.Fatal("期待类型错误")
	}

	err = Validate(fields, map[string]any{"count": 42})
	if err != nil {
		t.Fatalf("期待验证通过: %v", err)
	}

	err = Validate(fields, map[string]any{"count": 42.5})
	if err != nil {
		t.Fatalf("期待验证通过: %v", err)
	}
}

func TestValidate_SemanticNumber(t *testing.T) {
	fields := []Field{{Name: "timeout", Type: TypeNumber, Required: true}}

	err := Validate(fields, map[string]any{"timeout": "30s"})
	if err != nil {
		t.Fatalf("语义化数字 '30s' 应通过验证: %v", err)
	}

	err = Validate(fields, map[string]any{"timeout": "5m"})
	if err != nil {
		t.Fatalf("语义化数字 '5m' 应通过验证: %v", err)
	}

	err = Validate(fields, map[string]any{"timeout": "1h"})
	if err != nil {
		t.Fatalf("语义化数字 '1h' 应通过验证: %v", err)
	}

	err = Validate(fields, map[string]any{"timeout": "abc"})
	if err == nil {
		t.Fatal("'abc' 不是有效数字，应失败")
	}
}

func TestValidate_TypeCheck_Boolean(t *testing.T) {
	fields := []Field{{Name: "enabled", Type: TypeBoolean, Required: true}}

	err := Validate(fields, map[string]any{"enabled": true})
	if err != nil {
		t.Fatalf("true 应通过: %v", err)
	}

	err = Validate(fields, map[string]any{"enabled": false})
	if err != nil {
		t.Fatalf("false 应通过: %v", err)
	}

	err = Validate(fields, map[string]any{"enabled": "true"})
	if err != nil {
		t.Fatalf("字符串 'true' 应通过: %v", err)
	}

	err = Validate(fields, map[string]any{"enabled": "TRUE"})
	if err != nil {
		t.Fatalf("字符串 'TRUE' 应通过: %v", err)
	}

	err = Validate(fields, map[string]any{"enabled": 123})
	if err == nil {
		t.Fatal("数字不是有效布尔值，应失败")
	}
}

func TestValidate_Enum(t *testing.T) {
	fields := []Field{
		{Name: "role", Type: TypeString, Required: true, Enum: []string{"admin", "user", "guest"}},
	}

	err := Validate(fields, map[string]any{"role": "admin"})
	if err != nil {
		t.Fatalf("admin 应在枚举中: %v", err)
	}

	err = Validate(fields, map[string]any{"role": "superadmin"})
	if err == nil {
		t.Fatal("superadmin 不在枚举中，应失败")
	}
}

func TestValidate_Range(t *testing.T) {
	min := 0.0
	max := 100.0
	fields := []Field{
		{Name: "score", Type: TypeNumber, Required: true, Minimum: &min, Maximum: &max},
	}

	err := Validate(fields, map[string]any{"score": 50.0})
	if err != nil {
		t.Fatalf("50 在范围内: %v", err)
	}

	err = Validate(fields, map[string]any{"score": -1.0})
	if err == nil {
		t.Fatal("-1 低于最小值，应失败")
	}

	err = Validate(fields, map[string]any{"score": 101.0})
	if err == nil {
		t.Fatal("101 超出最大值，应失败")
	}
}

func TestValidate_MultipleErrors(t *testing.T) {
	min := 0.0
	fields := []Field{
		{Name: "name", Type: TypeString, Required: true},
		{Name: "age", Type: TypeNumber, Required: true, Minimum: &min},
	}

	err := Validate(fields, map[string]any{})
	if err == nil {
		t.Fatal("期待多个错误")
	}
	verr := err.(*ValidationError)
	if len(verr.Errors) < 2 {
		t.Fatalf("期待至少 2 个错误，得到 %d: %v", len(verr.Errors), verr.Errors)
	}
}

func TestValidate_BashToolSchema(t *testing.T) {
	err := Validate(BashToolSchema, map[string]any{
		"command":     "ls -la",
		"description": "列出文件",
	})
	if err != nil {
		t.Fatalf("Bash 工具 schema 应通过: %v", err)
	}

	err = Validate(BashToolSchema, map[string]any{})
	if err == nil {
		t.Fatal("缺少 command 应失败")
	}
}

func TestValidate_ReadToolSchema(t *testing.T) {
	err := Validate(ReadToolSchema, map[string]any{
		"file_path": "/tmp/test.txt",
		"offset":    10.0,
		"limit":     50.0,
	})
	if err != nil {
		t.Fatalf("Read 工具 schema 应通过: %v", err)
	}
}

func TestValidate_WriteToolSchema(t *testing.T) {
	err := Validate(WriteToolSchema, map[string]any{
		"file_path": "/tmp/out.txt",
		"content":   "hello",
	})
	if err != nil {
		t.Fatalf("Write 工具 schema 应通过: %v", err)
	}

	err = Validate(WriteToolSchema, map[string]any{"file_path": "/tmp/out.txt"})
	if err == nil {
		t.Fatal("缺少 content 应失败")
	}
}

func TestValidate_EditToolSchema(t *testing.T) {
	err := Validate(EditToolSchema, map[string]any{
		"file_path":  "/tmp/test.go",
		"old_string": "foo",
		"new_string": "bar",
	})
	if err != nil {
		t.Fatalf("Edit 工具 schema 应通过: %v", err)
	}
}

func TestValidate_StringLengthBounds(t *testing.T) {
	min := 3.0
	max := 10.0
	fields := []Field{
		{Name: "text", Type: TypeString, Required: true, Minimum: &min, Maximum: &max},
	}

	err := Validate(fields, map[string]any{"text": "ab"})
	if err == nil {
		t.Fatal("字符串太短应失败")
	}

	err = Validate(fields, map[string]any{"text": "abcdefghijk"})
	if err == nil {
		t.Fatal("字符串太长应失败")
	}

	err = Validate(fields, map[string]any{"text": "valid"})
	if err != nil {
		t.Fatalf("valid 长度合适: %v", err)
	}
}

func TestParseSemanticNumber(t *testing.T) {
	tests := []struct {
		input    string
		expected float64
	}{
		{"100", 100}, {"0", 0}, {"30s", 30}, {"5m", 300}, {"1h", 3600},
		{"100ms", 0.1},
	}
	for _, tc := range tests {
		got, err := parseSemanticNumber(tc.input)
		if err != nil {
			t.Errorf("parseSemanticNumber(%q) 出错: %v", tc.input, err)
			continue
		}
		if got != tc.expected {
			t.Errorf("parseSemanticNumber(%q) = %v, 期待 %v", tc.input, got, tc.expected)
		}
	}
}
