package app

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"sync"
	"time"

	"github.com/alaric-ai/alaric/internal/safego"
)

const (
	webAuthSessionMaxAge       = 24 * time.Hour
	webAuthSessionCleanInterval = 10 * time.Minute
)

type webAuthSessionEntry struct {
	token     string
	createdAt time.Time
}

type webAuthSessionStore struct {
	mu       sync.RWMutex
	sessions map[string]*webAuthSessionEntry
}

var globalAuthSessionStore = &webAuthSessionStore{
	sessions: make(map[string]*webAuthSessionEntry),
}

func (s *webAuthSessionStore) create(token string) string {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		now := time.Now().UnixNano()
		for i := 0; i < 32; i++ {
			b[i] = byte(now >> (i * 8))
		}
	}
	sid := hex.EncodeToString(b)
	s.mu.Lock()
	s.sessions[sid] = &webAuthSessionEntry{token: token, createdAt: time.Now()}
	s.mu.Unlock()
	return sid
}

func (s *webAuthSessionStore) lookup(sid string) (string, bool) {
	s.mu.RLock()
	entry, ok := s.sessions[sid]
	s.mu.RUnlock()
	if !ok {
		return "", false
	}
	if time.Since(entry.createdAt) > webAuthSessionMaxAge {
		s.delete(sid)
		return "", false
	}
	return entry.token, true
}

func (s *webAuthSessionStore) delete(sid string) {
	s.mu.Lock()
	delete(s.sessions, sid)
	s.mu.Unlock()
}

func (s *webAuthSessionStore) cleanup() {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()
	for sid, entry := range s.sessions {
		if now.Sub(entry.createdAt) > webAuthSessionMaxAge {
			delete(s.sessions, sid)
		}
	}
}

func startAuthSessionCleanup(ctx context.Context) {
	safego.Go("web.auth_session_cleanup", func() {
		ticker := time.NewTicker(webAuthSessionCleanInterval)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				globalAuthSessionStore.cleanup()
			case <-ctx.Done():
				return
			}
		}
	})
}
