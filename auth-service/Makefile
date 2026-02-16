.PHONY: help run build test clean migrate docker-build docker-run

help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Available targets:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-15s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

run: swagger ## Run the application
	go run cmd/server/main.go

build: swagger ## Build the application
	go build -o bin/auth-server cmd/server/main.go

swagger: ## Generate swagger documentation
	go run github.com/swaggo/swag/cmd/swag init -g cmd/server/main.go

test: ## Run tests
	go test -v ./...

test-coverage: ## Run tests with coverage
	go test -v -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

clean: ## Clean build artifacts
	rm -rf bin/
	rm -f coverage.out coverage.html

deps: ## Download dependencies
	go mod download
	go mod tidy

migrate: ## Run database migrations (requires running server)
	@echo "Migrations run automatically on server start"

lint: ## Run linter
	golangci-lint run

fmt: ## Format code
	go fmt ./...

dev: ## Run in development mode with hot reload (requires air)
	air

docker-build: ## Build Docker image
	docker build -t auth-service:latest .

docker-run: ## Run Docker container
	docker run -p 8080:8080 --env-file .env auth-service:latest
