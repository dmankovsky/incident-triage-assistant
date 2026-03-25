#!/usr/bin/env bash

# Deploy script for Incident Triage Assistant
# Deploys to Docker, Kubernetes, or systemd

set -euo pipefail

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Configuration
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(dirname "$SCRIPT_DIR")"

# Deployment method (docker, kubernetes, systemd)
DEPLOY_METHOD="${1:-}"

# Functions
log_info() {
    echo -e "${GREEN}[INFO]${NC} $1"
}

log_warn() {
    echo -e "${YELLOW}[WARN]${NC} $1"
}

log_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

usage() {
    cat << USAGE
Usage: $0 <deployment-method>

Deployment methods:
  docker        Deploy using Docker
  compose       Deploy using Docker Compose
  kubernetes    Deploy to Kubernetes cluster
  systemd       Deploy as systemd service

Examples:
  $0 docker
  $0 compose
  $0 kubernetes
  $0 systemd
USAGE
    exit 1
}

deploy_docker() {
    log_info "Deploying with Docker..."

    # Build image
    log_info "Building Docker image..."
    docker build -t incident-triage:latest "${PROJECT_ROOT}"

    # Stop existing container
    log_info "Stopping existing container..."
    docker stop incident-triage 2>/dev/null || true
    docker rm incident-triage 2>/dev/null || true

    # Run container
    log_info "Starting container..."
    docker run -d \
        --name incident-triage \
        -p 8080:8080 \
        -v "${PROJECT_ROOT}/config.yaml:/app/config.yaml" \
        -v "${PROJECT_ROOT}/data:/app/data" \
        -e OPENAI_API_KEY="${OPENAI_API_KEY}" \
        incident-triage:latest

    log_info "✓ Docker deployment complete"
    log_info "Container is running at http://localhost:8080"
}

deploy_compose() {
    log_info "Deploying with Docker Compose..."

    cd "${PROJECT_ROOT}"

    # Start services
    log_info "Starting services..."
    docker-compose up -d

    log_info "✓ Docker Compose deployment complete"
    log_info "Services are running:"
    docker-compose ps
}

deploy_kubernetes() {
    log_info "Deploying to Kubernetes..."

    cd "${PROJECT_ROOT}/deployments/kubernetes"

    # Apply manifests
    log_info "Applying Kubernetes manifests..."
    kubectl apply -f namespace.yaml
    kubectl apply -f serviceaccount.yaml
    kubectl apply -f configmap.yaml
    
    log_warn "Note: You need to create the secret manually:"
    echo "kubectl create secret generic incident-triage-secrets \\"
    echo "  --namespace=incident-triage \\"
    echo "  --from-literal=openai-api-key=sk-... \\"
    echo "  --from-literal=api-token=\$(openssl rand -base64 32)"
    echo ""
    read -p "Have you created the secret? (y/N) " -n 1 -r
    echo
    if [[ ! $REPLY =~ ^[Yy]$ ]]; then
        log_error "Please create the secret first"
        exit 1
    fi

    kubectl apply -f deployment.yaml
    kubectl apply -f service.yaml
    kubectl apply -f ingress.yaml
    kubectl apply -f hpa.yaml

    # Wait for deployment
    log_info "Waiting for deployment to be ready..."
    kubectl rollout status deployment/incident-triage -n incident-triage --timeout=5m

    log_info "✓ Kubernetes deployment complete"
    kubectl get all -n incident-triage
}

deploy_systemd() {
    log_info "Deploying as systemd service..."

    # Check if running as root
    if [ "$EUID" -ne 0 ]; then
        log_error "Please run as root (or with sudo)"
        exit 1
    fi

    # Build binaries
    log_info "Building binaries..."
    "${SCRIPT_DIR}/build.sh"

    # Install binary
    log_info "Installing binary..."
    install -m 755 "${PROJECT_ROOT}/bin/incident-triage-server" /usr/local/bin/

    # Create user and directories
    log_info "Creating user and directories..."
    id -u incident-triage &>/dev/null || useradd --system --no-create-home --shell /bin/false incident-triage

    mkdir -p /etc/incident-triage
    mkdir -p /var/lib/incident-triage/data
    mkdir -p /var/log/incident-triage

    # Copy configuration
    log_info "Copying configuration..."
    cp "${PROJECT_ROOT}/config.yaml" /etc/incident-triage/

    # Set permissions
    chown -R incident-triage:incident-triage /etc/incident-triage
    chown -R incident-triage:incident-triage /var/lib/incident-triage
    chown -R incident-triage:incident-triage /var/log/incident-triage

    # Install systemd service
    log_info "Installing systemd service..."
    cp "${PROJECT_ROOT}/deployments/systemd/incident-triage.service" /etc/systemd/system/

    # Reload systemd
    systemctl daemon-reload

    # Enable and start service
    log_info "Enabling and starting service..."
    systemctl enable incident-triage
    systemctl start incident-triage

    log_info "✓ Systemd deployment complete"
    systemctl status incident-triage
}

main() {
    if [ -z "$DEPLOY_METHOD" ]; then
        usage
    fi

    case "$DEPLOY_METHOD" in
        docker)
            deploy_docker
            ;;
        compose)
            deploy_compose
            ;;
        kubernetes|k8s)
            deploy_kubernetes
            ;;
        systemd)
            deploy_systemd
            ;;
        *)
            log_error "Unknown deployment method: $DEPLOY_METHOD"
            usage
            ;;
    esac
}

# Run main function
main "$@"
