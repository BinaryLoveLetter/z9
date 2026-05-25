package app

import (
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

const (
	webRateLimitWindow   = time.Minute
	webRateLimitMaxBurst = 240
	webRateLimitSoftCap  = 4096
	webRateLimitHardCap  = 8192
)

type webRateLimiter struct {
	mu      sync.Mutex
	buckets map[string]*webRateBucket
}

type webRateBucket struct {
	windowStart time.Time
	count       int
}

func newWebRateLimiter() *webRateLimiter {
	return &webRateLimiter{buckets: make(map[string]*webRateBucket)}
}

func (l *webRateLimiter) allow(key string, now time.Time) bool {
	if key == "" {
		key = "unknown"
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if len(l.buckets) > webRateLimitSoftCap {
		for k, b := range l.buckets {
			if now.Sub(b.windowStart) > webRateLimitWindow {
				delete(l.buckets, k)
			}
		}
	}
	b := l.buckets[key]
	if b == nil || now.Sub(b.windowStart) >= webRateLimitWindow {
		if len(l.buckets) >= webRateLimitHardCap {
			return false
		}
		l.buckets[key] = &webRateBucket{windowStart: now, count: 1}
		return true
	}
	if b.count >= webRateLimitMaxBurst {
		return false
	}
	b.count++
	return true
}

func rateLimitRequests(next http.Handler) http.Handler {
	limiter := newWebRateLimiter()
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.URL.Path, "/api/") {
			next.ServeHTTP(w, r)
			return
		}
		if !limiter.allow(webRateLimitKey(r), time.Now()) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusTooManyRequests)
			w.Write([]byte(`{"error":"rate limit exceeded"}` + "\n"))
			return
		}
		next.ServeHTTP(w, r)
	})
}

func webRateLimitKey(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err == nil && host != "" {
		return host
	}
	if r.RemoteAddr != "" {
		return r.RemoteAddr
	}
	return r.Host
}
