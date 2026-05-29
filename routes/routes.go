package routes

import (
	"time"

	"github.com/gin-gonic/gin"

	"russ-bassett-orders-api/handlers"
	"russ-bassett-orders-api/middleware"
)

func SetupRouter(h *handlers.OrderHandler) *gin.Engine {
	r := gin.Default()

	// Health check endpoint (no auth required)
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":    "healthy",
			"timestamp": time.Now().UTC().Format(time.RFC3339),
			"service":   "orders-api",
			"version":   "1.0.0",
		})
	})

	// Apply authentication middleware to all other routes
	api := r.Group("/")
	api.Use(middleware.APIKeyAuth())

	api.POST("/orders", h.Create)
	api.GET("/orders", h.GetAll)
	api.GET("/orders/:id", h.GetByID)
	api.PUT("/orders/:id", h.Update)
	api.DELETE("/orders/:id", h.Delete)

	return r
}
