package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"russ-bassett-orders-api/handlers"
	"russ-bassett-orders-api/middleware"
	"russ-bassett-orders-api/routes"
	"russ-bassett-orders-api/storage"
)

func main() {
	// Initialize storage
	store := storage.NewStore()
	handler := handlers.NewOrderHandler(store)

	// Setup router
	r := routes.SetupRouter(handler)

	// Add CORS middleware
	r.Use(middleware.CORS())
	
	// Add rate limiting (apply to all routes except health check)
	r.Use(middleware.DefaultRateLimit())

	// Get port from environment or use default
	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"  // Changed to 3000 to avoid common port conflicts
	}

	// Create server with timeouts
	srv := &http.Server{
		Addr:         ":" + port,
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start server in a goroutine
	go func() {
		log.Printf("Server starting on port %s", port)
		log.Printf("Health check available at http://localhost:%s/health", port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed to start: %v", err)
		}
	}()

	// Wait for interrupt signal for graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down server...")

	// Give outstanding requests 5 seconds to complete
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatal("Server forced to shutdown:", err)
	}

	log.Println("Server exited gracefully")
}
