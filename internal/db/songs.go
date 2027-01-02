package db

import (
	"cmp"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
)

// Song represents a scanned song entry in the songs table.
type Song struct {
	ID       int64
	GameID   string
	Title    string
	Artist   string
	Album    string
	Genre    string
	Year     string
	Charter  string
	FileType string
	FilePath string
	FileHash string
	FileSize int64
	ModTime  int64  // newest mtime on disk, Unix nanoseconds; with FileSize, the fingerprint
	PrevHash string // the last known hash while FileHash is empty; read only
	// SameContent tells SetSongHashes that a different hash is not a change.
	SameContent bool
	CreatedAt   time.Time
	UpdatedAt   time.Time
	// ModifiedAt is when the content last changed; zero on upsert means now.
	ModifiedAt time.Time
	// DurationMS and ChartTags are the song_length and the chart ratings of
	// song.ini or the .sng metadata; 0 and "" if unset.
	DurationMS int64
	ChartTags  string // JSON of ChartTags
}

// ChartTags is what a song's metadata says of its chart.
type ChartTags struct {
	Intensity map[string]int `json:"intensity,omitempty"` // by instrument
	Drums     string         `json:"drums,omitempty"`     // pro or five_lane
}

// UpsertSong inserts a new song or updates metadata, hash, and size on (game_id, file_path) conflict.
func (d *DB) UpsertSong(ctx context.Context, s Song) error {
	const query = `
		INSERT INTO songs (
			game_id, title, artist, album, genre, year, charter,
			file_type, file_path, file_hash, file_size, mod_time, modified_at, duration_ms, chart_tags
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(game_id, file_path) DO UPDATE SET
			title = excluded.title,
			artist = excluded.artist,
			album = excluded.album,
			genre = excluded.genre,
			year = excluded.year,
			charter = excluded.charter,
			file_type = excluded.file_type,
			modified_at = CASE WHEN excluded.file_hash IN (file_hash, old_hash) THEN modified_at
				ELSE excluded.modified_at END,
			file_hash = excluded.file_hash,
			file_size = excluded.file_size,
			mod_time = excluded.mod_time,
			duration_ms = excluded.duration_ms,
			chart_tags = excluded.chart_tags,
			old_hash = '',
			updated_at = CURRENT_TIMESTAMP`

	_, err := d.db.ExecContext(ctx, query,
		s.GameID, s.Title, s.Artist, s.Album, s.Genre, s.Year, s.Charter,
		s.FileType, s.FilePath, s.FileHash, s.FileSize, s.ModTime,
		cmp.Or(formatSyncTime(s.ModifiedAt), syncNow()), s.DurationMS, s.ChartTags,
	)
	if err != nil {
		return fmt.Errorf("upsert song %q: %w", s.FilePath, err)
	}
	return nil
}

// GetSong returns the song with the given id; the bool is false if there is none.
func (d *DB) GetSong(ctx context.Context, id int64) (Song, bool, error) {
	var s Song
	err := d.db.QueryRowContext(ctx, `SELECT id, game_id, title, file_type, file_path, file_hash
		FROM songs WHERE id = ?`, id).Scan(&s.ID, &s.GameID, &s.Title, &s.FileType, &s.FilePath, &s.FileHash)
	if errors.Is(err, sql.ErrNoRows) {
		return Song{}, false, nil
	}
	if err != nil {
		return Song{}, false, fmt.Errorf("get song %d: %w", id, err)
	}
	return s, true, nil
}

// ListSongsByGame returns all songs registered for a given game_id.
func (d *DB) ListSongsByGame(ctx context.Context, gameID string) ([]Song, error) {
	rows, err := d.db.QueryContext(ctx, `
		SELECT id, game_id, title, artist, album, genre, year, charter,
		       file_type, file_path, file_hash, file_size, created_at, updated_at, modified_at,
		       mod_time, old_hash, duration_ms, chart_tags
		FROM songs
		WHERE game_id = ?
		ORDER BY title, artist, file_path`, gameID)
	if err != nil {
		return nil, fmt.Errorf("list songs for %q: %w", gameID, err)
	}
	defer rows.Close()

	songs := []Song{}
	for rows.Next() {
		var s Song
		var modified string
		err := rows.Scan(
			&s.ID, &s.GameID, &s.Title, &s.Artist, &s.Album, &s.Genre, &s.Year, &s.Charter,
			&s.FileType, &s.FilePath, &s.FileHash, &s.FileSize, &s.CreatedAt, &s.UpdatedAt, &modified,
			&s.ModTime, &s.PrevHash, &s.DurationMS, &s.ChartTags,
		)
		if err != nil {
			return nil, fmt.Errorf("scan song: %w", err)
		}
		s.ModifiedAt = parseSyncTime(modified)
		songs = append(songs, s)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate songs: %w", err)
	}
	return songs, nil
}

// FindSongByMetadata returns a song matching title, artist and charter ignoring
// case; an empty charter matches any. The bool is false if none does.
func (d *DB) FindSongByMetadata(ctx context.Context, gameID, title, artist, charter string) (Song, bool, error) {
	// Compared in Go because SQLite only folds the case of ASCII letters.
	// shortcut: scans the game's library, add a folded indexed column if it gets slow.
	songs, err := d.ListSongsByGame(ctx, gameID)
	if err != nil {
		return Song{}, false, err
	}
	same := func(a, b string) bool { return strings.EqualFold(strings.TrimSpace(a), strings.TrimSpace(b)) }
	for _, s := range songs {
		if same(s.Title, title) && same(s.Artist, artist) &&
			(strings.TrimSpace(charter) == "" || same(s.Charter, charter)) {
			return s, true, nil
		}
	}
	return Song{}, false, nil
}

// DeleteSong removes a song from the catalog, not from disk, and returns its
// file_path; the bool is false if the game has no such song. Its play history
// is kept with a NULL song_id.
func (d *DB) DeleteSong(ctx context.Context, gameID string, songID int64) (string, bool, error) {
	var filePath string
	err := d.db.QueryRowContext(ctx,
		`DELETE FROM songs WHERE game_id = ? AND id = ? RETURNING file_path`, gameID, songID).Scan(&filePath)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, fmt.Errorf("delete song %d: %w", songID, err)
	}
	return filePath, true, nil
}
