package main

import (
	"reflect"
	"testing"
)

func TestFindAlbumPairs(t *testing.T) {
	tests := []struct {
		name     string
		albums   []Album
		expected []AlbumPair
	}{
		{
			name: "simple numbered album pair",
			albums: []Album{
				{ID: "1", Name: "Vacation"},
				{ID: "2", Name: "Vacation 1"},
			},
			expected: []AlbumPair{
				{
					NumberedAlbum: Album{ID: "2", Name: "Vacation 1"},
					BaseAlbum:     Album{ID: "1", Name: "Vacation"},
				},
			},
		},
		{
			name: "multiple numbered albums for same base",
			albums: []Album{
				{ID: "1", Name: "Trip"},
				{ID: "2", Name: "Trip 1"},
				{ID: "3", Name: "Trip 2"},
				{ID: "4", Name: "Trip 10"},
			},
			expected: []AlbumPair{
				{
					NumberedAlbum: Album{ID: "2", Name: "Trip 1"},
					BaseAlbum:     Album{ID: "1", Name: "Trip"},
				},
				{
					NumberedAlbum: Album{ID: "3", Name: "Trip 2"},
					BaseAlbum:     Album{ID: "1", Name: "Trip"},
				},
				{
					NumberedAlbum: Album{ID: "4", Name: "Trip 10"},
					BaseAlbum:     Album{ID: "1", Name: "Trip"},
				},
			},
		},
		{
			name: "numbered album without base album",
			albums: []Album{
				{ID: "1", Name: "Vacation 1"},
				{ID: "2", Name: "Beach"},
			},
			expected: []AlbumPair{},
		},
		{
			name: "base album without numbered album",
			albums: []Album{
				{ID: "1", Name: "Vacation"},
				{ID: "2", Name: "Beach"},
			},
			expected: []AlbumPair{},
		},
		{
			name: "complex album names with numbers",
			albums: []Album{
				{ID: "1", Name: "Summer Trip 2023"},
				{ID: "2", Name: "Summer Trip 2023 1"},
				{ID: "3", Name: "Summer Trip 2023 2"},
				{ID: "4", Name: "Wedding Photos"},
				{ID: "5", Name: "Wedding Photos 5"},
			},
			expected: []AlbumPair{
				{
					NumberedAlbum: Album{ID: "2", Name: "Summer Trip 2023 1"},
					BaseAlbum:     Album{ID: "1", Name: "Summer Trip 2023"},
				},
				{
					NumberedAlbum: Album{ID: "3", Name: "Summer Trip 2023 2"},
					BaseAlbum:     Album{ID: "1", Name: "Summer Trip 2023"},
				},
				{
					NumberedAlbum: Album{ID: "5", Name: "Wedding Photos 5"},
					BaseAlbum:     Album{ID: "4", Name: "Wedding Photos"},
				},
			},
		},
		{
			name: "digit extension pattern - user's example",
			albums: []Album{
				{ID: "1", Name: "At the Beach 2021"},
				{ID: "2", Name: "At the Beach 20211"},
			},
			expected: []AlbumPair{
				{
					NumberedAlbum: Album{ID: "2", Name: "At the Beach 20211"},
					BaseAlbum:     Album{ID: "1", Name: "At the Beach 2021"},
				},
			},
		},
		{
			name: "digit extension with multiple variants",
			albums: []Album{
				{ID: "1", Name: "Vacation 2023"},
				{ID: "2", Name: "Vacation 20231"},
				{ID: "3", Name: "Vacation 20232"},
				{ID: "4", Name: "Trip 2022"},
				{ID: "5", Name: "Trip 20221"},
			},
			expected: []AlbumPair{
				{
					NumberedAlbum: Album{ID: "2", Name: "Vacation 20231"},
					BaseAlbum:     Album{ID: "1", Name: "Vacation 2023"},
				},
				{
					NumberedAlbum: Album{ID: "3", Name: "Vacation 20232"},
					BaseAlbum:     Album{ID: "1", Name: "Vacation 2023"},
				},
				{
					NumberedAlbum: Album{ID: "5", Name: "Trip 20221"},
					BaseAlbum:     Album{ID: "4", Name: "Trip 2022"},
				},
			},
		},
		{
			name: "digit extension false positives avoided",
			albums: []Album{
				{ID: "1", Name: "Album A"},
				{ID: "2", Name: "Album A1"}, // Should not match - base doesn't end with digit
				{ID: "3", Name: "Photos 2021"},
				{ID: "4", Name: "Photos 2022"}, // Should not match - legitimate different year
			},
			expected: []AlbumPair{},
		},
		{
			name: "mixed space and digit extension patterns",
			albums: []Album{
				{ID: "1", Name: "Family"},
				{ID: "2", Name: "Family 1"}, // Space pattern
				{ID: "3", Name: "Beach 2021"},
				{ID: "4", Name: "Beach 20211"}, // Digit extension pattern
				{ID: "5", Name: "Work 2022"},
				{ID: "6", Name: "Work 2022 1"}, // Space pattern
			},
			expected: []AlbumPair{
				{
					NumberedAlbum: Album{ID: "2", Name: "Family 1"},
					BaseAlbum:     Album{ID: "1", Name: "Family"},
				},
				{
					NumberedAlbum: Album{ID: "4", Name: "Beach 20211"},
					BaseAlbum:     Album{ID: "3", Name: "Beach 2021"},
				},
				{
					NumberedAlbum: Album{ID: "6", Name: "Work 2022 1"},
					BaseAlbum:     Album{ID: "5", Name: "Work 2022"},
				},
			},
		},
		{
			name: "no-space number pattern - user's example",
			albums: []Album{
				{ID: "1", Name: "Best Friends Over the Years"},
				{ID: "2", Name: "Best Friends Over the Years1"},
				{ID: "3", Name: "Best Friends Over the Years2"},
				{ID: "4", Name: "Best Friends Over the Years3"},
			},
			expected: []AlbumPair{
				{
					NumberedAlbum: Album{ID: "2", Name: "Best Friends Over the Years1"},
					BaseAlbum:     Album{ID: "1", Name: "Best Friends Over the Years"},
				},
				{
					NumberedAlbum: Album{ID: "3", Name: "Best Friends Over the Years2"},
					BaseAlbum:     Album{ID: "1", Name: "Best Friends Over the Years"},
				},
				{
					NumberedAlbum: Album{ID: "4", Name: "Best Friends Over the Years3"},
					BaseAlbum:     Album{ID: "1", Name: "Best Friends Over the Years"},
				},
			},
		},
		{
			name: "no-space number pattern - multiple scenarios",
			albums: []Album{
				{ID: "1", Name: "Vacation"},
				{ID: "2", Name: "Vacation2"},
				{ID: "3", Name: "Vacation10"},
				{ID: "4", Name: "Work Photos"},
				{ID: "5", Name: "Work Photos5"},
				{ID: "6", Name: "Family"},
				{ID: "7", Name: "Family123"},
			},
			expected: []AlbumPair{
				{
					NumberedAlbum: Album{ID: "2", Name: "Vacation2"},
					BaseAlbum:     Album{ID: "1", Name: "Vacation"},
				},
				{
					NumberedAlbum: Album{ID: "3", Name: "Vacation10"},
					BaseAlbum:     Album{ID: "1", Name: "Vacation"},
				},
				{
					NumberedAlbum: Album{ID: "5", Name: "Work Photos5"},
					BaseAlbum:     Album{ID: "4", Name: "Work Photos"},
				},
				{
					NumberedAlbum: Album{ID: "7", Name: "Family123"},
					BaseAlbum:     Album{ID: "6", Name: "Family"},
				},
			},
		},
		{
			name: "mixed patterns - space, digit extension, and no-space",
			albums: []Album{
				{ID: "1", Name: "Trip"},
				{ID: "2", Name: "Trip 1"}, // Space pattern
				{ID: "3", Name: "Trip2"},  // No-space pattern
				{ID: "4", Name: "Beach 2021"},
				{ID: "5", Name: "Beach 20211"}, // Digit extension pattern
				{ID: "6", Name: "Beach 20212"}, // Digit extension pattern
				{ID: "7", Name: "Vacation"},
				{ID: "8", Name: "Vacation5"}, // No-space pattern
			},
			expected: []AlbumPair{
				{
					NumberedAlbum: Album{ID: "2", Name: "Trip 1"},
					BaseAlbum:     Album{ID: "1", Name: "Trip"},
				},
				{
					NumberedAlbum: Album{ID: "3", Name: "Trip2"},
					BaseAlbum:     Album{ID: "1", Name: "Trip"},
				},
				{
					NumberedAlbum: Album{ID: "5", Name: "Beach 20211"},
					BaseAlbum:     Album{ID: "4", Name: "Beach 2021"},
				},
				{
					NumberedAlbum: Album{ID: "6", Name: "Beach 20212"},
					BaseAlbum:     Album{ID: "4", Name: "Beach 2021"},
				},
				{
					NumberedAlbum: Album{ID: "8", Name: "Vacation5"},
					BaseAlbum:     Album{ID: "7", Name: "Vacation"},
				},
			},
		},
		{
			name: "albums with numbers but not at the end",
			albums: []Album{
				{ID: "1", Name: "2023 Vacation"},
				{ID: "2", Name: "2023 Vacation Extra"},
				{ID: "3", Name: "Photos 123 More"},
			},
			expected: []AlbumPair{},
		},
		{
			name: "mixed scenarios",
			albums: []Album{
				{ID: "1", Name: "Family"},
				{ID: "2", Name: "Family 1"},
				{ID: "3", Name: "Work"},
				{ID: "4", Name: "Work 2"},
				{ID: "5", Name: "Pets 1"}, // No base "Pets" album
				{ID: "6", Name: "Random"},
			},
			expected: []AlbumPair{
				{
					NumberedAlbum: Album{ID: "2", Name: "Family 1"},
					BaseAlbum:     Album{ID: "1", Name: "Family"},
				},
				{
					NumberedAlbum: Album{ID: "4", Name: "Work 2"},
					BaseAlbum:     Album{ID: "3", Name: "Work"},
				},
			},
		},
		{
			name:     "empty album list",
			albums:   []Album{},
			expected: []AlbumPair{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := findAlbumPairs(tt.albums)

			// Handle comparison of empty slices
			if len(result) == 0 && len(tt.expected) == 0 {
				return // Both are empty, test passes
			}

			if !reflect.DeepEqual(result, tt.expected) {
				t.Errorf("findAlbumPairs() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestAlbumPairMatchingEdgeCases(t *testing.T) {
	tests := []struct {
		name        string
		albumName   string
		shouldMatch bool
		baseName    string
	}{
		{
			name:        "single digit",
			albumName:   "Test 1",
			shouldMatch: true,
			baseName:    "Test",
		},
		{
			name:        "multiple digits",
			albumName:   "Test 123",
			shouldMatch: true,
			baseName:    "Test",
		},
		{
			name:        "no space before number",
			albumName:   "Test1",
			shouldMatch: false,
			baseName:    "",
		},
		{
			name:        "number at start",
			albumName:   "1 Test",
			shouldMatch: false,
			baseName:    "",
		},
		{
			name:        "number in middle",
			albumName:   "Test 1 More",
			shouldMatch: false,
			baseName:    "",
		},
		{
			name:        "just a number",
			albumName:   "123",
			shouldMatch: false,
			baseName:    "",
		},
		{
			name:        "empty string",
			albumName:   "",
			shouldMatch: false,
			baseName:    "",
		},
		{
			name:        "leading zero",
			albumName:   "Test 01",
			shouldMatch: true,
			baseName:    "Test",
		},
		{
			name:        "digit extension - should match",
			albumName:   "Beach 20211",
			shouldMatch: true,
			baseName:    "Beach 2021",
		},
		{
			name:        "digit extension - multiple digits",
			albumName:   "Trip 202312",
			shouldMatch: true,
			baseName:    "Trip 20231",
		},
		{
			name:        "digit extension - false positive avoided",
			albumName:   "Album A1",
			shouldMatch: false,
			baseName:    "Album A",
		},
		{
			name:        "digit extension - base doesn't exist",
			albumName:   "Missing 20211",
			shouldMatch: false,
			baseName:    "",
		},
		{
			name:        "no-space number - should match",
			albumName:   "Best Friends3",
			shouldMatch: true,
			baseName:    "Best Friends",
		},
		{
			name:        "no-space number - multi-digit",
			albumName:   "Vacation123",
			shouldMatch: true,
			baseName:    "Vacation",
		},
		{
			name:        "no-space number - base doesn't exist",
			albumName:   "Missing5",
			shouldMatch: false,
			baseName:    "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create a minimal album list to test the matching
			albums := []Album{
				{ID: "test", Name: tt.albumName},
			}

			if tt.shouldMatch {
				// Add the expected base album
				albums = append(albums, Album{ID: "base", Name: tt.baseName})
			}

			pairs := findAlbumPairs(albums)

			if tt.shouldMatch {
				if len(pairs) != 1 {
					t.Errorf("Expected 1 pair for '%s', got %d", tt.albumName, len(pairs))
				} else if pairs[0].BaseAlbum.Name != tt.baseName {
					t.Errorf("Expected base name '%s', got '%s'", tt.baseName, pairs[0].BaseAlbum.Name)
				}
			} else {
				if len(pairs) != 0 {
					t.Errorf("Expected 0 pairs for '%s', got %d", tt.albumName, len(pairs))
				}
			}
		})
	}
}

func TestNewImmichClient(t *testing.T) {
	tests := []struct {
		name     string
		baseURL  string
		apiKey   string
		expected string
	}{
		{
			name:     "URL with trailing slash",
			baseURL:  "https://immich.example.com/api/",
			apiKey:   "test-key",
			expected: "https://immich.example.com/api",
		},
		{
			name:     "URL without trailing slash",
			baseURL:  "https://immich.example.com/api",
			apiKey:   "test-key",
			expected: "https://immich.example.com/api",
		},
		{
			name:     "URL with multiple trailing slashes",
			baseURL:  "https://immich.example.com/api///",
			apiKey:   "test-key",
			expected: "https://immich.example.com/api//",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := NewImmichClient(tt.baseURL, tt.apiKey)

			if client.BaseURL != tt.expected {
				t.Errorf("NewImmichClient().BaseURL = %v, want %v", client.BaseURL, tt.expected)
			}

			if client.APIKey != tt.apiKey {
				t.Errorf("NewImmichClient().APIKey = %v, want %v", client.APIKey, tt.apiKey)
			}

			if client.Client == nil {
				t.Error("NewImmichClient().Client should not be nil")
			}
		})
	}
}
