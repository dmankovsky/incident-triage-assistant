# API Reference

Complete REST API documentation for the Incident Triage Assistant HTTP server.

## Table of Contents

- [Overview](#overview)
- [Authentication](#authentication)
- [Request/Response Format](#requestresponse-format)
- [Error Handling](#error-handling)
- [Rate Limiting](#rate-limiting)
- [Endpoints](#endpoints)
  - [Health & Monitoring](#health--monitoring)
  - [Triage](#triage)
  - [Incidents](#incidents)
  - [Search](#search)
  - [Statistics](#statistics)
  - [Webhooks](#webhooks)

## Overview

**Base URL**: `http://localhost:8080` (default)

**API Version**: v1

**Content Type**: `application/json` for all requests/responses (except health checks)

**API Prefix**: All API endpoints are prefixed with `/api/v1/`

## Authentication

### API Key Authentication

The server supports optional authentication using API keys. When enabled, all requests (except health checks) must include an authentication header.

**Headers**:
- `X-API-Key: <your-api-key>` (preferred)
- `Authorization: Bearer <your-api-key>` (alternative)

**Example**:
```bash
curl -H "X-API-Key: your-secret-token" \
  http://localhost:8080/api/v1/incidents
```

**Configuration**:
```yaml
server:
  enable_auth: true
  auth_token: "${API_TOKEN}"
```

**Exempted Endpoints**:
- `GET /health`
- `GET /readiness`
- `GET /metrics` (typically protected by firewall)

## Request/Response Format

### Standard Response Format

**Success Response**:
```json
{
  "success": true,
  "data": { ... },
  "message": "Optional success message"
}
```

**Error Response**:
```json
{
  "success": false,
  "message": "Human-readable error message",
  "error": "Detailed error description"
}
```

### Timestamps

All timestamps are in RFC3339 format:
```
2024-01-15T10:00:00Z
```

### Pagination

Endpoints that return lists support pagination via query parameters:

- `limit` - Maximum number of results (default: 100, max: 1000)
- `offset` - Number of results to skip (default: 0)

**Example**:
```bash
curl "http://localhost:8080/api/v1/incidents?limit=20&offset=40"
```

## Error Handling

### HTTP Status Codes

- `200 OK` - Request succeeded
- `201 Created` - Resource created successfully
- `400 Bad Request` - Invalid request format or parameters
- `401 Unauthorized` - Missing or invalid authentication
- `404 Not Found` - Resource not found
- `429 Too Many Requests` - Rate limit exceeded
- `500 Internal Server Error` - Server error
- `503 Service Unavailable` - Server not ready

### Error Response Format

```json
{
  "success": false,
  "message": "Invalid request format",
  "error": "json: cannot unmarshal string into Go value of type alert.Alert"
}
```

## Rate Limiting

When rate limiting is enabled, the server tracks requests per IP address.

**Configuration**:
```yaml
server:
  enable_rate_limit: true
  rate_limit_per_minute: 60
```

**Response Headers**:
```
X-RateLimit-Limit: 60
X-RateLimit-Remaining: 45
X-RateLimit-Reset: 1642248000
```

**Rate Limit Exceeded**:
```bash
HTTP/1.1 429 Too Many Requests
Content-Type: application/json

{
  "success": false,
  "message": "Rate limit exceeded",
  "error": "Maximum 60 requests per minute allowed"
}
```

## Endpoints

### Health & Monitoring

#### Health Check

**Endpoint**: `GET /health`

**Description**: Liveness probe for Kubernetes/Docker. Always returns 200 if server is running.

**Authentication**: None required

**Response**:
```json
{
  "status": "ok",
  "time": "2024-01-15T10:00:00Z"
}
```

**Example**:
```bash
curl http://localhost:8080/health
```

---

#### Readiness Check

**Endpoint**: `GET /readiness`

**Description**: Readiness probe for Kubernetes. Returns 200 only if backend systems are ready.

**Authentication**: None required

**Response**:
```json
{
  "status": "ready",
  "time": "2024-01-15T10:00:00Z"
}
```

**Not Ready Response**:
```json
{
  "status": "not ready",
  "message": "Storage not initialized",
  "time": "2024-01-15T10:00:00Z"
}
```

**Example**:
```bash
curl http://localhost:8080/readiness
```

---

#### Metrics

**Endpoint**: `GET /metrics`

**Description**: Prometheus-compatible metrics endpoint.

**Authentication**: None required (typically protected by firewall)

**Response**: Plain text Prometheus format
```
# HELP triage_requests_total Total number of triage requests
# TYPE triage_requests_total counter
triage_requests_total 142

# HELP triage_duration_seconds Duration of triage operations
# TYPE triage_duration_seconds histogram
triage_duration_seconds_bucket{le="1"} 95
triage_duration_seconds_bucket{le="5"} 138
...
```

**Example**:
```bash
curl http://localhost:8080/metrics
```

---

### Triage

#### Manual Triage

**Endpoint**: `POST /api/v1/triage`

**Description**: Manually submit an alert for triage analysis.

**Authentication**: Required (if enabled)

**Request Body**:
```json
{
  "alert": {
    "status": "firing",
    "labels": {
      "alertname": "HighErrorRate",
      "severity": "critical",
      "service": "api",
      "environment": "production"
    },
    "annotations": {
      "summary": "API error rate above 5%",
      "description": "The API service is experiencing elevated error rates"
    },
    "starts_at": "2024-01-15T10:00:00Z",
    "ends_at": "",
    "generator_url": "http://prometheus:9090/graph?g0.expr=..."
  },
  "format": "json"
}
```

**Request Fields**:
- `alert` (object, required) - Alert data in AlertManager format
  - `status` (string) - Alert status: "firing" or "resolved"
  - `labels` (object) - Alert labels (key-value pairs)
  - `annotations` (object) - Alert annotations (key-value pairs)
  - `starts_at` (string) - Alert start time (RFC3339)
  - `ends_at` (string) - Alert end time (RFC3339, empty if still firing)
  - `generator_url` (string) - Link to alert source
- `format` (string, optional) - Response format: "json", "text", "markdown", "slack" (default: "json")

**Response** (format: json):
```json
{
  "success": true,
  "report": {
    "incident_id": "inc-20240115-abc123",
    "alert_fingerprint": "f8a9c7b3e1d2",
    "title": "HighErrorRate - api (production)",
    "severity": "critical",
    "status": "active",
    "created_at": "2024-01-15T10:00:30Z",
    "alert_data": { ... },
    "log_summary": "Found 523 error logs in last 15 minutes...",
    "metric_snapshot": {
      "error_rate": 0.087,
      "request_count": 12450,
      "latency_p95": 1.23
    },
    "root_cause_hypothesis": "Database connection pool exhaustion causing cascading failures",
    "confidence": 0.85,
    "recommendations": [
      {
        "action": "Increase database connection pool size",
        "priority": "high",
        "rationale": "Current pool size (10) is insufficient for load"
      },
      {
        "action": "Enable connection timeout monitoring",
        "priority": "medium",
        "rationale": "Will help detect pool exhaustion earlier"
      }
    ],
    "similar_incidents": [
      {
        "incident_id": "inc-20240110-xyz789",
        "title": "HighErrorRate - api (production)",
        "similarity_score": 0.92,
        "relevance_reason": "Same alert type, service, and root cause",
        "created_at": "2024-01-10T14:23:00Z",
        "resolution": "Increased connection pool to 50"
      }
    ],
    "tags": ["database", "connection-pool", "api", "production"],
    "runbook_url": ""
  }
}
```

**Response** (format: text):
```
Content-Type: text/plain

=== INCIDENT TRIAGE REPORT ===

Incident ID: inc-20240115-abc123
Alert: HighErrorRate - api (production)
Severity: CRITICAL
Status: ACTIVE
Created: 2024-01-15T10:00:30Z

--- ROOT CAUSE HYPOTHESIS (Confidence: 85%) ---
Database connection pool exhaustion causing cascading failures

--- RECOMMENDATIONS ---
1. [HIGH] Increase database connection pool size
   Rationale: Current pool size (10) is insufficient for load
...
```

**Response** (format: markdown):
```markdown
# Incident Triage Report

**Incident ID**: inc-20240115-abc123
**Alert**: HighErrorRate - api (production)
**Severity**: 🔴 CRITICAL
**Status**: ACTIVE
**Created**: 2024-01-15T10:00:30Z

## Root Cause Hypothesis (Confidence: 85%)
Database connection pool exhaustion causing cascading failures
...
```

**Response** (format: slack):
```json
{
  "blocks": [
    {
      "type": "header",
      "text": {
        "type": "plain_text",
        "text": "🚨 Incident Triage Report"
      }
    },
    ...
  ]
}
```

**Example**:
```bash
curl -X POST http://localhost:8080/api/v1/triage \
  -H "Content-Type: application/json" \
  -H "X-API-Key: your-token" \
  -d '{
    "alert": {
      "status": "firing",
      "labels": {
        "alertname": "HighErrorRate",
        "severity": "critical",
        "service": "api"
      },
      "annotations": {
        "summary": "API error rate above 5%"
      },
      "starts_at": "2024-01-15T10:00:00Z"
    },
    "format": "json"
  }'
```

**Timeout**: Configured via `server.request_timeout` (default: 60s)

---

### Incidents

#### List Incidents

**Endpoint**: `GET /api/v1/incidents`

**Description**: List incidents with optional filtering and pagination.

**Authentication**: Required (if enabled)

**Query Parameters**:
- `status` (string) - Filter by status: "active", "resolved", "investigating"
- `severity` (string) - Filter by severity: "critical", "high", "medium", "low"
- `since` (string) - Show incidents created after this time (RFC3339 or duration like "24h")
- `until` (string) - Show incidents created before this time (RFC3339)
- `service` (string) - Filter by service label
- `limit` (int) - Maximum results (default: 100, max: 1000)
- `offset` (int) - Results to skip (default: 0)

**Response**:
```json
{
  "success": true,
  "incidents": [
    {
      "incident_id": "inc-20240115-abc123",
      "alert_fingerprint": "f8a9c7b3e1d2",
      "title": "HighErrorRate - api (production)",
      "severity": "critical",
      "status": "active",
      "created_at": "2024-01-15T10:00:30Z",
      "updated_at": "2024-01-15T10:00:30Z",
      "resolved_at": null,
      "tags": ["database", "api"],
      "assigned_to": ""
    },
    ...
  ],
  "total": 42,
  "limit": 100,
  "offset": 0
}
```

**Examples**:
```bash
# List all active critical incidents
curl "http://localhost:8080/api/v1/incidents?status=active&severity=critical"

# List incidents from last 24 hours
curl "http://localhost:8080/api/v1/incidents?since=24h"

# Paginated results
curl "http://localhost:8080/api/v1/incidents?limit=20&offset=40"

# Filter by service
curl "http://localhost:8080/api/v1/incidents?service=api&limit=50"
```

---

#### Get Incident

**Endpoint**: `GET /api/v1/incidents/{id}`

**Description**: Get full details for a specific incident.

**Authentication**: Required (if enabled)

**Path Parameters**:
- `id` (string, required) - Incident ID

**Response**:
```json
{
  "success": true,
  "incident": {
    "incident_id": "inc-20240115-abc123",
    "alert_fingerprint": "f8a9c7b3e1d2",
    "title": "HighErrorRate - api (production)",
    "severity": "critical",
    "status": "active",
    "created_at": "2024-01-15T10:00:30Z",
    "updated_at": "2024-01-15T10:00:30Z",
    "resolved_at": null,
    "alert_data": {
      "status": "firing",
      "labels": { ... },
      "annotations": { ... }
    },
    "log_summary": "Found 523 error logs...",
    "metric_snapshot": { ... },
    "root_cause_hypothesis": "Database connection pool exhaustion",
    "confidence": 0.85,
    "recommendations": [ ... ],
    "similar_incidents": [ ... ],
    "tags": ["database", "api"],
    "assigned_to": "jane@company.com",
    "runbook_url": "https://wiki.company.com/runbooks/db-pool",
    "resolution": ""
  }
}
```

**Error Response** (404):
```json
{
  "success": false,
  "message": "Incident not found",
  "error": "No incident with ID: inc-invalid"
}
```

**Example**:
```bash
curl http://localhost:8080/api/v1/incidents/inc-20240115-abc123
```

---

#### Update Incident

**Endpoint**: `PATCH /api/v1/incidents/{id}`

**Endpoint**: `PUT /api/v1/incidents/{id}` (alias)

**Description**: Update incident fields (status, assignment, resolution, etc.).

**Authentication**: Required (if enabled)

**Path Parameters**:
- `id` (string, required) - Incident ID

**Request Body**:
```json
{
  "status": "resolved",
  "resolution": "Increased database connection pool from 10 to 50",
  "assigned_to": "jane@company.com",
  "runbook_url": "https://wiki.company.com/runbooks/db-pool",
  "resolved_at": "2024-01-15T12:00:00Z"
}
```

**Request Fields** (all optional):
- `status` (string) - New status: "active", "investigating", "resolved"
- `resolution` (string) - Resolution description
- `assigned_to` (string) - Email of assigned engineer
- `runbook_url` (string) - Link to relevant runbook
- `resolved_at` (string) - Resolution timestamp (RFC3339)

**Response**:
```json
{
  "success": true,
  "incident": {
    "incident_id": "inc-20240115-abc123",
    "status": "resolved",
    "resolution": "Increased database connection pool from 10 to 50",
    "assigned_to": "jane@company.com",
    "resolved_at": "2024-01-15T12:00:00Z",
    "updated_at": "2024-01-15T12:00:05Z",
    ...
  }
}
```

**Example**:
```bash
curl -X PATCH http://localhost:8080/api/v1/incidents/inc-20240115-abc123 \
  -H "Content-Type: application/json" \
  -H "X-API-Key: your-token" \
  -d '{
    "status": "resolved",
    "resolution": "Increased connection pool to 50",
    "resolved_at": "2024-01-15T12:00:00Z"
  }'
```

---

#### Find Similar Incidents

**Endpoint**: `GET /api/v1/incidents/{id}/similar`

**Description**: Find incidents similar to a specific incident using vector similarity.

**Authentication**: Required (if enabled)

**Path Parameters**:
- `id` (string, required) - Incident ID

**Query Parameters**:
- `limit` (int) - Maximum similar incidents to return (default: 10, max: 100)
- `min_similarity` (float) - Minimum similarity score (0.0-1.0, default: 0.7)

**Response**:
```json
{
  "success": true,
  "incident_id": "inc-20240115-abc123",
  "similar_incidents": [
    {
      "incident_id": "inc-20240110-xyz789",
      "title": "HighErrorRate - api (production)",
      "similarity_score": 0.92,
      "relevance_reason": "Same alert type, service, and database-related root cause",
      "severity": "critical",
      "status": "resolved",
      "created_at": "2024-01-10T14:23:00Z",
      "resolved_at": "2024-01-10T15:45:00Z",
      "resolution": "Increased connection pool to 50",
      "tags": ["database", "api"]
    },
    {
      "incident_id": "inc-20240108-def456",
      "title": "DatabaseConnectionTimeout - api",
      "similarity_score": 0.87,
      "relevance_reason": "Related database performance issue",
      "severity": "high",
      "status": "resolved",
      "created_at": "2024-01-08T09:12:00Z",
      "resolved_at": "2024-01-08T09:45:00Z",
      "resolution": "Restarted database connection pool",
      "tags": ["database", "timeout"]
    }
  ],
  "total": 2
}
```

**Example**:
```bash
# Find top 10 similar incidents
curl "http://localhost:8080/api/v1/incidents/inc-20240115-abc123/similar"

# Find similar with minimum 80% similarity
curl "http://localhost:8080/api/v1/incidents/inc-20240115-abc123/similar?min_similarity=0.8&limit=5"
```

---

### Search

#### Search Incidents (GET)

**Endpoint**: `GET /api/v1/search`

**Description**: Search incidents by text query using semantic similarity.

**Authentication**: Required (if enabled)

**Query Parameters**:
- `q` (string, required) - Search query
- `limit` (int) - Maximum results (default: 10, max: 100)
- `min_similarity` (float) - Minimum similarity score (0.0-1.0, default: 0.5)

**Response**:
```json
{
  "success": true,
  "query": "database timeout",
  "results": [
    {
      "incident_id": "inc-20240115-abc123",
      "title": "HighErrorRate - api (production)",
      "similarity_score": 0.88,
      "relevance_reason": "Database connection pool exhaustion mentioned",
      "severity": "critical",
      "status": "resolved",
      "created_at": "2024-01-15T10:00:30Z",
      "resolved_at": "2024-01-15T12:00:00Z",
      "tags": ["database", "api"]
    },
    ...
  ],
  "total": 5
}
```

**Example**:
```bash
curl "http://localhost:8080/api/v1/search?q=database+timeout&limit=10"
```

---

#### Search Incidents (POST)

**Endpoint**: `POST /api/v1/search`

**Description**: Advanced search with filters and multiple criteria.

**Authentication**: Required (if enabled)

**Request Body**:
```json
{
  "query": "database timeout",
  "limit": 10,
  "minimum_similarity": 0.7,
  "include_statuses": ["active", "resolved"],
  "include_severities": ["critical", "high"],
  "since": "2024-01-01T00:00:00Z",
  "until": "2024-01-15T23:59:59Z"
}
```

**Request Fields**:
- `query` (string, required) - Search query text
- `limit` (int) - Maximum results (default: 10, max: 100)
- `minimum_similarity` (float) - Minimum similarity score (default: 0.5)
- `include_statuses` (array) - Filter by statuses
- `include_severities` (array) - Filter by severities
- `since` (string) - Incidents created after (RFC3339)
- `until` (string) - Incidents created before (RFC3339)

**Response**: Same format as GET /api/v1/search

**Example**:
```bash
curl -X POST http://localhost:8080/api/v1/search \
  -H "Content-Type: application/json" \
  -H "X-API-Key: your-token" \
  -d '{
    "query": "database timeout",
    "limit": 10,
    "minimum_similarity": 0.7,
    "include_statuses": ["resolved"],
    "include_severities": ["critical", "high"]
  }'
```

---

### Statistics

#### System Statistics

**Endpoint**: `GET /api/v1/stats`

**Description**: Get system-wide statistics about incidents.

**Authentication**: Required (if enabled)

**Response**:
```json
{
  "success": true,
  "stats": {
    "total_incidents": 1247,
    "active_incidents": 23,
    "resolved_incidents": 1224,
    "critical_incidents": 8,
    "high_incidents": 15,
    "medium_incidents": 142,
    "low_incidents": 87,
    "total_embeddings": 1247,
    "avg_resolution_time_seconds": 3845.2,
    "incidents_last_24h": 12,
    "incidents_last_7d": 89,
    "most_common_tags": [
      {"tag": "database", "count": 456},
      {"tag": "api", "count": 389},
      {"tag": "network", "count": 234}
    ]
  }
}
```

**Example**:
```bash
curl http://localhost:8080/api/v1/stats
```

---

### Webhooks

#### AlertManager Webhook

**Endpoint**: `POST /api/v1/webhooks/alertmanager`

**Description**: Receive alerts from Prometheus AlertManager for automatic triage.

**Authentication**: Required (if enabled)

**Request Body** (AlertManager v4 format):
```json
{
  "version": "4",
  "groupKey": "{}:{alertname=\"HighErrorRate\"}",
  "status": "firing",
  "receiver": "incident-triage",
  "groupLabels": {
    "alertname": "HighErrorRate"
  },
  "commonLabels": {
    "alertname": "HighErrorRate",
    "severity": "critical",
    "service": "api"
  },
  "commonAnnotations": {
    "summary": "API error rate above 5%",
    "description": "The API service is experiencing elevated error rates"
  },
  "externalURL": "http://alertmanager:9093",
  "alerts": [
    {
      "status": "firing",
      "labels": {
        "alertname": "HighErrorRate",
        "severity": "critical",
        "service": "api",
        "environment": "production",
        "instance": "api-01"
      },
      "annotations": {
        "summary": "API error rate above 5%",
        "description": "Instance api-01 error rate: 8.7%"
      },
      "startsAt": "2024-01-15T10:00:00Z",
      "endsAt": "0001-01-01T00:00:00Z",
      "generatorURL": "http://prometheus:9090/graph?g0.expr=..."
    },
    {
      "status": "firing",
      "labels": {
        "alertname": "HighErrorRate",
        "severity": "critical",
        "service": "api",
        "environment": "production",
        "instance": "api-02"
      },
      "annotations": {
        "summary": "API error rate above 5%",
        "description": "Instance api-02 error rate: 9.2%"
      },
      "startsAt": "2024-01-15T10:00:00Z",
      "endsAt": "0001-01-01T00:00:00Z",
      "generatorURL": "http://prometheus:9090/graph?g0.expr=..."
    }
  ]
}
```

**Response**:
```json
{
  "success": true,
  "processed": 2,
  "failed": 0,
  "incident_ids": [
    "inc-20240115-abc123",
    "inc-20240115-def456"
  ],
  "errors": []
}
```

**Partial Success Response**:
```json
{
  "success": false,
  "processed": 1,
  "failed": 1,
  "incident_ids": [
    "inc-20240115-abc123"
  ],
  "errors": [
    {
      "alert_fingerprint": "xyz789",
      "error": "Failed to enrich alert: prometheus unavailable"
    }
  ]
}
```

**Configuration**:
```yaml
server:
  webhook_timeout: 90s
  process_resolved_alerts: false  # Don't process resolved alerts
  webhook_notify_url: "http://notification-service/webhook"  # Optional callback
```

**AlertManager Configuration**:
```yaml
receivers:
  - name: 'incident-triage'
    webhook_configs:
      - url: 'http://incident-triage:8080/api/v1/webhooks/alertmanager'
        send_resolved: false
        http_config:
          bearer_token: 'your-api-token'  # If auth enabled
        max_alerts: 10

route:
  receiver: 'incident-triage'
  group_by: ['alertname', 'severity']
  group_wait: 10s
```

**Example**:
```bash
curl -X POST http://localhost:8080/api/v1/webhooks/alertmanager \
  -H "Content-Type: application/json" \
  -H "X-API-Key: your-token" \
  -d @alertmanager-webhook.json
```

**Processing Flow**:
1. AlertManager sends batch of alerts
2. Server validates webhook format
3. Each alert is analyzed via triage pipeline
4. Incidents created and stored
5. Optional notification sent to webhook_notify_url
6. Response returned with success/failure per alert

**Timeout**: Configured via `server.webhook_timeout` (default: 90s)

**Deduplication**: Alerts with same fingerprint reuse existing incident

---

## CORS Configuration

Cross-Origin Resource Sharing (CORS) can be enabled for browser-based clients.

**Configuration**:
```yaml
server:
  enable_cors: true
  cors_origins:
    - "https://dashboard.company.com"
    - "https://app.company.com"
```

**Preflight Requests**:
```bash
curl -X OPTIONS http://localhost:8080/api/v1/incidents \
  -H "Origin: https://dashboard.company.com" \
  -H "Access-Control-Request-Method: GET"
```

**Response Headers**:
```
Access-Control-Allow-Origin: https://dashboard.company.com
Access-Control-Allow-Methods: GET, POST, PUT, PATCH, DELETE, OPTIONS
Access-Control-Allow-Headers: Content-Type, Authorization, X-API-Key
Access-Control-Max-Age: 3600
```

---

## TLS/HTTPS Configuration

The server supports TLS for encrypted connections.

**Configuration**:
```yaml
server:
  enable_tls: true
  tls_cert_file: /etc/tls/cert.pem
  tls_key_file: /etc/tls/key.pem
```

**Example with TLS**:
```bash
curl https://localhost:8080/health \
  --cacert /path/to/ca.pem
```

---

## Example Workflows

### Workflow 1: Manual Alert Triage

```bash
# 1. Submit alert for analysis
RESPONSE=$(curl -s -X POST http://localhost:8080/api/v1/triage \
  -H "Content-Type: application/json" \
  -H "X-API-Key: token" \
  -d @alert.json)

# 2. Extract incident ID
INCIDENT_ID=$(echo $RESPONSE | jq -r '.report.incident_id')

# 3. Find similar past incidents
curl "http://localhost:8080/api/v1/incidents/${INCIDENT_ID}/similar?limit=5"

# 4. Assign to engineer
curl -X PATCH http://localhost:8080/api/v1/incidents/${INCIDENT_ID} \
  -H "Content-Type: application/json" \
  -H "X-API-Key: token" \
  -d '{"assigned_to": "jane@company.com", "status": "investigating"}'

# 5. Mark resolved
curl -X PATCH http://localhost:8080/api/v1/incidents/${INCIDENT_ID} \
  -H "Content-Type: application/json" \
  -H "X-API-Key: token" \
  -d '{
    "status": "resolved",
    "resolution": "Restarted service",
    "resolved_at": "2024-01-15T12:00:00Z"
  }'
```

### Workflow 2: Search Historical Incidents

```bash
# Search by keyword
curl "http://localhost:8080/api/v1/search?q=database+timeout&limit=10"

# Filter active critical incidents
curl "http://localhost:8080/api/v1/incidents?status=active&severity=critical"

# Get incidents from last 24 hours
curl "http://localhost:8080/api/v1/incidents?since=24h"

# Get system statistics
curl http://localhost:8080/api/v1/stats
```

### Workflow 3: AlertManager Integration

```bash
# 1. Configure AlertManager webhook (see alertmanager config above)

# 2. Trigger test alert in AlertManager
curl -X POST http://alertmanager:9093/api/v2/alerts \
  -d '[{
    "labels": {"alertname": "TestAlert", "severity": "warning"},
    "annotations": {"summary": "Test alert"}
  }]'

# 3. AlertManager sends to webhook automatically

# 4. Check created incident
curl "http://localhost:8080/api/v1/incidents?limit=1"
```

---

## Rate Limits

Default rate limits (when enabled):
- **Requests per minute**: 60 per IP address
- **Triage endpoint**: May have lower limit due to LLM costs
- **Health/Metrics**: Unlimited (exempt from rate limiting)

**Headers on all responses**:
```
X-RateLimit-Limit: 60
X-RateLimit-Remaining: 45
X-RateLimit-Reset: 1642248000
```

---

## Timeouts

Default timeouts:
- **Request timeout**: 60 seconds (GET/POST /api/v1/triage)
- **Webhook timeout**: 90 seconds (POST /api/v1/webhooks/alertmanager)
- **Read timeout**: 30 seconds
- **Write timeout**: 30 seconds

**Configuration**:
```yaml
server:
  read_timeout: 30s
  write_timeout: 30s
  request_timeout: 60s
  webhook_timeout: 90s
```

---

## Client Examples

### cURL

```bash
# With API key
curl -H "X-API-Key: your-token" \
  http://localhost:8080/api/v1/incidents

# POST with JSON
curl -X POST http://localhost:8080/api/v1/triage \
  -H "Content-Type: application/json" \
  -H "X-API-Key: your-token" \
  -d @alert.json
```

### Python

```python
import requests

# Configuration
BASE_URL = "http://localhost:8080"
API_KEY = "your-token"
HEADERS = {
    "X-API-Key": API_KEY,
    "Content-Type": "application/json"
}

# List incidents
response = requests.get(
    f"{BASE_URL}/api/v1/incidents",
    headers=HEADERS,
    params={"status": "active", "limit": 20}
)
incidents = response.json()

# Triage alert
alert_data = {
    "alert": {
        "status": "firing",
        "labels": {"alertname": "HighErrorRate", "severity": "critical"},
        "annotations": {"summary": "Error rate high"}
    },
    "format": "json"
}
response = requests.post(
    f"{BASE_URL}/api/v1/triage",
    headers=HEADERS,
    json=alert_data
)
report = response.json()
```

### Go

```go
package main

import (
    "bytes"
    "encoding/json"
    "fmt"
    "net/http"
)

const (
    baseURL = "http://localhost:8080"
    apiKey  = "your-token"
)

func listIncidents() error {
    req, _ := http.NewRequest("GET", baseURL+"/api/v1/incidents", nil)
    req.Header.Set("X-API-Key", apiKey)

    q := req.URL.Query()
    q.Add("status", "active")
    q.Add("limit", "20")
    req.URL.RawQuery = q.Encode()

    resp, err := http.DefaultClient.Do(req)
    if err != nil {
        return err
    }
    defer resp.Body.Close()

    var result map[string]interface{}
    json.NewDecoder(resp.Body).Decode(&result)

    fmt.Printf("Incidents: %+v\n", result)
    return nil
}

func triageAlert(alert map[string]interface{}) error {
    data := map[string]interface{}{
        "alert":  alert,
        "format": "json",
    }

    body, _ := json.Marshal(data)
    req, _ := http.NewRequest("POST", baseURL+"/api/v1/triage", bytes.NewReader(body))
    req.Header.Set("Content-Type", "application/json")
    req.Header.Set("X-API-Key", apiKey)

    resp, err := http.DefaultClient.Do(req)
    if err != nil {
        return err
    }
    defer resp.Body.Close()

    var result map[string]interface{}
    json.NewDecoder(resp.Body).Decode(&result)

    fmt.Printf("Report: %+v\n", result)
    return nil
}
```

---

## Monitoring & Observability

### Prometheus Metrics

Scrape the `/metrics` endpoint:

```yaml
# prometheus.yml
scrape_configs:
  - job_name: 'incident-triage'
    static_configs:
      - targets: ['incident-triage:8080']
    metrics_path: '/metrics'
```

**Key Metrics**:
- `triage_requests_total` - Total triage requests
- `triage_duration_seconds` - Triage operation duration
- `triage_errors_total` - Triage errors
- `http_requests_total` - HTTP requests by endpoint
- `http_request_duration_seconds` - Request latency

### Kubernetes Health Probes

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

---

## Troubleshooting

### 401 Unauthorized

**Problem**: `{"success": false, "message": "Unauthorized"}`

**Solution**: Include API key in request
```bash
curl -H "X-API-Key: your-token" http://localhost:8080/api/v1/incidents
```

### 429 Too Many Requests

**Problem**: `{"success": false, "message": "Rate limit exceeded"}`

**Solution**:
- Wait for rate limit window to reset (check X-RateLimit-Reset header)
- Increase rate limit in configuration
- Distribute requests across multiple IPs

### 500 Internal Server Error

**Problem**: Server error during request

**Solution**:
- Check server logs: `docker logs incident-triage`
- Verify LLM provider is accessible
- Check database connectivity
- Ensure sufficient resources (memory, CPU)

### Webhook Not Working

**Problem**: AlertManager webhook not triggering triage

**Solution**:
- Verify webhook URL in AlertManager config
- Check network connectivity: `curl http://incident-triage:8080/health`
- Review AlertManager logs: `docker logs alertmanager`
- Test webhook directly:
  ```bash
  curl -X POST http://incident-triage:8080/api/v1/webhooks/alertmanager \
    -d '{"alerts": []}'
  ```

---

## OpenAPI Specification

For OpenAPI/Swagger specification, see: `api/openapi/spec.yaml`

Import into tools like:
- Swagger UI
- Postman
- Insomnia
- API clients

---

## Support

For additional help:
- Check server logs for detailed error messages
- Review [Configuration Guide](CONFIGURATION.md)
- See [Deployment Guide](DEPLOYMENT.md)
- Read [Architecture Documentation](ARCHITECTURE.md)
