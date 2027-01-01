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
	notes, err := readNotes(path, isFolder)
	if err != nil {
		return nil, err
	}
	hashes := make([]string, len(notes))
	for i, n := range notes {
		hashes[i] = n.md5
	}
	return hashes, nil
}

// SetlistHash is the one MD5 a setlist names the song at path by: that of
// notes.mid where there is one, else of notes.chart; "" if it has neither.
func SetlistHash(path string, isFolder bool) (string, error) {
	notes, err := readNotes(path, isFolder)
	if err != nil {
		return "", err
	}
	best := ""
	for _, n := range notes {
		if best == "" || strings.EqualFold(n.name, "notes.mid") {
			best = n.md5
		}
	}
	return best, nil
}

type notesFile struct{ name, md5 string }

func readNotes(path string, isFolder bool) ([]notesFile, error) {
	if isFolder {
		return folderNotes(path)
	}
	return sngNotes(path)
}

func folderNotes(dir string) ([]notesFile, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	notes := []notesFile{}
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
		notes = append(notes, notesFile{e.Name(), sum})
	}
	return notes, nil
}

func sngNotes(path string) ([]notesFile, error) {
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
	notes := []notesFile{}
	for _, entry := range pkg.Entries {
		if !isNotes(entry.Name) {
			continue
		}
		sum, err := hash(pkg.File(f, entry))
		if err != nil {
			return nil, err
		}
		notes = append(notes, notesFile{entry.Name, sum})
	}
	return notes, nil
}

func hash(r io.Reader) (string, error) {
	h := md5.New()
	if _, err := io.Copy(h, io.LimitReader(r, maxNotes)); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}
