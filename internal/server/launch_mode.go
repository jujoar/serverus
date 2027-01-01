package server

import (
	"crypto/rand"
	"net/http"
	"runtime"
	"slices"

	"serverus/internal/config"
	"serverus/internal/updater"
	"serverus/internal/window"
)

// instanceID tells one run of Serverus from the next, for a page that waits for
// a restart.
var instanceID = rand.Text()

// WithRestart lets an admin restart Serverus: restart must shut the app down and
// start it again, some time after it returns, so that the request is answered
// first. Nil leaves that answering 503.
func WithRestart(restart func()) Option {
	return func(s *server) { s.restart = restart }
}

type launchModeView struct {
	Mode      string `json:"mode"`
	Supported bool   `json:"supported"` // only Windows has the app and fullscreen windows
	// Native is false without the WebView2 Runtime, where those open in a browser.
	Native   bool   `json:"native"`
	Instance string `json:"instance"` // changes when Serverus restarts
}

func viewLaunchMode(mode string) launchModeView {
	if mode == "" {
		mode = config.LaunchBrowser
	}
	return launchModeView{Mode: mode, Supported: runtime.GOOS == "windows", Native: window.Available(),
		Instance: instanceID}
}

// getLaunchMode says how Serverus opens on the computer it runs on.
func (s *server) getLaunchMode(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, viewLaunchMode(s.cfg.Live().LaunchMode))
}

func validLaunchMode(w http.ResponseWriter, mode string) bool {
	if !slices.Contains(config.LaunchModes, mode) {
		writeError(w, http.StatusBadRequest, "mode must be browser, app or kiosk")
		return false
	}
	return true
}

func (s *server) saveLaunchMode(w http.ResponseWriter, mode string) bool {
	return s.saveSetting(w, func(c *config.Config) { c.LaunchMode = mode },
		func(l *config.Live) { l.LaunchMode = mode })
}

// setLaunchMode saves the setting of this node, which peers do not receive.
func (s *server) setLaunchMode(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Mode string `json:"mode"`
	}
	if !readJSON(w, r, &req) || !validLaunchMode(w, req.Mode) {
		return
	}
	if s.saveLaunchMode(w, req.Mode) {
		writeJSON(w, http.StatusOK, viewLaunchMode(req.Mode))
	}
}

// updating reports whether an update is being installed, which restarts by itself.
func (s *server) updating() bool {
	if s.updater == nil {
		return false
	}
	state := s.updater.Status().State
	return state != updater.StateIdle && state != updater.StateFailed
}

// applyLaunchMode saves the mode and restarts Serverus, which then opens in it.
// Like an update, it does not cut off a transfer.
func (s *server) applyLaunchMode(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Mode string `json:"mode"`
	}
	// JSON only, which another site's page cannot send without being allowed to.
	if !readStrictJSON(w, r, &req) || !validLaunchMode(w, req.Mode) {
		return
	}
	if s.restart == nil {
		writeError(w, http.StatusServiceUnavailable, "Serverus cannot restart itself here")
		return
	}
	busy, err := s.busy(r.Context())
	switch {
	case err != nil:
		internalError(w, err)
		return
	case s.updating() || !s.restarting.CompareAndSwap(false, true):
		writeErrorCode(w, http.StatusConflict, codeRestarting, "Serverus is already restarting or updating")
		return
	case busy:
		s.restarting.Store(false)
		writeErrorCode(w, http.StatusConflict, codeRestartBusy, "downloads or sync transfers are in progress")
		return
	}
	if !s.saveLaunchMode(w, req.Mode) {
		s.restarting.Store(false)
		return
	}
	s.logger.Info("restarting to apply the launch mode", "mode", req.Mode)
	writeJSON(w, http.StatusAccepted, viewLaunchMode(req.Mode))
	s.restart()
}

// The codes of the refusals, which the UI says in the user's language.
const (
	codeRestartBusy = "restart_busy"
	codeRestarting  = "restart_in_progress"
)
