// Package evaluate provides the core evaluation runner functionality for the
// GopherEvals framework. It orchestrates the execution of evaluation workflows
// by coordinating models, datasets, and evaluators.
//
// The package supports both sequential and parallel execution of test cases,
// timeout handling, result aggregation, and various output formats. It also
// integrates with OpenTelemetry for comprehensive observability and tracing.
//
// Key features:
//   - Sequential and parallel test execution
//   - Timeout and error handling
//   - Result aggregation and summary statistics
//   - OpenTelemetry tracing integration
//   - Flexible configuration options
package evaluate

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"sync"
	"time"

	"github.com/gopherevals/gopherevals/pkg/core"
	"github.com/gopherevals/gopherevals/pkg/dataset"
	"github.com/gopherevals/gopherevals/pkg/tracing"
	"go.opentelemetry.io/otel/trace"
)

// Runner manages the execution of evaluations
type Runner struct {
	model      core.Model
	evaluators []core.Evaluator
	config     *RunConfig
	tracer     trace.Tracer
}

// RunConfig contains configuration for an evaluation run
type RunConfig struct {
	Parallel      bool          // Run test cases in parallel
	MaxConcurrent int           // Maximum concurrent test cases (0 = unlimited)
	Timeout       time.Duration // Timeout for each test case
	Verbose       bool          // Verbose output
	OutputFile    string        // Output file path (optional)
	OutputFormat  string        // Output format: "json", "yaml", "table"
}

// DefaultRunConfig returns default configuration
func DefaultRunConfig() *RunConfig {
	return &RunConfig{
		Parallel:      false,
		MaxConcurrent: 1,
		Timeout:       60 * time.Second,
		Verbose:       false,
		OutputFormat:  "json",
	}
}

// NewRunner creates a new evaluation runner
func NewRunner(model core.Model, evaluators []core.Evaluator, config *RunConfig) *Runner {
	if config == nil {
		config = DefaultRunConfig()
	}

	return &Runner{
		model:      model,
		evaluators: evaluators,
		config:     config,
		tracer:     tracing.GetTracer(),
	}
}

// Run executes the evaluation on a dataset
func Run(ctx context.Context, model core.Model, ds *core.Dataset, evaluators []core.Evaluator, config *RunConfig) (*core.EvaluationRun, error) {
	runner := NewRunner(model, evaluators, config)
	return runner.RunDataset(ctx, ds)
}

// RunDataset executes the evaluation on a dataset
func (r *Runner) RunDataset(ctx context.Context, ds *core.Dataset) (*core.EvaluationRun, error) {
	// Start evaluation run span
	ctx, span := tracing.StartEvaluationRun(ctx, ds.Name, r.model.GetModelName())
	defer span.End()

	run := &core.EvaluationRun{
		ID:          generateRunID(),
		DatasetName: ds.Name,
		ModelName:   r.model.GetModelName(),
		StartTime:   time.Now(),
		Results:     make([]core.TestCaseResult, 0, len(ds.TestCases)),
	}

	if r.config.Verbose {
		fmt.Printf("Starting evaluation run %s\n", run.ID)
		fmt.Printf("Dataset: %s (%d test cases)\n", ds.Name, len(ds.TestCases))
		fmt.Printf("Model: %s\n", r.model.GetModelName())
		fmt.Printf("Evaluators: %d\n", len(r.evaluators))
	}

	// Process test cases
	if r.config.Parallel && len(ds.TestCases) > 1 {
		run.Results = r.runParallel(ctx, ds.TestCases)
	} else {
		run.Results = r.runSequential(ctx, ds.TestCases)
	}

	// Calculate summary
	run.EndTime = time.Now()
	run.Summary = r.calculateSummary(run.Results)

	// Save results if output file specified
	if r.config.OutputFile != "" {
		if err := r.saveResults(run); err != nil {
			return run, fmt.Errorf("failed to save results: %w", err)
		}
	}

	if r.config.Verbose {
		r.printSummary(run)
	}

	return run, nil
}

// runSequential processes test cases sequentially
func (r *Runner) runSequential(ctx context.Context, testCases []core.TestCase) []core.TestCaseResult {
	results := make([]core.TestCaseResult, 0, len(testCases))

	for i, tc := range testCases {
		if r.config.Verbose {
			fmt.Printf("Processing test case %d/%d: %s\n", i+1, len(testCases), tc.ID)
		}

		result := r.processTestCase(ctx, tc)
		results = append(results, result)
	}

	return results
}

// runParallel processes test cases in parallel
func (r *Runner) runParallel(ctx context.Context, testCases []core.TestCase) []core.TestCaseResult {
	results := make([]core.TestCaseResult, len(testCases))
	var wg sync.WaitGroup

	// Create semaphore for concurrency control
	sem := make(chan struct{}, r.config.MaxConcurrent)
	if r.config.MaxConcurrent <= 0 {
		sem = make(chan struct{}, len(testCases))
	}

	for i, tc := range testCases {
		wg.Add(1)
		go func(index int, testCase core.TestCase) {
			defer wg.Done()

			sem <- struct{}{}        // Acquire
			defer func() { <-sem }() // Release

			if r.config.Verbose {
				fmt.Printf("Processing test case %s\n", testCase.ID)
			}

			results[index] = r.processTestCase(ctx, testCase)
		}(i, tc)
	}

	wg.Wait()
	return results
}

// processTestCase processes a single test case
func (r *Runner) processTestCase(ctx context.Context, tc core.TestCase) core.TestCaseResult {
	// Create context with timeout
	testCtx, cancel := context.WithTimeout(ctx, r.config.Timeout)
	defer cancel()

	// Start test case span
	testCtx, span := tracing.StartTestCase(testCtx, tc.ID, tc.Input)
	defer span.End()

	result := core.TestCaseResult{
		TestCaseID:      tc.ID,
		Input:           tc.Input,
		ExpectedOutput:  tc.ExpectedOutput,
		EvaluatorScores: make(map[string]core.EvaluationResult),
		Metadata:        make(map[string]interface{}),
	}

	// Generate model output
	startTime := time.Now()
	output, err := r.generateOutput(testCtx, tc.Input)
	executionTime := time.Since(startTime)

	result.ExecutionTime = executionTime
	result.Metadata["execution_time"] = executionTime

	if err != nil {
		tracing.RecordError(span, err)
		result.Output = ""
		result.Metadata["error"] = err.Error()
		return result
	}

	result.Output = output

	// Add execution time to context for evaluators
	if tc.Context == nil {
		tc.Context = make(map[string]interface{})
	}
	tc.Context["execution_time"] = executionTime

	// Run evaluators
	for _, evaluator := range r.evaluators {
		evalCtx, evalSpan := tracing.StartEvaluatorRun(testCtx, evaluator.Name())

		evalResult, err := evaluator.Evaluate(evalCtx, tc.Input, output, tc.ExpectedOutput, tc.Context)
		if err != nil {
			tracing.RecordError(evalSpan, err)
			evalResult = core.EvaluationResult{
				Score:       0,
				Passed:      false,
				Explanation: fmt.Sprintf("Evaluation error: %v", err),
				Metadata:    map[string]interface{}{"error": err.Error()},
			}
		}

		tracing.EndEvaluatorRun(evalSpan, evalResult.Score, evalResult.Explanation, evalResult.Passed)
		evalSpan.End()

		result.EvaluatorScores[evaluator.Name()] = evalResult
	}

	return result
}

// generateOutput generates model output for an input
func (r *Runner) generateOutput(ctx context.Context, input string) (string, error) {
	// Start LLM call span
	messages := []core.Message{{Role: "user", Content: input}}
	ctx, span := tracing.StartLLMCall(ctx, r.model.GetModelName(), messages)
	defer span.End()

	output, err := r.model.Generate(ctx, input)
	if err != nil {
		tracing.RecordError(span, err)
		return "", err
	}

	// Try to get token usage (this is a simplified version)
	// In a real implementation, the model interface might need to be extended
	tracing.EndLLMCall(span, output, 0, 0)

	return output, nil
}

// calculateSummary calculates summary statistics
func (r *Runner) calculateSummary(results []core.TestCaseResult) core.EvaluationSummary {
	summary := core.EvaluationSummary{
		TotalTestCases: len(results),
		AverageScores:  make(map[string]float64),
	}

	evaluatorScores := make(map[string][]float64)
	var totalExecutionTime time.Duration

	for _, result := range results {
		totalExecutionTime += result.ExecutionTime

		// Check if test case passed (all evaluators passed)
		passed := true
		for evaluatorName, evalResult := range result.EvaluatorScores {
			if !evalResult.Passed {
				passed = false
			}
			// Collect scores for averaging using evaluator name, not explanation
			if scores, exists := evaluatorScores[evaluatorName]; exists {
				evaluatorScores[evaluatorName] = append(scores, evalResult.Score)
			} else {
				evaluatorScores[evaluatorName] = []float64{evalResult.Score}
			}
		}

		if passed {
			summary.PassedTestCases++
		} else {
			summary.FailedTestCases++
		}
	}

	// Calculate average scores per evaluator
	for evaluatorName, scores := range evaluatorScores {
		var sum float64
		for _, score := range scores {
			sum += score
		}
		if len(scores) > 0 {
			summary.AverageScores[evaluatorName] = sum / float64(len(scores))
		}
	}

	summary.TotalExecutionTime = totalExecutionTime

	return summary
}

// saveResults saves evaluation results to a file
func (r *Runner) saveResults(run *core.EvaluationRun) error {
	var data []byte
	var err error

	switch r.config.OutputFormat {
	case "json":
		data, err = json.MarshalIndent(run, "", "  ")
	default:
		return fmt.Errorf("unsupported output format: %s", r.config.OutputFormat)
	}

	if err != nil {
		return fmt.Errorf("failed to marshal results: %w", err)
	}

	if err := os.WriteFile(r.config.OutputFile, data, 0644); err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}

	if r.config.Verbose {
		fmt.Printf("Results saved to %s\n", r.config.OutputFile)
	}

	return nil
}

// printSummary prints evaluation summary to console
func (r *Runner) printSummary(run *core.EvaluationRun) {
	fmt.Printf("\n=== Evaluation Summary ===\n")
	fmt.Printf("Run ID: %s\n", run.ID)
	fmt.Printf("Duration: %v\n", run.EndTime.Sub(run.StartTime))
	fmt.Printf("Test Cases: %d (Passed: %d, Failed: %d)\n",
		run.Summary.TotalTestCases,
		run.Summary.PassedTestCases,
		run.Summary.FailedTestCases)

	if len(run.Summary.AverageScores) > 0 {
		fmt.Printf("\nAverage Scores:\n")
		for evaluator, score := range run.Summary.AverageScores {
			fmt.Printf("  %s: %.2f\n", evaluator, score)
		}
	}
}

// generateRunID generates a unique run ID
func generateRunID() string {
	return fmt.Sprintf("eval_%d", time.Now().Unix())
}

// LoadDataset is a convenience function to load a dataset
func LoadDataset(path string) (*core.Dataset, error) {
	return dataset.LoadDataset(path)
}
