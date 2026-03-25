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

// LlamaCppProvider implements the Provider interface for llama.cpp server
type LlamaCppProvider struct {
	config       *config.LLMProvider
	apiBase      string
	httpClient   *http.Client
	defaultModel string
}

// NewLlamaCppProvider creates a new llama.cpp provider
func NewLlamaCppProvider(cfg *config.LLMProvider) (*LlamaCppProvider, error) {
	if cfg.APIBase == "" {
		return nil, fmt.Errorf("llama.cpp API base URL is required")
	}

	return &LlamaCppProvider{
		config:       cfg,
		apiBase:      cfg.APIBase,
		defaultModel: cfg.Model,
		httpClient: &http.Client{
			Timeout: cfg.Timeout,
		},
	}, nil
}

// llamaCppCompletionRequest represents llama.cpp completion request
type llamaCppCompletionRequest struct {
	Prompt      string   `json:"prompt"`
	Temperature float32  `json:"temperature,omitempty"`
	MaxTokens   int      `json:"n_predict,omitempty"`
	Stop        []string `json:"stop,omitempty"`
	Stream      bool     `json:"stream"`
}

// llamaCppCompletionResponse represents llama.cpp completion response
type llamaCppCompletionResponse struct {
	Content          string `json:"content"`
	Stop             bool   `json:"stop"`
	TokensEvaluated  int    `json:"tokens_evaluated"`
	TokensPredicted  int    `json:"tokens_predicted"`
}

// Complete generates a text completion
func (p *LlamaCppProvider) Complete(ctx context.Context, req CompletionRequest) (*CompletionResponse, error) {
	start := time.Now()

	maxTokens := req.MaxTokens
	if maxTokens == 0 {
		maxTokens = p.config.MaxTokens
	}

	temperature := req.Temperature
	if temperature == 0 {
		temperature = p.config.Temperature
	}

	// Combine system message and prompt
	prompt := req.Prompt
	if req.SystemMessage != "" {
		prompt = req.SystemMessage + "\n\n" + prompt
	}

	llamaReq := llamaCppCompletionRequest{
		Prompt:      prompt,
		Temperature: temperature,
		MaxTokens:   maxTokens,
		Stop:        req.Stop,
		Stream:      false,
	}

	reqBody, err := json.Marshal(llamaReq)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST", p.apiBase+"/completion", bytes.NewReader(reqBody))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := p.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("llama.cpp request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("llama.cpp returned status %d: %s", resp.StatusCode, string(body))
	}

	var llamaResp llamaCppCompletionResponse
	if err := json.NewDecoder(resp.Body).Decode(&llamaResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	latency := time.Since(start)

	return &CompletionResponse{
		Text:         llamaResp.Content,
		FinishReason: "stop",
		Usage: Usage{
			PromptTokens:     llamaResp.TokensEvaluated,
			CompletionTokens: llamaResp.TokensPredicted,
			TotalTokens:      llamaResp.TokensEvaluated + llamaResp.TokensPredicted,
		},
		Provider: p.Name(),
		Model:    p.defaultModel,
		Latency:  latency,
	}, nil
}

// Embed generates embeddings (llama.cpp supports embeddings via separate endpoint)
func (p *LlamaCppProvider) Embed(ctx context.Context, texts []string) ([][]float32, error) {
	// llama.cpp server supports /embedding endpoint
	embeddings := make([][]float32, len(texts))

	for i, text := range texts {
		reqBody, err := json.Marshal(map[string]string{"content": text})
		if err != nil {
			return nil, fmt.Errorf("failed to marshal embed request: %w", err)
		}

		httpReq, err := http.NewRequestWithContext(ctx, "POST", p.apiBase+"/embedding", bytes.NewReader(reqBody))
		if err != nil {
			return nil, fmt.Errorf("failed to create embed request: %w", err)
		}
		httpReq.Header.Set("Content-Type", "application/json")

		resp, err := p.httpClient.Do(httpReq)
		if err != nil {
			return nil, fmt.Errorf("llama.cpp embed request failed: %w", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			body, _ := io.ReadAll(resp.Body)
			return nil, fmt.Errorf("llama.cpp embed returned status %d: %s", resp.StatusCode, string(body))
		}

		var embedResp struct {
			Embedding []float32 `json:"embedding"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&embedResp); err != nil {
			return nil, fmt.Errorf("failed to decode embed response: %w", err)
		}

		embeddings[i] = embedResp.Embedding
	}

	return embeddings, nil
}

// Name returns the provider name
func (p *LlamaCppProvider) Name() string {
	return p.config.Name
}

// Type returns the provider type
func (p *LlamaCppProvider) Type() string {
	return "llamacpp"
}

// Capabilities returns the provider capabilities
func (p *LlamaCppProvider) Capabilities() Capabilities {
	return Capabilities{
		SupportsCompletion:      true,
		SupportsEmbeddings:      true,
		MaxContextLength:        4096, // Varies by model
		EmbeddingDimension:      4096, // Varies by model
		SupportsStreaming:       true,
		SupportsFunctionCalling: false,
	}
}

// HealthCheck checks if the provider is available
func (p *LlamaCppProvider) HealthCheck(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, "GET", p.apiBase+"/health", nil)
	if err != nil {
		return fmt.Errorf("failed to create health check request: %w", err)
	}

	resp, err := p.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("llama.cpp health check failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("llama.cpp health check returned status %d", resp.StatusCode)
	}

	return nil
}
