# GopherEvals Examples

This directory contains comprehensive examples demonstrating all features of the GopherEvals framework. Each example includes detailed documentation, setup instructions, and expected outputs.

## 📁 Example Structure

```
examples/
├── README.md                    # This overview
├── 1_basic_cli/                 # Simple CLI usage
├── 2_programmatic/              # Go API usage
├── 3_custom_evaluators/         # Custom evaluator development
├── 4_llm_as_judge/             # LLM-based evaluation
├── 5_advanced_config/          # Complex configuration
├── 6_bedrock_integration/      # AWS Bedrock usage
├── 7_tracing_observability/    # OpenTelemetry integration
├── providers/                  # Provider configuration examples
└── datasets/                   # Sample datasets for examples
```

## 🚀 Quick Start Guide

### Prerequisites

1. **Install Go 1.24+**
   ```bash
   go version  # Should show 1.24 or higher
   ```

2. **Set up API Keys** (for LLM examples)
   ```bash
   export OPENAI_API_KEY="your-openai-api-key"
   # For AWS Bedrock examples:
   export AWS_REGION="us-east-1"
   export AWS_PROFILE="default"  # or configure credentials
   ```

3. **Build GopherEvals**
   ```bash
   cd /path/to/gopherevals
   go build -o gopherevals cmd/gopherevals/main.go
   ```

### Running Examples

Each example directory contains:
- `README.md` - Detailed explanation and instructions
- Configuration files (YAML)
- Sample datasets (JSONL/JSON)
- Go source code (where applicable)
- Expected output samples

Navigate to any example directory and follow its README for specific instructions.

## 📋 Example Categories

### 1. Basic CLI Usage (`1_basic_cli/`)
- Simple evaluation with built-in evaluators
- Configuration file setup
- Console output interpretation

### 2. Programmatic API (`2_programmatic/`)
- Using GopherEvals in Go applications
- Creating datasets programmatically
- Custom evaluation workflows

### 3. Custom Evaluators (`3_custom_evaluators/`)
- Implementing the Evaluator interface
- Rule-based custom logic
- Integration with evaluation pipeline

### 4. LLM-as-Judge (`4_llm_as_judge/`)
- Using LLMs to evaluate outputs
- Custom rubrics and scoring
- Multiple judge models

### 5. Advanced Configuration (`5_advanced_config/`)
- Complex multi-evaluator setups
- Parallel execution configuration
- Output format customization

### 6. Bedrock Integration (`6_bedrock_integration/`)
- AWS Bedrock model usage
- IAM and credential configuration
- Multi-region deployments

### 7. Tracing & Observability (`7_tracing_observability/`)
- OpenTelemetry integration
- Arize OpenInference conventions
- Performance monitoring

### Provider Examples (`providers/`)
- **Cloud Providers**: OpenAI, Anthropic, Google Gemini/Vertex AI, Cohere, HuggingFace, AWS Bedrock
- **Local Inference**: Ollama, vLLM, LocalAI, LM Studio, text-generation-webui
- Configuration examples for all supported providers
- Environment variable setup
- Provider-specific features and requirements

## 🛠️ Development Workflow

### Testing Examples
```bash
# Test all examples build correctly
find examples/ -name "*.go" -execdir go build {} \;

# Run specific example
cd examples/2_programmatic
go run main.go

# Run CLI examples
cd examples/1_basic_cli
../../gopherevals run -c config.yaml -v
```

### Creating New Examples

1. Create a new directory under `examples/`
2. Add a comprehensive `README.md`
3. Include all necessary configuration files
4. Provide sample datasets
5. Document expected outputs
6. Test thoroughly

## 📖 Learning Path

**Beginners**: Start with `1_basic_cli/` → `providers/` → `2_programmatic/`
**Intermediate**: Try `3_custom_evaluators/` → `4_llm_as_judge/`
**Advanced**: Explore `5_advanced_config/` → `6_bedrock_integration/` → `7_tracing_observability/`

### Provider Selection Guide
- **Start with**: OpenAI (easiest setup with API key)
- **Local development**: Ollama (free, runs locally)
- **Enterprise**: AWS Bedrock or Anthropic Claude  
- **Cost-conscious**: LocalAI or LM Studio
- **High performance**: vLLM for GPU-accelerated inference

## 🔗 Additional Resources

- [Main README.md](../README.md) - Complete framework documentation
- [CLAUDE.md](../CLAUDE.md) - Implementation details and architecture
- [Go API Documentation](https://pkg.go.dev/github.com/gopherevals/gopherevals)
- [OpenInference Specification](https://github.com/Arize-ai/openinference)

## 💬 Support

If you encounter issues with any examples:
1. Check the example's README.md for troubleshooting
2. Verify prerequisites are installed correctly
3. Review the main documentation
4. Open an issue with reproduction steps