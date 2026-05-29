package main

import (
	"russ-bassett-orders-api/handlers"
	"russ-bassett-orders-api/routes"
	"russ-bassett-orders-api/storage"
)

func main() {
	store := storage.NewStore()
	handler := handlers.NewOrderHandler(store)

	r := routes.SetupRouter(handler)

	r.Run(":8080")
}
