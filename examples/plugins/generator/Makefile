.PHONY: build test clean install

BINARY_NAME=generator
BUILD_DIR=./bin

build:
	@echo "Building generator plugin..."
	@mkdir -p $(BUILD_DIR)
	@go build -o $(BUILD_DIR)/$(BINARY_NAME) main.go
	@echo "✓ Built $(BUILD_DIR)/$(BINARY_NAME)"

test:
	@echo "Running tests..."
	@go test -v -race -cover ./...

test-coverage:
	@echo "Running tests with coverage..."
	@go test -v -race -coverprofile=coverage.out ./...
	@go tool cover -html=coverage.out -o coverage.html
	@echo "✓ Coverage report generated: coverage.html"

clean:
	@echo "Cleaning..."
	@rm -rf $(BUILD_DIR)
	@rm -f coverage.out coverage.html
	@echo "✓ Cleaned"

install: build
	@echo "Installing to ../../bin/plugins/..."
	@mkdir -p ../../bin/plugins
	@cp $(BUILD_DIR)/$(BINARY_NAME) ../../bin/plugins/
	@cp generator.plugin.json ../../bin/plugins/
	@echo "✓ Installed"

help:
	@echo "Available targets:"
	@echo "  build          - Build the plugin binary"
	@echo "  test           - Run tests with race detection"
	@echo "  test-coverage  - Run tests and generate coverage report"
	@echo "  clean          - Remove build artifacts"
	@echo "  install        - Install plugin to bin/plugins/"
	@echo "  help           - Show this help message"
