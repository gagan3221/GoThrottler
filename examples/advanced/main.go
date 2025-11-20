package main

import (
	"time"

	"github.com/gagandeep/ginThrottler"
	"github.com/gin-gonic/gin"
)

// Simulated authentication middleware
func authMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// In a real application, you would validate JWT, session, etc.
		apiKey := c.GetHeader("X-API-Key")
		if apiKey != "" {
			// Set user ID from API key (simplified)
			c.Set("userID", apiKey)
		}
		c.Next()
	}
}

func main() {
	r := gin.Default()

	// Apply authentication middleware
	r.Use(authMiddleware())

	// Custom configuration with skip function
	customConfig := ginThrottler.Config{
		RequestsPerSecond: 5,
		Burst:             10,
		TTL:               30 * time.Minute,
		KeyFunc: func(c *gin.Context) string {
			// Rate limit by user ID if available, otherwise by IP
			if userID, exists := c.Get("userID"); exists {
				return "user:" + userID.(string)
			}
			return "ip:" + c.ClientIP()
		},
		ErrorHandler: func(c *gin.Context) {
			c.JSON(429, gin.H{
				"error":       "Rate limit exceeded",
				"message":     "You have made too many requests. Please try again later.",
				"retry_after": "60s",
			})
			c.Abort()
		},
		SkipFunc: func(c *gin.Context) bool {
			// Skip rate limiting for health check and metrics endpoints
			path := c.Request.URL.Path
			return path == "/health" || path == "/metrics"
		},
	}

	// Public endpoints with strict rate limiting
	public := r.Group("/public")
	public.Use(ginThrottler.Throttle(5, 10))
	{
		public.GET("/info", func(c *gin.Context) {
			c.JSON(200, gin.H{"message": "Public information"})
		})
	}

	// API endpoints with custom configuration
	api := r.Group("/api")
	api.Use(ginThrottler.ThrottleWithConfig(customConfig))
	{
		api.GET("/data", func(c *gin.Context) {
			c.JSON(200, gin.H{
				"data": "This is protected by custom rate limiting",
			})
		})

		api.POST("/submit", func(c *gin.Context) {
			c.JSON(200, gin.H{
				"message": "Data submitted successfully",
			})
		})
	}

	// Admin endpoints with relaxed rate limiting
	admin := r.Group("/admin")
	admin.Use(ginThrottler.ThrottleByAPIKey(100, 200))
	{
		admin.GET("/stats", func(c *gin.Context) {
			c.JSON(200, gin.H{
				"stats": "Admin statistics",
			})
		})
	}

	// Health check endpoint (no rate limiting due to SkipFunc)
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "healthy",
		})
	})

	r.Run(":8080")
}

