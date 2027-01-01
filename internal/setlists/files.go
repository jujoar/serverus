package setlists

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"serverus/internal/yarg"
)

// Inside a setlists folder. Its files end in neither .setlist nor .json, so that
// the games do not list them.
const (
	backupDir   = ".serverus-backup"
	keptBackups = 5
)

var (
	// errNotFile: something else, such as a folder or a link, has the name.
	errNotFile = errors.New("not a regular file")
	// errFavorites guards YARG's favorites, whatever else goes wrong.
	errFavorites = errors.New("favorites.json is never written")
)

// The largest file read: a playlist may be larger than any setlist.
var maxRead = int64(max(maxFileBytes, yarg.MaxFileBytes)) + 1

func join(dir, name string) string { return filepath.Join(dir, filepath.Base(name)) }

func isFavorites(name string) bool { return strings.EqualFold(name, yarg.FavoritesFile) }

// readFile returns the bytes of a setlist file, cut off past the largest that is
// parsed. Links are not followed.
func readFile(path string) ([]byte, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, errNotFile
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return io.ReadAll(io.LimitReader(f, maxRead))
}

func digest(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// isSetlist reports whether data starts as a setlist of the known version does.
func isSetlist(data []byte) bool { return strings.HasPrefix(string(data), magic) }

// writeFile puts data at path all at once. A file of the kind readable knows is
// copied to the backups first; any other file is left as it is.
func writeFile(path string, data []byte, readable func([]byte) bool) error {
	if isFavorites(filepath.Base(path)) {
		return errFavorites
	}
	old, err := readFile(path)
	switch {
	case errors.Is(err, fs.ErrNotExist):
	case err != nil:
		return err
	case !readable(old):
		return ErrHeader
	default:
		if err := backUp(path, old); err != nil {
			return fmt.Errorf("back up setlist: %w", err)
		}
	}
	return atomicWrite(path, data)
}

func atomicWrite(path string, data []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".serverus-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name()) // fails harmlessly once renamed
	_, err = tmp.Write(data)
	if err == nil {
		err = tmp.Sync()
	}
	if closeErr := tmp.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

// backUp keeps data as the newest backup of the file at path, and drops that
// file's oldest ones.
func backUp(path string, data []byte) error {
	dir := filepath.Join(filepath.Dir(path), backupDir)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	prefix := filepath.Base(path) + "."
	// Sorts by age. The digest keeps two writes within a millisecond apart.
	name := prefix + time.Now().UTC().Format("20060102-150405.000") + "-" + digest(data)[:8] + ".bak"
	if err := atomicWrite(filepath.Join(dir, name), data); err != nil {
		return err
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil // the backup is made; the old ones can wait
	}
	var older []string // sorted by ReadDir
	for _, e := range entries {
		if rest, ok := strings.CutPrefix(e.Name(), prefix); ok && strings.HasSuffix(rest, ".bak") {
			older = append(older, e.Name())
		}
	}
	for _, old := range older[:max(len(older)-keptBackups, 0)] {
		_ = os.Remove(filepath.Join(dir, old))
	}
	return nil
}

// retire takes a file away, keeping it among the backups. One that ours does not
// claim stays.
func retire(path string, ours func([]byte) bool) error {
	if isFavorites(filepath.Base(path)) {
		return nil
	}
	data, err := readFile(path)
	if errors.Is(err, fs.ErrNotExist) || errors.Is(err, errNotFile) || (err == nil && !ours(data)) {
		return nil
	}
	if err == nil {
		err = backUp(path, data)
	}
	if err != nil {
		return err
	}
	return os.Remove(path)
}

// listExt names the files of dir with the extension ext, sorted.
func listExt(dir, ext string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var names []string
	for _, e := range entries {
		if e.Type().IsRegular() && strings.EqualFold(filepath.Ext(e.Name()), ext) {
			names = append(names, e.Name())
		}
	}
	slices.Sort(names)
	return names, nil
}

// listFiles names the .setlist files of dir, sorted.
func listFiles(dir string) ([]string, error) { return listExt(dir, Ext) }
