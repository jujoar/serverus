package server

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"serverus/internal/db"
	"serverus/internal/diskspace"
	"serverus/internal/downloader"
	"serverus/internal/providers"
)

const maxRequestBody = 64 << 10

// checkSpace is replaced in tests.
var checkSpace = diskspace.CheckSpace

// downloadView is db.Download with JSON names; the fields must stay identical.
type downloadView struct {
	ID             string    `json:"id"`
	GameID         string    `json:"game_id"`
	ProviderID     string    `json:"provider_id"`
	ProviderSongID string    `json:"provider_song_id"`
	Title          string    `json:"title"`
	Artist         string    `json:"artist"`
	Charter        string    `json:"charter"`
	Status         string    `json:"status"`
	Progress       int       `json:"progress"`
	ErrorMessage   string    `json:"error_message"`
	Downchart      bool      `json:"downchart"`
	Note           string    `json:"note"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// queueGame resolves {gameId} for the provider and queue endpoints, writing the
// error response on failure.
func (s *server) queueGame(w http.ResponseWriter, r *http.Request) (string, bool) {
	gameID := r.PathValue("gameId")
	if s.cfg.Server == nil || s.cfg.Server.SongsDirs[gameID] == "" {
		writeError(w, http.StatusNotFound, "unknown game")
		return "", false
	}
	if !s.cfg.Mode.IsActiveNode() {
		writeError(w, http.StatusServiceUnavailable, "only available in server mode")
		return "", false
	}
	return gameID, true
}

// provider returns the requested provider, or the first one for the game when
// providerID is empty, writing the error response on failure.
func (s *server) provider(w http.ResponseWriter, gameID, providerID string) (providers.SongProvider, bool) {
	if s.registry == nil {
		writeError(w, http.StatusServiceUnavailable, "providers unavailable")
		return nil, false
	}
	if providerID == "" {
		if list := s.registry.List(gameID); len(list) > 0 {
			return list[0], true
		}
	} else if p, ok := s.registry.Get(gameID, providerID); ok {
		return p, true
	}
	writeError(w, http.StatusNotFound, "unknown provider")
	return nil, false
}

func (s *server) search(w http.ResponseWriter, r *http.Request) {
	gameID, ok := s.queueGame(w, r)
	if !ok {
		return
	}
	params := r.URL.Query()
	query := strings.TrimSpace(params.Get("q"))
	if query == "" {
		writeError(w, http.StatusBadRequest, "q is required")
		return
	}
	page, err := strconv.Atoi(params.Get("page"))
	if err != nil || page < 1 {
		page = 1
	}
	p, ok := s.provider(w, gameID, params.Get("provider"))
	if !ok {
		return
	}
	results, err := p.Search(r.Context(), query, page)
	if err != nil {
		s.logger.Error("provider search failed", "game_id", gameID, "provider_id", p.ProviderID(), "err", err)
		writeError(w, http.StatusBadGateway, "provider search failed")
		return
	}
	if results == nil {
		results = []providers.SearchResult{}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"game_id": gameID, "provider_id": p.ProviderID(), "results": results,
	})
}

func (s *server) enqueueDownload(w http.ResponseWriter, r *http.Request) {
	gameID, ok := s.queueGame(w, r)
	if !ok {
		return
	}
	if s.worker == nil {
		writeError(w, http.StatusServiceUnavailable, "downloads unavailable")
		return
	}
	var req struct {
		ProviderID     string `json:"provider_id"`
		ProviderSongID string `json:"provider_song_id"`
		Title          string `json:"title"`
		Artist         string `json:"artist"`
		Charter        string `json:"charter"`
		Downchart      bool   `json:"downchart"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	if strings.TrimSpace(req.ProviderSongID) == "" {
		writeError(w, http.StatusBadRequest, "provider_song_id is required")
		return
	}
	if req.Downchart && s.readOnly() {
		writeError(w, http.StatusForbidden, readOnlyDownchart)
		return
	}
	p, ok := s.provider(w, gameID, req.ProviderID)
	if !ok {
		return
	}
	if err := checkSpace(s.cfg.Server.SongsDirs[gameID], 0); diskspace.IsDiskFull(err) {
		s.logger.Error("download rejected", "game_id", gameID, "err", err)
		writeError(w, http.StatusInsufficientStorage, err.Error())
		return
	} else if err != nil {
		s.logger.Warn("disk space check failed", "game_id", gameID, "err", err)
	}
	// The worker assigns the ID, status and timestamps.
	d, err := s.worker.Enqueue(r.Context(), db.Download{
		GameID: gameID, ProviderID: p.ProviderID(), ProviderSongID: req.ProviderSongID,
		Title: req.Title, Artist: req.Artist, Charter: req.Charter, Downchart: req.Downchart,
	})
	switch {
	case errors.Is(err, downloader.ErrAlreadyQueued):
		writeError(w, http.StatusConflict, err.Error())
	case err != nil:
		internalError(w, err)
	default:
		writeJSON(w, http.StatusAccepted, downloadView(d))
	}
}

func (s *server) listDownloads(w http.ResponseWriter, r *http.Request) {
	gameID, ok := s.queueGame(w, r)
	if !ok {
		return
	}
	downloads, err := s.store.ListDownloadsByGame(r.Context(), gameID, 0) // 0: default limit
	if err != nil {
		internalError(w, err)
		return
	}
	out := make([]downloadView, 0, len(downloads))
	for _, d := range downloads {
		out = append(out, downloadView(d))
	}
	writeJSON(w, http.StatusOK, map[string]any{"game_id": gameID, "downloads": out})
}

func (s *server) getDownload(w http.ResponseWriter, r *http.Request) {
	gameID, ok := s.queueGame(w, r)
	if !ok {
		return
	}
	d, found, err := s.store.GetDownload(r.Context(), r.PathValue("downloadId"))
	switch {
	case err != nil:
		internalError(w, err)
	case !found || d.GameID != gameID:
		writeError(w, http.StatusNotFound, "download not found")
	default:
		writeJSON(w, http.StatusOK, downloadView(d))
	}
}
