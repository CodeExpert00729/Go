package tests

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"

	"russ-bassett-orders-api/handlers"
	"russ-bassett-orders-api/models"
	"russ-bassett-orders-api/storage"
)

func setupTest() (*handlers.OrderHandler, *gin.Engine) {
	store := storage.NewStore()
	handler := handlers.NewOrderHandler(store)

	gin.SetMode(gin.TestMode)
	r := gin.New()
	
	// Setup routes without auth for testing
	r.POST("/orders", handler.Create)
	r.GET("/orders", handler.GetAll)
	r.GET("/orders/:id", handler.GetByID)
	r.PUT("/orders/:id", handler.Update)
	r.DELETE("/orders/:id", handler.Delete)

	return handler, r
}

func TestCreateOrder(t *testing.T) {
	_, r := setupTest()

	orderData := map[string]string{
		"client_name":   "Test Client",
		"project_type":  "Test Project",
		"status":        "Pending",
		"delivery_date": "2026-12-31T00:00:00Z",
	}

	jsonData, _ := json.Marshal(orderData)

	req, _ := http.NewRequest("POST", "/orders", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)

	var response models.Order
	json.Unmarshal(w.Body.Bytes(), &response)

	assert.Equal(t, "Test Client", response.ClientName)
	assert.Equal(t, "Test Project", response.ProjectType)
	assert.Equal(t, models.Pending, response.Status)
	assert.NotZero(t, response.ID)
}

func TestCreateOrderMissingFields(t *testing.T) {
	_, r := setupTest()

	orderData := map[string]string{
		"client_name": "", // Empty client name
		"project_type": "Test Project",
		"status":       "Pending",
		"delivery_date": "2026-12-31T00:00:00Z",
	}

	jsonData, _ := json.Marshal(orderData)

	req, _ := http.NewRequest("POST", "/orders", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestGetAllOrders(t *testing.T) {
	handler, r := setupTest()

	// First create an order
	order := models.Order{
		ClientName:   "Test Client",
		ProjectType:  "Test Project",
		Status:       models.Pending,
		DeliveryDate: time.Now().AddDate(0, 1, 0),
	}
	handler.Store().Create(order)

	req, _ := http.NewRequest("GET", "/orders", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var orders []models.Order
	json.Unmarshal(w.Body.Bytes(), &orders)

	assert.Greater(t, len(orders), 0)
}

func TestGetOrderByID(t *testing.T) {
	handler, r := setupTest()

	// Create an order first
	order := models.Order{
		ClientName:   "Test Client",
		ProjectType:  "Test Project",
		Status:       models.Pending,
		DeliveryDate: time.Now().AddDate(0, 1, 0),
	}
	created := handler.Store().Create(order)

	req, _ := http.NewRequest("GET", "/orders/"+string(rune(created.ID)), nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response models.Order
	json.Unmarshal(w.Body.Bytes(), &response)

	assert.Equal(t, created.ID, response.ID)
	assert.Equal(t, "Test Client", response.ClientName)
}

func TestGetOrderByIDNotFound(t *testing.T) {
	_, r := setupTest()

	req, _ := http.NewRequest("GET", "/orders/999", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestUpdateOrder(t *testing.T) {
	handler, r := setupTest()

	// Create an order first
	order := models.Order{
		ClientName:   "Original Client",
		ProjectType:  "Original Project",
		Status:       models.Pending,
		DeliveryDate: time.Now().AddDate(0, 1, 0),
	}
	created := handler.Store().Create(order)

	updateData := map[string]string{
		"client_name":   "Updated Client",
		"project_type":  "Updated Project",
		"status":        "In Progress",
		"delivery_date": "2026-12-31T00:00:00Z",
	}

	jsonData, _ := json.Marshal(updateData)

	req, _ := http.NewRequest("PUT", "/orders/"+string(rune(created.ID)), bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response models.Order
	json.Unmarshal(w.Body.Bytes(), &response)

	assert.Equal(t, "Updated Client", response.ClientName)
	assert.Equal(t, "Updated Project", response.ProjectType)
	assert.Equal(t, models.InProgress, response.Status)
}

func TestDeleteOrder(t *testing.T) {
	handler, r := setupTest()

	// Create an order first
	order := models.Order{
		ClientName:   "Test Client",
		ProjectType:  "Test Project",
		Status:       models.Pending,
		DeliveryDate: time.Now().AddDate(0, 1, 0),
	}
	created := handler.Store().Create(order)

	req, _ := http.NewRequest("DELETE", "/orders/"+string(rune(created.ID)), nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	// Verify order is deleted
	_, err := handler.Store().Get(created.ID)
	assert.Error(t, err)
}

// Helper method to access store for testing
func (h *handlers.OrderHandler) Store() *storage.Store {
	return h.store
}