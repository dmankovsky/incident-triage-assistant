package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/dmankovsky/incident-triage-assistant/internal/config"
)

// OllamaProvider implements the Provider interface for Ollama
type OllamaProvider struct {
	config         *config.LLMProvider
	apiBase        string
	httpClient     *http.Client
	defaultModel   string
	embeddingModel string
}

// NewOllamaProvider creates a new Ollama provider
func NewOllamaProvider(cfg *config.LLMProvider) (*OllamaProvider, error) {
	if cfg.APIBase == "" {
		return nil, fmt.Errorf("Ollama API base URL is required")
	}

	return &OllamaProvider{
		config:         cfg,
		apiBase:        cfg.APIBase,
		defaultModel:   cfg.Model,
		embeddingModel: cfg.EmbeddingModel,
		httpClient: &http.Client{
			Timeout: cfg.Timeout,
		},
	}, nil
}

// ollamaGenerateRequest represents Ollama API generate request
type ollamaGenerateRequest struct {
	Model       string  `json:"model"`
	Prompt      string  `json:"prompt"`
	System      string  `json:"system,omitempty"`
	Temperature float32 `json:"temperature,omitempty"`
	Stream      bool    `json:"stream"`
}

// ollamaGenerateResponse represents Ollama API generate response
type ollamaGenerateResponse struct {
	Model     string    `json:"model"`
	CreatedAt time.Time `json:"created_at"`
	Response  string    `json:"response"`
	Done      bool      `json:"done"`
	Context   []int     `json:"context,omitempty"`
}

// ollamaEmbedRequest represents Ollama API embed request
type ollamaEmbedRequest struct {
	Model  string `json:"model"`
	Prompt string `json:"prompt"`
}

// ollamaEmbedResponse represents Ollama API embed response
type ollamaEmbedResponse struct {
	Embedding []float32 `json:"embedding"`
}

// Complete generates a text completion
func (p *OllamaProvider) Complete(ctx context.Context, req CompletionRequest) (*CompletionResponse, error) {
	start := time.Now()

	model := req.Model
	if model == "" {
		model = p.defaultModel
	}

	temperature := req.Temperature
	if temperature == 0 {
		temperature = p.config.Temperature
	}

	ollamaReq := ollamaGenerateRequest{
		Model:       model,
		Prompt:      req.Prompt,
		System:      req.SystemMessage,
		Temperature: temperature,
		Stream:      false,
	}

	reqBody, err := json.Marshal(ollamaReq)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST", p.apiBase+"/api/generate", bytes.NewReader(reqBody))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := p.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("ollama request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("ollama returned status %d: %s", resp.StatusCode, string(body))
	}

	var ollamaResp ollamaGenerateResponse
	if err := json.NewDecoder(resp.Body).Decode(&ollamaResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	latency := time.Since(start)

	return &CompletionResponse{
		Text:         ollamaResp.Response,
		FinishReason: "stop",
		Usage: Usage{
			// Ollama doesn't provide token counts by default
			PromptTokens:     0,
			CompletionTokens: 0,
			TotalTokens:      0,
		},
		Provider: p.Name(),
		Model:    model,
		Latency:  latency,
	}, nil
}

// Embed generates embeddings for the given texts
func (p *OllamaProvider) Embed(ctx context.Context, texts []string) ([][]float32, error) {
	if p.embeddingModel == "" {
		return nil, fmt.Errorf("embedding model not configured")
	}

	embeddings := make([][]float32, len(texts))

	for i, text := range texts {
		ollamaReq := ollamaEmbedRequest{
			Model:  p.embeddingModel,
			Prompt: text,
		}

		reqBody, err := json.Marshal(ollamaReq)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal embed request: %w", err)
		}

		httpReq, err := http.NewRequestWithContext(ctx, "POST", p.apiBase+"/api/embeddings", bytes.NewReader(reqBody))
		if err != nil {
			return nil, fmt.Errorf("failed to create embed request: %w", err)
		}
		httpReq.Header.Set("Content-Type", "application/json")

		resp, err := p.httpClient.Do(httpReq)
		if err != nil {
			return nil, fmt.Errorf("ollama embed request failed: %w", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			body, _ := io.ReadAll(resp.Body)
			return nil, fmt.Errorf("ollama embed returned status %d: %s", resp.StatusCode, string(body))
		}

		var ollamaResp ollamaEmbedResponse
		if err := json.NewDecoder(resp.Body).Decode(&ollamaResp); err != nil {
			return nil, fmt.Errorf("failed to decode embed response: %w", err)
		}

		embeddings[i] = ollamaResp.Embedding
	}

	return embeddings, nil
}

// Name returns the provider name
func (p *OllamaProvider) Name() string {
	return p.config.Name
}

// Type returns the provider type
func (p *OllamaProvider) Type() string {
	return "ollama"
}

// Capabilities returns the provider capabilities
func (p *OllamaProvider) Capabilities() Capabilities {
	return Capabilities{
		SupportsCompletion:      true,
		SupportsEmbeddings:      p.embeddingModel != "",
		MaxContextLength:        4096, // Varies by model
		EmbeddingDimension:      384,  // Varies by model (nomic-embed-text is 768)
		SupportsStreaming:       true,
		SupportsFunctionCalling: false,
	}
}

// HealthCheck checks if the provider is available
func (p *OllamaProvider) HealthCheck(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, "GET", p.apiBase+"/api/tags", nil)
	if err != nil {
		return fmt.Errorf("failed to create health check request: %w", err)
	}

	resp, err := p.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("ollama health check failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("ollama health check returned status %d", resp.StatusCode)
	}

	return nil
}
