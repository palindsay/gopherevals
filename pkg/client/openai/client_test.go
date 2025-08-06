package openai

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gopherevals/gopherevals/pkg/core"
)

func TestClientGenerate(t *testing.T) {
	// Mock server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			t.Errorf("Expected POST method, got %s", r.Method)
		}

		if !strings.Contains(r.URL.Path, "/chat/completions") {
			t.Errorf("Expected /chat/completions path, got %s", r.URL.Path)
		}

		// Check request body
		var req ChatCompletionRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatalf("Failed to decode request: %v", err)
		}

		if req.Model != "test-model" {
			t.Errorf("Expected model 'test-model', got '%s'", req.Model)
		}

		if len(req.Messages) != 1 {
			t.Errorf("Expected 1 message, got %d", len(req.Messages))
		}

		if req.Messages[0].Content != "test prompt" {
			t.Errorf("Expected content 'test prompt', got '%s'", req.Messages[0].Content)
		}

		// Mock response
		resp := ChatCompletionResponse{
			ID:      "test-id",
			Object:  "chat.completion",
			Created: 1234567890,
			Model:   "test-model",
			Choices: []Choice{
				{
					Index: 0,
					Message: core.Message{
						Role:    "assistant",
						Content: "test response",
					},
					FinishReason: "stop",
				},
			},
			Usage: Usage{
				PromptTokens:     10,
				CompletionTokens: 20,
				TotalTokens:      30,
			},
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	// Create client
	client := NewClient(server.URL, "test-api-key", "test-model")

	// Test Generate
	ctx := context.Background()
	response, err := client.Generate(ctx, "test prompt")
	if err != nil {
		t.Fatalf("Generate failed: %v", err)
	}

	if response != "test response" {
		t.Errorf("Expected response 'test response', got '%s'", response)
	}
}

func TestClientGenerateWithMessages(t *testing.T) {
	// Mock server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req ChatCompletionRequest
		json.NewDecoder(r.Body).Decode(&req)

		// Check messages
		if len(req.Messages) != 2 {
			t.Errorf("Expected 2 messages, got %d", len(req.Messages))
		}

		// Mock response
		resp := ChatCompletionResponse{
			Choices: []Choice{
				{
					Message: core.Message{
						Role:    "assistant",
						Content: "multi-message response",
					},
				},
			},
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := NewClient(server.URL, "test-api-key", "test-model")

	messages := []core.Message{
		{Role: "system", Content: "You are a helpful assistant"},
		{Role: "user", Content: "Hello"},
	}

	ctx := context.Background()
	response, err := client.GenerateWithMessages(ctx, messages)
	if err != nil {
		t.Fatalf("GenerateWithMessages failed: %v", err)
	}

	if response != "multi-message response" {
		t.Errorf("Expected response 'multi-message response', got '%s'", response)
	}
}

func TestClientError(t *testing.T) {
	// Mock server that returns error
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		resp := ErrorResponse{
			Error: struct {
				Message string `json:"message"`
				Type    string `json:"type"`
				Code    string `json:"code"`
			}{
				Message: "Invalid request",
				Type:    "invalid_request_error",
				Code:    "invalid_api_key",
			},
		}
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := NewClient(server.URL, "invalid-api-key", "test-model")

	ctx := context.Background()
	_, err := client.Generate(ctx, "test prompt")
	if err == nil {
		t.Error("Expected error for bad request, got nil")
	}

	if !strings.Contains(err.Error(), "Invalid request") {
		t.Errorf("Expected error message to contain 'Invalid request', got: %v", err)
	}
}

func TestClientGetModelName(t *testing.T) {
	client := NewClient("", "test-api-key", "gpt-3.5-turbo")

	if client.GetModelName() != "gpt-3.5-turbo" {
		t.Errorf("Expected model name 'gpt-3.5-turbo', got '%s'", client.GetModelName())
	}
}

func TestNewClientDefaults(t *testing.T) {
	client := NewClient("", "test-api-key", "gpt-4")

	if client.GetModelName() != "gpt-4" {
		t.Errorf("Expected model 'gpt-4', got '%s'", client.GetModelName())
	}

	// Should use default base URL when empty string is provided
	expectedBaseURL := "https://api.openai.com/v1"
	if client.baseURL != expectedBaseURL {
		t.Errorf("Expected default baseURL '%s', got '%s'", expectedBaseURL, client.baseURL)
	}

	if client.apiKey != "test-api-key" {
		t.Errorf("Expected apiKey 'test-api-key', got '%s'", client.apiKey)
	}
}

func TestGetUsage(t *testing.T) {
	// Mock server that returns usage information
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		resp := ChatCompletionResponse{
			Choices: []Choice{
				{
					Message: core.Message{
						Role:    "assistant",
						Content: "test response",
					},
				},
			},
			Usage: Usage{
				PromptTokens:     15,
				CompletionTokens: 25,
				TotalTokens:      40,
			},
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := NewClient(server.URL, "test-api-key", "test-model")

	ctx := context.Background()
	messages := []core.Message{
		{Role: "user", Content: "test prompt"},
	}

	usage, err := client.GetUsage(ctx, messages)
	if err != nil {
		t.Fatalf("GetUsage failed: %v", err)
	}

	if usage.PromptTokens != 15 {
		t.Errorf("Expected prompt tokens 15, got %d", usage.PromptTokens)
	}

	if usage.CompletionTokens != 25 {
		t.Errorf("Expected completion tokens 25, got %d", usage.CompletionTokens)
	}

	if usage.TotalTokens != 40 {
		t.Errorf("Expected total tokens 40, got %d", usage.TotalTokens)
	}
}

func TestUsageStruct(t *testing.T) {
	usage := &Usage{
		PromptTokens:     10,
		CompletionTokens: 20,
		TotalTokens:      30,
	}

	if usage.PromptTokens != 10 {
		t.Errorf("Expected PromptTokens=10, got %d", usage.PromptTokens)
	}

	if usage.CompletionTokens != 20 {
		t.Errorf("Expected CompletionTokens=20, got %d", usage.CompletionTokens)
	}

	if usage.TotalTokens != 30 {
		t.Errorf("Expected TotalTokens=30, got %d", usage.TotalTokens)
	}
}

func TestClientNetworkError(t *testing.T) {
	// Use invalid URL to simulate network error
	client := NewClient("http://invalid-url-that-does-not-exist", "test-api-key", "test-model")

	ctx := context.Background()
	_, err := client.Generate(ctx, "test prompt")
	if err == nil {
		t.Error("Expected network error, got nil")
	}
}

func TestClientEmptyResponse(t *testing.T) {
	// Mock server that returns empty choices
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		resp := ChatCompletionResponse{
			Choices: []Choice{}, // Empty choices
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := NewClient(server.URL, "test-api-key", "test-model")

	ctx := context.Background()
	_, err := client.Generate(ctx, "test prompt")
	if err == nil {
		t.Error("Expected error for empty choices, got nil")
	}

	if !strings.Contains(err.Error(), "no completion choices") {
		t.Errorf("Expected error about 'no completion choices', got: %v", err)
	}
}

func TestClientMalformedJSON(t *testing.T) {
	// Mock server that returns invalid JSON
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{invalid json`))
	}))
	defer server.Close()

	client := NewClient(server.URL, "test-api-key", "test-model")

	ctx := context.Background()
	_, err := client.Generate(ctx, "test prompt")
	if err == nil {
		t.Error("Expected JSON parsing error, got nil")
	}
}

func TestClientNon200Status(t *testing.T) {
	// Mock server that returns 500 without proper error format
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("Internal Server Error"))
	}))
	defer server.Close()

	client := NewClient(server.URL, "test-api-key", "test-model")

	ctx := context.Background()
	_, err := client.Generate(ctx, "test prompt")
	if err == nil {
		t.Error("Expected error for 500 status, got nil")
	}
}

func TestClientContextCancellation(t *testing.T) {
	// Mock server with delay
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// This handler won't be reached because context will be cancelled
		resp := ChatCompletionResponse{
			Choices: []Choice{
				{
					Message: core.Message{
						Role:    "assistant",
						Content: "delayed response",
					},
				},
			},
		}
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := NewClient(server.URL, "test-api-key", "test-model")

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // Cancel immediately

	_, err := client.Generate(ctx, "test prompt")
	if err == nil {
		t.Error("Expected context cancellation error, got nil")
	}

	if !strings.Contains(err.Error(), "context canceled") {
		t.Errorf("Expected context cancellation error, got: %v", err)
	}
}

func TestClientCustomBaseURL(t *testing.T) {
	customURL := "https://custom-api.example.com/v1"
	client := NewClient(customURL, "test-key", "gpt-4")

	if client.baseURL != customURL {
		t.Errorf("Expected custom baseURL '%s', got '%s'", customURL, client.baseURL)
	}
}
