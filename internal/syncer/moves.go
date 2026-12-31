package syncer

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"slices"
	"strings"

	"serverus/internal/db"
	"serverus/internal/media"
	"serverus/internal/songpath"
)

// movedTo finds where a peer now has a song whose path it says is gone: the same
// chart files under another path. found are the tombstones covering the song.
// local holds the paths of this node's catalog.
func movedTo(state State, incoming tombs, local map[string]bool, song db.Song, found []db.Tombstone) (Song, bool) {
	// A tombstone for the hash means that the song itself was deleted.
	if song.FileType != "folder" || slices.ContainsFunc(found, func(t db.Tombstone) bool { return t.EntityType != db.EntitySong }) {
		return Song{}, false
	}
	for _, r := range state.Songs {
		if r.GameID == song.GameID && r.IsFolder && r.Hash == song.FileHash && r.Path != song.FilePath &&
			!local[r.Path] && len(incoming.covering(r.GameID, r.Path, r.Hash, r.ModifiedAt)) == 0 {
			return r, true
		}
	}
	return Song{}, false
}

// moveSong follows a peer that renamed a song, instead of deleting it here and
// downloading it again. ok is false if it cannot, such as when something else is
// at the new path. Call it holding scanner.Lock.
func (s *Syncer) moveSong(ctx context.Context, song db.Song, to Song) (ok bool, err error) {
	root := s.dirs()[song.GameID]
	// The path comes from a peer: refuse whatever could leave the songs directory.
	if _, err := safePath(root, to.Path); err != nil {
		return false, nil
	}
	cleaned, err := songpath.Clean(to.Path)
	if err != nil || cleaned != to.Path {
		return false, nil
	}
	path, err := songpath.Place(root, song.FilePath, to.Path)
	if err != nil || !strings.EqualFold(path, to.Path) {
		return false, nil
	}
	release := media.Exclusive()
	err = songpath.Move(root, song.FilePath, path)
	release()
	var link *os.LinkError
	switch {
	case errors.As(err, &link) || errors.Is(err, fs.ErrNotExist): // in use, or gone
		s.logger.Warn("song could not be moved", "file_path", song.FilePath, "to", path, "err", err)
		return false, nil
	case err != nil:
		return false, err
	}
	if err := s.store.MoveSong(ctx, song.ID, path); err != nil {
		return false, errors.Join(err, songpath.Move(root, path, song.FilePath))
	}
	if to.ModifiedAt.After(song.ModifiedAt) {
		if err := s.store.SetSongModified(ctx, song.ID, to.ModifiedAt); err != nil {
			return false, err
		}
		song.ModifiedAt = to.ModifiedAt
	}
	s.logger.Info("song moved by sync", "game_id", song.GameID, "file_path", song.FilePath, "to", path)
	return true, s.store.ClearSupersededTombstones(ctx, song.GameID, path, song.FileHash, song.ModifiedAt)
}
