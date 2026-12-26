package scanner

import (
	"crypto/sha256"
	"encoding/hex"
	"io"
	"io/fs"
	"path"
	"slices"
	"strings"

	"serverus/internal/db"
)

// findSongIni returns the path of the song.ini directly inside dir, or "" if there is none.
func findSongIni(fsys fs.FS, dir string) (string, error) {
	entries, err := fs.ReadDir(fsys, dir)
	if err != nil {
		return "", err
	}
	for _, e := range entries {
		if !e.IsDir() && strings.EqualFold(e.Name(), "song.ini") {
			return path.Join(dir, e.Name()), nil
		}
	}
	return "", nil
}

// scanFolder reads the metadata of a song folder and hashes all of its files.
func scanFolder(fsys fs.FS, dir, iniPath string) (db.Song, error) {
	raw, err := fs.ReadFile(fsys, iniPath)
	if err != nil {
		return db.Song{}, err
	}
	meta := parseIni(string(raw))

	var files []string
	err = fs.WalkDir(fsys, dir, func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			files = append(files, p)
		}
		return err
	})
	if err != nil {
		return db.Song{}, err
	}
	// WalkDir order is per directory level, so sort by full relative path.
	slices.Sort(files)

	h := sha256.New()
	var total int64
	for _, p := range files {
		io.WriteString(h, strings.TrimPrefix(p, dir+"/")+"\x00")
		size, err := hashInto(h, fsys, p)
		if err != nil {
			return db.Song{}, err
		}
		total += size
	}

	return db.Song{
		Title:    firstNonEmpty(meta["name"], path.Base(dir)),
		Artist:   firstNonEmpty(meta["artist"], unknownArtist),
		Album:    meta["album"],
		Genre:    meta["genre"],
		Year:     meta["year"],
		Charter:  firstNonEmpty(meta["charter"], meta["frets"]),
		FileType: "folder",
		FilePath: dir,
		FileHash: hex.EncodeToString(h.Sum(nil)),
		FileSize: total,
	}, nil
}

// parseIni returns the key/value pairs of a song.ini, with lowercased keys.
func parseIni(content string) map[string]string {
	props := map[string]string{}
	for _, line := range strings.Split(strings.TrimPrefix(content, "\ufeff"), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.ContainsRune(";#[", rune(line[0])) {
			continue
		}
		if key, val, ok := strings.Cut(line, "="); ok {
			props[strings.ToLower(strings.TrimSpace(key))] = strings.TrimSpace(val)
		}
	}
	return props
}

func hashInto(w io.Writer, fsys fs.FS, name string) (int64, error) {
	f, err := fsys.Open(name)
	if err != nil {
		return 0, err
	}
	defer f.Close()
	return io.Copy(w, f)
}

func firstNonEmpty(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

// scanSng reads the metadata of a .sng package and hashes it.
func scanSng(fsys fs.FS, p string) (db.Song, error) {
	h := sha256.New()
	size, err := hashInto(h, fsys, p)
	if err != nil {
		return db.Song{}, err
	}
	meta := readSng(fsys, p)
	return db.Song{
		Title:    firstNonEmpty(meta["name"], strings.TrimSuffix(path.Base(p), path.Ext(p))),
		Artist:   firstNonEmpty(meta["artist"], unknownArtist),
		Charter:  meta["charter"],
		FileType: "sng",
		FilePath: p,
		FileHash: hex.EncodeToString(h.Sum(nil)),
		FileSize: size,
	}, nil
}
