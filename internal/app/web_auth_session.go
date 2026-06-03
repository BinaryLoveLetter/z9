package app

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"sync"
	"time"

	"github.com/alaric-ai/alaric/internal/safego"
)

const (
	webAuthSessionMaxAge        = 24 * time.Hour
	webAuthSessionCleanInterval = 10 * time.Minute
	webAuthSessionHardCap       = 8192 // 防止高并发下内存膨胀
)

type webAuthSessionEntry struct {
	token     string
	createdAt time.Time
	lastUsed  time.Time
}

type webAuthSessionStore struct {
	mu       sync.RWMutex
	sessions map[string]*webAuthSessionEntry
}

func newWebAuthSessionStore() *webAuthSessionStore {
	return &webAuthSessionStore{
		sessions: make(map[string]*webAuthSessionEntry),
	}
}

func (s *webAuthSessionStore) create(token string) string {
	if s == nil {
		panic("web_auth_session: nil session store")
	}
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		// crypto/rand 失败是不可恢复的系统级错误，绝不能降级为可预测值
		panic(fmt.Sprintf("web_auth_session: crypto/rand.Read failed: %v", err))
	}
	sid := hex.EncodeToString(b)
	now := time.Now()
	s.mu.Lock()
	// 容量保护：超过硬上限时先清理过期条目
	if len(s.sessions) >= webAuthSessionHardCap {
		for k, entry := range s.sessions {
			if now.Sub(entry.createdAt) > webAuthSessionMaxAge {
				delete(s.sessions, k)
			}
		}
		// 清理后仍超限则驱逐最近最少使用的条目（LRU）。
		if len(s.sessions) >= webAuthSessionHardCap {
			var oldestKey string
			var oldestTime time.Time
			for k, entry := range s.sessions {
				lastUsed := entry.lastUsed
				if lastUsed.IsZero() {
					lastUsed = entry.createdAt
				}
				if oldestKey == "" || lastUsed.Before(oldestTime) {
					oldestKey = k
					oldestTime = lastUsed
				}
			}
			if oldestKey != "" {
				delete(s.sessions, oldestKey)
			}
		}
	}
	s.sessions[sid] = &webAuthSessionEntry{token: token, createdAt: now, lastUsed: now}
	s.mu.Unlock()
	return sid
}

func (s *webAuthSessionStore) lookup(sid string) (string, bool) {
	if s == nil {
		return "", false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	entry, ok := s.sessions[sid]
	if !ok {
		return "", false
	}
	if time.Since(entry.createdAt) > webAuthSessionMaxAge {
		delete(s.sessions, sid)
		return "", false
	}
	entry.lastUsed = time.Now()
	return entry.token, true
}

func (s *webAuthSessionStore) delete(sid string) {
	if s == nil {
		return
	}
	s.mu.Lock()
	delete(s.sessions, sid)
	s.mu.Unlock()
}

func (s *webAuthSessionStore) cleanup() {
	if s == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()
	for sid, entry := range s.sessions {
		if now.Sub(entry.createdAt) > webAuthSessionMaxAge {
			delete(s.sessions, sid)
		}
	}
}

func startAuthSessionCleanup(ctx context.Context, store *webAuthSessionStore) {
	safego.Go("web.auth_session_cleanup", func() {
		ticker := time.NewTicker(webAuthSessionCleanInterval)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				store.cleanup()
			case <-ctx.Done():
				return
			}
		}
	})
}
