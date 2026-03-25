# Server Quick Start Guide

Get the Incident Triage Server running in 5 minutes.

## Prerequisites

- Go 1.21 or later
- OpenAI API key (or other LLM provider)
- Optional: Docker for containerized deployment

## Quick Start

### 1. Build the Server

```bash
cd ~/incident-triage-assistant

# Build server binary
make build-server

# Binary created at: bin/incident-triage-server
```

### 2. Create Configuration

```bash
# Copy example config
cp configs/config.yaml.example config.yaml

# Edit with your settings
nano config.yaml
```

**Minimal config.yaml**:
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
      embedding_model: text-embedding-ada-002
      enabled: true

storage:
  type: sqlite
  path: ./data/incidents.db

triage:
  max_processing_time: 60s
  enable_similarity_search: true
```

### 3. Set Environment Variables

```bash
export OPENAI_API_KEY="sk-your-api-key-here"
```

### 4. Start the Server

```bash
./bin/incident-triage-server

# Output:
# Starting Incident Triage Server dev
# Loaded configuration from config.yaml
# Initializing LLM router...
# Server listening on 0.0.0.0:8080
# Health check: http://0.0.0.0:8080/health
# API endpoints: http://0.0.0.0:8080/api/v1/
```

### 5. Test the Server

```bash
# Health check
curl http://localhost:8080/health
# {"status":"ok","time":"2024-01-15T10:00:00Z"}

# Manual triage
curl -X POST http://localhost:8080/api/v1/triage \
  -H "Content-Type: application/json" \
  -d '{
    "alert": {
      "status": "firing",
      "labels": {
        "alertname": "TestAlert",
        "severity": "high"
      },
      "annotations": {
        "summary": "Test alert"
      }
    }
  }'

# List incidents
curl http://localhost:8080/api/v1/incidents
```

## Docker Quick Start

### 1. Build Docker Image

```bash
# Build
docker build -t incident-triage:latest .

# Verify
docker images | grep incident-triage
```

### 2. Run Container

```bash
docker run -d \
  --name incident-triage \
  -p 8080:8080 \
  -v $(pwd)/config.yaml:/app/config.yaml \
  -v $(pwd)/data:/app/data \
  -e OPENAI_API_KEY="${OPENAI_API_KEY}" \
  incident-triage:latest

# Check logs
docker logs -f incident-triage

# Test
curl http://localhost:8080/health
```

### 3. Stop Container

```bash
docker stop incident-triage
docker rm incident-triage
```

## Docker Compose Quick Start

### 1. Create docker-compose.yml

```yaml
version: '3.8'

services:
  incident-triage:
    image: incident-triage:latest
    build: .
    ports:
      - "8080:8080"
    environment:
      - OPENAI_API_KEY=${OPENAI_API_KEY}
    volumes:
      - ./config.yaml:/app/config.yaml
      - ./data:/app/data
    restart: unless-stopped

  prometheus:
    image: prom/prometheus:latest
    ports:
      - "9090:9090"
    volumes:
      - ./examples/prometheus/prometheus.yml:/etc/prometheus/prometheus.yml

  loki:
    image: grafana/loki:latest
    ports:
      - "3100:3100"

  alertmanager:
    image: prom/alertmanager:latest
    ports:
      - "9093:9093"
    volumes:
      - ./examples/alertmanager/config.yml:/etc/alertmanager/config.yml
```

### 2. Start Services

```bash
# Start all services
docker-compose up -d

# Check status
docker-compose ps

# View logs
docker-compose logs -f incident-triage

# Test
curl http://localhost:8080/health
```

### 3. Stop Services

```bash
docker-compose down
```

## AlertManager Integration

### 1. Configure AlertManager

Edit `alertmanager.yml`:

```yaml
receivers:
  - name: 'incident-triage'
    webhook_configs:
      - url: 'http://incident-triage:8080/api/v1/webhooks/alertmanager'
        send_resolved: false

route:
  receiver: 'incident-triage'
  group_wait: 10s
```

### 2. Trigger Test Alert

```bash
# Send test alert to AlertManager
curl -X POST http://localhost:9093/api/v2/alerts \
  -H "Content-Type: application/json" \
  -d '[{
    "labels": {
      "alertname": "TestAlert",
      "severity": "critical"
    },
    "annotations": {
      "summary": "Test alert from curl"
    },
    "startsAt": "2024-01-15T10:00:00Z"
  }]'

# Check incident was created
curl http://localhost:8080/api/v1/incidents
```

## Common Endpoints

### Health Checks

```bash
# Liveness
curl http://localhost:8080/health

# Readiness
curl http://localhost:8080/readiness

# Metrics
curl http://localhost:8080/metrics
```

### Manual Triage

```bash
# Analyze an alert
curl -X POST http://localhost:8080/api/v1/triage \
  -H "Content-Type: application/json" \
  -d @examples/alerts/high-error-rate.json
```

### Incident Management

```bash
# List incidents
curl http://localhost:8080/api/v1/incidents?limit=10

# Get incident
curl http://localhost:8080/api/v1/incidents/inc-123

# Update incident
curl -X PATCH http://localhost:8080/api/v1/incidents/inc-123 \
  -H "Content-Type: application/json" \
  -d '{"status": "resolved"}'

# Find similar
curl http://localhost:8080/api/v1/incidents/inc-123/similar
```

### Search

```bash
# Text search
curl "http://localhost:8080/api/v1/search?q=database+timeout&limit=10"

# Advanced search (POST)
curl -X POST http://localhost:8080/api/v1/search \
  -H "Content-Type: application/json" \
  -d '{
    "query": "database timeout",
    "limit": 10,
    "minimum_similarity": 0.7
  }'
```

## Enable Security Features

### TLS (HTTPS)

```yaml
server:
  enable_tls: true
  tls_cert_file: /path/to/cert.pem
  tls_key_file: /path/to/key.pem
```

```bash
# Test with HTTPS
curl https://localhost:8080/health --cacert /path/to/ca.pem
```

### Authentication

```yaml
server:
  enable_auth: true
  auth_token: "your-secret-token"
```

```bash
# Request with API key
curl -H "X-API-Key: your-secret-token" \
  http://localhost:8080/api/v1/incidents

# Or with Bearer token
curl -H "Authorization: Bearer your-secret-token" \
  http://localhost:8080/api/v1/incidents
```

### CORS

```yaml
server:
  enable_cors: true
  cors_origins:
    - "https://dashboard.company.com"
```

### Rate Limiting

```yaml
server:
  enable_rate_limit: true
  rate_limit_per_minute: 60
```

## Monitoring

### View Logs

```bash
# Direct run
./bin/incident-triage-server 2>&1 | tee server.log

# Docker
docker logs -f incident-triage

# Docker Compose
docker-compose logs -f incident-triage
```

### Check Metrics

```bash
# Basic stats
curl http://localhost:8080/api/v1/stats

# Output:
{
  "total_incidents": 42,
  "total_embeddings": 42,
  "active_incidents": 5
}
```

### Health Monitoring

```bash
# Simple monitoring script
while true; do
  STATUS=$(curl -s http://localhost:8080/health | jq -r '.status')
  echo "$(date): Health status: $STATUS"
  sleep 30
done
```

## Troubleshooting

### Port Already in Use

```bash
# Find process using port 8080
lsof -i :8080

# Kill process
kill -9 <PID>

# Or use different port
export SERVER_PORT=8081
./bin/incident-triage-server
```

### Config File Not Found

```bash
# Specify config file location
export CONFIG_FILE=/path/to/config.yaml
./bin/incident-triage-server

# Or copy to default location
cp myconfig.yaml ./config.yaml
```

### LLM Connection Failed

```bash
# Check API key
echo $OPENAI_API_KEY

# Test LLM connectivity (use CLI)
./bin/incident-triage-cli test-llm

# Check server logs
docker logs incident-triage | grep "LLM"
```

### Database Errors

```bash
# Check database file permissions
ls -l data/incidents.db

# Create data directory
mkdir -p data
chmod 755 data

# Delete and recreate (WARNING: loses data)
rm data/incidents.db
./bin/incident-triage-server
```

### Webhook Not Receiving Alerts

```bash
# Check AlertManager configuration
curl http://localhost:9093/api/v2/status

# Test webhook endpoint directly
curl -X POST http://localhost:8080/api/v1/webhooks/alertmanager \
  -H "Content-Type: application/json" \
  -d '{"alerts":[]}'

# Check AlertManager can reach server
docker exec -it alertmanager ping incident-triage
```

## Next Steps

1. **Configure AlertManager**: Set up automatic alert processing
2. **Enable TLS**: Secure production deployments
3. **Set Up Monitoring**: Prometheus + Grafana dashboards
4. **Integrate with Chat**: Send reports to Slack/Teams
5. **Scale**: Deploy multiple replicas with load balancer

## Resources

- [Server README](../internal/server/README.md) - Complete API reference
- [Phase 8 Complete](../PHASE_8_COMPLETE.md) - Implementation details
- [Configuration Guide](./CONFIGURATION.md) - Full config reference
- [Deployment Guide](./DEPLOYMENT.md) - Production deployment

## Getting Help

```bash
# Server version
./bin/incident-triage-server --version

# Server help
./bin/incident-triage-server --help

# Check configuration
cat config.yaml

# View current config (with defaults)
curl http://localhost:8080/api/v1/config  # If implemented
```
