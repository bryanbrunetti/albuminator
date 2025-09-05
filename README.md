# Albuminator

A robust command-line application in Go to manage albums in the Immich photo management system. The application automatically identifies and merges albums that are part of a series (e.g., "Vacation 1" and "Vacation") by moving all assets from the numbered album into the base album and then deleting the numbered album.

## Features

- 🔍 **Smart Detection**: Automatically identifies album pairs using triple pattern matching (space-based + digit extension + no-space numbers)
- 📦 **Asset Migration**: Safely moves all assets from numbered albums to their base albums
- 🗑️ **Cleanup**: Deletes empty numbered albums after successful merge
- 📊 **Progress Tracking**: Provides detailed real-time progress output
- ⚡ **Error Handling**: Robust error handling with descriptive messages
- 🧪 **Well Tested**: Comprehensive test suite with edge case coverage
- 🛠️ **Development Tools**: Includes Makefile, shell scripts, and development utilities

## Quick Start

### Method 1: Direct Execution
```bash
go build -o albuminator
./albuminator --api-url="https://immich.example.com/api" --api-key="YOUR_API_KEY"
```

### Method 2: Using Environment Variables
```bash
export API_URL="https://immich.example.com/api"
export API_KEY="YOUR_API_KEY"
./run.sh
```

### Method 3: Using .env File
```bash
cp .env.example .env
# Edit .env with your API details
./run.sh
```

### Method 4: Using Make
```bash
make run API_URL="https://immich.example.com/api" API_KEY="YOUR_API_KEY"
```

## Installation

### Prerequisites
- Go 1.21 or later
- Access to an Immich instance
- Valid API key with album management permissions

### Building from Source
```bash
# Clone or download the project
cd albuminator

# Build the binary
make build

# Or build for multiple platforms
make build-all

# Run tests
make test

# Install to GOPATH/bin
make install
```

## API Key Setup

1. Log into your Immich web interface
2. Go to Account Settings (user icon in top right)
3. Navigate to the "API Keys" section
4. Click "New API Key"
5. Give it a name (e.g., "Albuminator") and set appropriate permissions
6. Copy the generated key (you won't be able to see it again)

## How It Works

The application follows a safe, step-by-step process:

1. **Authentication**: Validates API credentials and connection
2. **Album Discovery**: Retrieves all albums using `/albums` endpoint
3. **Pattern Matching**: Identifies album pairs using three patterns:
   - **Primary**: Space + number pattern `^(.+)\s+(\d+)$` (e.g., "Vacation 1")
   - **Secondary**: Digit extension pattern `^(.+)(\d)$` (e.g., "Beach 20211")
   - **Tertiary**: No-space numbers pattern `^(.{3,}[^\d\s])(\d+)$` (e.g., "Best Friends3")
4. **Asset Enumeration**: Gets all assets from numbered albums via `/albums/:id`
5. **Asset Migration**: Moves assets to base albums using `/albums/:id/assets`
6. **Cleanup**: Deletes empty numbered albums using `/albums/:id`

### Album Matching Examples

**Space-Based Pattern (Primary):**
- ✅ "Vacation 1" → "Vacation"
- ✅ "Summer Trip 2023 2" → "Summer Trip 2023"
- ✅ "Wedding Photos 5" → "Wedding Photos"

**Digit Extension Pattern (Secondary):**
- ✅ "At the Beach 20211" → "At the Beach 2021"
- ✅ "Trip 20231" → "Trip 2023"
- ✅ "Vacation 202212" → "Vacation 20221"

**No-Space Numbers Pattern (Tertiary):**
- ✅ "Best Friends Over the Years3" → "Best Friends Over the Years"
- ✅ "Vacation2" → "Vacation"
- ✅ "Family Photos123" → "Family Photos"

**Non-Matching Cases:**
- ❌ "2023 Vacation" (number at start)
- ❌ "Trip 1 Extra" (number not at end)
- ❌ "Photos123" (no space before number)
- ❌ "Album A1" → "Album A" (base doesn't end with digit)

## Example Output

```
Retrieving albums from Immich...
Found 25 albums
Found 3 album pair(s) to merge:
  - 'Vacation 1' -> 'Vacation'
  - 'Trip 2' -> 'Trip'  
  - 'Wedding Photos 1' -> 'Wedding Photos'

[1/3] Processing pair: 'Vacation 1' -> 'Vacation'
Retrieving assets from 'Vacation 1'...
Moving 45 asset(s) from 'Vacation 1' to 'Vacation'...
Successfully moved 45 asset(s)
Deleting album 'Vacation 1'...
Successfully deleted album 'Vacation 1'

[2/3] Processing pair: 'Trip 2' -> 'Trip'
Retrieving assets from 'Trip 2'...
No assets found in 'Trip 2', skipping merge but will still delete the album
Deleting album 'Trip 2'...
Successfully deleted album 'Trip 2'

[3/3] Processing pair: 'Wedding Photos 1' -> 'Wedding Photos'
Retrieving assets from 'Wedding Photos 1'...
Moving 12 asset(s) from 'Wedding Photos 1' to 'Wedding Photos'...
Successfully moved 12 asset(s)
Deleting album 'Wedding Photos 1'...
Successfully deleted album 'Wedding Photos 1'

=== Summary ===
Successfully processed 5 out of 5 album pair(s)
All album pairs were successfully merged and deleted!
```

## Command Line Options

```
Usage: ./albuminator [OPTIONS]

Required Options:
  --api-url string    Immich API URL (e.g., https://immich.example.com/api)
  --api-key string    Immich API key for authentication

Examples:
  ./albuminator --api-url="https://immich.example.com/api" --api-key="abc123"
  
Environment Variables:
  API_URL             Alternative to --api-url
  API_KEY             Alternative to --api-key
```

## Error Handling & Safety

- 🛡️ **Fail-Safe Operation**: Failures with one album pair don't affect others
- 🔒 **Transaction Safety**: Each album pair is processed independently
- ⏱️ **Timeout Protection**: 30-second timeout per API request
- 📝 **Detailed Logging**: Comprehensive error messages with context
- 🔄 **Partial Recovery**: Continues processing after individual failures
- 🚫 **Validation**: Validates API responses and handles edge cases

### Common Error Scenarios
- Invalid API key or URL
- Network connectivity issues  
- Insufficient permissions
- Album not found or inaccessible
- API rate limiting

## Development

### Project Structure
```
albuminator/
├── main.go           # Main application logic
├── main_test.go      # Comprehensive test suite
├── go.mod           # Go module definition
├── Makefile         # Build and development tasks
├── run.sh           # Shell script for easy execution
├── README.md        # This file
├── IMMICH_API.md    # Detailed API documentation
├── .env.example     # Environment variable template
└── .gitignore       # Git ignore rules
```

### Available Make Targets
```bash
make build      # Build the application
make build-all  # Build for multiple platforms  
make test       # Run tests with verbose output
make clean      # Remove build artifacts
make fmt        # Format code
make lint       # Run linter (requires golangci-lint)
make install    # Install to GOPATH/bin
make help       # Show all available targets
```

### Running Tests
```bash
# Run all tests
make test

# Run tests with coverage
go test -v -cover ./...

# Run specific test
go test -v -run TestFindAlbumPairs
```

## API Documentation

For detailed information about the Immich API endpoints used by this application, see [IMMICH_API.md](IMMICH_API.md).

### API Endpoints Used
- `GET /albums` - List all albums
- `GET /albums/:id` - Get album details with assets  
- `PUT /albums/:id/assets` - Add assets to an album
- `DELETE /albums/:id` - Delete an album

## Security Best Practices

- 🔐 **No Hardcoded Secrets**: API keys via environment variables or command line only
- 🔒 **HTTPS Only**: All API communication over encrypted connections
- 🎯 **Minimal Permissions**: Use API keys with only required permissions
- 📊 **Secure Logging**: API keys are truncated in log output
- 🔄 **Key Rotation**: Support for easy API key updates

## Troubleshooting

### Connection Issues
```bash
# Test API connectivity
curl -H "x-api-key: YOUR_KEY" https://immich.example.com/api/albums

# Test adding assets to an album (replace with real IDs)
curl -X PUT \
     -H "x-api-key: YOUR_KEY" \
     -H "Content-Type: application/json" \
     -d '{"ids":["asset-id-1","asset-id-2"]}' \
     https://immich.example.com/api/albums/album-id/assets

# Verify API key permissions
./albuminator --api-url="https://immich.example.com/api" --api-key="YOUR_KEY"
```

### Common Solutions
- Ensure API URL doesn't have trailing slash  
- Verify API key has album management permissions
- Check network connectivity and firewall settings
- Confirm Immich version compatibility
- **API Format Error**: If you see errors about `albumIds` or `assetIds`, ensure you're using the latest version of Albuminator (fixed in v1.1+)
- **Missing Matches**: If albums like "Album3" aren't matching "Album", ensure the base name has at least 3 characters and doesn't end with single letters

## Contributing

1. Fork the repository
2. Create a feature branch: `git checkout -b feature-name`
3. Make changes and add tests
4. Run the test suite: `make test`
5. Format code: `make fmt`
6. Submit a pull request

## License

This project is open source. Please check the license file for details.

## Acknowledgments

- Built for the [Immich](https://immich.app) photo management system
- Uses standard Go libraries for maximum compatibility
- Inspired by the need to organize large photo collections efficiently