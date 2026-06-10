package app

import (
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"strings"
	"sync"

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

	var cmd *exec.Cmd
	if isWindowsShell() {
		cmd = exec.Command("powershell.exe", "-NoLogo", "-NoExit")
	} else {
		cmd = exec.Command("bash", "-i")
	}
	cmd.Dir = s.app.Config.WorkingDir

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

	safego.Go("terminal.stdin_pump", func() {
		defer func() { _ = cmd.Process.Kill() }()
		for {
			_, msg, err := conn.ReadMessage()
			if err != nil {
				return
			}
			if _, err := stdin.Write(msg); err != nil {
				return
			}
		}
	})

	// Single writer with mutex — Gorilla WebSocket is not concurrent-safe
	wr := &wsWriter{conn: conn}
	safego.Go("terminal.stdout_pump", func() { _, _ = io.Copy(wr, stdout) })
	safego.Go("terminal.stderr_pump", func() { _, _ = io.Copy(wr, stderr) })

	_ = cmd.Wait()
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
	err := w.conn.WriteMessage(websocket.TextMessage, p)
	w.mu.Unlock()
	if err != nil {
		return 0, err
	}
	return len(p), nil
}

func isWindowsShell() bool {
	return os.PathSeparator == '\\'
}
