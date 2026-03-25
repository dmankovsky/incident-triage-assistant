package similarity

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/dmankovsky/incident-triage-assistant/internal/storage"
)

// Searcher combines embedding generation and similarity search
type Searcher struct {
	embedder *Embedder
	index    *Index
	storage  storage.Storage
}

// NewSearcher creates a new similarity searcher
func NewSearcher(embedder *Embedder, index *Index, store storage.Storage) *Searcher {
	return &Searcher{
		embedder: embedder,
		index:    index,
		storage:  store,
	}
}

// SearchOptions configures similarity search
type SearchOptions struct {
	// Maximum number of results to return
	Limit int

	// Minimum similarity threshold (0.0 to 1.0)
	MinimumSimilarity float64

	// Include incidents with specific statuses
	IncludeStatuses []string

	// Exclude incidents with specific statuses
	ExcludeStatuses []string

	// Filter by severity
	Severity string
}

// DefaultSearchOptions returns default search options
func DefaultSearchOptions() SearchOptions {
	return SearchOptions{
		Limit:             5,
		MinimumSimilarity: 0.7,
		IncludeStatuses:   []string{"resolved"}, // Only search resolved incidents by default
	}
}

// FindSimilarIncidents finds similar incidents to a given incident
func (s *Searcher) FindSimilarIncidents(ctx context.Context, incident *storage.Incident, opts SearchOptions) ([]storage.SimilarIncident, error) {
	// Generate embedding for the incident
	embedding, err := s.embedder.GenerateIncidentEmbedding(ctx, incident)
	if err != nil {
		return nil, fmt.Errorf("failed to generate embedding: %w", err)
	}

	// Search for similar incidents
	results, err := s.index.Search(ctx, embedding, opts.Limit, opts.MinimumSimilarity)
	if err != nil {
		return nil, fmt.Errorf("similarity search failed: %w", err)
	}

	// Convert to SimilarIncident format
	similar := make([]storage.SimilarIncident, 0, len(results))
	for _, result := range results {
		// Skip the incident itself if it appears in results
		if result.IncidentID == incident.ID {
			continue
		}

		// Get full incident details
		fullIncident, err := s.storage.GetIncident(ctx, result.IncidentID)
		if err != nil {
			log.Printf("Warning: failed to get incident %s: %v", result.IncidentID, err)
			continue
		}

		// Apply filters
		if !s.matchesFilters(fullIncident, opts) {
			continue
		}

		// Calculate resolution time if resolved
		var resolutionTime *time.Duration
		if fullIncident.ResolvedAt != nil && !fullIncident.CreatedAt.IsZero() {
			duration := fullIncident.ResolvedAt.Sub(fullIncident.CreatedAt)
			resolutionTime = &duration
		}

		similar = append(similar, storage.SimilarIncident{
			IncidentID:      result.IncidentID,
			Fingerprint:     fullIncident.Fingerprint,
			Title:           result.Title,
			Description:     result.Description,
			Similarity:      result.Similarity,
			RootCause:       result.RootCause,
			Resolution:      result.Resolution,
			ResolutionTime:  resolutionTime,
			OccurredAt:      fullIncident.CreatedAt,
			RelevanceReason: s.generateRelevanceReason(incident, fullIncident, result.Similarity),
		})
	}

	return similar, nil
}

// FindSimilarByQuery finds similar incidents using a text query
func (s *Searcher) FindSimilarByQuery(ctx context.Context, query string, opts SearchOptions) ([]SearchResult, error) {
	// Generate embedding for the query
	embedding, err := s.embedder.GenerateQueryEmbedding(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to generate query embedding: %w", err)
	}

	// Search for similar incidents
	results, err := s.index.Search(ctx, embedding, opts.Limit, opts.MinimumSimilarity)
	if err != nil {
		return nil, fmt.Errorf("similarity search failed: %w", err)
	}

	return results, nil
}

// IndexIncident generates and stores an embedding for an incident
func (s *Searcher) IndexIncident(ctx context.Context, incident *storage.Incident) error {
	// Generate embedding
	embedding, err := s.embedder.GenerateIncidentEmbedding(ctx, incident)
	if err != nil {
		return fmt.Errorf("failed to generate embedding: %w", err)
	}

	// Store embedding
	if err := s.index.Add(ctx, incident.ID, embedding, s.embedder.model); err != nil {
		return fmt.Errorf("failed to store embedding: %w", err)
	}

	return nil
}

// IndexBatch generates and stores embeddings for multiple incidents
func (s *Searcher) IndexBatch(ctx context.Context, incidents []*storage.Incident) error {
	if len(incidents) == 0 {
		return nil
	}

	// Generate embeddings in batch (more efficient)
	embeddings, err := s.embedder.GenerateBatchEmbeddings(ctx, incidents)
	if err != nil {
		return fmt.Errorf("failed to generate batch embeddings: %w", err)
	}

	// Store each embedding
	for i, incident := range incidents {
		if i >= len(embeddings) {
			break
		}

		if err := s.index.Add(ctx, incident.ID, embeddings[i], s.embedder.model); err != nil {
			log.Printf("Warning: failed to store embedding for incident %s: %v", incident.ID, err)
			continue
		}
	}

	return nil
}

// RemoveIncident removes an incident from the index
func (s *Searcher) RemoveIncident(ctx context.Context, incidentID string) error {
	return s.index.Remove(ctx, incidentID)
}

// matchesFilters checks if an incident matches the search filters
func (s *Searcher) matchesFilters(incident *storage.Incident, opts SearchOptions) bool {
	// Check status filters
	if len(opts.IncludeStatuses) > 0 {
		found := false
		for _, status := range opts.IncludeStatuses {
			if incident.Status == status {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}

	if len(opts.ExcludeStatuses) > 0 {
		for _, status := range opts.ExcludeStatuses {
			if incident.Status == status {
				return false
			}
		}
	}

	// Check severity filter
	if opts.Severity != "" && incident.Severity != opts.Severity {
		return false
	}

	return true
}

// generateRelevanceReason generates a human-readable reason for similarity
func (s *Searcher) generateRelevanceReason(current, similar *storage.Incident, similarity float64) string {
	reasons := []string{}

	// High similarity score
	if similarity > 0.9 {
		reasons = append(reasons, "Very similar incident pattern")
	} else if similarity > 0.8 {
		reasons = append(reasons, "Similar incident characteristics")
	}

	// Same severity
	if current.Severity == similar.Severity {
		reasons = append(reasons, "Same severity level")
	}

	// Similar tags
	if len(current.Tags) > 0 && len(similar.Tags) > 0 {
		commonTags := countCommonTags(current.Tags, similar.Tags)
		if commonTags > 0 {
			reasons = append(reasons, fmt.Sprintf("%d common tags", commonTags))
		}
	}

	// Same service (if available from alert data)
	if current.AlertData != nil && similar.AlertData != nil {
		if current.AlertData.Service() == similar.AlertData.Service() &&
			current.AlertData.Service() != "unknown" {
			reasons = append(reasons, "Same service affected")
		}
	}

	if len(reasons) == 0 {
		return "Similar pattern detected"
	}

	return strings.Join(reasons, "; ")
}

// countCommonTags counts the number of common tags between two lists
func countCommonTags(tags1, tags2 []string) int {
	tagSet := make(map[string]bool)
	for _, tag := range tags1 {
		tagSet[tag] = true
	}

	count := 0
	for _, tag := range tags2 {
		if tagSet[tag] {
			count++
		}
	}

	return count
}
