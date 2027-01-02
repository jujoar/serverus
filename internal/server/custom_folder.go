package server

import (
	"net/http"
	"path/filepath"
	"strings"

	"serverus/internal/config"
	"serverus/internal/visuals"
)

type customFolderView struct {
	Path        string `json:"path"`         // the override; "" uses the default
	DefaultPath string `json:"default_path"` // "" if unknown on this system
	Status      string `json:"status"`       // ok or missing
}

func (s *server) customFolderView() customFolderView {
	view := customFolderView{Path: s.cfg.Live().CustomDir,
		DefaultPath: visuals.DefaultDir(s.songsDirs()["clone-hero"], defaultUserHome()), Status: "missing"}
	if visuals.Exists(s.customDir()) {
		view.Status = "ok"
	}
	return view
}

func (s *server) getCustomFolder(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, s.customFolderView())
}

// setCustomFolder saves where this node's Custom folder is; "" goes back to the
// default.
func (s *server) setCustomFolder(w http.ResponseWriter, r *http.Request) {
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
		if code := visuals.CheckDir(path); code != "" {
			writeErrorCode(w, http.StatusBadRequest, code, "not a usable Custom folder")
			return
		}
	}
	if s.saveSetting(w, func(c *config.Config) { c.CustomDir = path },
		func(l *config.Live) { l.CustomDir = path }) {
		writeJSON(w, http.StatusOK, s.customFolderView())
	}
}
