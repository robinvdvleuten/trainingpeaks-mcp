// Package session provides authentication mechanisms for the TrainingPeaks API.
package session

import (
	"encoding/json"
	"os"

	"golang.org/x/oauth2"
)

// TokenStore provides persistent storage for OAuth2 tokens.
type TokenStore interface {
	// Load retrieves a token from storage.
	// Returns an error if no token exists or the token is invalid.
	Load() (*oauth2.Token, error)

	// Save persists a token to storage.
	Save(token *oauth2.Token) error
}

// FileTokenStore stores tokens in a JSON file.
type FileTokenStore struct {
	path string
}

// NewFileTokenStore creates a FileTokenStore.
// If path is empty, defaults to ".session.json" in the current working directory.
func NewFileTokenStore(path string) *FileTokenStore {
	if path == "" {
		path = ".session.json"
	}
	return &FileTokenStore{path: path}
}

// Load reads a token from the file.
// Returns an error if the file doesn't exist or contains invalid JSON.
func (f *FileTokenStore) Load() (*oauth2.Token, error) {
	data, err := os.ReadFile(f.path)
	if err != nil {
		return nil, err
	}

	var token oauth2.Token
	if err := json.Unmarshal(data, &token); err != nil {
		return nil, err
	}

	return &token, nil
}

// Save writes a token to the file with restricted permissions (0600).
// Uses atomic write (temp file + rename) to prevent corruption.
func (f *FileTokenStore) Save(token *oauth2.Token) error {
	data, err := json.MarshalIndent(token, "", "  ")
	if err != nil {
		return err
	}

	// Atomic write: write to temp file, then rename
	tmp := f.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0600); err != nil {
		return err
	}

	return os.Rename(tmp, f.path)
}
