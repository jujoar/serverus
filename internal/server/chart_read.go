package server

import (
	"context"
	"io/fs"

	"serverus/internal/db"
	"serverus/internal/media"
	"serverus/internal/scores"
)

// chartHashes returns the hashes of a song's notes files, reading them only if
// the catalog has none for what is on disk. A song that cannot be read has none,
// and nil MD5s.
func (s *server) chartHashes(ctx context.Context, root string, song db.Song) (db.SongHashes, error) {
	hashes, found, err := s.store.ChartHashes(ctx, song)
	if err != nil || found {
		return hashes, err
	}
	read, err := readChartHashes(root, song)
	if err != nil {
		s.logger.Debug("chart not hashed", "file_path", song.FilePath, "err", err)
		return hashes, nil
	}
	hashes.MD5s, hashes.SHA1 = read.MD5s, read.SHA1
	return hashes, s.store.SetChartHashes(ctx, song, read.MD5s, read.SHA1)
}

// readChartHashes hashes what is on disk now.
func readChartHashes(root string, song db.Song) (scores.Hashes, error) {
	full, info, err := resolve(root, song.FilePath)
	if err == nil && info.IsDir() != (song.FileType == "folder") {
		err = fs.ErrNotExist
	}
	if err != nil {
		return scores.Hashes{}, err
	}
	release := media.Shared() // so that a deletion waits for the read
	defer release()
	return scores.NotesHashes(full, info.IsDir())
}
