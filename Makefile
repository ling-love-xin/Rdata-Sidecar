.PHONY: build test clean lint fmt cross-compile help

# Build configuration
BINARY_NAME=rdata-sidecar
VERSION?=0.1.0
BUILD_TIME=$(shell date -u '+%Y-%m-%d_%H:%M:%S')
GIT_COMMIT=$(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")

# Go flags
GO_FLAGS=-ldflags="-X main.version=$(VERSION) -X main.buildTime=$(BUILD_TIME) -X main.gitCommit=$(GIT_COMMIT)"
GO_FILES=$(shell find . -name '*.go' -not -path './vendor/*')

# Default target
help: ## Show this help message
	@echo "Rdata-Sidecar Build System"
	@echo ""
	@echo "Usage:"
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  \033[36m%-20s\033[0m %s\n", $$1, $$2}' $(MAKEFILE_LIST)

build: ## Build the binary for current platform
	@echo "Building $(BINARY_NAME)..."
	go build $(GO_FLAGS) -o $(BINARY_NAME) .
	@echo "Build complete: ./$(BINARY_NAME)"

test: ## Run all tests
	@echo "Running tests..."
	go test -v -race -coverprofile=coverage.out ./...
	go tool cover -func=coverage.out | grep total
	@rm -f coverage.out

test-integration: ## Run integration tests
	@echo "Running integration tests..."
	go test -tags=integration -v ./internal/test/...

lint: ## Run linters (requires golangci-lint)
	@echo "Running linters..."
	golangci-lint run ./...

fmt: ## Format all Go source files
	@echo "Formatting code..."
	go fmt ./...

clean: ## Remove build artifacts
	@echo "Cleaning..."
	rm -f $(BINARY_NAME) rdata-sidecar-*
	rm -f coverage.out
	@echo "Clean complete"

cross-compile: ## Cross-compile for multiple platforms
	@echo "Cross-compiling..."
	GOOS=linux GOARCH=amd64 go build $(GO_FLAGS) -o $(BINARY_NAME)-linux-amd64 .
	GOOS=linux GOARCH=arm64 go build $(GO_FLAGS) -o $(BINARY_NAME)-linux-arm64 .
	GOOS=darwin GOARCH=amd64 go build $(GO_FLAGS) -o $(BINARY_NAME)-darwin-amd64 .
	GOOS=darwin GOARCH=arm64 go build $(GO_FLAGS) -o $(BINARY_NAME)-darwin-arm64 .
	GOOS=windows GOARCH=amd64 go build $(GO_FLAGS) -o $(BINARY_NAME)-windows-amd64.exe .
	@echo "Cross-compilation complete"

run: build ## Build and run the sidecar
	@echo "Starting Rdata-Sidecar..."
	./$(BINARY_NAME) --debug

vet: ## Run go vet to check for suspicious constructs
	@echo "Running go vet..."
	go vet ./...

mod-tidy: ## Tidy go.mod
	@echo "Tidying modules..."
	go mod tidy

check: fmt vet lint test ## Run all checks (format, vet, lint, test)

# Install development tools
install-tools: ## Install development tools
	@echo "Installing development tools..."
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
