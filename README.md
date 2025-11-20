# ginThrottler

A flexible and efficient rate limiter middleware for the Gin web framework in Go. Implements the token bucket algorithm for smooth rate limiting with multiple strategies.

## Features

- 🚀 **Token Bucket Algorithm**: Efficient and smooth rate limiting
- 🎯 **Multiple Strategies**: Rate limit by IP, User ID, API Key, or custom keys
- 🧹 **Automatic Cleanup**: Removes inactive limiters to prevent memory leaks
- ⚙️ **Highly Configurable**: Customize rate limits, burst sizes, and error handlers
- 🔧 **Easy Integration**: Simple middleware integration with Gin
- 🎨 **Custom Key Functions**: Define your own rate limiting logic

## Installation

```bash
go get github.com/gagandeep/ginThrottler
```

## Quick Start

### Basic Usage (Rate Limit by IP)

```go
package main

import (
    "github.com/gin-gonic/gin"
    "github.com/gagandeep/ginThrottler"
)

func main() {
    r := gin.Default()
    
    // Allow 10 requests per second with a burst of 20
    r.Use(ginThrottler.Throttle(10, 20))
    
    r.GET("/api/data", func(c *gin.Context) {
        c.JSON(200, gin.H{"message": "Success"})
    })
    
    r.Run(":8080")
}
```

## Usage Examples

### 1. Rate Limit by IP Address (Default)

```go
// Allow 5 requests per second, burst of 10
r.Use(ginThrottler.ThrottleByIP(5, 10))
```

### 2. Rate Limit by User ID

```go
// First, set the userID in context (e.g., in an auth middleware)
authMiddleware := func(c *gin.Context) {
    // Your authentication logic here
    userID := "user123" // Extract from JWT, session, etc.
    c.Set("userID", userID)
    c.Next()
}

r.Use(authMiddleware)
r.Use(ginThrottler.ThrottleByUser(10, 20))
```

### 3. Rate Limit by API Key

```go
// Expects API key in "X-API-Key" header
r.Use(ginThrottler.ThrottleByAPIKey(100, 200))
```

### 4. Rate Limit by Custom Header

```go
// Rate limit by any custom header
r.Use(ginThrottler.ThrottleByHeader("X-Client-ID", 50, 100))
```

### 5. Custom Configuration

```go
config := ginThrottler.Config{
    RequestsPerSecond: 20,
    Burst:             40,
    TTL:               30 * time.Minute,
    
    // Custom key extraction function
    KeyFunc: func(c *gin.Context) string {
        // Rate limit by combination of IP and User-Agent
        return c.ClientIP() + ":" + c.GetHeader("User-Agent")
    },
    
    // Custom error handler
    ErrorHandler: func(c *gin.Context) {
        c.JSON(429, gin.H{
            "error": "Rate limit exceeded",
            "retry_after": "60s",
        })
        c.Abort()
    },
    
    // Skip rate limiting for certain requests
    SkipFunc: func(c *gin.Context) bool {
        // Don't rate limit health check endpoints
        return c.Request.URL.Path == "/health"
    },
}

r.Use(ginThrottler.ThrottleWithConfig(config))
```

### 6. Different Limits for Different Routes

```go
r := gin.Default()

// Strict limit for authentication endpoints
auth := r.Group("/auth")
auth.Use(ginThrottler.Throttle(5, 10))
{
    auth.POST("/login", loginHandler)
    auth.POST("/register", registerHandler)
}

// More relaxed limit for API endpoints
api := r.Group("/api")
api.Use(ginThrottler.Throttle(50, 100))
{
    api.GET("/users", getUsersHandler)
    api.GET("/posts", getPostsHandler)
}

// No rate limit for public content
r.GET("/public/*path", publicContentHandler)
```

## Configuration Options

### Config Struct

```go
type Config struct {
    // RequestsPerSecond defines the rate limit (requests per second)
    RequestsPerSecond float64

    // Burst defines the maximum burst size
    Burst int

    // TTL defines how long to keep inactive limiters in memory
    TTL time.Duration

    // KeyFunc extracts the key from the request for rate limiting
    KeyFunc func(*gin.Context) string

    // ErrorHandler is called when rate limit is exceeded
    ErrorHandler func(*gin.Context)

    // SkipFunc determines if rate limiting should be skipped for a request
    SkipFunc func(*gin.Context) bool
}
```

### Default Values

- **RequestsPerSecond**: 10
- **Burst**: 20
- **TTL**: 1 hour
- **KeyFunc**: Uses client IP address
- **ErrorHandler**: Returns 429 with JSON error message
- **SkipFunc**: nil (never skip)

## How It Works

### Token Bucket Algorithm

The rate limiter uses the token bucket algorithm:

1. Each client (identified by key) has a bucket with a maximum capacity (burst size)
2. Tokens are added to the bucket at a constant rate (requests per second)
3. Each request consumes one token
4. If the bucket is empty, the request is rejected with a 429 status code
5. Burst allows clients to make multiple requests quickly if they have accumulated tokens

### Memory Management

- Inactive limiters are automatically cleaned up after the TTL period
- This prevents memory leaks for applications with many unique clients
- The cleanup runs periodically in a background goroutine

## API Reference

### Functions

#### `Throttle(rps float64, burst int) gin.HandlerFunc`
Creates a basic rate limiter middleware using client IP as the key.

#### `ThrottleByIP(rps float64, burst int) gin.HandlerFunc`
Alias for `Throttle`. Rate limits by client IP address.

#### `ThrottleByUser(rps float64, burst int) gin.HandlerFunc`
Rate limits by user ID. Expects `userID` to be set in the Gin context.

#### `ThrottleByAPIKey(rps float64, burst int) gin.HandlerFunc`
Rate limits by API key from the `X-API-Key` header.

#### `ThrottleByHeader(headerName string, rps float64, burst int) gin.HandlerFunc`
Rate limits by a custom header value.

#### `ThrottleWithConfig(config Config) gin.HandlerFunc`
Creates a rate limiter with full custom configuration.

#### `DefaultConfig() Config`
Returns the default configuration.

## Best Practices

1. **Choose appropriate rate limits**: Consider your server capacity and expected traffic
2. **Set burst higher than rate**: Allow for legitimate burst traffic (typically 2x the rate)
3. **Use different limits for different endpoints**: Protect sensitive endpoints more strictly
4. **Monitor your rate limits**: Log when clients hit limits to adjust as needed
5. **Combine with authentication**: Rate limit authenticated users differently than anonymous users
6. **Consider distributed systems**: For multiple servers, consider using Redis-backed rate limiting

## Performance

- **Memory efficient**: Automatic cleanup of inactive limiters
- **Thread-safe**: Uses sync.RWMutex for concurrent access
- **Fast**: O(1) lookup time for limiters
- **Low overhead**: Minimal impact on request latency

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

## License

MIT License

## Author

Gagandeep Singh

## Acknowledgments

- Built with [Gin Web Framework](https://github.com/gin-gonic/gin)
- Uses [golang.org/x/time/rate](https://pkg.go.dev/golang.org/x/time/rate) for token bucket implementation

