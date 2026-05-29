# Russ Bassett Corporation - Orders API

A RESTful API for managing project orders, built with Go and Gin framework.

## Features

- **CRUD Operations**: Create, Read, Update, Delete orders
- **Filtering**: List orders with optional status filtering
- **Authentication**: API key-based authentication
- **Validation**: Input validation for all endpoints
- **In-memory Storage**: No database required for simplicity

## Requirements

- Go 1.21 or higher
- Git

## Installation

1. Clone the repository:
```bash
git clone <repository-url>
cd russ-bassett-orders-api
```

2. Install dependencies:
```bash
go mod download
```

## Running the API

### Development mode:
```bash
go run main.go
```

The API will start on `http://localhost:8080`

### Using Docker:
```bash
docker build -t russ-bassett-orders-api .
docker run -p 8080:8080 russ-bassett-orders-api
```

## API Endpoints

### Authentication
All endpoints require an API key in the `X-API-Key` header:
```
X-API-Key: secret123
```

### Create Order
```bash
POST /orders
Content-Type: application/json

{
  "client_name": "Tesla",
  "project_type": "Control Room",
  "status": "Pending",
  "delivery_date": "2026-06-10T00:00:00Z"
}
```

### Get All Orders
```bash
GET /orders
```

### Get Orders with Status Filter
```bash
GET /orders?status=Pending
```

### Get Order by ID
```bash
GET /orders/{id}
```

### Update Order
```bash
PUT /orders/{id}
Content-Type: application/json

{
  "client_name": "Tesla",
  "project_type": "Control Room",
  "status": "In Progress",
  "delivery_date": "2026-06-15T00:00:00Z"
}
```

### Delete Order
```bash
DELETE /orders/{id}
```

## Order Status Values
- `Pending`
- `In Progress`
- `Completed`

## Testing

### Run unit tests:
```bash
go test ./...
```

### Test with curl:
```bash
# Create an order
curl -X POST http://localhost:8080/orders \
  -H "Content-Type: application/json" \
  -H "X-API-Key: secret123" \
  -d '{
    "client_name": "Tesla",
    "project_type": "Control Room",
    "status": "Pending",
    "delivery_date": "2026-06-10T00:00:00Z"
  }'

# Get all orders
curl -X GET http://localhost:8080/orders \
  -H "X-API-Key: secret123"

# Get order by ID
curl -X GET http://localhost:8080/orders/1 \
  -H "X-API-Key: secret123"

# Update order
curl -X PUT http://localhost:8080/orders/1 \
  -H "Content-Type: application/json" \
  -H "X-API-Key: secret123" \
  -d '{
    "client_name": "Tesla",
    "project_type": "Control Room",
    "status": "In Progress",
    "delivery_date": "2026-06-15T00:00:00Z"
  }'

# Delete order
curl -X DELETE http://localhost:8080/orders/1 \
  -H "X-API-Key: secret123"
```

## Project Structure

```
.
├── main.go              # Application entry point
├── go.mod              # Go module definition
├── README.md           # This file
├── Dockerfile          # Docker configuration
├── handlers/           # HTTP request handlers
│   └── orders.go
├── middleware/         # Middleware (authentication, etc.)
│   └── auth.go
├── models/             # Data models
│   └── order.go
├── routes/             # Route definitions
│   └── routes.go
├── storage/            # Data storage layer
│   └── memory.go
└── tests/              # Unit tests
    └── handlers_test.go
```

## Health Check
```bash
GET /health
```

Response:
```json
{
  "status": "healthy",
  "timestamp": "2026-05-29T10:30:00Z"
}
```

## Error Responses

All errors follow this format:
```json
{
  "error": "Error description",
  "message": "Human-readable message"
}
```

## Development

### Adding new endpoints:
1. Add handler method in `handlers/orders.go`
2. Add route in `routes/routes.go`
3. Add tests in `tests/handlers_test.go`

### Environment Variables
- `API_KEY`: API key for authentication (default: "secret123")
- `PORT`: Server port (default: 8080)

## License
Proprietary - Russ Bassett Corporation