package setlists

import (
	"context"
	"errors"
	"slices"
	"strings"
	"unicode/utf8"

	"serverus/internal/db"
)

var (
	// ErrNoFile: the setlist has no file here to act on.
	ErrNoFile = errors.New("the setlist has no file on this computer")
	// ErrAction: Resolve knows import and overwrite.
	ErrAction = errors.New("action must be import or overwrite")
)

// Names is how a song is shown where it is not installed.
type Names struct{ Title, Artist string }

// Namer returns the names of the charts it knows, by lower-case MD5.
type Namer func(md5s []string) map[string]Names

// Unmanaged is a .setlist file that Serverus neither wrote nor imported.
type Unmanaged struct {
	Name  string `json:"name"`
	Songs int    `json:"songs"`
	Valid bool   `json:"valid"` // it can be imported
}

// Unmanaged lists the files of the folder that belong to no setlist.
func (m *Manager) Unmanaged(ctx context.Context) ([]Unmanaged, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.unmanaged(ctx, m.Dir())
}

func (m *Manager) unmanaged(ctx context.Context, dir string) ([]Unmanaged, error) {
	list := []Unmanaged{}
	if dir == "" || !isDir(dir) {
		return list, nil
	}
	rows, err := m.store.SetlistFiles(ctx)
	if err != nil {
		return nil, err
	}
	managed := map[string]bool{}
	for _, row := range rows {
		if row.Dir == dir {
			managed[strings.ToLower(row.Name)] = true
		}
	}
	files, err := listFiles(dir)
	if err != nil {
		return nil, err
	}
	for _, name := range files {
		if managed[strings.ToLower(name)] {
			continue
		}
		file := Unmanaged{Name: name}
		if data, err := readFile(join(dir, name)); err == nil {
			if entries, err := Parse(data); err == nil {
				file.Songs, file.Valid = len(entries), true
			}
		}
		list = append(list, file)
	}
	return list, nil
}

// Imported is what Import did.
type Imported struct {
	Imported int      `json:"imported"`
	Skipped  []string `json:"skipped"` // files that are not setlists
}

// Import takes the unmanaged setlist files into the store, as changed by nodeID.
// The files stay as they are.
func (m *Manager) Import(ctx context.Context, nodeID string, names Namer) (Imported, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	done := Imported{Skipped: []string{}}
	// First, so that a synced setlist takes the file that already holds it.
	report, err := m.apply(ctx)
	if err != nil {
		return done, err
	}
	files, err := m.unmanaged(ctx, report.Dir)
	if err != nil {
		return done, err
	}
	for _, file := range files {
		data, err := readFile(join(report.Dir, file.Name))
		var entries []Entry
		if err == nil {
			entries, err = Parse(data)
		}
		if err != nil {
			done.Skipped = append(done.Skipped, file.Name)
			continue
		}
		s, err := m.store.CreateSetlist(ctx, GameID, nameOf(file.Name), nodeID, items(entries, nil, names))
		if err != nil {
			return done, err
		}
		err = m.store.SetSetlistFile(ctx, db.SetlistFile{SetlistID: s.ID, Dir: report.Dir, Name: file.Name,
			Digest: digest(data), Revision: s.Revision()})
		if err != nil {
			return done, err
		}
		done.Imported++
	}
	_, err = m.apply(ctx)
	return done, err
}

// nameOf is the name of the setlist in the file.
func nameOf(file string) string {
	stem := file[:len(file)-len(Ext)]
	stem = strings.ToValidUTF8(stem, "_")
	for utf8.RuneCountInString(stem) > MaxNameRunes {
		_, size := utf8.DecodeLastRuneInString(stem)
		stem = stem[:len(stem)-size]
	}
	if name, ok := CleanName(stem); ok {
		return name
	}
	return "Setlist"
}

// items turns the songs of a file into a setlist's, keeping what old says of
// them and asking names about the rest.
func items(entries []Entry, old []db.SetlistItem, names Namer) []db.SetlistItem {
	known := map[string]db.SetlistItem{}
	for _, item := range old {
		known[item.MD5] = item
	}
	var unknown []string
	for _, e := range entries {
		if known[e.MD5].Title == "" {
			unknown = append(unknown, e.MD5)
		}
	}
	var found map[string]Names
	if len(unknown) > 0 && names != nil {
		found = names(slices.Compact(slices.Sorted(slices.Values(unknown))))
	}
	out := make([]db.SetlistItem, len(entries))
	for i, e := range entries {
		item := known[e.MD5]
		item.MD5, item.Speed = e.MD5, e.Speed
		if item.Title == "" {
			item.Title, item.Artist = found[e.MD5].Title, found[e.MD5].Artist
		}
		out[i] = item
	}
	return out
}

// Resolve settles a file changed outside Serverus: "import" takes the file's
// songs into the setlist, "overwrite" writes the setlist over the file.
func (m *Manager) Resolve(ctx context.Context, id, action, nodeID string, names Namer) error {
	if action != "import" && action != "overwrite" {
		return ErrAction
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	s, err := m.store.GetSetlist(ctx, id)
	if err != nil {
		return err
	}
	rows, err := m.store.SetlistFiles(ctx)
	if err != nil {
		return err
	}
	row, dir := rows[id], m.Dir()
	if row.Dir != dir || row.Name == "" {
		return ErrNoFile
	}
	data, err := readFile(join(dir, row.Name))
	if err != nil {
		return ErrNoFile
	}
	if !isSetlist(data) {
		return ErrHeader
	}
	if action == "import" {
		entries, err := Parse(data)
		if err != nil {
			return err
		}
		// Looked up before the change: names may read the store, which has one
		// connection, and the change holds it.
		next := items(entries, s.Items, names)
		s, err = m.store.ChangeSetlist(ctx, id, nodeID, func(s *db.Setlist) error {
			s.Items = next
			return nil
		})
		if err != nil {
			return err
		}
	} else {
		if data, err = Encode(entriesOf(s)); err != nil {
			return err
		}
		if err := writeFile(join(dir, row.Name), data); err != nil {
			return err
		}
	}
	row.Digest, row.Revision = digest(data), s.Revision()
	if err := m.store.SetSetlistFile(ctx, row); err != nil {
		return err
	}
	_, err = m.apply(ctx)
	return err
}
