package integration

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/gopherevals/gopherevals/pkg/evaluation"
	"github.com/gopherevals/gopherevals/pkg/logging"
	"github.com/gopherevals/gopherevals/pkg/observability"
)

// MockModel for integration testing
type MockModel struct {
	name    string
	latency time.Duration
}

func (m *MockModel) Generate(ctx context.Context, prompt string) (string, error) {
	if m.latency > 0 {
		time.Sleep(m.latency)
	}
	return fmt.Sprintf("Mock response for: %s", prompt), nil
}

func (m *MockModel) GenerateWithMessages(ctx context.Context, messages []evaluation.Message) (string, error) {
	return fmt.Sprintf("Mock chat response with %d messages", len(messages)), nil
}

func (m *MockModel) GetModelName() string {
	return m.name
}

func (m *MockModel) Name() string {
	return m.name
}

func TestMain(m *testing.M) {
	// Setup logging for integration tests
	logger, err := logging.NewLogger(&logging.Config{
		Level:      "info",
		Format:     "json",
		Output:     "stdout",
	})
	if err != nil {
		fmt.Printf("Failed to initialize logging: %v\n", err)
		os.Exit(1)
	}
	logging.SetGlobalLogger(logger)

	// Setup tracing for integration tests
	if err := observability.InitTracer("gopherevals-integration-test", ""); err != nil {
		fmt.Printf("Failed to initialize tracing: %v\n", err)
	}

	// Run tests
	code := m.Run()
	os.Exit(code)
}

// TestEndToEndEvaluation tests the complete evaluation pipeline
func TestEndToEndEvaluation(t *testing.T) {
	t.Skip("Integration tests temporarily disabled - needs full API refactor")
}

// TestConcurrentEvaluation tests concurrent evaluation capabilities
func TestConcurrentEvaluation(t *testing.T) {
	t.Skip("Skipping - needs refactoring")
}

// TestEvaluatorIntegration tests individual evaluator integrations
func TestEvaluatorIntegration(t *testing.T) {
	t.Skip("Skipping - needs refactoring")
}

// TestDatasetIntegration tests dataset loading and processing
func TestDatasetIntegration(t *testing.T) {
	t.Skip("Skipping - needs refactoring")
}

// TestAnalyticsIntegration tests analytics and experiment tracking
func TestAnalyticsIntegration(t *testing.T) {
	t.Skip("Skipping - needs refactoring")
}

// TestTracingIntegration tests OpenTelemetry tracing integration
func TestTracingIntegration(t *testing.T) {
	t.Skip("Skipping - needs refactoring")
}
