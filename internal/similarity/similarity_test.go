package similarity

import (
	"math"
	"testing"

	"github.com/dmankovsky/incident-triage-assistant/internal/storage"
)

func TestCosineSimilarity(t *testing.T) {
	tests := []struct {
		name     string
		a        []float32
		b        []float32
		expected float64
	}{
		{
			name:     "identical vectors",
			a:        []float32{1, 2, 3},
			b:        []float32{1, 2, 3},
			expected: 1.0,
		},
		{
			name:     "orthogonal vectors",
			a:        []float32{1, 0, 0},
			b:        []float32{0, 1, 0},
			expected: 0.0,
		},
		{
			name:     "opposite vectors",
			a:        []float32{1, 2, 3},
			b:        []float32{-1, -2, -3},
			expected: -1.0,
		},
		{
			name:     "similar vectors",
			a:        []float32{1, 2, 3},
			b:        []float32{2, 4, 6},
			expected: 1.0, // Scaled version, same direction
		},
		{
			name:     "different lengths",
			a:        []float32{1, 2, 3},
			b:        []float32{1, 2},
			expected: 0.0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := CosineSimilarity(tt.a, tt.b)
			if math.Abs(result-tt.expected) > 0.0001 {
				t.Errorf("CosineSimilarity() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestEuclideanDistance(t *testing.T) {
	tests := []struct {
		name     string
		a        []float32
		b        []float32
		expected float64
	}{
		{
			name:     "identical vectors",
			a:        []float32{1, 2, 3},
			b:        []float32{1, 2, 3},
			expected: 0.0,
		},
		{
			name:     "unit distance",
			a:        []float32{0, 0, 0},
			b:        []float32{1, 0, 0},
			expected: 1.0,
		},
		{
			name:     "pythagorean distance",
			a:        []float32{0, 0},
			b:        []float32{3, 4},
			expected: 5.0,
		},
		{
			name:     "different lengths",
			a:        []float32{1, 2, 3},
			b:        []float32{1, 2},
			expected: math.MaxFloat64,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := EuclideanDistance(tt.a, tt.b)
			if math.Abs(result-tt.expected) > 0.0001 {
				t.Errorf("EuclideanDistance() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestDotProduct(t *testing.T) {
	tests := []struct {
		name     string
		a        []float32
		b        []float32
		expected float64
	}{
		{
			name:     "simple dot product",
			a:        []float32{1, 2, 3},
			b:        []float32{4, 5, 6},
			expected: 32.0, // 1*4 + 2*5 + 3*6 = 4 + 10 + 18 = 32
		},
		{
			name:     "zero vector",
			a:        []float32{1, 2, 3},
			b:        []float32{0, 0, 0},
			expected: 0.0,
		},
		{
			name:     "different lengths",
			a:        []float32{1, 2, 3},
			b:        []float32{1, 2},
			expected: 0.0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := DotProduct(tt.a, tt.b)
			if math.Abs(result-tt.expected) > 0.0001 {
				t.Errorf("DotProduct() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestNormalize(t *testing.T) {
	tests := []struct {
		name     string
		input    []float32
		checkLen bool
	}{
		{
			name:     "simple vector",
			input:    []float32{3, 4},
			checkLen: true,
		},
		{
			name:     "already normalized",
			input:    []float32{1, 0, 0},
			checkLen: true,
		},
		{
			name:     "3d vector",
			input:    []float32{1, 2, 3},
			checkLen: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Normalize(tt.input)

			if tt.checkLen {
				// Calculate length of normalized vector
				var length float64
				for _, v := range result {
					length += float64(v) * float64(v)
				}
				length = math.Sqrt(length)

				// Should be 1.0 (unit vector)
				if math.Abs(length-1.0) > 0.0001 {
					t.Errorf("Normalized vector length = %v, want 1.0", length)
				}
			}
		})
	}
}

func TestEmbedder_buildIncidentText(t *testing.T) {
	embedder := &Embedder{
		model: "test-model",
	}

	// Create a mock incident
	incident := &storage.Incident{
		ID:                  "test-1",
		Title:               "High Error Rate",
		Description:         "API experiencing errors",
		RootCauseHypothesis: "Database timeout",
		Tags:                []string{"api", "database"},
	}

	text := embedder.buildIncidentText(incident)

	// Check that important fields are included
	if !contains(text, "High Error Rate") {
		t.Error("Title not included in text")
	}

	if !contains(text, "API experiencing errors") {
		t.Error("Description not included in text")
	}

	if !contains(text, "Database timeout") {
		t.Error("Root cause not included in text")
	}

	if !contains(text, "api") || !contains(text, "database") {
		t.Error("Tags not included in text")
	}
}

func TestSearchOptions_DefaultSearchOptions(t *testing.T) {
	opts := DefaultSearchOptions()

	if opts.Limit != 5 {
		t.Errorf("Default limit = %d, want 5", opts.Limit)
	}

	if opts.MinimumSimilarity != 0.7 {
		t.Errorf("Default similarity = %f, want 0.7", opts.MinimumSimilarity)
	}

	if len(opts.IncludeStatuses) != 1 || opts.IncludeStatuses[0] != "resolved" {
		t.Errorf("Default include statuses = %v, want [resolved]", opts.IncludeStatuses)
	}
}

func BenchmarkCosineSimilarity(b *testing.B) {
	// Create two 1536-dimensional vectors (OpenAI embedding size)
	a := make([]float32, 1536)
	vec_b := make([]float32, 1536)

	for i := range a {
		a[i] = float32(i) * 0.001
		vec_b[i] = float32(i)*0.001 + 0.1
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		CosineSimilarity(a, vec_b)
	}
}

func BenchmarkNormalize(b *testing.B) {
	v := make([]float32, 1536)
	for i := range v {
		v[i] = float32(i) * 0.001
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		Normalize(v)
	}
}

// Helper function
func contains(s, substr string) bool {
	return len(s) >= len(substr) && stringContains(s, substr)
}

func stringContains(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
