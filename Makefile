.PHONY: install test benchmark bench run clean build help

# Default config file location
CONFIG ?= config.json
PORT ?= 8080

help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Available targets:'
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-15s\033[0m %s\n", $$1, $$2}'

install: ## Install dependencies
	go mod download
	go mod verify

build: ## Build the application
	go build -o snowprint main.go

run: build ## Run the application
	./snowprint -config $(CONFIG) -port $(PORT)

test: ## Run all tests
	go test -v ./...

test-coverage: ## Run tests with coverage
	go test -v -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

benchmark: ## Run all benchmarks
	go test -bench=. -benchmem ./...

bench: benchmark ## Alias for benchmark

benchmark-buffer: ## Run buffer package benchmarks only
	go test -bench=. -benchmem ./pkg/buffer/

benchmark-validator: ## Run validator package benchmarks only
	go test -bench=. -benchmem ./pkg/validator/

benchmark-handlers: ## Run handlers package benchmarks only
	go test -bench=. -benchmem ./pkg/handlers/

clean: ## Clean build artifacts and test cache
	go clean
	rm -f snowprint
	rm -f coverage.out coverage.html
	go clean -testcache

fmt: ## Format code
	go fmt ./...

vet: ## Run go vet
	go vet ./...

lint: fmt vet ## Run formatters and linters

all: clean lint test build ## Clean, lint, test, and build
