package server

import (
	"cmp"
	"encoding/json"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"serverus/internal/db"
	"serverus/internal/scores"
)

type playView struct {
	ID         int64     `json:"id"`
	SongID     *int64    `json:"song_id"`    // null if not in the library
	DeviceKey  string    `json:"device_key"` // which of the listed devices
	DeviceName string    `json:"device_name"`
	Title      string    `json:"title"`
	Artist     string    `json:"artist"`
	Charter    string    `json:"charter"`
	PlayedAt   time.Time `json:"played_at"`
	// Song is the library song, for a score card; absent if there is none.
	Song       *manifestSong `json:"song,omitempty"`
	SourceGame string        `json:"source_game"` // scores.CloneHero or scores.YARG
	// Score and NewBest are what that game's scores say of this play.
	Score   *scores.Score `json:"score,omitempty"`
	NewBest bool          `json:"new_best,omitempty"`
	// Players are the runs of everyone in a game YARG had several players in,
	// this one's among them, the highest score first.
	Players []scores.Score `json:"players,omitempty"`
}

// The rows the history lists unless ?limit= says otherwise.
const defaultHistory = 50

// queryLimit parses ?limit=; 0 means absent, for the store's default.
func queryLimit(w http.ResponseWriter, r *http.Request) (int, bool) {
	return queryCount(w, r, "limit")
}

// queryCount parses ?name=; 0 means absent.
func queryCount(w http.ResponseWriter, r *http.Request, name string) (int, bool) {
	raw := r.URL.Query().Get(name)
	if raw == "" {
		return 0, true
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < 1 {
		writeError(w, http.StatusBadRequest, name+" must be a positive integer")
		return 0, false
	}
	return n, true
}

func (s *server) recordPlay(w http.ResponseWriter, r *http.Request) {
	gameID, ok := s.queueGame(w, r)
	if !ok {
		return
	}
	var body struct {
		DeviceName string `json:"device_name"`
		Title      string `json:"title"`
		Artist     string `json:"artist"`
		Charter    string `json:"charter"`
	}
	if !readJSON(w, r, &body) {
		return
	}
	play := db.Play{
		GameID: gameID, DeviceName: strings.TrimSpace(body.DeviceName), Title: strings.TrimSpace(body.Title),
		Artist: strings.TrimSpace(body.Artist), Charter: strings.TrimSpace(body.Charter),
	}
	if id, name := s.device(); play.DeviceName == name {
		play.DeviceID = id // so that this machine's score file can be paired with it
	}
	if play.DeviceName == "" || play.Title == "" {
		writeError(w, http.StatusBadRequest, "device_name and title are required")
		return
	}
	song, found, err := s.store.FindSongByMetadata(r.Context(), gameID, play.Title, play.Artist, play.Charter)
	if err != nil {
		internalError(w, err)
		return
	}
	if found {
		play.SongID = song.ID
	}
	if err := s.store.RecordPlay(r.Context(), play); err != nil {
		internalError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"status": "recorded"})
}

// listPlays is the history of what was played on every device: what has been
// reported, which on this machine is currentsong.txt, and what Clone Hero's score
// file and YARG's scores.db show, here and on peers. ?device= and ?hours= narrow
// it; total counts what they leave, of which the newest ?limit= are listed.
// games names every game there are plays of, whatever the filters.
func (s *server) listPlays(w http.ResponseWriter, r *http.Request) {
	gameID, ok := s.queueGame(w, r)
	if !ok {
		return
	}
	limit, ok := queryLimit(w, r)
	if !ok {
		return
	}
	limit = cmp.Or(limit, defaultHistory)
	hours, ok := queryCount(w, r, "hours")
	if !ok {
		return
	}
	body := map[string]any{"game_id": gameID}
	// Before the history is read, so that a play just saved is in it.
	if gameID == scoreGame {
		status, err := s.tracker.Check(r.Context(), s.scorePath())
		if err != nil {
			internalError(w, err)
			return
		}
		pending, err := s.publishPlays(r.Context())
		if err != nil {
			internalError(w, err)
			return
		}
		yargPending, yargStatus, err := s.publishYARG(r.Context())
		if err != nil {
			internalError(w, err)
			return
		}
		body["score_status"], body["yarg_status"], body["pending"] = status, yargStatus, max(pending, yargPending)
	}
	plays, err := s.store.ListPlaysByGame(r.Context(), gameID, "", 0)
	if err != nil {
		internalError(w, err)
		return
	}
	devices, keys := playDevices(plays)
	bands := lineups(plays, keys) // before the filters, which may leave players out
	games := []string{}
	for _, game := range []string{scores.CloneHero, scores.YARG} {
		if slices.ContainsFunc(plays, func(p db.Play) bool { return p.SourceGame == game }) {
			games = append(games, game)
		}
	}
	if want := r.URL.Query().Get("device"); want != "" {
		plays, keys = ofDevice(plays, keys, want)
	}
	if hours > 0 {
		since := time.Now().Add(-time.Duration(hours) * time.Hour)
		// Newest first, so the old ones are at the end.
		if i := slices.IndexFunc(plays, func(p db.Play) bool { return p.PlayedAt.Before(since) }); i >= 0 {
			plays = plays[:i]
		}
	}
	total := len(plays)
	out := make([]playView, 0, min(total, limit))
	for i, p := range plays[:min(total, limit)] {
		view := playView{ID: p.ID, DeviceKey: keys[i], DeviceName: p.DeviceName, Title: p.Title,
			Artist: p.Artist, Charter: p.Charter, PlayedAt: p.PlayedAt, SourceGame: p.SourceGame}
		plain(&view.Title, &view.Artist, &view.Charter)
		if p.SongID != 0 {
			view.SongID = &p.SongID
		}
		var run scores.Score
		if p.Score != "" && json.Unmarshal([]byte(p.Score), &run) == nil {
			run.SourceGame = p.SourceGame
			view.Score, view.NewBest = &run, p.NewBest
			if players := bands[lineupKey(keys[i], run.Match)]; run.Match != "" && len(players) > 1 {
				view.Players = players
			}
		}
		out = append(out, view)
	}
	songs, err := s.store.ListSongsByGame(r.Context(), gameID)
	if err != nil {
		internalError(w, err)
		return
	}
	plainSongs(songs)
	addSongs(out, songs)
	var listed []*manifestSong
	for _, row := range out {
		if row.Song != nil {
			listed = append(listed, row.Song)
		}
	}
	chartsPending, err := s.describeCharts(r.Context(), s.cfg.Server.SongsDirs[gameID], songs, listed)
	if err != nil {
		internalError(w, err)
		return
	}
	body["plays"], body["total"], body["devices"], body["games"] = out, total, devices, games
	body["charts_pending"] = chartsPending
	writeJSON(w, http.StatusOK, body)
}
