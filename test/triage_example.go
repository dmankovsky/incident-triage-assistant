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
	"github.com/dmankovsky/incident-triage-assistant/internal/logs"
	"github.com/dmankovsky/incident-triage-assistant/internal/similarity"
	"github.com/dmankovsky/incident-triage-assistant/internal/storage"
	"github.com/dmankovsky/incident-triage-assistant/internal/triage"
	"github.com/dmankovsky/incident-triage-assistant/pkg/metrics"
)

func main() {
	fmt.Println("🔧 Testing Triage Engine (Phase 6)...")
	fmt.Println()

	// Check for OpenAI API key
	if os.Getenv("OPENAI_API_KEY") == "" {
		fmt.Println("⚠️  Warning: OPENAI_API_KEY not set.")
		fmt.Println("   Set it for full LLM analysis: export OPENAI_API_KEY='your-key'")
		fmt.Println("   Continuing with limited functionality...")
		fmt.Println()
	}

	// 1. Load Configuration
	fmt.Println("1. Loading configuration...")
	cfg := createTestConfig()

	// 2. Initialize LLM Router
	fmt.Println("2. Initializing LLM router...")
	llmRouter, err := llm.NewRouter(&cfg.LLM)
	if err != nil {
		log.Fatal(err)
	}

	// 3. Initialize Storage
	fmt.Println("3. Initializing storage...")
	store, err := storage.NewSQLiteStorage("./data/triage_test.db")
	if err != nil {
		log.Fatal(err)
	}
	defer store.Close()

	// Run migrations
	if err := storage.RunMigrations(store, "./internal/storage/migrations"); err != nil {
		log.Fatal(err)
	}

	// 4. Initialize Similarity Search
	fmt.Println("4. Initializing similarity search...")
	embedder := similarity.NewEmbedder(llmRouter, "text-embedding-ada-002")
	index := similarity.NewIndex(store)
	searcher := similarity.NewSearcher(embedder, index, store)

	// 5. Initialize Observability Clients (mock for now)
	fmt.Println("5. Initializing observability clients...")
	var promClient *metrics.Client
	var lokiClient *logs.Client

	// Try to connect to Prometheus if configured
	if cfg.Observability.PrometheusURL != "" {
		promClient = metrics.NewClient(cfg.Observability.PrometheusURL)
		fmt.Printf("   ✓ Prometheus client configured: %s\n", cfg.Observability.PrometheusURL)
	} else {
		fmt.Println("   ⚠ Prometheus not configured (skipping metrics enrichment)")
	}

	// Try to connect to Loki if configured
	if cfg.Observability.LokiURL != "" {
		lokiClient = logs.NewClient(cfg.Observability.LokiURL)
		fmt.Printf("   ✓ Loki client configured: %s\n", cfg.Observability.LokiURL)
	} else {
		fmt.Println("   ⚠ Loki not configured (skipping log enrichment)")
	}

	// 6. Create Triage Engine
	fmt.Println("6. Creating triage engine...")
	engine := triage.NewEngine(
		&cfg.Triage,
		llmRouter,
		store,
		searcher,
		promClient,
		lokiClient,
	)

	ctx := context.Background()

	// 7. Seed with historical incidents (for similarity search)
	fmt.Println("7. Seeding historical incidents...")
	seedHistoricalIncidents(ctx, store, searcher)

	// 8. Create test alert
	fmt.Println()
	fmt.Println("8. Creating test alert...")
	testAlert := createTestAlert()
	fmt.Printf("   Alert: %s\n", testAlert.AlertName())
	fmt.Printf("   Severity: %s\n", testAlert.Severity())
	fmt.Printf("   Service: %s\n", testAlert.Service())
	fmt.Println()

	// 9. Run Triage Analysis
	fmt.Println("9. Running triage analysis...")
	fmt.Println("   This may take 10-30 seconds depending on LLM provider...")
	fmt.Println()

	report, err := engine.Analyze(ctx, testAlert)
	if err != nil {
		log.Fatalf("Triage analysis failed: %v", err)
	}

	// 10. Display Results
	fmt.Println("═══════════════════════════════════════════════════════════════")
	fmt.Println("                    TRIAGE COMPLETE!")
	fmt.Println("═══════════════════════════════════════════════════════════════")
	fmt.Println()

	// Display text report
	fmt.Println(report.FormatText())

	// 11. Show different output formats
	fmt.Println()
	fmt.Println("═══════════════════════════════════════════════════════════════")
	fmt.Println("                  ALTERNATIVE FORMATS")
	fmt.Println("═══════════════════════════════════════════════════════════════")
	fmt.Println()

	// Markdown format
	fmt.Println("--- MARKDOWN FORMAT ---")
	fmt.Println()
	fmt.Println(report.FormatMarkdown())
	fmt.Println()

	// Slack format
	fmt.Println("--- SLACK FORMAT ---")
	fmt.Println()
	fmt.Println(report.FormatSlack())
	fmt.Println()

	// 12. Verify storage
	fmt.Println("═══════════════════════════════════════════════════════════════")
	fmt.Println("                   STORAGE VERIFICATION")
	fmt.Println("═══════════════════════════════════════════════════════════════")
	fmt.Println()

	// Retrieve the saved incident
	incident, err := engine.GetIncident(ctx, report.IncidentID)
	if err != nil {
		log.Printf("Warning: Could not retrieve incident: %v", err)
	} else {
		fmt.Printf("✓ Incident saved successfully: %s\n", incident.ID)
		fmt.Printf("  Title: %s\n", incident.Title)
		fmt.Printf("  Status: %s\n", incident.Status)
		fmt.Printf("  Tags: %v\n", incident.Tags)
	}

	// Get storage stats
	stats, err := engine.GetStats(ctx)
	if err != nil {
		log.Printf("Warning: Could not get stats: %v", err)
	} else {
		fmt.Printf("\nStorage Statistics:\n")
		fmt.Printf("  Total incidents: %d\n", stats.TotalIncidents)
		fmt.Printf("  Total embeddings: %d\n", stats.TotalEmbeddings)
	}

	fmt.Println()
	fmt.Println("✅ Triage engine test complete!")
	fmt.Println()
	fmt.Println("Database: ./data/triage_test.db")
}

func createTestConfig() *config.Config {
	cfg := config.DefaultConfig()

	// LLM Configuration
	if apiKey := os.Getenv("OPENAI_API_KEY"); apiKey != "" {
		cfg.LLM.Providers = []config.LLMProvider{
			{
				Name:           "openai",
				Type:           "openai",
				APIKey:         apiKey,
				Model:          "gpt-3.5-turbo",
				EmbeddingModel: "text-embedding-ada-002",
				Enabled:        true,
			},
		}
	}

	// Observability (use env vars if available)
	if promURL := os.Getenv("PROMETHEUS_URL"); promURL != "" {
		cfg.Observability.PrometheusURL = promURL
	}
	if lokiURL := os.Getenv("LOKI_URL"); lokiURL != "" {
		cfg.Observability.LokiURL = lokiURL
	}

	// Triage Configuration
	cfg.Triage.MaxProcessingTime = 60 * time.Second
	cfg.Triage.EnableMetricEnrichment = cfg.Observability.PrometheusURL != ""
	cfg.Triage.EnableLogEnrichment = cfg.Observability.LokiURL != ""
	cfg.Triage.EnableSimilaritySearch = true
	cfg.Triage.EnableAutoTagging = true
	cfg.Triage.SimilarIncidentLimit = 5
	cfg.Triage.MetricLookback = 15 * time.Minute
	cfg.Triage.LogLookback = 15 * time.Minute
	cfg.Triage.MaxLogEntries = 100

	return cfg
}

func createTestAlert() *alert.Alert {
	return &alert.Alert{
		ID:          "alert-test-001",
		Labels: map[string]string{
			"alertname": "HighAPIErrorRate",
			"severity":  "critical",
			"service":   "api",
			"instance":  "api-server-01",
			"env":       "production",
		},
		Annotations: map[string]string{
			"summary":     "API Error Rate Above Threshold",
			"description": "The API service is experiencing a 5.2% error rate, which exceeds the critical threshold of 1%. Most errors are 500 Internal Server Error responses.",
		},
		StartsAt:    time.Now().Add(-5 * time.Minute),
		EndsAt:      time.Time{}, // Still firing
		GeneratorURL: "http://prometheus:9090/graph?...",
		Fingerprint: "api-error-rate-critical",
	}
}

func seedHistoricalIncidents(ctx context.Context, store storage.Storage, searcher *similarity.Searcher) {
	now := time.Now()

	incidents := []*triage.Incident{
		{
			ID:          "inc-hist-001",
			AlertID:     "alert-hist-001",
			Fingerprint: "fp-hist-001",
			Title:       "Database Connection Pool Exhausted",
			Description: "API experiencing timeouts due to exhausted database connection pool",
			Severity:    "critical",
			Status:      "resolved",
			CreatedAt:   now.Add(-72 * time.Hour),
			UpdatedAt:   now.Add(-71 * time.Hour),
			ResolvedAt:  &[]time.Time{now.Add(-71 * time.Hour)}[0],
			RootCauseHypothesis: "Connection pool size (10) insufficient for current traffic",
			Resolution:  "Increased pool size to 50 connections",
			Tags:        []string{"database", "api", "performance", "critical"},
		},
		{
			ID:          "inc-hist-002",
			AlertID:     "alert-hist-002",
			Fingerprint: "fp-hist-002",
			Title:       "API Gateway Timeout Errors",
			Description: "API gateway returning 504 timeout errors",
			Severity:    "critical",
			Status:      "resolved",
			CreatedAt:   now.Add(-48 * time.Hour),
			UpdatedAt:   now.Add(-47 * time.Hour),
			ResolvedAt:  &[]time.Time{now.Add(-47 * time.Hour)}[0],
			RootCauseHypothesis: "Slow database queries causing backend timeouts",
			Resolution:  "Added database indexes and query optimization",
			Tags:        []string{"api", "gateway", "database", "critical"},
		},
		{
			ID:          "inc-hist-003",
			AlertID:     "alert-hist-003",
			Fingerprint: "fp-hist-003",
			Title:       "High Memory Usage on API Servers",
			Description: "API servers approaching memory limits",
			Severity:    "high",
			Status:      "resolved",
			CreatedAt:   now.Add(-24 * time.Hour),
			UpdatedAt:   now.Add(-23 * time.Hour),
			ResolvedAt:  &[]time.Time{now.Add(-23 * time.Hour)}[0],
			RootCauseHypothesis: "Memory leak in request processing middleware",
			Resolution:  "Fixed memory leak, added better garbage collection",
			Tags:        []string{"api", "memory", "performance"},
		},
	}

	for i, incident := range incidents {
		// Save incident
		if err := store.SaveIncident(ctx, incident); err != nil {
			log.Printf("Failed to save historical incident %d: %v", i, err)
			continue
		}

		// Index for similarity search
		if err := searcher.IndexIncident(ctx, incident); err != nil {
			log.Printf("Failed to index historical incident %d: %v", i, err)
			continue
		}

		fmt.Printf("   ✓ Seeded: %s\n", incident.Title)
	}
}
