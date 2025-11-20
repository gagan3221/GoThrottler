.PHONY: test test-verbose test-coverage run-basic run-advanced run-different-routes clean fmt vet lint

# Run tests
test:
	go test -v ./...

# Run tests with race detector
test-race:
	go test -race -v ./...

# Run tests with coverage
test-coverage:
	go test -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

# Run basic example
run-basic:
	cd examples/basic && go run main.go

# Run advanced example
run-advanced:
	cd examples/advanced && go run main.go

# Run different routes example
run-different-routes:
	cd examples/different-routes && go run main.go

# Format code
fmt:
	go fmt ./...

# Run go vet
vet:
	go vet ./...

# Run golangci-lint (if installed)
lint:
	golangci-lint run

# Clean build artifacts and test files
clean:
	go clean
	rm -f coverage.out coverage.html
	find . -name "*.test" -delete

# Install dependencies
deps:
	go mod download
	go mod tidy

# Build all examples
build-examples:
	cd examples/basic && go build -o basic main.go
	cd examples/advanced && go build -o advanced main.go
	cd examples/different-routes && go build -o different-routes main.go

# Help
help:
	@echo "Available targets:"
	@echo "  test                  - Run tests"
	@echo "  test-race            - Run tests with race detector"
	@echo "  test-coverage        - Run tests with coverage report"
	@echo "  run-basic            - Run basic example"
	@echo "  run-advanced         - Run advanced example"
	@echo "  run-different-routes - Run different routes example"
	@echo "  fmt                  - Format code"
	@echo "  vet                  - Run go vet"
	@echo "  lint                 - Run golangci-lint"
	@echo "  clean                - Clean build artifacts"
	@echo "  deps                 - Install dependencies"
	@echo "  build-examples       - Build all examples"
	@echo "  help                 - Show this help message"

