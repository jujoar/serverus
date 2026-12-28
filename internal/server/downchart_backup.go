package server

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"strconv"

	"serverus/internal/downcharter"
	"serverus/internal/scanner"
)

// songBackup keeps the files a downchart replaces until it has fully succeeded.
type songBackup struct {
	dir     string
	targets []string
}

// backupTargets lists the files that result replaces.
func backupTargets(songPath string, result *downcharter.Result) []string {
	if result.Kind == downcharter.KindSng {
		return []string{songPath}
	}
	var targets []string
	for _, c := range result.Changes {
		targets = append(targets, filepath.Join(songPath, c.Name))
	}
	return targets
}

// backupFiles saves targets in a folder of root that scans ignore. Commit only
// renames over the originals, so a hard link keeps them without copying.
func backupFiles(root string, targets []string) (*songBackup, error) {
	dir, err := os.MkdirTemp(root, scanner.TempPrefix+"backup-*")
	if err != nil {
		return nil, err
	}
	b := &songBackup{dir: dir, targets: targets}
	for i, target := range targets {
		if os.Link(target, b.path(i)) == nil {
			continue
		}
		if err := copyFile(target, b.path(i)); err != nil { // no hard links here
			os.RemoveAll(dir)
			return nil, err
		}
	}
	return b, nil
}

func (b *songBackup) path(i int) string { return filepath.Join(b.dir, strconv.Itoa(i)) }

// restore puts back the originals that were replaced.
func (b *songBackup) restore() error {
	var errs []error
	for i, target := range b.targets {
		saved, err := os.Stat(b.path(i))
		if err != nil {
			errs = append(errs, err)
			continue
		}
		// Still the same file: it was never replaced.
		if now, err := os.Stat(target); err == nil && os.SameFile(saved, now) {
			continue
		}
		errs = append(errs, os.Rename(b.path(i), target))
	}
	return errors.Join(errs...)
}

func copyFile(from, to string) error {
	in, err := os.Open(from)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(to)
	if err != nil {
		return err
	}
	_, err = io.Copy(out, in)
	return errors.Join(err, out.Sync(), out.Close())
}
