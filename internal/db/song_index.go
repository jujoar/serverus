package db

import (
	"cmp"
	"context"
	"database/sql"
	"fmt"
)

// KnownHash is the song's hash, or the last one it had while it is being rehashed.
func (s Song) KnownHash() string { return cmp.Or(s.FileHash, s.PrevHash) }

// IndexSongs stores the metadata and fingerprint of songs in one transaction,
// without hashes. A song whose fingerprint is unchanged keeps its hash; any
// other is left unhashed until SetSongHashes.
func (d *DB) IndexSongs(ctx context.Context, songs []Song) error {
	const query = `
		INSERT INTO songs (
			game_id, title, artist, album, genre, year, charter,
			file_type, file_path, file_hash, file_size, mod_time, modified_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, '', ?, ?, ?)
		ON CONFLICT(game_id, file_path) DO UPDATE SET
			title = excluded.title,
			artist = excluded.artist,
			album = excluded.album,
			genre = excluded.genre,
			year = excluded.year,
			charter = excluded.charter,
			file_type = excluded.file_type,
			old_hash = CASE WHEN file_size = excluded.file_size AND mod_time = excluded.mod_time
				OR file_hash = '' THEN old_hash ELSE file_hash END,
			file_hash = CASE WHEN file_size = excluded.file_size AND mod_time = excluded.mod_time
				THEN file_hash ELSE '' END,
			file_size = excluded.file_size,
			mod_time = excluded.mod_time,
			updated_at = CURRENT_TIMESTAMP`

	return d.inTx(ctx, "index songs", func(tx *sql.Tx) error {
		for _, s := range songs {
			if _, err := tx.ExecContext(ctx, query,
				s.GameID, s.Title, s.Artist, s.Album, s.Genre, s.Year, s.Charter,
				s.FileType, s.FilePath, s.FileSize, s.ModTime, syncNow(),
			); err != nil {
				return fmt.Errorf("%q: %w", s.FilePath, err)
			}
		}
		return nil
	})
}

// SetSongHashes stores computed hashes in one transaction. A song whose stored
// fingerprint no longer matches the hashed one is left alone. modified_at moves
// only if the content differs from the last known hash.
func (d *DB) SetSongHashes(ctx context.Context, songs []Song) error {
	const query = `
		UPDATE songs SET
			modified_at = CASE WHEN old_hash IN ('', ?1) THEN modified_at ELSE ?2 END,
			file_hash = ?1, old_hash = '', updated_at = CURRENT_TIMESTAMP
		WHERE game_id = ?3 AND file_path = ?4 AND file_size = ?5 AND mod_time = ?6`

	return d.inTx(ctx, "set song hashes", func(tx *sql.Tx) error {
		for _, s := range songs {
			if _, err := tx.ExecContext(ctx, query,
				s.FileHash, syncNow(), s.GameID, s.FilePath, s.FileSize, s.ModTime,
			); err != nil {
				return fmt.Errorf("%q: %w", s.FilePath, err)
			}
		}
		return nil
	})
}

func (d *DB) inTx(ctx context.Context, what string, do func(*sql.Tx) error) error {
	tx, err := d.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("%s: %w", what, err)
	}
	defer tx.Rollback()
	if err := do(tx); err != nil {
		return fmt.Errorf("%s: %w", what, err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("%s: %w", what, err)
	}
	return nil
}
