# GopherEvals Makefile
# Production-ready build file for the GopherEvals LLM evaluation framework

# Variables
BINARY_NAME := gopherevals
BUILD_DIR := build
COVERAGE_DIR := coverage
CMD_DIR := cmd/gopherevals
PKG_DIR := ./pkg/...
EXAMPLES_DIR := examples

# Version information
VERSION := $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
BUILD_TIME := $(shell date -u '+%Y-%m-%d_%H:%M:%S')
GIT_COMMIT := $(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")
GO_VERSION := $(shell go version | cut -d' ' -f3)

# Build flags
LDFLAGS := -ldflags "\
	-X main.version=$(VERSION) \
	-X main.buildTime=$(BUILD_TIME) \
	-X main.gitCommit=$(GIT_COMMIT) \
	-X main.goVersion=$(GO_VERSION)"

# Go commands
GO := go
GOFMT := gofmt
GOVET := go vet
GOLINT := golangci-lint
GOTEST := go test
GOBUILD := go build
GOMOD := go mod
GORUN := go run

# Colors for output
RED := \033[0;31m
GREEN := \033[0;32m
YELLOW := \033[0;33m
BLUE := \033[0;34m
NC := \033[0m # No Color

.PHONY: all build clean test coverage lint fmt vet deps help

# Default target
all: clean deps lint test build

# Help target
help: ## Show this help message
	@echo "$(BLUE)GopherEvals Build System$(NC)"
	@echo "$(GREEN)Available targets:$(NC)"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | \
		awk 'BEGIN {FS = ":.*?## "}; {printf "  $(YELLOW)%-20s$(NC) %s\n", $$1, $$2}'
	@echo ""
	@echo "$(GREEN)Example workflows:$(NC)"
	@echo "  make all              # Complete build pipeline"
	@echo "  make build           # Build the binary"
	@echo "  make test            # Run all tests"
	@echo "  make examples        # Build all examples"
	@echo "  make run-example-1   # Run basic CLI example"

# Build targets
build: ## Build the main binary
	@echo "$(BLUE)Building $(BINARY_NAME)...$(NC)"
	@mkdir -p $(BUILD_DIR)
	@$(GOBUILD) $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME) $(CMD_DIR)/main.go
	@echo "$(GREEN)✓ Binary built: $(BUILD_DIR)/$(BINARY_NAME)$(NC)"

build-linux: ## Build for Linux
	@echo "$(BLUE)Building for Linux...$(NC)"
	@mkdir -p $(BUILD_DIR)
	@GOOS=linux GOARCH=amd64 $(GOBUILD) $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-linux-amd64 $(CMD_DIR)/main.go
	@echo "$(GREEN)✓ Linux binary built$(NC)"

build-darwin: ## Build for macOS
	@echo "$(BLUE)Building for macOS...$(NC)"
	@mkdir -p $(BUILD_DIR)
	@GOOS=darwin GOARCH=amd64 $(GOBUILD) $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-darwin-amd64 $(CMD_DIR)/main.go
	@GOOS=darwin GOARCH=arm64 $(GOBUILD) $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-darwin-arm64 $(CMD_DIR)/main.go
	@echo "$(GREEN)✓ macOS binaries built$(NC)"

build-windows: ## Build for Windows
	@echo "$(BLUE)Building for Windows...$(NC)"
	@mkdir -p $(BUILD_DIR)
	@GOOS=windows GOARCH=amd64 $(GOBUILD) $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-windows-amd64.exe $(CMD_DIR)/main.go
	@echo "$(GREEN)✓ Windows binary built$(NC)"

build-all: build-linux build-darwin build-windows ## Build for all platforms

install: build ## Install binary to GOPATH/bin
	@echo "$(BLUE)Installing $(BINARY_NAME)...$(NC)"
	@cp $(BUILD_DIR)/$(BINARY_NAME) $(GOPATH)/bin/
	@echo "$(GREEN)✓ Installed to $(GOPATH)/bin/$(BINARY_NAME)$(NC)"

# Testing targets
test: ## Run all tests
	@echo "$(BLUE)Running tests...$(NC)"
	@$(GOTEST) -v -race -timeout 30s $(PKG_DIR)
	@echo "$(GREEN)✓ All tests passed$(NC)"

test-short: ## Run short tests only
	@echo "$(BLUE)Running short tests...$(NC)"
	@$(GOTEST) -short -v $(PKG_DIR)

test-integration: ## Run integration tests
	@echo "$(BLUE)Running integration tests...$(NC)"
	@$(GOTEST) -v -tags=integration -timeout 5m $(PKG_DIR)

coverage: ## Generate test coverage report
	@echo "$(BLUE)Generating coverage report...$(NC)"
	@mkdir -p $(COVERAGE_DIR)
	@$(GOTEST) -v -race -coverprofile=$(COVERAGE_DIR)/coverage.out -covermode=atomic $(PKG_DIR)
	@$(GO) tool cover -html=$(COVERAGE_DIR)/coverage.out -o $(COVERAGE_DIR)/coverage.html
	@echo "$(GREEN)✓ Coverage report: $(COVERAGE_DIR)/coverage.html$(NC)"
	@echo "$(YELLOW)Coverage summary:$(NC)"
	@$(GO) tool cover -func=$(COVERAGE_DIR)/coverage.out | tail -1

coverage-ci: ## Generate coverage for CI (with threshold check)
	@echo "$(BLUE)Generating CI coverage report...$(NC)"
	@mkdir -p $(COVERAGE_DIR)
	@$(GOTEST) -race -coverprofile=$(COVERAGE_DIR)/coverage.out -covermode=atomic $(PKG_DIR)
	@$(GO) tool cover -func=$(COVERAGE_DIR)/coverage.out > $(COVERAGE_DIR)/coverage.txt
	@COVERAGE=$$(tail -1 $(COVERAGE_DIR)/coverage.txt | awk '{print $$3}' | sed 's/%//'); \
	if [ "$$(echo "$$COVERAGE < 15" | bc -l)" -eq 1 ]; then \
		echo "$(RED)✗ Coverage $$COVERAGE% is below threshold (15%)$(NC)"; \
		exit 1; \
	else \
		echo "$(GREEN)✓ Coverage $$COVERAGE% meets threshold$(NC)"; \
	fi

benchmark: ## Run benchmarks
	@echo "$(BLUE)Running benchmarks...$(NC)"
	@$(GOTEST) -bench=. -benchmem -run=^$$ $(PKG_DIR)

# Code quality targets
lint: ## Run golangci-lint
	@echo "$(BLUE)Running linter...$(NC)"
	@if command -v golangci-lint >/dev/null 2>&1; then \
		$(GOLINT) run --timeout 5m; \
		echo "$(GREEN)✓ Linting complete$(NC)"; \
	else \
		echo "$(YELLOW)⚠ golangci-lint not installed. Install with:$(NC)"; \
		echo "  curl -sSfL https://raw.githubusercontent.com/golangci/golangci-lint/master/install.sh | sh -s -- -b $$(go env GOPATH)/bin"; \
	fi

fmt: ## Format code with gofmt
	@echo "$(BLUE)Formatting code...$(NC)"
	@$(GOFMT) -w -s .
	@echo "$(GREEN)✓ Code formatted$(NC)"

fmt-check: ## Check if code is formatted
	@echo "$(BLUE)Checking code formatting...$(NC)"
	@if [ "$$($(GOFMT) -l . | wc -l)" -gt 0 ]; then \
		echo "$(RED)✗ The following files need formatting:$(NC)"; \
		$(GOFMT) -l .; \
		exit 1; \
	else \
		echo "$(GREEN)✓ Code is properly formatted$(NC)"; \
	fi

vet: ## Run go vet
	@echo "$(BLUE)Running go vet...$(NC)"
	@$(GOVET) $(PKG_DIR)
	@echo "$(GREEN)✓ No issues found$(NC)"

staticcheck: ## Run staticcheck
	@echo "$(BLUE)Running staticcheck...$(NC)"
	@if command -v staticcheck >/dev/null 2>&1; then \
		staticcheck $(PKG_DIR); \
		echo "$(GREEN)✓ Staticcheck complete$(NC)"; \
	else \
		echo "$(YELLOW)⚠ staticcheck not installed. Install with: go install honnef.co/go/tools/cmd/staticcheck@latest$(NC)"; \
	fi

security: ## Run security scan with gosec
	@echo "$(BLUE)Running security scan...$(NC)"
	@if command -v gosec >/dev/null 2>&1; then \
		gosec -fmt json -out $(BUILD_DIR)/security-report.json ./...; \
		echo "$(GREEN)✓ Security scan complete. Report: $(BUILD_DIR)/security-report.json$(NC)"; \
	else \
		echo "$(YELLOW)⚠ gosec not installed. Install with: go install github.com/securego/gosec/v2/cmd/gosec@latest$(NC)"; \
	fi

# Dependency management
deps: ## Download and verify dependencies
	@echo "$(BLUE)Downloading dependencies...$(NC)"
	@$(GOMOD) download
	@$(GOMOD) verify
	@echo "$(GREEN)✓ Dependencies ready$(NC)"

deps-update: ## Update all dependencies
	@echo "$(BLUE)Updating dependencies...$(NC)"
	@$(GOMOD) tidy
	@$(GO) get -u ./...
	@$(GOMOD) tidy
	@echo "$(GREEN)✓ Dependencies updated$(NC)"

deps-check: ## Check for outdated dependencies
	@echo "$(BLUE)Checking for outdated dependencies...$(NC)"
	@$(GO) list -u -m all

# Example targets
examples: ## Build all examples
	@echo "$(BLUE)Building examples...$(NC)"
	@for dir in $(EXAMPLES_DIR)/*/; do \
		if [ -f $$dir/main.go ]; then \
			example=$$(basename $$dir); \
			echo "  Building $$example..."; \
			$(GOBUILD) -o $(BUILD_DIR)/example-$$example $$dir/main.go; \
		fi; \
	done
	@echo "$(GREEN)✓ All examples built$(NC)"

run-example-1: build ## Run basic CLI example
	@echo "$(BLUE)Running basic CLI example...$(NC)"
	@cd $(EXAMPLES_DIR)/1_basic_cli && ../../$(BUILD_DIR)/$(BINARY_NAME) run -c config.yaml

run-example-2: ## Run programmatic example
	@echo "$(BLUE)Running programmatic example...$(NC)"
	@cd $(EXAMPLES_DIR)/2_programmatic && $(GORUN) main.go

run-example-3: ## Run custom evaluators example
	@echo "$(BLUE)Running custom evaluators example...$(NC)"
	@cd $(EXAMPLES_DIR)/3_custom_evaluators && $(GORUN) main.go

run-example-4: ## Run LLM as judge example
	@echo "$(BLUE)Running LLM as judge example...$(NC)"
	@cd $(EXAMPLES_DIR)/4_llm_as_judge && $(GORUN) main.go

# Docker targets
docker-build: ## Build Docker image
	@echo "$(BLUE)Building Docker image...$(NC)"
	@if [ -f Dockerfile ]; then \
		docker build -t $(BINARY_NAME):$(VERSION) -t $(BINARY_NAME):latest .; \
		echo "$(GREEN)✓ Docker image built$(NC)"; \
	else \
		echo "$(YELLOW)⚠ Dockerfile not found. Please create one to use Docker targets$(NC)"; \
	fi

docker-run: ## Run Docker container
	@if [ -f Dockerfile ]; then \
		docker run --rm -it $(BINARY_NAME):latest; \
	else \
		echo "$(YELLOW)⚠ Dockerfile not found. Please create one to use Docker targets$(NC)"; \
	fi

# Development targets
dev: ## Run with hot reload (requires air)
	@echo "$(BLUE)Starting development server...$(NC)"
	@if command -v air >/dev/null 2>&1; then \
		air; \
	else \
		echo "$(YELLOW)⚠ air not installed. Install with: go install github.com/air-verse/air@latest$(NC)"; \
		echo "  Running without hot reload..."; \
		$(GORUN) $(CMD_DIR)/main.go; \
	fi

run: build ## Build and run the binary
	@echo "$(BLUE)Running $(BINARY_NAME)...$(NC)"
	@$(BUILD_DIR)/$(BINARY_NAME) --help

# Utility targets
clean: ## Clean build artifacts
	@echo "$(BLUE)Cleaning build artifacts...$(NC)"
	@rm -rf $(BUILD_DIR) $(COVERAGE_DIR)
	@rm -f $(BINARY_NAME)
	@echo "$(GREEN)✓ Clean complete$(NC)"

version: ## Display version information
	@echo "$(BLUE)Version Information:$(NC)"
	@echo "  Version:    $(VERSION)"
	@echo "  Git Commit: $(GIT_COMMIT)"
	@echo "  Build Time: $(BUILD_TIME)"
	@echo "  Go Version: $(GO_VERSION)"

info: ## Display project information
	@echo "$(BLUE)Project Information:$(NC)"
	@echo "  Project:    GopherEvals"
	@echo "  Module:     $$(go list -m)"
	@echo "  Go Version: $(GO_VERSION)"
	@echo "  Lines of Go code: $$(find . -name '*.go' -not -path './vendor/*' | xargs wc -l | tail -1 | awk '{print $$1}')"
	@echo "  Number of packages: $$(go list ./... | wc -l)"
	@echo "  Number of tests: $$(grep -r "func Test" --include="*.go" | wc -l)"

# CI/CD targets
ci: deps fmt-check lint vet test coverage-ci build ## Run CI pipeline

cd-release: ## Create release artifacts
	@echo "$(BLUE)Creating release artifacts...$(NC)"
	@mkdir -p $(BUILD_DIR)/release
	@$(MAKE) build-all
	@cd $(BUILD_DIR) && \
		tar czf release/$(BINARY_NAME)-$(VERSION)-linux-amd64.tar.gz $(BINARY_NAME)-linux-amd64 && \
		tar czf release/$(BINARY_NAME)-$(VERSION)-darwin-amd64.tar.gz $(BINARY_NAME)-darwin-amd64 && \
		tar czf release/$(BINARY_NAME)-$(VERSION)-darwin-arm64.tar.gz $(BINARY_NAME)-darwin-arm64 && \
		zip release/$(BINARY_NAME)-$(VERSION)-windows-amd64.zip $(BINARY_NAME)-windows-amd64.exe
	@echo "$(GREEN)✓ Release artifacts created in $(BUILD_DIR)/release$(NC)"

# Default target when just running 'make'
.DEFAULT_GOAL := help