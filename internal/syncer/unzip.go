package syncer

import (
	"archive/zip"
	"fmt"
	"os"
	"path/filepath"

	"serverus/internal/downloader/archive"
)

// unzip extracts a peer's song archive into dir: regular files with safe names,
// at most limit bytes in total.
func unzip(file, dir string, limit int64) error {
	r, err := zip.OpenReader(file)
	if err != nil {
		return err
	}
	defer r.Close()
	if err := os.Mkdir(dir, 0o755); err != nil {
		return err
	}
	for _, entry := range r.File {
		target, err := safePath(dir, entry.Name)
		if err != nil || !entry.Mode().IsRegular() {
			return fmt.Errorf("unsafe archive entry %q", entry.Name)
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		n, err := archive.WriteEntry(entry, target, limit)
		if err != nil {
			return err
		}
		limit -= n
	}
	return nil
}
