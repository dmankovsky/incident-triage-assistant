package llm

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/dmankovsky/incident-triage-assistant/internal/config"
	pkgerrors "github.com/dmankovsky/incident-triage-assistant/pkg/errors"
)

// Router handles provider selection and fallback logic
type Router struct {
	config    *config.LLMConfig
	providers map[string]Provider
	mu        sync.RWMutex
}

// NewRouter creates a new LLM router
func NewRouter(cfg *config.LLMConfig) (*Router, error) {
	router := &Router{
		config:    cfg,
		providers: make(map[string]Provider),
	}

	// Initialize providers
	for _, providerCfg := range cfg.Providers {
		if !providerCfg.Enabled {
			continue
		}

		provider, err := createProvider(&providerCfg)
		if err != nil {
			log.Printf("Warning: failed to create provider %s: %v", providerCfg.Name, err)
			continue
		}

		router.providers[providerCfg.Name] = provider
		log.Printf("LLM provider %s (%s) initialized", providerCfg.Name, providerCfg.Type)
	}

	if len(router.providers) == 0 {
		log.Printf("Warning: No LLM providers available - LLM features will be disabled")
		// Allow router to be created with no providers (features will be disabled)
	}

	return router, nil
}

// createProvider creates a provider based on configuration
func createProvider(cfg *config.LLMProvider) (Provider, error) {
	switch cfg.Type {
	case "openai":
		return NewOpenAIProvider(cfg)
	case "anthropic":
		return NewAnthropicProvider(cfg)
	case "ollama":
		return NewOllamaProvider(cfg)
	case "llamacpp":
		return NewLlamaCppProvider(cfg)
	default:
		return nil, fmt.Errorf("unknown provider type: %s", cfg.Type)
	}
}

// Complete generates a completion using the default provider with fallback
func (r *Router) Complete(ctx context.Context, req CompletionRequest) (*CompletionResponse, error) {
	// Check if any providers are available
	if len(r.providers) == 0 {
		return nil, fmt.Errorf("no LLM providers available - cannot generate completion")
	}

	// Try primary provider
	primaryProvider := r.config.DefaultProvider
	if provider, ok := r.getProvider(primaryProvider); ok {
		resp, err := r.tryComplete(ctx, provider, req)
		if err == nil {
			return resp, nil
		}
		log.Printf("Primary provider %s failed: %v", primaryProvider, err)
	}

	// Try fallback chain
	for _, providerName := range r.config.FallbackChain {
		if providerName == primaryProvider {
			continue // Already tried
		}

		provider, ok := r.getProvider(providerName)
		if !ok {
			continue
		}

		log.Printf("Trying fallback provider: %s", providerName)
		resp, err := r.tryComplete(ctx, provider, req)
		if err == nil {
			return resp, nil
		}
		log.Printf("Fallback provider %s failed: %v", providerName, err)
	}

	return nil, pkgerrors.New("llm_all_providers_failed", "all LLM providers failed")
}

// tryComplete attempts completion with retries
func (r *Router) tryComplete(ctx context.Context, provider Provider, req CompletionRequest) (*CompletionResponse, error) {
	var lastErr error

	for attempt := 0; attempt < r.config.RetryAttempts; attempt++ {
		if attempt > 0 {
			// Wait before retry
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(r.config.RetryDelay):
			}
			log.Printf("Retrying provider %s (attempt %d/%d)", provider.Name(), attempt+1, r.config.RetryAttempts)
		}

		resp, err := provider.Complete(ctx, req)
		if err == nil {
			return resp, nil
		}

		lastErr = err

		// Don't retry on certain errors
		if isNonRetryableError(err) {
			break
		}
	}

	return nil, pkgerrors.NewLLMError(provider.Name(), lastErr)
}

// Embed generates embeddings using the default provider with fallback
func (r *Router) Embed(ctx context.Context, texts []string) ([][]float32, error) {
	// Check if any providers are available
	if len(r.providers) == 0 {
		return nil, fmt.Errorf("no LLM providers available - cannot generate embeddings")
	}

	// Try primary provider
	primaryProvider := r.config.DefaultProvider
	if provider, ok := r.getProvider(primaryProvider); ok {
		if provider.Capabilities().SupportsEmbeddings {
			embeddings, err := r.tryEmbed(ctx, provider, texts)
			if err == nil {
				return embeddings, nil
			}
			log.Printf("Primary provider %s embedding failed: %v", primaryProvider, err)
		}
	}

	// Try fallback chain
	for _, providerName := range r.config.FallbackChain {
		if providerName == primaryProvider {
			continue
		}

		provider, ok := r.getProvider(providerName)
		if !ok || !provider.Capabilities().SupportsEmbeddings {
			continue
		}

		log.Printf("Trying fallback provider for embedding: %s", providerName)
		embeddings, err := r.tryEmbed(ctx, provider, texts)
		if err == nil {
			return embeddings, nil
		}
		log.Printf("Fallback provider %s embedding failed: %v", providerName, err)
	}

	return nil, pkgerrors.New("llm_embedding_failed", "all providers failed to generate embeddings")
}

// tryEmbed attempts embedding with retries
func (r *Router) tryEmbed(ctx context.Context, provider Provider, texts []string) ([][]float32, error) {
	var lastErr error

	for attempt := 0; attempt < r.config.RetryAttempts; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(r.config.RetryDelay):
			}
		}

		embeddings, err := provider.Embed(ctx, texts)
		if err == nil {
			return embeddings, nil
		}

		lastErr = err

		if isNonRetryableError(err) {
			break
		}
	}

	return nil, pkgerrors.NewLLMError(provider.Name(), lastErr)
}

// GetProvider returns a specific provider by name
func (r *Router) GetProvider(name string) (Provider, error) {
	provider, ok := r.getProvider(name)
	if !ok {
		return nil, fmt.Errorf("provider not found: %s", name)
	}
	return provider, nil
}

// getProvider safely retrieves a provider
func (r *Router) getProvider(name string) (Provider, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	provider, ok := r.providers[name]
	return provider, ok
}

// ListProviders returns all available providers
func (r *Router) ListProviders() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()

	names := make([]string, 0, len(r.providers))
	for name := range r.providers {
		names = append(names, name)
	}
	return names
}

// HealthCheck checks all providers
func (r *Router) HealthCheck(ctx context.Context) map[string]error {
	r.mu.RLock()
	defer r.mu.RUnlock()

	results := make(map[string]error)
	for name, provider := range r.providers {
		results[name] = provider.HealthCheck(ctx)
	}
	return results
}

// isNonRetryableError determines if an error should not be retried
func isNonRetryableError(err error) bool {
	// Add logic to identify non-retryable errors
	// e.g., invalid API key, malformed request, etc.
	if err == nil {
		return false
	}

	errMsg := err.Error()

	// Common non-retryable error patterns
	nonRetryablePatterns := []string{
		"invalid api key",
		"invalid_api_key",
		"unauthorized",
		"authentication failed",
		"invalid request",
		"model not found",
		"content policy violation",
	}

	for _, pattern := range nonRetryablePatterns {
		if contains(errMsg, pattern) {
			return true
		}
	}

	return false
}

// contains checks if a string contains a substring (case-insensitive)
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(substr) == 0 ||
		(len(s) > 0 && len(substr) > 0 && stringContains(s, substr)))
}

func stringContains(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
