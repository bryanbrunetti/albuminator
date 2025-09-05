# Immich API Integration Guide

This document provides detailed information about the Immich API endpoints used by Albuminator and how they work.

## Authentication

All API requests require authentication using an API key in the `x-api-key` header.

### Getting an API Key

1. Log into your Immich web interface
2. Go to Account Settings (user icon in top right)
3. Navigate to the "API Keys" section
4. Click "New API Key"
5. Give it a name (e.g., "Albuminator") and click "Create"
6. Copy the generated key (you won't be able to see it again)

## API Endpoints Used

### 1. GET /albums

Retrieves a list of all albums accessible to the authenticated user.

**Request:**
```http
GET /albums HTTP/1.1
Host: immich.example.com
x-api-key: your-api-key-here
Accept: application/json
```

**Response:**
```json
[
  {
    "id": "uuid-string",
    "albumName": "Vacation",
    "description": "Summer vacation photos",
    "createdAt": "2023-07-15T10:00:00.000Z",
    "updatedAt": "2023-07-15T10:00:00.000Z",
    "ownerId": "owner-uuid",
    "albumThumbnailAssetId": "thumbnail-asset-id",
    "shared": false,
    "hasSharedLink": false,
    "isActivityEnabled": true,
    "order": "DESC"
  }
]
```

**Fields Used by Albuminator:**
- `id`: Unique identifier for the album
- `albumName`: Name of the album (used for matching)

### 2. GET /albums/:id

Retrieves detailed information about a specific album, including all its assets.

**Request:**
```http
GET /albums/uuid-string HTTP/1.1
Host: immich.example.com
x-api-key: your-api-key-here
Accept: application/json
```

**Response:**
```json
{
  "id": "uuid-string",
  "albumName": "Vacation 1",
  "description": "First part of vacation",
  "createdAt": "2023-07-15T10:00:00.000Z",
  "updatedAt": "2023-07-15T10:00:00.000Z",
  "ownerId": "owner-uuid",
  "albumThumbnailAssetId": "thumbnail-asset-id",
  "shared": false,
  "hasSharedLink": false,
  "isActivityEnabled": true,
  "order": "DESC",
  "assets": [
    {
      "id": "asset-uuid-1",
      "deviceAssetId": "device-id",
      "ownerId": "owner-uuid",
      "deviceId": "device-uuid",
      "type": "IMAGE",
      "originalPath": "/path/to/image.jpg",
      "originalFileName": "IMG_001.jpg",
      "resized": true,
      "thumbhash": "hash-string",
      "fileCreatedAt": "2023-07-10T14:30:00.000Z",
      "fileModifiedAt": "2023-07-10T14:30:00.000Z",
      "localDateTime": "2023-07-10T14:30:00.000Z",
      "updatedAt": "2023-07-15T10:05:00.000Z",
      "isFavorite": false,
      "isArchived": false,
      "isTrashed": false,
      "duration": "00:00:00.000000",
      "exifInfo": {},
      "smartInfo": {},
      "livePhotoVideoId": null,
      "tags": []
    }
  ]
}
```

**Fields Used by Albuminator:**
- `id`: Album ID
- `albumName`: Album name
- `assets[].id`: IDs of all assets in the album

### 3. PUT /albums/:id/assets

Adds assets to an album. This is used to move assets from one album to another.

**Request:**
```http
PUT /albums/target-album-uuid/assets HTTP/1.1
Host: immich.example.com
x-api-key: your-api-key-here
Content-Type: application/json
Accept: application/json

{
  "ids": [
    "asset-uuid-1",
    "asset-uuid-2",
    "asset-uuid-3"
  ]
}
```

**Response:**
```json
[
  {
    "id": "asset-uuid-1",
    "success": true
  },
  {
    "id": "asset-uuid-2", 
    "success": true
  },
  {
    "id": "asset-uuid-3",
    "success": true
  }
]
```

**Important Notes:**
- This endpoint **adds** assets to the target album
- Assets are not automatically removed from their original album
- If an asset is already in the target album, it will be ignored (no error)
- The response indicates the success status for each asset

### 4. DELETE /albums/:id

Deletes an album. Only empty albums or albums owned by the authenticated user can be deleted.

**Request:**
```http
DELETE /albums/uuid-string HTTP/1.1
Host: immich.example.com
x-api-key: your-api-key-here
```

**Response:**
- Status Code: 200 OK or 204 No Content (success)
- Status Code: 404 Not Found (album doesn't exist)
- Status Code: 403 Forbidden (no permission to delete)
- Status Code: 400 Bad Request (album not empty or other constraint violation)

## Error Handling

### Common Error Responses

**401 Unauthorized:**
```json
{
  "message": "Unauthorized",
  "statusCode": 401
}
```
*Cause: Invalid or missing API key*

**403 Forbidden:**
```json
{
  "message": "Forbidden",
  "statusCode": 403
}
```
*Cause: API key valid but lacks permission for the requested operation*

**404 Not Found:**
```json
{
  "message": "Album not found",
  "statusCode": 404
}
```
*Cause: Album ID doesn't exist or user doesn't have access*

**400 Bad Request:**
```json
{
  "message": "Bad Request",
  "statusCode": 400,
  "error": "Detailed error description"
}
```
*Cause: Invalid request format or data*

## Album Merging Logic

The Albuminator application follows this specific process:

1. **Get All Albums**: Fetch all albums the user has access to
2. **Identify Pairs**: Find albums where:
   - One album name ends with ` \d+` (space + number)
   - Another album has the same name without the number suffix
3. **Extract Assets**: Get all asset IDs from the numbered album
4. **Move Assets**: Use PUT /albums/assets to add assets to the base album
5. **Delete Numbered Album**: Remove the now-redundant numbered album

### Important Considerations

- **Asset Duplication**: The PUT /albums/:id/assets endpoint adds assets to an album but doesn't remove them from other albums. In practice, assets can exist in multiple albums simultaneously.
- **Permissions**: The API key must have permission to:
  - Read all albums
  - Modify album contents (add assets)
  - Delete albums
- **Rate Limiting**: Consider implementing delays between API calls for large numbers of albums to avoid overwhelming the server
- **Transaction Safety**: The process is not atomic - if it fails partway through, you may have assets in both albums

## Testing API Access

You can test your API access using curl:

```bash
# Test authentication and album listing
curl -H "x-api-key: your-api-key" \
     -H "Accept: application/json" \
     https://immich.example.com/api/albums

# Test getting details for a specific album
curl -H "x-api-key: your-api-key" \
     -H "Accept: application/json" \
     https://immich.example.com/api/albums/your-album-id

# Test adding assets to an album (replace with real IDs)
curl -X PUT \
     -H "x-api-key: your-api-key" \
     -H "Content-Type: application/json" \
     -d '{"ids":["asset-id-1","asset-id-2"]}' \
     https://immich.example.com/api/albums/target-album-id/assets
```

## API Version Compatibility

This documentation is based on Immich API version 1.x. The API structure may change in future versions. Always check the official Immich API documentation for the most up-to-date information:

- [Immich API Documentation](https://immich.app/docs/api)
- [OpenAPI Specification](https://immich.app/api) (available on your Immich instance at `/api`)

## Security Best Practices

1. **API Key Storage**: Never hard-code API keys in source code
2. **HTTPS Only**: Always use HTTPS for API calls to protect credentials
3. **Key Rotation**: Regularly rotate API keys
4. **Minimal Permissions**: Use API keys with minimal required permissions
5. **Logging**: Be careful not to log API keys in application logs
6. **Environment Variables**: Store API keys in environment variables or secure configuration files

## Troubleshooting

### Common Issues

1. **"Unauthorized" Error**: Check that your API key is correct and hasn't expired
2. **"Album not found"**: Verify the album ID exists and you have access to it
3. **"Cannot delete album"**: Album may not be empty or you may lack permissions
4. **Network Timeouts**: Increase timeout values for large operations
5. **Rate Limiting**: Add delays between requests if you encounter rate limiting

### Debug Mode

To see detailed HTTP requests and responses, you can enable debug logging in the application or use tools like:
- `curl -v` for verbose output
- HTTP debugging proxies (Charles, Fiddler)
- Browser developer tools (for web-based testing)