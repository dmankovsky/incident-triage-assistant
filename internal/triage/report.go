package triage

import (
	"fmt"
	"strings"
	"time"

	"github.com/dmankovsky/incident-triage-assistant/internal/alert"
)

// TriageReport represents the output of the triage analysis
type TriageReport struct {
	// Identification
	ID         string `json:"id"`
	IncidentID string `json:"incident_id"`

	// Input
	Alert *alert.Alert `json:"alert"`

	// Enrichment
	EnrichedData *alert.EnrichedAlert `json:"enriched_data,omitempty"`

	// Analysis Results
	SimilarIncidents    []SimilarIncident   `json:"similar_incidents,omitempty"`
	RootCauseHypothesis string              `json:"root_cause_hypothesis"`
	Confidence          float64             `json:"confidence"`
	Recommendations     []Recommendation    `json:"recommendations,omitempty"`
	AffectedComponents  []string            `json:"affected_components,omitempty"`
	ImpactAssessment    *ImpactAssessment   `json:"impact_assessment,omitempty"`
	RunbookSuggestions  []RunbookSuggestion `json:"runbook_suggestions,omitempty"`
	Summary             string              `json:"summary"`
	Tags                []string            `json:"tags,omitempty"`

	// Metadata
	CreatedAt          time.Time     `json:"created_at"`
	ProcessingDuration time.Duration `json:"processing_duration"`
	LLMProvider        string        `json:"llm_provider"`
	EmbeddingModel     string        `json:"embedding_model,omitempty"`
}

// SimilarIncident represents a similar past incident
type SimilarIncident struct {
	ID             string         `json:"id"`
	Title          string         `json:"title"`
	Similarity     float64        `json:"similarity"`
	OccurredAt     time.Time      `json:"occurred_at"`
	RootCause      string         `json:"root_cause,omitempty"`
	Resolution     string         `json:"resolution,omitempty"`
	ResolutionTime *time.Duration `json:"resolution_time,omitempty"`
	RelevanceReason string        `json:"relevance_reason,omitempty"`
}

// Recommendation represents an action recommendation
type Recommendation struct {
	Priority  int    `json:"priority"`
	Action    string `json:"action"`
	Rationale string `json:"rationale"`
	Runbook   string `json:"runbook,omitempty"`
}

// ImpactAssessment represents the estimated impact
type ImpactAssessment struct {
	Severity        string `json:"severity"`
	AffectedUsers   string `json:"affected_users,omitempty"`
	BusinessImpact  string `json:"business_impact,omitempty"`
	EstimatedMTTR   string `json:"estimated_mttr,omitempty"`
}

// RunbookSuggestion represents a suggested runbook
type RunbookSuggestion struct {
	Title       string  `json:"title"`
	URL         string  `json:"url"`
	Relevance   float64 `json:"relevance"`
	Description string  `json:"description,omitempty"`
}

// FormatText generates a human-readable text report
func (r *TriageReport) FormatText() string {
	var sb strings.Builder

	// Header
	sb.WriteString("═══════════════════════════════════════════════════════════════\n")
	sb.WriteString("              INCIDENT TRIAGE REPORT\n")
	sb.WriteString("═══════════════════════════════════════════════════════════════\n")
	sb.WriteString("\n")

	// Alert Summary
	sb.WriteString("ALERT SUMMARY\n")
	sb.WriteString("─────────────────────────────────────────────────────────────\n")
	sb.WriteString(fmt.Sprintf("Incident ID:    %s\n", r.IncidentID))
	sb.WriteString(fmt.Sprintf("Alert Name:     %s\n", r.Alert.AlertName()))
	sb.WriteString(fmt.Sprintf("Severity:       %s\n", strings.ToUpper(r.Alert.Severity())))
	sb.WriteString(fmt.Sprintf("Service:        %s\n", r.Alert.Service()))
	sb.WriteString(fmt.Sprintf("Description:    %s\n", r.Alert.Description()))
	sb.WriteString(fmt.Sprintf("Created:        %s\n", r.CreatedAt.Format(time.RFC3339)))
	sb.WriteString("\n")

	// Root Cause Analysis
	sb.WriteString("ROOT CAUSE ANALYSIS\n")
	sb.WriteString("─────────────────────────────────────────────────────────────\n")
	sb.WriteString(fmt.Sprintf("Hypothesis:     %s\n", r.RootCauseHypothesis))
	sb.WriteString(fmt.Sprintf("Confidence:     %.0f%%\n", r.Confidence*100))
	if len(r.AffectedComponents) > 0 {
		sb.WriteString(fmt.Sprintf("Components:     %s\n", strings.Join(r.AffectedComponents, ", ")))
	}
	sb.WriteString("\n")

	// Impact Assessment
	if r.ImpactAssessment != nil {
		sb.WriteString("IMPACT ASSESSMENT\n")
		sb.WriteString("─────────────────────────────────────────────────────────────\n")
		sb.WriteString(fmt.Sprintf("Severity:       %s\n", r.ImpactAssessment.Severity))
		if r.ImpactAssessment.AffectedUsers != "" {
			sb.WriteString(fmt.Sprintf("Affected Users: %s\n", r.ImpactAssessment.AffectedUsers))
		}
		if r.ImpactAssessment.BusinessImpact != "" {
			sb.WriteString(fmt.Sprintf("Business Impact: %s\n", r.ImpactAssessment.BusinessImpact))
		}
		if r.ImpactAssessment.EstimatedMTTR != "" {
			sb.WriteString(fmt.Sprintf("Est. MTTR:      %s\n", r.ImpactAssessment.EstimatedMTTR))
		}
		sb.WriteString("\n")
	}

	// Similar Incidents
	if len(r.SimilarIncidents) > 0 {
		sb.WriteString("SIMILAR PAST INCIDENTS\n")
		sb.WriteString("─────────────────────────────────────────────────────────────\n")
		for i, sim := range r.SimilarIncidents {
			sb.WriteString(fmt.Sprintf("%d. %s (%.0f%% similar)\n", i+1, sim.Title, sim.Similarity*100))
			sb.WriteString(fmt.Sprintf("   Occurred: %s\n", sim.OccurredAt.Format("2006-01-02 15:04")))
			if sim.RootCause != "" {
				sb.WriteString(fmt.Sprintf("   Root Cause: %s\n", sim.RootCause))
			}
			if sim.Resolution != "" {
				sb.WriteString(fmt.Sprintf("   Resolution: %s\n", sim.Resolution))
			}
			if sim.ResolutionTime != nil {
				sb.WriteString(fmt.Sprintf("   Resolution Time: %v\n", sim.ResolutionTime.Round(time.Minute)))
			}
			if sim.RelevanceReason != "" {
				sb.WriteString(fmt.Sprintf("   Relevance: %s\n", sim.RelevanceReason))
			}
			sb.WriteString("\n")
		}
	}

	// Recommendations
	if len(r.Recommendations) > 0 {
		sb.WriteString("RECOMMENDED ACTIONS\n")
		sb.WriteString("─────────────────────────────────────────────────────────────\n")
		for _, rec := range r.Recommendations {
			sb.WriteString(fmt.Sprintf("%d. %s\n", rec.Priority, rec.Action))
			sb.WriteString(fmt.Sprintf("   Rationale: %s\n", rec.Rationale))
			if rec.Runbook != "" {
				sb.WriteString(fmt.Sprintf("   Runbook: %s\n", rec.Runbook))
			}
			sb.WriteString("\n")
		}
	}

	// Runbook Suggestions
	if len(r.RunbookSuggestions) > 0 {
		sb.WriteString("SUGGESTED RUNBOOKS\n")
		sb.WriteString("─────────────────────────────────────────────────────────────\n")
		for i, runbook := range r.RunbookSuggestions {
			sb.WriteString(fmt.Sprintf("%d. %s (%.0f%% relevant)\n", i+1, runbook.Title, runbook.Relevance*100))
			sb.WriteString(fmt.Sprintf("   URL: %s\n", runbook.URL))
			if runbook.Description != "" {
				sb.WriteString(fmt.Sprintf("   Description: %s\n", runbook.Description))
			}
			sb.WriteString("\n")
		}
	}

	// Enrichment Data Summary
	if r.EnrichedData != nil {
		sb.WriteString("ENRICHMENT DATA\n")
		sb.WriteString("─────────────────────────────────────────────────────────────\n")
		if len(r.EnrichedData.Metrics) > 0 {
			sb.WriteString(fmt.Sprintf("Metrics:        %d snapshots collected\n", len(r.EnrichedData.Metrics)))
		}
		if len(r.EnrichedData.Logs) > 0 {
			sb.WriteString(fmt.Sprintf("Logs:           %d entries collected\n", len(r.EnrichedData.Logs)))
			sb.WriteString(fmt.Sprintf("                %s to %s\n",
				r.EnrichedData.Logs[0].Timestamp.Format("15:04:05"),
				r.EnrichedData.Logs[len(r.EnrichedData.Logs)-1].Timestamp.Format("15:04:05")))
		}
		sb.WriteString("\n")
	}

	// Tags
	if len(r.Tags) > 0 {
		sb.WriteString(fmt.Sprintf("Tags:           %s\n", strings.Join(r.Tags, ", ")))
		sb.WriteString("\n")
	}

	// Footer
	sb.WriteString("─────────────────────────────────────────────────────────────\n")
	sb.WriteString(fmt.Sprintf("Processing Time: %v\n", r.ProcessingDuration.Round(time.Millisecond)))
	sb.WriteString(fmt.Sprintf("LLM Provider:    %s\n", r.LLMProvider))
	if r.EmbeddingModel != "" {
		sb.WriteString(fmt.Sprintf("Embedding Model: %s\n", r.EmbeddingModel))
	}
	sb.WriteString("═══════════════════════════════════════════════════════════════\n")

	return sb.String()
}

// FormatMarkdown generates a Markdown report
func (r *TriageReport) FormatMarkdown() string {
	var sb strings.Builder

	// Header
	sb.WriteString("# Incident Triage Report\n\n")

	// Alert Summary
	sb.WriteString("## Alert Summary\n\n")
	sb.WriteString(fmt.Sprintf("- **Incident ID**: `%s`\n", r.IncidentID))
	sb.WriteString(fmt.Sprintf("- **Alert Name**: %s\n", r.Alert.AlertName()))
	sb.WriteString(fmt.Sprintf("- **Severity**: `%s`\n", strings.ToUpper(r.Alert.Severity())))
	sb.WriteString(fmt.Sprintf("- **Service**: %s\n", r.Alert.Service()))
	sb.WriteString(fmt.Sprintf("- **Description**: %s\n", r.Alert.Description()))
	sb.WriteString(fmt.Sprintf("- **Created**: %s\n\n", r.CreatedAt.Format(time.RFC3339)))

	// Root Cause Analysis
	sb.WriteString("## Root Cause Analysis\n\n")
	sb.WriteString(fmt.Sprintf("**Hypothesis**: %s\n\n", r.RootCauseHypothesis))
	sb.WriteString(fmt.Sprintf("**Confidence**: %.0f%%\n\n", r.Confidence*100))
	if len(r.AffectedComponents) > 0 {
		sb.WriteString(fmt.Sprintf("**Affected Components**: %s\n\n", strings.Join(r.AffectedComponents, ", ")))
	}

	// Impact Assessment
	if r.ImpactAssessment != nil {
		sb.WriteString("## Impact Assessment\n\n")
		sb.WriteString(fmt.Sprintf("- **Severity**: %s\n", r.ImpactAssessment.Severity))
		if r.ImpactAssessment.AffectedUsers != "" {
			sb.WriteString(fmt.Sprintf("- **Affected Users**: %s\n", r.ImpactAssessment.AffectedUsers))
		}
		if r.ImpactAssessment.BusinessImpact != "" {
			sb.WriteString(fmt.Sprintf("- **Business Impact**: %s\n", r.ImpactAssessment.BusinessImpact))
		}
		if r.ImpactAssessment.EstimatedMTTR != "" {
			sb.WriteString(fmt.Sprintf("- **Estimated MTTR**: %s\n", r.ImpactAssessment.EstimatedMTTR))
		}
		sb.WriteString("\n")
	}

	// Similar Incidents
	if len(r.SimilarIncidents) > 0 {
		sb.WriteString("## Similar Past Incidents\n\n")
		for i, sim := range r.SimilarIncidents {
			sb.WriteString(fmt.Sprintf("### %d. %s (%.0f%% similar)\n\n", i+1, sim.Title, sim.Similarity*100))
			sb.WriteString(fmt.Sprintf("- **Occurred**: %s\n", sim.OccurredAt.Format("2006-01-02 15:04")))
			if sim.RootCause != "" {
				sb.WriteString(fmt.Sprintf("- **Root Cause**: %s\n", sim.RootCause))
			}
			if sim.Resolution != "" {
				sb.WriteString(fmt.Sprintf("- **Resolution**: %s\n", sim.Resolution))
			}
			if sim.ResolutionTime != nil {
				sb.WriteString(fmt.Sprintf("- **Resolution Time**: %v\n", sim.ResolutionTime.Round(time.Minute)))
			}
			if sim.RelevanceReason != "" {
				sb.WriteString(fmt.Sprintf("- **Relevance**: %s\n", sim.RelevanceReason))
			}
			sb.WriteString("\n")
		}
	}

	// Recommendations
	if len(r.Recommendations) > 0 {
		sb.WriteString("## Recommended Actions\n\n")
		for _, rec := range r.Recommendations {
			sb.WriteString(fmt.Sprintf("%d. **%s**\n", rec.Priority, rec.Action))
			sb.WriteString(fmt.Sprintf("   - Rationale: %s\n", rec.Rationale))
			if rec.Runbook != "" {
				sb.WriteString(fmt.Sprintf("   - Runbook: %s\n", rec.Runbook))
			}
			sb.WriteString("\n")
		}
	}

	// Runbook Suggestions
	if len(r.RunbookSuggestions) > 0 {
		sb.WriteString("## Suggested Runbooks\n\n")
		for i, runbook := range r.RunbookSuggestions {
			sb.WriteString(fmt.Sprintf("%d. [%s](%s) (%.0f%% relevant)\n",
				i+1, runbook.Title, runbook.URL, runbook.Relevance*100))
			if runbook.Description != "" {
				sb.WriteString(fmt.Sprintf("   - %s\n", runbook.Description))
			}
			sb.WriteString("\n")
		}
	}

	// Tags
	if len(r.Tags) > 0 {
		sb.WriteString("## Tags\n\n")
		for _, tag := range r.Tags {
			sb.WriteString(fmt.Sprintf("- `%s`\n", tag))
		}
		sb.WriteString("\n")
	}

	// Metadata
	sb.WriteString("---\n\n")
	sb.WriteString(fmt.Sprintf("*Processing Time: %v | LLM Provider: %s",
		r.ProcessingDuration.Round(time.Millisecond), r.LLMProvider))
	if r.EmbeddingModel != "" {
		sb.WriteString(fmt.Sprintf(" | Embedding: %s", r.EmbeddingModel))
	}
	sb.WriteString("*\n")

	return sb.String()
}

// FormatSlack generates a Slack-formatted message
func (r *TriageReport) FormatSlack() string {
	var sb strings.Builder

	// Header with severity emoji
	severityEmoji := map[string]string{
		"critical": "🔴",
		"high":     "🟠",
		"medium":   "🟡",
		"low":      "🟢",
	}
	emoji := severityEmoji[r.Alert.Severity()]
	if emoji == "" {
		emoji = "⚠️"
	}

	sb.WriteString(fmt.Sprintf("%s *INCIDENT TRIAGE REPORT*\n\n", emoji))

	// Alert Summary
	sb.WriteString(fmt.Sprintf("*Alert:* %s\n", r.Alert.AlertName()))
	sb.WriteString(fmt.Sprintf("*Severity:* `%s` | *Service:* %s\n",
		strings.ToUpper(r.Alert.Severity()), r.Alert.Service()))
	sb.WriteString(fmt.Sprintf("*Incident ID:* `%s`\n\n", r.IncidentID))

	// Root Cause
	sb.WriteString(fmt.Sprintf("*Root Cause Hypothesis* (%.0f%% confidence):\n", r.Confidence*100))
	sb.WriteString(fmt.Sprintf("> %s\n\n", r.RootCauseHypothesis))

	// Top Recommendation
	if len(r.Recommendations) > 0 {
		sb.WriteString("*Recommended Action:*\n")
		sb.WriteString(fmt.Sprintf("• %s\n", r.Recommendations[0].Action))
		sb.WriteString(fmt.Sprintf("  _%s_\n\n", r.Recommendations[0].Rationale))
	}

	// Similar Incidents (top 2)
	if len(r.SimilarIncidents) > 0 {
		sb.WriteString("*Similar Past Incidents:*\n")
		limit := 2
		if len(r.SimilarIncidents) < limit {
			limit = len(r.SimilarIncidents)
		}
		for i := 0; i < limit; i++ {
			sim := r.SimilarIncidents[i]
			sb.WriteString(fmt.Sprintf("• %s (%.0f%% match)\n", sim.Title, sim.Similarity*100))
			if sim.Resolution != "" {
				sb.WriteString(fmt.Sprintf("  _Resolution: %s_\n", sim.Resolution))
			}
		}
		sb.WriteString("\n")
	}

	// Footer
	sb.WriteString(fmt.Sprintf("_Analyzed in %v by %s_",
		r.ProcessingDuration.Round(time.Millisecond), r.LLMProvider))

	return sb.String()
}

// GetSeverityColor returns a color code for severity (for UI)
func (r *TriageReport) GetSeverityColor() string {
	switch r.Alert.Severity() {
	case "critical":
		return "#dc3545" // Red
	case "high":
		return "#fd7e14" // Orange
	case "medium":
		return "#ffc107" // Yellow
	case "low":
		return "#28a745" // Green
	default:
		return "#6c757d" // Gray
	}
}

// Summary generates a brief one-line summary
func (r *TriageReport) GetSummary() string {
	if r.Summary != "" {
		return r.Summary
	}

	// Generate default summary
	confidence := "low"
	if r.Confidence >= 0.8 {
		confidence = "high"
	} else if r.Confidence >= 0.5 {
		confidence = "medium"
	}

	return fmt.Sprintf("%s alert on %s: %s (confidence: %s)",
		r.Alert.Severity(),
		r.Alert.Service(),
		r.RootCauseHypothesis,
		confidence)
}
