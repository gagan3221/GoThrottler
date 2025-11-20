package ginThrottler

import (
	"sync"
	"time"

	"golang.org/x/time/rate"
)

// Limiter represents a rate limiter with token bucket algorithm
type Limiter struct {
	limiter  *rate.Limiter
	lastSeen time.Time
}

// Store manages multiple rate limiters
type Store struct {
	limiters map[string]*Limiter
	mu       sync.RWMutex
	rate     rate.Limit
	burst    int
	ttl      time.Duration
}

// NewStore creates a new rate limiter store
// rps: requests per second allowed
// burst: maximum burst size
// ttl: time to live for inactive limiters (cleanup)
func NewStore(rps float64, burst int, ttl time.Duration) *Store {
	store := &Store{
		limiters: make(map[string]*Limiter),
		rate:     rate.Limit(rps),
		burst:    burst,
		ttl:      ttl,
	}

	// Start cleanup goroutine
	go store.cleanupLoop()

	return store
}

// GetLimiter returns a rate limiter for the given key
func (s *Store) GetLimiter(key string) *rate.Limiter {
	s.mu.Lock()
	defer s.mu.Unlock()

	limiter, exists := s.limiters[key]
	if !exists {
		limiter = &Limiter{
			limiter:  rate.NewLimiter(s.rate, s.burst),
			lastSeen: time.Now(),
		}
		s.limiters[key] = limiter
	} else {
		limiter.lastSeen = time.Now()
	}

	return limiter.limiter
}

// cleanupLoop removes inactive limiters periodically
func (s *Store) cleanupLoop() {
	ticker := time.NewTicker(s.ttl)
	defer ticker.Stop()

	for range ticker.C {
		s.cleanup()
	}
}

// cleanup removes limiters that haven't been used recently
func (s *Store) cleanup() {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now()
	for key, limiter := range s.limiters {
		if now.Sub(limiter.lastSeen) > s.ttl {
			delete(s.limiters, key)
		}
	}
}

// Count returns the number of active limiters
func (s *Store) Count() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.limiters)
}

// Clear removes all limiters from the store
func (s *Store) Clear() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.limiters = make(map[string]*Limiter)
}

