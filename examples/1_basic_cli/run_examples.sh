#!/bin/bash

# GopherEvals Basic CLI Examples Runner
# This script runs all basic CLI examples with proper error handling

set -e  # Exit on any error

echo "🚀 GopherEvals Basic CLI Examples"
echo "================================="

# Check if gopherevals binary exists
if [ ! -f "../../gopherevals" ]; then
    echo "📦 Building GopherEvals..."
    cd ../..
    go build -o gopherevals cmd/gopherevals/main.go
    cd examples/1_basic_cli
fi

GOPHEREVALS="../../gopherevals"

# Function to run example with error handling
run_example() {
    local config_file=$1
    local description=$2
    local output_file=$3
    
    echo ""
    echo "🧪 Running: $description"
    echo "   Config: $config_file"
    echo "   Output: $output_file"
    echo "---"
    
    if $GOPHEREVALS run -c "$config_file" -v; then
        echo "✅ Success: $description completed"
        if [ -f "$output_file" ]; then
            echo "📄 Results saved to: $output_file"
            echo "📊 Summary:"
            jq -r '.summary | "   Test Cases: \(.total_test_cases) | Passed: \(.passed_test_cases) | Failed: \(.failed_test_cases)"' "$output_file" 2>/dev/null || echo "   (Could not parse summary)"
        fi
    else
        echo "❌ Failed: $description"
        exit 1
    fi
}

# Run all examples
echo "Starting basic CLI examples..."

run_example "config.yaml" "Basic Math Evaluation" "basic_results.json"

run_example "json_eval_config.yaml" "JSON Generation Evaluation" "json_results.json"

echo ""
echo "🎉 All examples completed successfully!"
echo ""
echo "📋 Next Steps:"
echo "   1. Review the generated JSON result files"
echo "   2. Try modifying configuration files"
echo "   3. Experiment with different datasets"
echo "   4. Move to Example 2: Programmatic API usage"
echo ""
echo "💡 Tip: Use 'jq' to pretty-print JSON results:"
echo "   jq . basic_results.json"