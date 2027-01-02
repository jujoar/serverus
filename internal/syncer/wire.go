package syncer

import (
	"time"

	"serverus/internal/db"
)

// State is the signed snapshot a node serves at /api/mesh/state.
type State struct {
	NodeID     string         `json:"node_id"`
	NodeName   string         `json:"node_name"`
	SyncMode   string         `json:"sync_mode"`
	Songs      []Song         `json:"songs"`
	Tombstones []db.Tombstone `json:"tombstones"`
	// Since v1.7; older nodes ignore it and send none. See mediasync.Feature.
	Features []string `json:"features,omitempty"`
	db.Cluster
}

// Song is a catalog entry on the wire.
type Song struct {
	GameID     string    `json:"game_id"`
	Path       string    `json:"rel_path"`
	Hash       string    `json:"sha256"`
	Size       int64     `json:"size_bytes"`
	IsFolder   bool      `json:"is_folder"`
	Title      string    `json:"title"`
	Artist     string    `json:"artist"`
	Album      string    `json:"album"`
	Genre      string    `json:"genre"`
	Year       string    `json:"year"`
	Charter    string    `json:"charter"`
	ModifiedAt time.Time `json:"modified_at"`

	seed bool // offered by a read-only peer: only fills a gap, never replaces
}

// WireSong converts a catalog entry for the wire.
func WireSong(s db.Song) Song {
	return Song{GameID: s.GameID, Path: s.FilePath, Hash: s.FileHash, Size: s.FileSize,
		IsFolder: s.FileType == "folder", Title: s.Title, Artist: s.Artist, Album: s.Album,
		Genre: s.Genre, Year: s.Year, Charter: s.Charter, ModifiedAt: s.ModifiedAt}
}

// AppendWire appends to list the songs a peer may be offered: those already hashed.
func AppendWire(list []Song, songs []db.Song) []Song {
	for _, s := range songs {
		if s.FileHash != "" {
			list = append(list, WireSong(s))
		}
	}
	return list
}

// record is the catalog entry to store for a downloaded song.
func (s Song) record() db.Song {
	fileType := "sng"
	if s.IsFolder {
		fileType = "folder"
	}
	return db.Song{GameID: s.GameID, FilePath: s.Path, FileHash: s.Hash, FileSize: s.Size,
		FileType: fileType, Title: s.Title, Artist: s.Artist, Album: s.Album, Genre: s.Genre,
		Year: s.Year, Charter: s.Charter, ModifiedAt: s.ModifiedAt}
}
