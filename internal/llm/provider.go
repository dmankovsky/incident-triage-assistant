// Package llm provides abstraction for multiple LLM providers
package llm

import (
	"context"
	"time"
)

// Provider defines the interface for LLM providers
type Provider interface {
	// Complete generates a text completion
	Complete(ctx context.Context, req CompletionRequest) (*CompletionResponse, error)

	// Embed generates embeddings for the given texts
	Embed(ctx context.Context, texts []string) ([][]float32, error)

	// Name returns the provider name
	Name() string

	// Type returns the provider type (openai, anthropic, ollama, llamacpp)
	Type() string

	// Capabilities returns the provider capabilities
	Capabilities() Capabilities

	// HealthCheck checks if the provider is available
	HealthCheck(ctx context.Context) error
}

// CompletionRequest represents a request for text completion
type CompletionRequest struct {
	// The prompt or messages
	Prompt string

	// System message (optional)
	SystemMessage string

	// Maximum tokens to generate
	MaxTokens int

	// Temperature (0.0 to 2.0)
	Temperature float32

	// Stop sequences
	Stop []string

	// Top P sampling
	TopP float32

	// Presence penalty
	PresencePenalty float32

	// Frequency penalty
	FrequencyPenalty float32

	// Model override (if different from default)
	Model string
}

// CompletionResponse represents the response from a completion request
type CompletionResponse struct {
	// Generated text
	Text string

	// Finish reason (stop, length, content_filter, etc.)
	FinishReason string

	// Token usage
	Usage Usage

	// Provider that generated this response
	Provider string

	// Model that generated this response
	Model string

	// Latency
	Latency time.Duration
}

// Usage represents token usage statistics
type Usage struct {
	PromptTokens     int
	CompletionTokens int
	TotalTokens      int
}

// Capabilities represents provider capabilities
type Capabilities struct {
	// Supports text completion
	SupportsCompletion bool

	// Supports embeddings
	SupportsEmbeddings bool

	// Maximum context length
	MaxContextLength int

	// Default embedding dimension
	EmbeddingDimension int

	// Supports streaming
	SupportsStreaming bool

	// Supports function calling
	SupportsFunctionCalling bool
}

// EmbeddingRequest represents a request for embeddings
type EmbeddingRequest struct {
	Texts []string
	Model string
}

// EmbeddingResponse represents the response from an embedding request
type EmbeddingResponse struct {
	Embeddings [][]float32
	Usage      Usage
	Provider   string
	Model      string
	Latency    time.Duration
}

// Message represents a chat message
type Message struct {
	Role    string // system, user, assistant
	Content string
}

// ChatRequest represents a chat-style request
type ChatRequest struct {
	Messages    []Message
	MaxTokens   int
	Temperature float32
	Model       string
}

// ChatResponse represents the response from a chat request
type ChatResponse struct {
	Message      Message
	FinishReason string
	Usage        Usage
	Provider     string
	Model        string
	Latency      time.Duration
}
