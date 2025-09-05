package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"strings"
	"time"
)

// Album represents an album from the Immich API
type Album struct {
	ID   string `json:"id"`
	Name string `json:"albumName"`
}

// AlbumDetails represents detailed album information including assets
type AlbumDetails struct {
	ID     string  `json:"id"`
	Name   string  `json:"albumName"`
	Assets []Asset `json:"assets"`
}

// Asset represents an asset within an album
type Asset struct {
	ID string `json:"id"`
}

// MergeAssetsRequest represents the request body for adding assets to an album
type MergeAssetsRequest struct {
	IDs []string `json:"ids"`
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

// GetAlbumDetails retrieves detailed information about a specific album
func (c *ImmichClient) GetAlbumDetails(albumID string) (*AlbumDetails, error) {
	endpoint := fmt.Sprintf("/albums/%s", albumID)
	resp, err := c.makeRequest("GET", endpoint, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("failed to get album details (status %d): %s", resp.StatusCode, string(body))
	}

	var albumDetails AlbumDetails
	if err := json.NewDecoder(resp.Body).Decode(&albumDetails); err != nil {
		return nil, fmt.Errorf("failed to decode album details response: %w", err)
	}

	return &albumDetails, nil
}

// MergeAssets moves assets from one album to another
func (c *ImmichClient) MergeAssets(targetAlbumID string, assetIDs []string) error {
	request := MergeAssetsRequest{
		IDs: assetIDs,
	}

	endpoint := fmt.Sprintf("/albums/%s/assets", targetAlbumID)
	resp, err := c.makeRequest("PUT", endpoint, request)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("failed to merge assets (status %d): %s", resp.StatusCode, string(body))
	}

	return nil
}

// DeleteAlbum deletes an album
func (c *ImmichClient) DeleteAlbum(albumID string) error {
	endpoint := fmt.Sprintf("/albums/%s", albumID)
	resp, err := c.makeRequest("DELETE", endpoint, nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNoContent {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("failed to delete album (status %d): %s", resp.StatusCode, string(body))
	}

	return nil
}

// AlbumPair represents a pair of albums to be merged
type AlbumPair struct {
	NumberedAlbum Album
	BaseAlbum     Album
}

// findAlbumPairs identifies albums that should be merged
func findAlbumPairs(albums []Album) []AlbumPair {
	var pairs []AlbumPair
	albumMap := make(map[string]Album)

	// Create a map for quick lookups
	for _, album := range albums {
		albumMap[album.Name] = album
	}

	// Primary pattern: album names ending with space + number (e.g., "Vacation 1")
	spaceNumberRegex := regexp.MustCompile(`^(.+)\s+(\d+)$`)

	// Secondary pattern: album names ending with additional digits (e.g., "Beach 20211" from "Beach 2021")
	digitExtensionRegex := regexp.MustCompile(`^(.+)(\d)$`)

	// Tertiary pattern: album names ending with digits without spaces (e.g., "Best Friends3" from "Best Friends")
	// Requires at least 3 characters in base name and base must not end with single letter + digit pattern
	noSpaceNumberRegex := regexp.MustCompile(`^(.{3,}[^\d\s])(\d+)$`)

	for _, album := range albums {
		// First, try the space-based pattern (highest confidence)
		matches := spaceNumberRegex.FindStringSubmatch(album.Name)
		if len(matches) == 3 {
			baseName := matches[1]
			if baseAlbum, exists := albumMap[baseName]; exists {
				pairs = append(pairs, AlbumPair{
					NumberedAlbum: album,
					BaseAlbum:     baseAlbum,
				})
				continue
			}
		}

		// Second, try digit extension pattern (e.g., "At the Beach 20211" -> "At the Beach 2021")
		matches = digitExtensionRegex.FindStringSubmatch(album.Name)
		if len(matches) == 3 {
			// Try removing the last digit to find a base album
			possibleBaseName := matches[1]
			if baseAlbum, exists := albumMap[possibleBaseName]; exists {
				// Additional validation: ensure the base name ends with digits
				// to avoid false positives like "Album A1" -> "Album A"
				if regexp.MustCompile(`\d$`).MatchString(possibleBaseName) {
					pairs = append(pairs, AlbumPair{
						NumberedAlbum: album,
						BaseAlbum:     baseAlbum,
					})
					continue
				}
			}
		}

		// Third, try no-space number pattern (e.g., "Best Friends3" -> "Best Friends")
		matches = noSpaceNumberRegex.FindStringSubmatch(album.Name)
		if len(matches) == 3 {
			baseName := matches[1]
			if baseAlbum, exists := albumMap[baseName]; exists {
				// Additional validation: avoid single letter bases like "Album A1" -> "Album A"
				if len(baseName) >= 3 && !regexp.MustCompile(`\s[A-Za-z]$`).MatchString(baseName) {
					pairs = append(pairs, AlbumPair{
						NumberedAlbum: album,
						BaseAlbum:     baseAlbum,
					})
				}
			}
		}
	}

	return pairs
}

func main() {
	var apiURL, apiKey string

	flag.StringVar(&apiURL, "api-url", "", "Immich API URL (required)")
	flag.StringVar(&apiKey, "api-key", "", "Immich API key (required)")
	flag.Parse()

	if apiURL == "" || apiKey == "" {
		fmt.Fprintf(os.Stderr, "Error: Both --api-url and --api-key are required\n")
		fmt.Fprintf(os.Stderr, "Usage: %s --api-url=<url> --api-key=<key>\n", os.Args[0])
		os.Exit(1)
	}

	client := NewImmichClient(apiURL, apiKey)

	fmt.Println("Retrieving albums from Immich...")
	albums, err := client.GetAlbums()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error retrieving albums: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Found %d albums\n", len(albums))

	pairs := findAlbumPairs(albums)
	if len(pairs) == 0 {
		fmt.Println("No album pairs found that need merging")
		return
	}

	fmt.Printf("Found %d album pair(s) to merge:\n", len(pairs))
	for _, pair := range pairs {
		fmt.Printf("  - '%s' -> '%s'\n", pair.NumberedAlbum.Name, pair.BaseAlbum.Name)
	}

	successCount := 0
	for i, pair := range pairs {
		fmt.Printf("\n[%d/%d] Processing pair: '%s' -> '%s'\n",
			i+1, len(pairs), pair.NumberedAlbum.Name, pair.BaseAlbum.Name)

		// Get assets from the numbered album
		fmt.Printf("Retrieving assets from '%s'...\n", pair.NumberedAlbum.Name)
		albumDetails, err := client.GetAlbumDetails(pair.NumberedAlbum.ID)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error retrieving album details for '%s': %v\n",
				pair.NumberedAlbum.Name, err)
			continue
		}

		if len(albumDetails.Assets) == 0 {
			fmt.Printf("No assets found in '%s', skipping merge but will still delete the album\n",
				pair.NumberedAlbum.Name)
		} else {
			// Extract asset IDs
			assetIDs := make([]string, len(albumDetails.Assets))
			for j, asset := range albumDetails.Assets {
				assetIDs[j] = asset.ID
			}

			fmt.Printf("Moving %d asset(s) from '%s' to '%s'...\n",
				len(assetIDs), pair.NumberedAlbum.Name, pair.BaseAlbum.Name)

			// Merge assets
			if err := client.MergeAssets(pair.BaseAlbum.ID, assetIDs); err != nil {
				fmt.Fprintf(os.Stderr, "Error merging assets: %v\n", err)
				continue
			}

			fmt.Printf("Successfully moved %d asset(s)\n", len(assetIDs))
		}

		// Delete the numbered album
		fmt.Printf("Deleting album '%s'...\n", pair.NumberedAlbum.Name)
		if err := client.DeleteAlbum(pair.NumberedAlbum.ID); err != nil {
			fmt.Fprintf(os.Stderr, "Error deleting album '%s': %v\n",
				pair.NumberedAlbum.Name, err)
			continue
		}

		fmt.Printf("Successfully deleted album '%s'\n", pair.NumberedAlbum.Name)
		successCount++
	}

	fmt.Printf("\n=== Summary ===\n")
	fmt.Printf("Successfully processed %d out of %d album pair(s)\n", successCount, len(pairs))

	if successCount == len(pairs) {
		fmt.Println("All album pairs were successfully merged and deleted!")
	} else {
		failureCount := len(pairs) - successCount
		fmt.Printf("%d album pair(s) failed to process completely\n", failureCount)
		os.Exit(1)
	}
}
