.PHONY: build run clean fmt lint deps docker-build docker-up docker-down docker-logs docker-restart docker help

BINARY_NAME=books-api
MAIN_PATH=./cmd/books

build:
	@echo "Building $(BINARY_NAME)..."
	@go build -o $(BINARY_NAME) $(MAIN_PATH)
	@echo "Build complete: $(BINARY_NAME)"

run: build
	@echo "Running $(BINARY_NAME)..."
	@./$(BINARY_NAME)

clean:
	@echo "Cleaning..."
	@rm -f $(BINARY_NAME)
	@go clean
	@echo "Clean complete"

fmt:
	@echo "Formatting code..."
	@go fmt ./...
	@echo "Format complete"

lint:
	@echo "Linting code..."
	@GOPATH_BIN=$$(go env GOPATH)/bin; \
	CACHE_DIR=$$(pwd)/.cache/golangci-lint; \
	if [ -f "$$GOPATH_BIN/golangci-lint" ]; then \
		GOLANGCI_LINT_CACHE=$$CACHE_DIR $$GOPATH_BIN/golangci-lint run ./...; \
	elif command -v golangci-lint >/dev/null 2>&1; then \
		GOLANGCI_LINT_CACHE=$$CACHE_DIR golangci-lint run ./...; \
	else \
		echo "Error: golangci-lint is not installed. Run 'make lint-install' first."; \
		exit 1; \
	fi

lint-install:
	@echo "Installing golangci-lint..."
	@go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	@echo "Installation complete"

deps:
	@echo "Downloading dependencies..."
	@go mod download
	@go mod tidy
	@echo "Dependencies updated"

docker-build:
	@echo "Building Docker image..."
	@docker-compose build

docker-up:
	@echo "Starting containers..."
	@docker-compose up -d
	@echo "Containers started"

docker-down:
	@echo "Stopping containers..."
	@docker-compose down
	@echo "Containers stopped"

docker-logs:
	@docker-compose logs -f

docker-restart: docker-down docker-up

docker: docker-build docker-up
	@echo "Docker setup complete"

help:
	@echo "Available commands:"
	@echo "  make build           - Build the application"
	@echo "  make run             - Build and run the application"
	@echo "  make clean           - Clean build artifacts"
	@echo "  make fmt              - Format code"
	@echo "  make lint             - Lint code"
	@echo "  make lint-install     - Install golangci-lint"
	@echo "  make deps             - Download and update dependencies"
	@echo "  make docker-build     - Build Docker image"
	@echo "  make docker-up        - Start Docker containers"
	@echo "  make docker-down      - Stop Docker containers"
	@echo "  make docker-logs     - Show Docker logs"
	@echo "  make docker-restart   - Restart Docker containers"
	@echo "  make docker           - Build and start Docker containers"
	@echo "  make help             - Show this help message"
