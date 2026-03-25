# Phase 8: HTTP Server - COMPLETE ✅

## Summary

Phase 8 (HTTP Server) has been successfully implemented! The system now has a production-ready HTTP server with REST API endpoints, AlertManager webhook support, and comprehensive middleware for security and monitoring.

## What Was Built

### 1. Server Entrypoint (`cmd/server/main.go`)

Main server initialization with graceful shutdown.

**Features**:
- ✅ Configuration loading from file and environment
- ✅ Component initialization (LLM, storage, similarity, observability)
- ✅ Graceful shutdown with timeout
- ✅ Signal handling (SIGINT, SIGTERM)
- ✅ Automatic cleanup on exit
- ✅ Version information display

**Server Lifecycle**:
```
Start → Initialize → Listen → Handle Requests → Shutdown → Cleanup
```

### 2. Server Core (`internal/server/server.go`)

Main server struct and route setup.

**Features**:
- ✅ HTTP server with configurable timeouts
- ✅ Router setup with gorilla/mux
- ✅ Middleware chain (logging, recovery, CORS)
- ✅ Health and readiness endpoints
- ✅ Metrics endpoint
- ✅ API v1 route prefix

**Endpoints Configured**:
- `GET /health` - Health check
- `GET /readiness` - Readiness probe
- `GET /metrics` - Prometheus metrics
- `POST /api/v1/webhooks/alertmanager` - AlertManager webhook
- `POST /api/v1/triage` - Manual triage
- `GET /api/v1/incidents` - List incidents
- `GET /api/v1/incidents/{id}` - Get incident
- `PUT/PATCH /api/v1/incidents/{id}` - Update incident
- `GET /api/v1/incidents/{id}/similar` - Find similar
- `GET/POST /api/v1/search` - Similarity search
- `GET /api/v1/stats` - System statistics

### 3. API Handlers (`internal/server/handlers.go`)

Implementation of all API endpoints.

**Features**:
- ✅ Manual triage with format selection (text, JSON, markdown, slack)
- ✅ Incident listing with filters (status, severity, time, pagination)
- ✅ Incident retrieval by ID
- ✅ Incident updates (status, resolution, assignment)
- ✅ Similar incident search
- ✅ Text-based similarity search (GET and POST)
- ✅ System statistics

**Request/Response Handling**:
- JSON request parsing
- Query parameter extraction
- Error handling with consistent format
- Timeout management per endpoint

### 4. AlertManager Webhook (`internal/server/webhook.go`)

AlertManager integration for automatic alert processing.

**Features**:
- ✅ AlertManager v4 webhook format support
- ✅ Batch alert processing
- ✅ Alert format conversion
- ✅ Optional resolved alert processing
- ✅ Success/failure reporting per alert
- ✅ Notification hook for external systems
- ✅ Detailed webhook response with incident IDs

**Webhook Processing**:
```
Webhook → Parse Alerts → Convert Format → Analyze Each →
Report Success/Failures → Send Notifications
```

**Response Format**:
```json
{
  "success": true,
  "processed": 3,
  "failed": 0,
  "incident_ids": ["inc-001", "inc-002", "inc-003"],
  "errors": []
}
```

### 5. Middleware (`internal/server/middleware.go`)

Security and operational middleware.

**Features**:
- ✅ **Logging Middleware**: Request logging with duration
- ✅ **Recovery Middleware**: Panic recovery with stack trace
- ✅ **CORS Middleware**: Configurable cross-origin support
- ✅ **Auth Middleware**: API key/bearer token authentication
- ✅ **Rate Limit Middleware**: Simple IP-based rate limiting

**Logging Format**:
```
2024/01/15 10:00:00 POST /api/v1/triage 200 1.234s 192.168.1.100
```

**CORS Support**:
- Configurable allowed origins
- Preflight request handling
- Wildcard support for development

**Authentication**:
- X-API-Key header support
- Authorization Bearer token support
- Automatic health check exemption

**Rate Limiting**:
- Per-IP request counting
- Configurable requests per minute
- Automatic reset window
- Rate limit headers in response

### 6. Response Utilities (`internal/server/response.go`)

Standardized response formatting.

**Features**:
- ✅ `respondJSON()` - Send JSON responses
- ✅ `respondError()` - Send error responses
- ✅ `respondText()` - Send plain text responses
- ✅ Consistent error format across all endpoints

**Error Response Format**:
```json
{
  "success": false,
  "message": "Human-readable message",
  "error": "Detailed error description"
}
```

### 7. Configuration Updates

Extended `ServerConfig` with webhook and security settings.

**New Fields**:
```go
type ServerConfig struct {
    // ... existing fields ...
    RequestTimeout         time.Duration
    WebhookTimeout         time.Duration
    EnableCORS             bool
    CORSOrigins            []string
    EnableRateLimit        bool
    RateLimitPerMinute     int
    ProcessResolvedAlerts  bool
    WebhookNotifyURL       string
}
```

### 8. Documentation & Examples

Comprehensive documentation and configuration examples.

**Files Created**:
- `internal/server/README.md` - Complete API reference
- `examples/alertmanager/config.yml` - AlertManager integration example

## File Summary

```
cmd/server/
└── main.go                    ✅ Server entrypoint (165 lines)

internal/server/
├── server.go                  ✅ Core server (95 lines)
├── handlers.go                ✅ API handlers (360 lines)
├── webhook.go                 ✅ AlertManager webhook (130 lines)
├── middleware.go              ✅ Middleware (170 lines)
├── response.go                ✅ Response utilities (35 lines)
└── README.md                  ✅ API documentation (650 lines)

internal/config/
├── config.go                  ✅ Updated with ServerConfig
└── defaults.go                ✅ Updated with server defaults

examples/alertmanager/
└── config.yml                 ✅ AlertManager integration example
```

**Total**: ~1,605 lines of code + documentation

## Key Capabilities

### 1. REST API

```bash
# Health check
curl http://localhost:8080/health

# Manual triage
curl -X POST http://localhost:8080/api/v1/triage \
  -H "Content-Type: application/json" \
  -d '{"alert": {...}}'

# List incidents
curl "http://localhost:8080/api/v1/incidents?status=active&limit=20"

# Get incident
curl http://localhost:8080/api/v1/incidents/inc-123

# Update incident
curl -X PATCH http://localhost:8080/api/v1/incidents/inc-123 \
  -H "Content-Type: application/json" \
  -d '{"status": "resolved"}'

# Search
curl "http://localhost:8080/api/v1/search?q=database+timeout"
```

### 2. AlertManager Integration

**AlertManager Configuration**:
```yaml
receivers:
  - name: 'incident-triage'
    webhook_configs:
      - url: 'http://incident-triage:8080/api/v1/webhooks/alertmanager'
        send_resolved: false
```

**Automatic Alert Processing**:
- Receives webhooks from AlertManager
- Analyzes each alert automatically
- Creates incidents in database
- Returns processing status
- Optionally sends notifications

### 3. Middleware Stack

```
Request → Logging → Recovery → CORS → Auth → Rate Limit → Handler
```

**Protection Features**:
- Panic recovery (no crashes)
- Request logging (audit trail)
- CORS (browser security)
- Authentication (API security)
- Rate limiting (abuse prevention)

### 4. Monitoring Integration

**Kubernetes Probes**:
```yaml
livenessProbe:
  httpGet:
    path: /health
    port: 8080

readinessProbe:
  httpGet:
    path: /readiness
    port: 8080
```

**Health Checks**:
- `/health` - Always returns 200 if server is running
- `/readiness` - Returns 200 if backend is ready
- `/metrics` - System statistics

## Configuration

### Minimal Configuration

```yaml
server:
  host: "0.0.0.0"
  port: 8080
  enable_cors: true

llm:
  providers:
    - name: openai
      type: openai
      api_key: ${OPENAI_API_KEY}
      model: gpt-3.5-turbo

storage:
  type: sqlite
  path: ./data/incidents.db
```

### Production Configuration

```yaml
server:
  host: "0.0.0.0"
  port: 8080

  # Timeouts
  read_timeout: 30s
  write_timeout: 30s
  request_timeout: 60s
  webhook_timeout: 90s

  # TLS
  enable_tls: true
  tls_cert_file: /etc/tls/cert.pem
  tls_key_file: /etc/tls/key.pem

  # Authentication
  enable_auth: true
  auth_token: ${API_TOKEN}

  # CORS
  enable_cors: true
  cors_origins:
    - "https://dashboard.company.com"

  # Rate Limiting
  enable_rate_limit: true
  rate_limit_per_minute: 60

  # Webhooks
  process_resolved_alerts: false
```

## Running the Server

### Development

```bash
# Build
make build-server

# Run
./bin/incident-triage-server

# Server listening on 0.0.0.0:8080
# Health check: http://0.0.0.0:8080/health
# API endpoints: http://0.0.0.0:8080/api/v1/
```

### Docker

```bash
# Build image
docker build -t incident-triage:latest .

# Run container
docker run -p 8080:8080 \
  -v ./config.yaml:/app/config.yaml \
  -e OPENAI_API_KEY="${OPENAI_API_KEY}" \
  incident-triage:latest
```

### Docker Compose

```yaml
version: '3.8'
services:
  incident-triage:
    image: incident-triage:latest
    ports:
      - "8080:8080"
    environment:
      - OPENAI_API_KEY=${OPENAI_API_KEY}
    volumes:
      - ./config.yaml:/app/config.yaml
      - ./data:/app/data
```

### Kubernetes

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: incident-triage
spec:
  replicas: 2
  selector:
    matchLabels:
      app: incident-triage
  template:
    metadata:
      labels:
        app: incident-triage
    spec:
      containers:
      - name: incident-triage
        image: incident-triage:latest
        ports:
        - containerPort: 8080
        env:
        - name: OPENAI_API_KEY
          valueFrom:
            secretKeyRef:
              name: incident-triage-secrets
              key: openai-api-key
        livenessProbe:
          httpGet:
            path: /health
            port: 8080
        readinessProbe:
          httpGet:
            path: /readiness
            port: 8080
```

## API Examples

### Triage Analysis

```bash
# Analyze an alert
curl -X POST http://localhost:8080/api/v1/triage \
  -H "Content-Type: application/json" \
  -d '{
    "alert": {
      "status": "firing",
      "labels": {
        "alertname": "HighErrorRate",
        "severity": "critical",
        "service": "api"
      },
      "annotations": {
        "summary": "API error rate above threshold"
      }
    },
    "format": "json"
  }'

# Response:
{
  "success": true,
  "report": {
    "incident_id": "inc-123",
    "root_cause_hypothesis": "Database connection pool exhausted",
    "confidence": 0.85,
    "recommendations": [...]
  }
}
```

### Incident Management

```bash
# List active critical incidents
curl "http://localhost:8080/api/v1/incidents?status=active&severity=critical"

# Get incident details
curl http://localhost:8080/api/v1/incidents/inc-123

# Update incident
curl -X PATCH http://localhost:8080/api/v1/incidents/inc-123 \
  -H "Content-Type: application/json" \
  -d '{
    "status": "resolved",
    "resolution": "Increased database connection pool",
    "resolved_at": "2024-01-15T12:00:00Z"
  }'

# Find similar incidents
curl "http://localhost:8080/api/v1/incidents/inc-123/similar?limit=5"
```

### Search

```bash
# Text-based search (GET)
curl "http://localhost:8080/api/v1/search?q=database+timeout&limit=10"

# Text-based search (POST with filters)
curl -X POST http://localhost:8080/api/v1/search \
  -H "Content-Type: application/json" \
  -d '{
    "query": "database timeout",
    "limit": 10,
    "minimum_similarity": 0.7,
    "include_statuses": ["resolved"]
  }'
```

## Integration Workflows

### AlertManager → Triage → Slack

```yaml
# AlertManager sends alert
→ HTTP POST /api/v1/webhooks/alertmanager

# Server analyzes alert
→ Creates incident inc-123
→ Calls webhook_notify_url

# Notification service sends to Slack
→ Posts formatted report to #incidents channel
```

### Manual Triage Workflow

```bash
# 1. Receive alert (manual or from system)
# 2. Submit for triage
curl -X POST /api/v1/triage -d @alert.json

# 3. Get incident ID from response
# 4. Find similar past incidents
curl /api/v1/incidents/inc-123/similar

# 5. Assign to engineer
curl -X PATCH /api/v1/incidents/inc-123 \
  -d '{"assigned_to": "jane@company.com"}'

# 6. Mark resolved
curl -X PATCH /api/v1/incidents/inc-123 \
  -d '{"status": "resolved", "resolution": "Fixed by restarting service"}'
```

## Security

### Authentication

```bash
# Using X-API-Key header
curl -H "X-API-Key: your-secret-token" \
  http://localhost:8080/api/v1/incidents

# Using Authorization header
curl -H "Authorization: Bearer your-secret-token" \
  http://localhost:8080/api/v1/incidents
```

**Configuration**:
```yaml
server:
  enable_auth: true
  auth_token: "${API_TOKEN}"  # From environment
```

### TLS

```yaml
server:
  enable_tls: true
  tls_cert_file: /path/to/cert.pem
  tls_key_file: /path/to/key.pem
```

### CORS

```yaml
server:
  enable_cors: true
  cors_origins:
    - "https://dashboard.company.com"
    - "https://app.company.com"
```

### Rate Limiting

```yaml
server:
  enable_rate_limit: true
  rate_limit_per_minute: 60  # 60 requests per minute per IP
```

## Testing

### Health Check

```bash
# Liveness
curl http://localhost:8080/health
# {"status":"ok","time":"2024-01-15T10:00:00Z"}

# Readiness
curl http://localhost:8080/readiness
# {"status":"ready","time":"2024-01-15T10:00:00Z"}
```

### Webhook Test

```bash
# Test AlertManager webhook
curl -X POST http://localhost:8080/api/v1/webhooks/alertmanager \
  -H "Content-Type: application/json" \
  -d @examples/alertmanager/webhook.json
```

### Load Test

```bash
# Simple load test with apache bench
ab -n 1000 -c 10 http://localhost:8080/health

# Stress test triage endpoint
ab -n 100 -c 5 -p alert.json -T application/json \
  http://localhost:8080/api/v1/triage
```

## Troubleshooting

### Server Won't Start

```bash
# Check port availability
lsof -i :8080

# Verify config
cat config.yaml

# Check logs
./bin/incident-triage-server 2>&1 | tee server.log
```

### Webhook Not Receiving Alerts

```bash
# Test AlertManager connectivity
curl http://alertmanager:9093/api/v2/status

# Test webhook endpoint
curl -X POST http://incident-triage:8080/api/v1/webhooks/alertmanager \
  -d '{"alerts":[]}'

# Check AlertManager logs
docker logs alertmanager
```

### High Memory Usage

```bash
# Check incident count
curl http://localhost:8080/api/v1/stats

# Limit query results
curl "http://localhost:8080/api/v1/incidents?limit=100"

# Monitor with metrics
watch -n 1 'curl -s http://localhost:8080/metrics'
```

## Completion Checklist

- [x] Server entrypoint with graceful shutdown
- [x] HTTP server with route setup
- [x] Health and readiness endpoints
- [x] Manual triage endpoint
- [x] Incident CRUD endpoints
- [x] Similar incident search endpoint
- [x] Text-based search endpoint (GET and POST)
- [x] Statistics endpoint
- [x] AlertManager webhook handler
- [x] Logging middleware
- [x] Recovery middleware
- [x] CORS middleware
- [x] Authentication middleware
- [x] Rate limiting middleware
- [x] Response utilities
- [x] Configuration updates
- [x] Comprehensive documentation
- [x] AlertManager integration example

---

**Phase 8: COMPLETE** ✅

**Total Project Progress**: ~85% (Phases 1-8 of 10)

**Files Created**: 9 files (~1,605 LOC)

**Next**: Phase 9 - Documentation (Architecture guide, API reference, deployment guide)

**Remaining to MVP**: Phases 9-10 (Documentation + Deployment)
