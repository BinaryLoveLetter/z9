package app

import (
	"embed"
	"io"
	"io/fs"
	"net/http"
	"os"
	"strings"
)

//go:embed dist/*
var embeddedFrontend embed.FS

// frontendFS returns the embedded frontend filesystem, or os.DirFS
// pointing to the dist directory in development mode.
func frontendFS() fs.FS {
	if _, err := os.Stat("frontend/dist"); err == nil {
		return os.DirFS("frontend/dist")
	}
	// Strip "dist/" prefix from embedded paths so fs.Open("/index.html") works.
	sub, err := fs.Sub(embeddedFrontend, "dist")
	if err != nil {
		return embeddedFrontend
	}
	return sub
}

var frontendFSProvider = frontendFS

func (s *webServer) handleIndex(w http.ResponseWriter, r *http.Request) {
	// Serve SPA: try embedded/development frontend first, fall back to inline chatPage.
	fs := frontendFSProvider()
	path := strings.TrimPrefix(r.URL.Path, "/")
	if path == "" || path == "/" {
		path = "index.html"
	}
	f, err := fs.Open(path)
	if err == nil {
		defer f.Close()
		w.Header().Set("Content-Type", webContentType(path))
		w.Header().Set("Cache-Control", "public, max-age=3600")
		io.Copy(w, f)
		return
	}
	if !strings.HasPrefix(r.URL.Path, "/api/") {
		f, err := fs.Open("index.html")
		if err == nil {
			defer f.Close()
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			io.Copy(w, f)
			return
		}
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self' 'unsafe-inline' https://cdn.jsdelivr.net; style-src 'self' 'unsafe-inline' https://cdn.jsdelivr.net; worker-src 'self' blob: https://cdn.jsdelivr.net; connect-src 'self' https://cdn.jsdelivr.net")
	io.WriteString(w, chatPage)
}

func webContentType(path string) string {
	switch {
	case strings.HasSuffix(path, ".html"):
		return "text/html; charset=utf-8"
	case strings.HasSuffix(path, ".js"):
		return "application/javascript"
	case strings.HasSuffix(path, ".css"):
		return "text/css"
	case strings.HasSuffix(path, ".svg"):
		return "image/svg+xml"
	case strings.HasSuffix(path, ".png"):
		return "image/png"
	case strings.HasSuffix(path, ".ico"):
		return "image/x-icon"
	default:
		return "application/octet-stream"
	}
}
