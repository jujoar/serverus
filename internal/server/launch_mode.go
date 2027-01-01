package server

import (
	"net/http"
	"runtime"
	"slices"

	"serverus/internal/config"
	"serverus/internal/window"
)

type launchModeView struct {
	Mode      string `json:"mode"`
	Supported bool   `json:"supported"` // only Windows has the app and fullscreen windows
	// Native is false without the WebView2 Runtime, where those open in a browser.
	Native bool `json:"native"`
}

func viewLaunchMode(mode string) launchModeView {
	if mode == "" {
		mode = config.LaunchBrowser
	}
	return launchModeView{Mode: mode, Supported: runtime.GOOS == "windows", Native: window.Available()}
}

// getLaunchMode says how Serverus opens on the computer it runs on.
func (s *server) getLaunchMode(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, viewLaunchMode(s.cfg.Live().LaunchMode))
}

// setLaunchMode saves the setting of this node, which peers do not receive.
func (s *server) setLaunchMode(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Mode string `json:"mode"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	if !slices.Contains(config.LaunchModes, req.Mode) {
		writeError(w, http.StatusBadRequest, "mode must be browser, app or kiosk")
		return
	}
	if s.saveSetting(w, func(c *config.Config) { c.LaunchMode = req.Mode },
		func(l *config.Live) { l.LaunchMode = req.Mode }) {
		writeJSON(w, http.StatusOK, viewLaunchMode(req.Mode))
	}
}
