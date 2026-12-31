package archive

import (
	"archive/zip"
	"context"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"

	"serverus/internal/diskspace"
)

// zip unpacks the charts of file, and only them. One chart becomes one folder or
// .sng; several are kept together in a folder named after the archive.
func (s *Staged) zip(ctx context.Context, file, fallback string) error {
	r, err := zip.OpenReader(file)
	if err != nil {
		return &Error{CodeCorrupt, err}
	}
	defer r.Close()
	entries, err := list(&r.Reader)
	if err != nil {
		return err
	}
	folders, sngs := charts(entries)
	if len(folders)+len(sngs) == 0 {
		return fail(CodeNoChart, "no song.ini with notes.chart or notes.mid, and no .sng")
	}

	// strip is what of an entry's path is not kept.
	strip, single := commonDir(folders, sngs), len(folders)+len(sngs) == 1
	switch {
	case single && len(sngs) == 1:
		s.ext = ".sng"
	case single && folders[0] != ".":
		strip, s.name = folders[0], path.Base(folders[0])
	case single:
		s.name = SongName(readIni(entries), fallback)
	default:
		s.name = fallback
	}

	var kept []entry
	var size uint64
	for _, e := range entries {
		if wanted(e.path, folders, sngs) {
			kept = append(kept, e)
			size += e.file.UncompressedSize64
		}
	}
	if size > maxBytes {
		return fail(CodeTooLarge, "the archive is too large")
	}
	if err := diskspace.CheckSpace(s.songsDir, size); diskspace.IsDiskFull(err) {
		return err
	}
	if s.ext == ".sng" {
		// Named after what it says once it is unpacked.
		temp := filepath.Join(s.temp, "unpacked.sng")
		if _, err := WriteEntry(kept[0].file, temp, maxBytes); err != nil {
			return err
		}
		base := path.Base(kept[0].path)
		return s.sng(temp, SafeName(strings.TrimSuffix(base, path.Ext(base)), fallback))
	}

	left := int64(maxBytes)
	for _, e := range kept {
		if err := ctx.Err(); err != nil {
			return err
		}
		target := filepath.Join(s.temp, s.name, filepath.FromSlash(relative(e.path, strip)))
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		n, err := WriteEntry(e.file, target, left)
		if err != nil {
			return err
		}
		left -= n
	}
	for _, dir := range folders {
		s.add(relative(dir, strip), true)
	}
	for _, p := range sngs {
		if _, err := checkSng(filepath.Join(s.temp, s.name, filepath.FromSlash(relative(p, strip)))); err != nil {
			return err
		}
		s.add(relative(p, strip), false)
	}
	return nil
}

// relative is p below dir; both are clean slash paths, "." the root.
func relative(p, dir string) string {
	switch {
	case dir == ".":
		return p
	case p == dir:
		return ""
	}
	return strings.TrimPrefix(p, dir+"/")
}

func below(p, dir string) bool { return dir == "." || p == dir || strings.HasPrefix(p, dir+"/") }

func wanted(p string, folders, sngs []string) bool {
	for _, dir := range folders {
		if below(p, dir) {
			return true
		}
	}
	for _, s := range sngs {
		if p == s {
			return true
		}
	}
	return false
}

// commonDir is the deepest folder that holds every chart, without being one.
func commonDir(folders, sngs []string) string {
	all := append(append([]string{}, folders...), sngs...)
	dir := path.Dir(all[0])
	for _, p := range all[1:] {
		for !below(p, dir) {
			dir = path.Dir(dir)
		}
	}
	return dir
}

// readAll returns the start of a small text file of the archive.
func readAll(f *zip.File) (string, error) {
	in, err := f.Open()
	if err != nil {
		return "", err
	}
	defer in.Close()
	var text strings.Builder
	_, err = io.Copy(&text, io.LimitReader(in, 1<<20))
	return text.String(), err
}

// readIni returns the names in the song.ini at the archive's root.
func readIni(entries []entry) map[string]string {
	meta := map[string]string{}
	for _, e := range entries {
		if !strings.EqualFold(e.path, "song.ini") || e.file.UncompressedSize64 > 1<<20 {
			continue
		}
		raw, err := readAll(e.file)
		if err != nil {
			break
		}
		for _, line := range strings.Split(strings.TrimPrefix(raw, "\ufeff"), "\n") {
			if key, value, ok := strings.Cut(line, "="); ok {
				meta[strings.ToLower(strings.TrimSpace(key))] = strings.TrimSpace(value)
			}
		}
		break
	}
	if meta["charter"] == "" {
		meta["charter"] = meta["frets"]
	}
	return meta
}
