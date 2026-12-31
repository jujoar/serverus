package server

import (
	"errors"
	"net/http"

	"serverus/internal/config"
	"serverus/internal/providers"
)

// RhythmVerse uses endpoints that are not a public API, so it is off until an
// admin of this computer turns it on. The setting is not synced.

func (s *server) sourcesView() map[string]bool {
	return map[string]bool{"rhythmverse": s.cfg.Live().RhythmVerse}
}

// getSources says which optional sources the search offers. Any user may ask.
func (s *server) getSources(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, s.sourcesView())
}

func (s *server) setSources(w http.ResponseWriter, r *http.Request) {
	var req struct {
		RhythmVerse *bool `json:"rhythmverse"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	if req.RhythmVerse == nil {
		writeError(w, http.StatusBadRequest, "rhythmverse must be true or false")
		return
	}
	on := *req.RhythmVerse
	if s.saveSetting(w, func(c *config.Config) { c.RhythmVerse = on }, func(l *config.Live) { l.RhythmVerse = on }) {
		writeJSON(w, http.StatusOK, s.sourcesView())
	}
}

// enabled reports whether this node lets p be used.
func (s *server) enabled(p providers.SongProvider) bool {
	return p.ProviderID() != providers.RhythmVerseID || s.cfg.Live().RhythmVerse
}

const (
	codeDisabled = "provider_disabled"
	codeManual   = "manual_download"
	codeStale    = "stale_song"
)

// downloadable refuses a song that p says it cannot download, writing the error
// response. That covers requests too: none could ever be approved.
func downloadable(w http.ResponseWriter, p providers.SongProvider, songID string) bool {
	checker, ok := p.(providers.Checker)
	if !ok {
		return true
	}
	switch err := checker.Check(songID); {
	case err == nil:
		return true
	case errors.Is(err, providers.ErrManualDownload):
		writeErrorCode(w, http.StatusUnprocessableEntity, codeManual, err.Error())
	default:
		writeErrorCode(w, http.StatusUnprocessableEntity, codeStale, err.Error())
	}
	return false
}
