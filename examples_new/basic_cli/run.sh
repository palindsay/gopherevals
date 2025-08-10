#!/bin/bash

# Basic CLI usage example runner
echo "🚀 Running basic CLI evaluation example..."

# Check if gopherevals binary exists
if [ ! -f "../../gopherevals" ]; then
    echo "❌ gopherevals binary not found. Please build it first:"
    echo "   cd ../.. && make build"
    exit 1
fi

# Run the evaluation
echo "📊 Evaluating test cases..."
../../gopherevals run -c config.yaml

echo "✅ Basic CLI example completed!"
echo ""
echo "💡 Next steps:"
echo "   - Try modifying simple_dataset.jsonl"
echo "   - Add more evaluators to config.yaml"
echo "   - Check out ../programmatic/ for Go code examples"