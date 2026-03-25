# Triage Package

The core orchestration engine that ties together all components to perform intelligent incident analysis.

## Overview

The triage package implements an 8-stage processing pipeline that:
1. Validates and normalizes alerts
2. Enriches with metrics from Prometheus
3. Enriches with logs from Loki
4. Generates vector embeddings
5. Finds similar past incidents
6. Performs LLM-powered root cause analysis
7. Generates actionable recommendations
8. Auto-tags incidents for categorization

## Architecture

```
┌─────────────┐
│   Alert     │
└──────┬──────┘
       │
       v
┌─────────────────────────────────────────────────────┐
│              Triage Engine                          │
│  ┌───────────────────────────────────────────────┐  │
│  │           Processing Pipeline                 │  │
│  │                                               │  │
│  │  1. Validate Alert                            │  │
│  │  2. Enrich with Metrics (Prometheus)          │  │
│  │  3. Enrich with Logs (Loki)                   │  │
│  │  4. Generate Embedding (LLM)                  │  │
│  │  5. Find Similar Incidents (Vector Search)    │  │
│  │  6. Analyze Root Cause (LLM)                  │  │
│  │  7. Generate Recommendations                  │  │
│  │  8. Auto-Tag Incident                         │  │
│  └───────────────────────────────────────────────┘  │
└─────────────────────────────────────────────────────┘
       │
       v
┌──────────────┐
│ Triage Report│
└──────────────┘
```

## Components

### Engine (`engine.go`)

The main orchestrator that initializes and manages the triage process.

**Key Methods**:
- `Analyze(ctx, alert)` - Perform complete triage on a single alert
- `AnalyzeBatch(ctx, alerts)` - Process multiple alerts efficiently
- `GetIncident(ctx, id)` - Retrieve stored incident
- `ListIncidents(ctx, opts)` - Query incidents with filtering
- `UpdateIncident(ctx, incident)` - Update incident details
- `SearchSimilar(ctx, query, opts)` - Find similar incidents
- `GetStats(ctx)` - Retrieve storage statistics

**Dependencies**:
- LLM Router (multi-provider LLM access)
- Storage (incident persistence)
- Similarity Searcher (vector search)
- Prometheus Client (metrics)
- Loki Client (logs)
- Alert Parser
- Alert Enricher
- Log Correlator

### Pipeline (`pipeline.go`)

Implements the 8-stage processing pipeline with support for optional stages.

**Pipeline Stages**:

1. **ValidateAlertStage** (Required)
   - Normalizes alert fields
   - Validates required data
   - Generates fingerprint for deduplication

2. **EnrichMetricsStage** (Optional)
   - Queries Prometheus for relevant metrics
   - Fetches time series around alert time
   - Configurable lookback window

3. **EnrichLogsStage** (Optional)
   - Queries Loki for correlated logs
   - Filters by service, severity, time range
   - Limits to most relevant entries

4. **GenerateEmbeddingStage** (Optional)
   - Creates text representation of incident
   - Generates vector embedding via LLM
   - Required for similarity search

5. **FindSimilarStage** (Optional)
   - Searches for similar past incidents
   - Uses cosine similarity on embeddings
   - Filters by status (e.g., only resolved)

6. **AnalyzeRootCauseStage** (Required)
   - Sends context to LLM for analysis
   - Parses structured JSON response
   - Extracts root cause hypothesis and confidence

7. **GenerateRecommendationsStage** (Optional)
   - Suggests actions based on similar incidents
   - Adds severity-based recommendations
   - Prioritizes by relevance

8. **GenerateTagsStage** (Optional)
   - Extracts tags from alert labels
   - Adds component tags
   - Deduplicates and normalizes

**Stage Interface**:
```go
type PipelineStage interface {
    Name() string
    Execute(ctx context.Context, pctx *PipelineContext) error
    IsOptional() bool
}
```

**Error Handling**:
- Optional stages: Log error and continue
- Required stages: Fail pipeline immediately
- Context cancellation: Graceful shutdown

### Report (`report.go`)

Formats and presents triage results in multiple output formats.

**Output Formats**:
- `FormatText()` - Human-readable terminal output
- `FormatMarkdown()` - Markdown for documentation
- `FormatSlack()` - Formatted for Slack messages
- `GetSummary()` - One-line summary

**Report Contents**:
- Alert summary (name, severity, service)
- Root cause hypothesis with confidence
- Impact assessment
- Similar past incidents with resolutions
- Actionable recommendations
- Runbook suggestions
- Enrichment data summary
- Processing metadata

## Usage

### Basic Usage

```go
import (
    "context"
    "github.com/yourusername/incident-triage-assistant/internal/triage"
    "github.com/yourusername/incident-triage-assistant/internal/alert"
)

// Create engine
engine := triage.NewEngine(
    cfg,
    llmRouter,
    storage,
    similaritySearch,
    prometheusClient,
    lokiClient,
)

// Analyze alert
ctx := context.Background()
report, err := engine.Analyze(ctx, alertData)
if err != nil {
    log.Fatal(err)
}

// Display results
fmt.Println(report.FormatText())
```

### Batch Analysis

```go
alerts := []*alert.Alert{alert1, alert2, alert3}
reports, err := engine.AnalyzeBatch(ctx, alerts)
if err != nil {
    log.Printf("Some alerts failed: %v", err)
}

for _, report := range reports {
    fmt.Printf("Incident %s: %s\n", report.IncidentID, report.GetSummary())
}
```

### Query Past Incidents

```go
// Get incident by ID
incident, err := engine.GetIncident(ctx, "inc-123")

// List recent incidents
opts := storage.ListOptions{
    Limit:  10,
    Status: "active",
    SortBy: "created_at",
    SortOrder: "desc",
}
incidents, err := engine.ListIncidents(ctx, opts)

// Search by text
results, err := engine.SearchSimilar(ctx, "database timeout", searchOpts)
```

### Update Incident Status

```go
incident.Status = "resolved"
incident.Resolution = "Increased connection pool size"
incident.ResolvedAt = &now

err := engine.UpdateIncident(ctx, incident)
```

## Pipeline Context

The `PipelineContext` holds state as it flows through the pipeline:

```go
type PipelineContext struct {
    // Input
    Alert *alert.Alert

    // Stage outputs
    EnrichedAlert        *alert.EnrichedAlert
    Embedding            []float32
    SimilarIncidents     []SimilarIncident
    RootCauseHypothesis  string
    Confidence           float64
    Recommendations      []Recommendation
    AffectedComponents   []string
    ImpactAssessment     *ImpactAssessment
    RunbookSuggestions   []RunbookSuggestion
    Summary              string
    Tags                 []string

    // Metadata
    LLMProvider      string
    EmbeddingModel   string
    Errors           []error
    Metadata         map[string]interface{}
    StartTime        time.Time
}
```

## Configuration

### In `config.yaml`:

```yaml
triage:
  # Processing
  max_processing_time: 60s

  # Enrichment
  enable_metric_enrichment: true
  enable_log_enrichment: true
  metric_lookback: 15m
  log_lookback: 15m
  max_log_entries: 100

  # Similarity Search
  enable_similarity_search: true
  similar_incident_limit: 5

  # Auto-tagging
  enable_auto_tagging: true
```

### Via Environment Variables:

```bash
export TRIAGE_MAX_PROCESSING_TIME=60s
export TRIAGE_ENABLE_METRIC_ENRICHMENT=true
export TRIAGE_METRIC_LOOKBACK=15m
export TRIAGE_SIMILAR_INCIDENT_LIMIT=5
```

## LLM Prompts

### Root Cause Analysis Prompt

The engine uses a template-based prompt system. Template file: `internal/llm/prompts/root_cause.tmpl`

**Template Variables**:
- `Alert` - Alert object with labels and annotations
- `Metrics` - Time series data from Prometheus
- `Logs` - Log entries from Loki
- `SimilarIncidents` - Past incidents with resolutions

**Expected Response Format**:
```json
{
  "root_cause": "Database connection pool exhausted",
  "confidence": 0.85,
  "evidence": [
    "Error logs show connection timeout errors",
    "Metrics show 100% pool utilization"
  ],
  "affected_components": ["api", "database"],
  "impact": {
    "severity": "critical",
    "affected_users": "All API users",
    "business_impact": "Service degradation",
    "estimated_mttr": "30 minutes"
  }
}
```

### Fallback Inline Prompt

If template file is not found, the engine uses a built-in inline prompt.

## Performance

### Typical Processing Time

| Stage | Time | Can Parallelize |
|-------|------|-----------------|
| Validate | <10ms | No |
| Enrich Metrics | 100-500ms | Yes |
| Enrich Logs | 100-500ms | Yes |
| Generate Embedding | 100-500ms | No |
| Find Similar | 10-100ms | No |
| LLM Analysis | 2-5s | No |
| Recommendations | <10ms | No |
| Tags | <10ms | No |
| **Total** | **3-7s** | |

### Optimization Strategies

1. **Parallel Enrichment**: Metrics and logs fetched concurrently
2. **Caching**: Cache LLM responses for identical alerts
3. **Timeouts**: Configurable per-stage timeouts
4. **Optional Stages**: Disable unused enrichment
5. **Batch Processing**: Use `AnalyzeBatch()` for multiple alerts

## Error Handling

### Pipeline Errors

```go
report, err := engine.Analyze(ctx, alert)
if err != nil {
    switch {
    case errors.Is(err, context.DeadlineExceeded):
        // Processing timeout
    case errors.Is(err, llm.ErrProviderUnavailable):
        // All LLM providers failed
    case errors.Is(err, storage.ErrNotFound):
        // Storage issue
    default:
        // Other error
    }
}
```

### Partial Failures

Optional stages can fail without stopping the pipeline:

```go
// Check for partial failures
if len(report.EnrichedData.Metrics) == 0 {
    log.Println("Warning: Metric enrichment failed")
}

// Check pipeline errors
pctx := report.Metadata["pipeline_context"].(*PipelineContext)
if len(pctx.Errors) > 0 {
    for _, err := range pctx.Errors {
        log.Printf("Non-fatal error: %v\n", err)
    }
}
```

## Storage Integration

### Incident Deduplication

The engine checks for existing incidents by fingerprint:

```go
// If fingerprint exists, update instead of create
existing, err := storage.GetIncidentByFingerprint(ctx, alert.Fingerprint)
if err == nil {
    // Update existing incident
    incident.ID = existing.ID
    incident.CreatedAt = existing.CreatedAt
    return storage.UpdateIncident(ctx, incident)
}

// Create new incident
return storage.SaveIncident(ctx, incident)
```

### Embedding Storage

Embeddings are automatically stored for similarity search:

```go
// Embedding saved during pipeline
embedding := generateEmbedding(incident)
storage.SaveEmbedding(ctx, incident.ID, embedding, model)

// Retrieved during similarity search
results := storage.SearchSimilar(ctx, queryEmbedding, limit, threshold)
```

## Testing

### Run Tests

```bash
# All tests
go test ./internal/triage/... -v

# With coverage
go test ./internal/triage/... -cover

# Benchmarks
go test ./internal/triage/... -bench=. -benchmem
```

### Run Example

```bash
# With LLM (requires API key)
export OPENAI_API_KEY="sk-..."
go run test/triage_example.go

# With observability (optional)
export PROMETHEUS_URL="http://localhost:9090"
export LOKI_URL="http://localhost:3100"
go run test/triage_example.go
```

## Extension Points

### Custom Pipeline Stages

Add custom stages to the pipeline:

```go
type CustomAnalysisStage struct {
    engine *Engine
}

func (s *CustomAnalysisStage) Name() string     { return "CustomAnalysis" }
func (s *CustomAnalysisStage) IsOptional() bool { return true }

func (s *CustomAnalysisStage) Execute(ctx context.Context, pctx *PipelineContext) error {
    // Your custom logic
    return nil
}

// Add to pipeline
pipeline.stages = append(pipeline.stages, &CustomAnalysisStage{engine: engine})
```

### Custom Recommendation Logic

Override recommendation generation:

```go
func customRecommendations(pctx *PipelineContext) []Recommendation {
    // Your custom logic
    return recommendations
}
```

### Custom Output Formats

Add new report formats:

```go
func (r *TriageReport) FormatJSON() string {
    data, _ := json.MarshalIndent(r, "", "  ")
    return string(data)
}

func (r *TriageReport) FormatHTML() string {
    // Your HTML template
    return html
}
```

## Best Practices

1. **Always use context with timeout**:
   ```go
   ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
   defer cancel()
   ```

2. **Handle partial failures gracefully**:
   ```go
   if report.Confidence < 0.5 {
       log.Println("Low confidence, manual review recommended")
   }
   ```

3. **Index historical incidents**:
   ```go
   // After resolving, update incident
   incident.Status = "resolved"
   incident.Resolution = "Fixed by restarting service"
   engine.UpdateIncident(ctx, incident)
   ```

4. **Monitor processing time**:
   ```go
   if report.ProcessingDuration > 10*time.Second {
       log.Printf("Slow analysis: %v", report.ProcessingDuration)
   }
   ```

5. **Use batch processing for efficiency**:
   ```go
   reports, err := engine.AnalyzeBatch(ctx, alerts)
   ```

## Troubleshooting

### LLM Analysis Fails

**Symptom**: `ErrProviderUnavailable`

**Solutions**:
- Check API keys in config
- Verify network connectivity
- Check LLM provider fallback chain
- Review rate limits

### Similarity Search Returns No Results

**Symptom**: Empty `SimilarIncidents` array

**Possible Causes**:
- No historical incidents indexed
- Threshold too high (lower `minimum_similarity`)
- Embedding model mismatch
- Status filter too restrictive

### Processing Timeout

**Symptom**: `context.DeadlineExceeded`

**Solutions**:
- Increase `max_processing_time`
- Disable slow enrichment stages
- Reduce `max_log_entries`
- Use faster LLM model

### Low Confidence Scores

**Symptom**: `Confidence < 0.5`

**Possible Causes**:
- Insufficient context (no logs/metrics)
- Novel incident (no similar past incidents)
- Ambiguous alert description
- LLM model limitations

**Solutions**:
- Enable metric/log enrichment
- Improve alert descriptions
- Use more powerful LLM model
- Build up historical incident database

## See Also

- [Similarity Search README](../similarity/README.md)
- [LLM Integration Guide](../llm/README.md)
- [Storage Layer README](../storage/README.md)
- [Phase 6 Completion Doc](../../PHASE_6_COMPLETE.md)
