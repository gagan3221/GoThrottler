package ginThrottler

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// Config holds the configuration for the rate limiter middleware
type Config struct {
	// RequestsPerSecond defines the rate limit (requests per second)
	RequestsPerSecond float64

	// Burst defines the maximum burst size
	Burst int

	// TTL defines how long to keep inactive limiters in memory
	TTL time.Duration

	// KeyFunc extracts the key from the request for rate limiting
	// Default: uses client IP address
	KeyFunc func(*gin.Context) string

	// ErrorHandler is called when rate limit is exceeded
	// Default: returns 429 Too Many Requests
	ErrorHandler func(*gin.Context)

	// SkipFunc determines if rate limiting should be skipped for a request
	// Default: never skip
	SkipFunc func(*gin.Context) bool
}

// DefaultConfig returns a default configuration
func DefaultConfig() Config {
	return Config{
		RequestsPerSecond: 10,
		Burst:             20,
		TTL:               time.Hour,
		KeyFunc:           defaultKeyFunc,
		ErrorHandler:      defaultErrorHandler,
		SkipFunc:          nil,
	}
}

// defaultKeyFunc extracts the client IP as the rate limiting key
func defaultKeyFunc(c *gin.Context) string {
	return c.ClientIP()
}

// defaultErrorHandler returns a 429 status code with a JSON response
func defaultErrorHandler(c *gin.Context) {
	c.JSON(http.StatusTooManyRequests, gin.H{
		"error":   "Too Many Requests",
		"message": "Rate limit exceeded. Please try again later.",
	})
	c.Abort()
}

// Throttle creates a rate limiting middleware with default configuration
func Throttle(rps float64, burst int) gin.HandlerFunc {
	config := DefaultConfig()
	config.RequestsPerSecond = rps
	config.Burst = burst
	return ThrottleWithConfig(config)
}

// ThrottleWithConfig creates a rate limiting middleware with custom configuration
func ThrottleWithConfig(config Config) gin.HandlerFunc {
	// Apply defaults if not set
	if config.KeyFunc == nil {
		config.KeyFunc = defaultKeyFunc
	}
	if config.ErrorHandler == nil {
		config.ErrorHandler = defaultErrorHandler
	}
	if config.TTL == 0 {
		config.TTL = time.Hour
	}

	store := NewStore(config.RequestsPerSecond, config.Burst, config.TTL)

	return func(c *gin.Context) {
		// Check if we should skip rate limiting for this request
		if config.SkipFunc != nil && config.SkipFunc(c) {
			c.Next()
			return
		}

		// Extract the key for rate limiting
		key := config.KeyFunc(c)

		// Get the limiter for this key
		limiter := store.GetLimiter(key)

		// Check if request is allowed
		if !limiter.Allow() {
			config.ErrorHandler(c)
			return
		}

		c.Next()
	}
}

// ThrottleByIP creates a rate limiter based on client IP address
func ThrottleByIP(rps float64, burst int) gin.HandlerFunc {
	return Throttle(rps, burst)
}

// ThrottleByUser creates a rate limiter based on user ID
// Expects a user ID to be set in the context with the key "userID"
func ThrottleByUser(rps float64, burst int) gin.HandlerFunc {
	config := DefaultConfig()
	config.RequestsPerSecond = rps
	config.Burst = burst
	config.KeyFunc = func(c *gin.Context) string {
		if userID, exists := c.Get("userID"); exists {
			return userID.(string)
		}
		// Fallback to IP if user ID is not found
		return c.ClientIP()
	}
	return ThrottleWithConfig(config)
}

// ThrottleByHeader creates a rate limiter based on a specific header value
func ThrottleByHeader(headerName string, rps float64, burst int) gin.HandlerFunc {
	config := DefaultConfig()
	config.RequestsPerSecond = rps
	config.Burst = burst
	config.KeyFunc = func(c *gin.Context) string {
		value := c.GetHeader(headerName)
		if value == "" {
			// Fallback to IP if header is not found
			return c.ClientIP()
		}
		return value
	}
	return ThrottleWithConfig(config)
}

// ThrottleByAPIKey creates a rate limiter based on API key
// Expects API key in "X-API-Key" header
func ThrottleByAPIKey(rps float64, burst int) gin.HandlerFunc {
	return ThrottleByHeader("X-API-Key", rps, burst)
}

