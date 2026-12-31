package db

import (
	"context"
	"database/sql"
	"fmt"
	"slices"
	"time"
)

// A song put back on disk, restored from the Recycle Bin for one, must outlive
// its own deletion: it counts as changed after the tombstone, so that peers take
// it again instead of deleting it.

const coveringTombstones = `FROM tombstones WHERE (entity_type = 'song' AND entity_key = ?)
	OR (entity_type = 'song_hash' AND entity_key = ?)`

// ReviveSongs clears the tombstones of the songs at paths, which have just
// appeared on disk, and dates them after the deletions. It returns how many had
// one.
func (d *DB) ReviveSongs(ctx context.Context, gameID string, paths []string) (revived int, err error) {
	songs, err := d.ListSongsByGame(ctx, gameID)
	if err != nil {
		return 0, err
	}
	err = d.inTx(ctx, "revive songs", func(tx *sql.Tx) error {
		for _, s := range songs {
			if !slices.Contains(paths, s.FilePath) {
				continue
			}
			keys := []any{SongKey(gameID, s.FilePath), SongKey(gameID, s.KnownHash())}
			var newest sql.NullString
			if err := tx.QueryRowContext(ctx, `SELECT MAX(deleted_at) `+coveringTombstones, keys...).Scan(&newest); err != nil {
				return err
			}
			if !newest.Valid {
				continue
			}
			// Later than the deletion even if the clock that dated it runs ahead.
			at := s.ModifiedAt
			for _, t := range []time.Time{time.Now(), parseSyncTime(newest.String).Add(time.Microsecond)} {
				if t.After(at) {
					at = t
				}
			}
			if _, err := tx.ExecContext(ctx, `UPDATE songs SET modified_at = ? WHERE id = ?`, formatSyncTime(at), s.ID); err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, `DELETE `+coveringTombstones, keys...); err != nil {
				return err
			}
			revived++
		}
		return nil
	})
	return revived, err
}

// ClearSupersededTombstones drops the deletions older than the song now stored
// at path.
func (d *DB) ClearSupersededTombstones(ctx context.Context, gameID, path, hash string, modified time.Time) error {
	_, err := d.db.ExecContext(ctx, `DELETE FROM tombstones WHERE deleted_at < ? AND (
		(entity_type = 'song' AND entity_key = ?) OR (entity_type = 'song_hash' AND entity_key = ?))`,
		formatSyncTime(modified), SongKey(gameID, path), SongKey(gameID, hash))
	if err != nil {
		return fmt.Errorf("clear superseded tombstones of %q: %w", path, err)
	}
	return nil
}

// HasActiveDownloads reports whether a download is queued or running.
func (d *DB) HasActiveDownloads(ctx context.Context) (bool, error) {
	var active bool
	err := d.db.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM downloads WHERE status IN (?, ?))`,
		StatusPending, StatusDownloading).Scan(&active)
	if err != nil {
		return false, fmt.Errorf("look for active downloads: %w", err)
	}
	return active, nil
}
