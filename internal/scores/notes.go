package scores

import (
	"crypto/md5"
	"encoding/hex"
	"io"
	"os"
	"path/filepath"
	"strings"

	"serverus/internal/sng"
)

const maxNotes = 64 << 20

// The files Clone Hero identifies a chart by. Both are hashed where a song has
// both, so that which one the game loaded does not matter.
func isNotes(name string) bool {
	return strings.EqualFold(name, "notes.mid") || strings.EqualFold(name, "notes.chart")
}

// NotesHashes returns the lower-case hex MD5 of each notes file of a song folder
// or .sng at path. A .sng laid out unexpectedly has none.
func NotesHashes(path string, isFolder bool) ([]string, error) {
	if isFolder {
		return folderHashes(path)
	}
	return sngHashes(path)
}

func folderHashes(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	hashes := []string{}
	for _, e := range entries {
		// A link could lead out of the song.
		if !e.Type().IsRegular() || !isNotes(e.Name()) {
			continue
		}
		f, err := os.Open(filepath.Join(dir, e.Name()))
		if err != nil {
			return nil, err
		}
		sum, err := hash(f)
		f.Close()
		if err != nil {
			return nil, err
		}
		hashes = append(hashes, sum)
	}
	return hashes, nil
}

func sngHashes(path string) ([]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return nil, err
	}
	pkg, err := sng.Open(f, info.Size())
	if err != nil {
		return nil, err
	}
	hashes := []string{}
	for _, entry := range pkg.Entries {
		if !isNotes(entry.Name) {
			continue
		}
		sum, err := hash(pkg.File(f, entry))
		if err != nil {
			return nil, err
		}
		hashes = append(hashes, sum)
	}
	return hashes, nil
}

func hash(r io.Reader) (string, error) {
	h := md5.New()
	if _, err := io.Copy(h, io.LimitReader(r, maxNotes)); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}
