package songpath

import (
	"errors"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
)

// Place checks that the folder at from may move to to, a cleaned path. It
// returns to with the folders that exist spelled as on disk, which is how scans
// will list them.
func Place(root, from, to string) (string, error) {
	if len(to) > len(from) && strings.EqualFold(to[:len(from)+1], from+"/") {
		return "", ErrInvalid // into itself
	}
	source := filepath.Join(root, filepath.FromSlash(from))
	moving, err := os.Lstat(source)
	if err != nil {
		return "", err
	}
	parts := strings.Split(to, "/")
	dir := root
	for i, part := range parts {
		full := filepath.Join(dir, part)
		info, err := os.Lstat(full)
		if errors.Is(err, fs.ErrNotExist) {
			break
		}
		if err != nil {
			return "", err
		}
		if i == len(parts)-1 {
			// Only a change of case may find itself there.
			if !os.SameFile(moving, info) || !strings.EqualFold(from, to) {
				return "", ErrExists
			}
			break
		}
		// A link or junction could lead outside the songs directory.
		if !info.IsDir() || info.Mode()&fs.ModeSymlink != 0 {
			return "", ErrExists
		}
		entries, err := os.ReadDir(dir)
		if err != nil {
			return "", err
		}
		for _, e := range entries {
			if strings.EqualFold(e.Name(), part) {
				parts[i] = e.Name()
				if e.Name() == part {
					break
				}
			}
		}
		dir = filepath.Join(dir, parts[i])
		if _, err := os.Stat(filepath.Join(dir, "song.ini")); err == nil {
			return "", ErrInsideSong // scans would not list it
		}
	}
	to = strings.Join(parts, "/")
	return to, checkLength(root, source, from, to)
}

// checkLength refuses to make the folder's files longer than Windows handles.
func checkLength(root, source, from, to string) error {
	if units(to) <= units(from) {
		return nil
	}
	longest := 0
	err := filepath.WalkDir(source, func(p string, _ fs.DirEntry, err error) error {
		if err == nil {
			longest = max(longest, units(p)-units(source))
		}
		return err
	})
	if err == nil && units(filepath.Join(root, filepath.FromSlash(to)))+longest >= maxPath {
		return ErrTooLong
	}
	return err
}

// Move renames the folder from to to, as returned by Place, making the folders
// on the way and removing those it leaves empty.
func Move(root, from, to string) error {
	full := func(rel string) string { return filepath.Join(root, filepath.FromSlash(rel)) }
	var made []string // deepest first
	for dir := path.Dir(to); dir != "."; dir = path.Dir(dir) {
		if _, err := os.Lstat(full(dir)); errors.Is(err, fs.ErrNotExist) {
			made = append(made, dir)
		}
	}
	err := os.MkdirAll(full(path.Dir(to)), 0o755)
	if err == nil {
		err = os.Rename(full(from), full(to))
	}
	if err != nil {
		for _, dir := range made {
			os.Remove(full(dir))
		}
		return err
	}
	RemoveEmptyParents(root, from)
	return nil
}

// RemoveEmptyParents removes the folders above rel that hold nothing.
func RemoveEmptyParents(root, rel string) {
	for dir := path.Dir(rel); dir != "."; dir = path.Dir(dir) {
		// Fails, and stops, at the first folder that still holds something.
		if os.Remove(filepath.Join(root, filepath.FromSlash(dir))) != nil {
			return
		}
	}
}
