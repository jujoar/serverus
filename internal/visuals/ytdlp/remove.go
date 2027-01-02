package ytdlp

import (
	"archive/zip"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// extractOne writes the entry called name, and nothing else, to target.
func extractOne(archive, name, target string) error {
	zr, err := zip.OpenReader(archive)
	if err != nil {
		return err
	}
	defer zr.Close()
	for _, f := range zr.File {
		if f.Name != name || !f.Mode().IsRegular() {
			continue
		}
		in, err := f.Open()
		if err != nil {
			return err
		}
		defer in.Close()
		tmp, err := os.CreateTemp(filepath.Dir(target), tempPrefix+"*")
		if err != nil {
			return err
		}
		defer os.Remove(tmp.Name())
		n, err := io.Copy(tmp, io.LimitReader(in, maxBinary+1))
		if err = errors.Join(err, tmp.Close()); err == nil && n > maxBinary {
			err = fmt.Errorf("%w: %s is too large", errRelease, name)
		}
		if err != nil {
			return err
		}
		return os.Rename(tmp.Name(), target)
	}
	return fmt.Errorf("%w: the archive has no %s", errRelease, name)
}

// sweep removes the temporary files a stopped install left.
func (m *Manager) sweep() {
	leftovers, _ := filepath.Glob(filepath.Join(m.Dir, tempPrefix+"*"))
	for _, path := range leftovers {
		os.Remove(path)
	}
}

// Remove deletes the tools Serverus installed, and nothing else: never one of
// the system's, nor another file of the folder.
func (m *Manager) Remove() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.job.State == JobRunning || m.inUse > 0 {
		return ErrBusy
	}
	m.job, m.versions = Job{}, nil
	m.sweep()
	for _, name := range []string{"yt-dlp", "deno"} {
		if err := os.Remove(m.exe(name)); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	os.Remove(m.Dir) // only if empty
	return nil
}
