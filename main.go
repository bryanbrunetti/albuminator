package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// User represents user information from the Immich API
type User struct {
	ID    string `json:"id"`
	Email string `json:"email"`
	Name  string `json:"name"`
}

// Album represents an album from the Immich API
type Album struct {
	ID   string `json:"id"`
	Name string `json:"albumName"`
}

// Asset represents an asset search result
type Asset struct {
	ID           string `json:"id"`
	OriginalPath string `json:"originalPath"`
}

// SearchResponse represents the response from metadata search
type SearchResponse struct {
	Assets struct {
		Items []Asset `json:"items"`
		Count int     `json:"count"`
	} `json:"assets"`
}

// SearchRequest represents the request body for metadata search
type SearchRequest struct {
	OriginalPath string `json:"originalPath"`
}

// CreateAlbumRequest represents the request body for creating an album
type CreateAlbumRequest struct {
	AlbumName string   `json:"albumName"`
	AssetIds  []string `json:"assetIds"`
}

// AddAssetsRequest represents the request body for adding assets to an album
type AddAssetsRequest struct {
	Ids []string `json:"ids"`
}

// ImmichClient handles API communication with Immich
type ImmichClient struct {
	BaseURL string
	APIKey  string
	Client  *http.Client
}

// NewImmichClient creates a new Immich API client
func NewImmichClient(baseURL, apiKey string) *ImmichClient {
	return &ImmichClient{
		BaseURL: strings.TrimSuffix(baseURL, "/"),
		APIKey:  apiKey,
		Client: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// makeRequest performs an HTTP request with proper headers
func (c *ImmichClient) makeRequest(method, endpoint string, body interface{}) (*http.Response, error) {
	var reqBody io.Reader
	if body != nil {
		jsonData, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal request body: %w", err)
		}
		reqBody = bytes.NewBuffer(jsonData)
	}

	url := c.BaseURL + endpoint
	req, err := http.NewRequest(method, url, reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("x-api-key", c.APIKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := c.Client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to perform request: %w", err)
	}

	return resp, nil
}

// GetUserInfo retrieves the current user's information
func (c *ImmichClient) GetUserInfo() (*User, error) {
	resp, err := c.makeRequest("GET", "/users/me", nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("failed to get user info (status %d): %s", resp.StatusCode, string(body))
	}

	var user User
	if err := json.NewDecoder(resp.Body).Decode(&user); err != nil {
		return nil, fmt.Errorf("failed to decode user info response: %w", err)
	}

	return &user, nil
}

// GetAlbums retrieves all albums from Immich
func (c *ImmichClient) GetAlbums() ([]Album, error) {
	resp, err := c.makeRequest("GET", "/albums", nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("failed to get albums (status %d): %s", resp.StatusCode, string(body))
	}

	var albums []Album
	if err := json.NewDecoder(resp.Body).Decode(&albums); err != nil {
		return nil, fmt.Errorf("failed to decode albums response: %w", err)
	}

	return albums, nil
}

// SearchAsset searches for an asset by its original path
func (c *ImmichClient) SearchAsset(originalPath string) (string, error) {
	request := SearchRequest{
		OriginalPath: originalPath,
	}

	resp, err := c.makeRequest("POST", "/search/metadata", request)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("failed to search asset (status %d): %s", resp.StatusCode, string(body))
	}

	var searchResponse SearchResponse
	if err := json.NewDecoder(resp.Body).Decode(&searchResponse); err != nil {
		return "", fmt.Errorf("failed to decode search response: %w", err)
	}

	if searchResponse.Assets.Count == 0 || len(searchResponse.Assets.Items) == 0 {
		return "", fmt.Errorf("asset not found: %s", originalPath)
	}

	return searchResponse.Assets.Items[0].ID, nil
}

// CreateAlbum creates a new album with the specified name and assets
func (c *ImmichClient) CreateAlbum(name string, assetIDs []string) error {
	request := CreateAlbumRequest{
		AlbumName: name,
		AssetIds:  assetIDs,
	}

	resp, err := c.makeRequest("POST", "/albums", request)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("failed to create album (status %d): %s", resp.StatusCode, string(body))
	}

	return nil
}

// AddAssetsToAlbum adds assets to an existing album
func (c *ImmichClient) AddAssetsToAlbum(albumID string, assetIDs []string) error {
	request := AddAssetsRequest{
		Ids: assetIDs,
	}

	endpoint := fmt.Sprintf("/albums/%s/assets", albumID)
	resp, err := c.makeRequest("PUT", endpoint, request)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("failed to add assets to album (status %d): %s", resp.StatusCode, string(body))
	}

	return nil
}

// isImageOrVideo checks if a file is a supported photo or video format
func isImageOrVideo(filename string) bool {
	ext := strings.ToLower(filepath.Ext(filename))
	supportedFormats := []string{
		// Image formats
		".jpg", ".jpeg", ".png", ".gif", ".bmp", ".tiff", ".tif", ".webp",
		".heic", ".heif", ".raw", ".cr2", ".nef", ".arw", ".dng", ".orf",
		// Video formats
		".mp4", ".avi", ".mov", ".mkv", ".webm", ".m4v", ".3gp", ".flv",
		".wmv", ".mpg", ".mpeg", ".m2v", ".m4a",
	}

	for _, format := range supportedFormats {
		if ext == format {
			return true
		}
	}
	return false
}

// processDirectory recursively processes a directory and organizes files by album
func processDirectory(dirPath, rootPath string, albumAssets map[string][]string, client *ImmichClient) error {
	entries, err := os.ReadDir(dirPath)
	if err != nil {
		return fmt.Errorf("failed to read directory %s: %w", dirPath, err)
	}

	for _, entry := range entries {
		fullPath := filepath.Join(dirPath, entry.Name())

		if entry.IsDir() {
			// Recursively process subdirectories
			if err := processDirectory(fullPath, rootPath, albumAssets, client); err != nil {
				fmt.Printf("Warning: failed to process directory %s: %v\n", fullPath, err)
				continue
			}
		} else if isImageOrVideo(entry.Name()) {
			// Get the album name (immediate parent directory)
			relPath, err := filepath.Rel(rootPath, dirPath)
			if err != nil {
				fmt.Printf("Warning: failed to get relative path for %s: %v\n", dirPath, err)
				continue
			}

			// Skip files in the root directory (no album)
			if relPath == "." {
				fmt.Printf("Skipping file in root directory: %s\n", entry.Name())
				continue
			}

			// Use the top-level subdirectory as the album name
			albumName := strings.Split(relPath, string(filepath.Separator))[0]

			// Construct the original path for Immich search
			relFilePath, err := filepath.Rel(rootPath, fullPath)
			if err != nil {
				fmt.Printf("Warning: failed to get relative file path for %s: %v\n", fullPath, err)
				continue
			}

			originalPath := filepath.Join(rootPath, relFilePath)
			// Convert to forward slashes for consistency
			originalPath = strings.ReplaceAll(originalPath, "\\", "/")

			fmt.Printf("Processing file: %s (Album: %s)\n", relFilePath, albumName)

			// Search for the asset in Immich
			assetID, err := client.SearchAsset(originalPath)
			if err != nil {
				fmt.Printf("Warning: failed to find asset %s: %v\n", originalPath, err)
				continue
			}

			// Add the asset ID to the album's collection
			if albumAssets[albumName] == nil {
				albumAssets[albumName] = make([]string, 0)
			}
			albumAssets[albumName] = append(albumAssets[albumName], assetID)

			fmt.Printf("  Found asset ID: %s\n", assetID)
		}
	}

	return nil
}

func main() {
	var dirPath, rootPath, apiURL, apiKey string

	flag.StringVar(&dirPath, "dir", "", "Directory path to process (required)")
	flag.StringVar(&rootPath, "root", "", "Root path to prepend to file paths for Immich API (required)")
	flag.StringVar(&apiURL, "api-url", "", "Immich API URL (required)")
	flag.StringVar(&apiKey, "api-key", "", "Immich API key (required)")
	flag.Parse()

	if dirPath == "" || rootPath == "" || apiURL == "" || apiKey == "" {
		fmt.Fprintf(os.Stderr, "Error: All flags are required\n")
		fmt.Fprintf(os.Stderr, "Usage: %s --dir=<directory> --root=<root-path> --api-url=<url> --api-key=<key>\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "\nExample:\n")
		fmt.Fprintf(os.Stderr, "  %s --dir=/home/user/photos --root=/upload --api-url=https://immich.example.com/api --api-key=your-key\n", os.Args[0])
		os.Exit(1)
	}

	// Validate directory exists
	if _, err := os.Stat(dirPath); os.IsNotExist(err) {
		fmt.Fprintf(os.Stderr, "Error: Directory does not exist: %s\n", dirPath)
		os.Exit(1)
	}

	client := NewImmichClient(apiURL, apiKey)

	// Get user info
	fmt.Println("Getting user information...")
	user, err := client.GetUserInfo()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error getting user info: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("Authenticated as: %s (%s)\n", user.Name, user.Email)

	// Get existing albums
	fmt.Println("Retrieving existing albums...")
	albums, err := client.GetAlbums()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error retrieving albums: %v\n", err)
		os.Exit(1)
	}

	// Create a map for quick album lookup
	albumMap := make(map[string]string) // name -> ID
	for _, album := range albums {
		albumMap[album.Name] = album.ID
	}
	fmt.Printf("Found %d existing albums\n", len(albums))

	// Process directory and collect assets by album
	fmt.Printf("Processing directory: %s\n", dirPath)
	albumAssets := make(map[string][]string) // album name -> asset IDs

	if err := processDirectory(dirPath, dirPath, albumAssets, client); err != nil {
		fmt.Fprintf(os.Stderr, "Error processing directory: %v\n", err)
		os.Exit(1)
	}

	if len(albumAssets) == 0 {
		fmt.Println("No albums or assets found to process")
		return
	}

	fmt.Printf("\nFound %d album(s) to process:\n", len(albumAssets))
	for albumName, assetIDs := range albumAssets {
		fmt.Printf("  - %s: %d assets\n", albumName, len(assetIDs))
	}

	// Process each album
	var createdCount, updatedCount, totalAssets int
	for albumName, assetIDs := range albumAssets {
		fmt.Printf("\nProcessing album: %s (%d assets)\n", albumName, len(assetIDs))

		if len(assetIDs) == 0 {
			fmt.Printf("  Skipping album %s (no assets found)\n", albumName)
			continue
		}

		if albumID, exists := albumMap[albumName]; exists {
			// Album exists, add assets to it
			fmt.Printf("  Adding %d assets to existing album...\n", len(assetIDs))
			if err := client.AddAssetsToAlbum(albumID, assetIDs); err != nil {
				fmt.Printf("  Error adding assets to album %s: %v\n", albumName, err)
				continue
			}
			fmt.Printf("  Successfully added %d assets to existing album\n", len(assetIDs))
			updatedCount++
		} else {
			// Album doesn't exist, create it
			fmt.Printf("  Creating new album with %d assets...\n", len(assetIDs))
			if err := client.CreateAlbum(albumName, assetIDs); err != nil {
				fmt.Printf("  Error creating album %s: %v\n", albumName, err)
				continue
			}
			fmt.Printf("  Successfully created new album with %d assets\n", len(assetIDs))
			createdCount++
		}

		totalAssets += len(assetIDs)
	}

	// Summary
	fmt.Printf("\n=== Summary ===\n")
	fmt.Printf("Albums created: %d\n", createdCount)
	fmt.Printf("Albums updated: %d\n", updatedCount)
	fmt.Printf("Total assets processed: %d\n", totalAssets)

	if createdCount+updatedCount > 0 {
		fmt.Println("Album organization completed successfully!")
	} else {
		fmt.Println("No albums were created or updated")
		os.Exit(1)
	}
}
