package syncer

import (
	"context"
	"slices"
	"strings"

	"serverus/internal/db"
	"serverus/internal/scanner"
)

// reappeared reports whether a deleted song is back on disk and not yet in the
// catalog, restored from the Recycle Bin for one. songs is the catalog.
func (s *Syncer) reappeared(ctx context.Context, gameID, root string, songs []db.Song) (bool, error) {
	tombstones, err := s.store.ListTombstones(ctx, zeroTime)
	if err != nil {
		return false, err
	}
	var deleted []string
	for _, t := range tombstones {
		if path, ok := strings.CutPrefix(t.EntityKey, db.SongKey(gameID, "")); ok && t.EntityType == db.EntitySong {
			deleted = append(deleted, path)
		}
	}
	// A paused bulk deletion has no tombstones yet.
	batches, err := s.store.PendingBulkDeletes(ctx)
	if err != nil {
		return false, err
	}
	for _, b := range batches {
		for _, item := range b.Songs {
			if item.GameID == gameID {
				deleted = append(deleted, item.Path)
			}
		}
	}
	// Without case, as Windows would find "Song" at the path of a song renamed
	// from "song" and scan on every cycle.
	listed := make(map[string]bool, len(songs))
	for _, song := range songs {
		listed[strings.ToLower(song.FilePath)] = true
	}
	return slices.ContainsFunc(deleted, func(path string) bool {
		return !listed[strings.ToLower(path)] && scanner.IsSong(root, path)
	}), nil
}
