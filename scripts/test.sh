#!/bin/bash
#
# Test script for Incident Triage Assistant
#

set -e

echo "Running tests..."

# Run unit tests with coverage
go test -v -race -coverprofile=coverage.out -covermode=atomic ./...

# Display coverage summary
echo ""
echo "Coverage summary:"
go tool cover -func=coverage.out | grep total

# Generate HTML coverage report (optional)
if [ "$1" == "--html" ]; then
    echo ""
    echo "Generating HTML coverage report..."
    go tool cover -html=coverage.out -o coverage.html
    echo "Coverage report: coverage.html"
fi

echo ""
echo "✓ All tests passed!"
