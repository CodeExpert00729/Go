package middleware

import (
	"os"

	"github.com/gin-gonic/gin"
)

func APIKeyAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		key := c.GetHeader("X-API-Key")
		expectedKey := getAPIKey()

		if key != expectedKey {
			c.JSON(401, gin.H{
				"error":   "unauthorized",
				"message": "Invalid or missing API key",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

func getAPIKey() string {
	if key := os.Getenv("API_KEY"); key != "" {
		return key
	}
	return "secret123" // default for development
}
