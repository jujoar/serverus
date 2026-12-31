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
	AlbumArtURL    string `json:"album_art_url,omitempty"`
	DurationMS     int    `json:"duration_ms,omitempty"` // audio length
	OffsetMS       int    `json:"offset_ms,omitempty"`
	// PreviewStartMS is where the charter put the preview; 0 if unset.
	PreviewStartMS int    `json:"preview_start_ms,omitempty"`
	ModifiedAt     string `json:"modified_at,omitempty"` // RFC 3339
	// Instruments is empty if the provider does not tell what is charted.
	Instruments []Instrument `json:"instruments,omitempty"`
	Features    Features     `json:"features"`
	// MissingDifficulties says whether 5-fret Guitar or Bass lacks a level that
	// could be generated; nil if the provider does not tell.
	MissingDifficulties *bool `json:"missing_difficulties,omitempty"`
	// DirectDownload says the chart can be fetched without a person; see
	// package resolve. DownloadHost names where it is, such as "MEGA".
	DirectDownload bool   `json:"direct_download"`
	DownloadHost   string `json:"download_host,omitempty"`
	// ManualFormat is why a person has to fetch it even from a direct host, such
	// as ".rar". ExternalURL is where they can.
	ManualFormat string `json:"manual_format,omitempty"`
	ExternalURL  string `json:"external_url,omitempty"`
	// MatchKey tells equal charts of different providers apart from others; only
	// merged results have it. See MatchKey.
	MatchKey string `json:"match_key,omitempty"`
}

// Instrument is one charted part of a song.
type Instrument struct {
	Name      string  `json:"name"`                // e.g. "guitar", "drums", "vocals"
	Intensity *int    `json:"intensity,omitempty"` // the charter's rating, from 0
	Drums     string  `json:"drums,omitempty"`     // "pro" or "five_lane"
	Tracks    []Track `json:"tracks,omitempty"`    // hardest first; none for vocals
}

// Track is one difficulty of an instrument.
type Track struct {
	Difficulty string   `json:"difficulty"`
	Notes      int      `json:"notes,omitempty"` // 0 if the provider does not tell
	AvgNPS     *float64 `json:"avg_nps,omitempty"`
	MaxNPS     *float64 `json:"max_nps,omitempty"`
}

// Features are chart traits; nil means the provider does not tell.
type Features struct {
	SoloSections    *bool `json:"solo_sections,omitempty"`
	Lyrics          *bool `json:"lyrics,omitempty"`
	ForcedNotes     *bool `json:"forced_notes,omitempty"`
	TapNotes        *bool `json:"tap_notes,omitempty"`
	OpenNotes       *bool `json:"open_notes,omitempty"`
	VideoBackground *bool `json:"video_background,omitempty"`
}

// ProgressFunc receives the bytes downloaded so far and the size of the whole,
// which is 0 or less if the source does not tell.
type ProgressFunc func(done, total int64)

// SongProvider is an external song source for a single game.
type SongProvider interface {
	GameID() string
	ProviderID() string
	Search(ctx context.Context, query SearchQuery) (SearchPage, error)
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
