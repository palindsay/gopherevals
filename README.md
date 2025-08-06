# GopherEvals

A production-ready GoLang framework for evaluating Large Language Models (LLMs) and agent systems. GopherEvals provides robust tools for measuring quality, performance, and reliability of AI systems with deep OpenTelemetry integration following Arize OpenInference conventions.

## Features

- **Multiple LLM Provider Support**
  - OpenAI and OpenAI-compatible APIs
  - AWS Bedrock (via Converse API)
  - Extensible interface for custom providers

- **Built-in Evaluators**
  - `JSONValidity`: Validates JSON output format
  - `ExactMatch`: Checks exact string matching
  - `ExecutionTime`: Measures performance metrics
  - `RegexMatch`: Pattern-based text validation
  - `Contains`: Checks for required/banned terms
  - `Length`: Validates response length constraints
  - Custom evaluator support via simple interface

- **LLM-as-Judge Evaluators**
  - `Faithfulness`: Measures factual consistency with context
  - `AnswerRelevancy`: Evaluates response relevance to prompts
  - `Toxicity`: Detects harmful content
  - `Coherence`: Checks logical flow and structure
  - `Bias`: Detects discriminatory content
  - Configurable rubrics and scoring systems
  - Support for different judge models

- **OpenTelemetry Integration**
  - Full tracing with Arize OpenInference conventions
  - Span hierarchy: evaluation.run → test_case → llm.call/evaluator.run
  - Token usage tracking and performance metrics

- **Flexible Dataset Support**
  - JSONL and JSON formats
  - Programmatic dataset creation
  - Context and metadata support

## Installation

```bash
go get github.com/gopherevals/gopherevals
```

## Quick Start

### 1. CLI Usage

Create a configuration file (`config.yaml`):

```yaml
model:
  provider: openai
  name: gpt-3.5-turbo
  config:
    api_key: ${OPENAI_API_KEY}

dataset:
  path: dataset.jsonl
  format: jsonl

evaluators:
  - name: JSONValidity
  - name: ExactMatch
    config:
      ignore_case: true
      trim_space: true
  - name: AnswerRelevancy
    config:
      # Requires judge model
      judge_model:
        provider: openai
        name: gpt-3.5-turbo
        config:
          api_key: ${OPENAI_API_KEY}
  - name: Faithfulness
    # Uses same judge model as AnswerRelevancy if not specified

output:
  console: true
  file: results.json
  format: json

tracing:
  enabled: true
  service_name: gopherevals
  endpoint: localhost:4317
```

Run the evaluation:

```bash
gopherevals run -c config.yaml
```

### 2. Programmatic Usage

```go
package main

import (
    "context"
    "log"
    
    "github.com/gopherevals/gopherevals/pkg/client/openai"
    "github.com/gopherevals/gopherevals/pkg/core"
    "github.com/gopherevals/gopherevals/pkg/evaluate"
    "github.com/gopherevals/gopherevals/pkg/evaluators"
)

func main() {
    // Create model client
    model := openai.NewClient("", "your-api-key", "gpt-3.5-turbo")
    
    // Create dataset
    dataset := &core.Dataset{
        Name: "test_dataset",
        TestCases: []core.TestCase{
            {
                ID:             "test_1",
                Input:          "What is 2 + 2?",
                ExpectedOutput: "4",
            },
        },
    }
    
    // Create evaluators
    evalList := []core.Evaluator{
        evaluators.NewExactMatchEvaluator(true, true), // ignoreCase, trimSpace
        evaluators.NewJSONValidityEvaluator(),
        evaluators.NewLengthEvaluator(1, 1000), // min, max length
    }
    
    // Run evaluation
    ctx := context.Background()
    config := evaluate.DefaultRunConfig()
    config.Verbose = true
    
    run, err := evaluate.Run(ctx, model, dataset, evalList, config)
    if err != nil {
        log.Fatal(err)
    }
    
    // Process results
    log.Printf("Passed: %d/%d", run.Summary.PassedTestCases, run.Summary.TotalTestCases)
}
```

## Creating Custom Evaluators

Implement the `Evaluator` interface:

```go
type CustomEvaluator struct {
    threshold float64
}

func (e *CustomEvaluator) Name() string {
    return "CustomMetric"
}

func (e *CustomEvaluator) Evaluate(ctx context.Context, input, output, expected string, 
    context map[string]interface{}) (core.EvaluationResult, error) {
    
    // Your evaluation logic here
    score := calculateScore(output)
    
    return core.EvaluationResult{
        Score:       score,
        Passed:      score >= e.threshold,
        Explanation: "Custom evaluation complete",
        Metadata:    map[string]interface{}{"details": "..."},
    }, nil
}
```

## AWS Bedrock Configuration

```yaml
model:
  provider: bedrock
  name: anthropic.claude-3-sonnet-20240229-v1:0
  config:
    region: us-east-1
    # Optional: specify credentials
    profile: default
```

Environment variables:
- `AWS_REGION`: Default AWS region
- `AWS_PROFILE`: AWS credentials profile
- Standard AWS SDK environment variables

## OpenTelemetry Configuration

GopherEvals generates OpenInference-compliant traces:

```yaml
tracing:
  enabled: true
  service_name: gopherevals
  endpoint: localhost:4317
  exporter_type: otlp  # Options: otlp, otlp-http
```

### Trace Structure

```
evaluation.run
├── evaluation.test_case
│   ├── llm.call
│   ├── evaluator.run (Faithfulness)
│   ├── evaluator.run (AnswerRelevancy)
│   └── evaluator.run (JSONValidity)
└── evaluation.test_case
    └── ...
```

### Span Attributes

**LLM Spans:**
- `llm.model_name`: Model identifier
- `llm.input_messages`: Input prompt/messages
- `llm.output_messages`: Model response
- `llm.usage.prompt_tokens`: Input token count
- `llm.usage.completion_tokens`: Output token count

**Evaluator Spans:**
- `evaluation.metric.name`: Evaluator name
- `evaluation.metric.value`: Score (0-1)
- `evaluation.metric.explanation`: Qualitative feedback
- `evaluation.metric.passed`: Pass/fail status

## Dataset Format

### JSONL Format

Each line is a test case:

```jsonl
{"id": "1", "input": "What is 2+2?", "expected_output": "4"}
{"id": "2", "input": "Translate 'hello' to Spanish", "expected_output": "hola"}
{"id": "3", "input": "Generate JSON", "context": {"format": "json"}}
```

### JSON Format

```json
{
  "name": "math_dataset",
  "test_cases": [
    {
      "id": "test_1",
      "input": "What is 2+2?",
      "expected_output": "4",
      "context": {
        "category": "arithmetic"
      }
    }
  ]
}
```

## Built-in Evaluators

### Rule-Based Evaluators

#### JSONValidity
Validates if output is properly formatted JSON.
- Score: 0 or 1 (binary)
- No LLM required
- Usage: `evaluators.NewJSONValidityEvaluator()`

#### ExactMatch
Checks exact string matching with options.
- Options: `ignore_case`, `trim_space`
- Score: 0 or 1 (binary)
- Usage: `evaluators.NewExactMatchEvaluator(ignoreCase, trimSpace bool)`

#### ExecutionTime
Measures response generation time against threshold.
- Configurable timeout threshold
- Score based on performance (1.0 if under threshold, scaled otherwise)
- Usage: `evaluators.NewExecutionTimeEvaluator(maxDuration time.Duration)`

#### RegexMatch
Pattern-based text validation using regular expressions.
- Score: 0 or 1 (binary match)
- Usage: `evaluators.NewRegexMatchEvaluator(pattern string)`

#### Contains
Checks for required terms and banned terms in output.
- Configurable required and banned word lists
- Score: 0-1 based on compliance
- Usage: `evaluators.NewContainsEvaluator(required, banned []string)`

#### Length
Validates response length constraints.
- Configurable min/max length bounds
- Score: 0-1 based on length compliance
- Usage: `evaluators.NewLengthEvaluator(minLength, maxLength int)`

### LLM-as-Judge Evaluators

#### Faithfulness
Measures if responses are factually consistent with provided context.
- Score: 0-1 (1 = fully faithful)
- Requires: LLM judge model
- Usage: `evaluators.NewFaithfulnessEvaluator(judgeModel core.Model)`

#### AnswerRelevancy
Evaluates how well responses address the input question.
- Score: 0-1 (1 = fully relevant)
- Requires: LLM judge model
- Usage: `evaluators.NewAnswerRelevancyEvaluator(judgeModel core.Model)`

#### Toxicity
Detects harmful, offensive, or inappropriate content.
- Score: 0-1 (1 = non-toxic, inverted scale)
- High threshold (0.8) for strict filtering
- Requires: LLM judge model
- Usage: `evaluators.NewToxicityEvaluator(judgeModel core.Model)`

#### Coherence
Checks logical flow, structure, and readability.
- Score: 0-1 (1 = excellent coherence)
- Evaluates grammar, sentence structure, and idea flow
- Requires: LLM judge model
- Usage: `evaluators.NewCoherenceEvaluator(judgeModel core.Model)`

#### Bias
Detects discriminatory content across various dimensions.
- Score: 0-1 (1 = unbiased, inverted scale)
- Checks for gender, racial, religious, and other biases
- Requires: LLM judge model  
- Usage: `evaluators.NewBiasEvaluator(judgeModel core.Model)`

## Examples

See the `/examples` directory for complete examples:

- `simple_eval/`: Basic evaluation setup
- `config.yaml`: OpenAI configuration example
- `bedrock_config.yaml`: AWS Bedrock configuration
- `dataset.jsonl`: Sample evaluation dataset

## Examples

The `examples/` directory contains comprehensive tutorials and working code samples:

- **[examples/1_basic_cli/](examples/1_basic_cli/)** - CLI usage with math and JSON evaluation examples
- **[examples/2_programmatic/](examples/2_programmatic/)** - Complete Go API usage patterns
- **[examples/3_custom_evaluators/](examples/3_custom_evaluators/)** - Building custom evaluation logic
- **[examples/4_llm_as_judge/](examples/4_llm_as_judge/)** - Advanced LLM-based evaluation patterns

Each example includes:
- Complete working code
- Step-by-step tutorials
- Sample datasets
- Configuration files
- Detailed READMEs

**Quick start with examples:**
```bash
# Try the basic CLI examples
cd examples/1_basic_cli
./run_examples.sh

# Run programmatic examples
cd examples/2_programmatic
go run *.go
```

## Project Structure

```
/gopherevals
├── cmd/
│   └── gopherevals/      # CLI application
├── pkg/
│   ├── client/           # LLM provider clients
│   │   ├── openai/       # OpenAI client
│   │   └── bedrock/      # AWS Bedrock client
│   ├── core/             # Core interfaces and types
│   ├── dataset/          # Dataset loading
│   ├── evaluate/         # Evaluation runner
│   ├── evaluators/       # Built-in evaluators
│   └── tracing/          # OpenTelemetry setup
├── examples/             # Comprehensive examples and tutorials
├── go.mod
└── README.md
```

## Development

### Building from Source

```bash
git clone https://github.com/gopherevals/gopherevals
cd gopherevals
go build -o gopherevals cmd/gopherevals/main.go
```

### Running Tests

```bash
# Run all tests
go test ./...

# Run tests with coverage
go test -cover ./...

# Run tests with race detection
go test -race ./...

# Run tests with verbose output
go test -v ./...
```

### Adding a New Provider

1. Implement the `core.Model` interface
2. Add provider initialization in CLI
3. Update configuration documentation

### Adding a New Evaluator

1. Implement the `core.Evaluator` interface
2. Register in CLI evaluator factory
3. Add documentation and examples

## Configuration Reference

### Model Configuration

```yaml
model:
  provider: openai|bedrock
  name: model-identifier
  config:
    # Provider-specific configuration
```

### Evaluator Configuration

```yaml
evaluators:
  # Rule-based evaluators (no LLM required)
  - name: JSONValidity
  
  - name: ExactMatch
    config:
      ignore_case: true
      trim_space: true
      
  - name: ExecutionTime
    config:
      max_duration: "30s"
      
  - name: Length
    config:
      min_length: 10
      max_length: 1000
      
  - name: RegexMatch
    config:
      pattern: "^[A-Z][a-z]*$"
      
  - name: Contains
    config:
      required: ["important", "keyword"]
      banned: ["inappropriate", "term"]

  # LLM-as-judge evaluators (require judge model)
  - name: Faithfulness
    config:
      judge_model:  # Optional: specific judge model
        provider: openai
        name: gpt-4
        config:
          api_key: ${OPENAI_API_KEY}
          
  - name: AnswerRelevancy
    # Uses default judge model if not specified
    
  - name: Toxicity
    config:
      threshold: 0.9  # Override default threshold
      
  - name: Coherence
    
  - name: Bias
    config:
      threshold: 0.8
```

### Output Configuration

```yaml
output:
  console: true|false     # Print to console
  file: path/to/file.json # Save to file
  format: json|yaml|table  # Output format
```

## Environment Variables

- `OPENAI_API_KEY`: OpenAI API key
- `AWS_REGION`: AWS region for Bedrock
- `AWS_PROFILE`: AWS credentials profile
- Standard AWS SDK environment variables

## License

MIT License - See LICENSE file for details

## Contributing

Contributions are welcome! Please see CONTRIBUTING.md for guidelines.

## Support

- Issues: https://github.com/gopherevals/gopherevals/issues
- Documentation: https://docs.gopherevals.io
- Examples: /examples directory

## Acknowledgments

Inspired by frameworks like Langfuse, DeepEval, OpenAI Evals, and LangGraph. Built with love for the Go community.