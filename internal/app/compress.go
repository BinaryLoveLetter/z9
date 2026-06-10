package app

import (
	"compress/gzip"
	"io"
	"net/http"
	"strings"
	"sync"
)

// ============================================================================
// Gzip Compression Middleware
// Compresses HTTP responses for better performance
// ============================================================================

// gzipResponseWriter wraps http.ResponseWriter to compress output
type gzipResponseWriter struct {
	io.Writer
	http.ResponseWriter
}

func (w gzipResponseWriter) Write(b []byte) (int, error) {
	return w.Writer.Write(b)
}

// compressMiddleware compresses HTTP responses with gzip
func compressMiddleware(next http.Handler) http.Handler {
	// Pool of gzip writers for reuse
	pool := sync.Pool{
		New: func() any {
			w, _ := gzip.NewWriterLevel(nil, gzip.DefaultCompression)
			return w
		},
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Check if client accepts gzip
		if !strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
			next.ServeHTTP(w, r)
			return
		}

		// Don't compress SSE streams
		if strings.Contains(r.URL.Path, "/stream") {
			next.ServeHTTP(w, r)
			return
		}

		// Get gzip writer from pool
		gz, ok := pool.Get().(*gzip.Writer)
		if !ok {
			gz = gzip.NewWriter(w)
		}
		defer pool.Put(gz)
		gz.Reset(w)
		defer func() { _ = gz.Close() }()

		// Set headers
		w.Header().Set("Content-Encoding", "gzip")
		w.Header().Del("Content-Length")

		// Wrap response writer
		gzw := gzipResponseWriter{Writer: gz, ResponseWriter: w}
		next.ServeHTTP(gzw, r)
	})
}
