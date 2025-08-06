# GopherEvals Provider Examples

This directory contains example configurations for all supported model providers in GopherEvals. Each configuration demonstrates how to set up and use different LLM providers for evaluation.

## Cloud Providers

### OpenAI
- **File**: `../config.yaml` (main example)
- **Models**: GPT-4, GPT-3.5-turbo, GPT-4-turbo
- **Requirements**: OpenAI API key
- **Environment**: `OPENAI_API_KEY`

### Anthropic Claude
- **File**: `anthropic-config.yaml`
- **Models**: Claude-3 Opus, Sonnet, Haiku
- **Requirements**: Anthropic API key  
- **Environment**: `ANTHROPIC_API_KEY`

### Google Gemini/Vertex AI
- **File**: `gemini-config.yaml`, `vertex-config.yaml`
- **Models**: Gemini Pro, Gemini Pro Vision
- **Requirements**: Google API key or Vertex AI setup
- **Environment**: `GOOGLE_API_KEY`, `GOOGLE_CLOUD_PROJECT`

### Cohere
- **File**: `cohere-config.yaml`
- **Models**: Command, Command Light, Command R
- **Requirements**: Cohere API key
- **Environment**: `COHERE_API_KEY`

### HuggingFace Inference API
- **File**: `huggingface-config.yaml`
- **Models**: Any hosted model (DialoGPT, T5, BART, etc.)
- **Requirements**: HuggingFace API key
- **Environment**: `HUGGINGFACE_API_KEY`

### Amazon Bedrock
- **File**: `../config.yaml` (bedrock provider)
- **Models**: Claude, Llama, Titan models
- **Requirements**: AWS credentials and permissions
- **Environment**: `AWS_REGION`, `AWS_ACCESS_KEY_ID`, `AWS_SECRET_ACCESS_KEY`

## Local Inference Providers

### Ollama
- **File**: `ollama-config.yaml`
- **Models**: Llama 2, Mistral, CodeLlama, Phi, etc.
- **Requirements**: Ollama installed and running
- **Setup**: `ollama pull llama2`
- **URL**: http://localhost:11434

### vLLM Inference Server
- **File**: `vllm-config.yaml`  
- **Models**: Any HuggingFace compatible model
- **Requirements**: vLLM server running
- **URL**: http://localhost:8000
- **Features**: High-throughput inference, GPU acceleration

### LocalAI
- **File**: `localai-config.yaml`
- **Models**: GGUF, GGML, AWQ, GPTQ formats
- **Requirements**: LocalAI server running
- **URL**: http://localhost:8080
- **Features**: Multiple backends, CPU/GPU inference

### LM Studio
- **File**: `lmstudio-config.yaml`
- **Models**: GGUF models via GUI
- **Requirements**: LM Studio running with server enabled
- **URL**: http://localhost:1234
- **Features**: Easy GUI model management

### text-generation-webui
- **File**: `textgenwebui-config.yaml`
- **Models**: Wide variety of model formats
- **Requirements**: text-generation-webui running
- **URL**: http://localhost:5000
- **Features**: Advanced sampling, character chat, instruct mode

## Usage Examples

### Basic Usage
```bash
# Run with OpenAI
./gopherevals run -c config.yaml

# Run with Anthropic
./gopherevals run -c providers/anthropic-config.yaml

# Run with local Ollama
./gopherevals run -c providers/ollama-config.yaml
```

### Environment Variables
```bash
# Set API keys
export OPENAI_API_KEY="your-key-here"
export ANTHROPIC_API_KEY="your-key-here"
export COHERE_API_KEY="your-key-here"

# Run evaluation
./gopherevals run -c providers/anthropic-config.yaml
```

### Local Server Setup

#### Ollama
```bash
# Install and start Ollama
ollama pull llama2
./gopherevals run -c providers/ollama-config.yaml
```

#### vLLM
```bash
# Start vLLM server
python -m vllm.entrypoints.openai.api_server \
  --model meta-llama/Llama-2-7b-chat-hf \
  --port 8000

# Run evaluation  
./gopherevals run -c providers/vllm-config.yaml
```

#### LocalAI
```bash
# Start LocalAI
localai --models-path ./models --address 0.0.0.0:8080

# Run evaluation
./gopherevals run -c providers/localai-config.yaml
```

## Configuration Options

### Common Parameters
All providers support these basic parameters:
- `max_tokens` / `max_new_tokens`: Maximum response length
- `temperature`: Sampling temperature (0.0 - 2.0)
- `top_p`: Nucleus sampling threshold
- `seed`: Random seed for reproducible outputs

### Provider-Specific Features

#### Advanced Sampling (text-generation-webui, Ollama)
- `top_k`: Top-k sampling
- `typical_p`: Typical sampling
- `repetition_penalty`: Repetition penalty
- `mirostat_mode`: Mirostat sampling mode

#### Safety Filtering (Gemini)
- Automatic content filtering
- Safety settings configuration

#### Multi-modal (Gemini Pro Vision)
- Image + text input support
- Vision understanding capabilities

#### RAG Support (Cohere)
- Built-in connector support
- Grounded generation

## Troubleshooting

### Common Issues

1. **API Key Issues**
   - Verify environment variables are set
   - Check API key validity and permissions

2. **Local Server Connection**
   - Ensure servers are running on correct ports
   - Check firewall settings
   - Verify model is loaded

3. **Model Loading**
   - For Ollama: `ollama list` to see available models
   - For LM Studio: Check GUI for loaded model
   - For vLLM: Verify model path and GPU memory

4. **Configuration Errors**
   - Validate YAML syntax
   - Check required vs optional parameters
   - Review provider-specific requirements

### Performance Tips

1. **Local Inference**
   - Use GPU acceleration when available
   - Adjust context length based on available RAM
   - Enable model caching for repeated evaluations

2. **Cloud APIs**
   - Use appropriate rate limiting
   - Consider cost optimization with smaller models
   - Enable caching for repeated prompts

3. **Batch Processing**
   - Process multiple test cases efficiently
   - Use parallel evaluation when supported
   - Monitor token usage and costs