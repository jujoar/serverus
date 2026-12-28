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
type candidate struct{ path, ini string }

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
	return scanAll(context.Background(), gameID, fsys, found, func() {})
}

// ScanOne reads and hashes the single song at rel, a slash path below fsys.
func ScanOne(gameID string, fsys fs.FS, rel string, isFolder bool) (db.Song, error) {
	var song db.Song
	var err error
	if !isFolder {
		song, err = scanSng(fsys, rel)
	} else {
		var ini string
		if ini, err = findSongIni(fsys, rel); err == nil && ini == "" {
			err = fmt.Errorf("no song.ini in %q", rel)
		}
		if err == nil {
			song, err = scanFolder(fsys, rel, ini)
		}
	}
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
		found = append(found, candidate{p, ini})
		return fs.SkipDir
	})
	return found, err
}

// scanAll reads and hashes the candidates on a bounded worker pool. done is
// called after each song. The result keeps the order of found.
func scanAll(ctx context.Context, gameID string, fsys fs.FS, found []candidate, done func()) ([]db.Song, error) {
	songs := make([]db.Song, len(found))
	errs := make([]error, len(found))
	var next atomic.Int64
	var failed atomic.Bool
	var wg sync.WaitGroup
	for range min(runtime.NumCPU(), maxWorkers, len(found)) {
		wg.Go(func() {
			for !failed.Load() && ctx.Err() == nil {
				i := int(next.Add(1)) - 1
				if i >= len(found) {
					return
				}
				c := found[i]
				var err error
				if c.ini == "" {
					songs[i], err = scanSng(fsys, c.path)
				} else {
					songs[i], err = scanFolder(fsys, c.path, c.ini)
				}
				if err != nil {
					errs[i] = fmt.Errorf("scan song %q: %w", c.path, err)
					failed.Store(true)
					return
				}
				songs[i].GameID = gameID
				done()
			}
		})
	}
	wg.Wait()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	for _, err := range errs {
		if err != nil {
			return nil, err
		}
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

// ScanAndSync scans rootDir, upserts every song found and prunes the ones gone
// from disk. Progress(gameID) reports on it while it runs.
func ScanAndSync(ctx context.Context, store *db.DB, gameID, rootDir string) (n int, err error) {
	defer Lock()()
	startProgress(gameID)
	defer func() { endProgress(gameID, err == nil) }()

	info, err := os.Stat(rootDir)
	if err != nil {
		return 0, fmt.Errorf("stat songs dir: %w", err)
	}
	if !info.IsDir() {
		return 0, fmt.Errorf("songs dir %q is not a directory", rootDir)
	}
	fsys := os.DirFS(rootDir)
	found, err := discover(fsys)
	if err != nil {
		return 0, err
	}
	setTotal(gameID, len(found))
	songs, err := scanAll(ctx, gameID, fsys, found, func() { songDone(gameID) })
	if err != nil {
		return 0, err
	}

	setPhase(gameID, PhaseSyncing)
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
