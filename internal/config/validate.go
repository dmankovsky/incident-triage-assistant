package config

import (
	"fmt"
	"net/url"
	"os"
)

// Validate validates the configuration
func (c *Config) Validate() error {
	if err := c.Server.Validate(); err != nil {
		return fmt.Errorf("server config validation failed: %w", err)
	}

	if err := c.LLM.Validate(); err != nil {
		return fmt.Errorf("llm config validation failed: %w", err)
	}

	if err := c.Observability.Validate(); err != nil {
		return fmt.Errorf("observability config validation failed: %w", err)
	}

	if err := c.Similarity.Validate(); err != nil {
		return fmt.Errorf("similarity config validation failed: %w", err)
	}

	if err := c.Storage.Validate(); err != nil {
		return fmt.Errorf("storage config validation failed: %w", err)
	}

	if err := c.Triage.Validate(); err != nil {
		return fmt.Errorf("triage config validation failed: %w", err)
	}

	return nil
}

// Validate validates server configuration
func (sc *ServerConfig) Validate() error {
	if sc.Port < 1 || sc.Port > 65535 {
		return fmt.Errorf("invalid port: %d", sc.Port)
	}

	if sc.EnableTLS {
		if sc.TLSCertFile == "" {
			return fmt.Errorf("tls enabled but tls_cert_file not specified")
		}
		if sc.TLSKeyFile == "" {
			return fmt.Errorf("tls enabled but tls_key_file not specified")
		}
		if _, err := os.Stat(sc.TLSCertFile); os.IsNotExist(err) {
			return fmt.Errorf("tls cert file not found: %s", sc.TLSCertFile)
		}
		if _, err := os.Stat(sc.TLSKeyFile); os.IsNotExist(err) {
			return fmt.Errorf("tls key file not found: %s", sc.TLSKeyFile)
		}
	}

	if sc.EnableAuth && sc.AuthToken == "" {
		return fmt.Errorf("auth enabled but auth_token not specified")
	}

	return nil
}

// Validate validates LLM configuration
func (lc *LLMConfig) Validate() error {
	// Check if any providers are enabled
	hasEnabledProvider := false
	for _, p := range lc.Providers {
		if p.Enabled {
			hasEnabledProvider = true
			break
		}
	}

	// If no providers are enabled, skip most validations (allow running without LLM)
	if !hasEnabledProvider {
		// Still validate provider configs in case they're enabled later
		for i, p := range lc.Providers {
			if err := p.Validate(); err != nil {
				return fmt.Errorf("provider %d (%s) validation failed: %w", i, p.Name, err)
			}
		}
		return nil // Allow running without enabled providers
	}

	// If providers are enabled, validate default provider
	if lc.DefaultProvider == "" {
		return fmt.Errorf("default_provider required when providers are enabled")
	}

	// Validate that default provider exists and is enabled
	defaultProvider := lc.GetProvider(lc.DefaultProvider)
	if defaultProvider == nil {
		return fmt.Errorf("default provider %s not found in providers", lc.DefaultProvider)
	}
	if !defaultProvider.Enabled {
		return fmt.Errorf("default provider %s is not enabled", lc.DefaultProvider)
	}

	// Validate each provider
	for i, p := range lc.Providers {
		if err := p.Validate(); err != nil {
			return fmt.Errorf("provider %d (%s) validation failed: %w", i, p.Name, err)
		}
	}

	// Validate fallback chain
	for _, providerName := range lc.FallbackChain {
		provider := lc.GetProvider(providerName)
		if provider == nil {
			return fmt.Errorf("fallback provider %s not found", providerName)
		}
		if !provider.Enabled {
			return fmt.Errorf("fallback provider %s is not enabled", providerName)
		}
	}

	if lc.MaxTokens < 1 {
		return fmt.Errorf("max_tokens must be positive")
	}

	if lc.Temperature < 0 || lc.Temperature > 2 {
		return fmt.Errorf("temperature must be between 0 and 2")
	}

	return nil
}

// Validate validates LLM provider configuration
func (lp *LLMProvider) Validate() error {
	if lp.Name == "" {
		return fmt.Errorf("provider name not specified")
	}

	if lp.Type == "" {
		return fmt.Errorf("provider type not specified")
	}

	validTypes := map[string]bool{
		"openai":    true,
		"anthropic": true,
		"ollama":    true,
		"llamacpp":  true,
	}

	if !validTypes[lp.Type] {
		return fmt.Errorf("invalid provider type: %s (must be openai, anthropic, ollama, or llamacpp)", lp.Type)
	}

	// API key required for cloud providers
	if (lp.Type == "openai" || lp.Type == "anthropic") && lp.APIKey == "" && lp.Enabled {
		return fmt.Errorf("api_key required for %s provider", lp.Type)
	}

	// API base required for local providers
	if (lp.Type == "ollama" || lp.Type == "llamacpp") && lp.APIBase == "" && lp.Enabled {
		return fmt.Errorf("api_base required for %s provider", lp.Type)
	}

	// Model required
	if lp.Model == "" && lp.Enabled {
		return fmt.Errorf("model not specified for provider %s", lp.Name)
	}

	return nil
}

// Validate validates observability configuration
func (oc *ObservabilityConfig) Validate() error {
	if oc.Prometheus.Enabled {
		if err := validateURL(oc.Prometheus.URL); err != nil {
			return fmt.Errorf("invalid prometheus url: %w", err)
		}
	}

	if oc.Loki.Enabled {
		if err := validateURL(oc.Loki.URL); err != nil {
			return fmt.Errorf("invalid loki url: %w", err)
		}
		if oc.Loki.MaxEntries < 1 {
			return fmt.Errorf("loki max_entries must be positive")
		}
	}

	if oc.AlertManager.Enabled {
		if err := validateURL(oc.AlertManager.URL); err != nil {
			return fmt.Errorf("invalid alertmanager url: %w", err)
		}
	}

	return nil
}

// Validate validates similarity configuration
func (sc *SimilarityConfig) Validate() error {
	if sc.MinimumSimilarity < 0 || sc.MinimumSimilarity > 1 {
		return fmt.Errorf("minimum_similarity must be between 0 and 1")
	}

	if sc.MaxResults < 1 {
		return fmt.Errorf("max_results must be positive")
	}

	if sc.IndexType != "hnsw" && sc.IndexType != "flat" {
		return fmt.Errorf("invalid index_type: %s (must be hnsw or flat)", sc.IndexType)
	}

	if sc.EmbeddingDim < 1 {
		return fmt.Errorf("embedding_dim must be positive")
	}

	return nil
}

// Validate validates storage configuration
func (stc *StorageConfig) Validate() error {
	if stc.Type != "sqlite" && stc.Type != "postgres" {
		return fmt.Errorf("invalid storage type: %s (must be sqlite or postgres)", stc.Type)
	}

	if stc.Type == "sqlite" && stc.SQLitePath == "" {
		return fmt.Errorf("sqlite_path required for sqlite storage")
	}

	if stc.Type == "postgres" {
		if stc.PostgresHost == "" {
			return fmt.Errorf("postgres_host required for postgres storage")
		}
		if stc.PostgresDB == "" {
			return fmt.Errorf("postgres_db required for postgres storage")
		}
	}

	if stc.PoolSize < 1 {
		return fmt.Errorf("pool_size must be positive")
	}

	return nil
}

// Validate validates triage configuration
func (tc *TriageConfig) Validate() error {
	if tc.SimilarIncidentLimit < 1 {
		return fmt.Errorf("similar_incident_limit must be positive")
	}

	if tc.MaxLogEntries < 1 {
		return fmt.Errorf("max_log_entries must be positive")
	}

	return nil
}

// validateURL validates a URL string
func validateURL(urlStr string) error {
	if urlStr == "" {
		return fmt.Errorf("url is empty")
	}

	parsed, err := url.Parse(urlStr)
	if err != nil {
		return err
	}

	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return fmt.Errorf("url must use http or https scheme")
	}

	if parsed.Host == "" {
		return fmt.Errorf("url must have a host")
	}

	return nil
}
