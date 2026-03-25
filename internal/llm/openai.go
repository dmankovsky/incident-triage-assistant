package llm

import (
	"context"
	"fmt"
	"time"

	"github.com/sashabaranov/go-openai"
	"github.com/dmankovsky/incident-triage-assistant/internal/config"
)

// OpenAIProvider implements the Provider interface for OpenAI
type OpenAIProvider struct {
	client          *openai.Client
	config          *config.LLMProvider
	defaultModel    string
	embeddingModel  string
}

// NewOpenAIProvider creates a new OpenAI provider
func NewOpenAIProvider(cfg *config.LLMProvider) (*OpenAIProvider, error) {
	if cfg.APIKey == "" {
		return nil, fmt.Errorf("OpenAI API key is required")
	}

	clientCfg := openai.DefaultConfig(cfg.APIKey)
	if cfg.APIBase != "" {
		clientCfg.BaseURL = cfg.APIBase
	}

	client := openai.NewClientWithConfig(clientCfg)

	return &OpenAIProvider{
		client:         client,
		config:         cfg,
		defaultModel:   cfg.Model,
		embeddingModel: cfg.EmbeddingModel,
	}, nil
}

// Complete generates a text completion
func (p *OpenAIProvider) Complete(ctx context.Context, req CompletionRequest) (*CompletionResponse, error) {
	start := time.Now()

	model := req.Model
	if model == "" {
		model = p.defaultModel
	}

	maxTokens := req.MaxTokens
	if maxTokens == 0 {
		maxTokens = p.config.MaxTokens
	}

	temperature := req.Temperature
	if temperature == 0 {
		temperature = p.config.Temperature
	}

	// Build messages
	messages := []openai.ChatCompletionMessage{}

	if req.SystemMessage != "" {
		messages = append(messages, openai.ChatCompletionMessage{
			Role:    openai.ChatMessageRoleSystem,
			Content: req.SystemMessage,
		})
	}

	messages = append(messages, openai.ChatCompletionMessage{
		Role:    openai.ChatMessageRoleUser,
		Content: req.Prompt,
	})

	// Create request
	chatReq := openai.ChatCompletionRequest{
		Model:       model,
		Messages:    messages,
		MaxTokens:   maxTokens,
		Temperature: temperature,
		TopP:        req.TopP,
		Stop:        req.Stop,
	}

	// Call API
	resp, err := p.client.CreateChatCompletion(ctx, chatReq)
	if err != nil {
		return nil, fmt.Errorf("openai completion failed: %w", err)
	}

	if len(resp.Choices) == 0 {
		return nil, fmt.Errorf("no choices returned from OpenAI")
	}

	latency := time.Since(start)

	return &CompletionResponse{
		Text:         resp.Choices[0].Message.Content,
		FinishReason: string(resp.Choices[0].FinishReason),
		Usage: Usage{
			PromptTokens:     resp.Usage.PromptTokens,
			CompletionTokens: resp.Usage.CompletionTokens,
			TotalTokens:      resp.Usage.TotalTokens,
		},
		Provider: p.Name(),
		Model:    resp.Model,
		Latency:  latency,
	}, nil
}

// Embed generates embeddings for the given texts
func (p *OpenAIProvider) Embed(ctx context.Context, texts []string) ([][]float32, error) {
	if p.embeddingModel == "" {
		return nil, fmt.Errorf("embedding model not configured")
	}

	req := openai.EmbeddingRequest{
		Input: texts,
		Model: openai.AdaEmbeddingV2, // Use the constant directly
	}

	resp, err := p.client.CreateEmbeddings(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("openai embedding failed: %w", err)
	}

	embeddings := make([][]float32, len(resp.Data))
	for i, data := range resp.Data {
		embeddings[i] = data.Embedding
	}

	return embeddings, nil
}

// Name returns the provider name
func (p *OpenAIProvider) Name() string {
	return p.config.Name
}

// Type returns the provider type
func (p *OpenAIProvider) Type() string {
	return "openai"
}

// Capabilities returns the provider capabilities
func (p *OpenAIProvider) Capabilities() Capabilities {
	return Capabilities{
		SupportsCompletion:      true,
		SupportsEmbeddings:      p.embeddingModel != "",
		MaxContextLength:        getModelContextLength(p.defaultModel),
		EmbeddingDimension:      getEmbeddingDimension(p.embeddingModel),
		SupportsStreaming:       true,
		SupportsFunctionCalling: true,
	}
}

// HealthCheck checks if the provider is available
func (p *OpenAIProvider) HealthCheck(ctx context.Context) error {
	// Simple health check - list models
	_, err := p.client.ListModels(ctx)
	if err != nil {
		return fmt.Errorf("openai health check failed: %w", err)
	}
	return nil
}

// getModelContextLength returns the context length for a model
func getModelContextLength(model string) int {
	contextLengths := map[string]int{
		"gpt-4-turbo-preview":           128000,
		"gpt-4":                         8192,
		"gpt-4-32k":                     32768,
		"gpt-3.5-turbo":                 4096,
		"gpt-3.5-turbo-16k":             16384,
		"gpt-4-1106-preview":            128000,
		"gpt-4-0125-preview":            128000,
	}

	if length, ok := contextLengths[model]; ok {
		return length
	}
	return 4096 // Default
}

// getEmbeddingDimension returns the embedding dimension for a model
func getEmbeddingDimension(model string) int {
	dimensions := map[string]int{
		"text-embedding-ada-002":   1536,
		"text-embedding-3-small":   1536,
		"text-embedding-3-large":   3072,
	}

	if dim, ok := dimensions[model]; ok {
		return dim
	}
	return 1536 // Default
}
