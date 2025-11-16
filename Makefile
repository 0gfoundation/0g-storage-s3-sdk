# Makefile for 0g-ascend-backend

# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
GOCLEAN=$(GOCMD) clean
GOTEST=$(GOCMD) test
GOGET=$(GOCMD) get
GOMOD=$(GOCMD) mod
BINARY_NAME=0g-ascend-backend

# Build flags
BUILD_FLAGS=-v -ldflags="-s -w"

.PHONY: all build clean test deps run docker help

# Default target
all: deps build

# Build the binary
build:
	$(GOBUILD) $(BUILD_FLAGS) -o $(BINARY_NAME) .

# Clean build files
clean:
	$(GOCLEAN)
	rm -f $(BINARY_NAME)

# Run tests
test:
	$(GOTEST) -v ./...

# Download dependencies
deps:
	$(GOMOD) download
	$(GOMOD) tidy

# Run the application
run: build
	./$(BINARY_NAME)

# Run with configuration
run-dev: build
	./$(BINARY_NAME) --config ./config.yaml



# Docker commands
docker-build:
	docker build -t 0g-ascend-backend:latest .

docker-run:
	docker run -p 8080:8080 0g-ascend-backend:latest

docker-compose-up:
	docker-compose up -d

docker-compose-down:
	docker-compose down

docker-compose-logs:
	docker-compose logs -f

# Development helpers
fmt:
	$(GOCMD) fmt ./...

vet:
	$(GOCMD) vet ./...

lint:
	golangci-lint run

# Database setup (requires MySQL client)
db-create:
	mysql -u root -p -e "CREATE DATABASE IF NOT EXISTS ascend_backend;"

db-migrate: build
	./$(BINARY_NAME) migrate

# Release build
release:
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 $(GOBUILD) $(BUILD_FLAGS) -o $(BINARY_NAME)-linux-amd64 .
	CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 $(GOBUILD) $(BUILD_FLAGS) -o $(BINARY_NAME)-darwin-amd64 .
	CGO_ENABLED=0 GOOS=windows GOARCH=amd64 $(GOBUILD) $(BUILD_FLAGS) -o $(BINARY_NAME)-windows-amd64.exe .

# Help target
help:
	@echo "Available targets:"
	@echo "  all          - Download deps and build"
	@echo "  build        - Build the binary"
	@echo "  clean        - Clean build files"
	@echo "  test         - Run tests"
	@echo "  deps         - Download dependencies"
	@echo "  run          - Build and run the application"
	@echo "  run-dev      - Run with development config"
	@echo "  docker-*     - Docker related commands"
	@echo "  fmt          - Format Go code"
	@echo "  vet          - Run go vet"
	@echo "  lint         - Run golangci-lint"
	@echo "  db-create    - Create MySQL database"
	@echo "  release      - Build for multiple platforms"
	@echo "  help         - Show this help"
	@echo ""
	@echo "Example usage:"
	@echo "  make all"
	@echo "  make run-dev"
	@echo "  make docker-compose-up"