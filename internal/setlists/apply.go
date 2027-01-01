package setlists

import (
	"bytes"
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"serverus/internal/db"
)

func join(dir, name string) string { return filepath.Join(dir, filepath.Base(name)) }

func entriesOf(s db.Setlist) []Entry {
	entries := make([]Entry, len(s.Items))
	for i, item := range s.Items {
		entries[i] = Entry{MD5: item.MD5, Speed: item.Speed}
	}
	return entries
}

// applyOne writes the file of one setlist; row is empty if it has none in dir.
func (m *Manager) applyOne(ctx context.Context, dir string, s db.Setlist, row db.SetlistFile, claimed map[string]string) File {
	data, err := Encode(entriesOf(s))
	if err != nil {
		m.logger.Warn("setlist cannot be written", "setlist", s.Name, "err", err)
		return File{row.Name, StateError}
	}
	own := row.Name
	if own != "" {
		current, err := readFile(join(dir, own))
		switch {
		case errors.Is(err, fs.ErrNotExist): // removed by hand: written again
			delete(claimed, strings.ToLower(own))
			own = ""
		case err != nil:
			return File{own, StateUnreadable}
		case !bytes.Equal(current, data) && digest(current) != row.Digest:
			// Changed outside Serverus. Only a mirror takes it back, and only
			// once the setlist itself has changed.
			if !isSetlist(current) {
				return File{own, StateUnreadable}
			}
			if !m.mirror() || row.Revision == s.Revision() {
				return File{own, StateChanged}
			}
		}
	}
	name, err := place(dir, s, data, own, claimed)
	if err != nil {
		m.logger.Warn("setlist not written", "setlist", s.Name, "err", err)
		return File{own, StateError}
	}
	next := db.SetlistFile{SetlistID: s.ID, Dir: dir, Name: name, Digest: digest(data), Revision: s.Revision()}
	if next != row {
		if err := m.store.SetSetlistFile(ctx, next); err != nil {
			m.logger.Warn("setlist file not noted", "setlist", s.Name, "err", err)
			return File{name, StateError}
		}
	}
	return File{name, StateSynced}
}

// place writes data under the name the setlist is to have, moving it from own if
// it was renamed, and returns that name.
func place(dir string, s db.Setlist, data []byte, own string, claimed map[string]string) (string, error) {
	name := chooseName(dir, s, data, own, claimed)
	if name == "" {
		return "", errors.New("no free file name")
	}
	sameFile := own != "" && strings.EqualFold(name, own) // Windows ignores case
	if sameFile && name != own {
		if err := os.Rename(join(dir, own), join(dir, name)); err != nil {
			return "", err
		}
	}
	current, err := readFile(join(dir, name))
	if err != nil || !bytes.Equal(current, data) {
		if err := writeFile(join(dir, name), data); err != nil {
			return "", err
		}
	}
	claimed[strings.ToLower(name)] = s.ID
	if own != "" && !sameFile {
		delete(claimed, strings.ToLower(own))
		if err := retire(join(dir, own)); err != nil {
			return "", err
		}
	}
	return name, nil
}

// chooseName keeps own while it fits the setlist's name. Else it is the first
// name that no other setlist has and that holds no other file.
func chooseName(dir string, s db.Setlist, data []byte, own string, claimed map[string]string) string {
	if own != "" && namedFor(own, s.Name) {
		for n := 1; n <= maxSameName; n++ {
			if name := FileName(s.Name, n); strings.EqualFold(name, own) {
				return name
			}
		}
	}
	for n := 1; n <= maxSameName; n++ {
		name := FileName(s.Name, n)
		if id := claimed[strings.ToLower(name)]; id != "" && id != s.ID {
			continue
		}
		current, err := readFile(join(dir, name))
		// A file that is there already with these songs is this setlist's.
		if errors.Is(err, fs.ErrNotExist) || (err == nil && bytes.Equal(current, data)) {
			return name
		}
	}
	return ""
}
