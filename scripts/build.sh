#!/usr/bin/env bash

# Build script for Incident Triage Assistant
# Builds binaries for multiple platforms with version information

set -euo pipefail

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Configuration
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(dirname "$SCRIPT_DIR")"
BIN_DIR="${PROJECT_ROOT}/bin"

# Version information
VERSION="${VERSION:-dev}"
BUILD_TIME="$(date -u '+%Y-%m-%d_%H:%M:%S')"
GIT_COMMIT="${GIT_COMMIT:-$(git rev-parse --short HEAD 2>/dev/null || echo 'unknown')}"

# Platforms to build for
PLATFORMS="${PLATFORMS:-linux/amd64 linux/arm64 darwin/amd64 darwin/arm64}"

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

build_binary() {
    local goos="$1"
    local goarch="$2"
    local component="$3"
    local output_name="$4"

    log_info "Building ${component} for ${goos}/${goarch}..."

    GOOS="$goos" GOARCH="$goarch" CGO_ENABLED=0 go build \
        -ldflags="-w -s \
        -X main.version=${VERSION} \
        -X main.buildTime=${BUILD_TIME} \
        -X main.gitCommit=${GIT_COMMIT}" \
        -o "${BIN_DIR}/${output_name}" \
        "./cmd/${component}"

    if [ $? -eq 0 ]; then
        log_info "✓ Built ${output_name}"
    else
        log_error "✗ Failed to build ${output_name}"
        return 1
    fi
}

main() {
    log_info "Starting build process..."
    log_info "Version: ${VERSION}"
    log_info "Build Time: ${BUILD_TIME}"
    log_info "Git Commit: ${GIT_COMMIT}"

    # Create bin directory
    mkdir -p "${BIN_DIR}"

    # Clean old binaries
    log_info "Cleaning old binaries..."
    rm -f "${BIN_DIR}"/incident-triage-*

    # Download dependencies
    log_info "Downloading dependencies..."
    cd "${PROJECT_ROOT}"
    go mod download
    go mod verify

    # Build for each platform
    for platform in ${PLATFORMS}; do
        IFS='/' read -r goos goarch <<< "$platform"

        # Build server
        output_name="incident-triage-server-${goos}-${goarch}"
        if [ "$goos" = "windows" ]; then
            output_name="${output_name}.exe"
        fi
        build_binary "$goos" "$goarch" "server" "$output_name"

        # Build CLI
        output_name="incident-triage-cli-${goos}-${goarch}"
        if [ "$goos" = "windows" ]; then
            output_name="${output_name}.exe"
        fi
        build_binary "$goos" "$goarch" "cli" "$output_name"
    done

    # Create symlinks for current platform
    log_info "Creating symlinks for current platform..."
    CURRENT_OS="$(uname -s | tr '[:upper:]' '[:lower:]')"
    CURRENT_ARCH="$(uname -m)"

    case "$CURRENT_ARCH" in
        x86_64)
            CURRENT_ARCH="amd64"
            ;;
        aarch64|arm64)
            CURRENT_ARCH="arm64"
            ;;
    esac

    if [ -f "${BIN_DIR}/incident-triage-server-${CURRENT_OS}-${CURRENT_ARCH}" ]; then
        ln -sf "incident-triage-server-${CURRENT_OS}-${CURRENT_ARCH}" "${BIN_DIR}/incident-triage-server"
        ln -sf "incident-triage-cli-${CURRENT_OS}-${CURRENT_ARCH}" "${BIN_DIR}/incident-triage-cli"
        log_info "✓ Created symlinks"
    fi

    # Generate checksums
    log_info "Generating checksums..."
    cd "${BIN_DIR}"
    sha256sum incident-triage-* > checksums.txt 2>/dev/null || shasum -a 256 incident-triage-* > checksums.txt
    log_info "✓ Generated checksums.txt"

    log_info "Build complete! Binaries are in ${BIN_DIR}"
    ls -lh "${BIN_DIR}"
}

# Run main function
main "$@"
