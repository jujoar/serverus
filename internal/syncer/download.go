package syncer

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"time"

	"serverus/internal/db"
	"serverus/internal/diskspace"
	"serverus/internal/media"
	"serverus/internal/scanner"
)

var zeroTime time.Time

const (
	idleTimeout  = time.Minute // a download that stalls this long is dropped
	zipOverhead  = 16 << 20    // headers of a ZIP on top of its stored files
	recheckBytes = 32 << 20    // free space is checked again this often
)

// fetchSong downloads a song next to its destination, verifies it and moves it
// into place, so that a partial or wrong file is never visible.
func (s *Syncer) fetchSong(ctx context.Context, p db.Peer, song Song) error {
	root := s.dirs()[song.GameID]
	dest, err := safePath(root, song.Path)
	if err != nil {
		return err
	}
	need := uint64(song.Size)
	if song.IsFolder {
		need *= 2 // the archive and its contents
	}
	if err := diskspace.CheckSpace(root, need); err != nil {
		return err
	}
	tmp, err := os.MkdirTemp(root, scanner.TempPrefix+"*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)

	name, limit := "song.sng", song.Size
	if song.IsFolder {
		name, limit = "song.zip", song.Size+zipOverhead
	}
	if err := s.save(ctx, p, song, filepath.Join(tmp, name), limit); err != nil {
		return err
	}
	if song.IsFolder {
		if err := unzip(filepath.Join(tmp, name), filepath.Join(tmp, "song"), song.Size); err != nil {
			return err
		}
		name = "song"
	}
	got, err := s.verify(song, tmp, name)
	if err != nil {
		return err
	}
	record := song.record()
	record.FileHash, record.FileSize = got.FileHash, got.FileSize
	record.ModTime = got.ModTime // moving it keeps its fingerprint
	record.DurationMS, record.ChartTags = got.DurationMS, got.ChartTags
	return s.install(ctx, song, record, filepath.Join(tmp, name), dest, filepath.Join(tmp, "old"))
}

// save streams the peer's file or archive to target, at most limit bytes.
func (s *Syncer) save(ctx context.Context, p db.Peer, song Song, target string, limit int64) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	idle := time.AfterFunc(idleTimeout, cancel)
	defer idle.Stop()

	resp, _, err := s.get(ctx, p, "/api/mesh/songs/download",
		url.Values{"game_id": {song.GameID}, "rel_path": {song.Path}})
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	f, err := os.Create(target)
	if err != nil {
		return err
	}
	defer f.Close()

	var written, checked int64
	buf := make([]byte, 128<<10)
	for {
		n, err := resp.Body.Read(buf)
		idle.Reset(idleTimeout)
		if written += int64(n); written > limit {
			return errors.New("larger than announced")
		}
		if written-checked >= recheckBytes {
			checked = written
			if err := diskspace.CheckSpace(target, uint64(limit-written)); err != nil {
				return err
			}
		}
		if _, werr := f.Write(buf[:n]); werr != nil {
			return werr
		}
		if err == io.EOF {
			return f.Close()
		}
		if err != nil {
			return err
		}
	}
}

// install moves a verified download into place, unless things changed while it
// ran. A song already there is set aside first and restored on failure.
func (s *Syncer) install(ctx context.Context, song Song, record db.Song, from, dest, aside string) error {
	defer scanner.Lock()()
	// Deletions or a newer copy may have arrived meanwhile.
	still, err := s.wanted(ctx, []Song{song})
	if err != nil || len(still) == 0 {
		// wanted skips a hash held elsewhere, which is as good as installed.
		return err
	}
	root := s.dirs()[song.GameID]
	// A song inside another song folder would be invisible to scans, then "deleted".
	for dir := filepath.Dir(dest); dir != filepath.Clean(root) && dir != filepath.Dir(dir); dir = filepath.Dir(dir) {
		if _, err := os.Stat(filepath.Join(dir, "song.ini")); err == nil {
			return errors.New("destination is inside another song folder")
		}
	}
	info, err := os.Lstat(dest)
	exists := err == nil
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if exists {
		local, err := s.store.ListSongsByGame(ctx, song.GameID)
		if err != nil {
			return err
		}
		if !indexed(local, song.Path) {
			// Not yet scanned: keep it if it is the same, never overwrite it otherwise.
			got, err := scanner.ScanOne(song.GameID, os.DirFS(root), song.Path, info.IsDir())
			if err != nil || got.FileHash != record.FileHash {
				return errors.New("destination holds something else")
			}
			record.ModTime = got.ModTime
			record.DurationMS, record.ChartTags = got.DurationMS, got.ChartTags
			return s.catalog(ctx, record)
		}
	}
	// The videos of the song here stay with it.
	back := func() error { return nil }
	if exists && info.IsDir() && song.IsFolder {
		release := media.Exclusive()
		back, err = carryVideos(dest, from)
		release()
		if err != nil {
			return err
		}
		if _, record.ModTime, err = scanner.Fingerprint(os.DirFS(from), "."); err != nil {
			return errors.Join(err, back())
		}
	}
	if exists {
		if err := os.Rename(dest, aside); err != nil {
			return errors.Join(err, back())
		}
	}
	err = os.MkdirAll(filepath.Dir(dest), 0o755)
	if err == nil {
		err = os.Rename(from, dest)
	}
	if err != nil {
		if exists {
			err = errors.Join(err, os.Rename(aside, dest), back())
		}
		return err
	}
	return s.catalog(ctx, record)
}

// catalog adds an installed song to the catalog. It is newer than any deletion of
// it, so those are over.
func (s *Syncer) catalog(ctx context.Context, record db.Song) error {
	if err := s.store.UpsertSong(ctx, record); err != nil {
		return err
	}
	// Also where the chart stayed as it was, as when an older peer changed only a
	// video: it would otherwise be fetched again every time.
	if err := s.store.AdoptSongModified(ctx, record.GameID, record.FilePath, record.ModifiedAt); err != nil {
		return err
	}
	return s.store.ClearSupersededTombstones(ctx, record.GameID, record.FilePath, record.FileHash, record.ModifiedAt)
}

func indexed(songs []db.Song, path string) bool {
	for _, s := range songs {
		if s.FilePath == path {
			return true
		}
	}
	return false
}
