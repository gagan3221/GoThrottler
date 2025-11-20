package main

import (
	"github.com/gagandeep/ginThrottler"
	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	// Apply rate limiting: 10 requests per second with burst of 20
	r.Use(ginThrottler.Throttle(10, 20))

	r.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "Hello! This endpoint is rate limited.",
		})
	})

	r.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "pong",
		})
	})

	r.Run(":8080")
}

