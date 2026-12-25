#!/bin/bash
set -e

echo "Running coverage analysis..."
go test -v -race -coverprofile=coverage.out ./...

echo "Generating coverage report..."
go tool cover -html=coverage.out -o coverage.html

echo "Coverage report generated: coverage.html"

# Display coverage summary
echo ""
echo "Coverage Summary:"
go tool cover -func=coverage.out

echo ""
echo "Coverage by package:"
go tool cover -func=coverage.out
