package songini

import (
	"errors"
	"os"
	"path/filepath"
)

// WriteFile replaces the file at path as a whole: a reader sees the old content
// or the new, never a part. The temporary file begins with prefix, which scans
// must ignore.
func WriteFile(path, prefix string, data []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), prefix+"ini-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name()) // gone already after the rename
	_, err = tmp.Write(data)
	if err := errors.Join(err, tmp.Sync(), tmp.Close()); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}
