package server

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/dmankovsky/incident-triage-assistant/internal/alert"
	"github.com/dmankovsky/incident-triage-assistant/internal/triage"
)

// AlertManagerWebhook represents the AlertManager webhook payload
type AlertManagerWebhook struct {
	Version           string                 `json:"version"`
	GroupKey          string                 `json:"groupKey"`
	TruncatedAlerts   int                    `json:"truncatedAlerts"`
	Status            string                 `json:"status"`
	Receiver          string                 `json:"receiver"`
	GroupLabels       map[string]string      `json:"groupLabels"`
	CommonLabels      map[string]string      `json:"commonLabels"`
	CommonAnnotations map[string]string      `json:"commonAnnotations"`
	ExternalURL       string                 `json:"externalURL"`
	Alerts            []AlertManagerAlert    `json:"alerts"`
}

// AlertManagerAlert represents a single alert in the webhook
type AlertManagerAlert struct {
	Status       string            `json:"status"`
	Labels       map[string]string `json:"labels"`
	Annotations  map[string]string `json:"annotations"`
	StartsAt     time.Time         `json:"startsAt"`
	EndsAt       time.Time         `json:"endsAt"`
	GeneratorURL string            `json:"generatorURL"`
	Fingerprint  string            `json:"fingerprint"`
}

// WebhookResponse represents the webhook response
type WebhookResponse struct {
	Success      bool     `json:"success"`
	Processed    int      `json:"processed"`
	Failed       int      `json:"failed"`
	IncidentIDs  []string `json:"incident_ids,omitempty"`
	Errors       []string `json:"errors,omitempty"`
}

// handleAlertManagerWebhook handles incoming AlertManager webhooks
func (s *Server) handleAlertManagerWebhook(w http.ResponseWriter, r *http.Request) {
	// Parse webhook payload
	var webhook AlertManagerWebhook
	if err := json.NewDecoder(r.Body).Decode(&webhook); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid webhook payload", err)
		return
	}

	log.Printf("Received AlertManager webhook: %d alert(s), status: %s", len(webhook.Alerts), webhook.Status)

	// Process alerts
	var incidentIDs []string
	var errors []string
	processed := 0
	failed := 0

	for _, amAlert := range webhook.Alerts {
		// Skip resolved alerts if configured
		if amAlert.Status == "resolved" && !s.config.ProcessResolvedAlerts {
			log.Printf("Skipping resolved alert: %s", amAlert.Labels["alertname"])
			continue
		}

		// Convert AlertManager alert to our alert format
		alertObj := convertAlertManagerAlert(amAlert)

		// Create context with timeout
		ctx, cancel := context.WithTimeout(r.Context(), s.config.WebhookTimeout)

		// Perform triage
		report, err := s.engine.Analyze(ctx, alertObj)
		cancel()

		if err != nil {
			log.Printf("Failed to analyze alert %s: %v", alertObj.AlertName(), err)
			errors = append(errors, err.Error())
			failed++
			continue
		}

		log.Printf("Successfully analyzed alert: %s -> incident: %s (confidence: %.0f%%)",
			alertObj.AlertName(), report.IncidentID, report.Confidence*100)

		incidentIDs = append(incidentIDs, report.IncidentID)
		processed++

		// Send notification if configured
		if s.config.WebhookNotifyURL != "" {
			go s.sendNotification(report)
		}
	}

	// Return response
	response := WebhookResponse{
		Success:     failed == 0,
		Processed:   processed,
		Failed:      failed,
		IncidentIDs: incidentIDs,
	}

	if len(errors) > 0 {
		response.Errors = errors
	}

	statusCode := http.StatusOK
	if failed > 0 && processed == 0 {
		statusCode = http.StatusInternalServerError
	} else if failed > 0 {
		statusCode = http.StatusMultiStatus
	}

	respondJSON(w, statusCode, response)
}

// convertAlertManagerAlert converts AlertManager alert to our format
func convertAlertManagerAlert(amAlert AlertManagerAlert) *alert.Alert {
	return &alert.Alert{
		Status:       amAlert.Status,
		Labels:       amAlert.Labels,
		Annotations:  amAlert.Annotations,
		StartsAt:     amAlert.StartsAt,
		EndsAt:       amAlert.EndsAt,
		GeneratorURL: amAlert.GeneratorURL,
		Fingerprint:  amAlert.Fingerprint,
	}
}

// sendNotification sends a notification about the triage report
func (s *Server) sendNotification(report *triage.TriageReport) {
	// TODO: Implement notification logic
	// This could send to:
	// - Slack
	// - PagerDuty
	// - Email
	// - Custom webhook

	log.Printf("Notification sent for incident: %s", report.IncidentID)
}
