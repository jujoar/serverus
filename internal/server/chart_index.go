package server

import (
	"context"
	"time"

	"serverus/internal/db"
)

// The longest one request spends hashing songs not hashed before.
const hashBudget = 1500 * time.Millisecond

// A song that could not be read, not to be tried again while it stays the same.
type unhashable struct{ id, size, modTime int64 }

// chartIndex returns the notes MD5s of the songs by song ID, as hashIndex does.
func (s *server) chartIndex(ctx context.Context, root string, songs []db.Song,
	wanted map[string]bool) (index map[int64][]string, pending int, err error) {
	hashes, pending, err := s.hashIndex(ctx, root, songs, wanted)
	if err != nil {
		return nil, 0, err
	}
	index = make(map[int64][]string, len(hashes))
	for id, h := range hashes {
		index[id] = h.MD5s
	}
	return index, pending, nil
}

// hashIndex returns the notes hashes of the songs by song ID. Songs not hashed
// yet are hashed now, for at most hashBudget: pending counts those left for the
// next request. With wanted, MD5s or SHA-1s, it stops once all of those are
// found.
func (s *server) hashIndex(ctx context.Context, root string, songs []db.Song,
	wanted map[string]bool) (index map[int64]db.SongHashes, pending int, err error) {
	stored, err := s.store.AllChartHashes(ctx)
	if err != nil {
		return nil, 0, err
	}
	index = map[int64]db.SongHashes{}
	missing := map[string]bool{}
	for hash := range wanted {
		missing[hash] = true
	}
	add := func(id int64, h db.SongHashes) {
		index[id] = h
		for _, hash := range h.MD5s {
			delete(missing, hash)
		}
		delete(missing, h.SHA1)
	}
	var todo []db.Song
	for _, song := range songs {
		if row, ok := stored[song.ID]; ok && row.FileSize == song.FileSize && row.ModTime == song.ModTime {
			add(song.ID, row)
		} else if _, failed := s.unhashable.Load(unhashable{song.ID, song.FileSize, song.ModTime}); !failed {
			todo = append(todo, song)
		}
	}
	deadline := time.Now().Add(hashBudget)
	for i, song := range todo {
		if wanted != nil && len(missing) == 0 {
			break
		}
		if i > 0 && (time.Now().After(deadline) || ctx.Err() != nil) {
			return index, len(todo) - i, nil
		}
		hashes, err := s.chartHashes(ctx, root, song)
		if err != nil {
			return nil, 0, err
		}
		if hashes.MD5s == nil {
			s.unhashable.Store(unhashable{song.ID, song.FileSize, song.ModTime}, true)
		}
		add(song.ID, hashes)
	}
	return index, 0, nil
}
