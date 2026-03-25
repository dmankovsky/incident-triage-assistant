package cli

import (
	"context"
	"fmt"
	"time"

	"github.com/spf13/cobra"
	"github.com/dmankovsky/incident-triage-assistant/internal/llm"
)

var (
	// Test LLM command flags
	testProvider string
	testTimeout  time.Duration
)

// testLLMCmd represents the test-llm command
var testLLMCmd = &cobra.Command{
	Use:   "test-llm",
	Short: "Test LLM provider connections",
	Long: `Test connectivity and functionality of configured LLM providers.

This command performs:
  1. Connection test (API key validation)
  2. Completion test (simple prompt)
  3. Embedding test (if supported)
  4. Performance measurement

Examples:
  # Test all configured providers
  incident-triage test-llm

  # Test specific provider
  incident-triage test-llm --provider openai

  # Test with custom timeout
  incident-triage test-llm --timeout 30s`,
	RunE: runTestLLM,
}

func init() {
	testLLMCmd.Flags().StringVar(&testProvider, "provider", "", "specific provider to test (default: test all)")
	testLLMCmd.Flags().DurationVar(&testTimeout, "timeout", 30*time.Second, "test timeout")
}

func runTestLLM(cmd *cobra.Command, args []string) error {
	// Load configuration
	cfg, err := loadConfig()
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	// Initialize LLM router
	router, err := llm.NewRouter(&cfg.LLM)
	if err != nil {
		return fmt.Errorf("failed to initialize LLM router: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), testTimeout)
	defer cancel()

	// Get providers to test
	providers := cfg.LLM.Providers
	if testProvider != "" {
		// Filter to specific provider
		found := false
		for _, p := range providers {
			if p.Name == testProvider {
				providers = []llm.LLMProvider{p}
				found = true
				break
			}
		}
		if !found {
			return fmt.Errorf("provider %s not found in configuration", testProvider)
		}
	}

	fmt.Println("═══════════════════════════════════════════════════════════════")
	fmt.Println("                LLM PROVIDER CONNECTION TEST")
	fmt.Println("═══════════════════════════════════════════════════════════════")
	fmt.Println()

	allPassed := true

	for i, provider := range providers {
		if i > 0 {
			fmt.Println()
		}

		fmt.Printf("Testing provider: %s (%s)\n", provider.Name, provider.Type)
		fmt.Println("─────────────────────────────────────────────────────────────")

		// Skip if not enabled
		if !provider.Enabled {
			fmt.Println("⚠  Provider is disabled in configuration")
			continue
		}

		passed := testProvider(ctx, router, &provider)
		if !passed {
			allPassed = false
		}
	}

	fmt.Println()
	fmt.Println("═══════════════════════════════════════════════════════════════")

	if allPassed {
		fmt.Println("✓ All tests passed")
		return nil
	} else {
		fmt.Println("✗ Some tests failed")
		return fmt.Errorf("some providers failed tests")
	}
}

func testProvider(ctx context.Context, router *llm.Router, provider *llm.LLMProvider) bool {
	passed := true

	// Test 1: Health Check
	fmt.Print("1. Health check... ")
	start := time.Now()

	// Create a provider instance for testing
	p, err := createProviderInstance(provider)
	if err != nil {
		fmt.Printf("✗ Failed (%v)\n", err)
		return false
	}

	err = p.HealthCheck(ctx)
	elapsed := time.Since(start)

	if err != nil {
		fmt.Printf("✗ Failed (%v)\n", err)
		passed = false
	} else {
		fmt.Printf("✓ Passed (%v)\n", elapsed)
	}

	// Test 2: Completion
	fmt.Print("2. Completion test... ")
	start = time.Now()

	req := llm.CompletionRequest{
		Prompt:      "Say 'Hello, World!' and nothing else.",
		MaxTokens:   20,
		Temperature: 0.0,
	}

	resp, err := p.Complete(ctx, req)
	elapsed = time.Since(start)

	if err != nil {
		fmt.Printf("✗ Failed (%v)\n", err)
		passed = false
	} else {
		fmt.Printf("✓ Passed (%v)\n", elapsed)
		if verbose {
			fmt.Printf("   Response: %s\n", resp.Text)
		}
	}

	// Test 3: Embedding (if supported)
	if provider.EmbeddingModel != "" {
		fmt.Print("3. Embedding test... ")
		start = time.Now()

		texts := []string{"test embedding"}
		embeddings, err := p.Embed(ctx, texts)
		elapsed = time.Since(start)

		if err != nil {
			fmt.Printf("✗ Failed (%v)\n", err)
			passed = false
		} else {
			fmt.Printf("✓ Passed (%v)\n", elapsed)
			if verbose && len(embeddings) > 0 {
				fmt.Printf("   Embedding dimension: %d\n", len(embeddings[0]))
			}
		}
	}

	return passed
}

func createProviderInstance(config *llm.LLMProvider) (llm.Provider, error) {
	switch config.Type {
	case "openai":
		return llm.NewOpenAIProvider(
			config.Name,
			config.APIKey,
			config.BaseURL,
			config.Model,
			config.EmbeddingModel,
		)
	case "anthropic":
		return llm.NewAnthropicProvider(
			config.Name,
			config.APIKey,
			config.Model,
		)
	case "ollama":
		return llm.NewOllamaProvider(
			config.Name,
			config.BaseURL,
			config.Model,
			config.EmbeddingModel,
		)
	case "llamacpp":
		return llm.NewLlamaCppProvider(
			config.Name,
			config.BaseURL,
			config.Model,
		)
	default:
		return nil, fmt.Errorf("unsupported provider type: %s", config.Type)
	}
}
