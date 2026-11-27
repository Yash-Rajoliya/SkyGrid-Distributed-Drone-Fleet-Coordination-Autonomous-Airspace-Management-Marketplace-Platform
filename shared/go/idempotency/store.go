
package idempotency

import (
	"sync"
	"time"
)

type Entry struct {
	Value     []byte
	ExpiresAt time.Time
}

type Store struct {
	mu      sync.Mutex
	entries map[string]Entry
	ttl     time.Duration
}

func NewStore(ttl time.Duration) *Store {
	if ttl <= 0 {
		ttl = 24 * time.Hour
	}

	return &Store{
		entries: make(map[string]Entry),
		ttl:     ttl,
	}
}

func (s *Store) Get(
	key string,
) ([]byte, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	entry, ok := s.entries[key]
	if !ok {
		return nil, false
	}

	if time.Now().After(entry.ExpiresAt) {
		delete(s.entries, key)
		return nil, false
	}

	return append([]byte(nil), entry.Value...), true
}

func (s *Store) Put(
	key string,
	value []byte,
) bool {
	if key == "" {
		return false
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if entry, ok := s.entries[key]; ok &&
		time.Now().Before(entry.ExpiresAt) {
		return false
	}

	s.entries[key] = Entry{
		Value: append([]byte(nil), value...),
		ExpiresAt: time.Now().Add(s.ttl),
	}

	return true
}

func (s *Store) Delete(key string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.entries, key)
}

func (s *Store) Cleanup(now time.Time) int {
	s.mu.Lock()
	defer s.mu.Unlock()

	removed := 0

	for key, entry := range s.entries {
		if !now.Before(entry.ExpiresAt) {
			delete(s.entries, key)
			removed++
		}
	}

	return removed
}
