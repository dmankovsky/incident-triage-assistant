// Package config handles configuration loading and validation
package config

import (
	"fmt"
	"os"
	"time"

	"github.com/spf13/viper"
	"gopkg.in/yaml.v3"
)

// Config represents the complete application configuration
type Config struct {
	Server        ServerConfig        `mapstructure:"server"`
	LLM           LLMConfig           `mapstructure:"llm"`
	Observability ObservabilityConfig `mapstructure:"observability"`
	Similarity    SimilarityConfig    `mapstructure:"similarity"`
	Storage       StorageConfig       `mapstructure:"storage"`
	Triage        TriageConfig        `mapstructure:"triage"`
	Logging       LoggingConfig       `mapstructure:"logging"`
}

// ServerConfig configures the HTTP server
type ServerConfig struct {
	Host                   string        `mapstructure:"host"`
	Port                   int           `mapstructure:"port"`
	ReadTimeout            time.Duration `mapstructure:"read_timeout"`
	WriteTimeout           time.Duration `mapstructure:"write_timeout"`
	IdleTimeout            time.Duration `mapstructure:"idle_timeout"`
	RequestTimeout         time.Duration `mapstructure:"request_timeout"`
	WebhookTimeout         time.Duration `mapstructure:"webhook_timeout"`
	EnableTLS              bool          `mapstructure:"enable_tls"`
	TLSCertFile            string        `mapstructure:"tls_cert_file"`
	TLSKeyFile             string        `mapstructure:"tls_key_file"`
	EnableAuth             bool          `mapstructure:"enable_auth"`
	AuthToken              string        `mapstructure:"auth_token"`
	EnableCORS             bool          `mapstructure:"enable_cors"`
	CORSOrigins            []string      `mapstructure:"cors_origins"`
	EnableRateLimit        bool          `mapstructure:"enable_rate_limit"`
	RateLimitPerMinute     int           `mapstructure:"rate_limit_per_minute"`
	ProcessResolvedAlerts  bool          `mapstructure:"process_resolved_alerts"`
	WebhookNotifyURL       string        `mapstructure:"webhook_notify_url"`
}

// LLMConfig configures LLM providers
type LLMConfig struct {
	DefaultProvider string           `mapstructure:"default_provider"`
	FallbackChain   []string         `mapstructure:"fallback_chain"`
	Providers       []LLMProvider    `mapstructure:"providers"`
	RetryAttempts   int              `mapstructure:"retry_attempts"`
	RetryDelay      time.Duration    `mapstructure:"retry_delay"`
	Timeout         time.Duration    `mapstructure:"timeout"`
	MaxTokens       int              `mapstructure:"max_tokens"`
	Temperature     float32          `mapstructure:"temperature"`
}

// LLMProvider configures a specific LLM provider
type LLMProvider struct {
	Name            string        `mapstructure:"name"`
	Type            string        `mapstructure:"type"` // openai, anthropic, ollama, llamacpp
	APIKey          string        `mapstructure:"api_key"`
	APIBase         string        `mapstructure:"api_base"`
	Model           string        `mapstructure:"model"`
	EmbeddingModel  string        `mapstructure:"embedding_model"`
	MaxTokens       int           `mapstructure:"max_tokens"`
	Temperature     float32       `mapstructure:"temperature"`
	Timeout         time.Duration `mapstructure:"timeout"`
	RateLimitRPS    int           `mapstructure:"rate_limit_rps"`
	Enabled         bool          `mapstructure:"enabled"`
}

// ObservabilityConfig configures observability platform integrations
type ObservabilityConfig struct {
	Prometheus PrometheusConfig `mapstructure:"prometheus"`
	Loki       LokiConfig       `mapstructure:"loki"`
	AlertManager AlertManagerConfig `mapstructure:"alertmanager"`
}

// PrometheusConfig configures Prometheus integration
type PrometheusConfig struct {
	URL     string        `mapstructure:"url"`
	Timeout time.Duration `mapstructure:"timeout"`
	Enabled bool          `mapstructure:"enabled"`
}

// LokiConfig configures Loki integration
type LokiConfig struct {
	URL           string        `mapstructure:"url"`
	Timeout       time.Duration `mapstructure:"timeout"`
	MaxEntries    int           `mapstructure:"max_entries"`
	LookbackTime  time.Duration `mapstructure:"lookback_time"`
	Enabled       bool          `mapstructure:"enabled"`
}

// AlertManagerConfig configures AlertManager integration
type AlertManagerConfig struct {
	URL     string        `mapstructure:"url"`
	Timeout time.Duration `mapstructure:"timeout"`
	Enabled bool          `mapstructure:"enabled"`
}

// SimilarityConfig configures similarity search
type SimilarityConfig struct {
	Enabled           bool    `mapstructure:"enabled"`
	MinimumSimilarity float64 `mapstructure:"minimum_similarity"`
	MaxResults        int     `mapstructure:"max_results"`
	IndexType         string  `mapstructure:"index_type"` // hnsw, flat
	EmbeddingDim      int     `mapstructure:"embedding_dim"`
	// HNSW specific parameters
	HNSWMaxConnections int `mapstructure:"hnsw_max_connections"`
	HNSWEfConstruction int `mapstructure:"hnsw_ef_construction"`
	HNSWEfSearch       int `mapstructure:"hnsw_ef_search"`
}

// StorageConfig configures the storage backend
type StorageConfig struct {
	Type     string `mapstructure:"type"` // sqlite, postgres
	DSN      string `mapstructure:"dsn"`  // Data Source Name / connection string
	PoolSize int    `mapstructure:"pool_size"`
	// SQLite specific
	SQLitePath string `mapstructure:"sqlite_path"`
	// PostgreSQL specific
	PostgresHost     string `mapstructure:"postgres_host"`
	PostgresPort     int    `mapstructure:"postgres_port"`
	PostgresUser     string `mapstructure:"postgres_user"`
	PostgresPassword string `mapstructure:"postgres_password"`
	PostgresDB       string `mapstructure:"postgres_db"`
	PostgresSSLMode  string `mapstructure:"postgres_ssl_mode"`
}

// TriageConfig configures the triage engine
type TriageConfig struct {
	EnableSimilaritySearch   bool          `mapstructure:"enable_similarity_search"`
	EnableMetricEnrichment   bool          `mapstructure:"enable_metric_enrichment"`
	EnableLogEnrichment      bool          `mapstructure:"enable_log_enrichment"`
	EnableAutoTagging        bool          `mapstructure:"enable_auto_tagging"`
	EnableRunbookSuggestions bool          `mapstructure:"enable_runbook_suggestions"`
	MaxProcessingTime        time.Duration `mapstructure:"max_processing_time"`
	SimilarIncidentLimit     int           `mapstructure:"similar_incident_limit"`
	MetricLookback           time.Duration `mapstructure:"metric_lookback"`
	LogLookback              time.Duration `mapstructure:"log_lookback"`
	MaxLogEntries            int           `mapstructure:"max_log_entries"`
}

// LoggingConfig configures logging
type LoggingConfig struct {
	Level  string `mapstructure:"level"`  // debug, info, warn, error
	Format string `mapstructure:"format"` // json, text
	Output string `mapstructure:"output"` // stdout, stderr, file
	File   string `mapstructure:"file"`   // log file path if output=file
}

// Load loads configuration from file and environment variables
func Load(configPath string) (*Config, error) {
	v := viper.New()

	// Set defaults
	setDefaults(v)

	// Read config file
	if configPath != "" {
		v.SetConfigFile(configPath)
	} else {
		v.SetConfigName("config")
		v.SetConfigType("yaml")
		v.AddConfigPath("./configs")
		v.AddConfigPath(".")
		v.AddConfigPath("$HOME/.incident-triage")
		v.AddConfigPath("/etc/incident-triage")
	}

	// Environment variable support
	v.SetEnvPrefix("INCIDENT_TRIAGE")
	v.AutomaticEnv()

	// Read config
	if err := v.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, fmt.Errorf("failed to read config: %w", err)
		}
		// Config file not found, use defaults
	}

	// Unmarshal
	var config Config
	if err := v.Unmarshal(&config); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	// Expand environment variables in sensitive fields
	expandEnvVars(&config)

	return &config, nil
}

// expandEnvVars expands environment variables in config values
func expandEnvVars(config *Config) {
	// Expand LLM API keys
	for i := range config.LLM.Providers {
		config.LLM.Providers[i].APIKey = os.ExpandEnv(config.LLM.Providers[i].APIKey)
	}

	// Expand storage DSN
	config.Storage.DSN = os.ExpandEnv(config.Storage.DSN)
	config.Storage.PostgresPassword = os.ExpandEnv(config.Storage.PostgresPassword)

	// Expand auth token
	config.Server.AuthToken = os.ExpandEnv(config.Server.AuthToken)
}

// GetProvider returns a provider configuration by name
func (c *LLMConfig) GetProvider(name string) *LLMProvider {
	for i := range c.Providers {
		if c.Providers[i].Name == name {
			return &c.Providers[i]
		}
	}
	return nil
}

// GetEnabledProviders returns all enabled providers
func (c *LLMConfig) GetEnabledProviders() []LLMProvider {
	var providers []LLMProvider
	for _, p := range c.Providers {
		if p.Enabled {
			providers = append(providers, p)
		}
	}
	return providers
}

// LoadFromFile loads configuration from a YAML file
func LoadFromFile(path string, cfg *Config) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("failed to read config file: %w", err)
	}

	if err := yaml.Unmarshal(data, cfg); err != nil {
		return fmt.Errorf("failed to parse config file: %w", err)
	}

	// Environment variables are automatically expanded by viper
	// cfg.ExpandEnvVars()

	return nil
}
