// Package storage provides data persistence interfaces and implementations
package storage

import (
	"time"

	"github.com/dmankovsky/incident-triage-assistant/internal/alert"
)

// Incident represents a stored incident
type Incident struct {
	ID                   string                 `json:"id"`
	AlertID              string                 `json:"alertId"`
	Fingerprint          string                 `json:"fingerprint"`
	Title                string                 `json:"title"`
	Description          string                 `json:"description"`
	Severity             string                 `json:"severity"`
	Status               string                 `json:"status"` // active, resolved, acknowledged
	CreatedAt            time.Time              `json:"createdAt"`
	UpdatedAt            time.Time              `json:"updatedAt"`
	ResolvedAt           *time.Time             `json:"resolvedAt,omitempty"`
	AlertData            *alert.Alert           `json:"alertData"`
	LogSummary           string                 `json:"logSummary,omitempty"`
	MetricSnapshot       []alert.MetricSnapshot `json:"metricSnapshot,omitempty"`
	RootCauseHypothesis  string                 `json:"rootCauseHypothesis,omitempty"`
	Confidence           float64                `json:"confidence"`
	Tags                 []string               `json:"tags"`
	AssignedTo           string                 `json:"assignedTo,omitempty"`
	RunbookURL           string                 `json:"runbookUrl,omitempty"`
	Resolution           string                 `json:"resolution,omitempty"`
	PostmortemURL        string                 `json:"postmortemUrl,omitempty"`
}

// SimilarIncident represents a similar past incident
type SimilarIncident struct {
	IncidentID       string         `json:"incidentId"`
	Fingerprint      string         `json:"fingerprint"`
	Title            string         `json:"title"`
	Description      string         `json:"description"`
	Similarity       float64        `json:"similarity"` // 0.0 to 1.0
	RootCause        string         `json:"rootCause,omitempty"`
	Resolution       string         `json:"resolution,omitempty"`
	ResolutionTime   *time.Duration `json:"resolutionTime,omitempty"`
	OccurredAt       time.Time      `json:"occurredAt"`
	RelevanceReason  string         `json:"relevanceReason,omitempty"`
}
