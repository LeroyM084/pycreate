.PHONY: help build run test test-race cover vet lint fmt tidy install clean vuln bench release-snapshot

BINARY      := pycreate
PKG         := ./cmd/pycreate
COVER_FILE  := coverage.out

VERSION     ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
COMMIT      ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo none)
DATE        ?= $(shell date -u +%Y-%m-%dT%H:%M:%SZ)
LDFLAGS     := -s -w \
	-X github.com/LeroyM084/pycreate/internal/cli.version=$(VERSION) \
	-X github.com/LeroyM084/pycreate/internal/cli.commit=$(COMMIT) \
	-X github.com/LeroyM084/pycreate/internal/cli.date=$(DATE)

help: ## Print available targets
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-20s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

build: ## Build the binary
	go build -trimpath -ldflags '$(LDFLAGS)' -o $(BINARY) $(PKG)

run: ## Run the binary
	go run $(PKG)

test: ## Run all tests
	go test ./...

test-race: ## Run tests with the race detector
	go test -race ./...

cover: ## Run tests and produce coverage report
	go test -coverprofile=$(COVER_FILE) -covermode=atomic ./...
	go tool cover -func=$(COVER_FILE) | tail -1

bench: ## Run all benchmarks
	go test -bench=. -benchmem -run=^$$ ./...

vet: ## Run go vet
	go vet ./...

lint: ## Run golangci-lint (requires golangci-lint installed)
	golangci-lint run ./...

fmt: ## Format Go sources
	gofumpt -w . 2>/dev/null || gofmt -w .

tidy: ## Tidy Go modules
	go mod tidy

vuln: ## Scan dependencies for known vulnerabilities
	govulncheck ./...

install: ## Install the binary into GOBIN
	go install -trimpath -ldflags '$(LDFLAGS)' $(PKG)

release-snapshot: ## Build a local snapshot release with goreleaser
	goreleaser release --snapshot --clean --skip=publish

clean: ## Remove build artifacts
	rm -f $(BINARY) $(COVER_FILE)
	rm -rf dist
