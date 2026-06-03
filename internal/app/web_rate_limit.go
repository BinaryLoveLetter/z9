package app

import (
	"context"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/alaric-ai/alaric/internal/safego"
)

const (
	webRateLimitWindow   = time.Minute
	webRateLimitMaxBurst = 240
	webRateLimitSoftCap  = 4096
	webRateLimitHardCap  = 8192
	webRateLimitSlots    = 6 // 将 1 分钟窗口分为 6 个 10 秒子窗口
	webRateLimitCleanInterval = 5 * time.Minute
)

type webRateLimiter struct {
	mu      sync.Mutex
	buckets map[string]*webRateBucket
}

// webRateBucket 使用滑动窗口计数法：将 1 分钟窗口分为 6 个 10 秒子窗口，
// 统计最近 6 个子窗口的总请求数，消除固定窗口的边界突发问题。
type webRateBucket struct {
	slotStart time.Time // 当前子窗口的起始时间
	slots     [webRateLimitSlots]int
}

func newWebRateLimiter() *webRateLimiter {
	return &webRateLimiter{buckets: make(map[string]*webRateBucket)}
}

// slotDuration 返回每个子窗口的时长
func slotDuration() time.Duration {
	return webRateLimitWindow / webRateLimitSlots
}

// currentSlotIndex 返回 now 相对于 bucket.slotStart 的子窗口索引偏移
func (b *webRateBucket) currentSlotIndex(now time.Time) int {
	return int(now.Sub(b.slotStart) / slotDuration())
}

// total 返回所有子窗口的请求计数之和
func (b *webRateBucket) total() int {
	sum := 0
	for _, c := range b.slots {
		sum += c
	}
	return sum
}

// advance 将子窗口前进到当前时间，清除过期的子窗口
func (b *webRateBucket) advance(now time.Time) {
	idx := b.currentSlotIndex(now)
	if idx <= 0 {
		return
	}
	// 对齐 slotStart 到当前子窗口，再基于新 slotStart 计算要清除的 slot
	newSlotStart := now.Truncate(slotDuration())
	// 清除从 0 到 min(idx, webRateLimitSlots) 的子窗口
	clearCount := idx
	if clearCount > webRateLimitSlots {
		clearCount = webRateLimitSlots
	}
	for i := 0; i < clearCount; i++ {
		slotIdx := (int(now.Sub(b.slotStart)/slotDuration()) - i) % webRateLimitSlots
		if slotIdx < 0 {
			slotIdx += webRateLimitSlots
		}
		b.slots[slotIdx] = 0
	}
	// 更新 slotStart 到当前子窗口对齐的时间
	b.slotStart = newSlotStart
}

func (l *webRateLimiter) allow(key string, now time.Time) bool {
	if key == "" {
		key = "unknown"
	}
	l.mu.Lock()
	defer l.mu.Unlock()

	// 惰性清理：当 bucket 总数超过软上限时，删除过期 bucket
	if len(l.buckets) > webRateLimitSoftCap {
		for k, b := range l.buckets {
			if now.Sub(b.slotStart) > webRateLimitWindow {
				delete(l.buckets, k)
			}
		}
	}

	b := l.buckets[key]
	if b == nil {
		// 新 bucket
		if len(l.buckets) >= webRateLimitHardCap {
			return false
		}
		b = &webRateBucket{slotStart: now.Truncate(slotDuration())}
		b.slots[b.currentSlotIndex(now)%webRateLimitSlots] = 1
		l.buckets[key] = b
		return true
	}

	// 前进子窗口，清除过期数据
	b.advance(now)

	// 检查总请求数
	if b.total() >= webRateLimitMaxBurst {
		return false
	}

	// 在当前子窗口中计数+1
	currentSlot := b.currentSlotIndex(now) % webRateLimitSlots
	if currentSlot < 0 {
		currentSlot += webRateLimitSlots
	}
	b.slots[currentSlot]++
	return true
}

// cleanup 删除所有过期的 bucket
func (l *webRateLimiter) cleanup() {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now()
	for k, b := range l.buckets {
		if now.Sub(b.slotStart) > webRateLimitWindow {
			delete(l.buckets, k)
		}
	}
}

func rateLimitRequests(ctx context.Context, next http.Handler) http.Handler {
	limiter := newWebRateLimiter()
	// 定时清理过期 bucket，防止低流量下内存泄漏
	safego.Go("web.rate_limit_cleanup", func() {
		ticker := time.NewTicker(webRateLimitCleanInterval)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				limiter.cleanup()
			case <-ctx.Done():
				return
			}
		}
	})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.URL.Path, "/api/") {
			next.ServeHTTP(w, r)
			return
		}
		if !limiter.allow(webRateLimitKey(r), time.Now()) {
			webJSONError(w, http.StatusTooManyRequests, "rate limit exceeded")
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
