package alert

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"time"
)

// Parser parses alert payloads
type Parser struct{}

// NewParser creates a new alert parser
func NewParser() *Parser {
	return &Parser{}
}

// ParseAlertManagerWebhook parses an AlertManager webhook payload
func (p *Parser) ParseAlertManagerWebhook(reader io.Reader) (*AlertManagerWebhook, error) {
	var webhook AlertManagerWebhook
	if err := json.NewDecoder(reader).Decode(&webhook); err != nil {
		return nil, fmt.Errorf("failed to parse alertmanager webhook: %w", err)
	}

	// Generate IDs and fingerprints for alerts if missing
	for i := range webhook.Alerts {
		if webhook.Alerts[i].ID == "" {
			webhook.Alerts[i].ID = generateAlertID(&webhook.Alerts[i])
		}
		if webhook.Alerts[i].Fingerprint == "" {
			webhook.Alerts[i].Fingerprint = generateFingerprint(&webhook.Alerts[i])
		}
	}

	return &webhook, nil
}

// ParseSingleAlert parses a single alert from JSON
func (p *Parser) ParseSingleAlert(reader io.Reader) (*Alert, error) {
	var alert Alert
	if err := json.NewDecoder(reader).Decode(&alert); err != nil {
		return nil, fmt.Errorf("failed to parse alert: %w", err)
	}

	// Generate ID and fingerprint if missing
	if alert.ID == "" {
		alert.ID = generateAlertID(&alert)
	}
	if alert.Fingerprint == "" {
		alert.Fingerprint = generateFingerprint(&alert)
	}

	return &alert, nil
}

// generateAlertID generates a unique ID for an alert
func generateAlertID(a *Alert) string {
	// Use timestamp + fingerprint for uniqueness
	data := fmt.Sprintf("%s-%d", a.Fingerprint, a.StartsAt.Unix())
	hash := sha256.Sum256([]byte(data))
	return fmt.Sprintf("%x", hash[:8])
}

// generateFingerprint generates a stable fingerprint for an alert
// This is used to identify the same alert across different firings
func generateFingerprint(a *Alert) string {
	if a.Fingerprint != "" {
		return a.Fingerprint
	}

	// Build fingerprint from alertname + sorted labels
	data := a.AlertName()

	// Add sorted label keys and values
	for key, value := range a.Labels {
		// Skip instance-specific labels that change between firings
		if key == "instance" || key == "pod" {
			continue
		}
		data += fmt.Sprintf("|%s=%s", key, value)
	}

	hash := sha256.Sum256([]byte(data))
	return fmt.Sprintf("%x", hash[:16])
}

// ValidateAlert validates an alert structure
func (p *Parser) ValidateAlert(a *Alert) error {
	if a.AlertName() == "" {
		return fmt.Errorf("alert must have an alertname label")
	}

	if a.StartsAt.IsZero() {
		return fmt.Errorf("alert must have a startsAt timestamp")
	}

	if a.Labels == nil {
		a.Labels = make(map[string]string)
	}

	if a.Annotations == nil {
		a.Annotations = make(map[string]string)
	}

	return nil
}

// NormalizeAlert normalizes an alert (fills in defaults, etc.)
func (p *Parser) NormalizeAlert(a *Alert) {
	// Ensure ID and fingerprint
	if a.ID == "" {
		a.ID = generateAlertID(a)
	}
	if a.Fingerprint == "" {
		a.Fingerprint = generateFingerprint(a)
	}

	// Ensure labels and annotations
	if a.Labels == nil {
		a.Labels = make(map[string]string)
	}
	if a.Annotations == nil {
		a.Annotations = make(map[string]string)
	}

	// Set default severity if missing
	if _, ok := a.Labels["severity"]; !ok {
		a.Labels["severity"] = "warning"
	}

	// Set status to firing if not specified
	if a.Status == "" {
		a.Status = "firing"
	}
}

// ParseFromJSON parses alert from JSON bytes
func (p *Parser) ParseFromJSON(data []byte) (*Alert, error) {
	var alert Alert
	if err := json.Unmarshal(data, &alert); err != nil {
		return nil, fmt.Errorf("failed to unmarshal alert: %w", err)
	}

	p.NormalizeAlert(&alert)

	if err := p.ValidateAlert(&alert); err != nil {
		return nil, err
	}

	return &alert, nil
}

// ConvertToAlert converts various alert formats to our Alert type
func (p *Parser) ConvertToAlert(data map[string]interface{}) (*Alert, error) {
	alert := &Alert{
		Labels:      make(map[string]string),
		Annotations: make(map[string]string),
	}

	// Extract status
	if status, ok := data["status"].(string); ok {
		alert.Status = status
	} else {
		alert.Status = "firing"
	}

	// Extract labels
	if labels, ok := data["labels"].(map[string]interface{}); ok {
		for k, v := range labels {
			if str, ok := v.(string); ok {
				alert.Labels[k] = str
			}
		}
	}

	// Extract annotations
	if annotations, ok := data["annotations"].(map[string]interface{}); ok {
		for k, v := range annotations {
			if str, ok := v.(string); ok {
				alert.Annotations[k] = str
			}
		}
	}

	// Extract timestamps
	if startsAt, ok := data["startsAt"].(string); ok {
		t, err := time.Parse(time.RFC3339, startsAt)
		if err == nil {
			alert.StartsAt = t
		}
	}

	if endsAt, ok := data["endsAt"].(string); ok {
		t, err := time.Parse(time.RFC3339, endsAt)
		if err == nil {
			alert.EndsAt = t
		}
	}

	// Extract generator URL
	if genURL, ok := data["generatorURL"].(string); ok {
		alert.GeneratorURL = genURL
	}

	p.NormalizeAlert(alert)

	if err := p.ValidateAlert(alert); err != nil {
		return nil, err
	}

	return alert, nil
}
