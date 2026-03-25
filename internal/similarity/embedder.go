// Package similarity provides embedding generation and similarity search
package similarity

import (
	"context"
	"fmt"
	"strings"

	"github.com/dmankovsky/incident-triage-assistant/internal/llm"
	"github.com/dmankovsky/incident-triage-assistant/internal/storage"
)

// Embedder generates embeddings for incidents
type Embedder struct {
	llmRouter *llm.Router
	model     string
}

// NewEmbedder creates a new embedder
func NewEmbedder(router *llm.Router, model string) *Embedder {
	return &Embedder{
		llmRouter: router,
		model:     model,
	}
}

// GenerateIncidentEmbedding generates an embedding for an incident
func (e *Embedder) GenerateIncidentEmbedding(ctx context.Context, incident *storage.Incident) ([]float32, error) {
	// Build text representation of incident
	text := e.buildIncidentText(incident)

	// Generate embedding
	embeddings, err := e.llmRouter.Embed(ctx, []string{text})
	if err != nil {
		return nil, fmt.Errorf("failed to generate embedding: %w", err)
	}

	if len(embeddings) == 0 {
		return nil, fmt.Errorf("no embedding returned")
	}

	return embeddings[0], nil
}

// GenerateBatchEmbeddings generates embeddings for multiple incidents
func (e *Embedder) GenerateBatchEmbeddings(ctx context.Context, incidents []*storage.Incident) ([][]float32, error) {
	if len(incidents) == 0 {
		return nil, nil
	}

	// Build text representations
	texts := make([]string, len(incidents))
	for i, incident := range incidents {
		texts[i] = e.buildIncidentText(incident)
	}

	// Generate embeddings in batch
	embeddings, err := e.llmRouter.Embed(ctx, texts)
	if err != nil {
		return nil, fmt.Errorf("failed to generate batch embeddings: %w", err)
	}

	return embeddings, nil
}

// buildIncidentText creates a text representation of an incident for embedding
func (e *Embedder) buildIncidentText(incident *storage.Incident) string {
	var parts []string

	// Add title (most important)
	if incident.Title != "" {
		parts = append(parts, incident.Title)
	}

	// Add description
	if incident.Description != "" {
		parts = append(parts, incident.Description)
	}

	// Add alert data if available
	if incident.AlertData != nil {
		// Add alert summary and description
		if summary := incident.AlertData.Summary(); summary != "" {
			parts = append(parts, summary)
		}
		if desc := incident.AlertData.Description(); desc != "" {
			parts = append(parts, desc)
		}

		// Add service/component info
		if service := incident.AlertData.Service(); service != "" && service != "unknown" {
			parts = append(parts, "Service: "+service)
		}

		// Add severity
		if severity := incident.AlertData.Severity(); severity != "" && severity != "unknown" {
			parts = append(parts, "Severity: "+severity)
		}
	}

	// Add root cause hypothesis if available
	if incident.RootCauseHypothesis != "" {
		parts = append(parts, "Root cause: "+incident.RootCauseHypothesis)
	}

	// Add log summary if available
	if incident.LogSummary != "" {
		parts = append(parts, "Logs: "+incident.LogSummary)
	}

	// Add tags
	if len(incident.Tags) > 0 {
		parts = append(parts, "Tags: "+strings.Join(incident.Tags, ", "))
	}

	// Join all parts
	return strings.Join(parts, ". ")
}

// GenerateQueryEmbedding generates an embedding for a query string
func (e *Embedder) GenerateQueryEmbedding(ctx context.Context, query string) ([]float32, error) {
	embeddings, err := e.llmRouter.Embed(ctx, []string{query})
	if err != nil {
		return nil, fmt.Errorf("failed to generate query embedding: %w", err)
	}

	if len(embeddings) == 0 {
		return nil, fmt.Errorf("no embedding returned")
	}

	return embeddings[0], nil
}

// GetEmbeddingDimension returns the dimension of embeddings
func (e *Embedder) GetEmbeddingDimension() int {
	// This depends on the model being used
	// OpenAI ada-002: 1536
	// OpenAI text-embedding-3-small: 1536
	// OpenAI text-embedding-3-large: 3072
	// For now, return a default
	return 1536
}
