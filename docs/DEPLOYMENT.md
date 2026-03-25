# Deployment Guide

Comprehensive guide for deploying the Incident Triage Assistant in various environments.

## Table of Contents

- [Overview](#overview)
- [Prerequisites](#prerequisites)
- [Deployment Methods](#deployment-methods)
  - [Docker](#docker)
  - [Docker Compose](#docker-compose)
  - [Kubernetes](#kubernetes)
  - [Systemd (Bare Metal)](#systemd-bare-metal)
  - [Cloud Platforms](#cloud-platforms)
- [Production Considerations](#production-considerations)
- [Monitoring & Observability](#monitoring--observability)
- [Scaling](#scaling)
- [Backup & Recovery](#backup--recovery)
- [Troubleshooting](#troubleshooting)

## Overview

The Incident Triage Assistant can be deployed in multiple ways:

| Method | Best For | Complexity | Scale |
|--------|----------|------------|-------|
| **Binary** | Development, testing | Low | Single server |
| **Docker** | Single server, quick deployment | Low | Single server |
| **Docker Compose** | Local dev with full stack | Medium | Single server |
| **Kubernetes** | Production, high availability | High | Multi-server |
| **Systemd** | Bare metal, VMs | Medium | Single server |
| **Cloud** | Managed infrastructure | Medium | Elastic |

## Prerequisites

### Common Requirements

- **Go 1.21+** (for building from source)
- **LLM API Key**: OpenAI, Anthropic, or local Ollama
- **Observability Stack** (optional):
  - Prometheus for metrics
  - Loki for logs
  - AlertManager for alerts

### Hardware Requirements

**Minimum** (development):
- 1 CPU core
- 1 GB RAM
- 10 GB disk

**Recommended** (production):
- 2-4 CPU cores
- 4-8 GB RAM
- 50-100 GB disk (depends on incident volume)
- SSD storage for database

**High Volume** (large teams):
- 4-8 CPU cores
- 16-32 GB RAM
- 200+ GB SSD
- PostgreSQL database

## Deployment Methods

### Docker

Build and run the server in a Docker container.

#### Build Docker Image

Create a `Dockerfile`:

```dockerfile
# Multi-stage build
FROM golang:1.21-alpine AS builder

# Install build dependencies
RUN apk add --no-cache git make

# Set working directory
WORKDIR /build

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build server binary
RUN make build-server

# Final stage
FROM alpine:latest

# Install runtime dependencies
RUN apk add --no-cache ca-certificates tzdata

# Create non-root user
RUN addgroup -g 1000 incident && \
    adduser -D -u 1000 -G incident incident

# Set working directory
WORKDIR /app

# Copy binary from builder
COPY --from=builder /build/bin/incident-triage-server /app/

# Copy config example
COPY --from=builder /build/configs/config.yaml.example /app/config.yaml.example

# Create data directory
RUN mkdir -p /app/data && chown -R incident:incident /app

# Switch to non-root user
USER incident

# Expose port
EXPOSE 8080

# Health check
HEALTHCHECK --interval=30s --timeout=3s --start-period=10s --retries=3 \
  CMD wget --no-verbose --tries=1 --spider http://localhost:8080/health || exit 1

# Run server
ENTRYPOINT ["/app/incident-triage-server"]
```

**Build and Run**:

```bash
# Build image
docker build -t incident-triage:latest .

# Run container
docker run -d \
  --name incident-triage \
  -p 8080:8080 \
  -v $(pwd)/config.yaml:/app/config.yaml \
  -v $(pwd)/data:/app/data \
  -e OPENAI_API_KEY="${OPENAI_API_KEY}" \
  incident-triage:latest

# View logs
docker logs -f incident-triage

# Test
curl http://localhost:8080/health
```

#### Docker Environment Variables

```bash
docker run -d \
  --name incident-triage \
  -p 8080:8080 \
  -e CONFIG_FILE=/app/config.yaml \
  -e OPENAI_API_KEY=sk-... \
  -e PROMETHEUS_URL=http://prometheus:9090 \
  -e LOKI_URL=http://loki:3100 \
  -e SERVER_PORT=8080 \
  -e SERVER_ENABLE_AUTH=true \
  -e SERVER_AUTH_TOKEN=secret-token \
  -v $(pwd)/config.yaml:/app/config.yaml \
  -v $(pwd)/data:/app/data \
  incident-triage:latest
```

---

### Docker Compose

Deploy the full stack (server + Prometheus + Loki + AlertManager) with Docker Compose.

#### docker-compose.yaml

```yaml
version: '3.8'

services:
  # Incident Triage Server
  incident-triage:
    build: .
    image: incident-triage:latest
    container_name: incident-triage
    ports:
      - "8080:8080"
    environment:
      - CONFIG_FILE=/app/config.yaml
      - OPENAI_API_KEY=${OPENAI_API_KEY}
      - PROMETHEUS_URL=http://prometheus:9090
      - LOKI_URL=http://loki:3100
      - SERVER_ENABLE_CORS=true
    volumes:
      - ./config.yaml:/app/config.yaml:ro
      - ./data:/app/data
    depends_on:
      - prometheus
      - loki
    restart: unless-stopped
    healthcheck:
      test: ["CMD", "wget", "--spider", "http://localhost:8080/health"]
      interval: 30s
      timeout: 3s
      retries: 3
      start_period: 10s
    networks:
      - incident-triage-net

  # Prometheus
  prometheus:
    image: prom/prometheus:latest
    container_name: prometheus
    ports:
      - "9090:9090"
    command:
      - '--config.file=/etc/prometheus/prometheus.yml'
      - '--storage.tsdb.path=/prometheus'
      - '--storage.tsdb.retention.time=30d'
    volumes:
      - ./deployments/prometheus/prometheus.yml:/etc/prometheus/prometheus.yml:ro
      - prometheus-data:/prometheus
    restart: unless-stopped
    networks:
      - incident-triage-net

  # Loki
  loki:
    image: grafana/loki:latest
    container_name: loki
    ports:
      - "3100:3100"
    command: -config.file=/etc/loki/local-config.yaml
    volumes:
      - loki-data:/loki
    restart: unless-stopped
    networks:
      - incident-triage-net

  # AlertManager
  alertmanager:
    image: prom/alertmanager:latest
    container_name: alertmanager
    ports:
      - "9093:9093"
    command:
      - '--config.file=/etc/alertmanager/config.yml'
      - '--storage.path=/alertmanager'
    volumes:
      - ./examples/alertmanager/config.yml:/etc/alertmanager/config.yml:ro
      - alertmanager-data:/alertmanager
    restart: unless-stopped
    networks:
      - incident-triage-net

  # Grafana (optional)
  grafana:
    image: grafana/grafana:latest
    container_name: grafana
    ports:
      - "3000:3000"
    environment:
      - GF_SECURITY_ADMIN_PASSWORD=${GRAFANA_PASSWORD:-admin}
      - GF_USERS_ALLOW_SIGN_UP=false
    volumes:
      - grafana-data:/var/lib/grafana
    restart: unless-stopped
    networks:
      - incident-triage-net

volumes:
  prometheus-data:
  loki-data:
  alertmanager-data:
  grafana-data:

networks:
  incident-triage-net:
    driver: bridge
```

#### Start Stack

```bash
# Create .env file
cat > .env <<EOF
OPENAI_API_KEY=sk-your-key-here
GRAFANA_PASSWORD=admin
EOF

# Start all services
docker-compose up -d

# Check status
docker-compose ps

# View logs
docker-compose logs -f incident-triage

# Test endpoints
curl http://localhost:8080/health
curl http://localhost:9090/-/healthy  # Prometheus
curl http://localhost:3100/ready      # Loki
curl http://localhost:9093/-/healthy  # AlertManager

# Stop all services
docker-compose down

# Stop and remove volumes
docker-compose down -v
```

#### Prometheus Configuration

Create `deployments/prometheus/prometheus.yml`:

```yaml
global:
  scrape_interval: 15s
  evaluation_interval: 15s

scrape_configs:
  - job_name: 'incident-triage'
    static_configs:
      - targets: ['incident-triage:8080']
    metrics_path: '/metrics'

  - job_name: 'prometheus'
    static_configs:
      - targets: ['localhost:9090']
```

---

### Kubernetes

Deploy to Kubernetes cluster with high availability.

#### Namespace

```yaml
# namespace.yaml
apiVersion: v1
kind: Namespace
metadata:
  name: incident-triage
```

#### ConfigMap

```yaml
# configmap.yaml
apiVersion: v1
kind: ConfigMap
metadata:
  name: incident-triage-config
  namespace: incident-triage
data:
  config.yaml: |
    server:
      host: "0.0.0.0"
      port: 8080
      enable_auth: true
      auth_token: ${API_TOKEN}
      enable_cors: true
      enable_rate_limit: true
      rate_limit_per_minute: 200

    llm:
      default_provider: openai
      fallback_chain:
        - openai
        - anthropic
      providers:
        - name: openai
          type: openai
          api_key: ${OPENAI_API_KEY}
          model: gpt-4
          embedding_model: text-embedding-ada-002
          enabled: true

    observability:
      prometheus:
        enabled: true
        url: http://prometheus.monitoring.svc.cluster.local:9090
      loki:
        enabled: true
        url: http://loki.monitoring.svc.cluster.local:3100

    storage:
      type: postgres
      postgres_url: ${DATABASE_URL}
      postgres_max_conns: 50

    similarity:
      enabled: true
      auto_embed: true
      index_type: hnsw

    triage:
      max_processing_time: 90s
      enable_similarity_search: true
```

#### Secret

```yaml
# secret.yaml
apiVersion: v1
kind: Secret
metadata:
  name: incident-triage-secrets
  namespace: incident-triage
type: Opaque
stringData:
  openai-api-key: "sk-your-openai-key-here"
  anthropic-api-key: "sk-ant-your-anthropic-key-here"
  api-token: "your-api-token-here"
  database-url: "postgresql://user:password@postgres:5432/incidents"
```

**Create Secret from Command Line**:

```bash
kubectl create secret generic incident-triage-secrets \
  --namespace=incident-triage \
  --from-literal=openai-api-key=sk-... \
  --from-literal=api-token=$(openssl rand -base64 32) \
  --from-literal=database-url=postgresql://user:pass@postgres:5432/incidents
```

#### Deployment

```yaml
# deployment.yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: incident-triage
  namespace: incident-triage
  labels:
    app: incident-triage
spec:
  replicas: 3
  strategy:
    type: RollingUpdate
    rollingUpdate:
      maxSurge: 1
      maxUnavailable: 1
  selector:
    matchLabels:
      app: incident-triage
  template:
    metadata:
      labels:
        app: incident-triage
      annotations:
        prometheus.io/scrape: "true"
        prometheus.io/port: "8080"
        prometheus.io/path: "/metrics"
    spec:
      containers:
      - name: incident-triage
        image: incident-triage:latest
        imagePullPolicy: Always
        ports:
        - name: http
          containerPort: 8080
          protocol: TCP
        env:
        - name: CONFIG_FILE
          value: /app/config.yaml
        - name: OPENAI_API_KEY
          valueFrom:
            secretKeyRef:
              name: incident-triage-secrets
              key: openai-api-key
        - name: ANTHROPIC_API_KEY
          valueFrom:
            secretKeyRef:
              name: incident-triage-secrets
              key: anthropic-api-key
              optional: true
        - name: API_TOKEN
          valueFrom:
            secretKeyRef:
              name: incident-triage-secrets
              key: api-token
        - name: DATABASE_URL
          valueFrom:
            secretKeyRef:
              name: incident-triage-secrets
              key: database-url
        volumeMounts:
        - name: config
          mountPath: /app/config.yaml
          subPath: config.yaml
          readOnly: true
        - name: data
          mountPath: /app/data
        resources:
          requests:
            cpu: 500m
            memory: 1Gi
          limits:
            cpu: 2000m
            memory: 4Gi
        livenessProbe:
          httpGet:
            path: /health
            port: 8080
          initialDelaySeconds: 30
          periodSeconds: 10
          timeoutSeconds: 3
          failureThreshold: 3
        readinessProbe:
          httpGet:
            path: /readiness
            port: 8080
          initialDelaySeconds: 5
          periodSeconds: 5
          timeoutSeconds: 3
          failureThreshold: 3
        securityContext:
          runAsNonRoot: true
          runAsUser: 1000
          allowPrivilegeEscalation: false
          readOnlyRootFilesystem: true
      volumes:
      - name: config
        configMap:
          name: incident-triage-config
      - name: data
        emptyDir: {}
      affinity:
        podAntiAffinity:
          preferredDuringSchedulingIgnoredDuringExecution:
          - weight: 100
            podAffinityTerm:
              labelSelector:
                matchExpressions:
                - key: app
                  operator: In
                  values:
                  - incident-triage
              topologyKey: kubernetes.io/hostname
```

#### Service

```yaml
# service.yaml
apiVersion: v1
kind: Service
metadata:
  name: incident-triage
  namespace: incident-triage
  labels:
    app: incident-triage
spec:
  type: ClusterIP
  ports:
  - name: http
    port: 8080
    targetPort: 8080
    protocol: TCP
  selector:
    app: incident-triage
```

#### Ingress

```yaml
# ingress.yaml
apiVersion: networking.k8s.io/v1
kind: Ingress
metadata:
  name: incident-triage
  namespace: incident-triage
  annotations:
    kubernetes.io/ingress.class: nginx
    cert-manager.io/cluster-issuer: letsencrypt-prod
    nginx.ingress.kubernetes.io/ssl-redirect: "true"
    nginx.ingress.kubernetes.io/rate-limit: "100"
spec:
  tls:
  - hosts:
    - incident-triage.company.com
    secretName: incident-triage-tls
  rules:
  - host: incident-triage.company.com
    http:
      paths:
      - path: /
        pathType: Prefix
        backend:
          service:
            name: incident-triage
            port:
              number: 8080
```

#### HorizontalPodAutoscaler

```yaml
# hpa.yaml
apiVersion: autoscaling/v2
kind: HorizontalPodAutoscaler
metadata:
  name: incident-triage
  namespace: incident-triage
spec:
  scaleTargetRef:
    apiVersion: apps/v1
    kind: Deployment
    name: incident-triage
  minReplicas: 3
  maxReplicas: 10
  metrics:
  - type: Resource
    resource:
      name: cpu
      target:
        type: Utilization
        averageUtilization: 70
  - type: Resource
    resource:
      name: memory
      target:
        type: Utilization
        averageUtilization: 80
  behavior:
    scaleDown:
      stabilizationWindowSeconds: 300
      policies:
      - type: Percent
        value: 50
        periodSeconds: 60
    scaleUp:
      stabilizationWindowSeconds: 0
      policies:
      - type: Percent
        value: 100
        periodSeconds: 15
      - type: Pods
        value: 2
        periodSeconds: 15
      selectPolicy: Max
```

#### PersistentVolumeClaim (if using SQLite)

```yaml
# pvc.yaml
apiVersion: v1
kind: PersistentVolumeClaim
metadata:
  name: incident-triage-data
  namespace: incident-triage
spec:
  accessModes:
    - ReadWriteOnce
  storageClassName: fast-ssd
  resources:
    requests:
      storage: 100Gi
```

#### Deploy to Kubernetes

```bash
# Create namespace
kubectl apply -f namespace.yaml

# Create secrets
kubectl apply -f secret.yaml

# Create configmap
kubectl apply -f configmap.yaml

# Create PVC (if using SQLite)
kubectl apply -f pvc.yaml

# Create deployment
kubectl apply -f deployment.yaml

# Create service
kubectl apply -f service.yaml

# Create ingress
kubectl apply -f ingress.yaml

# Create HPA
kubectl apply -f hpa.yaml

# Check status
kubectl get all -n incident-triage

# View logs
kubectl logs -f -n incident-triage deployment/incident-triage

# Port forward for testing
kubectl port-forward -n incident-triage svc/incident-triage 8080:8080

# Test
curl http://localhost:8080/health
```

#### Helm Chart (Optional)

Create a Helm chart for easier deployment:

```bash
# Create Helm chart
helm create incident-triage-chart

# Update values.yaml with your settings

# Install
helm install incident-triage ./incident-triage-chart \
  --namespace incident-triage \
  --create-namespace \
  --set image.tag=latest \
  --set secrets.openaiApiKey=sk-... \
  --set secrets.apiToken=$(openssl rand -base64 32)

# Upgrade
helm upgrade incident-triage ./incident-triage-chart

# Uninstall
helm uninstall incident-triage
```

---

### Systemd (Bare Metal)

Deploy as a systemd service on Linux servers.

#### Build and Install

```bash
# Build binary
make build-server

# Install binary
sudo cp bin/incident-triage-server /usr/local/bin/
sudo chmod +x /usr/local/bin/incident-triage-server

# Create user
sudo useradd --system --no-create-home --shell /bin/false incident-triage

# Create directories
sudo mkdir -p /etc/incident-triage
sudo mkdir -p /var/lib/incident-triage/data
sudo mkdir -p /var/log/incident-triage

# Copy config
sudo cp config.yaml /etc/incident-triage/
sudo chown -R incident-triage:incident-triage /etc/incident-triage
sudo chown -R incident-triage:incident-triage /var/lib/incident-triage
sudo chown -R incident-triage:incident-triage /var/log/incident-triage
```

#### Systemd Unit File

Create `/etc/systemd/system/incident-triage.service`:

```ini
[Unit]
Description=Incident Triage Assistant
Documentation=https://github.com/yourusername/incident-triage-assistant
After=network-online.target
Wants=network-online.target

[Service]
Type=simple
User=incident-triage
Group=incident-triage

# Environment
Environment="CONFIG_FILE=/etc/incident-triage/config.yaml"
EnvironmentFile=-/etc/incident-triage/environment

# Start
ExecStart=/usr/local/bin/incident-triage-server
ExecReload=/bin/kill -HUP $MAINPID

# Restart
Restart=on-failure
RestartSec=5s
KillMode=mixed
KillSignal=SIGTERM
TimeoutStopSec=30s

# Security
NoNewPrivileges=true
PrivateTmp=true
ProtectSystem=strict
ProtectHome=true
ReadWritePaths=/var/lib/incident-triage /var/log/incident-triage
ProtectKernelTunables=true
ProtectControlGroups=true
RestrictRealtime=true
RestrictNamespaces=true

# Limits
LimitNOFILE=65535
LimitNPROC=512

# Logging
StandardOutput=journal
StandardError=journal
SyslogIdentifier=incident-triage

[Install]
WantedBy=multi-user.target
```

#### Environment File

Create `/etc/incident-triage/environment`:

```bash
OPENAI_API_KEY=sk-your-key-here
ANTHROPIC_API_KEY=sk-ant-your-key-here
PROMETHEUS_URL=http://prometheus:9090
LOKI_URL=http://loki:3100
API_TOKEN=your-secret-token
```

**Secure the file**:

```bash
sudo chmod 600 /etc/incident-triage/environment
sudo chown incident-triage:incident-triage /etc/incident-triage/environment
```

#### Start Service

```bash
# Reload systemd
sudo systemctl daemon-reload

# Enable service
sudo systemctl enable incident-triage

# Start service
sudo systemctl start incident-triage

# Check status
sudo systemctl status incident-triage

# View logs
sudo journalctl -u incident-triage -f

# Restart service
sudo systemctl restart incident-triage

# Stop service
sudo systemctl stop incident-triage
```

#### Log Rotation

Create `/etc/logrotate.d/incident-triage`:

```
/var/log/incident-triage/*.log {
    daily
    rotate 7
    compress
    delaycompress
    missingok
    notifempty
    create 0640 incident-triage incident-triage
    sharedscripts
    postrotate
        systemctl reload incident-triage > /dev/null 2>&1 || true
    endscript
}
```

---

### Cloud Platforms

#### AWS ECS

**Task Definition**:

```json
{
  "family": "incident-triage",
  "networkMode": "awsvpc",
  "requiresCompatibilities": ["FARGATE"],
  "cpu": "1024",
  "memory": "2048",
  "containerDefinitions": [
    {
      "name": "incident-triage",
      "image": "your-registry/incident-triage:latest",
      "portMappings": [
        {
          "containerPort": 8080,
          "protocol": "tcp"
        }
      ],
      "environment": [
        {
          "name": "CONFIG_FILE",
          "value": "/app/config.yaml"
        }
      ],
      "secrets": [
        {
          "name": "OPENAI_API_KEY",
          "valueFrom": "arn:aws:secretsmanager:region:account:secret:openai-key"
        }
      ],
      "logConfiguration": {
        "logDriver": "awslogs",
        "options": {
          "awslogs-group": "/ecs/incident-triage",
          "awslogs-region": "us-east-1",
          "awslogs-stream-prefix": "ecs"
        }
      },
      "healthCheck": {
        "command": ["CMD-SHELL", "wget --spider http://localhost:8080/health || exit 1"],
        "interval": 30,
        "timeout": 5,
        "retries": 3,
        "startPeriod": 10
      }
    }
  ]
}
```

#### Google Cloud Run

```bash
# Build and push image
gcloud builds submit --tag gcr.io/PROJECT_ID/incident-triage

# Deploy
gcloud run deploy incident-triage \
  --image gcr.io/PROJECT_ID/incident-triage \
  --platform managed \
  --region us-central1 \
  --allow-unauthenticated \
  --port 8080 \
  --memory 2Gi \
  --cpu 2 \
  --max-instances 10 \
  --set-env-vars CONFIG_FILE=/app/config.yaml \
  --set-secrets OPENAI_API_KEY=openai-key:latest \
  --set-secrets API_TOKEN=api-token:latest
```

#### Azure Container Instances

```bash
# Create resource group
az group create --name incident-triage-rg --location eastus

# Create container
az container create \
  --resource-group incident-triage-rg \
  --name incident-triage \
  --image your-registry/incident-triage:latest \
  --cpu 2 \
  --memory 4 \
  --ports 8080 \
  --environment-variables \
    CONFIG_FILE=/app/config.yaml \
  --secure-environment-variables \
    OPENAI_API_KEY=sk-... \
    API_TOKEN=your-token \
  --restart-policy OnFailure
```

---

## Production Considerations

### High Availability

1. **Run multiple replicas**:
   - Kubernetes: 3+ replicas
   - Docker: Multiple containers with load balancer
   - Systemd: Multiple servers with HAProxy/Nginx

2. **Use health checks**:
   - Liveness: `GET /health`
   - Readiness: `GET /readiness`

3. **Configure graceful shutdown**:
   - Server waits for in-flight requests
   - Default timeout: 30 seconds

4. **Database replication**:
   - PostgreSQL with read replicas
   - Connection pooling

### Security

1. **Enable TLS/HTTPS**:
   ```yaml
   server:
     enable_tls: true
     tls_cert_file: /etc/tls/cert.pem
     tls_key_file: /etc/tls/key.pem
   ```

2. **Enable authentication**:
   ```yaml
   server:
     enable_auth: true
     auth_token: ${API_TOKEN}
   ```

3. **Use secrets management**:
   - Kubernetes: Secrets
   - Docker: Environment files
   - AWS: Secrets Manager
   - GCP: Secret Manager
   - Azure: Key Vault

4. **Network security**:
   - Firewall rules
   - Network policies (Kubernetes)
   - VPC/subnets

5. **Run as non-root**:
   - Dockerfile: `USER incident`
   - Kubernetes: `runAsNonRoot: true`

### Performance

1. **Resource allocation**:
   ```yaml
   resources:
     requests:
       cpu: 500m
       memory: 1Gi
     limits:
       cpu: 2000m
       memory: 4Gi
   ```

2. **Connection pooling**:
   ```yaml
   storage:
     postgres_max_conns: 50
     postgres_min_conns: 10
   ```

3. **Caching**:
   ```yaml
   similarity:
     cache_embeddings: true
     cache_ttl: 1h
   ```

4. **Rate limiting**:
   ```yaml
   server:
     enable_rate_limit: true
     rate_limit_per_minute: 200
   ```

### Monitoring

See [Monitoring & Observability](#monitoring--observability) section below.

---

## Monitoring & Observability

### Prometheus Metrics

**Scrape Configuration**:

```yaml
scrape_configs:
  - job_name: 'incident-triage'
    static_configs:
      - targets: ['incident-triage:8080']
    metrics_path: '/metrics'
```

**Key Metrics to Monitor**:
- `triage_requests_total` - Total triage requests
- `triage_duration_seconds` - Triage operation latency
- `triage_errors_total` - Triage errors
- `http_requests_total` - HTTP requests by endpoint
- `http_request_duration_seconds` - HTTP latency

**Alerting Rules**:

```yaml
groups:
  - name: incident-triage
    rules:
      - alert: HighErrorRate
        expr: rate(triage_errors_total[5m]) > 0.1
        for: 5m
        annotations:
          summary: "High triage error rate"

      - alert: SlowTriageOperations
        expr: histogram_quantile(0.95, triage_duration_seconds) > 60
        for: 10m
        annotations:
          summary: "Triage operations are slow"
```

### Logging

**Structured Logging**:
- JSON format for machine parsing
- Include request IDs for tracing
- Log levels: DEBUG, INFO, WARN, ERROR

**Log Aggregation**:
- Loki for centralized logging
- ELK Stack (Elasticsearch, Logstash, Kibana)
- Cloud logging (CloudWatch, Stackdriver)

### Tracing (Optional)

Integrate OpenTelemetry for distributed tracing:

```go
import "go.opentelemetry.io/otel"

// Add tracing to handlers
```

### Dashboards

**Grafana Dashboard**:
- Request rate and latency
- Error rate
- Resource usage (CPU, memory)
- Database connections
- LLM API calls and latency

---

## Scaling

### Horizontal Scaling

**Kubernetes**:
```bash
# Manual scaling
kubectl scale deployment incident-triage --replicas=10

# Auto-scaling (HPA)
kubectl autoscale deployment incident-triage \
  --min=3 --max=10 \
  --cpu-percent=70
```

**Docker Compose**:
```bash
docker-compose up -d --scale incident-triage=5
```

### Vertical Scaling

**Increase resources**:
```yaml
resources:
  limits:
    cpu: 4000m      # Increase from 2000m
    memory: 8Gi     # Increase from 4Gi
```

### Database Scaling

**PostgreSQL**:
- Read replicas for queries
- Connection pooling
- Partitioning by date

**SQLite**:
- Migrate to PostgreSQL for high volume
- Use WAL mode for better concurrency

---

## Backup & Recovery

### Database Backup

**SQLite**:
```bash
# Backup
sqlite3 /data/incidents.db ".backup '/backup/incidents-$(date +%Y%m%d).db'"

# Automated with cron
0 2 * * * sqlite3 /data/incidents.db ".backup '/backup/incidents-$(date +\%Y\%m\%d).db'"
```

**PostgreSQL**:
```bash
# Backup
pg_dump -h postgres -U user -d incidents > backup.sql

# Restore
psql -h postgres -U user -d incidents < backup.sql

# Automated with pg_dump + cron
```

### Disaster Recovery

1. **Regular backups**:
   - Daily database backups
   - Store in multiple locations (S3, GCS)

2. **Configuration backup**:
   - Version control for configs
   - Secrets in secrets management system

3. **Test recovery**:
   - Regularly test restore process
   - Document recovery procedures

4. **RTO/RPO targets**:
   - Recovery Time Objective: < 1 hour
   - Recovery Point Objective: < 24 hours

---

## Troubleshooting

### Container Won't Start

```bash
# Check logs
docker logs incident-triage

# Common issues:
# - Missing config file
# - Invalid API keys
# - Database connection failed
```

### Pod CrashLoopBackOff

```bash
# Check pod logs
kubectl logs -n incident-triage pod/incident-triage-xxx

# Describe pod
kubectl describe pod -n incident-triage incident-triage-xxx

# Common issues:
# - Secrets not found
# - ConfigMap not mounted
# - Health check failing
```

### High Memory Usage

```bash
# Check resource usage
kubectl top pod -n incident-triage

# Reduce limits if needed
# Disable embedding cache
# Reduce connection pool size
```

### Database Connection Issues

```bash
# Test database connectivity
# SQLite: Check file exists and permissions
ls -l /data/incidents.db

# PostgreSQL: Test connection
psql postgresql://user:pass@host:5432/incidents
```

### LLM API Errors

```bash
# Check API key is set
echo $OPENAI_API_KEY

# Test API connectivity
curl -H "Authorization: Bearer $OPENAI_API_KEY" \
  https://api.openai.com/v1/models

# Check rate limits
# Review LLM provider dashboard
```

---

## Maintenance

### Updates

**Docker**:
```bash
# Pull new image
docker pull incident-triage:latest

# Restart container
docker restart incident-triage
```

**Kubernetes**:
```bash
# Update image
kubectl set image deployment/incident-triage \
  incident-triage=incident-triage:v1.2.0

# Or apply new manifest
kubectl apply -f deployment.yaml

# Monitor rollout
kubectl rollout status deployment/incident-triage
```

**Systemd**:
```bash
# Stop service
sudo systemctl stop incident-triage

# Replace binary
sudo cp bin/incident-triage-server /usr/local/bin/

# Start service
sudo systemctl start incident-triage
```

### Database Migrations

```bash
# Run migrations
./scripts/migrate.sh

# Or manually
sqlite3 /data/incidents.db < migrations/002_add_tags.sql
```

---

## References

- [Server Quick Start](SERVER_QUICK_START.md)
- [Configuration Guide](CONFIGURATION.md)
- [API Reference](API_REFERENCE.md)
- [Architecture Documentation](ARCHITECTURE.md)
