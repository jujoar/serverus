package mediasync

import (
	"context"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"time"

	"serverus/internal/config"
	"serverus/internal/db"
	"serverus/internal/visuals"
)

// Library is where a node's media are.
type Library struct {
	Store     *db.DB
	CustomDir string            // Clone Hero's Custom folder; "" if unknown
	SongsDirs map[string]string // by game
}

// CustomDir is the configured Custom folder, else the one Clone Hero would use.
func CustomDir(configured, songsDir, home string) string {
	if configured != "" {
		return configured
	}
	return visuals.DefaultDir(songsDir, home)
}

// VisualFile is a visual on disk.
type VisualFile struct {
	Category visuals.Category
	ID       string
	Path     string
	Info     fs.FileInfo
}

// Visuals lists the files of the Custom folder that want covers.
func (l Library) Visuals(want config.MediaSync) ([]VisualFile, error) {
	var found []VisualFile
	if !want.VisualImages && !want.VisualVideos {
		return nil, nil
	}
	for _, c := range visuals.Categories {
		items, err := visuals.List(l.CustomDir, c)
		if err != nil {
			return nil, err
		}
		for _, item := range items {
			if !Covers(want, c, item.ID) {
				continue
			}
			path, info, err := visuals.Resolve(l.CustomDir, c, item.ID)
			if err != nil { // gone meanwhile
				continue
			}
			found = append(found, VisualFile{c, item.ID, path, info})
		}
	}
	return found, nil
}

// SongFolder is a folder song on disk.
type SongFolder struct {
	Song  db.Song
	Dir   string
	Video fs.FileInfo // its background video; nil if it has none
}

// SongFolders lists the folder songs of the catalog that are on disk.
func (l Library) SongFolders(ctx context.Context) ([]SongFolder, error) {
	var found []SongFolder
	for _, gameID := range slices.Sorted(maps.Keys(l.SongsDirs)) {
		songs, err := l.Store.ListSongsByGame(ctx, gameID)
		if err != nil {
			return nil, err
		}
		for _, song := range songs {
			if song.FileType != "folder" || !filepath.IsLocal(filepath.FromSlash(song.FilePath)) {
				continue
			}
			dir := filepath.Join(l.SongsDirs[gameID], filepath.FromSlash(song.FilePath))
			if info, err := os.Lstat(dir); err != nil || !info.IsDir() {
				continue
			}
			video, _, err := visuals.VideoFile(dir)
			if err != nil {
				continue
			}
			found = append(found, SongFolder{song, dir, video})
		}
	}
	return found, nil
}

// Inventory describes what want covers. Files not hashed yet are read until
// deadline; those left are counted as pending, for the next time.
func (l Library) Inventory(ctx context.Context, want config.MediaSync, deadline time.Time) (Inventory, error) {
	inv := Inventory{Visuals: []Visual{}, SongVideos: []SongVideo{}}
	sum := func(path string, info fs.FileInfo) (string, bool, error) {
		if info.Size() == 0 || info.Size() > MaxFileBytes {
			return "", false, nil
		}
		sha, ok, err := cached(ctx, l.Store, path, info)
		if !ok && err == nil && time.Now().Before(deadline) {
			sha, err = Sum(ctx, l.Store, path, info)
			ok = err == nil
		}
		if !ok {
			inv.Pending++
		}
		return sha, ok, ctx.Err() // a file that cannot be read is tried again
	}
	files, err := l.Visuals(want)
	if err != nil {
		return inv, err
	}
	for _, f := range files {
		sha, ok, err := sum(f.Path, f.Info)
		if err != nil {
			return inv, err
		}
		if ok && len(inv.Visuals) < MaxEntries {
			inv.Visuals = append(inv.Visuals, Visual{f.Category, f.ID, sha, f.Info.Size(), f.Info.ModTime().UTC()})
		}
	}
	if !want.SongVideos {
		return inv, nil
	}
	folders, err := l.SongFolders(ctx)
	if err != nil {
		return inv, err
	}
	for _, f := range folders {
		if f.Video == nil || f.Song.FileHash == "" {
			continue
		}
		sha, ok, err := sum(filepath.Join(f.Dir, f.Video.Name()), f.Video)
		if err != nil {
			return inv, err
		}
		if ok && len(inv.SongVideos) < MaxEntries {
			inv.SongVideos = append(inv.SongVideos, SongVideo{GameID: f.Song.GameID, Path: f.Song.FilePath,
				ChartHash: f.Song.FileHash, Filename: f.Video.Name(), SHA256: sha,
				Size: f.Video.Size(), ModTime: f.Video.ModTime().UTC()})
		}
	}
	return inv, nil
}
