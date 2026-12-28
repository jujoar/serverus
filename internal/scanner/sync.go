package scanner

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"slices"
	"sync"

	"serverus/internal/db"
)

const (
	metadataBatch = 100
	hashBatch     = 16 // small, so that Lock is never held for long
	hashWorkers   = 4
)

var (
	scanGate = make(chan struct{}, 1) // one scan at a time
	syncMu   sync.Mutex               // held while a scan or a caller of Lock changes songs
	// afterMetadata lets tests look at the library between the two phases.
	afterMetadata = func() {}
)

// Lock keeps scans from changing songs until unlock is called. Hold it while
// removing or replacing songs. A scan that is hashing yields between batches.
func Lock() (unlock func()) {
	syncMu.Lock()
	return syncMu.Unlock
}

// ScanAndSync brings the catalog of a game in line with rootDir, in two phases:
// metadata first, so songs are listed at once, then the hashes of new and changed
// songs. Songs gone from disk are pruned last, when a renamed song is already
// hashed under its new path. It returns the number of songs on disk.
// Progress(gameID) reports on it while it runs.
func ScanAndSync(ctx context.Context, store *db.DB, gameID, rootDir string) (n int, err error) {
	select {
	case scanGate <- struct{}{}:
		defer func() { <-scanGate }()
	case <-ctx.Done():
		return 0, ctx.Err()
	}
	startProgress(gameID)
	defer endProgress(gameID)

	pending, err := indexMetadata(ctx, store, gameID, rootDir)
	if err != nil {
		return 0, err
	}
	afterMetadata()
	if err := hashPending(ctx, store, gameID, rootDir, pending); err != nil {
		return 0, err
	}
	return prune(ctx, store, gameID, rootDir)
}

func open(rootDir string) (fs.FS, []candidate, error) {
	// A missing or non-directory root must fail: an empty result would prune the library.
	info, err := os.Stat(rootDir)
	if err != nil {
		return nil, nil, fmt.Errorf("stat songs dir: %w", err)
	}
	if !info.IsDir() {
		return nil, nil, fmt.Errorf("songs dir %q is not a directory", rootDir)
	}
	fsys := os.DirFS(rootDir)
	found, err := discover(fsys)
	return fsys, found, err
}

// indexMetadata stores every song on disk and returns those still to be hashed.
func indexMetadata(ctx context.Context, store *db.DB, gameID, rootDir string) ([]candidate, error) {
	defer Lock()()
	fsys, found, err := open(rootDir)
	if err != nil {
		return nil, err
	}
	setPhase(gameID, PhaseMetadata, 0, len(found))
	for chunk := range slices.Chunk(found, metadataBatch) {
		songs := make([]db.Song, len(chunk))
		err := parallel(ctx, len(chunk), maxWorkers, func(i int) (err error) {
			if songs[i], err = describe(fsys, chunk[i]); err != nil {
				return fmt.Errorf("scan song %q: %w", chunk[i].path, err)
			}
			songs[i].GameID = gameID
			return nil
		})
		if err != nil {
			return nil, err
		}
		if err := store.IndexSongs(ctx, songs); err != nil {
			return nil, err
		}
	}

	stored, err := store.ListSongsByGame(ctx, gameID)
	if err != nil {
		return nil, err
	}
	unhashed := map[string]bool{}
	for _, s := range stored {
		unhashed[s.FilePath] = s.FileHash == ""
	}
	pending := slices.DeleteFunc(slices.Clone(found), func(c candidate) bool { return !unhashed[c.path] })
	setPhase(gameID, PhaseHashing, len(found)-len(pending), len(found))
	return pending, nil
}

// hashPending hashes in batches, releasing Lock in between. A song that cannot be
// read does not stop the others.
func hashPending(ctx context.Context, store *db.DB, gameID, rootDir string, pending []candidate) error {
	fsys := os.DirFS(rootDir)
	var failed []error
	for chunk := range slices.Chunk(pending, hashBatch) {
		songs := make([]db.Song, len(chunk))
		errs := make([]error, len(chunk))
		err := func() error {
			defer Lock()()
			err := parallel(ctx, len(chunk), hashWorkers, func(i int) error {
				songs[i], errs[i] = scanSong(fsys, chunk[i])
				songs[i].GameID = gameID
				songDone(gameID)
				return nil
			})
			// What was hashed before a cancellation is worth keeping.
			done := slices.DeleteFunc(songs, func(s db.Song) bool { return s.FileHash == "" })
			return errors.Join(store.SetSongHashes(context.WithoutCancel(ctx), done), err)
		}()
		if err != nil {
			return err
		}
		for i, e := range errs {
			if e != nil && !errors.Is(e, fs.ErrNotExist) { // gone: deleted meanwhile
				failed = append(failed, fmt.Errorf("hash song %q: %w", chunk[i].path, e))
			}
		}
	}
	return errors.Join(failed...)
}

// prune drops the songs no longer on disk. It looks again, as songs may have been
// added or removed while hashing.
func prune(ctx context.Context, store *db.DB, gameID, rootDir string) (int, error) {
	defer Lock()()
	_, found, err := open(rootDir)
	if err != nil {
		return 0, err
	}
	keep := make([]string, len(found))
	for i, c := range found {
		keep[i] = c.path
	}
	if _, err := store.PruneSongs(ctx, gameID, keep); err != nil {
		return 0, err
	}
	return len(found), nil
}
