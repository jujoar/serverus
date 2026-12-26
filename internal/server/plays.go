package server

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"serverus/internal/db"
)

type playView struct {
	SongID     *int64    `json:"song_id"` // null if not in the library
	DeviceName string    `json:"device_name"`
	Title      string    `json:"title"`
	Artist     string    `json:"artist"`
	Charter    string    `json:"charter"`
	PlayedAt   time.Time `json:"played_at"`
}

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

func (s *server) listPlays(w http.ResponseWriter, r *http.Request) {
	gameID, ok := s.queueGame(w, r)
	if !ok {
		return
	}
	limit, ok := queryLimit(w, r)
	if !ok {
		return
	}
	plays, err := s.store.ListPlaysByGame(r.Context(), gameID, r.URL.Query().Get("device"), limit)
	if err != nil {
		internalError(w, err)
		return
	}
	out := make([]playView, 0, len(plays))
	for _, p := range plays {
		view := playView{DeviceName: p.DeviceName, Title: p.Title, Artist: p.Artist,
			Charter: p.Charter, PlayedAt: p.PlayedAt}
		if p.SongID != 0 {
			view.SongID = &p.SongID
		}
		out = append(out, view)
	}
	writeJSON(w, http.StatusOK, map[string]any{"game_id": gameID, "plays": out})
}
