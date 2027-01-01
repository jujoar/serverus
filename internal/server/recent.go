package server

import (
	"context"
	"encoding/json"
	"net/http"
	"slices"
	"time"

	"serverus/internal/db"
	"serverus/internal/scores"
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
	Status scores.Status `json:"status"`
	Songs  []recentSong  `json:"songs"` // newest first
	// Pending counts the library songs still to be matched.
	Pending int `json:"pending"`
	// Unmatched counts the charts played that the library does not have.
	Unmatched int `json:"unmatched"`
	// ChartsPending counts the listed songs whose charts are still to be read.
	ChartsPending int `json:"charts_pending"`
}

// trackedPlay is a play of a library song seen in Clone Hero's score file.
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

// recentScores lists the library songs seen to have been played in Clone Hero on
// this computer since Serverus began to look.
func (s *server) recentScores(w http.ResponseWriter, r *http.Request) {
	gameID, root, songs, ok := s.gameSongs(w, r)
	if !ok {
		return
	}
	view := recentView{Status: scores.StatusMissing, Songs: []recentSong{}}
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
	view.Status, view.Pending, view.Unmatched = history.status, history.pending, history.unmatched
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
		history.plays = append(history.plays, play)
	}
	// Not known until every song has been matched.
	if history.pending == 0 {
		history.unmatched = len(unmatched)
	}
	return history, nil
}

// scoredSongs keeps the songs Clone Hero has a record of.
func (s *server) scoredSongs(ctx context.Context, gameID, root string, songs []db.Song) ([]db.Song, scores.Status, int, error) {
	file, status := s.readScores(gameID)
	if len(file) == 0 {
		return nil, status, 0, nil
	}
	index, pending, err := s.chartIndex(ctx, root, songs, nil)
	if err != nil {
		return nil, status, 0, err
	}
	return slices.DeleteFunc(songs, func(song db.Song) bool {
		return !slices.ContainsFunc(index[song.ID], func(hash string) bool {
			_, found := file[hash]
			return found
		})
	}), status, pending, nil
}
