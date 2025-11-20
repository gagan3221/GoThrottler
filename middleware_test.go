package ginThrottler

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func init() {
	gin.SetMode(gin.TestMode)
}

func TestThrottle(t *testing.T) {
	r := gin.New()
	r.Use(Throttle(2, 2)) // 2 req/sec, burst of 2

	r.GET("/test", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "ok"})
	})

	// First two requests should succeed
	for i := 0; i < 2; i++ {
		req := httptest.NewRequest("GET", "/test", nil)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		if w.Code != 200 {
			t.Errorf("Request %d: expected status 200, got %d", i+1, w.Code)
		}
	}

	// Third request should be rate limited
	req := httptest.NewRequest("GET", "/test", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != 429 {
		t.Errorf("Expected status 429, got %d", w.Code)
	}
}

func TestThrottleByIP(t *testing.T) {
	r := gin.New()
	r.Use(ThrottleByIP(1, 1))

	r.GET("/test", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "ok"})
	})

	// First request from IP1
	req1 := httptest.NewRequest("GET", "/test", nil)
	req1.RemoteAddr = "192.168.1.1:1234"
	w1 := httptest.NewRecorder()
	r.ServeHTTP(w1, req1)

	if w1.Code != 200 {
		t.Errorf("First request from IP1: expected status 200, got %d", w1.Code)
	}

	// Second request from IP1 should be blocked
	req2 := httptest.NewRequest("GET", "/test", nil)
	req2.RemoteAddr = "192.168.1.1:1234"
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, req2)

	if w2.Code != 429 {
		t.Errorf("Second request from IP1: expected status 429, got %d", w2.Code)
	}

	// First request from IP2 should succeed (different IP)
	req3 := httptest.NewRequest("GET", "/test", nil)
	req3.RemoteAddr = "192.168.1.2:1234"
	w3 := httptest.NewRecorder()
	r.ServeHTTP(w3, req3)

	if w3.Code != 200 {
		t.Errorf("First request from IP2: expected status 200, got %d", w3.Code)
	}
}

func TestThrottleByUser(t *testing.T) {
	r := gin.New()

	// Middleware to set user ID
	r.Use(func(c *gin.Context) {
		userID := c.GetHeader("X-User-ID")
		if userID != "" {
			c.Set("userID", userID)
		}
		c.Next()
	})

	r.Use(ThrottleByUser(1, 1))

	r.GET("/test", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "ok"})
	})

	// First request from user1
	req1 := httptest.NewRequest("GET", "/test", nil)
	req1.Header.Set("X-User-ID", "user1")
	w1 := httptest.NewRecorder()
	r.ServeHTTP(w1, req1)

	if w1.Code != 200 {
		t.Errorf("First request from user1: expected status 200, got %d", w1.Code)
	}

	// Second request from user1 should be blocked
	req2 := httptest.NewRequest("GET", "/test", nil)
	req2.Header.Set("X-User-ID", "user1")
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, req2)

	if w2.Code != 429 {
		t.Errorf("Second request from user1: expected status 429, got %d", w2.Code)
	}

	// First request from user2 should succeed
	req3 := httptest.NewRequest("GET", "/test", nil)
	req3.Header.Set("X-User-ID", "user2")
	w3 := httptest.NewRecorder()
	r.ServeHTTP(w3, req3)

	if w3.Code != 200 {
		t.Errorf("First request from user2: expected status 200, got %d", w3.Code)
	}
}

func TestThrottleByAPIKey(t *testing.T) {
	r := gin.New()
	r.Use(ThrottleByAPIKey(1, 1))

	r.GET("/test", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "ok"})
	})

	// First request with API key
	req1 := httptest.NewRequest("GET", "/test", nil)
	req1.Header.Set("X-API-Key", "key123")
	w1 := httptest.NewRecorder()
	r.ServeHTTP(w1, req1)

	if w1.Code != 200 {
		t.Errorf("First request: expected status 200, got %d", w1.Code)
	}

	// Second request with same API key should be blocked
	req2 := httptest.NewRequest("GET", "/test", nil)
	req2.Header.Set("X-API-Key", "key123")
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, req2)

	if w2.Code != 429 {
		t.Errorf("Second request: expected status 429, got %d", w2.Code)
	}

	// Request with different API key should succeed
	req3 := httptest.NewRequest("GET", "/test", nil)
	req3.Header.Set("X-API-Key", "key456")
	w3 := httptest.NewRecorder()
	r.ServeHTTP(w3, req3)

	if w3.Code != 200 {
		t.Errorf("Request with different key: expected status 200, got %d", w3.Code)
	}
}

func TestThrottleByHeader(t *testing.T) {
	r := gin.New()
	r.Use(ThrottleByHeader("X-Custom-Header", 1, 1))

	r.GET("/test", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "ok"})
	})

	// First request
	req1 := httptest.NewRequest("GET", "/test", nil)
	req1.Header.Set("X-Custom-Header", "value1")
	w1 := httptest.NewRecorder()
	r.ServeHTTP(w1, req1)

	if w1.Code != 200 {
		t.Errorf("First request: expected status 200, got %d", w1.Code)
	}

	// Second request with same header should be blocked
	req2 := httptest.NewRequest("GET", "/test", nil)
	req2.Header.Set("X-Custom-Header", "value1")
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, req2)

	if w2.Code != 429 {
		t.Errorf("Second request: expected status 429, got %d", w2.Code)
	}
}

func TestThrottleWithConfig(t *testing.T) {
	customErrorCalled := false

	config := Config{
		RequestsPerSecond: 1,
		Burst:             1,
		TTL:               time.Minute,
		KeyFunc: func(c *gin.Context) string {
			return "custom-key"
		},
		ErrorHandler: func(c *gin.Context) {
			customErrorCalled = true
			c.JSON(429, gin.H{"custom": "error"})
			c.Abort()
		},
		SkipFunc: func(c *gin.Context) bool {
			return c.Request.URL.Path == "/skip"
		},
	}

	r := gin.New()
	r.Use(ThrottleWithConfig(config))

	r.GET("/test", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "ok"})
	})

	r.GET("/skip", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "skipped"})
	})

	// First request should succeed
	req1 := httptest.NewRequest("GET", "/test", nil)
	w1 := httptest.NewRecorder()
	r.ServeHTTP(w1, req1)

	if w1.Code != 200 {
		t.Errorf("First request: expected status 200, got %d", w1.Code)
	}

	// Second request should be blocked with custom error
	req2 := httptest.NewRequest("GET", "/test", nil)
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, req2)

	if w2.Code != 429 {
		t.Errorf("Second request: expected status 429, got %d", w2.Code)
	}

	if !customErrorCalled {
		t.Error("Custom error handler was not called")
	}

	// Skipped endpoint should not be rate limited
	for i := 0; i < 5; i++ {
		req := httptest.NewRequest("GET", "/skip", nil)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		if w.Code != 200 {
			t.Errorf("Skipped request %d: expected status 200, got %d", i+1, w.Code)
		}
	}
}

func TestDefaultConfig(t *testing.T) {
	config := DefaultConfig()

	if config.RequestsPerSecond != 10 {
		t.Errorf("Expected RequestsPerSecond 10, got %v", config.RequestsPerSecond)
	}

	if config.Burst != 20 {
		t.Errorf("Expected Burst 20, got %d", config.Burst)
	}

	if config.TTL != time.Hour {
		t.Errorf("Expected TTL 1 hour, got %v", config.TTL)
	}

	if config.KeyFunc == nil {
		t.Error("Expected KeyFunc to be set")
	}

	if config.ErrorHandler == nil {
		t.Error("Expected ErrorHandler to be set")
	}
}

func TestCustomKeyFunc(t *testing.T) {
	config := Config{
		RequestsPerSecond: 1,
		Burst:             1,
		TTL:               time.Minute,
		KeyFunc: func(c *gin.Context) string {
			// Combine IP and User-Agent
			return c.ClientIP() + ":" + c.GetHeader("User-Agent")
		},
	}

	r := gin.New()
	r.Use(ThrottleWithConfig(config))

	r.GET("/test", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "ok"})
	})

	// First request with User-Agent A
	req1 := httptest.NewRequest("GET", "/test", nil)
	req1.Header.Set("User-Agent", "AgentA")
	w1 := httptest.NewRecorder()
	r.ServeHTTP(w1, req1)

	if w1.Code != 200 {
		t.Errorf("First request with AgentA: expected status 200, got %d", w1.Code)
	}

	// Second request with same User-Agent should be blocked
	req2 := httptest.NewRequest("GET", "/test", nil)
	req2.Header.Set("User-Agent", "AgentA")
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, req2)

	if w2.Code != 429 {
		t.Errorf("Second request with AgentA: expected status 429, got %d", w2.Code)
	}

	// Request with different User-Agent should succeed
	req3 := httptest.NewRequest("GET", "/test", nil)
	req3.Header.Set("User-Agent", "AgentB")
	w3 := httptest.NewRecorder()
	r.ServeHTTP(w3, req3)

	if w3.Code != 200 {
		t.Errorf("First request with AgentB: expected status 200, got %d", w3.Code)
	}
}

func TestBurstAllowance(t *testing.T) {
	r := gin.New()
	r.Use(Throttle(1, 5)) // 1 req/sec, burst of 5

	r.GET("/test", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "ok"})
	})

	// Should allow 5 requests immediately (burst)
	for i := 0; i < 5; i++ {
		req := httptest.NewRequest("GET", "/test", nil)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		if w.Code != 200 {
			t.Errorf("Burst request %d: expected status 200, got %d", i+1, w.Code)
		}
	}

	// 6th request should be blocked
	req := httptest.NewRequest("GET", "/test", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != 429 {
		t.Errorf("Request after burst: expected status 429, got %d", w.Code)
	}
}

