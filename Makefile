# Makefile for Todo CLI Application

.PHONY: all build clean test run windows macos linux

APP_NAME := todo
APP_PATH := ./cmd/todo

# Default target
all: build

# Build for the current OS
build:
	@echo "Building for current OS..."
	@go build -o $(APP_NAME) $(APP_PATH)
	@echo "Build complete: ./$(APP_NAME)"

# Build for Windows
windows:
	@echo "Building for Windows..."
	@GOOS=windows GOARCH=amd64 go build -o $(APP_NAME)-windows-amd64.exe $(APP_PATH)
	@echo "Build complete: ./$(APP_NAME)-windows-amd64.exe"

# Build for macOS
macos:
	@echo "Building for macOS..."
	@GOOS=darwin GOARCH=amd64 go build -o $(APP_NAME)-darwin-amd64 $(APP_PATH)
	@echo "Build complete: ./$(APP_NAME)-darwin-amd64"

# Build for Linux
linux:
	@echo "Building for Linux..."
	@GOOS=linux GOARCH=amd64 go build -o $(APP_NAME)-linux-amd64 $(APP_PATH)
	@echo "Build complete: ./$(APP_NAME)-linux-amd64"

# Run tests
test:
	@echo "Running tests..."
	@go test -v ./...

# Clean up build artifacts
clean:
	@echo "Cleaning up..."
	@rm -f $(APP_NAME) $(APP_NAME)-windows-amd64.exe $(APP_NAME)-darwin-amd64 $(APP_NAME)-linux-amd64
	@echo "Cleanup complete."

# Run the application (builds first if not already built for current OS)
run: build
	@echo "Running $(APP_NAME)..."
	@./$(APP_NAME)

.PHONY: release
release: clean windows macos linux
	@echo "All release binaries built."
	@echo "To install, move the binaries to a directory in your PATH, e.g., /usr/local/bin"
	@echo "Windows: todo-windows-amd64.exe"
	@echo "macOS: todo-darwin-amd64"
	@echo "Linux: todo-linux-amd64"
