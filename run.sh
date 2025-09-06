#!/bin/bash

# Script to run albuminator with environment variables
# Usage: ./run.sh
# or: DIR_PATH=/path/to/photos ROOT_PATH=/upload API_URL=https://immich.example.com/api API_KEY=your-key ./run.sh

set -e

# Check if .env file exists and source it
if [ -f .env ]; then
    echo "Loading configuration from .env file..."
    export $(cat .env | grep -v '^#' | xargs)
fi

# Use environment variables or fall back to defaults
DIR_PATH=${DIR_PATH:-""}
ROOT_PATH=${ROOT_PATH:-""}
API_URL=${API_URL:-""}
API_KEY=${API_KEY:-""}

# Check if required variables are set
if [ -z "$DIR_PATH" ] || [ -z "$ROOT_PATH" ] || [ -z "$API_URL" ] || [ -z "$API_KEY" ]; then
    echo "Error: All required parameters must be provided"
    echo ""
    echo "Required parameters:"
    echo "  DIR_PATH   - Local directory path to process"
    echo "  ROOT_PATH  - Root path to prepend for Immich API searches"
    echo "  API_URL    - Immich API URL"
    echo "  API_KEY    - Immich API key"
    echo ""
    echo "Usage options:"
    echo "  1. Set environment variables:"
    echo "     export DIR_PATH=/home/user/photos"
    echo "     export ROOT_PATH=/upload"
    echo "     export API_URL=https://immich.example.com/api"
    echo "     export API_KEY=your-api-key"
    echo "     ./run.sh"
    echo ""
    echo "  2. Use .env file (copy .env.example to .env and edit)"
    echo "     ./run.sh"
    echo ""
    echo "  3. One-liner with environment variables:"
    echo "     DIR_PATH=/home/user/photos ROOT_PATH=/upload API_URL=https://immich.example.com/api API_KEY=your-key ./run.sh"
    echo ""
    echo "Example:"
    echo "  DIR_PATH=/mnt/photos ROOT_PATH=/usr/src/app/upload API_URL=https://immich.example.com/api API_KEY=abc123 ./run.sh"
    exit 1
fi

# Validate that directory exists
if [ ! -d "$DIR_PATH" ]; then
    echo "Error: Directory does not exist: $DIR_PATH"
    exit 1
fi

# Build if binary doesn't exist
if [ ! -f ./albuminator ]; then
    echo "Binary not found, building..."
    go build -o albuminator .
fi

# Run the application
echo "Running albuminator..."
echo "Directory Path: $DIR_PATH"
echo "Root Path: $ROOT_PATH"
echo "API URL: $API_URL"
echo "API Key: ${API_KEY:0:8}... (truncated for security)"
echo ""

./albuminator --dir="$DIR_PATH" --root="$ROOT_PATH" --api-url="$API_URL" --api-key="$API_KEY"
