# Makefile for Todo Manager
# Cross-platform build and development tasks

.PHONY: help build clean test run demo cli gui

# Default target
help:
	@echo "Todo Manager - Available targets:"
	@echo "  build    - Build the application"
	@echo "  cli      - Build CLI-only version"
	@echo "  gui      - Build GUI-enabled version"
	@echo "  clean    - Remove build artifacts"
	@echo "  test     - Run tests"
	@echo "  run      - Run the application"
	@echo "  demo     - Run demo script"
	@echo "  help     - Show this help"

# Build both versions
build: cli gui

# Build CLI version
cli:
	@echo "Building CLI version..."
	go build -o todo-manager-cli$(shell go env GOEXE) -tags=cli .

# Build GUI version
gui:
	@echo "Building GUI version..."
	go build -o todo-manager-gui$(shell go env GOEXE) -tags=gui .

# Clean build artifacts
clean:
	@echo "Cleaning build artifacts..."
	rm -f todo-manager*
	rm -f demo_input.txt

# Run tests
test:
	@echo "Running tests..."
	go test ./...

# Run the application
run:
	@echo "Running Todo Manager..."
	go run .

# Run demo
demo:
	@echo "Running demo..."
	@if [ "$(OS)" = "Windows_NT" ]; then \
		.\demo.bat; \
	else \
		./demo.sh; \
	fi

# Install dependencies
deps:
	@echo "Installing dependencies..."
	go mod tidy
	go mod download

# Format code
fmt:
	@echo "Formatting code..."
	go fmt ./...
	go vet ./.

# Cross-compile for different platforms
build-all: deps
	@echo "Building for all platforms..."
	GOOS=windows GOARCH=amd64 go build -o todo-manager-windows-amd64.exe -tags=cli .
	GOOS=darwin GOARCH=amd64 go build -o todo-manager-darwin-amd64 -tags=cli .
	GOOS=linux GOARCH=amd64 go build -o todo-manager-linux-amd64 -tags=cli .
	@echo "Build complete! Check current directory for executables."
