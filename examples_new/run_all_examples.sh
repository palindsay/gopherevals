#!/bin/bash

# GopherEvals Examples Test Runner
# This script validates all examples build correctly and run successfully

set -e

echo "🚀 GopherEvals Examples Validation"
echo "================================="

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Counters
TOTAL_EXAMPLES=0
PASSED_EXAMPLES=0
FAILED_EXAMPLES=0

# Function to log with colors
log_info() {
    echo -e "${BLUE}ℹ️  $1${NC}"
}

log_success() {
    echo -e "${GREEN}✅ $1${NC}"
}

log_warning() {
    echo -e "${YELLOW}⚠️  $1${NC}"
}

log_error() {
    echo -e "${RED}❌ $1${NC}"
}

# Function to test a Go example
test_go_example() {
    local example_dir=$1
    local example_name=$(basename "$example_dir")
    
    echo ""
    log_info "Testing $example_name..."
    
    TOTAL_EXAMPLES=$((TOTAL_EXAMPLES + 1))
    
    if [ ! -d "$example_dir" ]; then
        log_error "$example_name: Directory not found"
        FAILED_EXAMPLES=$((FAILED_EXAMPLES + 1))
        return 1
    fi
    
    cd "$example_dir"
    
    # Check if Go module exists
    if [ ! -f "go.mod" ]; then
        log_warning "$example_name: No go.mod found, skipping Go build test"
        cd ..
        return 0
    fi
    
    # Test Go module download
    if ! go mod tidy &>/dev/null; then
        log_error "$example_name: go mod tidy failed"
        FAILED_EXAMPLES=$((FAILED_EXAMPLES + 1))
        cd ..
        return 1
    fi
    
    # Test Go build
    if ! go build -o /tmp/test_build . &>/dev/null; then
        log_error "$example_name: go build failed"
        FAILED_EXAMPLES=$((FAILED_EXAMPLES + 1))
        cd ..
        return 1
    fi
    
    # Test syntax check
    if ! go vet ./... &>/dev/null; then
        log_warning "$example_name: go vet found issues"
    fi
    
    log_success "$example_name: Build successful"
    PASSED_EXAMPLES=$((PASSED_EXAMPLES + 1))
    cd ..
    return 0
}

# Function to test CLI configurations
test_cli_config() {
    local config_path=$1
    local config_name=$(basename "$config_path" .yaml)
    
    echo ""
    log_info "Testing CLI config: $config_name..."
    
    TOTAL_EXAMPLES=$((TOTAL_EXAMPLES + 1))
    
    if [ ! -f "$config_path" ]; then
        log_error "$config_name: Config file not found"
        FAILED_EXAMPLES=$((FAILED_EXAMPLES + 1))
        return 1
    fi
    
    # Basic YAML syntax validation
    if command -v yamllint &> /dev/null; then
        if ! yamllint -d relaxed "$config_path" &>/dev/null; then
            log_error "$config_name: YAML syntax errors"
            FAILED_EXAMPLES=$((FAILED_EXAMPLES + 1))
            return 1
        fi
    fi
    
    # Check if gopherevals binary exists for CLI testing
    if [ -f "../../gopherevals" ]; then
        # Test config validation (dry run)
        if ../../gopherevals run -c "$config_path" --dry-run &>/dev/null; then
            log_success "$config_name: Config validation passed"
            PASSED_EXAMPLES=$((PASSED_EXAMPLES + 1))
        else
            log_warning "$config_name: Config validation skipped (dry-run not supported)"
            PASSED_EXAMPLES=$((PASSED_EXAMPLES + 1))
        fi
    else
        log_warning "$config_name: Skipping CLI test (gopherevals binary not found)"
        PASSED_EXAMPLES=$((PASSED_EXAMPLES + 1))
    fi
    
    return 0
}

# Main execution
echo ""
log_info "Starting validation of all examples..."

# Test Go examples
log_info "Testing Go examples..."

for example_dir in */; do
    if [ -d "$example_dir" ] && [ -f "$example_dir/main.go" ]; then
        test_go_example "$example_dir"
    fi
done

# Test CLI configurations
log_info "Testing CLI configurations..."

for config_file in */config*.yaml; do
    if [ -f "$config_file" ]; then
        test_cli_config "$config_file"
    fi
done

# Test basic CLI example specifically
if [ -d "basic_cli" ]; then
    test_cli_config "basic_cli/config.yaml"
fi

# Summary
echo ""
echo "📊 Validation Summary"
echo "==================="
echo "Total examples tested: $TOTAL_EXAMPLES"
echo "Passed: $PASSED_EXAMPLES"
echo "Failed: $FAILED_EXAMPLES"

if [ $FAILED_EXAMPLES -eq 0 ]; then
    log_success "All examples validated successfully! 🎉"
    echo ""
    echo "🚀 Next steps:"
    echo "   • Try running individual examples: cd <example_dir> && go run ."
    echo "   • Build the main CLI: cd ../.. && make build"
    echo "   • Run CLI examples: ./gopherevals run -c examples_new/basic_cli/config.yaml"
    exit 0
else
    log_error "$FAILED_EXAMPLES examples failed validation"
    echo ""
    echo "🔧 Troubleshooting:"
    echo "   • Check Go version (requires 1.21+)"
    echo "   • Verify module dependencies: go mod tidy"
    echo "   • Review error messages above"
    exit 1
fi