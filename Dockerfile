# Multi-stage Dockerfile for Incident Triage Assistant
# Optimized for production with minimal image size and security

# Stage 1: Build stage
FROM golang:1.21-alpine AS builder

# Install build dependencies (including CGO for SQLite)
RUN apk add --no-cache \
    git \
    make \
    ca-certificates \
    tzdata \
    gcc \
    musl-dev \
    sqlite-dev

# Set working directory
WORKDIR /build

# Copy go mod files first for better caching
COPY go.mod go.sum ./
RUN go mod download && go mod verify

# Copy source code
COPY . .

# Build the application
# CGO_ENABLED=0 for static binary
# -ldflags for smaller binary and version info
ARG VERSION=dev
ARG BUILD_TIME
ARG GIT_COMMIT

RUN CGO_ENABLED=1 GOOS=linux go build \
    -ldflags="-w -s \
    -X main.version=${VERSION} \
    -X main.buildTime=${BUILD_TIME} \
    -X main.gitCommit=${GIT_COMMIT}" \
    -o incident-triage-server \
    ./cmd/server

# TODO: Fix CLI build errors before uncommenting
# RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
#     -ldflags="-w -s \
#     -X main.version=${VERSION} \
#     -X main.buildTime=${BUILD_TIME} \
#     -X main.gitCommit=${GIT_COMMIT}" \
#     -o incident-triage-cli \
#     ./cmd/cli

# Verify binaries
RUN ./incident-triage-server --version || true
# RUN ./incident-triage-cli --version || true

# Stage 2: Runtime stage
FROM alpine:latest

# Install runtime dependencies
RUN apk add --no-cache \
    ca-certificates \
    tzdata \
    curl

# Create non-root user
RUN addgroup -g 1000 incident && \
    adduser -D -u 1000 -G incident incident

# Set working directory
WORKDIR /app

# Copy binaries from builder
COPY --from=builder /build/incident-triage-server /app/
# TODO: Re-enable when CLI build is fixed
# COPY --from=builder /build/incident-triage-cli /app/

# Copy example configuration
COPY --from=builder /build/configs/config.yaml.example /app/config.yaml.example

# Copy example alerts
COPY --from=builder /build/examples/alerts /app/examples/alerts

# Create necessary directories
RUN mkdir -p /app/data /app/logs && \
    chown -R incident:incident /app

# Switch to non-root user
USER incident

# Expose server port
EXPOSE 8080

# Add labels
LABEL maintainer="your-email@company.com" \
      org.opencontainers.image.title="Incident Triage Assistant" \
      org.opencontainers.image.description="AI-powered incident triage system" \
      org.opencontainers.image.version="${VERSION}" \
      org.opencontainers.image.source="https://github.com/yourusername/incident-triage-assistant"

# Health check
HEALTHCHECK --interval=30s --timeout=3s --start-period=10s --retries=3 \
    CMD curl -f http://localhost:8080/health || exit 1

# Default command runs the server
ENTRYPOINT ["/app/incident-triage-server"]

# Default config file location
CMD ["--config", "/app/config.yaml"]
