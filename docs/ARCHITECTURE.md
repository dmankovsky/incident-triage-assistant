# System Architecture

Comprehensive architecture documentation for the Incident Triage Assistant.

## Table of Contents

- [Overview](#overview)
- [System Components](#system-components)
- [Data Flow](#data-flow)
- [Architecture Diagrams](#architecture-diagrams)
- [Design Decisions](#design-decisions)
- [Scalability](#scalability)
- [Security](#security)

## Overview

The Incident Triage Assistant is an AI-powered system designed to reduce Mean Time To Resolution (MTTR) for infrastructure incidents by automatically:

1. **Analyzing alerts** from monitoring systems
2. **Correlating observability data** (metrics, logs)
3. **Finding similar past incidents** using vector similarity
4. **Generating root cause hypotheses** using LLM technology
5. **Recommending remediation steps** based on historical data

### Key Characteristics

- **Multi-LLM Support**: OpenAI, Anthropic, Ollama, llama.cpp with automatic fallback
- **Observability Integration**: Prometheus, Loki, AlertManager
- **Vector Similarity Search**: Embeddings-based incident matching
- **Dual Interfaces**: CLI tool and HTTP server
- **Production Ready**: Health checks, graceful shutdown, structured logging

## System Components

### Component Architecture

```
┌─────────────────────────────────────────────────────────────┐
│                     User Interfaces                          │
│  ┌──────────────────┐         ┌──────────────────┐         │
│  │   CLI Tool       │         │   HTTP Server    │         │
│  │  - analyze       │         │  - REST API      │         │
│  │  - query         │         │  - Webhooks      │         │
│  │  - export        │         │  - Health checks │         │
│  └────────┬─────────┘         └────────┬─────────┘         │
└───────────┼──────────────────────────────┼──────────────────┘
            │                              │
            └──────────────┬───────────────┘
                           ▼
┌─────────────────────────────────────────────────────────────┐
│                    Triage Engine                             │
│  ┌─────────────────────────────────────────────────────┐   │
│  │              8-Stage Pipeline                        │   │
│  │  1. Validate Alert                                   │   │
│  │  2. Enrich Metrics (Prometheus)                      │   │
│  │  3. Enrich Logs (Loki)                              │   │
│  │  4. Generate Embedding (LLM)                         │   │
│  │  5. Find Similar Incidents (Vector Search)          │   │
│  │  6. Analyze Root Cause (LLM)                         │   │
│  │  7. Generate Recommendations                         │   │
│  │  8. Auto-Tag Incident                                │   │
│  └─────────────────────────────────────────────────────┘   │
└───────────┬───────────────────────────┬─────────────────────┘
            │                           │
    ┌───────▼───────┐          ┌────────▼────────┐
    │               │          │                 │
┌───┴───────────────┴───┐  ┌───┴─────────────────┴───┐
│   LLM Integration     │  │  Observability          │
│  ┌─────────────────┐  │  │  ┌─────────────────┐   │
│  │   LLM Router    │  │  │  │   Prometheus    │   │
│  │   - OpenAI      │  │  │  │   - Metrics     │   │
│  │   - Anthropic   │  │  │  │   - Queries     │   │
│  │   - Ollama      │  │  │  └─────────────────┘   │
│  │   - llama.cpp   │  │  │  ┌─────────────────┐   │
│  │   - Fallback    │  │  │  │   Loki          │   │
│  └─────────────────┘  │  │  │   - Logs        │   │
│  ┌─────────────────┐  │  │  │   - LogQL       │   │
│  │   Embeddings    │  │  │  └─────────────────┘   │
│  │   - Generation  │  │  │  ┌─────────────────┐   │
│  │   - Caching     │  │  │  │  AlertManager   │   │
│  └─────────────────┘  │  │  │   - Webhooks    │   │
└───────────────────────┘  │  └─────────────────┘   │
                           └─────────────────────────┘
            │                           │
    ┌───────▼───────┐          ┌────────▼────────┐
    │               │          │                 │
┌───┴───────────────┴───┐  ┌───┴─────────────────┴───┐
│  Similarity Search    │  │   Storage Layer         │
│  ┌─────────────────┐  │  │  ┌─────────────────┐   │
│  │   Embedder      │  │  │  │   SQLite        │   │
│  │   - Text Build  │  │  │  │   - Incidents   │   │
│  │   - LLM Call    │  │  │  │   - Embeddings  │   │
│  └─────────────────┘  │  │  │   - Migrations  │   │
│  ┌─────────────────┐  │  │  └─────────────────┘   │
│  │   Index         │  │  │  ┌─────────────────┐   │
│  │   - Cosine Sim  │  │  │  │   PostgreSQL    │   │
│  │   - Filtering   │  │  │  │   (Future)      │   │
│  └─────────────────┘  │  │  └─────────────────┘   │
│  ┌─────────────────┐  │  │                         │
│  │   Searcher      │  │  └─────────────────────────┘
│  │   - Query       │  │
│  │   - Results     │  │
│  └─────────────────┘  │
└───────────────────────┘
```

### 1. User Interfaces

#### CLI Tool (`cmd/cli/`)
- **Purpose**: Manual alert analysis and incident querying
- **Commands**: analyze, query, export, test-llm
- **Use Cases**:
  - SRE manual triage
  - Incident investigation
  - Batch processing
  - Testing and debugging

#### HTTP Server (`cmd/server/`)
- **Purpose**: REST API and webhook receiver
- **Endpoints**:
  - `/api/v1/triage` - Manual triage
  - `/api/v1/incidents` - CRUD operations
  - `/api/v1/webhooks/alertmanager` - Alert ingestion
- **Use Cases**:
  - AlertManager integration
  - API-driven automation
  - Dashboard integration
  - Continuous monitoring

### 2. Triage Engine (`internal/triage/`)

Core orchestration engine implementing an 8-stage processing pipeline.

**Architecture Pattern**: Pipeline with optional/required stages

```go
type PipelineStage interface {
    Name() string
    Execute(ctx context.Context, pctx *PipelineContext) error
    IsOptional() bool
}
```

**Pipeline Context**: Carries state through all stages
```go
type PipelineContext struct {
    Alert                *alert.Alert
    EnrichedAlert        *alert.EnrichedAlert
    Embedding            []float32
    SimilarIncidents     []SimilarIncident
    RootCauseHypothesis  string
    Confidence           float64
    Recommendations      []Recommendation
    // ... more fields
}
```

**Stage Execution**:
1. Validate: Parse and normalize alert (required)
2. Enrich Metrics: Fetch Prometheus data (optional)
3. Enrich Logs: Query Loki for logs (optional)
4. Generate Embedding: Create vector representation (optional)
5. Find Similar: Search past incidents (optional)
6. Analyze Root Cause: LLM analysis (required)
7. Recommendations: Generate action items (optional)
8. Auto-Tag: Categorize incident (optional)

**Error Handling**:
- Optional stages: Log error, continue pipeline
- Required stages: Fail entire pipeline
- Context cancellation: Graceful cleanup

### 3. LLM Integration (`internal/llm/`)

**Architecture Pattern**: Provider abstraction with fallback chain

```
┌─────────────┐
│ LLM Router  │
└──────┬──────┘
       │
       ├─> Try Primary Provider (e.g., OpenAI)
       │   └─> Success → Return
       │   └─> Failure ↓
       │
       ├─> Try Fallback #1 (e.g., Anthropic)
       │   └─> Success → Return
       │   └─> Failure ↓
       │
       └─> Try Fallback #2 (e.g., Ollama)
           └─> Success → Return
           └─> Failure → Error
```

**Provider Interface**:
```go
type Provider interface {
    Complete(ctx, req) (*CompletionResponse, error)
    Embed(ctx, texts) ([][]float32, error)
    HealthCheck(ctx) error
}
```

**Supported Providers**:
1. **OpenAI**: Cloud API (GPT-3.5/4, text-embedding-ada-002)
2. **Anthropic**: Cloud API (Claude models)
3. **Ollama**: Local models (llama2, mistral, etc.)
4. **llama.cpp**: Direct model loading

**Retry Logic**:
- Exponential backoff
- Configurable attempts (default: 3)
- Automatic provider switching on failure

### 4. Observability Integration (`internal/logs/`, `pkg/metrics/`)

#### Prometheus Client
- **Purpose**: Metric enrichment
- **Queries**: Range queries for time-series data
- **Use Case**: Add metric context to alerts

#### Loki Client
- **Purpose**: Log correlation
- **Queries**: LogQL for structured logs
- **Features**:
  - Automatic label extraction from alert
  - Time-based correlation
  - Pattern matching

#### AlertManager
- **Purpose**: Alert ingestion
- **Format**: AlertManager webhook v4
- **Processing**: Batch alert handling

### 5. Similarity Search (`internal/similarity/`)

**Architecture**: Three-layer design

```
┌──────────────┐
│  Searcher    │  ← High-level API
└──────┬───────┘
       │
┌──────▼───────┐
│  Embedder    │  ← Embedding generation
└──────┬───────┘
       │
┌──────▼───────┐
│    Index     │  ← Vector operations
└──────┬───────┘
       │
┌──────▼───────┐
│   Storage    │  ← Persistence
└──────────────┘
```

**Embedder**:
- Converts incidents to text representation
- Calls LLM for vector embedding
- Supports batch operations

**Index**:
- Cosine similarity calculation
- Vector normalization
- Distance metrics (Euclidean, dot product)

**Searcher**:
- Query execution
- Result filtering (status, severity, threshold)
- Relevance reason generation

**Text Building Strategy**:
```
Title + Description + Service + Severity +
Root Cause + Log Summary + Tags
→ LLM Embedding (1536 dimensions)
→ Stored in database
→ Used for similarity search
```

**Similarity Metrics**:
- 0.95-1.0: Nearly identical
- 0.85-0.95: Very similar (same root cause type)
- 0.75-0.85: Similar (same category)
- 0.65-0.75: Somewhat similar
- Below 0.65: Not similar

### 6. Storage Layer (`internal/storage/`)

**Architecture Pattern**: Repository pattern with interface abstraction

```go
type Storage interface {
    SaveIncident(ctx, incident) error
    GetIncident(ctx, id) (*Incident, error)
    ListIncidents(ctx, opts) ([]*Incident, error)
    SaveEmbedding(ctx, id, embedding, model) error
    SearchSimilar(ctx, embedding, limit, threshold) ([]Result, error)
}
```

**SQLite Implementation**:
- **Connection Pooling**: Max 10 connections
- **WAL Mode**: Better concurrency
- **Migrations**: Automated schema management
- **Indexes**: Optimized queries

**Database Schema**:
```sql
incidents (
    id, title, description, status, severity,
    fingerprint, alert_data, root_cause,
    confidence, tags, created_at, updated_at
)

incident_embeddings (
    incident_id, embedding BLOB, model, created_at
)

similar_incidents (
    incident_id, similar_incident_id,
    similarity_score, created_at
)
```

**Embedding Storage**:
- Binary serialization (float32 array)
- Indexed by incident_id
- Model version tracked

## Data Flow

### Complete Alert Analysis Flow

```
1. INGESTION
   AlertManager → Webhook → Server
   OR
   User → CLI → Engine

2. VALIDATION
   Parse Alert → Normalize → Generate Fingerprint

3. ENRICHMENT (Parallel)
   ├─> Prometheus: Query metrics around alert time
   └─> Loki: Query logs matching alert labels

4. EMBEDDING
   Build Text → LLM API → Vector (1536d) → Store

5. SIMILARITY SEARCH
   Query Embedding → Cosine Similarity →
   Filter (status, severity) → Rank → Top K

6. LLM ANALYSIS
   Build Prompt:
   - Alert details
   - Metrics data
   - Log entries
   - Similar incidents (with resolutions)

   → LLM API → Parse JSON Response:
   {
     root_cause: "...",
     confidence: 0.85,
     evidence: [...],
     affected_components: [...],
     impact: {...}
   }

7. RECOMMENDATIONS
   Extract from Similar:
   - Past resolutions
   - Runbook links

   Add Generic:
   - Severity-based actions
   - Escalation policies

8. PERSISTENCE
   Save Incident → Save Embedding →
   Link Similar Incidents → Update Stats

9. OUTPUT
   Format Report → Return to User/Webhook
```

### Detailed Sequence Diagram

```
User/AlertManager    Server      Engine      LLM      Storage    Observability
       |               |           |          |          |             |
       |─── Alert ────>|           |          |          |             |
       |               |           |          |          |             |
       |               |── Analyze ───────────>          |             |
       |               |           |          |          |             |
       |               |           |── Validate          |             |
       |               |           |          |          |             |
       |               |           |──────────────────────────> Metrics |
       |               |           |<───────────────────────── Data     |
       |               |           |          |          |             |
       |               |           |──────────────────────────> Logs    |
       |               |           |<───────────────────────── Entries  |
       |               |           |          |          |             |
       |               |           |── Embed ────────>   |             |
       |               |           |<─ Vector ──────     |             |
       |               |           |          |          |             |
       |               |           |─────────────────> Search           |
       |               |           |<──────────────── Similar           |
       |               |           |          |          |             |
       |               |           |── Analyze ──────>   |             |
       |               |           |<─ Analysis ─────    |             |
       |               |           |          |          |             |
       |               |           |─────────────────> Save             |
       |               |           |          |          |             |
       |               |<─ Report ─────────   |          |             |
       |<── Response ──|           |          |          |             |
```

## Design Decisions

### 1. Pipeline Architecture

**Decision**: Stage-based pipeline with optional/required stages

**Rationale**:
- Modularity: Easy to add/remove stages
- Flexibility: Optional stages can fail without breaking flow
- Testability: Each stage independently testable
- Observability: Clear logging of progress through stages

**Trade-offs**:
- More complex than monolithic approach
- Slight performance overhead from abstraction
- Context passing between stages

### 2. Multi-LLM Support

**Decision**: Provider interface with automatic fallback

**Rationale**:
- Resilience: Continue working if primary provider fails
- Cost optimization: Use cheaper providers as fallback
- Privacy: Support local models (Ollama, llama.cpp)
- Vendor independence: Not locked to single provider

**Implementation**:
```go
type Router struct {
    providers     []Provider
    fallbackChain []string
}

func (r *Router) Complete(ctx, req) (*Response, error) {
    for _, providerName := range r.fallbackChain {
        provider := r.getProvider(providerName)
        resp, err := provider.Complete(ctx, req)
        if err == nil {
            return resp, nil
        }
        log.Printf("Provider %s failed, trying next", providerName)
    }
    return nil, ErrAllProvidersFailed
}
```

### 3. SQLite as Default Storage

**Decision**: SQLite with easy PostgreSQL migration path

**Rationale**:
- Simplicity: No external database required
- Performance: Fast for <100k incidents
- Portability: Single file, easy backups
- Migration ready: Interface abstraction allows easy switch

**Trade-offs**:
- Limited concurrency (though WAL helps)
- Not ideal for multi-instance deployments
- Less powerful than PostgreSQL for complex queries

**When to switch to PostgreSQL**:
- Multiple server instances
- >100k incidents
- Need for complex analytical queries
- Regulatory requirements for database isolation

### 4. Brute-Force Similarity Search

**Decision**: Cosine similarity with all stored embeddings

**Rationale**:
- Simplicity: No complex indexing required
- Accuracy: Exact results, no approximation
- Fast enough: <100ms for 10k incidents
- Easy to implement and debug

**Performance**:
- 1,000 incidents: ~10ms
- 10,000 incidents: ~100ms
- 50,000 incidents: ~500ms

**Future optimization** (when needed):
- HNSW index for approximate search
- External vector database (Qdrant, Milvus)
- Dimensionality reduction

### 5. JSON for Complex Fields

**Decision**: Store alert_data and metric_snapshot as JSON

**Rationale**:
- Flexibility: Schema-less storage for varied alert formats
- Querying: SQLite JSON functions for filtering
- Completeness: Preserve all alert information

**Alternative considered**: Separate tables for labels/annotations
- Rejected: Too complex, many joins, harder to query

### 6. Graceful Degradation

**Decision**: Continue processing when optional stages fail

**Example**:
```go
if err := enrichMetrics(ctx, alert); err != nil {
    log.Printf("Metric enrichment failed: %v", err)
    // Continue without metrics
}
```

**Rationale**:
- Resilience: Partial data better than no analysis
- User experience: Always get some result
- Debugging: Collect errors for later review

## Scalability

### Current Capacity

**Single Instance**:
- Throughput: ~10-20 analyses/minute
- Incident storage: ~100,000 incidents
- Similarity search: <100ms for 10k incidents
- Memory: ~500MB typical, ~2GB with caching

### Scaling Strategies

#### Horizontal Scaling

**Stateless Design**:
- HTTP server is stateless
- All state in database
- Multiple instances can run behind load balancer

**Deployment**:
```
       Load Balancer
            |
    ┌───────┼───────┐
    │       │       │
  Server  Server  Server
    │       │       │
    └───────┴───────┘
            │
       PostgreSQL
```

**Considerations**:
- Shared database (switch to PostgreSQL)
- Embedding cache (Redis)
- Rate limiting (centralized)

#### Vertical Scaling

**Resource Allocation**:
- CPU: Parallel enrichment stages
- Memory: Embedding cache, LLM responses
- Disk I/O: Database operations

**Optimization**:
```yaml
resources:
  limits:
    cpu: "2"
    memory: "4Gi"
  requests:
    cpu: "1"
    memory: "2Gi"
```

#### Caching Strategy

**LLM Response Cache**:
```
Alert Fingerprint → Cache Key
If cached → Return immediately
Else → Call LLM → Cache result
```

**Benefits**:
- Faster for duplicate alerts
- Reduced LLM costs
- Lower latency

**Implementation**:
```go
type LLMCache struct {
    cache map[string]*Response
    ttl   time.Duration
}

func (c *LLMCache) GetOrCompute(key string, compute func() (*Response, error)) (*Response, error) {
    if cached, ok := c.cache[key]; ok {
        return cached, nil
    }

    result, err := compute()
    if err == nil {
        c.cache[key] = result
    }
    return result, err
}
```

#### Database Optimization

**Indexes**:
```sql
CREATE INDEX idx_incidents_status ON incidents(status);
CREATE INDEX idx_incidents_severity ON incidents(severity);
CREATE INDEX idx_incidents_created_at ON incidents(created_at);
CREATE INDEX idx_incidents_fingerprint ON incidents(fingerprint);
```

**Partitioning** (PostgreSQL):
```sql
-- Partition by month
CREATE TABLE incidents_2024_01 PARTITION OF incidents
FOR VALUES FROM ('2024-01-01') TO ('2024-02-01');
```

**Archival**:
- Move resolved incidents >90 days to archive table
- Keep embeddings for similarity search
- Reduce active dataset size

### Monitoring & Alerting

**Key Metrics**:
- Request rate (requests/second)
- Response time (p50, p95, p99)
- Error rate
- LLM API latency
- Database query time
- Similarity search duration
- Active incidents count

**Health Checks**:
- `/health`: Server running
- `/readiness`: All dependencies ready
- `/metrics`: Prometheus metrics

## Security

### Authentication & Authorization

**API Key Authentication**:
```yaml
server:
  enable_auth: true
  auth_token: "${API_TOKEN}"
```

**Headers**:
- `X-API-Key: your-token`
- `Authorization: Bearer your-token`

**Future enhancements**:
- OAuth2/OIDC
- Role-based access control (RBAC)
- Per-user rate limits

### TLS/HTTPS

**Configuration**:
```yaml
server:
  enable_tls: true
  tls_cert_file: /path/to/cert.pem
  tls_key_file: /path/to/key.pem
```

**Certificate Management**:
- Use cert-manager in Kubernetes
- Let's Encrypt for automatic renewal
- Internal CA for private deployments

### Secrets Management

**Best Practices**:
1. Never commit secrets to git
2. Use environment variables
3. Use secret management systems:
   - Kubernetes Secrets
   - HashiCorp Vault
   - AWS Secrets Manager
   - Azure Key Vault

**Example**:
```yaml
llm:
  providers:
    - api_key: ${OPENAI_API_KEY}  # From environment
```

### Rate Limiting

**IP-based Rate Limiting**:
```yaml
server:
  enable_rate_limit: true
  rate_limit_per_minute: 60
```

**Implementation**:
- Simple in-memory counter per IP
- Resets every minute
- Returns 429 when exceeded

**Production alternative**:
- Redis-based rate limiting
- More sophisticated algorithms (token bucket)
- User-based limits (not just IP)

### Input Validation

**Alert Validation**:
- Required fields check
- Format validation
- Size limits (max 1MB alert)

**SQL Injection Prevention**:
- Parameterized queries
- No string concatenation

**XSS Prevention**:
- JSON encoding
- No HTML rendering of user input

### Network Security

**Kubernetes Network Policies**:
```yaml
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: incident-triage
spec:
  podSelector:
    matchLabels:
      app: incident-triage
  ingress:
  - from:
    - podSelector:
        matchLabels:
          app: alertmanager
    ports:
    - protocol: TCP
      port: 8080
```

**Egress Control**:
- Allow: LLM APIs, Prometheus, Loki
- Deny: All other external traffic

## Performance Characteristics

### Latency Breakdown

**Typical Alert Analysis** (with all enrichment):
```
Stage                    Time        Percentage
─────────────────────────────────────────────────
Validate Alert           5ms         0.2%
Enrich Metrics          150ms        5%
Enrich Logs             200ms        7%
Generate Embedding      300ms       10%
Find Similar            50ms         2%
LLM Root Cause        2,500ms       83%
Recommendations         10ms         0.3%
Auto-Tag                 5ms         0.2%
Save to Storage         30ms         1%
─────────────────────────────────────────────────
TOTAL                 3,250ms       100%
```

**Fast Mode** (no enrichment):
```
Validate + LLM + Save = ~2,535ms (~78% faster)
```

### Throughput

**Single Instance**:
- Synchronous: ~20 analyses/minute
- With queueing: ~60 analyses/minute
- Webhook batching: Up to 100 alerts/batch

**Bottlenecks**:
1. LLM API calls (sequential)
2. Database writes (sequential)
3. Embedding generation (sequential)

**Optimization**:
- Parallel LLM calls for batch processing
- Async database writes
- Embedding cache

## Deployment Architectures

### Development

```
Developer Laptop
  ├─ CLI tool (analyze, query)
  └─ Server (optional)
       ├─ SQLite (./data/incidents.db)
       └─ LLM: OpenAI API
```

### Single Server

```
Server (Docker)
  ├─ incident-triage-server
  ├─ SQLite
  ├─ Prometheus (scraping)
  └─ Loki (querying)

AlertManager → webhook → incident-triage
```

### Kubernetes (Production)

```
Kubernetes Cluster
  ├─ Deployment: incident-triage (3 replicas)
  │    ├─ ConfigMap (config.yaml)
  │    ├─ Secret (API keys)
  │    └─ PVC (SQLite data)
  │
  ├─ Service: incident-triage
  │    └─ LoadBalancer/Ingress
  │
  ├─ PostgreSQL (external)
  ├─ Prometheus
  ├─ Loki
  └─ AlertManager
```

### Multi-Region

```
Region A              Region B
   │                     │
   ├─ incident-triage    ├─ incident-triage
   ├─ PostgreSQL         ├─ PostgreSQL
   └─ Redis Cache        └─ Redis Cache
          │                     │
          └──────┬──────────────┘
                 │
         Global PostgreSQL
     (replication/clustering)
```

## Future Enhancements

### Phase 1 Improvements
- WebSocket for real-time updates
- GraphQL API
- Multi-tenancy support
- Custom workflow engines

### Phase 2 Improvements
- HNSW vector index for faster search
- Advanced LLM prompting (chain-of-thought)
- Auto-remediation triggers
- Feedback loop for learning

### Phase 3 Improvements
- ML model for severity prediction
- Anomaly detection integration
- Predictive incident prevention
- Advanced analytics dashboard

## References

- [Storage Layer](../internal/storage/README.md)
- [Similarity Search](../internal/similarity/README.md)
- [Triage Engine](../internal/triage/README.md)
- [LLM Integration](../internal/llm/README.md)
- [Server API](../internal/server/README.md)
- [CLI Tool](../internal/cli/README.md)
