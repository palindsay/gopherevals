#!/bin/bash

# Script to test all examples and report build status
echo "🧪 Testing All Examples"
echo "======================"

FAILED_EXAMPLES=()
PASSED_EXAMPLES=()

# Function to test example
test_example() {
    local example_dir="$1"
    local example_name="$2"
    
    if [ -d "$example_dir" ] && [ -f "$example_dir/main.go" ]; then
        echo -n "Testing $example_name... "
        cd "$example_dir"
        
        # Try to tidy modules if go.mod exists
        if [ -f "go.mod" ]; then
            go mod tidy &>/dev/null
        fi
        
        # Build the example
        if go build -o example_binary main.go &>/dev/null; then
            echo "✅ PASS"
            PASSED_EXAMPLES+=("$example_name")
        else
            echo "❌ FAIL"
            FAILED_EXAMPLES+=("$example_name")
        fi
        
        # Clean up
        rm -f example_binary
        cd - &>/dev/null
    else
        echo "⚠️  Skipping $example_name (no main.go)"
    fi
}

# Test traditional examples
echo ""
echo "📁 Traditional API Examples (examples/)"
echo "----------------------------------------"

test_example "examples/2-programmatic" "2-programmatic"
test_example "examples/5-custom-evaluators" "5-custom-evaluators" 
test_example "examples/7-openai-provider" "7-openai-provider"

# Test modern examples
echo ""
echo "📁 Modern GopherEval API Examples (examples_new/)"
echo "-------------------------------------------------"

test_example "examples_new/programmatic" "programmatic"
test_example "examples_new/rag_evaluation" "rag_evaluation"

# Summary
echo ""
echo "📊 Test Summary"
echo "==============="
echo "Passed: ${#PASSED_EXAMPLES[@]}"
echo "Failed: ${#FAILED_EXAMPLES[@]}"

if [ ${#PASSED_EXAMPLES[@]} -gt 0 ]; then
    echo ""
    echo "✅ Passed Examples:"
    for example in "${PASSED_EXAMPLES[@]}"; do
        echo "   - $example"
    done
fi

if [ ${#FAILED_EXAMPLES[@]} -gt 0 ]; then
    echo ""
    echo "❌ Failed Examples:"
    for example in "${FAILED_EXAMPLES[@]}"; do
        echo "   - $example"
    done
    exit 1
fi

echo ""
echo "🎉 All examples build successfully!"