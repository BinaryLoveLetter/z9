package app

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"

	"github.com/alaric-ai/alaric/internal/safego"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		origin := r.Header.Get("Origin")
		if origin == "" {
			return false
		}
		parsed, err := url.Parse(origin)
		if err != nil {
			return false
		}
		scheme := strings.ToLower(parsed.Scheme)
		if scheme != "http" && scheme != "https" {
			return false
		}
		host := strings.ToLower(parsed.Hostname())
		return host == "localhost" || host == "127.0.0.1" || host == "::1"
	},
}

// WebSocket 终端超时常量
const (
	wsReadDeadline  = 60 * time.Second // 读超时，比 ping 间隔长，pong 会刷新
	wsWriteDeadline = 10 * time.Second // 写超时
	wsPingInterval  = 30 * time.Second // ping 间隔
)

// handleTerminal provides a WebSocket-based terminal connected to a shell.
func (s *webServer) handleTerminal(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		webJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if !terminalRequestAuthorized(s.authSessionStore, r) {
		webJSONError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		slog.Error("web.terminal.upgrade_failed",
			"trace_id", webTraceID(r.Context()),
			"error", err,
		)
		return
	}
	defer func() { _ = conn.Close() }()
	conn.SetReadLimit(1 << 20)
	// 设置初始读超时和 pong handler，pong 会刷新读超时
	_ = conn.SetReadDeadline(time.Now().Add(wsReadDeadline))
	conn.SetPongHandler(func(string) error {
		return conn.SetReadDeadline(time.Now().Add(wsReadDeadline))
	})

	var cmd *exec.Cmd
	if isWindowsShell() {
		cmd = exec.Command("powershell.exe", "-NoLogo", "-NoExit")
	} else {
		cmd = exec.Command("bash", "-i")
	}
	cmd.Dir = s.terminalWorkingDir()

	stdin, err := cmd.StdinPipe()
	if err != nil {
		slog.Error("web.terminal.stdin_pipe_failed", "error", err)
		_ = conn.WriteMessage(websocket.TextMessage, []byte("Terminal stdin pipe failed\r\n"))
		return
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		slog.Error("web.terminal.stdout_pipe_failed", "error", err)
		_ = conn.WriteMessage(websocket.TextMessage, []byte("Terminal stdout pipe failed\r\n"))
		return
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		slog.Error("web.terminal.stderr_pipe_failed", "error", err)
		_ = conn.WriteMessage(websocket.TextMessage, []byte("Terminal stderr pipe failed\r\n"))
		return
	}

	if err := cmd.Start(); err != nil {
		slog.Error("web.terminal.start_failed",
			"trace_id", webTraceID(r.Context()),
			"workdir", cmd.Dir,
			"error", err,
		)
		_ = conn.WriteMessage(websocket.TextMessage, []byte("Terminal start failed: "+webFriendlyError(err)+"\r\n"))
		return
	}

	// Single writer with mutex — Gorilla WebSocket is not concurrent-safe
	wr := &wsWriter{conn: conn}

	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()

	// ping ticker 定期发送 ping，检测半开连接
	safego.Go("terminal.ping_pump", func() {
		ticker := time.NewTicker(wsPingInterval)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				wr.mu.Lock()
				err := conn.WriteControl(websocket.PingMessage, nil, time.Now().Add(wsWriteDeadline))
				wr.mu.Unlock()
				if err != nil {
					return
				}
			case <-ctx.Done():
				return
			}
		}
	})

	safego.Go("terminal.stdin_pump", func() {
		defer func() { _ = cmd.Process.Kill() }()
		for {
			_, msg, err := conn.ReadMessage()
			if err != nil {
				return
			}
			// 收到消息后刷新读超时
			_ = conn.SetReadDeadline(time.Now().Add(wsReadDeadline))
			if _, err := stdin.Write(msg); err != nil {
				return
			}
		}
	})

	safego.Go("terminal.stdout_pump", func() { _, _ = io.Copy(wr, stdout) })
	safego.Go("terminal.stderr_pump", func() { _, _ = io.Copy(wr, stderr) })

	_ = cmd.Wait()
}

func (s *webServer) terminalWorkingDir() string {
	if workingDir, ok := s.configuredWorkingDir(); ok {
		return workingDir
	}
	return ""
}

func terminalRequestAuthorized(store *webAuthSessionStore, r *http.Request) bool {
	token := apiToken()
	if token == "" {
		return isLocalhost(r)
	}
	if requestHasAuthCookie(store, r, token) {
		return true
	}
	return false
}

type wsWriter struct {
	mu   sync.Mutex
	conn *websocket.Conn
}

func (w *wsWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if err := w.conn.SetWriteDeadline(time.Now().Add(wsWriteDeadline)); err != nil {
		return 0, err
	}
	if err := w.conn.WriteMessage(websocket.TextMessage, p); err != nil {
		return 0, err
	}
	return len(p), nil
}

func isWindowsShell() bool {
	return os.PathSeparator == '\\'
}
