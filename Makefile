.PHONY: help build run test clean docker-build docker-run

help:
	@echo "Available commands:"
	@echo "  build       - Build the application"
	@echo "  run         - Run the application"
	@echo "  test        - Run tests"
	@echo "  clean       - Clean build artifacts"
	@echo "  docker-build - Build Docker image"
	@echo "  docker-run   - Run Docker container"

build:
	go build -o bin/orders-api main.go

run:
	go run main.go

test:
	go test ./tests/... -v

clean:
	rm -rf bin/

docker-build:
	docker build -t russ-bassett-orders-api .

docker-run:
	docker run -p 8080:8080 --env-file .env russ-bassett-orders-api

docker-compose-up:
	docker-compose up --build

docker-compose-down:
	docker-compose down

lint:
	golangci-lint run

fmt:
	go fmt ./...