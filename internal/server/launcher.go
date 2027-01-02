package server

import (
	"errors"
	"maps"
	"net/http"
	"runtime"
	"slices"

	"serverus/internal/launcher"
	"serverus/internal/window"
)

// A variable so that tests never start the games of whoever runs them.
var defaultLauncher = launcher.New

// Hotkey is the global shortcut of the computer Serverus runs on.
type Hotkey interface {
	Apply(name string)      // "" releases it
	State() (string, error) // the one held, and why the last one was refused
}

// WithHotkey lets the settings change the global shortcut; nil where there is none.
func WithHotkey(h Hotkey) Option {
	return func(s *server) { s.hotkey = h }
}

type gameView struct {
	ID        launcher.Game `json:"id"`
	Name      string        `json:"name"`
	Exe       string        `json:"exe"`
	Path      string        `json:"path"`          // the admin's; "" uses the detected one
	Detected  string        `json:"detected_path"` // "" if not found
	Available bool          `json:"available"`     // there is something to start
	Running   bool          `json:"running"`
	Error     string        `json:"error,omitempty"` // what is wrong with path
}

type hotkeyView struct {
	Supported  bool     `json:"supported"`
	Enabled    bool     `json:"enabled"`
	Combo      string   `json:"combo"`
	Combos     []string `json:"combos"`
	Registered bool     `json:"registered"`
	Error      string   `json:"error,omitempty"`
	// Window is false without WebView2, where a press cannot hide what it opened.
	Window bool `json:"window"`
}

type launcherView struct {
	Supported bool       `json:"supported"` // games are started on Windows only
	Enabled   bool       `json:"enabled"`
	Games     []gameView `json:"games"`
	Hotkey    hotkeyView `json:"hotkey"`
}

// libraryDirs are the songs folders, which no game is ever started from.
func (s *server) libraryDirs() []string {
	if s.cfg.Server == nil {
		return nil
	}
	return slices.Collect(maps.Values(s.cfg.Server.SongsDirs))
}

func (s *server) launchSettings() launcher.Settings {
	live := s.cfg.Live()
	return launcher.Settings{CloneHeroPath: live.CloneHeroExe, YARGPath: live.YargExe,
		YARGChannel: live.YargChannel, InstallDirs: s.installDirs(), LibraryDirs: s.libraryDirs(),
		CloneHeroSeen: live.CloneHeroSeen, YARGSeen: live.YargSeen}
}

func (s *server) hotkeyView() hotkeyView {
	live := s.cfg.Live()
	v := hotkeyView{Supported: s.hotkey != nil && runtime.GOOS == "windows", Enabled: live.HotkeyEnabled,
		Combo: live.HotkeyName(), Combos: window.Hotkeys, Window: window.Available()}
	if !v.Enabled {
		return v
	}
	if s.hotkey == nil {
		v.Error = "hotkey_unsupported"
		return v
	}
	held, err := s.hotkey.State()
	switch {
	case errors.Is(err, window.ErrHotkeyTaken):
		v.Error = "hotkey_conflict"
	case errors.Is(err, window.ErrHotkeyUnsupported):
		v.Error = "hotkey_unsupported"
	case err != nil || held != v.Combo:
		v.Error = "hotkey_failed"
	default:
		v.Registered = true
	}
	return v
}

func (s *server) launcherView() launcherView {
	// Looked at first, as a running game says where its program is.
	running := map[launcher.Game]bool{}
	for _, g := range launcher.Games {
		running[g] = s.look(g)
	}
	live, settings := s.cfg.Live(), s.launchSettings()
	v := launcherView{Supported: runtime.GOOS == "windows", Enabled: live.LauncherEnabled, Hotkey: s.hotkeyView()}
	for _, g := range launcher.Games {
		path := live.CloneHeroExe
		if g == launcher.YARG {
			path = live.YargExe
		}
		target := s.launcher.Find(g, settings)
		v.Games = append(v.Games, gameView{ID: g, Name: g.Name(), Exe: g.Exe(), Path: path,
			Detected: target.Detected, Available: target.Path != "", Running: running[g], Error: target.Problem})
	}
	return v
}

// getLauncher is for admins, whom alone the paths of this computer are told. It
// also answers a re-scan: detection is done anew for every view.
func (s *server) getLauncher(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, s.launcherView())
}
