package server

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"serverus/internal/db"
	"serverus/internal/scores"
)

type playView struct {
	SongID     *int64    `json:"song_id"` // null if not in the library
	DeviceName string    `json:"device_name"`
	Title      string    `json:"title"`
	Artist     string    `json:"artist"`
	Charter    string    `json:"charter"`
	PlayedAt   time.Time `json:"played_at"`
	// Song is the library song, for a score card; absent if there is none.
	Song *manifestSong `json:"song,omitempty"`
	// Score and NewBest are what Clone Hero's score file says of this play.
	Score   *scores.Score `json:"score,omitempty"`
	NewBest bool          `json:"new_best,omitempty"`
}

// The most rows the history lists unless ?limit= says otherwise.
const defaultHistory = 50

// queryLimit parses ?limit=; 0 means absent, for the store's default.
func queryLimit(w http.ResponseWriter, r *http.Request) (int, bool) {
	raw := r.URL.Query().Get("limit")
	if raw == "" {
		return 0, true
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < 1 {
		writeError(w, http.StatusBadRequest, "limit must be a positive integer")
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

// listPlays is the history of what was played: what devices have reported, which
// on this machine is currentsong.txt, and what Clone Hero's score file shows.
func (s *server) listPlays(w http.ResponseWriter, r *http.Request) {
	gameID, ok := s.queueGame(w, r)
	if !ok {
		return
	}
	limit, ok := queryLimit(w, r)
	if !ok {
		return
	}
	if limit == 0 {
		limit = defaultHistory
	}
	device := r.URL.Query().Get("device")
	plays, err := s.store.ListPlaysByGame(r.Context(), gameID, device, limit)
	if err != nil {
		internalError(w, err)
		return
	}
	out := make([]playView, 0, len(plays))
	for _, p := range plays {
		view := playView{DeviceName: p.DeviceName, Title: p.Title, Artist: p.Artist,
			Charter: p.Charter, PlayedAt: p.PlayedAt}
		plain(&view.Title, &view.Artist, &view.Charter)
		if p.SongID != 0 {
			view.SongID = &p.SongID
		}
		out = append(out, view)
	}
	body := map[string]any{"game_id": gameID}
	if gameID == scoreGame {
		songs, err := s.store.ListSongsByGame(r.Context(), gameID)
		if err != nil {
			internalError(w, err)
			return
		}
		history, err := s.trackedPlays(r.Context(), s.cfg.Server.SongsDirs[gameID], songs)
		if err != nil {
			internalError(w, err)
			return
		}
		local := s.cfg.Server.LocalPlay.Device()
		if device != "" && device != local {
			history.plays = nil // the score file is this machine's
		}
		out = mergePlays(out, history.plays, local)
		addSongs(out, songs)
		var listed []*manifestSong
		for _, row := range out[:min(len(out), limit)] {
			if row.Song != nil {
				listed = append(listed, row.Song)
			}
		}
		chartsPending, err := s.describeCharts(r.Context(), s.cfg.Server.SongsDirs[gameID], songs, listed)
		if err != nil {
			internalError(w, err)
			return
		}
		body["score_status"], body["pending"], body["charts_pending"] = history.status, history.pending, chartsPending
	}
	body["plays"] = out[:min(len(out), limit)]
	writeJSON(w, http.StatusOK, body)
}
