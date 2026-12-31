package archive

import (
	"archive/zip"
	"errors"
	"io"
	"os"
	"path"
	"slices"
	"strings"
)

// Bounds of an archive, against ones made to fill the drive.
const (
	maxEntries = 5000
	maxBytes   = 4 << 30 // extracted
)

// entry is one file of a zip, under the path it will have.
type entry struct {
	path string // slash-separated, safe to join to a folder
	file *zip.File
}

// cleanPath turns a zip entry's name into a relative path that stays inside
// whatever folder it is joined to. It refuses names that try to leave.
func cleanPath(name string) (string, bool) {
	name = strings.ReplaceAll(name, `\`, "/")
	if strings.HasPrefix(name, "/") {
		return "", false
	}
	var parts []string
	for _, part := range strings.Split(name, "/") {
		switch {
		case part == "" || part == ".":
		case part == "..", len(parts) == 0 && len(part) == 2 && part[1] == ':': // a drive letter
			return "", false
		default:
			parts = append(parts, SafeName(part, "_"))
		}
	}
	return strings.Join(parts, "/"), true
}

// junk is what archivers and file managers add.
func junk(name string) bool {
	parts := strings.Split(strings.ReplaceAll(name, `\`, "/"), "/")
	base := strings.ToLower(parts[len(parts)-1])
	return slices.Contains(parts, "__MACOSX") || base == ".ds_store" || base == "thumbs.db" || base == "desktop.ini"
}

// list returns the files of a zip. One unsafe entry refuses all of it.
func list(r *zip.Reader) ([]entry, error) {
	if len(r.File) > maxEntries {
		return nil, fail(CodeTooLarge, "the archive holds too many files")
	}
	var entries []entry
	seen := map[string]bool{}
	for _, f := range r.File {
		dir := f.Mode().IsDir() || strings.HasSuffix(f.Name, "/") || strings.HasSuffix(f.Name, `\`)
		clean, ok := cleanPath(f.Name)
		if !ok || (!dir && !f.Mode().IsRegular()) { // a link could point anywhere
			return nil, fail(CodeUnsafe, "the archive holds an unsafe entry")
		}
		if dir || clean == "" || junk(f.Name) {
			continue
		}
		if key := strings.ToLower(clean); seen[key] {
			return nil, fail(CodeCorrupt, "the archive names a file twice")
		} else {
			seen[key] = true
		}
		entries = append(entries, entry{clean, f})
	}
	return entries, nil
}

// WriteEntry writes the content of e to target, which must not exist yet, and
// fails beyond limit bytes, whatever e announces.
func WriteEntry(e *zip.File, target string, limit int64) (int64, error) {
	in, err := e.Open()
	if err != nil {
		return 0, &Error{CodeCorrupt, err}
	}
	defer in.Close()
	out, err := os.OpenFile(target, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if err != nil {
		return 0, err
	}
	defer out.Close()
	n, err := io.Copy(out, io.LimitReader(in, limit+1))
	switch {
	case err == nil && n > limit:
		err = fail(CodeTooLarge, "archive larger than announced")
	case errors.Is(err, zip.ErrChecksum) || errors.Is(err, zip.ErrFormat) || errors.Is(err, io.ErrUnexpectedEOF):
		err = &Error{CodeCorrupt, err}
	}
	if err != nil {
		return n, err
	}
	return n, out.Close()
}

// charts finds the song folders of an archive, outermost only, and the .sng
// files outside them. "." is the archive's root.
func charts(entries []entry) (folders []string, sngs []string) {
	ini, notes := map[string]bool{}, map[string]bool{}
	for _, e := range entries {
		switch strings.ToLower(path.Base(e.path)) {
		case "song.ini":
			ini[path.Dir(e.path)] = true
		case "notes.chart", "notes.mid":
			notes[path.Dir(e.path)] = true
		}
	}
	complete := map[string]bool{}
	for dir := range ini {
		complete[dir] = notes[dir]
	}
	// As a scan does, look no further into a song folder.
	inside := func(p string) bool {
		for dir := path.Dir(p); ; dir = path.Dir(dir) {
			if complete[dir] {
				return true
			}
			if dir == "." {
				return false
			}
		}
	}
	for dir, ok := range complete {
		if ok && (dir == "." || !inside(dir)) {
			folders = append(folders, dir)
		}
	}
	slices.Sort(folders)
	for _, e := range entries {
		if strings.EqualFold(path.Ext(e.path), ".sng") && !inside(e.path) {
			sngs = append(sngs, e.path)
		}
	}
	return folders, sngs
}
