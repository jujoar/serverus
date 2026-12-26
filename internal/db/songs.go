package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
)

// Song represents a scanned song entry in the songs table.
type Song struct {
	ID        int64
	GameID    string
	Title     string
	Artist    string
	Album     string
	Genre     string
	Year      string
	Charter   string
	FileType  string
	FilePath  string
	FileHash  string
	FileSize  int64
	CreatedAt time.Time
	UpdatedAt time.Time
}

// UpsertSong inserts a new song or updates metadata, hash, and size on (game_id, file_path) conflict.
func (d *DB) UpsertSong(ctx context.Context, s Song) error {
	const query = `
		INSERT INTO songs (
			game_id, title, artist, album, genre, year, charter,
			file_type, file_path, file_hash, file_size
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(game_id, file_path) DO UPDATE SET
			title = excluded.title,
			artist = excluded.artist,
			album = excluded.album,
			genre = excluded.genre,
			year = excluded.year,
			charter = excluded.charter,
			file_type = excluded.file_type,
			file_hash = excluded.file_hash,
			file_size = excluded.file_size,
			updated_at = CURRENT_TIMESTAMP`

	_, err := d.db.ExecContext(ctx, query,
		s.GameID, s.Title, s.Artist, s.Album, s.Genre, s.Year, s.Charter,
		s.FileType, s.FilePath, s.FileHash, s.FileSize,
	)
	if err != nil {
		return fmt.Errorf("upsert song %q: %w", s.FilePath, err)
	}
	return nil
}

// ListSongsByGame returns all songs registered for a given game_id.
func (d *DB) ListSongsByGame(ctx context.Context, gameID string) ([]Song, error) {
	rows, err := d.db.QueryContext(ctx, `
		SELECT id, game_id, title, artist, album, genre, year, charter,
		       file_type, file_path, file_hash, file_size, created_at, updated_at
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
		err := rows.Scan(
			&s.ID, &s.GameID, &s.Title, &s.Artist, &s.Album, &s.Genre, &s.Year, &s.Charter,
			&s.FileType, &s.FilePath, &s.FileHash, &s.FileSize, &s.CreatedAt, &s.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("scan song: %w", err)
		}
		songs = append(songs, s)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate songs: %w", err)
	}
	return songs, nil
}

// PruneSongs deletes songs for gameID whose file_path is not present in keepPaths.
func (d *DB) PruneSongs(ctx context.Context, gameID string, keepPaths []string) (int64, error) {
	keep := make(map[string]struct{}, len(keepPaths))
	for _, p := range keepPaths {
		keep[p] = struct{}{}
	}

	tx, err := d.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("begin prune tx: %w", err)
	}
	defer tx.Rollback()

	rows, err := tx.QueryContext(ctx, `SELECT id, file_path FROM songs WHERE game_id = ?`, gameID)
	if err != nil {
		return 0, fmt.Errorf("query songs to prune: %w", err)
	}

	var staleIDs []int64
	for rows.Next() {
		var id int64
		var fp string
		if err := rows.Scan(&id, &fp); err != nil {
			rows.Close()
			return 0, fmt.Errorf("scan prune candidate: %w", err)
		}
		if _, ok := keep[fp]; !ok {
			staleIDs = append(staleIDs, id)
		}
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return 0, fmt.Errorf("iterate prune candidates: %w", err)
	}
	rows.Close()

	var deleted int64
	for _, id := range staleIDs {
		res, err := tx.ExecContext(ctx, `DELETE FROM songs WHERE id = ?`, id)
		if err != nil {
			return 0, fmt.Errorf("delete stale song %d: %w", id, err)
		}
		n, _ := res.RowsAffected()
		deleted += n
	}

	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("commit prune tx: %w", err)
	}
	return deleted, nil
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
