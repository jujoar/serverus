package server

import (
	"cmp"
	"context"
	"encoding/json"
	"net/http"
	"slices"
	"time"

	"serverus/internal/db"
	"serverus/internal/scores"
	"serverus/internal/yarg"
)

// The most songs "Recently played" lists.
const recentLimit = 50

type recentSong struct {
	Song     manifestSong  `json:"song"`
	PlayedAt time.Time     `json:"played_at"`
	Plays    int           `json:"plays"`
	Score    *scores.Score `json:"score"`    // nil if the file holds none
	NewBest  bool          `json:"new_best"` // set by that play; else the song's best
}

type recentView struct {
	Status     scores.Status `json:"status"` // of Clone Hero's score file
	YargStatus scores.Status `json:"yarg_status"`
	Songs      []recentSong  `json:"songs"` // newest first
	// Pending counts the library songs still to be matched.
	Pending int `json:"pending"`
	// Unmatched counts the charts played that the library does not have.
	Unmatched int `json:"unmatched"`
	// ChartsPending counts the listed songs whose charts are still to be read.
	ChartsPending int `json:"charts_pending"`
}

// trackedPlay is a play of a library song seen in a game's scores.
type trackedPlay struct {
	song    db.Song // with the names as shown
	at      time.Time
	plays   int
	score   *scores.Score
	newBest bool
}

type trackedHistory struct {
	status             scores.Status
	plays              []trackedPlay // newest first
	pending, unmatched int           // see recentView
}

// recentScores lists the library songs played on this computer: in Clone Hero
// since Serverus began to look, and in YARG, which dates every play.
func (s *server) recentScores(w http.ResponseWriter, r *http.Request) {
	gameID, root, songs, ok := s.gameSongs(w, r)
	if !ok {
		return
	}
	view := recentView{Status: scores.StatusMissing, YargStatus: scores.StatusMissing, Songs: []recentSong{}}
	if gameID == scoreGame {
		if err := s.fillRecent(r.Context(), &view, root, songs); err != nil {
			internalError(w, err)
			return
		}
	}
	writeJSON(w, http.StatusOK, view)
}

func (s *server) fillRecent(ctx context.Context, view *recentView, root string, songs []db.Song) error {
	history, err := s.trackedPlays(ctx, root, songs)
	if err != nil {
		return err
	}
	yargHistory, yargStatus := s.readYARG(scoreGame)
	if err := s.addYargPlays(ctx, &history, root, songs, yargHistory); err != nil {
		return err
	}
	view.Status, view.YargStatus = history.status, yargStatus
	view.Pending, view.Unmatched = history.pending, history.unmatched
	// Not known until every song has been matched.
	if view.Pending > 0 {
		view.Unmatched = 0
	}
	listed := map[int64]bool{}
	for _, p := range history.plays {
		// A song is listed once, for its latest play.
		if listed[p.song.ID] || len(view.Songs) == recentLimit {
			continue
		}
		listed[p.song.ID] = true
		view.Songs = append(view.Songs, recentSong{
			Song: listedSong(p.song), PlayedAt: p.at, Plays: p.plays, Score: p.score, NewBest: p.newBest,
		})
	}
	listedSongs := make([]*manifestSong, len(view.Songs))
	for i := range view.Songs {
		listedSongs[i] = &view.Songs[i].Song
	}
	view.ChartsPending, err = s.describeCharts(ctx, root, songs, listedSongs)
	return err
}

// addYargPlays merges the latest game of each library song in YARG's scores into
// history, which stays newest first. songs have the names as shown.
func (s *server) addYargPlays(ctx context.Context, history *trackedHistory, root string, songs []db.Song, found *yarg.History) error {
	if found == nil || len(found.Plays) == 0 {
		return nil
	}
	bySHA1, pending, err := s.songsBySHA1(ctx, root, songs, found)
	if err != nil {
		return err
	}
	history.pending = max(history.pending, pending)
	latest := map[string]yarg.Play{} // by chart; the highest score of its last game
	unmatched := map[string]bool{}
	for _, p := range found.Plays {
		if _, ok := bySHA1[p.SHA1]; !ok {
			unmatched[p.SHA1] = true
		} else if last, ok := latest[p.SHA1]; !ok || (p.RecordID == last.RecordID && p.Run.Score > last.Run.Score) {
			latest[p.SHA1] = p
		}
	}
	for sha1, p := range latest {
		_, games := found.Best(sha1)
		run := p.Run
		history.plays = append(history.plays, trackedPlay{song: bySHA1[sha1], at: p.PlayedAt, plays: games, score: &run, newBest: p.NewBest})
	}
	history.unmatched += len(unmatched)
	slices.SortStableFunc(history.plays, func(a, b trackedPlay) int {
		return cmp.Or(b.at.Compare(a.at), cmp.Compare(a.song.Title, b.song.Title))
	})
	return nil
}

// trackedPlays looks at the score file and matches the plays seen in it with the
// library. It leaves songs with the names as shown.
func (s *server) trackedPlays(ctx context.Context, root string, songs []db.Song) (trackedHistory, error) {
	var history trackedHistory
	path := s.scorePath()
	var err error
	if history.status, err = s.tracker.Check(ctx, path); err != nil {
		return history, err
	}
	played, err := s.store.RecentPlays(ctx)
	if err != nil {
		return history, err
	}
	var index map[int64][]string
	if len(played) > 0 {
		wanted := map[string]bool{}
		for _, p := range played {
			wanted[p.MD5] = true
		}
		if index, history.pending, err = s.chartIndex(ctx, root, songs, wanted); err != nil {
			return history, err
		}
	}
	plainSongs(songs)
	byHash := map[string]db.Song{}
	for _, song := range songs {
		for _, hash := range index[song.ID] {
			byHash[hash] = song
		}
	}
	file, _ := s.tracker.Read(path)
	unmatched := map[string]bool{}
	for _, p := range played {
		song, found := byHash[p.MD5]
		if !found {
			unmatched[p.MD5] = true
			continue
		}
		play := trackedPlay{song: song, at: time.UnixMilli(p.PlayedAt).UTC(), plays: p.Plays}
		var run scores.Score
		if p.Score != "" && json.Unmarshal([]byte(p.Score), &run) == nil {
			play.score, play.newBest = &run, true
		} else if all := file[p.MD5].Scores; len(all) > 0 {
			top := slices.MaxFunc(all, func(a, b scores.Score) int { return a.Score - b.Score })
			play.score = &top
		}
		if play.score != nil {
			play.score.SourceGame = scores.CloneHero
		}
		history.plays = append(history.plays, play)
	}
	// Not known until every song has been matched.
	if history.pending == 0 {
		history.unmatched = len(unmatched)
	}
	return history, nil
}

// scoreStates says whether each game's scores could be read.
type scoreStates struct{ cloneHero, yarg scores.Status }

// scoredSongs keeps the songs Clone Hero or YARG has a record of.
func (s *server) scoredSongs(ctx context.Context, gameID, root string, songs []db.Song) ([]db.Song, scoreStates, int, error) {
	file, status := s.readScores(gameID)
	history, yargStatus := s.readYARG(gameID)
	states := scoreStates{status, yargStatus}
	if len(file) == 0 && (history == nil || len(history.Plays) == 0) {
		return nil, states, 0, nil
	}
	index, pending, err := s.hashIndex(ctx, root, songs, nil)
	if err != nil {
		return nil, states, 0, err
	}
	return slices.DeleteFunc(songs, func(song db.Song) bool {
		hashes := index[song.ID]
		return !history.Has(hashes.SHA1) && !slices.ContainsFunc(hashes.MD5s, func(hash string) bool {
			_, found := file[hash]
			return found
		})
	}), states, pending, nil
}
