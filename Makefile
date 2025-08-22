# Check to see if we can use ash, in Alpine images, or default to BASH.
SHELL_PATH = /bin/ash
SHELL = $(if $(wildcard $(SHELL_PATH)),/bin/ash,/bin/bash)

# DataForm CLI Build System

# ==============================================================================
# Go Installation
#
#	You need to have Go version 1.21+ to run this code.
#
#	https://go.dev/dl/
#
#	If you are not allowed to update your Go frontend, you can install
#	and use a 1.21+ frontend.
#
#	$ go install golang.org/dl/go1.21@latest
#	$ go1.21 download
#
#	This means you need to use `go1.21` instead of `go` for any command
#	using the Go frontend tooling from the makefile.

# ==============================================================================
# Brew Installation
#
#	Having brew installed will simplify the process of installing all the tooling.
#
#	Run this command to install brew on your machine. This works for Linux, Mac and Windows.
#	The script explains what it will do and then pauses before it does it.
#	$ /bin/bash -c "$(curl -fsSL https://raw.githubusercontent.com/Homebrew/install/HEAD/install.sh)"

# ==============================================================================
# Install Tooling and Dependencies
#
#	Run these commands to install everything needed.
#	$ make dev-brew
#	$ make dev-gotooling

# ==============================================================================
# Running Tests
#
#	Running the tests is a good way to verify you have installed most of the
#	dependencies properly.
#
#	$ make test

# ==============================================================================
# Building and Running
#
#	$ make build
#	$ ./bin/dataform-cli --help

# ==============================================================================
# Define dependencies

GOLANG          := golang:1.21
ALPINE          := alpine:3.18

APP_NAME        := dataform-cli
VERSION         := 0.0.1
BUILD_DATE      := $(shell date -u +"%Y-%m-%dT%H:%M:%SZ")
GIT_COMMIT      := $(shell git rev-parse --short HEAD)
BUILD_REF       := $(VERSION)-$(GIT_COMMIT)

# Build directories
BIN_DIR         := ./bin
BUILD_DIR       := ./build
DIST_DIR        := ./dist

# Platforms for cross-compilation
PLATFORMS       := linux/amd64 linux/arm64 darwin/amd64 darwin/arm64 windows/amd64

# ==============================================================================
# Install dependencies

dev-gotooling:
	go install honnef.co/go/tools/cmd/staticcheck@latest
	go install golang.org/x/vuln/cmd/govulncheck@latest
	go install golang.org/x/tools/cmd/goimports@latest

dev-brew:
	brew update
	brew list go || brew install go
	brew list git || brew install git

# ==============================================================================
# Building containers and binaries

build: clean
	@echo "Building $(APP_NAME) for current platform..."
	go build \
		-ldflags "-X main.build=$(BUILD_REF) -X main.buildDate=$(BUILD_DATE)" \
		-o $(BIN_DIR)/$(APP_NAME) \
		.

build-all: clean
	@echo "Building $(APP_NAME) for all platforms..."
	@for platform in $(PLATFORMS); do \
		os=$$(echo $$platform | cut -d/ -f1); \
		arch=$$(echo $$platform | cut -d/ -f2); \
		output_name=$(APP_NAME)-$$os-$$arch; \
		if [ $$os = "windows" ]; then output_name=$$output_name.exe; fi; \
		echo "Building for $$os/$$arch..."; \
		GOOS=$$os GOARCH=$$arch go build \
			-ldflags "-X main.build=$(BUILD_REF) -X main.buildDate=$(BUILD_DATE)" \
			-o $(DIST_DIR)/$$output_name \
			.; \
	done

install: build
	@echo "Installing $(APP_NAME) to GOPATH/bin..."
	go install \
		-ldflags "-X main.build=$(BUILD_REF) -X main.buildDate=$(BUILD_DATE)" \
		.

clean:
	@echo "Cleaning build artifacts..."
	rm -rf $(BIN_DIR)
	rm -rf $(BUILD_DIR)
	rm -rf $(DIST_DIR)
	mkdir -p $(BIN_DIR)
	mkdir -p $(BUILD_DIR)
	mkdir -p $(DIST_DIR)

# ==============================================================================
# Running tests

test-only:
	CGO_ENABLED=0 go test -count=1 ./...

test-race:
	CGO_ENABLED=1 go test -race -count=1 ./...

test-cover:
	go test -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	go tool cover -func=coverage.out

lint:
	CGO_ENABLED=0 go vet ./...
	staticcheck -checks=all ./...

vuln-check:
	govulncheck ./...

test: test-only lint vuln-check

test-race-full: test-race lint vuln-check

# ==============================================================================
# Modules support

deps-reset:
	git checkout -- go.mod
	go mod tidy
	go mod vendor

tidy:
	go mod tidy
	go mod vendor

deps-list:
	go list -m -u -mod=readonly all

deps-upgrade:
	go get -u -v ./...
	go mod tidy
	go mod vendor

deps-cleancache:
	go clean -modcache

list:
	go list -mod=mod all

# ==============================================================================
# Development and testing commands

run: build
	./$(BIN_DIR)/$(APP_NAME)

run-help: build
	./$(BIN_DIR)/$(APP_NAME) --help

# Example project initialization
example-init: build
	@echo "Creating example project..."
	mkdir -p ./example-project
	cd ./example-project && ../$(BIN_DIR)/$(APP_NAME) init \
		--template=standard \
		--bigquery-project=my-test-project \
		--location=US \
		example-dataform

# Example project validation
example-validate: build
	@if [ -d "./example-project/example-dataform" ]; then \
		cd ./example-project/example-dataform && ../../$(BIN_DIR)/$(APP_NAME) validate; \
	else \
		echo "Run 'make example-init' first"; \
	fi

# Example compilation
example-compile: build
	@if [ -d "./example-project/example-dataform" ]; then \
		cd ./example-project/example-dataform && ../../$(BIN_DIR)/$(APP_NAME) compile; \
	else \
		echo "Run 'make example-init' first"; \
	fi

# Clean up example
example-clean:
	rm -rf ./example-project

# ==============================================================================
# Release and distribution

# Create a GitHub release
release: build-all
	@echo "Creating release $(VERSION)..."
	@echo "Binaries built in $(DIST_DIR)/"
	@ls -la $(DIST_DIR)/

# Package for homebrew
package-brew: build
	@echo "Creating Homebrew package..."
	tar -czf $(DIST_DIR)/$(APP_NAME)-$(VERSION)-darwin-amd64.tar.gz -C $(BIN_DIR) $(APP_NAME)

# Package for various package managers
package-all: build-all
	@echo "Creating packages for all platforms..."
	@for file in $(DIST_DIR)/$(APP_NAME)-*; do \
		if [[ $$file != *.tar.gz ]] && [[ $$file != *.zip ]]; then \
			if [[ $$file == *windows* ]]; then \
				zip -j $$file.zip $$file; \
			else \
				tar -czf $$file.tar.gz -C $(DIST_DIR) $$(basename $$file); \
			fi; \
		fi; \
	done

# ==============================================================================
# Development workflow

# Start development with file watching (requires entr or similar)
dev-watch:
	@echo "Starting development watch mode..."
	find . -name "*.go" | entr -r make build run-help

# Format code
fmt:
	go fmt ./...
	goimports -w .

# Pre-commit checks
pre-commit: fmt lint test

# Setup development environment
dev-setup: dev-brew dev-gotooling
	@echo "Development environment setup complete!"

# ==============================================================================
# Docker support (optional)

docker-build:
	docker build \
		--build-arg BUILD_REF=$(BUILD_REF) \
		--build-arg BUILD_DATE=$(BUILD_DATE) \
		-t $(APP_NAME):$(VERSION) \
		-t $(APP_NAME):latest \
		.

docker-run: docker-build
	docker run --rm -it $(APP_NAME):latest --help

# ==============================================================================
# Documentation

docs-serve:
	@echo "Serving documentation..."
	@if command -v mkdocs >/dev/null 2>&1; then \
		mkdocs serve; \
	else \
		echo "mkdocs not installed. Install with: pip install mkdocs mkdocs-material"; \
	fi

docs-build:
	@echo "Building documentation..."
	@if command -v mkdocs >/dev/null 2>&1; then \
		mkdocs build; \
	else \
		echo "mkdocs not installed. Install with: pip install mkdocs mkdocs-material"; \
	fi

# ==============================================================================
# Help

help:
	@echo "DataForm CLI Build System"
	@echo ""
	@echo "Development Commands:"
	@echo "  dev-setup          Setup development environment"
	@echo "  dev-gotooling      Install Go development tools"
	@echo "  dev-brew           Install brew dependencies"
	@echo "  dev-watch          Start development with file watching"
	@echo ""
	@echo "Build Commands:"
	@echo "  build              Build for current platform"
	@echo "  build-all          Build for all platforms"
	@echo "  install            Install to GOPATH/bin"
	@echo "  clean              Clean build artifacts"
	@echo ""
	@echo "Test Commands:"
	@echo "  test               Run tests, linting, and vulnerability checks"
	@echo "  test-only          Run tests only"
	@echo "  test-race          Run tests with race detection"
	@echo "  test-cover         Run tests with coverage report"
	@echo "  lint               Run linting tools"
	@echo "  vuln-check         Check for vulnerabilities"
	@echo ""
	@echo "Example Commands:"
	@echo "  example-init       Create example Dataform project"
	@echo "  example-validate   Validate example project"
	@echo "  example-compile    Compile example project"
	@echo "  example-clean      Clean up example project"
	@echo ""
	@echo "Release Commands:"
	@echo "  release            Create release with all platform binaries"
	@echo "  package-all        Create packages for all platforms"
	@echo ""
	@echo "Utility Commands:"
	@echo "  fmt                Format code"
	@echo "  pre-commit         Run pre-commit checks"
	@echo "  tidy               Update and tidy go modules"
	@echo "  deps-upgrade       Upgrade all dependencies"
	@echo "  help               Show this help message"

.PHONY: build build-all install clean test test-only test-race test-cover lint vuln-check pre-commit fmt tidy deps-upgrade deps-reset deps-list deps-cleancache list run run-help example-init example-validate example-compile example-clean release package-all dev-setup dev-gotooling dev-brew dev-watch docker-build docker-run docs-serve docs-build help