# Storage Package

This package provides data persistence for the Incident Triage Assistant.

## Overview

The storage layer handles:
- **Incident Storage**: CRUD operations for incidents
- **Embedding Storage**: Vector embeddings for similarity search
- **Similarity Tracking**: Relationships between similar incidents
- **Statistics**: Aggregate data about incidents

## Architecture

```
Storage Interface
    ↓
SQLiteStorage (implementation)
    ↓
SQLite Database
```

## Database Schema

### Tables

#### `incidents`
Stores incident records with all metadata.

**Key Columns**:
- `id` - Unique incident ID
- `fingerprint` - Stable fingerprint for deduplication
- `alert_id` - Original alert ID
- `title`, `description` - Basic info
- `severity` - critical, high, medium, low
- `status` - active, resolved, acknowledged
- `alert_data` - JSON serialized alert
- `metric_snapshot` - JSON serialized metrics
- `root_cause_hypothesis` - LLM-generated hypothesis
- `confidence` - Confidence score (0.0-1.0)
- `tags` - JSON array of tags

#### `incident_embeddings`
Stores vector embeddings for similarity search.

**Key Columns**:
- `incident_id` - Foreign key to incidents
- `embedding` - BLOB of float32 values
- `embedding_model` - Model used (e.g., "text-embedding-ada-002")
- `embedding_dim` - Dimension of embedding

#### `similar_incidents`
Tracks similarity relationships between incidents.

**Key Columns**:
- `incident_id` - Source incident
- `similar_incident_id` - Similar incident
- `similarity_score` - Cosine similarity (0.0-1.0)

## Usage

### Initialize Storage

```go
import "github.com/yourusername/incident-triage-assistant/internal/storage"

// Create SQLite storage
store, err := storage.NewSQLiteStorage("./data/incidents.db")
if err != nil {
    log.Fatal(err)
}
defer store.Close()
```

### Save an Incident

```go
incident := &triage.Incident{
    ID:          "inc-123",
    AlertID:     "alert-456",
    Fingerprint: "fp-abc123",
    Title:       "High Error Rate",
    Description: "API experiencing high error rate",
    Severity:    "critical",
    Status:      "active",
    CreatedAt:   time.Now(),
    UpdatedAt:   time.Now(),
    Confidence:  0.85,
}

err := store.SaveIncident(context.Background(), incident)
```

### Retrieve an Incident

```go
// By ID
incident, err := store.GetIncident(ctx, "inc-123")

// By fingerprint (finds latest with that fingerprint)
incident, err := store.GetIncidentByFingerprint(ctx, "fp-abc123")
```

### List Incidents with Filtering

```go
incidents, err := store.ListIncidents(ctx, storage.ListOptions{
    Status:    "active",
    Severity:  "critical",
    Since:     time.Now().Add(-24 * time.Hour),
    Limit:     10,
    SortBy:    "created_at",
    SortOrder: "DESC",
})
```

### Save and Search Embeddings

```go
// Save embedding
embedding := []float32{0.1, 0.2, 0.3, ...} // 1536 dimensions for OpenAI
err := store.SaveEmbedding(ctx, "inc-123", embedding, "text-embedding-ada-002")

// Search for similar incidents
results, err := store.SearchSimilar(ctx, queryEmbedding, 5, 0.7)
for _, result := range results {
    fmt.Printf("Similar incident: %s (%.2f)\n",
        result.Incident.Title, result.Similarity)
}
```

### Track Similar Incidents

```go
similar := []triage.SimilarIncident{
    {
        IncidentID:  "inc-456",
        Similarity:  0.92,
        Title:       "Similar error",
        RootCause:   "Database timeout",
        Resolution:  "Increased timeout",
    },
}

err := store.SaveSimilarIncidents(ctx, "inc-123", similar)
```

### Get Statistics

```go
stats, err := store.GetStats(ctx)
fmt.Printf("Total incidents: %d\n", stats.TotalIncidents)
fmt.Printf("Active: %d, Resolved: %d\n", stats.ActiveIncidents, stats.ResolvedIncidents)
fmt.Printf("Critical: %d\n", stats.IncidentsBySeverity["critical"])
```

## Migration

Run migrations using the migration script:

```bash
./scripts/migrate.sh ./data/incidents.db
```

Or programmatically:

```go
// Migrations are applied automatically when creating tables
// Schema version is tracked in schema_migrations table
```

## Performance

### Indexes

The schema includes indexes on:
- `fingerprint` - Fast deduplication lookups
- `status` - Filter by status
- `severity` - Filter by severity
- `created_at`, `updated_at` - Time-based queries

### Connection Pool

SQLite storage is configured with:
- Max 10 open connections
- 5 idle connections
- WAL mode for better concurrency
- Foreign key enforcement

### Optimization Tips

1. **Use WAL mode**: Already enabled by default
2. **Batch operations**: Use transactions for multiple inserts
3. **Limit results**: Always use LIMIT when listing
4. **Index usage**: Filter by indexed columns (status, severity, fingerprint)

## Similarity Search

The current implementation uses **brute-force cosine similarity**:

```go
similarity = dot(a, b) / (norm(a) * norm(b))
```

This works well for:
- Small datasets (< 10,000 incidents)
- Exact similarity results

For larger datasets, consider:
- HNSW index (Phase 5)
- External vector database (Qdrant, Milvus)
- Approximate nearest neighbors

## Error Handling

All storage operations return errors from `pkg/errors`:

```go
incident, err := store.GetIncident(ctx, "inc-123")
if err == pkgerrors.ErrNotFound {
    // Handle not found
} else if err != nil {
    // Handle other errors
}
```

## Testing

Example test:

```go
func TestSaveAndGetIncident(t *testing.T) {
    // Create in-memory database
    store, _ := storage.NewSQLiteStorage(":memory:")
    defer store.Close()

    // Run migrations
    // ... apply schema ...

    // Test save
    incident := &triage.Incident{
        ID: "test-1",
        // ... other fields
    }

    err := store.SaveIncident(context.Background(), incident)
    assert.NoError(t, err)

    // Test retrieve
    retrieved, err := store.GetIncident(context.Background(), "test-1")
    assert.NoError(t, err)
    assert.Equal(t, incident.ID, retrieved.ID)
}
```

## Future Enhancements

1. **PostgreSQL Support**: Add PostgreSQL implementation
2. **Advanced Search**: Full-text search on descriptions
3. **Time-series Analysis**: Incident trends over time
4. **Caching**: Redis cache for frequently accessed incidents
5. **Partitioning**: Partition old incidents by date

## Troubleshooting

### "database is locked" errors

Enable WAL mode (already enabled by default):
```sql
PRAGMA journal_mode=WAL;
```

### Embedding serialization errors

Check embedding dimension matches:
```go
// OpenAI ada-002: 1536 dimensions
// OpenAI text-embedding-3-small: 1536 dimensions
// OpenAI text-embedding-3-large: 3072 dimensions
```

### Slow queries

1. Check indexes are being used: `EXPLAIN QUERY PLAN`
2. Add indexes for common filters
3. Use LIMIT to restrict results
4. Consider pagination for large result sets

## References

- SQLite Documentation: https://sqlite.org/docs.html
- go-sqlite3: https://github.com/mattn/go-sqlite3
- Vector Similarity: https://en.wikipedia.org/wiki/Cosine_similarity
