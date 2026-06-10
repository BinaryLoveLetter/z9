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

// frontendFSDefault returns the embedded frontend filesystem, or os.DirFS
// pointing to the dist directory in development mode.
func frontendFSDefault() fs.FS {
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

func (s *webServer) handleIndex(w http.ResponseWriter, r *http.Request) {
	// Serve SPA: try embedded/development frontend first, fall back to a static safe page.
	frontendFS := s.frontendFS
	if frontendFS == nil {
		frontendFS = frontendFSDefault
	}
	fs := frontendFS()
	path := strings.TrimPrefix(r.URL.Path, "/")
	if path == "" || path == "/" {
		path = "index.html"
	}
	if path == "fallback.css" {
		w.Header().Set("Content-Type", "text/css; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		_, _ = io.WriteString(w, secureChatPageFallbackCSS)
		return
	}
	f, err := fs.Open(path)
	if err == nil {
		defer func() { _ = f.Close() }()
		w.Header().Set("Content-Type", webContentType(path))
		w.Header().Set("Cache-Control", "public, max-age=3600")
		_, _ = io.Copy(w, f)
		return
	}
	if !strings.HasPrefix(r.URL.Path, "/api/") {
		f, err := fs.Open("index.html")
		if err == nil {
			defer func() { _ = f.Close() }()
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = io.Copy(w, f)
			return
		}
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Security-Policy", webContentSecurityPolicy)
	_, _ = io.WriteString(w, secureChatPageFallback)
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
