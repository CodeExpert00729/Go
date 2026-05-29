package routes

import (
	"github.com/gin-gonic/gin"

	"russ-bassett-orders-api/handlers"
	"russ-bassett-orders-api/middleware"
)

func SetupRouter(h *handlers.OrderHandler) *gin.Engine {
	r := gin.Default()

	r.Use(middleware.APIKeyAuth())

	r.POST("/orders", h.Create)
	r.GET("/orders", h.GetAll)
	r.GET("/orders/:id", h.GetByID)
	r.PUT("/orders/:id", h.Update)
	r.DELETE("/orders/:id", h.Delete)

	return r
}
