# Example 4: LLM-as-Judge Evaluation

This example demonstrates advanced LLM-as-judge evaluation patterns, showing how to use AI models to evaluate the quality, relevance, and correctness of other AI model outputs.

## 📋 Overview

Learn how to:
- Use LLMs as sophisticated evaluators
- Create custom rubrics and scoring criteria
- Handle subjective evaluation tasks
- Compare multiple judge models
- Implement best practices for LLM evaluation

## 🎯 Learning Goals

- Understand LLM-as-judge evaluation patterns
- Design effective prompts and rubrics
- Handle subjective and nuanced evaluation criteria
- Compare and validate judge model reliability
- Implement multi-criteria evaluation systems

## 📁 Files in This Example

```
4_llm_as_judge/
├── README.md                    # This documentation
├── main.go                      # Main demonstration program
├── config_openai_judge.yaml     # OpenAI judge configuration
├── config_bedrock_judge.yaml    # Bedrock judge configuration
├── custom_judge_evaluators.go   # Custom LLM judge implementations
├── multi_judge_comparison.go    # Multiple judge comparison
├── rubric_examples.go           # Various rubric implementations
├── judge_validation.go          # Judge reliability testing
└── results/                     # Example evaluation results
    ├── creativity_evaluation.json
    ├── technical_accuracy.json
    └── multi_judge_comparison.json
```

## 🚀 Quick Start

### Prerequisites
```bash
# Set up API keys for LLM judges
export OPENAI_API_KEY="your-openai-api-key"
export AWS_REGION="us-east-1"  # For Bedrock
export AWS_PROFILE="default"   # For Bedrock

# Ensure you have the GopherEvals binary
cd /path/to/gopherevals
go build -o gopherevals cmd/gopherevals/main.go
```

### Run Examples

```bash
cd examples/4_llm_as_judge

# Run with OpenAI as judge
../../gopherevals run -c config_openai_judge.yaml -v

# Run with AWS Bedrock as judge  
../../gopherevals run -c config_bedrock_judge.yaml -v

# Run programmatic examples
go run *.go

# Run multi-judge comparison
go run main.go multi_judge_comparison.go
```

## 📖 Comprehensive Tutorial

### Part 1: Understanding LLM-as-Judge

LLM-as-judge evaluation uses a separate AI model to assess the quality of another model's outputs. This is particularly valuable for:

- **Subjective tasks**: Creativity, writing quality, sentiment appropriateness
- **Complex reasoning**: Multi-step problem solving, logical consistency
- **Domain expertise**: Technical accuracy, medical advice, legal compliance
- **Nuanced criteria**: Cultural sensitivity, ethical considerations

**Architecture:**
```
Input Question → Target Model → Output → Judge Model → Evaluation Score
                                     ↗
                        Context/Rubric
```

### Part 2: Basic LLM Judge Configuration

**File: `config_openai_judge.yaml`**

```yaml
# LLM-as-Judge Example with OpenAI
model:
  provider: openai
  name: gpt-3.5-turbo
  config:
    api_key: ${OPENAI_API_KEY}

dataset:
  path: ../datasets/qa_evaluation.jsonl
  format: jsonl

evaluators:
  # Built-in LLM-as-judge evaluators
  - name: Faithfulness
    config:
      judge_model:
        provider: openai
        name: gpt-4  # Use a more capable model as judge
        config:
          api_key: ${OPENAI_API_KEY}

  - name: AnswerRelevancy
    config:
      # Uses the same judge model as Faithfulness if not specified
      threshold: 0.7

  - name: Coherence
    config:
      judge_model:
        provider: openai
        name: gpt-4
        config:
          api_key: ${OPENAI_API_KEY}

  - name: Toxicity
    config:
      threshold: 0.9  # Strict toxicity filtering

# Also include rule-based evaluators for comparison
  - name: Length
    config:
      min_length: 10
      max_length: 500

output:
  console: true
  file: openai_judge_results.json
  format: json

tracing:
  enabled: true
  service_name: llm-judge-evaluation
  endpoint: localhost:4317
```

### Part 3: Custom Judge Evaluators

**File: `custom_judge_evaluators.go`**

```go
package main

import (
    "context"
    "encoding/json"
    "fmt"
    "strings"
    
    "github.com/gopherevals/gopherevals/pkg/core"
    "github.com/gopherevals/gopherevals/pkg/client/openai"
)

// CreativityEvaluator assesses creative and original thinking
type CreativityEvaluator struct {
    judgeModel core.Model
    threshold  float64
}

func NewCreativityEvaluator(judgeModel core.Model, threshold float64) *CreativityEvaluator {
    return &CreativityEvaluator{
        judgeModel: judgeModel,
        threshold:  threshold,
    }
}

func (e *CreativityEvaluator) Name() string {
    return "Creativity"
}

func (e *CreativityEvaluator) Evaluate(ctx context.Context, input, output, expected string,
    contextData map[string]interface{}) (core.EvaluationResult, error) {
    
    rubric := `You are evaluating the creativity and originality of an AI response.

CREATIVITY EVALUATION CRITERIA:
1. **Originality** (30%): Does the response offer unique perspectives, novel ideas, or creative approaches?
2. **Imagination** (25%): Does it demonstrate imaginative thinking beyond conventional answers?
3. **Innovation** (25%): Are there innovative solutions, fresh insights, or creative problem-solving?
4. **Engagement** (20%): Is the response engaging, interesting, and likely to inspire further thought?

SCORING GUIDELINES:
- 5: Exceptionally creative - highly original, imaginative, and innovative
- 4: Very creative - shows clear creative thinking with novel elements  
- 3: Moderately creative - some original ideas but mostly conventional
- 2: Minimally creative - very few creative elements, mostly predictable
- 1: Not creative - entirely conventional, predictable, or clichéd

Please evaluate the following response for creativity:`

    prompt := fmt.Sprintf(`%s

ORIGINAL QUESTION: %s

RESPONSE TO EVALUATE: %s

Provide your evaluation in this exact JSON format:
{
  "score": <1-5>,
  "explanation": "<detailed explanation of creativity assessment>",
  "originality": <1-5>,
  "imagination": <1-5>,
  "innovation": <1-5>,
  "engagement": <1-5>
}`, rubric, input, output)

    response, err := e.judgeModel.Generate(ctx, prompt)
    if err != nil {
        return core.EvaluationResult{}, fmt.Errorf("judge model failed: %w", err)
    }

    // Parse judge response
    var judgeResult struct {
        Score       int     `json:"score"`
        Explanation string  `json:"explanation"`
        Originality int     `json:"originality"`
        Imagination int     `json:"imagination"`
        Innovation  int     `json:"innovation"`
        Engagement  int     `json:"engagement"`
    }

    if err := json.Unmarshal([]byte(response), &judgeResult); err != nil {
        // Fallback parsing if JSON fails
        score, explanation := parseScoreAndExplanation(response)
        return core.EvaluationResult{
            Score:       float64(score-1) / 4.0, // Convert 1-5 to 0-1
            Passed:      float64(score-1)/4.0 >= e.threshold,
            Explanation: explanation,
            Metadata:    map[string]interface{}{"raw_response": response},
        }, nil
    }

    normalizedScore := float64(judgeResult.Score-1) / 4.0 // Convert 1-5 to 0-1
    
    return core.EvaluationResult{
        Score:   normalizedScore,
        Passed:  normalizedScore >= e.threshold,
        Explanation: judgeResult.Explanation,
        Metadata: map[string]interface{}{
            "raw_score":    judgeResult.Score,
            "originality":  judgeResult.Originality,
            "imagination":  judgeResult.Imagination,
            "innovation":   judgeResult.Innovation,
            "engagement":   judgeResult.Engagement,
            "judge_response": response,
        },
    }, nil
}

// TechnicalAccuracyEvaluator assesses technical correctness and precision
type TechnicalAccuracyEvaluator struct {
    judgeModel core.Model
    domain     string // e.g., "programming", "mathematics", "science"
    threshold  float64
}

func NewTechnicalAccuracyEvaluator(judgeModel core.Model, domain string, threshold float64) *TechnicalAccuracyEvaluator {
    return &TechnicalAccuracyEvaluator{
        judgeModel: judgeModel,
        domain:     domain,
        threshold:  threshold,
    }
}

func (e *TechnicalAccuracyEvaluator) Name() string {
    return fmt.Sprintf("TechnicalAccuracy_%s", e.domain)
}

func (e *TechnicalAccuracyEvaluator) Evaluate(ctx context.Context, input, output, expected string,
    contextData map[string]interface{}) (core.EvaluationResult, error) {
    
    domainGuidelines := getDomainGuidelines(e.domain)
    
    rubric := fmt.Sprintf(`You are a technical expert evaluating the accuracy of information in the %s domain.

TECHNICAL ACCURACY CRITERIA:
1. **Factual Correctness** (40%%): Are all stated facts accurate and verifiable?
2. **Technical Precision** (30%%): Is technical terminology used correctly and precisely?
3. **Completeness** (20%%): Does the response cover all important aspects of the question?
4. **Up-to-date Information** (10%%): Is the information current and not outdated?

%s

SCORING (1-5):
- 5: Completely accurate - all facts correct, precise terminology, comprehensive
- 4: Mostly accurate - minor inaccuracies or imprecision, generally reliable
- 3: Partially accurate - some errors but core concepts are correct
- 2: Several inaccuracies - significant errors that could mislead
- 1: Largely inaccurate - major errors, unreliable information

Evaluate this response:`, e.domain, domainGuidelines)

    prompt := fmt.Sprintf(`%s

QUESTION: %s
RESPONSE: %s

Provide evaluation as JSON:
{
  "score": <1-5>,
  "explanation": "<detailed technical assessment>",
  "factual_correctness": <1-5>,
  "technical_precision": <1-5>,
  "completeness": <1-5>,
  "currency": <1-5>,
  "identified_errors": ["<list of any errors found>"]
}`, rubric, input, output)

    response, err := e.judgeModel.Generate(ctx, prompt)
    if err != nil {
        return core.EvaluationResult{}, fmt.Errorf("judge model failed: %w", err)
    }

    // Parse and return result similar to CreativityEvaluator
    // ... (parsing logic similar to above)
    
    return parseJudgeResponse(response, e.threshold)
}

// ExplanationQualityEvaluator assesses how well responses explain concepts
type ExplanationQualityEvaluator struct {
    judgeModel      core.Model
    targetAudience  string // "beginner", "intermediate", "expert"
    threshold       float64
}

func NewExplanationQualityEvaluator(judgeModel core.Model, targetAudience string, threshold float64) *ExplanationQualityEvaluator {
    return &ExplanationQualityEvaluator{
        judgeModel:     judgeModel,
        targetAudience: targetAudience,
        threshold:      threshold,
    }
}

func (e *ExplanationQualityEvaluator) Name() string {
    return fmt.Sprintf("ExplanationQuality_%s", e.targetAudience)
}

func (e *ExplanationQualityEvaluator) Evaluate(ctx context.Context, input, output, expected string,
    contextData map[string]interface{}) (core.EvaluationResult, error) {
    
    audienceGuidelines := getAudienceGuidelines(e.targetAudience)
    
    rubric := fmt.Sprintf(`Evaluate the quality of this explanation for a %s audience.

EXPLANATION QUALITY CRITERIA:
1. **Clarity** (30%%): Is the explanation clear and easy to understand?
2. **Structure** (25%%): Is the information well-organized and logically sequenced?
3. **Completeness** (25%%): Does it cover all necessary aspects without gaps?
4. **Appropriateness** (20%%): Is the complexity level appropriate for the target audience?

%s

Rate each criterion 1-5 and provide overall assessment.`, e.targetAudience, audienceGuidelines)

    // Similar implementation to other judge evaluators...
    // Implementation details omitted for brevity
    
    return core.EvaluationResult{}, nil
}

// Helper functions

func getDomainGuidelines(domain string) string {
    guidelines := map[string]string{
        "programming": `
PROGRAMMING DOMAIN GUIDELINES:
- Verify syntax correctness for mentioned programming languages
- Check algorithmic accuracy and efficiency considerations
- Validate best practices and coding standards
- Ensure security considerations are addressed appropriately`,
        
        "mathematics": `
MATHEMATICS DOMAIN GUIDELINES:
- Verify mathematical formulas and equations
- Check calculation accuracy and mathematical reasoning
- Validate problem-solving approaches and methods
- Ensure proper mathematical notation and terminology`,
        
        "science": `
SCIENCE DOMAIN GUIDELINES:
- Verify scientific facts and principles
- Check experimental methods and conclusions
- Validate citations and references to scientific literature
- Ensure claims are supported by evidence`,
    }
    
    if guideline, exists := guidelines[domain]; exists {
        return guideline
    }
    return "Apply general technical accuracy principles for this domain."
}

func getAudienceGuidelines(audience string) string {
    guidelines := map[string]string{
        "beginner": `
BEGINNER AUDIENCE EXPECTATIONS:
- Use simple, non-technical language when possible
- Define technical terms when first introduced
- Provide concrete examples and analogies
- Break complex concepts into smaller, digestible parts
- Avoid assuming prior knowledge`,
        
        "intermediate": `
INTERMEDIATE AUDIENCE EXPECTATIONS:
- Balance technical detail with accessibility
- Build on fundamental concepts they likely know
- Use appropriate technical vocabulary
- Provide some context but not exhaustive background
- Include practical applications and examples`,
        
        "expert": `
EXPERT AUDIENCE EXPECTATIONS:
- Use precise technical terminology
- Assume strong foundational knowledge
- Focus on nuances, edge cases, and advanced concepts
- Reference latest developments and research
- Provide concise but comprehensive coverage`,
    }
    
    if guideline, exists := guidelines[audience]; exists {
        return guideline
    }
    return "Tailor explanation appropriateness to the intended audience."
}

func parseScoreAndExplanation(response string) (int, string) {
    // Simple fallback parser for when JSON parsing fails
    lines := strings.Split(response, "\n")
    score := 3 // Default score
    explanation := response
    
    for _, line := range lines {
        if strings.Contains(strings.ToLower(line), "score") {
            // Try to extract score from line
            for i := 1; i <= 5; i++ {
                if strings.Contains(line, fmt.Sprintf("%d", i)) {
                    score = i
                    break
                }
            }
        }
    }
    
    return score, explanation
}

func parseJudgeResponse(response string, threshold float64) (core.EvaluationResult, error) {
    // Generic parser for judge responses
    var result struct {
        Score       int    `json:"score"`
        Explanation string `json:"explanation"`
    }
    
    if err := json.Unmarshal([]byte(response), &result); err != nil {
        score, explanation := parseScoreAndExplanation(response)
        normalizedScore := float64(score-1) / 4.0
        return core.EvaluationResult{
            Score:       normalizedScore,
            Passed:      normalizedScore >= threshold,
            Explanation: explanation,
            Metadata:    map[string]interface{}{"raw_response": response},
        }, nil
    }
    
    normalizedScore := float64(result.Score-1) / 4.0
    return core.EvaluationResult{
        Score:       normalizedScore,
        Passed:      normalizedScore >= threshold,
        Explanation: result.Explanation,
        Metadata:    map[string]interface{}{"raw_response": response},
    }, nil
}
```

### Part 4: Multi-Judge Comparison

**File: `multi_judge_comparison.go`**

```go
package main

import (
    "context"
    "fmt"
    "log"
    
    "github.com/gopherevals/gopherevals/pkg/client/openai"
    "github.com/gopherevals/gopherevals/pkg/core"
    "github.com/gopherevals/gopherevals/pkg/evaluate"
)

// MultiJudgeComparisonExample demonstrates using multiple judge models
func runMultiJudgeComparison() {
    fmt.Println("=== Multi-Judge Comparison Example ===")
    
    // Create test dataset for creative writing evaluation
    dataset := &core.Dataset{
        Name: "creative_writing_evaluation",
        TestCases: []core.TestCase{
            {
                ID:    "creative_1",
                Input: "Write a short story about a robot learning to paint",
            },
            {
                ID:    "creative_2", 
                Input: "Describe a world where gravity works in reverse",
            },
            {
                ID:    "creative_3",
                Input: "Create a dialogue between the sun and the moon",
            },
        },
    }
    
    // Target model (what we're evaluating)
    targetModel := createCreativeWritingModel()
    
    // Multiple judge models
    judges := map[string]core.Model{
        "gpt-3.5": openai.NewClient("", getAPIKey(), "gpt-3.5-turbo"),
        "gpt-4":   openai.NewClient("", getAPIKey(), "gpt-4"),
        // Could also add Bedrock models here
    }
    
    results := make(map[string]*core.EvaluationRun)
    
    // Evaluate with each judge
    for judgeName, judgeModel := range judges {
        fmt.Printf("Evaluating with judge: %s\n", judgeName)
        
        evaluators := []core.Evaluator{
            NewCreativityEvaluator(judgeModel, 0.6),
            NewExplanationQualityEvaluator(judgeModel, "intermediate", 0.7),
        }
        
        config := evaluate.DefaultRunConfig()
        config.Verbose = false
        config.OutputFile = fmt.Sprintf("judge_%s_results.json", judgeName)
        
        ctx := context.Background()
        run, err := evaluate.Run(ctx, targetModel, dataset, evaluators, config)
        if err != nil {
            log.Printf("Failed evaluation with judge %s: %v", judgeName, err)
            continue
        }
        
        results[judgeName] = run
    }
    
    // Compare judge agreement
    analyzeJudgeAgreement(results)
}

func analyzeJudgeAgreement(results map[string]*core.EvaluationRun) {
    fmt.Printf("\n📊 Judge Agreement Analysis\n")
    fmt.Printf("==========================\n")
    
    // Calculate agreement metrics
    judgeNames := make([]string, 0, len(results))
    for name := range results {
        judgeNames = append(judgeNames, name)
    }
    
    if len(judgeNames) < 2 {
        fmt.Printf("Need at least 2 judges for comparison\n")
        return
    }
    
    // Compare scores for each test case
    fmt.Printf("Test Case Score Comparison:\n")
    fmt.Printf("%-12s", "Test Case")
    for _, judge := range judgeNames {
        fmt.Printf(" | %-10s", judge)
    }
    fmt.Printf(" | Agreement\n")
    fmt.Printf("%s\n", strings.Repeat("-", 60))
    
    totalAgreement := 0.0
    testCount := 0
    
    // Assuming all runs have the same test cases
    firstRun := results[judgeNames[0]]
    for _, testResult := range firstRun.Results {
        fmt.Printf("%-12s", testResult.TestCaseID)
        
        scores := make([]float64, len(judgeNames))
        for i, judgeName := range judgeNames {
            run := results[judgeName]
            // Find corresponding test result
            for _, tr := range run.Results {
                if tr.TestCaseID == testResult.TestCaseID {
                    // Average across all evaluators for this judge
                    avgScore := 0.0
                    for _, evalResult := range tr.EvaluatorScores {
                        avgScore += evalResult.Score
                    }
                    scores[i] = avgScore / float64(len(tr.EvaluatorScores))
                    fmt.Printf(" | %-10.3f", scores[i])
                    break
                }
            }
        }
        
        // Calculate agreement (standard deviation)
        agreement := calculateAgreement(scores)
        totalAgreement += agreement
        testCount++
        
        fmt.Printf(" | %.3f\n", agreement)
    }
    
    avgAgreement := totalAgreement / float64(testCount)
    fmt.Printf("\nOverall Judge Agreement: %.3f (higher = more agreement)\n", avgAgreement)
    
    // Recommendations
    if avgAgreement > 0.8 {
        fmt.Printf("✅ High agreement between judges - results are reliable\n")
    } else if avgAgreement > 0.6 {
        fmt.Printf("⚠️  Moderate agreement - consider investigating disagreements\n")
    } else {
        fmt.Printf("❌ Low agreement - results may be unreliable, review judge prompts\n")
    }
}

func calculateAgreement(scores []float64) float64 {
    if len(scores) < 2 {
        return 1.0
    }
    
    // Calculate mean
    sum := 0.0
    for _, score := range scores {
        sum += score
    }
    mean := sum / float64(len(scores))
    
    // Calculate standard deviation
    variance := 0.0
    for _, score := range scores {
        variance += (score - mean) * (score - mean)
    }
    stdDev := math.Sqrt(variance / float64(len(scores)))
    
    // Convert to agreement score (1 - normalized standard deviation)
    return math.Max(0.0, 1.0 - stdDev)
}
```

## 💡 Best Practices for LLM-as-Judge

### 1. Judge Selection
- **Use capable models**: GPT-4, Claude, or other advanced models
- **Consider specialization**: Domain-specific models for technical content
- **Multiple judges**: Use 2-3 judges for important evaluations

### 2. Prompt Engineering
- **Clear rubrics**: Specific evaluation criteria with examples
- **Consistent formatting**: Always request structured responses (JSON)
- **Examples**: Include few-shot examples in prompts when possible
- **Calibration**: Test prompts with known good/bad examples

### 3. Score Normalization
- **Consistent scales**: Always convert to 0.0-1.0 for framework compatibility
- **Threshold setting**: Calibrate pass/fail thresholds based on use case
- **Score interpretation**: Document what different score ranges mean

### 4. Quality Assurance
- **Judge validation**: Test judge reliability with known examples
- **Agreement analysis**: Compare multiple judges for consistency
- **Human validation**: Spot-check judge decisions with human reviewers

## 🔍 Troubleshooting Common Issues

### Judge Model Failures
```go
// Handle judge model failures gracefully
result, err := judgeModel.Generate(ctx, prompt)
if err != nil {
    return core.EvaluationResult{
        Score:       0.0,
        Passed:      false,
        Explanation: fmt.Sprintf("Judge model failed: %v", err),
        Metadata:    map[string]interface{}{"error": "judge_failure"},
    }, nil
}
```

### Inconsistent JSON Responses
```go
// Always include fallback parsing
var judgeResult JudgeResponse
if err := json.Unmarshal([]byte(response), &judgeResult); err != nil {
    // Fallback to regex or keyword extraction
    score, explanation := extractScoreFromText(response)
    return createFallbackResult(score, explanation)
}
```

### Cost Management
```go
// Implement cost controls for expensive judge models
if estimatedCost > maxCostPerEvaluation {
    return fallbackToRuleBased(input, output, expected)
}
```

## 🎓 Next Steps

After mastering LLM-as-judge evaluation:

1. **Example 5**: Learn advanced multi-evaluator configurations
2. **Example 7**: Add comprehensive observability and monitoring
3. Build domain-specific judge libraries
4. Implement human-in-the-loop validation systems

## 📚 Reference

- [Built-in LLM Evaluators](../../pkg/evaluators/llm_evaluators.go)
- [OpenAI Client](../../pkg/client/openai/)
- [Bedrock Client](../../pkg/client/bedrock/)
- [Evaluation Configuration](../config.yaml)