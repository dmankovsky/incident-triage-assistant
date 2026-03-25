package similarity

import (
	"context"
	"fmt"
	"math"
	"sync"

	"github.com/dmankovsky/incident-triage-assistant/internal/storage"
)

// Index provides vector similarity search
type Index struct {
	storage storage.Storage
	mu      sync.RWMutex
}

// NewIndex creates a new similarity index
func NewIndex(store storage.Storage) *Index {
	return &Index{
		storage: store,
	}
}

// SearchResult represents a similarity search result
type SearchResult struct {
	IncidentID  string
	Similarity  float64
	Title       string
	Description string
	RootCause   string
	Resolution  string
}

// Search finds similar incidents using vector similarity
func (idx *Index) Search(ctx context.Context, queryEmbedding []float32, limit int, threshold float64) ([]SearchResult, error) {
	idx.mu.RLock()
	defer idx.mu.RUnlock()

	// Use storage layer's similarity search
	storageResults, err := idx.storage.SearchSimilar(ctx, queryEmbedding, limit, threshold)
	if err != nil {
		return nil, fmt.Errorf("similarity search failed: %w", err)
	}

	// Convert to our result type
	results := make([]SearchResult, len(storageResults))
	for i, sr := range storageResults {
		results[i] = SearchResult{
			IncidentID: sr.IncidentID,
			Similarity: sr.Similarity,
		}

		if sr.Incident != nil {
			results[i].Title = sr.Incident.Title
			results[i].Description = sr.Incident.Description
			results[i].RootCause = sr.Incident.RootCauseHypothesis
			results[i].Resolution = sr.Incident.Resolution
		}
	}

	return results, nil
}

// Add adds an incident embedding to the index
func (idx *Index) Add(ctx context.Context, incidentID string, embedding []float32, model string) error {
	idx.mu.Lock()
	defer idx.mu.Unlock()

	return idx.storage.SaveEmbedding(ctx, incidentID, embedding, model)
}

// Remove removes an incident from the index
func (idx *Index) Remove(ctx context.Context, incidentID string) error {
	idx.mu.Lock()
	defer idx.mu.Unlock()

	return idx.storage.DeleteEmbedding(ctx, incidentID)
}

// CosineSimilarity calculates cosine similarity between two vectors
func CosineSimilarity(a, b []float32) float64 {
	if len(a) != len(b) || len(a) == 0 {
		return 0
	}

	var dotProduct, normA, normB float64
	for i := range a {
		dotProduct += float64(a[i]) * float64(b[i])
		normA += float64(a[i]) * float64(a[i])
		normB += float64(b[i]) * float64(b[i])
	}

	if normA == 0 || normB == 0 {
		return 0
	}

	return dotProduct / (math.Sqrt(normA) * math.Sqrt(normB))
}

// EuclideanDistance calculates Euclidean distance between two vectors
func EuclideanDistance(a, b []float32) float64 {
	if len(a) != len(b) {
		return math.MaxFloat64
	}

	var sum float64
	for i := range a {
		diff := float64(a[i]) - float64(b[i])
		sum += diff * diff
	}

	return math.Sqrt(sum)
}

// DotProduct calculates dot product of two vectors
func DotProduct(a, b []float32) float64 {
	if len(a) != len(b) {
		return 0
	}

	var product float64
	for i := range a {
		product += float64(a[i]) * float64(b[i])
	}

	return product
}

// Normalize normalizes a vector to unit length
func Normalize(v []float32) []float32 {
	var norm float64
	for _, val := range v {
		norm += float64(val) * float64(val)
	}

	if norm == 0 {
		return v
	}

	norm = math.Sqrt(norm)
	result := make([]float32, len(v))
	for i, val := range v {
		result[i] = float32(float64(val) / norm)
	}

	return result
}
