.PHONY: help build run test clean lint docker-build docker-run install-tools migrate

help:
	@echo "Age Calculator API - Available commands:"
	@echo "  make install-tools  - Install development tools"
	@echo "  make build          - Build the application"
	@echo "  make run            - Run the application"
	@echo "  make test           - Run tests"
	@echo "  make test-coverage  - Run tests with coverage"
	@echo "  make lint           - Run linter"
	@echo "  make clean          - Clean build artifacts"
	@echo "  make migrate        - Run database migrations"
	@echo "  make docker-build   - Build Docker image"
	@echo "  make docker-run     - Run Docker Compose"
	@echo "  make docker-down    - Stop Docker Compose"

install-tools:
	@echo "Installing development tools..."
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	go install github.com/kyleconroy/sqlc/cmd/sqlc@latest

build:
	@echo "Building application..."
	go build -o bin/server ./cmd/server

run:
	@echo "Running application..."
	go run ./cmd/server/main.go

test:
	@echo "Running tests..."
	go test -v ./...

test-coverage:
	@echo "Running tests with coverage..."
	go test -v -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out

lint:
	@echo "Running linter..."
	golangci-lint run ./...

clean:
	@echo "Cleaning build artifacts..."
	rm -rf bin/
	rm -f coverage.out

migrate:
	@echo "Running database migrations..."
	psql -U user -d age_calculator -f db/migrations/001_create_users_table.sql

docker-build:
	@echo "Building Docker image..."
	docker build -t age-calculator-api .

docker-run:
	@echo "Starting Docker Compose..."
	docker-compose up --build

docker-down:
	@echo "Stopping Docker Compose..."
	docker-compose down

sqlc-generate:
	@echo "Generating SQLC code..."
	sqlc generate

fmt:
	@echo "Formatting code..."
	go fmt ./...

vet:
	@echo "Running go vet..."
	go vet ./...
