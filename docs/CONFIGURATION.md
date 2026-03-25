# Configuration Guide

Comprehensive configuration reference for the Incident Triage Assistant.

## Table of Contents

- [Overview](#overview)
- [Configuration File](#configuration-file)
- [Environment Variables](#environment-variables)
- [Configuration Sections](#configuration-sections)
  - [Server Configuration](#server-configuration)
  - [LLM Configuration](#llm-configuration)
  - [Observability Configuration](#observability-configuration)
  - [Storage Configuration](#storage-configuration)
  - [Similarity Configuration](#similarity-configuration)
  - [Triage Configuration](#triage-configuration)
- [Configuration Examples](#configuration-examples)
- [Best Practices](#best-practices)
- [Troubleshooting](#troubleshooting)

## Overview

The Incident Triage Assistant supports configuration via:

1. **YAML configuration file** (primary)
2. **Environment variables** (overrides and secrets)
3. **Command-line flags** (runtime overrides)

**Priority** (highest to lowest):
```
Command-line flags > Environment variables > YAML file > Defaults
```

## Configuration File

### Default Locations

The server and CLI look for configuration in these locations (in order):

1. Path specified by `--config` flag
2. Path specified by `CONFIG_FILE` environment variable
3. `./config.yaml` (current directory)
4. `$HOME/.config/incident-triage/config.yaml`
5. `/etc/incident-triage/config.yaml`

### File Format

```yaml
# config.yaml
server:
  host: "0.0.0.0"
  port: 8080
  # ... other server settings

llm:
  providers:
    - name: openai
      type: openai
      # ... provider settings

# ... other sections
```

### Environment Variable Expansion

Configuration values can reference environment variables using `${VAR_NAME}` syntax:

```yaml
llm:
  providers:
    - name: openai
      api_key: ${OPENAI_API_KEY}  # Expanded from environment
      model: ${OPENAI_MODEL:-gpt-3.5-turbo}  # With default value
```

**Syntax**:
- `${VAR}` - Required variable (error if not set)
- `${VAR:-default}` - Optional variable with default value

## Environment Variables

### Common Environment Variables

```bash
# Configuration file path
export CONFIG_FILE=/path/to/config.yaml

# Server settings
export SERVER_HOST=0.0.0.0
export SERVER_PORT=8080
export SERVER_ENABLE_AUTH=true
export SERVER_AUTH_TOKEN=your-secret-token

# LLM API keys
export OPENAI_API_KEY=sk-...
export ANTHROPIC_API_KEY=sk-ant-...

# Observability endpoints
export PROMETHEUS_URL=http://prometheus:9090
export LOKI_URL=http://loki:3100

# Database path
export STORAGE_PATH=/data/incidents.db
```

### Environment Variable Naming

Environment variables follow the pattern:
```
SECTION_SUBSECTION_FIELD
```

Examples:
```yaml
server:
  host: "0.0.0.0"              # SERVER_HOST
  port: 8080                    # SERVER_PORT
  enable_auth: true             # SERVER_ENABLE_AUTH

llm:
  providers:
    - api_key: "sk-..."         # LLM_PROVIDERS_0_API_KEY
```

## Configuration Sections

### Server Configuration

HTTP server settings for the server mode.

```yaml
server:
  # Network settings
  host: "0.0.0.0"                    # Bind address (0.0.0.0 = all interfaces)
  port: 8080                         # HTTP port

  # Timeouts
  read_timeout: 30s                  # HTTP read timeout
  write_timeout: 30s                 # HTTP write timeout
  idle_timeout: 120s                 # HTTP idle timeout
  request_timeout: 60s               # API request processing timeout
  webhook_timeout: 90s               # AlertManager webhook timeout

  # TLS/HTTPS
  enable_tls: false                  # Enable HTTPS
  tls_cert_file: ""                  # Path to TLS certificate
  tls_key_file: ""                   # Path to TLS private key

  # Authentication
  enable_auth: false                 # Enable API authentication
  auth_token: ""                     # API authentication token

  # CORS
  enable_cors: false                 # Enable CORS
  cors_origins:                      # Allowed origins (* for all)
    - "*"

  # Rate Limiting
  enable_rate_limit: false           # Enable rate limiting
  rate_limit_per_minute: 60          # Requests per minute per IP

  # Webhook Settings
  process_resolved_alerts: false     # Process "resolved" alerts
  webhook_notify_url: ""             # Callback URL after processing webhook
```

**Environment Variables**:
```bash
SERVER_HOST=0.0.0.0
SERVER_PORT=8080
SERVER_ENABLE_TLS=true
SERVER_TLS_CERT_FILE=/etc/tls/cert.pem
SERVER_TLS_KEY_FILE=/etc/tls/key.pem
SERVER_ENABLE_AUTH=true
SERVER_AUTH_TOKEN=${API_TOKEN}
SERVER_ENABLE_CORS=true
SERVER_ENABLE_RATE_LIMIT=true
SERVER_RATE_LIMIT_PER_MINUTE=100
```

**Defaults**:
- `host`: `"0.0.0.0"`
- `port`: `8080`
- `read_timeout`: `30s`
- `write_timeout`: `30s`
- `request_timeout`: `60s`
- `webhook_timeout`: `90s`
- All boolean flags: `false`

---

### LLM Configuration

Large Language Model provider settings.

```yaml
llm:
  # Provider selection
  default_provider: "openai"         # Default provider to use
  fallback_chain:                    # Fallback order if primary fails
    - "openai"
    - "anthropic"
    - "ollama"

  # Retry settings
  max_retries: 3                     # Max retry attempts
  retry_delay: 1s                    # Initial retry delay (exponential backoff)

  # Provider configurations
  providers:
    # OpenAI
    - name: openai
      type: openai
      enabled: true
      api_key: ${OPENAI_API_KEY}
      api_base: https://api.openai.com/v1
      model: gpt-3.5-turbo           # Completion model
      embedding_model: text-embedding-ada-002
      max_tokens: 2048               # Max tokens per completion
      temperature: 0.3               # Lower = more deterministic
      timeout: 60s

    # Anthropic Claude
    - name: anthropic
      type: anthropic
      enabled: false
      api_key: ${ANTHROPIC_API_KEY}
      model: claude-3-sonnet-20240229
      max_tokens: 4096
      temperature: 0.3
      timeout: 60s

    # Ollama (local)
    - name: ollama
      type: ollama
      enabled: false
      api_base: http://localhost:11434
      model: llama2                  # Model name in Ollama
      embedding_model: llama2
      timeout: 120s

    # llama.cpp (local)
    - name: llamacpp
      type: llamacpp
      enabled: false
      model_path: /models/llama-2-7b.gguf
      n_ctx: 4096                    # Context window
      n_threads: 8                   # CPU threads
      n_gpu_layers: 0                # GPU layers (0 = CPU only)
```

**Environment Variables**:
```bash
LLM_DEFAULT_PROVIDER=openai
LLM_MAX_RETRIES=3

# OpenAI
OPENAI_API_KEY=sk-...
OPENAI_API_BASE=https://api.openai.com/v1
OPENAI_MODEL=gpt-4

# Anthropic
ANTHROPIC_API_KEY=sk-ant-...
ANTHROPIC_MODEL=claude-3-opus-20240229

# Ollama
OLLAMA_API_BASE=http://ollama:11434
OLLAMA_MODEL=mixtral
```

**Defaults**:
- `default_provider`: First enabled provider
- `max_retries`: `3`
- `retry_delay`: `1s`
- `temperature`: `0.3`
- `timeout`: `60s`

**Provider Types**:
- `openai` - OpenAI GPT models
- `anthropic` - Anthropic Claude models
- `ollama` - Local Ollama server
- `llamacpp` - Local llama.cpp

**Model Recommendations**:
- **Production**: `gpt-4` or `claude-3-opus` (high quality)
- **Development**: `gpt-3.5-turbo` or `claude-3-sonnet` (faster, cheaper)
- **Local/Privacy**: `ollama` with `llama2` or `mixtral`

---

### Observability Configuration

Prometheus, Loki, and AlertManager integration settings.

```yaml
observability:
  # Prometheus
  prometheus:
    enabled: true
    url: ${PROMETHEUS_URL}
    timeout: 30s
    query_timeout: 30s
    lookback_window: 15m           # How far back to query metrics
    max_samples: 1000              # Max data points per query

  # Loki
  loki:
    enabled: true
    url: ${LOKI_URL}
    timeout: 30s
    query_timeout: 30s
    lookback_window: 15m           # How far back to query logs
    max_lines: 1000                # Max log lines per query
    default_limit: 100             # Default query limit

  # AlertManager
  alertmanager:
    enabled: false
    url: ${ALERTMANAGER_URL}
    timeout: 10s
```

**Environment Variables**:
```bash
PROMETHEUS_URL=http://prometheus:9090
PROMETHEUS_TIMEOUT=30s
PROMETHEUS_LOOKBACK_WINDOW=15m

LOKI_URL=http://loki:3100
LOKI_TIMEOUT=30s
LOKI_LOOKBACK_WINDOW=15m
LOKI_MAX_LINES=1000

ALERTMANAGER_URL=http://alertmanager:9093
```

**Defaults**:
- `enabled`: `true` (for Prometheus and Loki)
- `timeout`: `30s`
- `lookback_window`: `15m`
- `max_samples`: `1000`
- `max_lines`: `1000`

**Lookback Window**:
- Controls how far back in time to query for enrichment
- Format: `15m`, `1h`, `24h`, etc.
- Larger windows = more context but slower queries

---

### Storage Configuration

Database and persistence settings.

```yaml
storage:
  # Storage type
  type: sqlite                       # sqlite or postgres

  # SQLite settings
  path: ./data/incidents.db          # Database file path
  wal_mode: true                     # Enable WAL for concurrency
  max_open_conns: 10                 # Connection pool size
  max_idle_conns: 5                  # Idle connections

  # PostgreSQL settings (when type=postgres)
  postgres_url: ${DATABASE_URL}      # Connection string
  postgres_max_conns: 20
  postgres_min_conns: 5

  # Retention
  retention_days: 90                 # Delete incidents older than this
  auto_cleanup: true                 # Auto-delete old incidents
  cleanup_interval: 24h              # Cleanup check interval
```

**Environment Variables**:
```bash
STORAGE_TYPE=sqlite
STORAGE_PATH=/data/incidents.db
STORAGE_WAL_MODE=true
STORAGE_MAX_OPEN_CONNS=10

# PostgreSQL
DATABASE_URL=postgresql://user:pass@localhost:5432/incidents
STORAGE_POSTGRES_MAX_CONNS=20
```

**Defaults**:
- `type`: `sqlite`
- `path`: `./data/incidents.db`
- `wal_mode`: `true`
- `max_open_conns`: `10`
- `retention_days`: `90`
- `auto_cleanup`: `true`

**SQLite vs PostgreSQL**:

| Feature | SQLite | PostgreSQL |
|---------|--------|------------|
| Setup | Simple, no external DB | Requires DB server |
| Concurrency | Limited (WAL helps) | Excellent |
| Scale | <100k incidents | Millions of incidents |
| Backup | File copy | pg_dump/pg_restore |
| Use Case | Development, small teams | Production, large teams |

**PostgreSQL URL Format**:
```
postgresql://username:password@host:port/database?sslmode=require
```

---

### Similarity Configuration

Vector similarity search settings.

```yaml
similarity:
  # Feature flags
  enabled: true                      # Enable similarity search
  auto_embed: true                   # Auto-generate embeddings

  # Search parameters
  default_limit: 10                  # Default similar incidents to return
  min_similarity: 0.7                # Minimum similarity score (0.0-1.0)

  # Index settings
  index_type: hnsw                   # hnsw or bruteforce
  hnsw_m: 16                         # HNSW M parameter
  hnsw_ef_construction: 200          # HNSW efConstruction
  hnsw_ef_search: 50                 # HNSW efSearch

  # Embedding cache
  cache_embeddings: true             # Cache embeddings in memory
  cache_ttl: 1h                      # Cache TTL
```

**Environment Variables**:
```bash
SIMILARITY_ENABLED=true
SIMILARITY_AUTO_EMBED=true
SIMILARITY_MIN_SIMILARITY=0.7
SIMILARITY_INDEX_TYPE=hnsw
```

**Defaults**:
- `enabled`: `true`
- `auto_embed`: `true`
- `default_limit`: `10`
- `min_similarity`: `0.7`
- `index_type`: `hnsw`

**Index Types**:
- `hnsw` - Hierarchical Navigable Small World (fast, approximate)
- `bruteforce` - Exact search (slow for large datasets)

**HNSW Parameters**:
- `M` - Number of connections per node (higher = more accurate, more memory)
  - Recommended: 16-64
- `efConstruction` - Index build quality (higher = better index, slower build)
  - Recommended: 100-400
- `efSearch` - Search quality (higher = more accurate, slower search)
  - Recommended: 50-200

**Similarity Score**:
- `1.0` - Identical incidents
- `0.9+` - Very similar (same root cause likely)
- `0.7-0.9` - Similar (related issues)
- `<0.7` - Weakly related

---

### Triage Configuration

Triage engine behavior settings.

```yaml
triage:
  # Processing
  max_processing_time: 60s           # Max time for single alert
  enable_similarity_search: true     # Find similar incidents
  enable_log_enrichment: true        # Fetch logs from Loki
  enable_metric_enrichment: true     # Fetch metrics from Prometheus

  # Analysis
  confidence_threshold: 0.5          # Min confidence for hypothesis
  max_similar_incidents: 5           # Max similar incidents to include
  max_recommendations: 10            # Max recommendations to generate

  # Auto-tagging
  enable_auto_tags: true             # Auto-generate tags
  max_tags: 10                       # Max tags per incident

  # Deduplication
  enable_deduplication: true         # Deduplicate by fingerprint
  fingerprint_fields:                # Fields used for fingerprint
    - alertname
    - service
    - environment
```

**Environment Variables**:
```bash
TRIAGE_MAX_PROCESSING_TIME=60s
TRIAGE_ENABLE_SIMILARITY_SEARCH=true
TRIAGE_ENABLE_LOG_ENRICHMENT=true
TRIAGE_ENABLE_METRIC_ENRICHMENT=true
TRIAGE_CONFIDENCE_THRESHOLD=0.5
TRIAGE_MAX_SIMILAR_INCIDENTS=5
```

**Defaults**:
- `max_processing_time`: `60s`
- All feature flags: `true`
- `confidence_threshold`: `0.5`
- `max_similar_incidents`: `5`
- `max_recommendations`: `10`

**Fingerprint Fields**:
- Used to generate unique ID for deduplication
- Common fields: `alertname`, `service`, `environment`, `severity`
- Same fingerprint = same incident (no duplicate analysis)

---

## Configuration Examples

### Minimal Development Configuration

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

observability:
  prometheus:
    enabled: false
  loki:
    enabled: false

storage:
  type: sqlite
  path: ./data/incidents.db

triage:
  max_processing_time: 60s
  enable_similarity_search: true
```

**Use Case**: Local development, testing, demos

---

### Production Configuration (Single Server)

```yaml
server:
  host: "0.0.0.0"
  port: 8080
  read_timeout: 30s
  write_timeout: 30s
  request_timeout: 60s
  webhook_timeout: 90s

  # TLS
  enable_tls: true
  tls_cert_file: /etc/tls/cert.pem
  tls_key_file: /etc/tls/key.pem

  # Security
  enable_auth: true
  auth_token: ${API_TOKEN}

  # CORS
  enable_cors: true
  cors_origins:
    - "https://dashboard.company.com"

  # Rate Limiting
  enable_rate_limit: true
  rate_limit_per_minute: 100

  # Webhooks
  process_resolved_alerts: false

llm:
  default_provider: openai
  fallback_chain:
    - openai
    - anthropic
  max_retries: 3

  providers:
    - name: openai
      type: openai
      enabled: true
      api_key: ${OPENAI_API_KEY}
      model: gpt-4
      embedding_model: text-embedding-ada-002
      max_tokens: 4096
      timeout: 60s

    - name: anthropic
      type: anthropic
      enabled: true
      api_key: ${ANTHROPIC_API_KEY}
      model: claude-3-opus-20240229
      max_tokens: 4096
      timeout: 60s

observability:
  prometheus:
    enabled: true
    url: ${PROMETHEUS_URL}
    timeout: 30s
    lookback_window: 15m

  loki:
    enabled: true
    url: ${LOKI_URL}
    timeout: 30s
    lookback_window: 15m
    max_lines: 1000

storage:
  type: sqlite
  path: /data/incidents.db
  wal_mode: true
  max_open_conns: 20
  retention_days: 90
  auto_cleanup: true

similarity:
  enabled: true
  auto_embed: true
  min_similarity: 0.7
  index_type: hnsw
  cache_embeddings: true

triage:
  max_processing_time: 60s
  enable_similarity_search: true
  enable_log_enrichment: true
  enable_metric_enrichment: true
  enable_deduplication: true
```

**Use Case**: Production single-server deployment

---

### Production Configuration (Kubernetes)

```yaml
server:
  host: "0.0.0.0"
  port: 8080
  enable_tls: false  # TLS termination at ingress

  enable_auth: true
  auth_token: ${API_TOKEN}

  enable_cors: true
  cors_origins:
    - "https://*.company.com"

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
      enabled: true
      api_key: ${OPENAI_API_KEY}
      model: gpt-4
      embedding_model: text-embedding-ada-002

    - name: anthropic
      type: anthropic
      enabled: true
      api_key: ${ANTHROPIC_API_KEY}
      model: claude-3-opus-20240229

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

storage:
  type: postgres
  postgres_url: ${DATABASE_URL}
  postgres_max_conns: 50
  postgres_min_conns: 10
  retention_days: 180
  auto_cleanup: true

similarity:
  enabled: true
  auto_embed: true
  min_similarity: 0.7
  index_type: hnsw
  cache_embeddings: true

triage:
  max_processing_time: 90s
  enable_similarity_search: true
  enable_log_enrichment: true
  enable_metric_enrichment: true
```

**Use Case**: Kubernetes cluster with PostgreSQL, high availability

---

### Privacy-Focused Configuration (Local LLM)

```yaml
server:
  host: "0.0.0.0"
  port: 8080

llm:
  default_provider: ollama

  providers:
    - name: ollama
      type: ollama
      enabled: true
      api_base: http://ollama:11434
      model: mixtral:8x7b
      embedding_model: llama2
      timeout: 120s

observability:
  prometheus:
    enabled: true
    url: http://prometheus:9090

  loki:
    enabled: true
    url: http://loki:3100

storage:
  type: sqlite
  path: /data/incidents.db

similarity:
  enabled: true
  auto_embed: true
  index_type: bruteforce  # Simpler for local LLM

triage:
  max_processing_time: 120s  # Local LLM is slower
  enable_similarity_search: true
```

**Use Case**: Air-gapped environment, privacy requirements, no cloud APIs

---

### High-Volume Configuration

```yaml
server:
  host: "0.0.0.0"
  port: 8080
  read_timeout: 30s
  write_timeout: 30s
  request_timeout: 90s
  webhook_timeout: 120s

  enable_auth: true
  auth_token: ${API_TOKEN}

  enable_rate_limit: true
  rate_limit_per_minute: 500

llm:
  default_provider: openai
  max_retries: 5
  retry_delay: 2s

  providers:
    - name: openai
      type: openai
      enabled: true
      api_key: ${OPENAI_API_KEY}
      model: gpt-4-turbo  # Faster variant
      max_tokens: 2048
      timeout: 90s

observability:
  prometheus:
    enabled: true
    url: ${PROMETHEUS_URL}
    timeout: 30s
    lookback_window: 10m  # Shorter window = faster
    max_samples: 500

  loki:
    enabled: true
    url: ${LOKI_URL}
    timeout: 30s
    lookback_window: 10m
    max_lines: 500

storage:
  type: postgres
  postgres_url: ${DATABASE_URL}
  postgres_max_conns: 100
  postgres_min_conns: 20
  retention_days: 30  # Shorter retention
  auto_cleanup: true
  cleanup_interval: 6h

similarity:
  enabled: true
  auto_embed: true
  min_similarity: 0.75  # Higher threshold
  index_type: hnsw
  hnsw_m: 32  # More connections
  hnsw_ef_search: 100  # Better search quality
  cache_embeddings: true
  cache_ttl: 6h

triage:
  max_processing_time: 90s
  enable_similarity_search: true
  max_similar_incidents: 3  # Fewer = faster
  max_recommendations: 5
```

**Use Case**: Large teams, high alert volume, performance critical

---

## Best Practices

### Security

1. **Never commit secrets to version control**:
   ```yaml
   llm:
     providers:
       - api_key: ${OPENAI_API_KEY}  # ✅ Good - from env
       - api_key: sk-abc123...        # ❌ Bad - hardcoded
   ```

2. **Use environment variables for all secrets**:
   ```bash
   export OPENAI_API_KEY=sk-...
   export API_TOKEN=$(openssl rand -base64 32)
   ```

3. **Enable authentication in production**:
   ```yaml
   server:
     enable_auth: true
     auth_token: ${API_TOKEN}
   ```

4. **Use TLS/HTTPS for production**:
   ```yaml
   server:
     enable_tls: true
     tls_cert_file: /etc/tls/cert.pem
     tls_key_file: /etc/tls/key.pem
   ```

5. **Rotate API keys regularly**:
   - Set up automated key rotation
   - Use secrets management (Vault, AWS Secrets Manager)

### Performance

1. **Tune connection pools for your workload**:
   ```yaml
   storage:
     postgres_max_conns: 50  # Adjust based on load
   ```

2. **Adjust timeouts for your environment**:
   ```yaml
   server:
     request_timeout: 60s  # Increase if LLM is slow
   ```

3. **Enable caching**:
   ```yaml
   similarity:
     cache_embeddings: true
     cache_ttl: 1h
   ```

4. **Use shorter lookback windows for high volume**:
   ```yaml
   observability:
     prometheus:
       lookback_window: 5m  # Instead of 15m
   ```

5. **Limit similar incidents**:
   ```yaml
   triage:
     max_similar_incidents: 3  # Instead of 10
   ```

### Reliability

1. **Configure LLM fallback chains**:
   ```yaml
   llm:
     fallback_chain:
       - openai
       - anthropic
       - ollama
   ```

2. **Enable retries**:
   ```yaml
   llm:
     max_retries: 3
     retry_delay: 1s
   ```

3. **Set reasonable timeouts**:
   ```yaml
   server:
     request_timeout: 60s
     webhook_timeout: 90s
   ```

4. **Enable database cleanup**:
   ```yaml
   storage:
     retention_days: 90
     auto_cleanup: true
   ```

### Monitoring

1. **Enable Prometheus metrics**:
   ```yaml
   observability:
     prometheus:
       enabled: true
   ```

2. **Configure health probes**:
   - Liveness: `GET /health`
   - Readiness: `GET /readiness`

3. **Monitor rate limits**:
   - Check `X-RateLimit-*` headers
   - Alert on 429 responses

4. **Track LLM usage and costs**:
   - Monitor completion token counts
   - Set up billing alerts

### Development

1. **Use separate configs for dev/prod**:
   ```
   config.dev.yaml
   config.prod.yaml
   config.staging.yaml
   ```

2. **Start with minimal config**:
   ```yaml
   # Minimal for local dev
   llm:
     providers:
       - name: openai
         type: openai
         api_key: ${OPENAI_API_KEY}
   ```

3. **Disable unused features**:
   ```yaml
   observability:
     prometheus:
       enabled: false  # If not available
   ```

4. **Use local LLMs for testing**:
   ```yaml
   llm:
     providers:
       - name: ollama
         type: ollama
         model: llama2
   ```

---

## Troubleshooting

### Configuration Not Loading

**Problem**: Server starts but uses defaults instead of config file

**Solutions**:
```bash
# Check config file exists
ls -l config.yaml

# Specify config explicitly
./bin/incident-triage-server --config /path/to/config.yaml

# Use environment variable
export CONFIG_FILE=/path/to/config.yaml

# Check YAML syntax
yamllint config.yaml
```

### Environment Variables Not Expanding

**Problem**: `${OPENAI_API_KEY}` appears literally in logs

**Solutions**:
```bash
# Verify environment variable is set
echo $OPENAI_API_KEY

# Export before starting server
export OPENAI_API_KEY=sk-...
./bin/incident-triage-server

# Check for typos in variable name
# ${OPENAI_API_KEY} vs ${OPEN_AI_API_KEY}
```

### LLM Provider Not Working

**Problem**: `Failed to initialize LLM provider`

**Solutions**:
```yaml
# Check provider is enabled
llm:
  providers:
    - name: openai
      enabled: true  # Must be true

# Verify API key
api_key: ${OPENAI_API_KEY}  # Not empty

# Check API base URL
api_base: https://api.openai.com/v1  # Correct URL

# Test connectivity
curl -H "Authorization: Bearer $OPENAI_API_KEY" \
  https://api.openai.com/v1/models
```

### Database Connection Issues

**Problem**: `Failed to connect to database`

**Solutions**:
```yaml
# SQLite: Check path exists
storage:
  type: sqlite
  path: /data/incidents.db  # Directory must exist

# Create directory
mkdir -p /data

# PostgreSQL: Check connection string
postgres_url: postgresql://user:pass@host:5432/db

# Test PostgreSQL connection
psql postgresql://user:pass@host:5432/db
```

### High Memory Usage

**Problem**: Server using too much memory

**Solutions**:
```yaml
# Reduce connection pool
storage:
  max_open_conns: 5  # Instead of 50

# Disable embedding cache
similarity:
  cache_embeddings: false

# Reduce lookback window
observability:
  prometheus:
    lookback_window: 5m  # Instead of 15m
  loki:
    max_lines: 100  # Instead of 1000
```

### Slow Performance

**Problem**: Triage requests taking too long

**Solutions**:
```yaml
# Reduce processing time
triage:
  max_processing_time: 30s

# Shorter lookback windows
observability:
  prometheus:
    lookback_window: 5m
  loki:
    lookback_window: 5m

# Fewer similar incidents
triage:
  max_similar_incidents: 3

# Use faster LLM model
llm:
  providers:
    - model: gpt-3.5-turbo  # Instead of gpt-4
```

### Rate Limit Errors

**Problem**: `429 Too Many Requests` from LLM provider

**Solutions**:
```yaml
# Increase retry delay
llm:
  max_retries: 5
  retry_delay: 2s  # Instead of 1s

# Use different provider
llm:
  fallback_chain:
    - openai
    - anthropic  # Fallback if OpenAI rate limited

# Increase LLM provider rate limits
# (Contact OpenAI/Anthropic support)
```

---

## Validation

### Validate Configuration

```bash
# Dry-run server start
./bin/incident-triage-server --config config.yaml --validate

# Check YAML syntax
yamllint config.yaml

# Verify environment variable expansion
envsubst < config.yaml | less
```

### Test Configuration

```bash
# Test LLM connectivity
./bin/incident-triage-cli test-llm --config config.yaml

# Test observability endpoints
curl ${PROMETHEUS_URL}/api/v1/status/config
curl ${LOKI_URL}/ready

# Test database connection
sqlite3 ${STORAGE_PATH} "SELECT COUNT(*) FROM incidents;"
```

---

## Migration

### Upgrading Configuration

When upgrading to new versions, check for configuration changes:

```bash
# Compare with example
diff config.yaml configs/config.yaml.example

# Check changelog
cat CHANGELOG.md | grep "Configuration"
```

### SQLite to PostgreSQL Migration

```bash
# Export from SQLite
./bin/incident-triage-cli export --format json > incidents.json

# Update configuration
# storage.type: sqlite -> postgres

# Import to PostgreSQL
./bin/incident-triage-cli import < incidents.json
```

---

## References

- [Server Quick Start](SERVER_QUICK_START.md)
- [API Reference](API_REFERENCE.md)
- [Architecture Documentation](ARCHITECTURE.md)
- [Deployment Guide](DEPLOYMENT.md)
