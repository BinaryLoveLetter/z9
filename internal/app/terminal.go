package app

import (
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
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
	// Use bash on Unix, cmd on Windows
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
		// Read from WebSocket → write to shell stdin
		for {
			_, msg, err := conn.ReadMessage()
			if err != nil {
				return
			}
			stdin.Write(msg)
		}
	}()

	// Copy shell stdout/stderr → WebSocket
	go io.Copy(&wsWriter{conn}, stdout)
	go io.Copy(&wsWriter{conn}, stderr)

	cmd.Wait()
}

type wsWriter struct {
	conn *websocket.Conn
}

func (w *wsWriter) Write(p []byte) (int, error) {
	err := w.conn.WriteMessage(websocket.TextMessage, p)
	if err != nil {
		return 0, err
	}
	return len(p), nil
}

func isWindowsShell() bool {
	return os.PathSeparator == '\\'
}
