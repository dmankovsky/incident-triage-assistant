# Similarity Search Package

This package provides embedding generation and similarity search capabilities for the Incident Triage Assistant.

## Overview

The similarity search system finds related past incidents using vector embeddings and cosine similarity. This helps identify patterns and learn from previous resolutions.

## Architecture

```
Searcher (high-level API)
    ├─ Embedder (generates embeddings via LLM)
    ├─ Index (vector similarity search)
    └─ Storage (persistence)
```

## Components

### 1. Embedder (`embedder.go`)

Generates vector embeddings from incidents using LLM providers.

**Capabilities**:
- Convert incidents to text representations
- Generate embeddings via LLM router
- Support batch embedding generation
- Query embedding generation

**Usage**:
```go
embedder := similarity.NewEmbedder(llmRouter, "text-embedding-ada-002")

// Generate embedding for an incident
embedding, err := embedder.GenerateIncidentEmbedding(ctx, incident)

// Generate embeddings in batch (more efficient)
embeddings, err := embedder.GenerateBatchEmbeddings(ctx, incidents)

// Generate embedding for a search query
queryEmbedding, err := embedder.GenerateQueryEmbedding(ctx, "database timeout")
```

### 2. Index (`index.go`)

Provides vector similarity search functionality.

**Capabilities**:
- Cosine similarity calculation
- Vector indexing and search
- Integration with storage layer
- Distance metrics (Euclidean, dot product)

**Usage**:
```go
index := similarity.NewIndex(storage)

// Add incident to index
err := index.Add(ctx, incidentID, embedding, "text-embedding-ada-002")

// Search for similar vectors
results, err := index.Search(ctx, queryEmbedding, 5, 0.7)

// Remove from index
err := index.Remove(ctx, incidentID)
```

### 3. Searcher (`search.go`)

High-level API that combines embedding generation and similarity search.

**Capabilities**:
- Find similar incidents
- Search by text query
- Index new incidents
- Batch indexing
- Filter by status, severity

**Usage**:
```go
searcher := similarity.NewSearcher(embedder, index, storage)

// Find similar incidents
opts := similarity.SearchOptions{
    Limit:             5,
    MinimumSimilarity: 0.7,
    IncludeStatuses:   []string{"resolved"},
}

similar, err := searcher.FindSimilarIncidents(ctx, currentIncident, opts)

// Search by query
results, err := searcher.FindSimilarByQuery(ctx, "high error rate", opts)

// Index a new incident
err := searcher.IndexIncident(ctx, incident)

// Batch index multiple incidents
err := searcher.IndexBatch(ctx, incidents)
```

## How It Works

### 1. Text Representation

Incidents are converted to text by combining:
- Title (highest weight)
- Description
- Alert summary and description
- Service/component information
- Severity level
- Root cause hypothesis
- Log summary
- Tags

Example:
```
"High API Error Rate. API service experiencing 5% error rate.
Service: api. Severity: critical. Root cause: Database connection pool exhausted.
Tags: database, performance, api"
```

### 2. Embedding Generation

Text is sent to LLM provider to generate vector embedding:
- OpenAI ada-002: 1536 dimensions
- OpenAI text-embedding-3-small: 1536 dimensions
- OpenAI text-embedding-3-large: 3072 dimensions

### 3. Similarity Search

Uses **cosine similarity** to find related incidents:

```
similarity = dot(A, B) / (norm(A) * norm(B))
```

- Score of 1.0 = identical
- Score of 0.9+ = very similar
- Score of 0.7-0.9 = somewhat similar
- Score < 0.7 = not very similar

### 4. Ranking and Filtering

Results are:
1. Filtered by minimum similarity threshold
2. Filtered by status (e.g., only resolved incidents)
3. Sorted by similarity score (highest first)
4. Limited to top N results

## Similarity Thresholds

Recommended thresholds based on use case:

- **0.9+**: Nearly identical incidents (same root cause)
- **0.8-0.9**: Very similar (same category of issue)
- **0.7-0.8**: Moderately similar (related incidents)
- **0.6-0.7**: Loosely similar (may be relevant)
- **< 0.6**: Not similar enough

## Search Options

### SearchOptions Fields

```go
type SearchOptions struct {
    Limit             int      // Max results (default: 5)
    MinimumSimilarity float64  // Threshold (default: 0.7)
    IncludeStatuses   []string // Only these statuses
    ExcludeStatuses   []string // Exclude these statuses
    Severity          string   // Filter by severity
}
```

### Common Patterns

```go
// Find resolved incidents only (learn from past)
opts := SearchOptions{
    Limit:             5,
    MinimumSimilarity: 0.7,
    IncludeStatuses:   []string{"resolved"},
}

// Find all similar incidents (including active)
opts := SearchOptions{
    Limit:             10,
    MinimumSimilarity: 0.8,
}

// Find critical incidents only
opts := SearchOptions{
    Limit:             5,
    MinimumSimilarity: 0.7,
    Severity:          "critical",
}
```

## Performance

### Embedding Generation

- **Single embedding**: ~100-500ms (depends on LLM provider)
- **Batch embeddings**: More efficient, ~50ms per embedding
- **Recommendation**: Use batch generation when indexing multiple incidents

### Similarity Search

Current implementation uses **brute-force cosine similarity**:
- **< 1,000 incidents**: Instant (< 10ms)
- **1,000-10,000 incidents**: Fast (< 100ms)
- **10,000+ incidents**: Consider HNSW index

For large datasets, future optimization options:
- HNSW (Hierarchical Navigable Small World) index
- External vector database (Qdrant, Milvus, Pinecone)
- Approximate nearest neighbors (ANN)

### Optimization Tips

1. **Batch operations**: Index multiple incidents at once
2. **Cache embeddings**: Reuse embeddings when possible
3. **Lazy indexing**: Index incidents asynchronously
4. **Filter before search**: Reduce search space with filters
5. **Limit results**: Don't retrieve more than needed

## Example: Complete Workflow

```go
package main

import (
    "context"
    "fmt"
    "log"

    "github.com/yourusername/incident-triage-assistant/internal/config"
    "github.com/yourusername/incident-triage-assistant/internal/llm"
    "github.com/yourusername/incident-triage-assistant/internal/similarity"
    "github.com/yourusername/incident-triage-assistant/internal/storage"
    "github.com/yourusername/incident-triage-assistant/internal/triage"
)

func main() {
    ctx := context.Background()

    // Initialize components
    cfg, _ := config.Load("")
    llmRouter, _ := llm.NewRouter(&cfg.LLM)
    store, _ := storage.NewSQLiteStorage("./data/incidents.db")
    defer store.Close()

    // Create similarity components
    embedder := similarity.NewEmbedder(llmRouter, "text-embedding-ada-002")
    index := similarity.NewIndex(store)
    searcher := similarity.NewSearcher(embedder, index, store)

    // Index a new incident
    incident := &triage.Incident{
        ID:          "inc-123",
        Title:       "High API Error Rate",
        Description: "API experiencing 5% error rate",
        Severity:    "critical",
        Status:      "active",
    }

    err := searcher.IndexIncident(ctx, incident)
    if err != nil {
        log.Fatal(err)
    }

    // Find similar incidents
    opts := similarity.DefaultSearchOptions()
    similar, err := searcher.FindSimilarIncidents(ctx, incident, opts)
    if err != nil {
        log.Fatal(err)
    }

    // Display results
    fmt.Printf("Found %d similar incidents:\n", len(similar))
    for _, sim := range similar {
        fmt.Printf("  - %s (%.2f): %s\n",
            sim.IncidentID,
            sim.Similarity,
            sim.Title)

        if sim.RootCause != "" {
            fmt.Printf("    Root cause: %s\n", sim.RootCause)
        }
        if sim.Resolution != "" {
            fmt.Printf("    Resolution: %s\n", sim.Resolution)
        }
    }
}
```

## Integration with Triage Engine

The triage engine (Phase 6) will use similarity search to:

1. **Find similar past incidents** during analysis
2. **Learn from resolutions** of similar incidents
3. **Suggest remediation steps** based on past fixes
4. **Estimate resolution time** based on similar incidents

```go
// In triage engine
similar, err := searcher.FindSimilarIncidents(ctx, currentIncident, opts)
if len(similar) > 0 {
    // Use similar incidents to enhance analysis
    // - Include in LLM prompt for better root cause
    // - Suggest resolutions from similar incidents
    // - Estimate MTTR based on past incidents
}
```

## Error Handling

```go
embedding, err := embedder.GenerateIncidentEmbedding(ctx, incident)
if err != nil {
    // Handle errors:
    // - LLM provider unavailable
    // - Rate limiting
    // - Invalid input
    log.Printf("Failed to generate embedding: %v", err)
    // Fall back to triage without similarity search
}
```

## Testing

### Unit Tests

```go
func TestEmbedder_GenerateIncidentEmbedding(t *testing.T) {
    // Create mock LLM router
    // Generate embedding
    // Verify dimensions and values
}

func TestIndex_Search(t *testing.T) {
    // Create test index
    // Add test vectors
    // Search and verify results
}

func TestSearcher_FindSimilarIncidents(t *testing.T) {
    // Create test searcher
    // Index test incidents
    // Search and verify filtering
}
```

### Integration Tests

```go
func TestSimilaritySearchIntegration(t *testing.T) {
    // Set up real storage
    // Set up real LLM (or mock)
    // Create full searcher
    // Index incidents
    // Verify similarity search works end-to-end
}
```

## Troubleshooting

### No results returned

**Causes**:
- Similarity threshold too high
- No incidents indexed yet
- All incidents filtered out by status

**Solutions**:
- Lower `MinimumSimilarity` to 0.6 or 0.5
- Verify incidents are indexed with embeddings
- Check `IncludeStatuses` and `ExcludeStatuses`

### Slow search

**Causes**:
- Large number of indexed incidents (> 10k)
- Embeddings not cached

**Solutions**:
- Implement HNSW index for large datasets
- Use filters to reduce search space
- Consider external vector database

### Embedding generation fails

**Causes**:
- LLM provider unavailable
- API key invalid
- Rate limiting

**Solutions**:
- Check LLM provider health
- Verify API credentials
- Implement retry logic
- Use fallback provider chain

## References

- [Cosine Similarity](https://en.wikipedia.org/wiki/Cosine_similarity)
- [OpenAI Embeddings](https://platform.openai.com/docs/guides/embeddings)
- [Vector Similarity Search](https://www.pinecone.io/learn/vector-similarity/)
- [HNSW Algorithm](https://arxiv.org/abs/1603.09320)
