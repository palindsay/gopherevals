# CLAUDE.md

# LLM Prompt: Generate the "GopherEvals" GoLang LLM/Agent Evaluation Framework

## 1. Overview & Vision

You are an expert GoLang software architect. Your task is to generate the complete source code for a world-class, production-ready LLM/Agent evaluation framework called **"GopherEvals"**. This framework must be idiomatic, easy for Go developers to use, and highly extensible.

The primary goal of GopherEvals is to provide a robust toolkit for evaluating the quality and performance of Large Language Models and the multi-step agentic systems built with them. The design should be inspired by the best features of frameworks like Langfuse, DeepEval, OpenAI Evals, and LangGraph, but implemented with the simplicity and performance that Go developers expect.

A core, non-negotiable feature is deep integration with **OpenTelemetry** for observability, strictly following the **Arize OpenInference** semantic conventions for traces.

## 2. Core Features

### 2.1. Evaluators

-   **Built-in Metrics:** Provide a standard library of common, battle-tested evaluators. These should be implemented as simple Go functions.
    -   `evaluators.Faithfulness()`: Measures if the model's response is factually consistent with a provided context.
    -   `evaluators.AnswerRelevancy()`: Measures how relevant the response is to the initial prompt.
    -   `evaluators.Toxicity()`: Detects toxic content in the output.
    -   `evaluators.JSONValidity()`: Checks if the output is a valid JSON object.
    -   `evaluators.ExecutionTime()`: Measures the duration of a model call or agent run.
-   **Custom Evaluators:** Users must be able to define their own evaluators easily by implementing a simple Go `Evaluator` interface. An evaluator takes an input, output, and context, and returns a score and metadata.
-   **LLM-as-Judge:** Implement a special type of evaluator that uses another LLM (a "judge" model) to score an output based on a rubric. This should be a highly configurable and reusable component.

### 2.2. Evaluation Datasets

-   The framework must be able to load evaluation datasets from common formats, primarily JSONL.
-   Each line in the JSONL file represents a test case, containing at least an `input` field and an optional `expected_output` field.
-   Provide a simple `Dataset` struct and a `LoadDataset(path string)` function.

### 2.3. Runners

-   **`evaluate.Run()` function:** This is the main entry point for running an evaluation. It should orchestrate the process:
    1.  Iterate through each test case in the dataset.
    2.  Execute the target model or agent for the test case's input.
    3.  Apply one or more evaluators to the result.
    4.  Collect and aggregate the results.
    5.  Export the results to the console and/or a file.
-   **CLI Tool:** Create a `gopherevals` CLI tool.
    -   `gopherevals run -c config.yaml`: This command executes an evaluation based on a configuration file.
    -   The `config.yaml` should specify the model, dataset path, evaluators to use, and output options.

## 3. Architecture & Design

### 3.1. Model Abstraction

-   Define a core `Model` interface to abstract away the specifics of different LLM providers.
    ```go
    type Model interface {
        // Generate takes a context and a prompt, and returns the model's response.
        Generate(ctx context.Context, prompt string) (string, error)
    }
    ```
-   This abstraction is critical for supporting multiple backends.

### 3.2. Provider Support

-   **OpenAI-Compatible Client:**
    -   Implement a `openai.Client` that conforms to the `Model` interface.
    -   It should be configurable with a base URL, API key, and model name, allowing it to work with any OpenAI-compatible API.
-   **Amazon Bedrock Client:**
    -   Implement a `bedrock.Client` that conforms to the `Model` interface.
    -   Use the **AWS Go SDK v2**.
    -   It should specifically use the `bedrockruntime.Converse` API for interactions.
    -   Configuration should include AWS region, model ID, and credentials.

### 3.3. OpenTelemetry & OpenInference Integration

This is the most critical part of the design. Every operation must generate compliant OpenTelemetry traces.

-   **Setup:** Provide a simple `tracing.InitTracer(serviceName, endpoint)` function that configures a global tracer provider.
-   **Trace Spans:**
    -   The `evaluate.Run()` function should create a root span named `evaluation.run`.
    -   Each iteration over a dataset item should create a child span, `evaluation.test_case`.
    -   Every call to a `Model.Generate` method must create a span named `llm.call`.
    -   Every execution of an evaluator must create a span named `evaluator.run`.
-   **OpenInference Attributes:** The spans MUST be decorated with attributes following the [Arize OpenInference Specification](https://github.com/Arize-ai/openinference).
    -   **For `llm.call` spans:**
        -   `llm.model_name`: (e.g., "gpt-4", "claude-3-sonnet-20240229-v1:0")
        -   `llm.input_messages`: The prompt/messages sent to the model (as a JSON string).
        -   `llm.output_messages`: The response from the model (as a JSON string).
        -   `llm.usage.prompt_tokens`
        -   `llm.usage.completion_tokens`
    -   **For `evaluator.run` spans:**
        -   `evaluation.metric.name`: (e.g., "Faithfulness", "AnswerRelevancy")
        -   `evaluation.metric.value`: The score (e.g., 0.95)
        -   `evaluation.metric.explanation`: Any qualitative feedback from the evaluator.

## 4. Developer Experience

-   **Project Structure:** Use a standard, clean Go project layout.
    ```
    /gopherevals
     /cmd
        /gopherevals       # CLI main package
     /pkg
        /client          # LLM clients (openai, bedrock)
        /dataset         # Dataset loading logic
        /evaluate        # Core evaluation runner
        /evaluators      # Built-in and custom evaluator logic
        /tracing         # OpenTelemetry setup
     go.mod
     README.md
     examples/
         simple_eval/main.go
         config.yaml
    ```
-   **Documentation:** Generate a `README.md` with clear instructions and examples for:
    1.  Installation and setup.
    2.  Running an evaluation from the CLI.
    3.  Running an evaluation programmatically in Go.
    4.  Creating and using a custom evaluator.
    5.  Configuring OpenTelemetry to export traces to a backend like Jaeger or Arize.
-   **Error Handling:** Use idiomatic Go error handling. Errors should be descriptive and provide context.

## 5. Implementation Plan

1.  Define all core interfaces (`Model`, `Evaluator`).
2.  Implement the `dataset` package.
3.  Implement the `openai` and `bedrock` client packages.
4.  Implement the `tracing` package with the OpenInference conventions.
5.  Implement the built-in evaluators.
6.  Build the `evaluate.Run()` function, ensuring it is fully instrumented with tracing.
7.  Build the `gopherevals` CLI tool.
8.  Write comprehensive examples and the `README.md` file.
9.  Add complete unit tests for all packages, mocking external dependencies where necessary.

Please generate the complete, production-quality GoLang code for the "GopherEvals" framework as described above.

## Common Commands

### Build
```bash
# Build CLI binary
go build -o gopherevals cmd/gopherevals/main.go

# Build with version info
go build -ldflags "-X main.version=$(git describe --tags --always)" -o gopherevals cmd/gopherevals/main.go
```

### Test
```bash
# Run all tests
go test ./...

# Run tests with coverage
go test -cover ./...

# Run specific package tests
go test ./pkg/evaluators
```

### Lint
```bash
# Format code
go fmt ./...

# Run linter (requires golangci-lint)
golangci-lint run

# Check for unused dependencies
go mod tidy
```

### Usage
```bash
# Run evaluation with config file
./gopherevals run -c examples/config.yaml

# Run with verbose output
./gopherevals run -c config.yaml -v

# Show version
./gopherevals --version
```

## Project Status: COMPLETED ✅

The GopherEvals framework has been fully implemented with production-ready code quality.

### Architecture Summary

**Core Package (`pkg/core/`):**
- `Model` interface for LLM abstraction
- `Evaluator` interface for evaluation logic
- Data structures: `Dataset`, `TestCase`, `EvaluationResult`, `EvaluationRun`
- Configuration types for models, evaluators, tracing

**LLM Clients:**
- `pkg/client/openai/`: OpenAI-compatible API client with retry logic
- `pkg/client/bedrock/`: AWS Bedrock client using Converse API

**Evaluators (`pkg/evaluators/`):**
- Rule-based: JSONValidity, ExactMatch, ExecutionTime, RegexMatch, Contains, Length
- LLM-as-judge: Faithfulness, AnswerRelevancy, Toxicity, Coherence, Bias
- Custom evaluator support via interface

**Evaluation Engine (`pkg/evaluate/`):**
- Sequential and parallel test execution
- Timeout handling and error recovery
- Result aggregation and summary statistics
- Configurable output formats (JSON, console)

**Dataset Management (`pkg/dataset/`):**
- JSONL and JSON format support
- Automatic ID generation for test cases
- Flexible metadata handling

**Observability (`pkg/tracing/`):**
- OpenTelemetry integration
- Arize OpenInference semantic conventions
- Comprehensive span hierarchy and attributes
- Multiple exporter support (OTLP gRPC/HTTP)

**CLI Tool (`cmd/gopherevals/`):**
- YAML configuration support
- Verbose logging and error handling
- Version information and help system

### Code Quality Metrics
- **Test Coverage**: 83.6% (openai), 59.0% (bedrock), 96.8% (evaluators), 68.9% (evaluate), 67.7% (dataset), 60.0% (tracing)
- **Total Implementation**: ~2,500 lines of production Go code
- **Dependencies**: Latest OpenTelemetry v1.37.0, AWS SDK v2, Go 1.24.5
- **Code Quality**: Passes golangci-lint and staticcheck analysis
- **Testing**: Comprehensive unit tests with mocks for external dependencies

### Implementation Completeness
✅ All core interfaces implemented  
✅ Multiple LLM providers (OpenAI, AWS Bedrock)  
✅ 11 built-in evaluators (6 rule-based + 5 LLM-judge)  
✅ Custom evaluator support  
✅ Dataset loading (JSONL/JSON)  
✅ CLI tool with YAML config  
✅ OpenTelemetry tracing  
✅ Parallel execution support  
✅ Comprehensive documentation  
✅ Production-ready error handling  
✅ Extensive test coverage
