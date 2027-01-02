package syncer

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"

	"serverus/internal/scanner"
)

// songVideos names the video.* files directly in dir.
func songVideos(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	var names []string
	for _, e := range entries {
		if !e.IsDir() && scanner.IsSongVideo(e.Name()) {
			names = append(names, e.Name())
		}
	}
	return names, err
}

// removeSongVideos drops the videos of a song folder that is still being built.
func removeSongVideos(dir string) error {
	names, err := songVideos(dir)
	for _, name := range names {
		err = errors.Join(err, os.Remove(filepath.Join(dir, name)))
	}
	return err
}

// carryVideos moves the videos of the song folder old into fresh, which is about
// to replace it, in place of any there. undo moves them back.
func carryVideos(old, fresh string) (undo func() error, err error) {
	var moved []string
	undo = func() error {
		var errs []error
		for _, name := range moved {
			errs = append(errs, os.Rename(filepath.Join(fresh, name), filepath.Join(old, name)))
		}
		return errors.Join(errs...)
	}
	names, err := songVideos(old)
	if err != nil || len(names) == 0 {
		return undo, err
	}
	if err := removeSongVideos(fresh); err != nil {
		return undo, err
	}
	for _, name := range names {
		if err := os.Rename(filepath.Join(old, name), filepath.Join(fresh, name)); err != nil {
			return undo, errors.Join(err, undo())
		}
		moved = append(moved, name)
	}
	return undo, nil
}
