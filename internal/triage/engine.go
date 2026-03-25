// Package triage provides the core incident triage engine
package triage

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/dmankovsky/incident-triage-assistant/internal/alert"
	"github.com/dmankovsky/incident-triage-assistant/internal/config"
	"github.com/dmankovsky/incident-triage-assistant/internal/llm"
	"github.com/dmankovsky/incident-triage-assistant/internal/logs"
	"github.com/dmankovsky/incident-triage-assistant/internal/similarity"
	"github.com/dmankovsky/incident-triage-assistant/internal/storage"
	pkgerrors "github.com/dmankovsky/incident-triage-assistant/pkg/errors"
	"github.com/dmankovsky/incident-triage-assistant/pkg/metrics"
)

// Engine orchestrates the incident triage process
type Engine struct {
	config          *config.TriageConfig
	llmRouter       *llm.Router
	storage         storage.Storage
	similaritySearch *similarity.Searcher
	prometheusClient *metrics.Client
	lokiClient      *logs.Client
	alertParser     *alert.Parser
	alertEnricher   *alert.Enricher
	logCorrelator   *logs.Correlator
}

// NewEngine creates a new triage engine
func NewEngine(
	cfg *config.TriageConfig,
	llmRouter *llm.Router,
	store storage.Storage,
	searcher *similarity.Searcher,
	promClient *metrics.Client,
	lokiClient *logs.Client,
) *Engine {
	return &Engine{
		config:           cfg,
		llmRouter:        llmRouter,
		storage:          store,
		similaritySearch: searcher,
		prometheusClient: promClient,
		lokiClient:       lokiClient,
		alertParser:      alert.NewParser(),
		alertEnricher:    alert.NewEnricher(promClient),
		logCorrelator:    logs.NewCorrelator(lokiClient),
	}
}

// Analyze performs complete incident triage
func (e *Engine) Analyze(ctx context.Context, alertData *alert.Alert) (*TriageReport, error) {
	startTime := time.Now()

	// Create context with timeout
	ctx, cancel := context.WithTimeout(ctx, e.config.MaxProcessingTime)
	defer cancel()

	// Create pipeline
	pipeline := NewPipeline(e)

	// Execute pipeline
	pipelineCtx := &PipelineContext{
		Alert:     alertData,
		StartTime: startTime,
		Metadata:  make(map[string]interface{}),
	}

	if err := pipeline.Execute(ctx, pipelineCtx); err != nil {
		return nil, fmt.Errorf("pipeline execution failed: %w", err)
	}

	// Generate final report
	report := e.generateReport(pipelineCtx, startTime)

	// Save incident to storage
	if err := e.saveIncident(ctx, report); err != nil {
		log.Printf("Warning: failed to save incident: %v", err)
		// Don't fail the entire analysis if storage fails
	}

	return report, nil
}

// AnalyzeBatch analyzes multiple alerts in batch
func (e *Engine) AnalyzeBatch(ctx context.Context, alerts []*alert.Alert) ([]*TriageReport, error) {
	reports := make([]*TriageReport, 0, len(alerts))
	errors := make([]error, 0)

	for i, alertData := range alerts {
		report, err := e.Analyze(ctx, alertData)
		if err != nil {
			log.Printf("Failed to analyze alert %d: %v", i, err)
			errors = append(errors, err)
			continue
		}
		reports = append(reports, report)
	}

	if len(errors) > 0 && len(reports) == 0 {
		return nil, fmt.Errorf("all alerts failed to analyze")
	}

	return reports, nil
}

// GetIncident retrieves a stored incident
func (e *Engine) GetIncident(ctx context.Context, incidentID string) (*Incident, error) {
	return e.storage.GetIncident(ctx, incidentID)
}

// ListIncidents lists incidents with filtering
func (e *Engine) ListIncidents(ctx context.Context, opts storage.ListOptions) ([]*Incident, error) {
	return e.storage.ListIncidents(ctx, opts)
}

// UpdateIncident updates an existing incident
func (e *Engine) UpdateIncident(ctx context.Context, incident *Incident) error {
	return e.storage.UpdateIncident(ctx, incident)
}

// SearchSimilar searches for similar incidents
func (e *Engine) SearchSimilar(ctx context.Context, query string, opts similarity.SearchOptions) ([]similarity.SearchResult, error) {
	return e.similaritySearch.FindSimilarByQuery(ctx, query, opts)
}

// GetStats retrieves storage statistics
func (e *Engine) GetStats(ctx context.Context) (*storage.Stats, error) {
	return e.storage.GetStats(ctx)
}

// saveIncident saves the incident to storage
func (e *Engine) saveIncident(ctx context.Context, report *TriageReport) error {
	// Check if incident with same fingerprint already exists
	var existingIncident *Incident
	if report.Alert.Fingerprint != "" {
		existing, err := e.storage.GetIncidentByFingerprint(ctx, report.Alert.Fingerprint)
		if err == nil {
			existingIncident = existing
		} else if err != pkgerrors.ErrNotFound {
			return fmt.Errorf("failed to check for existing incident: %w", err)
		}
	}

	// Create incident from report
	incident := &Incident{
		ID:                  report.IncidentID,
		AlertID:             report.Alert.ID,
		Fingerprint:         report.Alert.Fingerprint,
		Title:               extractTitle(report),
		Description:         extractDescription(report),
		Severity:            report.Alert.Severity(),
		Status:              "active",
		CreatedAt:           report.CreatedAt,
		UpdatedAt:           report.CreatedAt,
		AlertData:           report.Alert,
		RootCauseHypothesis: report.RootCauseHypothesis,
		Confidence:          report.Confidence,
		Tags:                report.Tags,
	}

	// Add enriched data
	if report.EnrichedData != nil {
		incident.LogSummary = extractLogSummary(report.EnrichedData.Logs)
		incident.MetricSnapshot = report.EnrichedData.Metrics
	}

	// If incident exists, update it; otherwise create new
	if existingIncident != nil {
		incident.ID = existingIncident.ID
		incident.CreatedAt = existingIncident.CreatedAt
		return e.storage.UpdateIncident(ctx, incident)
	}

	return e.storage.SaveIncident(ctx, incident)
}

// generateReport creates the final triage report
func (e *Engine) generateReport(pipelineCtx *PipelineContext, startTime time.Time) *TriageReport {
	report := &TriageReport{
		ID:                  generateReportID(),
		IncidentID:          generateIncidentID(pipelineCtx.Alert),
		Alert:               pipelineCtx.Alert,
		EnrichedData:        pipelineCtx.EnrichedAlert,
		SimilarIncidents:    pipelineCtx.SimilarIncidents,
		RootCauseHypothesis: pipelineCtx.RootCauseHypothesis,
		Confidence:          pipelineCtx.Confidence,
		Recommendations:     pipelineCtx.Recommendations,
		AffectedComponents:  pipelineCtx.AffectedComponents,
		ImpactAssessment:    pipelineCtx.ImpactAssessment,
		RunbookSuggestions:  pipelineCtx.RunbookSuggestions,
		Summary:             pipelineCtx.Summary,
		Tags:                pipelineCtx.Tags,
		CreatedAt:           startTime,
		ProcessingDuration:  time.Since(startTime),
		LLMProvider:         pipelineCtx.LLMProvider,
		EmbeddingModel:      pipelineCtx.EmbeddingModel,
	}

	return report
}

// Helper functions

func generateReportID() string {
	return fmt.Sprintf("report-%d", time.Now().UnixNano())
}

func generateIncidentID(a *alert.Alert) string {
	if a.ID != "" {
		return fmt.Sprintf("inc-%s", a.ID)
	}
	return fmt.Sprintf("inc-%d", time.Now().UnixNano())
}

func extractTitle(report *TriageReport) string {
	if summary := report.Alert.Summary(); summary != "" {
		return summary
	}
	if report.Alert.AlertName() != "" {
		return fmt.Sprintf("%s Alert", report.Alert.AlertName())
	}
	return "Untitled Incident"
}

func extractDescription(report *TriageReport) string {
	if desc := report.Alert.Description(); desc != "" {
		return desc
	}
	if summary := report.Alert.Summary(); summary != "" {
		return summary
	}
	return ""
}

func extractLogSummary(logEntries []alert.LogEntry) string {
	if len(logEntries) == 0 {
		return ""
	}

	// Take first few log lines as summary
	summary := ""
	for i := 0; i < len(logEntries) && i < 5; i++ {
		summary += logEntries[i].Line + "\n"
	}

	return summary
}
