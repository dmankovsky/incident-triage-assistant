package storage

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/dmankovsky/incident-triage-assistant/internal/alert"
)

func TestSQLiteStorage_SaveAndGetIncident(t *testing.T) {
	// Create temporary database
	tmpFile := "/tmp/test_incidents.db"
	defer os.Remove(tmpFile)

	store, err := NewSQLiteStorage(tmpFile)
	if err != nil {
		t.Fatalf("Failed to create storage: %v", err)
	}
	defer store.Close()

	// Run migrations
	if err := RunMigrations(store, "./migrations"); err != nil {
		t.Fatalf("Failed to run migrations: %v", err)
	}

	// Create test incident
	now := time.Now()
	incident := &Incident{
		ID:          "test-incident-1",
		AlertID:     "alert-123",
		Fingerprint: "fp-abc123",
		Title:       "Test High Error Rate",
		Description: "Test incident for unit testing",
		Severity:    "critical",
		Status:      "active",
		CreatedAt:   now,
		UpdatedAt:   now,
		AlertData: &alert.Alert{
			ID:     "alert-123",
			Status: "firing",
			Labels: map[string]string{
				"alertname": "HighErrorRate",
				"severity":  "critical",
			},
		},
		RootCauseHypothesis: "Database connection pool exhaustion",
		Confidence:          0.85,
		Tags:                []string{"database", "connection-pool"},
	}

	// Test Save
	ctx := context.Background()
	err = store.SaveIncident(ctx, incident)
	if err != nil {
		t.Fatalf("Failed to save incident: %v", err)
	}

	// Test Get by ID
	retrieved, err := store.GetIncident(ctx, "test-incident-1")
	if err != nil {
		t.Fatalf("Failed to get incident: %v", err)
	}

	if retrieved.ID != incident.ID {
		t.Errorf("Expected ID %s, got %s", incident.ID, retrieved.ID)
	}

	if retrieved.Title != incident.Title {
		t.Errorf("Expected title %s, got %s", incident.Title, retrieved.Title)
	}

	if retrieved.Severity != incident.Severity {
		t.Errorf("Expected severity %s, got %s", incident.Severity, retrieved.Severity)
	}

	if retrieved.Confidence != incident.Confidence {
		t.Errorf("Expected confidence %.2f, got %.2f", incident.Confidence, retrieved.Confidence)
	}

	// Test Get by Fingerprint
	retrievedByFP, err := store.GetIncidentByFingerprint(ctx, "fp-abc123")
	if err != nil {
		t.Fatalf("Failed to get incident by fingerprint: %v", err)
	}

	if retrievedByFP.ID != incident.ID {
		t.Errorf("Expected ID %s, got %s", incident.ID, retrievedByFP.ID)
	}
}

func TestSQLiteStorage_ListIncidents(t *testing.T) {
	// Create temporary database
	tmpFile := "/tmp/test_list_incidents.db"
	defer os.Remove(tmpFile)

	store, err := NewSQLiteStorage(tmpFile)
	if err != nil {
		t.Fatalf("Failed to create storage: %v", err)
	}
	defer store.Close()

	// Run migrations
	if err := RunMigrations(store, "./migrations"); err != nil {
		t.Fatalf("Failed to run migrations: %v", err)
	}

	ctx := context.Background()

	// Create multiple incidents
	for i := 1; i <= 5; i++ {
		incident := &Incident{
			ID:          fmt.Sprintf("test-inc-%d", i),
			AlertID:     fmt.Sprintf("alert-%d", i),
			Fingerprint: fmt.Sprintf("fp-%d", i),
			Title:       fmt.Sprintf("Test Incident %d", i),
			Severity:    "critical",
			Status:      "active",
			CreatedAt:   time.Now().Add(-time.Duration(i) * time.Hour),
			UpdatedAt:   time.Now(),
		}

		if i%2 == 0 {
			incident.Severity = "high"
		}

		if err := store.SaveIncident(ctx, incident); err != nil {
			t.Fatalf("Failed to save incident %d: %v", i, err)
		}
	}

	// Test list all
	incidents, err := store.ListIncidents(ctx, ListOptions{
		Limit:     10,
		SortBy:    "created_at",
		SortOrder: "DESC",
	})
	if err != nil {
		t.Fatalf("Failed to list incidents: %v", err)
	}

	if len(incidents) != 5 {
		t.Errorf("Expected 5 incidents, got %d", len(incidents))
	}

	// Test filter by severity
	criticalIncidents, err := store.ListIncidents(ctx, ListOptions{
		Severity: "critical",
		Limit:    10,
	})
	if err != nil {
		t.Fatalf("Failed to list critical incidents: %v", err)
	}

	if len(criticalIncidents) != 3 {
		t.Errorf("Expected 3 critical incidents, got %d", len(criticalIncidents))
	}
}

func TestSQLiteStorage_Embeddings(t *testing.T) {
	// Create temporary database
	tmpFile := "/tmp/test_embeddings.db"
	defer os.Remove(tmpFile)

	store, err := NewSQLiteStorage(tmpFile)
	if err != nil {
		t.Fatalf("Failed to create storage: %v", err)
	}
	defer store.Close()

	// Run migrations
	if err := RunMigrations(store, "./migrations"); err != nil {
		t.Fatalf("Failed to run migrations: %v", err)
	}

	ctx := context.Background()

	// Create incident first
	incident := &Incident{
		ID:          "test-emb-1",
		AlertID:     "alert-1",
		Fingerprint: "fp-1",
		Title:       "Test",
		Severity:    "critical",
		Status:      "active",
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := store.SaveIncident(ctx, incident); err != nil {
		t.Fatalf("Failed to save incident: %v", err)
	}

	// Test save embedding
	embedding := make([]float32, 1536)
	for i := range embedding {
		embedding[i] = float32(i) * 0.001
	}

	err = store.SaveEmbedding(ctx, "test-emb-1", embedding, "text-embedding-ada-002")
	if err != nil {
		t.Fatalf("Failed to save embedding: %v", err)
	}

	// Test retrieve embedding
	retrieved, err := store.GetEmbedding(ctx, "test-emb-1")
	if err != nil {
		t.Fatalf("Failed to get embedding: %v", err)
	}

	if len(retrieved) != len(embedding) {
		t.Errorf("Expected embedding length %d, got %d", len(embedding), len(retrieved))
	}

	// Check a few values
	for i := 0; i < 10; i++ {
		if retrieved[i] != embedding[i] {
			t.Errorf("Embedding mismatch at index %d: expected %.6f, got %.6f", i, embedding[i], retrieved[i])
		}
	}
}

func TestSQLiteStorage_SimilaritySearch(t *testing.T) {
	// Create temporary database
	tmpFile := "/tmp/test_similarity.db"
	defer os.Remove(tmpFile)

	store, err := NewSQLiteStorage(tmpFile)
	if err != nil {
		t.Fatalf("Failed to create storage: %v", err)
	}
	defer store.Close()

	// Run migrations
	if err := RunMigrations(store, "./migrations"); err != nil {
		t.Fatalf("Failed to run migrations: %v", err)
	}

	ctx := context.Background()

	// Create incidents with embeddings
	for i := 1; i <= 3; i++ {
		incident := &Incident{
			ID:          fmt.Sprintf("sim-inc-%d", i),
			AlertID:     fmt.Sprintf("alert-%d", i),
			Fingerprint: fmt.Sprintf("fp-sim-%d", i),
			Title:       fmt.Sprintf("Similar Incident %d", i),
			Severity:    "critical",
			Status:      "active",
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		}

		if err := store.SaveIncident(ctx, incident); err != nil {
			t.Fatalf("Failed to save incident %d: %v", i, err)
		}

		// Create simple embedding
		embedding := make([]float32, 10)
		for j := range embedding {
			embedding[j] = float32(i*j) * 0.1
		}

		if err := store.SaveEmbedding(ctx, incident.ID, embedding, "test-model"); err != nil {
			t.Fatalf("Failed to save embedding %d: %v", i, err)
		}
	}

	// Search with similar embedding
	queryEmbedding := make([]float32, 10)
	for j := range queryEmbedding {
		queryEmbedding[j] = float32(1*j) * 0.1 // Similar to incident 1
	}

	results, err := store.SearchSimilar(ctx, queryEmbedding, 2, 0.5)
	if err != nil {
		t.Fatalf("Failed to search similar: %v", err)
	}

	if len(results) == 0 {
		t.Error("Expected at least one similar result")
	}

	// First result should have highest similarity
	if len(results) > 1 && results[0].Similarity < results[1].Similarity {
		t.Error("Results not sorted by similarity")
	}
}

func BenchmarkSQLiteStorage_SaveIncident(b *testing.B) {
	tmpFile := "/tmp/bench_incidents.db"
	defer os.Remove(tmpFile)

	store, _ := NewSQLiteStorage(tmpFile)
	defer store.Close()
	RunMigrations(store, "./migrations")

	ctx := context.Background()
	incident := &Incident{
		ID:          "bench-1",
		AlertID:     "alert-1",
		Fingerprint: "fp-1",
		Title:       "Benchmark Incident",
		Severity:    "critical",
		Status:      "active",
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		incident.ID = fmt.Sprintf("bench-%d", i)
		store.SaveIncident(ctx, incident)
	}
}
