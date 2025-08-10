#!/bin/bash

# GopherEvals Examples Test Runner
# This script validates and tests all examples in the framework

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(dirname "$SCRIPT_DIR")"
GOPHEREVALS_BIN="$PROJECT_ROOT/gopherevals"

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

echo -e "${BLUE}🚀 GopherEvals Examples Test Runner${NC}"
echo "===================================="
echo

# Check prerequisites
echo -e "${YELLOW}📋 Checking prerequisites...${NC}"

# Check if gopherevals binary exists
if [ ! -f "$GOPHEREVALS_BIN" ]; then
    echo -e "${RED}❌ gopherevals binary not found at $GOPHEREVALS_BIN${NC}"
    echo "Please run 'make build' from project root first."
    exit 1
fi

# Check for required environment variables
check_env_var() {
    if [ -z "${!1}" ]; then
        echo -e "${RED}❌ Environment variable $1 is not set${NC}"
        return 1
    else
        echo -e "${GREEN}✅ $1 is set${NC}"
        return 0
    fi
}

# Track missing env vars
missing_vars=0

echo "Checking environment variables:"
if ! check_env_var "OPENAI_API_KEY"; then ((missing_vars++)); fi

# Optional but recommended
if [ -z "$AWS_REGION" ]; then
    echo -e "${YELLOW}⚠️  AWS_REGION not set (needed for Bedrock examples)${NC}"
fi

if [ -z "$ANTHROPIC_API_KEY" ]; then
    echo -e "${YELLOW}⚠️  ANTHROPIC_API_KEY not set (needed for Anthropic examples)${NC}"
fi

if [ $missing_vars -gt 0 ]; then
    echo -e "${RED}❌ $missing_vars required environment variable(s) missing${NC}"
    echo "Please set the required environment variables and try again."
    exit 1
fi

echo

# Function to run example and capture result
run_example() {
    local example_name="$1"
    local example_dir="$2"
    local command="$3"
    
    echo -e "${BLUE}📊 Testing: $example_name${NC}"
    
    if [ ! -d "$example_dir" ]; then
        echo -e "${RED}❌ Directory $example_dir not found${NC}"
        return 1
    fi
    
    cd "$example_dir"
    
    # Run the command with timeout
    if timeout 120 bash -c "$command" >/dev/null 2>&1; then
        echo -e "${GREEN}✅ $example_name - PASSED${NC}"
        return 0
    else
        echo -e "${RED}❌ $example_name - FAILED${NC}"
        return 1
    fi
}

# Function to validate configuration
validate_config() {
    local config_file="$1"
    local example_name="$2"
    
    echo -e "${BLUE}🔍 Validating: $example_name${NC}"
    
    if [ ! -f "$config_file" ]; then
        echo -e "${RED}❌ Configuration file $config_file not found${NC}"
        return 1
    fi
    
    # Basic YAML validation (check if it's parseable)
    if command -v python3 >/dev/null 2>&1; then
        if python3 -c "import yaml; yaml.safe_load(open('$config_file'))" >/dev/null 2>&1; then
            echo -e "${GREEN}✅ $example_name - Valid YAML${NC}"
            return 0
        else
            echo -e "${RED}❌ $example_name - Invalid YAML${NC}"
            return 1
        fi
    else
        echo -e "${YELLOW}⚠️  Python3 not available, skipping YAML validation${NC}"
        return 0
    fi
}

# Test counters
passed=0
failed=0
total=0

# 1. Basic CLI Examples
echo -e "${YELLOW}🧪 Testing Basic CLI Examples${NC}"
cd "$SCRIPT_DIR/1-basic-cli"
if timeout 60 "$GOPHEREVALS_BIN" run -c config.yaml --dry-run >/dev/null 2>&1; then
    echo -e "${GREEN}✅ Basic CLI - Configuration Valid${NC}"
    ((passed++))
else
    echo -e "${RED}❌ Basic CLI - Configuration Invalid${NC}"
    ((failed++))
fi
((total++))

# 2. Programmatic Examples
echo -e "${YELLOW}🧪 Testing Programmatic Examples${NC}"
cd "$SCRIPT_DIR/2-programmatic"
if [ -f "go.mod" ]; then
    if timeout 30 go build -o /dev/null >/dev/null 2>&1; then
        echo -e "${GREEN}✅ Programmatic - Builds Successfully${NC}"
        ((passed++))
    else
        echo -e "${RED}❌ Programmatic - Build Failed${NC}"
        ((failed++))
    fi
else
    echo -e "${RED}❌ Programmatic - go.mod missing${NC}"
    ((failed++))
fi
((total++))

# 3. Configuration Validation
echo -e "${YELLOW}🧪 Testing Configuration Files${NC}"
config_examples=(
    "3-configuration/minimal-config.yaml:Minimal Config"
    "3-configuration/complete-config.yaml:Complete Config" 
    "3-configuration/production-config.yaml:Production Config"
)

for config_example in "${config_examples[@]}"; do
    IFS=':' read -r config_path config_name <<< "$config_example"
    cd "$SCRIPT_DIR"
    if validate_config "$config_path" "$config_name"; then
        ((passed++))
    else
        ((failed++))
    fi
    ((total++))
done

# 4. Custom Evaluators
echo -e "${YELLOW}🧪 Testing Custom Evaluators${NC}"
cd "$SCRIPT_DIR/5-custom-evaluators"
if [ -f "go.mod" ]; then
    if timeout 30 go build -o /dev/null >/dev/null 2>&1; then
        echo -e "${GREEN}✅ Custom Evaluators - Builds Successfully${NC}"
        ((passed++))
    else
        echo -e "${RED}❌ Custom Evaluators - Build Failed${NC}"
        ((failed++))
    fi
else
    echo -e "${RED}❌ Custom Evaluators - go.mod missing${NC}"
    ((failed++))
fi
((total++))

# 5. Provider Configuration Validation
echo -e "${YELLOW}🧪 Testing Provider Configurations${NC}"
provider_configs=(
    "7-openai-provider/basic-openai.yaml:OpenAI Basic"
    "8-bedrock-provider/claude-config.yaml:Bedrock Claude"
)

for provider_config in "${provider_configs[@]}"; do
    IFS=':' read -r config_path config_name <<< "$provider_config"
    cd "$SCRIPT_DIR"
    if validate_config "$config_path" "$config_name"; then
        ((passed++))
    else
        ((failed++))
    fi
    ((total++))
done

# 6. Dataset Format Validation
echo -e "${YELLOW}🧪 Testing Dataset Formats${NC}"
cd "$SCRIPT_DIR"

# Check shared data files
datasets=(
    "shared-data/general-qa.jsonl:General QA JSONL"
    "shared-data/conversation.jsonl:Conversation JSONL"
    "1-basic-cli/simple-dataset.jsonl:Simple Dataset JSONL"
)

for dataset in "${datasets[@]}"; do
    IFS=':' read -r dataset_path dataset_name <<< "$dataset"
    
    if [ -f "$dataset_path" ]; then
        # Basic JSONL validation - check if each line is valid JSON
        if command -v jq >/dev/null 2>&1; then
            if while IFS= read -r line; do echo "$line" | jq . >/dev/null 2>&1 || exit 1; done < "$dataset_path" >/dev/null 2>&1; then
                echo -e "${GREEN}✅ $dataset_name - Valid JSONL${NC}"
                ((passed++))
            else
                echo -e "${RED}❌ $dataset_name - Invalid JSONL${NC}"
                ((failed++))
            fi
        else
            echo -e "${YELLOW}⚠️  jq not available, skipping JSONL validation for $dataset_name${NC}"
            ((passed++))
        fi
    else
        echo -e "${RED}❌ $dataset_name - File not found${NC}"
        ((failed++))
    fi
    ((total++))
done

# 7. Example Documentation Check
echo -e "${YELLOW}🧪 Checking Documentation${NC}"
cd "$SCRIPT_DIR"

required_readmes=(
    "README.md:Main Examples README"
    "1-basic-cli/README.md:Basic CLI README"
    "2-programmatic/README.md:Programmatic README"
    "5-custom-evaluators/README.md:Custom Evaluators README"
    "7-openai-provider/README.md:OpenAI Provider README"
)

for readme in "${required_readmes[@]}"; do
    IFS=':' read -r readme_path readme_name <<< "$readme"
    
    if [ -f "$readme_path" ] && [ -s "$readme_path" ]; then
        echo -e "${GREEN}✅ $readme_name - Present${NC}"
        ((passed++))
    else
        echo -e "${RED}❌ $readme_name - Missing or Empty${NC}"
        ((failed++))
    fi
    ((total++))
done

# Summary
echo
echo -e "${BLUE}📊 Test Summary${NC}"
echo "==============="
echo -e "Total tests: $total"
echo -e "${GREEN}Passed: $passed${NC}"
echo -e "${RED}Failed: $failed${NC}"
echo

if [ $failed -eq 0 ]; then
    echo -e "${GREEN}🎉 All examples are ready!${NC}"
    echo "You can now:"
    echo "  • Run basic CLI example: cd 1-basic-cli && ../../gopherevals run -c config.yaml"
    echo "  • Try programmatic API: cd 2-programmatic && go run main.go"
    echo "  • Explore custom evaluators: cd 5-custom-evaluators && go run *.go"
    exit 0
else
    echo -e "${RED}❌ Some examples have issues that need to be fixed.${NC}"
    exit 1
fi