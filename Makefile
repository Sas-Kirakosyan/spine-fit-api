# Fitspine API Makefile

.PHONY: help build run test clean docker-up docker-down seed-db

# Default target
help:
	@echo "Available commands:"
	@echo "  build       - Build the application"
	@echo "  run         - Run the application locally"
	@echo "  test        - Run tests"
	@echo "  clean       - Clean build artifacts"
	@echo "  docker-up   - Start Docker services"
	@echo "  docker-down - Stop Docker services"
	@echo "  seed-db     - Seed the database with initial data"
	@echo "  dev         - Start development environment"

# Build the application
build:
	@echo "Building application..."
	go build -o bin/fitspine-api cmd/server/main.go

# Run the application
run:
	@echo "Starting application..."
	go run cmd/server/main.go

# Run tests
test:
	@echo "Running tests..."
	go test ./...

# Clean build artifacts
clean:
	@echo "Cleaning build artifacts..."
	rm -rf bin/

# Start Docker services
docker-up:
	@echo "Starting Docker services..."
	docker-compose up -d

# Stop Docker services
docker-down:
	@echo "Stopping Docker services..."
	docker-compose down

# Seed the database
seed-db:
	@echo "Seeding database..."
	go run scripts/seed.go

# Development environment
dev: docker-up
	@echo "Waiting for database to be ready..."
	@sleep 5
	@echo "Seeding database..."
	@make seed-db
	@echo "Starting application..."
	@make run

# Install dependencies
deps:
	@echo "Installing dependencies..."
	go mod download
	go mod tidy
