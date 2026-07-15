package app

import (
	"crypto/subtle"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"os"
	"regexp"
	"runtime/debug"
	"strings"

	"github.com/alaric-ai/alaric/internal/vault"
)

const webAuthCookieName = "alaric_auth"
const webContentSecurityPolicy = "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; worker-src 'self' blob:; connect-src 'self'"
const webMaxBodyBytes = 6 << 20 // 6 MB default body size limit (accommodates image uploads in /api/start)

var webSensitiveErrorPatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?i)([a-z]:\\|/)[^\s"'<>]+`),
	regexp.MustCompile(`\b(?:\d{1,3}\.){3}\d{1,3}(?::\d+)?\b`),
	regexp.MustCompile(`(?i)(?:open|stat|read|write|access)\s+\S+\.\S+`),
}

func recoverPanic(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				slog.Error("web.panic_recovered", "path", r.URL.Path, "panic", rec, "stack", string(debug.Stack()))
				http.Error(w, `{"ok":false,"error":"internal server error"}`, http.StatusInternalServerError)
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func limitRequestBody(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost || r.Method == http.MethodPut || r.Method == http.MethodPatch || r.Method == http.MethodDelete {
			r.Body = http.MaxBytesReader(w, r.Body, webMaxBodyBytes)
		}
		next.ServeHTTP(w, r)
	})
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Content-Security-Policy", webContentSecurityPolicy)
		w.Header().Set("X-XSS-Protection", "0")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		w.Header().Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		if shouldSetSecureCookie(r) {
			w.Header().Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		}
		next.ServeHTTP(w, r)
	})
}

// apiToken returns the configured API token, or an empty string when auth is disabled.
func apiToken() string {
	return strings.TrimSpace(os.Getenv("ALARIC_API_TOKEN"))
}

func requestHasBearerAPIToken(r *http.Request, token string) bool {
	if token == "" || r == nil {
		return false
	}
	if subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), []byte("Bearer "+token)) == 1 {
		return true
	}
	return false
}

func requestHasAuthCookie(store *webAuthSessionStore, r *http.Request, token string) bool {
	if token == "" || r == nil || store == nil {
		return false
	}
	cookie, err := r.Cookie(webAuthCookieName)
	if err != nil {
		return false
	}
	// 通过 Session 存储查找：Cookie Value 为随机 Session ID，而非 API Token
	storedToken, ok := store.lookup(cookie.Value)
	if !ok {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(storedToken), []byte(token)) == 1
}

// shouldSetSecureCookie 判断 Cookie 是否应设置 Secure 标志。
// 默认仅在 TLS 连接时设置，但可通过 ALARIC_SECURE_COOKIE 环境变量强制开启（适用于反向代理 TLS 终止场景）。
func shouldSetSecureCookie(r *http.Request) bool {
	if os.Getenv("ALARIC_SECURE_COOKIE") == "true" {
		return true
	}
	return r != nil && r.TLS != nil
}

func setAuthCookie(store *webAuthSessionStore, w http.ResponseWriter, r *http.Request, token string) {
	if token == "" || store == nil {
		return
	}
	sid := store.create(token)
	http.SetCookie(w, &http.Cookie{ // #nosec G124 -- attributes are set below; Secure is conditional for localhost HTTP.
		Name:     webAuthCookieName,
		Value:    sid,
		Path:     "/api",
		MaxAge:   86400, // 24 小时，与 Session TTL 同步
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
		Secure:   shouldSetSecureCookie(r),
	})
}

func clearAuthCookie(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{ // #nosec G124 -- attributes are set below; Secure is conditional for localhost HTTP.
		Name:     webAuthCookieName,
		Value:    "",
		Path:     "/api",
		MaxAge:   -1,
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
		Secure:   shouldSetSecureCookie(r),
	})
}

func isPublicWebPath(path string) bool {
	if path == "" || path == "/" || path == "/ping" || path == "/favicon.ico" || path == "/favicon.svg" || path == "/manifest.json" {
		return true
	}
	return !strings.HasPrefix(path, "/api/")
}

// isLocalhost returns true if the request originated from loopback.
func isLocalhost(r *http.Request) bool {
	if r == nil {
		return false
	}
	remoteAddr := strings.TrimSpace(r.RemoteAddr)
	if remoteAddr == "" {
		return false
	}
	host, _, err := net.SplitHostPort(remoteAddr)
	if err != nil {
		// Tests and in-process callers may provide a bare IP without a port.
		host = remoteAddr
	}
	host = strings.Trim(host, "[]")
	if zoneIndex := strings.LastIndex(host, "%"); zoneIndex >= 0 {
		host = host[:zoneIndex]
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// checkAPIToken validates the request against the configured API token.
// Public frontend paths skip token validation; API endpoints remain protected.
// Webhook/trigger endpoints have their own signature verification and are exempted.
func checkAPIToken(store *webAuthSessionStore, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token := apiToken()
		if token == "" {
			if isLocalhost(r) {
				next.ServeHTTP(w, r)
				return
			}
			webJSONError(w, http.StatusForbidden, "ALARIC_API_TOKEN not configured; refusing non-localhost connection")
			return
		}
		if isPublicWebPath(r.URL.Path) {
			next.ServeHTTP(w, r)
			return
		}
		// Webhook 和 trigger 端点有自己的签名验证机制，不需要 API Token 认证
		if r.URL.Path == "/api/hooks/github" || r.URL.Path == "/api/triggers/webhook" {
			next.ServeHTTP(w, r)
			return
		}
		if r.URL.Path == "/api/auth/logout" {
			next.ServeHTTP(w, r)
			return
		}
		if r.URL.Path == "/api/auth/session" && requestHasBearerAPIToken(r, token) {
			next.ServeHTTP(w, r)
			return
		}
		if requestHasAuthCookie(store, r, token) || (r.URL.Path == "/api/terminal" && terminalRequestAuthorized(store, r)) {
			next.ServeHTTP(w, r)
			return
		}
		webJSONError(w, http.StatusUnauthorized, "unauthorized")
	})
}

func (s *webServer) handleAuthSession(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodPost {
		webJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	token := apiToken()
	if token == "" {
		webJSON(w, http.StatusOK, map[string]any{"ok": true, "auth": "disabled"})
		return
	}
	if r.Method == http.MethodGet {
		if requestHasAuthCookie(s.authSessionStore, r, token) || requestHasBearerAPIToken(r, token) {
			webJSON(w, http.StatusOK, map[string]any{"ok": true, "authenticated": true})
			return
		}
		webJSON(w, http.StatusUnauthorized, map[string]any{"ok": false, "authenticated": false, "error": "unauthorized"})
		return
	}
	if !requestHasBearerAPIToken(r, token) {
		webJSON(w, http.StatusUnauthorized, map[string]any{"ok": false, "error": "unauthorized"})
		return
	}
	setAuthCookie(s.authSessionStore, w, r, token)
	webJSON(w, http.StatusOK, map[string]any{"ok": true, "cookie": true})
}

func (s *webServer) handleAuthLogout(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		webJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if cookie, err := r.Cookie(webAuthCookieName); err == nil {
		s.authSessionStore.delete(cookie.Value)
	}
	clearAuthCookie(w, r)
	webJSON(w, http.StatusOK, map[string]any{"ok": true})
}

// webFriendlyError returns a user-safe error message for HTTP responses.
func webFriendlyError(err error) string {
	if err == nil {
		return ""
	}
	msg := vault.ScrubSecrets(err.Error())
	lower := strings.ToLower(msg)
	if errors.Is(err, http.ErrNotSupported) {
		return "服务暂不支持该操作"
	}
	if strings.Contains(lower, "api key") || strings.Contains(lower, "unauthorized") || strings.Contains(lower, "401") {
		return "认证失败，请检查 API Key 配置"
	}
	if strings.Contains(lower, "timeout") || strings.Contains(lower, "deadline") {
		return "请求超时，请重试"
	}
	if strings.Contains(lower, "connection refused") || strings.Contains(lower, "no such host") {
		return "网络连接失败，请检查网络配置"
	}
	if strings.Contains(lower, "sql") || strings.Contains(lower, "database") || strings.Contains(lower, "sqlite") {
		return "服务内部错误，请稍后重试"
	}
	for _, pattern := range webSensitiveErrorPatterns {
		if pattern.MatchString(msg) {
			return "服务内部错误，请稍后重试"
		}
	}
	if len(msg) > 200 {
		msg = msg[:200] + "..."
	}
	return msg
}
