package setlists

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"slices"
	"strings"

	"serverus/internal/db"
)

// applyOne writes the file of one setlist; row is empty if it has none in dir.
func (m *Manager) applyOne(ctx context.Context, f format, dir string, s db.Setlist, row db.SetlistFile,
	claimed map[string]string) File {
	data, err := f.encode(s)
	if err != nil {
		m.logger.Warn("setlist cannot be written", "setlist", s.Name, "err", err)
		return File{row.Name, StateError}
	}
	stored := row
	note := func(next db.SetlistFile) bool {
		next.SetlistID, next.Target, next.Dir = s.ID, f.target, dir
		if next == stored {
			return true
		}
		if err := m.store.SetSetlistFile(ctx, next); err != nil {
			m.logger.Warn("setlist file not noted", "setlist", s.Name, "err", err)
			return false
		}
		return true
	}
	own := row.Name
	if own == "" || missing(join(dir, own)) {
		if own != "" { // removed, or renamed by the game
			delete(claimed, strings.ToLower(own))
		}
		// A file that says it is this setlist is it, as changed outside Serverus.
		if own = f.find(dir, s, claimed); own != "" {
			row = db.SetlistFile{Name: own, Revision: s.Revision()}
		}
	}
	if own != "" {
		current, err := readFile(join(dir, own))
		switch {
		case errors.Is(err, fs.ErrNotExist): // removed by hand: written again
			own = ""
		case err != nil:
			return File{own, StateUnreadable}
		case f.same(current, data):
			data = current // the game may write the same setlist another way
		case digest(current) != row.Digest:
			// Changed outside Serverus. Only a mirror takes it back, and only
			// once the setlist itself has changed.
			if !f.readable(current) {
				return File{own, StateUnreadable}
			}
			if !m.mirror() || row.Revision == s.Revision() {
				claimed[strings.ToLower(own)] = s.ID
				if !note(row) {
					return File{own, StateError}
				}
				return File{own, StateChanged}
			}
		}
	}
	name, err := place(f, dir, s, data, own, claimed)
	if err != nil {
		m.logger.Warn("setlist not written", "setlist", s.Name, "err", err)
		return File{own, StateError}
	}
	if !note(db.SetlistFile{Name: name, Digest: digest(data), Revision: s.Revision()}) {
		return File{name, StateError}
	}
	return File{name, StateSynced}
}

func missing(path string) bool {
	_, err := os.Lstat(path)
	return errors.Is(err, fs.ErrNotExist)
}

// place writes data under the name the setlist is to have, moving it from own if
// it was renamed, and returns that name.
func place(f format, dir string, s db.Setlist, data []byte, own string, claimed map[string]string) (string, error) {
	name := chooseName(f, dir, s, data, own, claimed)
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
	if err != nil || digest(current) != digest(data) {
		if err := writeFile(join(dir, name), data, f.readable); err != nil {
			return "", err
		}
	}
	claimed[strings.ToLower(name)] = s.ID
	if own != "" && !sameFile {
		delete(claimed, strings.ToLower(own))
		if err := retire(join(dir, own), f.readable); err != nil {
			return "", err
		}
	}
	return name, nil
}

// chooseName keeps own while it fits the setlist. Else it is the first name that
// no other setlist has and that holds no other file.
func chooseName(f format, dir string, s db.Setlist, data []byte, own string, claimed map[string]string) string {
	names := f.names(s)
	if own != "" {
		if i := slices.IndexFunc(names, func(n string) bool { return strings.EqualFold(n, own) }); i >= 0 {
			return names[i]
		}
	}
	for _, name := range names {
		if id := claimed[strings.ToLower(name)]; id != "" && id != s.ID {
			continue
		}
		current, err := readFile(join(dir, name))
		// A file that is there already with these songs is this setlist's.
		if errors.Is(err, fs.ErrNotExist) || (err == nil && f.same(current, data)) {
			return name
		}
	}
	return ""
}
