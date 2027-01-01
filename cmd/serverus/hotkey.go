package main

import (
	"log/slog"
	"sync"

	"serverus/internal/config"
)

// globalHotkey is the shortcut of this process, which outlives a reload of the
// node and can be changed from the settings.
type globalHotkey struct {
	register func(name string, pressed func()) error // window.Host.SetHotkey
	press    func(url string)                        // what a press does with the app's address

	mu    sync.Mutex
	url   string // set by run, before anything can apply a shortcut
	taken string // the shortcut held
	err   error  // why the last one asked for is not
}

// Apply takes the shortcut named in place of the one held; "" holds none.
func (g *globalHotkey) Apply(name string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	url := g.url
	g.err = g.register(name, func() { g.press(url) })
	g.taken = ""
	if g.err == nil {
		g.taken = name
	} else {
		slog.Warn("global shortcut unavailable", "shortcut", name, "err", g.err)
	}
}

// State is the shortcut held, and why the last one asked for was refused.
func (g *globalHotkey) State() (string, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.taken, g.err
}

// start takes the saved shortcut for the app served at url.
func (g *globalHotkey) start(url string, settings config.LaunchSettings) {
	g.url = url
	if settings.HotkeyEnabled {
		g.Apply(settings.HotkeyName())
	}
}

// toggler is a press of the shortcut: it hides the window if that is in front,
// and otherwise shows the app in it, whatever the launch mode opens at startup.
// Without WebView2 that is a window of Edge, Chrome or Brave, which stays.
func (f launchFlags) toggler(explicit bool, configPath string, retreat func() bool,
	open func(launchMode) func(string)) func(string) {
	window := func(mode launchMode) func(string) {
		if mode == modeBrowser {
			mode = modeApp
		}
		return open(mode)
	}
	show := f.savedOpener(explicit, configPath, window)
	return func(url string) {
		if !retreat() {
			show(url)
		}
	}
}
