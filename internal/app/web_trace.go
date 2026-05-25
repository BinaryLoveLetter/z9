package app

import (
	"context"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
)

const webTraceHeader = "X-Trace-ID"

type webTraceContextKey struct{}

type webTraceResponseWriter struct {
	http.ResponseWriter
	status int
	bytes  int
}

func (w *webTraceResponseWriter) WriteHeader(status int) {
	w.status = status
	w.ResponseWriter.WriteHeader(status)
}

func (w *webTraceResponseWriter) Write(b []byte) (int, error) {
	if w.status == 0 {
		w.status = http.StatusOK
	}
	n, err := w.ResponseWriter.Write(b)
	w.bytes += n
	return n, err
}

func traceRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		traceID := webTraceIDFromHeader(r.Header.Get(webTraceHeader))
		if traceID == "" {
			traceID = uuid.NewString()
		}
		w.Header().Set(webTraceHeader, traceID)
		ctx := context.WithValue(r.Context(), webTraceContextKey{}, traceID)
		r = r.WithContext(ctx)

		start := time.Now()
		tw := &webTraceResponseWriter{ResponseWriter: w}
		next.ServeHTTP(tw, r)
		status := tw.status
		if status == 0 {
			status = http.StatusOK
		}
		slog.Info("web.request",
			"trace_id", traceID,
			"method", r.Method,
			"path", r.URL.Path,
			"status", status,
			"bytes", tw.bytes,
			"duration_ms", time.Since(start).Milliseconds(),
			"remote", r.RemoteAddr,
		)
	})
}

func webTraceID(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	if traceID, ok := ctx.Value(webTraceContextKey{}).(string); ok {
		return traceID
	}
	return ""
}

func webTraceIDFromHeader(value string) string {
	value = strings.TrimSpace(value)
	if len(value) < 8 || len(value) > 128 {
		return ""
	}
	for _, r := range value {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-' || r == '_' || r == '.' {
			continue
		}
		return ""
	}
	return value
}
