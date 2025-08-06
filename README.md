# GopherEvals

A production-ready GoLang framework for evaluating Large Language Models (LLMs) and agent systems. GopherEvals provides robust tools for measuring quality, performance, and reliability of AI systems with deep OpenTelemetry integration following Arize OpenInference conventions.

## Features

- **Comprehensive LLM Provider Support**
  - **Cloud Providers**: OpenAI, Anthropic Claude, Google Gemini/Vertex AI, Cohere, HuggingFace Inference API, AWS Bedrock
  - **Local Inference**: Ollama, vLLM, LocalAI, LM Studio, text-generation-webui  
  - **OpenAI-compatible APIs** and extensible interface for custom providers
  - **Unified configuration** through factory pattern with environment variable support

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

## Building from Source

### Prerequisites

- Go 1.21 or higher
- Git
- Make (optional but recommended)

### Quick Start

```bash
# Clone the repository
git clone https://github.com/gopherevals/gopherevals
cd gopherevals

# Build using Make (recommended)
make all         # Clean, test, lint, and build
make build       # Build the binary only
make test        # Run all tests
make coverage    # Generate test coverage report

# Or build directly with Go
go build -o gopherevals cmd/gopherevals/main.go
```

### Build Targets

The project includes a comprehensive Makefile with the following targets:

| Target | Description |
|--------|-------------|
| `make all` | Complete build pipeline (clean, deps, lint, test, build) |
| `make build` | Build the main binary |
| `make build-all` | Build for all platforms (Linux, macOS, Windows) |
| `make test` | Run all tests |
| `make coverage` | Generate test coverage report |
| `make lint` | Run golangci-lint |
| `make fmt` | Format code with gofmt |
| `make examples` | Build all example programs |
| `make run-example-1` | Run basic CLI example |
| `make ci` | Run CI pipeline (deps, format check, lint, vet, test, coverage, build) |
| `make docker-build` | Build Docker image |
| `make clean` | Clean build artifacts |

### Building Examples

```bash
# Build all examples
make examples

# Or use the dedicated script
./scripts/build-examples.sh

# Build and run specific example
./scripts/build-examples.sh --run --example 1_basic_cli

# Build and run all examples
./scripts/build-examples.sh --run
```

### Running Tests

```bash
# Run all tests with race detection
make test

# Run with coverage
make coverage

# Run benchmarks
make benchmark

# Run short tests only
make test-short

# Run integration tests
make test-integration
```

### Cross-Platform Builds

```bash
# Build for Linux
make build-linux

# Build for macOS (Intel and Apple Silicon)
make build-darwin

# Build for Windows
make build-windows

# Build for all platforms
make build-all
```

### Development Workflow

```bash
# Install dependencies
make deps

# Format code
make fmt

# Run linter
make lint

# Run security scan
make security

# Check for outdated dependencies
make deps-check

# Run development server with hot reload (requires air)
make dev
```

### CI/CD Integration

```bash
# Run full CI pipeline
make ci

# Create release artifacts
make cd-release
```

### Docker Support

```bash
# Build Docker image
make docker-build

# Run in Docker
make docker-run
```

## Supported Providers

GopherEvals supports a comprehensive range of LLM providers through a unified configuration interface:

### Cloud Providers

| Provider | Configuration | Models |
|----------|---------------|---------|
| **OpenAI** | `provider: openai` | gpt-4, gpt-4-turbo, gpt-3.5-turbo |
| **Anthropic** | `provider: anthropic` | claude-3-opus, claude-3-sonnet, claude-3-haiku |
| **Google Gemini** | `provider: gemini` | gemini-pro, gemini-pro-vision |
| **Vertex AI** | `provider: vertex` | gemini-pro (with project authentication) |
| **Cohere** | `provider: cohere` | command, command-light |
| **HuggingFace** | `provider: huggingface` | Any Inference API model |
| **AWS Bedrock** | `provider: bedrock` | Claude, Titan, Jurassic models |

### Local Inference Providers

| Provider | Configuration | Description |
|----------|---------------|-------------|
| **Ollama** | `provider: ollama` | Local models (llama2, mistral, etc.) |
| **vLLM** | `provider: vllm` | High-performance inference server |
| **LocalAI** | `provider: localai` | OpenAI-compatible local inference |
| **LM Studio** | `provider: lmstudio` | Local model hosting |
| **text-generation-webui** | `provider: textgenwebui` | Web UI for local models |

### Configuration Examples

#### OpenAI Configuration
```yaml
model:
  provider: openai
  config:
    api_key: ${OPENAI_API_KEY}
    model: gpt-4
    base_url: https://api.openai.com/v1  # Optional
```

#### Anthropic Claude Configuration  
```yaml
model:
  provider: anthropic
  config:
    api_key: ${ANTHROPIC_API_KEY}
    model: claude-3-sonnet-20240229
    max_tokens: 1000
```

#### Ollama Local Configuration
```yaml
model:
  provider: ollama
  config:
    base_url: http://localhost:11434
    model: llama2  # Make sure model is pulled
    temperature: 0.7
```

#### AWS Bedrock Configuration
```yaml
model:
  provider: bedrock
  config:
    region: us-east-1
    model: anthropic.claude-3-sonnet-20240229-v1:0
    # Uses default AWS credentials or specify:
    # access_key_id: ${AWS_ACCESS_KEY_ID}
    # secret_access_key: ${AWS_SECRET_ACCESS_KEY}
```

See `examples/providers/` for complete configuration examples for all providers.

## Provider Setup Guide

### Getting Started with Cloud Providers

#### 1. OpenAI (Recommended for beginners)
```bash
# Set your API key
export OPENAI_API_KEY="sk-your-key-here"

# Use in config
model:
  provider: openai
  config:
    api_key: ${OPENAI_API_KEY}
    model: gpt-4
```

#### 2. Anthropic Claude
```bash
# Get API key from https://console.anthropic.com/
export ANTHROPIC_API_KEY="your-key-here"

# Use in config
model:
  provider: anthropic
  config:
    api_key: ${ANTHROPIC_API_KEY}
    model: claude-3-sonnet-20240229
```

### Setting Up Local Inference

#### 1. Ollama (Recommended for local development)
```bash
# Install Ollama
curl -fsSL https://ollama.ai/install.sh | sh

# Pull a model
ollama pull llama2

# Use in config
model:
  provider: ollama
  config:
    base_url: http://localhost:11434
    model: llama2
```

#### 2. LocalAI (Docker)
```bash
# Start LocalAI with Docker
docker run -p 8080:8080 --name localai -ti localai/localai:latest

# Use in config
model:
  provider: localai
  config:
    base_url: http://localhost:8080
    model: your-model-name
```

### Environment Variables Reference

Set these environment variables before running evaluations:

```bash
# Cloud Provider API Keys
export OPENAI_API_KEY="your-openai-key"
export ANTHROPIC_API_KEY="your-anthropic-key"
export GOOGLE_API_KEY="your-google-key"
export COHERE_API_KEY="your-cohere-key"
export HUGGINGFACE_API_KEY="your-hf-key"

# AWS Credentials (for Bedrock)
export AWS_REGION="us-east-1"
export AWS_ACCESS_KEY_ID="your-access-key"
export AWS_SECRET_ACCESS_KEY="your-secret-key"

# Google Cloud (for Vertex AI)
export GOOGLE_CLOUD_PROJECT="your-project-id"
export GOOGLE_APPLICATION_CREDENTIALS="path/to/service-account.json"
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