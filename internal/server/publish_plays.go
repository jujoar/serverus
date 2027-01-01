package server

import (
	"context"
	"encoding/json"
	"slices"
	"time"

	"serverus/internal/db"
	"serverus/internal/scores"
)

// publishState is what the plays still unpublished were last matched against.
type publishState struct {
	catalog string
	newest  int64 // of those plays
}

// device is how plays on this machine are recorded. id is empty on a node that
// has never been in a network.
func (s *server) device() (id, name string) {
	local := s.cfg.Server
	if local == nil {
		return s.cfg.NodeID, ""
	}
	return s.cfg.NodeID, local.LocalPlay.Device()
}

// publishInBackground runs after each look at Clone Hero's score file, and so
// also looks at YARG's as often.
func (s *server) publishInBackground(ctx context.Context) {
	if _, err := s.publishPlays(ctx); err != nil && ctx.Err() == nil {
		s.logger.Warn("publish played songs", "err", err)
	}
	if _, _, err := s.publishYARG(ctx); err != nil && ctx.Err() == nil {
		s.logger.Warn("publish YARG plays", "err", err)
	}
}

// publishPlays adds to the history, which peers sync, what the score file has
// shown since it last did. pending counts the library songs still to be hashed
// before every play can be matched.
func (s *server) publishPlays(ctx context.Context) (pending int, err error) {
	s.publishMu.Lock()
	defer s.publishMu.Unlock()
	root := s.songsDirs()[scoreGame]
	if root == "" {
		return 0, nil
	}
	waiting, err := s.store.UnpublishedPlays(ctx)
	if err != nil || len(waiting) == 0 {
		return 0, err
	}
	catalog, err := s.store.CatalogStamp(ctx, scoreGame)
	if err != nil {
		return 0, err
	}
	state := publishState{catalog: catalog}
	wanted := map[string]bool{}
	for _, p := range waiting {
		state.newest = max(state.newest, p.ID)
		wanted[p.MD5] = true
	}
	// Charts the library lacks would otherwise be looked for again and again.
	if state == s.published {
		return 0, nil
	}
	songs, err := s.store.ListSongsByGame(ctx, scoreGame)
	if err != nil {
		return 0, err
	}
	index, pending, err := s.chartIndex(ctx, root, songs, wanted)
	if err != nil {
		return 0, err
	}
	plainSongs(songs)
	byHash := map[string]db.Song{}
	for _, song := range songs {
		for _, hash := range index[song.ID] {
			byHash[hash] = song
		}
	}
	file, _ := s.tracker.Read(s.scorePath())
	id, name := s.device()
	for _, p := range waiting {
		song, found := byHash[p.MD5]
		if !found {
			continue
		}
		play := db.Play{GameID: scoreGame, SongID: song.ID, Title: song.Title, Artist: song.Artist,
			Charter: song.Charter, DeviceID: id, DeviceName: name, PlayedAt: time.UnixMilli(p.PlayedAt)}
		// The run that play set, or else the song's best.
		play.Score, play.NewBest = p.Score, p.Score != ""
		if all := file[p.MD5].Scores; play.Score == "" && len(all) > 0 {
			best, err := json.Marshal(slices.MaxFunc(all, func(a, b scores.Score) int { return a.Score - b.Score }))
			if err != nil {
				return pending, err
			}
			play.Score = string(best)
		}
		at := play.PlayedAt.Truncate(time.Second)
		err := s.store.PublishPlay(ctx, p.ID, play, longestSong, clockSlack, func(reports []db.Play) int {
			return pairPlay(reports, at, song)
		})
		if err != nil {
			return pending, err
		}
	}
	if pending == 0 {
		s.published = state
	}
	return pending, nil
}
