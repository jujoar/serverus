package doctor

import (
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"serverus/internal/media"
	"serverus/internal/scanner"
)

// item is a song, or what was meant to be one, found on disk.
type item struct {
	rel        string
	sng        bool
	nested     bool // a song folder that hides other songs inside
	unreadable bool
}

// holds says what is in a folder or below it.
type holds struct {
	song    bool // a .sng or a folder with a song.ini, which scans list
	content bool // those, or loose notes or audio
}

func isNotes(name string) bool {
	return strings.EqualFold(name, "notes.chart") || strings.EqualFold(name, "notes.mid")
}

func isSng(name string) bool { return strings.EqualFold(path.Ext(name), ".sng") }

// walk adds what it finds below rel to out. A folder that only holds other songs
// is a pack, not a song, so that deleting what is listed never takes a song
// that is not. rel "." is the songs directory itself, which is never listed.
func walk(root, rel string, out *[]item) (holds, error) {
	entries, err := os.ReadDir(filepath.Join(root, filepath.FromSlash(rel)))
	if err != nil {
		if rel == "." {
			return holds{}, err
		}
		*out = append(*out, item{rel: rel, unreadable: true})
		return holds{content: true}, nil
	}
	var ini, loose, sngs, children = false, false, holds{}, holds{}
	var inner []item
	for _, e := range entries {
		name := e.Name()
		if strings.HasPrefix(name, scanner.TempPrefix) {
			continue
		}
		child := path.Join(rel, name)
		switch {
		case e.IsDir():
			h, err := walk(root, child, &inner)
			if err != nil {
				return holds{}, err
			}
			children.song, children.content = children.song || h.song, children.content || h.content
		case !e.Type().IsRegular(): // links are not followed
		case isSng(name):
			sngs = holds{song: true, content: true}
			inner = append(inner, item{rel: child, sng: true})
		case strings.EqualFold(name, "song.ini"):
			ini = true
		case isNotes(name) || media.IsStem(name):
			loose = true
		}
	}
	below := holds{song: sngs.song || children.song, content: sngs.content || children.content}
	switch {
	case rel == ".":
		*out = append(*out, inner...)
	case ini: // one song to a scan, with all that is inside it
		*out = append(*out, item{rel: rel, nested: below.song})
		return holds{song: true, content: true}, nil
	case below.content:
		*out = append(*out, inner...)
	case loose || len(entries) == 0:
		*out = append(*out, item{rel: rel})
		return holds{content: loose}, nil
	default:
		*out = append(*out, inner...)
	}
	return below, nil
}

// Removable reports whether rel, a slash path below root that exists, may be
// deleted as one song: a .sng, or a folder that walk lists as itself and that
// hides no other song.
func Removable(root, rel string) bool {
	info, err := os.Lstat(filepath.Join(root, filepath.FromSlash(rel)))
	temporary := slices.ContainsFunc(strings.Split(rel, "/"), func(part string) bool {
		return strings.HasPrefix(part, scanner.TempPrefix) // a sync or an import at work
	})
	switch {
	case err != nil || rel == "." || temporary:
		return false
	case !info.IsDir():
		return info.Mode().IsRegular() && isSng(rel)
	}
	var found []item
	if _, err := walk(root, rel, &found); err != nil {
		return false
	}
	for _, it := range found {
		if it.rel == rel {
			return !it.nested && !it.unreadable
		}
	}
	return false
}
