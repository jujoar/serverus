package server

import (
	"net/http"
	"path/filepath"
	"strings"

	"serverus/internal/config"
	"serverus/internal/scores"
)

type scoreDataView struct {
	Path        string        `json:"path"`         // the override; "" uses the default
	DefaultPath string        `json:"default_path"` // "" if unknown on this system
	Status      scores.Status `json:"status"`
	Songs       int           `json:"songs"` // songs with a record
}

func (s *server) scoreDataView() scoreDataView {
	file, status := s.tracker.Read(s.scorePath())
	return scoreDataView{s.cfg.Live().ScoreDataPath, s.scoreDefault(), status, len(file)}
}

func (s *server) getScoreData(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, s.scoreDataView())
}

// checkScorePath accepts only a local scoredata.bin that looks like one, so the
// setting cannot be used to read other files. It returns an error code.
func checkScorePath(path string) string {
	switch {
	case !filepath.IsAbs(path):
		return "score_path_relative"
	case strings.HasPrefix(filepath.ToSlash(path), "//"): // network and device paths
		return "score_path_network"
	case !strings.EqualFold(filepath.Base(path), scores.FileName):
		return "score_path_name"
	}
	var reader scores.Reader
	switch _, status := reader.Read(path); status {
	case scores.StatusMissing:
		return "score_path_missing"
	case scores.StatusInvalid:
		return "score_path_invalid"
	case scores.StatusUnreadable:
		return "score_path_unreadable"
	}
	return ""
}

// setScoreData saves where this node's scoredata.bin is; "" goes back to the
// default.
func (s *server) setScoreData(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Path *string `json:"path"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	if req.Path == nil {
		writeError(w, http.StatusBadRequest, "path is required")
		return
	}
	// Explorer's "Copy as path" adds the quotes.
	path := strings.Trim(strings.TrimSpace(*req.Path), `"`)
	if path != "" {
		path = filepath.Clean(path)
		if code := checkScorePath(path); code != "" {
			writeErrorCode(w, http.StatusBadRequest, code, "not a usable scoredata.bin path")
			return
		}
	}
	if s.saveSetting(w, func(c *config.Config) { c.ScoreDataPath = path },
		func(l *config.Live) { l.ScoreDataPath = path }) {
		writeJSON(w, http.StatusOK, s.scoreDataView())
	}
}
