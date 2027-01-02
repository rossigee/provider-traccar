# ====================================================================================
# provider-traccar - Crossplane Provider for Traccar GPS Tracking
#
# This Makefile follows the standard Crossplane provider build patterns.
# It uses the build submodule infrastructure when available.
#
# Usage:
#   make              - Run default target (build)
#   make build        - Build the provider binary
#   make test         - Run tests
#   make lint         - Run linters
#   make security     - Run security checks
#   make check-diff   - Check diff for CI
#   make images       - Build Docker images
#   make release      - Build and publish release artifacts
#   make dev          - Run in dev mode
#   make run          - Run the provider locally
#   make help         - Show help
#

# ====================================================================================
# Setup Project
PROJECT_NAME := provider-traccar
PROJECT_REPO := github.com/rossigee/$(PROJECT_NAME)
export CROSSPLANE_VERSION ?= 2.5.0

# ====================================================================================
# Setup Go
GO_REQUIRED_VERSION ?= 1.27.5
NPROCS ?= 1
GO_TEST_PARALLEL := $(shell echo $$(( $(NPROCS) / 2 )))
GO_STATIC_PACKAGES = $(GO_PROJECT)/cmd/provider
GO_LDFLAGS += -X $(GO_PROJECT)/internal/version.Version=$(VERSION)
GO_SUBDIRS += cmd internal apis
GO111MODULE = on
GOLANGCILINT_VERSION ?= 2.15.0

# Determine the Go project path
ifeq ($(shell git rev-parse --is-inside-work-tree 2>/dev/null),true)
    GO_PROJECT := github.com/rossigee/$(PROJECT_NAME)
else
    GO_PROJECT := github.com/rossigee/$(PROJECT_NAME)
endif

# ====================================================================================
# Setup Output
VERSION ?= $(shell cat VERSION 2>/dev/null | tr -d '\n' || echo "0.0.0")
GO_OUT_DIR := .work/out

# Create work directory
$(shell mkdir -p $(GO_OUT_DIR))

# ====================================================================================
# Go Build
GO := go
GOFLAGS := -mod=mod
GO_BUILD := $(GO) build $(GOFLAGS)

.PHONY: go.build
go.build:
	@echo "Building $(PROJECT_NAME)..."
	@$(GO) version
	@if [ "$(shell $(GO) version | grep -o '[0-9.]*' | head -1)" \< "$(GO_REQUIRED_VERSION)" ]; then \
		echo "ERROR: Go version $(shell $(GO) version | grep -o '[0-9.]*' | head -1) is less than required $(GO_REQUIRED_VERSION)"; \
		exit 1; \
	fi
	@$(GO) build $(GOFLAGS) -ldflags "$(GO_LDFLAGS)" -o $(GO_OUT_DIR)/provider ./cmd/provider
	@echo "Built provider binary at $(GO_OUT_DIR)/provider"

# ====================================================================================
# Tests
.PHONY: test
test: go.build
	@echo "Running tests..."
	@$(GO) test $(GOFLAGS) -v -race -parallel $(GO_TEST_PARALLEL) ./...

.PHONY: test.coverage
test.coverage:
	@echo "Running tests with coverage..."
	@$(GO) test $(GOFLAGS) -v -race -coverprofile=coverage.out -covermode=atomic -parallel $(GO_TEST_PARALLEL) ./...
	@$(GO) tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated at coverage.html"

# ====================================================================================
# Lint
.PHONY: lint
lint:
	@echo "Running linters..."
	@# Install golangci-lint if not present
	@if ! command -v golangci-lint >/dev/null 2>&1; then \
		echo "Installing golangci-lint $(GOLANGCILINT_VERSION)..."; \
		go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v$(GOLANGCILINT_VERSION); \
	fi
	@golangci-lint run --timeout=5m ./...

# ====================================================================================
# Security
.PHONY: security
security:
	@echo "Running security checks..."
	@# Run go vet
	@$(GO) vet ./...
	@# Run staticcheck
	@if command -v staticcheck >/dev/null 2>&1; then \
		staticcheck ./...; \
	fi
	@# Run golangci-lint with security checks
	@golangci-lint run --enable=gosec --timeout=5m ./...

# ====================================================================================
# Check Diff
.PHONY: check-diff
check-diff:
	@echo "Checking diff..."
	@git diff --quiet || (echo "There are uncommitted changes"; git diff)
	@git status --porcelain || true

# ====================================================================================
# Images
PLATFORMS := linux_amd64 linux_arm64
REGISTRY_ORGS := ghcr.io/rossigee
IMAGES := provider-traccar

.PHONY: images
images:
	@echo "Building Docker images..."
	@# Build for linux/amd64
	docker build --platform linux/amd64 \
		--build-arg CROSSPLANE_VERSION=$(CROSSPLANE_VERSION) \
		--build-arg VERSION=$(VERSION) \
		-t $(REGISTRY_ORGS)/$(IMAGES):$(VERSION)-linux-amd64 \
		-t $(REGISTRY_ORGS)/$(IMAGES):latest \
		-f Dockerfile .
	@# Build for linux/arm64
	docker build --platform linux/arm64 \
		--build-arg CROSSPLANE_VERSION=$(CROSSPLANE_VERSION) \
		--build-arg VERSION=$(VERSION) \
		-t $(REGISTRY_ORGS)/$(IMAGES):$(VERSION)-linux-arm64 \
		-t $(REGISTRY_ORGS)/$(IMAGES):latest \
		-f Dockerfile .
	@echo "Docker images built successfully"

# ====================================================================================
# Release
.PHONY: release
release:
	@echo "Creating release artifacts..."
	@# Build for all platforms
	@for platform in $(PLATFORMS); do \
		echo "Building for $(platform)..."; \
		docker build --platform $$platform \
			--build-arg CROSSPLANE_VERSION=$(CROSSPLANE_VERSION) \
			--build-arg VERSION=$(VERSION) \
			-t $(REGISTRY_ORGS)/$(IMAGES):$(VERSION)-$$platform \
			-f Dockerfile .; \
	done
	@echo "Release artifacts created"

.PHONY: publish
publish:
	@echo "Publishing release artifacts..."
	@# This would push to GitHub Release and container registry
	@echo "To publish, run:"
	@echo "  git tag v$(VERSION)"
	@echo "  git push origin v$(VERSION)"
	@echo "  docker push $(REGISTRY_ORGS)/$(IMAGES):$(VERSION)"

# ====================================================================================
# Development
KIND := kind
KUBECTL := kubectl
HELM3 := helm
KIND_VERSION := 0.20.0

.PHONY: dev
dev:
	@echo "Starting dev environment..."
	@# Create kind cluster
	@kind create cluster --name=$(PROJECT_NAME)-dev
	@# Install CRDs
	@kubectl apply -R -f package/crds
	@# Start provider
	@go run cmd/provider/main.go --debug

.PHONY: dev-clean
dev-clean:
	@echo "Cleaning dev environment..."
	@kind delete cluster --name=$(PROJECT_NAME)-dev

# ====================================================================================
# Run
.PHONY: run
run: go.build
	@echo "Running provider locally..."
	@$(GO_OUT_DIR)/provider --debug

# ====================================================================================
# Help
.PHONY: help
help:
	@echo "provider-traccar - Crossplane Provider for Traccar GPS Tracking"
	@echo ""
	@echo "Usage: make [target]"
	@echo ""
	@echo "Build targets:"
	@echo "  build      - Build the provider binary"
	@echo "  images     - Build Docker images"
	@echo "  release    - Build and publish release artifacts"
	@echo ""
	@echo "Test targets:"
	@echo "  test       - Run tests"
	@echo "  test.coverage - Run tests with coverage"
	@echo ""
	@echo "Lint targets:"
	@echo "  lint       - Run linters"
	@echo "  security   - Run security checks"
	@echo ""
	@echo "Other targets:"
	@echo "  check-diff - Check diff for CI"
	@echo "  dev        - Run in dev mode (with kind cluster)"
	@echo "  run        - Run the provider locally"
	@echo "  clean      - Clean build artifacts"
	@echo "  help       - Show this help message"

# ====================================================================================
# Clean
.PHONY: clean
clean:
	@echo "Cleaning build artifacts..."
	@rm -rf $(GO_OUT_DIR)
	@rm -rf .work
	@echo "Cleaned"

# ====================================================================================
# Submodules
.PHONY: submodules
submodules:
	@echo "Updating submodules..."
	@git submodule sync
	@git submodule update --init --recursive
