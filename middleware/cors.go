package middleware

import (
	"os"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func CORS() gin.HandlerFunc {
	config := cors.DefaultConfig()
	
	// Allow all origins in development, specific origins in production
	if os.Getenv("ENVIRONMENT") == "production" {
		config.AllowOrigins = []string{
			"https://russbassett.com",
			"https://app.russbassett.com",
		}
	} else {
		config.AllowAllOrigins = true
	}
	
	config.AllowMethods = []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"}
	config.AllowHeaders = []string{
		"Origin",
		"Content-Type",
		"Accept",
		"Authorization",
		"X-API-Key",
	}
	config.ExposeHeaders = []string{"Content-Length"}
	config.AllowCredentials = true
	config.MaxAge = 86400 // 24 hours

	return cors.New(config)
}