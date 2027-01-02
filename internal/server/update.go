package server

import (
	"context"
	"net/http"

	"serverus/internal/config"
	"serverus/internal/updater"
)

// WithUpdater enables the update endpoints; nil leaves them answering 503.
func WithUpdater(u *updater.Service) Option {
	return func(s *server) { s.updater = u }
}

type updateView struct {
	updater.Status
	AutoCheck bool `json:"auto_check"`
}

func (s *server) updateView() updateView {
	return updateView{s.updater.Status(), !s.cfg.Live().DisableUpdateCheck}
}

// withUpdater answers 503 where there is nothing to update.
func (s *server) withUpdater(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if s.updater == nil {
			writeError(w, http.StatusServiceUnavailable, "updates are unavailable")
			return
		}
		next(w, r)
	}
}

func (s *server) getUpdate(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, s.updateView())
}

// checkUpdate answers with what is known; a failed check is in check_error.
func (s *server) checkUpdate(w http.ResponseWriter, r *http.Request) {
	if err := s.updater.Check(r.Context()); err != nil {
		s.logger.Warn("update check failed", "err", err)
	}
	writeJSON(w, http.StatusOK, s.updateView())
}

func (s *server) installUpdate(w http.ResponseWriter, r *http.Request) {
	switch err := s.updater.Install(r.Context(), s.busy); updater.Code(err) {
	case updater.CodeBusy, updater.CodeInProgress, updater.CodeUpToDate, updater.CodeUnsupported:
		writeErrorCode(w, http.StatusConflict, updater.Code(err), err.Error())
	default:
		if err != nil {
			internalError(w, err)
			return
		}
		writeJSON(w, http.StatusAccepted, s.updateView())
	}
}

func (s *server) setAutoUpdateCheck(w http.ResponseWriter, r *http.Request) {
	var req struct {
		AutoCheck *bool `json:"auto_check"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	if req.AutoCheck == nil {
		writeError(w, http.StatusBadRequest, "auto_check is required")
		return
	}
	off := !*req.AutoCheck
	if s.saveSetting(w, func(c *config.Config) { c.DisableUpdateCheck = off },
		func(l *config.Live) { l.DisableUpdateCheck = off }) {
		writeJSON(w, http.StatusOK, s.updateView())
	}
}

// busy reports whether restarting now would cut a transfer off: a queued or
// running download, songs or media being synced, or a file being sent to a peer.
func (s *server) busy(ctx context.Context) (bool, error) {
	installing := s.tools != nil && s.tools.Installing()
	if s.restarting.Load() || s.sending.Load() > 0 || s.importing.Load() > 0 || installing {
		return true, nil
	}
	if s.syncer != nil {
		if p := s.syncer.Progress(); p.Running && (p.Processed < p.Total || p.MediaDone < p.MediaTotal) {
			return true, nil
		}
	}
	return s.store.HasActiveDownloads(ctx)
}
