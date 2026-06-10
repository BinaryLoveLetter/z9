package errors

import (
	"errors"
	"strings"
	"testing"
)

func TestGetCategoryFromCode(t *testing.T) {
	tests := []struct {
		code     ErrorCode
		expected ErrorCategory
	}{
		{CodeFileNotFound, CategoryFile},
		{CodePermissionDenied, CategoryPermission},
		{CodeParamRequired, CategoryParameter},
		{CodeNetworkTimeout, CategoryNetwork},
		{CodeAuthRequired, CategoryAuth},
		{CodeSystemMemory, CategorySystem},
		{CodeToolNotFound, CategoryUnknown},
		{ErrorCode("Z999"), CategoryUnknown},
	}

	for _, tc := range tests {
		got := getCategoryFromCode(tc.code)
		if got != tc.expected {
			t.Errorf("getCategoryFromCode(%q) = %q, want %q", tc.code, got, tc.expected)
		}
	}
}

func TestNewUserFriendlyError_KnownCode(t *testing.T) {
	err := NewUserFriendlyError(CodeFileNotFound, "test context", nil)
	if err.Code != CodeFileNotFound {
		t.Errorf("Code = %q, want %q", err.Code, CodeFileNotFound)
	}
	if err.Category != CategoryFile {
		t.Errorf("Category = %q, want %q", err.Category, CategoryFile)
	}
	if err.Title != "文件不存在" {
		t.Errorf("Title = %q, want %q", err.Title, "文件不存在")
	}
	if err.Context != "test context" {
		t.Errorf("Context = %q, want %q", err.Context, "test context")
	}
}

func TestNewUserFriendlyError_UnknownCode(t *testing.T) {
	err := NewUserFriendlyError(ErrorCode("Z999"), "", nil)
	if err.Title != "未知错误" {
		t.Errorf("Title = %q, want %q", err.Title, "未知错误")
	}
	if err.Category != CategoryUnknown {
		t.Errorf("Category = %q, want %q", err.Category, CategoryUnknown)
	}
}

func TestUserFriendlyError_Error(t *testing.T) {
	err := NewUserFriendlyError(CodeFileNotFound, "", nil)
	if err.Error() != err.Message {
		t.Errorf("Error() = %q, want %q", err.Error(), err.Message)
	}
}

func TestFormatError_WithContext(t *testing.T) {
	err := NewUserFriendlyError(CodeFileNotFound, "file.txt", nil)
	formatted := FormatError(err)
	if !strings.Contains(formatted, "上下文: file.txt") {
		t.Errorf("格式化输出应包含上下文，实际: %q", formatted)
	}
}

func TestFormatError_WithoutContext(t *testing.T) {
	err := NewUserFriendlyError(CodeFileNotFound, "", nil)
	formatted := FormatError(err)
	if strings.Contains(formatted, "上下文:") {
		t.Errorf("无上下文时不应包含上下文行，实际: %q", formatted)
	}
}

func TestFormatErrorJSON(t *testing.T) {
	err := NewUserFriendlyError(CodeFileNotFound, "ctx", nil)
	json := FormatErrorJSON(err)
	if !strings.Contains(json, `"code": "F001"`) {
		t.Errorf("JSON 输出应包含 code，实际: %q", json)
	}
	if !strings.Contains(json, `"category": "file"`) {
		t.Errorf("JSON 输出应包含 category，实际: %q", json)
	}
}

func TestClassifyError_Nil(t *testing.T) {
	if code := ClassifyError(nil); code != "" {
		t.Errorf("ClassifyError(nil) = %q, want empty", code)
	}
}

func TestClassifyError_AllBranches(t *testing.T) {
	tests := []struct {
		msg      string
		expected ErrorCode
	}{
		{"no such file or directory", CodeFileNotFound},
		{"config not found", CodeFileNotFound},
		{"permission denied", CodeFilePermission},
		{"file already exists", CodeFileExists},
		{"connection timeout", CodeNetworkTimeout},
		{"connection refused", CodeNetworkRefused},
		{"invalid argument", CodeParamInvalid},
		{"param is required", CodeParamRequired},
		{"unauthorized access", CodeAuthInvalid},
		{"401 unauthorized", CodeAuthInvalid},
		{"forbidden", CodeAuthPermission},
		{"403 forbidden", CodeAuthPermission},
		{"something unexpected", CodeToolExecution},
	}

	for _, tc := range tests {
		got := ClassifyError(errors.New(tc.msg))
		if got != tc.expected {
			t.Errorf("ClassifyError(%q) = %q, want %q", tc.msg, got, tc.expected)
		}
	}
}

func TestWrapError_Nil(t *testing.T) {
	if err := WrapError(nil, "ctx"); err != nil {
		t.Errorf("WrapError(nil, ctx) = %v, want nil", err)
	}
}

func TestWrapError_NonNil(t *testing.T) {
	original := errors.New("permission denied")
	wrapped := WrapError(original, "saving file")
	if wrapped.Code != CodeFilePermission {
		t.Errorf("WrapError code = %q, want %q", wrapped.Code, CodeFilePermission)
	}
	if wrapped.OriginalErr != original {
		t.Error("WrapError 应保留原始错误")
	}
	if wrapped.Context != "saving file" {
		t.Errorf("Context = %q, want %q", wrapped.Context, "saving file")
	}
}

func TestErrorMessages_Completeness(t *testing.T) {
	codes := []ErrorCode{
		CodeFileNotFound, CodeFileExists, CodeFilePermission, CodeFileReadError,
		CodeFileWriteError, CodeFileDeleteError, CodeDirNotFound, CodeDirNotEmpty,
		CodePathTraversal, CodePermissionDenied, CodePermissionTimeout, CodePermissionCancel,
		CodeParamRequired, CodeParamInvalid, CodeParamType, CodeParamRange,
		CodeNetworkTimeout, CodeNetworkRefused, CodeNetworkDNS, CodeNetworkProxy,
		CodeAuthRequired, CodeAuthInvalid, CodeAuthExpired, CodeAuthPermission,
		CodeSystemMemory, CodeSystemDisk, CodeSystemCPU, CodeSystemProcess,
		CodeToolNotFound, CodeToolExecution, CodeToolTimeout, CodeToolCancel,
	}

	for _, code := range codes {
		info, ok := ErrorMessages[code]
		if !ok {
			t.Errorf("ErrorMessages 缺少 code %q", code)
			continue
		}
		if info.Title == "" {
			t.Errorf("code %q 的 Title 为空", code)
		}
		if info.Message == "" {
			t.Errorf("code %q 的 Message 为空", code)
		}
		if info.Suggestion == "" {
			t.Errorf("code %q 的 Suggestion 为空", code)
		}
	}
}

func TestErrorCategoryNames_Completeness(t *testing.T) {
	categories := []ErrorCategory{
		CategoryFile, CategoryPermission, CategoryParameter, CategoryNetwork,
		CategoryTimeout, CategoryAuth, CategorySystem, CategoryUnknown,
	}

	for _, cat := range categories {
		name, ok := ErrorCategoryNames[cat]
		if !ok {
			t.Errorf("ErrorCategoryNames 缺少 category %q", cat)
			continue
		}
		if name == "" {
			t.Errorf("category %q 的名称为空", cat)
		}
	}
}
