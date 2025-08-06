// Package core defines the fundamental interfaces and data structures for the
// GopherEvals framework. This package provides the contract that all models,
// evaluators, and other components must implement.
//
// The core abstractions include:
//   - Model interface for LLM providers
//   - Evaluator interface for evaluation metrics
//   - Data structures for test cases, results, and configurations
//
// This package serves as the foundation for the entire evaluation system
// and ensures consistency across different implementations.
package core

import (
	"context"
	"time"
)

// Model defines the interface for LLM providers
type Model interface {
	// Generate takes a context and a prompt, and returns the model's response
	Generate(ctx context.Context, prompt string) (string, error)

	// GenerateWithMessages supports message-based interactions for chat models
	GenerateWithMessages(ctx context.Context, messages []Message) (string, error)

	// GetModelName returns the name/identifier of the model
	GetModelName() string
}

// ModelInfo provides metadata about a model
type ModelInfo struct {
	Provider     string   `json:"provider"`     // Provider name (e.g., "openai", "anthropic")
	Name         string   `json:"name"`         // Model name (e.g., "gpt-4", "claude-3-sonnet")
	Type         string   `json:"type"`         // Model type (e.g., "chat", "completion")
	MaxTokens    int      `json:"max_tokens"`   // Maximum tokens supported
	Capabilities []string `json:"capabilities"` // Supported capabilities
}

// Message represents a single message in a conversation
type Message struct {
	Role    string `json:"role"` // "system", "user", "assistant"
	Content string `json:"content"`
}

// Evaluator defines the interface for evaluation metrics
type Evaluator interface {
	// Name returns the name of the evaluator
	Name() string

	// Evaluate takes test case data and returns a score and optional metadata
	Evaluate(ctx context.Context, input string, output string, expected string, context map[string]interface{}) (EvaluationResult, error)
}

// EvaluationResult contains the result of a single evaluation
type EvaluationResult struct {
	Score       float64                `json:"score"`       // Numeric score (0-1 for most metrics)
	Passed      bool                   `json:"passed"`      // Whether the evaluation passed
	Explanation string                 `json:"explanation"` // Human-readable explanation
	Metadata    map[string]interface{} `json:"metadata"`    // Additional metadata
}

// TestCase represents a single test case in an evaluation dataset
type TestCase struct {
	ID             string                 `json:"id"`
	Input          string                 `json:"input"`
	ExpectedOutput string                 `json:"expected_output,omitempty"`
	Context        map[string]interface{} `json:"context,omitempty"`
}

// Dataset represents a collection of test cases
type Dataset struct {
	Name      string     `json:"name"`
	TestCases []TestCase `json:"test_cases"`
}

// EvaluationRun represents a complete evaluation run
type EvaluationRun struct {
	ID          string                 `json:"id"`
	DatasetName string                 `json:"dataset_name"`
	ModelName   string                 `json:"model_name"`
	StartTime   time.Time              `json:"start_time"`
	EndTime     time.Time              `json:"end_time"`
	Results     []TestCaseResult       `json:"results"`
	Summary     EvaluationSummary      `json:"summary"`
	Config      map[string]interface{} `json:"config"`
}

// TestCaseResult represents the results for a single test case
type TestCaseResult struct {
	TestCaseID      string                      `json:"test_case_id"`
	Input           string                      `json:"input"`
	Output          string                      `json:"output"`
	ExpectedOutput  string                      `json:"expected_output,omitempty"`
	EvaluatorScores map[string]EvaluationResult `json:"evaluator_scores"`
	Metadata        map[string]interface{}      `json:"metadata"`
	ExecutionTime   time.Duration               `json:"execution_time"`
}

// EvaluationSummary provides aggregate statistics for an evaluation run
type EvaluationSummary struct {
	TotalTestCases     int                `json:"total_test_cases"`
	PassedTestCases    int                `json:"passed_test_cases"`
	FailedTestCases    int                `json:"failed_test_cases"`
	AverageScores      map[string]float64 `json:"average_scores"`
	TotalExecutionTime time.Duration      `json:"total_execution_time"`
}

// Config represents the configuration for an evaluation run
type Config struct {
	Model      ModelConfig       `yaml:"model"`
	Dataset    DatasetConfig     `yaml:"dataset"`
	Evaluators []EvaluatorConfig `yaml:"evaluators"`
	Output     OutputConfig      `yaml:"output"`
	Tracing    TracingConfig     `yaml:"tracing"`
}

// ModelConfig specifies the model configuration
type ModelConfig struct {
	Provider string                 `yaml:"provider"` // "openai", "anthropic", "gemini", "cohere", "ollama", etc.
	Name     string                 `yaml:"name"`     // Deprecated: use "model" in Config instead
	Config   map[string]interface{} `yaml:"config"`
}

// DatasetConfig specifies the dataset configuration
type DatasetConfig struct {
	Path   string `yaml:"path"`
	Format string `yaml:"format"` // "jsonl", "json"
}

// EvaluatorConfig specifies an evaluator configuration
type EvaluatorConfig struct {
	Name   string                 `yaml:"name"`
	Config map[string]interface{} `yaml:"config"`
}

// OutputConfig specifies output options
type OutputConfig struct {
	Console bool   `yaml:"console"`
	File    string `yaml:"file"`
	Format  string `yaml:"format"` // "json", "yaml", "table"
}

// TracingConfig specifies OpenTelemetry tracing configuration
type TracingConfig struct {
	Enabled      bool   `yaml:"enabled"`
	ServiceName  string `yaml:"service_name"`
	Endpoint     string `yaml:"endpoint"`
	ExporterType string `yaml:"exporter_type"` // "otlp", "jaeger", "zipkin"
}
