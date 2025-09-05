#!/bin/bash

# Script to run albuminator with environment variables
# Usage: ./run.sh
# or: API_URL=https://immich.example.com/api API_KEY=your-key ./run.sh

set -e

# Check if .env file exists and source it
if [ -f .env ]; then
    echo "Loading configuration from .env file..."
    export $(cat .env | grep -v '^#' | xargs)
fi

# Use environment variables or fall back to command line arguments
API_URL=${API_URL:-$1}
API_KEY=${API_KEY:-$2}

# Check if required variables are set
if [ -z "$API_URL" ] || [ -z "$API_KEY" ]; then
    echo "Error: API_URL and API_KEY must be provided"
    echo ""
    echo "Usage options:"
    echo "  1. Set environment variables:"
    echo "     export API_URL=https://immich.example.com/api"
    echo "     export API_KEY=your-api-key"
    echo "     ./run.sh"
    echo ""
    echo "  2. Use .env file (copy .env.example to .env and edit)"
    echo "     ./run.sh"
    echo ""
    echo "  3. Pass as arguments:"
    echo "     ./run.sh https://immich.example.com/api your-api-key"
    echo ""
    echo "  4. One-liner with environment variables:"
    echo "     API_URL=https://immich.example.com/api API_KEY=your-key ./run.sh"
    exit 1
fi

# Build if binary doesn't exist
if [ ! -f ./albuminator ]; then
    echo "Binary not found, building..."
    go build -o albuminator .
fi

# Run the application
echo "Running albuminator..."
echo "API URL: $API_URL"
echo "API Key: ${API_KEY:0:8}... (truncated for security)"
echo ""

./albuminator --api-url="$API_URL" --api-key="$API_KEY"
