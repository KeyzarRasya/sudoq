.PHONY: build clean test run-server run-agent install help

# Build configuration
BINARY_DIR=bin
SERVER_BINARY=$(BINARY_DIR)/sudoq-server
AGENT_BINARY=$(BINARY_DIR)/sudoq-agent
CLI_BINARY=$(BINARY_DIR)/sudoq
HASH_TOOL=$(BINARY_DIR)/hash-password
CONFIG_DIR=/etc/sudoq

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
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-25s\033[0m %s\n", $$1, $$2}'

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

cli:
	@mkdir -p $(HOME)/.sudoq
	@echo '{' > $(HOME)/.sudoq/config.json
	@echo '  "server_url": "",' >> $(HOME)/.sudoq/config.json
	@echo '  "token": ""' >> $(HOME)/.sudoq/config.json
	@echo '}' >> $(HOME)/.sudoq/config.json
	@echo "Created $(HOME)/.sudoq/config.json"
	cp bin/sudoq /usr/local/bin
	@echo "Moving sudoq to /usr/local/bin"
	@echo ""
	@echo "Please configure the server_url at ${HOME}/.sudoq/config.json"
	@echo "Start type 'sudoq' on your terminal!"


server-init:
	@mkdir -p ${CONFIG_DIR}
	@touch ${CONFIG_DIR}/.env.server
	@echo "DATABASE_URL=" >> ${CONFIG_DIR}/.env.server
	@echo "JWT_SECRET=" >> ${CONFIG_DIR}/.env.server
	@echo "PORT=" >> ${CONFIG_DIR}/.env.server
	@echo "Creating Config .env variables at ${CONFIG_DIR}"

agent-init:
	@mkdir -p ${CONFIG_DIR}
	@touch ${CONFIG_DIR}/.env.agent
	@echo "SUDOQ_AGENT_TOKEN=" >> ${CONFIG_DIR}/.env.agent
	@echo "SUDOQ_SERVER_URL=" >> ${CONFIG_DIR}/.env.agent
	@echo "Creating Config .env variables at ${CONFIG_DIR}"

systemd-server: ## Generate systemd service file for sudoq-server
	@echo "Generating systemd service file for sudoq-server..."
	@mkdir -p dist
	@echo "[Unit]" > dist/sudoq-server.service
	@echo "Description=SudoQ Server" >> dist/sudoq-server.service
	@echo "After=network.target" >> dist/sudoq-server.service
	@echo "" >> dist/sudoq-server.service
	@echo "[Service]" >> dist/sudoq-server.service
	@echo "Type=simple" >> dist/sudoq-server.service
	@echo "ExecStart=/usr/local/bin/sudoq-server" >> dist/sudoq-server.service
	@echo "Restart=on-failure" >> dist/sudoq-server.service
	@echo "" >> dist/sudoq-server.service
	@echo "[Install]" >> dist/sudoq-server.service
	@echo "WantedBy=multi-user.target" >> dist/sudoq-server.service

systemd-agent: ## Generate systemd service file for sudoq-agent
	@echo "Generating systemd service file for sudoq-agent..."
	@mkdir -p dist
	@echo "[Unit]" > dist/sudoq-agent.service
	@echo "Description=SudoQ Agent" >> dist/sudoq-agent.service
	@echo "After=network.target" >> dist/sudoq-agent.service
	@echo "" >> dist/sudoq-agent.service
	@echo "[Service]" >> dist/sudoq-agent.service
	@echo "Type=simple" >> dist/sudoq-agent.service
	@echo "ExecStart=/usr/local/bin/sudoq-agent" >> dist/sudoq-agent.service
	@echo "Restart=on-failure" >> dist/sudoq-agent.service
	@echo "" >> dist/sudoq-agent.service
	@echo "[Install]" >> dist/sudoq-agent.service
	@echo "WantedBy=multi-user.target" >> dist/sudoq-agent.service
	@echo "Created dist/sudoq-agent.service"

install-systemd-server: ## Install systemd service for sudoq-server (requires sudo)
	@echo "Moving sudoq-server to /usr/local/bin"
	mv bin/sudoq-server /usr/local/bin/
	@echo "Installing systemd service for sudoq-server..."
	sudo cp dist/sudoq-server.service /etc/systemd/system/
	sudo mkdir -p /etc/sudoq
	@echo "Please create /etc/sudoq/server.env with the required environment variables."
	sudo systemctl daemon-reload
	sudo systemctl enable sudoq-server
	@echo "Systemd service for sudoq-server installed and enabled."
	@echo "Start with 'sudo systemctl start sudoq-server'"

install-systemd-agent: ## Install systemd service for sudoq-agent (requires sudo)
	@echo "Moving sudoq-agent to /usr/local/bin"
	mv bin/sudoq-agent /usr/local/bin/
	@echo "Installing systemd service for sudoq-agent..."
	sudo cp dist/sudoq-agent.service /etc/systemd/system/
	sudo mkdir -p /etc/sudoq
	@echo "Please create /etc/sudoq/agent.env with the required environment variables."
	sudo systemctl daemon-reload
	sudo systemctl enable sudoq-agent
	@echo "Systemd service for sudoq-agent installed and enabled."
	@echo "Start with 'sudo systemctl start sudoq-agent'"

uninstall-systemd-server: ## Uninstall systemd service for sudoq-server (requires sudo)
	@echo "Uninstalling systemd service for sudoq-server..."
	sudo systemctl stop sudoq-server
	sudo systemctl disable sudoq-server
	sudo rm /etc/systemd/system/sudoq-server.service
	sudo systemctl daemon-reload
	@echo "Systemd service for sudoq-server uninstalled."

uninstall-systemd-agent: ## Uninstall systemd service for sudoq-agent (requires sudo)
	@echo "Uninstalling systemd service for sudoq-agent..."
	sudo systemctl stop sudoq-agent
	sudo systemctl disable sudoq-agent
	sudo rm /etc/systemd/system/sudoq-agent.service
	sudo systemctl daemon-reload
	@echo "Systemd service for sudoq-agent uninstalled."