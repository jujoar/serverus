package downcharter

import (
	"cmp"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"serverus/internal/sngmeta"
)

// Song kinds.
const (
	KindFolder = "folder"
	KindSng    = "sng"
)

type notesFile struct {
	name string
	data []byte
}

// source is a song's notes files and settings.
type source struct {
	kind  string
	opts  options
	files []notesFile
}

func isNotes(name string) bool {
	return strings.EqualFold(name, "notes.chart") || strings.EqualFold(name, "notes.mid")
}

func readOptions(tags map[string]string) options {
	get := func(k string) string { return strings.TrimSpace(tags[k]) }
	num := func(k string, def int64) int64 {
		if v, err := strconv.ParseInt(get(k), 10, 64); err == nil && v >= 0 && v <= maxTick {
			return v
		}
		return def
	}
	o := options{
		hopo:   cmp.Or(num("hopo_frequency", 0), num("hopofreq", 0)),
		cutoff: num("sustain_cutoff_threshold", -1),
		eighth: strings.EqualFold(get("eighthnote_hopo"), "true") || get("eighthnote_hopo") == "1",
	}
	if n := cmp.Or(num("multiplier_note", 0), num("star_power_note", 0)); n == 103 || n == 116 {
		o.starNote = int(n)
	}
	return o
}

func parseTags(ini []byte) map[string]string {
	tags := map[string]string{}
	for _, line := range strings.Split(string(ini), "\n") {
		if k, v, ok := strings.Cut(line, "="); ok {
			tags[strings.ToLower(strings.TrimSpace(k))] = strings.TrimSpace(v)
		}
	}
	return tags
}

func readLimited(path string) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, maxNotesSize+1))
	if err == nil && len(b) > maxNotesSize {
		err = fmt.Errorf("%w: %s exceeds 16 MiB", ErrUnsupported, filepath.Base(path))
	}
	return b, err
}

// load reads the notes files of a song folder or .sng package.
func load(songPath string) (*source, error) { return loadWith(songPath, openSng) }

// sngOpener reads the layout of a package; openSng refuses more than others.
type sngOpener func(io.ReaderAt, int64) (*sngFile, error)

func loadWith(songPath string, open sngOpener) (*source, error) {
	info, err := os.Stat(songPath)
	if err != nil {
		return nil, err
	}
	var src *source
	if info.IsDir() {
		src, err = loadFolder(songPath)
	} else if strings.EqualFold(filepath.Ext(songPath), ".sng") {
		src, err = loadSng(songPath, open)
	} else {
		return nil, fmt.Errorf("%w: not a song folder or .sng", ErrUnsupported)
	}
	if err != nil {
		return nil, err
	}
	if len(src.files) == 0 {
		return nil, fmt.Errorf("%w: no notes.chart or notes.mid", ErrUnsupported)
	}
	slices.SortFunc(src.files, func(a, b notesFile) int { return cmp.Compare(a.name, b.name) })
	return src, nil
}

func loadFolder(dir string) (*source, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	src := &source{kind: KindFolder, opts: readOptions(nil)}
	for _, e := range entries {
		ini := strings.EqualFold(e.Name(), "song.ini")
		if !e.Type().IsRegular() || !ini && !isNotes(e.Name()) {
			continue
		}
		data, err := readLimited(filepath.Join(dir, e.Name()))
		if err != nil {
			return nil, err
		}
		if ini {
			src.opts = readOptions(parseTags(data))
		} else {
			src.files = append(src.files, notesFile{e.Name(), data})
		}
	}
	return src, nil
}

func loadSng(path string, open sngOpener) (*source, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return nil, err
	}
	pkg, err := open(f, info.Size())
	if err != nil {
		return nil, err
	}
	tags, err := sngmeta.Read(f)
	if err != nil {
		return nil, fmt.Errorf("sng metadata: %w", err)
	}
	src := &source{kind: KindSng, opts: readOptions(tags)}
	seen := map[string]bool{}
	for _, e := range pkg.Entries {
		if !isNotes(e.Name) {
			continue
		}
		if seen[e.Name] {
			return nil, fmt.Errorf("%w: %s appears twice in the package", ErrUnsupported, e.Name)
		}
		seen[e.Name] = true
		data, err := pkg.readFile(e)
		if err != nil {
			return nil, err
		}
		src.files = append(src.files, notesFile{e.Name, data})
	}
	return src, nil
}
