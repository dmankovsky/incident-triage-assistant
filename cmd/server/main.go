package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/dmankovsky/incident-triage-assistant/internal/config"
	"github.com/dmankovsky/incident-triage-assistant/internal/llm"
	"github.com/dmankovsky/incident-triage-assistant/internal/logs"
	"github.com/dmankovsky/incident-triage-assistant/internal/server"
	"github.com/dmankovsky/incident-triage-assistant/internal/similarity"
	"github.com/dmankovsky/incident-triage-assistant/internal/storage"
	"github.com/dmankovsky/incident-triage-assistant/internal/triage"
	"github.com/dmankovsky/incident-triage-assistant/pkg/metrics"
)

// Version information (set at build time)
var (
	Version   = "dev"
	GitCommit = "unknown"
	BuildDate = "unknown"
)

func main() {
	log.Printf("Starting Incident Triage Server %s (commit: %s, built: %s)", Version, GitCommit, BuildDate)

	// Load configuration
	cfg, err := loadConfig()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Initialize components
	ctx := context.Background()
	engine, cleanup, err := initializeEngine(ctx, cfg)
	if err != nil {
		log.Fatalf("Failed to initialize engine: %v", err)
	}
	defer cleanup()

	// Create server
	srv := server.NewServer(&cfg.Server, engine)

	// Start server in goroutine
	go func() {
		addr := fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port)
		log.Printf("Server listening on %s", addr)
		log.Printf("Health check: http://%s/health", addr)
		log.Printf("API endpoints: http://%s/api/v1/", addr)
		log.Printf("Metrics: http://%s/metrics", addr)

		if err := srv.Start(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server error: %v", err)
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")

	// Graceful shutdown with timeout
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("Server forced to shutdown: %v", err)
	}

	log.Println("Server stopped")
}

func loadConfig() (*config.Config, error) {
	// Load from default locations
	cfg := config.DefaultConfig()

	// Load from file if exists
	configPath := os.Getenv("CONFIG_FILE")
	if configPath == "" {
		configPath = "./config.yaml"
	}

	if _, err := os.Stat(configPath); err == nil {
		if err := config.LoadFromFile(configPath, cfg); err != nil {
			return nil, fmt.Errorf("failed to load config file: %w", err)
		}
		log.Printf("Loaded configuration from %s", configPath)
	}

	// Validate
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("invalid configuration: %w", err)
	}

	return cfg, nil
}

func initializeEngine(ctx context.Context, cfg *config.Config) (*triage.Engine, func(), error) {
	cleanupFuncs := []func(){}
	cleanup := func() {
		for i := len(cleanupFuncs) - 1; i >= 0; i-- {
			cleanupFuncs[i]()
		}
	}

	// Initialize LLM router
	log.Println("Initializing LLM router...")
	llmRouter, err := llm.NewRouter(&cfg.LLM)
	if err != nil {
		cleanup()
		return nil, nil, fmt.Errorf("failed to initialize LLM router: %w", err)
	}

	// Initialize storage
	log.Println("Initializing storage...")
	var store storage.Storage
	if cfg.Storage.Type == "sqlite" {
		sqliteStore, err := storage.NewSQLiteStorage(cfg.Storage.SQLitePath)
		if err != nil {
			cleanup()
			return nil, nil, fmt.Errorf("failed to initialize storage: %w", err)
		}
		store = sqliteStore
		cleanupFuncs = append(cleanupFuncs, func() { sqliteStore.Close() })

		// Run migrations
		if err := storage.RunMigrations(sqliteStore, "./internal/storage/migrations"); err != nil {
			log.Printf("Warning: migrations may have failed (could be already applied): %v", err)
		}
	} else {
		cleanup()
		return nil, nil, fmt.Errorf("unsupported storage type: %s", cfg.Storage.Type)
	}

	// Initialize similarity search
	log.Println("Initializing similarity search...")
	embedder := similarity.NewEmbedder(llmRouter, cfg.LLM.Providers[0].EmbeddingModel)
	index := similarity.NewIndex(store)
	searcher := similarity.NewSearcher(embedder, index, store)

	// Initialize observability clients (optional)
	var promClient *metrics.Client
	var lokiClient *logs.Client

	if cfg.Observability.Prometheus.Enabled && cfg.Observability.Prometheus.URL != "" {
		promClient, err = metrics.NewClient(cfg.Observability.Prometheus.URL, cfg.Observability.Prometheus.Timeout)
		if err != nil {
			log.Printf("Warning: Failed to initialize Prometheus client: %v", err)
		} else {
			log.Printf("Prometheus client initialized: %s", cfg.Observability.Prometheus.URL)
		}
	}

	if cfg.Observability.Loki.Enabled && cfg.Observability.Loki.URL != "" {
		lokiClient = logs.NewClient(cfg.Observability.Loki.URL, cfg.Observability.Loki.Timeout)
		log.Printf("Loki client initialized: %s", cfg.Observability.Loki.URL)
	}

	// Create engine
	log.Println("Creating triage engine...")
	engine := triage.NewEngine(
		&cfg.Triage,
		llmRouter,
		store,
		searcher,
		promClient,
		lokiClient,
	)

	log.Println("Engine initialization complete")
	return engine, cleanup, nil
}
