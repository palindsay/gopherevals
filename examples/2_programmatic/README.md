# Example 2: Programmatic API Usage

This example demonstrates how to use GopherEvals directly in Go applications, providing full programmatic control over evaluations.

## 📋 Overview

Learn how to:
- Use GopherEvals as a Go library
- Create datasets programmatically
- Configure and run evaluations in code
- Handle results and implement custom workflows
- Integrate evaluations into existing applications

## 🎯 Learning Goals

- Understand the Go API structure
- Create and manipulate datasets in code
- Configure evaluators programmatically
- Build custom evaluation pipelines
- Handle errors and edge cases

## 📁 Files in This Example

```
2_programmatic/
├── README.md               # This documentation
├── main.go                 # Main demonstration program
├── basic_usage.go          # Simple API usage examples
├── advanced_workflows.go   # Complex evaluation scenarios
├── mock_models.go          # Mock model implementations
├── custom_datasets.go      # Dataset creation examples
├── result_processing.go    # Result analysis utilities
├── go.mod                  # Go module (if run standalone)
└── expected_outputs/       # Sample program outputs
    ├── basic_output.txt
    ├── advanced_output.txt
    └── performance_report.json
```

## 🚀 Quick Start

### Prerequisites
```bash
# Ensure Go 1.24+ is installed
go version

# From the project root, ensure dependencies are available
go mod tidy
```

### Run the Examples
```bash
cd examples/2_programmatic

# Run the main demonstration
go run main.go

# Run specific examples
go run basic_usage.go
go run advanced_workflows.go

# Run with OpenAI API (requires API key)
OPENAI_API_KEY="your-key" go run main.go -with-openai
```

## 📖 Comprehensive Tutorial

### Part 1: Basic API Usage

**File: `basic_usage.go`**

This demonstrates the fundamental programmatic patterns:

```go
package main

import (
    "context"
    "fmt"
    "log"
    "time"

    "github.com/gopherevals/gopherevals/pkg/core"
    "github.com/gopherevals/gopherevals/pkg/evaluate"
    "github.com/gopherevals/gopherevals/pkg/evaluators"
)

func basicUsageExample() {
    fmt.Println("=== Basic Programmatic Usage ===")
    
    // 1. Create a simple dataset
    dataset := &core.Dataset{
        Name: "programmatic_test",
        TestCases: []core.TestCase{
            {
                ID:             "test_1",
                Input:          "What is 2 + 2?",
                ExpectedOutput: "4",
            },
            {
                ID:             "test_2", 
                Input:          "What is 5 * 3?",
                ExpectedOutput: "15",
            },
            {
                ID:             "test_3",
                Input:          "Generate JSON with name field",
                Context: map[string]interface{}{
                    "format": "json",
                    "required_field": "name",
                },
            },
        },
    }
    
    // 2. Create a mock model (no API calls)
    model := &SimpleMockModel{
        responses: map[string]string{
            "What is 2 + 2?":                "4",
            "What is 5 * 3?":               "15", 
            "Generate JSON with name field": `{"name": "example"}`,
        },
    }
    
    // 3. Configure evaluators
    evaluatorList := []core.Evaluator{
        evaluators.NewExactMatchEvaluator(true, true),
        evaluators.NewJSONValidityEvaluator(),
        evaluators.NewLengthEvaluator(1, 100),
    }
    
    // 4. Set up evaluation configuration
    config := evaluate.DefaultRunConfig()
    config.Verbose = true
    config.Parallel = false  // Sequential for simplicity
    config.OutputFile = "basic_programmatic_results.json"
    
    // 5. Run the evaluation
    ctx := context.Background()
    run, err := evaluate.Run(ctx, model, dataset, evaluatorList, config)
    if err != nil {
        log.Fatalf("Evaluation failed: %v", err)
    }
    
    // 6. Process results
    fmt.Printf("\n📊 Evaluation Results:\n")
    fmt.Printf("   Total Test Cases: %d\n", run.Summary.TotalTestCases)
    fmt.Printf("   Passed: %d\n", run.Summary.PassedTestCases) 
    fmt.Printf("   Failed: %d\n", run.Summary.FailedTestCases)
    fmt.Printf("   Duration: %v\n", run.EndTime.Sub(run.StartTime))
    
    // 7. Analyze individual results
    fmt.Printf("\n📋 Individual Results:\n")
    for _, result := range run.Results {
        fmt.Printf("   %s: ", result.TestCaseID)
        
        allPassed := true
        for name, score := range result.EvaluatorScores {
            if !score.Passed {
                allPassed = false
            }
            fmt.Printf("%s=%.2f ", name, score.Score)
        }
        
        if allPassed {
            fmt.Printf("✅ PASSED\n")
        } else {
            fmt.Printf("❌ FAILED\n")
        }
    }
}
```

### Part 2: Advanced Workflows

**File: `advanced_workflows.go`**

Shows complex evaluation scenarios:

```go
func advancedWorkflowExample() {
    fmt.Println("=== Advanced Workflow Example ===")
    
    // Scenario: Evaluate multiple models against the same dataset
    dataset := createMathDataset()
    
    models := map[string]core.Model{
        "conservative": &PreciseMockModel{},
        "creative":     &CreativeMockModel{},
        "balanced":     &BalancedMockModel{},
    }
    
    evaluatorList := []core.Evaluator{
        evaluators.NewExactMatchEvaluator(true, true),
        evaluators.NewLengthEvaluator(1, 50),
        // Custom evaluator for numerical approximation
        &NumericalApproximationEvaluator{tolerance: 0.01},
    }
    
    results := make(map[string]*core.EvaluationRun)
    
    // Evaluate each model
    for modelName, model := range models {
        fmt.Printf("\n🤖 Evaluating model: %s\n", modelName)
        
        config := evaluate.DefaultRunConfig()
        config.Verbose = false  // Reduce noise for batch processing
        config.Parallel = true
        config.MaxConcurrent = 3
        config.OutputFile = fmt.Sprintf("model_%s_results.json", modelName)
        
        ctx := context.Background()
        run, err := evaluate.Run(ctx, model, dataset, evaluatorList, config)
        if err != nil {
            log.Printf("Failed to evaluate %s: %v", modelName, err)
            continue
        }
        
        results[modelName] = run
    }
    
    // Compare results across models
    compareModelPerformance(results)
}

func compareModelPerformance(results map[string]*core.EvaluationRun) {
    fmt.Printf("\n📈 Model Comparison Report\n")
    fmt.Printf("=========================\n")
    
    // Create comparison table
    fmt.Printf("%-12s | %-8s | %-8s | %-12s | %-10s\n", 
               "Model", "Passed", "Failed", "Avg Score", "Duration")
    fmt.Printf("%s\n", strings.Repeat("-", 60))
    
    for modelName, run := range results {
        avgScore := calculateOverallScore(run)
        duration := run.EndTime.Sub(run.StartTime)
        
        fmt.Printf("%-12s | %-8d | %-8d | %-12.3f | %-10s\n",
                   modelName, 
                   run.Summary.PassedTestCases,
                   run.Summary.FailedTestCases, 
                   avgScore,
                   duration.Truncate(time.Millisecond))
    }
}
```

### Part 3: Custom Dataset Creation

**File: `custom_datasets.go`**

Demonstrates dynamic dataset generation:

```go
func createDynamicDataset(domain string, difficulty int) *core.Dataset {
    switch domain {
    case "math":
        return createMathDataset(difficulty)
    case "programming":
        return createProgrammingDataset(difficulty)  
    case "general":
        return createGeneralKnowledgeDataset(difficulty)
    default:
        return createDefaultDataset()
    }
}

func createMathDataset(difficulty int) *core.Dataset {
    testCases := make([]core.TestCase, 0)
    
    generators := map[int]func() []core.TestCase{
        1: generateBasicArithmetic,    // 2+2, 5*3
        2: generateAlgebra,            // 2x+5=15, solve for x
        3: generateCalculus,           // derivatives, integrals
    }
    
    if generator, exists := generators[difficulty]; exists {
        testCases = generator()
    } else {
        testCases = generators[1]() // Default to basic
    }
    
    return &core.Dataset{
        Name:      fmt.Sprintf("math_level_%d", difficulty),
        TestCases: testCases,
    }
}

func generateBasicArithmetic() []core.TestCase {
    problems := []struct {
        question string
        answer   string
    }{
        {"What is 15 + 23?", "38"},
        {"Calculate 7 * 8", "56"}, 
        {"What is 100 / 4?", "25"},
        {"Find 2^4", "16"},
    }
    
    testCases := make([]core.TestCase, len(problems))
    for i, prob := range problems {
        testCases[i] = core.TestCase{
            ID:             fmt.Sprintf("arithmetic_%d", i+1),
            Input:          prob.question,
            ExpectedOutput: prob.answer,
            Context: map[string]interface{}{
                "domain":     "arithmetic",
                "difficulty": 1,
                "operation":  detectOperation(prob.question),
            },
        }
    }
    
    return testCases
}
```

### Part 4: Result Processing and Analytics

**File: `result_processing.go`**

Advanced result analysis:

```go
type EvaluationAnalytics struct {
    TotalTests       int                    `json:"total_tests"`
    PassRate         float64               `json:"pass_rate"`
    AverageScore     float64               `json:"average_score"`
    EvaluatorStats   map[string]float64    `json:"evaluator_stats"`
    PerformanceStats PerformanceMetrics    `json:"performance"`
    FailureAnalysis  []FailurePattern      `json:"failure_analysis"`
}

type PerformanceMetrics struct {
    TotalDuration    time.Duration         `json:"total_duration"`
    AveragePerTest   time.Duration         `json:"average_per_test"`
    SlowestTest      string               `json:"slowest_test"`
    FastestTest      string               `json:"fastest_test"`
}

func analyzeResults(run *core.EvaluationRun) *EvaluationAnalytics {
    analytics := &EvaluationAnalytics{
        TotalTests:     run.Summary.TotalTestCases,
        PassRate:       float64(run.Summary.PassedTestCases) / float64(run.Summary.TotalTestCases),
        EvaluatorStats: run.Summary.AverageScores,
        PerformanceStats: calculatePerformanceMetrics(run),
        FailureAnalysis:  analyzeFailures(run),
    }
    
    // Calculate overall average score
    var totalScore float64
    var scoreCount int
    for _, avgScore := range run.Summary.AverageScores {
        totalScore += avgScore
        scoreCount++
    }
    if scoreCount > 0 {
        analytics.AverageScore = totalScore / float64(scoreCount)
    }
    
    return analytics
}

func generateReport(analytics *EvaluationAnalytics) {
    fmt.Printf("\n📊 Detailed Analytics Report\n")
    fmt.Printf("============================\n")
    fmt.Printf("Total Tests: %d\n", analytics.TotalTests)
    fmt.Printf("Pass Rate: %.1f%%\n", analytics.PassRate*100)
    fmt.Printf("Average Score: %.3f\n", analytics.AverageScore)
    
    fmt.Printf("\n📈 Per-Evaluator Performance:\n")
    for evaluator, score := range analytics.EvaluatorStats {
        fmt.Printf("   %s: %.3f\n", evaluator, score)
    }
    
    fmt.Printf("\n⏱️ Performance Metrics:\n")
    fmt.Printf("   Total Duration: %v\n", analytics.PerformanceStats.TotalDuration)
    fmt.Printf("   Average per Test: %v\n", analytics.PerformanceStats.AveragePerTest)
    fmt.Printf("   Slowest Test: %s\n", analytics.PerformanceStats.SlowestTest)
    fmt.Printf("   Fastest Test: %s\n", analytics.PerformanceStats.FastestTest)
    
    if len(analytics.FailureAnalysis) > 0 {
        fmt.Printf("\n🔍 Failure Analysis:\n")
        for _, pattern := range analytics.FailureAnalysis {
            fmt.Printf("   Pattern: %s (Count: %d)\n", pattern.Description, pattern.Count)
        }
    }
}
```

## 🔧 Integration Examples

### Web Service Integration

```go
func setupEvaluationEndpoint() {
    http.HandleFunc("/evaluate", func(w http.ResponseWriter, r *http.Request) {
        // Parse request
        var req EvaluationRequest
        if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
            http.Error(w, "Invalid request", 400)
            return
        }
        
        // Run evaluation
        result, err := runEvaluation(req)
        if err != nil {
            http.Error(w, err.Error(), 500)
            return
        }
        
        // Return results
        w.Header().Set("Content-Type", "application/json")
        json.NewEncoder(w).Encode(result)
    })
}
```

### Batch Processing Integration

```go
func batchEvaluationWorker(jobs <-chan EvaluationJob, results chan<- EvaluationResult) {
    for job := range jobs {
        // Configure evaluation
        config := evaluate.DefaultRunConfig()
        config.Parallel = true
        config.MaxConcurrent = job.Concurrency
        
        // Run evaluation
        ctx := context.WithTimeout(context.Background(), job.Timeout)
        run, err := evaluate.Run(ctx, job.Model, job.Dataset, job.Evaluators, config)
        
        // Send result
        results <- EvaluationResult{
            JobID:  job.ID,
            Run:    run,
            Error:  err,
        }
    }
}
```

## 🧪 Testing and Validation

The example includes comprehensive tests:

```bash
# Run all programmatic examples
go test ./...

# Run specific test suites
go test -run TestBasicUsage
go test -run TestAdvancedWorkflows
go test -run TestCustomDatasets

# Run performance benchmarks
go test -bench=BenchmarkEvaluation -benchmem
```

## 💡 Best Practices

1. **Error Handling**: Always handle errors from evaluation functions
2. **Context Usage**: Use contexts for timeout and cancellation control
3. **Resource Management**: Clean up resources and close files properly
4. **Concurrent Safety**: Be careful with shared state in parallel evaluations
5. **Memory Management**: Consider dataset size for large-scale evaluations

## 🎓 Next Steps

After mastering programmatic usage:

1. **Example 3**: Learn to create custom evaluators
2. **Example 4**: Implement LLM-as-judge patterns
3. **Example 7**: Add OpenTelemetry observability
4. Build your own evaluation workflows for specific use cases

## 📚 Reference

- [Go API Documentation](https://pkg.go.dev/github.com/gopherevals/gopherevals)
- [Core Interfaces](../../pkg/core/interfaces.go)
- [Evaluation Runner](../../pkg/evaluate/runner.go)
- [Built-in Evaluators](../../pkg/evaluators/)