package server

import (
	"context"
	"time"

	"serverus/internal/setlists"
)

// How long one request may go on reading charts to learn the names of the songs
// of an imported file.
const namingBudget = 20 * time.Second

// setlistCharts finds charts of the library by MD5 or SHA-1.
func (s *server) setlistCharts(ctx context.Context, hashes []string) (map[string]setlists.Chart, bool) {
	out := map[string]setlists.Chart{}
	if s.cfg.Server == nil || s.cfg.Server.SongsDirs[setlists.GameID] == "" {
		return out, false
	}
	songs, err := s.store.ListSongsByGame(ctx, setlists.GameID)
	if err != nil {
		s.logger.Warn("setlist songs not named", "err", err)
		return out, false
	}
	wanted := map[string]bool{}
	for _, hash := range hashes {
		wanted[hash] = true
	}
	index, pending, err := s.hashIndex(ctx, s.cfg.Server.SongsDirs[setlists.GameID], songs, wanted)
	if err != nil {
		s.logger.Warn("setlist songs not named", "err", err)
		return out, false
	}
	plainSongs(songs)
	for _, song := range songs {
		found := index[song.ID]
		chart := setlists.Chart{SHA1: found.SHA1, Title: song.Title, Artist: song.Artist}
		for _, hash := range found.MD5s {
			if wanted[hash] {
				chart.MD5 = hash
				out[hash] = chart
			}
		}
		if wanted[found.SHA1] {
			chart.MD5 = ""
			if len(found.MD5s) > 0 {
				chart.MD5 = found.MD5s[0]
			}
			out[found.SHA1] = chart
		}
	}
	return out, pending == 0
}

// setlistNames is setlistCharts read on until all are looked for, within
// namingBudget.
func (s *server) setlistNames() setlists.Lookup {
	return func(ctx context.Context, hashes []string) (map[string]setlists.Chart, bool) {
		for deadline := time.Now().Add(namingBudget); ; {
			found, complete := s.setlistCharts(ctx, hashes)
			if complete || ctx.Err() != nil || time.Now().After(deadline) {
				return found, complete
			}
		}
	}
}
