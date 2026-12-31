package server

import (
	"net/http"
	"runtime"
	"slices"

	"serverus/internal/config"
)

type launchModeView struct {
	Mode      string `json:"mode"`
	Supported bool   `json:"supported"` // only Windows has the app and fullscreen windows
}

func viewLaunchMode(mode string) launchModeView {
	if mode == "" {
		mode = config.LaunchBrowser
	}
	return launchModeView{mode, runtime.GOOS == "windows"}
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
	s.setupMu.Lock()
	defer s.setupMu.Unlock()
	if s.configPath == "" {
		writeError(w, http.StatusServiceUnavailable, "settings cannot be saved")
		return
	}
	// Saved over the file, not the running config, which has env overrides applied.
	file, err := config.Load(s.configPath)
	if err == nil {
		file.LaunchMode = req.Mode
		err = config.Save(s.configPath, *file)
	}
	if err != nil {
		internalError(w, err)
		return
	}
	live := s.cfg.Live()
	live.LaunchMode = req.Mode
	s.cfg.SetLive(live)
	writeJSON(w, http.StatusOK, viewLaunchMode(req.Mode))
}
