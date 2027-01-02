// Package scanner discovers songs on disk and syncs them into the database.
package scanner

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"path"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"

	"serverus/internal/db"
)

// TempPrefix names the files a peer sync is still writing; scans ignore them.
const TempPrefix = ".serverus-"

const (
	unknownArtist = "Unknown"
	maxWorkers    = 8
)

// candidate is a song found by discovery; ini is empty for a .sng file.
// previous is the hash it had before it changed on disk, if it did.
type candidate struct{ path, ini, previous string }

// ScanDir walks rootDir and returns every song folder and .sng file in it, in
// walk order. FilePath is relative to rootDir and slash-separated. rootDir
// itself is never treated as a song folder.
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
	found, err := discover(fsys)
	if err != nil {
		return nil, err
	}
	songs := make([]db.Song, len(found))
	err = parallel(context.Background(), len(found), maxWorkers, func(i int) (err error) {
		if songs[i], err = scanSong(fsys, found[i]); err != nil {
			return fmt.Errorf("scan song %q: %w", found[i].path, err)
		}
		songs[i].GameID = gameID
		return nil
	})
	if err != nil {
		return nil, err
	}
	return songs, nil
}

// ScanOne reads and hashes the single song at rel, a slash path below fsys.
func ScanOne(gameID string, fsys fs.FS, rel string, isFolder bool) (db.Song, error) {
	c := candidate{path: rel}
	if isFolder {
		ini, err := findSongIni(fsys, rel)
		if err == nil && ini == "" {
			err = fmt.Errorf("no song.ini in %q", rel)
		}
		if err != nil {
			return db.Song{GameID: gameID}, err
		}
		c.ini = ini
	}
	song, err := scanSong(fsys, c)
	song.GameID = gameID
	return song, err
}

// discover lists the songs without reading their contents.
func discover(fsys fs.FS) ([]candidate, error) {
	var found []candidate
	err := fs.WalkDir(fsys, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if p != "." && strings.HasPrefix(d.Name(), TempPrefix) { // an unfinished sync
			if d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if !d.IsDir() {
			if strings.EqualFold(path.Ext(p), ".sng") {
				found = append(found, candidate{path: p})
			}
			return nil
		}
		if p == "." {
			return nil
		}
		ini, err := findSongIni(fsys, p)
		if err != nil || ini == "" {
			return err
		}
		found = append(found, candidate{path: p, ini: ini})
		return fs.SkipDir
	})
	return found, err
}

// parallel calls fn for 0..n-1 on at most workers goroutines, one per CPU. It
// stops at the first error or when ctx is canceled.
func parallel(ctx context.Context, n, workers int, fn func(int) error) error {
	errs := make([]error, n)
	var next atomic.Int64
	var failed atomic.Bool
	var wg sync.WaitGroup
	for range min(runtime.NumCPU(), workers, n) {
		wg.Go(func() {
			for !failed.Load() && ctx.Err() == nil {
				i := int(next.Add(1)) - 1
				if i >= n {
					return
				}
				if errs[i] = fn(i); errs[i] != nil {
					failed.Store(true)
				}
			}
		})
	}
	wg.Wait()
	if err := ctx.Err(); err != nil {
		return err
	}
	for _, err := range errs {
		if err != nil {
			return err
		}
	}
	return nil
}
