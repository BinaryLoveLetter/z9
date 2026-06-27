package app

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alaric-ai/alaric/internal/config"
)

func TestHandleGitRollback_MethodNotAllowed(t *testing.T) {
	srv := &webServer{app: &App{}}
	req := httptest.NewRequest(http.MethodGet, "/api/git/rollback", nil)
	rr := httptest.NewRecorder()
	srv.handleGitRollback(rr, req)
	if rr.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected method not allowed, got %d body=%s", rr.Code, rr.Body.String())
	}
}

func TestHandleGitRollback_NoConfig(t *testing.T) {
	srv := &webServer{app: &App{}}
	req := httptest.NewRequest(http.MethodPost, "/api/git/rollback", bytes.NewBufferString(`{"files":["a.txt"]}`))
	rr := httptest.NewRecorder()
	srv.handleGitRollback(rr, req)
	if rr.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected service unavailable, got %d body=%s", rr.Code, rr.Body.String())
	}
}

func TestHandleGitRollback_EmptyFiles(t *testing.T) {
	srv := &webServer{app: &App{Config: &config.Config{WorkingDir: t.TempDir()}}}
	req := httptest.NewRequest(http.MethodPost, "/api/git/rollback", bytes.NewBufferString(`{"files":[]}`))
	rr := httptest.NewRecorder()
	srv.handleGitRollback(rr, req)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected bad request for empty files, got %d body=%s", rr.Code, rr.Body.String())
	}
}

func TestHandleGitRollback_InvalidJSON(t *testing.T) {
	srv := &webServer{app: &App{Config: &config.Config{WorkingDir: t.TempDir()}}}
	req := httptest.NewRequest(http.MethodPost, "/api/git/rollback", bytes.NewBufferString(`not json`))
	rr := httptest.NewRecorder()
	srv.handleGitRollback(rr, req)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected bad request for invalid json, got %d body=%s", rr.Code, rr.Body.String())
	}
}

func TestHandleGitRollback_UnsafePaths(t *testing.T) {
	srv := &webServer{app: &App{Config: &config.Config{WorkingDir: t.TempDir()}}}
	for _, tc := range []struct {
		name string
		body string
	}{
		{"absolute_path", `{"files":["/etc/passwd"]}`},
		{"parent_traversal", `{"files":["../secret.txt"]}`},
		{"dot_dot_slash", `{"files":["a/../../b.txt"]}`},
		{"env_file", `{"files":[".env"]}`},
		{"secret_in_path", `{"files":["secret.txt"]}`},
		{"token_in_path", `{"files":["token.txt"]}`},
		{"password_in_path", `{"files":["config/password.txt"]}`},
		{"api_key_in_path", `{"files":["config/api_key.txt"]}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/api/git/rollback", bytes.NewBufferString(tc.body))
			rr := httptest.NewRecorder()
			srv.handleGitRollback(rr, req)
			if rr.Code != http.StatusBadRequest {
				t.Fatalf("expected bad request for unsafe path %s, got %d body=%s", tc.name, rr.Code, rr.Body.String())
			}
		})
	}
}

func TestHandleGitRollback_Success(t *testing.T) {
	skipRealGitIntegrationInShort(t)
	dir := t.TempDir()
	runWebGitTestCommand(t, dir, "init")
	runWebGitTestCommand(t, dir, "config", "user.email", "test@example.invalid")
	runWebGitTestCommand(t, dir, "config", "user.name", "Test User")

	// 创建并提交一个文件
	target := filepath.Join(dir, "tracked.txt")
	if err := os.WriteFile(target, []byte("base\n"), 0600); err != nil {
		t.Fatalf("write base: %v", err)
	}
	runWebGitTestCommand(t, dir, "add", "tracked.txt")
	runWebGitTestCommand(t, dir, "commit", "-m", "base")

	// 修改文件（制造工作区改动）
	if err := os.WriteFile(target, []byte("base\nchanged\n"), 0600); err != nil {
		t.Fatalf("modify tracked: %v", err)
	}
	// 确认文件已被修改
	got, err := os.ReadFile(target)
	if err != nil {
		t.Fatalf("read before rollback: %v", err)
	}
	if strings.TrimRight(string(got), "\r\n") != "base\nchanged" {
		t.Fatalf("before rollback: got %q, want %q", string(got), "base\nchanged\n")
	}

	// 调用 rollback handler
	srv := &webServer{app: &App{Config: &config.Config{WorkingDir: dir}}}
	body := `{"files":["tracked.txt"],"session_id":"test-session","run_id":"test-run"}`
	req := httptest.NewRequest(http.MethodPost, "/api/git/rollback", bytes.NewBufferString(body))
	rr := httptest.NewRecorder()
	srv.handleGitRollback(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("expected ok, got %d body=%s", rr.Code, rr.Body.String())
	}

	// 确认文件已回滚到 HEAD 状态
	got, err = os.ReadFile(target)
	if err != nil {
		t.Fatalf("read after rollback: %v", err)
	}
	if strings.TrimRight(string(got), "\r\n") != "base" {
		t.Fatalf("after rollback: got %q, want %q", string(got), "base\n")
	}
}

func TestHandleGitRollback_GitFailure(t *testing.T) {
	skipRealGitIntegrationInShort(t)
	// 用一个非 git 目录作为 workingDir，git restore 会失败
	dir := t.TempDir()
	srv := &webServer{app: &App{Config: &config.Config{WorkingDir: dir}}}
	body := `{"files":["nonexistent.txt"]}`
	req := httptest.NewRequest(http.MethodPost, "/api/git/rollback", bytes.NewBufferString(body))
	rr := httptest.NewRecorder()
	srv.handleGitRollback(rr, req)
	if rr.Code != http.StatusInternalServerError {
		t.Fatalf("expected internal server error for git failure, got %d body=%s", rr.Code, rr.Body.String())
	}
}
