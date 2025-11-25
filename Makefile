# Makefile for tidb-elaticsearch-service

# Project variables
PROJECT_NAME := tidb-elaticsearch-service
BINARY_NAME := tidb-es-service
BUILD_DIR := ./bin
CMD_DIR := ./cmd/server

# Go variables
GO := go
GO_MOD := $(GO) mod
GO_BUILD := $(GO) build
GO_RUN := $(GO) run
GO_CLEAN := $(GO) clean
GO_TEST := $(GO) test
GO_VET := $(GO) vet

# Phony targets
.PHONY: all build run clean test vet deps fmt help

# Default target
all: build

# Install dependencies
deps:
	$(GO_MOD) tidy

# Format code
fmt:
	$(GO) fmt ./...

# Vet code
vet:
	$(GO_VET) ./...

# Run tests
test:
	$(GO_TEST) -v ./...

# Build the project
build: deps vet
	@mkdir -p $(BUILD_DIR)
	$(GO_BUILD) -o $(BUILD_DIR)/$(BINARY_NAME) $(CMD_DIR)/main.go

# Run the project
run: deps vet
	$(GO_RUN) $(CMD_DIR)/main.go $(ARGS)

# Clean build artifacts
clean:
	$(GO_CLEAN)
	rm -rf $(BUILD_DIR)

# Help target
help:
	@echo "Usage: make [target]"
	@echo ""
	@echo "Targets:"
	@echo "  all        Build the project (default)"
	@echo "  build      Build the binary"
	@echo "  run        Run the project (use ARGS to pass flags)"
	@echo "  deps       Install dependencies"
	@echo "  fmt        Format code"
	@echo "  vet        Vet code"
	@echo "  test       Run tests"
	@echo "  clean      Clean build artifacts"
	@echo "  help       Show this help message"