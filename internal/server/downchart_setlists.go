package server

import (
	"context"

	"serverus/internal/db"
	"serverus/internal/scores"
	"serverus/internal/setlists"
)

// followDownchart points the setlists and playlists that named a song at its
// rewritten charts, so that none loses it. before are the hashes the song had. A
// failure is only logged: the difficulties are written either way.
func (s *server) followDownchart(ctx context.Context, root string, song db.Song, before scores.Hashes) {
	if song.GameID != setlists.GameID {
		return
	}
	after, err := s.chartHashes(ctx, root, song)
	if err != nil {
		s.logger.Warn("setlists not updated", "song_id", song.ID, "err", err)
		return
	}
	swaps := map[string]string{}
	swap := func(old, next string) {
		if old != "" && next != "" && old != next {
			swaps[old] = next
		}
	}
	// The downcharter rewrites notes files in place, so they pair up in order.
	if len(before.MD5s) == len(after.MD5s) {
		for i := range before.MD5s {
			swap(before.MD5s[i], after.MD5s[i])
		}
	}
	swap(before.SHA1, after.SHA1)
	if len(swaps) == 0 {
		return
	}
	// Recorded first, so that a setlist that fails here, or arrives later from a
	// peer, is still brought up to date.
	if err := s.store.RecordChartSwaps(ctx, swaps); err != nil {
		s.logger.Warn("chart rewrite not recorded", "song_id", song.ID, "err", err)
	}
	changed, err := s.store.SwapSetlistHashes(ctx, swaps, s.cfg.NodeID)
	if err != nil {
		s.logger.Warn("setlists not updated", "song_id", song.ID, "err", err)
		return
	}
	if changed > 0 {
		s.logger.Info("setlists follow the new chart", "song_id", song.ID, "setlists", changed)
		s.setlists.Refresh(ctx)
	}
}
