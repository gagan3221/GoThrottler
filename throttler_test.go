package ginThrottler

import (
	"testing"
	"time"
)

func TestNewStore(t *testing.T) {
	store := NewStore(10, 20, time.Minute)
	if store == nil {
		t.Fatal("NewStore returned nil")
	}

	if store.rate != 10 {
		t.Errorf("Expected rate 10, got %v", store.rate)
	}

	if store.burst != 20 {
		t.Errorf("Expected burst 20, got %d", store.burst)
	}

	if store.ttl != time.Minute {
		t.Errorf("Expected TTL 1 minute, got %v", store.ttl)
	}
}

func TestGetLimiter(t *testing.T) {
	store := NewStore(10, 20, time.Minute)

	// Get limiter for first time
	limiter1 := store.GetLimiter("test-key")
	if limiter1 == nil {
		t.Fatal("GetLimiter returned nil")
	}

	// Get same limiter again
	limiter2 := store.GetLimiter("test-key")
	if limiter2 == nil {
		t.Fatal("GetLimiter returned nil on second call")
	}

	// Should be the same limiter instance
	if limiter1 != limiter2 {
		t.Error("Expected same limiter instance for same key")
	}

	// Get different limiter
	limiter3 := store.GetLimiter("different-key")
	if limiter3 == nil {
		t.Fatal("GetLimiter returned nil for different key")
	}

	if limiter1 == limiter3 {
		t.Error("Expected different limiter instances for different keys")
	}
}

func TestStoreCount(t *testing.T) {
	store := NewStore(10, 20, time.Minute)

	if store.Count() != 0 {
		t.Errorf("Expected count 0, got %d", store.Count())
	}

	store.GetLimiter("key1")
	if store.Count() != 1 {
		t.Errorf("Expected count 1, got %d", store.Count())
	}

	store.GetLimiter("key2")
	if store.Count() != 2 {
		t.Errorf("Expected count 2, got %d", store.Count())
	}

	// Getting same key shouldn't increase count
	store.GetLimiter("key1")
	if store.Count() != 2 {
		t.Errorf("Expected count 2, got %d", store.Count())
	}
}

func TestStoreClear(t *testing.T) {
	store := NewStore(10, 20, time.Minute)

	store.GetLimiter("key1")
	store.GetLimiter("key2")
	store.GetLimiter("key3")

	if store.Count() != 3 {
		t.Errorf("Expected count 3, got %d", store.Count())
	}

	store.Clear()

	if store.Count() != 0 {
		t.Errorf("Expected count 0 after clear, got %d", store.Count())
	}
}

func TestStoreCleanup(t *testing.T) {
	// Use short TTL for testing
	store := NewStore(10, 20, 100*time.Millisecond)

	store.GetLimiter("key1")
	store.GetLimiter("key2")

	if store.Count() != 2 {
		t.Errorf("Expected count 2, got %d", store.Count())
	}

	// Wait for TTL to expire
	time.Sleep(150 * time.Millisecond)

	// Trigger cleanup manually
	store.cleanup()

	if store.Count() != 0 {
		t.Errorf("Expected count 0 after cleanup, got %d", store.Count())
	}
}

func TestRateLimiting(t *testing.T) {
	// Create a limiter that allows 2 requests per second with burst of 2
	store := NewStore(2, 2, time.Minute)
	limiter := store.GetLimiter("test-key")

	// First 2 requests should succeed (burst)
	if !limiter.Allow() {
		t.Error("First request should be allowed")
	}
	if !limiter.Allow() {
		t.Error("Second request should be allowed")
	}

	// Third request should be blocked
	if limiter.Allow() {
		t.Error("Third request should be blocked")
	}

	// Wait for tokens to refill
	time.Sleep(600 * time.Millisecond)

	// Should allow one more request
	if !limiter.Allow() {
		t.Error("Request after waiting should be allowed")
	}
}

func TestMultipleKeys(t *testing.T) {
	store := NewStore(1, 1, time.Minute)

	limiter1 := store.GetLimiter("key1")
	limiter2 := store.GetLimiter("key2")

	// Each key should have its own limit
	if !limiter1.Allow() {
		t.Error("First request for key1 should be allowed")
	}
	if !limiter2.Allow() {
		t.Error("First request for key2 should be allowed")
	}

	// Both should be blocked now
	if limiter1.Allow() {
		t.Error("Second request for key1 should be blocked")
	}
	if limiter2.Allow() {
		t.Error("Second request for key2 should be blocked")
	}
}

func TestLastSeenUpdate(t *testing.T) {
	store := NewStore(10, 20, time.Minute)

	store.GetLimiter("test-key")

	store.mu.RLock()
	limiter := store.limiters["test-key"]
	firstSeen := limiter.lastSeen
	store.mu.RUnlock()

	time.Sleep(10 * time.Millisecond)

	store.GetLimiter("test-key")

	store.mu.RLock()
	limiter = store.limiters["test-key"]
	secondSeen := limiter.lastSeen
	store.mu.RUnlock()

	if !secondSeen.After(firstSeen) {
		t.Error("lastSeen should be updated on subsequent access")
	}
}

