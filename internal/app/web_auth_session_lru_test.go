package app

import (
	"testing"
	"time"
)

func TestSessionStoreLRUEviction(t *testing.T) {
	store := &webAuthSessionStore{
		sessions: make(map[string]*webAuthSessionEntry),
	}

	for i := 0; i < webAuthSessionHardCap; i++ {
		sid := store.create("token")
		if sid == "" {
			t.Fatalf("create() returned empty at iteration %d", i)
		}
	}

	if len(store.sessions) != webAuthSessionHardCap {
		t.Fatalf("expected %d sessions, got %d", webAuthSessionHardCap, len(store.sessions))
	}

	sid := store.create("new_token")
	if sid == "" {
		t.Fatal("create() should succeed with LRU eviction")
	}

	if len(store.sessions) != webAuthSessionHardCap {
		t.Fatalf("expected %d sessions after eviction, got %d", webAuthSessionHardCap, len(store.sessions))
	}

	entry, ok := store.lookup(sid)
	if !ok || entry != "new_token" {
		t.Fatal("new session should be lookupable")
	}
}

func TestSessionStoreExpiredCleanup(t *testing.T) {
	store := &webAuthSessionStore{
		sessions: make(map[string]*webAuthSessionEntry),
	}

	sid := store.create("token1")
	if sid == "" {
		t.Fatal("create() failed")
	}

	store.mu.Lock()
	if entry, ok := store.sessions[sid]; ok {
		entry.createdAt = time.Now().Add(-webAuthSessionMaxAge - time.Second)
	}
	store.mu.Unlock()

	_, ok := store.lookup(sid)
	if ok {
		t.Fatal("expired session should not be found")
	}
}
