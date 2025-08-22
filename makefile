# Check to see if we can use ash, in Alpine images, or default to BASH.
SHELL_PATH = /bin/ash
SHELL = $(if $(wildcard $(SHELL_PATH)),/bin/ash,/bin/bash)

# ==============================================================================
# Go Installation
#
#	You need to have Go version 1.24 to run this code.
#
#	https://go.dev/dl/
#
#	If you are not allowed to update your Go frontend, you can install
#	and use a 1.24 frontend.
#
#	$ go install golang.org/dl/go1.24@latest
#	$ go1.24 download
#
#	This means you need to use `go1.24` instead of `go` for any command
#	using the Go frontend tooling from the makefile.

# ==============================================================================
# Define dependencies

GOLANG          := golang:1.24
ALPINE          := alpine:3.22
KIND            := kindest/node:v1.33.1
POSTGRES        := postgres:17.5

KIND_CLUSTER    := gobig-cluster
NAMESPACE       := gobig-system
APP_NAME        := gobig
BASE_IMAGE_NAME := localhost/gobig
VERSION         := 0.0.1
APP_IMAGE       := $(BASE_IMAGE_NAME)/$(APP_NAME):$(VERSION)

# ==============================================================================
# Install dependencies

dev-gotooling:
	go install github.com/divan/expvarmon@latest
	go install github.com/rakyll/hey@latest
	go install honnef.co/go/tools/cmd/staticcheck@latest
	go install golang.org/x/vuln/cmd/govulncheck@latest
	go install golang.org/x/tools/cmd/goimports@latest

dev-brew:
	brew update
	brew list kind || brew install kind
	brew list kubectl || brew install kubectl
	brew list kustomize || brew install kustomize
	brew list pgcli || brew install pgcli
	brew list watch || brew install watch

dev-docker:
	docker pull $(GOLANG) & \
	docker pull $(ALPINE) & \
	docker pull $(KIND) & \
	docker pull $(POSTGRES) & \
	wait;

# ==============================================================================
# Building containers

build: app

app:
	docker build \
		-f zarf/docker/dockerfile.app \
		-t $(APP_IMAGE) \
		--build-arg BUILD_REF=$(VERSION) \
		--build-arg BUILD_DATE=$(shell date -u +"%Y-%m-%dT%H:%M:%SZ") \
		.

# ==============================================================================
# Running tests

test-only:
	CGO_ENABLED=0 go test -count=1 ./...

lint:
	CGO_ENABLED=0 go vet ./...
	staticcheck -checks=all ./...

vuln-check:
	govulncheck ./...

test: test-only lint vuln-check

# ==============================================================================
# Modules support

tidy:
	go mod tidy
	go mod vendor

deps-list:
	go list -m -u -mod=readonly all

deps-upgrade:
	go get -u -v ./...
	go mod tidy
	go mod vendor

# ==============================================================================
# Administration

pgcli:
	pgcli postgresql://postgres:postgres@localhost

# ==============================================================================
# Development

run:
	go run api/services/main.go

# ==============================================================================
# Help

help:
	@echo "Usage: make <command>"
	@echo ""
	@echo "Commands:"
	@echo "  dev-gotooling           Install Go tooling"
	@echo "  dev-brew                Install brew dependencies"
	@echo "  dev-docker              Pull Docker images"
	@echo "  build                   Build the container"
	@echo "  test                    Run tests, lint, and vulnerability checks"
	@echo "  tidy                    Clean and vendor modules"
	@echo "  run                     Run the application"
	@echo "  help                    Show this help message"