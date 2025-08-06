package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/gopherevals/gopherevals/pkg/client/openai"
	"github.com/gopherevals/gopherevals/pkg/core"
	"github.com/gopherevals/gopherevals/pkg/evaluate"
	"github.com/gopherevals/gopherevals/pkg/evaluators"
)

func main() {
	// Example 1: Simple evaluation with OpenAI
	fmt.Println("=== Example 1: Simple Evaluation ===")
	runSimpleEvaluation()

	// Example 2: Custom evaluator
	fmt.Println("\n=== Example 2: Custom Evaluator ===")
	runCustomEvaluator()

	// Example 3: LLM-as-judge evaluation
	fmt.Println("\n=== Example 3: LLM-as-Judge ===")
	runLLMJudgeEvaluation()
}

func runSimpleEvaluation() {
	// Create OpenAI client
	apiKey := os.Getenv("OPENAI_API_KEY")
	if apiKey == "" {
		log.Fatal("OPENAI_API_KEY environment variable required")
	}

	model := openai.NewClient("", apiKey, "gpt-3.5-turbo")

	// Create a simple dataset programmatically
	ds := &core.Dataset{
		Name: "math_problems",
		TestCases: []core.TestCase{
			{
				ID:             "test_1",
				Input:          "What is 2 + 2?",
				ExpectedOutput: "4",
			},
			{
				ID:             "test_2",
				Input:          "What is the capital of France?",
				ExpectedOutput: "Paris",
			},
			{
				ID:             "test_3",
				Input:          "Generate valid JSON with a 'name' and 'age' field",
				ExpectedOutput: "",
			},
		},
	}

	// Create evaluators
	evalList := []core.Evaluator{
		evaluators.NewExactMatchEvaluator(true, true),
		evaluators.NewJSONValidityEvaluator(),
	}

	// Run evaluation
	config := evaluate.DefaultRunConfig()
	config.Verbose = true

	ctx := context.Background()
	run, err := evaluate.Run(ctx, model, ds, evalList, config)
	if err != nil {
		log.Fatalf("Evaluation failed: %v", err)
	}

	// Print results
	fmt.Printf("\nResults:\n")
	fmt.Printf("Total: %d, Passed: %d, Failed: %d\n",
		run.Summary.TotalTestCases,
		run.Summary.PassedTestCases,
		run.Summary.FailedTestCases)
}

func runCustomEvaluator() {
	// Create a custom evaluator
	customEval := &CustomLengthEvaluator{
		minLength: 10,
		maxLength: 100,
	}

	// Create dataset
	ds := &core.Dataset{
		Name: "response_length_test",
		TestCases: []core.TestCase{
			{
				ID:    "test_1",
				Input: "Write a very short response",
			},
			{
				ID:    "test_2",
				Input: "Write a medium-length response about AI",
			},
		},
	}

	// Create a mock model for testing
	model := &MockModel{}

	// Run evaluation
	evalList := []core.Evaluator{customEval}
	config := evaluate.DefaultRunConfig()
	config.Verbose = true

	ctx := context.Background()
	run, err := evaluate.Run(ctx, model, ds, evalList, config)
	if err != nil {
		log.Fatalf("Evaluation failed: %v", err)
	}

	fmt.Printf("\nCustom Evaluator Results:\n")
	for _, result := range run.Results {
		score := result.EvaluatorScores["CustomLength"]
		fmt.Printf("Test %s: Score=%.2f, Passed=%v\n",
			result.TestCaseID, score.Score, score.Passed)
	}
}

func runLLMJudgeEvaluation() {
	// Create judge model
	apiKey := os.Getenv("OPENAI_API_KEY")
	if apiKey == "" {
		fmt.Println("Skipping LLM-as-Judge example (no API key)")
		return
	}

	judgeModel := openai.NewClient("", apiKey, "gpt-3.5-turbo")

	// Create evaluators including LLM-based ones
	evalList := []core.Evaluator{
		evaluators.NewAnswerRelevancyEvaluator(judgeModel),
		evaluators.NewCoherenceEvaluator(judgeModel),
	}

	// Create dataset
	ds := &core.Dataset{
		Name: "qa_evaluation",
		TestCases: []core.TestCase{
			{
				ID:    "test_1",
				Input: "Explain quantum computing in simple terms",
			},
			{
				ID:    "test_2",
				Input: "What are the benefits of exercise?",
			},
		},
	}

	// Run evaluation
	model := &MockModel{}
	config := evaluate.DefaultRunConfig()
	config.Verbose = true

	ctx := context.Background()
	run, err := evaluate.Run(ctx, model, ds, evalList, config)
	if err != nil {
		log.Fatalf("Evaluation failed: %v", err)
	}

	fmt.Printf("\nLLM Judge Results:\n")
	for _, result := range run.Results {
		fmt.Printf("Test %s:\n", result.TestCaseID)
		for name, score := range result.EvaluatorScores {
			fmt.Printf("  %s: %.2f\n", name, score.Score)
		}
	}
}

// CustomLengthEvaluator is an example custom evaluator
type CustomLengthEvaluator struct {
	minLength int
	maxLength int
}

func (e *CustomLengthEvaluator) Name() string {
	return "CustomLength"
}

func (e *CustomLengthEvaluator) Evaluate(ctx context.Context, input, output, expected string, context map[string]interface{}) (core.EvaluationResult, error) {
	length := len(output)
	passed := length >= e.minLength && length <= e.maxLength

	score := 1.0
	if length < e.minLength {
		score = float64(length) / float64(e.minLength)
	} else if length > e.maxLength {
		score = float64(e.maxLength) / float64(length)
	}

	return core.EvaluationResult{
		Score:       score,
		Passed:      passed,
		Explanation: fmt.Sprintf("Length: %d (expected: %d-%d)", length, e.minLength, e.maxLength),
		Metadata:    map[string]interface{}{"length": length},
	}, nil
}

// MockModel is a simple mock model for testing
type MockModel struct{}

func (m *MockModel) Generate(ctx context.Context, prompt string) (string, error) {
	// Return different responses based on input
	responses := map[string]string{
		"What is 2 + 2?":                                    "4",
		"What is the capital of France?":                    "Paris",
		"Generate valid JSON with a 'name' and 'age' field": `{"name": "John", "age": 30}`,
		"Write a very short response":                       "OK",
		"Write a medium-length response about AI":           "Artificial Intelligence is a fascinating field that combines computer science, mathematics, and cognitive science.",
		"Explain quantum computing in simple terms":         "Quantum computing uses quantum bits (qubits) that can be in multiple states simultaneously, unlike classical bits which are either 0 or 1.",
		"What are the benefits of exercise?":                "Exercise improves cardiovascular health, strengthens muscles, enhances mental well-being, and helps maintain a healthy weight.",
	}

	if response, ok := responses[prompt]; ok {
		// Simulate some processing time
		time.Sleep(100 * time.Millisecond)
		return response, nil
	}

	return "I don't know how to respond to that.", nil
}

func (m *MockModel) GenerateWithMessages(ctx context.Context, messages []core.Message) (string, error) {
	// For simplicity, just use the last user message
	for i := len(messages) - 1; i >= 0; i-- {
		if messages[i].Role == "user" {
			return m.Generate(ctx, messages[i].Content)
		}
	}
	return "No user message found", nil
}

func (m *MockModel) GetModelName() string {
	return "mock-model"
}
