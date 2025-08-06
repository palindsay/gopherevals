# Example 1: Basic CLI Usage

This example demonstrates the fundamental CLI usage of GopherEvals with built-in evaluators and simple configuration.

## 📋 Overview

Learn how to:
- Create basic YAML configuration files
- Use rule-based evaluators without LLMs
- Run evaluations from the command line
- Interpret evaluation results
- Handle different output formats

## 🎯 Learning Goals

- Understand GopherEvals CLI structure
- Configure basic evaluations
- Use JSON validity, exact match, and length evaluators
- Read and interpret evaluation reports

## 📁 Files in This Example

```
1_basic_cli/
├── README.md              # This documentation
├── config.yaml            # Basic configuration
├── math_eval_config.yaml  # Math problems evaluation
├── json_eval_config.yaml  # JSON generation evaluation
├── run_examples.sh        # Script to run all examples
└── expected_outputs/      # Sample expected outputs
    ├── basic_results.json
    ├── math_results.json
    └── json_results.json
```

## 🚀 Quick Start

### Prerequisites
```bash
# Build GopherEvals (from project root)
go build -o gopherevals cmd/gopherevals/main.go

# Copy binary to examples directory (optional)
cp gopherevals examples/1_basic_cli/
```

### Run Basic Example
```bash
cd examples/1_basic_cli

# Run with verbose output
./gopherevals run -c config.yaml -v

# Or without verbose output
./gopherevals run -c config.yaml
```

## 📖 Step-by-Step Tutorial

### Step 1: Understanding the Configuration

**File: `config.yaml`**
```yaml
# Mock model configuration (no API calls)
model:
  provider: mock
  name: test-model

# Simple dataset
dataset:
  path: ../datasets/math_problems.jsonl
  format: jsonl

# Rule-based evaluators only
evaluators:
  - name: ExactMatch
    config:
      ignore_case: true
      trim_space: true

  - name: Length
    config:
      min_length: 1
      max_length: 20

output:
  console: true
  file: basic_results.json
  format: json

# Disable tracing for simplicity
tracing:
  enabled: false
```

**Key Configuration Elements:**
- **Mock Model**: No API calls needed, uses predefined responses
- **Rule-based Evaluators**: Fast, deterministic evaluation
- **Local Dataset**: Uses provided math problems dataset
- **JSON Output**: Results saved to file and printed to console

### Step 2: Run the Evaluation

```bash
# Run with detailed output
./gopherevals run -c config.yaml -v
```

**Expected Console Output:**
```
Starting evaluation run eval_1704067200
Dataset: math_problems.jsonl (10 test cases)
Model: test-model
Evaluators: 2

Processing test case 1/10: math_1
Processing test case 2/10: math_2
...

=== Evaluation Summary ===
Run ID: eval_1704067200
Duration: 150ms
Test Cases: 10 (Passed: 8, Failed: 2)

Average Scores:
  ExactMatch: 0.80
  Length: 1.00

Results saved to basic_results.json
```

### Step 3: Analyze Results

The evaluation creates a detailed JSON report. Here's what to look for:

**Key Metrics:**
- **Total Test Cases**: Number of examples evaluated
- **Passed/Failed**: How many met all evaluator criteria
- **Average Scores**: Per-evaluator performance (0.0-1.0)
- **Execution Time**: Performance metrics

**Individual Test Results:**
Each test case shows:
- Input prompt and expected output
- Model's actual response
- Score from each evaluator
- Pass/fail status and explanations

## 🧪 Additional Examples

### Mathematics Evaluation

**Command:**
```bash
./gopherevals run -c math_eval_config.yaml -v
```

**Features Demonstrated:**
- Exact string matching with flexibility
- Length constraints for answers
- Handling approximate numerical answers

### JSON Generation Evaluation

**Command:**
```bash
./gopherevals run -c json_eval_config.yaml -v
```

**Features Demonstrated:**
- JSON validity checking
- Content verification with regex patterns
- Structural validation

## 🔍 Understanding Evaluator Behavior

### ExactMatch Evaluator
- **Purpose**: Compares model output with expected answer
- **Options**: 
  - `ignore_case: true` - Case-insensitive matching
  - `trim_space: true` - Ignores leading/trailing whitespace
- **Score**: 1.0 if exact match, 0.0 otherwise

### Length Evaluator
- **Purpose**: Ensures responses are within length bounds
- **Options**:
  - `min_length: 1` - Minimum character count
  - `max_length: 20` - Maximum character count
- **Score**: 1.0 if within bounds, proportional scaling if outside

### JSONValidity Evaluator (in JSON example)
- **Purpose**: Validates proper JSON formatting
- **Score**: 1.0 if valid JSON, 0.0 if invalid
- **Use Case**: API response validation

## 🐛 Troubleshooting

### Common Issues

**Issue**: "Configuration file not found"
```bash
Error: failed to load configuration: open config.yaml: no such file or directory
```
**Solution**: Ensure you're in the correct directory and file exists

**Issue**: "Dataset file not found"
```bash
Error: failed to load dataset: open ../datasets/math_problems.jsonl: no such file or directory
```
**Solution**: Check dataset path is correct relative to config file location

**Issue**: No output file generated
**Solution**: Check write permissions in the output directory

### Validation Commands

```bash
# Verify config file syntax
../gopherevals run -c config.yaml --help

# Check dataset format
head -5 ../datasets/math_problems.jsonl

# Validate JSON output
jq . basic_results.json
```

## 📊 Output File Structure

The generated `basic_results.json` contains:

```json
{
  "id": "eval_1704067200",
  "dataset_name": "math_problems.jsonl",
  "model_name": "test-model",
  "start_time": "2024-01-01T00:00:00Z",
  "end_time": "2024-01-01T00:00:01Z",
  "results": [
    {
      "test_case_id": "math_1",
      "input": "What is 15 + 27?",
      "output": "42",
      "expected_output": "42",
      "evaluator_scores": {
        "ExactMatch": {
          "score": 1.0,
          "passed": true,
          "explanation": "Exact match found"
        },
        "Length": {
          "score": 1.0,
          "passed": true,
          "explanation": "Length: 2 (expected: 1-20)"
        }
      },
      "metadata": {
        "execution_time": "5ms"
      },
      "execution_time": "5ms"
    }
  ],
  "summary": {
    "total_test_cases": 10,
    "passed_test_cases": 8,
    "failed_test_cases": 2,
    "average_scores": {
      "ExactMatch": 0.8,
      "Length": 1.0
    },
    "total_execution_time": "150ms"
  }
}
```

## 🎓 Next Steps

After mastering basic CLI usage:

1. **Example 2**: Learn programmatic API usage
2. **Example 3**: Create custom evaluators
3. **Example 4**: Use LLM-as-judge evaluation
4. Try modifying configuration files to experiment with different settings

## 💡 Tips and Best Practices

1. **Start Simple**: Begin with rule-based evaluators before using LLM-based ones
2. **Use Verbose Mode**: The `-v` flag provides helpful debugging information
3. **Validate Configuration**: Always test with a small dataset first
4. **Check File Paths**: Ensure dataset and output paths are correct
5. **Review Results**: Examine both summary and individual test case results