# Makefile for SoulForge Digital Twin Engine

.PHONY: all build clean run test docker-down docker-up docker-dev

# Default target
all: build

# Build the application
build:
	go build -o bin/soulforge ./src/main.go

# Clean build artifacts
clean:
	rm -rf bin/

# Run the application
run: build
	./bin/soulforge

# Run tests
test:
	go test ./...

# Build and run with docker-compose
docker-build:
	docker-compose -f docker/docker-compose.yml build

# Start services with docker-compose
docker-up:
	docker-compose -f docker/docker-compose.yml up -d

# Stop services with docker-compose
docker-down:
	docker-compose -f docker/docker-compose.yml down

# Development environment with hot reload
docker-dev:
	docker-compose -f docker/development/docker-compose.yml up

# View logs
logs:
	docker-compose -f docker/docker-compose.yml logs -f

# Install dependencies
deps:
	go mod tidy