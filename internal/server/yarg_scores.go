package server

import (
	"net/http"
	"path/filepath"
	"strings"

	"serverus/internal/config"
	"serverus/internal/scores"
	"serverus/internal/yarg"
)

// A variable so that tests never read the scores of whoever runs them.
var defaultYargBase = yarg.Base

// yargScoresPath is where this node looks for YARG's scores. No request can name
// another file.
func (s *server) yargScoresPath() string {
	live := s.cfg.Live()
	return yarg.ScoresPath(s.yargBase(), live.YargScoresPath, live.YargChannel)
}

// readYARG returns what YARG has recorded for the songs of gameID, which is the
// library both games share. It is nil where there is nothing to read.
func (s *server) readYARG(gameID string) (*yarg.History, scores.Status) {
	if gameID != scoreGame {
		return nil, scores.StatusMissing
	}
	return s.yargScores.Read(s.yargScoresPath())
}

// yargScoresView has the shape of scoreDataView, whose settings card it shares.
func (s *server) yargScoresView() scoreDataView {
	live := s.cfg.Live()
	history, status := s.yargScores.Read(s.yargScoresPath())
	songs := 0
	if history != nil {
		charts := map[string]bool{}
		for _, p := range history.Plays {
			charts[p.SHA1] = true
		}
		songs = len(charts)
	}
	return scoreDataView{live.YargScoresPath, yarg.ScoresPath(s.yargBase(), "", live.YargChannel), status, songs}
}

func (s *server) getYargScores(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, s.yargScoresView())
}

// checkYargScoresPath is checkScorePath for a scores.db.
func checkYargScoresPath(path string) string {
	switch {
	case !filepath.IsAbs(path):
		return "yarg_scores_path_relative"
	case strings.HasPrefix(filepath.ToSlash(path), "//"): // network and device paths
		return "yarg_scores_path_network"
	case !strings.EqualFold(filepath.Base(path), yarg.ScoresName):
		return "yarg_scores_path_name"
	}
	var reader yarg.ScoreReader
	switch _, status := reader.Read(path); status {
	case scores.StatusMissing:
		return "yarg_scores_path_missing"
	case scores.StatusInvalid, scores.StatusUnsupported:
		return "yarg_scores_path_invalid"
	case scores.StatusUnreadable:
		return "yarg_scores_path_unreadable"
	}
	return "" // also while YARG writes it
}

// setYargScores saves where this node's scores.db is; "" goes back to the
// detected one.
func (s *server) setYargScores(w http.ResponseWriter, r *http.Request) {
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
		if code := checkYargScoresPath(path); code != "" {
			writeErrorCode(w, http.StatusBadRequest, code, "not a usable scores.db path")
			return
		}
	}
	if s.saveSetting(w, func(c *config.Config) { c.YargScoresPath = path },
		func(l *config.Live) { l.YargScoresPath = path }) {
		writeJSON(w, http.StatusOK, s.yargScoresView())
	}
}
