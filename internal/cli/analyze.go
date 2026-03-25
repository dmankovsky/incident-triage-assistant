package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"github.com/dmankovsky/incident-triage-assistant/internal/alert"
	"github.com/dmankovsky/incident-triage-assistant/internal/config"
	"github.com/dmankovsky/incident-triage-assistant/internal/llm"
	"github.com/dmankovsky/incident-triage-assistant/internal/logs"
	"github.com/dmankovsky/incident-triage-assistant/internal/similarity"
	"github.com/dmankovsky/incident-triage-assistant/internal/storage"
	"github.com/dmankovsky/incident-triage-assistant/internal/triage"
	"github.com/dmankovsky/incident-triage-assistant/pkg/metrics"
)

var (
	// Analyze command flags
	analyzeFile     string
	analyzeStdin    bool
	analyzeTimeout  time.Duration
	analyzeNoSave   bool
	analyzeNoEnrich bool
)

// analyzeCmd represents the analyze command
var analyzeCmd = &cobra.Command{
	Use:   "analyze",
	Short: "Analyze an alert and generate triage report",
	Long: `Analyze an alert from a file or stdin and generate a comprehensive triage report.

The analyze command performs:
  1. Alert validation and normalization
  2. Metric enrichment from Prometheus (if configured)
  3. Log correlation from Loki (if configured)
  4. Vector embedding generation
  5. Similarity search for past incidents
  6. LLM-powered root cause analysis
  7. Recommendation generation
  8. Report generation in specified format

Examples:
  # Analyze alert from file
  incident-triage analyze --file alert.json

  # Analyze alert from stdin
  cat alert.json | incident-triage analyze --stdin

  # Analyze with JSON output
  incident-triage analyze --file alert.json --output json

  # Analyze without saving to database
  incident-triage analyze --file alert.json --no-save

  # Analyze without enrichment (faster)
  incident-triage analyze --file alert.json --no-enrich`,
	RunE: runAnalyze,
}

func init() {
	analyzeCmd.Flags().StringVarP(&analyzeFile, "file", "f", "", "alert file (JSON format)")
	analyzeCmd.Flags().BoolVar(&analyzeStdin, "stdin", false, "read alert from stdin")
	analyzeCmd.Flags().DurationVar(&analyzeTimeout, "timeout", 60*time.Second, "analysis timeout")
	analyzeCmd.Flags().BoolVar(&analyzeNoSave, "no-save", false, "don't save incident to database")
	analyzeCmd.Flags().BoolVar(&analyzeNoEnrich, "no-enrich", false, "skip metric and log enrichment")
}

func runAnalyze(cmd *cobra.Command, args []string) error {
	// Validate input flags
	if !analyzeStdin && analyzeFile == "" {
		return fmt.Errorf("either --file or --stdin must be specified")
	}
	if analyzeStdin && analyzeFile != "" {
		return fmt.Errorf("--file and --stdin are mutually exclusive")
	}

	// Read alert data
	var alertData []byte
	var err error

	if analyzeStdin {
		alertData, err = io.ReadAll(os.Stdin)
		if err != nil {
			return fmt.Errorf("failed to read from stdin: %w", err)
		}
	} else {
		alertData, err = os.ReadFile(analyzeFile)
		if err != nil {
			return fmt.Errorf("failed to read file %s: %w", analyzeFile, err)
		}
	}

	// Parse alert
	var alertObj alert.Alert
	if err := json.Unmarshal(alertData, &alertObj); err != nil {
		return fmt.Errorf("failed to parse alert JSON: %w", err)
	}

	if verbose {
		fmt.Fprintf(os.Stderr, "Alert: %s\n", alertObj.AlertName())
		fmt.Fprintf(os.Stderr, "Severity: %s\n", alertObj.Severity())
		fmt.Fprintf(os.Stderr, "Service: %s\n", alertObj.Service())
		fmt.Fprintln(os.Stderr)
	}

	// Load configuration
	cfg, err := loadConfig()
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	// Override config based on flags
	if analyzeNoEnrich {
		cfg.Triage.EnableMetricEnrichment = false
		cfg.Triage.EnableLogEnrichment = false
	}

	// Initialize components
	ctx, cancel := context.WithTimeout(context.Background(), analyzeTimeout)
	defer cancel()

	engine, cleanup, err := initializeEngine(cfg)
	if err != nil {
		return fmt.Errorf("failed to initialize engine: %w", err)
	}
	defer cleanup()

	// Run analysis
	if verbose {
		fmt.Fprintln(os.Stderr, "Starting analysis...")
		fmt.Fprintln(os.Stderr, "This may take 5-30 seconds depending on configuration...")
		fmt.Fprintln(os.Stderr)
	}

	report, err := engine.Analyze(ctx, &alertObj)
	if err != nil {
		return fmt.Errorf("analysis failed: %w", err)
	}

	// Output report
	if err := outputReport(report, outputFormat); err != nil {
		return fmt.Errorf("failed to output report: %w", err)
	}

	// Print summary to stderr if verbose
	if verbose {
		fmt.Fprintln(os.Stderr)
		fmt.Fprintf(os.Stderr, "✓ Analysis complete in %v\n", report.ProcessingDuration)
		fmt.Fprintf(os.Stderr, "  Incident ID: %s\n", report.IncidentID)
		fmt.Fprintf(os.Stderr, "  Confidence: %.0f%%\n", report.Confidence*100)
		fmt.Fprintf(os.Stderr, "  Similar Incidents: %d\n", len(report.SimilarIncidents))
		fmt.Fprintf(os.Stderr, "  Recommendations: %d\n", len(report.Recommendations))
	}

	return nil
}

// loadConfig loads the configuration from viper
func loadConfig() (*config.Config, error) {
	cfg := config.DefaultConfig()

	// Unmarshal viper config into our config struct
	if err := viper.Unmarshal(cfg); err != nil {
		return nil, err
	}

	// Validate configuration
	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	return cfg, nil
}

// initializeEngine creates and initializes the triage engine
func initializeEngine(cfg *config.Config) (*triage.Engine, func(), error) {
	cleanupFuncs := []func(){}
	cleanup := func() {
		for i := len(cleanupFuncs) - 1; i >= 0; i-- {
			cleanupFuncs[i]()
		}
	}

	// Initialize LLM router
	llmRouter, err := llm.NewRouter(&cfg.LLM)
	if err != nil {
		cleanup()
		return nil, nil, fmt.Errorf("failed to initialize LLM router: %w", err)
	}

	// Initialize storage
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
			if verbose {
				fmt.Fprintf(os.Stderr, "Warning: migrations failed (may already be applied): %v\n", err)
			}
		}
	} else {
		cleanup()
		return nil, nil, fmt.Errorf("unsupported storage type: %s", cfg.Storage.Type)
	}

	// Initialize similarity search
	embedder := similarity.NewEmbedder(llmRouter, cfg.LLM.Providers[0].EmbeddingModel)
	index := similarity.NewIndex(store)
	searcher := similarity.NewSearcher(embedder, index, store)

	// Initialize observability clients (optional)
	var promClient *metrics.Client
	var lokiClient *logs.Client

	if cfg.Observability.Prometheus.Enabled && cfg.Observability.Prometheus.URL != "" {
		var err error
		promClient, err = metrics.NewClient(cfg.Observability.Prometheus.URL, cfg.Observability.Prometheus.Timeout)
		if err != nil && verbose {
			fmt.Fprintf(os.Stderr, "Warning: Failed to initialize Prometheus client: %v\n", err)
		} else if verbose {
			fmt.Fprintf(os.Stderr, "✓ Prometheus client initialized: %s\n", cfg.Observability.Prometheus.URL)
		}
	}

	if cfg.Observability.Loki.Enabled && cfg.Observability.Loki.URL != "" {
		lokiClient = logs.NewClient(cfg.Observability.Loki.URL, cfg.Observability.Loki.Timeout)
		if verbose {
			fmt.Fprintf(os.Stderr, "✓ Loki client initialized: %s\n", cfg.Observability.Loki.URL)
		}
	}

	// Create engine
	engine := triage.NewEngine(
		&cfg.Triage,
		llmRouter,
		store,
		searcher,
		promClient,
		lokiClient,
	)

	return engine, cleanup, nil
}

// outputReport outputs the report in the specified format
func outputReport(report *triage.TriageReport, format string) error {
	switch format {
	case "text":
		fmt.Println(report.FormatText())
	case "json":
		data, err := json.MarshalIndent(report, "", "  ")
		if err != nil {
			return err
		}
		fmt.Println(string(data))
	case "markdown", "md":
		fmt.Println(report.FormatMarkdown())
	case "slack":
		fmt.Println(report.FormatSlack())
	default:
		return fmt.Errorf("unsupported output format: %s (use: text, json, markdown, slack)", format)
	}
	return nil
}
