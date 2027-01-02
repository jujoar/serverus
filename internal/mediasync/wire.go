// Package mediasync is what peers tell each other of custom visuals and song
// videos, and what a node knows of its own. Charts are synced without any of it.
package mediasync

import (
	"encoding/hex"
	"net/url"
	"strings"
	"time"

	"serverus/internal/config"
	"serverus/internal/visuals"
)

// Feature is what a node's state names if it serves its media and leaves videos
// out of songs. Nodes up to v1.6 name none, and are never asked for media.
const Feature = "media_v1"

// MaxFileBytes bounds one visual or video.
const MaxFileBytes = 8 << 30

// MaxEntries bounds an inventory, of either kind.
const MaxEntries = 20000

// Visual is one file of the Custom folder on the wire.
type Visual struct {
	Category visuals.Category `json:"category"`
	ID       string           `json:"id"` // as visuals.Item
	SHA256   string           `json:"sha256"`
	Size     int64            `json:"size"`
	ModTime  time.Time        `json:"mtime"`
}

// SongVideo is the background video of a song folder on the wire.
type SongVideo struct {
	GameID    string    `json:"game_id"`
	Path      string    `json:"rel_path"`
	ChartHash string    `json:"chart_sha256"` // finds the song under another name
	Filename  string    `json:"video_filename"`
	SHA256    string    `json:"video_sha256"`
	Size      int64     `json:"video_size"`
	ModTime   time.Time `json:"video_mtime"`
}

// Inventory is what a node has of what a peer asked about.
type Inventory struct {
	Visuals    []Visual    `json:"visuals"`
	SongVideos []SongVideo `json:"song_videos"`
	// Pending counts the files left out because they are still to be hashed.
	Pending int `json:"pending,omitempty"`
}

// Query asks for the inventory of what want covers.
func Query(want config.MediaSync) url.Values {
	q := url.Values{}
	for name, on := range map[string]bool{"images": want.VisualImages, "videos": want.VisualVideos, "song_videos": want.SongVideos} {
		if on {
			q.Set(name, "1")
		}
	}
	return q
}

// FromQuery reads what Query wrote.
func FromQuery(q url.Values) config.MediaSync {
	return config.MediaSync{VisualImages: q.Get("images") == "1", VisualVideos: q.Get("videos") == "1",
		SongVideos: q.Get("song_videos") == "1"}
}

// Covers reports whether want includes an item of the Custom folder.
func Covers(want config.MediaSync, c visuals.Category, id string) bool {
	return want.VisualImages && visuals.IsSyncImage(c, id) || want.VisualVideos && visuals.IsSyncVideo(c, id)
}

// ValidFile reports whether a peer described a file that can be checked.
func ValidFile(sha string, size int64) bool {
	raw, err := hex.DecodeString(sha)
	return err == nil && len(raw) == 32 && sha == strings.ToLower(sha) && size > 0 && size <= MaxFileBytes
}
