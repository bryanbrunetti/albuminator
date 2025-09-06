package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNewImmichClient(t *testing.T) {
	tests := []struct {
		name        string
		baseURL     string
		apiKey      string
		expectedURL string
	}{
		{
			name:        "URL with trailing slash",
			baseURL:     "https://immich.example.com/api/",
			apiKey:      "test-key",
			expectedURL: "https://immich.example.com/api",
		},
		{
			name:        "URL without trailing slash",
			baseURL:     "https://immich.example.com/api",
			apiKey:      "test-key",
			expectedURL: "https://immich.example.com/api",
		},
		{
			name:        "URL with multiple trailing slashes",
			baseURL:     "https://immich.example.com/api///",
			apiKey:      "test-key",
			expectedURL: "https://immich.example.com/api//",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := NewImmichClient(tt.baseURL, tt.apiKey)
			if client.BaseURL != tt.expectedURL {
				t.Errorf("NewImmichClient() BaseURL = %v, want %v", client.BaseURL, tt.expectedURL)
			}
			if client.APIKey != tt.apiKey {
				t.Errorf("NewImmichClient() APIKey = %v, want %v", client.APIKey, tt.apiKey)
			}
		})
	}
}

func TestIsImageOrVideo(t *testing.T) {
	tests := []struct {
		filename string
		expected bool
	}{
		// Image formats
		{"photo.jpg", true},
		{"photo.JPEG", true},
		{"image.png", true},
		{"animation.gif", true},
		{"bitmap.bmp", true},
		{"photo.heic", true},
		{"raw.cr2", true},
		{"raw.nef", true},
		{"raw.arw", true},
		{"raw.dng", true},

		// Video formats
		{"video.mp4", true},
		{"movie.avi", true},
		{"clip.mov", true},
		{"video.mkv", true},
		{"stream.webm", true},
		{"mobile.3gp", true},

		// Unsupported formats
		{"document.txt", false},
		{"document.pdf", false},
		{"data.json", false},
		{"readme.md", false},
		{"noextension", false},
		{"", false},
		{"file.", false},

		// Edge cases
		{"file.JPG", true},           // uppercase
		{"file.Mp4", true},           // mixed case
		{"image.jpeg.backup", false}, // multiple extensions
		{".jpg", true},               // starts with dot
	}

	for _, tt := range tests {
		t.Run(tt.filename, func(t *testing.T) {
			result := isImageOrVideo(tt.filename)
			if result != tt.expected {
				t.Errorf("isImageOrVideo(%s) = %v, want %v", tt.filename, result, tt.expected)
			}
		})
	}
}

func TestImmichClientMakeRequest(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Check headers
		if r.Header.Get("x-api-key") != "test-key" {
			t.Errorf("Expected x-api-key header to be 'test-key', got '%s'", r.Header.Get("x-api-key"))
		}
		if r.Header.Get("Content-Type") != "application/json" {
			t.Errorf("Expected Content-Type header to be 'application/json', got '%s'", r.Header.Get("Content-Type"))
		}
		if r.Header.Get("Accept") != "application/json" {
			t.Errorf("Expected Accept header to be 'application/json', got '%s'", r.Header.Get("Accept"))
		}

		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status": "ok"}`))
	}))
	defer server.Close()

	client := NewImmichClient(server.URL, "test-key")

	resp, err := client.makeRequest("GET", "/test", nil)
	if err != nil {
		t.Errorf("makeRequest() error = %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status code 200, got %d", resp.StatusCode)
	}
}

func TestImmichClientGetUserInfo(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/users/me" {
			t.Errorf("Expected path '/users/me', got '%s'", r.URL.Path)
		}
		if r.Method != "GET" {
			t.Errorf("Expected GET method, got '%s'", r.Method)
		}

		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"id": "user123", "email": "test@example.com", "name": "Test User"}`))
	}))
	defer server.Close()

	client := NewImmichClient(server.URL, "test-key")

	user, err := client.GetUserInfo()
	if err != nil {
		t.Errorf("GetUserInfo() error = %v", err)
	}

	if user.ID != "user123" {
		t.Errorf("Expected user ID 'user123', got '%s'", user.ID)
	}
	if user.Email != "test@example.com" {
		t.Errorf("Expected email 'test@example.com', got '%s'", user.Email)
	}
	if user.Name != "Test User" {
		t.Errorf("Expected name 'Test User', got '%s'", user.Name)
	}
}

func TestImmichClientGetAlbums(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/albums" {
			t.Errorf("Expected path '/albums', got '%s'", r.URL.Path)
		}
		if r.Method != "GET" {
			t.Errorf("Expected GET method, got '%s'", r.Method)
		}

		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`[{"id": "album1", "albumName": "Vacation"}, {"id": "album2", "albumName": "Family"}]`))
	}))
	defer server.Close()

	client := NewImmichClient(server.URL, "test-key")

	albums, err := client.GetAlbums()
	if err != nil {
		t.Errorf("GetAlbums() error = %v", err)
	}

	if len(albums) != 2 {
		t.Errorf("Expected 2 albums, got %d", len(albums))
	}

	if albums[0].ID != "album1" || albums[0].Name != "Vacation" {
		t.Errorf("Expected first album to be {album1, Vacation}, got {%s, %s}", albums[0].ID, albums[0].Name)
	}
}

func TestImmichClientSearchAsset(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/search/metadata" {
			t.Errorf("Expected path '/search/metadata', got '%s'", r.URL.Path)
		}
		if r.Method != "POST" {
			t.Errorf("Expected POST method, got '%s'", r.Method)
		}

		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"assets": {"items": [{"id": "asset123", "originalPath": "/test/photo.jpg"}], "count": 1}}`))
	}))
	defer server.Close()

	client := NewImmichClient(server.URL, "test-key")

	assetID, err := client.SearchAsset("/test/photo.jpg")
	if err != nil {
		t.Errorf("SearchAsset() error = %v", err)
	}

	if assetID != "asset123" {
		t.Errorf("Expected asset ID 'asset123', got '%s'", assetID)
	}
}

func TestImmichClientSearchAssetNotFound(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"assets": {"items": [], "count": 0}}`))
	}))
	defer server.Close()

	client := NewImmichClient(server.URL, "test-key")

	_, err := client.SearchAsset("/test/nonexistent.jpg")
	if err == nil {
		t.Error("Expected error for non-existent asset, got nil")
	}

	if !strings.Contains(err.Error(), "asset not found") {
		t.Errorf("Expected 'asset not found' error, got '%s'", err.Error())
	}
}

func TestImmichClientCreateAlbum(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/albums" {
			t.Errorf("Expected path '/albums', got '%s'", r.URL.Path)
		}
		if r.Method != "POST" {
			t.Errorf("Expected POST method, got '%s'", r.Method)
		}

		w.WriteHeader(http.StatusCreated)
		w.Write([]byte(`{"id": "newalbum123"}`))
	}))
	defer server.Close()

	client := NewImmichClient(server.URL, "test-key")

	err := client.CreateAlbum("Test Album", []string{"asset1", "asset2"})
	if err != nil {
		t.Errorf("CreateAlbum() error = %v", err)
	}
}

func TestImmichClientAddAssetsToAlbum(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		expectedPath := "/albums/album123/assets"
		if r.URL.Path != expectedPath {
			t.Errorf("Expected path '%s', got '%s'", expectedPath, r.URL.Path)
		}
		if r.Method != "PUT" {
			t.Errorf("Expected PUT method, got '%s'", r.Method)
		}

		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"success": true}`))
	}))
	defer server.Close()

	client := NewImmichClient(server.URL, "test-key")

	err := client.AddAssetsToAlbum("album123", []string{"asset1", "asset2"})
	if err != nil {
		t.Errorf("AddAssetsToAlbum() error = %v", err)
	}
}

func TestProcessDirectoryIntegration(t *testing.T) {
	// Create a temporary directory structure for testing
	tempDir, err := os.MkdirTemp("", "albuminator_test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// Create test directory structure:
	// tempDir/
	//   album1/
	//     photo1.jpg
	//     photo2.png
	//   album2/
	//     video1.mp4
	//     subfolder/
	//       photo3.jpg
	//   photo_root.jpg (should be skipped)

	album1Dir := filepath.Join(tempDir, "album1")
	album2Dir := filepath.Join(tempDir, "album2")
	subfolderDir := filepath.Join(album2Dir, "subfolder")

	os.MkdirAll(album1Dir, 0755)
	os.MkdirAll(subfolderDir, 0755)

	// Create test files
	testFiles := []string{
		filepath.Join(album1Dir, "photo1.jpg"),
		filepath.Join(album1Dir, "photo2.png"),
		filepath.Join(album2Dir, "video1.mp4"),
		filepath.Join(subfolderDir, "photo3.jpg"),
		filepath.Join(tempDir, "photo_root.jpg"), // This should be skipped
	}

	for _, file := range testFiles {
		f, err := os.Create(file)
		if err != nil {
			t.Fatalf("Failed to create test file %s: %v", file, err)
		}
		f.Close()
	}

	// Mock Immich server
	requestCount := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestCount++
		if r.URL.Path == "/search/metadata" && r.Method == "POST" {
			// Return different asset IDs based on request count
			assetID := "asset" + string(rune('0'+requestCount))
			response := `{"assets": {"items": [{"id": "` + assetID + `", "originalPath": "test"}], "count": 1}}`
			w.WriteHeader(http.StatusOK)
			w.Write([]byte(response))
		} else {
			w.WriteHeader(http.StatusOK)
			w.Write([]byte(`{"status": "ok"}`))
		}
	}))
	defer server.Close()

	client := NewImmichClient(server.URL, "test-key")
	albumAssets := make(map[string][]string)

	err = processDirectory(tempDir, tempDir, albumAssets, client)
	if err != nil {
		t.Errorf("processDirectory() error = %v", err)
	}

	// Check that we found the expected albums
	expectedAlbums := []string{"album1", "album2"}
	if len(albumAssets) != len(expectedAlbums) {
		t.Errorf("Expected %d albums, got %d", len(expectedAlbums), len(albumAssets))
	}

	for _, albumName := range expectedAlbums {
		if _, exists := albumAssets[albumName]; !exists {
			t.Errorf("Expected album '%s' not found", albumName)
		}
	}

	// album1 should have 2 assets (photo1.jpg, photo2.png)
	if len(albumAssets["album1"]) != 2 {
		t.Errorf("Expected album1 to have 2 assets, got %d", len(albumAssets["album1"]))
	}

	// album2 should have 2 assets (video1.mp4, subfolder/photo3.jpg)
	if len(albumAssets["album2"]) != 2 {
		t.Errorf("Expected album2 to have 2 assets, got %d", len(albumAssets["album2"]))
	}

	// Verify that root level photo was skipped (not in any album)
	for albumName, assets := range albumAssets {
		for _, assetID := range assets {
			if strings.Contains(assetID, "photo_root") {
				t.Errorf("Root level photo should have been skipped, but found in album '%s'", albumName)
			}
		}
	}
}

func TestErrorHandling(t *testing.T) {
	// Test API error responses
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		w.Write([]byte(`{"error": "Invalid API key"}`))
	}))
	defer server.Close()

	client := NewImmichClient(server.URL, "test-key")

	// Test GetUserInfo error
	_, err := client.GetUserInfo()
	if err == nil {
		t.Error("Expected error for unauthorized request, got nil")
	}
	if !strings.Contains(err.Error(), "401") {
		t.Errorf("Expected 401 error, got: %s", err.Error())
	}

	// Test GetAlbums error
	_, err = client.GetAlbums()
	if err == nil {
		t.Error("Expected error for unauthorized request, got nil")
	}

	// Test SearchAsset error
	_, err = client.SearchAsset("/test/photo.jpg")
	if err == nil {
		t.Error("Expected error for unauthorized request, got nil")
	}

	// Test CreateAlbum error
	err = client.CreateAlbum("Test", []string{"asset1"})
	if err == nil {
		t.Error("Expected error for unauthorized request, got nil")
	}

	// Test AddAssetsToAlbum error
	err = client.AddAssetsToAlbum("album123", []string{"asset1"})
	if err == nil {
		t.Error("Expected error for unauthorized request, got nil")
	}
}

func TestProcessDirectoryWithInvalidPath(t *testing.T) {
	client := NewImmichClient("http://test.com", "test-key")
	albumAssets := make(map[string][]string)

	err := processDirectory("/nonexistent/path", "/nonexistent", albumAssets, client)
	if err == nil {
		t.Error("Expected error for nonexistent directory, got nil")
	}
}

func TestPathHandling(t *testing.T) {
	// Test various path formats
	tempDir, err := os.MkdirTemp("", "path_test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// Create a nested structure
	nestedDir := filepath.Join(tempDir, "album", "subdir")
	os.MkdirAll(nestedDir, 0755)

	testFile := filepath.Join(nestedDir, "test.jpg")
	f, err := os.Create(testFile)
	if err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}
	f.Close()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"assets": {"items": [{"id": "asset123", "originalPath": "test"}], "count": 1}}`))
	}))
	defer server.Close()

	client := NewImmichClient(server.URL, "test-key")
	albumAssets := make(map[string][]string)

	err = processDirectory(tempDir, tempDir, albumAssets, client)
	if err != nil {
		t.Errorf("processDirectory() error = %v", err)
	}

	// Should create an album named "album" (top-level subdirectory)
	if _, exists := albumAssets["album"]; !exists {
		t.Error("Expected album 'album' to be created")
	}

	if len(albumAssets["album"]) != 1 {
		t.Errorf("Expected 1 asset in album, got %d", len(albumAssets["album"]))
	}
}
