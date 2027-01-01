package updater

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"time"
)

const (
	oldSuffix = ".old" // the version that was running
	newSuffix = ".new" // the next one, before it takes the name
)

// swap puts the verified file in the place of exe. Windows lets a running exe be
// renamed, though not overwritten.
func swap(exe, verified string) error {
	next, old := exe+newSuffix, exe+oldSuffix
	// Beside exe first: a rename does not cross drives.
	if err := copyFile(verified, next); err != nil {
		os.Remove(next)
		return fmt.Errorf("write beside Serverus: %w", err)
	}
	if err := os.Remove(old); !missing(err) {
		os.Remove(next)
		return err
	}
	if err := os.Rename(exe, old); err != nil {
		os.Remove(next)
		return err
	}
	if err := os.Rename(next, exe); err != nil {
		return errors.Join(err, os.Rename(old, exe), os.Remove(next))
	}
	return nil
}

func copyFile(from, to string) error {
	in, err := os.Open(from)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(to, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o755)
	if err != nil {
		return err
	}
	_, err = io.Copy(out, in)
	return errors.Join(err, out.Sync(), out.Close())
}

// Relaunch starts the swapped-in version; call it once everything has shut
// down, so that the port and the instance lock are free. It does nothing if no
// update asked for it. If the new exe cannot start, the old one comes back.
func (s *Service) Relaunch() error {
	s.mu.Lock()
	pending := s.relaunch
	s.relaunch = false
	s.mu.Unlock()
	if !pending {
		return nil
	}
	exe := s.opts.Exe
	_, err := s.opts.Start(exe, s.relaunchArgs()...)
	if err == nil {
		return nil
	}
	if back := errors.Join(os.Rename(exe, exe+newSuffix), os.Rename(exe+oldSuffix, exe)); back != nil {
		return errors.Join(err, back)
	}
	_, again := s.opts.Start(exe, s.restartArgs()...)
	return errors.Join(fmt.Errorf("the new version did not start: %w", err), again)
}

// Cleanup removes what earlier updates left behind. The process that started
// this one may still be exiting, so the old exe gets some tries.
func Cleanup(exe, tempDir string, tries int, pause time.Duration) {
	if left, err := filepath.Glob(filepath.Join(tempDir, tempPattern+"*")); err == nil {
		for _, dir := range left {
			os.RemoveAll(dir) // a running installer keeps its own file
		}
	}
	os.Remove(exe + newSuffix)
	for range tries {
		if missing(os.Remove(exe + oldSuffix)) {
			return
		}
		time.Sleep(pause)
	}
}

// missing reports whether a removal left nothing behind.
func missing(err error) bool { return err == nil || errors.Is(err, fs.ErrNotExist) }
