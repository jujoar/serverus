package setlists

import (
	"bytes"
	"slices"
	"strings"
	"unicode/utf8"

	"serverus/internal/db"
	"serverus/internal/yarg"
)

// format is how the setlists are written for one game.
type format struct {
	target string
	// encode writes the file of a setlist, leaving out songs it cannot name.
	encode func(db.Setlist) ([]byte, error)
	// names are the file names a setlist's file may have, the one wanted first.
	names func(db.Setlist) []string
	// readable reports whether data is a file of this kind: only such a file may
	// be replaced or moved.
	readable func([]byte) bool
	// same reports whether two files hold the same setlist.
	same func(a, b []byte) bool
	// is reports whether data may be removed as the file of the setlist id.
	is func(data []byte, id string) bool
	// find names a file of dir that says it is the setlist, where one can.
	find func(dir string, s db.Setlist, claimed map[string]string) string
	// list names the setlist files of dir that may be managed or imported.
	list func(dir string) ([]string, error)
	// read takes the songs of a file, and its name and ID.
	read func(file string, data []byte) (incoming, error)
	// holds reports whether such a file can name the song.
	holds func(db.SetlistItem) bool
}

// incoming is a setlist as a file has it.
type incoming struct {
	name, id string
	items    []db.SetlistItem // a speed of 0 is not said
}

func entriesOf(s db.Setlist) []Entry {
	entries := []Entry{}
	for _, item := range s.Items {
		if item.MD5 != "" {
			entries = append(entries, Entry{MD5: item.MD5, Speed: item.Speed})
		}
	}
	return entries
}

var cloneHeroFormat = format{
	target: CloneHero,
	encode: func(s db.Setlist) ([]byte, error) { return Encode(entriesOf(s)) },
	names: func(s db.Setlist) []string {
		names := make([]string, maxSameName)
		for i := range names {
			names[i] = FileName(s.Name, i+1)
		}
		return names
	},
	readable: isSetlist,
	same:     bytes.Equal,
	is:       func([]byte, string) bool { return true },
	find:     func(string, db.Setlist, map[string]string) string { return "" },
	list:     listFiles,
	read: func(file string, data []byte) (incoming, error) {
		entries, err := Parse(data)
		in := incoming{name: nameOf(file, Ext)}
		for _, e := range entries {
			in.items = append(in.items, db.SetlistItem{MD5: e.MD5, Speed: e.Speed})
		}
		return in, err
	},
	holds: func(item db.SetlistItem) bool { return item.MD5 != "" },
}

func playlistOf(s db.Setlist) yarg.Playlist {
	p := yarg.Playlist{Name: s.Name, Author: "Serverus", ID: s.ID, SongHashes: []string{}}
	for _, item := range s.Items {
		if item.SHA1 != "" {
			p.SongHashes = append(p.SongHashes, item.SHA1)
		}
	}
	return p
}

// playlistFiles names the playlists of dir, which favorites.json is not one of.
func playlistFiles(dir string) ([]string, error) {
	names, err := listExt(dir, yarg.Ext)
	return slices.DeleteFunc(names, isFavorites), err
}

var yargFormat = format{
	target: YARG,
	encode: func(s db.Setlist) ([]byte, error) { return yarg.Encode(playlistOf(s)) },
	names:  func(s db.Setlist) []string { return []string{yarg.FileName(s.Name, s.ID)} },
	readable: func(data []byte) bool {
		_, err := yarg.Parse(data)
		return err == nil
	},
	same: func(a, b []byte) bool {
		x, errA := yarg.Parse(a)
		y, errB := yarg.Parse(b)
		return errA == nil && errB == nil && yarg.Same(x, y)
	},
	is: func(data []byte, id string) bool {
		p, err := yarg.Parse(data)
		return err == nil && strings.EqualFold(p.ID, id)
	},
	find: func(dir string, s db.Setlist, claimed map[string]string) string {
		names, _ := playlistFiles(dir)
		for _, name := range names {
			if claimed[strings.ToLower(name)] != "" {
				continue
			}
			data, err := readFile(join(dir, name))
			if p, bad := yarg.Parse(data); err == nil && bad == nil && strings.EqualFold(p.ID, s.ID) {
				return name
			}
		}
		return ""
	},
	list: playlistFiles,
	read: func(file string, data []byte) (incoming, error) {
		p, err := yarg.Parse(data)
		if err != nil {
			return incoming{}, err
		}
		in := incoming{name: cleanImported(p.Name, nameOf(file, yarg.Ext))}
		if yarg.ValidID(p.ID) {
			in.id = p.ID
		}
		for _, hash := range p.SongHashes {
			in.items = append(in.items, db.SetlistItem{SHA1: hash})
		}
		return in, nil
	},
	holds: func(item db.SetlistItem) bool { return item.SHA1 != "" },
}

// formatOf is the format of a target, Clone Hero's unless YARG is named.
func formatOf(target string) format {
	if target == YARG {
		return yargFormat
	}
	return cloneHeroFormat
}

// cleanImported fits name to what a setlist may be called, else fallback.
func cleanImported(name, fallback string) string {
	name = strings.ToValidUTF8(name, "_")
	for utf8.RuneCountInString(name) > MaxNameRunes {
		_, size := utf8.DecodeLastRuneInString(name)
		name = name[:len(name)-size]
	}
	if name, ok := CleanName(name); ok {
		return name
	}
	return fallback
}

// nameOf is the name of the setlist in the file.
func nameOf(file, ext string) string { return cleanImported(file[:len(file)-len(ext)], "Setlist") }
