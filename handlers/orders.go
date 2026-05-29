package handlers

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"russ-bassett-orders-api/models"
	"russ-bassett-orders-api/storage"
)

type OrderHandler struct {
	store *storage.Store
}

func NewOrderHandler(store *storage.Store) *OrderHandler {
	return &OrderHandler{store: store}
}

/*
DTO (Request layer)
We separate API input from internal model for safety and flexibility.
*/
type CreateOrderRequest struct {
	ClientName   string `json:"client_name"`
	ProjectType  string `json:"project_type"`
	Status       string `json:"status"`
	DeliveryDate string `json:"delivery_date"`
}

// POST /orders
func (h *OrderHandler) Create(c *gin.Context) {
	var req CreateOrderRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "invalid request body",
			"error":   err.Error(),
		})
		return
	}

	// basic validation
	if req.ClientName == "" || req.ProjectType == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "client_name and project_type are required",
		})
		return
	}

	// validate status
	status := models.OrderStatus(req.Status)
	if status == "" {
		status = models.Pending
	}

	if status != models.Pending &&
		status != models.InProgress &&
		status != models.Completed {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "invalid status (Pending, In Progress, Completed)",
		})
		return
	}

	// parse date safely
	if req.DeliveryDate == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "delivery_date is required",
		})
		return
	}

	parsedDate, err := time.Parse(time.RFC3339, req.DeliveryDate)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "invalid delivery_date format, expected RFC3339",
		})
		return
	}

	order := models.Order{
		ClientName:   req.ClientName,
		ProjectType:  req.ProjectType,
		Status:       status,
		DeliveryDate: parsedDate,
	}

	created := h.store.Create(order)

	c.JSON(http.StatusCreated, created)
}

// GET /orders
func (h *OrderHandler) GetAll(c *gin.Context) {
	statusFilter := c.Query("status")

	orders := h.store.GetAll()

	if statusFilter != "" {
		filtered := make([]models.Order, 0)

		for _, o := range orders {
			if string(o.Status) == statusFilter {
				filtered = append(filtered, o)
			}
		}

		orders = filtered
	}

	c.JSON(http.StatusOK, orders)
}

// GET /orders/:id
func (h *OrderHandler) GetByID(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "invalid id",
		})
		return
	}

	order, err := h.store.Get(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"message": "order not found",
		})
		return
	}

	c.JSON(http.StatusOK, order)
}

// PUT /orders/:id
func (h *OrderHandler) Update(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "invalid_id",
			"message": "Order ID must be a valid integer",
		})
		return
	}

	var req CreateOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "invalid_request",
			"message": "Invalid JSON request body",
		})
		return
	}

	// Get existing order to preserve fields not being updated
	existing, err := h.store.Get(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error":   "not_found",
			"message": "Order not found",
		})
		return
	}

	// Update only provided fields
	if req.ClientName != "" {
		existing.ClientName = req.ClientName
	}
	if req.ProjectType != "" {
		existing.ProjectType = req.ProjectType
	}
	if req.Status != "" {
		status := models.OrderStatus(req.Status)
		if status != models.Pending &&
			status != models.InProgress &&
			status != models.Completed {
			c.JSON(http.StatusBadRequest, gin.H{
				"error":   "invalid_status",
				"message": "Status must be one of: Pending, In Progress, Completed",
			})
			return
		}
		existing.Status = status
	}
	if req.DeliveryDate != "" {
		parsedDate, err := time.Parse(time.RFC3339, req.DeliveryDate)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error":   "invalid_date_format",
				"message": "Delivery date must be in RFC3339 format (e.g., 2026-06-10T00:00:00Z)",
			})
			return
		}
		existing.DeliveryDate = parsedDate
	}

	// Validate required fields are still present
	if existing.ClientName == "" || existing.ProjectType == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "missing_required_fields",
			"message": "Client name and project type are required",
		})
		return
	}

	updated, err := h.store.Update(id, existing)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error":   "not_found",
			"message": "Order not found",
		})
		return
	}

	c.JSON(http.StatusOK, updated)
}

// DELETE /orders/:id
func (h *OrderHandler) Delete(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "invalid id"})
		return
	}

	if err := h.store.Delete(id); err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"message": "order not found",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "deleted successfully",
	})
}
