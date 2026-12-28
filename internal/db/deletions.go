package db

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

// BulkDeleteThreshold is how many songs disappearing at once pauses propagation.
const BulkDeleteThreshold = 5

// Tombstone entity types. A song_hash tombstone catches copies of a deleted song
// that a peer stores under another path.
const (
	EntitySong     = "song"
	EntitySongHash = "song_hash"
	EntityUser     = "user"
)

// Bulk delete sources and statuses.
const (
	SourceLocal = "local"
	SourcePeer  = "peer"

	BatchPending   = "pending"
	BatchConfirmed = "confirmed"
	BatchCancelled = "cancelled"
)

// SongKey is the tombstone key of a path or hash within a game.
func SongKey(gameID, value string) string { return gameID + "/" + value }

// SetPublisher makes local song deletions publishable as nodeID. Leave it unset
// on read-only nodes and on nodes outside a network.
func (d *DB) SetPublisher(nodeID string) { d.publisher.Store(&nodeID) }

func (d *DB) publisherID() string {
	if id := d.publisher.Load(); id != nil {
		return *id
	}
	return ""
}

// BulkItem is one song of a paused deletion batch.
type BulkItem struct {
	GameID string `json:"game_id"`
	Path   string `json:"rel_path"`
	Hash   string `json:"sha256"`
	// Tombstones are those a peer sent; empty for a local batch.
	Tombstones []Tombstone `json:"tombstones,omitempty"`
}

// BulkDelete is a deletion batch waiting for, or resolved by, an admin.
type BulkDelete struct {
	ID         int64      `json:"id"`
	Source     string     `json:"source"`
	PeerNodeID string     `json:"peer_node_id"`
	Songs      []BulkItem `json:"songs"`
	Count      int        `json:"song_count"`
	Status     string     `json:"status"`
	CreatedAt  time.Time  `json:"created_at"`
}

type execer interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

// RecordSongDeletion publishes the deletion of a song already removed from the
// catalog. It does nothing without a publisher.
func (d *DB) RecordSongDeletion(ctx context.Context, s Song, at time.Time) error {
	return d.recordSongDeletion(ctx, d.db, s.GameID, s.FilePath, s.KnownHash(), at)
}

func (d *DB) recordSongDeletion(ctx context.Context, x execer, gameID, path, hash string, at time.Time) error {
	node := d.publisherID()
	if node == "" {
		return nil
	}
	const upsert = `INSERT OR REPLACE INTO tombstones (entity_type, entity_key, deleted_at, deleted_by_node)
		VALUES (?, ?, ?, ?)`
	if _, err := x.ExecContext(ctx, upsert, EntitySong, SongKey(gameID, path), formatSyncTime(at), node); err != nil {
		return fmt.Errorf("record deletion of %q: %w", path, err)
	}
	if hash == "" { // never hashed: only the path is known
		return nil
	}
	var copies int
	// An unhashed song may be a copy too, so it also holds the hash back.
	err := x.QueryRowContext(ctx, `SELECT COUNT(*) FROM songs WHERE game_id = ? AND file_hash IN (?, '')`,
		gameID, hash).Scan(&copies)
	if err == nil && copies == 0 { // a renamed or duplicated song is still wanted
		_, err = x.ExecContext(ctx, upsert, EntitySongHash, SongKey(gameID, hash), formatSyncTime(at), node)
	}
	if err != nil {
		return fmt.Errorf("record deletion of %q: %w", path, err)
	}
	return nil
}

// PruneSongs deletes songs for gameID whose file_path is not in keepPaths. On a
// publishing node it records their deletion, or, for BulkDeleteThreshold songs or
// more, pauses it in a batch for an admin to confirm.
func (d *DB) PruneSongs(ctx context.Context, gameID string, keepPaths []string) (int64, error) {
	keep := make(map[string]bool, len(keepPaths))
	for _, p := range keepPaths {
		keep[p] = true
	}
	songs, err := d.ListSongsByGame(ctx, gameID)
	if err != nil {
		return 0, err
	}
	var stale []Song
	for _, s := range songs {
		if !keep[s.FilePath] {
			stale = append(stale, s)
		}
	}
	tx, err := d.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("begin prune tx: %w", err)
	}
	defer tx.Rollback()

	for _, s := range stale {
		if _, err := tx.ExecContext(ctx, `DELETE FROM songs WHERE id = ?`, s.ID); err != nil {
			return 0, fmt.Errorf("delete stale song %d: %w", s.ID, err)
		}
	}
	if d.publisherID() != "" {
		if len(stale) >= BulkDeleteThreshold {
			items := make([]BulkItem, len(stale))
			for i, s := range stale {
				items[i] = BulkItem{GameID: gameID, Path: s.FilePath, Hash: s.KnownHash()}
			}
			err = pauseBulkDelete(ctx, tx, SourceLocal, "", items)
		} else {
			for _, s := range stale {
				if err = d.recordSongDeletion(ctx, tx, gameID, s.FilePath, s.KnownHash(), time.Now()); err != nil {
					break
				}
			}
		}
		if err != nil {
			return 0, err
		}
	}
	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("commit prune tx: %w", err)
	}
	return int64(len(stale)), nil
}
