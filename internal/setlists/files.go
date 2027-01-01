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
)

// Inside the setlists folder. Its files do not end in .setlist, so that the game
// does not list them.
const (
	backupDir   = ".serverus-backup"
	keptBackups = 5
)

// errNotFile: something else, such as a folder or a link, has the name.
var errNotFile = errors.New("not a regular file")

// readFile returns the bytes of a setlist file, at most one more than the
// largest that Parse takes. Links are not followed.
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
	return io.ReadAll(io.LimitReader(f, int64(maxFileBytes)+1))
}

func digest(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// isSetlist reports whether data starts as a setlist of the known version does.
// Only such a file may be replaced or moved.
func isSetlist(data []byte) bool { return strings.HasPrefix(string(data), magic) }

// writeFile puts data at path all at once. A setlist already there is copied to
// the backups first; any other file is left as it is.
func writeFile(path string, data []byte) error {
	old, err := readFile(path)
	switch {
	case errors.Is(err, fs.ErrNotExist):
	case err != nil:
		return err
	case !isSetlist(old):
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

// retire takes a setlist file away, keeping it among the backups. A file that is
// not a setlist stays.
func retire(path string) error {
	data, err := readFile(path)
	if errors.Is(err, fs.ErrNotExist) || errors.Is(err, errNotFile) || (err == nil && !isSetlist(data)) {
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

// listFiles names the .setlist files of dir, sorted.
func listFiles(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var names []string
	for _, e := range entries {
		if e.Type().IsRegular() && strings.EqualFold(filepath.Ext(e.Name()), Ext) {
			names = append(names, e.Name())
		}
	}
	slices.Sort(names)
	return names, nil
}
