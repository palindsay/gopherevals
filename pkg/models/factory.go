package models

import (
	"fmt"

	"github.com/gopherevals/gopherevals/pkg/models/anthropic"
	"github.com/gopherevals/gopherevals/pkg/models/bedrock"
	"github.com/gopherevals/gopherevals/pkg/models/cohere"
	"github.com/gopherevals/gopherevals/pkg/models/gemini"
	"github.com/gopherevals/gopherevals/pkg/models/huggingface"
	"github.com/gopherevals/gopherevals/pkg/models/lmstudio"
	"github.com/gopherevals/gopherevals/pkg/models/localai"
	"github.com/gopherevals/gopherevals/pkg/models/ollama"
	"github.com/gopherevals/gopherevals/pkg/models/openai"
	"github.com/gopherevals/gopherevals/pkg/models/textgenwebui"
	"github.com/gopherevals/gopherevals/pkg/models/vllm"
	"github.com/gopherevals/gopherevals/pkg/evaluation"
)

// ModelFactory provides a unified interface for creating LLM clients
type ModelFactory struct {
	// providers maps provider names to their creation functions
	providers map[string]ProviderFactory
}

// ProviderFactory defines the interface for creating provider-specific clients
type ProviderFactory interface {
	CreateClient(config map[string]interface{}) (evaluation.Model, error)
	GetDefaultConfig() map[string]interface{}
	GetConfigSchema() ConfigSchema
}

// ConfigSchema defines the schema for provider configuration
type ConfigSchema struct {
	Provider    string                    `json:"provider"`
	Description string                    `json:"description"`
	Required    []string                  `json:"required"`
	Properties  map[string]PropertySchema `json:"properties"`
	Examples    []map[string]interface{}  `json:"examples"`
}

// PropertySchema defines the schema for a configuration property
type PropertySchema struct {
	Type        string      `json:"type"`
	Description string      `json:"description"`
	Default     interface{} `json:"default,omitempty"`
	Enum        []string    `json:"enum,omitempty"`
	Minimum     *float64    `json:"minimum,omitempty"`
	Maximum     *float64    `json:"maximum,omitempty"`
}

// NewModelFactory creates a new model factory with all supported providers
func NewModelFactory() *ModelFactory {
	factory := &ModelFactory{
		providers: make(map[string]ProviderFactory),
	}

	// Register all providers
	factory.providers["openai"] = &OpenAIFactory{}
	factory.providers["anthropic"] = &AnthropicFactory{}
	factory.providers["gemini"] = &GeminiFactory{}
	factory.providers["vertex"] = &GeminiFactory{} // Alias for Vertex AI
	factory.providers["cohere"] = &CohereFactory{}
	factory.providers["ollama"] = &OllamaFactory{}
	factory.providers["vllm"] = &VLLMFactory{}
	factory.providers["localai"] = &LocalAIFactory{}
	factory.providers["lmstudio"] = &LMStudioFactory{}
	factory.providers["textgenwebui"] = &TextGenWebUIFactory{}
	factory.providers["text-generation-webui"] = &TextGenWebUIFactory{} // Alias
	factory.providers["huggingface"] = &HuggingFaceFactory{}
	factory.providers["bedrock"] = &BedrockFactory{}

	return factory
}

// CreateClient creates a client for the specified provider
func (f *ModelFactory) CreateClient(provider string, config map[string]interface{}) (evaluation.Model, error) {
	factory, exists := f.providers[provider]
	if !exists {
		return nil, fmt.Errorf("unsupported provider: %s", provider)
	}

	return factory.CreateClient(config)
}

// GetSupportedProviders returns a list of all supported providers
func (f *ModelFactory) GetSupportedProviders() []string {
	var providers []string
	for provider := range f.providers {
		// Skip aliases
		if provider != "vertex" && provider != "text-generation-webui" {
			providers = append(providers, provider)
		}
	}
	return providers
}

// GetProviderSchema returns the configuration schema for a provider
func (f *ModelFactory) GetProviderSchema(provider string) (*ConfigSchema, error) {
	factory, exists := f.providers[provider]
	if !exists {
		return nil, fmt.Errorf("unsupported provider: %s", provider)
	}

	schema := factory.GetConfigSchema()
	return &schema, nil
}

// GetProviderDefaults returns the default configuration for a provider
func (f *ModelFactory) GetProviderDefaults(provider string) (map[string]interface{}, error) {
	factory, exists := f.providers[provider]
	if !exists {
		return nil, fmt.Errorf("unsupported provider: %s", provider)
	}

	return factory.GetDefaultConfig(), nil
}

// OpenAIFactory creates OpenAI clients
type OpenAIFactory struct{}

func (f *OpenAIFactory) CreateClient(config map[string]interface{}) (evaluation.Model, error) {
	baseURL, _ := config["base_url"].(string)
	apiKey, _ := config["api_key"].(string)
	model, _ := config["model"].(string)

	if apiKey == "" {
		return nil, fmt.Errorf("openai: api_key is required")
	}
	if model == "" {
		return nil, fmt.Errorf("openai: model is required")
	}

	return openai.NewClient(baseURL, apiKey, model), nil
}

func (f *OpenAIFactory) GetDefaultConfig() map[string]interface{} {
	return map[string]interface{}{
		"base_url":    "https://api.openai.com/v1",
		"model":       "gpt-3.5-turbo",
		"temperature": 0.7,
		"max_tokens":  1000,
	}
}

func (f *OpenAIFactory) GetConfigSchema() ConfigSchema {
	return ConfigSchema{
		Provider:    "openai",
		Description: "OpenAI GPT models and compatible APIs",
		Required:    []string{"api_key", "model"},
		Properties: map[string]PropertySchema{
			"base_url": {
				Type:        "string",
				Description: "Base URL for the API",
				Default:     "https://api.openai.com/v1",
			},
			"api_key": {
				Type:        "string",
				Description: "OpenAI API key",
			},
			"model": {
				Type:        "string",
				Description: "Model name to use",
				Enum:        []string{"gpt-4", "gpt-4-turbo", "gpt-3.5-turbo", "gpt-3.5-turbo-16k"},
			},
		},
		Examples: []map[string]interface{}{
			{
				"provider": "openai",
				"api_key":  "your-api-key-here",
				"model":    "gpt-4",
			},
		},
	}
}

// AnthropicFactory creates Anthropic clients
type AnthropicFactory struct{}

func (f *AnthropicFactory) CreateClient(config map[string]interface{}) (evaluation.Model, error) {
	anthropicConfig := anthropic.Config{}

	if baseURL, ok := config["base_url"].(string); ok {
		anthropicConfig.BaseURL = baseURL
	}
	if apiKey, ok := config["api_key"].(string); ok {
		anthropicConfig.APIKey = apiKey
	}
	if model, ok := config["model"].(string); ok {
		anthropicConfig.Model = model
	}
	if maxTokens, ok := config["max_tokens"].(int); ok {
		anthropicConfig.MaxTokens = maxTokens
	}
	if temp, ok := config["temperature"].(float64); ok {
		anthropicConfig.Temperature = &temp
	}

	return anthropic.NewClient(anthropicConfig)
}

func (f *AnthropicFactory) GetDefaultConfig() map[string]interface{} {
	return map[string]interface{}{
		"base_url":    "https://api.anthropic.com",
		"model":       "claude-3-sonnet-20240229",
		"max_tokens":  1000,
		"temperature": 0.7,
	}
}

func (f *AnthropicFactory) GetConfigSchema() ConfigSchema {
	return ConfigSchema{
		Provider:    "anthropic",
		Description: "Anthropic Claude models",
		Required:    []string{"api_key"},
		Properties: map[string]PropertySchema{
			"api_key": {
				Type:        "string",
				Description: "Anthropic API key",
			},
			"model": {
				Type:        "string",
				Description: "Claude model to use",
				Default:     "claude-3-sonnet-20240229",
				Enum:        []string{"claude-3-opus-20240229", "claude-3-sonnet-20240229", "claude-3-haiku-20240307"},
			},
		},
	}
}

// BedrockFactory creates Bedrock clients
type BedrockFactory struct{}

func (f *BedrockFactory) CreateClient(config map[string]interface{}) (evaluation.Model, error) {
	bedrockConfig := bedrock.Config{}

	if region, ok := config["region"].(string); ok {
		bedrockConfig.Region = region
	}
	if model, ok := config["model"].(string); ok {
		bedrockConfig.ModelID = model
	}
	if maxTokens, ok := config["max_tokens"].(int); ok {
		bedrockConfig.MaxTokens = maxTokens
	}

	return bedrock.NewClientFromConfig(bedrockConfig)
}

func (f *BedrockFactory) GetDefaultConfig() map[string]interface{} {
	return map[string]interface{}{
		"region":     "us-east-1",
		"model":      "anthropic.claude-3-sonnet-20240229-v1:0",
		"max_tokens": 1000,
	}
}

func (f *BedrockFactory) GetConfigSchema() ConfigSchema {
	return ConfigSchema{
		Provider:    "bedrock",
		Description: "Amazon Bedrock managed LLM service",
		Required:    []string{"region", "model"},
		Properties: map[string]PropertySchema{
			"region": {
				Type:        "string",
				Description: "AWS region",
				Default:     "us-east-1",
			},
			"model": {
				Type:        "string",
				Description: "Bedrock model ID",
				Enum:        []string{"anthropic.claude-3-sonnet-20240229-v1:0", "anthropic.claude-3-haiku-20240307-v1:0"},
			},
		},
	}
}

// Add remaining factories with similar patterns...

// OllamaFactory creates Ollama clients
type OllamaFactory struct{}

func (f *OllamaFactory) CreateClient(config map[string]interface{}) (evaluation.Model, error) {
	ollamaConfig := ollama.Config{}

	if baseURL, ok := config["base_url"].(string); ok {
		ollamaConfig.BaseURL = baseURL
	}
	if model, ok := config["model"].(string); ok {
		ollamaConfig.Model = model
	}
	if temp, ok := config["temperature"].(float64); ok {
		ollamaConfig.Temperature = temp
	}
	if topP, ok := config["top_p"].(float64); ok {
		ollamaConfig.TopP = topP
	}

	return ollama.NewClient(ollamaConfig)
}

func (f *OllamaFactory) GetDefaultConfig() map[string]interface{} {
	return map[string]interface{}{
		"base_url":    "http://localhost:11434",
		"model":       "llama2",
		"temperature": 0.7,
	}
}

func (f *OllamaFactory) GetConfigSchema() ConfigSchema {
	return ConfigSchema{
		Provider:    "ollama",
		Description: "Ollama local LLM server",
		Required:    []string{"model"},
		Properties: map[string]PropertySchema{
			"base_url": {
				Type:        "string",
				Description: "Ollama server URL",
				Default:     "http://localhost:11434",
			},
			"model": {
				Type:        "string",
				Description: "Model name (must be pulled in Ollama)",
			},
		},
	}
}

// Add simplified factories for remaining providers...
type GeminiFactory struct{}

func (f *GeminiFactory) CreateClient(config map[string]interface{}) (evaluation.Model, error) {
	geminiConfig := gemini.Config{}

	if apiKey, ok := config["api_key"].(string); ok {
		geminiConfig.APIKey = apiKey
	}
	if model, ok := config["model"].(string); ok {
		geminiConfig.Model = model
	}
	if useVertex, ok := config["use_vertex"].(bool); ok && useVertex {
		geminiConfig.UseVertex = true
		if projectID, ok := config["project_id"].(string); ok {
			geminiConfig.ProjectID = projectID
		}
	}

	return gemini.NewClient(geminiConfig)
}

func (f *GeminiFactory) GetDefaultConfig() map[string]interface{} {
	return map[string]interface{}{
		"model": "gemini-pro",
	}
}

func (f *GeminiFactory) GetConfigSchema() ConfigSchema {
	return ConfigSchema{
		Provider:    "gemini",
		Description: "Google Gemini models",
		Required:    []string{},
		Properties: map[string]PropertySchema{
			"api_key": {
				Type:        "string",
				Description: "Google API key (for Gemini API)",
			},
			"use_vertex": {
				Type:        "boolean",
				Description: "Use Vertex AI instead of Gemini API",
				Default:     false,
			},
		},
	}
}

type CohereFactory struct{}

func (f *CohereFactory) CreateClient(config map[string]interface{}) (evaluation.Model, error) {
	cohereConfig := cohere.Config{}

	if apiKey, ok := config["api_key"].(string); ok {
		cohereConfig.APIKey = apiKey
	}
	if model, ok := config["model"].(string); ok {
		cohereConfig.Model = model
	}

	return cohere.NewClient(cohereConfig)
}

func (f *CohereFactory) GetDefaultConfig() map[string]interface{} {
	return map[string]interface{}{
		"model": "command",
	}
}

func (f *CohereFactory) GetConfigSchema() ConfigSchema {
	return ConfigSchema{
		Provider:    "cohere",
		Description: "Cohere language models",
		Required:    []string{"api_key"},
		Properties: map[string]PropertySchema{
			"api_key": {
				Type:        "string",
				Description: "Cohere API key",
			},
		},
	}
}

type VLLMFactory struct{}

func (f *VLLMFactory) CreateClient(config map[string]interface{}) (evaluation.Model, error) {
	vllmConfig := vllm.Config{}

	if baseURL, ok := config["base_url"].(string); ok {
		vllmConfig.BaseURL = baseURL
	}
	if model, ok := config["model"].(string); ok {
		vllmConfig.Model = model
	}

	return vllm.NewClient(vllmConfig)
}

func (f *VLLMFactory) GetDefaultConfig() map[string]interface{} {
	return map[string]interface{}{
		"base_url": "http://localhost:8000",
	}
}

func (f *VLLMFactory) GetConfigSchema() ConfigSchema {
	return ConfigSchema{
		Provider:    "vllm",
		Description: "vLLM inference server",
		Required:    []string{},
		Properties: map[string]PropertySchema{
			"base_url": {
				Type:        "string",
				Description: "vLLM server URL",
				Default:     "http://localhost:8000",
			},
		},
	}
}

type LocalAIFactory struct{}

func (f *LocalAIFactory) CreateClient(config map[string]interface{}) (evaluation.Model, error) {
	localAIConfig := localai.Config{}

	if baseURL, ok := config["base_url"].(string); ok {
		localAIConfig.BaseURL = baseURL
	}
	if model, ok := config["model"].(string); ok {
		localAIConfig.Model = model
	}

	return localai.NewClient(localAIConfig)
}

func (f *LocalAIFactory) GetDefaultConfig() map[string]interface{} {
	return map[string]interface{}{
		"base_url": "http://localhost:8080",
	}
}

func (f *LocalAIFactory) GetConfigSchema() ConfigSchema {
	return ConfigSchema{
		Provider:    "localai",
		Description: "LocalAI inference server",
		Required:    []string{"model"},
		Properties: map[string]PropertySchema{
			"model": {
				Type:        "string",
				Description: "Model name",
			},
		},
	}
}

type LMStudioFactory struct{}

func (f *LMStudioFactory) CreateClient(config map[string]interface{}) (evaluation.Model, error) {
	lmstudioConfig := lmstudio.Config{}

	if baseURL, ok := config["base_url"].(string); ok {
		lmstudioConfig.BaseURL = baseURL
	}
	if model, ok := config["model"].(string); ok {
		lmstudioConfig.Model = model
	}

	return lmstudio.NewClient(lmstudioConfig)
}

func (f *LMStudioFactory) GetDefaultConfig() map[string]interface{} {
	return map[string]interface{}{
		"base_url": "http://localhost:1234",
	}
}

func (f *LMStudioFactory) GetConfigSchema() ConfigSchema {
	return ConfigSchema{
		Provider:    "lmstudio",
		Description: "LM Studio inference server",
		Required:    []string{},
		Properties: map[string]PropertySchema{
			"base_url": {
				Type:        "string",
				Description: "LM Studio server URL",
				Default:     "http://localhost:1234",
			},
		},
	}
}

type TextGenWebUIFactory struct{}

func (f *TextGenWebUIFactory) CreateClient(config map[string]interface{}) (evaluation.Model, error) {
	textgenConfig := textgenwebui.Config{}

	if baseURL, ok := config["base_url"].(string); ok {
		textgenConfig.BaseURL = baseURL
	}
	if model, ok := config["model"].(string); ok {
		textgenConfig.Model = model
	}

	return textgenwebui.NewClient(textgenConfig)
}

func (f *TextGenWebUIFactory) GetDefaultConfig() map[string]interface{} {
	return map[string]interface{}{
		"base_url": "http://localhost:5000",
	}
}

func (f *TextGenWebUIFactory) GetConfigSchema() ConfigSchema {
	return ConfigSchema{
		Provider:    "textgenwebui",
		Description: "text-generation-webui inference server",
		Required:    []string{},
		Properties: map[string]PropertySchema{
			"base_url": {
				Type:        "string",
				Description: "text-generation-webui server URL",
				Default:     "http://localhost:5000",
			},
		},
	}
}

type HuggingFaceFactory struct{}

func (f *HuggingFaceFactory) CreateClient(config map[string]interface{}) (evaluation.Model, error) {
	hfConfig := huggingface.Config{}

	if apiKey, ok := config["api_key"].(string); ok {
		hfConfig.APIKey = apiKey
	}
	if model, ok := config["model"].(string); ok {
		hfConfig.Model = model
	}

	return huggingface.NewClient(hfConfig)
}

func (f *HuggingFaceFactory) GetDefaultConfig() map[string]interface{} {
	return map[string]interface{}{
		"model": "microsoft/DialoGPT-large",
	}
}

func (f *HuggingFaceFactory) GetConfigSchema() ConfigSchema {
	return ConfigSchema{
		Provider:    "huggingface",
		Description: "HuggingFace Inference API",
		Required:    []string{"api_key"},
		Properties: map[string]PropertySchema{
			"api_key": {
				Type:        "string",
				Description: "HuggingFace API key",
			},
		},
	}
}
