package app

import (
	"strings"
	"testing"
)

// mockFileChecker 是 FileChecker 接口的 mock 实现
type mockFileChecker struct{}

func (m *mockFileChecker) IsSensitivePath(path string) bool {
	return strings.Contains(path, "/etc/") || strings.Contains(path, "/root/")
}

func TestCheckSensitivePaths_NilFileChecker(t *testing.T) {
	r := &ToolRuntime{FileChecker: nil}
	input := map[string]any{"path": "/etc/passwd"}
	got := r.checkSensitivePaths(input)
	if got != "" {
		t.Fatalf("FileChecker 为 nil 时应返回空字符串，got=%q", got)
	}
}

func TestCheckSensitivePaths_SensitivePath(t *testing.T) {
	r := &ToolRuntime{FileChecker: &mockFileChecker{}}
	input := map[string]any{"path": "/etc/passwd"}
	got := r.checkSensitivePaths(input)
	if got != "/etc/passwd" {
		t.Fatalf("input[\"path\"] 为敏感路径时应返回该路径，got=%q", got)
	}
}

func TestCheckSensitivePaths_SensitiveFilePath(t *testing.T) {
	r := &ToolRuntime{FileChecker: &mockFileChecker{}}
	input := map[string]any{"file_path": "/etc/shadow"}
	got := r.checkSensitivePaths(input)
	if got != "/etc/shadow" {
		t.Fatalf("input[\"file_path\"] 为敏感路径时应返回该路径，got=%q", got)
	}
}

func TestCheckSensitivePaths_SensitiveSource(t *testing.T) {
	r := &ToolRuntime{FileChecker: &mockFileChecker{}}
	input := map[string]any{"source": "/root/.ssh/id_rsa"}
	got := r.checkSensitivePaths(input)
	if got != "/root/.ssh/id_rsa" {
		t.Fatalf("input[\"source\"] 为敏感路径时应返回该路径，got=%q", got)
	}
}

func TestCheckSensitivePaths_SensitiveDestination(t *testing.T) {
	r := &ToolRuntime{FileChecker: &mockFileChecker{}}
	input := map[string]any{"destination": "/root/.bashrc"}
	got := r.checkSensitivePaths(input)
	if got != "/root/.bashrc" {
		t.Fatalf("input[\"destination\"] 为敏感路径时应返回该路径，got=%q", got)
	}
}

func TestCheckSensitivePaths_SensitiveFilesArray(t *testing.T) {
	r := &ToolRuntime{FileChecker: &mockFileChecker{}}
	input := map[string]any{
		"files": []any{"/home/user/code.txt", "/etc/hosts"},
	}
	got := r.checkSensitivePaths(input)
	if got != "/etc/hosts" {
		t.Fatalf("input[\"files\"] 包含敏感路径时应返回该路径，got=%q", got)
	}
}

func TestCheckSensitivePaths_NonSensitivePath(t *testing.T) {
	r := &ToolRuntime{FileChecker: &mockFileChecker{}}
	input := map[string]any{
		"path":        "/home/user/project/main.go",
		"file_path":   "/tmp/build.log",
		"source":      "/var/log/app.log",
		"destination": "/home/user/output",
	}
	got := r.checkSensitivePaths(input)
	if got != "" {
		t.Fatalf("所有路径都不是敏感路径时应返回空字符串，got=%q", got)
	}
}

func TestCheckSensitivePaths_EmptyInput(t *testing.T) {
	r := &ToolRuntime{FileChecker: &mockFileChecker{}}
	input := map[string]any{}
	got := r.checkSensitivePaths(input)
	if got != "" {
		t.Fatalf("input 为空 map 时应返回空字符串，got=%q", got)
	}
}

func TestCheckSensitivePaths_NonStringFilesElement(t *testing.T) {
	r := &ToolRuntime{FileChecker: &mockFileChecker{}}
	input := map[string]any{
		"files": []any{123, true, nil, "/home/user/safe.txt"},
	}
	got := r.checkSensitivePaths(input)
	if got != "" {
		t.Fatalf("input[\"files\"] 包含非字符串元素时应安全跳过，got=%q", got)
	}
}

func TestCheckSensitivePaths_FirstSensitiveWins(t *testing.T) {
	r := &ToolRuntime{FileChecker: &mockFileChecker{}}
	input := map[string]any{
		"path":        "/etc/fstab",
		"destination": "/root/.ssh/authorized_keys",
	}
	got := r.checkSensitivePaths(input)
	// pathKeys 顺序为 ["path", "file_path", "source", "destination", "files"]
	// "path" 先于 "destination" 被检查，应返回 "path" 对应的敏感路径
	if got != "/etc/fstab" {
		t.Fatalf("多个敏感路径时应返回第一个匹配，got=%q", got)
	}
}
