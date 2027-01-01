package server

import (
	"encoding/json"
	"errors"
	"net/http"
	"path/filepath"
	"slices"
	"strings"

	"serverus/internal/auth"
	"serverus/internal/config"
	"serverus/internal/launcher"
	"serverus/internal/window"
)

// readStrictJSON is readJSON for a request that must hold nothing but what v
// names. Its content type keeps another site from posting it.
func readStrictJSON(w http.ResponseWriter, r *http.Request, v any) bool {
	if !requireJSON(w, r) {
		return false
	}
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxRequestBody))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(v); err != nil || decoder.More() {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return false
	}
	return true
}

// launchGame starts a game on this computer. The request names the game and
// nothing else: what runs and with which arguments is decided here.
func (s *server) launchGame(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Game launcher.Game `json:"game"`
	}
	if !readStrictJSON(w, r, &req) {
		return
	}
	if !s.cfg.Live().LauncherEnabled {
		writeErrorCode(w, http.StatusForbidden, "launcher_disabled", "the game launcher is off on this computer")
		return
	}
	result, err := s.launcher.Launch(req.Game, s.launchSettings())
	switch {
	case errors.Is(err, launcher.ErrUnknownGame):
		writeError(w, http.StatusBadRequest, "game must be clone_hero or yarg")
		return
	case errors.Is(err, launcher.ErrNotFound):
		writeErrorCode(w, http.StatusNotFound, "game_not_found", err.Error())
		return
	case err != nil:
		s.logger.Error("launch failed", "game", req.Game, "err", err)
		writeErrorCode(w, http.StatusInternalServerError, "launch_failed", "the game could not be started")
		return
	}
	status := "launched"
	if result.Running {
		status = "already_running"
	}
	user, _ := auth.UserFromContext(r.Context())
	s.logger.Info("game launch", "game", req.Game, "status", status, "user", user.Username)
	writeJSON(w, http.StatusOK, map[string]any{"status": status, "focused": result.Focused})
}

type launcherChange struct {
	Enabled       *bool   `json:"enabled"`
	CloneHeroPath *string `json:"clone_hero_path"`
	YargPath      *string `json:"yarg_path"`
	HotkeyEnabled *bool   `json:"hotkey_enabled"`
	Hotkey        *string `json:"hotkey"`
}

// apply writes what the request names into the settings.
func (c launcherChange) apply(to *config.LaunchSettings) {
	set := func(field *string, value *string) {
		if value != nil {
			*field = *value
		}
	}
	set(&to.CloneHeroExe, c.CloneHeroPath)
	set(&to.YargExe, c.YargPath)
	set(&to.Hotkey, c.Hotkey)
	if c.Enabled != nil {
		to.LauncherEnabled = *c.Enabled
	}
	if c.HotkeyEnabled != nil {
		to.HotkeyEnabled = *c.HotkeyEnabled
	}
}

// setLauncher saves this computer's launcher and shortcut, which applies at
// once. A field left out stays; an empty path goes back to the detected one.
func (s *server) setLauncher(w http.ResponseWriter, r *http.Request) {
	var req launcherChange
	if !readStrictJSON(w, r, &req) {
		return
	}
	if req == (launcherChange{}) {
		writeError(w, http.StatusBadRequest, "nothing to change")
		return
	}
	if req.Hotkey != nil && !slices.Contains(window.Hotkeys, *req.Hotkey) {
		writeError(w, http.StatusBadRequest, "unknown shortcut")
		return
	}
	for _, field := range []struct {
		path *string
		game launcher.Game
	}{{req.CloneHeroPath, launcher.CloneHero}, {req.YargPath, launcher.YARG}} {
		if field.path == nil {
			continue
		}
		// Explorer's "Copy as path" adds the quotes.
		path := strings.Trim(strings.TrimSpace(*field.path), `"`)
		if path != "" {
			if code := launcher.CheckExe(path, field.game, s.libraryDirs()); code != "" {
				writeErrorCode(w, http.StatusBadRequest, code, "not a usable program for this game")
				return
			}
			path = filepath.Clean(path)
		}
		*field.path = path
	}
	if !s.saveSetting(w, func(c *config.Config) { req.apply(&c.LaunchSettings) },
		func(l *config.Live) { req.apply(&l.LaunchSettings) }) {
		return
	}
	if s.hotkey != nil && (req.Hotkey != nil || req.HotkeyEnabled != nil) {
		live, name := s.cfg.Live(), ""
		if live.HotkeyEnabled {
			name = live.HotkeyName()
		}
		s.hotkey.Apply(name) // a refusal shows in the view, to pick another
	}
	writeJSON(w, http.StatusOK, s.launcherView())
}
