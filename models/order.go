package models

import "time"

type OrderStatus string

const (
	Pending    OrderStatus = "Pending"
	InProgress OrderStatus = "In Progress"
	Completed  OrderStatus = "Completed"
)

type Order struct {
	ID           int         `json:"id"`
	ClientName   string      `json:"client_name"`
	ProjectType  string      `json:"project_type"`
	Status       OrderStatus `json:"status"`
	DeliveryDate time.Time   `json:"delivery_date"`
}