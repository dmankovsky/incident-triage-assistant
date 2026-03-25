// Package alert provides types and functionality for alert processing
package alert

import (
	"time"
)

// Alert represents an alert from AlertManager or other sources
type Alert struct {
	ID          string            `json:"id"`
	Fingerprint string            `json:"fingerprint"`
	Status      string            `json:"status"` // firing, resolved
	Labels      map[string]string `json:"labels"`
	Annotations map[string]string `json:"annotations"`
	StartsAt    time.Time         `json:"startsAt"`
	EndsAt      time.Time         `json:"endsAt,omitempty"`
	GeneratorURL string           `json:"generatorURL,omitempty"`
}

// Severity returns the severity of the alert
func (a *Alert) Severity() string {
	if severity, ok := a.Labels["severity"]; ok {
		return severity
	}
	return "unknown"
}

// AlertName returns the alert name
func (a *Alert) AlertName() string {
	if name, ok := a.Labels["alertname"]; ok {
		return name
	}
	return "unknown"
}

// Summary returns the alert summary from annotations
func (a *Alert) Summary() string {
	if summary, ok := a.Annotations["summary"]; ok {
		return summary
	}
	return ""
}

// Description returns the alert description from annotations
func (a *Alert) Description() string {
	if desc, ok := a.Annotations["description"]; ok {
		return desc
	}
	return ""
}

// Service returns the service name from labels
func (a *Alert) Service() string {
	// Try common label names
	for _, key := range []string{"service", "job", "application", "app"} {
		if service, ok := a.Labels[key]; ok {
			return service
		}
	}
	return "unknown"
}

// EnrichedAlert represents an alert with additional context
type EnrichedAlert struct {
	Alert          *Alert                 `json:"alert"`
	Metrics        []MetricSnapshot       `json:"metrics,omitempty"`
	Logs           []LogEntry             `json:"logs,omitempty"`
	RelatedAlerts  []Alert                `json:"relatedAlerts,omitempty"`
	Context        map[string]interface{} `json:"context,omitempty"`
	EnrichedAt     time.Time              `json:"enrichedAt"`
}

// MetricSnapshot represents a snapshot of metrics at a point in time
type MetricSnapshot struct {
	Name      string            `json:"name"`
	Labels    map[string]string `json:"labels"`
	Value     float64           `json:"value"`
	Timestamp time.Time         `json:"timestamp"`
	Query     string            `json:"query,omitempty"`
}

// LogEntry represents a log entry from Loki or other log sources
type LogEntry struct {
	Timestamp time.Time         `json:"timestamp"`
	Line      string            `json:"line"`
	Labels    map[string]string `json:"labels"`
	Stream    string            `json:"stream,omitempty"`
}

// AlertManagerWebhook represents the webhook payload from AlertManager
type AlertManagerWebhook struct {
	Version           string            `json:"version"`
	GroupKey          string            `json:"groupKey"`
	TruncatedAlerts   int               `json:"truncatedAlerts"`
	Status            string            `json:"status"`
	Receiver          string            `json:"receiver"`
	GroupLabels       map[string]string `json:"groupLabels"`
	CommonLabels      map[string]string `json:"commonLabels"`
	CommonAnnotations map[string]string `json:"commonAnnotations"`
	ExternalURL       string            `json:"externalURL"`
	Alerts            []Alert           `json:"alerts"`
}

// EnrichmentConfig configures how alerts are enriched
type EnrichmentConfig struct {
	// How far back to look for metrics (e.g., "1h", "30m")
	MetricLookback time.Duration

	// How far back to look for logs
	LogLookback time.Duration

	// Maximum number of log entries to fetch
	MaxLogEntries int

	// Maximum number of metric data points
	MaxMetricPoints int

	// Whether to fetch related alerts
	FetchRelatedAlerts bool

	// Metric queries to execute (query templates)
	MetricQueries []string

	// Log label filters
	LogLabels map[string]string
}
