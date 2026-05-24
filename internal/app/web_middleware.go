package app

import (
	"net/http"
	"os"
	"strings"

	"github.com/alaric-ai/alaric/internal/vault"
)

// securityHeaders adds basic security headers to every response.
func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self' 'unsafe-inline' https://cdn.jsdelivr.net; style-src 'self' 'unsafe-inline' https://cdn.jsdelivr.net; worker-src 'self' blob: https://cdn.jsdelivr.net; connect-src 'self' https://cdn.jsdelivr.net")
		next.ServeHTTP(w, r)
	})
}

// apiToken returns the configured API token, or an empty string when auth is disabled.
func apiToken() string {
	return strings.TrimSpace(os.Getenv("ALARIC_API_TOKEN"))
}

func isPublicWebPath(path string) bool {
	if path == "" || path == "/" || path == "/ping" || path == "/favicon.ico" || path == "/favicon.svg" || path == "/manifest.json" {
		return true
	}
	return !strings.HasPrefix(path, "/api/")
}

// isLocalhost returns true if the request originated from loopback.
func isLocalhost(r *http.Request) bool {
	host := r.Host
	if idx := strings.LastIndex(host, ":"); idx > 0 {
		host = host[:idx]
	}
	return host == "localhost" || host == "127.0.0.1" || host == "::1" || host == ""
}

// checkAPIToken validates the request against the configured API token.
// Public frontend paths skip token validation; API endpoints remain protected.
func checkAPIToken(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token := apiToken()
		if token == "" {
			if isLocalhost(r) {
				next.ServeHTTP(w, r)
				return
			}
			http.Error(w, "ALARIC_API_TOKEN not configured; refusing non-localhost connection", http.StatusForbidden)
			return
		}
		if isPublicWebPath(r.URL.Path) {
			next.ServeHTTP(w, r)
			return
		}
		if r.Header.Get("Authorization") == "Bearer "+token || r.URL.Query().Get("token") == token {
			next.ServeHTTP(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		w.Write([]byte(`{"error":"unauthorized"}` + "\n"))
	})
}

// webFriendlyError returns a user-safe error message for HTTP responses.
func webFriendlyError(err error) string {
	if err == nil {
		return ""
	}
	msg := vault.ScrubSecrets(err.Error())
	lower := strings.ToLower(msg)
	if strings.Contains(lower, "api key") || strings.Contains(lower, "unauthorized") || strings.Contains(lower, "401") {
		return "认证失败，请检查 API Key 配置"
	}
	if strings.Contains(lower, "timeout") || strings.Contains(lower, "deadline") {
		return "请求超时，请重试"
	}
	if strings.Contains(lower, "connection refused") || strings.Contains(lower, "no such host") {
		return "网络连接失败，请检查网络配置"
	}
	if len(msg) > 200 {
		msg = msg[:200] + "..."
	}
	return msg
}
