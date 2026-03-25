# Phase 6: Core Triage Engine - COMPLETE ✅

## Summary

Phase 6 (Core Triage Engine) has been successfully implemented! The system can now orchestrate the complete incident analysis pipeline, from alert ingestion through LLM-powered root cause analysis to actionable recommendations.

## What Was Built

### 1. Engine (`internal/triage/engine.go`)

The main orchestrator that ties all components together.

**Key Features**:
- ✅ Complete triage orchestration with `Analyze()` method
- ✅ Batch processing with `AnalyzeBatch()`
- ✅ Incident retrieval and querying
- ✅ Incident updates (status, resolution)
- ✅ Similarity search integration
- ✅ Storage statistics
- ✅ Automatic deduplication by fingerprint
- ✅ Helper functions for ID generation and data extraction

**Core Workflow**:
```
Alert → Parse → Enrich → Embed → Find Similar → LLM Analysis → Report → Save
```

**Dependencies Integrated**:
- LLM Router (multi-provider support)
- Storage Layer (persistence)
- Similarity Search (vector search)
- Prometheus Client (metrics)
- Loki Client (logs)
- Alert Parser & Enricher
- Log Correlator

### 2. Pipeline (`internal/triage/pipeline.go`)

8-stage processing pipeline with optional/required stage support.

**Key Features**:
- ✅ Modular stage-based architecture
- ✅ Context cancellation support
- ✅ Optional vs required stage handling
- ✅ Parallel enrichment (metrics + logs)
- ✅ LLM integration with prompt templates
- ✅ Automatic tag extraction
- ✅ Error accumulation for optional stages

**Pipeline Stages**:

1. **ValidateAlertStage** (Required)
   - Normalizes alert fields
   - Validates required data
   - Generates fingerprint

2. **EnrichMetricsStage** (Optional)
   - Fetches Prometheus metrics
   - Configurable lookback window
   - Gracefully skips if Prometheus unavailable

3. **EnrichLogsStage** (Optional)
   - Queries Loki for correlated logs
   - Time-based correlation
   - Configurable entry limits

4. **GenerateEmbeddingStage** (Optional)
   - Creates incident text representation
   - Generates vector embedding via LLM
   - Required for similarity search

5. **FindSimilarStage** (Optional)
   - Searches for similar past incidents
   - Filters by status (e.g., resolved only)
   - Configurable similarity threshold

6. **AnalyzeRootCauseStage** (Required)
   - Builds comprehensive prompt
   - Calls LLM for root cause analysis
   - Parses structured JSON response
   - Extracts hypothesis, confidence, impact

7. **GenerateRecommendationsStage** (Optional)
   - Suggests actions from similar incidents
   - Adds severity-based recommendations
   - Prioritizes by relevance

8. **GenerateTagsStage** (Optional)
   - Extracts tags from alert
   - Adds component tags
   - Deduplicates and normalizes

**Pipeline Context**:
```go
type PipelineContext struct {
    Alert                *alert.Alert
    EnrichedAlert        *alert.EnrichedAlert
    Embedding            []float32
    SimilarIncidents     []SimilarIncident
    RootCauseHypothesis  string
    Confidence           float64
    Recommendations      []Recommendation
    AffectedComponents   []string
    ImpactAssessment     *ImpactAssessment
    Tags                 []string
    // ... metadata
}
```

### 3. Report (`internal/triage/report.go`)

Multi-format report generation and presentation.

**Key Features**:
- ✅ Multiple output formats (Text, Markdown, Slack)
- ✅ Human-readable terminal output
- ✅ Markdown for documentation
- ✅ Slack-formatted messages with emojis
- ✅ One-line summary generation
- ✅ Severity color coding
- ✅ Comprehensive data presentation

**Report Contents**:
- Alert summary (name, severity, service)
- Root cause hypothesis with confidence
- Impact assessment (severity, users, MTTR)
- Similar past incidents with resolutions
- Actionable recommendations
- Runbook suggestions
- Enrichment data summary (metrics, logs)
- Processing metadata (duration, LLM provider)
- Auto-generated tags

**Output Formats**:

```go
// Terminal output
fmt.Println(report.FormatText())

// Markdown for docs
fmt.Println(report.FormatMarkdown())

// Slack message
fmt.Println(report.FormatSlack())

// One-line summary
fmt.Println(report.GetSummary())
```

### 4. Tests (`internal/triage/engine_test.go`)

Comprehensive unit tests and benchmarks.

**Test Coverage**:
- ✅ Report ID generation (uniqueness)
- ✅ Incident ID generation (with/without alert ID)
- ✅ Title extraction (multiple fallbacks)
- ✅ Description extraction
- ✅ Log summary extraction (with limits)
- ✅ Tag deduplication (case-insensitive)
- ✅ Initial tag extraction
- ✅ Benchmark tests for performance

**Mock Implementations**:
- Mock storage for testing
- CRUD operations mocked
- Embedding storage mocked

### 5. Example (`test/triage_example.go`)

Complete end-to-end example demonstrating full pipeline.

**Demonstrates**:
- ✅ Configuration loading
- ✅ Component initialization (LLM, storage, similarity)
- ✅ Historical incident seeding
- ✅ Live triage analysis
- ✅ Multiple output formats
- ✅ Storage verification
- ✅ Statistics retrieval

**Example Output**:
```
═══════════════════════════════════════════════════════════════
              INCIDENT TRIAGE REPORT
═══════════════════════════════════════════════════════════════

ALERT SUMMARY
─────────────────────────────────────────────────────────────
Incident ID:    inc-alert-test-001
Alert Name:     HighAPIErrorRate
Severity:       CRITICAL
Service:        api
Description:    The API service is experiencing a 5.2% error rate...
Created:        2024-01-15T10:30:00Z

ROOT CAUSE ANALYSIS
─────────────────────────────────────────────────────────────
Hypothesis:     Database connection pool exhausted
Confidence:     85%
Components:     api, database

SIMILAR PAST INCIDENTS
─────────────────────────────────────────────────────────────
1. Database Connection Pool Exhausted (92% similar)
   Occurred: 2024-01-13 10:30
   Root Cause: Connection pool size too small
   Resolution: Increased pool from 10 to 50
   Resolution Time: 2h 15m
   ...
```

### 6. Documentation (`internal/triage/README.md`)

Comprehensive documentation covering all aspects.

**Sections**:
- Overview and architecture
- Component descriptions
- Usage examples
- Configuration guide
- LLM prompt templates
- Performance characteristics
- Error handling
- Extension points
- Best practices
- Troubleshooting guide

## File Summary

```
internal/triage/
├── engine.go              ✅ Main orchestrator (253 lines)
├── pipeline.go            ✅ 8-stage pipeline (527 lines)
├── report.go              ✅ Multi-format reports (425 lines)
├── engine_test.go         ✅ Unit tests (300 lines)
├── types.go               ✅ Data models (from Phase 1)
└── README.md              ✅ Comprehensive docs (650 lines)

test/
└── triage_example.go      ✅ End-to-end example (350 lines)
```

**Total**: ~2,505 lines of code + documentation

## Key Capabilities

### 1. Complete Triage Pipeline

```go
engine := triage.NewEngine(cfg, llmRouter, storage, searcher, promClient, lokiClient)

report, err := engine.Analyze(ctx, alert)
if err != nil {
    log.Fatal(err)
}

fmt.Println(report.FormatText())
```

### 2. Batch Processing

```go
alerts := []*alert.Alert{alert1, alert2, alert3}
reports, err := engine.AnalyzeBatch(ctx, alerts)

for _, report := range reports {
    fmt.Printf("Incident: %s\n", report.GetSummary())
}
```

### 3. Incident Management

```go
// Get incident
incident, err := engine.GetIncident(ctx, "inc-123")

// Update incident
incident.Status = "resolved"
incident.Resolution = "Fixed connection pool"
err = engine.UpdateIncident(ctx, incident)

// List incidents
incidents, err := engine.ListIncidents(ctx, opts)

// Search similar
results, err := engine.SearchSimilar(ctx, "database timeout", opts)
```

### 4. Multiple Output Formats

```go
// Terminal output
fmt.Println(report.FormatText())

// Markdown (for documentation)
markdown := report.FormatMarkdown()

// Slack (for notifications)
slack := report.FormatSlack()

// Summary (for logging)
summary := report.GetSummary()
```

## How It Works

### Complete Analysis Flow

1. **Alert Ingestion**
   - Receive alert from AlertManager, CLI, or API
   - Parse and validate alert structure
   - Generate fingerprint for deduplication

2. **Enrichment Phase** (Parallel)
   - Query Prometheus for relevant metrics
   - Query Loki for correlated logs
   - Build enriched context

3. **Embedding Generation**
   - Create text representation of incident
   - Generate vector embedding via LLM
   - Store embedding for future searches

4. **Similarity Search**
   - Search for similar past incidents
   - Filter by status (resolved) and severity
   - Rank by cosine similarity

5. **LLM Analysis**
   - Build comprehensive prompt with:
     - Alert details
     - Metrics and logs
     - Similar past incidents
   - Call LLM for root cause analysis
   - Parse structured JSON response

6. **Recommendation Generation**
   - Extract resolutions from similar incidents
   - Add severity-based recommendations
   - Prioritize by relevance

7. **Report Generation**
   - Compile all analysis results
   - Format for multiple outputs
   - Include metadata (processing time, LLM provider)

8. **Persistence**
   - Check for existing incident (fingerprint)
   - Save or update incident
   - Store embedding for similarity search

### LLM Prompt Structure

**Template Variables**:
```
Alert: {{ .Alert }}
Severity: {{ .Alert.Severity }}
Service: {{ .Alert.Service }}
Description: {{ .Alert.Description }}

Recent Logs ({{ len .Logs }} entries):
{{ range .Logs }}
- {{ .Line }}
{{ end }}

Similar Past Incidents:
{{ range .SimilarIncidents }}
- {{ .Title }} ({{ .Similarity }}% similar)
  Root Cause: {{ .RootCause }}
  Resolution: {{ .Resolution }}
{{ end }}
```

**Expected Response**:
```json
{
  "root_cause": "Database connection pool exhausted",
  "confidence": 0.85,
  "evidence": ["Connection timeout errors in logs", "Pool utilization at 100%"],
  "affected_components": ["api", "database"],
  "impact": {
    "severity": "critical",
    "affected_users": "All API users",
    "business_impact": "Service degradation",
    "estimated_mttr": "30 minutes"
  }
}
```

## Performance Characteristics

### Typical Processing Time

| Stage | Time | Notes |
|-------|------|-------|
| Validate | <10ms | Fast, in-memory |
| Enrich Metrics | 100-500ms | Prometheus query |
| Enrich Logs | 100-500ms | Loki query |
| Generate Embedding | 100-500ms | LLM API call |
| Find Similar | 10-100ms | Vector search |
| LLM Analysis | 2-5s | Main bottleneck |
| Recommendations | <10ms | Fast, in-memory |
| Tags | <10ms | Fast, in-memory |
| **Total** | **3-7s** | Typical end-to-end |

### Optimization Strategies

1. **Parallel Enrichment**: Metrics and logs fetched concurrently
2. **Optional Stages**: Disable unused features
3. **Caching**: Cache LLM responses for duplicate alerts
4. **Timeouts**: Configurable per-stage timeouts
5. **Batch Processing**: More efficient for multiple alerts

## Configuration

### Example `config.yaml`:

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

  # Similarity
  enable_similarity_search: true
  similar_incident_limit: 5

  # Auto-tagging
  enable_auto_tagging: true
```

### Environment Variables:

```bash
export TRIAGE_MAX_PROCESSING_TIME=60s
export TRIAGE_ENABLE_METRIC_ENRICHMENT=true
export TRIAGE_ENABLE_LOG_ENRICHMENT=true
export TRIAGE_SIMILAR_INCIDENT_LIMIT=5
```

## Integration Points

### With LLM Layer (Phase 2)

```go
// LLM router provides completions and embeddings
resp, err := llmRouter.Complete(ctx, req)
embeddings, err := llmRouter.Embed(ctx, texts)
```

### With Storage Layer (Phase 4)

```go
// Storage provides persistence
err := storage.SaveIncident(ctx, incident)
incident, err := storage.GetIncident(ctx, id)
incidents, err := storage.ListIncidents(ctx, opts)
```

### With Similarity Search (Phase 5)

```go
// Similarity search finds related incidents
similar, err := searcher.FindSimilarIncidents(ctx, incident, opts)
err := searcher.IndexIncident(ctx, incident)
```

### With Observability (Phase 3)

```go
// Prometheus provides metrics
metrics, err := promClient.QueryRange(ctx, query, start, end)

// Loki provides logs
logs, err := lokiClient.QueryRange(ctx, query, start, end, limit)
```

## Testing

### Run Unit Tests

```bash
cd ~/incident-triage-assistant
go test ./internal/triage/... -v
```

Tests cover:
- ✅ ID generation
- ✅ Title/description extraction
- ✅ Log summarization
- ✅ Tag deduplication
- ✅ Helper functions
- ✅ Benchmarks

### Run End-to-End Example

```bash
# With OpenAI LLM
export OPENAI_API_KEY="sk-your-key-here"
go run test/triage_example.go

# With observability stack (optional)
export PROMETHEUS_URL="http://localhost:9090"
export LOKI_URL="http://localhost:3100"
go run test/triage_example.go
```

This will:
1. Initialize all components
2. Seed 3 historical incidents
3. Analyze a new test alert
4. Display results in multiple formats
5. Verify storage persistence

## Common Use Cases

### 1. Analyze New Alert

```go
report, err := engine.Analyze(ctx, alert)
fmt.Println(report.FormatText())
```

### 2. Find Similar Incidents

```go
opts := similarity.SearchOptions{
    Limit:             5,
    MinimumSimilarity: 0.75,
    IncludeStatuses:   []string{"resolved"},
}
similar, err := engine.SearchSimilar(ctx, "database timeout", opts)
```

### 3. Update Incident After Resolution

```go
incident.Status = "resolved"
incident.Resolution = "Increased connection pool from 10 to 50"
incident.ResolvedAt = &now
err := engine.UpdateIncident(ctx, incident)
```

### 4. Generate Slack Notification

```go
report, err := engine.Analyze(ctx, alert)
slackMessage := report.FormatSlack()
// Send to Slack webhook
```

### 5. Batch Process Alerts

```go
reports, err := engine.AnalyzeBatch(ctx, alerts)
for _, report := range reports {
    if report.Alert.Severity() == "critical" {
        notifyOnCall(report)
    }
}
```

## Error Handling

### Pipeline Errors

```go
report, err := engine.Analyze(ctx, alert)
if err != nil {
    switch {
    case errors.Is(err, context.DeadlineExceeded):
        log.Println("Processing timeout")
    case errors.Is(err, llm.ErrProviderUnavailable):
        log.Println("All LLM providers unavailable")
    default:
        log.Printf("Triage failed: %v", err)
    }
}
```

### Partial Failures

```go
// Optional stages can fail without stopping pipeline
if len(report.EnrichedData.Metrics) == 0 {
    log.Println("Metric enrichment unavailable")
}

if len(report.SimilarIncidents) == 0 {
    log.Println("No similar incidents found")
}
```

## Completion Checklist

- [x] Engine orchestration implementation
- [x] 8-stage pipeline implementation
- [x] All stage implementations (validate, enrich, analyze, recommend, tag)
- [x] Multi-format report generation (Text, Markdown, Slack)
- [x] LLM prompt building (template + inline fallback)
- [x] Parallel enrichment (metrics + logs)
- [x] Deduplication by fingerprint
- [x] Incident CRUD operations
- [x] Similarity search integration
- [x] Unit tests
- [x] Benchmarks
- [x] End-to-end example
- [x] Comprehensive documentation

---

**Phase 6: COMPLETE** ✅

**Total Project Progress**: ~65% (Phases 1-6 of 10)

**Files Created**: 6 files (~2,505 LOC)

**Next**: Phase 7 - CLI Tool (analyze, query, export commands)

**Remaining to MVP**: Phases 7-8 (CLI + Server) + Phase 10 (Deployment)
