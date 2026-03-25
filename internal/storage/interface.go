// Package storage provides data persistence interfaces and implementations
package storage

import (
	"context"
	"errors"
	"time"
)

// Common errors
var (
	ErrNotFound = errors.New("not found")
)

// Storage defines the interface for incident storage
type Storage interface {
	// Incident operations
	SaveIncident(ctx context.Context, incident *Incident) error
	GetIncident(ctx context.Context, id string) (*Incident, error)
	GetIncidentByFingerprint(ctx context.Context, fingerprint string) (*Incident, error)
	UpdateIncident(ctx context.Context, incident *Incident) error
	ListIncidents(ctx context.Context, opts ListOptions) ([]*Incident, error)
	DeleteIncident(ctx context.Context, id string) error

	// Embedding operations
	SaveEmbedding(ctx context.Context, incidentID string, embedding []float32, model string) error
	GetEmbedding(ctx context.Context, incidentID string) ([]float32, error)
	DeleteEmbedding(ctx context.Context, incidentID string) error

	// Similarity operations
	SaveSimilarIncidents(ctx context.Context, incidentID string, similar []SimilarIncident) error
	GetSimilarIncidents(ctx context.Context, incidentID string) ([]SimilarIncident, error)
	SearchSimilar(ctx context.Context, embedding []float32, limit int, threshold float64) ([]SimilarityResult, error)

	// Statistics
	GetStats(ctx context.Context) (*Stats, error)

	// Health and maintenance
	HealthCheck(ctx context.Context) error
	Close() error
}

// ListOptions configures incident listing
type ListOptions struct {
	Status    string
	Severity  string
	Since     time.Time
	Until     time.Time
	Tags      []string
	Limit     int
	Offset    int
	SortBy    string // created_at, updated_at, severity
	SortOrder string // asc, desc
}

// SimilarityResult represents a similarity search result
type SimilarityResult struct {
	IncidentID string
	Similarity float64
	Incident   *Incident
}

// Stats represents storage statistics
type Stats struct {
	TotalIncidents     int
	ActiveIncidents    int
	ResolvedIncidents  int
	TotalEmbeddings    int
	OldestIncident     time.Time
	NewestIncident     time.Time
	IncidentsBySeverity map[string]int
}

// EmbeddingRecord represents a stored embedding
type EmbeddingRecord struct {
	IncidentID string
	Embedding  []float32
	Model      string
	CreatedAt  time.Time
}
