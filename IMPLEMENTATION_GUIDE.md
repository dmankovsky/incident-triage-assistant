# Implementation Guide: Completing the Incident Triage Assistant

This guide provides detailed instructions for completing each remaining phase of the project.

## Current State

✅ **Completed (Phases 1-3)**:
- Project structure and build system
- Configuration management
- Error handling
- LLM provider abstraction (OpenAI, Ollama, llama.cpp, Anthropic)
- Prometheus metrics client
- Loki log client
- Alert parsing and enrichment
- Log correlation
- Prompt templates

## Phase 4: Storage Layer (NEXT)

### Step 1: Define Storage Interface

File: `internal/storage/interface.go`

```go
package storage

import (
	"context"
	"time"

	"github.com/yourusername/incident-triage-assistant/internal/triage"
)

type Storage interface {
	// Incident operations
	SaveIncident(ctx context.Context, incident *triage.Incident) error
	GetIncident(ctx context.Context, id string) (*triage.Incident, error)
	UpdateIncident(ctx context.Context, incident *triage.Incident) error
	ListIncidents(ctx context.Context, opts ListOptions) ([]*triage.Incident, error)
	DeleteIncident(ctx context.Context, id string) error

	// Embedding operations
	SaveEmbedding(ctx context.Context, incidentID string, embedding []float32, model string) error
	GetEmbedding(ctx context.Context, incidentID string) ([]float32, error)

	// Similarity operations
	SaveSimilarIncidents(ctx context.Context, incidentID string, similar []triage.SimilarIncident) error
	SearchSimilar(ctx context.Context, embedding []float32, limit int, threshold float64) ([]triage.SimilarIncident, error)

	// Health and maintenance
	HealthCheck(ctx context.Context) error
	Close() error
}

type ListOptions struct {
	Status    string
	Severity  string
	Since     time.Time
	Limit     int
	Offset    int
}
```

### Step 2: Create Database Schema

File: `internal/storage/migrations/001_initial.sql`

```sql
-- Incidents table
CREATE TABLE IF NOT EXISTS incidents (
    id TEXT PRIMARY KEY,
    alert_id TEXT NOT NULL,
    fingerprint TEXT UNIQUE NOT NULL,
    title TEXT NOT NULL,
    description TEXT,
    severity TEXT NOT NULL,
    status TEXT NOT NULL,
    created_at TIMESTAMP NOT NULL,
    updated_at TIMESTAMP NOT NULL,
    resolved_at TIMESTAMP,
    alert_data TEXT,  -- JSON
    log_summary TEXT,
    metric_snapshot TEXT,  -- JSON
    root_cause_hypothesis TEXT,
    confidence REAL,
    tags TEXT,  -- JSON array
    assigned_to TEXT,
    runbook_url TEXT,
    resolution TEXT,
    postmortem_url TEXT
);

CREATE INDEX idx_incidents_fingerprint ON incidents(fingerprint);
CREATE INDEX idx_incidents_status ON incidents(status);
CREATE INDEX idx_incidents_severity ON incidents(severity);
CREATE INDEX idx_incidents_created_at ON incidents(created_at DESC);

-- Incident embeddings table
CREATE TABLE IF NOT EXISTS incident_embeddings (
    incident_id TEXT PRIMARY KEY,
    embedding BLOB NOT NULL,
    embedding_model TEXT NOT NULL,
    created_at TIMESTAMP NOT NULL,
    FOREIGN KEY (incident_id) REFERENCES incidents(id) ON DELETE CASCADE
);

-- Similar incidents table
CREATE TABLE IF NOT EXISTS similar_incidents (
    incident_id TEXT NOT NULL,
    similar_incident_id TEXT NOT NULL,
    similarity_score REAL NOT NULL,
    created_at TIMESTAMP NOT NULL,
    PRIMARY KEY (incident_id, similar_incident_id),
    FOREIGN KEY (incident_id) REFERENCES incidents(id) ON DELETE CASCADE,
    FOREIGN KEY (similar_incident_id) REFERENCES incidents(id) ON DELETE CASCADE
);

CREATE INDEX idx_similar_incidents_score ON similar_incidents(similarity_score DESC);
```

### Step 3: Implement SQLite Storage

File: `internal/storage/sqlite.go`

Key points:
- Use `database/sql` with `mattn/go-sqlite3` driver
- Serialize JSON fields (alert_data, metric_snapshot, tags)
- Store embeddings as BLOB (serialize float32 array)
- Implement connection pooling
- Add proper error handling

### Step 4: Create Migration Script

File: `scripts/migrate.sh`

```bash
#!/bin/bash
set -e

DB_PATH="${1:-./data/incidents.db}"
MIGRATIONS_DIR="./internal/storage/migrations"

echo "Running migrations on database: $DB_PATH"

# Create directory if it doesn't exist
mkdir -p "$(dirname "$DB_PATH")"

# Run each migration
for migration in "$MIGRATIONS_DIR"/*.sql; do
    echo "Applying migration: $(basename "$migration")"
    sqlite3 "$DB_PATH" < "$migration"
done

echo "Migrations complete!"
```

## Phase 5: Similarity Search

### Step 1: Implement Embedder

File: `internal/similarity/embedder.go`

```go
package similarity

import (
	"context"
	"fmt"

	"github.com/yourusername/incident-triage-assistant/internal/llm"
	"github.com/yourusername/incident-triage-assistant/internal/triage"
)

type Embedder struct {
	llmRouter *llm.Router
}

func NewEmbedder(router *llm.Router) *Embedder {
	return &Embedder{llmRouter: router}
}

func (e *Embedder) GenerateIncidentEmbedding(ctx context.Context, incident *triage.Incident) ([]float32, error) {
	// Build text representation of incident
	text := e.buildIncidentText(incident)

	// Generate embedding
	embeddings, err := e.llmRouter.Embed(ctx, []string{text})
	if err != nil {
		return nil, fmt.Errorf("failed to generate embedding: %w", err)
	}

	if len(embeddings) == 0 {
		return nil, fmt.Errorf("no embedding returned")
	}

	return embeddings[0], nil
}

func (e *Embedder) buildIncidentText(incident *triage.Incident) string {
	// Combine title, description, alert data into searchable text
	text := incident.Title + " " + incident.Description

	if incident.AlertData != nil {
		text += " " + incident.AlertData.Summary()
		text += " " + incident.AlertData.Description()
	}

	if incident.RootCauseHypothesis != "" {
		text += " " + incident.RootCauseHypothesis
	}

	return text
}
```

### Step 2: Implement Vector Index

Use either:
1. **Simple brute-force** (for < 10k incidents): Calculate cosine similarity for all embeddings
2. **HNSW index** (for > 10k incidents): Use `github.com/Bithack/go-hnsw` or similar

File: `internal/similarity/index.go`

Implement:
- `Add(id string, vector []float32) error`
- `Search(query []float32, k int) ([]Result, error)`
- `Remove(id string) error`

### Step 3: Implement Search

File: `internal/similarity/search.go`

Combine index + storage to find similar incidents with full metadata.

## Phase 6: Core Triage Engine

### File: `internal/triage/engine.go`

Key responsibilities:
1. Orchestrate the entire pipeline
2. Handle timeouts and cancellation
3. Aggregate results from all stages
4. Generate final report

Pipeline stages:
```go
func (e *Engine) Analyze(ctx context.Context, alert *alert.Alert) (*TriageReport, error) {
	// Stage 1: Parse and validate
	// Stage 2: Enrich with metrics and logs (parallel)
	// Stage 3: Generate embedding
	// Stage 4: Find similar incidents
	// Stage 5: LLM analysis
	// Stage 6: Generate report
	// Stage 7: Persist to storage
	return report, nil
}
```

### File: `internal/triage/pipeline.go`

Implement each pipeline stage as a separate function:
- `enrichWithMetrics()`
- `enrichWithLogs()`
- `generateEmbedding()`
- `findSimilarIncidents()`
- `analyzeRootCause()`

### File: `internal/triage/report.go`

Generate structured triage reports from analysis results.

## Phase 7: CLI Tool

### File: `cmd/cli/main.go`

```go
package main

import (
	"os"

	"github.com/spf13/cobra"
	"github.com/yourusername/incident-triage-assistant/internal/cli"
)

func main() {
	rootCmd := cli.NewRootCommand()
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}
```

### File: `internal/cli/commands.go`

Implement commands:
- `analyze` - Analyze an alert from file or stdin
- `query` - Query past incidents
- `export` - Export incidents
- `test-llm` - Test LLM connectivity
- `health` - Check system health

Example analyze command:
```bash
incident-triage-cli analyze --file alert.json
incident-triage-cli analyze --webhook < alertmanager_payload.json
```

## Phase 8: HTTP Server

### File: `cmd/server/main.go`

```go
package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/yourusername/incident-triage-assistant/internal/config"
	"github.com/yourusername/incident-triage-assistant/internal/server"
)

func main() {
	// Load config
	cfg, err := config.Load("")
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Create server
	srv, err := server.New(cfg)
	if err != nil {
		log.Fatalf("Failed to create server: %v", err)
	}

	// Start server
	go func() {
		if err := srv.Start(); err != nil {
			log.Fatalf("Server failed: %v", err)
		}
	}()

	// Wait for shutdown signal
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop

	// Graceful shutdown
	log.Println("Shutting down...")
	if err := srv.Shutdown(context.Background()); err != nil {
		log.Fatalf("Shutdown failed: %v", err)
	}
}
```

### File: `internal/server/routes.go`

Define routes:
```go
func (s *Server) setupRoutes() {
	s.router.HandleFunc("/api/v1/webhooks/alertmanager", s.handleAlertManagerWebhook).Methods("POST")
	s.router.HandleFunc("/api/v1/triage", s.handleTriage).Methods("POST")
	s.router.HandleFunc("/api/v1/incidents", s.handleListIncidents).Methods("GET")
	s.router.HandleFunc("/api/v1/incidents/{id}", s.handleGetIncident).Methods("GET")
	s.router.HandleFunc("/api/v1/incidents/{id}/similar", s.handleGetSimilar).Methods("GET")
	s.router.HandleFunc("/health", s.handleHealth).Methods("GET")
	s.router.Handle("/metrics", promhttp.Handler())
}
```

## Phase 9: Testing

Create test files for each component:

1. **Unit tests**: Test individual functions
2. **Integration tests**: Test component interactions
3. **E2E tests**: Test full workflows

Example:
```go
// internal/llm/openai_test.go
func TestOpenAIProvider_Complete(t *testing.T) {
	// Mock or skip if no API key
	if os.Getenv("OPENAI_API_KEY") == "" {
		t.Skip("OPENAI_API_KEY not set")
	}

	cfg := &config.LLMProvider{
		Name:   "openai",
		Type:   "openai",
		APIKey: os.Getenv("OPENAI_API_KEY"),
		Model:  "gpt-3.5-turbo",
	}

	provider, err := NewOpenAIProvider(cfg)
	require.NoError(t, err)

	req := CompletionRequest{
		Prompt:    "Say hello",
		MaxTokens: 10,
	}

	resp, err := provider.Complete(context.Background(), req)
	require.NoError(t, err)
	assert.NotEmpty(t, resp.Text)
}
```

## Phase 10: Deployment

### Docker

File: `deployments/docker/Dockerfile`

```dockerfile
FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=1 go build -o /bin/incident-triage-server ./cmd/server

FROM alpine:latest
RUN apk --no-cache add ca-certificates sqlite
COPY --from=builder /bin/incident-triage-server /bin/
COPY configs/config.yaml.example /etc/incident-triage/config.yaml
ENTRYPOINT ["/bin/incident-triage-server"]
```

### Docker Compose

File: `deployments/docker/docker-compose.yaml`

Include services:
- incident-triage-server
- prometheus
- loki
- grafana

### Kubernetes

Create manifests:
- `deployment.yaml` - Application deployment
- `service.yaml` - Service exposure
- `configmap.yaml` - Configuration
- `secret.yaml` - API keys (use sealed secrets in prod)

## Validation Checklist

Before considering each phase complete:

- [ ] Unit tests pass
- [ ] Integration tests pass
- [ ] Code is formatted (`make fmt`)
- [ ] No lint errors (`make lint`)
- [ ] Documentation updated
- [ ] Example added (if applicable)
- [ ] Error handling comprehensive
- [ ] Logging added for debugging
- [ ] Configuration validated

## Tips for Success

1. **Start with Phase 4 (Storage)** - Foundation for everything else
2. **Use mocks for testing** - Don't require real Prometheus/Loki/LLM for tests
3. **Implement incrementally** - Get one command working end-to-end
4. **Test with real data** - Use actual AlertManager webhooks
5. **Monitor performance** - Add metrics and profiling early
6. **Handle errors gracefully** - Network calls will fail
7. **Document as you go** - Don't wait until the end

## Common Issues

### SQLite CGO Errors
```bash
# Ensure CGO is enabled
export CGO_ENABLED=1
go build -tags "sqlite_omit_load_extension" ...
```

### LLM API Rate Limits
- Implement exponential backoff
- Add rate limiting to router
- Use cheaper models for embeddings

### Large Embeddings
- Consider dimensionality reduction
- Use quantization for storage
- Batch operations

## Resources

- [Go Project Layout](https://github.com/golang-standards/project-layout)
- [Cobra CLI Framework](https://github.com/spf13/cobra)
- [Gorilla Mux Router](https://github.com/gorilla/mux)
- [SQLite in Go](https://github.com/mattn/go-sqlite3)

---

Good luck! 🚀
