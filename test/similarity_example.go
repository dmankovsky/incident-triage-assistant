package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/dmankovsky/incident-triage-assistant/internal/alert"
	"github.com/dmankovsky/incident-triage-assistant/internal/config"
	"github.com/dmankovsky/incident-triage-assistant/internal/llm"
	"github.com/dmankovsky/incident-triage-assistant/internal/similarity"
	"github.com/dmankovsky/incident-triage-assistant/internal/storage"
	"github.com/dmankovsky/incident-triage-assistant/internal/triage"
)

func main() {
	fmt.Println("🔍 Testing Similarity Search (Phase 5)...")
	fmt.Println()

	// Check for OpenAI API key
	if os.Getenv("OPENAI_API_KEY") == "" {
		fmt.Println("⚠️  Warning: OPENAI_API_KEY not set. Using mock embeddings.")
		fmt.Println("   For real similarity search, set: export OPENAI_API_KEY='your-key'")
		fmt.Println()
		runWithMockEmbeddings()
		return
	}

	// Load configuration
	fmt.Println("1. Loading configuration...")
	cfg := config.DefaultConfig()
	cfg.LLM.Providers = []config.LLMProvider{
		{
			Name:           "openai",
			Type:           "openai",
			APIKey:         os.Getenv("OPENAI_API_KEY"),
			Model:          "gpt-3.5-turbo",
			EmbeddingModel: "text-embedding-ada-002",
			Enabled:        true,
		},
	}

	// Initialize LLM router
	fmt.Println("2. Initializing LLM router...")
	llmRouter, err := llm.NewRouter(&cfg.LLM)
	if err != nil {
		log.Fatal(err)
	}

	// Initialize storage
	fmt.Println("3. Initializing storage...")
	store, err := storage.NewSQLiteStorage("./data/similarity_test.db")
	if err != nil {
		log.Fatal(err)
	}
	defer store.Close()

	// Run migrations
	if err := storage.RunMigrations(store, "./internal/storage/migrations"); err != nil {
		log.Fatal(err)
	}

	// Create similarity components
	fmt.Println("4. Creating similarity search components...")
	embedder := similarity.NewEmbedder(llmRouter, "text-embedding-ada-002")
	index := similarity.NewIndex(store)
	searcher := similarity.NewSearcher(embedder, index, store)

	ctx := context.Background()

	// Create and index test incidents
	fmt.Println("5. Creating and indexing test incidents...")
	incidents := createTestIncidents()

	for i, incident := range incidents {
		// Save incident
		if err := store.SaveIncident(ctx, incident); err != nil {
			log.Printf("Failed to save incident %d: %v", i, err)
			continue
		}

		// Generate and store embedding
		fmt.Printf("   Generating embedding for: %s...\n", incident.Title)
		if err := searcher.IndexIncident(ctx, incident); err != nil {
			log.Printf("Failed to index incident %d: %v", i, err)
			continue
		}
	}

	fmt.Println("   ✓ Indexed", len(incidents), "incidents")
	fmt.Println()

	// Create a new incident to search for similar ones
	fmt.Println("6. Creating new incident to analyze...")
	newIncident := &triage.Incident{
		ID:          "new-001",
		AlertID:     "alert-new",
		Fingerprint: "fp-new",
		Title:       "API Service High Error Rate",
		Description: "The API service is experiencing a 7% error rate, well above the 1% threshold",
		Severity:    "critical",
		Status:      "active",
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
		Tags:        []string{"api", "errors", "performance"},
	}

	fmt.Printf("   New Incident: %s\n", newIncident.Title)
	fmt.Println()

	// Find similar incidents
	fmt.Println("7. Searching for similar incidents...")
	opts := similarity.SearchOptions{
		Limit:             5,
		MinimumSimilarity: 0.7,
		IncludeStatuses:   []string{"resolved", "active"},
	}

	similar, err := searcher.FindSimilarIncidents(ctx, newIncident, opts)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("   ✓ Found %d similar incidents:\n", len(similar))
	fmt.Println()

	for i, sim := range similar {
		fmt.Printf("   %d. %s\n", i+1, sim.Title)
		fmt.Printf("      Similarity: %.2f (%.0f%% match)\n", sim.Similarity, sim.Similarity*100)
		fmt.Printf("      Occurred: %s\n", sim.OccurredAt.Format("2006-01-02 15:04"))
		if sim.RootCause != "" {
			fmt.Printf("      Root Cause: %s\n", sim.RootCause)
		}
		if sim.Resolution != "" {
			fmt.Printf("      Resolution: %s\n", sim.Resolution)
		}
		if sim.ResolutionTime != nil {
			fmt.Printf("      Resolution Time: %v\n", sim.ResolutionTime.Round(time.Minute))
		}
		fmt.Printf("      Relevance: %s\n", sim.RelevanceReason)
		fmt.Println()
	}

	// Test text-based search
	fmt.Println("8. Testing text-based similarity search...")
	query := "database connection timeout"
	results, err := searcher.FindSimilarByQuery(ctx, query, opts)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("   Query: '%s'\n", query)
	fmt.Printf("   ✓ Found %d results:\n", len(results))
	for i, result := range results {
		fmt.Printf("   %d. %s (%.2f)\n", i+1, result.Title, result.Similarity)
	}
	fmt.Println()

	// Get statistics
	fmt.Println("9. Storage statistics...")
	stats, err := store.GetStats(ctx)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("   Total incidents: %d\n", stats.TotalIncidents)
	fmt.Printf("   Total embeddings: %d\n", stats.TotalEmbeddings)
	fmt.Println()

	fmt.Println("✅ Similarity search test complete!")
	fmt.Println()
	fmt.Println("Database: ./data/similarity_test.db")
}

func createTestIncidents() []*triage.Incident {
	now := time.Now()

	return []*triage.Incident{
		{
			ID:          "inc-001",
			AlertID:     "alert-001",
			Fingerprint: "fp-001",
			Title:       "Database Connection Pool Exhausted",
			Description: "All database connections are in use, causing API timeouts",
			Severity:    "critical",
			Status:      "resolved",
			CreatedAt:   now.Add(-48 * time.Hour),
			UpdatedAt:   now.Add(-46 * time.Hour),
			ResolvedAt:  ptr(now.Add(-46 * time.Hour)),
			AlertData: &alert.Alert{
				Labels: map[string]string{
					"alertname": "DatabaseConnectionPool",
					"service":   "api",
				},
			},
			RootCauseHypothesis: "Database connection pool size too small for traffic load",
			Resolution:          "Increased connection pool from 10 to 50 connections",
			Tags:                []string{"database", "connection-pool", "api"},
		},
		{
			ID:          "inc-002",
			AlertID:     "alert-002",
			Fingerprint: "fp-002",
			Title:       "High API Response Time",
			Description: "API p95 latency increased from 200ms to 2000ms",
			Severity:    "high",
			Status:      "resolved",
			CreatedAt:   now.Add(-24 * time.Hour),
			UpdatedAt:   now.Add(-22 * time.Hour),
			ResolvedAt:  ptr(now.Add(-22 * time.Hour)),
			RootCauseHypothesis: "Database query N+1 problem causing excessive queries",
			Resolution:          "Optimized query with proper joins, added caching",
			Tags:                []string{"api", "performance", "database"},
		},
		{
			ID:          "inc-003",
			AlertID:     "alert-003",
			Fingerprint: "fp-003",
			Title:       "Memory Leak in Worker Service",
			Description: "Worker service memory usage growing unbounded",
			Severity:    "high",
			Status:      "resolved",
			CreatedAt:   now.Add(-72 * time.Hour),
			UpdatedAt:   now.Add(-70 * time.Hour),
			ResolvedAt:  ptr(now.Add(-70 * time.Hour)),
			RootCauseHypothesis: "Goroutine leak due to missing context cancellation",
			Resolution:          "Added proper context handling and goroutine cleanup",
			Tags:                []string{"memory", "worker", "goroutine"},
		},
		{
			ID:          "inc-004",
			AlertID:     "alert-004",
			Fingerprint: "fp-004",
			Title:       "Redis Connection Failures",
			Description: "Cannot connect to Redis cache cluster",
			Severity:    "critical",
			Status:      "resolved",
			CreatedAt:   now.Add(-96 * time.Hour),
			UpdatedAt:   now.Add(-95 * time.Hour),
			ResolvedAt:  ptr(now.Add(-95 * time.Hour)),
			RootCauseHypothesis: "Redis cluster node failure, not enough replicas",
			Resolution:          "Promoted replica to master, added monitoring",
			Tags:                []string{"redis", "cache", "infrastructure"},
		},
		{
			ID:          "inc-005",
			AlertID:     "alert-005",
			Fingerprint: "fp-005",
			Title:       "API Gateway 502 Errors",
			Description: "API Gateway returning 502 Bad Gateway errors",
			Severity:    "critical",
			Status:      "resolved",
			CreatedAt:   now.Add(-120 * time.Hour),
			UpdatedAt:   now.Add(-119 * time.Hour),
			ResolvedAt:  ptr(now.Add(-119 * time.Hour)),
			RootCauseHypothesis: "Backend services timing out due to database slow queries",
			Resolution:          "Added database indexes, optimized slow queries",
			Tags:                []string{"api", "gateway", "timeout", "database"},
		},
	}
}

func runWithMockEmbeddings() {
	fmt.Println("Running with mock embeddings (for demonstration)...")
	fmt.Println()

	// Initialize storage
	store, err := storage.NewSQLiteStorage("./data/similarity_mock.db")
	if err != nil {
		log.Fatal(err)
	}
	defer store.Close()

	if err := storage.RunMigrations(store, "./internal/storage/migrations"); err != nil {
		log.Fatal(err)
	}

	ctx := context.Background()

	// Create test incidents
	incidents := createTestIncidents()

	fmt.Println("Saving incidents with mock embeddings...")
	for i, incident := range incidents {
		// Save incident
		if err := store.SaveIncident(ctx, incident); err != nil {
			log.Fatal(err)
		}

		// Create mock embedding (simple pattern based on tags)
		embedding := createMockEmbedding(incident, i)
		if err := store.SaveEmbedding(ctx, incident.ID, embedding, "mock-model"); err != nil {
			log.Fatal(err)
		}

		fmt.Printf("  ✓ %s\n", incident.Title)
	}

	fmt.Println()
	fmt.Println("✅ Mock similarity test complete!")
	fmt.Println("   To test with real embeddings, set OPENAI_API_KEY")
}

func createMockEmbedding(incident *triage.Incident, seed int) []float32 {
	// Create a simple mock embedding based on tags
	embedding := make([]float32, 1536)
	for i := range embedding {
		// Base value from seed
		embedding[i] = float32(seed+i) * 0.001

		// Modify based on tags
		for j, tag := range incident.Tags {
			embedding[i] += float32(j) * float32(len(tag)) * 0.0001
		}
	}
	return embedding
}

func ptr(t time.Time) *time.Time {
	return &t
}
