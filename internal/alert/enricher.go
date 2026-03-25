package alert

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/dmankovsky/incident-triage-assistant/pkg/metrics"
)

// Enricher enriches alerts with metrics and context
type Enricher struct {
	metricsClient *metrics.Client
}

// NewEnricher creates a new alert enricher
func NewEnricher(metricsClient *metrics.Client) *Enricher {
	return &Enricher{
		metricsClient: metricsClient,
	}
}

// EnrichWithMetrics enriches an alert with Prometheus metrics
func (e *Enricher) EnrichWithMetrics(ctx context.Context, a *Alert, cfg EnrichmentConfig) (*EnrichedAlert, error) {
	enriched := &EnrichedAlert{
		Alert:      a,
		Metrics:    []MetricSnapshot{},
		Logs:       []LogEntry{},
		Context:    make(map[string]interface{}),
		EnrichedAt: time.Now(),
	}

	if e.metricsClient == nil {
		return enriched, nil
	}

	// Build metric queries based on alert labels
	queries := e.buildMetricQueries(a, cfg)

	// Execute queries
	for _, query := range queries {
		results, err := e.metricsClient.Query(ctx, query)
		if err != nil {
			log.Printf("Warning: failed to execute metric query %s: %v", query, err)
			continue
		}

		// Convert results to metric snapshots
		for _, result := range results {
			enriched.Metrics = append(enriched.Metrics, MetricSnapshot{
				Name:      extractMetricName(result.Metric),
				Labels:    result.Metric,
				Value:     result.Value,
				Timestamp: result.Timestamp,
				Query:     query,
			})
		}
	}

	return enriched, nil
}

// buildMetricQueries builds Prometheus queries based on alert
func (e *Enricher) buildMetricQueries(a *Alert, cfg EnrichmentConfig) []string {
	var queries []string

	// Use configured queries if available
	if len(cfg.MetricQueries) > 0 {
		queries = append(queries, cfg.MetricQueries...)
		return queries
	}

	// Build default queries based on alert type
	service := a.Service()
	if service == "unknown" || service == "" {
		return queries
	}

	// Common metrics to fetch
	baseLabels := buildLabelMatchers(a)

	// Request rate
	queries = append(queries, fmt.Sprintf(`rate(http_requests_total%s[5m])`, baseLabels))

	// Error rate
	queries = append(queries, fmt.Sprintf(`rate(http_requests_total{status=~"5.."%s}[5m])`, baseLabels))

	// Latency
	queries = append(queries, fmt.Sprintf(`histogram_quantile(0.95, rate(http_request_duration_seconds_bucket%s[5m]))`, baseLabels))

	// CPU usage
	queries = append(queries, fmt.Sprintf(`rate(process_cpu_seconds_total%s[5m])`, baseLabels))

	// Memory usage
	queries = append(queries, fmt.Sprintf(`process_resident_memory_bytes%s`, baseLabels))

	return queries
}

// buildLabelMatchers builds Prometheus label matchers from alert
func buildLabelMatchers(a *Alert) string {
	var matchers []string

	// Common label keys
	labelKeys := []string{"job", "instance", "namespace", "pod", "container"}

	for _, key := range labelKeys {
		if value, ok := a.Labels[key]; ok && value != "" {
			matchers = append(matchers, fmt.Sprintf(`%s="%s"`, key, value))
		}
	}

	if len(matchers) == 0 {
		return ""
	}

	return "{" + joinStrings(matchers, ",") + "}"
}

// extractMetricName extracts metric name from labels
func extractMetricName(labels map[string]string) string {
	if name, ok := labels["__name__"]; ok {
		return name
	}
	return "unknown"
}

// EnrichWithContext adds contextual information to an enriched alert
func (e *Enricher) EnrichWithContext(enriched *EnrichedAlert, additionalContext map[string]interface{}) {
	for key, value := range additionalContext {
		enriched.Context[key] = value
	}

	// Add computed context
	enriched.Context["enrichment_timestamp"] = enriched.EnrichedAt
	enriched.Context["metric_count"] = len(enriched.Metrics)
	enriched.Context["log_count"] = len(enriched.Logs)
}

// AddLogs adds log entries to an enriched alert
func (e *Enricher) AddLogs(enriched *EnrichedAlert, logs []LogEntry) {
	enriched.Logs = append(enriched.Logs, logs...)
}

// AddMetrics adds metric snapshots to an enriched alert
func (e *Enricher) AddMetrics(enriched *EnrichedAlert, metrics []MetricSnapshot) {
	enriched.Metrics = append(enriched.Metrics, metrics...)
}

// joinStrings joins strings with a separator
func joinStrings(strs []string, sep string) string {
	if len(strs) == 0 {
		return ""
	}

	result := strs[0]
	for i := 1; i < len(strs); i++ {
		result += sep + strs[i]
	}

	return result
}
