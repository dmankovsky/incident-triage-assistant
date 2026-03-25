package server

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/gorilla/mux"
	"github.com/dmankovsky/incident-triage-assistant/internal/config"
	"github.com/dmankovsky/incident-triage-assistant/internal/triage"
)

// Server represents the HTTP server
type Server struct {
	config     *config.ServerConfig
	engine     *triage.Engine
	router     *mux.Router
	httpServer *http.Server
}

// NewServer creates a new HTTP server
func NewServer(cfg *config.ServerConfig, engine *triage.Engine) *Server {
	s := &Server{
		config: cfg,
		engine: engine,
		router: mux.NewRouter(),
	}

	// Setup routes
	s.setupRoutes()

	// Setup middleware
	s.router.Use(loggingMiddleware)
	s.router.Use(recoveryMiddleware)

	if cfg.EnableCORS {
		s.router.Use(corsMiddleware(cfg.CORSOrigins))
	}

	// Create HTTP server
	addr := fmt.Sprintf("%s:%d", cfg.Host, cfg.Port)
	s.httpServer = &http.Server{
		Addr:         addr,
		Handler:      s.router,
		ReadTimeout:  cfg.ReadTimeout,
		WriteTimeout: cfg.WriteTimeout,
		IdleTimeout:  cfg.IdleTimeout,
	}

	return s
}

// Start starts the HTTP server
func (s *Server) Start() error {
	return s.httpServer.ListenAndServe()
}

// Shutdown gracefully shuts down the server
func (s *Server) Shutdown(ctx context.Context) error {
	return s.httpServer.Shutdown(ctx)
}

// setupRoutes configures all HTTP routes
func (s *Server) setupRoutes() {
	// Health check
	s.router.HandleFunc("/health", s.handleHealth).Methods("GET")
	s.router.HandleFunc("/readiness", s.handleReadiness).Methods("GET")

	// Metrics endpoint
	s.router.HandleFunc("/metrics", s.handleMetrics).Methods("GET")

	// API v1 routes
	api := s.router.PathPrefix("/api/v1").Subrouter()

	// Webhooks
	api.HandleFunc("/webhooks/alertmanager", s.handleAlertManagerWebhook).Methods("POST")

	// Triage operations
	api.HandleFunc("/triage", s.handleTriage).Methods("POST")

	// Incident operations
	api.HandleFunc("/incidents", s.handleListIncidents).Methods("GET")
	api.HandleFunc("/incidents/{id}", s.handleGetIncident).Methods("GET")
	api.HandleFunc("/incidents/{id}", s.handleUpdateIncident).Methods("PUT", "PATCH")
	api.HandleFunc("/incidents/{id}/similar", s.handleSimilarIncidents).Methods("GET")

	// Search
	api.HandleFunc("/search", s.handleSearch).Methods("GET", "POST")

	// Stats
	api.HandleFunc("/stats", s.handleStats).Methods("GET")
}

// handleHealth returns server health status
func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	respondJSON(w, http.StatusOK, map[string]string{
		"status": "ok",
		"time":   time.Now().Format(time.RFC3339),
	})
}

// handleReadiness returns server readiness status
func (s *Server) handleReadiness(w http.ResponseWriter, r *http.Request) {
	// Check if engine is ready
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	// Try to get stats as a health check
	_, err := s.engine.GetStats(ctx)
	if err != nil {
		respondError(w, http.StatusServiceUnavailable, "Service not ready", err)
		return
	}

	respondJSON(w, http.StatusOK, map[string]string{
		"status": "ready",
		"time":   time.Now().Format(time.RFC3339),
	})
}

// handleMetrics returns Prometheus metrics
func (s *Server) handleMetrics(w http.ResponseWriter, r *http.Request) {
	// TODO: Implement Prometheus metrics
	// For now, return basic stats
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	stats, err := s.engine.GetStats(ctx)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to get stats", err)
		return
	}

	respondJSON(w, http.StatusOK, stats)
}
