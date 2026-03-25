package triage

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strings"
	"text/template"
	"time"

	"github.com/dmankovsky/incident-triage-assistant/internal/alert"
	"github.com/dmankovsky/incident-triage-assistant/internal/llm"
	"github.com/dmankovsky/incident-triage-assistant/internal/logs"
	"github.com/dmankovsky/incident-triage-assistant/internal/similarity"
)

// Pipeline represents the triage processing pipeline
type Pipeline struct {
	engine *Engine
	stages []PipelineStage
}

// PipelineStage represents a stage in the pipeline
type PipelineStage interface {
	Name() string
	Execute(ctx context.Context, pctx *PipelineContext) error
	IsOptional() bool
}

// PipelineContext holds the state throughout the pipeline
type PipelineContext struct {
	// Input
	Alert *alert.Alert

	// Stage outputs
	EnrichedAlert        *alert.EnrichedAlert
	Embedding            []float32
	SimilarIncidents     []SimilarIncident
	RootCauseHypothesis  string
	Confidence           float64
	Recommendations      []Recommendation
	AffectedComponents   []string
	ImpactAssessment     *ImpactAssessment
	RunbookSuggestions   []RunbookSuggestion
	Summary              string
	Tags                 []string

	// Metadata
	LLMProvider      string
	EmbeddingModel   string
	Errors           []error
	Metadata         map[string]interface{}
	StartTime        time.Time
}

// NewPipeline creates a new processing pipeline
func NewPipeline(engine *Engine) *Pipeline {
	p := &Pipeline{
		engine: engine,
	}

	// Build pipeline stages
	p.stages = []PipelineStage{
		&ValidateAlertStage{},
		&EnrichMetricsStage{engine: engine},
		&EnrichLogsStage{engine: engine},
		&GenerateEmbeddingStage{engine: engine},
		&FindSimilarStage{engine: engine},
		&AnalyzeRootCauseStage{engine: engine},
		&GenerateRecommendationsStage{engine: engine},
		&GenerateTagsStage{engine: engine},
	}

	return p
}

// Execute runs the pipeline
func (p *Pipeline) Execute(ctx context.Context, pctx *PipelineContext) error {
	for _, stage := range p.stages {
		// Check context cancellation
		select {
		case <-ctx.Done():
			return fmt.Errorf("pipeline cancelled: %w", ctx.Err())
		default:
		}

		// Execute stage
		log.Printf("Executing stage: %s", stage.Name())
		err := stage.Execute(ctx, pctx)

		if err != nil {
			// If stage is optional, log and continue
			if stage.IsOptional() {
				log.Printf("Optional stage %s failed: %v", stage.Name(), err)
				pctx.Errors = append(pctx.Errors, err)
				continue
			}

			// Required stage failed
			return fmt.Errorf("stage %s failed: %w", stage.Name(), err)
		}
	}

	return nil
}

// Stage 1: Validate Alert
type ValidateAlertStage struct{}

func (s *ValidateAlertStage) Name() string       { return "ValidateAlert" }
func (s *ValidateAlertStage) IsOptional() bool   { return false }

func (s *ValidateAlertStage) Execute(ctx context.Context, pctx *PipelineContext) error {
	parser := alert.NewParser()
	parser.NormalizeAlert(pctx.Alert)
	return parser.ValidateAlert(pctx.Alert)
}

// Stage 2: Enrich with Metrics
type EnrichMetricsStage struct {
	engine *Engine
}

func (s *EnrichMetricsStage) Name() string     { return "EnrichMetrics" }
func (s *EnrichMetricsStage) IsOptional() bool { return true }

func (s *EnrichMetricsStage) Execute(ctx context.Context, pctx *PipelineContext) error {
	if !s.engine.config.EnableMetricEnrichment {
		return nil
	}

	if s.engine.prometheusClient == nil {
		return nil // Prometheus not configured
	}

	enrichCfg := alert.EnrichmentConfig{
		MetricLookback:  s.engine.config.MetricLookback,
		MaxMetricPoints: 100,
	}

	enriched, err := s.engine.alertEnricher.EnrichWithMetrics(ctx, pctx.Alert, enrichCfg)
	if err != nil {
		return err
	}

	pctx.EnrichedAlert = enriched
	return nil
}

// Stage 3: Enrich with Logs
type EnrichLogsStage struct {
	engine *Engine
}

func (s *EnrichLogsStage) Name() string     { return "EnrichLogs" }
func (s *EnrichLogsStage) IsOptional() bool { return true }

func (s *EnrichLogsStage) Execute(ctx context.Context, pctx *PipelineContext) error {
	if !s.engine.config.EnableLogEnrichment {
		return nil
	}

	if s.engine.lokiClient == nil {
		return nil // Loki not configured
	}

	opts := logs.CorrelateOptions{
		LookbackDuration: s.engine.config.LogLookback,
		MaxEntries:       s.engine.config.MaxLogEntries,
		IncludeErrors:    true,
	}

	logEntries, err := s.engine.logCorrelator.CorrelateWithAlert(ctx, pctx.Alert, opts)
	if err != nil {
		return err
	}

	// Add logs to enriched alert
	if pctx.EnrichedAlert == nil {
		pctx.EnrichedAlert = &alert.EnrichedAlert{
			Alert:      pctx.Alert,
			EnrichedAt: time.Now(),
		}
	}

	pctx.EnrichedAlert.Logs = logEntries
	return nil
}

// Stage 4: Generate Embedding
type GenerateEmbeddingStage struct {
	engine *Engine
}

func (s *GenerateEmbeddingStage) Name() string     { return "GenerateEmbedding" }
func (s *GenerateEmbeddingStage) IsOptional() bool { return true }

func (s *GenerateEmbeddingStage) Execute(ctx context.Context, pctx *PipelineContext) error {
	if !s.engine.config.EnableSimilaritySearch {
		return nil
	}

	// Create temporary incident for embedding
	tempIncident := &Incident{
		Title:       pctx.Alert.Summary(),
		Description: pctx.Alert.Description(),
		AlertData:   pctx.Alert,
		Tags:        extractInitialTags(pctx.Alert),
	}

	// Add log summary if available
	if pctx.EnrichedAlert != nil && len(pctx.EnrichedAlert.Logs) > 0 {
		tempIncident.LogSummary = buildLogSummary(pctx.EnrichedAlert.Logs)
	}

	// Index the incident (generates and stores embedding)
	if err := s.engine.similaritySearch.IndexIncident(ctx, tempIncident); err != nil {
		return err
	}

	pctx.EmbeddingModel = "embedding-generated"
	return nil
}

// Stage 5: Find Similar Incidents
type FindSimilarStage struct {
	engine *Engine
}

func (s *FindSimilarStage) Name() string     { return "FindSimilar" }
func (s *FindSimilarStage) IsOptional() bool { return true }

func (s *FindSimilarStage) Execute(ctx context.Context, pctx *PipelineContext) error {
	if !s.engine.config.EnableSimilaritySearch {
		return nil
	}

	// Create temporary incident for similarity search
	tempIncident := &Incident{
		Title:       pctx.Alert.Summary(),
		Description: pctx.Alert.Description(),
		AlertData:   pctx.Alert,
		Tags:        extractInitialTags(pctx.Alert),
	}

	if pctx.EnrichedAlert != nil && len(pctx.EnrichedAlert.Logs) > 0 {
		tempIncident.LogSummary = buildLogSummary(pctx.EnrichedAlert.Logs)
	}

	opts := similarity.SearchOptions{
		Limit:             s.engine.config.SimilarIncidentLimit,
		MinimumSimilarity: 0.7, // Use config or default
		IncludeStatuses:   []string{"resolved"}, // Only resolved incidents
	}

	similar, err := s.engine.similaritySearch.FindSimilarIncidents(ctx, tempIncident, opts)
	if err != nil {
		return err
	}

	// Convert storage.SimilarIncident to local SimilarIncident type
	convertedSimilar := make([]SimilarIncident, len(similar))
	for i, s := range similar {
		convertedSimilar[i] = SimilarIncident{
			ID:             s.IncidentID,
			Title:          s.Title,
			Similarity:     s.Similarity,
			OccurredAt:     s.OccurredAt,
			RootCause:      s.RootCause,
			Resolution:     s.Resolution,
			ResolutionTime: s.ResolutionTime,
			RelevanceReason: s.RelevanceReason,
		}
	}

	pctx.SimilarIncidents = convertedSimilar
	return nil
}

// Stage 6: Analyze Root Cause
type AnalyzeRootCauseStage struct {
	engine *Engine
}

func (s *AnalyzeRootCauseStage) Name() string     { return "AnalyzeRootCause" }
func (s *AnalyzeRootCauseStage) IsOptional() bool { return false }

func (s *AnalyzeRootCauseStage) Execute(ctx context.Context, pctx *PipelineContext) error {
	// Build prompt from template
	prompt, err := s.buildRootCausePrompt(pctx)
	if err != nil {
		return fmt.Errorf("failed to build prompt: %w", err)
	}

	// Call LLM
	req := llm.CompletionRequest{
		Prompt:      prompt,
		MaxTokens:   2048,
		Temperature: 0.3,
	}

	resp, err := s.engine.llmRouter.Complete(ctx, req)
	if err != nil {
		return fmt.Errorf("LLM completion failed: %w", err)
	}

	pctx.LLMProvider = resp.Provider

	// Parse LLM response (expecting JSON)
	var analysis RootCauseAnalysis
	if err := json.Unmarshal([]byte(resp.Text), &analysis); err != nil {
		// If JSON parsing fails, use text as-is
		pctx.RootCauseHypothesis = resp.Text
		pctx.Confidence = 0.5
		return nil
	}

	// Extract analysis results
	pctx.RootCauseHypothesis = analysis.RootCause
	pctx.Confidence = analysis.Confidence
	pctx.AffectedComponents = analysis.AffectedComponents

	if analysis.Impact != nil {
		pctx.ImpactAssessment = analysis.Impact
	}

	return nil
}

func (s *AnalyzeRootCauseStage) buildRootCausePrompt(pctx *PipelineContext) (string, error) {
	// Load template
	tmplPath := "./internal/llm/prompts/root_cause.tmpl"
	tmplContent, err := os.ReadFile(tmplPath)
	if err != nil {
		// Use inline template if file not found
		return s.buildInlinePrompt(pctx), nil
	}

	tmpl, err := template.New("root_cause").Parse(string(tmplContent))
	if err != nil {
		return "", err
	}

	// Prepare template data
	data := map[string]interface{}{
		"Alert":            pctx.Alert,
		"Metrics":          []alert.MetricSnapshot{},
		"Logs":             []alert.LogEntry{},
		"SimilarIncidents": pctx.SimilarIncidents,
	}

	if pctx.EnrichedAlert != nil {
		data["Metrics"] = pctx.EnrichedAlert.Metrics
		data["Logs"] = pctx.EnrichedAlert.Logs
	}

	// Execute template
	var buf strings.Builder
	if err := tmpl.Execute(&buf, data); err != nil {
		return "", err
	}

	return buf.String(), nil
}

func (s *AnalyzeRootCauseStage) buildInlinePrompt(pctx *PipelineContext) string {
	prompt := fmt.Sprintf(`Analyze this incident and provide a root cause hypothesis.

Alert: %s
Severity: %s
Service: %s
Description: %s

`, pctx.Alert.AlertName(), pctx.Alert.Severity(), pctx.Alert.Service(), pctx.Alert.Description())

	if pctx.EnrichedAlert != nil && len(pctx.EnrichedAlert.Logs) > 0 {
		prompt += fmt.Sprintf("Recent Logs (%d entries):\n", len(pctx.EnrichedAlert.Logs))
		for i := 0; i < len(pctx.EnrichedAlert.Logs) && i < 10; i++ {
			prompt += fmt.Sprintf("- %s\n", pctx.EnrichedAlert.Logs[i].Line)
		}
		prompt += "\n"
	}

	if len(pctx.SimilarIncidents) > 0 {
		prompt += "Similar Past Incidents:\n"
		for i, sim := range pctx.SimilarIncidents {
			if i >= 3 {
				break
			}
			prompt += fmt.Sprintf("- %s (%.0f%% similar)\n", sim.Title, sim.Similarity*100)
			if sim.RootCause != "" {
				prompt += fmt.Sprintf("  Root Cause: %s\n", sim.RootCause)
			}
			if sim.Resolution != "" {
				prompt += fmt.Sprintf("  Resolution: %s\n", sim.Resolution)
			}
		}
		prompt += "\n"
	}

	prompt += `Please provide your analysis in JSON format:
{
  "root_cause": "your hypothesis",
  "confidence": 0.85,
  "evidence": ["key evidence points"],
  "affected_components": ["component1", "component2"],
  "impact": {
    "severity": "critical",
    "affected_users": "estimate",
    "business_impact": "description"
  }
}`

	return prompt
}

// Stage 7: Generate Recommendations
type GenerateRecommendationsStage struct {
	engine *Engine
}

func (s *GenerateRecommendationsStage) Name() string     { return "GenerateRecommendations" }
func (s *GenerateRecommendationsStage) IsOptional() bool { return true }

func (s *GenerateRecommendationsStage) Execute(ctx context.Context, pctx *PipelineContext) error {
	recommendations := []Recommendation{}

	// Add recommendations from similar incidents
	for i, sim := range pctx.SimilarIncidents {
		if i >= 3 {
			break
		}

		if sim.Resolution != "" {
			recommendations = append(recommendations, Recommendation{
				Priority:  i + 1,
				Action:    sim.Resolution,
				Rationale: fmt.Sprintf("Worked for similar incident (%.0f%% match)", sim.Similarity*100),
			})
		}
	}

	// Add generic recommendations based on severity
	if pctx.Alert.Severity() == "critical" {
		recommendations = append(recommendations, Recommendation{
			Priority:  len(recommendations) + 1,
			Action:    "Escalate to on-call engineer",
			Rationale: "Critical severity requires immediate attention",
		})
	}

	pctx.Recommendations = recommendations
	return nil
}

// Stage 8: Generate Tags
type GenerateTagsStage struct {
	engine *Engine
}

func (s *GenerateTagsStage) Name() string     { return "GenerateTags" }
func (s *GenerateTagsStage) IsOptional() bool { return true }

func (s *GenerateTagsStage) Execute(ctx context.Context, pctx *PipelineContext) error {
	if !s.engine.config.EnableAutoTagging {
		return nil
	}

	tags := extractInitialTags(pctx.Alert)

	// Add component tags
	for _, component := range pctx.AffectedComponents {
		tags = append(tags, strings.ToLower(component))
	}

	// Deduplicate
	pctx.Tags = deduplicateTags(tags)
	return nil
}

// Helper types and functions

type RootCauseAnalysis struct {
	RootCause          string              `json:"root_cause"`
	Confidence         float64             `json:"confidence"`
	Evidence           []string            `json:"evidence"`
	AffectedComponents []string            `json:"affected_components"`
	Impact             *ImpactAssessment   `json:"impact"`
}

func extractInitialTags(a *alert.Alert) []string {
	tags := []string{}

	// Add severity
	if severity := a.Severity(); severity != "" && severity != "unknown" {
		tags = append(tags, severity)
	}

	// Add service
	if service := a.Service(); service != "" && service != "unknown" {
		tags = append(tags, service)
	}

	// Add alert name
	if name := a.AlertName(); name != "" && name != "unknown" {
		tags = append(tags, strings.ToLower(name))
	}

	return tags
}

func deduplicateTags(tags []string) []string {
	seen := make(map[string]bool)
	result := []string{}

	for _, tag := range tags {
		lower := strings.ToLower(tag)
		if !seen[lower] {
			seen[lower] = true
			result = append(result, lower)
		}
	}

	return result
}

func buildLogSummary(logs []alert.LogEntry) string {
	if len(logs) == 0 {
		return ""
	}

	summary := ""
	for i := 0; i < len(logs) && i < 10; i++ {
		summary += logs[i].Line + "\n"
	}

	return summary
}
