package middleware

import (
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/time/rate"
)

// RateLimitMiddleware creates a rate limiter middleware
func RateLimitMiddleware(requestsPerSecond int, burst int) gin.HandlerFunc {
	limiter := rate.NewLimiter(rate.Limit(requestsPerSecond), burst)

	return func(c *gin.Context) {
		if !limiter.Allow() {
			c.JSON(429, gin.H{
				"error":   "rate_limit_exceeded",
				"message": "Too many requests, please try again later",
			})
			c.Abort()
			return
		}
		c.Next()
	}
}

// DefaultRateLimit returns a rate limiter with sensible defaults
func DefaultRateLimit() gin.HandlerFunc {
	// 100 requests per second with a burst of 50
	return RateLimitMiddleware(100, 50)
}

// StrictRateLimit returns a stricter rate limiter for sensitive endpoints
func StrictRateLimit() gin.HandlerFunc {
	// 10 requests per second with a burst of 5
	return RateLimitMiddleware(10, 5)
}