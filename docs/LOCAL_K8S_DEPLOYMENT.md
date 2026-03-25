# Local Kubernetes Deployment Guide

Complete guide to deploy the Incident Triage Assistant to a local Kubernetes cluster with full functionality.

## Table of Contents

- [Prerequisites](#prerequisites)
- [Step 1: Create Local Kubernetes Cluster](#step-1-create-local-kubernetes-cluster)
- [Step 2: Build and Load Docker Image](#step-2-build-and-load-docker-image)
- [Step 3: Deploy Observability Stack](#step-3-deploy-observability-stack)
- [Step 4: Configure Application](#step-4-configure-application)
- [Step 5: Deploy Application](#step-5-deploy-application)
- [Step 6: Verify Deployment](#step-6-verify-deployment)
- [Step 7: Test All Features](#step-7-test-all-features)
- [Troubleshooting](#troubleshooting)
- [Clean Up](#clean-up)

## Prerequisites

### Required Tools

Install the following tools:

```bash
# 1. Docker Desktop (includes Kubernetes)
# Download from: https://www.docker.com/products/docker-desktop

# OR use kind (Kubernetes in Docker)
brew install kind

# OR use minikube
brew install minikube

# 2. kubectl
brew install kubectl

# 3. Helm (for observability stack)
brew install helm

# Verify installations
docker --version
kubectl version --client
helm version
```

### Required Credentials

- **OpenAI API Key** (required for LLM analysis)
  - Get one at: https://platform.openai.com/api-keys
  - Set environment variable: `export OPENAI_API_KEY="sk-..."`

- **Anthropic API Key** (optional fallback)
  - Get one at: https://console.anthropic.com/
  - Set environment variable: `export ANTHROPIC_API_KEY="sk-ant-..."`

## Step 1: Create Local Kubernetes Cluster

Choose one of these methods:

### Option A: kind (Recommended for Local Development)

```bash
# Create cluster with extra port mappings
cat > kind-config.yaml <<EOF
kind: Cluster
apiVersion: kind.x-k8s.io/v1alpha4
nodes:
- role: control-plane
  extraPortMappings:
  - containerPort: 30080
    hostPort: 8080
    protocol: TCP
  - containerPort: 30090
    hostPort: 9090
    protocol: TCP
  - containerPort: 30100
    hostPort: 3100
    protocol: TCP
  - containerPort: 30093
    hostPort: 9093
    protocol: TCP
  - containerPort: 30000
    hostPort: 3000
    protocol: TCP
EOF

# Create the cluster
kind create cluster --name incident-triage --config kind-config.yaml

# Verify cluster is running
kubectl cluster-info --context kind-incident-triage
kubectl get nodes
```

### Option B: minikube

```bash
# Start minikube with sufficient resources
minikube start \
  --cpus=4 \
  --memory=8192 \
  --disk-size=20g \
  --driver=docker

# Enable addons
minikube addons enable metrics-server
minikube addons enable ingress

# Verify
kubectl get nodes
```

### Option C: Docker Desktop Kubernetes

```bash
# Enable Kubernetes in Docker Desktop preferences
# Then verify:
kubectl config use-context docker-desktop
kubectl get nodes
```

## Step 2: Build and Load Docker Image

```bash
# Navigate to project directory
cd ~/incident-triage-assistant

# Build the Docker image
docker build -t incident-triage:local .

# Load image into cluster (depends on your cluster type)

# For kind:
kind load docker-image incident-triage:local --name incident-triage

# For minikube:
# minikube image load incident-triage:local

# For Docker Desktop:
# Image is already available (uses same Docker daemon)
```

## Step 3: Deploy Observability Stack

We'll deploy Prometheus, Loki, and AlertManager to enable full functionality.

### Create Monitoring Namespace

```bash
kubectl create namespace monitoring
```

### Deploy Prometheus

```bash
# Create ConfigMap for Prometheus
kubectl create configmap prometheus-config \
  --from-file=prometheus.yml=deployments/prometheus/prometheus.yml \
  -n monitoring

# Create Prometheus deployment
cat > /tmp/prometheus-deployment.yaml <<EOF
apiVersion: apps/v1
kind: Deployment
metadata:
  name: prometheus
  namespace: monitoring
spec:
  replicas: 1
  selector:
    matchLabels:
      app: prometheus
  template:
    metadata:
      labels:
        app: prometheus
    spec:
      containers:
      - name: prometheus
        image: prom/prometheus:latest
        args:
          - '--config.file=/etc/prometheus/prometheus.yml'
          - '--storage.tsdb.path=/prometheus'
          - '--storage.tsdb.retention.time=7d'
        ports:
        - containerPort: 9090
        volumeMounts:
        - name: config
          mountPath: /etc/prometheus
        - name: storage
          mountPath: /prometheus
      volumes:
      - name: config
        configMap:
          name: prometheus-config
      - name: storage
        emptyDir: {}
---
apiVersion: v1
kind: Service
metadata:
  name: prometheus
  namespace: monitoring
spec:
  type: NodePort
  ports:
  - port: 9090
    targetPort: 9090
    nodePort: 30090
  selector:
    app: prometheus
EOF

kubectl apply -f /tmp/prometheus-deployment.yaml
```

### Deploy Loki

```bash
# Create ConfigMap for Loki
kubectl create configmap loki-config \
  --from-file=loki-config.yaml=deployments/loki/loki-config.yaml \
  -n monitoring

# Create Loki deployment
cat > /tmp/loki-deployment.yaml <<EOF
apiVersion: apps/v1
kind: Deployment
metadata:
  name: loki
  namespace: monitoring
spec:
  replicas: 1
  selector:
    matchLabels:
      app: loki
  template:
    metadata:
      labels:
        app: loki
    spec:
      containers:
      - name: loki
        image: grafana/loki:latest
        args:
          - '-config.file=/etc/loki/loki-config.yaml'
        ports:
        - containerPort: 3100
        volumeMounts:
        - name: config
          mountPath: /etc/loki
        - name: storage
          mountPath: /loki
      volumes:
      - name: config
        configMap:
          name: loki-config
      - name: storage
        emptyDir: {}
---
apiVersion: v1
kind: Service
metadata:
  name: loki
  namespace: monitoring
spec:
  type: NodePort
  ports:
  - port: 3100
    targetPort: 3100
    nodePort: 30100
  selector:
    app: loki
EOF

kubectl apply -f /tmp/loki-deployment.yaml
```

### Deploy AlertManager

```bash
# Create ConfigMap for AlertManager
kubectl create configmap alertmanager-config \
  --from-file=config.yml=examples/alertmanager/config.yml \
  -n monitoring

# Create AlertManager deployment
cat > /tmp/alertmanager-deployment.yaml <<EOF
apiVersion: apps/v1
kind: Deployment
metadata:
  name: alertmanager
  namespace: monitoring
spec:
  replicas: 1
  selector:
    matchLabels:
      app: alertmanager
  template:
    metadata:
      labels:
        app: alertmanager
    spec:
      containers:
      - name: alertmanager
        image: prom/alertmanager:latest
        args:
          - '--config.file=/etc/alertmanager/config.yml'
          - '--storage.path=/alertmanager'
        ports:
        - containerPort: 9093
        volumeMounts:
        - name: config
          mountPath: /etc/alertmanager
        - name: storage
          mountPath: /alertmanager
      volumes:
      - name: config
        configMap:
          name: alertmanager-config
      - name: storage
        emptyDir: {}
---
apiVersion: v1
kind: Service
metadata:
  name: alertmanager
  namespace: monitoring
spec:
  type: NodePort
  ports:
  - port: 9093
    targetPort: 9093
    nodePort: 30093
  selector:
    app: alertmanager
EOF

kubectl apply -f /tmp/alertmanager-deployment.yaml
```

### Deploy Grafana (Optional)

```bash
cat > /tmp/grafana-deployment.yaml <<EOF
apiVersion: apps/v1
kind: Deployment
metadata:
  name: grafana
  namespace: monitoring
spec:
  replicas: 1
  selector:
    matchLabels:
      app: grafana
  template:
    metadata:
      labels:
        app: grafana
    spec:
      containers:
      - name: grafana
        image: grafana/grafana:latest
        ports:
        - containerPort: 3000
        env:
        - name: GF_SECURITY_ADMIN_PASSWORD
          value: admin
---
apiVersion: v1
kind: Service
metadata:
  name: grafana
  namespace: monitoring
spec:
  type: NodePort
  ports:
  - port: 3000
    targetPort: 3000
    nodePort: 30000
  selector:
    app: grafana
EOF

kubectl apply -f /tmp/grafana-deployment.yaml
```

### Verify Monitoring Stack

```bash
kubectl get all -n monitoring

# Should see running pods for:
# - prometheus
# - loki
# - alertmanager
# - grafana
```

## Step 4: Configure Application

### Create Configuration File

```bash
# Create a production-ready configuration
cat > /tmp/incident-triage-config.yaml <<EOF
server:
  host: "0.0.0.0"
  port: 8080
  read_timeout: 30s
  write_timeout: 30s
  request_timeout: 60s
  webhook_timeout: 90s

  # Enable CORS for local development
  enable_cors: true
  cors_origins:
    - "*"

  # Optional: Enable authentication
  enable_auth: false
  # auth_token: \${API_TOKEN}

  # Optional: Enable rate limiting
  enable_rate_limit: false
  rate_limit_per_minute: 200

llm:
  default_provider: openai
  fallback_chain:
    - openai
  max_retries: 3
  retry_delay: 1s

  providers:
    - name: openai
      type: openai
      api_key: \${OPENAI_API_KEY}
      model: gpt-3.5-turbo
      embedding_model: text-embedding-ada-002
      max_tokens: 2048
      temperature: 0.3
      timeout: 60s
      enabled: true

observability:
  prometheus:
    enabled: true
    url: http://prometheus.monitoring.svc.cluster.local:9090
    timeout: 30s
    lookback_window: 15m

  loki:
    enabled: true
    url: http://loki.monitoring.svc.cluster.local:3100
    timeout: 30s
    lookback_window: 15m
    max_lines: 1000

  alertmanager:
    enabled: true
    url: http://alertmanager.monitoring.svc.cluster.local:9093
    timeout: 10s

storage:
  type: sqlite
  path: /app/data/incidents.db
  wal_mode: true
  max_open_conns: 10
  retention_days: 90
  auto_cleanup: true

similarity:
  enabled: true
  auto_embed: true
  default_limit: 10
  min_similarity: 0.7
  index_type: hnsw
  cache_embeddings: true

triage:
  max_processing_time: 90s
  enable_similarity_search: true
  enable_log_enrichment: true
  enable_metric_enrichment: true
  enable_deduplication: true
EOF
```

### Create Kubernetes Resources

```bash
# 1. Create namespace
kubectl apply -f deployments/kubernetes/namespace.yaml

# 2. Create ConfigMap with your configuration
kubectl create configmap incident-triage-config \
  --from-file=config.yaml=/tmp/incident-triage-config.yaml \
  -n incident-triage

# 3. Create Secret with API keys
kubectl create secret generic incident-triage-secrets \
  --namespace=incident-triage \
  --from-literal=openai-api-key="${OPENAI_API_KEY}" \
  --from-literal=api-token="$(openssl rand -base64 32)"

# Verify secrets were created
kubectl get secrets -n incident-triage
```

## Step 5: Deploy Application

### Update Deployment for Local Cluster

```bash
# Create a modified deployment for local testing
cat > /tmp/incident-triage-deployment-local.yaml <<EOF
apiVersion: v1
kind: ServiceAccount
metadata:
  name: incident-triage
  namespace: incident-triage
---
apiVersion: apps/v1
kind: Deployment
metadata:
  name: incident-triage
  namespace: incident-triage
  labels:
    app: incident-triage
spec:
  replicas: 1
  selector:
    matchLabels:
      app: incident-triage
  template:
    metadata:
      labels:
        app: incident-triage
    spec:
      serviceAccountName: incident-triage
      containers:
      - name: incident-triage
        image: incident-triage:local
        imagePullPolicy: Never  # Use local image
        ports:
        - name: http
          containerPort: 8080
        env:
        - name: CONFIG_FILE
          value: /app/config.yaml
        - name: OPENAI_API_KEY
          valueFrom:
            secretKeyRef:
              name: incident-triage-secrets
              key: openai-api-key
        - name: API_TOKEN
          valueFrom:
            secretKeyRef:
              name: incident-triage-secrets
              key: api-token
        volumeMounts:
        - name: config
          mountPath: /app/config.yaml
          subPath: config.yaml
        - name: data
          mountPath: /app/data
        resources:
          requests:
            cpu: 100m
            memory: 256Mi
          limits:
            cpu: 500m
            memory: 1Gi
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
      volumes:
      - name: config
        configMap:
          name: incident-triage-config
      - name: data
        emptyDir: {}
---
apiVersion: v1
kind: Service
metadata:
  name: incident-triage
  namespace: incident-triage
spec:
  type: NodePort
  ports:
  - name: http
    port: 8080
    targetPort: 8080
    nodePort: 30080
  selector:
    app: incident-triage
EOF

# Apply the deployment
kubectl apply -f /tmp/incident-triage-deployment-local.yaml
```

## Step 6: Verify Deployment

### Check Pod Status

```bash
# Watch pods starting
kubectl get pods -n incident-triage -w

# Should see:
# NAME                                READY   STATUS    RESTARTS   AGE
# incident-triage-xxx                 1/1     Running   0          1m

# Check logs
kubectl logs -f -n incident-triage deployment/incident-triage

# Should see:
# Starting Incident Triage Server...
# Loaded configuration from /app/config.yaml
# Initializing LLM router...
# Server listening on 0.0.0.0:8080
```

### Access Services

Depending on your cluster type:

#### For kind:

```bash
# Services are accessible via NodePort
# Incident Triage: http://localhost:8080
# Prometheus: http://localhost:9090
# Loki: http://localhost:3100
# AlertManager: http://localhost:9093
# Grafana: http://localhost:3000
```

#### For minikube:

```bash
# Get the minikube IP
minikube ip

# Access services at:
# Incident Triage: http://<minikube-ip>:30080
# Prometheus: http://<minikube-ip>:30090

# Or use minikube service
minikube service incident-triage -n incident-triage
```

#### For Docker Desktop:

```bash
# Services accessible at:
# Incident Triage: http://localhost:30080
# Prometheus: http://localhost:30090
```

### Test Health Endpoint

```bash
# Test health check
curl http://localhost:8080/health

# Expected response:
# {"status":"ok","time":"2024-01-15T10:00:00Z"}

# Test readiness
curl http://localhost:8080/readiness
```

## Step 7: Test All Features

### 1. Test LLM Integration

```bash
# Test with a sample alert
curl -X POST http://localhost:8080/api/v1/triage \
  -H "Content-Type: application/json" \
  -d '{
    "alert": {
      "status": "firing",
      "labels": {
        "alertname": "HighCPU",
        "severity": "warning",
        "instance": "server-01"
      },
      "annotations": {
        "summary": "High CPU usage detected",
        "description": "CPU usage is above 80%"
      },
      "starts_at": "2024-01-15T10:00:00Z"
    },
    "format": "json"
  }' | jq .

# Should return a triage report with:
# - incident_id
# - root_cause_hypothesis
# - recommendations
# - similar_incidents
```

### 2. Test Prometheus Integration

```bash
# First, generate some metrics
for i in {1..10}; do
  curl -s http://localhost:8080/health > /dev/null
  sleep 1
done

# Check metrics are being scraped
curl http://localhost:9090/api/v1/query?query=up | jq .

# Query triage metrics
curl "http://localhost:9090/api/v1/query?query=triage_requests_total" | jq .
```

### 3. Test AlertManager Webhook

```bash
# Send a test alert to AlertManager
curl -X POST http://localhost:9093/api/v2/alerts \
  -H "Content-Type: application/json" \
  -d '[{
    "labels": {
      "alertname": "TestAlert",
      "severity": "critical",
      "instance": "test-instance"
    },
    "annotations": {
      "summary": "Test alert for incident triage"
    },
    "startsAt": "'$(date -u +%Y-%m-%dT%H:%M:%SZ)'"
  }]'

# AlertManager will forward to the webhook endpoint
# Check incident was created
curl http://localhost:8080/api/v1/incidents | jq .
```

### 4. Test Incident Query

```bash
# List all incidents
curl http://localhost:8080/api/v1/incidents | jq .

# Get specific incident
INCIDENT_ID=$(curl -s http://localhost:8080/api/v1/incidents | jq -r '.incidents[0].incident_id')
curl http://localhost:8080/api/v1/incidents/$INCIDENT_ID | jq .

# Find similar incidents
curl "http://localhost:8080/api/v1/incidents/$INCIDENT_ID/similar?limit=5" | jq .
```

### 5. Test Search

```bash
# Text search
curl "http://localhost:8080/api/v1/search?q=CPU&limit=10" | jq .

# Advanced search
curl -X POST http://localhost:8080/api/v1/search \
  -H "Content-Type: application/json" \
  -d '{
    "query": "high cpu usage",
    "limit": 10,
    "minimum_similarity": 0.7
  }' | jq .
```

### 6. Test Statistics

```bash
# Get system statistics
curl http://localhost:8080/api/v1/stats | jq .

# Should show:
# - total_incidents
# - active_incidents
# - total_embeddings
```

### 7. Access Grafana (Optional)

```bash
# Open Grafana
open http://localhost:3000  # or http://<minikube-ip>:30000

# Login: admin / admin

# Add Prometheus data source:
# - Name: Prometheus
# - URL: http://prometheus.monitoring.svc.cluster.local:9090

# Add Loki data source:
# - Name: Loki
# - URL: http://loki.monitoring.svc.cluster.local:3100

# Create dashboard with queries:
# - rate(http_requests_total[5m])
# - histogram_quantile(0.95, triage_duration_seconds_bucket)
```

## Complete Test Workflow

Here's a complete end-to-end test:

```bash
#!/bin/bash

echo "=== Testing Incident Triage Assistant ==="

# 1. Create test alert
echo "1. Creating test alert..."
RESPONSE=$(curl -s -X POST http://localhost:8080/api/v1/triage \
  -H "Content-Type: application/json" \
  -d '{
    "alert": {
      "status": "firing",
      "labels": {
        "alertname": "DatabaseSlowQuery",
        "severity": "warning",
        "database": "production",
        "service": "api"
      },
      "annotations": {
        "summary": "Database queries are slow",
        "description": "Query response time > 5s"
      }
    },
    "format": "json"
  }')

INCIDENT_ID=$(echo $RESPONSE | jq -r '.report.incident_id')
echo "Created incident: $INCIDENT_ID"

# 2. Wait a bit for processing
sleep 2

# 3. Query the incident
echo "2. Querying incident..."
curl -s http://localhost:8080/api/v1/incidents/$INCIDENT_ID | jq '.incident | {incident_id, title, root_cause_hypothesis, confidence}'

# 4. Create another similar incident
echo "3. Creating similar incident..."
curl -s -X POST http://localhost:8080/api/v1/triage \
  -H "Content-Type: application/json" \
  -d '{
    "alert": {
      "status": "firing",
      "labels": {
        "alertname": "DatabaseTimeout",
        "severity": "critical",
        "database": "production",
        "service": "api"
      },
      "annotations": {
        "summary": "Database connection timeout",
        "description": "Cannot connect to database"
      }
    },
    "format": "json"
  }' > /dev/null

sleep 2

# 5. Find similar incidents
echo "4. Finding similar incidents..."
curl -s "http://localhost:8080/api/v1/incidents/$INCIDENT_ID/similar?limit=5" | jq '.similar_incidents[] | {title, similarity_score}'

# 6. Search by text
echo "5. Searching by text..."
curl -s "http://localhost:8080/api/v1/search?q=database&limit=5" | jq '.results[] | {title, similarity_score}'

# 7. Get statistics
echo "6. System statistics..."
curl -s http://localhost:8080/api/v1/stats | jq .

echo "=== Test Complete ==="
```

Save this as `test-k8s-deployment.sh`, make it executable, and run:

```bash
chmod +x test-k8s-deployment.sh
./test-k8s-deployment.sh
```

## Troubleshooting

### Pod Not Starting

```bash
# Check pod events
kubectl describe pod -n incident-triage <pod-name>

# Check logs
kubectl logs -n incident-triage <pod-name>

# Common issues:
# 1. Image pull error: Make sure image is loaded (kind load docker-image)
# 2. Secret not found: Recreate secrets
# 3. ConfigMap not found: Recreate configmap
```

### Cannot Access Services

```bash
# For kind, ensure port mappings are correct
kind get clusters
kind get kubeconfig --name incident-triage

# For minikube, check tunnel
minikube service list
minikube tunnel  # Run in separate terminal

# Check service endpoints
kubectl get endpoints -n incident-triage
kubectl get svc -n incident-triage
```

### LLM Integration Not Working

```bash
# Check if API key is set correctly
kubectl get secret incident-triage-secrets -n incident-triage -o jsonpath='{.data.openai-api-key}' | base64 -d
echo

# Check logs for LLM errors
kubectl logs -n incident-triage deployment/incident-triage | grep -i "llm\|openai"

# Test API key manually
curl https://api.openai.com/v1/models \
  -H "Authorization: Bearer $OPENAI_API_KEY"
```

### Observability Not Working

```bash
# Check if monitoring services are running
kubectl get all -n monitoring

# Test Prometheus connectivity
kubectl run -it --rm debug --image=curlimages/curl --restart=Never -- \
  curl http://prometheus.monitoring.svc.cluster.local:9090/-/healthy

# Test Loki connectivity
kubectl run -it --rm debug --image=curlimages/curl --restart=Never -- \
  curl http://loki.monitoring.svc.cluster.local:3100/ready
```

### Database Errors

```bash
# Check if data volume is mounted
kubectl exec -it -n incident-triage deployment/incident-triage -- ls -la /app/data

# Check database file
kubectl exec -it -n incident-triage deployment/incident-triage -- \
  sqlite3 /app/data/incidents.db "SELECT COUNT(*) FROM incidents;"
```

## Clean Up

### Delete Application

```bash
kubectl delete namespace incident-triage
```

### Delete Monitoring Stack

```bash
kubectl delete namespace monitoring
```

### Delete Cluster

```bash
# For kind
kind delete cluster --name incident-triage

# For minikube
minikube delete

# For Docker Desktop
# Disable Kubernetes in Docker Desktop preferences
```

## Next Steps

1. **Enable Authentication**:
   ```yaml
   server:
     enable_auth: true
     auth_token: ${API_TOKEN}
   ```

2. **Use PostgreSQL** instead of SQLite for production:
   ```bash
   # Deploy PostgreSQL
   # Update config to use postgres
   ```

3. **Set up Ingress** for external access:
   ```bash
   kubectl apply -f deployments/kubernetes/ingress.yaml
   ```

4. **Configure Horizontal Autoscaling**:
   ```bash
   kubectl apply -f deployments/kubernetes/hpa.yaml
   ```

5. **Add Persistent Storage**:
   ```bash
   # For SQLite, create PVC
   # Mount to /app/data
   ```

## Additional Resources

- [Kubernetes Documentation](https://kubernetes.io/docs/)
- [kind Quick Start](https://kind.sigs.k8s.io/docs/user/quick-start/)
- [minikube Getting Started](https://minikube.sigs.k8s.io/docs/start/)
- [Prometheus Operator](https://prometheus-operator.dev/)
- [Grafana Loki](https://grafana.com/docs/loki/latest/)
