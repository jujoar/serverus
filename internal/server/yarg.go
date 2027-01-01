package server

import (
	"net/http"
	"path/filepath"
	"slices"
	"strings"

	"serverus/internal/config"
	"serverus/internal/setlists"
	"serverus/internal/yarg"
)

type yargSettingsView struct {
	Path       string          `json:"path"`        // the override; "" uses the detected one
	Channel    string          `json:"channel"`     // the chosen one; "" takes the first found
	ActivePath string          `json:"active_path"` // where playlists go; "" for nowhere
	Status     setlists.Folder `json:"status"`
	Running    bool            `json:"running"`
	Installs   []yarg.Install  `json:"installs"`
}

func (s *server) yargSettingsView() yargSettingsView {
	live := s.cfg.Live()
	dir := s.setlists.YARGDir()
	return yargSettingsView{Path: live.YargPlaylistsDir, Channel: live.YargChannel, ActivePath: dir,
		Status: setlists.Status(dir), Running: s.yargRunning(), Installs: yarg.Detect(s.yargBase())}
}

func (s *server) getYarg(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, s.yargSettingsView())
}

// setYarg saves where this node keeps YARG's playlists: a channel, or a folder
// of its own. "" goes back to what is detected. A field left out stays.
func (s *server) setYarg(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Path    *string `json:"path"`
		Channel *string `json:"channel"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	if req.Path == nil && req.Channel == nil {
		writeError(w, http.StatusBadRequest, "path or channel is required")
		return
	}
	if req.Channel != nil && *req.Channel != "" && !slices.Contains(yarg.Channels, *req.Channel) {
		writeError(w, http.StatusBadRequest, "channel must be release or nightly")
		return
	}
	var path string
	if req.Path != nil {
		// Explorer's "Copy as path" adds the quotes.
		if path = strings.Trim(strings.TrimSpace(*req.Path), `"`); path != "" {
			path = filepath.Clean(path)
			if code := yarg.CheckDir(path); code != "" {
				writeErrorCode(w, http.StatusBadRequest, code, "not a usable playlists folder")
				return
			}
		}
	}
	if s.saveSetting(w, func(c *config.Config) {
		if req.Path != nil {
			c.YargPlaylistsDir = path
		}
		if req.Channel != nil {
			c.YargChannel = *req.Channel
		}
	}, func(l *config.Live) {
		if req.Path != nil {
			l.YargPlaylistsDir = path
		}
		if req.Channel != nil {
			l.YargChannel = *req.Channel
		}
	}) {
		s.setlists.Refresh(r.Context())
		writeJSON(w, http.StatusOK, s.yargSettingsView())
	}
}
