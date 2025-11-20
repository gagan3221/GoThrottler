package main

import (
	"github.com/gagandeep/ginThrottler"
	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	// Very strict rate limiting for authentication endpoints
	auth := r.Group("/auth")
	auth.Use(ginThrottler.ThrottleByIP(3, 5)) // 3 req/sec, burst of 5
	{
		auth.POST("/login", func(c *gin.Context) {
			c.JSON(200, gin.H{"message": "Login successful"})
		})

		auth.POST("/register", func(c *gin.Context) {
			c.JSON(200, gin.H{"message": "Registration successful"})
		})

		auth.POST("/forgot-password", func(c *gin.Context) {
			c.JSON(200, gin.H{"message": "Password reset email sent"})
		})
	}

	// Moderate rate limiting for API endpoints
	api := r.Group("/api")
	api.Use(ginThrottler.ThrottleByIP(20, 40)) // 20 req/sec, burst of 40
	{
		api.GET("/users", func(c *gin.Context) {
			c.JSON(200, gin.H{"users": []string{"user1", "user2"}})
		})

		api.GET("/posts", func(c *gin.Context) {
			c.JSON(200, gin.H{"posts": []string{"post1", "post2"}})
		})

		api.POST("/posts", func(c *gin.Context) {
			c.JSON(201, gin.H{"message": "Post created"})
		})
	}

	// Strict rate limiting for search (resource intensive)
	search := r.Group("/search")
	search.Use(ginThrottler.ThrottleByIP(5, 10)) // 5 req/sec, burst of 10
	{
		search.GET("/", func(c *gin.Context) {
			query := c.Query("q")
			c.JSON(200, gin.H{
				"query":   query,
				"results": []string{"result1", "result2"},
			})
		})
	}

	// No rate limiting for static content
	r.Static("/static", "./static")

	// No rate limiting for health check
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	r.Run(":8080")
}

