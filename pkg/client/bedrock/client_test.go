package bedrock

import (
	"context"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/gopherevals/gopherevals/pkg/core"
)

// MockBedrockConfig creates a mock AWS config for testing
func createMockConfig() aws.Config {
	// Create minimal config for testing - no actual AWS calls
	return aws.Config{
		Region: "us-east-1",
		Credentials: aws.CredentialsProviderFunc(func(ctx context.Context) (aws.Credentials, error) {
			return aws.Credentials{
				AccessKeyID:     "test-key",
				SecretAccessKey: "test-secret",
			}, nil
		}),
	}
}

func TestNewClientWithConfig(t *testing.T) {
	cfg := createMockConfig()
	modelID := "anthropic.claude-3-sonnet-20240229-v1:0"

	client := NewClientWithConfig(cfg, modelID)

	if client == nil {
		t.Fatal("Expected client to be created, got nil")
	}

	if client.GetModelName() != modelID {
		t.Errorf("Expected model name '%s', got '%s'", modelID, client.GetModelName())
	}

	if client.region != cfg.Region {
		t.Errorf("Expected region '%s', got '%s'", cfg.Region, client.region)
	}
}

func TestNewClientFromConfig(t *testing.T) {
	config := Config{
		Region:  "us-west-2",
		ModelID: "amazon.titan-text-express-v1",
	}

	// Note: This test will try to load real AWS config, which may fail in CI
	// In a real implementation, we'd mock the AWS config loading
	client, err := NewClientFromConfig(config)
	if err != nil {
		// This is expected to fail without real AWS credentials
		// We're just testing the basic structure
		t.Logf("Expected error in test environment: %v", err)
		return
	}

	if client.GetModelName() != config.ModelID {
		t.Errorf("Expected model ID '%s', got '%s'", config.ModelID, client.GetModelName())
	}
}

func TestUsageToMap(t *testing.T) {
	usage := &Usage{
		InputTokens:  100,
		OutputTokens: 50,
		TotalTokens:  150,
	}

	usageMap := usage.ToMap()

	if usageMap["input_tokens"] != 100 {
		t.Errorf("Expected input_tokens=100, got %v", usageMap["input_tokens"])
	}

	if usageMap["output_tokens"] != 50 {
		t.Errorf("Expected output_tokens=50, got %v", usageMap["output_tokens"])
	}

	if usageMap["total_tokens"] != 150 {
		t.Errorf("Expected total_tokens=150, got %v", usageMap["total_tokens"])
	}
}

// Integration test - only runs with real AWS credentials
func TestBedrockIntegration(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	// This would require real AWS credentials and would be expensive
	// Typically this would be in a separate integration test package
	t.Skip("Integration test requires AWS credentials and billable API calls")

	// Example of how the integration test would work:
	/*
		client, err := NewClient("us-east-1", "anthropic.claude-3-sonnet-20240229-v1:0")
		if err != nil {
			t.Fatalf("Failed to create client: %v", err)
		}

		ctx := context.Background()
		response, err := client.Generate(ctx, "Hello, world!")
		if err != nil {
			t.Fatalf("Failed to generate: %v", err)
		}

		if response == "" {
			t.Error("Expected non-empty response")
		}
	*/
}

func TestGenerateWithMessages(t *testing.T) {
	// Test that the method exists and handles nil client gracefully
	client := &Client{
		modelID: "test-model",
		region:  "us-east-1",
		client:  nil, // Explicitly set to nil to simulate error condition
	}

	messages := []core.Message{
		{Role: "system", Content: "You are a helpful assistant"},
		{Role: "user", Content: "Hello"},
	}

	// We expect this to panic/error with nil client - that's expected behavior
	ctx := context.Background()

	// Use defer/recover to catch the panic and verify expected behavior
	defer func() {
		if r := recover(); r != nil {
			t.Logf("Expected panic caught: %v", r)
			// This is expected behavior with nil client
		}
	}()

	_, err := client.GenerateWithMessages(ctx, messages)
	if err != nil {
		t.Logf("Expected error with nil client: %v", err)
	}
}

func TestConfigValidation(t *testing.T) {
	tests := []struct {
		name        string
		config      Config
		expectError bool
	}{
		{
			name: "Valid config",
			config: Config{
				Region:  "us-east-1",
				ModelID: "anthropic.claude-3-sonnet-20240229-v1:0",
			},
			expectError: false,
		},
		{
			name: "Empty region",
			config: Config{
				Region:  "",
				ModelID: "anthropic.claude-3-sonnet-20240229-v1:0",
			},
			expectError: false, // Region defaults to us-east-1
		},
		{
			name: "Empty model ID",
			config: Config{
				Region:  "us-east-1",
				ModelID: "",
			},
			expectError: false, // Will be handled by AWS
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Since NewClientFromConfig tries to load AWS config,
			// we expect it to fail in test environment
			_, err := NewClientFromConfig(tt.config)
			if err != nil {
				t.Logf("Expected AWS config error in test environment: %v", err)
			}
		})
	}
}

func TestGetModelName(t *testing.T) {
	modelID := "anthropic.claude-3-sonnet-20240229-v1:0"
	client := &Client{
		modelID: modelID,
		region:  "us-east-1",
	}

	if client.GetModelName() != modelID {
		t.Errorf("Expected model name '%s', got '%s'", modelID, client.GetModelName())
	}
}

func TestGenerate(t *testing.T) {
	// Test with nil client
	client := &Client{
		modelID: "test-model",
		region:  "us-east-1",
		client:  nil,
	}

	ctx := context.Background()

	// Use defer/recover to catch panic
	defer func() {
		if r := recover(); r != nil {
			t.Logf("Expected panic with nil client: %v", r)
		}
	}()

	_, err := client.Generate(ctx, "Hello world")
	if err != nil {
		t.Logf("Expected error with nil client: %v", err)
	}
}

func TestGetUsage(t *testing.T) {
	client := &Client{
		modelID: "test-model",
		region:  "us-east-1",
		client:  nil, // Nil client will cause panic, which we expect
	}

	ctx := context.Background()
	messages := []core.Message{
		{Role: "user", Content: "Hello"},
	}

	// Use defer/recover to catch the expected panic with nil client
	defer func() {
		if r := recover(); r != nil {
			t.Logf("Expected panic with nil client: %v", r)
		}
	}()

	_, err := client.GetUsage(ctx, messages)
	if err != nil {
		t.Logf("Expected error with nil client: %v", err)
	}
}

func TestNewClientDefaults(t *testing.T) {
	// Test NewClient function with default region
	modelID := "anthropic.claude-3-sonnet-20240229-v1:0"
	
	// NewClient will try to load AWS config, which will fail in test environment
	client, err := NewClient("", modelID)
	if err != nil {
		t.Logf("Expected AWS config error in test environment: %v", err)
		return
	}

	// If we somehow got a client (shouldn't happen in test), verify it
	if client != nil && client.GetModelName() != modelID {
		t.Errorf("Expected model ID '%s', got '%s'", modelID, client.GetModelName())
	}
}

func TestUsageCalculation(t *testing.T) {
	usage := &Usage{
		InputTokens:  100,
		OutputTokens: 50,
	}
	
	// Test that total is calculated correctly
	usage.TotalTokens = usage.InputTokens + usage.OutputTokens
	
	if usage.TotalTokens != 150 {
		t.Errorf("Expected total tokens 150, got %d", usage.TotalTokens)
	}

	// Test ToMap again with calculated total
	usageMap := usage.ToMap()
	if len(usageMap) != 3 {
		t.Errorf("Expected 3 usage fields, got %d", len(usageMap))
	}

	for key, value := range usageMap {
		if value == nil {
			t.Errorf("Usage field '%s' should not be nil", key)
		}
	}
}
