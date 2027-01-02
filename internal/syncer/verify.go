package syncer

import (
	"errors"
	"os"
	"path/filepath"

	"serverus/internal/db"
	"serverus/internal/scanner"
)

// verify checks the song received as name in tmp against the announced hash and
// returns it as the catalog will have it. Videos are left out of a chart, except
// for those an older peer bundles, if this node asks for song videos.
func (s *Syncer) verify(song Song, tmp, name string) (db.Song, error) {
	fsys := os.DirFS(tmp)
	got, err := scanner.ScanOne(song.GameID, fsys, name, song.IsFolder)
	if err != nil {
		return got, err
	}
	bundled := false
	if got.FileHash != song.Hash {
		// Up to v1.6 a song's hash covers its videos too.
		full := ""
		if song.IsFolder {
			if full, err = scanner.FullHash(fsys, name); err != nil {
				return got, err
			}
		}
		if full != song.Hash {
			return got, errors.New("SHA-256 mismatch")
		}
		bundled = true
	}
	if song.IsFolder && !(bundled && s.cfg.Live().SongVideos) {
		if err := removeSongVideos(filepath.Join(tmp, name)); err != nil {
			return got, err
		}
	}
	return got, nil
}
