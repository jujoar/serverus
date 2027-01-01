package setlists

import (
	"context"
	"errors"
	"strconv"
	"strings"

	"serverus/internal/db"
	"serverus/internal/yarg"
)

var (
	// ErrNoFile: the setlist has no file here to act on.
	ErrNoFile = errors.New("the setlist has no file on this computer")
	// ErrAction: Resolve knows import and overwrite.
	ErrAction = errors.New("action must be import or overwrite")
)

// Unmanaged is a file that Serverus neither wrote nor imported.
type Unmanaged struct {
	Name  string `json:"name"`
	Songs int    `json:"songs"`
	Valid bool   `json:"valid"` // it can be imported
}

// Unmanaged lists the files of a target's folder that belong to no setlist.
func (m *Manager) Unmanaged(ctx context.Context, target string) ([]Unmanaged, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.unmanaged(ctx, formatOf(target), m.dirOf(target))
}

func (m *Manager) dirOf(target string) string {
	if target == YARG {
		return m.YARGDir()
	}
	return m.Dir()
}

func (m *Manager) unmanaged(ctx context.Context, f format, dir string) ([]Unmanaged, error) {
	list := []Unmanaged{}
	if dir == "" || !isDir(dir) {
		return list, nil
	}
	rows, err := m.store.SetlistFiles(ctx, f.target)
	if err != nil {
		return nil, err
	}
	managed := map[string]bool{}
	for _, row := range rows {
		if row.Dir == dir {
			managed[strings.ToLower(row.Name)] = true
		}
	}
	files, err := f.list(dir)
	if err != nil {
		return nil, err
	}
	// YARG leaves out a playlist with the ID of its favorites.
	var favoritesID string
	if p, ok := favorites(dir); ok && f.target == YARG {
		favoritesID = p.ID
	}
	for _, name := range files {
		if managed[strings.ToLower(name)] {
			continue
		}
		file := Unmanaged{Name: name}
		if data, err := readFile(join(dir, name)); err == nil {
			if favoritesID != "" && f.is(data, favoritesID) {
				continue
			}
			if in, err := f.read(name, data); err == nil {
				file.Songs, file.Valid = len(in.items), true
			}
		}
		list = append(list, file)
	}
	return list, nil
}

// favorites reads YARG's favorites of the playlists folder dir.
func favorites(dir string) (yarg.Playlist, bool) {
	data, err := readFile(join(dir, yarg.FavoritesFile))
	if err != nil {
		return yarg.Playlist{}, false
	}
	p, err := yarg.Parse(data)
	return p, err == nil
}

// The name a copy of YARG's favorites is given.
const favoritesName = "YARG Favorites"

// Favorites counts the songs of YARG's favorites, 0 if a setlist has just those.
func (m *Manager) Favorites(ctx context.Context) (int, error) {
	p, ok := favorites(m.YARGDir())
	if !ok || m.YARGDir() == "" || len(p.SongHashes) == 0 {
		return 0, nil
	}
	lists, err := m.store.ListSetlists(ctx, false)
	if err != nil {
		return 0, err
	}
	want := strings.Join(p.SongHashes, ",")
	for _, s := range lists {
		if strings.Join(playlistOf(s).SongHashes, ",") == want {
			return 0, nil
		}
	}
	return len(p.SongHashes), nil
}

// Imported is what Import did.
type Imported struct {
	Imported int      `json:"imported"`
	Skipped  []string `json:"skipped"` // files that are not setlists
}

// ImportOptions say what Import takes.
type ImportOptions struct {
	Target    string // Clone Hero unless YARG
	Favorites bool   // also copy YARG's favorites, which stay as they are
}

// Import takes the unmanaged files of a target into the store, as changed by
// nodeID.
func (m *Manager) Import(ctx context.Context, nodeID string, lookup Lookup, opt ImportOptions) (Imported, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	done := Imported{Skipped: []string{}}
	f := formatOf(opt.Target)
	// First, so that a synced setlist takes the file that already holds it.
	report, err := m.apply(ctx)
	if err != nil {
		return done, err
	}
	dir := report.Dir
	if f.target == YARG {
		dir = report.YARG.Dir
	}
	files, err := m.unmanaged(ctx, f, dir)
	if err != nil {
		return done, err
	}
	for _, file := range files {
		data, err := readFile(join(dir, file.Name))
		var in incoming
		if err == nil {
			in, err = f.read(file.Name, data)
		}
		if err != nil {
			done.Skipped = append(done.Skipped, file.Name)
			continue
		}
		// A playlist keeps its ID where that is free, and so stays the same file.
		s, err := m.store.CreateSetlistAs(ctx, in.id, GameID, in.name, nodeID, fill(ctx, in.items, nil, lookup))
		if err != nil {
			return done, err
		}
		err = m.store.SetSetlistFile(ctx, db.SetlistFile{SetlistID: s.ID, Target: f.target, Dir: dir,
			Name: file.Name, Digest: digest(data), Revision: s.Revision()})
		if err != nil {
			return done, err
		}
		done.Imported++
	}
	if opt.Favorites && f.target == YARG {
		copied, err := m.importFavorites(ctx, nodeID, lookup)
		if err != nil {
			return done, err
		}
		done.Imported += copied
	}
	_, err = m.apply(ctx)
	return done, err
}

// importFavorites copies YARG's favorites into a setlist of its own, which gets
// a playlist of its own. favorites.json is not touched.
func (m *Manager) importFavorites(ctx context.Context, nodeID string, lookup Lookup) (int, error) {
	if n, err := m.Favorites(ctx); err != nil || n == 0 {
		return 0, err
	}
	p, ok := favorites(m.YARGDir())
	if !ok {
		return 0, nil
	}
	lists, err := m.store.ListSetlists(ctx, false)
	if err != nil {
		return 0, err
	}
	taken := map[string]bool{}
	for _, s := range lists {
		taken[strings.ToLower(s.Name)] = true
	}
	name := favoritesName
	for n := 2; taken[strings.ToLower(name)]; n++ {
		name = favoritesName + " " + strconv.Itoa(n)
	}
	var items []db.SetlistItem
	for _, hash := range p.SongHashes {
		items = append(items, db.SetlistItem{SHA1: hash})
	}
	_, err = m.store.CreateSetlist(ctx, GameID, name, nodeID, fill(ctx, items, nil, lookup))
	if err != nil {
		return 0, err
	}
	return 1, nil
}
