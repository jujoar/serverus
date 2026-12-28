package syncer

import (
	"archive/zip"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// unzip extracts a peer's song archive into dir: regular files with safe names,
// at most limit bytes in total.
func unzip(archive, dir string, limit int64) error {
	r, err := zip.OpenReader(archive)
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
		n, err := extract(entry, target, limit)
		if err != nil {
			return err
		}
		limit -= n
	}
	return nil
}

func extract(entry *zip.File, target string, limit int64) (int64, error) {
	in, err := entry.Open()
	if err != nil {
		return 0, err
	}
	defer in.Close()
	out, err := os.OpenFile(target, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if err != nil {
		return 0, err
	}
	defer out.Close()
	n, err := io.Copy(out, io.LimitReader(in, limit+1))
	if err == nil && n > limit {
		err = errors.New("archive larger than announced")
	}
	if err != nil {
		return n, err
	}
	return n, out.Close()
}
