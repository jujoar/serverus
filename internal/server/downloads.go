package server

import (
	"errors"
	"net/http"
	"strings"

	"serverus/internal/db"
	"serverus/internal/diskspace"
	"serverus/internal/downloader"
	"serverus/internal/providers"
)

const maxRequestBody = 64 << 10

// checkSpace is replaced in tests.
var checkSpace = diskspace.CheckSpace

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
// providerID is empty, writing the error response on failure, such as for one
// that is turned off.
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
		if !s.enabled(p) {
			writeErrorCode(w, http.StatusForbidden, codeDisabled, providerID+" search is turned off on this computer")
			return nil, false
		}
		return p, true
	}
	writeError(w, http.StatusNotFound, "unknown provider")
	return nil, false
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
	if req.ProviderID == catalogProvider { // a retry
		s.queueCatalog(w, r, db.Download{ProviderSongID: req.ProviderSongID, Title: req.Title, Artist: req.Artist, Charter: req.Charter})
		return
	}
	if req.Downchart && s.readOnly() {
		writeError(w, http.StatusForbidden, readOnlyDownchart)
		return
	}
	p, ok := s.provider(w, gameID, req.ProviderID)
	if !ok || !downloadable(w, p, req.ProviderSongID) {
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
		Meta: s.seen.get(p.ProviderID(), req.ProviderSongID),
	})
	switch {
	case errors.Is(err, downloader.ErrAlreadyQueued):
		writeError(w, http.StatusConflict, err.Error())
	case err != nil:
		internalError(w, err)
	default:
		s.writeDownload(w, r.Context(), http.StatusAccepted, d)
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
	view, _, err := s.downloadViewer(r.Context())
	if err != nil {
		internalError(w, err)
		return
	}
	out := make([]downloadView, 0, len(downloads))
	for _, d := range downloads {
		out = append(out, view(d))
	}
	if err := s.describeDownloads(r.Context(), gameID, downloads, out); err != nil {
		internalError(w, err)
		return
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
		s.writeDownload(w, r.Context(), http.StatusOK, d)
	}
}
