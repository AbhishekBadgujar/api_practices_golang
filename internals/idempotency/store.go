package idempotency

import (
	"sync"
	"time"
)

const ttl = 24 * time.Hour

type CachedResponse struct {
	StatusCode int
	Body       []byte
}

type Store struct {
	mu      sync.RWMutex
	entries map[string]cachedEntry
}

type cachedEntry struct {
	CachedResponse
	expiresAt time.Time
}

func NewStore() *Store {
	s := &Store{entries: make(map[string]cachedEntry)}
	go s.cleanup()
	return s
}

func (s *Store) Get(key string) (CachedResponse, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	e, ok := s.entries[key]
	if !ok || time.Now().After(e.expiresAt) {
		return CachedResponse{}, false
	}
	return e.CachedResponse, true
}

func (s *Store) Set(key string, resp CachedResponse) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.entries[key] = cachedEntry{
		CachedResponse: resp,
		expiresAt:      time.Now().Add(ttl),
	}
}

func (s *Store) cleanup() {
	ticker := time.NewTicker(time.Hour)
	for range ticker.C {
		s.mu.Lock()
		for k, e := range s.entries {
			if time.Now().After(e.expiresAt) {
				delete(s.entries, k)
			}
		}
		s.mu.Unlock()
	}
}
