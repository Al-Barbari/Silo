BINARY    := silo
BUILD_DIR := bin
CMD_PATH  := ./cmd/silo
MODULE    := github.com/Al-Barbari/silo

GOOS   ?= linux
GOARCH ?= amd64

.PHONY: all build build-all install test test-isolation test-integration \
        test-cover lint fmt vet clean tidy deps run help

# ── Default ───────────────────────────────────────────────────────────────

all: build

help: ## Show this help message
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | \
		awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-20s\033[0m %s\n", $$1, $$2}'

# ── Build ─────────────────────────────────────────────────────────────────

build: ## Build the silo binary
	@mkdir -p $(BUILD_DIR)
	GOOS=$(GOOS) GOARCH=$(GOARCH) go build -o $(BUILD_DIR)/$(BINARY) $(CMD_PATH)

build-all: ## Build binaries for linux/amd64 and linux/arm64
	@mkdir -p $(BUILD_DIR)
	GOOS=linux GOARCH=amd64 go build -o $(BUILD_DIR)/$(BINARY)-linux-amd64 $(CMD_PATH)
	GOOS=linux GOARCH=arm64 go build -o $(BUILD_DIR)/$(BINARY)-linux-arm64 $(CMD_PATH)

# ── Install ───────────────────────────────────────────────────────────────

install: ## Install the silo binary via go install
	go install $(CMD_PATH)

# ── Test ──────────────────────────────────────────────────────────────────

test: ## Run all unit tests
	go test ./...

test-isolation: ## Run isolation/security tests (requires root or CAP_SYS_ADMIN)
	go test -v ./tests/isolation/...

test-integration: ## Run CLI integration tests
	go test -v ./tests/integration/...

test-cover: ## Run tests with HTML coverage report
	go test -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

# ── Lint / Format ─────────────────────────────────────────────────────────

lint: ## Run golangci-lint
	golangci-lint run ./...

fmt: ## Format all Go source files
	gofmt -w .

vet: ## Run go vet
	go vet ./...

# ── Dev utilities ─────────────────────────────────────────────────────────

clean: ## Remove build artifacts and coverage files
	rm -rf $(BUILD_DIR) coverage.out coverage.html

tidy: ## Tidy Go module dependencies
	go mod tidy

deps: ## Download module dependencies
	go mod download

run: build ## Build and run the CLI
	./$(BUILD_DIR)/$(BINARY) $(ARGS)

