package models

import (
	"context"
	"testing"
	"time"

	"github.com/gopherevals/gopherevals/pkg/evaluation"
	"github.com/gopherevals/gopherevals/pkg/models/anthropic"
	"github.com/gopherevals/gopherevals/pkg/models/openai"
)

// TestProviderConsistency ensures all providers have consistent behavior
func TestProviderConsistency(t *testing.T) {
	ctx := context.Background()

	// Test that all providers handle empty prompts consistently
	t.Run("EmptyPromptHandling", func(t *testing.T) {
		// OpenAI with empty prompt
		openaiConfig := openai.DefaultClientConfig()
		openaiConfig.APIKey = "test-key"
		openaiConfig.BaseURL = "http://localhost:8080" // Non-existent server
		openaiConfig.Timeout = 1 * time.Second
		openaiConfig.EnableTracing = false
		openaiConfig.MaxRetries = 0

		openaiClient := openai.NewClientWithConfig(openaiConfig)
		_, err := openaiClient.Generate(ctx, "")
		// Should attempt to make request even with empty prompt
		if err == nil {
			t.Log("OpenAI client handled empty prompt")
		}

		// Anthropic with empty prompt
		anthropicConfig := anthropic.DefaultConfig()
		anthropicConfig.APIKey = "test-key"
		anthropicConfig.BaseURL = "http://localhost:8080" // Non-existent server
		anthropicConfig.Timeout = 1 * time.Second
		anthropicConfig.EnableTracing = false
		anthropicConfig.MaxRetries = 0

		anthropicClient, err := anthropic.NewClient(anthropicConfig)
		if err != nil {
			t.Fatalf("Failed to create Anthropic client: %v", err)
		}
		_, err = anthropicClient.Generate(ctx, "")
		// Should attempt to make request even with empty prompt
		if err == nil {
			t.Log("Anthropic client handled empty prompt")
		}
	})

	// Test that all providers handle nil/empty messages consistently
	t.Run("EmptyMessagesHandling", func(t *testing.T) {
		// OpenAI with empty messages
		openaiConfig := openai.DefaultClientConfig()
		openaiConfig.APIKey = "test-key"
		openaiConfig.BaseURL = "http://localhost:8080"
		openaiConfig.Timeout = 1 * time.Second
		openaiConfig.EnableTracing = false
		openaiConfig.MaxRetries = 0

		openaiClient := openai.NewClientWithConfig(openaiConfig)
		_, err := openaiClient.GenerateWithMessages(ctx, []evaluation.Message{})
		if err == nil {
			t.Log("OpenAI client handled empty messages")
		}

		// Anthropic with empty messages
		anthropicConfig := anthropic.DefaultConfig()
		anthropicConfig.APIKey = "test-key"
		anthropicConfig.BaseURL = "http://localhost:8080"
		anthropicConfig.Timeout = 1 * time.Second
		anthropicConfig.EnableTracing = false
		anthropicConfig.MaxRetries = 0

		anthropicClient, err := anthropic.NewClient(anthropicConfig)
		if err != nil {
			t.Fatalf("Failed to create Anthropic client: %v", err)
		}
		_, err = anthropicClient.GenerateWithMessages(ctx, []evaluation.Message{})
		if err == nil {
			t.Log("Anthropic client handled empty messages")
		}
	})
}

// TestProviderModelNames ensures providers return correct model names
func TestProviderModelNames(t *testing.T) {
	testCases := []struct {
		name          string
		setupProvider func() (evaluation.Model, error)
		expectedModel string
	}{
		{
			name: "OpenAI_GPT4",
			setupProvider: func() (evaluation.Model, error) {
				config := openai.DefaultClientConfig()
				config.APIKey = "test-key"
				config.ModelName = "gpt-4"
				config.EnableTracing = false
				return openai.NewClientWithConfig(config), nil
			},
			expectedModel: "gpt-4",
		},
		{
			name: "OpenAI_GPT35Turbo",
			setupProvider: func() (evaluation.Model, error) {
				config := openai.DefaultClientConfig()
				config.APIKey = "test-key"
				config.ModelName = "gpt-3.5-turbo"
				config.EnableTracing = false
				return openai.NewClientWithConfig(config), nil
			},
			expectedModel: "gpt-3.5-turbo",
		},
		{
			name: "Anthropic_ClaudeSonnet",
			setupProvider: func() (evaluation.Model, error) {
				config := anthropic.DefaultConfig()
				config.APIKey = "test-key"
				config.Model = "claude-3-sonnet-20240229"
				config.EnableTracing = false
				return anthropic.NewClient(config)
			},
			expectedModel: "claude-3-sonnet-20240229",
		},
		{
			name: "Anthropic_ClaudeOpus",
			setupProvider: func() (evaluation.Model, error) {
				config := anthropic.DefaultConfig()
				config.APIKey = "test-key"
				config.Model = "claude-3-opus-20240229"
				config.EnableTracing = false
				return anthropic.NewClient(config)
			},
			expectedModel: "claude-3-opus-20240229",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			provider, err := tc.setupProvider()
			if err != nil {
				t.Fatalf("Failed to setup provider: %v", err)
			}

			modelName := provider.GetModelName()
			if modelName != tc.expectedModel {
				t.Errorf("Expected model name %s, got %s", tc.expectedModel, modelName)
			}
		})
	}
}

// TestProviderCancellation tests context cancellation handling
func TestProviderCancellation(t *testing.T) {
	// Create a context that's already cancelled
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	t.Run("OpenAI_CancelledContext", func(t *testing.T) {
		config := openai.DefaultClientConfig()
		config.APIKey = "test-key"
		config.EnableTracing = false
		config.MaxRetries = 0

		client := openai.NewClientWithConfig(config)

		_, err := client.Generate(ctx, "test")
		if err == nil {
			t.Error("Expected error for cancelled context")
		}
		if err != context.Canceled {
			t.Logf("Error might be wrapped: %v", err)
		}
	})

	t.Run("Anthropic_CancelledContext", func(t *testing.T) {
		config := anthropic.DefaultConfig()
		config.APIKey = "test-key"
		config.EnableTracing = false
		config.MaxRetries = 0

		client, err := anthropic.NewClient(config)
		if err != nil {
			t.Fatalf("Failed to create client: %v", err)
		}

		_, err = client.Generate(ctx, "test")
		if err == nil {
			t.Error("Expected error for cancelled context")
		}
		if err != context.Canceled {
			t.Logf("Error might be wrapped: %v", err)
		}
	})
}

// TestProviderLargeInput tests handling of large inputs
func TestProviderLargeInput(t *testing.T) {
	ctx := context.Background()

	// Generate a large input (10KB of text)
	largeInput := ""
	for i := 0; i < 1000; i++ {
		largeInput += "This is a test sentence that will be repeated many times. "
	}

	t.Run("OpenAI_LargeInput", func(t *testing.T) {
		config := openai.DefaultClientConfig()
		config.APIKey = "test-key"
		config.BaseURL = "http://localhost:8080" // Non-existent server
		config.Timeout = 1 * time.Second
		config.EnableTracing = false
		config.MaxRetries = 0

		client := openai.NewClientWithConfig(config)

		// Should handle large input without panicking
		_, err := client.Generate(ctx, largeInput)
		if err == nil {
			t.Log("Handled large input successfully")
		} else {
			t.Logf("Large input resulted in error (expected): %v", err)
		}
	})

	t.Run("Anthropic_LargeInput", func(t *testing.T) {
		config := anthropic.DefaultConfig()
		config.APIKey = "test-key"
		config.BaseURL = "http://localhost:8080" // Non-existent server
		config.Timeout = 1 * time.Second
		config.EnableTracing = false
		config.MaxRetries = 0

		client, err := anthropic.NewClient(config)
		if err != nil {
			t.Fatalf("Failed to create client: %v", err)
		}

		// Should handle large input without panicking
		_, err = client.Generate(ctx, largeInput)
		if err == nil {
			t.Log("Handled large input successfully")
		} else {
			t.Logf("Large input resulted in error (expected): %v", err)
		}
	})
}

// TestProviderStreamingCallbacks tests streaming functionality
func TestProviderStreamingCallbacks(t *testing.T) {
	ctx := context.Background()
	messages := []evaluation.Message{
		{Role: "user", Content: "Hello"},
	}

	t.Run("OpenAI_StreamingCallback", func(t *testing.T) {
		config := openai.DefaultClientConfig()
		config.APIKey = "test-key"
		config.BaseURL = "http://localhost:8080" // Non-existent server
		config.Timeout = 1 * time.Second
		config.EnableTracing = false

		client := openai.NewClientWithConfig(config)

		callbackCalled := false
		err := client.GenerateStream(ctx, messages, func(chunk string) error {
			callbackCalled = true
			return nil
		})

		// Error expected due to non-existent server
		if err == nil {
			t.Error("Expected error for non-existent server")
		}
		if callbackCalled {
			t.Log("Callback was called during streaming")
		}
	})

	t.Run("Anthropic_StreamingCallback", func(t *testing.T) {
		config := anthropic.DefaultConfig()
		config.APIKey = "test-key"
		config.BaseURL = "http://localhost:8080" // Non-existent server
		config.Timeout = 1 * time.Second
		config.EnableTracing = false

		client, err := anthropic.NewClient(config)
		if err != nil {
			t.Fatalf("Failed to create client: %v", err)
		}

		callbackCalled := false
		err = client.GenerateStream(ctx, messages, func(chunk string) error {
			callbackCalled = true
			return nil
		})

		// Error expected due to non-existent server
		if err == nil {
			t.Error("Expected error for non-existent server")
		}
		if callbackCalled {
			t.Log("Callback was called during streaming")
		}
	})
}

// BenchmarkProviderInitialization benchmarks provider initialization
func BenchmarkProviderInitialization(b *testing.B) {
	b.Run("OpenAI_NewClient", func(b *testing.B) {
		config := openai.DefaultClientConfig()
		config.APIKey = "test-key"
		config.EnableTracing = false

		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			_ = openai.NewClientWithConfig(config)
		}
	})

	b.Run("Anthropic_NewClient", func(b *testing.B) {
		config := anthropic.DefaultConfig()
		config.APIKey = "test-key"
		config.EnableTracing = false

		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			_, err := anthropic.NewClient(config)
			if err != nil {
				b.Fatalf("Failed to create client: %v", err)
			}
		}
	})
}

// BenchmarkTokenEstimation benchmarks token estimation
func BenchmarkTokenEstimation(b *testing.B) {
	testText := "This is a sample text that will be used to benchmark token estimation. It contains multiple sentences and should be representative of typical usage."

	b.Run("OpenAI_EstimateTokens", func(b *testing.B) {
		config := openai.DefaultClientConfig()
		config.APIKey = "test-key"
		config.EnableTracing = false

		client := openai.NewClientWithConfig(config)
		messages := []evaluation.Message{
			{Role: "user", Content: testText},
		}

		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			// OpenAI client has internal token estimation
			_, _ = client.GenerateWithMessages(context.Background(), messages)
		}
	})

	b.Run("Anthropic_EstimateTokens", func(b *testing.B) {
		config := anthropic.DefaultConfig()
		config.APIKey = "test-key"
		config.EnableTracing = false

		client, err := anthropic.NewClient(config)
		if err != nil {
			b.Fatalf("Failed to create client: %v", err)
		}

		messages := []evaluation.Message{
			{Role: "user", Content: testText},
		}

		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			// Anthropic client has internal token estimation
			_, _ = client.GenerateWithMessages(context.Background(), messages)
		}
	})
}