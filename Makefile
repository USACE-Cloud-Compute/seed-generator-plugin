# Makefile for Go application

# Variables
BINARY_NAME = seed-generator
GIT = git
VERSION = $(shell $(GIT) describe --tags --always --dirty 2>/dev/null || echo dev)
COMMIT = $(or $(VCS_REF),$(shell $(GIT) rev-parse --short HEAD 2>/dev/null || echo unknown))
DATE = $(shell date -u +%Y-%m-%dT%H:%M:%SZ)

# Build flags
LDFLAGS = -ldflags "-X main.version=$(VERSION) -X main.commit=$(COMMIT) -X main.builddate=$(DATE)"

# Default target
all: build

# Build the application
build:
	go build $(LDFLAGS) -o $(BINARY_NAME)

# Run tests
test:
	go test ./...

# Clean build artifacts
clean:
	rm -f $(BINARY_NAME)

# Run the application
run: build
	./$(BINARY_NAME)

.PHONY: all build test clean run
