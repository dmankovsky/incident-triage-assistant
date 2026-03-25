.PHONY: all build clean test coverage lint install deps migration docker docker-compose k8s deploy help

# Project variables
PROJECT_NAME := incident-triage-assistant
VERSION := $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
BUILD_TIME := $(shell date -u '+%Y-%m-%d_%H:%M:%S')
LDFLAGS := -ldflags "-X main.Version=$(VERSION) -X main.BuildTime=$(BUILD_TIME)"

# Build directories
BUILD_DIR := bin
CMD_SERVER := cmd/server
CMD_CLI := cmd/cli

# Go commands
GOCMD := go
GOBUILD := $(GOCMD) build
GOCLEAN := $(GOCMD) clean
GOTEST := $(GOCMD) test
GOGET := $(GOCMD) get
GOMOD := $(GOCMD) mod
GOFMT := $(GOCMD) fmt
GOVET := $(GOCMD) vet

all: deps build

## help: Show this help message
help:
	@echo 'Usage:'
	@sed -n 's/^##//p' ${MAKEFILE_LIST} | column -t -s ':' | sed -e 's/^/ /'

## build: Build both server and CLI binaries
build: build-server build-cli

## build-server: Build the server binary
build-server:
	@echo "Building server..."
	@mkdir -p $(BUILD_DIR)
	$(GOBUILD) $(LDFLAGS) -o $(BUILD_DIR)/incident-triage-server ./$(CMD_SERVER)

## build-cli: Build the CLI binary
build-cli:
	@echo "Building CLI..."
	@mkdir -p $(BUILD_DIR)
	$(GOBUILD) $(LDFLAGS) -o $(BUILD_DIR)/incident-triage-cli ./$(CMD_CLI)

## clean: Remove build artifacts
clean:
	@echo "Cleaning..."
	$(GOCLEAN)
	rm -rf $(BUILD_DIR)
	rm -f coverage.out

## test: Run unit tests
test:
	@echo "Running tests..."
	$(GOTEST) -v -race -coverprofile=coverage.out ./...

## test-integration: Run integration tests
test-integration:
	@echo "Running integration tests..."
	$(GOTEST) -v -race -tags=integration ./test/integration/...

## test-e2e: Run end-to-end tests
test-e2e:
	@echo "Running E2E tests..."
	$(GOTEST) -v -tags=e2e ./test/e2e/...

## coverage: Generate and view test coverage report
coverage: test
	@echo "Generating coverage report..."
	$(GOCMD) tool cover -html=coverage.out

## lint: Run linters (requires golangci-lint)
lint:
	@echo "Running linters..."
	@which golangci-lint > /dev/null || (echo "golangci-lint not installed. Run: curl -sSfL https://raw.githubusercontent.com/golangci/golangci-lint/master/install.sh | sh -s -- -b $(go env GOPATH)/bin" && exit 1)
	golangci-lint run

## fmt: Format code
fmt:
	@echo "Formatting code..."
	$(GOFMT) ./...

## vet: Run go vet
vet:
	@echo "Running go vet..."
	$(GOVET) ./...

## deps: Download dependencies
deps:
	@echo "Downloading dependencies..."
	$(GOMOD) download
	$(GOMOD) tidy

## install: Install binaries to GOPATH/bin
install: build
	@echo "Installing binaries..."
	cp $(BUILD_DIR)/incident-triage-server $(GOPATH)/bin/
	cp $(BUILD_DIR)/incident-triage-cli $(GOPATH)/bin/

## migration: Run database migrations
migration:
	@echo "Running migrations..."
	./scripts/migrate.sh

## docker: Build Docker image
docker:
	@echo "Building Docker image..."
	docker build -t $(PROJECT_NAME):$(VERSION) -f deployments/docker/Dockerfile .

## docker-compose-up: Start local development environment
docker-compose-up:
	@echo "Starting development environment..."
	docker-compose -f deployments/docker/docker-compose.yaml up -d

## docker-compose-down: Stop local development environment
docker-compose-down:
	@echo "Stopping development environment..."
	docker-compose -f deployments/docker/docker-compose.yaml down

## run-server: Run the server locally
run-server: build-server
	@echo "Starting server..."
	./$(BUILD_DIR)/incident-triage-server

## run-cli: Run the CLI with example alert
run-cli: build-cli
	@echo "Running CLI..."
	./$(BUILD_DIR)/incident-triage-cli analyze --help

# =============================================================================
# Deployment Targets
# =============================================================================

## docker-build: Build Docker image with version tags
docker-build:
	@echo "Building Docker image..."
	docker build \
		--build-arg VERSION=$(VERSION) \
		--build-arg BUILD_TIME=$(BUILD_TIME) \
		--build-arg GIT_COMMIT=$(shell git rev-parse HEAD 2>/dev/null || echo 'unknown') \
		-t incident-triage:$(VERSION) \
		-t incident-triage:latest \
		.

## docker-run: Run Docker container locally
docker-run: docker-build
	@echo "Running Docker container..."
	docker run -d \
		--name incident-triage \
		-p 8080:8080 \
		-v $(PWD)/config.yaml:/app/config.yaml \
		-v $(PWD)/data:/app/data \
		-e OPENAI_API_KEY="$(OPENAI_API_KEY)" \
		incident-triage:latest

## docker-stop: Stop and remove Docker container
docker-stop:
	@echo "Stopping Docker container..."
	docker stop incident-triage 2>/dev/null || true
	docker rm incident-triage 2>/dev/null || true

## compose-up: Start full stack with Docker Compose
compose-up:
	@echo "Starting Docker Compose stack..."
	docker-compose up -d

## compose-down: Stop Docker Compose stack
compose-down:
	@echo "Stopping Docker Compose stack..."
	docker-compose down

## compose-logs: View Docker Compose logs
compose-logs:
	docker-compose logs -f incident-triage

## k8s-deploy: Deploy to Kubernetes
k8s-deploy:
	@echo "Deploying to Kubernetes..."
	kubectl apply -f deployments/kubernetes/namespace.yaml
	kubectl apply -f deployments/kubernetes/serviceaccount.yaml
	kubectl apply -f deployments/kubernetes/configmap.yaml
	@echo "Note: Create secret manually before deploying:"
	@echo "  kubectl create secret generic incident-triage-secrets \\"
	@echo "    --namespace=incident-triage \\"
	@echo "    --from-literal=openai-api-key=sk-... \\"
	@echo "    --from-literal=api-token=\$$(openssl rand -base64 32)"
	kubectl apply -f deployments/kubernetes/deployment.yaml
	kubectl apply -f deployments/kubernetes/service.yaml
	kubectl apply -f deployments/kubernetes/ingress.yaml
	kubectl apply -f deployments/kubernetes/hpa.yaml

## k8s-delete: Delete from Kubernetes
k8s-delete:
	@echo "Deleting from Kubernetes..."
	kubectl delete -f deployments/kubernetes/ || true

## k8s-status: Check Kubernetes deployment status
k8s-status:
	@echo "Checking Kubernetes status..."
	kubectl get all -n incident-triage
	kubectl get ingress -n incident-triage
	kubectl get hpa -n incident-triage

## k8s-logs: View Kubernetes logs
k8s-logs:
	kubectl logs -f -n incident-triage deployment/incident-triage

## systemd-install: Install as systemd service
systemd-install: build-server
	@echo "Installing systemd service (requires sudo)..."
	sudo ./scripts/deploy.sh systemd

## deploy: Run deployment script
deploy:
	@echo "Usage: make deploy-docker|deploy-compose|deploy-k8s|deploy-systemd"

## deploy-docker: Deploy using Docker
deploy-docker:
	./scripts/deploy.sh docker

## deploy-compose: Deploy using Docker Compose
deploy-compose:
	./scripts/deploy.sh compose

## deploy-k8s: Deploy to Kubernetes
deploy-k8s:
	./scripts/deploy.sh kubernetes

## deploy-systemd: Deploy as systemd service
deploy-systemd:
	./scripts/deploy.sh systemd

# =============================================================================
# CI/CD Targets
# =============================================================================

## ci: Run CI pipeline locally
ci: lint test build

## release: Create release build
release:
	@echo "Creating release build..."
	./scripts/build.sh
	@echo "Release build complete!"
	@echo "Binaries in: $(BUILD_DIR)/"

