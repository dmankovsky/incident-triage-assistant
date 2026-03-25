// Package triage provides the core triage engine and related types
package triage

import (
	"time"

	"github.com/dmankovsky/incident-triage-assistant/internal/alert"
	"github.com/dmankovsky/incident-triage-assistant/internal/storage"
)

// Incident is an alias for storage.Incident
type Incident = storage.Incident

// TriageConfig configures the triage engine behavior
type TriageConfig struct {
	// Enable similarity search
	EnableSimilaritySearch bool

	// Number of similar incidents to retrieve
	SimilarIncidentLimit int

	// Minimum similarity threshold (0.0 to 1.0)
	MinimumSimilarity float64

	// Enable metric enrichment
	EnableMetricEnrichment bool

	// Enable log enrichment
	EnableLogEnrichment bool

	// Maximum time to spend on triage
	MaxProcessingTime time.Duration

	// LLM parameters
	LLMMaxTokens    int
	LLMTemperature  float32

	// Auto-tagging
	EnableAutoTagging bool

	// Generate runbook suggestions
	EnableRunbookSuggestions bool
}

// Stage represents a stage in the processing pipeline
type Stage interface {
	Name() string
	Execute(ctx *Context) error
}

// Context holds the processing context for the pipeline
type Context struct {
	Alert           *alert.Alert
	EnrichedAlert   *alert.EnrichedAlert
	Embedding       []float32
	SimilarIncidents []SimilarIncident
	RootCauseHypothesis string
	Confidence      float64
	Recommendations []Recommendation
	Tags            []string
	Errors          []error
	Metadata        map[string]interface{}
	StartTime       time.Time
}
