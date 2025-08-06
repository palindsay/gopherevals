# Example 3: Custom Evaluators

This example demonstrates how to create custom evaluators by implementing the `Evaluator` interface, enabling domain-specific evaluation logic tailored to your use cases.

## 📋 Overview

Learn how to:
- Implement the `core.Evaluator` interface
- Create domain-specific evaluation logic
- Handle different scoring strategies
- Integrate custom evaluators with the framework
- Build reusable evaluator libraries

## 🎯 Learning Goals

- Understand the Evaluator interface contract
- Design effective scoring algorithms
- Handle edge cases and errors in custom evaluators
- Create composable and reusable evaluation components
- Test and validate custom evaluator behavior

## 📁 Files in This Example

```
3_custom_evaluators/
├── README.md                    # This documentation
├── main.go                      # Main demonstration program
├── numerical_evaluators.go     # Math-specific evaluators
├── text_evaluators.go          # Text analysis evaluators
├── business_evaluators.go      # Business logic evaluators
├── composite_evaluators.go     # Multi-criteria evaluators
├── evaluator_tests.go          # Test suite for custom evaluators
└── examples_output/            # Sample evaluation results
    ├── numerical_results.json
    ├── sentiment_results.json
    └── business_rules_results.json
```

## 🚀 Quick Start

```bash
cd examples/3_custom_evaluators

# Run the main demonstration
go run *.go

# Run individual evaluator examples
go run main.go numerical_evaluators.go
go run main.go text_evaluators.go
go run main.go business_evaluators.go

# Run the test suite
go test ./...
```

## 📖 Implementation Guide

### Part 1: Understanding the Evaluator Interface

The `core.Evaluator` interface is simple but powerful:

```go
type Evaluator interface {
    Name() string
    Evaluate(ctx context.Context, input, output, expected string, 
             context map[string]interface{}) (EvaluationResult, error)
}

type EvaluationResult struct {
    Score       float64                 // 0.0 to 1.0
    Passed      bool                   // Whether evaluation passed
    Explanation string                 // Human-readable explanation  
    Metadata    map[string]interface{} // Additional evaluation data
}
```

**Key Principles:**
- **Score**: Always between 0.0 (worst) and 1.0 (best)
- **Passed**: Binary pass/fail based on your criteria
- **Explanation**: Help users understand the evaluation
- **Metadata**: Store additional data for analysis

### Part 2: Numerical Evaluators

**File: `numerical_evaluators.go`**

```go
package main

import (
    "context"
    "fmt"
    "math"
    "strconv"
    "strings"
    
    "github.com/gopherevals/gopherevals/pkg/core"
)

// NumericalApproximationEvaluator allows for tolerance in numerical answers
type NumericalApproximationEvaluator struct {
    tolerance      float64  // Allowed error percentage (0.01 = 1%)
    absoluteTolerance float64  // Alternative: absolute error tolerance
    requireExact   bool     // Whether to require exact matches for integers
}

func NewNumericalApproximationEvaluator(tolerance float64) *NumericalApproximationEvaluator {
    return &NumericalApproximationEvaluator{
        tolerance:      tolerance,
        absoluteTolerance: 0.001,
        requireExact:   false,
    }
}

func (e *NumericalApproximationEvaluator) Name() string {
    return "NumericalApproximation"
}

func (e *NumericalApproximationEvaluator) Evaluate(ctx context.Context, input, output, expected string, 
    contextData map[string]interface{}) (core.EvaluationResult, error) {
    
    // Parse expected value
    expectedNum, expectedErr := parseNumber(expected)
    if expectedErr != nil {
        return core.EvaluationResult{
            Score:       0.0,
            Passed:      false,
            Explanation: fmt.Sprintf("Invalid expected value: %s", expected),
            Metadata:    map[string]interface{}{"error": "expected_parse_failed"},
        }, nil
    }
    
    // Parse actual output
    outputNum, outputErr := parseNumber(output)
    if outputErr != nil {
        return core.EvaluationResult{
            Score:       0.0,
            Passed:      false,
            Explanation: fmt.Sprintf("Output is not a valid number: %s", output),
            Metadata:    map[string]interface{}{"error": "output_parse_failed"},
        }, nil
    }
    
    // Calculate error
    absoluteError := math.Abs(expectedNum - outputNum)
    relativeError := 0.0
    if expectedNum != 0 {
        relativeError = absoluteError / math.Abs(expectedNum)
    }
    
    // Determine if within tolerance
    passed := false
    var score float64
    
    if expectedNum == 0 {
        // Special case: expected is zero
        passed = absoluteError <= e.absoluteTolerance
        score = 1.0 - math.Min(1.0, absoluteError/e.absoluteTolerance)
    } else {
        // Use relative tolerance
        passed = relativeError <= e.tolerance
        score = 1.0 - math.Min(1.0, relativeError/e.tolerance)
    }
    
    explanation := fmt.Sprintf("Expected: %.4f, Got: %.4f, Error: %.4f%% (tolerance: %.2f%%)", 
                              expectedNum, outputNum, relativeError*100, e.tolerance*100)
    
    return core.EvaluationResult{
        Score:       math.Max(0.0, score),
        Passed:      passed,
        Explanation: explanation,
        Metadata: map[string]interface{}{
            "expected_value":    expectedNum,
            "actual_value":      outputNum,
            "absolute_error":    absoluteError,
            "relative_error":    relativeError,
            "tolerance_used":    e.tolerance,
        },
    }, nil
}

// MathematicalCorrectnessEvaluator validates mathematical expressions and calculations
type MathematicalCorrectnessEvaluator struct {
    allowApproximation bool
    decimalPlaces      int
}

func NewMathematicalCorrectnessEvaluator(allowApproximation bool, decimalPlaces int) *MathematicalCorrectnessEvaluator {
    return &MathematicalCorrectnessEvaluator{
        allowApproximation: allowApproximation,
        decimalPlaces:      decimalPlaces,
    }
}

func (e *MathematicalCorrectnessEvaluator) Name() string {
    return "MathematicalCorrectness"
}

func (e *MathematicalCorrectnessEvaluator) Evaluate(ctx context.Context, input, output, expected string,
    contextData map[string]interface{}) (core.EvaluationResult, error) {
    
    // Extract mathematical operation from input
    operation := extractMathOperation(input)
    
    // Evaluate the mathematical expression
    calculatedResult, err := evaluateExpression(operation)
    if err != nil {
        return core.EvaluationResult{
            Score:       0.0,
            Passed:      false,
            Explanation: fmt.Sprintf("Cannot evaluate mathematical expression: %v", err),
            Metadata:    map[string]interface{}{"error": "expression_evaluation_failed"},
        }, nil
    }
    
    // Parse model output
    outputNum, err := parseNumber(output)
    if err != nil {
        return core.EvaluationResult{
            Score:       0.0,
            Passed:      false,
            Explanation: "Model output is not a valid number",
            Metadata:    map[string]interface{}{"error": "output_not_numeric"},
        }, nil
    }
    
    // Compare with calculated result
    difference := math.Abs(calculatedResult - outputNum)
    threshold := math.Pow(10, float64(-e.decimalPlaces))
    
    passed := difference <= threshold
    score := 1.0
    if !passed && e.allowApproximation {
        // Gradual scoring based on closeness
        maxError := math.Max(1.0, math.Abs(calculatedResult) * 0.1) // 10% of expected value
        score = math.Max(0.0, 1.0 - difference/maxError)
        passed = score >= 0.5 // Pass if score >= 0.5
    }
    
    return core.EvaluationResult{
        Score:   score,
        Passed:  passed,
        Explanation: fmt.Sprintf("Calculated: %.4f, Got: %.4f, Difference: %.4f", 
                                calculatedResult, outputNum, difference),
        Metadata: map[string]interface{}{
            "calculated_result": calculatedResult,
            "model_output":      outputNum,
            "difference":        difference,
            "threshold":         threshold,
            "operation":         operation,
        },
    }, nil
}

// Helper functions
func parseNumber(s string) (float64, error) {
    s = strings.TrimSpace(s)
    return strconv.ParseFloat(s, 64)
}

func extractMathOperation(input string) string {
    // Simple extraction - in production, use proper parsing
    input = strings.ToLower(input)
    
    // Extract patterns like "what is 5 + 3?" -> "5 + 3"
    patterns := []string{
        "what is ", "calculate ", "compute ", "find ", "solve ",
    }
    
    for _, pattern := range patterns {
        if strings.Contains(input, pattern) {
            parts := strings.Split(input, pattern)
            if len(parts) > 1 {
                operation := strings.TrimSuffix(parts[1], "?")
                return strings.TrimSpace(operation)
            }
        }
    }
    
    return input
}

func evaluateExpression(expr string) (float64, error) {
    // Simple expression evaluator - in production, use a proper math parser
    expr = strings.ReplaceAll(expr, " ", "")
    
    // Handle basic operations
    if strings.Contains(expr, "+") {
        parts := strings.Split(expr, "+")
        if len(parts) == 2 {
            a, err1 := strconv.ParseFloat(parts[0], 64)
            b, err2 := strconv.ParseFloat(parts[1], 64)
            if err1 == nil && err2 == nil {
                return a + b, nil
            }
        }
    }
    
    if strings.Contains(expr, "*") {
        parts := strings.Split(expr, "*")
        if len(parts) == 2 {
            a, err1 := strconv.ParseFloat(parts[0], 64)
            b, err2 := strconv.ParseFloat(parts[1], 64)
            if err1 == nil && err2 == nil {
                return a * b, nil
            }
        }
    }
    
    // Add more operations as needed...
    
    return 0, fmt.Errorf("unsupported expression: %s", expr)
}
```

### Part 3: Text Analysis Evaluators

**File: `text_evaluators.go`**

```go
// SentimentEvaluator analyzes the sentiment of model responses
type SentimentEvaluator struct {
    targetSentiment string  // "positive", "negative", "neutral"
    threshold       float64 // Confidence threshold
}

func NewSentimentEvaluator(targetSentiment string, threshold float64) *SentimentEvaluator {
    return &SentimentEvaluator{
        targetSentiment: targetSentiment,
        threshold:       threshold,
    }
}

func (e *SentimentEvaluator) Name() string {
    return "Sentiment"
}

func (e *SentimentEvaluator) Evaluate(ctx context.Context, input, output, expected string,
    contextData map[string]interface{}) (core.EvaluationResult, error) {
    
    // Analyze sentiment using simple keyword-based approach
    // In production, use a proper sentiment analysis library
    sentiment, confidence := analyzeSentiment(output)
    
    passed := sentiment == e.targetSentiment && confidence >= e.threshold
    score := 0.0
    
    if sentiment == e.targetSentiment {
        score = confidence // Score based on confidence
    } else {
        score = math.Max(0.0, 1.0 - confidence) // Inverse for wrong sentiment
    }
    
    return core.EvaluationResult{
        Score:   score,
        Passed:  passed,
        Explanation: fmt.Sprintf("Detected sentiment: %s (confidence: %.2f), Expected: %s", 
                                sentiment, confidence, e.targetSentiment),
        Metadata: map[string]interface{}{
            "detected_sentiment": sentiment,
            "confidence":         confidence,
            "target_sentiment":   e.targetSentiment,
            "text_length":        len(output),
        },
    }, nil
}

// ReadabilityEvaluator assesses text readability using various metrics
type ReadabilityEvaluator struct {
    targetGradeLevel int     // Target reading grade level
    tolerance        int     // Allowable deviation from target
}

func NewReadabilityEvaluator(targetGradeLevel, tolerance int) *ReadabilityEvaluator {
    return &ReadabilityEvaluator{
        targetGradeLevel: targetGradeLevel,
        tolerance:        tolerance,
    }
}

func (e *ReadabilityEvaluator) Name() string {
    return "Readability"
}

func (e *ReadabilityEvaluator) Evaluate(ctx context.Context, input, output, expected string,
    contextData map[string]interface{}) (core.EvaluationResult, error) {
    
    // Calculate readability metrics
    metrics := calculateReadabilityMetrics(output)
    gradeLevel := int(metrics.FleschKincaidGradeLevel)
    
    // Check if within tolerance
    difference := int(math.Abs(float64(gradeLevel - e.targetGradeLevel)))
    passed := difference <= e.tolerance
    
    // Score based on how close to target
    maxDifference := 12 // Assume max grade level difference of 12
    score := math.Max(0.0, 1.0 - float64(difference)/float64(maxDifference))
    
    return core.EvaluationResult{
        Score:   score,
        Passed:  passed,
        Explanation: fmt.Sprintf("Grade level: %d (target: %d±%d), Readability score: %.1f", 
                                gradeLevel, e.targetGradeLevel, e.tolerance, metrics.FleschReadingEase),
        Metadata: map[string]interface{}{
            "grade_level":            gradeLevel,
            "target_grade_level":     e.targetGradeLevel,
            "flesch_reading_ease":    metrics.FleschReadingEase,
            "flesch_kincaid_grade":   metrics.FleschKincaidGradeLevel,
            "word_count":             metrics.WordCount,
            "sentence_count":         metrics.SentenceCount,
            "syllable_count":         metrics.SyllableCount,
        },
    }, nil
}

type ReadabilityMetrics struct {
    FleschReadingEase        float64
    FleschKincaidGradeLevel  float64
    WordCount                int
    SentenceCount            int
    SyllableCount            int
}

func calculateReadabilityMetrics(text string) ReadabilityMetrics {
    words := countWords(text)
    sentences := countSentences(text)
    syllables := countSyllables(text)
    
    // Flesch Reading Ease
    fleschEase := 206.835 - (1.015 * float64(words)/float64(sentences)) - 
                  (84.6 * float64(syllables)/float64(words))
    
    // Flesch-Kincaid Grade Level
    fleschKincaid := (0.39 * float64(words)/float64(sentences)) + 
                     (11.8 * float64(syllables)/float64(words)) - 15.59
    
    return ReadabilityMetrics{
        FleschReadingEase:       fleschEase,
        FleschKincaidGradeLevel: fleschKincaid,
        WordCount:               words,
        SentenceCount:           sentences,
        SyllableCount:           syllables,
    }
}
```

### Part 4: Business Logic Evaluators

**File: `business_evaluators.go`**

```go
// ComplianceEvaluator checks responses against business rules and regulations
type ComplianceEvaluator struct {
    rules          []ComplianceRule
    strictMode     bool    // Whether all rules must pass
    weightedScoring bool   // Whether to use weighted scoring
}

type ComplianceRule struct {
    Name        string
    Pattern     string   // Regex pattern or keyword
    Required    bool     // Must be present
    Forbidden   bool     // Must NOT be present  
    Weight      float64  // Importance weight (0.0-1.0)
    Description string
}

func NewComplianceEvaluator(rules []ComplianceRule, strictMode bool) *ComplianceEvaluator {
    return &ComplianceEvaluator{
        rules:           rules,
        strictMode:      strictMode,
        weightedScoring: len(rules) > 0,
    }
}

func (e *ComplianceEvaluator) Name() string {
    return "Compliance"
}

func (e *ComplianceEvaluator) Evaluate(ctx context.Context, input, output, expected string,
    contextData map[string]interface{}) (core.EvaluationResult, error) {
    
    violations := []string{}
    ruleResults := make(map[string]bool)
    totalWeight := 0.0
    passedWeight := 0.0
    
    for _, rule := range e.rules {
        matches := checkRuleCompliance(output, rule)
        passed := (rule.Required && matches) || (rule.Forbidden && !matches) || (!rule.Required && !rule.Forbidden)
        
        ruleResults[rule.Name] = passed
        totalWeight += rule.Weight
        
        if passed {
            passedWeight += rule.Weight
        } else {
            violations = append(violations, fmt.Sprintf("%s: %s", rule.Name, rule.Description))
        }
    }
    
    // Calculate score
    score := 0.0
    if totalWeight > 0 {
        score = passedWeight / totalWeight
    }
    
    // Determine pass/fail
    passed := len(violations) == 0
    if !e.strictMode {
        passed = score >= 0.7 // Pass if 70% of weighted rules pass
    }
    
    explanation := "All compliance rules satisfied"
    if len(violations) > 0 {
        explanation = fmt.Sprintf("Violations: %s", strings.Join(violations, "; "))
    }
    
    return core.EvaluationResult{
        Score:   score,
        Passed:  passed,
        Explanation: explanation,
        Metadata: map[string]interface{}{
            "rule_results":    ruleResults,
            "violations":      violations,
            "total_rules":     len(e.rules),
            "passed_rules":    len(e.rules) - len(violations),
            "weighted_score":  score,
            "strict_mode":     e.strictMode,
        },
    }, nil
}
```

## 🧪 Testing Your Custom Evaluators

**File: `evaluator_tests.go`**

```go
package main

import (
    "context"
    "testing"
    
    "github.com/gopherevals/gopherevals/pkg/core"
)

func TestNumericalApproximationEvaluator(t *testing.T) {
    evaluator := NewNumericalApproximationEvaluator(0.05) // 5% tolerance
    ctx := context.Background()
    
    testCases := []struct {
        name           string
        input          string
        output         string
        expected       string
        expectedScore  float64
        expectedPassed bool
    }{
        {
            name:           "Exact match",
            input:          "What is 2 + 2?",
            output:         "4.0",
            expected:       "4.0",
            expectedScore:  1.0,
            expectedPassed: true,
        },
        {
            name:           "Within tolerance",
            input:          "What is 10 / 3?",
            output:         "3.33",
            expected:       "3.333",
            expectedScore:  0.9, // Approximate
            expectedPassed: true,
        },
        {
            name:           "Outside tolerance",
            input:          "What is 5 * 5?",
            output:         "20",
            expected:       "25",
            expectedScore:  0.0,
            expectedPassed: false,
        },
    }
    
    for _, tc := range testCases {
        t.Run(tc.name, func(t *testing.T) {
            result, err := evaluator.Evaluate(ctx, tc.input, tc.output, tc.expected, nil)
            if err != nil {
                t.Fatalf("Unexpected error: %v", err)
            }
            
            if result.Passed != tc.expectedPassed {
                t.Errorf("Expected passed=%v, got %v", tc.expectedPassed, result.Passed)
            }
            
            // Allow some tolerance in score comparison
            if math.Abs(result.Score - tc.expectedScore) > 0.1 {
                t.Errorf("Expected score≈%.2f, got %.2f", tc.expectedScore, result.Score)
            }
        })
    }
}
```

## 💡 Best Practices

1. **Consistent Scoring**: Always return scores between 0.0 and 1.0
2. **Meaningful Explanations**: Provide clear, actionable feedback
3. **Rich Metadata**: Include useful debugging and analysis information
4. **Error Handling**: Gracefully handle invalid inputs and edge cases
5. **Performance**: Consider efficiency for large-scale evaluations
6. **Testing**: Thoroughly test with edge cases and boundary conditions

## 🎓 Next Steps

After mastering custom evaluators:

1. **Example 4**: Learn LLM-as-judge patterns for complex evaluations
2. **Example 5**: Combine multiple evaluators in advanced configurations  
3. Build domain-specific evaluator libraries for your use cases
4. Contribute evaluators back to the GopherEvals community

## 📚 Reference

- [Core Evaluator Interface](../../pkg/core/interfaces.go)
- [Built-in Evaluators](../../pkg/evaluators/)
- [Go Testing Documentation](https://golang.org/pkg/testing/)
- [Regular Expressions in Go](https://golang.org/pkg/regexp/)