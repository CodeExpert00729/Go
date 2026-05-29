# Russ Bassett Corporation - Orders API

A production-ready RESTful API for managing project orders, built with Go and the Gin framework. This API supports full CRUD operations with authentication, validation, and comprehensive error handling.

## 🚀 Features

- **Complete CRUD Operations**: Create, read, update, and delete project orders
- **Authentication**: API key-based authentication with middleware
- **Input Validation**: Comprehensive validation for all request fields
- **Filtering**: List orders with optional status filtering
- **Health Monitoring**: Built-in health check endpoint
- **Security**: CORS support and rate limiting
- **Containerization**: Docker and Docker Compose support
- **Testing**: Complete unit test suite

## 📋 Requirements

- Go 1.21 or higher
- Git
- Docker (optional, for containerized deployment)

## 🛠️ Installation

### Clone the repository:
```bash
git clone <repository-url>
cd russ-bassett-orders-api
```

### Install dependencies:
```bash
go mod download
```

## 🏃 Running the API

### Development mode:
```bash
go run main.go
```
The API will start on `http://localhost:3000`

### Using Docker:
```bash
# Build the Docker image
docker build -t russ-bassett-orders-api .

# Run the container
docker run -p 3000:3000 --env-file .env russ-bassett-orders-api
```

### Using Docker Compose:
```bash
docker-compose up --build
```

## 🔑 Authentication

All endpoints (except `/health`) require an API key in the `X-API-Key` header:

```
X-API-Key: secret123
```

**Default API Key**: `secret123` (change in production via `API_KEY` environment variable)

## 📡 API Endpoints

### Health Check
```http
GET /health
```
No authentication required. Returns service status.

### Create Order
```http
POST /orders
Content-Type: application/json
X-API-Key: secret123

{
  "client_name": "Tesla",
  "project_type": "Control Room",
  "status": "Pending",
  "delivery_date": "2026-06-10T00:00:00Z"
}
```

### Get All Orders
```http
GET /orders
X-API-Key: secret123
```

### Get Orders with Status Filter
```http
GET /orders?status=Pending
X-API-Key: secret123
```

### Get Order by ID
```http
GET /orders/{id}
X-API-Key: secret123
```

### Update Order
```http
PUT /orders/{id}
Content-Type: application/json
X-API-Key: secret123

{
  "client_name": "Tesla Motors",
  "project_type": "Control Room v2",
  "status": "In Progress",
  "delivery_date": "2026-06-15T00:00:00Z"
}
```

### Delete Order
```http
DELETE /orders/{id}
X-API-Key: secret123
```

## 📊 Order Status Values
- `Pending`
- `In Progress`
- `Completed`

## 🧪 Testing

### Run Unit Tests:
```bash
go test ./tests/... -v
```

### Test with PowerShell:
```powershell
# Run the complete demo script
.\demo_fixed.ps1

# Or test individual endpoints
.\demo_commands_fixed.txt
```

### Test with curl (PowerShell):
```powershell
# Health check
Invoke-RestMethod -Uri "http://localhost:3000/health" -Method Get

# Create order
$body = '{"client_name":"Tesla","project_type":"Control Room","status":"Pending","delivery_date":"2026-06-10T00:00:00Z"}'
Invoke-RestMethod -Uri "http://localhost:3000/orders" -Method Post -Headers @{"Content-Type"="application/json";"X-API-Key"="secret123"} -Body $body

# Get all orders
Invoke-RestMethod -Uri "http://localhost:3000/orders" -Method Get -Headers @{"X-API-Key"="secret123"}
```

## 🏗️ Project Structure

```
russ-bassett-orders-api/
├── main.go                 # Application entry point
├── go.mod                  # Go module definition
├── go.sum                  # Dependency locks
├── README.md               # This documentation
├── Dockerfile              # Docker configuration
├── docker-compose.yml      # Multi-container setup
├── .env.example            # Environment variables template
├── .gitignore              # Git ignore rules
├── Makefile                # Build automation
├── demo_fixed.ps1          # Complete demo script
├── demo_commands_fixed.txt # Demo commands
├── body.json               # Example request body
│
├── handlers/               # HTTP request handlers
│   └── orders.go
│
├── middleware/             # Middleware components
│   ├── auth.go            # Authentication
│   ├── cors.go            # CORS support
│   └── ratelimit.go       # Rate limiting
│
├── models/                 # Data models
│   └── order.go
│
├── routes/                 # Route definitions
│   └── routes.go
│
├── storage/                # Data storage layer
│   └── memory.go
│
└── tests/                  # Unit tests
    └── handlers_test.go
```

## ⚙️ Configuration

### Environment Variables
Create a `.env` file based on `.env.example`:

```env
API_KEY=secret123
PORT=3000
ENVIRONMENT=development
```

### Port Configuration
- Default port: `3000`
- Override with `PORT` environment variable
- Change in `docker-compose.yml` for containerized deployment

## 🔧 Development

### Build the application:
```bash
go build -o orders-api main.go
```

### Run with custom port:
```bash
PORT=8080 go run main.go
```

### Code formatting:
```bash
go fmt ./...
```

### Dependency management:
```bash
go mod tidy
```

## 🐳 Docker Deployment

### Build and run:
```bash
docker build -t russ-bassett-orders-api .
docker run -p 3000:3000 -e API_KEY=your-secret-key russ-bassett-orders-api
```

### Docker Compose with health checks:
```bash
docker-compose up --build
```

## 📈 Error Handling

All errors follow a consistent format:
```json
{
  "error": "error_code",
  "message": "Human-readable error message"
}
```

### Common Error Codes:
- `invalid_id` - Invalid order ID format
- `not_found` - Order not found
- `invalid_request` - Invalid JSON request body
- `invalid_status` - Invalid order status
- `invalid_date_format` - Invalid date format
- `missing_required_fields` - Required fields missing
- `unauthorized` - Missing or invalid API key
- `rate_limit_exceeded` - Too many requests

## 🛡️ Security Features

1. **API Key Authentication**: All endpoints protected
2. **Rate Limiting**: 100 requests per second default
3. **CORS Support**: Configurable cross-origin requests
4. **Input Validation**: All inputs validated and sanitized
5. **Graceful Shutdown**: Proper signal handling

## 📝 Order Model

```go
type Order struct {
    ID           int         `json:"id"`
    ClientName   string      `json:"client_name"`
    ProjectType  string      `json:"project_type"`
    Status       OrderStatus `json:"status"` // Pending, In Progress, Completed
    DeliveryDate time.Time   `json:"delivery_date"`
}
```

## 🚨 Production Considerations

1. **Change the default API key** in production
2. **Use environment variables** for configuration
3. **Implement database persistence** for production use
4. **Add logging** for monitoring and debugging
5. **Set up monitoring** with the health check endpoint
6. **Configure CORS** for your specific domains

## 📄 License

Proprietary - Russ Bassett Corporation

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests
5. Submit a pull request

## 📞 Support

For issues or questions:
1. Check the API documentation
2. Review error messages
3. Run unit tests to verify functionality
4. Contact the development team

---

**Status**: ✅ Production Ready  
**Version**: 1.0.0  
**Last Updated**: May 2026