package server

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/gorilla/mux"
	"github.com/dmankovsky/incident-triage-assistant/internal/alert"
	"github.com/dmankovsky/incident-triage-assistant/internal/similarity"
	"github.com/dmankovsky/incident-triage-assistant/internal/storage"
)

// TriageRequest represents a manual triage request
type TriageRequest struct {
	Alert       *alert.Alert `json:"alert"`
	NoSave      bool         `json:"no_save,omitempty"`
	NoEnrich    bool         `json:"no_enrich,omitempty"`
	Format      string       `json:"format,omitempty"` // text, json, markdown, slack
}

// TriageResponse represents a triage response
type TriageResponse struct {
	Success bool                `json:"success"`
	Report  interface{}         `json:"report,omitempty"`
	Error   string              `json:"error,omitempty"`
}

// handleTriage handles manual triage requests
func (s *Server) handleTriage(w http.ResponseWriter, r *http.Request) {
	var req TriageRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	if req.Alert == nil {
		respondError(w, http.StatusBadRequest, "Alert is required", nil)
		return
	}

	// Create context with timeout
	ctx, cancel := context.WithTimeout(r.Context(), s.config.RequestTimeout)
	defer cancel()

	// Perform triage
	report, err := s.engine.Analyze(ctx, req.Alert)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Triage analysis failed", err)
		return
	}

	// Format response based on requested format
	var response interface{}
	switch req.Format {
	case "text":
		response = report.FormatText()
	case "markdown":
		response = report.FormatMarkdown()
	case "slack":
		response = report.FormatSlack()
	default:
		response = report
	}

	respondJSON(w, http.StatusOK, TriageResponse{
		Success: true,
		Report:  response,
	})
}

// handleListIncidents handles listing incidents with filters
func (s *Server) handleListIncidents(w http.ResponseWriter, r *http.Request) {
	// Parse query parameters
	query := r.URL.Query()

	limit := 10
	if l := query.Get("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil {
			limit = parsed
		}
	}

	offset := 0
	if o := query.Get("offset"); o != "" {
		if parsed, err := strconv.Atoi(o); err == nil {
			offset = parsed
		}
	}

	opts := storage.ListOptions{
		Limit:     limit,
		Offset:    offset,
		Status:    query.Get("status"),
		Severity:  query.Get("severity"),
		SortBy:    query.Get("sort_by"),
		SortOrder: query.Get("sort_order"),
	}

	// Default sort
	if opts.SortBy == "" {
		opts.SortBy = "created_at"
		opts.SortOrder = "desc"
	}

	// Parse since parameter
	if since := query.Get("since"); since != "" {
		duration, err := time.ParseDuration(since)
		if err == nil {
			opts.Since = time.Now().Add(-duration)
		}
	}

	// Execute query
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()

	incidents, err := s.engine.ListIncidents(ctx, opts)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to list incidents", err)
		return
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"incidents": incidents,
		"count":     len(incidents),
		"limit":     limit,
		"offset":    offset,
	})
}

// handleGetIncident handles retrieving a specific incident
func (s *Server) handleGetIncident(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	incident, err := s.engine.GetIncident(ctx, id)
	if err != nil {
		if err == storage.ErrNotFound {
			respondError(w, http.StatusNotFound, "Incident not found", err)
		} else {
			respondError(w, http.StatusInternalServerError, "Failed to get incident", err)
		}
		return
	}

	respondJSON(w, http.StatusOK, incident)
}

// UpdateIncidentRequest represents an incident update request
type UpdateIncidentRequest struct {
	Status      *string    `json:"status,omitempty"`
	Resolution  *string    `json:"resolution,omitempty"`
	AssignedTo  *string    `json:"assigned_to,omitempty"`
	Tags        []string   `json:"tags,omitempty"`
	RunbookURL  *string    `json:"runbook_url,omitempty"`
	ResolvedAt  *time.Time `json:"resolved_at,omitempty"`
}

// handleUpdateIncident handles updating an incident
func (s *Server) handleUpdateIncident(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	var req UpdateIncidentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	// Get existing incident
	incident, err := s.engine.GetIncident(ctx, id)
	if err != nil {
		if err == storage.ErrNotFound {
			respondError(w, http.StatusNotFound, "Incident not found", err)
		} else {
			respondError(w, http.StatusInternalServerError, "Failed to get incident", err)
		}
		return
	}

	// Apply updates
	if req.Status != nil {
		incident.Status = *req.Status
	}
	if req.Resolution != nil {
		incident.Resolution = *req.Resolution
	}
	if req.AssignedTo != nil {
		incident.AssignedTo = *req.AssignedTo
	}
	if req.Tags != nil {
		incident.Tags = req.Tags
	}
	if req.RunbookURL != nil {
		incident.RunbookURL = *req.RunbookURL
	}
	if req.ResolvedAt != nil {
		incident.ResolvedAt = req.ResolvedAt
	}

	incident.UpdatedAt = time.Now()

	// Save updates
	if err := s.engine.UpdateIncident(ctx, incident); err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to update incident", err)
		return
	}

	respondJSON(w, http.StatusOK, incident)
}

// handleSimilarIncidents handles finding similar incidents
func (s *Server) handleSimilarIncidents(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	// Parse query parameters
	query := r.URL.Query()

	limit := 5
	if l := query.Get("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil {
			limit = parsed
		}
	}

	minSimilarity := 0.7
	if m := query.Get("min_similarity"); m != "" {
		if parsed, err := strconv.ParseFloat(m, 64); err == nil {
			minSimilarity = parsed
		}
	}

	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()

	// Get incident
	incident, err := s.engine.GetIncident(ctx, id)
	if err != nil {
		if err == storage.ErrNotFound {
			respondError(w, http.StatusNotFound, "Incident not found", err)
		} else {
			respondError(w, http.StatusInternalServerError, "Failed to get incident", err)
		}
		return
	}

	// Find similar incidents
	opts := similarity.SearchOptions{
		Limit:             limit,
		MinimumSimilarity: minSimilarity,
		IncludeStatuses:   []string{"resolved"},
	}

	similar, err := s.engine.SearchSimilar(ctx, incident.Title, opts)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Similarity search failed", err)
		return
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"incident_id": id,
		"similar":     similar,
		"count":       len(similar),
	})
}

// SearchRequest represents a search request
type SearchRequest struct {
	Query             string   `json:"query"`
	Limit             int      `json:"limit,omitempty"`
	MinimumSimilarity float64  `json:"minimum_similarity,omitempty"`
	IncludeStatuses   []string `json:"include_statuses,omitempty"`
	Severity          string   `json:"severity,omitempty"`
}

// handleSearch handles text-based similarity search
func (s *Server) handleSearch(w http.ResponseWriter, r *http.Request) {
	var req SearchRequest

	if r.Method == "POST" {
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			respondError(w, http.StatusBadRequest, "Invalid request body", err)
			return
		}
	} else {
		// GET request - parse query parameters
		query := r.URL.Query()
		req.Query = query.Get("q")

		if l := query.Get("limit"); l != "" {
			if parsed, err := strconv.Atoi(l); err == nil {
				req.Limit = parsed
			}
		}

		if m := query.Get("min_similarity"); m != "" {
			if parsed, err := strconv.ParseFloat(m, 64); err == nil {
				req.MinimumSimilarity = parsed
			}
		}

		req.Severity = query.Get("severity")

		if statuses := query.Get("statuses"); statuses != "" {
			// Simple comma-separated parsing
			req.IncludeStatuses = []string{statuses}
		}
	}

	if req.Query == "" {
		respondError(w, http.StatusBadRequest, "Query is required", nil)
		return
	}

	// Set defaults
	if req.Limit == 0 {
		req.Limit = 10
	}
	if req.MinimumSimilarity == 0 {
		req.MinimumSimilarity = 0.6
	}

	// Perform search
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()

	opts := similarity.SearchOptions{
		Limit:             req.Limit,
		MinimumSimilarity: req.MinimumSimilarity,
		IncludeStatuses:   req.IncludeStatuses,
		Severity:          req.Severity,
	}

	results, err := s.engine.SearchSimilar(ctx, req.Query, opts)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Search failed", err)
		return
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"query":   req.Query,
		"results": results,
		"count":   len(results),
	})
}

// handleStats handles retrieving system statistics
func (s *Server) handleStats(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	stats, err := s.engine.GetStats(ctx)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to get stats", err)
		return
	}

	respondJSON(w, http.StatusOK, stats)
}
