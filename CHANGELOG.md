# Changelog

All notable changes to the Albuminator project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [1.1.0] - 2024-09-05

### Added
- Enhanced album matching with triple-pattern system
- Support for digit extension patterns (e.g., "At the Beach 20211" → "At the Beach 2021")
- Support for no-space number patterns (e.g., "Best Friends Over the Years3" → "Best Friends Over the Years")
- Comprehensive test coverage for all three matching patterns
- False positive prevention for invalid matches (e.g., "Album A1" → "Album A")
- Additional edge case handling and validation

### Fixed
- **CRITICAL**: Fixed API endpoint for adding assets to albums
  - Changed from `PUT /albums/assets` to `PUT /albums/:id/assets`
  - Updated request body format from `{"albumId": "...", "assetIds": [...]}` to `{"ids": [...]}`
  - Resolves "Bad Request" errors with `albumIds` validation messages
  - Resolves "Not Found" errors for missing `/assets` path component
- Improved error handling for API responses

### Changed
- Enhanced album pair detection algorithm with three-tier matching system:
  1. Space-based pattern: "Album 1" → "Album"
  2. Digit extension pattern: "Beach 20211" → "Beach 2021"  
  3. No-space numbers pattern: "Best Friends3" → "Best Friends"
- Updated API documentation with correct endpoint formats
- Improved test suite with additional scenarios and edge cases

## [1.0.0] - 2024-09-05

### Added
- Initial release of Albuminator
- Basic album pair detection using space-based pattern (`^(.+)\s+(\d+)$`)
- Asset migration between albums
- Album deletion after successful merge
- Command-line interface with API URL and key arguments
- Comprehensive error handling and progress reporting
- Full test suite with edge case coverage
- Complete documentation (README, API guide)
- Build automation with Makefile
- Cross-platform support (Linux, macOS, Windows)

### Technical Details
- Written in Go 1.21+ with zero external dependencies
- Uses standard library for HTTP client and JSON parsing
- Immich API integration with proper authentication
- Robust error handling and timeout management