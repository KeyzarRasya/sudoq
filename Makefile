.PHONY: build clean test run-server run-agent install help

# Build configuration
BINARY_DIR=bin
SERVER_BINARY=$(BINARY_DIR)/sudoq-server
AGENT_BINARY=$(BINARY_DIR)/sudoq-agent
CLI_BINARY=$(BINARY_DIR)/sudoq
HASH_TOOL=$(BINARY_DIR)/hash-password

# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
GOCLEAN=$(GOCMD) clean
GOTEST=$(GOCMD) test
GOGET=$(GOCMD) get
GOMOD=$(GOCMD) mod

all: build

help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Available targets:'
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-20s\033[0m %s\n", $$1, $$2}'

build: ## Build all binaries
	@echo "Building sudoq..."
	@mkdir -p $(BINARY_DIR)
	$(GOBUILD) -o $(SERVER_BINARY) ./cmd/sudoq-server
	$(GOBUILD) -o $(AGENT_BINARY) ./cmd/sudoq-agent
	$(GOBUILD) -o $(CLI_BINARY) ./cmd/sudoq
	$(GOBUILD) -o $(HASH_TOOL) ./cmd/tools/hash_password.go
	@echo "Build complete! Binaries in $(BINARY_DIR)/"

build-server: ## Build only the server
	@mkdir -p $(BINARY_DIR)
	$(GOBUILD) -o $(SERVER_BINARY) ./cmd/sudoq-server

build-agent: ## Build only the agent
	@mkdir -p $(BINARY_DIR)
	$(GOBUILD) -o $(AGENT_BINARY) ./cmd/sudoq-agent

build-cli: ## Build only the CLI
	@mkdir -p $(BINARY_DIR)
	$(GOBUILD) -o $(CLI_BINARY) ./cmd/sudoq

clean: ## Remove build artifacts
	@echo "Cleaning..."
	$(GOCLEAN)
	rm -rf $(BINARY_DIR)
	@echo "Clean complete!"

deps: ## Download dependencies
	@echo "Downloading dependencies..."
	$(GOMOD) download
	$(GOMOD) tidy

test: ## Run tests
	$(GOTEST) -v ./...

run-server: build-server ## Run the server
	@echo "Starting server..."
	$(SERVER_BINARY)

run-agent: build-agent ## Run the agent
	@echo "Starting agent..."
	@if [ -z "$(SUDOQ_AGENT_TOKEN)" ]; then \
		echo "Error: SUDOQ_AGENT_TOKEN environment variable not set"; \
		exit 1; \
	fi
	$(AGENT_BINARY)

install: build ## Install binaries to /usr/local/bin (requires sudo)
	@echo "Installing binaries..."
	sudo cp $(SERVER_BINARY) /usr/local/bin/
	sudo cp $(AGENT_BINARY) /usr/local/bin/
	sudo cp $(CLI_BINARY) /usr/local/bin/
	@echo "Installation complete!"

db-setup: ## Setup database (requires psql)
	@echo "Setting up database..."
	createdb sudoq || true
	psql sudoq < migrations/001_initial_schema.sql
	@echo "Database setup complete!"

db-migrate: ## Run database migrations
	@echo "Running migrations..."
	psql sudoq < migrations/002_add_new_features.sql
	@echo "Migration complete!"

hash-password: ## Generate password hash (usage: make hash-password PASSWORD=yourpassword)
	@if [ -z "$(PASSWORD)" ]; then \
		echo "Usage: make hash-password PASSWORD=yourpassword"; \
		exit 1; \
	fi
	@$(HASH_TOOL) $(PASSWORD)

dev: ## Run development environment (server + agent)
	@echo "Starting development environment..."
	@echo "Make sure DATABASE_URL and SUDOQ_AGENT_TOKEN are set"
	@trap 'kill 0' SIGINT; \
	$(SERVER_BINARY) & \
	$(AGENT_BINARY) & \
	wait

release: ## Build release binaries (optimized)
	@echo "Building release binaries..."
	@mkdir -p $(BINARY_DIR)/release
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 $(GOBUILD) -ldflags="-s -w" -o $(BINARY_DIR)/release/sudoq-server-linux-amd64 ./cmd/sudoq-server
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 $(GOBUILD) -ldflags="-s -w" -o $(BINARY_DIR)/release/sudoq-agent-linux-amd64 ./cmd/sudoq-agent
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 $(GOBUILD) -ldflags="-s -w" -o $(BINARY_DIR)/release/sudoq-linux-amd64 ./cmd/sudoq
	CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 $(GOBUILD) -ldflags="-s -w" -o $(BINARY_DIR)/release/sudoq-darwin-amd64 ./cmd/sudoq
	CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 $(GOBUILD) -ldflags="-s -w" -o $(BINARY_DIR)/release/sudoq-darwin-arm64 ./cmd/sudoq
	@echo "Release binaries in $(BINARY_DIR)/release/"

docker-build: ## Build Docker images
	docker build -t sudoq-server:latest -f Dockerfile.server .
	docker build -t sudoq-agent:latest -f Dockerfile.agent .

fmt: ## Format code
	$(GOCMD) fmt ./...

lint: ## Run linter (requires golangci-lint)
	golangci-lint run

.DEFAULT_GOAL := help