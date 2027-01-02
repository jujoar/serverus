package db

import (
	"cmp"
	"context"
	"database/sql"
	"fmt"
	"time"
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
			file_type, file_path, file_hash, file_size, mod_time, modified_at, duration_ms, chart_tags
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, '', ?, ?, ?, ?, ?)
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
			duration_ms = excluded.duration_ms,
			chart_tags = excluded.chart_tags,
			updated_at = CURRENT_TIMESTAMP`

	return d.inTx(ctx, "index songs", func(tx *sql.Tx) error {
		for _, s := range songs {
			if _, err := tx.ExecContext(ctx, query,
				s.GameID, s.Title, s.Artist, s.Album, s.Genre, s.Year, s.Charter,
				s.FileType, s.FilePath, s.FileSize, s.ModTime, syncNow(), s.DurationMS, s.ChartTags,
			); err != nil {
				return fmt.Errorf("%q: %w", s.FilePath, err)
			}
		}
		return nil
	})
}

// SetSongHashes stores computed hashes in one transaction. A song whose stored
// fingerprint no longer matches the hashed one is left alone. modified_at moves
// only if the content differs from the last known hash, which SameContent says it
// does not.
func (d *DB) SetSongHashes(ctx context.Context, songs []Song) error {
	const query = `
		UPDATE songs SET
			modified_at = CASE WHEN ?7 OR old_hash IN ('', ?1) THEN modified_at ELSE ?2 END,
			file_hash = ?1, old_hash = '', updated_at = CURRENT_TIMESTAMP
		WHERE game_id = ?3 AND file_path = ?4 AND file_size = ?5 AND mod_time = ?6`

	return d.inTx(ctx, "set song hashes", func(tx *sql.Tx) error {
		for _, s := range songs {
			if _, err := tx.ExecContext(ctx, query,
				s.FileHash, syncNow(), s.GameID, s.FilePath, s.FileSize, s.ModTime, s.SameContent,
			); err != nil {
				return fmt.Errorf("%q: %w", s.FilePath, err)
			}
		}
		return nil
	})
}

// MoveSong records that a song is now at path. It keeps its ID, so that the play
// history stays with it. A leftover entry at path is dropped.
func (d *DB) MoveSong(ctx context.Context, id int64, path string) error {
	return d.inTx(ctx, "move song", func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `DELETE FROM songs WHERE id <> ?1 AND file_path = ?2
			AND game_id = (SELECT game_id FROM songs WHERE id = ?1)`, id, path)
		if err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx,
			`UPDATE songs SET file_path = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?`, path, id)
		return err
	})
}

// AdoptSongModified dates a song as a peer that has the same content, unless it
// is newer here.
func (d *DB) AdoptSongModified(ctx context.Context, gameID, path string, modified time.Time) error {
	at := formatSyncTime(modified)
	_, err := d.db.ExecContext(ctx, `UPDATE songs SET modified_at = ?
		WHERE game_id = ? AND file_path = ? AND modified_at < ?`, at, gameID, path, at)
	if err != nil {
		return fmt.Errorf("date song %q: %w", path, err)
	}
	return nil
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
