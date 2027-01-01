package main

import (
	"errors"
	"path/filepath"
	"slices"
	"testing"

	"serverus/internal/config"
	"serverus/internal/window"
)

func TestHotkeyLifecycle(t *testing.T) {
	var asked []string
	var press func()
	var refuse error
	var opened []string
	g := &globalHotkey{
		register: func(name string, pressed func()) error {
			asked, press = append(asked, name), pressed
			return refuse
		},
		press: func(url string) { opened = append(opened, url) },
	}

	g.start("http://off", config.LaunchSettings{Hotkey: "Ctrl+Alt+G"})
	if len(asked) != 0 {
		t.Fatalf("took a shortcut that is off: %v", asked)
	}
	g.start("http://x", config.LaunchSettings{HotkeyEnabled: true})
	if held, err := g.State(); held != window.Hotkeys[0] || err != nil {
		t.Errorf("held %q, %v", held, err)
	}
	press()
	if !slices.Equal(opened, []string{"http://x"}) {
		t.Errorf("opened %v", opened)
	}

	refuse = window.ErrHotkeyTaken
	g.Apply("Ctrl+Alt+G")
	if held, err := g.State(); held != "" || !errors.Is(err, window.ErrHotkeyTaken) {
		t.Errorf("conflict: held %q, %v", held, err)
	}
	refuse = nil
	g.Apply("")
	if held, err := g.State(); held != "" || err != nil {
		t.Errorf("released: held %q, %v", held, err)
	}
	if want := []string{"Ctrl+Alt+S", "Ctrl+Alt+G", ""}; !slices.Equal(asked, want) {
		t.Errorf("asked %q, want %q", asked, want)
	}
}

func TestHotkeyToggles(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	for name, tc := range map[string]struct {
		flags    launchFlags
		given    bool
		saved    string
		inFront  bool
		opensAs  []launchMode
		retreats int
	}{
		"in front: hidden":            {inFront: true, retreats: 1},
		"browser mode shows a window": {saved: config.LaunchBrowser, opensAs: []launchMode{modeApp}, retreats: 1},
		"saved fullscreen":            {saved: config.LaunchKiosk, opensAs: []launchMode{modeKiosk}, retreats: 1},
		"-kiosk wins": {flags: launchFlags{kiosk: true}, given: true, saved: config.LaunchApp,
			opensAs: []launchMode{modeKiosk}, retreats: 1},
	} {
		if err := config.Save(path, config.Config{Mode: config.ModeNode, LaunchMode: tc.saved}); err != nil {
			t.Fatal(err)
		}
		var opensAs []launchMode
		retreats := 0
		tc.flags.toggler(tc.given, path, func() bool { retreats++; return tc.inFront },
			func(m launchMode) func(string) {
				return func(string) { opensAs = append(opensAs, m) }
			})("http://x")
		if !slices.Equal(opensAs, tc.opensAs) || retreats != tc.retreats {
			t.Errorf("%s: opened %v, retreats %d", name, opensAs, retreats)
		}
	}
}
