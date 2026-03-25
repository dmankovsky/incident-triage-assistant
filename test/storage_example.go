package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/dmankovsky/incident-triage-assistant/internal/alert"
	"github.com/dmankovsky/incident-triage-assistant/internal/storage"
	"github.com/dmankovsky/incident-triage-assistant/internal/triage"
)

func main() {
	fmt.Println("🧪 Testing Storage Layer...")
	fmt.Println()

	// Create storage
	fmt.Println("1. Creating SQLite storage...")
	store, err := storage.NewSQLiteStorage("./data/test_incidents.db")
	if err != nil {
		log.Fatal(err)
	}
	defer store.Close()

	// Run migrations
	fmt.Println("2. Running migrations...")
	if err := storage.RunMigrations(store, "./internal/storage/migrations"); err != nil {
		log.Fatal(err)
	}

	ctx := context.Background()

	// Create test incident
	fmt.Println("3. Creating test incident...")
	incident := &triage.Incident{
		ID:          "test-001",
		AlertID:     "alert-001",
		Fingerprint: "fp-high-error-rate",
		Title:       "High Error Rate on API",
		Description: "API service experiencing 5% error rate",
		Severity:    "critical",
		Status:      "active",
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
		AlertData: &alert.Alert{
			ID:     "alert-001",
			Status: "firing",
			Labels: map[string]string{
				"alertname": "HighErrorRate",
				"severity":  "critical",
				"service":   "api",
			},
			Annotations: map[string]string{
				"summary": "API error rate above threshold",
			},
		},
		RootCauseHypothesis: "Database connection pool exhausted. High query latency causing timeouts.",
		Confidence:          0.87,
		Tags:                []string{"database", "performance", "api"},
	}

	// Save incident
	fmt.Println("4. Saving incident to database...")
	if err := store.SaveIncident(ctx, incident); err != nil {
		log.Fatal(err)
	}
	fmt.Println("   ✓ Incident saved:", incident.ID)

	// Retrieve incident
	fmt.Println("5. Retrieving incident from database...")
	retrieved, err := store.GetIncident(ctx, "test-001")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("   ✓ Retrieved: %s - %s\n", retrieved.Title, retrieved.Severity)

	// Save embedding
	fmt.Println("6. Saving embedding vector...")
	embedding := make([]float32, 1536) // OpenAI ada-002 dimension
	for i := range embedding {
		embedding[i] = float32(i) * 0.001
	}
	if err := store.SaveEmbedding(ctx, "test-001", embedding, "text-embedding-ada-002"); err != nil {
		log.Fatal(err)
	}
	fmt.Println("   ✓ Embedding saved (1536 dimensions)")

	// Create another incident for similarity
	fmt.Println("7. Creating second incident...")
	incident2 := &triage.Incident{
		ID:          "test-002",
		AlertID:     "alert-002",
		Fingerprint: "fp-high-error-rate-2",
		Title:       "API Errors Spike",
		Description: "Similar error pattern detected",
		Severity:    "high",
		Status:      "active",
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
		RootCauseHypothesis: "Database performance degradation",
		Confidence:          0.75,
		Tags:                []string{"database", "api"},
	}

	if err := store.SaveIncident(ctx, incident2); err != nil {
		log.Fatal(err)
	}

	// Save similar embedding
	embedding2 := make([]float32, 1536)
	for i := range embedding2 {
		embedding2[i] = float32(i)*0.001 + 0.01 // Slightly different
	}
	if err := store.SaveEmbedding(ctx, "test-002", embedding2, "text-embedding-ada-002"); err != nil {
		log.Fatal(err)
	}

	// Search for similar incidents
	fmt.Println("8. Searching for similar incidents...")
	results, err := store.SearchSimilar(ctx, embedding, 5, 0.7)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("   ✓ Found %d similar incidents:\n", len(results))
	for _, result := range results {
		fmt.Printf("     - %s (similarity: %.2f)\n", result.Incident.Title, result.Similarity)
	}

	// List incidents
	fmt.Println("9. Listing all incidents...")
	incidents, err := store.ListIncidents(ctx, storage.ListOptions{
		Limit:     10,
		SortBy:    "created_at",
		SortOrder: "DESC",
	})
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("   ✓ Found %d incidents:\n", len(incidents))
	for _, inc := range incidents {
		fmt.Printf("     - %s [%s] - %s\n", inc.ID, inc.Severity, inc.Title)
	}

	// Get statistics
	fmt.Println("10. Getting storage statistics...")
	stats, err := store.GetStats(ctx)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("   ✓ Statistics:\n")
	fmt.Printf("     Total incidents: %d\n", stats.TotalIncidents)
	fmt.Printf("     Active: %d, Resolved: %d\n", stats.ActiveIncidents, stats.ResolvedIncidents)
	fmt.Printf("     Total embeddings: %d\n", stats.TotalEmbeddings)
	fmt.Printf("     By severity:\n")
	for severity, count := range stats.IncidentsBySeverity {
		fmt.Printf("       - %s: %d\n", severity, count)
	}

	fmt.Println()
	fmt.Println("✅ Storage layer test complete!")
	fmt.Println()
	fmt.Println("Database location: ./data/test_incidents.db")
	fmt.Println("You can inspect it with: sqlite3 ./data/test_incidents.db")
}
