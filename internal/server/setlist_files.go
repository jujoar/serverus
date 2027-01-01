package server

import (
	"net/http"
	"path/filepath"
	"strings"

	"serverus/internal/auth"
	"serverus/internal/config"
	"serverus/internal/db"
	"serverus/internal/setlists"
)

func isAdmin(r *http.Request) bool {
	user, _ := auth.UserFromContext(r.Context())
	return user.Role == db.RoleAdmin
}

// importSetlists takes the folder's own setlist files into Serverus.
func (s *server) importSetlists(w http.ResponseWriter, r *http.Request, _ string) {
	if !requireJSON(w, r) {
		return
	}
	done, err := s.setlists.Import(r.Context(), s.cfg.NodeID, s.setlistNames(r.Context()))
	if err != nil {
		internalError(w, err)
		return
	}
	s.logger.Info("setlists imported", "count", done.Imported, "skipped", len(done.Skipped))
	writeJSON(w, http.StatusOK, done)
}

// resolveSetlistFile settles a file that was changed in Clone Hero.
func (s *server) resolveSetlistFile(w http.ResponseWriter, r *http.Request, _ string) {
	var req struct {
		Action string `json:"action"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	id := r.PathValue("setlistId")
	if err := s.setlists.Resolve(r.Context(), id, req.Action, s.cfg.NodeID, s.setlistNames(r.Context())); err != nil {
		writeSetlistError(w, err)
		return
	}
	s.writeSetlist(w, r, http.StatusOK, id)
}

type setlistsFolderView struct {
	Path        string          `json:"path"`         // the override; "" uses the default
	DefaultPath string          `json:"default_path"` // "" if unknown on this system
	Status      setlists.Folder `json:"status"`
}

func (s *server) setlistsFolderView() setlistsFolderView {
	return setlistsFolderView{Path: s.cfg.Live().SetlistsDir, DefaultPath: s.setlists.DefaultDir(),
		Status: setlists.Status(s.setlists.Dir())}
}

func (s *server) getSetlistsFolder(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, s.setlistsFolderView())
}

// setSetlistsFolder saves where this node's setlists folder is; "" goes back to
// the default.
func (s *server) setSetlistsFolder(w http.ResponseWriter, r *http.Request) {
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
		if code := setlists.CheckDir(path); code != "" {
			writeErrorCode(w, http.StatusBadRequest, code, "not a usable setlists folder")
			return
		}
	}
	if s.saveSetting(w, func(c *config.Config) { c.SetlistsDir = path },
		func(l *config.Live) { l.SetlistsDir = path }) {
		s.setlists.Refresh(r.Context())
		writeJSON(w, http.StatusOK, s.setlistsFolderView())
	}
}
