#!/bin/bash

# Basic CLI Usage Example
# This script demonstrates how to run GopherEvals with different configurations

set -e

echo "🚀 GopherEvals Basic CLI Example"
echo "================================="

# Check if gopherevals binary exists
if [ ! -f "../../gopherevals" ]; then
    echo "❌ gopherevals binary not found. Please run 'make build' from project root."
    exit 1
fi

# Check for API key
if [ -z "$OPENAI_API_KEY" ]; then
    echo "❌ OPENAI_API_KEY environment variable not set"
    echo "Please export OPENAI_API_KEY=\"your-key-here\""
    exit 1
fi

echo "✅ Prerequisites met"
echo

# Run basic evaluation
echo "📊 Running basic evaluation..."
../../gopherevals run -c config.yaml

echo
echo "✨ Example completed! Check results.json for detailed output."
echo
echo "🔍 Try these variations:"
echo "  ../../gopherevals run -c config.yaml -v    # Verbose output"
echo "  ../../gopherevals run -c config.yaml --help  # Show all options"