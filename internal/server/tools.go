package server

import (
	"errors"
	"net/http"

	"serverus/internal/visuals/ytdlp"
)

// WithTools enables downloading YouTube videos; nil leaves it unavailable.
func WithTools(tools *ytdlp.Manager) Option {
	return func(s *server) { s.tools = tools }
}

// withTools answers 503 where tools cannot be managed.
func (s *server) withTools(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if s.tools == nil {
			writeErrorCode(w, http.StatusServiceUnavailable, "tools_unsupported", "video tools are unavailable")
			return
		}
		next(w, r)
	}
}

func (s *server) toolsStatus(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.tools.Status(r.Context()))
}

// installTools downloads the tools, only on an admin's explicit word.
func (s *server) installTools(update bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !requireJSON(w, r) {
			return
		}
		var req struct {
			Confirm bool `json:"confirm"`
		}
		if !readJSON(w, r, &req) {
			return
		}
		if !req.Confirm {
			writeError(w, http.StatusBadRequest, "confirm is required")
			return
		}
		err := s.tools.Install(r.Context(), update, func(err error) {
			if err != nil {
				s.logger.Error("video tools not installed", "err", err)
			} else {
				s.logger.Info("video tools installed", "update", update)
			}
		})
		if err != nil {
			status := http.StatusConflict
			if errors.Is(err, ytdlp.ErrUnsupported) {
				status = http.StatusServiceUnavailable
			}
			writeErrorCode(w, status, ytdlp.Code(err), err.Error())
			return
		}
		writeJSON(w, http.StatusAccepted, s.tools.Status(r.Context()))
	}
}

// removeTools deletes what Serverus installed.
func (s *server) removeTools(w http.ResponseWriter, r *http.Request) {
	switch err := s.tools.Remove(); {
	case errors.Is(err, ytdlp.ErrBusy):
		writeErrorCode(w, http.StatusConflict, ytdlp.Code(err), err.Error())
	case err != nil:
		internalError(w, err)
	default:
		s.logger.Info("video tools removed")
		writeJSON(w, http.StatusOK, s.tools.Status(r.Context()))
	}
}
