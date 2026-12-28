package syncer

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"serverus/internal/db"
	"serverus/internal/scanner"
)

// tombs indexes song tombstones by type and key.
type tombs map[string]db.Tombstone

func tombKey(entityType, gameID, value string) string {
	return entityType + "|" + db.SongKey(gameID, value)
}

func indexTombs(list []db.Tombstone) tombs {
	index := tombs{}
	for _, t := range list {
		if t.EntityType == db.EntitySong || t.EntityType == db.EntitySongHash {
			index[t.EntityType+"|"+t.EntityKey] = t
		}
	}
	return index
}

// covering returns the tombstones that delete a song last changed at modified.
func (t tombs) covering(gameID, path, hash string, modified time.Time) []db.Tombstone {
	var found []db.Tombstone
	for _, key := range []string{tombKey(db.EntitySong, gameID, path), tombKey(db.EntitySongHash, gameID, hash)} {
		if tomb, ok := t[key]; ok && !modified.After(tomb.DeletedAt) {
			found = append(found, tomb)
		}
	}
	return found
}

// blocked returns the keys of songs in batches still awaiting an admin, which are
// neither deleted nor downloaded meanwhile.
func (s *Syncer) blocked(ctx context.Context) (map[string]bool, error) {
	batches, err := s.store.PendingBulkDeletes(ctx)
	keys := map[string]bool{}
	for _, b := range batches {
		for _, item := range b.Songs {
			keys[tombKey(db.EntitySong, item.GameID, item.Path)] = true
			keys[tombKey(db.EntitySongHash, item.GameID, item.Hash)] = true
		}
	}
	return keys, err
}

// applyDeletions deletes what a peer's tombstones cover, or pauses them all if
// they are BulkDeleteThreshold songs or more.
func (s *Syncer) applyDeletions(ctx context.Context, state State) error {
	s.setPhase(PhaseDeleting)
	defer scanner.Lock()()
	incoming := indexTombs(state.Tombstones)
	blocked, err := s.blocked(ctx)
	if err != nil {
		return err
	}
	var items []db.BulkItem
	var songs []db.Song
	for _, gameID := range slices.Sorted(maps.Keys(s.dirs())) {
		if !available(s.dirs()[gameID]) {
			continue
		}
		local, err := s.store.ListSongsByGame(ctx, gameID)
		if err != nil {
			return err
		}
		for _, song := range local {
			found := incoming.covering(gameID, song.FilePath, song.FileHash, song.ModifiedAt)
			if song.FileHash == "" || len(found) == 0 || blocked[tombKey(db.EntitySong, gameID, song.FilePath)] ||
				blocked[tombKey(db.EntitySongHash, gameID, song.FileHash)] ||
				restored(state.Songs, song, found) {
				continue
			}
			items = append(items, db.BulkItem{GameID: gameID, Path: song.FilePath, Hash: song.FileHash, Tombstones: found})
			songs = append(songs, song)
		}
	}
	if len(items) >= db.BulkDeleteThreshold {
		if err := s.store.PauseBulkDelete(ctx, db.SourcePeer, state.NodeID, items); err != nil {
			return err
		}
		if blocked, err = s.blocked(ctx); err != nil {
			return err
		}
	} else {
		for _, song := range songs {
			if err := s.removeSong(ctx, song); err != nil {
				return fmt.Errorf("delete %q: %w", song.FilePath, err)
			}
		}
	}
	// Kept to pass on, and so that no other peer brings the songs back.
	for key, t := range incoming {
		if !blocked[key] {
			if err := s.store.UpsertTombstone(ctx, t); err != nil {
				return err
			}
		}
	}
	return nil
}

// restored reports whether the peer has the song again, newer than its deletion.
func restored(remote []Song, song db.Song, found []db.Tombstone) bool {
	return slices.ContainsFunc(remote, func(r Song) bool {
		return r.GameID == song.GameID && r.Path == song.FilePath && r.Hash == song.FileHash &&
			!slices.ContainsFunc(found, func(t db.Tombstone) bool { return !r.ModifiedAt.After(t.DeletedAt) })
	})
}

// removeSong deletes a song from disk and catalog. Call it holding scanner.Lock.
func (s *Syncer) removeSong(ctx context.Context, song db.Song) error {
	full, err := safePath(s.dirs()[song.GameID], song.FilePath)
	if err != nil {
		return err
	}
	info, err := os.Lstat(full)
	switch {
	case errors.Is(err, fs.ErrNotExist): // already gone
	case err != nil:
		return err
	case info.IsDir() != (song.FileType == "folder"):
		return errors.New("song changed on disk, rescan first")
	default:
		if err := os.RemoveAll(full); err != nil {
			return err
		}
	}
	_, _, err = s.store.DeleteSong(ctx, song.GameID, song.ID)
	if err == nil {
		s.logger.Info("song deleted by sync", "game_id", song.GameID, "file_path", song.FilePath)
	}
	return err
}

// safePath joins a slash path from a peer to root, rejecting anything that could
// leave it, including links and junctions below root.
func safePath(root, rel string) (string, error) {
	unsafe := fmt.Errorf("unsafe song path %q", rel)
	if rel == "." || strings.ContainsAny(rel, `\:`) || !fs.ValidPath(rel) || !filepath.IsLocal(filepath.FromSlash(rel)) {
		return "", unsafe
	}
	full := root
	parts := strings.Split(rel, "/")
	for i, part := range parts {
		if strings.HasPrefix(part, scanner.TempPrefix) {
			return "", unsafe
		}
		full = filepath.Join(full, part)
		info, err := os.Lstat(full)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return "", err
		}
		if info.Mode()&fs.ModeSymlink != 0 || (i < len(parts)-1 && !info.IsDir()) {
			return "", unsafe
		}
	}
	return full, nil
}
