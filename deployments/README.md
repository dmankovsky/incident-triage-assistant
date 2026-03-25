# Deployment Configurations

This directory contains all deployment configurations and manifests for the Incident Triage Assistant.

## Directory Structure

```
deployments/
├── docker/
│   └── (legacy - Dockerfile moved to root)
├── kubernetes/
│   ├── namespace.yaml
│   ├── configmap.yaml
│   ├── secret.yaml.example
│   ├── serviceaccount.yaml
│   ├── deployment.yaml
│   ├── service.yaml
│   ├── ingress.yaml
│   └── hpa.yaml
├── systemd/
│   └── incident-triage.service
├── prometheus/
│   ├── prometheus.yml
│   └── alerts/
│       └── incident-triage.yml
├── loki/
│   └── loki-config.yaml
└── README.md (this file)
```

## Quick Start

### Docker

```bash
# Build and run with Docker
make docker-build
make docker-run

# Or use deployment script
./scripts/deploy.sh docker
```

### Docker Compose

```bash
# Start full stack (server + Prometheus + Loki + AlertManager + Grafana)
make compose-up

# View logs
make compose-logs

# Stop stack
make compose-down
```

### Kubernetes

```bash
# Deploy to Kubernetes
make k8s-deploy

# Check status
make k8s-status

# View logs
make k8s-logs

# Delete deployment
make k8s-delete
```

### Systemd (Bare Metal)

```bash
# Install as systemd service
sudo make systemd-install

# Or use deployment script
sudo ./scripts/deploy.sh systemd

# Manage service
sudo systemctl status incident-triage
sudo systemctl restart incident-triage
sudo journalctl -u incident-triage -f
```

## Deployment Methods

### 1. Docker

**Use Case**: Development, testing, single-server deployment

**Files**:
- `Dockerfile` (root directory)
- `.dockerignore` (root directory)

**Commands**:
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

# Check logs
docker logs -f incident-triage

# Stop container
docker stop incident-triage
docker rm incident-triage
```

### 2. Docker Compose

**Use Case**: Local development with full observability stack

**Files**:
- `docker-compose.yaml` (root directory)
- `deployments/prometheus/prometheus.yml`
- `deployments/loki/loki-config.yaml`

**Services Included**:
- Incident Triage Server (port 8080)
- Prometheus (port 9090)
- Loki (port 3100)
- AlertManager (port 9093)
- Grafana (port 3000)

**Commands**:
```bash
# Start all services
docker-compose up -d

# Check status
docker-compose ps

# View logs
docker-compose logs -f incident-triage

# Stop all services
docker-compose down

# Stop and remove volumes
docker-compose down -v
```

**Access URLs**:
- Incident Triage: http://localhost:8080
- Prometheus: http://localhost:9090
- Loki: http://localhost:3100
- AlertManager: http://localhost:9093
- Grafana: http://localhost:3000 (admin/admin)

### 3. Kubernetes

**Use Case**: Production deployment with high availability

**Files**:
- `kubernetes/namespace.yaml`
- `kubernetes/configmap.yaml`
- `kubernetes/secret.yaml.example`
- `kubernetes/serviceaccount.yaml`
- `kubernetes/deployment.yaml`
- `kubernetes/service.yaml`
- `kubernetes/ingress.yaml`
- `kubernetes/hpa.yaml`

**Features**:
- 3 replicas with pod anti-affinity
- Horizontal Pod Autoscaling (3-10 replicas)
- Health checks (liveness + readiness)
- Resource limits and requests
- Security context (non-root, read-only filesystem)
- RBAC (ServiceAccount + Role + RoleBinding)
- Ingress with TLS

**Prerequisites**:
1. Kubernetes cluster (v1.20+)
2. kubectl configured
3. Ingress controller (nginx)
4. cert-manager (for TLS)

**Deployment Steps**:

1. **Create namespace**:
   ```bash
   kubectl apply -f deployments/kubernetes/namespace.yaml
   ```

2. **Create secret**:
   ```bash
   kubectl create secret generic incident-triage-secrets \
     --namespace=incident-triage \
     --from-literal=openai-api-key=sk-... \
     --from-literal=api-token=$(openssl rand -base64 32) \
     --from-literal=database-url=postgresql://user:pass@postgres:5432/incidents
   ```

3. **Apply manifests**:
   ```bash
   kubectl apply -f deployments/kubernetes/
   ```

4. **Verify deployment**:
   ```bash
   kubectl get all -n incident-triage
   kubectl rollout status deployment/incident-triage -n incident-triage
   ```

5. **Access service**:
   ```bash
   # Port forward for testing
   kubectl port-forward -n incident-triage svc/incident-triage 8080:8080

   # Or access via ingress
   curl https://incident-triage.example.com/health
   ```

**Scaling**:
```bash
# Manual scaling
kubectl scale deployment incident-triage --replicas=5 -n incident-triage

# Auto-scaling is handled by HPA (CPU/memory based)
kubectl get hpa -n incident-triage
```

**Troubleshooting**:
```bash
# Check pod status
kubectl get pods -n incident-triage

# View logs
kubectl logs -f -n incident-triage deployment/incident-triage

# Describe pod
kubectl describe pod -n incident-triage <pod-name>

# Check events
kubectl get events -n incident-triage --sort-by='.lastTimestamp'

# Execute into pod
kubectl exec -it -n incident-triage <pod-name> -- /bin/sh
```

### 4. Systemd (Bare Metal)

**Use Case**: Traditional server deployments, VMs

**Files**:
- `systemd/incident-triage.service`

**Prerequisites**:
1. Linux server with systemd
2. Go 1.21+ (for building)

**Installation**:

1. **Build binaries**:
   ```bash
   make build-server
   ```

2. **Install binary**:
   ```bash
   sudo cp bin/incident-triage-server /usr/local/bin/
   sudo chmod +x /usr/local/bin/incident-triage-server
   ```

3. **Create user**:
   ```bash
   sudo useradd --system --no-create-home --shell /bin/false incident-triage
   ```

4. **Create directories**:
   ```bash
   sudo mkdir -p /etc/incident-triage
   sudo mkdir -p /var/lib/incident-triage/data
   sudo mkdir -p /var/log/incident-triage
   ```

5. **Copy configuration**:
   ```bash
   sudo cp config.yaml /etc/incident-triage/
   sudo chown -R incident-triage:incident-triage /etc/incident-triage
   sudo chown -R incident-triage:incident-triage /var/lib/incident-triage
   sudo chown -R incident-triage:incident-triage /var/log/incident-triage
   ```

6. **Install systemd service**:
   ```bash
   sudo cp deployments/systemd/incident-triage.service /etc/systemd/system/
   sudo systemctl daemon-reload
   ```

7. **Start service**:
   ```bash
   sudo systemctl enable incident-triage
   sudo systemctl start incident-triage
   ```

**Management**:
```bash
# Check status
sudo systemctl status incident-triage

# View logs
sudo journalctl -u incident-triage -f

# Restart service
sudo systemctl restart incident-triage

# Stop service
sudo systemctl stop incident-triage

# Disable service
sudo systemctl disable incident-triage
```

**Environment Variables**:

Create `/etc/incident-triage/environment`:
```bash
OPENAI_API_KEY=sk-...
PROMETHEUS_URL=http://prometheus:9090
LOKI_URL=http://loki:3100
```

Secure the file:
```bash
sudo chmod 600 /etc/incident-triage/environment
sudo chown incident-triage:incident-triage /etc/incident-triage/environment
```

## Configuration

### Environment Variables

All deployment methods support environment variables. See `.env.example` for a complete list.

**Required**:
- `OPENAI_API_KEY` - OpenAI API key

**Optional**:
- `ANTHROPIC_API_KEY` - Anthropic API key
- `PROMETHEUS_URL` - Prometheus endpoint
- `LOKI_URL` - Loki endpoint
- `STORAGE_TYPE` - sqlite or postgres
- `DATABASE_URL` - PostgreSQL connection string

### Secrets Management

**Docker**: Use environment variables or mount secret files

**Kubernetes**: Use Kubernetes Secrets
```bash
kubectl create secret generic incident-triage-secrets \
  --namespace=incident-triage \
  --from-file=openai-api-key=./secrets/openai-key.txt \
  --from-file=api-token=./secrets/api-token.txt
```

**Systemd**: Use `/etc/incident-triage/environment` file

## Monitoring

All deployments expose metrics at `/metrics` and health checks at `/health` and `/readiness`.

### Prometheus

Scrape configuration is included in `deployments/prometheus/prometheus.yml`.

Alert rules are in `deployments/prometheus/alerts/incident-triage.yml`.

### Loki

Configuration is in `deployments/loki/loki-config.yaml`.

### Grafana

Dashboards can be found in `/deployments/grafana/dashboards` (create this directory for custom dashboards).

## Security

### Production Checklist

- [ ] Enable TLS/HTTPS
- [ ] Enable authentication
- [ ] Rotate API keys regularly
- [ ] Use secrets management
- [ ] Enable rate limiting
- [ ] Configure CORS properly
- [ ] Run as non-root user
- [ ] Use read-only root filesystem
- [ ] Set resource limits
- [ ] Enable network policies (Kubernetes)
- [ ] Use private container registry
- [ ] Scan images for vulnerabilities
- [ ] Configure firewall rules
- [ ] Enable audit logging
- [ ] Backup database regularly

## Troubleshooting

### Common Issues

**Port already in use**:
```bash
lsof -i :8080
kill -9 <PID>
```

**Config file not found**:
```bash
# Specify config path
export CONFIG_FILE=/path/to/config.yaml
```

**Database connection failed**:
```bash
# Check PostgreSQL is running
psql postgresql://user:pass@host:5432/incidents

# Check SQLite file permissions
ls -l data/incidents.db
```

**LLM API errors**:
```bash
# Verify API key is set
echo $OPENAI_API_KEY

# Test API connectivity
curl -H "Authorization: Bearer $OPENAI_API_KEY" \
  https://api.openai.com/v1/models
```

## Support

For detailed deployment instructions, see:
- [Deployment Guide](../docs/DEPLOYMENT.md)
- [Configuration Guide](../docs/CONFIGURATION.md)
- [API Reference](../docs/API_REFERENCE.md)
