package app

import (
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"sync"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		// Only allow localhost / 127.0.0.1 origins
		origin := strings.ToLower(r.Header.Get("Origin"))
		if origin == "" {
			return true // same-origin requests have no Origin header
		}
		return strings.HasPrefix(origin, "http://localhost") ||
			strings.HasPrefix(origin, "http://127.0.0.1") ||
			strings.HasPrefix(origin, "http://[::1]")
	},
}

// handleTerminal provides a WebSocket-based terminal connected to a shell.
func (s *webServer) handleTerminal(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("[terminal] upgrade: %v", err)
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
		log.Printf("[terminal] start: %v", err)
		conn.WriteMessage(websocket.TextMessage, []byte("Terminal start failed: "+err.Error()+"\r\n"))
		return
	}

	go func() {
		defer cmd.Process.Kill()
		for {
			_, msg, err := conn.ReadMessage()
			if err != nil {
				return
			}
			stdin.Write(msg)
		}
	}()

	// Single writer with mutex — Gorilla WebSocket is not concurrent-safe
	wr := &wsWriter{conn: conn}
	go io.Copy(wr, stdout)
	go io.Copy(wr, stderr)

	cmd.Wait()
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
