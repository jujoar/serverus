package visuals

import (
	"cmp"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
	"unicode"
)

// ErrUnsafe means a name that could lead out of its folder, or to a file that is
// no visual.
var ErrUnsafe = errors.New("unsafe or unsupported file name")

// Item is one visual on disk.
type Item struct {
	// ID names the item within its category: the file name, or for a video
	// highway its folder and file, joined by "|", which no file name holds.
	ID       string    `json:"id"`
	Name     string    `json:"name"`
	Kind     string    `json:"kind"`
	Size     int64     `json:"size"`
	Modified time.Time `json:"modified_at"`
	// Ignored means Clone Hero does not play this video highway: it plays only
	// a .webm, in a folder of its own.
	Ignored bool `json:"ignored_by_game,omitempty"`
}

const idSeparator = "|"

// plain reports whether name is a bare, visible file name.
func plain(name string) bool {
	return name != "" && !strings.HasPrefix(name, ".") && !strings.ContainsAny(name, `/\:|`) &&
		!strings.ContainsFunc(name, unicode.IsControl) && filepath.IsLocal(name)
}

func highwayFile(name string) bool {
	return strings.EqualFold(strings.TrimSuffix(name, filepath.Ext(name)), highwayStem) &&
		Allowed(Highways, name) && Kind(name) == KindVideo
}

// files lists the regular files of dir: links are not followed.
func files(dir string) ([]fs.FileInfo, error) {
	entries, err := os.ReadDir(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var found []fs.FileInfo
	for _, e := range entries {
		if !e.Type().IsRegular() || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		if info, err := e.Info(); err == nil { // gone meanwhile otherwise
			found = append(found, info)
		}
	}
	return found, nil
}

// List returns the visuals of a category below the Custom folder, by name.
func List(root string, c Category) ([]Item, error) {
	items := []Item{}
	if root == "" {
		return items, nil
	}
	found, err := files(filepath.Join(root, folders[c]))
	if err != nil {
		return nil, err
	}
	for _, info := range found {
		name := info.Name()
		if plain(name) && Allowed(c, name) {
			items = append(items, Item{ID: name, Name: name, Kind: Kind(name), Size: info.Size(), Modified: info.ModTime(),
				Ignored: c == Highways && Kind(name) == KindVideo})
		}
	}
	if c == Highways {
		animated, err := listVideoHighways(filepath.Join(root, videoHighways))
		if err != nil {
			return nil, err
		}
		items = append(items, animated...)
	}
	slices.SortFunc(items, func(a, b Item) int {
		return cmp.Or(cmp.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)), cmp.Compare(a.ID, b.ID))
	})
	return items, nil
}

func listVideoHighways(dir string) ([]Item, error) {
	entries, err := os.ReadDir(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var items []Item
	for _, e := range entries {
		if !e.IsDir() || !plain(e.Name()) {
			continue
		}
		found, err := files(filepath.Join(dir, e.Name()))
		if err != nil {
			return nil, err
		}
		for _, info := range found {
			if highwayFile(info.Name()) {
				items = append(items, Item{ID: e.Name() + idSeparator + info.Name(), Name: e.Name(), Kind: KindVideo,
					Size: info.Size(), Modified: info.ModTime(), Ignored: ext(info.Name()) != ".webm"})
			}
		}
	}
	return items, nil
}

// Resolve returns the file of an item. It is ErrUnsafe for an ID that names
// anything else, and fs.ErrNotExist if there is no such file.
func Resolve(root string, c Category, id string) (string, fs.FileInfo, error) {
	if root == "" {
		return "", nil, fs.ErrNotExist
	}
	dir, name := filepath.Join(root, folders[c]), id
	if folder, file, ok := strings.Cut(id, idSeparator); ok {
		if c != Highways || !plain(folder) || !highwayFile(file) {
			return "", nil, ErrUnsafe
		}
		dir, name = filepath.Join(root, videoHighways, folder), file
		info, err := os.Lstat(dir)
		if err != nil {
			return "", nil, err
		}
		if !info.IsDir() {
			return "", nil, ErrUnsafe
		}
	}
	if !plain(name) || !Allowed(c, name) {
		return "", nil, ErrUnsafe
	}
	full := filepath.Join(dir, name)
	info, err := os.Lstat(full)
	if err != nil {
		return "", nil, err
	}
	if !info.Mode().IsRegular() {
		return "", nil, ErrUnsafe
	}
	return full, info, nil
}

// Doomed is what deleting the file of an item removes: the file, or the whole
// folder of a video highway holding nothing but it and the game's settings.
func Doomed(id, full string) string {
	if !strings.Contains(id, idSeparator) {
		return full
	}
	entries, err := os.ReadDir(filepath.Dir(full))
	if err != nil {
		return full
	}
	for _, e := range entries {
		if e.Name() != filepath.Base(full) && (e.IsDir() || !strings.EqualFold(e.Name(), "config.ini")) {
			return full
		}
	}
	return filepath.Dir(full)
}
