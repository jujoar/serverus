package server

import (
	"errors"
	"net/http"

	"serverus/internal/config"
	"serverus/internal/version"
)

// saveSetting stores a setting of this node, which peers do not receive, and
// applies it to the running one, writing the error response on failure.
func (s *server) saveSetting(w http.ResponseWriter, file func(*config.Config), live func(*config.Live)) bool {
	switch err := s.storeSetting(file, live); {
	case errors.Is(err, errNoConfig):
		writeError(w, http.StatusServiceUnavailable, "settings cannot be saved")
	case err != nil:
		internalError(w, err)
	default:
		return true
	}
	return false
}

var errNoConfig = errors.New("settings cannot be saved")

// storeSetting is saveSetting without a request to answer.
func (s *server) storeSetting(file func(*config.Config), live func(*config.Live)) error {
	s.setupMu.Lock()
	defer s.setupMu.Unlock()
	if s.configPath == "" {
		return errNoConfig
	}
	// Saved over the file, not the running config, which has env overrides applied.
	saved, err := config.Load(s.configPath)
	if err == nil {
		file(saved)
		err = config.Save(s.configPath, *saved)
	}
	if err != nil {
		return err
	}
	running := s.cfg.Live()
	live(&running)
	s.cfg.SetLive(running)
	return nil
}

func (s *server) nodeVersion(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"version": version.Current})
}

// permanentDelete reports whether this node destroys deleted songs instead of
// moving them to the Recycle Bin.
func (s *server) permanentDelete() bool { return s.cfg.Live().DeleteMode == config.DeletePermanent }

func (s *server) deleteModeView() map[string]string {
	mode := config.DeleteRecycle
	if s.permanentDelete() {
		mode = config.DeletePermanent
	}
	return map[string]string{"mode": mode}
}

func (s *server) getDeleteMode(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, s.deleteModeView())
}

func (s *server) setDeleteMode(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Mode string `json:"mode"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	if req.Mode != config.DeleteRecycle && req.Mode != config.DeletePermanent {
		writeError(w, http.StatusBadRequest, "mode must be recycle or permanent")
		return
	}
	if s.saveSetting(w, func(c *config.Config) { c.DeleteMode = req.Mode },
		func(l *config.Live) { l.DeleteMode = req.Mode }) {
		writeJSON(w, http.StatusOK, s.deleteModeView())
	}
}
