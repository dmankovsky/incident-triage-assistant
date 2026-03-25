package cli

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"github.com/dmankovsky/incident-triage-assistant/internal/storage"
	"github.com/dmankovsky/incident-triage-assistant/internal/triage"
)

var (
	// Export command flags
	exportOutput     string
	exportFormat     string
	exportSince      string
	exportStatus     string
	exportSeverity   string
	exportIncludeAll bool
)

// exportCmd represents the export command
var exportCmd = &cobra.Command{
	Use:   "export",
	Short: "Export incidents to file",
	Long: `Export incidents from the database to various formats.

Supported formats:
  • json: JSON array of incidents
  • jsonl: JSON Lines (one incident per line)
  • csv: Comma-separated values

Examples:
  # Export all incidents to JSON
  incident-triage export --output incidents.json

  # Export last 7 days to CSV
  incident-triage export --since 7d --format csv --output incidents.csv

  # Export only resolved incidents
  incident-triage export --status resolved --output resolved.json

  # Export critical incidents from last 30 days
  incident-triage export --severity critical --since 30d --output critical.json`,
	RunE: runExport,
}

func init() {
	exportCmd.Flags().StringVarP(&exportOutput, "output", "o", "", "output file (required)")
	exportCmd.Flags().StringVarP(&exportFormat, "format", "f", "json", "export format (json, jsonl, csv)")
	exportCmd.Flags().StringVar(&exportSince, "since", "", "export incidents since duration (e.g., 24h, 7d, 30d)")
	exportCmd.Flags().StringVar(&exportStatus, "status", "", "filter by status")
	exportCmd.Flags().StringVar(&exportSeverity, "severity", "", "filter by severity")
	exportCmd.Flags().BoolVar(&exportIncludeAll, "all", false, "include all fields (default: summary only)")

	exportCmd.MarkFlagRequired("output")
}

func runExport(cmd *cobra.Command, args []string) error {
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

	// Build query options
	opts := storage.ListOptions{
		Limit:     0, // No limit - export all
		SortBy:    "created_at",
		SortOrder: "asc",
	}

	if exportStatus != "" {
		opts.Status = exportStatus
	}
	if exportSeverity != "" {
		opts.Severity = exportSeverity
	}

	// Parse since duration
	if exportSince != "" {
		duration, err := parseDuration(exportSince)
		if err != nil {
			return fmt.Errorf("invalid --since value: %w", err)
		}
		since := time.Now().Add(-duration)
		opts.Since = &since
	}

	// Fetch incidents
	if verbose {
		fmt.Fprintf(os.Stderr, "Fetching incidents...\n")
	}

	incidents, err := store.ListIncidents(ctx, opts)
	if err != nil {
		return fmt.Errorf("failed to list incidents: %w", err)
	}

	if len(incidents) == 0 {
		fmt.Fprintln(os.Stderr, "No incidents found matching criteria")
		return nil
	}

	if verbose {
		fmt.Fprintf(os.Stderr, "Exporting %d incident(s) to %s...\n", len(incidents), exportOutput)
	}

	// Export to file
	switch exportFormat {
	case "json":
		err = exportJSON(incidents, exportOutput)
	case "jsonl":
		err = exportJSONL(incidents, exportOutput)
	case "csv":
		err = exportCSV(incidents, exportOutput)
	default:
		return fmt.Errorf("unsupported export format: %s (use: json, jsonl, csv)", exportFormat)
	}

	if err != nil {
		return fmt.Errorf("export failed: %w", err)
	}

	fmt.Fprintf(os.Stderr, "✓ Exported %d incident(s) to %s\n", len(incidents), exportOutput)
	return nil
}

func exportJSON(incidents []*triage.Incident, filename string) error {
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")

	if exportIncludeAll {
		return encoder.Encode(incidents)
	}

	// Export summary version
	summaries := make([]map[string]interface{}, len(incidents))
	for i, inc := range incidents {
		summaries[i] = incidentSummary(inc)
	}

	return encoder.Encode(summaries)
}

func exportJSONL(incidents []*triage.Incident, filename string) error {
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	encoder := json.NewEncoder(file)

	for _, inc := range incidents {
		var data interface{}
		if exportIncludeAll {
			data = inc
		} else {
			data = incidentSummary(inc)
		}

		if err := encoder.Encode(data); err != nil {
			return err
		}
	}

	return nil
}

func exportCSV(incidents []*triage.Incident, filename string) error {
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	// Write header
	header := []string{
		"ID",
		"Title",
		"Status",
		"Severity",
		"Created",
		"Updated",
		"Resolved",
		"Duration",
		"Fingerprint",
		"RootCause",
		"Resolution",
		"Tags",
	}

	if err := writer.Write(header); err != nil {
		return err
	}

	// Write rows
	for _, inc := range incidents {
		resolved := ""
		duration := ""
		if inc.ResolvedAt != nil {
			resolved = inc.ResolvedAt.Format(time.RFC3339)
			duration = inc.ResolvedAt.Sub(inc.CreatedAt).String()
		}

		row := []string{
			inc.ID,
			inc.Title,
			inc.Status,
			inc.Severity,
			inc.CreatedAt.Format(time.RFC3339),
			inc.UpdatedAt.Format(time.RFC3339),
			resolved,
			duration,
			inc.Fingerprint,
			inc.RootCauseHypothesis,
			inc.Resolution,
			strings.Join(inc.Tags, ";"),
		}

		if err := writer.Write(row); err != nil {
			return err
		}
	}

	return nil
}

func incidentSummary(inc *triage.Incident) map[string]interface{} {
	summary := map[string]interface{}{
		"id":          inc.ID,
		"title":       inc.Title,
		"status":      inc.Status,
		"severity":    inc.Severity,
		"fingerprint": inc.Fingerprint,
		"created_at":  inc.CreatedAt,
		"updated_at":  inc.UpdatedAt,
	}

	if inc.ResolvedAt != nil {
		summary["resolved_at"] = inc.ResolvedAt
		summary["duration"] = inc.ResolvedAt.Sub(inc.CreatedAt).String()
	}

	if inc.RootCauseHypothesis != "" {
		summary["root_cause"] = inc.RootCauseHypothesis
		summary["confidence"] = inc.Confidence
	}

	if inc.Resolution != "" {
		summary["resolution"] = inc.Resolution
	}

	if len(inc.Tags) > 0 {
		summary["tags"] = inc.Tags
	}

	return summary
}
