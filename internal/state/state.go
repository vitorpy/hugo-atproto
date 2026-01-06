package state

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// State represents the publication state
type State struct {
	Version  string              `json:"version"`
	LastSync time.Time           `json:"last_sync"`
	Posts    map[string]PostMeta `json:"posts"`
}

// PostMeta represents metadata about a published post
type PostMeta struct {
	URI         string    `json:"uri"`
	CID         string    `json:"cid"`
	Hash        string    `json:"hash"`
	PublishedAt time.Time `json:"published_at"`
	ModifiedAt  time.Time `json:"modified_at"`
}

// Manager manages the state file
type Manager struct {
	filePath string
	state    *State
}

// New creates a new state manager
func New(filePath string) *Manager {
	return &Manager{
		filePath: filePath,
		state: &State{
			Version: "1.0",
			Posts:   make(map[string]PostMeta),
		},
	}
}

// Load loads the state from file
func (m *Manager) Load() error {
	// If file doesn't exist, start with empty state
	if _, err := os.Stat(m.filePath); os.IsNotExist(err) {
		return nil
	}

	data, err := os.ReadFile(m.filePath)
	if err != nil {
		return fmt.Errorf("failed to read state file: %w", err)
	}

	if err := json.Unmarshal(data, &m.state); err != nil {
		return fmt.Errorf("failed to unmarshal state: %w", err)
	}

	// Initialize Posts map if nil
	if m.state.Posts == nil {
		m.state.Posts = make(map[string]PostMeta)
	}

	return nil
}

// Save saves the state to file atomically
func (m *Manager) Save() error {
	// Update last sync time
	m.state.LastSync = time.Now()

	// Marshal state to JSON
	data, err := json.MarshalIndent(m.state, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal state: %w", err)
	}

	// Ensure directory exists
	dir := filepath.Dir(m.filePath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}

	// Write to temporary file first (atomic write)
	tmpPath := m.filePath + ".tmp"
	if err := os.WriteFile(tmpPath, data, 0644); err != nil {
		return fmt.Errorf("failed to write temp file: %w", err)
	}

	// Atomic rename
	if err := os.Rename(tmpPath, m.filePath); err != nil {
		return fmt.Errorf("failed to rename file: %w", err)
	}

	return nil
}

// Get retrieves metadata for a post
func (m *Manager) Get(path string) (PostMeta, bool) {
	meta, exists := m.state.Posts[path]
	return meta, exists
}

// Set updates metadata for a post
func (m *Manager) Set(path string, meta PostMeta) {
	m.state.Posts[path] = meta
}

// Delete removes a post from state
func (m *Manager) Delete(path string) {
	delete(m.state.Posts, path)
}

// NeedsPublish checks if a post needs to be published
// Returns true if the post is new or has been modified
func (m *Manager) NeedsPublish(path string, currentHash string) bool {
	meta, exists := m.state.Posts[path]
	if !exists {
		return true // New post
	}

	// Check if hash has changed
	return meta.Hash != currentHash
}

// HashFile computes the SHA256 hash of a file
func HashFile(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("failed to read file: %w", err)
	}

	hash := sha256.Sum256(data)
	return hex.EncodeToString(hash[:]), nil
}

// HashBytes computes the SHA256 hash of bytes
func HashBytes(data []byte) string {
	hash := sha256.Sum256(data)
	return hex.EncodeToString(hash[:])
}

// GetAllPosts returns all tracked posts
func (m *Manager) GetAllPosts() map[string]PostMeta {
	return m.state.Posts
}

// GetStats returns publication statistics
func (m *Manager) GetStats() (total int, lastSync time.Time) {
	return len(m.state.Posts), m.state.LastSync
}
