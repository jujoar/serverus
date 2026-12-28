// Package providers adapts external song sources behind a common interface.
package providers

import (
	"context"
	"slices"
	"strings"
)

// SearchResult is one song offered by a provider.
type SearchResult struct {
	ProviderID     string `json:"provider_id"`
	ProviderSongID string `json:"provider_song_id"`
	Title          string `json:"title"`
	Artist         string `json:"artist"`
	Album          string `json:"album"`
	Genre          string `json:"genre"`
	Year           string `json:"year"` // free text upstream
	Charter        string `json:"charter"`
	HasVideo       bool   `json:"has_video"`
	DurationMS     int    `json:"duration_ms"`
	// MissingDifficulties says whether 5-fret Guitar or Bass lacks a level that
	// could be generated; nil if the provider does not tell.
	MissingDifficulties *bool `json:"missing_difficulties,omitempty"`
}

// ProgressFunc receives download progress from 0 to 100.
type ProgressFunc func(percent int)

// SongProvider is an external song source for a single game.
type SongProvider interface {
	GameID() string
	ProviderID() string
	Search(ctx context.Context, query string, page int) ([]SearchResult, error)
	Download(ctx context.Context, providerSongID, destDir string, onProgress ProgressFunc) (savedPath string, err error)
}

type registryKey struct{ gameID, providerID string }

// Registry looks up providers by game. Register everything at startup;
// it is not safe to register concurrently with lookups.
type Registry struct {
	providers map[registryKey]SongProvider
}

// NewRegistry returns an empty registry.
func NewRegistry() *Registry {
	return &Registry{providers: map[registryKey]SongProvider{}}
}

// Register adds p, replacing any provider with the same game and provider ID.
func (r *Registry) Register(p SongProvider) {
	r.providers[registryKey{p.GameID(), p.ProviderID()}] = p
}

// Get returns the provider for (gameID, providerID).
func (r *Registry) Get(gameID, providerID string) (SongProvider, bool) {
	p, ok := r.providers[registryKey{gameID, providerID}]
	return p, ok
}

// List returns the providers for gameID, sorted by provider ID.
func (r *Registry) List(gameID string) []SongProvider {
	var list []SongProvider
	for key, p := range r.providers {
		if key.gameID == gameID {
			list = append(list, p)
		}
	}
	slices.SortFunc(list, func(a, b SongProvider) int {
		return strings.Compare(a.ProviderID(), b.ProviderID())
	})
	return list
}
