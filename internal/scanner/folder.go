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
	"serverus/internal/songini"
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

// folderFiles lists the files of a song folder in hashing order and returns
// their total size and the newest mtime of the files and directories. Without
// videos, the background video counts for none of it.
func folderFiles(fsys fs.FS, dir string, videos bool) (files []string, size, modTime int64, err error) {
	err = fs.WalkDir(fsys, dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if p != dir && strings.HasPrefix(d.Name(), TempPrefix) {
			if d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if !videos && !d.IsDir() && isVideoOf(dir, p) {
			return nil
		}
		info, err := fs.Stat(fsys, p) // follows links, as hashing does
		if err != nil {
			return err
		}
		modTime = max(modTime, info.ModTime().UnixNano())
		if !d.IsDir() {
			files = append(files, p)
			size += info.Size()
		}
		return nil
	})
	// WalkDir order is per directory level, so sort by full relative path.
	slices.Sort(files)
	return files, size, modTime, err
}

// describe reads the metadata and fingerprint of a song, not its audio.
func describe(fsys fs.FS, c candidate) (db.Song, error) {
	if c.ini == "" {
		info, err := fs.Stat(fsys, c.path)
		if err != nil {
			return db.Song{}, err
		}
		meta := readSng(fsys, c.path)
		return db.Song{
			Title:      firstNonEmpty(meta["name"], strings.TrimSuffix(path.Base(c.path), path.Ext(c.path))),
			Artist:     firstNonEmpty(meta["artist"], unknownArtist),
			Album:      meta["album"],
			Genre:      meta["genre"],
			Year:       meta["year"],
			Charter:    firstNonEmpty(meta["charter"], meta["frets"]),
			FileType:   "sng",
			FilePath:   c.path,
			FileSize:   info.Size(),
			ModTime:    info.ModTime().UnixNano(),
			DurationMS: duration(meta),
			ChartTags:  chartTags(meta),
		}, nil
	}
	raw, err := fs.ReadFile(fsys, c.ini)
	if err != nil {
		return db.Song{}, err
	}
	meta := parseIni(string(raw))
	_, size, modTime, err := folderFiles(fsys, c.path, false)
	if err != nil {
		return db.Song{}, err
	}
	return db.Song{
		Title:      firstNonEmpty(meta["name"], path.Base(c.path)),
		Artist:     firstNonEmpty(meta["artist"], unknownArtist),
		Album:      meta["album"],
		Genre:      meta["genre"],
		Year:       meta["year"],
		Charter:    firstNonEmpty(meta["charter"], meta["frets"]),
		FileType:   "folder",
		FilePath:   c.path,
		FileSize:   size,
		ModTime:    modTime,
		DurationMS: duration(meta),
		ChartTags:  chartTags(meta),
	}, nil
}

// hashSong returns the SHA-256 of a .sng file, or of the chart files of a folder.
func hashSong(fsys fs.FS, c candidate) (string, error) {
	if c.ini != "" {
		return hashFolder(fsys, c.path, false)
	}
	h := sha256.New()
	if err := hashInto(h, fsys, c.path); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// hashFolder hashes the names and contents of a song folder's files.
func hashFolder(fsys fs.FS, dir string, videos bool) (string, error) {
	files, _, _, err := folderFiles(fsys, dir, videos)
	if err != nil {
		return "", err
	}
	h := sha256.New()
	for _, p := range files {
		io.WriteString(h, strings.TrimPrefix(p, dir+"/")+"\x00")
		if err := hashInto(h, fsys, p); err != nil {
			return "", err
		}
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// scanSong describes and hashes a song.
func scanSong(fsys fs.FS, c candidate) (db.Song, error) {
	song, err := describe(fsys, c)
	if err == nil {
		song.FileHash, err = hashSong(fsys, c)
	}
	return song, err
}

// parseIni returns the key/value pairs of a song.ini, with lowercased keys.
func parseIni(content string) map[string]string {
	return songini.Parse([]byte(content)).Values()
}

func hashInto(w io.Writer, fsys fs.FS, name string) error {
	f, err := fsys.Open(name)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = io.Copy(w, f)
	return err
}

func firstNonEmpty(a, b string) string {
	if a != "" {
		return a
	}
	return b
}
