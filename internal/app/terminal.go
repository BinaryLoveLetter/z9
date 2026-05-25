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

const terminalAuthProtocolPrefix = "alaric-token."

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
	if !terminalRequestAuthorized(r) {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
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
	defer conn.Close()

	var cmd *exec.Cmd
	if isWindowsShell() {
		cmd = exec.Command("powershell.exe", "-NoLogo", "-NoExit")
	} else {
		cmd = exec.Command("bash", "-i")
	}
	cmd.Dir = s.app.Config.WorkingDir

	stdin, _ := cmd.StdinPipe()
	stdout, _ := cmd.StdoutPipe()
	stderr, _ := cmd.StderrPipe()

	if err := cmd.Start(); err != nil {
		slog.Error("web.terminal.start_failed",
			"trace_id", webTraceID(r.Context()),
			"workdir", cmd.Dir,
			"error", err,
		)
		conn.WriteMessage(websocket.TextMessage, []byte("Terminal start failed: "+err.Error()+"\r\n"))
		return
	}

	safego.Go("terminal.stdin_pump", func() {
		defer cmd.Process.Kill()
		for {
			_, msg, err := conn.ReadMessage()
			if err != nil {
				return
			}
			stdin.Write(msg)
		}
	})

	// Single writer with mutex — Gorilla WebSocket is not concurrent-safe
	wr := &wsWriter{conn: conn}
	safego.Go("terminal.stdout_pump", func() { _, _ = io.Copy(wr, stdout) })
	safego.Go("terminal.stderr_pump", func() { _, _ = io.Copy(wr, stderr) })

	cmd.Wait()
}

func terminalRequestAuthorized(r *http.Request) bool {
	token := apiToken()
	if token == "" {
		return isLocalhost(r)
	}
	if r.Header.Get("Authorization") == "Bearer "+token {
		return true
	}
	for _, protocol := range websocket.Subprotocols(r) {
		if !strings.HasPrefix(protocol, terminalAuthProtocolPrefix) {
			continue
		}
		encoded := strings.TrimPrefix(protocol, terminalAuthProtocolPrefix)
		decoded, err := url.QueryUnescape(encoded)
		if err == nil && decoded == token {
			return true
		}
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
