// Package scanner discovers songs on disk and syncs them into the database.
package scanner

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"slices"
	"strings"
	"sync"

	"serverus/internal/db"
)

const unknownArtist = "Unknown"

// ScanDir walks rootDir and returns every song folder and .sng file in it.
// FilePath is relative to rootDir and slash-separated. rootDir itself is never
// treated as a song folder.
func ScanDir(gameID, rootDir string) ([]db.Song, error) {
	// A missing or non-directory root must fail: an empty result would prune the library.
	info, err := os.Stat(rootDir)
	if err != nil {
		return nil, fmt.Errorf("stat songs dir: %w", err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("songs dir %q is not a directory", rootDir)
	}

	// fs.WalkDir over os.DirFS follows a linked root and yields relative slash paths.
	fsys := os.DirFS(rootDir)
	songs := []db.Song{}
	err = fs.WalkDir(fsys, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if p == "." {
				return nil
			}
			ini, err := findSongIni(fsys, p)
			if err != nil || ini == "" {
				return err
			}
			song, err := scanFolder(fsys, p, ini)
			if err != nil {
				return fmt.Errorf("scan song folder %q: %w", p, err)
			}
			song.GameID = gameID
			songs = append(songs, song)
			return fs.SkipDir
		}

		ext := path.Ext(p)
		if !strings.EqualFold(ext, ".sng") {
			return nil
		}
		h := sha256.New()
		size, err := hashInto(h, fsys, p)
		if err != nil {
			return fmt.Errorf("hash %q: %w", p, err)
		}
		meta := readSng(fsys, p)
		songs = append(songs, db.Song{
			GameID:   gameID,
			Title:    firstNonEmpty(meta["name"], strings.TrimSuffix(path.Base(p), ext)),
			Artist:   firstNonEmpty(meta["artist"], unknownArtist),
			Charter:  meta["charter"],
			FileType: "sng",
			FilePath: p,
			FileHash: hex.EncodeToString(h.Sum(nil)),
			FileSize: size,
		})
		return nil
	})
	if err != nil {
		return nil, err
	}
	return songs, nil
}

// syncMu keeps an older scan from pruning or restoring what a newer change did.
var syncMu sync.Mutex

// Lock blocks ScanAndSync until unlock is called. Hold it while removing songs.
func Lock() (unlock func()) {
	syncMu.Lock()
	return syncMu.Unlock
}

// ScanAndSync scans rootDir, upserts every song found and prunes the ones gone from disk.
func ScanAndSync(ctx context.Context, store *db.DB, gameID, rootDir string) (int, error) {
	defer Lock()()
	songs, err := ScanDir(gameID, rootDir)
	if err != nil {
		return 0, err
	}

	keep := make([]string, 0, len(songs))
	for _, s := range songs {
		if err := store.UpsertSong(ctx, s); err != nil {
			return 0, err
		}
		keep = append(keep, s.FilePath)
	}
	if _, err := store.PruneSongs(ctx, gameID, keep); err != nil {
		return 0, err
	}
	return len(songs), nil
}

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
