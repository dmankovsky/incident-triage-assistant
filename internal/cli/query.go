package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/spf13/cobra"
	"github.com/dmankovsky/incident-triage-assistant/internal/config"
	"github.com/dmankovsky/incident-triage-assistant/internal/llm"
	"github.com/dmankovsky/incident-triage-assistant/internal/similarity"
	"github.com/dmankovsky/incident-triage-assistant/internal/storage"
	"github.com/dmankovsky/incident-triage-assistant/internal/triage"
)

var (
	// Query command flags
	queryID          string
	queryFingerprint string
	querySearch      string
	queryStatus      string
	querySeverity    string
	querySince       string
	queryLimit       int
	queryShowDetails bool
)

// queryCmd represents the query command
var queryCmd = &cobra.Command{
	Use:   "query",
	Short: "Query past incidents",
	Long: `Query and search past incidents from the database.

Query modes:
  • By ID: Get a specific incident by its ID
  • By Fingerprint: Find incident with matching fingerprint
  • By Search: Text-based similarity search
  • List: List recent incidents with optional filters

Examples:
  # Get incident by ID
  incident-triage query --id inc-123

  # Find by fingerprint
  incident-triage query --fingerprint abc123def456

  # Text search
  incident-triage query --search "database timeout"

  # List recent critical incidents
  incident-triage query --severity critical --limit 10

  # List incidents from last 7 days
  incident-triage query --since 7d --limit 20

  # List all active incidents
  incident-triage query --status active

  # Show detailed information
  incident-triage query --id inc-123 --details`,
	RunE: runQuery,
}

func init() {
	queryCmd.Flags().StringVar(&queryID, "id", "", "incident ID to retrieve")
	queryCmd.Flags().StringVar(&queryFingerprint, "fingerprint", "", "alert fingerprint to search")
	queryCmd.Flags().StringVar(&querySearch, "search", "", "text search query")
	queryCmd.Flags().StringVar(&queryStatus, "status", "", "filter by status (active, resolved, etc.)")
	queryCmd.Flags().StringVar(&querySeverity, "severity", "", "filter by severity (critical, high, medium, low)")
	queryCmd.Flags().StringVar(&querySince, "since", "", "filter by time (e.g., 24h, 7d, 30d)")
	queryCmd.Flags().IntVarP(&queryLimit, "limit", "n", 10, "maximum number of results")
	queryCmd.Flags().BoolVarP(&queryShowDetails, "details", "d", false, "show detailed information")
}

func runQuery(cmd *cobra.Command, args []string) error {
	// Load configuration
	cfg, err := loadConfig()
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	// Initialize storage
	var store storage.Storage
	if cfg.Storage.Type == "sqlite" {
		sqliteStore, err := storage.NewSQLiteStorage(cfg.Storage.Path)
		if err != nil {
			return fmt.Errorf("failed to initialize storage: %w", err)
		}
		defer sqliteStore.Close()
		store = sqliteStore
	} else {
		return fmt.Errorf("unsupported storage type: %s", cfg.Storage.Type)
	}

	ctx := context.Background()

	// Query by ID
	if queryID != "" {
		return queryByID(ctx, store, queryID)
	}

	// Query by fingerprint
	if queryFingerprint != "" {
		return queryByFingerprint(ctx, store, queryFingerprint)
	}

	// Query by text search
	if querySearch != "" {
		return queryBySearch(ctx, cfg, store, querySearch)
	}

	// List incidents with filters
	return listIncidents(ctx, store)
}

func queryByID(ctx context.Context, store storage.Storage, id string) error {
	incident, err := store.GetIncident(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to get incident: %w", err)
	}

	return displayIncident(incident, queryShowDetails)
}

func queryByFingerprint(ctx context.Context, store storage.Storage, fingerprint string) error {
	incident, err := store.GetIncidentByFingerprint(ctx, fingerprint)
	if err != nil {
		return fmt.Errorf("failed to find incident: %w", err)
	}

	return displayIncident(incident, queryShowDetails)
}

func queryBySearch(ctx context.Context, cfg *config.Config, store storage.Storage, query string) error {
	// Initialize similarity search
	llmRouter, err := llm.NewRouter(&cfg.LLM)
	if err != nil {
		return fmt.Errorf("failed to initialize LLM: %w", err)
	}

	embedder := similarity.NewEmbedder(llmRouter, cfg.LLM.Providers[0].EmbeddingModel)
	index := similarity.NewIndex(store)
	searcher := similarity.NewSearcher(embedder, index, store)

	// Perform search
	opts := similarity.SearchOptions{
		Limit:             queryLimit,
		MinimumSimilarity: 0.6,
	}

	if queryStatus != "" {
		opts.IncludeStatuses = []string{queryStatus}
	}
	if querySeverity != "" {
		opts.Severity = querySeverity
	}

	if verbose {
		fmt.Fprintf(os.Stderr, "Searching for: %s\n", query)
		fmt.Fprintf(os.Stderr, "Generating embedding...\n")
	}

	results, err := searcher.FindSimilarByQuery(ctx, query, opts)
	if err != nil {
		return fmt.Errorf("search failed: %w", err)
	}

	return displaySearchResults(results)
}

func listIncidents(ctx context.Context, store storage.Storage) error {
	// Build filter options
	opts := storage.ListOptions{
		Limit:     queryLimit,
		SortBy:    "created_at",
		SortOrder: "desc",
	}

	if queryStatus != "" {
		opts.Status = queryStatus
	}
	if querySeverity != "" {
		opts.Severity = querySeverity
	}

	// Parse since duration
	if querySince != "" {
		duration, err := parseDuration(querySince)
		if err != nil {
			return fmt.Errorf("invalid --since value: %w", err)
		}
		since := time.Now().Add(-duration)
		opts.Since = &since
	}

	incidents, err := store.ListIncidents(ctx, opts)
	if err != nil {
		return fmt.Errorf("failed to list incidents: %w", err)
	}

	return displayIncidentList(incidents)
}

func displayIncident(incident *triage.Incident, details bool) error {
	if outputFormat == "json" {
		data, err := json.MarshalIndent(incident, "", "  ")
		if err != nil {
			return err
		}
		fmt.Println(string(data))
		return nil
	}

	// Text format
	fmt.Println("═══════════════════════════════════════════════════════════════")
	fmt.Printf("INCIDENT: %s\n", incident.ID)
	fmt.Println("═══════════════════════════════════════════════════════════════")
	fmt.Println()
	fmt.Printf("Title:       %s\n", incident.Title)
	fmt.Printf("Status:      %s\n", incident.Status)
	fmt.Printf("Severity:    %s\n", incident.Severity)
	fmt.Printf("Fingerprint: %s\n", incident.Fingerprint)
	fmt.Printf("Created:     %s\n", incident.CreatedAt.Format(time.RFC3339))
	fmt.Printf("Updated:     %s\n", incident.UpdatedAt.Format(time.RFC3339))

	if incident.ResolvedAt != nil {
		fmt.Printf("Resolved:    %s\n", incident.ResolvedAt.Format(time.RFC3339))
		duration := incident.ResolvedAt.Sub(incident.CreatedAt)
		fmt.Printf("Duration:    %v\n", duration.Round(time.Minute))
	}

	if len(incident.Tags) > 0 {
		fmt.Printf("Tags:        %s\n", strings.Join(incident.Tags, ", "))
	}

	if incident.AssignedTo != "" {
		fmt.Printf("Assigned:    %s\n", incident.AssignedTo)
	}

	fmt.Println()

	if incident.Description != "" {
		fmt.Println("Description:")
		fmt.Println(incident.Description)
		fmt.Println()
	}

	if details {
		if incident.RootCauseHypothesis != "" {
			fmt.Println("Root Cause:")
			fmt.Printf("  %s (confidence: %.0f%%)\n", incident.RootCauseHypothesis, incident.Confidence*100)
			fmt.Println()
		}

		if incident.Resolution != "" {
			fmt.Println("Resolution:")
			fmt.Println(incident.Resolution)
			fmt.Println()
		}

		if incident.RunbookURL != "" {
			fmt.Printf("Runbook: %s\n", incident.RunbookURL)
			fmt.Println()
		}

		if incident.LogSummary != "" {
			fmt.Println("Log Summary:")
			fmt.Println(incident.LogSummary)
			fmt.Println()
		}
	}

	fmt.Println("═══════════════════════════════════════════════════════════════")

	return nil
}

func displaySearchResults(results []similarity.SearchResult) error {
	if outputFormat == "json" {
		data, err := json.MarshalIndent(results, "", "  ")
		if err != nil {
			return err
		}
		fmt.Println(string(data))
		return nil
	}

	// Text format
	if len(results) == 0 {
		fmt.Println("No matching incidents found.")
		return nil
	}

	fmt.Printf("Found %d matching incident(s):\n\n", len(results))

	for i, result := range results {
		fmt.Printf("%d. %s (%.0f%% similar)\n", i+1, result.Title, result.Similarity*100)
		fmt.Printf("   ID: %s\n", result.ID)
		fmt.Printf("   Status: %s | Severity: %s\n", result.Status, result.Severity)
		fmt.Printf("   Occurred: %s\n", result.OccurredAt.Format("2006-01-02 15:04"))

		if result.RootCause != "" {
			fmt.Printf("   Root Cause: %s\n", result.RootCause)
		}
		if result.Resolution != "" {
			fmt.Printf("   Resolution: %s\n", result.Resolution)
		}
		if result.RelevanceReason != "" {
			fmt.Printf("   Relevance: %s\n", result.RelevanceReason)
		}
		fmt.Println()
	}

	return nil
}

func displayIncidentList(incidents []*triage.Incident) error {
	if outputFormat == "json" {
		data, err := json.MarshalIndent(incidents, "", "  ")
		if err != nil {
			return err
		}
		fmt.Println(string(data))
		return nil
	}

	// Text format
	if len(incidents) == 0 {
		fmt.Println("No incidents found.")
		return nil
	}

	if queryShowDetails {
		// Detailed view
		for _, incident := range incidents {
			if err := displayIncident(incident, true); err != nil {
				return err
			}
			fmt.Println()
		}
		return nil
	}

	// Table view
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "ID\tTITLE\tSTATUS\tSEVERITY\tCREATED\tAGE")
	fmt.Fprintln(w, strings.Repeat("-", 120))

	for _, incident := range incidents {
		age := formatDuration(time.Since(incident.CreatedAt))
		title := incident.Title
		if len(title) > 40 {
			title = title[:37] + "..."
		}

		fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\t%s\n",
			incident.ID,
			title,
			incident.Status,
			incident.Severity,
			incident.CreatedAt.Format("2006-01-02 15:04"),
			age,
		)
	}

	w.Flush()
	fmt.Printf("\nShowing %d incident(s)\n", len(incidents))
	fmt.Println("Use --details to see full information")

	return nil
}

// parseDuration parses duration strings like "24h", "7d", "30d"
func parseDuration(s string) (time.Duration, error) {
	if strings.HasSuffix(s, "d") {
		days := strings.TrimSuffix(s, "d")
		var d int
		if _, err := fmt.Sscanf(days, "%d", &d); err != nil {
			return 0, err
		}
		return time.Duration(d) * 24 * time.Hour, nil
	}
	return time.ParseDuration(s)
}

// formatDuration formats a duration in human-readable form
func formatDuration(d time.Duration) string {
	if d < time.Minute {
		return fmt.Sprintf("%ds", int(d.Seconds()))
	}
	if d < time.Hour {
		return fmt.Sprintf("%dm", int(d.Minutes()))
	}
	if d < 24*time.Hour {
		return fmt.Sprintf("%dh", int(d.Hours()))
	}
	days := int(d.Hours() / 24)
	if days == 1 {
		return "1 day"
	}
	return fmt.Sprintf("%d days", days)
}
