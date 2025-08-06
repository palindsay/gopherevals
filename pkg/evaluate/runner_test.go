package evaluate

import (
	"context"
	"testing"
	"time"

	"github.com/gopherevals/gopherevals/pkg/core"
)

// MockModel for testing
type MockModel struct {
	responses map[string]string
	delay     time.Duration
}

func (m *MockModel) Generate(ctx context.Context, prompt string) (string, error) {
	if m.delay > 0 {
		time.Sleep(m.delay)
	}

	if response, ok := m.responses[prompt]; ok {
		return response, nil
	}
	return "default response", nil
}

func (m *MockModel) GenerateWithMessages(ctx context.Context, messages []core.Message) (string, error) {
	for i := len(messages) - 1; i >= 0; i-- {
		if messages[i].Role == "user" {
			return m.Generate(ctx, messages[i].Content)
		}
	}
	return "default response", nil
}

func (m *MockModel) GetModelName() string {
	return "mock-model"
}

// MockEvaluator for testing
type MockEvaluator struct {
	name  string
	score float64
	pass  bool
}

func (e *MockEvaluator) Name() string {
	return e.name
}

func (e *MockEvaluator) Evaluate(ctx context.Context, input, output, expected string, context map[string]interface{}) (core.EvaluationResult, error) {
	return core.EvaluationResult{
		Score:       e.score,
		Passed:      e.pass,
		Explanation: "Mock evaluation",
		Metadata:    map[string]interface{}{},
	}, nil
}

func TestRunnerSequential(t *testing.T) {
	model := &MockModel{
		responses: map[string]string{
			"test1": "response1",
			"test2": "response2",
		},
	}

	dataset := &core.Dataset{
		Name: "test_dataset",
		TestCases: []core.TestCase{
			{ID: "1", Input: "test1", ExpectedOutput: "response1"},
			{ID: "2", Input: "test2", ExpectedOutput: "response2"},
		},
	}

	evaluators := []core.Evaluator{
		&MockEvaluator{name: "eval1", score: 1.0, pass: true},
		&MockEvaluator{name: "eval2", score: 0.8, pass: true},
	}

	config := &RunConfig{
		Parallel: false,
		Verbose:  false,
	}

	ctx := context.Background()
	run, err := Run(ctx, model, dataset, evaluators, config)
	if err != nil {
		t.Fatalf("Run failed: %v", err)
	}

	// Verify results
	if len(run.Results) != 2 {
		t.Errorf("Expected 2 results, got %d", len(run.Results))
	}

	if run.Summary.TotalTestCases != 2 {
		t.Errorf("Expected 2 total test cases, got %d", run.Summary.TotalTestCases)
	}

	if run.Summary.PassedTestCases != 2 {
		t.Errorf("Expected 2 passed test cases, got %d", run.Summary.PassedTestCases)
	}

	// Check first result
	result := run.Results[0]
	if result.TestCaseID != "1" {
		t.Errorf("Expected test case ID '1', got '%s'", result.TestCaseID)
	}

	if result.Output != "response1" {
		t.Errorf("Expected output 'response1', got '%s'", result.Output)
	}

	if len(result.EvaluatorScores) != 2 {
		t.Errorf("Expected 2 evaluator scores, got %d", len(result.EvaluatorScores))
	}
}

func TestRunnerParallel(t *testing.T) {
	model := &MockModel{
		responses: map[string]string{
			"test1": "response1",
			"test2": "response2",
			"test3": "response3",
		},
		delay: 10 * time.Millisecond,
	}

	dataset := &core.Dataset{
		Name: "test_dataset",
		TestCases: []core.TestCase{
			{ID: "1", Input: "test1"},
			{ID: "2", Input: "test2"},
			{ID: "3", Input: "test3"},
		},
	}

	evaluators := []core.Evaluator{
		&MockEvaluator{name: "eval1", score: 1.0, pass: true},
	}

	config := &RunConfig{
		Parallel:      true,
		MaxConcurrent: 2,
		Verbose:       false,
	}

	ctx := context.Background()
	start := time.Now()
	run, err := Run(ctx, model, dataset, evaluators, config)
	duration := time.Since(start)

	if err != nil {
		t.Fatalf("Run failed: %v", err)
	}

	// Verify parallel execution (should be faster than sequential)
	// Sequential would take at least 30ms (3 * 10ms)
	// Parallel with max 2 should take around 20ms
	if duration > 35*time.Millisecond {
		t.Logf("Warning: Parallel execution took %v, might not be running in parallel", duration)
	}

	if len(run.Results) != 3 {
		t.Errorf("Expected 3 results, got %d", len(run.Results))
	}
}

func TestRunnerTimeout(t *testing.T) {
	model := &MockModel{
		responses: map[string]string{
			"test": "response",
		},
		delay: 100 * time.Millisecond,
	}

	dataset := &core.Dataset{
		Name: "test_dataset",
		TestCases: []core.TestCase{
			{ID: "1", Input: "test"},
		},
	}

	evaluators := []core.Evaluator{
		&MockEvaluator{name: "eval1", score: 1.0, pass: true},
	}

	config := &RunConfig{
		Parallel: false,
		Timeout:  50 * time.Millisecond, // Shorter than model delay
		Verbose:  false,
	}

	ctx := context.Background()
	run, err := Run(ctx, model, dataset, evaluators, config)

	// Should not error, but result should indicate timeout
	if err != nil {
		t.Fatalf("Run failed: %v", err)
	}

	if len(run.Results) != 1 {
		t.Errorf("Expected 1 result, got %d", len(run.Results))
	}
}

func TestCalculateSummary(t *testing.T) {
	runner := &Runner{
		evaluators: []core.Evaluator{
			&MockEvaluator{name: "eval1", score: 1.0, pass: true},
		},
	}

	results := []core.TestCaseResult{
		{
			TestCaseID: "1",
			EvaluatorScores: map[string]core.EvaluationResult{
				"eval1": {Score: 1.0, Passed: true},
			},
			ExecutionTime: 10 * time.Millisecond,
		},
		{
			TestCaseID: "2",
			EvaluatorScores: map[string]core.EvaluationResult{
				"eval1": {Score: 0.5, Passed: false},
			},
			ExecutionTime: 20 * time.Millisecond,
		},
	}

	summary := runner.calculateSummary(results)

	if summary.TotalTestCases != 2 {
		t.Errorf("Expected 2 total test cases, got %d", summary.TotalTestCases)
	}

	if summary.PassedTestCases != 1 {
		t.Errorf("Expected 1 passed test case, got %d", summary.PassedTestCases)
	}

	if summary.FailedTestCases != 1 {
		t.Errorf("Expected 1 failed test case, got %d", summary.FailedTestCases)
	}

	if summary.TotalExecutionTime != 30*time.Millisecond {
		t.Errorf("Expected total execution time 30ms, got %v", summary.TotalExecutionTime)
	}
}
