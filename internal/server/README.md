# Server Package

HTTP server providing REST API and AlertManager webhook support for the Incident Triage Assistant.

## Overview

The server package implements a production-ready HTTP server with:
- REST API for triage operations
- AlertManager webhook endpoint
- Health checks and readiness probes
- CORS support
- Authentication middleware
- Rate limiting
- Graceful shutdown
- Structured logging
- Panic recovery

## API Endpoints

### Health & Monitoring

#### `GET /health`
Health check endpoint.

**Response**:
```json
{
  "status": "ok",
  "time": "2024-01-15T10:00:00Z"
}
```

#### `GET /readiness`
Readiness probe for Kubernetes deployments.

**Response**:
```json
{
  "status": "ready",
  "time": "2024-01-15T10:00:00Z"
}
```

#### `GET /metrics`
Prometheus metrics endpoint (basic stats).

**Response**:
```json
{
  "total_incidents": 1234,
  "total_embeddings": 1234,
  "active_incidents": 45
}
```

### Webhooks

#### `POST /api/v1/webhooks/alertmanager`
Receive AlertManager webhook and automatically analyze alerts.

**Request** (AlertManager format):
```json
{
  "version": "4",
  "groupKey": "{}:{alertname=\"HighErrorRate\"}",
  "status": "firing",
  "alerts": [
    {
      "status": "firing",
      "labels": {
        "alertname": "HighErrorRate",
        "severity": "critical",
        "service": "api"
      },
      "annotations": {
        "summary": "API error rate above threshold"
      },
      "startsAt": "2024-01-15T10:00:00Z",
      "fingerprint": "abc123"
    }
  ]
}
```

**Response**:
```json
{
  "success": true,
  "processed": 1,
  "failed": 0,
  "incident_ids": ["inc-123"]
}
```

### Triage Operations

#### `POST /api/v1/triage`
Manually trigger triage analysis for an alert.

**Request**:
```json
{
  "alert": {
    "status": "firing",
    "labels": {
      "alertname": "HighErrorRate",
      "severity": "critical"
    },
    "annotations": {
      "summary": "Error rate above threshold"
    }
  },
  "no_save": false,
  "no_enrich": false,
  "format": "json"
}
```

**Response**:
```json
{
  "success": true,
  "report": {
    "id": "report-123",
    "incident_id": "inc-123",
    "root_cause_hypothesis": "Database connection pool exhausted",
    "confidence": 0.85,
    "recommendations": [...]
  }
}
```

### Incident Operations

#### `GET /api/v1/incidents`
List incidents with optional filtering.

**Query Parameters**:
- `limit` - Maximum number of results (default: 10)
- `offset` - Pagination offset (default: 0)
- `status` - Filter by status (active, resolved)
- `severity` - Filter by severity (critical, high, medium, low)
- `since` - Duration (e.g., 24h, 7d)
- `sort_by` - Sort field (default: created_at)
- `sort_order` - Sort direction (asc, desc)

**Example**: `GET /api/v1/incidents?status=active&severity=critical&limit=20`

**Response**:
```json
{
  "incidents": [
    {
      "id": "inc-123",
      "title": "High API Error Rate",
      "status": "active",
      "severity": "critical",
      "created_at": "2024-01-15T10:00:00Z"
    }
  ],
  "count": 1,
  "limit": 20,
  "offset": 0
}
```

#### `GET /api/v1/incidents/{id}`
Get a specific incident by ID.

**Response**:
```json
{
  "id": "inc-123",
  "title": "High API Error Rate",
  "description": "API experiencing 5% error rate",
  "status": "active",
  "severity": "critical",
  "root_cause_hypothesis": "Database pool exhausted",
  "confidence": 0.85,
  "tags": ["api", "database", "critical"],
  "created_at": "2024-01-15T10:00:00Z"
}
```

#### `PUT /PATCH /api/v1/incidents/{id}`
Update an incident.

**Request**:
```json
{
  "status": "resolved",
  "resolution": "Increased database connection pool size",
  "assigned_to": "john@company.com",
  "tags": ["api", "database", "resolved"],
  "resolved_at": "2024-01-15T12:00:00Z"
}
```

**Response**:
```json
{
  "id": "inc-123",
  "status": "resolved",
  "resolution": "Increased database connection pool size",
  "updated_at": "2024-01-15T12:00:00Z"
}
```

#### `GET /api/v1/incidents/{id}/similar`
Find similar incidents to a specific incident.

**Query Parameters**:
- `limit` - Maximum results (default: 5)
- `min_similarity` - Minimum similarity score (default: 0.7)

**Response**:
```json
{
  "incident_id": "inc-123",
  "similar": [
    {
      "id": "inc-456",
      "title": "Database Connection Timeout",
      "similarity": 0.92,
      "root_cause": "Connection pool too small",
      "resolution": "Increased pool size"
    }
  ],
  "count": 1
}
```

### Search

#### `GET /api/v1/search` or `POST /api/v1/search`
Text-based similarity search.

**GET Example**: `GET /api/v1/search?q=database timeout&limit=10`

**POST Request**:
```json
{
  "query": "database timeout",
  "limit": 10,
  "minimum_similarity": 0.6,
  "include_statuses": ["resolved"],
  "severity": "critical"
}
```

**Response**:
```json
{
  "query": "database timeout",
  "results": [
    {
      "id": "inc-456",
      "title": "Database Connection Timeout",
      "similarity": 0.89,
      "status": "resolved"
    }
  ],
  "count": 1
}
```

### Statistics

#### `GET /api/v1/stats`
Get system statistics.

**Response**:
```json
{
  "total_incidents": 1234,
  "total_embeddings": 1234,
  "active_incidents": 45,
  "resolved_incidents": 1189,
  "avg_resolution_time": "2h15m"
}
```

## Configuration

### Server Configuration

```yaml
server:
  host: "0.0.0.0"
  port: 8080

  # Timeouts
  read_timeout: 30s
  write_timeout: 30s
  idle_timeout: 120s
  request_timeout: 60s       # Per-request timeout
  webhook_timeout: 90s       # AlertManager webhook timeout

  # TLS
  enable_tls: false
  tls_cert_file: "/path/to/cert.pem"
  tls_key_file: "/path/to/key.pem"

  # Authentication
  enable_auth: false
  auth_token: "${API_TOKEN}"

  # CORS
  enable_cors: true
  cors_origins:
    - "*"
    # - "https://dashboard.company.com"

  # Rate Limiting
  enable_rate_limit: false
  rate_limit_per_minute: 60

  # Webhook Settings
  process_resolved_alerts: false
  webhook_notify_url: ""     # Optional notification URL
```

### Environment Variables

```bash
# Server
export SERVER_PORT=8080
export SERVER_ENABLE_TLS=false
export API_TOKEN="your-secret-token"

# Full config file
export CONFIG_FILE=/path/to/config.yaml
```

## Running the Server

### Development

```bash
# Build
make build-server

# Run
./bin/incident-triage-server

# Or directly
go run cmd/server/main.go
```

### Production

```bash
# With config file
./bin/incident-triage-server

# With environment variables
export CONFIG_FILE=/etc/incident-triage/config.yaml
export SERVER_PORT=8080
./bin/incident-triage-server
```

### Docker

```bash
# Build
docker build -t incident-triage:latest -f deployments/docker/Dockerfile .

# Run
docker run -p 8080:8080 \
  -v ./config.yaml:/app/config.yaml \
  -e OPENAI_API_KEY="${OPENAI_API_KEY}" \
  incident-triage:latest
```

### Kubernetes

```bash
# Apply manifests
kubectl apply -f deployments/kubernetes/

# Check status
kubectl get pods -l app=incident-triage
kubectl logs -f deployment/incident-triage
```

## Middleware

### Logging Middleware
Logs all HTTP requests with:
- Method
- URI
- Status code
- Duration
- Remote address

**Example Log**:
```
2024/01/15 10:00:00 POST /api/v1/triage 200 1.234s 192.168.1.100
```

### Recovery Middleware
Catches panics and returns 500 error instead of crashing.

### CORS Middleware
Adds CORS headers for cross-origin requests.

Configured via:
```yaml
server:
  enable_cors: true
  cors_origins:
    - "https://dashboard.company.com"
```

### Auth Middleware
Validates API key in header:
- `X-API-Key: your-token`
- `Authorization: Bearer your-token`

Skips auth for health checks.

### Rate Limit Middleware
Simple rate limiting by IP address.

## Integration Examples

### AlertManager Configuration

Add webhook receiver to `alertmanager.yml`:

```yaml
receivers:
  - name: 'incident-triage'
    webhook_configs:
      - url: 'http://incident-triage:8080/api/v1/webhooks/alertmanager'
        send_resolved: false

route:
  receiver: 'incident-triage'
  group_wait: 10s
  group_interval: 10s
  repeat_interval: 12h

  routes:
    - match:
        severity: critical
      receiver: 'incident-triage'
```

### cURL Examples

```bash
# Health check
curl http://localhost:8080/health

# Manual triage
curl -X POST http://localhost:8080/api/v1/triage \
  -H "Content-Type: application/json" \
  -d @alert.json

# List incidents
curl http://localhost:8080/api/v1/incidents?limit=20

# Get incident
curl http://localhost:8080/api/v1/incidents/inc-123

# Update incident
curl -X PATCH http://localhost:8080/api/v1/incidents/inc-123 \
  -H "Content-Type: application/json" \
  -d '{"status": "resolved"}'

# Search
curl "http://localhost:8080/api/v1/search?q=database+timeout&limit=10"
```

### With Authentication

```bash
# Using X-API-Key header
curl -H "X-API-Key: your-token" \
  http://localhost:8080/api/v1/incidents

# Using Authorization header
curl -H "Authorization: Bearer your-token" \
  http://localhost:8080/api/v1/incidents
```

## Monitoring

### Health Checks

```bash
# Liveness probe
curl http://localhost:8080/health

# Readiness probe
curl http://localhost:8080/readiness
```

### Kubernetes Probes

```yaml
livenessProbe:
  httpGet:
    path: /health
    port: 8080
  initialDelaySeconds: 30
  periodSeconds: 10

readinessProbe:
  httpGet:
    path: /readiness
    port: 8080
  initialDelaySeconds: 5
  periodSeconds: 5
```

### Metrics

Basic metrics available at `/metrics`:
- Total incidents
- Active incidents
- Total embeddings
- Average resolution time

## Error Responses

All errors follow consistent format:

```json
{
  "success": false,
  "message": "Human-readable message",
  "error": "Detailed error if available"
}
```

**Common Status Codes**:
- `400` - Bad Request (invalid input)
- `401` - Unauthorized (missing/invalid auth)
- `404` - Not Found (incident not found)
- `429` - Too Many Requests (rate limited)
- `500` - Internal Server Error
- `503` - Service Unavailable (not ready)

## Security

### Best Practices

1. **Enable TLS in production**:
   ```yaml
   server:
     enable_tls: true
     tls_cert_file: /path/to/cert.pem
     tls_key_file: /path/to/key.pem
   ```

2. **Enable authentication**:
   ```yaml
   server:
     enable_auth: true
     auth_token: "${API_TOKEN}"  # From environment
   ```

3. **Restrict CORS origins**:
   ```yaml
   server:
     cors_origins:
       - "https://yourdomain.com"
   ```

4. **Enable rate limiting**:
   ```yaml
   server:
     enable_rate_limit: true
     rate_limit_per_minute: 60
   ```

5. **Run as non-root user** in containers

6. **Use secrets management** for API tokens

## Troubleshooting

### Server Won't Start

Check:
```bash
# Port already in use
lsof -i :8080

# Config file valid
cat config.yaml | grep -v "^#"

# Permissions
ls -l config.yaml
```

### Webhook Not Receiving Alerts

Check:
```bash
# AlertManager config
curl http://alertmanager:9093/api/v2/status

# Server logs
docker logs incident-triage

# Network connectivity
curl -X POST http://incident-triage:8080/api/v1/webhooks/alertmanager
```

### High Memory Usage

Check:
```bash
# Get stats
curl http://localhost:8080/api/v1/stats

# Limit incident queries
# Add pagination and filters
```

## See Also

- [Triage Engine README](../triage/README.md)
- [CLI Tool README](../cli/README.md)
- [Configuration Guide](../../docs/configuration.md)
- [Deployment Guide](../../docs/deployment.md)
- [Phase 8 Complete](../../PHASE_8_COMPLETE.md)
