# Albuminator

A robust command-line application in Go that automates adding photos and videos to Immich albums using the Immich API. The application organizes local files into Immich albums based on their directory structure.

## Features

- 🗂️ **Directory-Based Organization**: Automatically creates albums from directory structures
- 🔍 **Smart Asset Discovery**: Finds assets in Immich using file paths
- 📦 **Batch Processing**: Efficiently processes multiple files and albums
- 🎯 **Selective Processing**: Only processes supported image and video formats
- 📊 **Progress Tracking**: Provides detailed real-time progress output
- ⚡ **Error Handling**: Robust error handling with descriptive messages
- 🧪 **Well Tested**: Comprehensive test suite with full coverage
- 🛠️ **Development Tools**: Includes Makefile, shell scripts, and development utilities

## Quick Start

### Prerequisites
- Go 1.21 or later
- Access to an Immich instance with uploaded photos/videos
- Valid API key with album management permissions
- Local directory structure matching your Immich asset paths

### Basic Usage
```bash
go build -o albuminator
./albuminator \
  --dir="/path/to/local/photos" \
  --root="/upload" \
  --api-url="https://immich.example.com/api" \
  --api-key="YOUR_API_KEY"
```

### Using Environment Variables
```bash
export API_URL="https://immich.example.com/api"
export API_KEY="YOUR_API_KEY"
export DIR_PATH="/path/to/local/photos"
export ROOT_PATH="/upload"
./run.sh
```

### Using Make
```bash
make run \
  DIR_PATH="/path/to/local/photos" \
  ROOT_PATH="/upload" \
  API_URL="https://immich.example.com/api" \
  API_KEY="YOUR_API_KEY"
```

## How It Works

The application follows a systematic process to organize your photos into albums:

1. **Authentication**: Validates API credentials and retrieves user information via `/users/me`
2. **Directory Traversal**: Recursively scans the provided directory structure
3. **Album Mapping**: Maps each top-level subdirectory to an album name
4. **Asset Discovery**: For each photo/video file:
   - Constructs the Immich original path using the root path
   - Searches for the asset using `/search/metadata` API endpoint
   - Collects asset IDs by album
5. **Album Management**: For each album:
   - Checks if album exists via `/albums` endpoint
   - If exists: Adds assets using `/albums/{id}/assets` (PUT)
   - If not: Creates new album using `/albums` (POST) with assets

### Directory Structure Example

Given this local structure:
```
/home/user/photos/
├── Vacation 2023/
│   ├── beach.jpg
│   ├── sunset.mp4
│   └── subfolder/
│       └── group.png
├── Family Events/
│   ├── birthday.jpg
│   └── wedding.mov
└── root_photo.jpg (skipped)
```

The application creates:
- **Album "Vacation 2023"** with 3 assets (beach.jpg, sunset.mp4, group.png)
- **Album "Family Events"** with 2 assets (birthday.jpg, wedding.mov)
- **root_photo.jpg is skipped** (not in a subdirectory)

### Path Construction

For a file at `/home/user/photos/Vacation 2023/beach.jpg`:
- Local path: `/home/user/photos/Vacation 2023/beach.jpg`
- Root path: `/upload` (provided via --root flag)
- Immich search path: `/upload/Vacation 2023/beach.jpg`

## Installation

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

## Command Line Options

```
Usage: ./albuminator [OPTIONS]

Required Options:
  --dir string        Local directory path to process
  --root string       Root path to prepend for Immich API searches
  --api-url string    Immich API URL (e.g., https://immich.example.com/api)
  --api-key string    Immich API key for authentication

Examples:
  # Basic usage
  ./albuminator \
    --dir="/home/user/photos" \
    --root="/upload" \
    --api-url="https://immich.example.com/api" \
    --api-key="your-key-here"
  
  # With Docker volume mapping
  ./albuminator \
    --dir="/mnt/photos" \
    --root="/usr/src/app/upload" \
    --api-url="https://immich.example.com/api" \
    --api-key="your-key-here"

Environment Variables:
  DIR_PATH            Alternative to --dir
  ROOT_PATH           Alternative to --root  
  API_URL             Alternative to --api-url
  API_KEY             Alternative to --api-key
```

## API Key Setup

1. Log into your Immich web interface
2. Go to Account Settings (user icon in top right)
3. Navigate to the "API Keys" section
4. Click "New API Key"
5. Give it a name (e.g., "Albuminator") and set permissions for:
   - Album management (create, update)
   - Asset search and access
6. Copy the generated key (you won't be able to see it again)

## Supported File Formats

### Images
- **JPEG**: .jpg, .jpeg
- **PNG**: .png
- **GIF**: .gif
- **BMP**: .bmp
- **TIFF**: .tiff, .tif
- **WebP**: .webp
- **HEIC/HEIF**: .heic, .heif
- **RAW formats**: .raw, .cr2, .nef, .arw, .dng, .orf

### Videos
- **MP4**: .mp4
- **AVI**: .avi
- **MOV**: .mov
- **MKV**: .mkv
- **WebM**: .webm
- **M4V**: .m4v
- **3GP**: .3gp
- **FLV**: .flv
- **WMV**: .wmv
- **MPEG**: .mpg, .mpeg, .m2v
- **M4A**: .m4a

## Example Output

```
Getting user information...
Authenticated as: John Doe (john@example.com)
Retrieving existing albums...
Found 15 existing albums
Processing directory: /home/user/photos

Processing file: Vacation 2023/beach.jpg (Album: Vacation 2023)
  Found asset ID: asset-abc123
Processing file: Vacation 2023/sunset.mp4 (Album: Vacation 2023)
  Found asset ID: asset-def456
Processing file: Family Events/birthday.jpg (Album: Family Events)
  Found asset ID: asset-ghi789

Found 2 album(s) to process:
  - Vacation 2023: 2 assets
  - Family Events: 1 assets

Processing album: Vacation 2023 (2 assets)
  Creating new album with 2 assets...
  Successfully created new album with 2 assets

Processing album: Family Events (1 assets)
  Adding 1 assets to existing album...
  Successfully added 1 assets to existing album

=== Summary ===
Albums created: 1
Albums updated: 1
Total assets processed: 3
Album organization completed successfully!
```

## Error Handling & Safety

- 🛡️ **Fail-Safe Operation**: Failures with individual files don't stop processing
- 🔒 **Non-Destructive**: Only creates/updates albums, never modifies or deletes assets
- ⏱️ **Timeout Protection**: 30-second timeout per API request
- 📝 **Detailed Logging**: Comprehensive error messages with file paths
- 🔄 **Partial Recovery**: Continues processing after individual failures
- 🚫 **Validation**: Validates directory existence and API connectivity

### Common Error Scenarios
- Invalid API key or URL
- Network connectivity issues
- Asset not found in Immich (file not uploaded yet)
- Insufficient permissions
- Directory access issues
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
├── README.md        # This documentation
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
go test -v -run TestProcessDirectory
```

## API Endpoints Used

The application interacts with the following Immich API endpoints:

### Authentication
- `GET /users/me` - Get current user information

### Asset Management  
- `POST /search/metadata` - Search for assets by original path
  ```json
  {"originalPath": "/upload/album/photo.jpg"}
  ```

### Album Management
- `GET /albums` - List all albums
- `POST /albums` - Create new album with assets
  ```json
  {"albumName": "Album Name", "assetIds": ["id1", "id2"]}
  ```
- `PUT /albums/{id}/assets` - Add assets to existing album
  ```json
  {"ids": ["id1", "id2", "id3"]}
  ```

## Troubleshooting

### Common Issues

**Assets Not Found**
```bash
# Verify assets exist in Immich
curl -H "x-api-key: YOUR_KEY" \
     -H "Content-Type: application/json" \
     -d '{"originalPath": "/upload/album/photo.jpg"}' \
     https://immich.example.com/api/search/metadata
```

**Path Mismatch**
- Ensure your `--root` path matches how assets were uploaded to Immich
- Check that local directory structure mirrors Immich asset paths
- Use forward slashes in paths, even on Windows

**Permission Errors**
- Verify API key has album creation/update permissions
- Check that the API key hasn't expired
- Ensure network connectivity to Immich instance

### Debugging Tips

1. **Start Small**: Test with a single album/directory first
2. **Check Paths**: Verify the constructed Immich paths are correct
3. **API Testing**: Use curl to test API endpoints manually
4. **Logs**: Enable verbose logging to see detailed processing information

### Connection Test
```bash
# Test API connectivity
curl -H "x-api-key: YOUR_KEY" https://immich.example.com/api/users/me

# Test album listing
curl -H "x-api-key: YOUR_KEY" https://immich.example.com/api/albums
```

## Use Cases

### Organizing Existing Photos
Perfect for organizing photos that have already been uploaded to Immich but need to be grouped into albums based on their folder structure.

### Batch Album Creation
Ideal for users with large photo collections organized in folders who want to replicate that structure in Immich albums.

### Migration Scenarios
Useful when migrating from other photo management systems that organize photos by folders.

### Automated Workflows
Can be integrated into scripts that automatically organize photos after upload to Immich.

## Security Best Practices

- 🔐 **No Hardcoded Secrets**: API keys via environment variables or command line only
- 🔒 **HTTPS Only**: All API communication over encrypted connections  
- 🎯 **Minimal Permissions**: Use API keys with only required permissions
- 📊 **Secure Logging**: API keys are never logged
- 🔄 **Key Rotation**: Support for easy API key updates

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