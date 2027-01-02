package syncer

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"

	"serverus/internal/config"
	"serverus/internal/db"
	"serverus/internal/mediasync"
	"serverus/internal/visuals"
)

// errRejected means a peer offered what may not be written here.
var errRejected = errors.New("unsafe or invalid files offered by the peer")

// had reports whether this node has, or once had, the content sha below one of
// dirs, whatever its name: then it is not copied again.
func (s *Syncer) had(ctx context.Context, sha string, dirs ...string) (bool, error) {
	paths, err := s.store.MediaPaths(ctx, sha)
	return slices.ContainsFunc(paths, func(path string) bool {
		return slices.ContainsFunc(dirs, func(dir string) bool {
			rel, err := filepath.Rel(dir, path)
			return err == nil && filepath.IsLocal(rel)
		})
	}), err
}

// note records what a local file holds, so that had knows of it after it is gone.
func (s *Syncer) note(ctx context.Context, path string, info fs.FileInfo) error {
	if info.Size() == 0 || info.Size() > mediasync.MaxFileBytes {
		return nil
	}
	if _, err := mediasync.Sum(ctx, s.store, path, info); err != nil {
		s.logger.Debug("file not hashed", "path", path, "err", err)
	}
	return ctx.Err()
}

// planVisuals picks the highways and backgrounds of a peer to copy.
func (s *Syncer) planVisuals(ctx context.Context, p db.Peer, lib mediasync.Library, want config.MediaSync,
	remote []mediasync.Visual) ([]mediaItem, error) {
	root := lib.CustomDir
	// A folder set by hand that is not there, on an unplugged drive for one, is left alone.
	if (!want.VisualImages && !want.VisualVideos) || root == "" ||
		(s.cfg.Live().CustomDir != "" && !visuals.Exists(root)) {
		return nil, nil
	}
	local, err := lib.Visuals(want)
	if err != nil {
		return nil, err
	}
	for _, f := range local {
		if err := s.note(ctx, f.Path, f.Info); err != nil {
			return nil, err
		}
	}
	var items []mediaItem
	rejected := 0
	planned := map[string]bool{} // by category and content
	for _, v := range remote[:min(len(remote), mediasync.MaxEntries)] {
		target, err := visuals.Target(root, v.Category, v.ID)
		if err != nil || !mediasync.ValidFile(v.SHA256, v.Size) {
			s.logger.Warn("visual refused", "peer", p.NodeID, "category", v.Category, "id", v.ID, "err", err)
			rejected++
			continue
		}
		key := string(v.Category) + v.SHA256
		if !mediasync.Covers(want, v.Category, v.ID) || planned[key] {
			continue
		}
		if _, err := os.Lstat(target); !errors.Is(err, fs.ErrNotExist) {
			continue // what is here stays
		}
		had, err := s.had(ctx, v.SHA256, visuals.Dirs(root, v.Category)...)
		if err != nil {
			return items, err
		}
		if had {
			continue
		}
		planned[key] = true
		items = append(items, mediaItem{name: v.ID, size: v.Size,
			wanted: func(m config.MediaSync) bool { return mediasync.Covers(m, v.Category, v.ID) },
			fetch:  func(ctx context.Context) error { return s.fetchVisual(ctx, p, v, target) }})
	}
	return items, rejectedError(rejected)
}

func rejectedError(n int) error {
	if n == 0 {
		return nil
	}
	return fmt.Errorf("%w: %d", errRejected, n)
}

// planSongVideos picks the videos of a peer for the folder songs here that have
// none. Nothing is picked for a song this node lacks, or has as a .sng.
func (s *Syncer) planSongVideos(ctx context.Context, p db.Peer, lib mediasync.Library, want config.MediaSync,
	remote []mediasync.SongVideo) ([]mediaItem, error) {
	if !want.SongVideos {
		return nil, nil
	}
	folders, err := lib.SongFolders(ctx)
	if err != nil {
		return nil, err
	}
	byPath, byHash := map[string]mediasync.SongFolder{}, map[string]mediasync.SongFolder{}
	for _, f := range folders {
		byPath[db.SongKey(f.Song.GameID, f.Song.FilePath)] = f
		if f.Song.FileHash != "" {
			byHash[db.SongKey(f.Song.GameID, f.Song.FileHash)] = f
		}
		if f.Video != nil {
			if err := s.note(ctx, filepath.Join(f.Dir, f.Video.Name()), f.Video); err != nil {
				return nil, err
			}
		}
	}
	var items []mediaItem
	rejected := 0
	planned := map[string]bool{} // by folder
	for _, v := range remote[:min(len(remote), mediasync.MaxEntries)] {
		name, err := visuals.SongVideoName(v.Filename)
		if err != nil || !visuals.IsSongVideo(v.Filename) || !mediasync.ValidFile(v.SHA256, v.Size) {
			s.logger.Warn("song video refused", "peer", p.NodeID, "file", v.Filename, "err", err)
			rejected++
			continue
		}
		f, ok := byPath[db.SongKey(v.GameID, v.Path)]
		if !ok {
			f, ok = byHash[db.SongKey(v.GameID, v.ChartHash)]
		}
		if !ok || f.Video != nil || planned[f.Dir] {
			continue
		}
		had, err := s.had(ctx, v.SHA256, f.Dir)
		if err != nil {
			return items, err
		}
		if had {
			continue
		}
		planned[f.Dir] = true
		items = append(items, mediaItem{name: v.Path, size: v.Size,
			wanted: func(m config.MediaSync) bool { return m.SongVideos },
			fetch:  func(ctx context.Context) error { return s.fetchSongVideo(ctx, p, v, f.Song, name) }})
	}
	return items, rejectedError(rejected)
}
