package app

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/alaric-ai/alaric/internal/config"
)

func TestHandleGitHubHookStatusCodes(t *testing.T) {
	payload := []byte(`{"ref":"refs/heads/main","repository":{"full_name":"org/repo"}}`)

	noSecret := &webServer{cfg: &config.Config{}}
	noSecretReq := httptest.NewRequest(http.MethodPost, "/api/hooks/github", bytes.NewReader(payload))
	noSecretRR := httptest.NewRecorder()
	noSecret.handleGitHubHook(noSecretRR, noSecretReq)
	if noSecretRR.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected missing secret service unavailable, got %d body=%s", noSecretRR.Code, noSecretRR.Body.String())
	}

	signed := &webServer{cfg: &config.Config{GitHubWebhookSecret: "secret"}}
	badReq := httptest.NewRequest(http.MethodPost, "/api/hooks/github", bytes.NewReader(payload))
	badReq.Header.Set("X-Hub-Signature-256", "sha256=bad")
	badRR := httptest.NewRecorder()
	signed.handleGitHubHook(badRR, badReq)
	if badRR.Code != http.StatusUnauthorized {
		t.Fatalf("expected unauthorized, got %d body=%s", badRR.Code, badRR.Body.String())
	}

	goodReq := httptest.NewRequest(http.MethodPost, "/api/hooks/github", bytes.NewReader(payload))
	goodReq.Header.Set("X-GitHub-Event", "push")
	goodReq.Header.Set("X-Hub-Signature-256", "sha256="+hmacSHA256Hex("secret", payload))
	goodRR := httptest.NewRecorder()
	signed.handleGitHubHook(goodRR, goodReq)
	if goodRR.Code != http.StatusOK {
		t.Fatalf("expected ok, got %d body=%s", goodRR.Code, goodRR.Body.String())
	}
}

func TestHandleGitHubHookUsesAppConfigSecretWhenServerConfigMissing(t *testing.T) {
	payload := []byte(`{"ref":"refs/heads/main","repository":{"full_name":"org/repo"}}`)
	signed := &webServer{app: &App{Config: &config.Config{GitHubWebhookSecret: "secret"}}}
	req := httptest.NewRequest(http.MethodPost, "/api/hooks/github", bytes.NewReader(payload))
	req.Header.Set("X-GitHub-Event", "push")
	req.Header.Set("X-Hub-Signature-256", "sha256="+hmacSHA256Hex("secret", payload))
	rr := httptest.NewRecorder()

	signed.handleGitHubHook(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected ok with app config webhook secret, got %d body=%s", rr.Code, rr.Body.String())
	}
}

func TestHandleGitHubHookEscapesGoalDescription(t *testing.T) {
	payload := []byte(`{"ref":"refs/heads/main<script>","repository":{"full_name":"org/<repo>"}}`)
	signed := &webServer{cfg: &config.Config{GitHubWebhookSecret: "secret"}}
	req := httptest.NewRequest(http.MethodPost, "/api/hooks/github", bytes.NewReader(payload))
	req.Header.Set("X-GitHub-Event", "push")
	req.Header.Set("X-Hub-Signature-256", "sha256="+hmacSHA256Hex("secret", payload))
	rr := httptest.NewRecorder()

	signed.handleGitHubHook(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected ok, got %d body=%s", rr.Code, rr.Body.String())
	}
	var resp map[string]any
	if err := json.NewDecoder(rr.Body).Decode(&resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	goal, _ := resp["goal"].(string)
	if strings.Contains(goal, "<repo>") || strings.Contains(goal, "<script>") {
		t.Fatalf("expected escaped goal description, got %q", goal)
	}
	if !strings.Contains(goal, "&lt;repo&gt;") || !strings.Contains(goal, "&lt;script&gt;") {
		t.Fatalf("expected escaped markers, got %q", goal)
	}
}

func TestCheckAPITokenAllowsStaticAssetsButProtectsAPI(t *testing.T) {
	t.Setenv("ALARIC_API_TOKEN", "test")
	store := newWebAuthSessionStore()
	handler := checkAPIToken(store, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))

	for _, path := range []string{"/", "/assets/index.js", "/manifest.json", "/favicon.svg", "/app/settings"} {
		t.Run(path, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, path, nil)
			rr := httptest.NewRecorder()
			handler.ServeHTTP(rr, req)
			if rr.Code == http.StatusUnauthorized {
				t.Fatalf("static/frontend path should not require API token")
			}
		})
	}

	apiReq := httptest.NewRequest(http.MethodGet, "/api/status", nil)
	apiRR := httptest.NewRecorder()
	handler.ServeHTTP(apiRR, apiReq)
	if apiRR.Code != http.StatusUnauthorized {
		t.Fatalf("expected API path to require token, got %d", apiRR.Code)
	}

	queryReq := httptest.NewRequest(http.MethodGet, "/api/status?token=test", nil)
	queryRR := httptest.NewRecorder()
	handler.ServeHTTP(queryRR, queryReq)
	if queryRR.Code != http.StatusUnauthorized {
		t.Fatalf("expected query token to be rejected, got %d", queryRR.Code)
	}

	logoutReq := httptest.NewRequest(http.MethodPost, "/api/auth/logout", nil)
	logoutRR := httptest.NewRecorder()
	handler.ServeHTTP(logoutRR, logoutReq)
	if logoutRR.Code != http.StatusNoContent {
		t.Fatalf("expected logout to pass without token, got %d", logoutRR.Code)
	}

	bearerReq := httptest.NewRequest(http.MethodGet, "/api/status", nil)
	bearerReq.Header.Set("Authorization", "Bearer test")
	bearerRR := httptest.NewRecorder()
	handler.ServeHTTP(bearerRR, bearerReq)
	if bearerRR.Code != http.StatusUnauthorized {
		t.Fatalf("expected bearer token to be rejected outside auth session, got %d", bearerRR.Code)
	}

	sessionReq := httptest.NewRequest(http.MethodPost, "/api/auth/session", nil)
	sessionReq.Header.Set("Authorization", "Bearer test")
	sessionRR := httptest.NewRecorder()
	handler.ServeHTTP(sessionRR, sessionReq)
	if sessionRR.Code != http.StatusNoContent {
		t.Fatalf("expected auth session bearer request through, got %d", sessionRR.Code)
	}

	// 通过 handleAuthSession 获取真实的 Session Cookie
	srv := &webServer{authSessionStore: store}
	authReq := httptest.NewRequest(http.MethodPost, "/api/auth/session", nil)
	authReq.Header.Set("Authorization", "Bearer test")
	authRR := httptest.NewRecorder()
	srv.handleAuthSession(authRR, authReq)
	var sid string
	for _, c := range authRR.Result().Cookies() {
		if c.Name == webAuthCookieName {
			sid = c.Value
		}
	}
	if sid == "" {
		t.Fatal("expected auth session to set cookie")
	}

	cookieReq := httptest.NewRequest(http.MethodGet, "/api/status", nil)
	cookieReq.AddCookie(&http.Cookie{Name: webAuthCookieName, Value: sid})
	cookieRR := httptest.NewRecorder()
	handler.ServeHTTP(cookieRR, cookieReq)
	if cookieRR.Code != http.StatusNoContent {
		t.Fatalf("expected auth cookie request through, got %d", cookieRR.Code)
	}

	authCheckReq := httptest.NewRequest(http.MethodGet, "/api/auth/session", nil)
	authCheckReq.AddCookie(&http.Cookie{Name: webAuthCookieName, Value: sid})
	authCheckRR := httptest.NewRecorder()
	handler.ServeHTTP(authCheckRR, authCheckReq)
	if authCheckRR.Code != http.StatusNoContent {
		t.Fatalf("expected auth session cookie check through, got %d", authCheckRR.Code)
	}
}

func TestCheckAPITokenWithoutConfiguredTokenUsesRemoteAddress(t *testing.T) {
	t.Setenv("ALARIC_API_TOKEN", "")
	handler := checkAPIToken(newWebAuthSessionStore(), http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))

	tests := []struct {
		name       string
		remoteAddr string
		host       string
		wantStatus int
	}{
		{
			name:       "remote peer cannot spoof localhost host header",
			remoteAddr: "198.51.100.10:1234",
			host:       "localhost",
			wantStatus: http.StatusForbidden,
		},
		{
			name:       "IPv4 loopback peer remains allowed",
			remoteAddr: "127.0.0.1:1234",
			host:       "example.invalid",
			wantStatus: http.StatusNoContent,
		},
		{
			name:       "IPv6 loopback peer remains allowed",
			remoteAddr: "[::1]:1234",
			host:       "example.invalid",
			wantStatus: http.StatusNoContent,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/api/status", nil)
			req.RemoteAddr = tt.remoteAddr
			req.Host = tt.host
			rr := httptest.NewRecorder()

			handler.ServeHTTP(rr, req)

			if rr.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d (body=%s)", rr.Code, tt.wantStatus, rr.Body.String())
			}
		})
	}
}

func TestHandleAuthSessionSetsHttpOnlyCookie(t *testing.T) {
	t.Setenv("ALARIC_API_TOKEN", "test")
	srv := &webServer{authSessionStore: newWebAuthSessionStore()}
	req := httptest.NewRequest(http.MethodPost, "/api/auth/session", nil)
	req.Header.Set("Authorization", "Bearer test")
	rr := httptest.NewRecorder()

	srv.handleAuthSession(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected ok, got %d body=%s", rr.Code, rr.Body.String())
	}
	if !strings.Contains(rr.Body.String(), `"cookie":true`) {
		t.Fatalf("expected cookie marker, got %s", rr.Body.String())
	}
	cookies := rr.Result().Cookies()
	if len(cookies) != 1 || cookies[0].Name != webAuthCookieName || cookies[0].Value == "" || cookies[0].Value == "test" || !cookies[0].HttpOnly || cookies[0].SameSite != http.SameSiteStrictMode {
		t.Fatalf("unexpected auth cookie: %#v", cookies)
	}
}

func TestHandleAuthSessionGetReportsCookieSession(t *testing.T) {
	t.Setenv("ALARIC_API_TOKEN", "test")
	srv := &webServer{authSessionStore: newWebAuthSessionStore()}
	loginReq := httptest.NewRequest(http.MethodPost, "/api/auth/session", nil)
	loginReq.Header.Set("Authorization", "Bearer test")
	loginRR := httptest.NewRecorder()
	srv.handleAuthSession(loginRR, loginReq)
	if loginRR.Code != http.StatusOK {
		t.Fatalf("expected login ok, got %d body=%s", loginRR.Code, loginRR.Body.String())
	}

	var cookie *http.Cookie
	for _, item := range loginRR.Result().Cookies() {
		if item.Name == webAuthCookieName {
			cookie = item
		}
	}
	if cookie == nil {
		t.Fatal("expected auth cookie")
	}

	req := httptest.NewRequest(http.MethodGet, "/api/auth/session", nil)
	req.AddCookie(cookie)
	rr := httptest.NewRecorder()
	srv.handleAuthSession(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("expected auth check ok, got %d body=%s", rr.Code, rr.Body.String())
	}
	var got struct {
		OK            bool `json:"ok"`
		Authenticated bool `json:"authenticated"`
	}
	if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
		t.Fatalf("decode auth check: %v", err)
	}
	if !got.OK || !got.Authenticated {
		t.Fatalf("unexpected auth check response: %#v", got)
	}

	missingReq := httptest.NewRequest(http.MethodGet, "/api/auth/session", nil)
	missingRR := httptest.NewRecorder()
	srv.handleAuthSession(missingRR, missingReq)
	if missingRR.Code != http.StatusUnauthorized {
		t.Fatalf("expected missing cookie unauthorized, got %d body=%s", missingRR.Code, missingRR.Body.String())
	}
}

func BenchmarkHandleAuthSessionGet(b *testing.B) {
	b.Setenv("ALARIC_API_TOKEN", "test")
	srv := &webServer{authSessionStore: newWebAuthSessionStore()}
	loginReq := httptest.NewRequest(http.MethodPost, "/api/auth/session", nil)
	loginReq.Header.Set("Authorization", "Bearer test")
	loginRR := httptest.NewRecorder()
	srv.handleAuthSession(loginRR, loginReq)
	if loginRR.Code != http.StatusOK {
		b.Fatalf("login failed: %d body=%s", loginRR.Code, loginRR.Body.String())
	}
	var cookie *http.Cookie
	for _, item := range loginRR.Result().Cookies() {
		if item.Name == webAuthCookieName {
			cookie = item
			break
		}
	}
	if cookie == nil {
		b.Fatal("expected auth cookie")
	}
	req := httptest.NewRequest(http.MethodGet, "/api/auth/session", nil)
	req.AddCookie(cookie)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		rr := httptest.NewRecorder()
		srv.handleAuthSession(rr, req)
		if rr.Code != http.StatusOK {
			b.Fatalf("unexpected status: %d", rr.Code)
		}
	}
}

func TestHandleAuthLogoutClearsCookie(t *testing.T) {
	srv := &webServer{authSessionStore: newWebAuthSessionStore()}
	req := httptest.NewRequest(http.MethodPost, "/api/auth/logout", nil)
	rr := httptest.NewRecorder()

	srv.handleAuthLogout(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected ok, got %d body=%s", rr.Code, rr.Body.String())
	}
	cookies := rr.Result().Cookies()
	if len(cookies) != 1 || cookies[0].Name != webAuthCookieName || cookies[0].MaxAge != -1 || !cookies[0].HttpOnly {
		t.Fatalf("unexpected logout cookie: %#v", cookies)
	}
}

func TestTerminalCheckOriginRejectsPrefixSpoofing(t *testing.T) {
	tests := []struct {
		name   string
		origin string
		want   bool
	}{
		{name: "empty", origin: "", want: false},
		{name: "localhost", origin: "http://localhost:9876", want: true},
		{name: "loopback", origin: "http://127.0.0.1:9876", want: true},
		{name: "ipv6 loopback", origin: "http://[::1]:9876", want: true},
		{name: "localhost prefix spoof", origin: "http://localhost.evil.com", want: false},
		{name: "unsupported scheme", origin: "file://localhost", want: false},
		{name: "remote host", origin: "https://example.com", want: false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/api/terminal", nil)
			if tc.origin != "" {
				req.Header.Set("Origin", tc.origin)
			}
			if got := upgrader.CheckOrigin(req); got != tc.want {
				t.Fatalf("CheckOrigin(%q)=%v want %v", tc.origin, got, tc.want)
			}
		})
	}
}

func TestTerminalRequestAuthorizedUsesCookieToken(t *testing.T) {
	t.Setenv("ALARIC_API_TOKEN", "test/token value")
	store := newWebAuthSessionStore()
	req := httptest.NewRequest(http.MethodGet, "/api/terminal", nil)
	req.Header.Set("Authorization", "Bearer test/token value")
	if terminalRequestAuthorized(store, req) {
		t.Fatalf("terminal bearer token should not authorize request")
	}

	badReq := httptest.NewRequest(http.MethodGet, "/api/terminal?token=test%2Ftoken%20value", nil)
	if terminalRequestAuthorized(store, badReq) {
		t.Fatalf("query token should not authorize terminal request")
	}

	cookieReq := httptest.NewRequest(http.MethodGet, "/api/terminal", nil)
	sid := store.create("test/token value")
	cookieReq.AddCookie(&http.Cookie{Name: webAuthCookieName, Value: sid})
	if !terminalRequestAuthorized(store, cookieReq) {
		t.Fatalf("expected terminal cookie token to authorize request")
	}

	protocolReq := httptest.NewRequest(http.MethodGet, "/api/terminal", nil)
	protocolReq.Header.Set("Sec-WebSocket-Protocol", "alaric-token.test%2Ftoken%20value")
	if terminalRequestAuthorized(store, protocolReq) {
		t.Fatalf("websocket subprotocol token should not authorize terminal request")
	}
}

func TestTerminalRequestAuthorizedWithoutTokenUsesRemoteAddress(t *testing.T) {
	t.Setenv("ALARIC_API_TOKEN", "")

	remoteReq := httptest.NewRequest(http.MethodGet, "/api/terminal", nil)
	remoteReq.RemoteAddr = "198.51.100.10:1234"
	remoteReq.Host = "localhost"
	if terminalRequestAuthorized(newWebAuthSessionStore(), remoteReq) {
		t.Fatal("remote terminal request must not be authorized by a spoofed Host header")
	}

	loopbackReq := httptest.NewRequest(http.MethodGet, "/api/terminal", nil)
	loopbackReq.RemoteAddr = "127.0.0.1:1234"
	loopbackReq.Host = "example.invalid"
	if !terminalRequestAuthorized(newWebAuthSessionStore(), loopbackReq) {
		t.Fatal("loopback terminal request should remain authorized without an API token")
	}
}

func TestWebFriendlyErrorHidesSensitiveDetails(t *testing.T) {
	for _, errText := range []string{
		`open C:\Users\alice\project\.env: access denied`,
		`dial tcp 10.0.0.5:5432: connect failed`,
		`sqlite constraint failed: users.password_hash`,
	} {
		got := webFriendlyError(errors.New(errText))
		if strings.Contains(got, `C:\`) || strings.Contains(got, "10.0.0.5") || strings.Contains(strings.ToLower(got), "sqlite") {
			t.Fatalf("error was not sanitized: input=%q output=%q", errText, got)
		}
	}
}

func TestHandleIndexFallsBackToSecureFallbackPage(t *testing.T) {
	srv := &webServer{frontendFS: func() fs.FS {
		return os.DirFS(t.TempDir())
	}}
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rr := httptest.NewRecorder()
	srv.handleIndex(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected ok, got %d body=%s", rr.Code, rr.Body.String())
	}
	body := rr.Body.String()
	if !strings.Contains(body, "Alaric 前端资源未构建") || strings.Contains(body, "<script") || strings.Contains(body, "<style") || strings.Contains(body, " style=") {
		if len(body) > 120 {
			body = body[:120]
		}
		t.Fatalf("expected secure fallback page content, got %q", body)
	}
	csp := rr.Header().Get("Content-Security-Policy")
	if csp == "" || strings.Contains(csp, "script-src 'self' 'unsafe-inline'") {
		t.Fatalf("expected fallback CSP to keep scripts self-only, got %q", csp)
	}

	cssReq := httptest.NewRequest(http.MethodGet, "/fallback.css", nil)
	cssRR := httptest.NewRecorder()
	srv.handleIndex(cssRR, cssReq)
	if cssRR.Code != http.StatusOK || !strings.Contains(cssRR.Body.String(), ".fallback-shell") {
		t.Fatalf("expected fallback css, status=%d body=%q", cssRR.Code, cssRR.Body.String())
	}
}

func TestHandleIndexDoesNotSetWildcardCORS(t *testing.T) {
	srv := &webServer{frontendFS: func() fs.FS {
		return os.DirFS(t.TempDir())
	}}
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rr := httptest.NewRecorder()
	srv.handleIndex(rr, req)

	if got := rr.Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Fatalf("expected no wildcard CORS header, got %q", got)
	}
}

func TestTraceRequestsSetsAndPropagatesTraceID(t *testing.T) {
	handler := traceRequests(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := webTraceID(r.Context()); got != "trace-test-1" {
			t.Fatalf("context trace id = %q", got)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	req := httptest.NewRequest(http.MethodGet, "/api/status", nil)
	req.Header.Set(webTraceHeader, "trace-test-1")
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)
	if rr.Code != http.StatusNoContent {
		t.Fatalf("expected 204, got %d", rr.Code)
	}
	if got := rr.Header().Get(webTraceHeader); got != "trace-test-1" {
		t.Fatalf("trace header = %q", got)
	}
}

func TestTraceRequestsRejectsUnsafeTraceIDHeader(t *testing.T) {
	handler := traceRequests(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := webTraceID(r.Context()); got == "" || got == "bad trace" {
			t.Fatalf("expected regenerated trace id, got %q", got)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	req := httptest.NewRequest(http.MethodGet, "/api/status", nil)
	req.Header.Set(webTraceHeader, "bad trace")
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)
	if got := rr.Header().Get(webTraceHeader); got == "" || got == "bad trace" {
		t.Fatalf("expected safe regenerated trace header, got %q", got)
	}
}

func TestHandleStreamRejectsInvalidRequestID(t *testing.T) {
	srv := &webServer{}
	req := httptest.NewRequest(http.MethodGet, "/api/stream?request_id="+strings.Repeat("a", 256), nil)
	rr := httptest.NewRecorder()

	srv.handleStream(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected bad request, got %d body=%s", rr.Code, rr.Body.String())
	}
}

func TestHandlePollRejectsInvalidRequestID(t *testing.T) {
	srv := &webServer{}
	req := httptest.NewRequest(http.MethodGet, "/api/poll?request_id=bad/request", nil)
	rr := httptest.NewRecorder()

	srv.handlePoll(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected bad request, got %d body=%s", rr.Code, rr.Body.String())
	}
}

func TestTraceResponseWriterPreservesOptionalInterfaces(t *testing.T) {
	rec := &optionalInterfaceResponseRecorder{ResponseRecorder: httptest.NewRecorder()}
	wrapped := &webTraceResponseWriter{ResponseWriter: rec}

	if _, ok := any(wrapped).(http.Flusher); !ok {
		t.Fatalf("trace response writer should expose http.Flusher")
	}
	if _, ok := any(wrapped).(http.Hijacker); !ok {
		t.Fatalf("trace response writer should expose http.Hijacker")
	}
	if _, ok := any(wrapped).(http.Pusher); !ok {
		t.Fatalf("trace response writer should expose http.Pusher")
	}
	wrapped.Flush()
	if !rec.flushed {
		t.Fatalf("expected Flush to delegate")
	}
	if err := wrapped.Push("/asset.js", nil); err != nil {
		t.Fatalf("expected Push to delegate: %v", err)
	}
	if rec.pushed != "/asset.js" {
		t.Fatalf("expected pushed target, got %q", rec.pushed)
	}
}

func TestSecurityHeadersUseStrictDefaultCSP(t *testing.T) {
	handler := securityHeaders(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	req := httptest.NewRequest(http.MethodGet, "/api/status", nil)
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	csp := rr.Header().Get("Content-Security-Policy")
	if csp == "" || strings.Contains(csp, "script-src 'self' 'unsafe-inline'") || !strings.Contains(csp, "style-src 'self' 'unsafe-inline'") {
		t.Fatalf("expected CSP to keep scripts self-only while allowing inline styles, got %q", csp)
	}
}

func TestRateLimitRequestsRejectsExcessAPIRequests(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	t.Cleanup(cancel)
	handler := rateLimitRequests(ctx, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	for i := 0; i < webRateLimitMaxBurst; i++ {
		req := httptest.NewRequest(http.MethodGet, "/api/status", nil)
		req.RemoteAddr = "198.51.100.10:1234"
		rr := httptest.NewRecorder()
		handler.ServeHTTP(rr, req)
		if rr.Code != http.StatusNoContent {
			t.Fatalf("request %d should pass, got %d", i, rr.Code)
		}
	}
	req := httptest.NewRequest(http.MethodGet, "/api/status", nil)
	req.RemoteAddr = "198.51.100.10:1234"
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)
	if rr.Code != http.StatusTooManyRequests {
		t.Fatalf("expected 429 after burst, got %d", rr.Code)
	}
}

func TestWebRateLimiterRejectsNewBucketsAtHardCap(t *testing.T) {
	limiter := newWebRateLimiter()
	now := time.Now()
	for i := 0; i < webRateLimitHardCap; i++ {
		if !limiter.allow(fmt.Sprintf("198.51.100.%d", i), now) {
			t.Fatalf("bucket %d should pass before hard cap", i)
		}
	}
	if limiter.allow("203.0.113.99", now) {
		t.Fatalf("new bucket should be rejected at hard cap")
	}
	if !limiter.allow("198.51.100.1", now) {
		t.Fatalf("existing bucket should still be allowed below burst")
	}
}
