.PHONY: build test install clean lint run demo help

# Binary name
BINARY_NAME=shipit
DEMO_BINARY=shipit-demo
TEST_REAL_BINARY=test-real
INSTALL_PATH=/usr/local/bin

# Build the binary
build:
	@echo "Building $(BINARY_NAME)..."
	go build -o $(BINARY_NAME) cmd/shipit/main.go
	@echo "Build complete: ./$(BINARY_NAME)"

# Build optimized binary for production
build-prod:
	@echo "Building optimized $(BINARY_NAME)..."
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
		-ldflags="-w -s" \
		-o $(BINARY_NAME) cmd/shipit/main.go
	@echo "Production build complete: ./$(BINARY_NAME)"

# Run tests
test:
	@echo "Running tests..."
	go test -v ./...

# Run tests with coverage
test-coverage:
	@echo "Running tests with coverage..."
	go test -v -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report: coverage.html"

# Install binary to system
install: build
	@echo "Installing $(BINARY_NAME) to $(INSTALL_PATH)..."
	sudo cp $(BINARY_NAME) $(INSTALL_PATH)/
	sudo chmod +x $(INSTALL_PATH)/$(BINARY_NAME)
	@echo "Installation complete"

# Clean build artifacts
clean:
	@echo "Cleaning..."
	rm -f $(BINARY_NAME)
	rm -f coverage.out coverage.html
	go clean
	@echo "Clean complete"

# Run linter
lint:
	@echo "Running linter..."
	golangci-lint run

# Download dependencies
deps:
	@echo "Downloading dependencies..."
	go mod download
	go mod tidy
	@echo "Dependencies updated"

# Run the application
run: build
	./$(BINARY_NAME)

# Build and run demo
demo:
	@echo "Building demo..."
	@go build -o $(DEMO_BINARY) cmd/demo/main.go
	@echo ""
	@echo "Running Phase 1-5 demo..."
	@echo ""
	@./$(DEMO_BINARY) 2>&1 | grep -v "^{\"level"

# Run web interface
web:
	@echo "Building web server..."
	@go build -o webserver cmd/webserver/main.go
	@echo ""
	@./webserver

# Test with real repository
test-real:
	@echo "Building real repository test..."
	@go build -o $(TEST_REAL_BINARY) cmd/test-real/main.go
	@echo ""
	@echo "Usage: ./$(TEST_REAL_BINARY) <config.yaml>"
	@echo "Example: ./$(TEST_REAL_BINARY) examples/fullstack.yaml"
	@echo ""

# Show help
help:
	@echo "Available targets:"
	@echo "  build         - Build the binary"
	@echo "  build-prod    - Build optimized production binary"
	@echo "  test          - Run tests"
	@echo "  test-coverage - Run tests with coverage report"
	@echo "  install       - Install binary to $(INSTALL_PATH)"
	@echo "  clean         - Clean build artifacts"
	@echo "  lint          - Run linter"
	@echo "  deps          - Download and tidy dependencies"
	@echo "  run           - Build and run the application"
	@echo "  demo          - Run Phase 1-5 CLI demo"
	@echo "  web           - Run web interface (http://localhost:8888)"
	@echo "  test-real     - Build real repository test tool"
	@echo "  help          - Show this help message"

