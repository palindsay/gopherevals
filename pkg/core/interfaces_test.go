package core

import (
	"context"
	"testing"
	"time"
)

// MockModel for testing interfaces
type MockModel struct {
	name      string
	responses map[string]string
}

func (m *MockModel) Generate(ctx context.Context, prompt string) (string, error) {
	if response, ok := m.responses[prompt]; ok {
		return response, nil
	}
	return "default response", nil
}

func (m *MockModel) GenerateWithMessages(ctx context.Context, messages []Message) (string, error) {
	for i := len(messages) - 1; i >= 0; i-- {
		if messages[i].Role == "user" {
			return m.Generate(ctx, messages[i].Content)
		}
	}
	return "No user message found", nil
}

func (m *MockModel) GetModelName() string {
	return m.name
}

// MockEvaluator for testing interfaces
type MockEvaluator struct {
	name   string
	result EvaluationResult
}

func (e *MockEvaluator) Name() string {
	return e.name
}

func (e *MockEvaluator) Evaluate(ctx context.Context, input, output, expected string, context map[string]interface{}) (EvaluationResult, error) {
	return e.result, nil
}

func TestMessage(t *testing.T) {
	msg := Message{
		Role:    "user",
		Content: "Hello world",
	}
	
	if msg.Role != "user" {
		t.Errorf("Expected role 'user', got '%s'", msg.Role)
	}
	
	if msg.Content != "Hello world" {
		t.Errorf("Expected content 'Hello world', got '%s'", msg.Content)
	}
}

func TestEvaluationResult(t *testing.T) {
	result := EvaluationResult{
		Score:       0.85,
		Passed:      true,
		Explanation: "Good result",
		Metadata:    map[string]interface{}{"test": true},
	}
	
	if result.Score != 0.85 {
		t.Errorf("Expected score 0.85, got %f", result.Score)
	}
	
	if !result.Passed {
		t.Error("Expected result to pass")
	}
	
	if result.Explanation != "Good result" {
		t.Errorf("Expected explanation 'Good result', got '%s'", result.Explanation)
	}
	
	if result.Metadata["test"] != true {
		t.Error("Expected metadata 'test' to be true")
	}
}

func TestTestCase(t *testing.T) {
	tc := TestCase{
		ID:             "test_1",
		Input:          "What is 2+2?",
		ExpectedOutput: "4",
		Context:        map[string]interface{}{"category": "math"},
	}
	
	if tc.ID != "test_1" {
		t.Errorf("Expected ID 'test_1', got '%s'", tc.ID)
	}
	
	if tc.Input != "What is 2+2?" {
		t.Errorf("Expected input 'What is 2+2?', got '%s'", tc.Input)
	}
	
	if tc.ExpectedOutput != "4" {
		t.Errorf("Expected output '4', got '%s'", tc.ExpectedOutput)
	}
	
	if tc.Context["category"] != "math" {
		t.Error("Expected context category to be 'math'")
	}
}

func TestDataset(t *testing.T) {
	dataset := Dataset{
		Name: "test_dataset",
		TestCases: []TestCase{
			{ID: "1", Input: "test1"},
			{ID: "2", Input: "test2"},
		},
	}
	
	if dataset.Name != "test_dataset" {
		t.Errorf("Expected name 'test_dataset', got '%s'", dataset.Name)
	}
	
	if len(dataset.TestCases) != 2 {
		t.Errorf("Expected 2 test cases, got %d", len(dataset.TestCases))
	}
}

func TestTestCaseResult(t *testing.T) {
	result := TestCaseResult{
		TestCaseID:      "test_1",
		Input:           "input",
		Output:          "output",
		ExpectedOutput:  "expected",
		EvaluatorScores: map[string]EvaluationResult{
			"eval1": {Score: 1.0, Passed: true},
		},
		Metadata:      map[string]interface{}{"key": "value"},
		ExecutionTime: 100 * time.Millisecond,
	}
	
	if result.TestCaseID != "test_1" {
		t.Errorf("Expected test case ID 'test_1', got '%s'", result.TestCaseID)
	}
	
	if result.ExecutionTime != 100*time.Millisecond {
		t.Errorf("Expected execution time 100ms, got %v", result.ExecutionTime)
	}
	
	if len(result.EvaluatorScores) != 1 {
		t.Errorf("Expected 1 evaluator score, got %d", len(result.EvaluatorScores))
	}
	
	if result.EvaluatorScores["eval1"].Score != 1.0 {
		t.Error("Expected evaluator score to be 1.0")
	}
}

func TestEvaluationSummary(t *testing.T) {
	summary := EvaluationSummary{
		TotalTestCases:     10,
		PassedTestCases:    8,
		FailedTestCases:    2,
		AverageScores:      map[string]float64{"eval1": 0.8},
		TotalExecutionTime: 5 * time.Second,
	}
	
	if summary.TotalTestCases != 10 {
		t.Errorf("Expected 10 total test cases, got %d", summary.TotalTestCases)
	}
	
	if summary.PassedTestCases != 8 {
		t.Errorf("Expected 8 passed test cases, got %d", summary.PassedTestCases)
	}
	
	if summary.FailedTestCases != 2 {
		t.Errorf("Expected 2 failed test cases, got %d", summary.FailedTestCases)
	}
	
	if summary.TotalExecutionTime != 5*time.Second {
		t.Errorf("Expected total execution time 5s, got %v", summary.TotalExecutionTime)
	}
}

func TestEvaluationRun(t *testing.T) {
	startTime := time.Now()
	endTime := startTime.Add(1 * time.Minute)
	
	run := EvaluationRun{
		ID:          "eval_123",
		DatasetName: "test_dataset",
		ModelName:   "test_model",
		StartTime:   startTime,
		EndTime:     endTime,
		Results:     []TestCaseResult{{TestCaseID: "1"}},
		Summary:     EvaluationSummary{TotalTestCases: 1},
		Config:      map[string]interface{}{"verbose": true},
	}
	
	if run.ID != "eval_123" {
		t.Errorf("Expected ID 'eval_123', got '%s'", run.ID)
	}
	
	if run.DatasetName != "test_dataset" {
		t.Errorf("Expected dataset name 'test_dataset', got '%s'", run.DatasetName)
	}
	
	if run.ModelName != "test_model" {
		t.Errorf("Expected model name 'test_model', got '%s'", run.ModelName)
	}
	
	if len(run.Results) != 1 {
		t.Errorf("Expected 1 result, got %d", len(run.Results))
	}
}

func TestConfigurations(t *testing.T) {
	config := Config{
		Model: ModelConfig{
			Provider: "openai",
			Name:     "gpt-4",
			Config:   map[string]interface{}{"api_key": "test"},
		},
		Dataset: DatasetConfig{
			Path:   "test.jsonl",
			Format: "jsonl",
		},
		Evaluators: []EvaluatorConfig{
			{Name: "accuracy", Config: map[string]interface{}{"threshold": 0.8}},
		},
		Output: OutputConfig{
			Console: true,
			File:    "results.json",
			Format:  "json",
		},
		Tracing: TracingConfig{
			Enabled:      true,
			ServiceName:  "test-service",
			Endpoint:     "localhost:4317",
			ExporterType: "otlp",
		},
	}
	
	if config.Model.Provider != "openai" {
		t.Errorf("Expected model provider 'openai', got '%s'", config.Model.Provider)
	}
	
	if config.Dataset.Format != "jsonl" {
		t.Errorf("Expected dataset format 'jsonl', got '%s'", config.Dataset.Format)
	}
	
	if len(config.Evaluators) != 1 {
		t.Errorf("Expected 1 evaluator, got %d", len(config.Evaluators))
	}
	
	if !config.Output.Console {
		t.Error("Expected console output to be enabled")
	}
	
	if !config.Tracing.Enabled {
		t.Error("Expected tracing to be enabled")
	}
}

func TestModelInterface(t *testing.T) {
	model := &MockModel{
		name:      "test-model",
		responses: map[string]string{"hello": "world"},
	}
	
	ctx := context.Background()
	
	// Test Generate
	response, err := model.Generate(ctx, "hello")
	if err != nil {
		t.Fatalf("Generate failed: %v", err)
	}
	if response != "world" {
		t.Errorf("Expected response 'world', got '%s'", response)
	}
	
	// Test GetModelName
	if model.GetModelName() != "test-model" {
		t.Errorf("Expected model name 'test-model', got '%s'", model.GetModelName())
	}
	
	// Test GenerateWithMessages
	messages := []Message{
		{Role: "user", Content: "hello"},
	}
	response, err = model.GenerateWithMessages(ctx, messages)
	if err != nil {
		t.Fatalf("GenerateWithMessages failed: %v", err)
	}
	if response != "world" {
		t.Errorf("Expected response 'world', got '%s'", response)
	}
}

func TestEvaluatorInterface(t *testing.T) {
	evaluator := &MockEvaluator{
		name: "test-evaluator",
		result: EvaluationResult{
			Score:       0.9,
			Passed:      true,
			Explanation: "Great!",
			Metadata:    map[string]interface{}{"confidence": 0.95},
		},
	}
	
	if evaluator.Name() != "test-evaluator" {
		t.Errorf("Expected evaluator name 'test-evaluator', got '%s'", evaluator.Name())
	}
	
	ctx := context.Background()
	result, err := evaluator.Evaluate(ctx, "input", "output", "expected", nil)
	if err != nil {
		t.Fatalf("Evaluate failed: %v", err)
	}
	
	if result.Score != 0.9 {
		t.Errorf("Expected score 0.9, got %f", result.Score)
	}
	
	if !result.Passed {
		t.Error("Expected result to pass")
	}
	
	if result.Explanation != "Great!" {
		t.Errorf("Expected explanation 'Great!', got '%s'", result.Explanation)
	}
}