package config

import (
	"time"

	"github.com/spf13/viper"
)

// setDefaults sets default configuration values
func setDefaults(v *viper.Viper) {
	// Server defaults
	v.SetDefault("server.host", "0.0.0.0")
	v.SetDefault("server.port", 8080)
	v.SetDefault("server.read_timeout", 30*time.Second)
	v.SetDefault("server.write_timeout", 30*time.Second)
	v.SetDefault("server.idle_timeout", 120*time.Second)
	v.SetDefault("server.request_timeout", 60*time.Second)
	v.SetDefault("server.webhook_timeout", 90*time.Second)
	v.SetDefault("server.enable_tls", false)
	v.SetDefault("server.enable_auth", false)
	v.SetDefault("server.enable_cors", true)
	v.SetDefault("server.cors_origins", []string{"*"})
	v.SetDefault("server.enable_rate_limit", false)
	v.SetDefault("server.rate_limit_per_minute", 60)
	v.SetDefault("server.process_resolved_alerts", false)
	v.SetDefault("server.webhook_notify_url", "")

	// LLM defaults
	v.SetDefault("llm.default_provider", "openai")
	v.SetDefault("llm.fallback_chain", []string{"openai", "anthropic"})
	v.SetDefault("llm.retry_attempts", 3)
	v.SetDefault("llm.retry_delay", 2*time.Second)
	v.SetDefault("llm.timeout", 60*time.Second)
	v.SetDefault("llm.max_tokens", 2048)
	v.SetDefault("llm.temperature", 0.3)

	// Observability defaults
	v.SetDefault("observability.prometheus.url", "http://localhost:9090")
	v.SetDefault("observability.prometheus.timeout", 30*time.Second)
	v.SetDefault("observability.prometheus.enabled", true)

	v.SetDefault("observability.loki.url", "http://localhost:3100")
	v.SetDefault("observability.loki.timeout", 30*time.Second)
	v.SetDefault("observability.loki.max_entries", 1000)
	v.SetDefault("observability.loki.lookback_time", 1*time.Hour)
	v.SetDefault("observability.loki.enabled", true)

	v.SetDefault("observability.alertmanager.url", "http://localhost:9093")
	v.SetDefault("observability.alertmanager.timeout", 10*time.Second)
	v.SetDefault("observability.alertmanager.enabled", false)

	// Similarity defaults
	v.SetDefault("similarity.enabled", true)
	v.SetDefault("similarity.minimum_similarity", 0.7)
	v.SetDefault("similarity.max_results", 5)
	v.SetDefault("similarity.index_type", "hnsw")
	v.SetDefault("similarity.embedding_dim", 1536) // OpenAI ada-002 default
	v.SetDefault("similarity.hnsw_max_connections", 16)
	v.SetDefault("similarity.hnsw_ef_construction", 200)
	v.SetDefault("similarity.hnsw_ef_search", 50)

	// Storage defaults
	v.SetDefault("storage.type", "sqlite")
	v.SetDefault("storage.sqlite_path", "./data/incidents.db")
	v.SetDefault("storage.pool_size", 10)
	v.SetDefault("storage.postgres_port", 5432)
	v.SetDefault("storage.postgres_ssl_mode", "prefer")

	// Triage defaults
	v.SetDefault("triage.enable_similarity_search", true)
	v.SetDefault("triage.enable_metric_enrichment", true)
	v.SetDefault("triage.enable_log_enrichment", true)
	v.SetDefault("triage.enable_auto_tagging", true)
	v.SetDefault("triage.enable_runbook_suggestions", false)
	v.SetDefault("triage.max_processing_time", 120*time.Second)
	v.SetDefault("triage.similar_incident_limit", 5)
	v.SetDefault("triage.metric_lookback", 1*time.Hour)
	v.SetDefault("triage.log_lookback", 1*time.Hour)
	v.SetDefault("triage.max_log_entries", 500)

	// Logging defaults
	v.SetDefault("logging.level", "info")
	v.SetDefault("logging.format", "json")
	v.SetDefault("logging.output", "stdout")
}

// DefaultConfig returns a configuration with all default values
func DefaultConfig() *Config {
	return &Config{
		Server: ServerConfig{
			Host:         "0.0.0.0",
			Port:         8080,
			ReadTimeout:  30 * time.Second,
			WriteTimeout: 30 * time.Second,
			IdleTimeout:  120 * time.Second,
			EnableTLS:    false,
			EnableAuth:   false,
		},
		LLM: LLMConfig{
			DefaultProvider: "openai",
			FallbackChain:   []string{"openai"},
			RetryAttempts:   3,
			RetryDelay:      2 * time.Second,
			Timeout:         60 * time.Second,
			MaxTokens:       2048,
			Temperature:     0.3,
		},
		Observability: ObservabilityConfig{
			Prometheus: PrometheusConfig{
				URL:     "http://localhost:9090",
				Timeout: 30 * time.Second,
				Enabled: true,
			},
			Loki: LokiConfig{
				URL:          "http://localhost:3100",
				Timeout:      30 * time.Second,
				MaxEntries:   1000,
				LookbackTime: 1 * time.Hour,
				Enabled:      true,
			},
			AlertManager: AlertManagerConfig{
				URL:     "http://localhost:9093",
				Timeout: 10 * time.Second,
				Enabled: false,
			},
		},
		Similarity: SimilarityConfig{
			Enabled:            true,
			MinimumSimilarity:  0.7,
			MaxResults:         5,
			IndexType:          "hnsw",
			EmbeddingDim:       1536,
			HNSWMaxConnections: 16,
			HNSWEfConstruction: 200,
			HNSWEfSearch:       50,
		},
		Storage: StorageConfig{
			Type:       "sqlite",
			SQLitePath: "./data/incidents.db",
			PoolSize:   10,
		},
		Triage: TriageConfig{
			EnableSimilaritySearch:   true,
			EnableMetricEnrichment:   true,
			EnableLogEnrichment:      true,
			EnableAutoTagging:        true,
			EnableRunbookSuggestions: false,
			MaxProcessingTime:        120 * time.Second,
			SimilarIncidentLimit:     5,
			MetricLookback:           1 * time.Hour,
			LogLookback:              1 * time.Hour,
			MaxLogEntries:            500,
		},
		Logging: LoggingConfig{
			Level:  "info",
			Format: "json",
			Output: "stdout",
		},
	}
}
