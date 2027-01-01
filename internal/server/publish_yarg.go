package server

import (
	"context"
	"encoding/json"

	"serverus/internal/db"
	"serverus/internal/scores"
	"serverus/internal/yarg"
)

// yargState is what YARG's plays were last put into the history from.
type yargState struct {
	history               *yarg.History // the reader's, new when the file changes
	catalog, device, name string
}

// publishYARG adds to the history, which peers sync, the plays YARG's scores.db
// holds. pending counts the library songs still to be hashed before every play
// can be matched; until then the unmatched ones wait, so that a play of a
// library song is listed under the library's names.
func (s *server) publishYARG(ctx context.Context) (pending int, status scores.Status, err error) {
	history, status := s.readYARG(scoreGame)
	root := s.songsDirs()[scoreGame]
	if root == "" || history == nil || len(history.Plays) == 0 {
		return 0, status, nil
	}
	s.publishMu.Lock()
	defer s.publishMu.Unlock()
	catalog, err := s.store.CatalogStamp(ctx, scoreGame)
	if err != nil {
		return 0, status, err
	}
	id, name := s.device()
	state := yargState{history, catalog, id, name}
	if state == s.publishedYARG {
		return 0, status, nil
	}
	songs, err := s.store.ListSongsByGame(ctx, scoreGame)
	if err != nil {
		return 0, status, err
	}
	bySHA1, pending, err := s.songsBySHA1(ctx, root, songs, history)
	if err != nil {
		return 0, status, err
	}
	var plays []db.ImportedPlay
	for _, p := range history.Plays {
		song, found := bySHA1[p.SHA1]
		if !found && pending > 0 {
			continue
		}
		run, err := json.Marshal(p.Run)
		if err != nil {
			return pending, status, err
		}
		play := db.Play{GameID: scoreGame, SourceGame: scores.YARG, Title: p.Title, Artist: p.Artist, Charter: p.Charter,
			DeviceID: id, DeviceName: name, PlayedAt: p.PlayedAt, Score: string(run), NewBest: p.NewBest}
		if found {
			play.SongID, play.Title, play.Artist, play.Charter = song.ID, song.Title, song.Artist, song.Charter
		}
		plays = append(plays, db.ImportedPlay{SyncID: p.SyncID(), Play: play})
	}
	if err := s.store.ImportPlays(ctx, plays); err != nil {
		return pending, status, err
	}
	if pending == 0 {
		s.publishedYARG = state
	}
	return pending, status, nil
}

// songsBySHA1 matches the charts YARG has played with the library. It leaves
// songs with the names as shown.
func (s *server) songsBySHA1(ctx context.Context, root string, songs []db.Song,
	history *yarg.History) (map[string]db.Song, int, error) {
	wanted := map[string]bool{}
	for _, p := range history.Plays {
		wanted[p.SHA1] = true
	}
	index, pending, err := s.hashIndex(ctx, root, songs, wanted)
	if err != nil {
		return nil, 0, err
	}
	plainSongs(songs)
	bySHA1 := map[string]db.Song{}
	for _, song := range songs {
		if hash := index[song.ID].SHA1; hash != "" {
			bySHA1[hash] = song
		}
	}
	return bySHA1, pending, nil
}
