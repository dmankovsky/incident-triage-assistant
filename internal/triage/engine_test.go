package triage

import (
	"context"
	"testing"
	"time"

	"github.com/dmankovsky/incident-triage-assistant/internal/alert"
	"github.com/dmankovsky/incident-triage-assistant/internal/config"
)

func TestGenerateReportID(t *testing.T) {
	id1 := generateReportID()
	time.Sleep(1 * time.Millisecond)
	id2 := generateReportID()

	if id1 == id2 {
		t.Error("Expected unique report IDs")
	}

	if id1[:7] != "report-" {
		t.Errorf("Expected report ID to start with 'report-', got %s", id1)
	}
}

func TestGenerateIncidentID(t *testing.T) {
	tests := []struct {
		name     string
		alert    *alert.Alert
		expected string
	}{
		{
			name: "Alert with ID",
			alert: &alert.Alert{
				ID: "alert-123",
			},
			expected: "inc-alert-123",
		},
		{
			name:     "Alert without ID",
			alert:    &alert.Alert{},
			expected: "inc-", // Should have timestamp suffix
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			id := generateIncidentID(tt.alert)
			if tt.alert.ID != "" && id != tt.expected {
				t.Errorf("Expected %s, got %s", tt.expected, id)
			}
			if tt.alert.ID == "" && id[:4] != "inc-" {
				t.Errorf("Expected ID to start with 'inc-', got %s", id)
			}
		})
	}
}

func TestExtractTitle(t *testing.T) {
	tests := []struct {
		name     string
		report   *TriageReport
		expected string
	}{
		{
			name: "With Summary",
			report: &TriageReport{
				Alert: &alert.Alert{
					Labels: map[string]string{
						"summary": "High Error Rate",
					},
				},
			},
			expected: "High Error Rate",
		},
		{
			name: "With AlertName",
			report: &TriageReport{
				Alert: &alert.Alert{
					Labels: map[string]string{
						"alertname": "DatabaseDown",
					},
				},
			},
			expected: "DatabaseDown Alert",
		},
		{
			name: "No Summary or AlertName",
			report: &TriageReport{
				Alert: &alert.Alert{
					Labels: map[string]string{},
				},
			},
			expected: "Untitled Incident",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			title := extractTitle(tt.report)
			if title != tt.expected {
				t.Errorf("Expected %s, got %s", tt.expected, title)
			}
		})
	}
}

func TestExtractDescription(t *testing.T) {
	tests := []struct {
		name     string
		report   *TriageReport
		expected string
	}{
		{
			name: "With Description",
			report: &TriageReport{
				Alert: &alert.Alert{
					Annotations: map[string]string{
						"description": "Database connection failed",
					},
				},
			},
			expected: "Database connection failed",
		},
		{
			name: "With Summary Only",
			report: &TriageReport{
				Alert: &alert.Alert{
					Labels: map[string]string{
						"summary": "Error Summary",
					},
				},
			},
			expected: "Error Summary",
		},
		{
			name: "Empty",
			report: &TriageReport{
				Alert: &alert.Alert{},
			},
			expected: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			desc := extractDescription(tt.report)
			if desc != tt.expected {
				t.Errorf("Expected %s, got %s", tt.expected, desc)
			}
		})
	}
}

func TestExtractLogSummary(t *testing.T) {
	tests := []struct {
		name     string
		logs     []alert.LogEntry
		expected string
	}{
		{
			name:     "Empty Logs",
			logs:     []alert.LogEntry{},
			expected: "",
		},
		{
			name: "Few Logs",
			logs: []alert.LogEntry{
				{Line: "Error: Connection timeout"},
				{Line: "Retrying connection"},
				{Line: "Connection established"},
			},
			expected: "Error: Connection timeout\nRetrying connection\nConnection established\n",
		},
		{
			name: "Many Logs (should limit to 5)",
			logs: []alert.LogEntry{
				{Line: "Line 1"},
				{Line: "Line 2"},
				{Line: "Line 3"},
				{Line: "Line 4"},
				{Line: "Line 5"},
				{Line: "Line 6"},
				{Line: "Line 7"},
			},
			expected: "Line 1\nLine 2\nLine 3\nLine 4\nLine 5\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			summary := extractLogSummary(tt.logs)
			if summary != tt.expected {
				t.Errorf("Expected:\n%s\nGot:\n%s", tt.expected, summary)
			}
		})
	}
}

func TestDeduplicateTags(t *testing.T) {
	tests := []struct {
		name     string
		input    []string
		expected []string
	}{
		{
			name:     "No Duplicates",
			input:    []string{"api", "database", "error"},
			expected: []string{"api", "database", "error"},
		},
		{
			name:     "Exact Duplicates",
			input:    []string{"api", "api", "database"},
			expected: []string{"api", "database"},
		},
		{
			name:     "Case Variations",
			input:    []string{"API", "api", "Api", "database"},
			expected: []string{"api", "database"},
		},
		{
			name:     "Empty Input",
			input:    []string{},
			expected: []string{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := deduplicateTags(tt.input)
			if len(result) != len(tt.expected) {
				t.Errorf("Expected length %d, got %d", len(tt.expected), len(result))
			}
			for i := range result {
				if result[i] != tt.expected[i] {
					t.Errorf("At index %d: expected %s, got %s", i, tt.expected[i], result[i])
				}
			}
		})
	}
}

func TestExtractInitialTags(t *testing.T) {
	tests := []struct {
		name     string
		alert    *alert.Alert
		expected []string
	}{
		{
			name: "All Fields Present",
			alert: &alert.Alert{
				Labels: map[string]string{
					"severity":  "critical",
					"service":   "api",
					"alertname": "HighErrorRate",
				},
			},
			expected: []string{"critical", "api", "higherrorrate"},
		},
		{
			name: "Missing Some Fields",
			alert: &alert.Alert{
				Labels: map[string]string{
					"severity": "high",
				},
			},
			expected: []string{"high"},
		},
		{
			name: "Unknown Values",
			alert: &alert.Alert{
				Labels: map[string]string{
					"severity": "unknown",
					"service":  "unknown",
				},
			},
			expected: []string{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tags := extractInitialTags(tt.alert)
			if len(tags) != len(tt.expected) {
				t.Errorf("Expected %d tags, got %d", len(tt.expected), len(tags))
			}
		})
	}
}

func TestBuildLogSummary(t *testing.T) {
	tests := []struct {
		name     string
		logs     []alert.LogEntry
		expected string
	}{
		{
			name:     "Empty",
			logs:     []alert.LogEntry{},
			expected: "",
		},
		{
			name: "Single Log",
			logs: []alert.LogEntry{
				{Line: "Error occurred"},
			},
			expected: "Error occurred\n",
		},
		{
			name: "Multiple Logs (limits to 10)",
			logs: func() []alert.LogEntry {
				logs := make([]alert.LogEntry, 15)
				for i := range logs {
					logs[i].Line = "Log line"
				}
				return logs
			}(),
			expected: func() string {
				s := ""
				for i := 0; i < 10; i++ {
					s += "Log line\n"
				}
				return s
			}(),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			summary := buildLogSummary(tt.logs)
			if summary != tt.expected {
				t.Errorf("Expected:\n%s\nGot:\n%s", tt.expected, summary)
			}
		})
	}
}

// Mock implementations for testing

type mockStorage struct {
	incidents map[string]*Incident
	embeddings map[string][]float32
}

func newMockStorage() *mockStorage {
	return &mockStorage{
		incidents: make(map[string]*Incident),
		embeddings: make(map[string][]float32),
	}
}

func (m *mockStorage) SaveIncident(ctx context.Context, incident *Incident) error {
	m.incidents[incident.ID] = incident
	return nil
}

func (m *mockStorage) GetIncident(ctx context.Context, id string) (*Incident, error) {
	inc, ok := m.incidents[id]
	if !ok {
		return nil, config.ErrNotFound
	}
	return inc, nil
}

func (m *mockStorage) UpdateIncident(ctx context.Context, incident *Incident) error {
	m.incidents[incident.ID] = incident
	return nil
}

func (m *mockStorage) DeleteIncident(ctx context.Context, id string) error {
	delete(m.incidents, id)
	return nil
}

func (m *mockStorage) ListIncidents(ctx context.Context, opts interface{}) ([]*Incident, error) {
	var incidents []*Incident
	for _, inc := range m.incidents {
		incidents = append(incidents, inc)
	}
	return incidents, nil
}

func (m *mockStorage) GetIncidentByFingerprint(ctx context.Context, fingerprint string) (*Incident, error) {
	for _, inc := range m.incidents {
		if inc.Fingerprint == fingerprint {
			return inc, nil
		}
	}
	return nil, config.ErrNotFound
}

func (m *mockStorage) GetStats(ctx context.Context) (*interface{}, error) {
	return nil, nil
}

func (m *mockStorage) SaveEmbedding(ctx context.Context, incidentID string, embedding []float32, model string) error {
	m.embeddings[incidentID] = embedding
	return nil
}

func (m *mockStorage) GetEmbedding(ctx context.Context, incidentID string) ([]float32, string, error) {
	emb, ok := m.embeddings[incidentID]
	if !ok {
		return nil, "", config.ErrNotFound
	}
	return emb, "test-model", nil
}

func (m *mockStorage) DeleteEmbedding(ctx context.Context, incidentID string) error {
	delete(m.embeddings, incidentID)
	return nil
}

func (m *mockStorage) SearchSimilar(ctx context.Context, embedding []float32, limit int, threshold float64) ([]interface{}, error) {
	return []interface{}{}, nil
}

func (m *mockStorage) Close() error {
	return nil
}

// Benchmark tests

func BenchmarkGenerateReportID(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = generateReportID()
	}
}

func BenchmarkGenerateIncidentID(b *testing.B) {
	a := &alert.Alert{ID: "test-alert"}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = generateIncidentID(a)
	}
}

func BenchmarkDeduplicateTags(b *testing.B) {
	tags := []string{"api", "database", "error", "api", "critical", "database"}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = deduplicateTags(tags)
	}
}

func BenchmarkExtractInitialTags(b *testing.B) {
	a := &alert.Alert{
		Labels: map[string]string{
			"severity":  "critical",
			"service":   "api",
			"alertname": "HighErrorRate",
		},
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = extractInitialTags(a)
	}
}
